package cloudaccess

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v13/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetAccessKeyVersionAssociations(t *testing.T) {
	tests := map[string]struct {
		request          GetAccessKeyVersionAssociationsRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *GetAccessKeyVersionAssociationsResponse
		withError        func(*testing.T, error)
	}{
		"200 OK": {
			request:        GetAccessKeyVersionAssociationsRequest{AccessKeyUID: 123, Version: 1},
			responseStatus: http.StatusOK,
			responseBody: `
			{
				"accessKeyUid": 123,
				"version": 1,
				"associations": [
					{
						"properties": [
							{
								"propertyId": "prp_200073086",
								"propertyName": "sales.west",
								"stagingVersion": 1,
								"productionVersion": 2
							}
						],
						"environments": [
							{
								"workspaceName": "my-site-ws1",
								"workspaceDisplayName": "my site1",
								"environmentName": "my-prod-env-1",
								"environmentDisplayName": "my prod env1",
								"stagingVersion": 1,
								"productionVersion": 2
							}
						]
					}
				]
			}`,
			expectedPath: "/cam/v1/access-keys/123/versions/1/associations",
			expectedResponse: &GetAccessKeyVersionAssociationsResponse{
				AccessKeyUID: 123,
				Version:      1,
				Associations: []UsageAssociations{
					{
						Properties: []AssociatedProperty{
							{
								PropertyID:        "prp_200073086",
								PropertyName:      "sales.west",
								StagingVersion:    ptr.To(int64(1)),
								ProductionVersion: ptr.To(int64(2)),
							},
						},
						Environments: []AssociatedEnvironment{
							{
								WorkspaceName:          "my-site-ws1",
								WorkspaceDisplayName:   "my site1",
								EnvironmentName:        "my-prod-env-1",
								EnvironmentDisplayName: "my prod env1",
								StagingVersion:         ptr.To(int64(1)),
								ProductionVersion:      ptr.To(int64(2)),
							},
						},
					},
				},
			},
		},
		"missing required params - validation error": {
			request: GetAccessKeyVersionAssociationsRequest{},
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrGetAccessKeyVersionAssociations)
				assert.ErrorIs(t, err, ErrStructValidation)
				assert.Equal(t, "get access key version associations: struct validation: AccessKeyUID: cannot be blank\nVersion: cannot be blank", err.Error())
			},
		},
		"500 internal server error": {
			request:        GetAccessKeyVersionAssociationsRequest{AccessKeyUID: 123, Version: 1},
			responseStatus: http.StatusInternalServerError,
			responseBody: `
			{
				"type": "internal-server-error",
				"title": "Internal Server Error",
				"detail": "Error processing request",
				"instance": "TestInstances",
				"status": 500
			}`,
			expectedPath: "/cam/v1/access-keys/123/versions/1/associations",
			withError: func(t *testing.T, err error) {
				want := &Error{
					Type:     "internal-server-error",
					Title:    "Internal Server Error",
					Detail:   "Error processing request",
					Instance: "TestInstances",
					Status:   500,
				}
				assert.ErrorIs(t, err, ErrGetAccessKeyVersionAssociations)
				assert.True(t, errors.Is(err, want), "want: %s; got: %s", want, err)
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.GetAccessKeyVersionAssociations(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}
