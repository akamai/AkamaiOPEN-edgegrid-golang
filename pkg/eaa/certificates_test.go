package eaa

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustParseTime(t *testing.T, value string) Timestamp {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	require.NoError(t, err)

	return Timestamp{parsed}
}

func TestListCertificates(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         ListCertificatesRequest
		responseCode    int
		responseBody    string
		expected        *ListCertificatesResponse
		expectedError   error
		validationField string
	}{
		"200 success": {
			request:      ListCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {"total_count": 2, "limit": 10, "offset": 0},
				"objects": [
					{
						"app_count": 2,
						"cert": "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
						"cert_type": 1,
						"cn": "portal.example.com",
						"created_at": "2024-01-01T00:00:00Z",
						"days_left": 364,
						"dir_count": 1,
						"expired_at": "2025-01-01T00:00:00Z",
						"host_name": "portal.example.com",
						"issued_at": "2024-01-01T00:00:00Z",
						"issuer": "C=US/ST=CA/O=Example/CN=portal.example.com",
						"modified_at": "2024-01-01T00:00:00Z",
						"name": "portal.example.com",
						"resource": "certificates",
						"resource_uri": {
							"href": "/api/v1/certificates/cert-1"
						},
						"status": 1,
						"subject": "C=US/ST=CA/O=Example/CN=portal.example.com",
						"uuid_url": "cert-1",
						"apps": [
							{"name": "app1", "uuid_url": "app-uuid-1", "app_status": 2}
						],
						"idps": [],
						"cert_idps": [],
						"client_cert_idps": [],
						"saml_cert_idps": [],
						"saml_custom_sign_cert_idps": []
					},
					{
						"app_count": 0,
						"cert": "-----BEGIN CERTIFICATE-----\nABCD...\n-----END CERTIFICATE-----",
						"cert_type": 5,
						"cn": "idp.example.com",
						"created_at": "2024-06-01T00:00:00Z",
						"days_left": 180,
						"dir_count": 0,
						"expired_at": "2024-12-01T00:00:00Z",
						"host_name": "idp.example.com",
						"issued_at": "2024-06-01T00:00:00Z",
						"issuer": "idp.example.com",
						"modified_at": "2024-06-01T00:00:00Z",
						"name": "idp.example.com",
						"resource": "certificates",
						"resource_uri": {
							"href": "/api/v1/certificates/cert-2"
						},
						"status": 1,
						"subject": "CN=idp.example.com",
						"uuid_url": "cert-2",
						"apps": [],
						"idps": [
							{"name": "idp1", "uuid_url": "idp-uuid-1", "idp_status": 1}
						],
						"cert_idps": [],
						"client_cert_idps": [],
						"saml_cert_idps": [],
						"saml_custom_sign_cert_idps": []
					}
				]
			}`,
			expected: &ListCertificatesResponse{
				Meta: PaginationMeta{TotalCount: 2, Limit: 10, Offset: 0},
				Objects: []CertificateResponse{
					{
						AppCount:               2,
						Cert:                   "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
						CertType:               1,
						CN:                     "portal.example.com",
						CreatedAt:              mustParseTime(t, "2024-01-01T00:00:00Z"),
						DaysLeft:               364,
						DirCount:               1,
						ExpiredAt:              mustParseTime(t, "2025-01-01T00:00:00Z"),
						HostName:               ptr.To("portal.example.com"),
						IssuedAt:               mustParseTime(t, "2024-01-01T00:00:00Z"),
						Issuer:                 "C=US/ST=CA/O=Example/CN=portal.example.com",
						ModifiedAt:             mustParseTime(t, "2024-01-01T00:00:00Z"),
						Name:                   "portal.example.com",
						Resource:               "certificates",
						ResourceURI:            CertificateResourceURI{Href: "/api/v1/certificates/cert-1"},
						Status:                 1,
						Subject:                "C=US/ST=CA/O=Example/CN=portal.example.com",
						UUIDURL:                "cert-1",
						Apps:                   []AssociatedCertificateObject{{Name: "app1", UUIDURL: "app-uuid-1", AppStatus: 2}},
						IDPs:                   []AssociatedCertificateObject{},
						CertIDPs:               []AssociatedCertificateObject{},
						ClientCertIDPs:         []AssociatedCertificateObject{},
						SAMLCertIDPs:           []AssociatedCertificateObject{},
						SAMLCustomSignCertIDPs: []AssociatedCertificateObject{},
					},
					{
						Cert:                   "-----BEGIN CERTIFICATE-----\nABCD...\n-----END CERTIFICATE-----",
						CertType:               CertTypeAppSSCInt,
						CN:                     "idp.example.com",
						CreatedAt:              mustParseTime(t, "2024-06-01T00:00:00Z"),
						DaysLeft:               180,
						ExpiredAt:              mustParseTime(t, "2024-12-01T00:00:00Z"),
						HostName:               ptr.To("idp.example.com"),
						IssuedAt:               mustParseTime(t, "2024-06-01T00:00:00Z"),
						Issuer:                 "idp.example.com",
						ModifiedAt:             mustParseTime(t, "2024-06-01T00:00:00Z"),
						Name:                   "idp.example.com",
						Resource:               "certificates",
						ResourceURI:            CertificateResourceURI{Href: "/api/v1/certificates/cert-2"},
						Status:                 1,
						Subject:                "CN=idp.example.com",
						UUIDURL:                "cert-2",
						Apps:                   []AssociatedCertificateObject{},
						IDPs:                   []AssociatedCertificateObject{{Name: "idp1", UUIDURL: "idp-uuid-1", IDPStatus: 1}},
						CertIDPs:               []AssociatedCertificateObject{},
						ClientCertIDPs:         []AssociatedCertificateObject{},
						SAMLCertIDPs:           []AssociatedCertificateObject{},
						SAMLCustomSignCertIDPs: []AssociatedCertificateObject{},
					},
				},
			},
		},
		"200 success with pagination and no deploy_status field": {
			request:      ListCertificatesRequest{ContractID: "ctr_123", Limit: 10, Offset: 20},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {"total_count": 50, "limit": 10, "offset": 20, "next": "/crux/v1/mgmt-pop/certificates?contractId=ctr_123&limit=10&offset=30"},
				"objects": [
					{
						"app_count": 0,
						"cert": "-----BEGIN CERTIFICATE-----\nABCD...\n-----END CERTIFICATE-----",
						"cert_type": 1,
						"cn": "portal.example.com",
						"created_at": "2024-01-01T00:00:00Z",
						"days_left": 180,
						"dir_count": 0,
						"expired_at": "2025-01-01T00:00:00Z",
						"host_name": "portal.example.com",
						"issued_at": "2024-01-01T00:00:00Z",
						"issuer": "C=US/ST=CA/O=Example/CN=portal.example.com",
						"modified_at": "2024-02-01T00:00:00Z",
						"name": "portal.example.com",
						"resource": "certificates",
						"resource_uri": {
							"href": "/api/v1/certificates/cert-1"
						},
						"status": 1,
						"subject": "C=US/ST=CA/O=Example/CN=portal.example.com",
						"uuid_url": "cert-1",
						"apps": [],
						"idps": [],
						"cert_idps": [],
						"client_cert_idps": [],
						"saml_cert_idps": [],
						"saml_custom_sign_cert_idps": []
					}
				]
			}`,
			expected: &ListCertificatesResponse{
				Meta: PaginationMeta{TotalCount: 50, Limit: 10, Offset: 20, Next: ptr.To("/crux/v1/mgmt-pop/certificates?contractId=ctr_123&limit=10&offset=30")},
				Objects: []CertificateResponse{
					{
						Cert:                   "-----BEGIN CERTIFICATE-----\nABCD...\n-----END CERTIFICATE-----",
						CertType:               1,
						CN:                     "portal.example.com",
						CreatedAt:              mustParseTime(t, "2024-01-01T00:00:00Z"),
						DaysLeft:               180,
						ExpiredAt:              mustParseTime(t, "2025-01-01T00:00:00Z"),
						HostName:               ptr.To("portal.example.com"),
						IssuedAt:               mustParseTime(t, "2024-01-01T00:00:00Z"),
						Issuer:                 "C=US/ST=CA/O=Example/CN=portal.example.com",
						ModifiedAt:             mustParseTime(t, "2024-02-01T00:00:00Z"),
						Name:                   "portal.example.com",
						Resource:               "certificates",
						ResourceURI:            CertificateResourceURI{Href: "/api/v1/certificates/cert-1"},
						Status:                 1,
						Subject:                "C=US/ST=CA/O=Example/CN=portal.example.com",
						UUIDURL:                "cert-1",
						Apps:                   []AssociatedCertificateObject{},
						IDPs:                   []AssociatedCertificateObject{},
						CertIDPs:               []AssociatedCertificateObject{},
						ClientCertIDPs:         []AssociatedCertificateObject{},
						SAMLCertIDPs:           []AssociatedCertificateObject{},
						SAMLCustomSignCertIDPs: []AssociatedCertificateObject{},
					},
				},
			},
		},
		"200 empty objects list": {
			request:      ListCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusOK,
			responseBody: `{"objects": []}`,
			expected:     &ListCertificatesResponse{Objects: []CertificateResponse{}},
		},
		"validation failure - missing Limit": {
			request:         ListCertificatesRequest{ContractID: "ctr_123"},
			expectedError:   ErrListCertificates,
			validationField: "Limit",
		},
		"validation failure - negative Offset": {
			request:         ListCertificatesRequest{ContractID: "ctr_123", Limit: 10, Offset: -1},
			expectedError:   ErrListCertificates,
			validationField: "Offset",
		},
		"200 malformed JSON": {
			request:       ListCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode:  http.StatusOK,
			responseBody:  `{"objects":`,
			expectedError: ErrListCertificates,
		},
		"500 api error": {
			request:      ListCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "backend failure"
			}`,
			expectedError: ErrListCertificates,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates", r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, strconv.FormatInt(test.request.Limit, 10), r.URL.Query().Get("limit"))
				if test.request.Offset != 0 {
					assert.Equal(t, strconv.FormatInt(test.request.Offset, 10), r.URL.Query().Get("offset"))
				} else {
					assert.Empty(t, r.URL.Query().Get("offset"))
				}
				if test.request.CertType != 0 {
					assert.Equal(t, strconv.FormatInt(test.request.CertType, 10), r.URL.Query().Get("cert_type"))
				}
				if test.request.Search != "" {
					assert.Equal(t, test.request.Search, r.URL.Query().Get("search"))
				}
				w.WriteHeader(test.responseCode)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.ListCertificates(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestListThinCertificates(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         ListThinCertificatesRequest
		responseCode    int
		responseBody    string
		expected        *ListThinCertificatesResponse
		expectedError   error
		validationField string
	}{
		"200 success with associated and deploy_status fields": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {"total_count": 2, "limit": 10, "offset": 0},
				"objects": [
					{
						"name": "portal.example.com",
						"uuid_url": "cert-1",
						"cert_type": 1,
						"created_at": "2024-01-01T00:00:00Z",
						"expired_at": "2025-01-01T00:00:00Z",
						"associated": true,
						"deploy_status": [
							{"logical_pop_id": "lpop-1", "pop_name": "us-east", "status": 2},
							{"logical_pop_id": "lpop-2", "pop_name": "eu-west", "status": 1},
							{"logical_pop_id": null, "pop_name": null, "status": 3}
						]
					},
					{
						"name": "idp.example.com",
						"uuid_url": "cert-2",
						"cert_type": 5,
						"created_at": "2024-06-01T00:00:00Z",
						"expired_at": "2024-12-01T00:00:00Z",
						"associated": false,
						"deploy_status": []
					}
				]
			}`,
			expected: &ListThinCertificatesResponse{
				Meta: PaginationMeta{TotalCount: 2, Limit: 10, Offset: 0},
				Objects: []ThinCertificateResponse{
					{Name: "portal.example.com", UUIDURL: "cert-1", CertType: 1, CreatedAt: mustParseTime(t, "2024-01-01T00:00:00Z"), ExpiredAt: mustParseTime(t, "2025-01-01T00:00:00Z"), Associated: ptr.To(true),
						DeployStatus: []CertificateDeployStatus{
							{LogicalPopID: "lpop-1", PopName: "us-east", Status: CertDeployStatusCompletedInt},
							{LogicalPopID: "lpop-2", PopName: "eu-west", Status: CertDeployStatusInProgressInt},
							{Status: CertDeployStatusFailedInt},
						}},
					{Name: "idp.example.com", UUIDURL: "cert-2", CertType: 5, CreatedAt: mustParseTime(t, "2024-06-01T00:00:00Z"), ExpiredAt: mustParseTime(t, "2024-12-01T00:00:00Z"), Associated: ptr.To(false), DeployStatus: []CertificateDeployStatus{}},
				},
			},
		},
		"200 success with pagination and no deploy_status field": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10, Offset: 20},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 50,
					"limit": 10,
					"offset": 20,
					"next": "/crux/v1/mgmt-pop/certificates/thin?contractId=ctr_123&limit=10&offset=30"
				},
				"objects": [
					{
						"name": "portal.example.com",
						"uuid_url": "cert-1",
						"cert_type": 1,
						"created_at": "2024-01-01T00:00:00Z",
						"expired_at": "2025-01-01T00:00:00Z"
					}
				]
			}`,
			expected: &ListThinCertificatesResponse{
				Meta: PaginationMeta{TotalCount: 50, Limit: 10, Offset: 20, Next: ptr.To("/crux/v1/mgmt-pop/certificates/thin?contractId=ctr_123&limit=10&offset=30")},
				Objects: []ThinCertificateResponse{
					{Name: "portal.example.com", UUIDURL: "cert-1", CertType: 1, CreatedAt: mustParseTime(t, "2024-01-01T00:00:00Z"), ExpiredAt: mustParseTime(t, "2025-01-01T00:00:00Z")},
				},
			},
		},
		"200 success with cert_type and search filters": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", CertType: 1, Search: "portal", Limit: 10},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 1,
					"limit": 10,
					"offset": 0
				},
				"objects": [
					{
						"name": "portal.example.com",
						"uuid_url": "cert-1",
						"cert_type": 1,
						"created_at": "2024-01-01T00:00:00Z",
						"expired_at": "2025-01-01T00:00:00Z"
					}
				]
			}`,
			expected: &ListThinCertificatesResponse{
				Meta: PaginationMeta{TotalCount: 1, Limit: 10, Offset: 0},
				Objects: []ThinCertificateResponse{
					{Name: "portal.example.com", UUIDURL: "cert-1", CertType: 1, CreatedAt: mustParseTime(t, "2024-01-01T00:00:00Z"), ExpiredAt: mustParseTime(t, "2025-01-01T00:00:00Z")},
				},
			},
		},
		"200 success": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"total_count": 2,
					"limit": 10,
					"offset": 0
				},
				"objects": [
					{
						"name": "idp.example.com",
						"uuid_url": "cert-1",
						"cert_type": 1,
						"created_at": "2024-01-01T00:00:00Z",
						"expired_at": "2025-01-01T00:00:00Z"
					},
					{
						"name": "portal.example.com",
						"uuid_url": "cert-2",
						"cert_type": 6,
						"created_at": "2024-02-01T00:00:00Z",
						"expired_at": "2025-02-01T00:00:00Z"
					}
				]
			}`,
			expected: &ListThinCertificatesResponse{
				Meta: PaginationMeta{TotalCount: 2, Limit: 10, Offset: 0},
				Objects: []ThinCertificateResponse{
					{Name: "idp.example.com", UUIDURL: "cert-1", CertType: 1, CreatedAt: mustParseTime(t, "2024-01-01T00:00:00Z"), ExpiredAt: mustParseTime(t, "2025-01-01T00:00:00Z")},
					{Name: "portal.example.com", UUIDURL: "cert-2", CertType: 6, CreatedAt: mustParseTime(t, "2024-02-01T00:00:00Z"), ExpiredAt: mustParseTime(t, "2025-02-01T00:00:00Z")},
				},
			},
		},
		"200 empty objects list": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusOK,
			responseBody: `{"objects": []}`,
			expected:     &ListThinCertificatesResponse{Objects: []ThinCertificateResponse{}},
		},
		"validation failure - missing Limit": {
			request:         ListThinCertificatesRequest{ContractID: "ctr_123"},
			expectedError:   ErrListThinCertificates,
			validationField: "Limit",
		},
		"validation failure - negative Offset": {
			request:         ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10, Offset: -1},
			expectedError:   ErrListThinCertificates,
			validationField: "Offset",
		},
		"200 malformed JSON": {
			request:       ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode:  http.StatusOK,
			responseBody:  `{"objects":`,
			expectedError: ErrListThinCertificates,
		},
		"400 bad request": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusBadRequest,
			responseBody: `{
				"type": "error",
				"title": "Bad Request",
				"detail": "list thin certificates failed"
			}`,
			expectedError: ErrListThinCertificates,
		},
		"401 unauthorized": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusUnauthorized,
			responseBody: `{
				"type": "error",
				"title": "Unauthorized",
				"detail": "list thin certificates failed"
			}`,
			expectedError: ErrListThinCertificates,
		},
		"403 forbidden": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusForbidden,
			responseBody: `{
				"type": "error",
				"title": "Forbidden",
				"detail": "list thin certificates failed"
			}`,
			expectedError: ErrListThinCertificates,
		},
		"404 not found": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusNotFound,
			responseBody: `{
				"type": "error",
				"title": "Not Found",
				"detail": "list thin certificates failed"
			}`,
			expectedError: ErrListThinCertificates,
		},
		"500 api error": {
			request:      ListThinCertificatesRequest{ContractID: "ctr_123", Limit: 10},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "backend failure"
			}`,
			expectedError: ErrListThinCertificates,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates/thin", r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Equal(t, strconv.FormatInt(test.request.Limit, 10), r.URL.Query().Get("limit"))
				if test.request.Offset != 0 {
					assert.Equal(t, strconv.FormatInt(test.request.Offset, 10), r.URL.Query().Get("offset"))
				} else {
					assert.Empty(t, r.URL.Query().Get("offset"))
				}
				if test.request.CertType != 0 {
					assert.Equal(t, strconv.FormatInt(test.request.CertType, 10), r.URL.Query().Get("cert_type"))
				}
				if test.request.Search != "" {
					assert.Equal(t, test.request.Search, r.URL.Query().Get("search"))
				}
				w.WriteHeader(test.responseCode)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.ListThinCertificates(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestGetCertificate(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         GetCertificateRequest
		responseCode    int
		responseBody    string
		expected        *GetCertificateResponse
		expectedError   error
		validationField string
	}{
		"200 success": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusOK,
			responseBody: `{
				"app_count": 2,
				"cert": "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				"cert_file_name": "certificate.pfx",
				"cert_type": 6,
				"cn": "portal.example.com",
				"created_at": "2024-01-01T00:00:00Z",
				"days_left": 364,
				"description": "Portal certificate",
				"dir_count": 1,
				"expired_at": "2025-01-01T00:00:00Z",
				"host_name": "portal.example.com",
				"issued_at": "2024-01-01T00:00:00Z",
				"issuer": "C=US/ST=CA/O=Example/CN=portal.example.com",
				"modified_at": "2024-01-01T00:00:00Z",
				"name": "portal.example.com",
				"resource": "certificates",
				"resource_uri": {
					"href": "/api/v1/certificates/cert-123"
				},
				"status": 1,
				"subject": "C=US/ST=CA/O=Example/CN=portal.example.com",
				"uploaded": "2024-01-02T00:00:00Z",
				"uuid_url": "cert-123"
			}`,
			expected: &GetCertificateResponse{
				AppCount:    2,
				Cert:        "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				CertFile:    ptr.To("certificate.pfx"),
				CertType:    6,
				CN:          "portal.example.com",
				CreatedAt:   mustParseTime(t, "2024-01-01T00:00:00Z"),
				DaysLeft:    364,
				Description: ptr.To("Portal certificate"),
				DirCount:    1,
				ExpiredAt:   mustParseTime(t, "2025-01-01T00:00:00Z"),
				HostName:    ptr.To("portal.example.com"),
				IssuedAt:    mustParseTime(t, "2024-01-01T00:00:00Z"),
				Issuer:      "C=US/ST=CA/O=Example/CN=portal.example.com",
				ModifiedAt:  mustParseTime(t, "2024-01-01T00:00:00Z"),
				Name:        "portal.example.com",
				Resource:    "certificates",
				ResourceURI: CertificateResourceURI{Href: "/api/v1/certificates/cert-123"},
				Status:      1,
				Subject:     "C=US/ST=CA/O=Example/CN=portal.example.com",
				Uploaded:    ptr.To("2024-01-02T00:00:00Z"),
				UUIDURL:     "cert-123",
			},
		},
		"200 success self-signed certificate": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-uuid-ssc", ContractID: "ctr_123"},
			responseCode: http.StatusOK,
			responseBody: `{
				"app_count": 1,
				"cert": "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				"cert_type": 5,
				"cn": "self-signed.example.com",
				"created_at": "2024-06-01T00:00:00Z",
				"days_left": 180,
				"dir_count": 0,
				"expired_at": "2024-12-01T00:00:00Z",
				"host_name": "self-signed.example.com",
				"issued_at": "2024-06-01T00:00:00Z",
				"issuer": "self-signed.example.com",
				"modified_at": "2024-06-01T00:00:00Z",
				"name": "self-signed.example.com",
				"resource": "certificates",
				"resource_uri": {
					"href": "/api/v1/certificates/cert-uuid-ssc"
				},
				"status": 1,
				"subject": "CN=self-signed.example.com",
				"uuid_url": "cert-uuid-ssc"
			}`,
			expected: &GetCertificateResponse{
				AppCount:    1,
				Cert:        "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				CertType:    CertTypeAppSSCInt,
				CN:          "self-signed.example.com",
				CreatedAt:   mustParseTime(t, "2024-06-01T00:00:00Z"),
				DaysLeft:    180,
				ExpiredAt:   mustParseTime(t, "2024-12-01T00:00:00Z"),
				HostName:    ptr.To("self-signed.example.com"),
				IssuedAt:    mustParseTime(t, "2024-06-01T00:00:00Z"),
				Issuer:      "self-signed.example.com",
				ModifiedAt:  mustParseTime(t, "2024-06-01T00:00:00Z"),
				Name:        "self-signed.example.com",
				Resource:    "certificates",
				ResourceURI: CertificateResourceURI{Href: "/api/v1/certificates/cert-uuid-ssc"},
				Status:      1,
				Subject:     "CN=self-signed.example.com",
				UUIDURL:     "cert-uuid-ssc",
			},
		},
		"200 success with associated objects": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-expanded", ContractID: "ctr_123", Expand: true},
			responseCode: http.StatusOK,
			responseBody: `{
				"app_count": 1,
				"cert": "-----BEGIN CERTIFICATE-----\nEXPD...\n-----END CERTIFICATE-----",
				"cert_type": 1,
				"cn": "portal.example.com",
				"created_at": "2024-01-01T00:00:00Z",
				"days_left": 364,
				"dir_count": 1,
				"expired_at": "2025-01-01T00:00:00Z",
				"host_name": "portal.example.com",
				"issued_at": "2024-01-01T00:00:00Z",
				"issuer": "C=US/ST=CA/O=Example/CN=portal.example.com",
				"modified_at": "2024-01-01T00:00:00Z",
				"name": "portal.example.com",
				"resource": "certificates",
				"resource_uri": {
					"href": "/api/v1/certificates/cert-expanded"
				},
				"status": 1,
				"subject": "C=US/ST=CA/O=Example/CN=portal.example.com",
				"uuid_url": "cert-expanded",
				"apps": [
					{"name": "app1", "uuid_url": "app-uuid-1", "app_status": 2}
				],
				"idps": [
					{"name": "idp1", "uuid_url": "idp-uuid-1", "idp_status": 1}
				],
				"cert_idps": [
					{"name": "idp2", "uuid_url": "idp-uuid-2", "idp_status": 3}
				],
				"client_cert_idps": [],
				"saml_cert_idps": [],
				"saml_custom_sign_cert_idps": []
			}`,
			expected: &GetCertificateResponse{
				AppCount:               1,
				Cert:                   "-----BEGIN CERTIFICATE-----\nEXPD...\n-----END CERTIFICATE-----",
				CertType:               1,
				CN:                     "portal.example.com",
				CreatedAt:              mustParseTime(t, "2024-01-01T00:00:00Z"),
				DaysLeft:               364,
				DirCount:               1,
				ExpiredAt:              mustParseTime(t, "2025-01-01T00:00:00Z"),
				HostName:               ptr.To("portal.example.com"),
				IssuedAt:               mustParseTime(t, "2024-01-01T00:00:00Z"),
				Issuer:                 "C=US/ST=CA/O=Example/CN=portal.example.com",
				ModifiedAt:             mustParseTime(t, "2024-01-01T00:00:00Z"),
				Name:                   "portal.example.com",
				Resource:               "certificates",
				ResourceURI:            CertificateResourceURI{Href: "/api/v1/certificates/cert-expanded"},
				Status:                 1,
				Subject:                "C=US/ST=CA/O=Example/CN=portal.example.com",
				UUIDURL:                "cert-expanded",
				Apps:                   []AssociatedCertificateObject{{Name: "app1", UUIDURL: "app-uuid-1", AppStatus: 2}},
				IDPs:                   []AssociatedCertificateObject{{Name: "idp1", UUIDURL: "idp-uuid-1", IDPStatus: 1}},
				CertIDPs:               []AssociatedCertificateObject{{Name: "idp2", UUIDURL: "idp-uuid-2", IDPStatus: 3}},
				ClientCertIDPs:         []AssociatedCertificateObject{},
				SAMLCertIDPs:           []AssociatedCertificateObject{},
				SAMLCustomSignCertIDPs: []AssociatedCertificateObject{},
			},
		},
		"200 success with all fields": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-all-fields", ContractID: "ctr_123"},
			responseCode: http.StatusOK,
			responseBody: `{
				"app_count": 3,
				"cert": "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				"cert_type": 1,
				"cert_file_name": "portal.pem",
				"cn": "portal.example.com",
				"created_at": "2024-01-01T00:00:00Z",
				"days_left": 365,
				"description": "Full certificate",
				"dir_count": 2,
				"expired_at": "2025-01-01T00:00:00Z",
				"host_name": "portal.example.com",
				"issued_at": "2024-01-01T00:00:00Z",
				"issuer": "C=US/ST=CA/O=Example/CN=portal.example.com",
				"modified_at": "2024-03-01T00:00:00Z",
				"name": "portal.example.com",
				"resource": "certificates",
				"resource_uri": {
					"href": "/api/v1/certificates/cert-all-fields"
				},
				"status": 1,
				"subject": "C=US/ST=CA/O=Example/CN=portal.example.com",
				"uploaded": "2024-01-02T00:00:00Z",
				"uuid_url": "cert-all-fields"
			}`,
			expected: &GetCertificateResponse{
				AppCount:    3,
				Cert:        "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				CertType:    1,
				CertFile:    ptr.To("portal.pem"),
				CN:          "portal.example.com",
				CreatedAt:   mustParseTime(t, "2024-01-01T00:00:00Z"),
				DaysLeft:    365,
				Description: ptr.To("Full certificate"),
				DirCount:    2,
				ExpiredAt:   mustParseTime(t, "2025-01-01T00:00:00Z"),
				HostName:    ptr.To("portal.example.com"),
				IssuedAt:    mustParseTime(t, "2024-01-01T00:00:00Z"),
				Issuer:      "C=US/ST=CA/O=Example/CN=portal.example.com",
				ModifiedAt:  mustParseTime(t, "2024-03-01T00:00:00Z"),
				Name:        "portal.example.com",
				Resource:    "certificates",
				ResourceURI: CertificateResourceURI{Href: "/api/v1/certificates/cert-all-fields"},
				Status:      1,
				Subject:     "C=US/ST=CA/O=Example/CN=portal.example.com",
				Uploaded:    ptr.To("2024-01-02T00:00:00Z"),
				UUIDURL:     "cert-all-fields",
			},
		},
		"validation failure - empty UUID": {
			request:         GetCertificateRequest{},
			expectedError:   ErrGetCertificate,
			validationField: "CertUUIDURL",
		},
		"200 malformed JSON": {
			request:       GetCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode:  http.StatusOK,
			responseBody:  `{"uuid_url":`,
			expectedError: ErrGetCertificate,
		},
		"401 unauthorized": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusUnauthorized,
			responseBody: `{
				"type": "error",
				"title": "Unauthorized",
				"detail": "get certificate failed"
			}`,
			expectedError: ErrGetCertificate,
		},
		"403 forbidden": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusForbidden,
			responseBody: `{
				"type": "error",
				"title": "Forbidden",
				"detail": "get certificate failed"
			}`,
			expectedError: ErrGetCertificate,
		},
		"404 not found": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusNotFound,
			responseBody: `{
				"type": "error",
				"title": "Not Found",
				"detail": "certificate not found"
			}`,
			expectedError: ErrGetCertificate,
		},
		"500 api error": {
			request:      GetCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "get certificate failed"
			}`,
			expectedError: ErrGetCertificate,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates/"+test.request.CertUUIDURL, r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				if test.request.Expand {
					assert.Equal(t, "true", r.URL.Query().Get("expand"))
				} else {
					assert.False(t, r.URL.Query().Has("expand"))
				}
				w.WriteHeader(test.responseCode)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.GetCertificate(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestCreateCertificate(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		request         CreateCertificateRequest
		responseBody    string
		mockStatusCode  int
		expectError     bool
		withError       func(*testing.T, error)
		expectedResult  *CreateCertificateResponse
		expectedError   error
		validationField string
	}{
		"successful self-signed certificate creation": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "test.example.com",
					CertType: CertTypeAppSSCInt,
				},
			},
			responseBody: `{
				"name": "test.example.com",
				"uuid_url": "cert-uuid-new",
				"cert_type": 5,
				"cn": "test.example.com",
				"host_name": "test.example.com",
				"created_at": "2024-11-04T00:00:00Z",
				"days_left": 365,
				"status": 1
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &CreateCertificateResponse{
				CertificateResponse: CertificateResponse{
					Name:      "test.example.com",
					UUIDURL:   "cert-uuid-new",
					CertType:  CertTypeAppSSCInt,
					CN:        "test.example.com",
					HostName:  ptr.To("test.example.com"),
					CreatedAt: mustParseTime(t, "2024-11-04T00:00:00Z"),
					DaysLeft:  365,
					Status:    1,
				},
			},
		},
		"successful uploaded certificate creation": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType:   CertTypeAppInt,
					Name:       "uploaded.example.com",
					Cert:       "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
					PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----",
					Password:   ptr.To("secret"),
				},
			},
			responseBody: `{
				"name": "uploaded.example.com",
				"uuid_url": "cert-uuid-uploaded",
				"cert_type": 1,
				"cn": "uploaded.example.com",
				"host_name": "uploaded.example.com",
				"created_at": "2024-11-04T00:00:00Z",
				"days_left": 365,
				"status": 1,
				"password": "secret"
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &CreateCertificateResponse{
				CertificateResponse: CertificateResponse{
					Name:      "uploaded.example.com",
					UUIDURL:   "cert-uuid-uploaded",
					CertType:  CertTypeAppInt,
					CN:        "uploaded.example.com",
					HostName:  ptr.To("uploaded.example.com"),
					CreatedAt: mustParseTime(t, "2024-11-04T00:00:00Z"),
					DaysLeft:  365,
					Status:    1,
				},
				Password: ptr.To("secret"),
			},
		},
		"validation failure - missing CertType": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "test.example.com",
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "CertType",
		},
		"validation failure - self-signed missing HostName": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType: CertTypeAppSSCInt,
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "HostName",
		},
		"validation failure - uploaded missing Name": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType:   CertTypeAppInt,
					Cert:       "-----BEGIN CERTIFICATE-----",
					PrivateKey: "-----BEGIN PRIVATE KEY-----",
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "Name",
		},
		"validation failure - CA missing Name": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType: CertTypeCAInt,
					Cert:     "-----BEGIN CERTIFICATE-----",
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "Name",
		},
		"validation failure - CA missing Cert": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType: CertTypeCAInt,
					Name:     "ca-cert",
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "Cert",
		},
		"validation failure - uploaded missing Cert": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType:   CertTypeAppInt,
					PrivateKey: "-----BEGIN PRIVATE KEY-----",
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "Cert",
		},
		"validation failure - uploaded missing PrivateKey": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType: CertTypeAppInt,
					Cert:     "-----BEGIN CERTIFICATE-----",
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "PrivateKey",
		},
		"validation failure - invalid CertType": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					CertType: 99,
				},
			},
			expectError:     true,
			expectedError:   ErrCreateCertificate,
			validationField: "CertType",
		},
		"server error during creation": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "test.example.com",
					CertType: CertTypeAppSSCInt,
				},
			},
			responseBody: `{
				"title": "Error",
				"detail": "create certificate failed"
			}`,
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "create certificate failed")
			},
		},
		"bad request": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "invalid hostname with spaces",
					CertType: CertTypeAppSSCInt,
				},
			},
			responseBody: `{
				"title": "Error",
				"detail": "create certificate failed"
			}`,
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "create certificate failed")
			},
		},
		"unauthorized error 401": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "test.example.com",
					CertType: CertTypeAppSSCInt,
				},
			},
			responseBody: `{
				"title": "Error",
				"detail": "create certificate failed"
			}`,
			mockStatusCode: http.StatusUnauthorized,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "create certificate failed")
			},
		},
		"forbidden error 403": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "test.example.com",
					CertType: CertTypeAppSSCInt,
				},
			},
			responseBody: `{
				"title": "Error",
				"detail": "create certificate failed"
			}`,
			mockStatusCode: http.StatusForbidden,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "create certificate failed")
			},
		},
		"contractId passed as query param": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "portal.example.com",
					CertType: CertTypeAppSSCInt,
				},
				ContractID: "ctr_123",
			},
			responseBody: `{
				"uuid_url": "cert-ssc-123",
				"host_name": "portal.example.com",
				"name": "portal.example.com",
				"cert_type": 5
			}`,
			mockStatusCode: http.StatusOK,
			expectError:    false,
			expectedResult: &CreateCertificateResponse{
				CertificateResponse: CertificateResponse{
					UUIDURL:  "cert-ssc-123",
					HostName: ptr.To("portal.example.com"),
					Name:     "portal.example.com",
					CertType: 5,
				},
			},
		},
		"malformed JSON response": {
			request: CreateCertificateRequest{
				Body: CreateCertificateBody{
					HostName: "portal.example.com",
					CertType: CertTypeAppSSCInt,
				},
				ContractID: "ctr_123",
			},
			responseBody:   `{"uuid_url":`,
			mockStatusCode: http.StatusOK,
			expectError:    true,
			expectedError:  ErrCreateCertificate,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, "POST", r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates", r.URL.Path)

				if tc.request.ContractID != "" {
					assert.Equal(t, tc.request.ContractID, r.URL.Query().Get("contractId"))
					assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
				}

				var requestBody CreateCertificateBody
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, tc.request.Body.CertType, requestBody.CertType)
				assert.Equal(t, tc.request.Body.HostName, requestBody.HostName)
				assert.Equal(t, tc.request.Body.Name, requestBody.Name)
				assert.Equal(t, tc.request.Body.Cert, requestBody.Cert)
				assert.Equal(t, tc.request.Body.PrivateKey, requestBody.PrivateKey)
				assert.Equal(t, tc.request.Body.Password, requestBody.Password)

				w.WriteHeader(tc.mockStatusCode)

				if tc.responseBody != "" {
					mustWriteString(t, w, tc.responseBody)
				} else if tc.expectError && tc.mockStatusCode >= http.StatusBadRequest {
					errorResp := Error{
						Title:  "Error",
						Detail: "create certificate failed",
					}
					mustEncodeJSON(t, w, errorResp)
				}
			})
			defer server.Close()

			ctx := context.Background()
			if tc.request.ContractID == "" {
				tc.request.ContractID = "G-12345"
			}
			result, err := client.CreateCertificate(ctx, tc.request)

			// Verify results
			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				if tc.expectedError != nil {
					requireRootError(t, err, tc.expectedError)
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

func TestDeleteCertificate(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         DeleteCertificateRequest
		responseCode    int
		responseBody    string
		expectedError   error
		validationField string
	}{
		"204 success": {
			request:      DeleteCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusNoContent,
		},
		"validation failure - empty UUID": {
			request:         DeleteCertificateRequest{},
			expectedError:   ErrDeleteCertificate,
			validationField: "CertUUIDURL",
		},
		"404 not found": {
			request:      DeleteCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusNotFound,
			responseBody: `{
				"type": "error",
				"title": "Not Found",
				"detail": "certificate not found"
			}`,
			expectedError: ErrDeleteCertificate,
		},
		"500 api error": {
			request:      DeleteCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "delete certificate failed"
			}`,
			expectedError: ErrDeleteCertificate,
		},
		"401 unauthorized": {
			request:      DeleteCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusUnauthorized,
			responseBody: `{
				"type": "error",
				"title": "Unauthorized",
				"detail": "delete certificate failed"
			}`,
			expectedError: ErrDeleteCertificate,
		},
		"403 forbidden": {
			request:      DeleteCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusForbidden,
			responseBody: `{
				"type": "error",
				"title": "Forbidden",
				"detail": "delete certificate failed"
			}`,
			expectedError: ErrDeleteCertificate,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates/"+test.request.CertUUIDURL, r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				w.WriteHeader(test.responseCode)
				if test.responseBody != "" {
					mustWriteString(t, w, test.responseBody)
				}
			})
			defer server.Close()

			err := client.DeleteCertificate(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				return
			}

			require.NoError(t, err)
		})
	}
}

func TestUpdateCertificate(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         UpdateCertificateRequest
		responseCode    int
		responseBody    string
		expected        *UpdateCertificateResponse
		expectedError   error
		validationField string
	}{
		"200 success": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				ContractID:  "ctr_123",
				Body: UpdateCertificateBody{
					Name:       "updated.example.com",
					Cert:       "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
					PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----",
					Password:   ptr.To("secret"),
					CertType:   CertTypeAppInt,
				},
			},
			responseCode: http.StatusOK,
			responseBody: `{
				"uuid_url": "cert-123",
				"name": "updated.example.com",
				"host_name": "updated.example.com",
				"cert_type": 1,
				"cn": "updated.example.com",
				"created_at": "2024-01-01T00:00:00Z",
				"expired_at": "2025-01-01T00:00:00Z",
				"status": 1
			}`,
			expected: &UpdateCertificateResponse{
				CertificateResponse: CertificateResponse{
					UUIDURL:   "cert-123",
					Name:      "updated.example.com",
					HostName:  ptr.To("updated.example.com"),
					CertType:  CertTypeAppInt,
					CN:        "updated.example.com",
					CreatedAt: mustParseTime(t, "2024-01-01T00:00:00Z"),
					ExpiredAt: mustParseTime(t, "2025-01-01T00:00:00Z"),
					Status:    1,
				},
			},
		},
		"200 success - CA certificate sends empty private_key": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-456",
				ContractID:  "ctr_123",
				Body: UpdateCertificateBody{
					Name:     "updated-ca",
					Cert:     "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
					Password: ptr.To(""),
					CertType: CertTypeCAInt,
				},
			},
			responseCode: http.StatusOK,
			responseBody: `{
				"uuid_url": "cert-456",
				"name": "updated-ca",
				"cert_type": 6,
				"cn": "Example CA",
				"created_at": "2024-01-01T00:00:00Z",
				"expired_at": "2025-01-01T00:00:00Z",
				"status": 1
			}`,
			expected: &UpdateCertificateResponse{
				CertificateResponse: CertificateResponse{
					UUIDURL:   "cert-456",
					Name:      "updated-ca",
					CertType:  CertTypeCAInt,
					CN:        "Example CA",
					CreatedAt: mustParseTime(t, "2024-01-01T00:00:00Z"),
					ExpiredAt: mustParseTime(t, "2025-01-01T00:00:00Z"),
					Status:    1,
				},
			},
		},
		"validation failure - empty UUID": {
			request: UpdateCertificateRequest{
				Body: UpdateCertificateBody{
					CertType:   CertTypeAppInt,
					Cert:       "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
					PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----",
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "CertUUIDURL",
		},
		"validation failure - missing CertType": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				Body:        UpdateCertificateBody{Name: "test.example.com"},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "CertType",
		},
		"validation failure - uploaded missing Name": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				Body: UpdateCertificateBody{
					CertType:   CertTypeAppInt,
					Cert:       "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
					PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----",
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "Name",
		},
		"validation failure - CA missing Name": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-456",
				Body: UpdateCertificateBody{
					CertType: CertTypeCAInt,
					Cert:     "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "Name",
		},
		"validation failure - CA missing Cert": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-456",
				Body: UpdateCertificateBody{
					CertType: CertTypeCAInt,
					Name:     "updated-ca",
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "Cert",
		},
		"validation failure - uploaded missing Cert": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				Body: UpdateCertificateBody{
					CertType:   CertTypeAppInt,
					PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----",
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "Cert",
		},
		"validation failure - uploaded missing PrivateKey": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				Body: UpdateCertificateBody{
					CertType: CertTypeAppInt,
					Cert:     "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----",
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "PrivateKey",
		},
		"validation failure - invalid CertType": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				Body: UpdateCertificateBody{
					CertType: 99,
				},
			},
			expectedError:   ErrUpdateCertificate,
			validationField: "CertType",
		},
		"200 malformed JSON": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				ContractID:  "ctr_123",
				Body:        UpdateCertificateBody{CertType: CertTypeAppInt, Cert: "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----", PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----"},
			},
			responseCode:  http.StatusOK,
			responseBody:  `{"uuid_url":`,
			expectedError: ErrUpdateCertificate,
		},
		"404 not found": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				ContractID:  "ctr_123",
				Body:        UpdateCertificateBody{CertType: CertTypeAppInt, Cert: "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----", PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----"},
			},
			responseCode: http.StatusNotFound,
			responseBody: `{
				"type": "error",
				"title": "Not Found",
				"detail": "certificate not found"
			}`,
			expectedError: ErrUpdateCertificate,
		},
		"500 api error": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				ContractID:  "ctr_123",
				Body:        UpdateCertificateBody{CertType: CertTypeAppInt, Cert: "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----", PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----"},
			},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "update certificate failed"
			}`,
			expectedError: ErrUpdateCertificate,
		},
		"401 unauthorized": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				ContractID:  "ctr_123",
				Body:        UpdateCertificateBody{CertType: CertTypeAppInt, Cert: "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----", PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----"},
			},
			responseCode: http.StatusUnauthorized,
			responseBody: `{
				"type": "error",
				"title": "Unauthorized",
				"detail": "update certificate failed"
			}`,
			expectedError: ErrUpdateCertificate,
		},
		"403 forbidden": {
			request: UpdateCertificateRequest{
				CertUUIDURL: "cert-123",
				ContractID:  "ctr_123",
				Body:        UpdateCertificateBody{CertType: CertTypeAppInt, Cert: "-----BEGIN CERTIFICATE-----\nMIID...\n-----END CERTIFICATE-----", PrivateKey: "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----"},
			},
			responseCode: http.StatusForbidden,
			responseBody: `{
				"type": "error",
				"title": "Forbidden",
				"detail": "update certificate failed"
			}`,
			expectedError: ErrUpdateCertificate,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates/"+test.request.CertUUIDURL, r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")

				rawBody, err := io.ReadAll(r.Body)
				require.NoError(t, err)

				var rawFields map[string]any
				require.NoError(t, json.Unmarshal(rawBody, &rawFields))
				assert.Contains(t, rawFields, "private_key")

				var requestBody UpdateCertificateBody
				require.NoError(t, json.Unmarshal(rawBody, &requestBody))
				assert.Equal(t, test.request.Body.CertType, requestBody.CertType)
				assert.Equal(t, test.request.Body.Name, requestBody.Name)
				assert.Equal(t, test.request.Body.Cert, requestBody.Cert)
				assert.Equal(t, test.request.Body.PrivateKey, requestBody.PrivateKey)
				assert.Equal(t, test.request.Body.Password, requestBody.Password)

				w.WriteHeader(test.responseCode)
				if test.responseBody != "" {
					mustWriteString(t, w, test.responseBody)
				}
			})
			defer server.Close()

			result, err := client.UpdateCertificate(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestDeployCertificate(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         DeployCertificateRequest
		responseCode    int
		responseBody    string
		expectedError   error
		validationField string
	}{
		"200 success": {
			request:      DeployCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusOK,
		},
		"validation failure - empty UUID": {
			request:         DeployCertificateRequest{},
			expectedError:   ErrDeployCertificate,
			validationField: "CertUUIDURL",
		},
		"404 not found": {
			request:      DeployCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusNotFound,
			responseBody: `{
				"type": "error",
				"title": "Not Found",
				"detail": "certificate not found"
			}`,
			expectedError: ErrDeployCertificate,
		},
		"500 api error": {
			request:      DeployCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusInternalServerError,
			responseBody: `{
				"type": "error",
				"title": "Internal Server Error",
				"detail": "deploy certificate failed"
			}`,
			expectedError: ErrDeployCertificate,
		},
		"401 unauthorized": {
			request:      DeployCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusUnauthorized,
			responseBody: `{
				"type": "error",
				"title": "Unauthorized",
				"detail": "deploy certificate failed"
			}`,
			expectedError: ErrDeployCertificate,
		},
		"403 forbidden": {
			request:      DeployCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode: http.StatusForbidden,
			responseBody: `{
				"type": "error",
				"title": "Forbidden",
				"detail": "deploy certificate failed"
			}`,
			expectedError: ErrDeployCertificate,
		},
		"403 decoupled certificate deployment not enabled": {
			request:       DeployCertificateRequest{CertUUIDURL: "cert-123", ContractID: "ctr_123"},
			responseCode:  http.StatusForbidden,
			responseBody:  `{"message": "DecoupleCertAppFeatureKey is not enabled for tenant."}`,
			expectedError: ErrCertDeploymentNotEnabled,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/certificates/"+test.request.CertUUIDURL+"/deploy", r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				w.WriteHeader(test.responseCode)
				if test.responseBody != "" {
					mustWriteString(t, w, test.responseBody)
				}
			})
			defer server.Close()

			err := client.DeployCertificate(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				return
			}

			require.NoError(t, err)
		})
	}
}
