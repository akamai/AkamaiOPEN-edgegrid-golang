package eaa

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTLSCipherSuites(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          GetTLSCipherSuitesRequest
		responseStatus   int
		responseBody     string
		expectedResponse *GetTLSCipherSuitesResponse
		expectedError    error
	}{
		"200 OK": {
			request: GetTLSCipherSuitesRequest{
				AppUUIDURL: "app-uuid-123",
				ContractID: "ctr_123",
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"tls_suite_name": "Custom",
				"tls_cipher_suite": {
					"TLS_AES_256_GCM_SHA384": {
						"default": true,
						"selected": true,
						"ssl_cipher": "TLS_AES_256_GCM_SHA384",
						"ssl_protocols": "TLSv1.3",
						"weak_cipher": false
					},
					"TLS_CHACHA20_POLY1305_SHA256": {
						"default": false,
						"selected": true,
						"ssl_cipher": "TLS_CHACHA20_POLY1305_SHA256",
						"ssl_protocols": "TLSv1.3",
						"weak_cipher": false
					}
				}
			}`,
			expectedResponse: &GetTLSCipherSuitesResponse{
				TLSSuiteName: "Custom",
				TLSCipherSuite: map[string]TLSCipherSuite{
					"TLS_AES_256_GCM_SHA384": {
						Default:      true,
						Selected:     true,
						SSLCipher:    "TLS_AES_256_GCM_SHA384",
						SSLProtocols: "TLSv1.3",
						WeakCipher:   false,
					},
					"TLS_CHACHA20_POLY1305_SHA256": {
						Default:      false,
						Selected:     true,
						SSLCipher:    "TLS_CHACHA20_POLY1305_SHA256",
						SSLProtocols: "TLSv1.3",
						WeakCipher:   false,
					},
				},
			},
		},
		"200 malformed JSON": {
			request:        GetTLSCipherSuitesRequest{AppUUIDURL: "app-uuid-123"},
			responseStatus: http.StatusOK,
			responseBody:   `{"tls_suite_name":`,
			expectedError:  ErrGetTLSCipherSuites,
		},
		"400 bad request": {
			request:        GetTLSCipherSuitesRequest{AppUUIDURL: "app-uuid-bad"},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"title":"Bad Request","detail":"invalid request parameters"}`,
			expectedError:  ErrGetTLSCipherSuites,
		},
		"401 unauthorized": {
			request:        GetTLSCipherSuitesRequest{AppUUIDURL: "app-uuid-unauth"},
			responseStatus: http.StatusUnauthorized,
			responseBody:   `{"title":"Unauthorized","detail":"authentication required"}`,
			expectedError:  ErrGetTLSCipherSuites,
		},
		"403 forbidden": {
			request:        GetTLSCipherSuitesRequest{AppUUIDURL: "app-uuid-forbidden"},
			responseStatus: http.StatusForbidden,
			responseBody:   `{"title":"Forbidden","detail":"insufficient permissions"}`,
			expectedError:  ErrGetTLSCipherSuites,
		},
		"404 not found": {
			request:        GetTLSCipherSuitesRequest{AppUUIDURL: "app-uuid-missing"},
			responseStatus: http.StatusNotFound,
			responseBody:   `{"title":"Not Found","detail":"application not found"}`,
			expectedError:  ErrGetTLSCipherSuites,
		},
		"500 internal server error": {
			request:        GetTLSCipherSuitesRequest{AppUUIDURL: "app-uuid-error"},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrGetTLSCipherSuites,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, fmt.Sprintf("/crux/v1/mgmt-pop/apps/%s/tls-suite", test.request.AppUUIDURL), r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.GetTLSCipherSuites(context.Background(), test.request)

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestGetTLSCipherSuites_Validate(t *testing.T) {
	t.Parallel()
	requestMade := false
	client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
		requestMade = true
	})
	defer server.Close()

	result, err := client.GetTLSCipherSuites(context.Background(), GetTLSCipherSuitesRequest{})

	requireValidationError(t, err, ErrGetTLSCipherSuites, "AppUUIDURL")
	assert.Nil(t, result)
	assert.False(t, requestMade)
}
