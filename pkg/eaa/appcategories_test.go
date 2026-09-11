package eaa

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListAppCategories(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		request          ListAppCategoriesRequest
		mockStatusCode   int
		responseBody     string
		expectError      bool
		withError        func(*testing.T, error)
		expectedResponse *ListAppCategoriesResponse
	}{
		"successful list app categories": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 3,
					"limit": 20,
					"offset": 0
				},
				"objects": [
					{"name": "Web Applications", "uuid_url": "category-uuid-1"},
					{"name": "Database Applications", "uuid_url": "category-uuid-2"},
					{"name": "File Sharing", "uuid_url": "category-uuid-3"}
				]
			}`,
			expectedResponse: &ListAppCategoriesResponse{
				Meta: PaginationMeta{TotalCount: 3, Limit: 20, Offset: 0},
				Categories: []AppCategory{
					{Name: "Web Applications", UUIDURL: "category-uuid-1"},
					{Name: "Database Applications", UUIDURL: "category-uuid-2"},
					{Name: "File Sharing", UUIDURL: "category-uuid-3"},
				},
			},
		},
		"empty categories list": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 0,
					"limit": 20,
					"offset": 0
				},
				"objects": []
			}`,
			expectedResponse: &ListAppCategoriesResponse{
				Meta:       PaginationMeta{TotalCount: 0, Limit: 20, Offset: 0},
				Categories: []AppCategory{},
			},
		},
		"server error": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusInternalServerError,
			responseBody: `{
				"title": "Internal Server Error",
				"detail": "list app categories failed"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppCategories)
			},
		},
		"not found error": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusNotFound,
			responseBody: `{
				"title": "Not Found",
				"detail": "resource not found"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppCategories)
			},
		},
		"bad request error": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusBadRequest,
			responseBody: `{
				"title": "Bad Request",
				"detail": "invalid request"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppCategories)
			},
		},
		"unauthorized error": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusUnauthorized,
			responseBody: `{
				"title": "Unauthorized",
				"detail": "unauthorized"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppCategories)
			},
		},
		"forbidden error": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusForbidden,
			responseBody: `{
				"title": "Forbidden",
				"detail": "forbidden"
			}`,
			expectError: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppCategories)
			},
		},
		"malformed JSON response": {
			request:        ListAppCategoriesRequest{ContractID: "G-12345"},
			mockStatusCode: http.StatusOK,
			responseBody:   `invalid json{`,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppCategories)
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/appcategories", r.URL.Path)
				assert.Equal(t, tc.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, "0", r.URL.Query().Get("limit"))
				w.WriteHeader(tc.mockStatusCode)
				mustWriteString(t, w, tc.responseBody)
			})
			defer server.Close()

			result, err := client.ListAppCategories(context.Background(), tc.request)

			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tc.expectedResponse, result)
		})
	}
}
