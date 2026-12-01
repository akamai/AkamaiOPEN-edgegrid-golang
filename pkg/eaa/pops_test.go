package eaa

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
)

func TestListPops(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		params         ListPopsRequest
		responseBody   string
		mockStatusCode int
		expectError    bool
		expectedError  error
		withError      func(*testing.T, error)
		expectedResult *ListPopsResponse
		checkQuery     func(*testing.T, *http.Request)
	}{
		"successful pops retrieval with shared": {
			params: ListPopsRequest{Shared: "true"},
			responseBody: `{
				"objects": [
					{
						"region": "us-east-1",
						"name": "US East",
						"uuid_url": "pop-uuid-1",
						"facility": "amazon",
						"pop_type": "shared"
					},
					{
						"region": "us-west-1",
						"name": "US West",
						"uuid_url": "pop-uuid-2"
					},
					{
						"region": "eu-west-1",
						"name": "EU West",
						"uuid_url": "pop-uuid-3"
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{
				{Region: "us-east-1", Name: "US East", UUIDURL: "pop-uuid-1", Facility: "amazon", PopType: "shared"},
				{Region: "us-west-1", Name: "US West", UUIDURL: "pop-uuid-2"},
				{Region: "eu-west-1", Name: "EU West", UUIDURL: "pop-uuid-3"},
			}},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Equal(t, "true", r.URL.Query().Get("shared"))
				assert.Empty(t, r.URL.Query().Get("partner"))
			},
		},
		"with partner param": {
			params:         ListPopsRequest{Partner: "true"},
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{}},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Equal(t, "true", r.URL.Query().Get("partner"))
				assert.Empty(t, r.URL.Query().Get("shared"))
			},
		},
		"with global_shared and q": {
			params:         ListPopsRequest{GlobalShared: "true", Q: "us-east"},
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{}},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Equal(t, "true", r.URL.Query().Get("global_shared"))
				assert.Equal(t, "us-east", r.URL.Query().Get("q"))
			},
		},
		"validation - shared must be exact true": {
			params:      ListPopsRequest{Shared: "yes"},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "Shared")
			},
		},
		"validation - partner must be exact true": {
			params:      ListPopsRequest{Partner: "TRUE"},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "Partner")
			},
		},
		"validation - global_shared must be exact true": {
			params:      ListPopsRequest{GlobalShared: "yes"},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "GlobalShared")
			},
		},
		"validation - localization must be DF or CN": {
			params:      ListPopsRequest{Localization: "US"},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "Localization")
			},
		},
		"validation - expand must be exact true": {
			params:      ListPopsRequest{Expand: "yes"},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "Expand")
			},
		},
		"with localization": {
			params:         ListPopsRequest{Shared: "true", Localization: "CN"},
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{}},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Equal(t, "CN", r.URL.Query().Get("localization"))
			},
		},
		"with expand": {
			params:         ListPopsRequest{Shared: "true", Expand: "true"},
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{}},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
			},
		},
		"with limit and offset": {
			params:         ListPopsRequest{Shared: "true", Limit: 10, Offset: 20},
			responseBody:   `{"meta":{"total_count":50,"limit":10,"offset":20,"next":"/crux/v1/mgmt-pop/pops?shared=true&limit=10&offset=30"},"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{
				Meta: PaginationMeta{TotalCount: 50, Limit: 10, Offset: 20, Next: ptr.To("/crux/v1/mgmt-pop/pops?shared=true&limit=10&offset=30")},
				Pops: []Pop{},
			},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Equal(t, "10", r.URL.Query().Get("limit"))
				assert.Equal(t, "20", r.URL.Query().Get("offset"))
			},
		},
		"no params sends no query strings": {
			params:         ListPopsRequest{},
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{}},
			checkQuery: func(t *testing.T, r *http.Request) {
				assert.Empty(t, r.URL.Query().Get("shared"))
				assert.Empty(t, r.URL.Query().Get("partner"))
				assert.Empty(t, r.URL.Query().Get("global_shared"))
				assert.Empty(t, r.URL.Query().Get("q"))
				assert.Empty(t, r.URL.Query().Get("localization"))
				assert.Empty(t, r.URL.Query().Get("expand"))
				assert.Empty(t, r.URL.Query().Get("limit"))
				assert.Empty(t, r.URL.Query().Get("offset"))
			},
		},
		"successful pops retrieval with all fields": {
			params: ListPopsRequest{Shared: "true"},
			responseBody: `{
				"objects": [
					{
						"created_at": "2024-01-01T00:00:00Z",
						"description": "Primary US East POP",
						"facility": "amazon",
						"modified_at": "2024-06-01T00:00:00Z",
						"name": "US East Full",
						"pop_category": ["shared", "primary"],
						"pop_type": "shared",
						"region": "us-east-1",
						"related_failover_pop": "failover-pop-uuid",
						"related_failover_pop_name": "US West Failover",
						"resource_uri": {"href": "/pops/pop-uuid-full", "logicalpops": "/pops/pop-uuid-full/logicalpops"},
						"settings": {"max_apps": 100},
						"uuid_url": "pop-uuid-full"
					}
				]
			}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{{
				CreatedAt:           Timestamp{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
				Description:         ptr.To("Primary US East POP"),
				Facility:            "amazon",
				ModifiedAt:          Timestamp{time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)},
				Name:                "US East Full",
				PopCategory:         []string{"shared", "primary"},
				PopType:             "shared",
				Region:              "us-east-1",
				RelatedFailoverPop:  "failover-pop-uuid",
				RelatedFailoverName: "US West Failover",
				ResourceURI:         PopResourceURI{Href: "/pops/pop-uuid-full", LogicalPops: ptr.To("/pops/pop-uuid-full/logicalpops")},
				Settings:            map[string]any{"max_apps": float64(100)},
				UUIDURL:             "pop-uuid-full",
			}}},
		},
		"validation - negative limit": {
			params:      ListPopsRequest{Limit: -1},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "Limit")
			},
		},
		"validation - negative offset": {
			params:      ListPopsRequest{Offset: -1},
			expectError: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetPops, "Offset")
			},
		},
		"API returns error": {
			params:         ListPopsRequest{Shared: "true"},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrGetPops,
		},
		"API returns not found": {
			params:         ListPopsRequest{Shared: "true"},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrGetPops,
		},
		"API returns unauthorized": {
			params:         ListPopsRequest{Shared: "true"},
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
			expectedError:  ErrGetPops,
		},
		"API returns forbidden": {
			params:         ListPopsRequest{Shared: "true"},
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
			expectedError:  ErrGetPops,
		},
		"API returns server error": {
			params:         ListPopsRequest{Shared: "true"},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrGetPops,
		},
		"malformed JSON response": {
			params:         ListPopsRequest{Shared: "true"},
			responseBody:   `{"objects":`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
			expectedError:  ErrGetPops,
		},
		"empty pops list": {
			params:         ListPopsRequest{Shared: "true"},
			responseBody:   `{"objects":[]}`,
			mockStatusCode: http.StatusOK,
			expectedResult: &ListPopsResponse{Pops: []Pop{}},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				assert.Contains(t, r.URL.Path, "/crux/v1/mgmt-pop/pops")

				if tc.checkQuery != nil {
					tc.checkQuery(t, r)
				}

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockStatusCode == http.StatusOK {
					mustWriteString(t, w, tc.responseBody)
				}
			})
			defer server.Close()

			result, err := client.ListPops(context.Background(), tc.params)

			if tc.expectError {
				assert.Error(t, err)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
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
