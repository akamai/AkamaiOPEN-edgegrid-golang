package appsec

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppSec_ListBehavioralDDoSActions(t *testing.T) {
	t.Parallel()

	var result ListBehavioralDDoSActionsResponse
	respData := compactJSON(loadFixtureBytes("testdata/TestBehavioralDDoSAction/BehavioralDDoSActions.json"))
	require.NoError(t, json.Unmarshal([]byte(respData), &result))

	tests := map[string]struct {
		params           ListBehavioralDDoSActionsRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListBehavioralDDoSActionsResponse
		withError        error
	}{
		"200 OK": {
			params:           ListBehavioralDDoSActionsRequest{ConfigID: 43253, Version: 7, PolicyID: "AAAA_12345"},
			responseStatus:   http.StatusOK,
			responseBody:     string(respData),
			expectedPath:     "/appsec/v1/configs/43253/versions/7/security-policies/AAAA_12345/behavioral-ddos",
			expectedResponse: &result,
		},
		"200 OK - empty list": {
			params:           ListBehavioralDDoSActionsRequest{ConfigID: 43253, Version: 7, PolicyID: "AAAA_12345"},
			responseStatus:   http.StatusOK,
			responseBody:     `{"behavioralDdosActions": []}`,
			expectedPath:     "/appsec/v1/configs/43253/versions/7/security-policies/AAAA_12345/behavioral-ddos",
			expectedResponse: &ListBehavioralDDoSActionsResponse{BehavioralDdosActions: []BehavioralDDoSActionDetails{}},
		},
		"500 internal server error": {
			params:         ListBehavioralDDoSActionsRequest{ConfigID: 43253, Version: 7, PolicyID: "AAAA_12345"},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/security-policies/AAAA_12345/behavioral-ddos",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ConfigID": {
			params:    ListBehavioralDDoSActionsRequest{Version: 7, PolicyID: "AAAA_12345"},
			withError: ErrStructValidation,
		},
		"validation error - missing PolicyID": {
			params:    ListBehavioralDDoSActionsRequest{ConfigID: 43253, Version: 7},
			withError: ErrStructValidation,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.ListBehavioralDDoSActions(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestAppSec_GetBehavioralDDoSAction(t *testing.T) {
	t.Parallel()

	const collectionPath = "/appsec/v1/configs/43253/versions/7/security-policies/AAAA_12345/behavioral-ddos"

	tests := map[string]struct {
		params           GetBehavioralDDoSActionRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *BehavioralDDoSActionDetails
		withError        error
		withErrorMsg     string
	}{
		"200 OK": {
			params: GetBehavioralDDoSActionRequest{
				ConfigID:  43253,
				Version:   7,
				PolicyID:  "AAAA_12345",
				ProfileID: 9972,
			},
			responseStatus: http.StatusOK,
			responseBody: `{
                "behavioralDdosActions": [
                    {"profileId": 1234, "action": "deny"},
                    {"profileId": 9972, "action": "alert"}
                ]
            }`,
			expectedPath: collectionPath,
			expectedResponse: &BehavioralDDoSActionDetails{
				ProfileID: 9972,
				Action:    "alert",
			},
		},
		"200 OK - profile not found": {
			params: GetBehavioralDDoSActionRequest{
				ConfigID:  43253,
				Version:   7,
				PolicyID:  "AAAA_12345",
				ProfileID: 9999,
			},
			responseStatus: http.StatusOK,
			responseBody: `{
                "behavioralDdosActions": [
                    {"profileId": 9972, "action": "alert"}
                ]
            }`,
			expectedPath: collectionPath,
			withErrorMsg: "get behavioral DDoS action: profile with ID 9999 not found",
		},
		"500 internal server error": {
			params: GetBehavioralDDoSActionRequest{
				ConfigID:  43253,
				Version:   7,
				PolicyID:  "AAAA_12345",
				ProfileID: 9972,
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   collectionPath,
			withError: &Error{
				Type:       "internal_error",
				Title:      "Internal Server Error",
				Detail:     "Error",
				StatusCode: http.StatusInternalServerError,
			},
		},
		"validation error - missing ProfileID": {
			params: GetBehavioralDDoSActionRequest{
				ConfigID: 43253,
				Version:  7,
				PolicyID: "AAAA_12345",
			},
			withError: ErrStructValidation,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mockServer := httptest.NewTLSServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					assert.Equal(t, test.expectedPath, r.URL.String())
					assert.Equal(t, http.MethodGet, r.Method)

					w.WriteHeader(test.responseStatus)
					_, err := w.Write([]byte(test.responseBody))
					assert.NoError(t, err)
				}),
			)
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)

			result, err := client.GetBehavioralDDoSAction(
				context.Background(),
				test.params,
			)

			if test.withError != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, test.withError)
				return
			}
			if test.withErrorMsg != "" {
				require.Error(t, err)
				assert.EqualError(t, err, test.withErrorMsg)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestAppSec_UpdateBehavioralDDoSAction(t *testing.T) {
	t.Parallel()

	var result BehavioralDDoSActionDetails
	respData := compactJSON(loadFixtureBytes("testdata/TestBehavioralDDoSAction/BehavioralDDoSAction.json"))
	require.NoError(t, json.Unmarshal([]byte(respData), &result))

	tests := map[string]struct {
		params           UpdateBehavioralDDoSActionRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *BehavioralDDoSActionDetails
		withError        error
	}{
		"200 OK": {
			params:           UpdateBehavioralDDoSActionRequest{ConfigID: 43253, Version: 7, PolicyID: "AAAA_12345", ProfileID: 42, Body: UpdateBehavioralDDoSActionBody{Action: "alert"}},
			responseStatus:   http.StatusOK,
			responseBody:     string(respData),
			expectedPath:     "/appsec/v1/configs/43253/versions/7/security-policies/AAAA_12345/behavioral-ddos/42",
			expectedResponse: &result,
		},
		"500 internal server error": {
			params:         UpdateBehavioralDDoSActionRequest{ConfigID: 43253, Version: 7, PolicyID: "AAAA_12345", ProfileID: 42, Body: UpdateBehavioralDDoSActionBody{Action: "alert"}},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/security-policies/AAAA_12345/behavioral-ddos/42",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ProfileID": {
			params:    UpdateBehavioralDDoSActionRequest{ConfigID: 43253, Version: 7, PolicyID: "AAAA_12345", Body: UpdateBehavioralDDoSActionBody{Action: "alert"}},
			withError: ErrStructValidation,
		},
		"validation error - missing PolicyID": {
			params:    UpdateBehavioralDDoSActionRequest{ConfigID: 43253, Version: 7, ProfileID: 42, Body: UpdateBehavioralDDoSActionBody{Action: "alert"}},
			withError: ErrStructValidation,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPut, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.UpdateBehavioralDDoSAction(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}
