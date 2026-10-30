package eaa

import (
	"encoding/json"
	"fmt"
)

type (
	// CookieDomains is the list of cookie domains of an application.
	CookieDomains []string

	// UpdateG2OResponse represents the Ghost to Origin response while creating or updating.
	UpdateG2OResponse struct {
		// G2OEnabled indicates whether Ghost-to-Origin (G2O) is enabled.
		G2OEnabled string `json:"g2o_enabled"`

		// G2ONonce is the G2O nonce value.
		G2ONonce string `json:"g2o_nonce"`

		// G2OKey is the G2O signing key.
		G2OKey string `json:"g2o_key"`
	}

	// UpdateEdgeAuthenticationResponse represents the response from edge authentication configuration.
	UpdateEdgeAuthenticationResponse struct {
		// EdgeCookieKey is the edge authentication cookie key.
		EdgeCookieKey string `json:"edge_cookie_key"`

		// SLAObjectURL is the SLA object URL.
		SLAObjectURL string `json:"sla_object_url"`
	}

	// CustomHeader represents a custom header configuration.
	CustomHeader struct {
		// AttributeType is the type of the custom header attribute.
		AttributeType string `json:"attribute_type,omitempty"`

		// Header is the HTTP header name.
		Header string `json:"header,omitempty"`

		// Attribute is the attribute value for the custom header.
		Attribute string `json:"attribute"`
	}

	// RemoteApp represents a remote application configuration.
	RemoteApp struct {
		// RemoteApp is the remote application executable path.
		RemoteApp string `json:"remote_app"`

		// RemoteAppArgs is the arguments passed to the remote application.
		RemoteAppArgs string `json:"remote_app_args"`

		// RemoteAppDir is the working directory for the remote application.
		RemoteAppDir string `json:"remote_app_dir"`
	}

	// AdvancedSettings represents advanced configuration settings for an application.
	AdvancedSettings struct {
		// Acceleration is the acceleration setting.
		Acceleration string `json:"acceleration,omitempty"`

		// AllowCORS indicates whether CORS is allowed.
		AllowCORS string `json:"allow_cors,omitempty"`

		// AllowPeriodsInHeader indicates whether periods are allowed in header names.
		AllowPeriodsInHeader string `json:"allow_periods_in_header,omitempty"`

		// AnonymousServerConnLimit is the anonymous server connection limit.
		AnonymousServerConnLimit string `json:"anonymous_server_conn_limit,omitempty"`

		// AnonymousServerReqLimit is the anonymous server request limit.
		AnonymousServerReqLimit string `json:"anonymous_server_request_limit,omitempty"`

		// AppAuth is the application authentication setting.
		AppAuth string `json:"app_auth,omitempty"`

		// AppAuthDomain is the application authentication domain.
		AppAuthDomain *string `json:"app_auth_domain,omitempty"`

		// AppClientCertAuth is the application client certificate authentication setting.
		AppClientCertAuth string `json:"app_client_cert_auth,omitempty"`

		// AppCookieDomain is the cookie domain for the application.
		AppCookieDomain *string `json:"app_cookie_domain,omitempty"`

		// AppLocation is the application location identifier.
		AppLocation *string `json:"app_location"`

		// AppServerReadTimeout is the application server read timeout in seconds.
		AppServerReadTimeout NumericString `json:"app_server_read_timeout,omitempty"`

		// AuthenticatedServerConnLimit is the authenticated server connection limit.
		AuthenticatedServerConnLimit string `json:"authenticated_server_conn_limit,omitempty"`

		// AuthenticatedServerReqLimit is the authenticated server request limit.
		AuthenticatedServerReqLimit string `json:"authenticated_server_request_limit,omitempty"`

		// AWPGroupMode indicates whether AWP group policy mode is enabled.
		AWPGroupMode string `json:"awp_group_mode,omitempty"`

		// ClientCertAuth is the client certificate authentication setting.
		ClientCertAuth string `json:"client_cert_auth,omitempty"`

		// ClientCertUserParam is the client certificate user parameter.
		ClientCertUserParam *string `json:"client_cert_user_param,omitempty"`

		// CookieDomain is the list of cookie domains.
		CookieDomain CookieDomains `json:"cookie_domain"`

		// CORSHeaderList is the CORS allowed headers list.
		CORSHeaderList string `json:"cors_header_list,omitempty"`

		// CORSMaxAge is the maximum CORS preflight cache age.
		CORSMaxAge string `json:"cors_max_age,omitempty"`

		// CORSMethodList is the CORS allowed methods list.
		CORSMethodList string `json:"cors_method_list,omitempty"`

		// CORSOriginList is the CORS allowed origins list.
		CORSOriginList string `json:"cors_origin_list,omitempty"`

		// CORSSupportCredential indicates whether CORS supports credentials.
		CORSSupportCredential string `json:"cors_support_credential,omitempty"`

		// CustomHeaders is the list of custom HTTP headers to inject.
		CustomHeaders []CustomHeader `json:"custom_headers,omitzero"`

		// DisableUserAgentCheck indicates whether user agent checking is disabled.
		DisableUserAgentCheck string `json:"disable_user_agent_check,omitempty"`

		// DomainExceptionList is the list of domain exceptions.
		DomainExceptionList *string `json:"domain_exception_list,omitempty"`

		// DynamicIP indicates whether dynamic IP routing is enabled.
		DynamicIP *string `json:"dynamic_ip,omitempty"`

		// EBCheckEnabled indicates whether the Enterprise Browser JWT check is enabled.
		EBCheckEnabled string `json:"eb_check_enabled,omitempty"`

		// EdgeAuthenticationEnabled indicates whether edge authentication is enabled.
		EdgeAuthenticationEnabled string `json:"edge_authentication_enabled,omitempty"`

		// EdgeCookieKey is the edge authentication cookie key.
		EdgeCookieKey *string `json:"edge_cookie_key,omitempty"`

		// EdgeTransportManualMode indicates whether edge transport manual mode is active.
		EdgeTransportManualMode string `json:"edge_transport_manual_mode,omitempty"`

		// EdgeTransportPropertyID is the edge transport property identifier.
		EdgeTransportPropertyID *string `json:"edge_transport_property_id"`

		// EnableClientSideXHRRewrite indicates whether client-side XHR rewriting is enabled.
		EnableClientSideXHRRewrite string `json:"enable_client_side_xhr_rewrite,omitempty"`

		// ExternalCookieDomain is the external cookie domain.
		ExternalCookieDomain *string `json:"external_cookie_domain"`

		// ForceIPRoute indicates whether IP routing is forced.
		ForceIPRoute string `json:"force_ip_route,omitempty"`

		// ForceMFA indicates whether MFA is enforced.
		ForceMFA string `json:"force_mfa,omitempty"`

		// FormPostAttributes is the list of form POST attributes.
		FormPostAttributes []string `json:"form_post_attributes,omitzero"`

		// FormPostURL is the form POST submission URL.
		FormPostURL *string `json:"form_post_url,omitempty"`

		// ForwardTicketGrantingTicket indicates whether Kerberos TGT forwarding is enabled.
		ForwardTicketGrantingTicket string `json:"forward_ticket_granting_ticket,omitempty"`

		// G2OEnabled indicates whether Ghost-to-Origin (G2O) is enabled.
		G2OEnabled string `json:"g2o_enabled,omitempty"`

		// G2OKey is the G2O signing key.
		G2OKey *string `json:"g2o_key,omitempty"`

		// G2ONonce is the G2O nonce value.
		G2ONonce *string `json:"g2o_nonce,omitempty"`

		// HealthCheckFall is the number of failed checks before marking unhealthy.
		HealthCheckFall string `json:"health_check_fall,omitempty"`

		// HealthCheckHTTPHostHeader is the HTTP host header used in health checks.
		HealthCheckHTTPHostHeader *string `json:"health_check_http_host_header"`

		// HealthCheckHTTPURL is the URL path used for HTTP health checks.
		HealthCheckHTTPURL string `json:"health_check_http_url,omitempty"`

		// HealthCheckHTTPVersion is the HTTP version used for health checks.
		HealthCheckHTTPVersion string `json:"health_check_http_version,omitempty"`

		// HealthCheckInterval is the health check interval in milliseconds.
		HealthCheckInterval string `json:"health_check_interval,omitempty"`

		// HealthCheckRise is the number of successful checks before marking healthy.
		HealthCheckRise string `json:"health_check_rise,omitempty"`

		// HealthCheckTimeout is the health check timeout in milliseconds.
		HealthCheckTimeout NumericString `json:"health_check_timeout,omitempty"`

		// HealthCheckType is the health check type (0=TCP, 1=HTTP).
		HealthCheckType string `json:"health_check_type,omitempty"`

		// HiddenApp indicates whether the application is hidden.
		HiddenApp string `json:"hidden_app,omitempty"`

		// HostKey is the SSH host key.
		HostKey *string `json:"host_key"`

		// HSTSAge is the HSTS max age.
		HSTSAge string `json:"hsts_age,omitempty"`

		// HTTPOnlyCookie indicates whether cookies are HTTP-only.
		HTTPOnlyCookie string `json:"http_only_cookie,omitempty"`

		// HTTPSSSLV3 indicates whether SSLv3 is enabled for HTTPS connections.
		HTTPSSSLV3 string `json:"https_sslv3,omitempty"`

		// ICMPEnabled indicates whether ICMP is enabled.
		ICMPEnabled string `json:"icmp_enabled,omitempty"`

		// IdleCloseTimeSeconds is the idle connection close time in seconds.
		IdleCloseTimeSeconds NumericString `json:"idle_close_time_seconds,omitempty"`

		// IdleConnCeil is the upper bound for idle connections.
		IdleConnCeil string `json:"idle_conn_ceil,omitempty"`

		// IdleConnFloor is the lower bound for idle connections.
		IdleConnFloor string `json:"idle_conn_floor,omitempty"`

		// IdleConnStep is the idle connection step size.
		IdleConnStep string `json:"idle_conn_step,omitempty"`

		// IDPIdleExpiry is the IDP idle session expiry duration.
		IDPIdleExpiry *string `json:"idp_idle_expiry"`

		// IDPMaxExpiry is the IDP maximum session expiry duration.
		IDPMaxExpiry *string `json:"idp_max_expiry"`

		// IgnoreBypassMFA indicates whether MFA bypass is ignored.
		IgnoreBypassMFA string `json:"ignore_bypass_mfa,omitempty"`

		// IgnoreCnameResolution indicates whether CNAME resolution should be ignored.
		IgnoreCnameResolution string `json:"ignore_cname_resolution,omitempty"`

		// InjectAjaxJavascript indicates whether AJAX JavaScript injection is enabled.
		InjectAjaxJavascript string `json:"inject_ajax_javascript,omitempty"`

		// InterceptURL is the URL used for request interception.
		InterceptURL *string `json:"intercept_url,omitempty"`

		// InternalHostPort is the internal host port number.
		InternalHostPort string `json:"internal_host_port,omitempty"`

		// InternalHostname is the internal hostname for tunnel applications.
		InternalHostname *string `json:"internal_hostname,omitempty"`

		// IPAccessAllow is the IP access allow setting.
		IPAccessAllow string `json:"ip_access_allow,omitempty"`

		// IsBrotliEnabled indicates whether Brotli compression is enabled.
		IsBrotliEnabled string `json:"is_brotli_enabled,omitempty"`

		// IsSSLVerificationEnabled indicates whether SSL verification is enabled.
		IsSSLVerificationEnabled string `json:"is_ssl_verification_enabled,omitempty"`

		// JWTAudience is the expected JWT audience.
		JWTAudience *string `json:"jwt_audience,omitempty"`

		// JWTClaimMapping is the list of JWT group-claim mappings.
		JWTClaimMapping []map[string]any `json:"jwt_claim_mapping,omitzero"`

		// JWTClaimMappingEnabled indicates whether JWT claim mapping is enabled.
		JWTClaimMappingEnabled string `json:"jwt_claim_mapping_enabled,omitempty"`

		// JWTGracePeriod is the JWT grace period in seconds.
		JWTGracePeriod string `json:"jwt_grace_period,omitempty"`

		// JWTHeader is the request header that carries the JWT.
		JWTHeader string `json:"jwt_header,omitempty"`

		// JWTIsBearer indicates whether the JWT header uses the Bearer scheme ("on"/"off").
		JWTIsBearer string `json:"jwt_is_bearer,omitempty"`

		// JWTIssuers is the list of trusted JWT issuers.
		JWTIssuers *string `json:"jwt_issuers,omitempty"`

		// JWTReturnOption is the JWT return option (e.g. 401).
		JWTReturnOption string `json:"jwt_return_option,omitempty"`

		// JWTReturnURL is the URL to redirect to after JWT validation.
		JWTReturnURL *string `json:"jwt_return_url,omitempty"`

		// JWTUsername is the JWT claim used as the username.
		JWTUsername *string `json:"jwt_username,omitempty"`

		// KeepaliveConnectionPool is the keepalive connection pool size.
		KeepaliveConnectionPool string `json:"keepalive_connection_pool,omitempty"`

		// KeepaliveEnable indicates whether keepalive connections are enabled.
		KeepaliveEnable string `json:"keepalive_enable,omitempty"`

		// KeepaliveTimeout is the keepalive connection timeout.
		KeepaliveTimeout NumericString `json:"keepalive_timeout,omitempty"`

		// KerberosNegotiateOnce indicates whether Kerberos service-ticket negotiation is performed only on the login URI.
		KerberosNegotiateOnce string `json:"kerberos_negotiate_once,omitempty"`

		// KeyedKeepaliveEnable indicates whether keyed keepalive is enabled.
		KeyedKeepaliveEnable string `json:"keyed_keepalive_enable,omitempty"`

		// Keytab is the Kerberos keytab file content.
		Keytab *string `json:"keytab,omitempty"`

		// LoadBalancingMetric is the load balancing algorithm (e.g. round-robin).
		LoadBalancingMetric string `json:"load_balancing_metric,omitempty"`

		// LoggingEnabled indicates whether access logging is enabled.
		LoggingEnabled string `json:"logging_enabled,omitempty"`

		// LoginTimeout is the login session timeout in minutes.
		LoginTimeout NumericString `json:"login_timeout,omitempty"`

		// LoginURL is the login URL.
		LoginURL *string `json:"login_url"`

		// LogoutURL is the logout redirect URL.
		LogoutURL *string `json:"logout_url,omitempty"`

		// MDCEnable indicates whether MDC (Multi-Device Connect) is enabled.
		MDCEnable string `json:"mdc_enable,omitempty"`

		// MFA is the multi-factor authentication setting.
		MFA string `json:"mfa,omitempty"`

		// OffloadOnpremiseTraffic indicates whether on-premise traffic offloading is enabled.
		OffloadOnpremiseTraffic string `json:"offload_onpremise_traffic,omitempty"`

		// Onramp is the onramp configuration setting.
		Onramp string `json:"onramp,omitempty"`

		// PassPhrase is the passphrase for the private key.
		PassPhrase *string `json:"pass_phrase"`

		// PreauthConsent is the pre-authentication consent setting.
		PreauthConsent string `json:"preauth_consent,omitempty"`

		// PreauthEnforceURL is the URL to enforce pre-authentication.
		PreauthEnforceURL *string `json:"preauth_enforce_url,omitempty"`

		// PrivateKey is the private key for client certificate authentication.
		PrivateKey *string `json:"private_key"`

		// ProxyBufferSizeKB is the proxy buffer size in kilobytes.
		ProxyBufferSizeKB NumericString `json:"proxy_buffer_size_kb,omitempty"`

		// ProxyDisableClipboard indicates whether clipboard is disabled for proxied sessions.
		ProxyDisableClipboard string `json:"proxy_disable_clipboard,omitempty"`

		// RateLimit indicates whether rate limiting is enabled ("on"/"off").
		RateLimit string `json:"rate_limit,omitempty"`

		// RDPInitialProgram is the RDP initial program to launch.
		RDPInitialProgram *string `json:"rdp_initial_program,omitempty"`

		// RDPKeyboardLang is the RDP keyboard language setting.
		RDPKeyboardLang *string `json:"rdp_keyboard_lang,omitempty"`

		// RDPLegacyMode indicates whether RDP legacy mode is enabled.
		RDPLegacyMode string `json:"rdp_legacy_mode,omitempty"`

		// RDPRemoteApps is the list of RDP remote application configurations.
		RDPRemoteApps []RemoteApp `json:"rdp_remote_apps,omitzero"`

		// RDPTLS1 indicates whether TLS 1.x is enabled for RDP connections.
		RDPTLS1 string `json:"rdp_tls1,omitempty"`

		// RDPWindowColorDepth is the RDP window color depth.
		RDPWindowColorDepth *string `json:"rdp_window_color_depth,omitempty"`

		// RDPWindowHeight is the RDP window height in pixels.
		RDPWindowHeight *string `json:"rdp_window_height,omitempty"`

		// RDPWindowWidth is the RDP window width in pixels.
		RDPWindowWidth *string `json:"rdp_window_width,omitempty"`

		// RefreshStickyCookie indicates whether the sticky cookie is refreshed on each request.
		RefreshStickyCookie string `json:"refresh_sticky_cookie,omitempty"`

		// RemoteSparkAudio is the Spark remote audio setting.
		RemoteSparkAudio string `json:"remote_spark_audio,omitempty"`

		// RemoteSparkDisk is the Spark remote disk mapping setting.
		RemoteSparkDisk string `json:"remote_spark_disk,omitempty"`

		// RemoteSparkMapClipboard is the Spark clipboard mapping setting.
		RemoteSparkMapClipboard string `json:"remote_spark_mapClipboard,omitempty"`

		// RemoteSparkMapDisk is the Spark disk mapping setting.
		RemoteSparkMapDisk string `json:"remote_spark_mapDisk,omitempty"`

		// RemoteSparkMapPrinter is the Spark printer mapping setting.
		RemoteSparkMapPrinter string `json:"remote_spark_mapPrinter,omitempty"`

		// RemoteSparkMicrophone indicates whether microphone redirection is enabled for RDP.
		RemoteSparkMicrophone string `json:"remote_spark_microphone,omitempty"`

		// RemoteSparkPrinter is the Spark remote printer setting.
		RemoteSparkPrinter string `json:"remote_spark_printer,omitempty"`

		// RemoteSparkRecording indicates whether Spark session recording is enabled.
		RemoteSparkRecording string `json:"remote_spark_recording,omitempty"`

		// RequestBodyRewrite indicates whether request body rewriting is enabled.
		RequestBodyRewrite string `json:"request_body_rewrite,omitempty"`

		// RequestParameters is the map of custom request parameters.
		RequestParameters map[string]any `json:"request_parameters"`

		// SaaSEnabled indicates whether SaaS mode is enabled.
		SaaSEnabled string `json:"saas_enabled,omitempty"`

		// SegmentationPolicyEnable indicates whether segmentation policy is enabled.
		SegmentationPolicyEnable string `json:"segmentation_policy_enable,omitempty"`

		// SentryRedirect401 indicates how to handle 401 responses from the sentry.
		SentryRedirect401 string `json:"sentry_redirect_401,omitempty"`

		// SentryRestoreFormPost indicates whether form POST data is restored after sentry redirect.
		SentryRestoreFormPost string `json:"sentry_restore_form_post,omitempty"`

		// ServerCertValidate indicates whether the server certificate is validated.
		ServerCertValidate string `json:"server_cert_validate,omitempty"`

		// ServerRequestBurst is the maximum server request burst size.
		ServerRequestBurst string `json:"server_request_burst,omitempty"`

		// ServicePrincipalName is the service principal name.
		ServicePrincipalName *string `json:"service_principle_name,omitempty"`

		// SessionSticky indicates whether sticky sessions are enabled.
		SessionSticky string `json:"session_sticky,omitempty"`

		// SessionStickyCookieMaxAge is the maximum age of the sticky session cookie.
		SessionStickyCookieMaxAge string `json:"session_sticky_cookie_maxage,omitempty"`

		// SessionStickyServerCookie is the name of the server-side sticky session cookie.
		SessionStickyServerCookie *string `json:"session_sticky_server_cookie"`

		// SingleHostContentRW indicates whether single-host content rewriting is enabled.
		SingleHostContentRW string `json:"single_host_content_rw,omitempty"`

		// SingleHostCookieDomain is the cookie domain for single-host mode.
		SingleHostCookieDomain string `json:"single_host_cookie_domain,omitempty"`

		// SingleHostEnable indicates whether single-host mode is enabled.
		SingleHostEnable string `json:"single_host_enable,omitempty"`

		// SingleHostFQDN is the fully qualified domain name for single-host mode.
		SingleHostFQDN *string `json:"single_host_fqdn,omitempty"`

		// SingleHostPath is the URL path prefix for single-host mode.
		SingleHostPath *string `json:"single_host_path,omitempty"`

		// SLAObjectURL is the SLA object URL.
		SLAObjectURL *string `json:"sla_object_url,omitempty"`

		// SPDYEnabled indicates whether SPDY protocol support is enabled.
		SPDYEnabled string `json:"spdy_enabled,omitempty"`

		// SSHAuditEnabled indicates whether SSH session auditing is enabled.
		SSHAuditEnabled string `json:"ssh_audit_enabled,omitempty"`

		// SSO is the single sign-on configuration setting.
		SSO string `json:"sso,omitempty"`

		// StickyAgent indicates whether connector stickiness is enabled.
		StickyAgent string `json:"sticky_agent,omitempty"`

		// StickyCookies is the sticky cookies configuration.
		StickyCookies *string `json:"sticky_cookies,omitempty"`

		// UserName is the username for authentication.
		UserName *string `json:"user_name"`

		// WappAuth is the WAPP authentication setting.
		WappAuth string `json:"wapp_auth,omitempty"`

		// WebSocketEnabled indicates whether WebSocket support is enabled.
		WebSocketEnabled string `json:"websocket_enabled,omitempty"`

		// WildcardInternalHostname is the wildcard pattern for internal hostnames.
		WildcardInternalHostname string `json:"wildcard_internal_hostname,omitempty"`

		// XWappPoolEnabled indicates whether the WAPP connection pool is enabled.
		XWappPoolEnabled string `json:"x_wapp_pool_enabled,omitempty"`

		// XWappPoolSize is the WAPP connection pool size.
		XWappPoolSize NumericString `json:"x_wapp_pool_size,omitempty"`

		// XWappPoolTimeout is the WAPP connection pool timeout.
		XWappPoolTimeout NumericString `json:"x_wapp_pool_timeout,omitempty"`

		// XWappReadTimeout is the WAPP read timeout.
		XWappReadTimeout NumericString `json:"x_wapp_read_timeout,omitempty"`
	}
)

// UnmarshalJSON accepts a list, a single string, "", or null.
// A single string becomes a one-element list; "" and null become nil.
func (c *CookieDomains) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*c = nil
		return nil
	}

	var domain string
	if err := json.Unmarshal(data, &domain); err == nil {
		if domain == "" {
			*c = nil
			return nil
		}
		*c = CookieDomains{domain}
		return nil
	}

	var domains []string
	if err := json.Unmarshal(data, &domains); err != nil {
		return fmt.Errorf("cookie_domain: expected a string or a list of strings: %w", err)
	}
	*c = domains
	return nil
}
