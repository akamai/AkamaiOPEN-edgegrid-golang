package eaa

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
)

func TestGetAppBundles(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		params           ListAppBundlesRequest
		responseBody     string
		mockStatusCode   int
		expectError      bool
		errorDetail      string
		expectedLimit    string
		expectedOffset   string
		withError        func(*testing.T, error)
		expectedResponse *ListAppBundlesResponse
	}{
		"successful get app bundles": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
			responseBody: `{
				"meta": {
					"total_count": 2,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{
						"uuid_url": "bundle-uuid-1",
						"name": "Test Bundle 1",
						"description": "First test bundle",
						"status": 1,
						"single_host_enable": false
					},
					{
						"uuid_url": "bundle-uuid-2",
						"name": "Test Bundle 2",
						"description": "Second test bundle",
						"status": 1,
						"single_host_enable": true
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResponse: &ListAppBundlesResponse{
				Meta: PaginationMeta{TotalCount: 2, Limit: 20, Offset: 0},
				Objects: []AppBundle{
					{
						UUIDURL:          "bundle-uuid-1",
						Name:             "Test Bundle 1",
						Description:      "First test bundle",
						Status:           1,
						SingleHostEnable: false,
					},
					{
						UUIDURL:          "bundle-uuid-2",
						Name:             "Test Bundle 2",
						Description:      "Second test bundle",
						Status:           1,
						SingleHostEnable: true,
					},
				},
			},
		},
		"successful get app bundles with limit and offset": {
			params:         ListAppBundlesRequest{ContractID: "G-12345", Limit: 25, Offset: 50},
			expectedLimit:  "25",
			expectedOffset: "50",
			responseBody: `{
				"meta": {
					"total_count": 100,
					"limit": 25,
					"offset": 50,
					"next": "/crux/v1/mgmt-pop/appbundle?contractId=G-12345&limit=25&offset=75"
				},
				"objects": [
					{
						"uuid_url": "bundle-uuid-1",
						"name": "Test Bundle 1",
						"description": "First test bundle",
						"status": 1,
						"single_host_enable": false
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResponse: &ListAppBundlesResponse{
				Meta: PaginationMeta{TotalCount: 100, Limit: 25, Offset: 50, Next: ptr.To("/crux/v1/mgmt-pop/appbundle?contractId=G-12345&limit=25&offset=75")},
				Objects: []AppBundle{
					{
						UUIDURL:          "bundle-uuid-1",
						Name:             "Test Bundle 1",
						Description:      "First test bundle",
						Status:           1,
						SingleHostEnable: false,
					},
				},
			},
		},
		"successful get app bundles with all fields": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
			responseBody: `{
				"meta": {
					"total_count": 1,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{
						"app_details": [
							{
								"app_deployed": true,
								"app_operational": 1,
								"app_profile": 2,
								"app_status": 3,
								"app_type": 1,
								"localization": "en-US",
								"name": "Sub App 1",
								"single_host_content_rw": true,
								"single_host_path": "/app1",
								"uuid_url": "sub-app-uuid-1"
							}
						],
						"created_at": "2024-01-01T00:00:00Z",
						"description": "Full bundle description",
						"group_apps": ["group-app-1", "group-app-2"],
						"modified_at": "2024-06-01T00:00:00Z",
						"name": "Full Bundle",
						"resource_uri": {"directories":"","sites":"","pop":"","href":"/bundles/full-uuid","groups":"","services":""},
						"single_host_enable": true,
						"single_host_fqdn": "bundle.example.com",
						"status": 2,
						"uuid_url": "full-bundle-uuid"
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResponse: &ListAppBundlesResponse{
				Meta: PaginationMeta{TotalCount: 1, Limit: 20, Offset: 0},
				Objects: []AppBundle{
					{
						AppDetails: []AppBundleDetail{{
							AppDeployed:         true,
							AppOperational:      1,
							AppProfile:          2,
							AppStatus:           3,
							AppType:             1,
							Localization:        "en-US",
							Name:                "Sub App 1",
							SingleHostContentRW: true,
							SingleHostPath:      "/app1",
							UUIDURL:             "sub-app-uuid-1",
						}},
						CreatedAt:        Timestamp{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
						Description:      "Full bundle description",
						GroupApps:        []string{"group-app-1", "group-app-2"},
						ModifiedAt:       Timestamp{time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)},
						Name:             "Full Bundle",
						ResourceURI:      ResourceURI{Href: "/bundles/full-uuid"},
						SingleHostEnable: true,
						SingleHostFQDN:   "bundle.example.com",
						Status:           2,
						UUIDURL:          "full-bundle-uuid",
					},
				},
			},
		},
		"empty bundles list": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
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
			expectedResponse: &ListAppBundlesResponse{
				Meta:    PaginationMeta{TotalCount: 0, Limit: 20, Offset: 0},
				Objects: []AppBundle{},
			},
		},
		"validation error - negative limit": {
			params:      ListAppBundlesRequest{ContractID: "G-12345", Limit: -1},
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Limit")
			},
		},
		"validation error - negative offset": {
			params:      ListAppBundlesRequest{ContractID: "G-12345", Offset: -1},
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Offset")
			},
		},
		"bad request": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
			responseBody: `{
				"title": "Bad Request",
				"detail": "invalid request parameters"
			}`,
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			errorDetail:    "invalid request parameters",
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "invalid request parameters")
			},
		},
		"not found": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
			responseBody: `{
				"title": "Not Found",
				"detail": "app bundles not found"
			}`,
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			errorDetail:    "app bundles not found",
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "app bundles not found")
			},
		},
		"server error": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
			responseBody: `{
				"title": "Internal Server Error",
				"detail": "failed to fetch app bundles"
			}`,
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			errorDetail:    "failed to fetch app bundles",
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "failed to fetch app bundles")
			},
		},
		"malformed JSON response": {
			params:         ListAppBundlesRequest{ContractID: "G-12345"},
			expectedLimit:  "0",
			expectedOffset: "0",
			responseBody:   `invalid json{`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrGetAppBundles)
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()

			if tc.mockStatusCode == 0 {
				client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {
					t.Fatal("unexpected API call for validation error test")
				})
				defer server.Close()

				ctx := context.Background()
				result, err := client.ListAppBundles(ctx, tc.params)
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
				return
			}

			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/appbundle", r.URL.Path)
				assert.Equal(t, tc.params.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, tc.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tc.expectedOffset, r.URL.Query().Get("offset"))
				w.WriteHeader(tc.mockStatusCode)
				if tc.responseBody != "" {
					mustWriteString(t, w, tc.responseBody)
				} else if tc.expectError && tc.mockStatusCode >= http.StatusBadRequest {
					errorResp := Error{
						Title:  "Internal Server Error",
						Detail: tc.errorDetail,
					}
					mustEncodeJSON(t, w, errorResp)
				}
			})
			defer server.Close()

			ctx := context.Background()
			result, err := client.ListAppBundles(ctx, tc.params)
			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResponse, result)
			}
		})
	}
}
