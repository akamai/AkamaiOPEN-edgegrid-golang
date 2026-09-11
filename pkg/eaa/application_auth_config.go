package eaa

import "time"

type (
	// OIDCSettings represents OIDC authentication settings.
	OIDCSettings struct {

		// AuthorizationEndpoint is the authorization endpoint.
		AuthorizationEndpoint string `json:"authorization_endpoint"`

		// CertsURI is the certificate endpoint URI.
		CertsURI string `json:"certs_uri"`

		// CheckSessionIframe is the session check iframe URL.
		CheckSessionIframe string `json:"check_session_iframe"`

		// DiscoveryURL is the OIDC discovery document URL.
		DiscoveryURL string `json:"discovery_url"`

		// EndSessionEndpoint is the logout/end session endpoint URL.
		EndSessionEndpoint string `json:"end_session_endpoint"`

		// JWKSURI is the JSON Web Key Set endpoint URI.
		JWKSURI string `json:"jwks_uri"`

		// OpenIDMetadata is the OpenID Connect metadata document.
		OpenIDMetadata string `json:"openid_metadata"`

		// TokenEndpoint is the OAuth2 token endpoint URL.
		TokenEndpoint string `json:"token_endpoint"`

		// UserinfoEndpoint is the OIDC userinfo endpoint URL.
		UserinfoEndpoint string `json:"userinfo_endpoint"`
	}

	// SAMLConfig is a simple SAML configuration object that matches the API expectation.
	SAMLConfig struct {

		// SP is the SAML service provider configuration.
		SP SPConfig `json:"sp"`

		// IDP is the SAML identity provider configuration.
		IDP IDPConfig `json:"idp"`

		// Subject is the SAML subject configuration.
		Subject SubjectConfig `json:"subject"`

		// Attrmap is the list of SAML attribute mappings.
		Attrmap []AttrMapping `json:"attrmap"`
	}

	// SPConfig represents SAML service provider configuration.
	SPConfig struct {

		// EntityID is the SP entity identifier.
		EntityID string `json:"entity_id"`

		// ACSURL is the Assertion Consumer Service URL.
		ACSURL string `json:"acs_url"`

		// SLOURL is the Single Logout URL.
		SLOURL string `json:"slo_url"`

		// ReqBind is the request binding method.
		ReqBind string `json:"req_bind"`

		// Metadata is the SP metadata XML.
		Metadata string `json:"metadata"`

		// DefaultRelayState is the default relay state URL.
		DefaultRelayState *string `json:"default_relay_state,omitempty"`

		// ForceAuth indicates whether forced re-authentication is required.
		ForceAuth bool `json:"force_auth"`

		// ReqVerify indicates whether request signature verification is enabled.
		ReqVerify bool `json:"req_verify"`

		// SignCert is the signing certificate.
		SignCert string `json:"sign_cert"`

		// RespEncr indicates whether response encryption is enabled.
		RespEncr bool `json:"resp_encr"`

		// EncrCert is the encryption certificate.
		EncrCert string `json:"encr_cert"`

		// EncrAlgo is the encryption algorithm.
		EncrAlgo string `json:"encr_algo"`

		// SLOReqVerify indicates whether SLO request signature verification is enabled.
		SLOReqVerify bool `json:"slo_req_verify"`

		// DSTURL is the destination URL.
		DSTURL string `json:"dst_url"`

		// SLOBind is the Single Logout binding method.
		SLOBind string `json:"slo_bind"`
	}

	// IDPConfig represents SAML identity provider configuration.
	IDPConfig struct {

		// EntityID is the IDP entity identifier.
		EntityID string `json:"entity_id"`

		// Metadata is the IDP metadata XML.
		Metadata string `json:"metadata"`

		// SignCert is the signing certificate.
		SignCert *string `json:"sign_cert,omitempty"`

		// SignKey is the signing private key.
		SignKey string `json:"sign_key"`

		// SelfSigned indicates whether the certificate is self-signed.
		SelfSigned bool `json:"self_signed"`

		// SignAlgo is the signing algorithm.
		SignAlgo string `json:"sign_algo"`

		// RespBind is the response binding method.
		RespBind string `json:"resp_bind"`

		// SLOURL is the Single Logout URL.
		SLOURL string `json:"slo_url"`

		// ECPIsEnabled indicates whether Enhanced Client/Proxy profile is enabled.
		ECPIsEnabled bool `json:"ecp_enable"`

		// ECPRespSignature indicates whether ECP response signature is required.
		ECPRespSignature bool `json:"ecp_resp_signature"`
	}

	// SubjectConfig represents SAML subject configuration.
	SubjectConfig struct {

		// Fmt is the subject name format.
		Fmt string `json:"fmt"`

		// Src is the attribute source.
		Src string `json:"src"`

		// Val is the attribute value or expression.
		Val string `json:"val"`

		// Rule is the mapping rule.
		Rule string `json:"rule"`
	}

	// AttrMapping represents SAML attribute mapping configuration.
	AttrMapping struct {

		// Name is the attribute name.
		Name string `json:"name"`

		// Fname is the friendly name of the attribute.
		Fname string `json:"fname"`

		// Fmt is the attribute name format.
		Fmt string `json:"fmt"`

		// Val is the attribute value or expression.
		Val string `json:"val"`

		// Src is the attribute source.
		Src string `json:"src"`

		// Rule is the mapping rule.
		Rule string `json:"rule"`
	}

	// WSFEDConfig contains WS-Federation configuration structs.
	WSFEDConfig struct {

		// SP is the WS-Federation service provider configuration.
		SP WSFEDSPConfig `json:"sp"`

		// IDP is the WS-Federation identity provider configuration.
		IDP WSFEDIDPConfig `json:"idp"`

		// Subject is the WS-Federation subject configuration.
		Subject WSFEDSubjectConfig `json:"subject"`

		// Attrmap is the list of WS-Federation attribute mappings.
		Attrmap []WSFEDAttrMapping `json:"attrmap"`
	}

	// WSFEDSPConfig represents WS-Federation service provider configuration.
	WSFEDSPConfig struct {

		// EntityID is the SP entity identifier.
		EntityID string `json:"entity_id"`

		// SLOURL is the Single Logout URL.
		SLOURL string `json:"slo_url"`

		// DSTURL is the destination URL.
		DSTURL string `json:"dst_url"`

		// RespBind is the response binding method.
		RespBind string `json:"resp_bind"`

		// TokenLife is the token lifetime in seconds.
		TokenLife int64 `json:"token_life"`

		// EncrAlgo is the encryption algorithm.
		EncrAlgo string `json:"encr_algo"`
	}

	// WSFEDIDPConfig represents WS-Federation identity provider configuration.
	WSFEDIDPConfig struct {

		// EntityID is the IDP entity identifier.
		EntityID string `json:"entity_id"`

		// SignAlgo is the signing algorithm.
		SignAlgo string `json:"sign_algo"`

		// SignCert is the signing certificate.
		SignCert string `json:"sign_cert"`

		// SignKey is the signing private key.
		SignKey string `json:"sign_key"`

		// SelfSigned indicates whether the certificate is self-signed.
		SelfSigned bool `json:"self_signed"`
	}

	// WSFEDSubjectConfig represents WS-Federation subject configuration.
	WSFEDSubjectConfig struct {

		// Fmt is the subject name format.
		Fmt string `json:"fmt"`

		// CustomFmt is the custom subject name format.
		CustomFmt string `json:"custom_fmt"`

		// Src is the attribute source.
		Src string `json:"src"`

		// Val is the attribute value or expression.
		Val string `json:"val"`

		// Rule is the mapping rule.
		Rule string `json:"rule"`
	}

	// WSFEDAttrMapping represents WS-Federation attribute mapping configuration.
	WSFEDAttrMapping struct {

		// Name is the attribute name.
		Name string `json:"name"`

		// Fmt is the attribute name format.
		Fmt string `json:"fmt"`

		// CustomFmt is the custom attribute name format.
		CustomFmt string `json:"custom_fmt"`

		// Val is the attribute value or expression.
		Val string `json:"val"`

		// Src is the attribute source.
		Src string `json:"src"`

		// Rule is the mapping rule.
		Rule string `json:"rule"`
	}

	// OIDCConfig contains OIDC configuration structs.
	OIDCConfig struct {

		// OIDCClients is the list of OIDC client configurations.
		OIDCClients []OIDCClient `json:"oidc_clients,omitempty"`
	}

	// OIDCClient represents an OIDC client configuration.
	OIDCClient struct {

		// ClientName is the OIDC client display name.
		ClientName string `json:"client_name"`

		// ClientID is the OIDC client identifier.
		ClientID string `json:"client_id"`

		// ClientSecret is the list of client secrets with timestamps.
		ClientSecret []OIDCClientSecret `json:"client_secret"`

		// ResponseType is the list of allowed OAuth2 response types.
		ResponseType []string `json:"response_type"`

		// ImplicitGrant indicates whether the implicit grant flow is enabled.
		ImplicitGrant bool `json:"implicit_grant"`

		// Type is the OIDC client type.
		Type string `json:"type"`

		// RedirectURIs is the list of allowed redirect URIs.
		RedirectURIs []string `json:"redirect_uris"`

		// JavaScriptOrigins is the list of allowed JavaScript origins for CORS.
		JavaScriptOrigins []string `json:"javascript_origins"`

		// LogoutURL is the client logout URL.
		LogoutURL string `json:"logout_url"`

		// LogoutSessionRequired indicates whether session logout notification is required.
		LogoutSessionRequired bool `json:"logout_session_required"`

		// PostLogoutRedirectURI is the list of allowed post-logout redirect URIs.
		PostLogoutRedirectURI []string `json:"post_logout_redirect_uri"`

		// Metadata is the OIDC client metadata document.
		Metadata string `json:"metadata"`

		// Claims is the list of OIDC claim configurations.
		Claims []OIDCClaim `json:"claims"`
	}

	// OIDCClientSecret represents OIDC client secret configuration.
	OIDCClientSecret struct {

		// Timestamp is the time when the secret was created.
		Timestamp time.Time `json:"timestamp"`

		// Value is the client secret value.
		Value string `json:"value"`
	}

	// OIDCClaim represents an OIDC claim configuration.
	OIDCClaim struct {

		// Name is the claim name.
		Name string `json:"name"`

		// Scope is the OIDC scope associated with this claim.
		Scope string `json:"scope"`

		// Val is the claim value or expression.
		Val string `json:"val"`

		// Src is the claim source.
		Src string `json:"src"`

		// Rule is the mapping rule.
		Rule string `json:"rule"`
	}
)
