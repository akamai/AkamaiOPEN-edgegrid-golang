package v4

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/log"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// API error responses in the format returned by the DataStream V4 API. The human-readable message is returned
// in the entries of `errors`.
const (
	badRequestResponse = `
{
	"type": "bad-request",
	"title": "Bad Request",
	"instance": "00000000-0000-0000-0000-000000000001",
	"status": 400,
	"problemId": "00000000-0000-0000-0000-000000000001",
	"errors": [
		{
			"type": "bad-request",
			"title": "Bad Request",
			"status": 0,
			"detail": "Invalid stream status. Valid stream status are 'activated', 'deactivated' and 'in_progress'.",
			"problemId": "00000000-0000-0000-0000-000000000002"
		}
	]
}`

	forbiddenResponse = `
{
	"type": "forbidden",
	"title": "Forbidden",
	"instance": "00000000-0000-0000-0000-000000000003",
	"status": 403,
	"detail": "User does not have DataStream read/write scope."
}`

	notFoundResponse = `
{
	"type": "resource-not-found",
	"title": "Resource Not Found",
	"instance": "00000000-0000-0000-0000-000000000004",
	"status": 404,
	"problemId": "00000000-0000-0000-0000-000000000004",
	"errors": [
		{
			"type": "resource-not-found",
			"title": "Resource Not Found",
			"status": 0,
			"detail": "The stream (ID: 1) does not exist. Enter a valid stream ID.",
			"problemId": "00000000-0000-0000-0000-000000000005"
		}
	]
}`

	serviceUnavailableResponse = `
{
	"type": "service-unavailable",
	"title": "Service Unavailable",
	"instance": "00000000-0000-0000-0000-000000000006",
	"status": 503,
	"detail": "This service is not available yet."
}`
)

func badRequestError() *Error {
	return &Error{
		Type:      "bad-request",
		Title:     "Bad Request",
		Instance:  "00000000-0000-0000-0000-000000000001",
		Status:    http.StatusBadRequest,
		ProblemID: "00000000-0000-0000-0000-000000000001",
		Errors: []Error{{
			Type:      "bad-request",
			Title:     "Bad Request",
			Detail:    "Invalid stream status. Valid stream status are 'activated', 'deactivated' and 'in_progress'.",
			ProblemID: "00000000-0000-0000-0000-000000000002",
		}},
	}
}

func forbiddenError() *Error {
	return &Error{
		Type:     "forbidden",
		Title:    "Forbidden",
		Instance: "00000000-0000-0000-0000-000000000003",
		Status:   http.StatusForbidden,
		Detail:   "User does not have DataStream read/write scope.",
	}
}

func notFoundError() *Error {
	return &Error{
		Type:      "resource-not-found",
		Title:     "Resource Not Found",
		Instance:  "00000000-0000-0000-0000-000000000004",
		Status:    http.StatusNotFound,
		ProblemID: "00000000-0000-0000-0000-000000000004",
		Errors: []Error{{
			Type:      "resource-not-found",
			Title:     "Resource Not Found",
			Detail:    "The stream (ID: 1) does not exist. Enter a valid stream ID.",
			ProblemID: "00000000-0000-0000-0000-000000000005",
		}},
	}
}

func serviceUnavailableError() *Error {
	return &Error{
		Type:     "service-unavailable",
		Title:    "Service Unavailable",
		Instance: "00000000-0000-0000-0000-000000000006",
		Status:   http.StatusServiceUnavailable,
		Detail:   "This service is not available yet.",
	}
}

// assertAPIError checks that err wraps methodErr and exactly the expected API error.
func assertAPIError(t *testing.T, err, methodErr error, want *Error) {
	t.Helper()
	require.Error(t, err)
	assert.ErrorIs(t, err, methodErr)
	var apiErr *Error
	require.True(t, errors.As(err, &apiErr), "want API error; got: %s", err)
	assert.Equal(t, want, apiErr)
	assert.EqualError(t, err, fmt.Errorf("%w: %w", methodErr, want).Error())
}

// assertValidationError checks that err is a struct validation error of methodErr with the given message.
func assertValidationError(t *testing.T, err, methodErr error, msg string) {
	t.Helper()
	require.Error(t, err)
	assert.ErrorIs(t, err, methodErr)
	assert.ErrorIs(t, err, ErrStructValidation)
	assert.EqualError(t, err, fmt.Sprintf("%s: struct validation: %s", methodErr, msg))
}

type failingReader struct{}

var errReadFailed = errors.New("read failed")

func (failingReader) Read([]byte) (int, error) { return 0, errReadFailed }

func TestNewError(t *testing.T) {
	t.Parallel()
	sess, err := session.New(session.WithLog(log.NOPLogger()))
	require.NoError(t, err)

	req, err := http.NewRequestWithContext(context.TODO(), http.MethodHead, "/", nil)
	require.NoError(t, err)

	tests := map[string]struct {
		response *http.Response
		expected *Error
		is       error
	}{
		"400 - problem details with nested errors": {
			response: &http.Response{
				StatusCode: http.StatusBadRequest,
				Body:       io.NopCloser(strings.NewReader(badRequestResponse)),
				Request:    req,
			},
			expected: badRequestError(),
			is:       ErrBadRequest,
		},
		"403 - problem details with detail": {
			response: &http.Response{
				StatusCode: http.StatusForbidden,
				Body:       io.NopCloser(strings.NewReader(forbiddenResponse)),
				Request:    req,
			},
			expected: forbiddenError(),
			is:       ErrForbidden,
		},
		"404 - problem details with nested errors": {
			response: &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader(notFoundResponse)),
				Request:    req,
			},
			expected: notFoundError(),
		},
		"503 - V4 not enabled": {
			response: &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader(serviceUnavailableResponse)),
				Request:    req,
			},
			expected: serviceUnavailableError(),
			is:       ErrServiceUnavailable,
		},
		"response status overrides body status": {
			response: &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader(`{"type": "resource-not-found", "title": "b", "status": 400}`)),
				Request:    req,
			},
			expected: &Error{Type: "resource-not-found", Title: "b", Status: http.StatusNotFound},
		},
		"empty body": {
			response: &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    req,
			},
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Status: http.StatusInternalServerError,
			},
		},
		"unreadable body": {
			response: &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(failingReader{}),
				Request:    req,
			},
			expected: &Error{Title: "Failed to read error body", Detail: "read failed", Status: http.StatusInternalServerError},
			is:       errReadFailed,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := Client(sess).(*ds).Error(test.response)
			var apiErr *Error
			require.ErrorAs(t, res, &apiErr)
			assert.Equal(t, test.expected, apiErr)
			if test.is != nil {
				assert.ErrorIs(t, res, test.is)
			}
		})
	}
}

func TestJsonErrorUnmarshalling(t *testing.T) {
	t.Parallel()
	req, err := http.NewRequestWithContext(context.TODO(), http.MethodHead, "/", nil)
	require.NoError(t, err)

	tests := map[string]struct {
		input    *http.Response
		expected *Error
	}{
		"API failure with HTML response": {
			input: &http.Response{
				Request:    req,
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader(`<HTML><HEAD>...</HEAD><BODY>...</BODY></HTML>`)),
			},
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Detail: "<HTML><HEAD>...</HEAD><BODY>...</BODY></HTML>",
				Status: http.StatusServiceUnavailable,
			},
		},
		"API failure with plain text response": {
			input: &http.Response{
				Request:    req,
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader("This service is not available yet.")),
			},
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Detail: "This service is not available yet.",
				Status: http.StatusServiceUnavailable,
			},
		},
		"API failure with XML response": {
			input: &http.Response{
				Request:    req,
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader(`<Root><Item id="1" name="Example" /></Root>`)),
			},
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Detail: `<Root><Item id="1" name="Example" /></Root>`,
				Status: http.StatusServiceUnavailable,
			},
		},
		"API failure with escaped JSON string response": {
			input: &http.Response{
				Request:    req,
				StatusCode: http.StatusBadGateway,
				Body:       io.NopCloser(strings.NewReader(`"upstream <error>"`)),
			},
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Detail: `"upstream <error>"`,
				Status: http.StatusBadGateway,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sess, err := session.New(session.WithLog(log.NOPLogger()))
			require.NoError(t, err)
			res := Client(sess).(*ds).Error(test.input)
			assert.Equal(t, test.expected, res)
		})
	}
}

func TestIs(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		err      error
		target   error
		expected bool
	}{
		"ErrBadRequest matches a 400 bad-request problem": {
			err:      fmt.Errorf("%w: %w", ErrListStreams, badRequestError()),
			target:   ErrBadRequest,
			expected: true,
		},
		"ErrForbidden matches a 403 forbidden problem": {
			err:      fmt.Errorf("%w: %w", ErrDeactivateStream, forbiddenError()),
			target:   ErrForbidden,
			expected: true,
		},
		"ErrForbidden does not match a 403 with another problem type": {
			err:      &Error{Type: "https://problems.example/request-error", Status: http.StatusForbidden},
			target:   ErrForbidden,
			expected: false,
		},
		"ErrNotFound matches a 404 error of an operation on a stream": {
			err:      fmt.Errorf("%w: %w", ErrGetStream, &streamOperationError{err: notFoundError()}),
			target:   ErrNotFound,
			expected: true,
		},
		"ErrNotFound matches the 400 error for a deleted stream": {
			err: fmt.Errorf("%w: %w", ErrGetStream, &streamOperationError{err: &Error{
				Type:   "bad-request",
				Status: http.StatusBadRequest,
				Errors: []Error{{Type: "bad-request", Title: "Bad Request", Detail: "Stream is already deleted.Please provide valid stream."}},
			}}),
			target:   ErrNotFound,
			expected: true,
		},
		"ErrNotFound matches the deleted stream detail on the error itself": {
			err:      &streamOperationError{err: &Error{Type: "bad-request", Status: http.StatusBadRequest, Detail: "Stream is already deleted."}},
			target:   ErrNotFound,
			expected: true,
		},
		"ErrNotFound doesn't match a 404 error of another operation": {
			err:      fmt.Errorf("%w: %w", ErrCreateStream, notFoundError()),
			target:   ErrNotFound,
			expected: false,
		},
		"ErrNotFound doesn't match a deleted stream error of another operation": {
			err:      &Error{Type: "bad-request", Status: http.StatusBadRequest, Detail: "Stream is already deleted."},
			target:   ErrNotFound,
			expected: false,
		},
		"stream operation error still matches the other sentinels": {
			err:      &streamOperationError{err: forbiddenError()},
			target:   ErrForbidden,
			expected: true,
		},
		"ErrNotFound doesn't match other 400 errors": {
			err:      &streamOperationError{err: badRequestError()},
			target:   ErrNotFound,
			expected: false,
		},
		"ErrNotFound doesn't match the deleted stream message with another status": {
			err:      &Error{Status: http.StatusForbidden, Detail: "Stream is already deleted."},
			target:   ErrNotFound,
			expected: false,
		},
		"deleted stream error still matches ErrBadRequest": {
			err:      &Error{Type: "bad-request", Status: http.StatusBadRequest, Detail: "Stream is already deleted."},
			target:   ErrBadRequest,
			expected: true,
		},
		"ErrServiceUnavailable matches any 503 error": {
			err:      fmt.Errorf("%w: %w", ErrListStreams, serviceUnavailableError()),
			target:   ErrServiceUnavailable,
			expected: true,
		},
		"ErrNotFound matches a 404 error of another type from an operation on a stream": {
			err:      &streamOperationError{err: &Error{Type: "https://problems.example/not-found", Status: http.StatusNotFound}},
			target:   ErrNotFound,
			expected: true,
		},
		"ErrBadRequest doesn't match a 400 error of another type": {
			err:      &Error{Type: "https://problems.example/request-error", Status: http.StatusBadRequest},
			target:   ErrBadRequest,
			expected: false,
		},
		"sentinel doesn't match another status": {
			err:      notFoundError(),
			target:   ErrBadRequest,
			expected: false,
		},
		"type and title must match when set": {
			err:      notFoundError(),
			target:   &Error{Type: "resource-not-found", Title: "Not Found"},
			expected: false,
		},
		"type and status match": {
			err:      notFoundError(),
			target:   &Error{Type: "resource-not-found", Status: http.StatusNotFound},
			expected: true,
		},
		"non-API target doesn't match": {
			err:      notFoundError(),
			target:   errors.New("other"),
			expected: false,
		},
		"sentinel doesn't match a transport error": {
			err:      fmt.Errorf("%w: request failed: %w", ErrGetStream, errors.New("connection refused")),
			target:   ErrNotFound,
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.expected, errors.Is(test.err, test.target))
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
		"missing stream nested":   {http.StatusBadRequest, `{"type":"bad-request","errors":[{"detail":"The stream (ID: 1) does not exist."}]}`, true},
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
		"partial JSON type error": {http.StatusBadRequest, `{"type":"bad-request","detail":"Stream does not exist.","status":"invalid"}`, false},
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
			wrapped := fmt.Errorf("%w: %w", ErrGetStream, apiErr)
			assert.Equal(t, test.match, errors.Is(wrapped, ErrNotFound))
			assert.ErrorIs(t, wrapped, ErrGetStream)
			var detail *Error
			require.ErrorAs(t, wrapped, &detail)
			assert.Equal(t, test.status, detail.Status)
			assert.ErrorIs(t, wrapped, detail)
		})
	}
}

func TestError(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		err      *Error
		expected string
	}{
		"top-level detail": {
			err: forbiddenError(),
			expected: "API error: \n" + `{
	"type": "forbidden",
	"title": "Forbidden",
	"instance": "00000000-0000-0000-0000-000000000003",
	"status": 403,
	"detail": "User does not have DataStream read/write scope.",
	"problemId": "",
	"errors": null
}`,
		},
		"nested errors without status": {
			err: notFoundError(),
			expected: "API error: \n" + `{
	"type": "resource-not-found",
	"title": "Resource Not Found",
	"instance": "00000000-0000-0000-0000-000000000004",
	"status": 404,
	"detail": "",
	"problemId": "00000000-0000-0000-0000-000000000004",
	"errors": [
		{
			"type": "resource-not-found",
			"title": "Resource Not Found",
			"instance": "",
			"status": 0,
			"detail": "The stream (ID: 1) does not exist. Enter a valid stream ID.",
			"problemId": "00000000-0000-0000-0000-000000000005",
			"errors": null
		}
	]
}`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.expected, test.err.Error())
		})
	}
}

func TestError_IsComparesAllSetFields(t *testing.T) {
	t.Parallel()

	api := &Error{Type: "bad-request", Title: "Bad Request", Status: 400, Detail: "Stream does not exist.", Instance: "i-1", ProblemID: "p-1",
		Errors: []Error{{Type: "bad-request", Detail: "first"}, {Type: "bad-request", Detail: "second"}}}

	tests := map[string]struct {
		target *Error
		want   bool
	}{
		"only status":            {&Error{Status: 400}, true},
		"matching detail":        {&Error{Detail: "Stream does not exist."}, true},
		"different detail":       {&Error{Detail: "Another detail."}, false},
		"different instance":     {&Error{Instance: "i-2"}, false},
		"different problem ID":   {&Error{ProblemID: "p-2"}, false},
		"matching nested errors": {&Error{Errors: []Error{{Detail: "first"}, {Detail: "second"}}}, true},
		"different nested error": {&Error{Errors: []Error{{Detail: "first"}, {Detail: "other"}}}, false},
		"nested count differs":   {&Error{Errors: []Error{{Detail: "first"}}}, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, errors.Is(api, test.target))
		})
	}
}

func TestError_IsEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("typed nil target does not panic", func(t *testing.T) {
		t.Parallel()
		err := &Error{Status: http.StatusBadRequest}
		assert.NotPanics(t, func() { assert.False(t, errors.Is(err, (*Error)(nil))) })
	})

	for name, body := range map[string]string{
		"empty body":        "",
		"non-JSON body":     "<html>Service Unavailable</html>",
		"differently typed": `{"type": "other", "status": 503}`,
	} {
		t.Run("503 with "+name+" matches ErrServiceUnavailable", func(t *testing.T) {
			t.Parallel()
			sess, err := session.New(session.WithLog(log.NOPLogger()))
			require.NoError(t, err)
			res := Client(sess).(*ds).Error(&http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    mustRequest(t),
			})
			assert.ErrorIs(t, res, ErrServiceUnavailable)
		})
	}
}

func mustRequest(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
	require.NoError(t, err)
	return req
}
