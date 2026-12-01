package eaa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestApplicationDeployApplication tests the DeployApplication method
func TestApplicationDeployApplication(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		request          DeployApplicationRequest
		responseStatus   int
		responseBody     string
		expectedResponse *DeployApplicationResponse
		expectedError    error
		validationField  string
	}{
		"successful deployment": {
			request: DeployApplicationRequest{
				AppUUIDURL: "test-app-uuid-123",
				ContractID: "ctr_123",
				Body:       DeployApplicationBody{DeployNote: "custom deploy note"},
			},
			responseStatus:   http.StatusOK,
			responseBody:     `{"cmdid":"cmd_5f0c6a52-6b4e-4f0e-9d1f-2a7c3b8e9d10"}`,
			expectedResponse: &DeployApplicationResponse{CMDID: "cmd_5f0c6a52-6b4e-4f0e-9d1f-2a7c3b8e9d10"},
		},
		"application not ready to be deployed": {
			request: DeployApplicationRequest{
				AppUUIDURL: "test-app-uuid-123",
				Body:       DeployApplicationBody{DeployNote: "deploy note"},
			},
			responseStatus:   http.StatusOK,
			responseBody:     `{"uuid_url":"test-app-uuid-123","app_status":1}`,
			expectedResponse: &DeployApplicationResponse{},
		},
		"validation failure - missing AppUUIDURL": {
			request:         DeployApplicationRequest{Body: DeployApplicationBody{DeployNote: "some note"}},
			expectedError:   ErrDeployApplication,
			validationField: "AppUUIDURL",
		},
		"validation failure - missing DeployNote": {
			request:         DeployApplicationRequest{AppUUIDURL: "test-app-uuid-123"},
			expectedError:   ErrDeployApplication,
			validationField: "DeployNote",
		},
		"deployment fails with bad request": {
			request:        DeployApplicationRequest{AppUUIDURL: "invalid-app-uuid", Body: DeployApplicationBody{DeployNote: "deploy note"}},
			responseStatus: http.StatusBadRequest,
			responseBody: `{
				"type": "validation_error",
				"title": "Bad Request",
				"detail": "invalid deploy request"
			}`,
			expectedError: ErrDeployApplication,
		},
		"deployment fails with server error": {
			request:        DeployApplicationRequest{AppUUIDURL: "server-error-uuid", Body: DeployApplicationBody{DeployNote: "deploy note"}},
			responseStatus: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "backend failure"
			}`,
			expectedError: ErrDeployApplication,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+tc.request.AppUUIDURL+"/deploy", r.URL.Path)
				assert.Equal(t, tc.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")

				var requestBody map[string]string
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, tc.request.Body.DeployNote, requestBody["deploy_note"])

				w.WriteHeader(tc.responseStatus)
				mustWriteString(t, w, tc.responseBody)
			})
			defer server.Close()

			result, err := client.DeployApplication(context.Background(), tc.request)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.False(t, requestMade)
				return
			}

			if tc.expectedError != nil {
				requireRootError(t, err, tc.expectedError)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedResponse, result)
		})
	}
}

// TestApplicationDeleteApplication tests the DeleteApplication method
func TestApplicationDeleteApplication(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		request         DeleteApplicationRequest
		responseStatus  int
		responseBody    string
		expectedError   error
		validationField string
	}{
		"successful deletion": {
			request: DeleteApplicationRequest{
				AppUUIDURL: "test-app-uuid-123",
				ContractID: "ctr_123",
			},
			responseStatus: http.StatusNoContent,
		},
		"successful deletion with no content": {
			request:        DeleteApplicationRequest{AppUUIDURL: "test-app-uuid-456"},
			responseStatus: http.StatusNoContent,
		},
		"deletion with OK status returns error": {
			request:        DeleteApplicationRequest{AppUUIDURL: "test-app-uuid-789"},
			responseStatus: http.StatusOK,
			expectedError:  ErrDeleteApplication,
		},
		"validation failure": {
			request:         DeleteApplicationRequest{},
			expectedError:   ErrDeleteApplication,
			validationField: "AppUUIDURL",
		},
		"deletion fails with bad request": {
			request:        DeleteApplicationRequest{AppUUIDURL: "invalid-app-uuid"},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"validation_error","title":"Bad Request","detail":"invalid delete request"}`,
			expectedError:  ErrDeleteApplication,
		},
		"deletion fails with server error": {
			request:        DeleteApplicationRequest{AppUUIDURL: "server-error-uuid"},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrDeleteApplication,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+tc.request.AppUUIDURL, r.URL.Path)
				assert.Equal(t, tc.request.ContractID, r.URL.Query().Get("contractId"))

				w.WriteHeader(tc.responseStatus)
				mustWriteString(t, w, tc.responseBody)
			})
			defer server.Close()

			err := client.DeleteApplication(context.Background(), tc.request)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.False(t, requestMade)
				return
			}

			if tc.expectedError != nil {
				requireRootError(t, err, tc.expectedError)
				return
			}

			require.NoError(t, err)
		})
	}
}

// TestApplicationRevokeApplication tests the RevokeApplication method
func TestApplicationRevokeApplication(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		request          RevokeApplicationRequest
		responseStatus   int
		responseBody     string
		expectedResponse *RevokeApplicationResponse
		expectedError    error
		validationField  string
	}{
		"successful revoke": {
			request:        RevokeApplicationRequest{AppUUIDURL: "test-app-uuid-123", ContractID: "ctr_123"},
			responseStatus: http.StatusOK,
			responseBody:   `{"status": "Processing request app revoke"}`,
			expectedResponse: &RevokeApplicationResponse{
				Status: "Processing request app revoke",
			},
		},
		"validation failure - missing AppUUIDURL": {
			request:         RevokeApplicationRequest{},
			expectedError:   ErrRevokeApplication,
			validationField: "AppUUIDURL",
		},
		"revoke fails for an application that isn't deployed": {
			request:        RevokeApplicationRequest{AppUUIDURL: "not-deployed-uuid"},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"bad.request","title":"Bad Request","detail":"Cannot revoke an application that is not deployed."}`,
			expectedError:  ErrRevokeApplication,
		},
		"revoke fails with server error": {
			request:        RevokeApplicationRequest{AppUUIDURL: "server-error-uuid"},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrRevokeApplication,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+tc.request.AppUUIDURL+"/revoke", r.URL.Path)
				assert.Equal(t, tc.request.ContractID, r.URL.Query().Get("contractId"))

				w.WriteHeader(tc.responseStatus)
				mustWriteString(t, w, tc.responseBody)
			})
			defer server.Close()

			result, err := client.RevokeApplication(context.Background(), tc.request)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.False(t, requestMade)
				return
			}

			if tc.expectedError != nil {
				requireRootError(t, err, tc.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedResponse, result)
		})
	}
}
