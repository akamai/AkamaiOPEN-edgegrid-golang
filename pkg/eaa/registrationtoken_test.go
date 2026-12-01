package eaa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegistrationTokenUnmarshalExpiresAt(t *testing.T) {
	t.Parallel()
	var token RegistrationToken

	err := json.Unmarshal([]byte(`{"expires_at":"2026-04-01T00:00:00Z"}`), &token)
	require.NoError(t, err)
	assert.True(t, token.ExpiresAt.Equal(time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)))
}

// TestGetRegistrationTokens tests ListRegistrationTokens
func TestGetRegistrationTokens(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		connectorPool  string
		contractID     string
		responseBody   string
		mockStatusCode int
		expectError    bool
		expectedResult *ListRegistrationTokensResponse
	}{
		"successful tokens retrieval": {
			connectorPool: "pool-uuid-123",
			responseBody: `{
				"objects": [
					{
						"uuid_url": "token-1",
						"name": "token1"
					},
					{
						"uuid_url": "token-2",
						"name": "token2"
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListRegistrationTokensResponse{
				Tokens: []RegistrationToken{{UUIDURL: "token-1", Name: "token1"}, {UUIDURL: "token-2", Name: "token2"}},
			},
		},
		"successful retrieval with contractId and rich fields": {
			connectorPool: "pool-123",
			contractID:    "ctr_123",
			responseBody: `{
				"objects": [
					{
						"uuid_url": "token-1",
						"name": "token-one",
						"connector_pool": "pool-123",
						"token_suffix": "abcd",
						"max_use": 3
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListRegistrationTokensResponse{
				Tokens: []RegistrationToken{{
					UUIDURL:       "token-1",
					Name:          "token-one",
					ConnectorPool: "pool-123",
					TokenSuffix:   "abcd",
					MaxUse:        3,
				}},
			},
		},
		"successful retrieval with all fields": {
			connectorPool: "pool-all",
			contractID:    "ctr_all",
			responseBody: `{
				"objects": [
					{
						"uuid_url": "token-full",
						"name": "full-token",
						"max_use": 10,
						"connector_pool": "pool-all",
						"agents": ["agent-1", "agent-2"],
						"expires_at": "2026-12-31T23:59:59Z",
						"image_url": "https://example.com/qr.png",
						"token": "tok-secret-123",
						"used_count": 3,
						"token_suffix": "xyz",
						"modified_at": "2026-06-01T00:00:00Z",
						"generate_embedded_img": true
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListRegistrationTokensResponse{
				Tokens: []RegistrationToken{{
					UUIDURL:             "token-full",
					Name:                "full-token",
					MaxUse:              10,
					ConnectorPool:       "pool-all",
					Agents:              []string{"agent-1", "agent-2"},
					ExpiresAt:           Timestamp{time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)},
					ImageURL:            "https://example.com/qr.png",
					Token:               "tok-secret-123",
					UsedCount:           3,
					TokenSuffix:         "xyz",
					ModifiedAt:          Timestamp{time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)},
					GenerateEmbeddedImg: true,
				}},
			},
		},
		"API returns error": {
			connectorPool:  "pool-uuid-123",
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
		},
		"API returns unauthorized": {
			connectorPool:  "pool-uuid-123",
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
		},
		"API returns forbidden": {
			connectorPool:  "pool-uuid-123",
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
		},
		"API returns not found": {
			connectorPool:  "pool-uuid-123",
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
		},
		"API returns server error": {
			connectorPool:  "pool-uuid-123",
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
		},
		"empty tokens list": {
			connectorPool:  "pool-uuid-123",
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListRegistrationTokensResponse{
				Tokens: []RegistrationToken{},
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				assert.Equal(t, "/crux/v3/mgmt-pop/registrationtokens", r.URL.Path)
				assert.Contains(t, r.URL.RawQuery, tc.connectorPool)
				if tc.contractID != "" {
					assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				}

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockStatusCode == http.StatusOK {
					mustWriteString(t, w, tc.responseBody)
				}
			})
			defer server.Close()

			params := ListRegistrationTokensRequest{
				ConnectorPoolUUID: tc.connectorPool,
				ContractID:        tc.contractID,
			}
			result, err := client.ListRegistrationTokens(context.Background(), params)

			if tc.expectError {
				require.Error(t, err)
				requireRootError(t, err, ErrGetRegistrationTokens)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResult, result)
			}
		})
	}

	t.Run("malformed JSON response", func(t *testing.T) {
		t.Parallel()
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			mustWriteString(t, w, `{"objects":`)
		})
		defer server.Close()

		resp, err := client.ListRegistrationTokens(context.Background(), ListRegistrationTokensRequest{ConnectorPoolUUID: "pool-123"})
		requireRootError(t, err, ErrGetRegistrationTokens)
		assert.Nil(t, resp)
	})

	t.Run("validation failure - empty ConnectorPoolUUID", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			requestMade = true
		})
		defer server.Close()

		resp, err := client.ListRegistrationTokens(context.Background(), ListRegistrationTokensRequest{})
		requireValidationError(t, err, ErrGetRegistrationTokens, "ConnectorPoolUUID")
		assert.Nil(t, resp)
		assert.False(t, requestMade)
	})
}

// TestDeleteRegistrationTokenByUUID tests DeleteRegistrationTokenByUUID
func TestDeleteRegistrationTokenByUUID(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		tokenUUID      string
		contractID     string
		mockStatusCode int
		expectError    bool
	}{
		"successful token deletion": {
			tokenUUID:      "token-uuid-123",
			mockStatusCode: http.StatusNoContent,
			expectError:    false,
		},
		"successful deletion with contractId": {
			tokenUUID:      "token-123",
			contractID:     "ctr_123",
			mockStatusCode: http.StatusNoContent,
			expectError:    false,
		},
		"deletion fails": {
			tokenUUID:      "token-uuid-789",
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
		},
		"token not found": {
			tokenUUID:      "nonexistent-uuid",
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
		},
		"deletion fails - unauthorized": {
			tokenUUID:      "token-uuid-123",
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
		},
		"deletion fails - forbidden": {
			tokenUUID:      "token-uuid-123",
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
		},
		"deletion fails - server error": {
			tokenUUID:      "token-uuid-123",
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DELETE", r.Method)
				assert.Contains(t, r.URL.Path, tc.tokenUUID)
				if tc.contractID != "" {
					assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				}

				w.WriteHeader(tc.mockStatusCode)
			})
			defer server.Close()

			params := DeleteRegistrationTokenByUUIDRequest{
				TokenUUID:  tc.tokenUUID,
				ContractID: tc.contractID,
			}
			err := client.DeleteRegistrationTokenByUUID(context.Background(), params)

			if tc.expectError {
				require.Error(t, err)
				requireRootError(t, err, ErrDeleteRegistrationToken)
			} else {
				assert.NoError(t, err)
			}
		})
	}

	t.Run("validation - empty token UUID", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			requestMade = true
		})
		defer server.Close()

		err := client.DeleteRegistrationTokenByUUID(context.Background(), DeleteRegistrationTokenByUUIDRequest{})
		requireValidationError(t, err, ErrDeleteRegistrationToken, "TokenUUID")
		assert.False(t, requestMade)
	})
}

// TestCreateRegistrationToken tests CreateRegistrationToken
func TestCreateRegistrationToken(t *testing.T) {
	t.Parallel()

	t.Run("successful creation with request body validation", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
			requestMade = true
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "/crux/v1/zt/registration-token", r.URL.Path)
			var body CreateRegistrationTokenRequest
			mustDecodeJSONBody(t, r, &body)
			assert.Equal(t, "bootstrap-token", body.Name)
			assert.Equal(t, int64(5), body.MaxUse)
			assert.Equal(t, "pool-123", body.ConnectorPool)
			assert.True(t, body.ExpiresAt.Equal(time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)))
			assert.True(t, body.GenerateEmbeddedImg)
			w.WriteHeader(http.StatusCreated)
			mustWriteString(t, w, `{
				"uuid_url": "token-123",
				"name": "bootstrap-token",
				"connector_pool": "pool-123",
				"token": "secret"
			}`)
		})
		defer server.Close()

		token, err := client.CreateRegistrationToken(context.Background(), CreateRegistrationTokenRequest{
			Name:                "bootstrap-token",
			MaxUse:              5,
			ExpiresAt:           Timestamp{time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)},
			ConnectorPool:       "pool-123",
			GenerateEmbeddedImg: true,
		})
		require.NoError(t, err)
		require.True(t, requestMade)
		assert.Equal(t, &CreateRegistrationTokenResponse{
			UUIDURL:       "token-123",
			Name:          "bootstrap-token",
			ConnectorPool: "pool-123",
			Token:         "secret",
		}, token)
	})

	t.Run("HTTP error cases", func(t *testing.T) {
		t.Parallel()
		httpErrorCases := map[string]struct {
			statusCode   int
			responseBody string
		}{
			"bad request": {
				statusCode:   http.StatusBadRequest,
				responseBody: `{"title":"Bad Request","detail":"invalid request"}`,
			},
			"unauthorized": {
				statusCode:   http.StatusUnauthorized,
				responseBody: `{"title":"Unauthorized","detail":"unauthorized"}`,
			},
			"forbidden": {
				statusCode:   http.StatusForbidden,
				responseBody: `{"title":"Forbidden","detail":"forbidden"}`,
			},
			"not found": {
				statusCode:   http.StatusNotFound,
				responseBody: `{"title":"Not Found","detail":"not found"}`,
			},
			"server error": {
				statusCode:   http.StatusInternalServerError,
				responseBody: `{"title":"Internal Server Error","detail":"backend failure"}`,
			},
			"malformed response body": {
				statusCode:   http.StatusCreated,
				responseBody: `{invalid`,
			},
		}

		for caseName, tc := range httpErrorCases {
			t.Run(caseName, func(t *testing.T) {
				t.Parallel()
				requestMade := false
				client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
					requestMade = true
					assert.Equal(t, http.MethodPost, r.Method)
					assert.Equal(t, "/crux/v1/zt/registration-token", r.URL.Path)
					var body CreateRegistrationTokenRequest
					mustDecodeJSONBody(t, r, &body)
					assert.Equal(t, "test-token", body.Name)
					assert.Equal(t, "pool-uuid-123", body.ConnectorPool)
					assert.False(t, body.ExpiresAt.IsZero())
					w.WriteHeader(tc.statusCode)
					mustWriteString(t, w, tc.responseBody)
				})
				defer server.Close()

				result, err := client.CreateRegistrationToken(context.Background(), CreateRegistrationTokenRequest{
					Name:          "test-token",
					ConnectorPool: "pool-uuid-123",
					ExpiresAt:     Timestamp{time.Now().AddDate(0, 0, 30)},
				})
				require.Error(t, err)
				requireRootError(t, err, ErrCreateRegistrationToken)
				assert.Nil(t, result)
				assert.True(t, requestMade)
			})
		}
	})

	t.Run("validation - name required", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			requestMade = true
		})
		defer server.Close()

		token, err := client.CreateRegistrationToken(context.Background(), CreateRegistrationTokenRequest{
			ConnectorPool: "pool-123",
			ExpiresAt:     Timestamp{time.Now().AddDate(0, 0, 30)},
		})
		requireValidationError(t, err, ErrCreateRegistrationToken, "Name")
		assert.Nil(t, token)
		assert.False(t, requestMade)
	})

	t.Run("validation - connector pool required", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			requestMade = true
		})
		defer server.Close()

		token, err := client.CreateRegistrationToken(context.Background(), CreateRegistrationTokenRequest{
			Name:      "test-token",
			ExpiresAt: Timestamp{time.Now().AddDate(0, 0, 30)},
		})
		requireValidationError(t, err, ErrCreateRegistrationToken, "ConnectorPool")
		assert.Nil(t, token)
		assert.False(t, requestMade)
	})

	t.Run("validation - expires at zero value", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			requestMade = true
		})
		defer server.Close()

		token, err := client.CreateRegistrationToken(context.Background(), CreateRegistrationTokenRequest{
			Name:          "test-token",
			ConnectorPool: "pool-123",
			// ExpiresAt intentionally left as zero value
		})
		requireValidationError(t, err, ErrCreateRegistrationToken, "ExpiresAt")
		assert.Nil(t, token)
		assert.False(t, requestMade)
	})

	t.Run("validation - all fields empty", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
			requestMade = true
		})
		defer server.Close()

		token, err := client.CreateRegistrationToken(context.Background(), CreateRegistrationTokenRequest{})
		requireValidationError(t, err, ErrCreateRegistrationToken, "Name")
		assert.Nil(t, token)
		assert.False(t, requestMade)
	})
}
