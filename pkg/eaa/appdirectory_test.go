package eaa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssignIDPDirectory(t *testing.T) {
	t.Parallel()

	expectedResponse := AssignIDPDirectoryResponse{
		App: AssignIDPDirectoryApp{
			AppUUIDURL: "test-app-123",
			Name:       "SaaS App",
		},
		Directory: AssignIDPDirectoryDirectory{
			DirectoryUUIDURL: "dir-uuid-123",
			Name:             "Cloud Directory",
		},
		EnableMFA: "inherit",
		Resource:  "appdirectories",
		ResourceURI: AssignIDPDirectoryResourceURI{
			Apps:        "/api/v1/apps/test-app-123",
			Directories: "/api/v1/directories/dir-uuid-123",
			Href:        "/api/v1/appdirectories/flaeNl3wRfmjzvUBUVJsgw",
		},
		UUIDURL: "flaeNl3wRfmjzvUBUVJsgw",
	}

	expectedResponseNilMFA := AssignIDPDirectoryResponse{
		App: AssignIDPDirectoryApp{
			AppUUIDURL: "test-app-456",
			Name:       "SaaS App",
		},
		Directory: AssignIDPDirectoryDirectory{
			DirectoryUUIDURL: "dir-uuid-456",
			Name:             "Cloud Directory",
		},
		EnableMFA: "inherit",
		Resource:  "appdirectories",
		ResourceURI: AssignIDPDirectoryResourceURI{
			Apps:        "/api/v1/apps/test-app-456",
			Directories: "/api/v1/directories/dir-uuid-456",
			Href:        "/api/v1/appdirectories/flaeNl3wRfmjzvUBUVJsgw",
		},
		UUIDURL: "flaeNl3wRfmjzvUBUVJsgw",
	}

	testCases := map[string]struct {
		params           AssignIDPDirectoryRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse *AssignIDPDirectoryResponse
		validationField  string
		withError        func(*testing.T, error)
	}{
		"successful directory assignment": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-123"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "enable"}},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"app":{"app_uuid_url":"test-app-123","name":"SaaS App"},"directory":{"directory_uuid_url":"dir-uuid-123","name":"Cloud Directory"},"enable_mfa":"inherit","resource":"appdirectories","resource_uri":{"apps":"/api/v1/apps/test-app-123","directories":"/api/v1/directories/dir-uuid-123","href":"/api/v1/appdirectories/flaeNl3wRfmjzvUBUVJsgw"},"uuid_url":"flaeNl3wRfmjzvUBUVJsgw"}`,
			expectedResponse: &expectedResponse,
		},
		"successful directory assignment with nil MFA": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-456"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-456", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"app":{"app_uuid_url":"test-app-456","name":"SaaS App"},"directory":{"directory_uuid_url":"dir-uuid-456","name":"Cloud Directory"},"enable_mfa":"inherit","resource":"appdirectories","resource_uri":{"apps":"/api/v1/apps/test-app-456","directories":"/api/v1/directories/dir-uuid-456","href":"/api/v1/appdirectories/flaeNl3wRfmjzvUBUVJsgw"},"uuid_url":"flaeNl3wRfmjzvUBUVJsgw"}`,
			expectedResponse: &expectedResponseNilMFA,
		},
		"successful directory assignment with empty apps": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"app":{"app_uuid_url":"test-app-123","name":"SaaS App"},"directory":{"directory_uuid_url":"dir-uuid-123","name":"Cloud Directory"},"enable_mfa":"inherit","resource":"appdirectories","resource_uri":{"apps":"/api/v1/apps/test-app-123","directories":"/api/v1/directories/dir-uuid-123","href":"/api/v1/appdirectories/flaeNl3wRfmjzvUBUVJsgw"},"uuid_url":"flaeNl3wRfmjzvUBUVJsgw"}`,
			expectedResponse: &expectedResponse,
		},
		"directory assignment fails with bad request": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"invalid-app"},
							Directories: []DirectoryAssignment{{UUIDURL: "invalid-dir", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrAssignDirectoryFailure,
		},
		"empty body data": {
			params:          AssignIDPDirectoryRequest{},
			expectError:     true,
			expectedError:   ErrAssignDirectoryFailure,
			validationField: "Body",
		},
		"validation - apps contains empty string": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{""},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignDirectoryFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "cannot be blank")
			},
		},
		"validation - directory with empty uuid_url": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-123"},
							Directories: []DirectoryAssignment{{UUIDURL: "", EnableMFA: "inherit"}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignDirectoryFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "UUIDURL")
			},
		},
		"validation - directory with invalid enable_mfa": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-123"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "invalid"}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignDirectoryFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "EnableMFA")
			},
		},
		"validation - directory with empty enable_mfa": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-123"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: ""}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignDirectoryFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "EnableMFA")
			},
		},
		"directory assignment fails with server error": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-server-error"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrAssignDirectoryFailure,
		},
		"directory assignment fails with not found": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-notfound"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrAssignDirectoryFailure,
		},
		"malformed JSON response": {
			params: AssignIDPDirectoryRequest{
				Body: AssignIDPDirectoryBody{
					Data: []AssignIDPDirectoryBodyItem{
						{
							Apps:        []string{"test-app-123"},
							Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `invalid json{`,
			expectError:      true,
			expectedError:    ErrAssignDirectoryFailure,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/appdirectories", r.URL.Path)

				var reqBody AssignIDPDirectoryBody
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

			result, err := client.AssignIDPDirectory(context.Background(), tc.params)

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
				if tc.withError != nil {
					tc.withError(t, err)
					assert.False(t, requestMade)
					return
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResponse, result)
			}
			if !tc.expectError || tc.validationField == "" {
				assert.True(t, requestMade)
			}
		})
	}
}

func TestAssignIDPDirectoryGroups(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		params           AssignIDPDirectoryGroupsRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse []AppGroupObject
		validationField  string
		withError        func(*testing.T, error)
	}{
		"successful group assignment": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps: []string{"test-app-123"},
							Groups: []AppGroupAssignment{
								{UUIDURL: "uuid-1", EnableMFA: "enable"},
								{UUIDURL: "uuid-2", EnableMFA: "disable"},
							},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `[{"app":"test-app-123","enable_mfa":"inherit","group":"uuid-1","resource_uri":{"apps":"/api/v1/apps/test-app-123","groups":"/api/v1/groups/uuid-1","href":"/api/v1/appgroups/QxzQAeHNQQWuRPxZ23LLfQ"},"uuid_url":"QxzQAeHNQQWuRPxZ23LLfQ"},{"app":"test-app-123","enable_mfa":"inherit","group":"uuid-2","resource_uri":{"apps":"/api/v1/apps/test-app-123","groups":"/api/v1/groups/uuid-2","href":"/api/v1/appgroups/sM9aYErkSYO_gVCV86dqGg"},"uuid_url":"sM9aYErkSYO_gVCV86dqGg"}]`,
			expectedResponse: []AppGroupObject{
				{
					App:       "test-app-123",
					EnableMFA: "inherit",
					Group:     "uuid-1",
					ResourceURI: AppGroupResourceURI{
						Apps:   "/api/v1/apps/test-app-123",
						Groups: "/api/v1/groups/uuid-1",
						Href:   "/api/v1/appgroups/QxzQAeHNQQWuRPxZ23LLfQ",
					},
					UUIDURL: "QxzQAeHNQQWuRPxZ23LLfQ",
				},
				{
					App:       "test-app-123",
					EnableMFA: "inherit",
					Group:     "uuid-2",
					ResourceURI: AppGroupResourceURI{
						Apps:   "/api/v1/apps/test-app-123",
						Groups: "/api/v1/groups/uuid-2",
						Href:   "/api/v1/appgroups/sM9aYErkSYO_gVCV86dqGg",
					},
					UUIDURL: "sM9aYErkSYO_gVCV86dqGg",
				},
			},
		},
		"successful group assignment with inherit MFA": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps: []string{"test-app-456"},
							Groups: []AppGroupAssignment{
								{UUIDURL: "uuid-1", EnableMFA: "inherit"},
							},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `[{"app":"test-app-456","enable_mfa":"inherit","group":"uuid-1","resource_uri":{"apps":"/api/v1/apps/test-app-456","groups":"/api/v1/groups/uuid-1","href":"/api/v1/appgroups/QxzQAeHNQQWuRPxZ23LLfQ"},"uuid_url":"QxzQAeHNQQWuRPxZ23LLfQ"}]`,
			expectedResponse: []AppGroupObject{
				{
					App:       "test-app-456",
					EnableMFA: "inherit",
					Group:     "uuid-1",
					ResourceURI: AppGroupResourceURI{
						Apps:   "/api/v1/apps/test-app-456",
						Groups: "/api/v1/groups/uuid-1",
						Href:   "/api/v1/appgroups/QxzQAeHNQQWuRPxZ23LLfQ",
					},
					UUIDURL: "QxzQAeHNQQWuRPxZ23LLfQ",
				},
			},
		},
		"empty body data": {
			params:          AssignIDPDirectoryGroupsRequest{},
			expectError:     true,
			expectedError:   ErrAssignGroupFailure,
			validationField: "Body",
		},
		"validation - apps contains empty string": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{""},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignGroupFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "cannot be blank")
			},
		},
		"validation - group with empty uuid_url": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-123"},
							Groups: []AppGroupAssignment{{UUIDURL: "", EnableMFA: "inherit"}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignGroupFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "UUIDURL")
			},
		},
		"validation - group with invalid enable_mfa": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-123"},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "invalid"}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignGroupFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "EnableMFA")
			},
		},
		"validation - group with empty enable_mfa": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-123"},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: ""}},
						},
					},
				},
			},
			expectError:   true,
			expectedError: ErrAssignGroupFailure,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "EnableMFA")
			},
		},
		"group assignment fails with bad request": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-error"},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrAssignGroupFailure,
		},
		"group assignment fails with server error": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-server-error"},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrAssignGroupFailure,
		},
		"group assignment fails with not found": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-notfound"},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrAssignGroupFailure,
		},
		"malformed JSON response": {
			params: AssignIDPDirectoryGroupsRequest{
				Body: AssignIDPDirectoryGroupsBody{
					Data: []AssignIDPDirectoryGroupsBodyItem{
						{
							Apps:   []string{"test-app-123"},
							Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
						},
					},
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `invalid json{`,
			expectError:      true,
			expectedError:    ErrAssignGroupFailure,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/appgroups", r.URL.Path)

				var reqBody AssignIDPDirectoryGroupsBody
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

			result, err := client.AssignIDPDirectoryGroups(context.Background(), tc.params)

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
				if tc.withError != nil {
					tc.withError(t, err)
					assert.False(t, requestMade)
					return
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

func TestAssignIDPDirectoryBodyValidate(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		body      AssignIDPDirectoryBody
		withError func(*testing.T, error)
	}{
		"valid body": {
			body: AssignIDPDirectoryBody{
				Data: []AssignIDPDirectoryBodyItem{
					{
						Apps:        []string{"test-app-123"},
						Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
					},
				},
			},
		},
		"empty data": {
			body: AssignIDPDirectoryBody{},
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Data")
			},
		},
		"data with empty apps string": {
			body: AssignIDPDirectoryBody{
				Data: []AssignIDPDirectoryBodyItem{
					{
						Apps:        []string{""},
						Directories: []DirectoryAssignment{{UUIDURL: "dir-uuid-123", EnableMFA: "inherit"}},
					},
				},
			},
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "cannot be blank")
			},
		},
		"data with invalid directory": {
			body: AssignIDPDirectoryBody{
				Data: []AssignIDPDirectoryBodyItem{
					{
						Apps:        []string{"test-app-123"},
						Directories: []DirectoryAssignment{{UUIDURL: "", EnableMFA: "inherit"}},
					},
				},
			},
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "UUIDURL")
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := tc.body.Validate()
			if tc.withError != nil {
				assert.Error(t, err)
				tc.withError(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAssignIDPDirectoryGroupsBodyValidate(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		body      AssignIDPDirectoryGroupsBody
		withError func(*testing.T, error)
	}{
		"valid body": {
			body: AssignIDPDirectoryGroupsBody{
				Data: []AssignIDPDirectoryGroupsBodyItem{
					{
						Apps:   []string{"test-app-123"},
						Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
					},
				},
			},
		},
		"empty data": {
			body: AssignIDPDirectoryGroupsBody{},
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Data")
			},
		},
		"data with empty apps string": {
			body: AssignIDPDirectoryGroupsBody{
				Data: []AssignIDPDirectoryGroupsBodyItem{
					{
						Apps:   []string{""},
						Groups: []AppGroupAssignment{{UUIDURL: "uuid-1", EnableMFA: "inherit"}},
					},
				},
			},
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "cannot be blank")
			},
		},
		"data with invalid group": {
			body: AssignIDPDirectoryGroupsBody{
				Data: []AssignIDPDirectoryGroupsBodyItem{
					{
						Apps:   []string{"test-app-123"},
						Groups: []AppGroupAssignment{{UUIDURL: "", EnableMFA: "inherit"}},
					},
				},
			},
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "UUIDURL")
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := tc.body.Validate()
			if tc.withError != nil {
				assert.Error(t, err)
				tc.withError(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
