package datastream

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// environmentConfigsPresentCases are the values of `environmentConfigsPresent` in a response, and the field each one
// is read as.
var environmentConfigsPresentCases = map[string]struct {
	body     string
	expected *bool
}{
	"stream that also monitors environments": {body: `{"streamId": 1, "environmentConfigsPresent": true}`, expected: ptr.To(true)},
	"stream without environments":            {body: `{"streamId": 1, "environmentConfigsPresent": false}`, expected: ptr.To(false)},
	"flag not returned":                      {body: `{"streamId": 1}`},
	"flag returned as null":                  {body: `{"streamId": 1, "environmentConfigsPresent": null}`},
}

func TestDetailedStreamVersion_JSONEnvironmentConfigsPresent(t *testing.T) {
	t.Parallel()

	for name, test := range environmentConfigsPresentCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got DetailedStreamVersion
			require.NoError(t, json.Unmarshal([]byte(test.body), &got))
			assert.Equal(t, test.expected, got.EnvironmentConfigsPresent)
		})
	}
}

func TestStreamDetails_JSONEnvironmentConfigsPresent(t *testing.T) {
	t.Parallel()

	for name, test := range environmentConfigsPresentCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got StreamDetails
			require.NoError(t, json.Unmarshal([]byte(test.body), &got))
			assert.Equal(t, test.expected, got.EnvironmentConfigsPresent)
		})
	}
}

// TestDs_GetStream_EnvironmentConfigsPresent checks that GetStream returns the flag of a stream that monitors both
// properties and environments, whose environments the API leaves out.
func TestDs_GetStream_EnvironmentConfigsPresent(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response string
		expected *bool
	}{
		"properties and environments": {
			response: `{"streamId": 1, "properties": [{"propertyId": 1234, "propertyName": "p"}], "environmentConfigsPresent": true, "integrationType": "HYBRID"}`,
			expected: ptr.To(true),
		},
		"properties only": {
			response: `{"streamId": 1, "properties": [{"propertyId": 1234, "propertyName": "p"}], "environmentConfigsPresent": false}`,
			expected: ptr.To(false),
		},
		"older API without the flag": {response: `{"streamId": 1, "properties": [{"propertyId": 1234, "propertyName": "p"}]}`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/datastream-config-api/v3/log/cdn/streams/1", r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(http.StatusOK)
				_, err := w.Write([]byte(test.response))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			got, err := mockAPIClient(t, mockServer).GetStream(context.Background(), GetStreamRequest{LogType: LogTypeCDN, StreamID: 1})
			require.NoError(t, err)
			assert.Equal(t, test.expected, got.EnvironmentConfigsPresent)
			require.Len(t, got.Properties, 1)
		})
	}
}

// TestDs_ListStreams_EnvironmentConfigsPresent checks that ListStreams returns the flag of every stream.
func TestDs_ListStreams_EnvironmentConfigsPresent(t *testing.T) {
	t.Parallel()

	mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`[{"streamId": 1, "environmentConfigsPresent": true}, {"streamId": 2, "environmentConfigsPresent": false}, {"streamId": 3}]`))
		assert.NoError(t, err)
	}))
	defer mockServer.Close()

	got, err := mockAPIClient(t, mockServer).ListStreams(context.Background(), ListStreamsRequest{LogType: LogTypeCDN})
	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, ptr.To(true), got[0].EnvironmentConfigsPresent)
	assert.Equal(t, ptr.To(false), got[1].EnvironmentConfigsPresent)
	assert.Nil(t, got[2].EnvironmentConfigsPresent)
}

// TestDs_RequestFailureKeepsTheCause checks that the error of a request that fails before the API answers, such as an
// aborted connection or a cancelled context, wraps the cause next to the error of the method, so that callers can
// match both.
func TestDs_RequestFailureKeepsTheCause(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		call      func(context.Context, DS) error
		methodErr error
	}{
		"ListStreams": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListStreams(ctx, ListStreamsRequest{LogType: LogTypeCDN})
				return err
			},
			methodErr: ErrListStreams,
		},
		"CreateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.CreateStream(ctx, validCDNCreateStreamRequest())
				return err
			},
			methodErr: ErrCreateStream,
		},
		"GetStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetStream(ctx, GetStreamRequest{LogType: LogTypeCDN, StreamID: 1})
				return err
			},
			methodErr: ErrGetStream,
		},
		"UpdateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.UpdateStream(ctx, validCDNUpdateStreamRequest())
				return err
			},
			methodErr: ErrUpdateStream,
		},
		"DeleteStream": {
			call: func(ctx context.Context, c DS) error {
				return c.DeleteStream(ctx, DeleteStreamRequest{LogType: LogTypeCDN, StreamID: 1})
			},
			methodErr: ErrDeleteStream,
		},
		"ActivateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ActivateStream(ctx, ActivateStreamRequest{LogType: LogTypeCDN, StreamID: 1})
				return err
			},
			methodErr: ErrActivateStream,
		},
		"DeactivateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.DeactivateStream(ctx, DeactivateStreamRequest{LogType: LogTypeCDN, StreamID: 1})
				return err
			},
			methodErr: ErrDeactivateStream,
		},
		"GetActivationHistory": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetActivationHistory(ctx, GetActivationHistoryRequest{LogType: LogTypeCDN, StreamID: 1})
				return err
			},
			methodErr: ErrGetActivationHistory,
		},
	}
	for name, test := range tests {
		t.Run(name+" - connection aborted", func(t *testing.T) {
			t.Parallel()
			// Each subtest has its own server and client, because session.Exec updates the client's redirect policy.
			// The server stays bound and aborts the connection, so the request can't reach another test's server
			// on a released port.
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic(http.ErrAbortHandler)
			}))
			defer mockServer.Close()

			err := test.call(context.Background(), mockAPIClient(t, mockServer))
			require.Error(t, err)
			assert.ErrorIs(t, err, test.methodErr)
			var urlErr *url.Error
			assert.ErrorAs(t, err, &urlErr, "the cause of the failed request is kept: %v", err)
			var apiErr *Error
			assert.False(t, errors.As(err, &apiErr), "a transport failure must not be reported as an API error")
			assert.Contains(t, err.Error(), "request failed: ")
		})
		t.Run(name+" - cancelled context", func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			defer mockServer.Close()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			err := test.call(ctx, mockAPIClient(t, mockServer))
			require.Error(t, err)
			assert.ErrorIs(t, err, test.methodErr)
			assert.ErrorIs(t, err, context.Canceled)
			assert.Contains(t, err.Error(), "request failed: ")
		})
	}
}
