package eaa

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateApplication(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          CreateApplicationRequest
		responseStatus   int
		responseBody     string
		expectedResponse *ApplicationResponse
		expectedError    error
		// expectedRequestBody, when set, is compared with the raw request body.
		expectedRequestBody string
	}{
		"200 OK minimal request omits advanced settings": {
			request: CreateApplicationRequest{
				Name:          "minimal-app",
				AppProfile:    1,
				AppType:       1,
				ClientAppMode: 1,
			},
			expectedRequestBody: `{
				"name": "minimal-app",
				"description": null,
				"app_profile": 1,
				"app_type": 1,
				"client_app_mode": 1,
				"saml": false,
				"oidc": false,
				"wsfed": false,
				"saml_settings": null,
				"oidc_settings": null,
				"wsfed_settings": null
			}`,
			responseStatus:   http.StatusOK,
			responseBody:     `{"uuid_url":"minimal-app-uuid","name":"minimal-app"}`,
			expectedResponse: &ApplicationResponse{UUIDURL: "minimal-app-uuid", Name: "minimal-app"},
		},
		"200 OK": {
			request: CreateApplicationRequest{
				Name:          "full-app",
				Description:   ptr.To("Full application"),
				AppProfile:    1,
				AppType:       1,
				ClientAppMode: 1,
				SAML:          true,
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"uuid_url": "full-app-uuid-456",
				"name": "full-app",
				"app_status": 1
			}`,
			expectedResponse: &ApplicationResponse{
				UUIDURL:   "full-app-uuid-456",
				Name:      "full-app",
				AppStatus: 1,
			},
		},
		"200 OK with all fields": {
			request: CreateApplicationRequest{
				Name:          "all-fields-app",
				Description:   ptr.To("App with all fields"),
				AppProfile:    2,
				AppType:       3,
				ClientAppMode: 1,
				AppBundle:     "bundle-uuid-1",
				AdvancedSettings: &AdvancedSettings{
					AppAuth:    "enable",
					G2OEnabled: "true",
					AllowCORS:  "true",
				},
				SAML:  true,
				OIDC:  true,
				WSFED: true,
				SAMLSettings: []SAMLConfig{{
					SP: SPConfig{
						EntityID:          "https://sp.example.com",
						ACSURL:            "https://sp.example.com/acs",
						SLOURL:            "https://sp.example.com/slo",
						ReqBind:           "post",
						Metadata:          "<xml/>",
						DefaultRelayState: ptr.To("https://sp.example.com/relay"),
						ForceAuth:         true,
						ReqVerify:         true,
						SignCert:          "sp-sign-cert",
						RespEncr:          true,
						EncrCert:          "sp-encr-cert",
						EncrAlgo:          "aes256",
						SLOReqVerify:      true,
						DSTURL:            "https://sp.example.com/dst",
						SLOBind:           "redirect",
					},
					IDP: IDPConfig{
						EntityID:         "https://idp.example.com",
						Metadata:         "<idp-xml/>",
						SignCert:         ptr.To("idp-sign-cert"),
						SignKey:          "idp-sign-key",
						SelfSigned:       true,
						SignAlgo:         "rsa-sha256",
						RespBind:         "post",
						SLOURL:           "https://idp.example.com/slo",
						ECPIsEnabled:     true,
						ECPRespSignature: true,
					},
					Subject: SubjectConfig{
						Fmt:  "email",
						Src:  "attribute",
						Val:  "user.email",
						Rule: "default",
					},
					Attrmap: []AttrMapping{{
						Name:  "email",
						Fname: "Email Address",
						Fmt:   "uri",
						Val:   "user.email",
						Src:   "attribute",
						Rule:  "default",
					}},
				}},
				OIDCSettings: &OIDCConfig{
					OIDCClients: []OIDCClient{{
						ClientName:            "test-client",
						ClientID:              "client-id-1",
						ClientSecret:          []OIDCClientSecret{{Timestamp: Timestamp{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}, Value: "secret-val"}},
						ResponseType:          []string{"code"},
						ImplicitGrant:         false,
						Type:                  "confidential",
						RedirectURIs:          []string{"https://app.example.com/callback"},
						JavaScriptOrigins:     []string{"https://app.example.com"},
						LogoutURL:             "https://app.example.com/logout",
						LogoutSessionRequired: true,
						PostLogoutRedirectURI: []string{"https://app.example.com/logged-out"},
						Metadata:              "oidc-metadata",
						Claims:                []OIDCClaim{{Name: "email", Scope: "openid", Val: "user.email", Src: "attribute", Rule: "default"}},
					}},
				},
				WSFEDSettings: []WSFEDConfig{{
					SP: WSFEDSPConfig{
						EntityID:  "https://wsfed-sp.example.com",
						SLOURL:    "https://wsfed-sp.example.com/slo",
						DSTURL:    "https://wsfed-sp.example.com/dst",
						RespBind:  "post",
						TokenLife: 3600,
						EncrAlgo:  "aes128",
					},
					IDP: WSFEDIDPConfig{
						EntityID:   "https://wsfed-idp.example.com",
						SignAlgo:   "rsa-sha256",
						SignCert:   "wsfed-sign-cert",
						SignKey:    "wsfed-sign-key",
						SelfSigned: true,
					},
					Subject: WSFEDSubjectConfig{
						Fmt:       "email",
						CustomFmt: "custom-fmt",
						Src:       "attribute",
						Val:       "user.email",
						Rule:      "default",
					},
					Attrmap: []WSFEDAttrMapping{{
						Name:      "email",
						Fmt:       "uri",
						CustomFmt: "custom-attr-fmt",
						Val:       "user.email",
						Src:       "attribute",
						Rule:      "default",
					}},
				}},
				TLSSuiteType: ptr.To(int64(1)),
				TLSSuiteName: ptr.To("modern"),
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"uuid_url": "all-fields-uuid",
				"name": "all-fields-app",
				"description": "App with all fields",
				"app_profile": 2,
				"app_type": 3,
				"client_app_mode": 1,
				"app_status": 2,
				"app_deployed": true,
				"app_operational": 1,
				"app_bundle": "bundle-uuid-1",
				"auth_enabled": "yes",
				"auth_type": 1,
				"bookmark_url": "https://bookmark.example.com",
				"cname": "app.cdn.example.com",
				"created_at": "2024-01-01T00:00:00Z",
				"domain_suffix": ".example.com",
				"failover_popName": "US-West-Failover",
				"fqdn_bridge_enabled": true,
				"host": "app.example.com",
				"modified_at": "2024-06-01T00:00:00Z",
				"oidc": true,
				"orig_tls": "true",
				"origin_host": "origin.internal.com",
				"origin_port": 8443,
				"pop": "pop-uuid-1",
				"popName": "US-East",
				"popRegion": "us-east-1",
				"rdp_version": "2",
				"resource": "/apps/all-fields-uuid",
				"saml": true,
				"saml_settings": [{"sp":{"entity_id":"https://sp.example.com","acs_url":"https://sp.example.com/acs","slo_url":"","req_bind":"","metadata":"","force_auth":false,"req_verify":false,"sign_cert":"","resp_encr":false,"encr_cert":"","encr_algo":"","slo_req_verify":false,"dst_url":"","slo_bind":""},"idp":{"entity_id":"","metadata":"","sign_key":"","self_signed":false,"sign_algo":"","resp_bind":"","slo_url":"","ecp_enable":false,"ecp_resp_signature":false},"subject":{"fmt":"email","src":"","val":"","rule":""},"attrmap":null}],
				"servers": [{"origin_host":"server1.internal.com","orig_tls":true,"origin_port":443,"origin_protocol":"https"}],
				"ssl_ca_cert": "ca-cert-content",
				"status": 1,
				"supported_client_version": 3,
				"tls_suite_name": "modern",
				"tunnel_internal_hosts": [{"host":"tunnel.internal.com","port_range":"22","proto_type":1}],
				"wsfed": true,
				"wsfed_settings": [{"sp":{"entity_id":"https://wsfed-sp.example.com","slo_url":"","dst_url":"","resp_bind":"","token_life":0,"encr_algo":""},"idp":{"entity_id":"","sign_algo":"","sign_cert":"","sign_key":"","self_signed":false},"subject":{"fmt":"","custom_fmt":"","src":"","val":"","rule":""},"attrmap":null}],
				"oidc_settings": {"authorization_endpoint":"https://auth.example.com/authorize","certs_uri":"https://auth.example.com/certs","check_session_iframe":"https://auth.example.com/session","discovery_url":"https://auth.example.com/.well-known","end_session_endpoint":"https://auth.example.com/logout","jwks_uri":"https://auth.example.com/jwks","openid_metadata":"metadata-doc","token_endpoint":"https://auth.example.com/token","userinfo_endpoint":"https://auth.example.com/userinfo"},
				"oidcclients": [{"uuid_url":"oidc-client-uuid-1","name":"test-client"}],
				"app_category": {"name":"web-apps","uuid_url":"cat-uuid-1"},
				"advanced_settings": {"app_auth":"enable","g2o_enabled":"true","allow_cors":"true"},
				"app_logo": "https://logo.example.com/app.png",
				"app_profile_id": "profile-id-1",
				"cert": "cert-uuid-1"
			}`,
			expectedResponse: &ApplicationResponse{
				UUIDURL:                "all-fields-uuid",
				Name:                   "all-fields-app",
				Description:            ptr.To("App with all fields"),
				AppProfile:             2,
				AppType:                3,
				ClientAppMode:          1,
				AppStatus:              2,
				AppDeployed:            true,
				AppOperational:         1,
				AppBundle:              "bundle-uuid-1",
				AuthEnabled:            "yes",
				AuthType:               1,
				BookmarkURL:            "https://bookmark.example.com",
				CName:                  ptr.To("app.cdn.example.com"),
				CreatedAt:              Timestamp{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
				DomainSuffix:           ".example.com",
				FailoverPopName:        "US-West-Failover",
				FQDNBridgeEnabled:      true,
				Host:                   ptr.To("app.example.com"),
				ModifiedAt:             Timestamp{time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)},
				OIDC:                   true,
				OrigTLS:                "true",
				OriginHost:             ptr.To("origin.internal.com"),
				OriginPort:             8443,
				POP:                    "pop-uuid-1",
				POPName:                "US-East",
				POPRegion:              "us-east-1",
				RDPVersion:             "2",
				Resource:               "/apps/all-fields-uuid",
				SAML:                   true,
				SAMLSettings:           []SAMLConfig{{SP: SPConfig{EntityID: "https://sp.example.com", ACSURL: "https://sp.example.com/acs"}, Subject: SubjectConfig{Fmt: "email"}}},
				Servers:                []Server{{OriginHost: "server1.internal.com", OrigTLS: true, OriginPort: 443, OriginProtocol: "https"}},
				SSLCACert:              "ca-cert-content",
				Status:                 1,
				SupportedClientVersion: 3,
				TLSSuiteName:           ptr.To("modern"),
				TunnelInternalHosts:    []TunnelInternalHost{{Host: "tunnel.internal.com", PortRange: "22", ProtoType: 1}},
				WSFED:                  true,
				WSFEDSettings:          []WSFEDConfig{{SP: WSFEDSPConfig{EntityID: "https://wsfed-sp.example.com"}}},
				OIDCSettings: &OIDCSettings{
					AuthorizationEndpoint: "https://auth.example.com/authorize",
					CertsURI:              "https://auth.example.com/certs",
					CheckSessionIframe:    "https://auth.example.com/session",
					DiscoveryURL:          "https://auth.example.com/.well-known",
					EndSessionEndpoint:    "https://auth.example.com/logout",
					JWKSURI:               "https://auth.example.com/jwks",
					OpenIDMetadata:        "metadata-doc",
					TokenEndpoint:         "https://auth.example.com/token",
					UserinfoEndpoint:      "https://auth.example.com/userinfo",
				},
				OIDCClients:      []AppOIDCClient{{UUIDURL: "oidc-client-uuid-1", Name: "test-client"}},
				AppCategory:      AppCategory{Name: "web-apps", UUIDURL: "cat-uuid-1"},
				AdvancedSettings: AdvancedSettings{AppAuth: "enable", G2OEnabled: "true", AllowCORS: "true"},
				AppLogo:          ptr.To("https://logo.example.com/app.png"),
				AppProfileID:     ptr.To("profile-id-1"),
				Cert:             ptr.To("cert-uuid-1"),
			},
		},
		"200 malformed JSON": {
			request: CreateApplicationRequest{
				Name:          "broken-app",
				AppProfile:    1,
				AppType:       1,
				ClientAppMode: 1,
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":`,
			expectedError:  ErrCreateApplication,
		},
		"400 bad request": {
			request: CreateApplicationRequest{
				Name:          "bad-app",
				AppProfile:    1,
				AppType:       1,
				ClientAppMode: 1,
			},
			responseStatus: http.StatusBadRequest,
			responseBody: `{
				"type":"validation_error",
				"title":"Bad Request",
				"detail":"invalid app payload"
			}`,
			expectedError: ErrCreateApplication,
		},
		"500 internal server error": {
			request: CreateApplicationRequest{
				Name:          "error-app",
				AppProfile:    1,
				AppType:       1,
				ClientAppMode: 1,
			},
			responseStatus: http.StatusInternalServerError,
			responseBody: `{
				"type":"error",
				"title":"Internal Server Error",
				"detail":"backend failure"
			}`,
			expectedError: ErrCreateApplication,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps", r.URL.Path)
				assert.Empty(t, r.URL.RawQuery)
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
				rawBody, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				var requestBody CreateApplicationRequest
				require.NoError(t, json.Unmarshal(rawBody, &requestBody))
				assert.Equal(t, test.request, requestBody)
				if test.expectedRequestBody != "" {
					assert.JSONEq(t, test.expectedRequestBody, string(rawBody))
				}
				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()
			result, err := client.CreateApplication(context.Background(), test.request)
			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}

	t.Run("validates request before sending", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			requestMade = true
			w.WriteHeader(http.StatusOK)
		})
		defer server.Close()

		result, err := client.CreateApplication(context.Background(), CreateApplicationRequest{})
		requireValidationError(t, err, ErrCreateApplication, "Name: cannot be blank")
		assert.ErrorContains(t, err, "AppProfile: cannot be blank")
		assert.ErrorContains(t, err, "AppType: cannot be blank")
		assert.ErrorContains(t, err, "ClientAppMode: cannot be blank")
		assert.Nil(t, result)
		assert.False(t, requestMade)
	})
}

func TestGetApplication(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          GetApplicationRequest
		responseStatus   int
		responseBody     string
		expectedResponse *ApplicationResponse
		expectedError    error
		expectedQuery    string
		withError        func(*testing.T, error)
	}{
		"200 OK": {
			request: GetApplicationRequest{
				AppUUIDURL: "full-app-uuid-456",
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"uuid_url":"full-app-uuid-456",
				"name":"full-app",
				"app_status":1
			}`,
			expectedResponse: &ApplicationResponse{
				UUIDURL:   "full-app-uuid-456",
				Name:      "full-app",
				AppStatus: 1,
			},
			expectedQuery: "",
		},
		"200 OK with all fields": {
			request: GetApplicationRequest{
				AppUUIDURL: "all-fields-app-uuid",
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"uuid_url": "all-fields-app-uuid",
				"name": "all-fields-app",
				"description": "Full app description",
				"app_profile": 2,
				"app_type": 3,
				"client_app_mode": 1,
				"app_status": 2,
				"app_deployed": true,
				"app_operational": 1,
				"app_bundle": "bundle-uuid-1",
				"auth_enabled": "yes",
				"auth_type": 1,
				"bookmark_url": "https://bookmark.example.com",
				"cname": "app.cdn.example.com",
				"created_at": "2024-01-01T00:00:00Z",
				"domain_suffix": ".example.com",
				"domain": 2,
				"failover_popName": "US-West-Failover",
				"fqdn_bridge_enabled": true,
				"host": "app.example.com",
				"modified_at": "2024-06-01T00:00:00Z",
				"oidc": true,
				"orig_tls": "true",
				"origin_host": "origin.internal.com",
				"origin_port": 8443,
				"pop": "pop-uuid-1",
				"popName": "US-East",
				"popRegion": "us-east-1",
				"rdp_version": "2",
				"resource": "/apps/all-fields-app-uuid",
				"saml": true,
				"saml_settings": [{"sp":{"entity_id":"https://sp.example.com","acs_url":"https://sp.example.com/acs","slo_url":"","req_bind":"","metadata":"","force_auth":false,"req_verify":false,"sign_cert":"","resp_encr":false,"encr_cert":"","encr_algo":"","slo_req_verify":false,"dst_url":"","slo_bind":""},"idp":{"entity_id":"","metadata":"","sign_key":"","self_signed":false,"sign_algo":"","resp_bind":"","slo_url":"","ecp_enable":false,"ecp_resp_signature":false},"subject":{"fmt":"email","src":"","val":"","rule":""},"attrmap":null}],
				"servers": [{"origin_host":"server1.internal.com","orig_tls":true,"origin_port":443,"origin_protocol":"https"}],
				"ssl_ca_cert": "ca-cert-content",
				"status": 1,
				"supported_client_version": 3,
				"tls_suite_name": "modern",
				"tunnel_internal_hosts": [{"host":"tunnel.internal.com","port_range":"22","proto_type":1}],
				"wsfed": true,
				"wsfed_settings": [{"sp":{"entity_id":"https://wsfed-sp.example.com","slo_url":"","dst_url":"","resp_bind":"","token_life":0,"encr_algo":""},"idp":{"entity_id":"","sign_algo":"","sign_cert":"","sign_key":"","self_signed":false},"subject":{"fmt":"","custom_fmt":"","src":"","val":"","rule":""},"attrmap":null}],
				"oidc_settings": {"authorization_endpoint":"https://auth.example.com/authorize","certs_uri":"https://auth.example.com/certs","check_session_iframe":"https://auth.example.com/session","discovery_url":"https://auth.example.com/.well-known","end_session_endpoint":"https://auth.example.com/logout","jwks_uri":"https://auth.example.com/jwks","openid_metadata":"metadata-doc","token_endpoint":"https://auth.example.com/token","userinfo_endpoint":"https://auth.example.com/userinfo"},
				"oidcclients": [{"uuid_url":"oidc-client-uuid-1","name":"test-client"}],
				"app_category": {"name":"web-apps","uuid_url":"cat-uuid-1"},
				"advanced_settings": {"app_auth":"enable","g2o_enabled":"true","allow_cors":"true"},
				"app_logo": "https://logo.example.com/app.png",
				"app_profile_id": "profile-id-1",
				"cert": "cert-uuid-1"
			}`,
			expectedResponse: &ApplicationResponse{
				UUIDURL:                "all-fields-app-uuid",
				Name:                   "all-fields-app",
				Description:            ptr.To("Full app description"),
				AppProfile:             2,
				AppType:                3,
				ClientAppMode:          1,
				AppStatus:              2,
				AppDeployed:            true,
				AppOperational:         1,
				AppBundle:              "bundle-uuid-1",
				AuthEnabled:            "yes",
				AuthType:               1,
				BookmarkURL:            "https://bookmark.example.com",
				CName:                  ptr.To("app.cdn.example.com"),
				CreatedAt:              Timestamp{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
				DomainSuffix:           ".example.com",
				Domain:                 2,
				FailoverPopName:        "US-West-Failover",
				FQDNBridgeEnabled:      true,
				Host:                   ptr.To("app.example.com"),
				ModifiedAt:             Timestamp{time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)},
				OIDC:                   true,
				OrigTLS:                "true",
				OriginHost:             ptr.To("origin.internal.com"),
				OriginPort:             8443,
				POP:                    "pop-uuid-1",
				POPName:                "US-East",
				POPRegion:              "us-east-1",
				RDPVersion:             "2",
				Resource:               "/apps/all-fields-app-uuid",
				SAML:                   true,
				SAMLSettings:           []SAMLConfig{{SP: SPConfig{EntityID: "https://sp.example.com", ACSURL: "https://sp.example.com/acs"}, Subject: SubjectConfig{Fmt: "email"}}},
				Servers:                []Server{{OriginHost: "server1.internal.com", OrigTLS: true, OriginPort: 443, OriginProtocol: "https"}},
				SSLCACert:              "ca-cert-content",
				Status:                 1,
				SupportedClientVersion: 3,
				TLSSuiteName:           ptr.To("modern"),
				TunnelInternalHosts:    []TunnelInternalHost{{Host: "tunnel.internal.com", PortRange: "22", ProtoType: 1}},
				WSFED:                  true,
				WSFEDSettings:          []WSFEDConfig{{SP: WSFEDSPConfig{EntityID: "https://wsfed-sp.example.com"}}},
				OIDCSettings: &OIDCSettings{
					AuthorizationEndpoint: "https://auth.example.com/authorize",
					CertsURI:              "https://auth.example.com/certs",
					CheckSessionIframe:    "https://auth.example.com/session",
					DiscoveryURL:          "https://auth.example.com/.well-known",
					EndSessionEndpoint:    "https://auth.example.com/logout",
					JWKSURI:               "https://auth.example.com/jwks",
					OpenIDMetadata:        "metadata-doc",
					TokenEndpoint:         "https://auth.example.com/token",
					UserinfoEndpoint:      "https://auth.example.com/userinfo",
				},
				OIDCClients:      []AppOIDCClient{{UUIDURL: "oidc-client-uuid-1", Name: "test-client"}},
				AppCategory:      AppCategory{Name: "web-apps", UUIDURL: "cat-uuid-1"},
				AdvancedSettings: AdvancedSettings{AppAuth: "enable", G2OEnabled: "true", AllowCORS: "true"},
				AppLogo:          ptr.To("https://logo.example.com/app.png"),
				AppProfileID:     ptr.To("profile-id-1"),
				Cert:             ptr.To("cert-uuid-1"),
			},
			expectedQuery: "",
		},
		"200 OK with contract ID": {
			request: GetApplicationRequest{
				AppUUIDURL: "contract-app-uuid-789",
				ContractID: "ctr_ABC123",
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"uuid_url":"contract-app-uuid-789",
				"name":"contract-app",
				"app_status":2
			}`,
			expectedResponse: &ApplicationResponse{
				UUIDURL:   "contract-app-uuid-789",
				Name:      "contract-app",
				AppStatus: 2,
			},
			expectedQuery: "contractId=ctr_ABC123",
		},
		"200 OK oidcclients null": {
			request:          GetApplicationRequest{AppUUIDURL: "oidc-app-uuid"},
			responseStatus:   http.StatusOK,
			responseBody:     `{"uuid_url":"oidc-app-uuid","oidcclients":null}`,
			expectedResponse: &ApplicationResponse{UUIDURL: "oidc-app-uuid"},
		},
		"200 OK oidcclients empty": {
			request:          GetApplicationRequest{AppUUIDURL: "oidc-app-uuid"},
			responseStatus:   http.StatusOK,
			responseBody:     `{"uuid_url":"oidc-app-uuid","oidcclients":[]}`,
			expectedResponse: &ApplicationResponse{UUIDURL: "oidc-app-uuid", OIDCClients: []AppOIDCClient{}},
		},
		"200 OK legacy oidc_clients key is ignored": {
			request:          GetApplicationRequest{AppUUIDURL: "oidc-app-uuid"},
			responseStatus:   http.StatusOK,
			responseBody:     `{"uuid_url":"oidc-app-uuid","oidc_clients":[{"client_name":"x"}]}`,
			expectedResponse: &ApplicationResponse{UUIDURL: "oidc-app-uuid"},
		},
		"200 malformed JSON": {
			request: GetApplicationRequest{
				AppUUIDURL: "broken-app-uuid",
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":`,
			expectedError:  ErrGetApplication,
			expectedQuery:  "",
		},
		"400 bad request": {
			request: GetApplicationRequest{
				AppUUIDURL: "bad-app-uuid",
			},
			responseStatus: http.StatusBadRequest,
			responseBody: `{
				"type":"validation_error",
				"title":"Bad Request",
				"detail":"invalid app UUID"
			}`,
			expectedError: ErrGetApplication,
			expectedQuery: "",
		},
		"404 not found": {
			request:        GetApplicationRequest{AppUUIDURL: "not-found-uuid"},
			responseStatus: http.StatusNotFound,
			responseBody:   `{"type":"not.found","title":"Not Found","detail":"application not found"}`,
			expectedError:  ErrGetApplication,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"500 internal server error": {
			request: GetApplicationRequest{
				AppUUIDURL: "error-app-uuid",
			},
			responseStatus: http.StatusInternalServerError,
			responseBody: `{
				"type":"error",
				"title":"Internal Server Error",
				"detail":"backend failure"
			}`,
			expectedError: ErrGetApplication,
			expectedQuery: "",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+test.request.AppUUIDURL, r.URL.Path)
				assert.Equal(t, test.expectedQuery, r.URL.RawQuery)
				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.GetApplication(context.Background(), test.request)
			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				if test.withError != nil {
					test.withError(t, err)
				}
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}

	t.Run("validates request before sending", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			requestMade = true
			w.WriteHeader(http.StatusOK)
		})
		defer server.Close()

		result, err := client.GetApplication(context.Background(), GetApplicationRequest{})
		requireValidationError(t, err, ErrGetApplication, "AppUUIDURL")
		assert.Nil(t, result)
		assert.False(t, requestMade)
	})
}

func TestUpdateApplication(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request        UpdateApplicationRequest
		responseStatus int
		responseBody   string
		expectedError  error
	}{
		"200 OK": {
			request: UpdateApplicationRequest{
				UUIDURL: "test-app-uuid-123",
				Body: UpdateApplicationBody{
					Name: "updated-app",
				},
			},
			responseStatus: http.StatusOK,
			responseBody: `{
				"uuid_url":"test-app-uuid-123",
				"name":"updated-app",
				"app_profile":0,
				"app_type":0,
				"client_app_mode":0,
				"bookmark_url":"",
				"orig_tls":"",
				"origin_port":0,
				"pop":"",
				"popName":"",
				"popRegion":"",
				"auth_enabled":"",
				"ssl_ca_cert":"",
				"app_deployed":false,
				"app_operational":0,
				"app_status":0,
				"status":0,
				"app_category":{},
				"app_bundle":"",
				"rdp_version":"",
				"supported_client_version":0,
				"saml":false,
				"oidc":false,
				"fqdn_bridge_enabled":false,
				"wsfed":false,
				"wsfed_settings":null
			}`,
		},
		"200 OK with all fields": {
			request: UpdateApplicationRequest{
				UUIDURL: "test-app-uuid-all",
				Body: UpdateApplicationBody{
					Name:                   "all-fields-update",
					Description:            ptr.To("Updated description"),
					AppProfile:             2,
					AppType:                3,
					ClientAppMode:          1,
					Host:                   ptr.To("app.example.com"),
					BookmarkURL:            "https://bookmark.example.com",
					AppLogo:                ptr.To("https://logo.example.com/logo.png"),
					OrigTLS:                "true",
					OriginHost:             ptr.To("origin.internal.com"),
					OriginPort:             8443,
					TunnelInternalHosts:    []TunnelInternalHost{{Host: "tunnel.internal.com", PortRange: "22", ProtoType: 1}},
					Servers:                []Server{{OriginHost: "server1.internal.com", OrigTLS: true, OriginPort: 443, OriginProtocol: "https"}},
					POP:                    "pop-uuid-1",
					AuthType:               1,
					Cert:                   ptr.To("cert-uuid-1"),
					AuthEnabled:            "yes",
					SSLCACert:              "ca-cert-content",
					AppCategory:            &AppCategory{Name: "web-apps", UUIDURL: "cat-uuid-1"},
					AppBundle:              "bundle-uuid-1",
					TLSSuiteType:           ptr.To(int64(1)),
					TLSSuiteName:           ptr.To("modern"),
					AppProfileID:           ptr.To("profile-id-1"),
					RDPVersion:             "2",
					SupportedClientVersion: 3,
					SAML:                   true,
					SAMLSettings:           []SAMLConfig{{SP: SPConfig{EntityID: "https://sp.example.com"}, IDP: IDPConfig{EntityID: "https://idp.example.com"}, Subject: SubjectConfig{Fmt: "email"}, Attrmap: []AttrMapping{{Name: "email", Fname: "Email", Fmt: "uri", Val: "user.email", Src: "attribute", Rule: "default"}}}},
					OIDC:                   true,
					OIDCSettings:           &OIDCConfig{OIDCClients: []OIDCClient{{ClientName: "oidc-client", ClientID: "cid-1"}}},
					FQDNBridgeEnabled:      true,
					WSFED:                  true,
					WSFEDSettings:          []WSFEDConfig{{SP: WSFEDSPConfig{EntityID: "https://wsfed.example.com", TokenLife: 3600}, IDP: WSFEDIDPConfig{EntityID: "https://wsfed-idp.example.com"}, Subject: WSFEDSubjectConfig{Fmt: "email", CustomFmt: "custom"}, Attrmap: []WSFEDAttrMapping{{Name: "email", Fmt: "uri", CustomFmt: "custom", Val: "user.email", Src: "attribute", Rule: "default"}}}},
					AdvancedSettings:       AdvancedSettings{AppAuth: "enable", G2OEnabled: "true"},
					Domain:                 "example.com",
				},
			},
			responseStatus: http.StatusOK,
			responseBody:   `{}`,
		},
		"400 bad request": {
			request: UpdateApplicationRequest{
				UUIDURL: "bad-app-uuid",
				Body: UpdateApplicationBody{
					Name: "updated-app",
				},
			},
			responseStatus: http.StatusBadRequest,
			responseBody: `{
				"type":"validation_error",
				"title":"Bad Request",
				"detail":"invalid update payload"
			}`,
			expectedError: ErrUpdateApplication,
		},
		"500 internal server error": {
			request: UpdateApplicationRequest{
				UUIDURL: "error-app-uuid",
				Body: UpdateApplicationBody{
					Name: "updated-app",
				},
			},
			responseStatus: http.StatusInternalServerError,
			responseBody: `{
				"type":"error",
				"title":"Internal Server Error",
				"detail":"backend failure"
			}`,
			expectedError: ErrUpdateApplication,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+test.request.UUIDURL, r.URL.Path)
				assert.Empty(t, r.URL.RawQuery)
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
				var requestBody UpdateApplicationBody
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, test.request.Body, requestBody)
				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()
			result, err := client.UpdateApplication(context.Background(), test.request)
			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, result)
		})
	}

	t.Run("validates request before sending", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			requestMade = true
			w.WriteHeader(http.StatusOK)
		})
		defer server.Close()

		result, err := client.UpdateApplication(context.Background(), UpdateApplicationRequest{})
		requireValidationError(t, err, ErrUpdateApplication, "UUIDURL")
		assert.Nil(t, result)
		assert.False(t, requestMade)
	})

	t.Run("app_category is sent as null when unset and as an object when set", func(t *testing.T) {
		t.Parallel()
		for name, tc := range map[string]struct {
			category *AppCategory
			expected string
		}{
			"unset": {expected: `null`},
			"set":   {category: &AppCategory{Name: "web-apps", UUIDURL: "cat-uuid-1"}, expected: `{"name":"web-apps","uuid_url":"cat-uuid-1"}`},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
					var requestBody map[string]json.RawMessage
					mustDecodeJSONBody(t, r, &requestBody)
					require.Contains(t, requestBody, "app_category")
					assert.JSONEq(t, tc.expected, string(requestBody["app_category"]))
					w.WriteHeader(http.StatusOK)
					mustWriteString(t, w, `{}`)
				})
				defer server.Close()

				_, err := client.UpdateApplication(context.Background(), UpdateApplicationRequest{
					UUIDURL: "test-uuid",
					Body:    UpdateApplicationBody{Name: "app", AppCategory: tc.category},
				})
				require.NoError(t, err)
			})
		}
	})

	t.Run("validates body Name is required", func(t *testing.T) {
		t.Parallel()
		requestMade := false
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			requestMade = true
			w.WriteHeader(http.StatusOK)
		})
		defer server.Close()

		result, err := client.UpdateApplication(context.Background(), UpdateApplicationRequest{
			UUIDURL: "test-uuid",
			Body:    UpdateApplicationBody{},
		})
		requireValidationError(t, err, ErrUpdateApplication, "Name")
		assert.Nil(t, result)
		assert.False(t, requestMade)
	})
}

func TestApplicationUpdateG2O(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          UpdateG2ORequest
		responseStatus   int
		responseBody     string
		expectedResponse *UpdateG2OResponse
		expectedError    error
		validationField  string
		withError        func(*testing.T, error)
	}{
		"200 OK": {
			request:        UpdateG2ORequest{AppUUIDURL: "test-app-uuid-123"},
			responseStatus: http.StatusOK,
			responseBody:   `{"g2o_enabled":"true","g2o_nonce":"test-nonce","g2o_key":"test-key"}`,
			expectedResponse: &UpdateG2OResponse{
				G2OEnabled: "true",
				G2ONonce:   "test-nonce",
				G2OKey:     "test-key",
			},
		},
		"200 malformed JSON": {
			request:        UpdateG2ORequest{AppUUIDURL: "test-app-uuid-123"},
			responseStatus: http.StatusOK,
			responseBody:   `{"g2o_enabled":`,
			expectedError:  ErrUpdateG2O,
		},
		"validation failure - missing AppUUIDURL": {
			request:         UpdateG2ORequest{},
			expectedError:   ErrUpdateG2O,
			validationField: "AppUUIDURL",
		},
		"400 bad request": {
			request:        UpdateG2ORequest{AppUUIDURL: "invalid-app-uuid"},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"validation_error","title":"Bad Request","detail":"invalid G2O update"}`,
			expectedError:  ErrUpdateG2O,
		},
		"404 not found": {
			request:        UpdateG2ORequest{AppUUIDURL: "not-found-uuid"},
			responseStatus: http.StatusNotFound,
			responseBody:   `{"type":"not.found","title":"Not Found","detail":"application not found"}`,
			expectedError:  ErrUpdateG2O,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"500 internal server error": {
			request:        UpdateG2ORequest{AppUUIDURL: "server-error-uuid"},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrUpdateG2O,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+test.request.AppUUIDURL+"/g2o", r.URL.Path)
				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.UpdateG2O(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				if test.withError != nil {
					test.withError(t, err)
				}
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestApplicationUpdateEdgeAuthentication(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          UpdateEdgeAuthenticationRequest
		responseStatus   int
		responseBody     string
		expectedResponse *UpdateEdgeAuthenticationResponse
		expectedError    error
		validationField  string
		withError        func(*testing.T, error)
	}{
		"200 OK": {
			request:        UpdateEdgeAuthenticationRequest{AppUUIDURL: "test-app-uuid-123"},
			responseStatus: http.StatusOK,
			responseBody:   `{"edge_cookie_key":"test-cookie-key","sla_object_url":"test-sla-url"}`,
			expectedResponse: &UpdateEdgeAuthenticationResponse{
				EdgeCookieKey: "test-cookie-key",
				SLAObjectURL:  "test-sla-url",
			},
		},
		"200 malformed JSON": {
			request:        UpdateEdgeAuthenticationRequest{AppUUIDURL: "test-app-uuid-123"},
			responseStatus: http.StatusOK,
			responseBody:   `{"edge_cookie_key":`,
			expectedError:  ErrUpdateEdgeAuthentication,
		},
		"validation failure - missing AppUUIDURL": {
			request:         UpdateEdgeAuthenticationRequest{},
			expectedError:   ErrUpdateEdgeAuthentication,
			validationField: "AppUUIDURL",
		},
		"400 bad request": {
			request:        UpdateEdgeAuthenticationRequest{AppUUIDURL: "invalid-app-uuid"},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"validation_error","title":"Bad Request","detail":"invalid edge auth update"}`,
			expectedError:  ErrUpdateEdgeAuthentication,
		},
		"404 not found": {
			request:        UpdateEdgeAuthenticationRequest{AppUUIDURL: "not-found-uuid"},
			responseStatus: http.StatusNotFound,
			responseBody:   `{"type":"not.found","title":"Not Found","detail":"application not found"}`,
			expectedError:  ErrUpdateEdgeAuthentication,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"500 internal server error": {
			request:        UpdateEdgeAuthenticationRequest{AppUUIDURL: "server-error-uuid"},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrUpdateEdgeAuthentication,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+test.request.AppUUIDURL+"/edgekey", r.URL.Path)
				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.UpdateEdgeAuthentication(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				if test.withError != nil {
					test.withError(t, err)
				}
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestGetApps(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request      ListApplicationsRequest
		rawQuery     string
		responseCode int
		responseBody string
		expectedResp *ListApplicationsResponse
	}{
		"uses explicit limit and offset": {
			request:      ListApplicationsRequest{ContractID: "ctr_1", Limit: 25, Offset: 50},
			rawQuery:     "contractId=ctr_1&fields=name%2Cuuid_url&limit=25&offset=50&ordering=name",
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"limit": 25,
					"offset": 50,
					"total_count": 2
				},
				"objects": [
					{"name": "app-a", "uuid_url": "app-1"},
					{"name": "app-b", "uuid_url": "app-2"}
				]
			}`,
			expectedResp: &ListApplicationsResponse{
				Meta:    PaginationMeta{Limit: 25, Offset: 50, TotalCount: 2},
				Objects: []App{{Name: "app-a", UUIDURL: "app-1"}, {Name: "app-b", UUIDURL: "app-2"}},
			},
		},
		"uses default paging values": {
			request:      ListApplicationsRequest{},
			rawQuery:     "fields=name%2Cuuid_url&limit=0&offset=0&ordering=name",
			responseCode: http.StatusOK,
			responseBody: `{
				"meta": {
					"limit": 0,
					"offset": 0,
					"total_count": 99
				},
				"objects": [
					{"name": "app-a", "uuid_url": "app-1"}
				]
			}`,
			expectedResp: &ListApplicationsResponse{
				Meta:    PaginationMeta{Limit: 0, Offset: 0, TotalCount: 99},
				Objects: []App{{Name: "app-a", UUIDURL: "app-1"}},
			},
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v3/mgmt-pop/apps", r.URL.Path)
				assert.Equal(t, tt.rawQuery, r.URL.RawQuery)
				w.WriteHeader(tt.responseCode)
				mustWriteString(t, w, tt.responseBody)
			})
			defer server.Close()

			resp, err := client.ListApplications(context.Background(), tt.request)
			require.NoError(t, err)
			assert.Equal(t, tt.expectedResp, resp)
		})
	}

	t.Run("500 API error", func(t *testing.T) {
		t.Parallel()
		client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, "/crux/v3/mgmt-pop/apps", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
			mustWriteString(t, w, `{
				"type": "internal-error",
				"title": "Internal Server Error",
				"detail": "unexpected failure"
			}`)
		})
		defer server.Close()

		resp, err := client.ListApplications(context.Background(), ListApplicationsRequest{})
		assert.Nil(t, resp)
		requireRootError(t, err, ErrListApplications)
	})

	t.Run("validation failure - negative limit", func(t *testing.T) {
		t.Parallel()
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		defer server.Close()

		resp, err := client.ListApplications(context.Background(), ListApplicationsRequest{Limit: -1})
		requireRootError(t, err, ErrListApplications)
		assert.Contains(t, err.Error(), "Limit")
		assert.Nil(t, resp)
	})

	t.Run("validation failure - negative offset", func(t *testing.T) {
		t.Parallel()
		client, server := mockAPIClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		defer server.Close()

		resp, err := client.ListApplications(context.Background(), ListApplicationsRequest{Offset: -1})
		requireRootError(t, err, ErrListApplications)
		assert.Contains(t, err.Error(), "Offset")
		assert.Nil(t, resp)
	})
}
