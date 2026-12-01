package v4

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDs_ActivateStream(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request        ActivateStreamRequest
		responseStatus int
		responseBody   string
		expectedPath   string
		withError      func(*testing.T, error)
	}{
		"200 OK - empty body": {
			request:        ActivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusOK,
			expectedPath:   "/datastream-config-api/v4/streams/7050/activate",
		},
		"200 OK - response body is ignored": {
			request:        ActivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusOK,
			responseBody:   cdnStreamResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050/activate",
		},
		"400 - stream already active": {
			request:        ActivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050/activate",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrActivateStream, badRequestError())
			},
		},
		"404 - stream not found": {
			request:        ActivateStreamRequest{StreamID: 1},
			responseStatus: http.StatusNotFound,
			responseBody:   notFoundResponse,
			expectedPath:   "/datastream-config-api/v4/streams/1/activate",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrActivateStream, notFoundError())
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"unexpected 202 Accepted status": {
			request:        ActivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusAccepted,
			expectedPath:   "/datastream-config-api/v4/streams/7050/activate",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrActivateStream, &Error{
					Title:  "Failed to unmarshal error body. DataStream API failed. Check details for more information.",
					Status: http.StatusAccepted,
				})
			},
		},
		"validation error": {
			request: ActivateStreamRequest{},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrActivateStream, "StreamID: cannot be blank")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				body, err := io.ReadAll(r.Body)
				if !assert.NoError(t, err) {
					return
				}
				assert.Empty(t, body)
				w.WriteHeader(test.responseStatus)
				_, err = w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			err := client.ActivateStream(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestDs_DeactivateStream(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request        DeactivateStreamRequest
		responseStatus int
		responseBody   string
		expectedPath   string
		withError      func(*testing.T, error)
	}{
		"200 OK - empty body": {
			request:        DeactivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusOK,
			expectedPath:   "/datastream-config-api/v4/streams/7050/deactivate",
		},
		"400 - stream not active": {
			request:        DeactivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050/deactivate",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrDeactivateStream, badRequestError())
			},
		},
		"403 - forbidden": {
			request:        DeactivateStreamRequest{StreamID: 7050},
			responseStatus: http.StatusForbidden,
			responseBody:   forbiddenResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050/deactivate",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrDeactivateStream, forbiddenError())
				assert.ErrorIs(t, err, ErrForbidden)
			},
		},
		"validation error": {
			request: DeactivateStreamRequest{},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrDeactivateStream, "StreamID: cannot be blank")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				body, err := io.ReadAll(r.Body)
				if !assert.NoError(t, err) {
					return
				}
				assert.Empty(t, body)
				w.WriteHeader(test.responseStatus)
				_, err = w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			err := client.DeactivateStream(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestDs_ListActivationHistory(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          ListActivationHistoryRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListActivationHistoryResponse
		withError        func(*testing.T, error)
	}{
		"200 OK - all fields and missing fields": {
			request:        ListActivationHistoryRequest{StreamID: 7050},
			responseStatus: http.StatusOK,
			responseBody: `
{
	"data": [
		{
			"activationId": "7050-3",
			"streamId": 7050,
			"version": 3,
			"action": "activate",
			"status": "succeeded",
			"requestedBy": "creator",
			"requestedAt": "2026-07-01T10:00:00Z",
			"completedAt": "2026-07-01T10:05:00Z",
			"notes": "Initial activation."
		},
		{"streamId": 7050, "action": "deactivate", "status": "pending", "completedAt": null}
	]
}`,
			expectedPath: "/datastream-config-api/v4/streams/7050/activation-history",
			expectedResponse: &ListActivationHistoryResponse{Activations: []ActivationHistoryEntry{
				{
					ActivationID: new("7050-3"),
					StreamID:     new(int64(7050)),
					Version:      new(int64(3)),
					Action:       new("activate"),
					Status:       new("succeeded"),
					RequestedBy:  new("creator"),
					RequestedAt:  new(test.NewTimeFromString(t, "2026-07-01T10:00:00Z")),
					CompletedAt:  new(test.NewTimeFromString(t, "2026-07-01T10:05:00Z")),
					Notes:        new("Initial activation."),
				},
				{StreamID: new(int64(7050)), Action: new("deactivate"), Status: new("pending")},
			}},
		},
		"200 OK - empty history": {
			request:          ListActivationHistoryRequest{StreamID: 7050},
			responseStatus:   http.StatusOK,
			responseBody:     `{}`,
			expectedPath:     "/datastream-config-api/v4/streams/7050/activation-history",
			expectedResponse: &ListActivationHistoryResponse{},
		},
		"404 - stream not found": {
			request:        ListActivationHistoryRequest{StreamID: 1},
			responseStatus: http.StatusNotFound,
			responseBody:   notFoundResponse,
			expectedPath:   "/datastream-config-api/v4/streams/1/activation-history",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrListActivationHistory, notFoundError())
			},
		},
		"validation error": {
			request: ListActivationHistoryRequest{},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListActivationHistory, "StreamID: cannot be blank")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.ListActivationHistory(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}
