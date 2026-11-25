package datastream

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/log"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewError(t *testing.T) {
	sess, err := session.New(session.WithLog(log.NOPLogger()))
	require.NoError(t, err)

	req, err := http.NewRequestWithContext(
		context.TODO(),
		http.MethodHead,
		"/",
		nil)
	require.NoError(t, err)

	tests := map[string]struct {
		response *http.Response
		expected *Error
	}{
		"valid response, status code 500": {
			response: &http.Response{
				Status:     "Internal Server Error",
				StatusCode: http.StatusInternalServerError,
				Body: io.NopCloser(strings.NewReader(
					`{"type":"a","title":"b","detail":"c"}`),
				),
				Request: req,
			},
			expected: &Error{
				Type:       "a",
				Title:      "b",
				Detail:     "c",
				StatusCode: http.StatusInternalServerError,
			},
		},
		"invalid response body, assign status code": {
			response: &http.Response{
				Status:     "Internal Server Error",
				StatusCode: http.StatusInternalServerError,
				Body: io.NopCloser(strings.NewReader(
					`test`),
				),
				Request: req,
			},
			expected: &Error{
				Title:      "Failed to unmarshal error body. DataStream2 API failed. Check details for more information.",
				Detail:     "test",
				StatusCode: http.StatusInternalServerError,
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			res := Client(sess).(*ds).Error(test.response)
			assert.Equal(t, test.expected, res)
		})
	}
}

func TestJsonErrorUnmarshalling(t *testing.T) {
	req, err := http.NewRequestWithContext(
		context.TODO(),
		http.MethodHead,
		"/",
		nil)
	require.NoError(t, err)
	tests := map[string]struct {
		input    *http.Response
		expected *Error
	}{
		"API failure with HTML response": {
			input: &http.Response{
				Request:    req,
				Status:     "OK",
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader(`<HTML><HEAD>...</HEAD><BODY>...</BODY></HTML>`))},
			expected: &Error{
				Type:       "",
				Title:      "Failed to unmarshal error body. DataStream2 API failed. Check details for more information.",
				Detail:     "<HTML><HEAD>...</HEAD><BODY>...</BODY></HTML>",
				StatusCode: http.StatusServiceUnavailable,
			},
		},
		"API failure with plain text response": {
			input: &http.Response{
				Request:    req,
				Status:     "OK",
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader("Your request did not succeed as this operation has reached  the limit for your account. Please try after 2024-01-16T15:20:55.945Z"))},
			expected: &Error{
				Type:       "",
				Title:      "Failed to unmarshal error body. DataStream2 API failed. Check details for more information.",
				Detail:     "Your request did not succeed as this operation has reached  the limit for your account. Please try after 2024-01-16T15:20:55.945Z",
				StatusCode: http.StatusServiceUnavailable,
			},
		},
		"API failure with XML response": {
			input: &http.Response{
				Request:    req,
				Status:     "OK",
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader(`<Root><Item id="1" name="Example" /></Root>`))},
			expected: &Error{
				Type:       "",
				Title:      "Failed to unmarshal error body. DataStream2 API failed. Check details for more information.",
				Detail:     "<Root><Item id=\"1\" name=\"Example\" /></Root>",
				StatusCode: http.StatusServiceUnavailable,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			sess, _ := session.New(session.WithLog(log.NOPLogger()))
			d := ds{
				Session: sess,
			}
			assert.Equal(t, test.expected, d.Error(test.input))
		})
	}
}

func TestError_IsNotFound(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		err      error
		expected bool
	}{
		"404 resource not found": {
			err:      &Error{Type: "resource-not-found", StatusCode: http.StatusNotFound},
			expected: true,
		},
		"404 of another type": {
			err:      &Error{Type: "other", StatusCode: http.StatusNotFound},
			expected: true,
		},
		"400 for a stream that doesn't exist": {
			err: &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Errors: []RequestErrors{
				{Type: "bad-request", Title: "Bad Request", Detail: "The stream (ID: 1) does not exist. Enter a valid stream ID."},
			}},
			expected: true,
		},
		"400 for a deleted stream": {
			err: &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Errors: []RequestErrors{
				{Type: "bad-request", Title: "Bad Request", Detail: "Stream is already deleted.Please provide valid stream."},
			}},
			expected: true,
		},
		"400 with the reason in the detail": {
			err:      &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Detail: "Stream is ALREADY DELETED."},
			expected: true,
		},
		"400 for another reason": {
			err: &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Errors: []RequestErrors{
				{Type: "bad-request", Title: "Bad Request", Detail: "Dataset Field Identifiers cannot be blank or empty."},
			}},
			expected: false,
		},
		"the reason with another status": {
			err:      &Error{StatusCode: http.StatusForbidden, Detail: "The stream does not exist."},
			expected: false,
		},
		"server error": {
			err:      &Error{StatusCode: http.StatusInternalServerError, Detail: "does not exist"},
			expected: false,
		},
		"wrapped by a method error": {
			err: fmt.Errorf("%w: %w", ErrGetStream, &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Errors: []RequestErrors{
				{Detail: "The stream (ID: 1) does not exist. Enter a valid stream ID."},
			}}),
			expected: true,
		},
		"not an API error": {
			err:      errors.New("connection refused"),
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.expected, errors.Is(&streamOperationError{err: test.err}, ErrNotFound))
			assert.False(t, errors.Is(test.err, ErrNotFound), "only the errors of operations on an existing stream match")
		})
	}
}

func TestError_NotFoundHTTP(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		status int
		body   string
		match  bool
	}{
		"404 without a type":      {http.StatusNotFound, `{}`, true},
		"missing stream":          {http.StatusBadRequest, `{"type":"bad-request","detail":"Stream does not exist."}`, true},
		"deleted stream":          {http.StatusBadRequest, `{"type":"bad-request","errors":[{"detail":"Stream is ALREADY DELETED."}]}`, true},
		"missing zone":            {http.StatusBadRequest, `{"type":"bad-request","detail":"Zone does not exist."}`, false},
		"missing property":        {http.StatusBadRequest, `{"type":"bad-request","errors":[{"detail":"Property does not exist."}]}`, false},
		"deleted destination":     {http.StatusBadRequest, `{"type":"bad-request","detail":"Destination is already deleted."}`, false},
		"stream property":         {http.StatusBadRequest, `{"type":"bad-request","detail":"Stream property does not exist."}`, false},
		"unstructured JSON":       {http.StatusBadRequest, `{"detail":"Stream does not exist."}`, false},
		"wrong type":              {http.StatusBadRequest, `{"type":"forbidden","detail":"Stream does not exist."}`, false},
		"wrong nested type":       {http.StatusBadRequest, `{"type":"bad-request","errors":[{"type":"forbidden","detail":"Stream does not exist."}]}`, false},
		"plain text":              {http.StatusBadRequest, `Stream does not exist.`, false},
		"HTML":                    {http.StatusBadRequest, `<html>Stream is already deleted.</html>`, false},
		"partial JSON type error": {http.StatusBadRequest, `{"type":"bad-request","detail":"Stream does not exist.","statusCode":"invalid"}`, false},
		"wrong status":            {http.StatusInternalServerError, `{"type":"bad-request","detail":"Stream does not exist."}`, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sess, err := session.New(session.WithLog(log.NOPLogger()))
			require.NoError(t, err)
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
			require.NoError(t, err)
			apiErr := Client(sess).(*ds).streamError(&http.Response{
				StatusCode: test.status, Body: io.NopCloser(strings.NewReader(test.body)), Request: req,
			})
			assert.Equal(t, test.match, errors.Is(apiErr, ErrNotFound))
			var detail *Error
			require.ErrorAs(t, apiErr, &detail)
			assert.Equal(t, test.status, detail.StatusCode)
		})
	}
}

// TestGetStream_NotFound checks the error that GetStream returns for API responses, so that callers can match both
// the method error and ErrNotFound.
func TestGetStream_NotFound(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		status   int
		body     string
		notFound bool
	}{
		"404":            {http.StatusNotFound, `{"type":"resource-not-found","title":"Not Found"}`, true},
		"missing stream": {http.StatusBadRequest, `{"type":"bad-request","errors":[{"detail":"The stream (ID: 1) does not exist. Enter a valid stream ID."}]}`, true},
		"deleted stream": {http.StatusBadRequest, `{"type":"bad-request","errors":[{"detail":"Stream is already deleted."}]}`, true},
		"other error":    {http.StatusBadRequest, `{"type":"bad-request","errors":[{"detail":"Invalid log type."}]}`, false},
		"server error":   {http.StatusInternalServerError, `{"type":"internal-server-error","title":"Internal Server Error"}`, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/datastream-config-api/v3/log/cdn/streams/1", r.URL.String())
				w.WriteHeader(test.status)
				_, err := w.Write([]byte(test.body))
				assert.NoError(t, err)
			}))
			t.Cleanup(server.Close)

			_, err := mockAPIClient(t, server).GetStream(context.Background(), GetStreamRequest{StreamID: 1, LogType: LogTypeCDN})
			require.Error(t, err)
			assert.ErrorIs(t, err, ErrGetStream)
			assert.Equal(t, test.notFound, errors.Is(err, ErrNotFound), "%v", err)
			var apiErr *Error
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, test.status, apiErr.StatusCode)
		})
	}
}

// TestMethods_NotFoundScope checks that only the operations on an existing stream report a 404 as a missing stream.
// For the other operations, a 404 means another missing resource, such as an unknown endpoint or group.
func TestMethods_NotFoundScope(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		call             func(context.Context, DS) error
		methodErr        error
		operatesOnStream bool
	}{
		"GetStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetStream(ctx, GetStreamRequest{StreamID: 1, LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrGetStream, operatesOnStream: true,
		},
		"UpdateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.UpdateStream(ctx, validCDNUpdateStreamRequest())
				return err
			},
			methodErr: ErrUpdateStream, operatesOnStream: true,
		},
		"DeleteStream": {
			call: func(ctx context.Context, c DS) error {
				return c.DeleteStream(ctx, DeleteStreamRequest{StreamID: 1, LogType: LogTypeCDN})
			},
			methodErr: ErrDeleteStream, operatesOnStream: true,
		},
		"ActivateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ActivateStream(ctx, ActivateStreamRequest{StreamID: 1, LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrActivateStream, operatesOnStream: true,
		},
		"DeactivateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.DeactivateStream(ctx, DeactivateStreamRequest{StreamID: 1, LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrDeactivateStream, operatesOnStream: true,
		},
		"GetActivationHistory": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetActivationHistory(ctx, GetActivationHistoryRequest{StreamID: 1, LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrGetActivationHistory, operatesOnStream: true,
		},
		"CreateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.CreateStream(ctx, validCDNCreateStreamRequest())
				return err
			},
			methodErr: ErrCreateStream,
		},
		"ListStreams": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListStreams(ctx, ListStreamsRequest{LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrListStreams,
		},
		"GetProperties": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetProperties(ctx, GetPropertiesRequest{GroupId: 1})
				return err
			},
			methodErr: ErrGetProperties,
		},
		"GetDatasetFields": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetDatasetFields(ctx, GetDatasetFieldsRequest{LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrGetDatasetFields,
		},
		"GetAppSecConfigs": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetAppSecConfigs(ctx, GetAppSecConfigsRequest{GroupID: 1, ContractID: "1-ABC"})
				return err
			},
			methodErr: ErrGetAppSecConfigs,
		},
		"ListAnswerXServiceIDs": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListAnswerXServiceIDs(ctx, ListAnswerXServiceIDsRequest{ContractID: "1-ABC"})
				return err
			},
			methodErr: ErrListAnswerXServiceIDs,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				_, err := w.Write([]byte(`{"type":"resource-not-found","title":"Not Found"}`))
				assert.NoError(t, err)
			}))
			t.Cleanup(server.Close)

			err := test.call(context.Background(), mockAPIClient(t, server))
			require.Error(t, err)
			assert.ErrorIs(t, err, test.methodErr)
			assert.Equal(t, test.operatesOnStream, errors.Is(err, ErrNotFound), "%v", err)
			var apiErr *Error
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
		})
	}
}

// TestError_IsKeepsComparingApiErrors checks that the comparison with another API error, which the sentinel error
// doesn't replace, still compares the status code and the content.
func TestError_IsKeepsComparingApiErrors(t *testing.T) {
	t.Parallel()

	notFound := &Error{StatusCode: http.StatusNotFound, Type: "resource-not-found"}
	assert.True(t, errors.Is(notFound, notFound))
	assert.True(t, errors.Is(notFound, &Error{StatusCode: http.StatusNotFound, Type: "resource-not-found"}))
	assert.False(t, errors.Is(notFound, &Error{StatusCode: http.StatusBadRequest, Type: "resource-not-found"}))
	assert.False(t, errors.Is(notFound, &Error{StatusCode: http.StatusNotFound, Type: "other"}))
}

func TestError_IsDeliveryManagerStream(t *testing.T) {
	tests := map[string]struct {
		err      *Error
		expected bool
	}{
		"rejection in the errors": {
			err: &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Errors: []RequestErrors{
				{Type: "bad-request", Detail: deliveryManagerStreamDetail},
			}},
			expected: true,
		},
		"rejection in the detail, with other case and spaces": {
			err:      &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Detail: "  the selected stream contains delivery manager configurations. please use the v4 api to manage your streams. "},
			expected: true,
		},
		"rejection in the detail and the errors": {
			err: &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Detail: deliveryManagerStreamDetail, Errors: []RequestErrors{
				{Detail: deliveryManagerStreamDetail},
			}},
			expected: true,
		},
		"rejection together with another problem": {
			err: &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Errors: []RequestErrors{
				{Detail: deliveryManagerStreamDetail}, {Detail: "Invalid stream name."},
			}},
			expected: false,
		},
		"other detail": {
			err:      &Error{Type: "bad-request", StatusCode: http.StatusBadRequest, Detail: "Invalid stream name."},
			expected: false,
		},
		"no detail": {
			err:      &Error{Type: "bad-request", StatusCode: http.StatusBadRequest},
			expected: false,
		},
		"other status code": {
			err:      &Error{Type: "bad-request", StatusCode: http.StatusNotFound, Detail: deliveryManagerStreamDetail},
			expected: false,
		},
		"other type": {
			err:      &Error{Type: "forbidden", StatusCode: http.StatusBadRequest, Detail: deliveryManagerStreamDetail},
			expected: false,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expected, errors.Is(test.err, ErrDeliveryManagerStream))
			assert.Equal(t, test.expected, errors.Is(fmt.Errorf("%w: %w", ErrGetStream, &streamOperationError{err: test.err}), ErrDeliveryManagerStream))
			assert.False(t, errors.Is(test.err, ErrServerError))
		})
	}
}

func TestError_IsServerError(t *testing.T) {
	for status, expected := range map[int]bool{
		http.StatusBadRequest:          false,
		http.StatusNotFound:            false,
		499:                            false,
		http.StatusInternalServerError: true,
		http.StatusServiceUnavailable:  true,
		599:                            true,
		600:                            false,
	} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			err := &Error{StatusCode: status}
			assert.Equal(t, expected, errors.Is(err, ErrServerError))
			assert.Equal(t, expected, errors.Is(fmt.Errorf("%w: %w", ErrGetStream, err), ErrServerError))
			assert.False(t, errors.Is(err, ErrDeliveryManagerStream))
		})
	}
}

func TestError_IsForbidden(t *testing.T) {
	tests := map[string]struct {
		err      *Error
		expected bool
	}{
		"grant denied by the authorization": {
			err:      &Error{StatusCode: http.StatusForbidden, Type: "https://problems.luna.akamaiapis.net/-/pep-authz/deny", Title: "Forbidden"},
			expected: true,
		},
		"forbidden stream":    {err: &Error{StatusCode: http.StatusForbidden, Type: "forbidden", Title: "Forbidden"}, expected: true},
		"forbidden, no type":  {err: &Error{StatusCode: http.StatusForbidden}, expected: true},
		"rate limited":        {err: &Error{StatusCode: http.StatusTooManyRequests, Type: "rate-limit"}, expected: false},
		"bad request":         {err: &Error{StatusCode: http.StatusBadRequest, Type: "bad-request"}, expected: false},
		"unauthorized":        {err: &Error{StatusCode: http.StatusUnauthorized}, expected: false},
		"service unavailable": {err: &Error{StatusCode: http.StatusServiceUnavailable}, expected: false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.expected, errors.Is(test.err, ErrForbidden))
			assert.Equal(t, test.expected, errors.Is(fmt.Errorf("%w: %w", ErrListStreams, test.err), ErrForbidden))
			assert.False(t, errors.Is(test.err, ErrDeliveryManagerStream))
		})
	}
}
