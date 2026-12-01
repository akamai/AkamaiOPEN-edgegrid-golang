package v4

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegrid"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/log"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockAPIClient(t *testing.T, mockServer *httptest.Server) DS {
	serverURL, err := url.Parse(mockServer.URL)
	require.NoError(t, err)
	certPool := x509.NewCertPool()
	certPool.AddCert(mockServer.Certificate())
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs: certPool,
			},
		},
	}

	s, err := session.New(
		session.WithClient(httpClient),
		session.WithSigner(&edgegrid.Config{Host: serverURL.Host}),
		// The error parser logs the responses it can't decode; the tests that send them would be noisy.
		session.WithLog(log.NOPLogger()),
	)
	require.NoError(t, err)
	return Client(s)
}

func TestClient(t *testing.T) {
	t.Parallel()
	sess, err := session.New()
	require.NoError(t, err)
	tests := map[string]struct {
		options  []Option
		expected *ds
	}{
		"no options provided, return default": {
			options: nil,
			expected: &ds{
				Session: sess,
			},
		},
		"option provided, overwrite session": {
			options: []Option{func(c *ds) {
				c.Session = nil
			}},
			expected: &ds{
				Session: nil,
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := Client(sess, test.options...)
			assert.Equal(t, test.expected, res)
		})
	}
}

// TestDs_RequestFailures checks that every method wraps transport failures and context cancellation with its
// own sentinel error.
func TestDs_RequestFailures(t *testing.T) {
	t.Parallel()

	s3 := S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"}
	cdnBody := CreateStreamBody{
		StreamType:  StreamTypeCDN,
		Name:        "stream",
		Destination: s3,
		Fields:      map[string][]int64{"general": {1000}},
		Objects:     []StreamObject{StreamObjectProperty{PropertyID: 1}},
	}

	tests := map[string]struct {
		call      func(context.Context, DS) error
		methodErr error
	}{
		"ListStreams": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListStreams(ctx, ListStreamsRequest{StreamType: StreamTypeCDN})
				return err
			},
			methodErr: ErrListStreams,
		},
		"CreateStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.CreateStream(ctx, CreateStreamRequest{Body: cdnBody})
				return err
			},
			methodErr: ErrCreateStream,
		},
		"GetStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.GetStream(ctx, GetStreamRequest{StreamID: 1})
				return err
			},
			methodErr: ErrGetStream,
		},
		"ReplaceStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ReplaceStream(ctx, ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "stream", Destination: s3}})
				return err
			},
			methodErr: ErrReplaceStream,
		},
		"PatchStream": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.PatchStream(ctx, PatchStreamRequest{StreamID: 1, Body: PatchStreamBody{StreamType: StreamTypeCDN, Name: "stream"}})
				return err
			},
			methodErr: ErrPatchStream,
		},
		"DeleteStream": {
			call: func(ctx context.Context, c DS) error {
				return c.DeleteStream(ctx, DeleteStreamRequest{StreamID: 1})
			},
			methodErr: ErrDeleteStream,
		},
		"ActivateStream": {
			call: func(ctx context.Context, c DS) error {
				return c.ActivateStream(ctx, ActivateStreamRequest{StreamID: 1})
			},
			methodErr: ErrActivateStream,
		},
		"DeactivateStream": {
			call: func(ctx context.Context, c DS) error {
				return c.DeactivateStream(ctx, DeactivateStreamRequest{StreamID: 1})
			},
			methodErr: ErrDeactivateStream,
		},
		"ListActivationHistory": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListActivationHistory(ctx, ListActivationHistoryRequest{StreamID: 1})
				return err
			},
			methodErr: ErrListActivationHistory,
		},
		"ListFields": {
			call: func(ctx context.Context, c DS) error {
				_, err := c.ListFields(ctx, ListFieldsRequest{StreamType: StreamTypeCDN})
				return err
			},
			methodErr: ErrListFields,
		},
	}

	for name, test := range tests {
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
			assert.Contains(t, err.Error(), "request failed")
		})
		t.Run(name+" - connection closed", func(t *testing.T) {
			t.Parallel()
			// The server stays bound and aborts the connection, so the request can't reach another test's server
			// on a released port.
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic(http.ErrAbortHandler)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)

			err := test.call(context.Background(), client)
			require.Error(t, err)
			assert.ErrorIs(t, err, test.methodErr)
			assert.Contains(t, err.Error(), "request failed")
			var apiErr *Error
			assert.False(t, errors.As(err, &apiErr), "transport failure must not be reported as an API error")
		})
	}
}
