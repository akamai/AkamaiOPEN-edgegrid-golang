package v4

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// apiCall is one DS method called with a valid request, returning only its error.
type apiCall struct {
	method         string
	path           string
	methodErr      error
	returnsPayload bool
	// operatesOnStream is set for the operations on an existing stream, whose 404 errors match ErrNotFound.
	operatesOnStream bool
	call             func(context.Context, DS) error
}

func apiCalls() []apiCall {
	body := CreateStreamBody{
		StreamType:  StreamTypeCDN,
		Name:        "stream",
		Destination: S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"},
		Fields:      map[string][]int64{"general": {1000}},
		Objects:     []StreamObject{StreamObjectProperty{PropertyID: 1}},
	}
	return []apiCall{
		{
			method: http.MethodGet, path: "/datastream-config-api/v4/streams?streamType=cdn", methodErr: ErrListStreams, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListStreams(ctx, ListStreamsRequest{StreamType: StreamTypeCDN})
				return err
			},
		},
		{
			method: http.MethodPost, path: "/datastream-config-api/v4/streams", methodErr: ErrCreateStream, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.CreateStream(ctx, CreateStreamRequest{Body: body})
				return err
			},
		},
		{
			method: http.MethodGet, path: "/datastream-config-api/v4/streams/7050", methodErr: ErrGetStream, operatesOnStream: true, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetStream(ctx, GetStreamRequest{StreamID: 7050})
				return err
			},
		},
		{
			method: http.MethodPut, path: "/datastream-config-api/v4/streams/7050", methodErr: ErrReplaceStream, operatesOnStream: true, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.ReplaceStream(ctx, ReplaceStreamRequest{StreamID: 7050, Body: ReplaceStreamBody{
					StreamType: body.StreamType, Name: body.Name, Destination: body.Destination, Objects: body.Objects,
				}})
				return err
			},
		},
		{
			method: http.MethodPatch, path: "/datastream-config-api/v4/streams/7050", methodErr: ErrPatchStream, operatesOnStream: true, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.PatchStream(ctx, PatchStreamRequest{StreamID: 7050, Body: PatchStreamBody{StreamType: body.StreamType, Name: body.Name}})
				return err
			},
		},
		{
			method: http.MethodDelete, path: "/datastream-config-api/v4/streams/7050", methodErr: ErrDeleteStream, operatesOnStream: true,
			call: func(ctx context.Context, c DS) error {
				return c.DeleteStream(ctx, DeleteStreamRequest{StreamID: 7050})
			},
		},
		{
			method: http.MethodPost, path: "/datastream-config-api/v4/streams/7050/activate", methodErr: ErrActivateStream, operatesOnStream: true,
			call: func(ctx context.Context, c DS) error {
				return c.ActivateStream(ctx, ActivateStreamRequest{StreamID: 7050})
			},
		},
		{
			method: http.MethodPost, path: "/datastream-config-api/v4/streams/7050/deactivate", methodErr: ErrDeactivateStream, operatesOnStream: true,
			call: func(ctx context.Context, c DS) error {
				return c.DeactivateStream(ctx, DeactivateStreamRequest{StreamID: 7050})
			},
		},
		{
			method: http.MethodGet, path: "/datastream-config-api/v4/streams/7050/activation-history", methodErr: ErrListActivationHistory, operatesOnStream: true, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListActivationHistory(ctx, ListActivationHistoryRequest{StreamID: 7050})
				return err
			},
		},
		{
			method: http.MethodGet, path: "/datastream-config-api/v4/fields?streamType=cdn", methodErr: ErrListFields, returnsPayload: true,
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListFields(ctx, ListFieldsRequest{StreamType: StreamTypeCDN})
				return err
			},
		},
	}
}

// serve answers every request with the given status and body and returns the client, the request counter, a function that
// returns the last request, and the function that closes the server, which the caller defers.
func serve(t *testing.T, status int, responseBody string) (DS, *atomic.Int32, func() http.Request, func()) {
	t.Helper()
	var (
		count atomic.Int32
		mu    sync.Mutex
		last  http.Request
	)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		last = *r
		mu.Unlock()
		count.Add(1)
		w.WriteHeader(status)
		_, err := w.Write([]byte(responseBody))
		assert.NoError(t, err)
	}))
	lastRequest := func() http.Request {
		mu.Lock()
		defer mu.Unlock()
		return last
	}
	return mockAPIClient(t, server), &count, lastRequest, server.Close
}

// TestDs_MethodsSendTheDocumentedRequest checks the HTTP method and URL of every method.
func TestDs_MethodsSendTheDocumentedRequest(t *testing.T) {
	t.Parallel()

	for _, tc := range apiCalls() {
		t.Run(tc.methodErr.Error(), func(t *testing.T) {
			t.Parallel()
			// A 404 problem response ends the call, which is enough to observe the request that was sent.
			client, count, last, closeServer := serve(t, http.StatusNotFound, `{"type":"resource-not-found","title":"Not Found","status":404}`)
			defer closeServer()

			err := tc.call(context.Background(), client)

			assertAPIError(t, err, tc.methodErr, &Error{Type: "resource-not-found", Title: "Not Found", Status: http.StatusNotFound})
			// Only the operations on an existing stream report a 404 as a missing stream.
			assert.Equal(t, tc.operatesOnStream, errors.Is(err, ErrNotFound))
			require.Equal(t, int32(1), count.Load())
			request := last()
			assert.Equal(t, tc.method, request.Method)
			assert.Equal(t, tc.path, request.URL.String())
		})
	}
}

// TestDs_MalformedSuccessBody checks that a success status with a body that isn't valid JSON fails every method
// that decodes a payload, and is not reported as a success.
func TestDs_MalformedSuccessBody(t *testing.T) {
	t.Parallel()

	for _, tc := range apiCalls() {
		if !tc.returnsPayload {
			continue
		}
		t.Run(tc.methodErr.Error(), func(t *testing.T) {
			t.Parallel()
			status := http.StatusOK
			if tc.methodErr == ErrCreateStream {
				status = http.StatusCreated
			}
			client, count, _, closeServer := serve(t, status, `<html>not json</html>`)
			defer closeServer()

			err := tc.call(context.Background(), client)

			require.Error(t, err)
			assert.ErrorIs(t, err, tc.methodErr)
			assert.Contains(t, err.Error(), "request failed")
			assert.Equal(t, int32(1), count.Load(), "a malformed body must not be retried by the client")
		})
	}
}

// TestDs_ErrorStatuses checks, for every method, how authorization failures, server errors and gateway errors with
// a body that isn't a problem document are reported.
func TestDs_ErrorStatuses(t *testing.T) {
	t.Parallel()

	statuses := map[string]struct {
		status   int
		body     string
		expected *Error
		is       error
	}{
		"401 problem document": {
			status:   http.StatusUnauthorized,
			body:     `{"type":"https://problems.example/unauthorized","title":"Unauthorized","status":401,"detail":"invalid credentials"}`,
			expected: &Error{Type: "https://problems.example/unauthorized", Title: "Unauthorized", Status: http.StatusUnauthorized, Detail: "invalid credentials"},
		},
		"403 problem document": {
			status:   http.StatusForbidden,
			body:     `{"type":"forbidden","title":"Forbidden","status":403,"detail":"no access to the stream"}`,
			expected: &Error{Type: "forbidden", Title: "Forbidden", Status: http.StatusForbidden, Detail: "no access to the stream"},
			is:       ErrForbidden,
		},
		"500 problem document": {
			status:   http.StatusInternalServerError,
			body:     `{"title":"Internal Server Error","status":500,"detail":"unexpected failure"}`,
			expected: &Error{Title: "Internal Server Error", Status: http.StatusInternalServerError, Detail: "unexpected failure"},
		},
		"503 problem document": {
			status:   http.StatusServiceUnavailable,
			body:     `{"type":"service-unavailable","title":"Service Unavailable","status":503,"detail":"not enabled on this host"}`,
			expected: &Error{Type: "service-unavailable", Title: "Service Unavailable", Status: http.StatusServiceUnavailable, Detail: "not enabled on this host"},
			is:       ErrServiceUnavailable,
		},
		"502 gateway error without JSON": {
			status: http.StatusBadGateway,
			body:   `<html>Bad Gateway</html>`,
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Detail: "<html>Bad Gateway</html>",
				Status: http.StatusBadGateway,
			},
		},
		"500 with an empty body": {
			status: http.StatusInternalServerError,
			body:   ``,
			expected: &Error{
				Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
				Status: http.StatusInternalServerError,
			},
		},
	}

	for statusName, status := range statuses {
		for _, tc := range apiCalls() {
			t.Run(statusName+"/"+tc.methodErr.Error(), func(t *testing.T) {
				t.Parallel()
				client, count, _, closeServer := serve(t, status.status, status.body)
				defer closeServer()

				err := tc.call(context.Background(), client)

				assertAPIError(t, err, tc.methodErr, status.expected)
				if status.is != nil {
					assert.ErrorIs(t, err, status.is)
				}
				assert.Equal(t, int32(1), count.Load(), "an error response must not be retried by the client")
			})
		}
	}
}
