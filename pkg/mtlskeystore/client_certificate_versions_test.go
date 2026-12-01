package mtlskeystore

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/test"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRotateClientCertificateVersion(t *testing.T) {
	tests := map[string]struct {
		request          RotateClientCertificateVersionRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *RotateClientCertificateVersionResponse
		withError        func(*testing.T, error)
	}{
		"201- Successful Rotate client certificate version": {
			request: RotateClientCertificateVersionRequest{
				CertificateID: 123,
			},
			responseStatus: http.StatusCreated,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions",
			responseBody: `{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "expiryDate": "2024-08-21T04:35:21Z",
				  "issuedDate": "2024-05-21T04:35:21Z",
				  "issuer": "1360 Account CA G366",
				  "keyAlgorithm": "RSA",
				  "keySizeInBytes": "2048",
				  "signatureAlgorithm": "SHA256_WITH_RSA",
				  "status": "DEPLOYMENT_PENDING",
				  "subject": "/C=US/O=Akamai Technologies/OU=KMI/CN=/",
				  "validation": {
					"errors": [],
					"warnings": []
				  },
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128"
			}`,
			expectedResponse: &RotateClientCertificateVersionResponse{
				Version:     4,
				VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
				CertificateBlock: &CertificateBlock{
					Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					KeyAlgorithm: "RSA",
					TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
				},
				CreatedBy:          "jperez",
				CreatedDate:        test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
				ExpiryDate:         ptr.To(test.NewTimeFromString(t, "2024-08-21T04:35:21Z")),
				IssuedDate:         ptr.To(test.NewTimeFromString(t, "2024-05-21T04:35:21Z")),
				Issuer:             ptr.To("1360 Account CA G366"),
				KeyAlgorithm:       "RSA",
				KeySizeInBytes:     ptr.To("2048"),
				SignatureAlgorithm: ptr.To("SHA256_WITH_RSA"),
				Status:             "DEPLOYMENT_PENDING",
				Subject:            ptr.To("/C=US/O=Akamai Technologies/OU=KMI/CN=/"),
			},
		},
		"Validation error - missing CertificateID": {
			request: RotateClientCertificateVersionRequest{},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "rotating client certificate version: validation failed: CertificateID: cannot be blank", err.Error())
			},
		},
		"Error Response 404 - Client Certificate not found": {
			request: RotateClientCertificateVersionRequest{
				CertificateID: 123,
			},
			responseStatus: http.StatusNotFound,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions",
			responseBody: `
				{
				  "detail": "The requested resource could not be found on the server.",
				  "field": "certificateId",
				  "instance": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "problemId": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "status": 404,
				  "title": "Resource Not Found",
				  "type": "resource-not-found",
				  "value": "180131"
				}`,
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrClientCertificateNotFound))
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				w.WriteHeader(tc.responseStatus)
				_, err := w.Write([]byte(tc.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.RotateClientCertificateVersion(context.Background(), tc.request)

			if tc.withError != nil {
				tc.withError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedResponse, result)
		})
	}
}

func TestGetClientCertificateVersions(t *testing.T) {
	tests := map[string]struct {
		request          ListClientCertificateVersionsRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListClientCertificateVersionsResponse
		withError        func(*testing.T, error)
	}{
		"200 - Successful get client certificate versions": {
			request: ListClientCertificateVersionsRequest{
				CertificateID: 123,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions",
			responseBody: `{
			  "versions": [
				{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "expiryDate": "2024-08-21T04:35:21Z",
				  "issuedDate": "2024-05-21T04:35:21Z",
				  "issuer": "1360 Account CA G366",
				  "keyAlgorithm": "RSA",
				  "keySizeInBytes": "2048",
				  "signatureAlgorithm": "SHA256_WITH_RSA",
				  "status": "DEPLOYMENT_PENDING",
				  "subject": "/C=US/O=Akamai Technologies/OU=KMI/CN=/",
				  "validation": {
					"errors": [],
					"warnings": []
				  },
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128"
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:     4,
						VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
						CertificateBlock: &CertificateBlock{
							Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
							KeyAlgorithm: "RSA",
							TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
						},
						CreatedBy:          "jperez",
						CreatedDate:        test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						ExpiryDate:         ptr.To(test.NewTimeFromString(t, "2024-08-21T04:35:21Z")),
						IssuedDate:         ptr.To(test.NewTimeFromString(t, "2024-05-21T04:35:21Z")),
						Issuer:             ptr.To("1360 Account CA G366"),
						KeyAlgorithm:       "RSA",
						KeySizeInBytes:     ptr.To("2048"),
						SignatureAlgorithm: ptr.To("SHA256_WITH_RSA"),
						Status:             "DEPLOYMENT_PENDING",
						Subject:            ptr.To("/C=US/O=Akamai Technologies/OU=KMI/CN=/"),
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
					},
				},
			},
		},
		"200 - Successful get client certificate versions with associated properties": {
			request: ListClientCertificateVersionsRequest{
				CertificateID:               123,
				IncludeAssociatedProperties: true,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions?includeAssociatedProperties=true",
			responseBody: `{
			  "versions": [
				{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "expiryDate": "2024-08-21T04:35:21Z",
				  "issuedDate": "2024-05-21T04:35:21Z",
				  "issuer": "1360 Account CA G366",
				  "keyAlgorithm": "RSA",
				  "keySizeInBytes": "2048",
				  "signatureAlgorithm": "SHA256_WITH_RSA",
				  "status": "DEPLOYMENT_PENDING",
				  "subject": "/C=US/O=Akamai Technologies/OU=KMI/CN=/",
				  "validation": {
					"errors": [],
					"warnings": []
				  },
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128",
				  "properties": [
					{
					  "assetId": 111111,
					  "groupId": 222222,
					  "propertyName": "propertyName",
					  "propertyVersion": 3
					}
				  ]
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:     4,
						VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
						CertificateBlock: &CertificateBlock{
							Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
							KeyAlgorithm: "RSA",
							TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
						},
						CreatedBy:          "jperez",
						CreatedDate:        test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						ExpiryDate:         ptr.To(test.NewTimeFromString(t, "2024-08-21T04:35:21Z")),
						IssuedDate:         ptr.To(test.NewTimeFromString(t, "2024-05-21T04:35:21Z")),
						Issuer:             ptr.To("1360 Account CA G366"),
						KeyAlgorithm:       "RSA",
						KeySizeInBytes:     ptr.To("2048"),
						SignatureAlgorithm: ptr.To("SHA256_WITH_RSA"),
						Status:             "DEPLOYMENT_PENDING",
						Subject:            ptr.To("/C=US/O=Akamai Technologies/OU=KMI/CN=/"),
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
						AssociatedProperties: []AssociatedProperty{
							{
								AssetID:         111111,
								GroupID:         222222,
								PropertyName:    "propertyName",
								PropertyVersion: 3,
							},
						},
					},
				},
			},
		},
		"200 - Successful get client certificate versions with associated properties and property associations": {
			request: ListClientCertificateVersionsRequest{
				CertificateID:               123,
				IncludeAssociatedProperties: true,
				IncludeAssociations:         true,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions?includeAssociatedProperties=true&includeAssociations=true",
			responseBody: `{
			  "versions": [
				{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "expiryDate": "2024-08-21T04:35:21Z",
				  "issuedDate": "2024-05-21T04:35:21Z",
				  "issuer": "1360 Account CA G366",
				  "keyAlgorithm": "RSA",
				  "keySizeInBytes": "2048",
				  "signatureAlgorithm": "SHA256_WITH_RSA",
				  "status": "DEPLOYMENT_PENDING",
				  "subject": "/C=US/O=Akamai Technologies/OU=KMI/CN=/",
				  "validation": {
					"errors": [],
					"warnings": []
				  },
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128",
				  "associations": {
					"properties": [
					  {
						"assetId": 111111,
						"groupId": 222222,
						"propertyName": "sales.west",
						"propertyVersion": 70
					  }
					]
				  }
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:     4,
						VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
						CertificateBlock: &CertificateBlock{
							Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
							KeyAlgorithm: "RSA",
							TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
						},
						CreatedBy:          "jperez",
						CreatedDate:        test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						ExpiryDate:         ptr.To(test.NewTimeFromString(t, "2024-08-21T04:35:21Z")),
						IssuedDate:         ptr.To(test.NewTimeFromString(t, "2024-05-21T04:35:21Z")),
						Issuer:             ptr.To("1360 Account CA G366"),
						KeyAlgorithm:       "RSA",
						KeySizeInBytes:     ptr.To("2048"),
						SignatureAlgorithm: ptr.To("SHA256_WITH_RSA"),
						Status:             "DEPLOYMENT_PENDING",
						Subject:            ptr.To("/C=US/O=Akamai Technologies/OU=KMI/CN=/"),
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
						Associations: &CertificateVersionAssociations{
							Properties: []AssociatedProperty{
								{
									AssetID:         111111,
									GroupID:         222222,
									PropertyName:    "sales.west",
									PropertyVersion: 70,
								},
							},
						},
					},
				},
			},
		},
		"200 - Successful get client certificate versions with property associations": {
			request: ListClientCertificateVersionsRequest{
				CertificateID:       123,
				IncludeAssociations: true,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions?includeAssociations=true",
			responseBody: `{
			  "versions": [
				{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "keyAlgorithm": "RSA",
				  "status": "DEPLOYED",
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128",
				  "validation": {"errors": [], "warnings": []},
				  "associations": {
					"properties": [
					  {
						"assetId": 111111,
						"groupId": 222222,
						"propertyName": "sales.west",
						"propertyVersion": 70
					  }
					]
				  }
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:     4,
						VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
						CertificateBlock: &CertificateBlock{
							Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
							KeyAlgorithm: "RSA",
							TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
						},
						CreatedBy:    "jperez",
						CreatedDate:  test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						KeyAlgorithm: "RSA",
						Status:       "DEPLOYED",
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
						Associations: &CertificateVersionAssociations{
							Properties: []AssociatedProperty{
								{
									AssetID:         111111,
									GroupID:         222222,
									PropertyName:    "sales.west",
									PropertyVersion: 70,
								},
							},
						},
					},
				},
			},
		},
		"200 - Successful get client certificate versions with environment associations": {
			request: ListClientCertificateVersionsRequest{
				CertificateID:       123,
				IncludeAssociations: true,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions?includeAssociations=true",
			responseBody: `{
			  "versions": [
				{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "keyAlgorithm": "RSA",
				  "status": "DEPLOYED",
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128",
				  "validation": {"errors": [], "warnings": []},
				  "associations": {
					"environments": [
					  {
						"workspaceDisplayName": "My Site Workspace",
						"workspaceName": "my-site-ws1",
						"environmentDisplayName": "My Production Environment",
						"environmentName": "my-prod-env-1",
						"environmentVersion": 2
					  }
					]
				  }
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:     4,
						VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
						CertificateBlock: &CertificateBlock{
							Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
							KeyAlgorithm: "RSA",
							TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
						},
						CreatedBy:    "jperez",
						CreatedDate:  test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						KeyAlgorithm: "RSA",
						Status:       "DEPLOYED",
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
						Associations: &CertificateVersionAssociations{
							Environments: []AssociatedEnvironment{
								{
									WorkspaceDisplayName:   ptr.To("My Site Workspace"),
									WorkspaceName:          "my-site-ws1",
									EnvironmentDisplayName: ptr.To("My Production Environment"),
									EnvironmentName:        "my-prod-env-1",
									EnvironmentVersion:     2,
								},
							},
						},
					},
				},
			},
		},
		"200 - Successful get client certificate versions with property and environment associations": {
			request: ListClientCertificateVersionsRequest{
				CertificateID:       123,
				IncludeAssociations: true,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions?includeAssociations=true",
			responseBody: `{
			  "versions": [
				{
				  "certificateBlock": {
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"keyAlgorithm": "RSA",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
				  },
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "keyAlgorithm": "RSA",
				  "status": "DEPLOYED",
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128",
				  "validation": {"errors": [], "warnings": []},
				  "associations": {
					"properties": [
					  {
						"assetId": 111111,
						"groupId": 222222,
						"propertyName": "sales.west",
						"propertyVersion": 70
					  }
					],
					"environments": [
					  {
						"workspaceName": "my-site-ws1",
						"environmentName": "my-prod-env-1",
						"environmentVersion": 2
					  }
					]
				  }
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:     4,
						VersionGUID: "13d16e57-22fa-4475-af0a-b2b745115128",
						CertificateBlock: &CertificateBlock{
							Certificate:  "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
							KeyAlgorithm: "RSA",
							TrustChain:   "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
						},
						CreatedBy:    "jperez",
						CreatedDate:  test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						KeyAlgorithm: "RSA",
						Status:       "DEPLOYED",
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
						Associations: &CertificateVersionAssociations{
							Properties: []AssociatedProperty{
								{
									AssetID:         111111,
									GroupID:         222222,
									PropertyName:    "sales.west",
									PropertyVersion: 70,
								},
							},
							Environments: []AssociatedEnvironment{
								{
									WorkspaceName:      "my-site-ws1",
									EnvironmentName:    "my-prod-env-1",
									EnvironmentVersion: 2,
								},
							},
						},
					},
				},
			},
		},
		"200 - Successful get client certificate versions with associations - no associations": {
			request: ListClientCertificateVersionsRequest{
				CertificateID:       123,
				IncludeAssociations: true,
			},
			responseStatus: http.StatusOK,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions?includeAssociations=true",
			responseBody: `{
			  "versions": [
				{
				  "createdBy": "jperez",
				  "createdDate": "2024-05-21T04:35:20Z",
				  "keyAlgorithm": "RSA",
				  "status": "DEPLOYED",
				  "version": 4,
				  "versionGuid": "13d16e57-22fa-4475-af0a-b2b745115128",
				  "validation": {"errors": [], "warnings": []}
				}
			  ]
			}`,
			expectedResponse: &ListClientCertificateVersionsResponse{
				Versions: []ClientCertificateVersion{
					{
						Version:      4,
						VersionGUID:  "13d16e57-22fa-4475-af0a-b2b745115128",
						CreatedBy:    "jperez",
						CreatedDate:  test.NewTimeFromString(t, "2024-05-21T04:35:20Z"),
						KeyAlgorithm: "RSA",
						Status:       "DEPLOYED",
						Validation: ValidationResult{
							Errors:   []ValidationDetail{},
							Warnings: []ValidationDetail{},
						},
					},
				},
			},
		},
		"Validation error - missing CertificateID": {
			request: ListClientCertificateVersionsRequest{},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "fetching client certificate versions: validation failed: CertificateID: cannot be blank", err.Error())
			},
		},
		"Error Response 404 - Client Certificate not found": {
			request: ListClientCertificateVersionsRequest{
				CertificateID: 123,
			},
			responseStatus: http.StatusNotFound,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions",
			responseBody: `
				{
				  "detail": "The requested resource could not be found on the server.",
				  "field": "certificateId",
				  "instance": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "problemId": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "status": 404,
				  "title": "Resource Not Found",
				  "type": "resource-not-found",
				  "value": "180131"
				}`,
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrClientCertificateNotFound))
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(tc.responseStatus)
				_, err := w.Write([]byte(tc.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.ListClientCertificateVersions(context.Background(), tc.request)

			if tc.withError != nil {
				tc.withError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedResponse, result)
		})
	}
}

func TestDeleteClientCertificateVersion(t *testing.T) {
	tests := map[string]struct {
		request          DeleteClientCertificateVersionRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *DeleteClientCertificateVersionResponse
		withError        func(*testing.T, error)
	}{
		"202- Successful submitted deletion request for client certificate version": {
			request: DeleteClientCertificateVersionRequest{
				CertificateID: 123,
				Version:       1,
			},
			responseStatus: http.StatusAccepted,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions/1",
			responseBody: `{
			  "message": "It's being scheduled to delete on 2024-05-10T00:00:00Z. The delete request will be cancelled automatically if it is used again in any delivery configuration."
			}`,
			expectedResponse: &DeleteClientCertificateVersionResponse{
				Message: "It's being scheduled to delete on 2024-05-10T00:00:00Z. The delete request will be cancelled automatically if it is used again in any delivery configuration.",
			},
		},
		"204- Successful submitted deletion request for client certificate version": {
			request: DeleteClientCertificateVersionRequest{
				CertificateID: 123,
				Version:       1,
			},
			responseStatus:   http.StatusNoContent,
			expectedPath:     "/mtls-origin-keystore/v1/client-certificates/123/versions/1",
			expectedResponse: nil,
		},
		"Validation error - missing CertificateID": {
			request: DeleteClientCertificateVersionRequest{
				Version: 1,
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "deleting client certificate version: validation failed: CertificateID: cannot be blank", err.Error())
			},
		},
		"Validation error - missing Version": {
			request: DeleteClientCertificateVersionRequest{
				CertificateID: 123,
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "deleting client certificate version: validation failed: Version: cannot be blank", err.Error())
			},
		},
		"Error Response 404 - Client Certificate not found": {
			request: DeleteClientCertificateVersionRequest{
				CertificateID: 123,
				Version:       1,
			},
			responseStatus: http.StatusNotFound,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions/1",
			responseBody: `
				{
				  "detail": "The requested resource could not be found on the server.",
				  "field": "certificateId",
				  "instance": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "problemId": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "status": 404,
				  "title": "Resource Not Found",
				  "type": "resource-not-found",
				  "value": "180131"
				}`,
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrClientCertificateNotFound))
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodDelete, r.Method)
				w.WriteHeader(tc.responseStatus)
				_, err := w.Write([]byte(tc.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			result, err := client.DeleteClientCertificateVersion(context.Background(), tc.request)

			if tc.withError != nil {
				tc.withError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expectedResponse, result)
		})
	}
}

func TestUploadClientCertificateVersion(t *testing.T) {
	tests := map[string]struct {
		request             UploadSignedClientCertificateRequest
		responseStatus      int
		responseBody        string
		expectedRequestBody string
		expectedPath        string
		withError           func(*testing.T, error)
	}{
		"200- Successful upload of a signed client certificate": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
				},
			},
			responseStatus: http.StatusOK,
			expectedRequestBody: `{
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
 			}`,
			expectedPath: "/mtls-origin-keystore/v1/client-certificates/123/versions/1/certificate-block",
		},
		"200 - upload with warnings acknowledged": {
			request: UploadSignedClientCertificateRequest{
				CertificateID:          123,
				Version:                1,
				AcknowledgeAllWarnings: ptr.To(true),
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
				},
			},
			responseStatus:      http.StatusOK,
			expectedRequestBody: `{"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"}`,
			expectedPath:        "/mtls-origin-keystore/v1/client-certificates/123/versions/1/certificate-block?acknowledgeAllWarnings=true",
		},
		"200 - upload with warnings explicitly not acknowledged": {
			request: UploadSignedClientCertificateRequest{
				CertificateID:          123,
				Version:                1,
				AcknowledgeAllWarnings: ptr.To(false),
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
				},
			},
			responseStatus:      http.StatusOK,
			expectedRequestBody: `{"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"}`,
			expectedPath:        "/mtls-origin-keystore/v1/client-certificates/123/versions/1/certificate-block?acknowledgeAllWarnings=false",
		},
		"Validation error - missing CertificateID": {
			request: UploadSignedClientCertificateRequest{
				Version: 1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
				},
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "uploading client certificate version: validation failed: CertificateID: cannot be blank", err.Error())
			},
		},
		"Validation error - missing Version and Certificate": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "uploading client certificate version: validation failed: Body: {\n\tCertificate: cannot be blank\n}\nVersion: cannot be blank", err.Error())
			},
		},
		"Validation error - missing Certificate": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "uploading client certificate version: validation failed: Body: {\n\tCertificate: cannot be blank\n}", err.Error())
			},
		},
		"Validation error - Certificate is empty": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "",
				},
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "uploading client certificate version: validation failed: Body: {\n\tCertificate: cannot be blank\n}", err.Error())
			},
		},
		"Validation error - TrustChain provided is empty": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					TrustChain:  ptr.To(""),
				},
			},
			withError: func(t *testing.T, err error) {
				assert.Equal(t, "uploading client certificate version: validation failed: Body: {\n\tTrustChain: cannot be blank\n}", err.Error())
			},
		},
		"Error Response 404 - Client Certificate not found": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					TrustChain:  ptr.To("-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"),
				},
			},
			expectedRequestBody: `{
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
			}`,
			responseStatus: http.StatusNotFound,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions/1/certificate-block",
			responseBody: `
				{
				  "detail": "The requested resource could not be found on the server.",
				  "field": "certificateId",
				  "instance": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "problemId": "32be8a77-cc41-495e-94d8-cb536afea149",
				  "status": 404,
				  "title": "Resource Not Found",
				  "type": "resource-not-found",
				  "value": "180131"
				}`,
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrClientCertificateNotFound))
			},
		},
		"Error Response 400- Duplicate Certificate name": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					TrustChain:  ptr.To("-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"),
				},
			},
			expectedRequestBody: `{
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
			}`,
			responseStatus: http.StatusBadRequest,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions/1/certificate-block",
			responseBody: `{
				  "detail": "Bad Request",
				  "errors": [
					{
					  "detail": "Certificate with same name already exists.",
					  "field": "certificateName",
					  "problemId": "00c4e7b5-dc7b-43f9-9f18-de8de3c82527",
					  "title": "Invalid Input",
					  "type": "error-types/invalid"
					}
				  ],
				  "instance": "/f311c60f-9914-4e23-be2c-db8dbb711a8a",
				  "status": 400,
				  "title": "Bad Request",
				  "type": "bad-request"
				}`,
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrInvalidClientCertificate))
			},
		},
		"Error Response 400- Client Certificate is invalid": {
			request: UploadSignedClientCertificateRequest{
				CertificateID: 123,
				Version:       1,
				Body: UploadSignedClientCertificateRequestBody{
					Certificate: "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					TrustChain:  ptr.To("-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"),
				},
			},
			expectedRequestBody: `{
					"certificate": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----",
					"trustChain": "-----BEGIN CERTIFICATE-----....-----END CERTIFICATE-----"
			}`,
			responseStatus: http.StatusBadRequest,
			expectedPath:   "/mtls-origin-keystore/v1/client-certificates/123/versions/1/certificate-block",
			responseBody: `
				{
				  "detail": "Bad Request",
				  "errors": [
					{
					  "detail": "Certificate is either invalid or cannot not be accepted.",
					  "field": "certificate",
					  "problemId": "f1658521-6e7d-4051-89e6-5dce765029af",
					  "title": "Invalid Input",
					  "type": "error-types/invalid"
					}
				  ],
				  "instance": "7cc378a1-ba9e-41a6-8255-27ee0a5a3897",
				  "problemId": "7cc378a1-ba9e-41a6-8255-27ee0a5a3897",
				  "status": 400,
				  "title": "Bad Request",
				  "type": "bad-request"
				}`,
			withError: func(t *testing.T, err error) {
				assert.True(t, errors.Is(err, ErrInvalidClientCertificate))
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tc.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				w.WriteHeader(tc.responseStatus)
				_, err := w.Write([]byte(tc.responseBody))
				assert.NoError(t, err)
				if tc.expectedRequestBody != "" {
					body, err := io.ReadAll(r.Body)
					assert.NoError(t, err)
					assert.JSONEq(t, tc.expectedRequestBody, string(body))
				}
			}))
			defer mockServer.Close()

			client := mockAPIClient(t, mockServer)
			err := client.UploadSignedClientCertificate(context.Background(), tc.request)

			if tc.withError != nil {
				tc.withError(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
