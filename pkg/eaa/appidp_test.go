package eaa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssignAppIDP(t *testing.T) {
	t.Parallel()

	// The request asks for the expanded response, which has the application and identity provider as objects.
	expectedResponse := AssignAppIDPResponse{
		App:       AssignAppIDPApp{AppUUIDURL: "test-app-123", Name: "Salesforce-QA"},
		EnableMFA: "inherit",
		IDP:       AssignAppIDPIDP{IDPUUIDURL: "idp-uuid-123", Name: "SecPerimeter-SALM-IDP"},
		Resource:  "appidp",
		ResourceURI: AssignAppIDPResourceURI{
			Apps: "/api/v1/apps/test-app-123",
			Href: "/api/v1/appidp/CVxouRl2RlCLUFuMylSg8g",
			IDP:  "/api/v1/idp/idp-uuid-123",
		},
		UUIDURL: "CVxouRl2RlCLUFuMylSg8g",
	}

	testCases := map[string]struct {
		params           AssignAppIDPRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse *AssignAppIDPResponse
		validationField  string
	}{
		"successful IDP assignment": {
			params: AssignAppIDPRequest{
				Body:       AssignAppIDPBody{App: "test-app-123", IDP: "idp-uuid-123"},
				ContractID: "ctr_123",
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"app":{"app_uuid_url":"test-app-123","name":"Salesforce-QA"},"enable_mfa":"inherit","idp":{"idp_uuid_url":"idp-uuid-123","name":"SecPerimeter-SALM-IDP"},"resource":"appidp","resource_uri":{"apps":"/api/v1/apps/test-app-123","href":"/api/v1/appidp/CVxouRl2RlCLUFuMylSg8g","idp":"/api/v1/idp/idp-uuid-123"},"uuid_url":"CVxouRl2RlCLUFuMylSg8g"}`,
			expectedResponse: &expectedResponse,
		},
		"empty app UUID": {
			params:          AssignAppIDPRequest{Body: AssignAppIDPBody{IDP: "idp-uuid-123"}},
			expectError:     true,
			expectedError:   ErrAssignAppIDP,
			validationField: "Body.App",
		},
		"empty IDP UUID": {
			params:          AssignAppIDPRequest{Body: AssignAppIDPBody{App: "test-app-123"}},
			expectError:     true,
			expectedError:   ErrAssignAppIDP,
			validationField: "Body.IDP",
		},
		"IDP assignment fails with bad request": {
			params: AssignAppIDPRequest{
				Body: AssignAppIDPBody{App: "test-app-error", IDP: "idp-uuid-error"},
			},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrAssignAppIDP,
		},
		"IDP assignment fails with server error": {
			params: AssignAppIDPRequest{
				Body: AssignAppIDPBody{App: "test-app-server-error", IDP: "idp-uuid-123"},
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrAssignAppIDP,
		},
		"IDP assignment fails with not found": {
			params: AssignAppIDPRequest{
				Body: AssignAppIDPBody{App: "test-app-notfound", IDP: "idp-uuid-123"},
			},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrAssignAppIDP,
		},
		"IDP assignment fails with unauthorized": {
			params: AssignAppIDPRequest{
				Body: AssignAppIDPBody{App: "test-app-unauthorized", IDP: "idp-uuid-123"},
			},
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
			expectedError:  ErrAssignAppIDP,
		},
		"IDP assignment fails with forbidden": {
			params: AssignAppIDPRequest{
				Body: AssignAppIDPBody{App: "test-app-forbidden", IDP: "idp-uuid-123"},
			},
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
			expectedError:  ErrAssignAppIDP,
		},
		"malformed JSON response": {
			params: AssignAppIDPRequest{
				Body: AssignAppIDPBody{App: "test-app-123", IDP: "idp-uuid-123"},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `invalid json{`,
			expectError:      true,
			expectedError:    ErrAssignAppIDP,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/appidp", r.URL.Path)
				assert.Equal(t, tc.params.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, "true", r.URL.Query().Get("expand"))

				var reqBody AssignAppIDPBody
				err := json.NewDecoder(r.Body).Decode(&reqBody)
				require.NoError(t, err)
				assert.Equal(t, tc.params.Body, reqBody)

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockResponseBody != "" {
					_, err := w.Write([]byte(tc.mockResponseBody))
					require.NoError(t, err)
				}
			})
			defer server.Close()

			result, err := client.AssignAppIDP(context.Background(), tc.params)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.False(t, requestMade)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResponse, result)
			}
			if !tc.expectError {
				assert.True(t, requestMade)
			}
		})
	}
}

func TestBulkUnAssignAppIDP(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		params          BulkUnAssignAppIDPRequest
		mockStatusCode  int
		mockBody        string
		expectError     bool
		expectedError   error
		validationField string
	}{
		"successful bulk IDP unassignment": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-1", "idp-uuid-2", "idp-uuid-3"}}, ContractID: "ctr_123"},
			mockStatusCode: http.StatusOK,
			mockBody:       `{"message": "Successful"}`,
		},
		"successful single IDP via bulk": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-1"}}},
			mockStatusCode: http.StatusOK,
			mockBody:       `{"message": "Successful"}`,
		},
		"empty AppIDPUUIDURLs": {
			params:          BulkUnAssignAppIDPRequest{},
			expectError:     true,
			expectedError:   ErrBulkUnAssignAppIDP,
			validationField: "Body.AppIDPUUIDURLs",
		},
		"fails with bad request": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-bad"}}},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrBulkUnAssignAppIDP,
		},
		"fails with server error": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-1"}}},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrBulkUnAssignAppIDP,
		},
		"fails with not found": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-missing"}}},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrBulkUnAssignAppIDP,
		},
		"fails with unauthorized": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-1"}}},
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
			expectedError:  ErrBulkUnAssignAppIDP,
		},
		"fails with forbidden": {
			params:         BulkUnAssignAppIDPRequest{Body: BulkUnAssignAppIDPBody{AppIDPUUIDURLs: []string{"idp-uuid-1"}}},
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
			expectedError:  ErrBulkUnAssignAppIDP,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/appidp", r.URL.Path)
				assert.Equal(t, tc.params.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, "DELETE", r.URL.Query().Get("method"))

				var reqBody BulkUnAssignAppIDPBody
				err := json.NewDecoder(r.Body).Decode(&reqBody)
				require.NoError(t, err)
				assert.Equal(t, tc.params.Body, reqBody)

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockBody != "" {
					mustWriteString(t, w, tc.mockBody)
				}
			})
			defer server.Close()

			err := client.BulkUnAssignAppIDP(context.Background(), tc.params)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.False(t, requestMade)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
			} else {
				assert.NoError(t, err)
				assert.True(t, requestMade)
			}
		})
	}
}
