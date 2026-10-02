package eaa

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListIDPs(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		params         ListIDPsRequest
		responseCode   int
		responseBody   string
		expectError    bool
		withError      func(*testing.T, error)
		expectedResult *ListIDPsResponse
	}{
		"successful list IDPs": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 2,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{"name": "Corporate AD", "uuid_url": "idp-uuid-1"},
					{"name": "External LDAP", "uuid_url": "idp-uuid-2"}
				]
			}`,
			expectedResult: &ListIDPsResponse{
				Meta: PaginationMeta{
					TotalCount: 2,
					Limit:      20,
					Offset:     0,
				},
				IDPs: []IDPData{
					{Name: "Corporate AD", UUIDURL: "idp-uuid-1"},
					{Name: "External LDAP", UUIDURL: "idp-uuid-2"},
				},
			},
		},
		"successful list IDPs with pagination links": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusOK,
			// The listing reports an IDP's directories as `directory_list`, a flat
			// array of UUIDs with no names or groups.
			responseBody: `{
				"meta": {
					"total_count": 1,
					"limit": 20,
					"offset": 0,
					"next": "/crux/v1/mgmt-pop/idp?offset=20",
					"previous": "/crux/v1/mgmt-pop/idp?offset=0"
				},
				"objects": [
					{
						"name": "Full IDP",
						"uuid_url": "idp-full-uuid",
						"directory_list": ["dir-uuid-1", "dir-uuid-2"]
					}
				]
			}`,
			expectedResult: &ListIDPsResponse{
				Meta: PaginationMeta{
					TotalCount: 1,
					Limit:      20,
					Offset:     0,
					Next:       ptr.To("/crux/v1/mgmt-pop/idp?offset=20"),
					Previous:   ptr.To("/crux/v1/mgmt-pop/idp?offset=0"),
				},
				IDPs: []IDPData{
					{
						Name:           "Full IDP",
						UUIDURL:        "idp-full-uuid",
						DirectoryUUIDs: []string{"dir-uuid-1", "dir-uuid-2"},
					},
				},
			},
		},
		"empty IDPs list": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 0,
					"limit": 20,
					"offset": 0
				},
				"objects": []
			}`,
			expectedResult: &ListIDPsResponse{
				Meta: PaginationMeta{
					TotalCount: 0,
					Limit:      20,
					Offset:     0,
				},
				IDPs: []IDPData{},
			},
		},
		"server error": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"title": "Internal Server Error",
				"detail": "error"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPs)
			},
		},
		"bad request": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusBadRequest,
			responseBody: `{
				"title": "Bad Request",
				"detail": "error"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPs)
			},
		},
		"unauthorized": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusUnauthorized,
			responseBody: `{
				"title": "Unauthorized",
				"detail": "error"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPs)
			},
		},
		"forbidden": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusForbidden,
			responseBody: `{
				"title": "Forbidden",
				"detail": "error"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPs)
			},
		},
		"not found": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
			},
			responseCode: http.StatusNotFound,
			responseBody: `{
				"title": "Not Found",
				"detail": "error"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPs)
			},
		},
		"validation error - negative limit": {
			params: ListIDPsRequest{
				ContractID: "G-12345",
				Limit:      -1,
			},
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPs)
				assert.ErrorIs(t, err, ErrStructValidation)
				assert.ErrorContains(t, err, "Limit")
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/idp", r.URL.Path)
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, tc.params.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, strconv.FormatInt(tc.params.Limit, 10), r.URL.Query().Get("limit"))
				assert.Equal(t, strconv.FormatInt(tc.params.Offset, 10), r.URL.Query().Get("offset"))
				w.WriteHeader(tc.responseCode)
				mustWriteString(t, w, tc.responseBody)
			})
			defer server.Close()

			result, err := client.ListIDPs(context.Background(), tc.params)

			if tc.expectError {
				require.Error(t, err)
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

func TestListIDPDirectories(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		params         ListIDPDirectoriesRequest
		responseCode   int
		responseBody   string
		expectError    bool
		withError      func(*testing.T, error)
		expectedResult *ListIDPDirectoriesResponse
	}{
		"successful list IDP directories": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-123",
				ContractID: "G-12345",
			},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 2,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{"name": "Sales Directory", "uuid_url": "dir-uuid-1"},
					{"name": "Engineering Directory", "uuid_url": "dir-uuid-2"}
				]
			}`,
			expectedResult: &ListIDPDirectoriesResponse{
				Meta: PaginationMeta{
					TotalCount: 2,
					Limit:      20,
					Offset:     0,
				},
				Directories: []DirectoryData{
					{Name: "Sales Directory", UUID: "dir-uuid-1"},
					{Name: "Engineering Directory", UUID: "dir-uuid-2"},
				},
			},
		},
		"successful list IDP directories with groups": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-123",
				ContractID: "G-12345",
			},
			responseCode: http.StatusOK,
			// Groups are only attached because the request sets expand=true.
			responseBody: `{
				"meta": {
					"total_count": 1,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{
						"name": "Corp Directory",
						"uuid_url": "dir-uuid-1",
						"groups": [
							{"name": "Engineering", "uuid_url": "group-uuid-1"},
							{"name": "Sales", "uuid_url": "group-uuid-2"}
						]
					}
				]
			}`,
			expectedResult: &ListIDPDirectoriesResponse{
				Meta: PaginationMeta{
					TotalCount: 1,
					Limit:      20,
					Offset:     0,
				},
				Directories: []DirectoryData{
					{
						Name: "Corp Directory",
						UUID: "dir-uuid-1",
						Groups: []GroupData{
							{Name: "Engineering", UUIDURL: "group-uuid-1"},
							{Name: "Sales", UUIDURL: "group-uuid-2"},
						},
					},
				},
			},
		},
		"empty directories list": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-empty",
				ContractID: "G-12345",
			},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 0,
					"limit": 20,
					"offset": 0
				},
				"objects": []
			}`,
			expectedResult: &ListIDPDirectoriesResponse{
				Meta: PaginationMeta{
					TotalCount: 0,
					Limit:      20,
					Offset:     0,
				},
				Directories: []DirectoryData{},
			},
		},
		"server error": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-error",
				ContractID: "G-12345",
			},
			responseCode: http.StatusInternalServerError,
			responseBody: `{"title":"Internal Server Error","detail":"error"}`,
			expectError:  true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPDirectories)
			},
		},
		"bad request": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-error",
				ContractID: "G-12345",
			},
			responseCode: http.StatusBadRequest,
			responseBody: `{"title":"Bad Request","detail":"error"}`,
			expectError:  true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPDirectories)
			},
		},
		"unauthorized": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-error",
				ContractID: "G-12345",
			},
			responseCode: http.StatusUnauthorized,
			responseBody: `{"title":"Unauthorized","detail":"error"}`,
			expectError:  true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPDirectories)
			},
		},
		"forbidden": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-error",
				ContractID: "G-12345",
			},
			responseCode: http.StatusForbidden,
			responseBody: `{"title":"Forbidden","detail":"error"}`,
			expectError:  true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPDirectories)
			},
		},
		"not found": {
			params: ListIDPDirectoriesRequest{
				IDPUUID:    "idp-uuid-error",
				ContractID: "G-12345",
			},
			responseCode: http.StatusNotFound,
			responseBody: `{"title":"Not Found","detail":"error"}`,
			expectError:  true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPDirectories)
			},
		},
		"validation error - missing IDPUUID": {
			params: ListIDPDirectoriesRequest{
				ContractID: "G-12345",
			},
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListIDPDirectories)
				assert.ErrorIs(t, err, ErrStructValidation)
				assert.ErrorContains(t, err, "IDPUUID")
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/idp/"+tc.params.IDPUUID+"/directories", r.URL.Path)
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, tc.params.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, strconv.FormatInt(tc.params.Limit, 10), r.URL.Query().Get("limit"))
				assert.Equal(t, strconv.FormatInt(tc.params.Offset, 10), r.URL.Query().Get("offset"))
				w.WriteHeader(tc.responseCode)
				mustWriteString(t, w, tc.responseBody)
			})
			defer server.Close()

			result, err := client.ListIDPDirectories(context.Background(), tc.params)

			if tc.expectError {
				require.Error(t, err)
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
