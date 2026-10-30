package eaa

import (
	"context"
	"net/http"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
)

func TestListAppIDPMembership(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		appUUIDURL     string
		contractID     string
		limit          int64
		offset         int64
		expectedLimit  string
		expectedOffset string
		responseBody   string
		mockStatusCode int
		expectError    bool
		withError      func(*testing.T, error)
		expectedResult *ListAppIDPMembershipResponse
	}{
		"successful list app idp membership": {
			appUUIDURL: "app-uuid-123",
			responseBody: `{
				"meta": {
					"total_count": 1,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{
						"uuid_url": "membership-uuid-1",
						"enable_mfa": "true",
						"app": {
							"app_uuid_url": "app-uuid-123",
							"name": "Test App"
						},
						"idp": {
							"idp_uuid_url": "idp-uuid-1",
							"name": "Azure AD"
						}
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppIDPMembershipResponse{
				Meta: PaginationMeta{TotalCount: 1, Limit: 20, Offset: 0},
				AppIDPMemberships: []AppIDPMembership{
					{
						UUIDURL:   "membership-uuid-1",
						EnableMFA: "true",
						App: AppMembership{
							AppUUIDURL: "app-uuid-123",
							Name:       "Test App",
						},
						IDP: IDPMembership{
							IDPUUIDURL: "idp-uuid-1",
							Name:       "Azure AD",
						},
					},
				},
			},
		},
		"with contractId": {
			appUUIDURL: "app-123",
			contractID: "ctr_123",
			responseBody: `{
				"meta": {"total_count": 1, "limit": 20, "offset": 0},
				"objects": [
					{
						"uuid_url": "membership-1",
						"enable_mfa": "true",
						"app": {
							"app_uuid_url": "app-123",
							"name": "Portal"
						},
						"idp": {
							"idp_uuid_url": "idp-1",
							"name": "Corporate IDP"
						}
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppIDPMembershipResponse{
				Meta: PaginationMeta{TotalCount: 1, Limit: 20, Offset: 0},
				AppIDPMemberships: []AppIDPMembership{
					{
						UUIDURL:   "membership-1",
						EnableMFA: "true",
						App:       AppMembership{AppUUIDURL: "app-123", Name: "Portal"},
						IDP:       IDPMembership{IDPUUIDURL: "idp-1", Name: "Corporate IDP"},
					},
				},
			},
		},
		"empty app idp membership response": {
			appUUIDURL: "app-uuid-empty",
			responseBody: `{
				"meta": {
					"total_count": 0,
					"limit": 20,
					"offset": 0
				},
				"objects": []
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppIDPMembershipResponse{
				Meta:              PaginationMeta{TotalCount: 0, Limit: 20, Offset: 0},
				AppIDPMemberships: []AppIDPMembership{},
			},
		},
		"server error response": {
			appUUIDURL:     "app-uuid-error",
			responseBody:   `{"title":"Internal Server Error","detail":"unable to get app idp membership"}`,
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app idp membership")
			},
		},
		"not found response": {
			appUUIDURL:     "app-uuid-notfound",
			responseBody:   `{"title":"Not Found","detail":"unable to get app idp membership"}`,
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app idp membership")
			},
		},
		"with limit, offset and contract ID": {
			appUUIDURL:     "app-uuid-123",
			contractID:     "ctr_123",
			limit:          25,
			offset:         50,
			expectedLimit:  "25",
			expectedOffset: "50",
			responseBody: `{
				"meta": {
					"total_count": 50,
					"limit": 25,
					"offset": 50,
					"next": null,
					"previous": "/crux/v1/mgmt-pop/apps/app-uuid-123/idp_membership?limit=25&offset=25"
				},
				"objects": []
			}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListAppIDPMembershipResponse{
				Meta:              PaginationMeta{TotalCount: 50, Limit: 25, Offset: 50, Previous: ptr.To("/crux/v1/mgmt-pop/apps/app-uuid-123/idp_membership?limit=25&offset=25")},
				AppIDPMemberships: []AppIDPMembership{},
			},
		},
		"validation - negative limit": {
			appUUIDURL:  "app-uuid-123",
			limit:       -1,
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppIDPMembership, "Limit: must be no less than 0")
			},
		},
		"validation - negative offset": {
			appUUIDURL:  "app-uuid-123",
			offset:      -1,
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppIDPMembership, "Offset: must be no less than 0")
			},
		},
		"validation - empty app UUID": {
			appUUIDURL:  "",
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppIDPMembership, "AppUUIDURL")
			},
		},
		"malformed JSON response": {
			appUUIDURL:     "app-uuid-123",
			responseBody:   `invalid json{`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrGetAppIDPMembership)
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				expectedPath := "/crux/v1/mgmt-pop/apps/" + tc.appUUIDURL + "/idp_membership"
				assert.Equal(t, expectedPath, r.URL.Path)
				assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, tc.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tc.expectedOffset, r.URL.Query().Get("offset"))

				w.WriteHeader(tc.mockStatusCode)
				if tc.responseBody != "" {
					mustWriteString(t, w, tc.responseBody)
				}
			})

			client, server := mockAPIClient(t, handler)
			defer server.Close()

			params := ListAppIDPMembershipRequest{
				AppUUIDURL: tc.appUUIDURL,
				ContractID: tc.contractID,
				Limit:      tc.limit,
				Offset:     tc.offset,
			}
			result, err := client.ListAppIDPMembership(context.Background(), params)

			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResult, result)
			}
		})
	}
}

func TestListAppDirectoryMembership(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		appUUIDURL     string
		contractID     string
		limit          int64
		offset         int64
		expectedLimit  string
		expectedOffset string
		responseBody   string
		mockStatusCode int
		expectError    bool
		withError      func(*testing.T, error)
		expectedResult *ListAppDirectoryMembershipResponse
	}{
		"successful list app directory membership": {
			appUUIDURL: "app-uuid-123",
			responseBody: `{
				"meta": {
					"total_count": 2,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{
						"uuid_url": "dir-membership-1",
						"enable_mfa": "true",
						"app": {
							"app_uuid_url": "app-uuid-123",
							"name": "Test App"
						},
						"directory": {
							"directory_uuid_url": "dir-uuid-1",
							"name": "Active Directory"
						}
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppDirectoryMembershipResponse{
				Meta: PaginationMeta{TotalCount: 2, Limit: 20, Offset: 0},
				AppDirectoryMemberships: []AppDirectoryMembership{
					{
						UUIDURL:   "dir-membership-1",
						EnableMFA: "true",
						App: AppMembership{
							AppUUIDURL: "app-uuid-123",
							Name:       "Test App",
						},
						Directory: DirectoryMembership{
							DirectoryUUIDURL: "dir-uuid-1",
							Name:             "Active Directory",
						},
					},
				},
			},
		},
		"with contractId": {
			appUUIDURL: "app-123",
			contractID: "ctr_123",
			responseBody: `{
				"meta": {"total_count": 1, "limit": 20, "offset": 0},
				"objects": [
					{
						"uuid_url": "dir-membership-1",
						"enable_mfa": "false",
						"app": {
							"app_uuid_url": "app-123",
							"name": "Portal"
						},
						"directory": {
							"directory_uuid_url": "dir-1",
							"name": "Employees"
						}
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppDirectoryMembershipResponse{
				Meta: PaginationMeta{TotalCount: 1, Limit: 20, Offset: 0},
				AppDirectoryMemberships: []AppDirectoryMembership{{
					UUIDURL:   "dir-membership-1",
					EnableMFA: "false",
					App:       AppMembership{AppUUIDURL: "app-123", Name: "Portal"},
					Directory: DirectoryMembership{DirectoryUUIDURL: "dir-1", Name: "Employees"},
				}},
			},
		},
		"empty directory membership response": {
			appUUIDURL: "app-uuid-empty",
			responseBody: `{
				"meta": {
					"total_count": 0,
					"limit": 20,
					"offset": 0
				},
				"objects": []
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppDirectoryMembershipResponse{
				Meta:                    PaginationMeta{TotalCount: 0, Limit: 20, Offset: 0},
				AppDirectoryMemberships: []AppDirectoryMembership{},
			},
		},
		"server error response": {
			appUUIDURL:     "app-uuid-error",
			responseBody:   `{"title":"Internal Server Error","detail":"unable to get app directory membership"}`,
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app directory membership")
			},
		},
		"not found response": {
			appUUIDURL:     "app-uuid-notfound",
			responseBody:   `{"title":"Not Found","detail":"unable to get app directory membership"}`,
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app directory membership")
			},
		},
		"bad request response": {
			appUUIDURL:     "app-uuid-badrequest",
			responseBody:   `{"title":"Bad Request","detail":"unable to get app directory membership"}`,
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app directory membership")
			},
		},
		"unauthorized response": {
			appUUIDURL:     "app-uuid-unauthorized",
			responseBody:   `{"title":"Unauthorized","detail":"unable to get app directory membership"}`,
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app directory membership")
			},
		},
		"forbidden response": {
			appUUIDURL:     "app-uuid-forbidden",
			responseBody:   `{"title":"Forbidden","detail":"unable to get app directory membership"}`,
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app directory membership")
			},
		},
		"with limit, offset and contract ID": {
			appUUIDURL:     "app-uuid-123",
			contractID:     "ctr_123",
			limit:          25,
			offset:         50,
			expectedLimit:  "25",
			expectedOffset: "50",
			responseBody: `{
				"meta": {
					"total_count": 50,
					"limit": 25,
					"offset": 50,
					"next": null,
					"previous": "/crux/v1/mgmt-pop/apps/app-uuid-123/directories_membership?limit=25&offset=25"
				},
				"objects": []
			}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListAppDirectoryMembershipResponse{
				Meta:                    PaginationMeta{TotalCount: 50, Limit: 25, Offset: 50, Previous: ptr.To("/crux/v1/mgmt-pop/apps/app-uuid-123/directories_membership?limit=25&offset=25")},
				AppDirectoryMemberships: []AppDirectoryMembership{},
			},
		},
		"validation - negative limit": {
			appUUIDURL:  "app-uuid-123",
			limit:       -1,
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppDirectoryMembership, "Limit: must be no less than 0")
			},
		},
		"validation - negative offset": {
			appUUIDURL:  "app-uuid-123",
			offset:      -1,
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppDirectoryMembership, "Offset: must be no less than 0")
			},
		},
		"validation - empty app UUID": {
			appUUIDURL:  "",
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppDirectoryMembership, "AppUUIDURL")
			},
		},
		"malformed JSON response": {
			appUUIDURL:     "app-uuid-123",
			responseBody:   `invalid json{`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrGetAppDirectoryMembership)
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				expectedPath := "/crux/v1/mgmt-pop/apps/" + tc.appUUIDURL + "/directories_membership"
				assert.Equal(t, expectedPath, r.URL.Path)
				assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, tc.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tc.expectedOffset, r.URL.Query().Get("offset"))

				w.WriteHeader(tc.mockStatusCode)
				if tc.responseBody != "" {
					mustWriteString(t, w, tc.responseBody)
				}
			})

			client, server := mockAPIClient(t, handler)
			defer server.Close()

			params := ListAppDirectoryMembershipRequest{
				AppUUIDURL: tc.appUUIDURL,
				ContractID: tc.contractID,
				Limit:      tc.limit,
				Offset:     tc.offset,
			}
			result, err := client.ListAppDirectoryMembership(context.Background(), params)

			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResult, result)
			}
		})
	}
}

func TestListAppGroupMembership(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		appUUIDURL     string
		contractID     string
		limit          int64
		offset         int64
		expectedLimit  string
		expectedOffset string
		responseBody   string
		mockStatusCode int
		expectError    bool
		withError      func(*testing.T, error)
		expectedResult *ListAppGroupMembershipResponse
	}{
		"successful list app group membership": {
			appUUIDURL: "app-uuid-123",
			responseBody: `{
				"meta": {
					"total_count": 2,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{
						"uuid_url": "group-membership-1",
						"enable_mfa": "true",
						"app": {
							"app_uuid_url": "app-uuid-123",
							"name": "Test App"
						},
						"group": {
							"group_uuid_url": "group-uuid-1",
							"name": "Admin Group",
							"dir_name": "Active Directory",
							"dir_uuid_url": "dir-uuid-1"
						}
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppGroupMembershipResponse{
				Meta: PaginationMeta{TotalCount: 2, Limit: 20, Offset: 0},
				AppGroupMemberships: []AppGroupMembership{
					{
						UUIDURL:   "group-membership-1",
						EnableMFA: "true",
						App: AppMembership{
							AppUUIDURL: "app-uuid-123",
							Name:       "Test App",
						},
						Group: GroupMembership{
							GroupUUIDURL: "group-uuid-1",
							GroupName:    "Admin Group",
							DirName:      "Active Directory",
							DirUUIDURL:   "dir-uuid-1",
						},
					},
				},
			},
		},
		"with contractId": {
			appUUIDURL: "app-123",
			contractID: "ctr_123",
			responseBody: `{
				"meta": {"total_count": 1, "limit": 20, "offset": 0},
				"objects": [
					{
						"uuid_url": "group-membership-1",
						"enable_mfa": "true",
						"app": {
							"app_uuid_url": "app-123",
							"name": "Portal"
						},
						"group": {
							"dir_name": "Employees",
							"dir_uuid_url": "dir-1",
							"group_uuid_url": "group-1",
							"name": "Admins"
						}
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppGroupMembershipResponse{
				Meta: PaginationMeta{TotalCount: 1, Limit: 20, Offset: 0},
				AppGroupMemberships: []AppGroupMembership{{
					UUIDURL:   "group-membership-1",
					EnableMFA: "true",
					App:       AppMembership{AppUUIDURL: "app-123", Name: "Portal"},
					Group: GroupMembership{
						DirName:      "Employees",
						DirUUIDURL:   "dir-1",
						GroupUUIDURL: "group-1",
						GroupName:    "Admins",
					},
				}},
			},
		},
		"empty group membership response": {
			appUUIDURL: "app-uuid-empty",
			responseBody: `{
				"meta": {
					"total_count": 0,
					"limit": 20,
					"offset": 0
				},
				"objects": []
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &ListAppGroupMembershipResponse{
				Meta:                PaginationMeta{TotalCount: 0, Limit: 20, Offset: 0},
				AppGroupMemberships: []AppGroupMembership{},
			},
		},
		"server error response": {
			appUUIDURL:     "app-uuid-error",
			responseBody:   `{"title":"Internal Server Error","detail":"unable to get app group membership"}`,
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app group membership")
			},
		},
		"not found response": {
			appUUIDURL:     "app-uuid-notfound",
			responseBody:   `{"title":"Not Found","detail":"unable to get app group membership"}`,
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app group membership")
			},
		},
		"bad request response": {
			appUUIDURL:     "app-uuid-badrequest",
			responseBody:   `{"title":"Bad Request","detail":"unable to get app group membership"}`,
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app group membership")
			},
		},
		"unauthorized response": {
			appUUIDURL:     "app-uuid-unauthorized",
			responseBody:   `{"title":"Unauthorized","detail":"unable to get app group membership"}`,
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app group membership")
			},
		},
		"forbidden response": {
			appUUIDURL:     "app-uuid-forbidden",
			responseBody:   `{"title":"Forbidden","detail":"unable to get app group membership"}`,
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "unable to get app group membership")
			},
		},
		"with limit, offset and contract ID": {
			appUUIDURL:     "app-uuid-123",
			contractID:     "ctr_123",
			limit:          25,
			offset:         50,
			expectedLimit:  "25",
			expectedOffset: "50",
			responseBody: `{
				"meta": {
					"total_count": 50,
					"limit": 25,
					"offset": 50,
					"next": null,
					"previous": "/crux/v1/mgmt-pop/apps/app-uuid-123/groups?limit=25&offset=25"
				},
				"objects": []
			}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListAppGroupMembershipResponse{
				Meta:                PaginationMeta{TotalCount: 50, Limit: 25, Offset: 50, Previous: ptr.To("/crux/v1/mgmt-pop/apps/app-uuid-123/groups?limit=25&offset=25")},
				AppGroupMemberships: []AppGroupMembership{},
			},
		},
		"validation - negative limit": {
			appUUIDURL:  "app-uuid-123",
			limit:       -1,
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppGroupMembership, "Limit: must be no less than 0")
			},
		},
		"validation - negative offset": {
			appUUIDURL:  "app-uuid-123",
			offset:      -1,
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppGroupMembership, "Offset: must be no less than 0")
			},
		},
		"validation - empty app UUID": {
			appUUIDURL:  "",
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetAppGroupMembership, "AppUUIDURL")
			},
		},
		"malformed JSON response": {
			appUUIDURL:     "app-123",
			responseBody:   `{"objects":`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				requireRootError(t, err, ErrGetAppGroupMembership)
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				expectedPath := "/crux/v1/mgmt-pop/apps/" + tc.appUUIDURL + "/groups"
				assert.Equal(t, expectedPath, r.URL.Path)
				assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, tc.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tc.expectedOffset, r.URL.Query().Get("offset"))

				w.WriteHeader(tc.mockStatusCode)
				if tc.responseBody != "" {
					mustWriteString(t, w, tc.responseBody)
				}
			})

			client, server := mockAPIClient(t, handler)
			defer server.Close()

			params := ListAppGroupMembershipRequest{
				AppUUIDURL: tc.appUUIDURL,
				ContractID: tc.contractID,
				Limit:      tc.limit,
				Offset:     tc.offset,
			}
			result, err := client.ListAppGroupMembership(context.Background(), params)

			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResult, result)
			}
		})
	}
}
