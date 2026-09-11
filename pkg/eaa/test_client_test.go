package eaa

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegrid"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/stretchr/testify/require"
)

func mustEncodeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	require.NoError(t, json.NewEncoder(w).Encode(value))
}

func mustWriteBytes(t *testing.T, w http.ResponseWriter, body []byte) {
	t.Helper()
	_, err := w.Write(body)
	require.NoError(t, err)
}

func mustWriteString(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	mustWriteBytes(t, w, []byte(body))
}

func mustDecodeJSONBody(t *testing.T, r *http.Request, target any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(r.Body).Decode(target))
}

func requireRootError(t *testing.T, err error, target error) {
	t.Helper()
	require.Error(t, err)
	require.ErrorIs(t, err, target)
}

func requireValidationError(t *testing.T, err error, target error, field string) {
	t.Helper()
	requireRootError(t, err, target)
	require.ErrorIs(t, err, ErrStructValidation)
	if field != "" {
		require.ErrorContains(t, err, field)
	}
}

func mockAPIClient(t *testing.T, handler http.HandlerFunc) (EAA, *httptest.Server) {
	server := httptest.NewTLSServer(handler)
	serverURL, err := url.Parse(server.URL)
	require.NoError(t, err)

	certPool := x509.NewCertPool()
	certPool.AddCert(server.Certificate())

	sess, err := session.New(
		session.WithClient(&http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{RootCAs: certPool},
			},
		}),
		session.WithSigner(&edgegrid.Config{Host: serverURL.Host}),
	)
	require.NoError(t, err)

	return Client(sess), server
}
