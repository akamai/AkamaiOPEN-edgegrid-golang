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

func TestAppSec_ListBehavioralDDoSProfiles(t *testing.T) {
	t.Parallel()

	var result ListBehavioralDDoSProfilesResponse
	respData := compactJSON(loadFixtureBytes("testdata/TestBehavioralDDoS/BehavioralDDoSProfiles.json"))
	require.NoError(t, json.Unmarshal([]byte(respData), &result))

	tests := map[string]struct {
		params           ListBehavioralDDoSProfilesRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListBehavioralDDoSProfilesResponse
		withError        error
	}{
		"200 OK": {
			params:           ListBehavioralDDoSProfilesRequest{ConfigID: 43253, Version: 7},
			responseStatus:   http.StatusOK,
			responseBody:     string(respData),
			expectedPath:     "/appsec/v1/configs/43253/versions/7/behavioral-ddos",
			expectedResponse: &result,
		},
		"200 OK - empty list": {
			params:           ListBehavioralDDoSProfilesRequest{ConfigID: 43253, Version: 7},
			responseStatus:   http.StatusOK,
			responseBody:     `{"behavioralDdosProfiles": []}`,
			expectedPath:     "/appsec/v1/configs/43253/versions/7/behavioral-ddos",
			expectedResponse: &ListBehavioralDDoSProfilesResponse{BehavioralDdosProfiles: []BehavioralDDoSProfileDetails{}},
		},
		"500 internal server error": {
			params:         ListBehavioralDDoSProfilesRequest{ConfigID: 43253, Version: 7},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/behavioral-ddos",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ConfigID": {
			params:    ListBehavioralDDoSProfilesRequest{Version: 7},
			withError: ErrStructValidation,
		},
		"validation error - missing Version": {
			params:    ListBehavioralDDoSProfilesRequest{ConfigID: 43253},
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
			result, err := client.ListBehavioralDDoSProfiles(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestAppSec_GetBehavioralDDoSProfile(t *testing.T) {
	t.Parallel()

	var result BehavioralDDoSProfileDetails
	respData := compactJSON(loadFixtureBytes("testdata/TestBehavioralDDoS/BehavioralDDoSProfile.json"))
	require.NoError(t, json.Unmarshal([]byte(respData), &result))

	tests := map[string]struct {
		params           GetBehavioralDDoSProfileRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *BehavioralDDoSProfileDetails
		withError        error
	}{
		"200 OK": {
			params:           GetBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7, ProfileID: 42},
			responseStatus:   http.StatusOK,
			responseBody:     string(respData),
			expectedPath:     "/appsec/v1/configs/43253/versions/7/behavioral-ddos/42",
			expectedResponse: &result,
		},
		"500 internal server error": {
			params:         GetBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7, ProfileID: 42},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/behavioral-ddos/42",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ProfileID": {
			params:    GetBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7},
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
			result, err := client.GetBehavioralDDoSProfile(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestBDEProfileTimestamps(t *testing.T) {
	t.Parallel()

	raw := `{
		"profileId": 42,
		"name": "ts-test",
		"sensitivity": "MODERATE",
		"createDate": "2026-05-13T21:17:15Z",
		"updateDate": "2026-10-14T20:57:55Z",
		"suspend": {"hostnames": ["example.com"], "fromDate": "2026-09-07T01:01:15Z", "toDate": "2026-10-21T01:01:15Z"}
	}`
	var p BehavioralDDoSProfileDetails
	require.NoError(t, json.Unmarshal([]byte(raw), &p))
	assert.Equal(t, "2026-05-13T21:17:15Z", p.CreateDate)
	assert.Equal(t, "2026-10-14T20:57:55Z", p.UpdateDate)
	require.NotNil(t, p.Suspend)
	assert.Equal(t, "2026-09-07T01:01:15Z", p.Suspend.FromDate)
	assert.Equal(t, "2026-10-21T01:01:15Z", p.Suspend.ToDate)
}

func TestBDESensitivityValues(t *testing.T) {
	t.Parallel()

	for _, sens := range []string{"CONSERVATIVE", "MODERATE", "STRICT"} {
		raw := `{"profileId": 1, "name": "s", "sensitivity": "` + sens + `"}`
		var p BehavioralDDoSProfileDetails
		require.NoError(t, json.Unmarshal([]byte(raw), &p))
		assert.Equal(t, sens, p.Sensitivity)
	}
}

func TestBDEBypassConditionRoundtrip(t *testing.T) {
	t.Parallel()

	pmTrue := true
	checkIPs := "connecting"
	raw, err := json.Marshal(BDEBypassCondition{
		AtomicConditions: []BDEAtomicCondition{
			{Type: "RequestHeaderCondition", Names: []string{"x-bypass"}, Values: []string{"v"}, PositiveMatch: &pmTrue},
			{Type: "NetworkListCondition", CheckIPs: &checkIPs, Values: []string{"110999_BARTUNGEO2"}, PositiveMatch: &pmTrue},
		},
	})
	require.NoError(t, err)

	var got BDEBypassConditionResp
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Len(t, got.AtomicConditions, 2)
	assert.Equal(t, "RequestHeaderCondition", got.AtomicConditions[0].Type)
	assert.True(t, got.AtomicConditions[0].PositiveMatch)
	assert.Nil(t, got.AtomicConditions[0].CheckIPs)
	assert.Equal(t, "NetworkListCondition", got.AtomicConditions[1].Type)
	require.NotNil(t, got.AtomicConditions[1].CheckIPs)
	assert.Equal(t, "connecting", *got.AtomicConditions[1].CheckIPs)
	assert.True(t, got.AtomicConditions[1].PositiveMatch)
}

func TestBDEBypassConditionPositiveMatchFalse(t *testing.T) {
	t.Parallel()

	pmFalse := false
	raw, err := json.Marshal(BDEBypassCondition{
		AtomicConditions: []BDEAtomicCondition{
			{Type: "RequestHeaderCondition", Values: []string{"v"}, PositiveMatch: &pmFalse},
		},
	})
	require.NoError(t, err)
	var got BDEBypassConditionResp
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Len(t, got.AtomicConditions, 1)
	assert.False(t, got.AtomicConditions[0].PositiveMatch)
}

func TestBDEBypassConditionIndex(t *testing.T) {
	t.Parallel()

	idx0, idx1 := int64(0), int64(1)
	raw, err := json.Marshal(BDEBypassCondition{
		AtomicConditions: []BDEAtomicCondition{
			{Type: "RequestHeaderCondition", Values: []string{"a"}, Index: &idx0},
			{Type: "NetworkListCondition", Values: []string{"b"}, Index: &idx1},
		},
	})
	require.NoError(t, err)
	var got BDEBypassConditionResp
	require.NoError(t, json.Unmarshal(raw, &got))
	assert.Equal(t, int64(0), got.AtomicConditions[0].Index)
	assert.Equal(t, int64(1), got.AtomicConditions[1].Index)
}

func TestBDELockVersionIgnored(t *testing.T) {
	t.Parallel()

	// lockVersion is an internal field not exposed by the open API; it should be silently ignored.
	raw := `{"profileId": 42, "name": "lv", "lockVersion": 3}`
	var p BehavioralDDoSProfileDetails
	require.NoError(t, json.Unmarshal([]byte(raw), &p))
	assert.Equal(t, int64(42), p.ProfileID)
	assert.Equal(t, "lv", p.Name)
}

func TestAppSec_CreateBehavioralDDoSProfile(t *testing.T) {
	t.Parallel()

	var result BehavioralDDoSProfileDetails
	respData := compactJSON(loadFixtureBytes("testdata/TestBehavioralDDoS/BehavioralDDoSProfile.json"))
	require.NoError(t, json.Unmarshal([]byte(respData), &result))

	tests := map[string]struct {
		params           CreateBehavioralDDoSProfileRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *BehavioralDDoSProfileDetails
		withError        error
	}{
		"201 Created": {
			params: CreateBehavioralDDoSProfileRequest{
				ConfigID: 43253,
				Version:  7,
				Body: BehavioralDDoSProfileDetails{
					Name:        "Test BDE Profile",
					Sensitivity: "HIGH",
					Hostnames:   []string{"www.example.com"},
				},
			},
			responseStatus:   http.StatusCreated,
			responseBody:     string(respData),
			expectedPath:     "/appsec/v1/configs/43253/versions/7/behavioral-ddos",
			expectedResponse: &result,
		},
		"500 internal server error": {
			params: CreateBehavioralDDoSProfileRequest{
				ConfigID: 43253,
				Version:  7,
				Body: BehavioralDDoSProfileDetails{
					Name: "Test BDE Profile",
				},
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/behavioral-ddos",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ConfigID": {
			params:    CreateBehavioralDDoSProfileRequest{Version: 7},
			withError: ErrStructValidation,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.CreateBehavioralDDoSProfile(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestAppSec_UpdateBehavioralDDoSProfile(t *testing.T) {
	t.Parallel()

	var result BehavioralDDoSProfileDetails
	respData := compactJSON(loadFixtureBytes("testdata/TestBehavioralDDoS/BehavioralDDoSProfile.json"))
	require.NoError(t, json.Unmarshal([]byte(respData), &result))

	tests := map[string]struct {
		params           UpdateBehavioralDDoSProfileRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *BehavioralDDoSProfileDetails
		withError        error
	}{
		"200 OK": {
			params: UpdateBehavioralDDoSProfileRequest{
				ConfigID:  43253,
				Version:   7,
				ProfileID: 42,
				Body: BehavioralDDoSProfileDetails{
					Name:        "Updated BDE Profile",
					Sensitivity: "MEDIUM",
				},
			},
			responseStatus:   http.StatusOK,
			responseBody:     string(respData),
			expectedPath:     "/appsec/v1/configs/43253/versions/7/behavioral-ddos/42",
			expectedResponse: &result,
		},
		"500 internal server error": {
			params: UpdateBehavioralDDoSProfileRequest{
				ConfigID:  43253,
				Version:   7,
				ProfileID: 42,
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/behavioral-ddos/42",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ProfileID": {
			params:    UpdateBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7},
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
			result, err := client.UpdateBehavioralDDoSProfile(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestAppSec_DeleteBehavioralDDoSProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		params         DeleteBehavioralDDoSProfileRequest
		responseStatus int
		responseBody   string
		expectedPath   string
		withError      error
	}{
		"204 No Content": {
			params:         DeleteBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7, ProfileID: 42},
			responseStatus: http.StatusNoContent,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/behavioral-ddos/42",
		},
		"500 internal server error": {
			params:         DeleteBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7, ProfileID: 42},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"internal_error","title":"Internal Server Error","detail":"Error"}`,
			expectedPath:   "/appsec/v1/configs/43253/versions/7/behavioral-ddos/42",
			withError:      &Error{Type: "internal_error", Title: "Internal Server Error", Detail: "Error", StatusCode: http.StatusInternalServerError},
		},
		"validation error - missing ProfileID": {
			params:    DeleteBehavioralDDoSProfileRequest{ConfigID: 43253, Version: 7},
			withError: ErrStructValidation,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodDelete, r.Method)
				w.WriteHeader(test.responseStatus)
				if test.responseBody != "" {
					_, err := w.Write([]byte(test.responseBody))
					assert.NoError(t, err)
				}
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			err := client.DeleteBehavioralDDoSProfile(context.Background(), test.params)
			if test.withError != nil {
				assert.True(t, errors.Is(err, test.withError), "want: %s; got: %s", test.withError, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
