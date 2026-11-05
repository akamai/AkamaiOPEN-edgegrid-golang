package edgeworkers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListEnvironments(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		params           ListEnvironmentsRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListEnvironmentsResponse
		withError        func(*testing.T, error)
	}{
		"200 OK - no activeOnly filter": {
			params:         ListEnvironmentsRequest{EdgeWorkerID: 123},
			responseStatus: http.StatusOK,
			responseBody: `{
	"limitedAccessToEnvironments": false,
	"environments": [
		{
			"environmentName": "my-prod-env-1223434",
			"environmentDisplayName": "my-prod-env",
			"profileType": "Production",
			"workspaceName": "my-site-ws-5678",
			"workspaceDisplayName": "my-site-ws",
			"latestVersion": 11,
			"stagingVersion": 10,
			"stagingVersionLink": "/delivery-manager/v1/workspaces/my-site-ws-5678/environments/my-prod-env-1223434/versions/10/generated-rule-tree",
			"productionVersion": 3,
			"productionVersionLink": "/delivery-manager/v1/workspaces/my-site-ws-5678/environments/my-prod-env-1223434/versions/3/generated-rule-tree"
		},
		{
			"environmentName": "my-dev-env-777",
			"environmentDisplayName": "my-dev-env",
			"profileType": "Dev-test",
			"workspaceName": "my-site-ws-5678",
			"workspaceDisplayName": "my-site-ws",
			"latestVersion": 3,
			"devTestVersion": 2,
			"devTestVersionLink": "/delivery-manager/v1/workspaces/my-site-ws-5678/environments/my-dev-env-777/versions/2/generated-rule-tree"
		}
	]
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments?activeOnly=false",
			expectedResponse: &ListEnvironmentsResponse{
				LimitedAccessToEnvironments: false,
				Environments: []Environment{
					{
						EnvironmentName:        "my-prod-env-1223434",
						EnvironmentDisplayName: "my-prod-env",
						ProfileType:            "Production",
						WorkspaceName:          "my-site-ws-5678",
						WorkspaceDisplayName:   "my-site-ws",
						LatestVersion:          11,
						StagingVersion:         ptr.To(int64(10)),
						StagingVersionLink:     ptr.To("/delivery-manager/v1/workspaces/my-site-ws-5678/environments/my-prod-env-1223434/versions/10/generated-rule-tree"),
						ProductionVersion:      ptr.To(int64(3)),
						ProductionVersionLink:  ptr.To("/delivery-manager/v1/workspaces/my-site-ws-5678/environments/my-prod-env-1223434/versions/3/generated-rule-tree"),
					},
					{
						EnvironmentName:        "my-dev-env-777",
						EnvironmentDisplayName: "my-dev-env",
						ProfileType:            "Dev-test",
						WorkspaceName:          "my-site-ws-5678",
						WorkspaceDisplayName:   "my-site-ws",
						LatestVersion:          3,
						DevTestVersion:         ptr.To(int64(2)),
						DevTestVersionLink:     ptr.To("/delivery-manager/v1/workspaces/my-site-ws-5678/environments/my-dev-env-777/versions/2/generated-rule-tree"),
					},
				},
			},
		},
		"200 OK - activeOnly=true": {
			params:         ListEnvironmentsRequest{EdgeWorkerID: 123, ActiveOnly: true},
			responseStatus: http.StatusOK,
			responseBody: `{
	"limitedAccessToEnvironments": true,
	"environments": [
		{
			"environmentName": "my-prod-env-9999",
			"environmentDisplayName": "my-prod-env",
			"profileType": "Production",
			"workspaceName": "another-ws-1111",
			"workspaceDisplayName": "another-ws",
			"latestVersion": 5,
			"stagingVersion": 4,
			"stagingVersionLink": "/delivery-manager/v1/workspaces/another-ws-1111/environments/my-prod-env-9999/versions/4/generated-rule-tree",
			"productionVersion": 3,
			"productionVersionLink": "/delivery-manager/v1/workspaces/another-ws-1111/environments/my-prod-env-9999/versions/3/generated-rule-tree"
		}
	]
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments?activeOnly=true",
			expectedResponse: &ListEnvironmentsResponse{
				LimitedAccessToEnvironments: true,
				Environments: []Environment{
					{
						EnvironmentName:        "my-prod-env-9999",
						EnvironmentDisplayName: "my-prod-env",
						ProfileType:            "Production",
						WorkspaceName:          "another-ws-1111",
						WorkspaceDisplayName:   "another-ws",
						LatestVersion:          5,
						StagingVersion:         ptr.To(int64(4)),
						StagingVersionLink:     ptr.To("/delivery-manager/v1/workspaces/another-ws-1111/environments/my-prod-env-9999/versions/4/generated-rule-tree"),
						ProductionVersion:      ptr.To(int64(3)),
						ProductionVersionLink:  ptr.To("/delivery-manager/v1/workspaces/another-ws-1111/environments/my-prod-env-9999/versions/3/generated-rule-tree"),
					},
				},
			},
		},
		"500 internal server error": {
			params:         ListEnvironmentsRequest{EdgeWorkerID: 123},
			responseStatus: http.StatusInternalServerError,
			responseBody: `{
	"type": "/edgeworkers/error-types/edgeworkers-server-error",
	"title": "An unexpected error has occurred.",
	"detail": "Error processing request",
	"instance": "/edgeworkers/error-instances/abc",
	"status": 500,
	"errorCode": "EW4303"
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments?activeOnly=false",
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrListEnvironments), "want: %s; got %s", ErrListEnvironments, err)
				want := &Error{
					Type:      "/edgeworkers/error-types/edgeworkers-server-error",
					Title:     "An unexpected error has occurred.",
					Detail:    "Error processing request",
					Instance:  "/edgeworkers/error-instances/abc",
					Status:    500,
					ErrorCode: "EW4303",
				}
				assert.True(t, errors.Is(err, want), "want: %s; got %s", want, err)
			},
		},
		"404 resource not found": {
			params:         ListEnvironmentsRequest{EdgeWorkerID: 123},
			responseStatus: http.StatusNotFound,
			responseBody: `{
	"type": "/edgeworkers/error-types/edgeworkers-not-found",
	"title": "The given resource could not be found.",
	"detail": "Unable to find the requested EdgeWorker ID",
	"instance": "/edgeworkers/error-instances/abc",
	"status": 404,
	"errorCode": "EW2002"
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments?activeOnly=false",
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrListEnvironments), "want: %s; got %s", ErrListEnvironments, err)
				want := &Error{
					Type:      "/edgeworkers/error-types/edgeworkers-not-found",
					Title:     "The given resource could not be found.",
					Detail:    "Unable to find the requested EdgeWorker ID",
					Instance:  "/edgeworkers/error-instances/abc",
					Status:    404,
					ErrorCode: "EW2002",
				}
				assert.True(t, errors.Is(err, want), "want: %s; got %s", want, err)
			},
		},
		"validation error - missing EdgeWorkerID": {
			params: ListEnvironmentsRequest{},
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrStructValidation), "want: %s; got: %s", ErrStructValidation, err)
				assert.Containsf(t, err.Error(), "EdgeWorkerID: cannot be blank", "want: %s; got: %s", ErrStructValidation, err)
			},
		},
		"403 environments API not enabled - EW0601": {
			params:         ListEnvironmentsRequest{EdgeWorkerID: 123},
			responseStatus: http.StatusForbidden,
			responseBody: `{
	"type": "/edgeworkers/error-types/edgeworkers-forbidden",
	"title": "Environments API is not enabled for this account.",
	"detail": "Environments API is not enabled for this account.",
	"instance": "/edgeworkers/error-instances/abc",
	"status": 403,
	"errorCode": "EW0601"
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments?activeOnly=false",
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrListEnvironments), "want: %s; got %s", ErrListEnvironments, err)
				want := &Error{
					Type:      "/edgeworkers/error-types/edgeworkers-forbidden",
					Title:     "Environments API is not enabled for this account.",
					Detail:    "Environments API is not enabled for this account.",
					Instance:  "/edgeworkers/error-instances/abc",
					Status:    403,
					ErrorCode: "EW0601",
				}
				assert.True(t, errors.Is(err, want), "want: %s; got %s", want, err)
				assert.True(t, errors.Is(err, ErrEnvironmentsAPINotEnabled), "want: %s; got %s", ErrEnvironmentsAPINotEnabled, err)
			},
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
			result, err := client.ListEnvironments(context.Background(), test.params)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestListEdgeWorkerLocationsForEnvironment(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		params           ListEdgeWorkerLocationsForEnvironmentRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListEdgeWorkerLocationsForEnvironmentResponse
		withError        func(*testing.T, error)
	}{
		"200 OK": {
			params: ListEdgeWorkerLocationsForEnvironmentRequest{
				EdgeWorkerID:       123,
				WorkspaceName:      "my-site-ws-5678",
				EnvironmentName:    "my-prod-env-1223434",
				EnvironmentVersion: 10,
			},
			responseStatus: http.StatusOK,
			responseBody: `{
	"locations": [
		{
			"location": "/rules/children/12/children/46/behaviors/0",
			"continueOnError": false
		},
		{
			"location": "/rules/children/12/children/2/behaviors/1",
			"continueOnError": false
		},
		{
			"location": "/rules/behaviors/3",
			"continueOnError": true
		}
	]
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments/edgeworker-locations?environmentName=my-prod-env-1223434&environmentVersion=10&workspaceName=my-site-ws-5678",
			expectedResponse: &ListEdgeWorkerLocationsForEnvironmentResponse{
				Locations: []EdgeWorkerLocation{
					{Location: "/rules/children/12/children/46/behaviors/0", ContinueOnError: false},
					{Location: "/rules/children/12/children/2/behaviors/1", ContinueOnError: false},
					{Location: "/rules/behaviors/3", ContinueOnError: true},
				},
			},
		},
		"500 internal server error": {
			params: ListEdgeWorkerLocationsForEnvironmentRequest{
				EdgeWorkerID:       123,
				WorkspaceName:      "my-site-ws-5678",
				EnvironmentName:    "my-prod-env-1223434",
				EnvironmentVersion: 10,
			},
			responseStatus: http.StatusInternalServerError,
			responseBody: `{
	"type": "/edgeworkers/error-types/edgeworkers-server-error",
	"title": "An unexpected error has occurred.",
	"detail": "Error processing request",
	"instance": "/edgeworkers/error-instances/abc",
	"status": 500,
	"errorCode": "EW4303"
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments/edgeworker-locations?environmentName=my-prod-env-1223434&environmentVersion=10&workspaceName=my-site-ws-5678",
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrListEdgeWorkerLocationsForEnvironment), "want: %s; got %s", ErrListEdgeWorkerLocationsForEnvironment, err)
				want := &Error{
					Type:      "/edgeworkers/error-types/edgeworkers-server-error",
					Title:     "An unexpected error has occurred.",
					Detail:    "Error processing request",
					Instance:  "/edgeworkers/error-instances/abc",
					Status:    500,
					ErrorCode: "EW4303",
				}
				assert.True(t, errors.Is(err, want), "want: %s; got %s", want, err)
			},
		},
		"404 resource not found": {
			params: ListEdgeWorkerLocationsForEnvironmentRequest{
				EdgeWorkerID:       123,
				WorkspaceName:      "my-site-ws-5678",
				EnvironmentName:    "my-prod-env-1223434",
				EnvironmentVersion: 10,
			},
			responseStatus: http.StatusNotFound,
			responseBody: `{
	"type": "/edgeworkers/error-types/edgeworkers-not-found",
	"title": "The given resource could not be found.",
	"detail": "Unable to find the requested EdgeWorker ID",
	"instance": "/edgeworkers/error-instances/abc",
	"status": 404,
	"errorCode": "EW2002"
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments/edgeworker-locations?environmentName=my-prod-env-1223434&environmentVersion=10&workspaceName=my-site-ws-5678",
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrListEdgeWorkerLocationsForEnvironment), "want: %s; got %s", ErrListEdgeWorkerLocationsForEnvironment, err)
				want := &Error{
					Type:      "/edgeworkers/error-types/edgeworkers-not-found",
					Title:     "The given resource could not be found.",
					Detail:    "Unable to find the requested EdgeWorker ID",
					Instance:  "/edgeworkers/error-instances/abc",
					Status:    404,
					ErrorCode: "EW2002",
				}
				assert.True(t, errors.Is(err, want), "want: %s; got %s", want, err)
			},
		},
		"validation error - missing required fields": {
			params: ListEdgeWorkerLocationsForEnvironmentRequest{},
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrStructValidation), "want: %s; got: %s", ErrStructValidation, err)
				assert.Containsf(t, err.Error(), "EdgeWorkerID: cannot be blank", "want: %s; got: %s", ErrStructValidation, err)
				assert.Containsf(t, err.Error(), "WorkspaceName: cannot be blank", "want: %s; got: %s", ErrStructValidation, err)
				assert.Containsf(t, err.Error(), "EnvironmentName: cannot be blank", "want: %s; got: %s", ErrStructValidation, err)
				assert.Containsf(t, err.Error(), "EnvironmentVersion: cannot be blank", "want: %s; got: %s", ErrStructValidation, err)
			},
		},
		"403 environments API not enabled - EW0601": {
			params: ListEdgeWorkerLocationsForEnvironmentRequest{
				EdgeWorkerID:       123,
				WorkspaceName:      "my-site-ws-5678",
				EnvironmentName:    "my-prod-env-1223434",
				EnvironmentVersion: 10,
			},
			responseStatus: http.StatusForbidden,
			responseBody: `{
	"type": "/edgeworkers/error-types/edgeworkers-forbidden",
	"title": "Environments API is not enabled for this account.",
	"detail": "Environments API is not enabled for this account.",
	"instance": "/edgeworkers/error-instances/abc",
	"status": 403,
	"errorCode": "EW0601"
}`,
			expectedPath: "/edgeworkers/v1/ids/123/environments/edgeworker-locations?environmentName=my-prod-env-1223434&environmentVersion=10&workspaceName=my-site-ws-5678",
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrListEdgeWorkerLocationsForEnvironment), "want: %s; got %s", ErrListEdgeWorkerLocationsForEnvironment, err)
				want := &Error{
					Type:      "/edgeworkers/error-types/edgeworkers-forbidden",
					Title:     "Environments API is not enabled for this account.",
					Detail:    "Environments API is not enabled for this account.",
					Instance:  "/edgeworkers/error-instances/abc",
					Status:    403,
					ErrorCode: "EW0601",
				}
				assert.True(t, errors.Is(err, want), "want: %s; got %s", want, err)
				assert.True(t, errors.Is(err, ErrEnvironmentsAPINotEnabled), "want: %s; got %s", ErrEnvironmentsAPINotEnabled, err)
			},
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
			result, err := client.ListEdgeWorkerLocationsForEnvironment(context.Background(), test.params)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}
