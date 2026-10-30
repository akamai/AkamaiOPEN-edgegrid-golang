package eaa

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// CreateApplicationRequest contains all parameters required to create a new application in EAA.
	CreateApplicationRequest struct {
		// Name is the application name (required).
		Name string `json:"name"`

		// Description is the application description.
		Description *string `json:"description"`

		// AppProfile is the application profile type.
		AppProfile int64 `json:"app_profile"`

		// AppType is the application type (e.g., web, SaaS).
		AppType int64 `json:"app_type"`

		// ClientAppMode is the client application mode.
		ClientAppMode int64 `json:"client_app_mode"`

		// AppBundle is the app bundle UUID.
		AppBundle string `json:"app_bundle,omitempty"`

		// AdvancedSettings contains advanced configuration settings. When nil, the field is omitted and the API
		// creates the application with its default advanced settings.
		AdvancedSettings *AdvancedSettings `json:"advanced_settings,omitempty"`

		// SAML indicates whether SAML authentication is enabled.
		SAML bool `json:"saml"`

		// OIDC indicates whether OIDC authentication is enabled.
		OIDC bool `json:"oidc"`

		// WSFED indicates whether WSFED authentication is enabled.
		WSFED bool `json:"wsfed"`

		// SAMLSettings contains SAML configuration settings.
		SAMLSettings []SAMLConfig `json:"saml_settings"`

		// OIDCSettings contains OIDC configuration settings.
		OIDCSettings *OIDCConfig `json:"oidc_settings"`

		// WSFEDSettings contains WSFED configuration settings.
		WSFEDSettings []WSFEDConfig `json:"wsfed_settings"`

		// TLSSuiteType is the TLS suite type.
		TLSSuiteType *int64 `json:"tlsSuiteType,omitempty"`

		// TLSSuiteName is the TLS suite name.
		TLSSuiteName *string `json:"tls_suite_name,omitempty"`
	}

	// DeployApplicationRequest contains request parameters for DeployApplication.
	DeployApplicationRequest struct {
		// AppUUIDURL is the UUID URL of the application to deploy.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Body contains the request body fields for deploying an application.
		Body DeployApplicationBody
	}

	// DeployApplicationBody contains the request body fields for DeployApplication.
	DeployApplicationBody struct {
		// DeployNote is a note describing the deployment.
		DeployNote string `json:"deploy_note"`
	}

	// DeleteApplicationRequest contains request parameters for DeleteApplication.
	DeleteApplicationRequest struct {
		// AppUUIDURL is the UUID URL of the application to delete.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// RevokeApplicationRequest contains request parameters for RevokeApplication.
	RevokeApplicationRequest struct {
		// AppUUIDURL is the UUID URL of the application to revoke.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// GetApplicationRequest contains request parameters for GetApplication.
	GetApplicationRequest struct {
		// AppUUIDURL is the UUID URL of the application to retrieve.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// UpdateG2ORequest contains request parameters for UpdateG2O.
	UpdateG2ORequest struct {
		// AppUUIDURL is the UUID URL of the application.
		AppUUIDURL string
	}

	// UpdateEdgeAuthenticationRequest contains request parameters for UpdateEdgeAuthentication.
	UpdateEdgeAuthenticationRequest struct {
		// AppUUIDURL is the UUID URL of the application.
		AppUUIDURL string
	}

	// UpdateApplicationRequest contains request parameters for UpdateApplication.
	UpdateApplicationRequest struct {
		// UUIDURL is the URL-safe UUID of the application to update.
		UUIDURL string

		// Body contains the request body fields for updating the application.
		Body UpdateApplicationBody
	}

	// UpdateApplicationBody contains the body fields for updating an application.
	UpdateApplicationBody struct {
		// Name is the application name.
		Name string `json:"name"`

		// Description is the application description.
		Description *string `json:"description"`

		// AppProfile is the application profile type.
		AppProfile int64 `json:"app_profile"`

		// AppType is the application type.
		AppType int64 `json:"app_type"`

		// ClientAppMode is the client application mode.
		ClientAppMode int64 `json:"client_app_mode"`

		// Host is the application hostname.
		Host *string `json:"host"`

		// BookmarkURL is the bookmark URL.
		BookmarkURL string `json:"bookmark_url"`

		// AppLogo is the application logo URL.
		AppLogo *string `json:"app_logo"`

		// OrigTLS is the TLS configuration for the origin.
		OrigTLS string `json:"orig_tls"`

		// OriginHost is the origin server hostname.
		OriginHost *string `json:"origin_host"`

		// OriginPort is the origin server port.
		OriginPort int64 `json:"origin_port"`

		// TunnelInternalHosts is the list of internal tunnel hosts.
		TunnelInternalHosts []TunnelInternalHost `json:"tunnel_internal_hosts"`

		// Servers is the list of origin servers.
		Servers []Server `json:"servers"`

		// POP is the point of presence ID.
		POP string `json:"pop"`

		// AuthType is the authentication type.
		AuthType int64 `json:"auth_type"`

		// Cert is the certificate UUID.
		Cert *string `json:"cert"`

		// AuthEnabled indicates whether authentication is enabled.
		AuthEnabled string `json:"auth_enabled"`

		// SSLCACert is the SSL CA certificate.
		SSLCACert string `json:"ssl_ca_cert"`

		// AppCategory is the category of the application.
		AppCategory *AppCategory `json:"app_category"`

		// AppBundle is the app bundle UUID.
		AppBundle string `json:"app_bundle,omitempty"`

		// TLSSuiteType is the TLS suite type.
		TLSSuiteType *int64 `json:"tlsSuiteType,omitempty"`

		// TLSSuiteName is the TLS suite name.
		TLSSuiteName *string `json:"tls_suite_name"`

		// AppProfileID is the application profile identifier.
		AppProfileID *string `json:"app_profile_id"`

		// RDPVersion is the RDP protocol version.
		RDPVersion string `json:"rdp_version"`

		// SupportedClientVersion is the minimum supported client version.
		SupportedClientVersion int64 `json:"supported_client_version"`

		// SAML indicates whether SAML authentication is enabled.
		SAML bool `json:"saml"`

		// SAMLSettings contains SAML configuration settings.
		SAMLSettings []SAMLConfig `json:"saml_settings"`

		// OIDC indicates whether OIDC authentication is enabled.
		OIDC bool `json:"oidc"`

		// OIDCSettings contains OIDC configuration settings.
		OIDCSettings *OIDCConfig `json:"oidc_settings"`

		// FQDNBridgeEnabled indicates whether FQDN bridge is enabled.
		FQDNBridgeEnabled bool `json:"fqdn_bridge_enabled"`

		// WSFED indicates whether WS-Federation authentication is enabled.
		WSFED bool `json:"wsfed"`

		// WSFEDSettings contains WS-Federation configuration settings.
		WSFEDSettings []WSFEDConfig `json:"wsfed_settings"`

		// AdvancedSettings contains advanced configuration settings.
		AdvancedSettings AdvancedSettings `json:"advanced_settings"`

		// Domain is the application domain.
		Domain string `json:"domain"`
	}

	// Server represents server configuration for an application.
	Server struct {

		// OriginHost is the hostname of the origin server.
		OriginHost string `json:"origin_host"`

		// OrigTLS indicates whether TLS is enabled for the origin connection.
		OrigTLS bool `json:"orig_tls"`

		// OriginPort is the TCP port of the origin server.
		OriginPort int64 `json:"origin_port"`

		// OriginProtocol is the protocol used to connect to the origin (e.g., HTTP, HTTPS).
		OriginProtocol string `json:"origin_protocol"`
	}

	// TunnelInternalHost represents internal host configuration for tunnel applications.
	TunnelInternalHost struct {

		// Host is the hostname for the tunnel endpoint.
		Host string `json:"host"`

		// PortRange is the allowed port range for tunnel connections (e.g., "22", "80-443").
		PortRange string `json:"port_range"`

		// ProtoType is the protocol type identifier for the tunnel.
		ProtoType int64 `json:"proto_type"`
	}

	// ApplicationResponse represents the API response structure for retrieving an application.
	// This structure contains all properties of an application including its configuration,
	// authentication settings, and associated resources.
	ApplicationResponse struct {

		// AdvancedSettings contains advanced configuration options for the application.
		AdvancedSettings AdvancedSettings `json:"advanced_settings"`

		// AppCategory is the category classification of the application.
		AppCategory AppCategory `json:"app_category"`

		// AppBundle is the UUID of the application bundle.
		AppBundle string `json:"app_bundle"`

		// AppDeployed indicates whether the application has been deployed.
		AppDeployed bool `json:"app_deployed"`

		// AppLogo is the URL of the application logo image.
		AppLogo *string `json:"app_logo"`

		// AppOperational is the operational status code of the application.
		AppOperational int64 `json:"app_operational"`

		// AppProfile is the application profile type identifier.
		AppProfile int64 `json:"app_profile"`

		// AppProfileID is the application profile identifier string.
		AppProfileID *string `json:"app_profile_id"`

		// AppStatus is the current deployment status code.
		AppStatus int64 `json:"app_status"`

		// AppType is the application type identifier (e.g., web, tunnel, RDP).
		AppType int64 `json:"app_type"`

		// AuthEnabled indicates whether authentication is enabled.
		AuthEnabled string `json:"auth_enabled"`

		// AuthType is the authentication method identifier.
		AuthType int64 `json:"auth_type"`

		// BookmarkURL is the bookmark URL for the application.
		BookmarkURL string `json:"bookmark_url"`

		// Cert is the UUID of the associated TLS certificate.
		Cert *string `json:"cert"`

		// ClientAppMode is the client application mode identifier.
		ClientAppMode int64 `json:"client_app_mode"`

		// CName is the CNAME DNS record for the application.
		CName *string `json:"cname"`

		// CreatedAt is the timestamp when the application was created.
		CreatedAt Timestamp `json:"created_at"`

		// Description is the human-readable description of the application.
		Description *string `json:"description"`

		// DomainSuffix is the domain suffix appended to the application URL.
		DomainSuffix string `json:"domain_suffix"`

		// Domain is the application domain type (1 = custom, 2 = Akamai domain).
		Domain int64 `json:"domain"`

		// FailoverPopName is the name of the failover point of presence.
		FailoverPopName string `json:"failover_popName"`

		// FQDNBridgeEnabled indicates whether FQDN bridge is enabled.
		FQDNBridgeEnabled bool `json:"fqdn_bridge_enabled"`

		// Host is the external hostname for accessing the application.
		Host *string `json:"host"`

		// ModifiedAt is the timestamp when the application was last modified.
		ModifiedAt Timestamp `json:"modified_at"`

		// Name is the display name of the application.
		Name string `json:"name"`

		// OIDC indicates whether OpenID Connect authentication is enabled.
		OIDC bool `json:"oidc"`

		// OrigTLS indicates the TLS mode for origin connections.
		OrigTLS string `json:"orig_tls"`

		// OriginHost is the hostname of the backend origin server.
		OriginHost *string `json:"origin_host"`

		// OriginPort is the TCP port of the backend origin server.
		OriginPort int64 `json:"origin_port"`

		// POP is the UUID of the point of presence handling this application.
		POP string `json:"pop"`

		// POPName is the display name of the point of presence.
		POPName string `json:"popName"`

		// POPRegion is the geographic region of the point of presence.
		POPRegion string `json:"popRegion"`

		// RDPVersion is the RDP protocol version.
		RDPVersion string `json:"rdp_version"`

		// Resource is the resource identifier URI for the application.
		Resource string `json:"resource"`

		// SAML indicates whether SAML authentication is enabled.
		SAML bool `json:"saml"`

		// SAMLSettings contains SAML authentication configuration.
		SAMLSettings []SAMLConfig `json:"saml_settings"`

		// Servers is the list of backend origin servers.
		Servers []Server `json:"servers"`

		// SSLCACert is the SSL CA certificate content.
		SSLCACert string `json:"ssl_ca_cert"`

		// Status is the current status code of the application.
		Status int64 `json:"status"`

		// SupportedClientVersion is the minimum supported EAA client version.
		SupportedClientVersion int64 `json:"supported_client_version"`

		// TLSSuiteName is the name of the selected TLS cipher suite.
		TLSSuiteName *string `json:"tls_suite_name"`

		// TLSCipherSuite is a map of cipher suite names to their configurations.
		TLSCipherSuite map[string]TLSCipherSuite `json:"tls_cipher_suite"`

		// TunnelInternalHosts is the list of internal tunnel host configurations.
		TunnelInternalHosts []TunnelInternalHost `json:"tunnel_internal_hosts"`

		// UUIDURL is the UUID URL identifier of the application.
		UUIDURL string `json:"uuid_url"`

		// WSFED indicates whether WS-Federation authentication is enabled.
		WSFED bool `json:"wsfed"`

		// WSFEDSettings contains WS-Federation authentication configuration.
		WSFEDSettings []WSFEDConfig `json:"wsfed_settings"`

		// OIDCSettings contains OpenID Connect configuration endpoints.
		OIDCSettings *OIDCSettings `json:"oidc_settings"`

		// OIDCClients is the list of OIDC clients registered for the application (populated when OIDC is enabled).
		OIDCClients []AppOIDCClient `json:"oidcclients"`
	}

	// AppOIDCClient is an OIDC client reference returned in an application response.
	AppOIDCClient struct {
		// UUIDURL is the URL-safe UUID of the OIDC client.
		UUIDURL string `json:"uuid_url"`

		// Name is the OIDC client name.
		Name string `json:"name"`
	}

	// TLSCipherSuite represents TLS cipher suite configuration.
	TLSCipherSuite struct {

		// Default indicates whether this is the default cipher suite.
		Default bool `json:"default"`

		// Selected indicates whether this cipher suite is currently selected.
		Selected bool `json:"selected"`

		// SSLCipher is the cipher algorithm name.
		SSLCipher string `json:"ssl_cipher"`

		// SSLProtocols is the supported SSL/TLS protocol versions.
		SSLProtocols string `json:"ssl_protocols"`

		// WeakCipher indicates whether this cipher is considered weak.
		WeakCipher bool `json:"weak_cipher"`
	}

	// ResourceURI represents resource URI information.
	ResourceURI struct {

		// Directories is the URI path for directory resources.
		Directories string `json:"directories"`

		// Sites is the URI path for site resources.
		Sites string `json:"sites"`

		// Pop is the URI path for point of presence resources.
		Pop string `json:"pop"`

		// Href is the hyperlink reference for this resource.
		Href string `json:"href"`

		// Groups is the URI path for group resources.
		Groups string `json:"groups"`

		// Services is the URI path for service resources.
		Services string `json:"services"`
	}

	// DeployApplicationResponse represents the API response for deploying an application.
	DeployApplicationResponse struct {
		// CMDID is the deployment command identifier.
		CMDID string `json:"cmdid"`
	}

	// RevokeApplicationResponse represents the API response for revoking an application from deployment.
	RevokeApplicationResponse struct {
		// Status is the status message of the revoke request.
		Status string `json:"status"`
	}

	// App represents a simplified application structure returned by the list endpoint.
	App struct {

		// Name is the application name.
		Name string `json:"name"`

		// UUIDURL is the UUID URL of the application.
		UUIDURL string `json:"uuid_url"`
	}

	// ListApplicationsRequest contains request parameters for ListApplications.
	ListApplicationsRequest struct {
		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the maximum number of applications to return.
		Limit int64

		// Offset is the pagination offset.
		Offset int64
	}

	// ListApplicationsResponse represents the API response for listing applications.
	ListApplicationsResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Objects is the list of applications.
		Objects []App `json:"objects"`
	}

	// GetApplicationResponse is the response type for GetApplication.
	GetApplicationResponse = ApplicationResponse

	// CreateApplicationResponse is the response type for CreateApplication.
	CreateApplicationResponse = ApplicationResponse

	// UpdateApplicationResponse is the response type for UpdateApplication.
	UpdateApplicationResponse = ApplicationResponse
)

// Validate validates ListApplicationsRequest.
func (r ListApplicationsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Limit":  validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset": validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates DeployApplicationRequest.
func (r DeployApplicationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
		"DeployNote": validation.Validate(r.Body.DeployNote, validation.Required),
	})
}

// Validate validates DeleteApplicationRequest.
func (r DeleteApplicationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
	})
}

// Validate validates RevokeApplicationRequest.
func (r RevokeApplicationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
	})
}

// Validate validates GetApplicationRequest.
func (r GetApplicationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
	})
}

// Validate validates UpdateG2ORequest.
func (r UpdateG2ORequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
	})
}

// Validate validates UpdateEdgeAuthenticationRequest.
func (r UpdateEdgeAuthenticationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
	})
}

// Validate validates CreateApplicationRequest.
func (r CreateApplicationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Name":          validation.Validate(r.Name, validation.Required),
		"AppProfile":    validation.Validate(r.AppProfile, validation.Required),
		"AppType":       validation.Validate(r.AppType, validation.Required),
		"ClientAppMode": validation.Validate(r.ClientAppMode, validation.Required),
	})
}

// Validate validates UpdateApplicationRequest.
func (r UpdateApplicationRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"UUIDURL": validation.Validate(r.UUIDURL, validation.Required),
		"Body":    validation.Validate(r.Body),
	})
}

// Validate validates UpdateApplicationBody.
func (r UpdateApplicationBody) Validate() error {
	return validation.Errors{
		"Name": validation.Validate(r.Name, validation.Required),
	}.Filter()
}

// CreateApplication creates an application from a request payload.
func (e *eaa) CreateApplication(ctx context.Context, params CreateApplicationRequest) (*CreateApplicationResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("CreateApplication")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateApplication, ErrStructValidation, err)
	}

	var appResp ApplicationResponse
	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps").WithBody(params).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrCreateApplication, err)
	}
	resp, err := e.Exec(req, &appResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateApplication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrCreateApplication, e.Error(resp))
	}
	logger.Debug("CreateApplication succeeded", "Name", params.Name)
	return &appResp, nil
}

// UpdateG2O enables or refreshes G2O state for an application.
func (e *eaa) UpdateG2O(ctx context.Context, params UpdateG2ORequest) (*UpdateG2OResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("updateG2O")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateG2O, ErrStructValidation, err)
	}

	var g2oResp UpdateG2OResponse
	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps/%s/g2o", params.AppUUIDURL).WithBody(struct{}{}).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrUpdateG2O, err)
	}

	resp, err := e.Exec(req, &g2oResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateG2O, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateG2O, e.Error(resp))
	}
	return &g2oResp, nil
}

// UpdateEdgeAuthentication enables or refreshes edge authentication state for an application.
func (e *eaa) UpdateEdgeAuthentication(ctx context.Context, params UpdateEdgeAuthenticationRequest) (*UpdateEdgeAuthenticationResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("UpdateEdgeAuthentication")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateEdgeAuthentication, ErrStructValidation, err)
	}

	var edgeAuthResp UpdateEdgeAuthenticationResponse
	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps/%s/edgekey", params.AppUUIDURL).WithBody(struct{}{}).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrUpdateEdgeAuthentication, err)
	}

	resp, err := e.Exec(req, &edgeAuthResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateEdgeAuthentication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateEdgeAuthentication, e.Error(resp))
	}
	return &edgeAuthResp, nil
}

// DeployApplication deploys an application.
func (e *eaa) DeployApplication(ctx context.Context, params DeployApplicationRequest) (*DeployApplicationResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("DeployApplication")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrDeployApplication, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps/%s/deploy", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrDeployApplication, err)
	}

	var deployAppResp DeployApplicationResponse
	resp, err := e.Exec(req, &deployAppResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrDeployApplication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrDeployApplication, e.Error(resp))
	}
	return &deployAppResp, nil
}

// RevokeApplication removes the configuration of a deployed application from deployment.
func (e *eaa) RevokeApplication(ctx context.Context, params RevokeApplicationRequest) (*RevokeApplicationResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("RevokeApplication")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrRevokeApplication, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps/%s/revoke", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrRevokeApplication, err)
	}

	var revokeAppResp RevokeApplicationResponse
	resp, err := e.Exec(req, &revokeAppResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrRevokeApplication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrRevokeApplication, e.Error(resp))
	}
	return &revokeAppResp, nil
}

// DeleteApplication deletes an application.
func (e *eaa) DeleteApplication(ctx context.Context, params DeleteApplicationRequest) error {
	logger := e.Log(ctx)
	logger.Debug("DeleteApplication")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeleteApplication, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, "/crux/v1/mgmt-pop/apps/%s", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeleteApplication, err)
	}
	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeleteApplication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrDeleteApplication, e.Error(resp))
	}
	return nil
}

// UpdateApplication updates an application from a request payload.
func (e *eaa) UpdateApplication(ctx context.Context, params UpdateApplicationRequest) (*UpdateApplicationResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("UpdateApplication")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateApplication, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/crux/v1/mgmt-pop/apps/%s", params.UUIDURL).WithBody(params.Body).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrUpdateApplication, err)
	}

	var appResp ApplicationResponse
	resp, err := e.Exec(req, &appResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateApplication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateApplication, e.Error(resp))
	}

	return &appResp, nil
}

// GetApplication retrieves a single application by UUID.
func (e *eaa) GetApplication(ctx context.Context, params GetApplicationRequest) (*GetApplicationResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("GetApplication", "AppUUIDURL", params.AppUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetApplication, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetApplication, err)
	}
	var appResp ApplicationResponse
	resp, err := e.Exec(req, &appResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetApplication, err)
	}
	defer session.CloseResponseBody(resp)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetApplication, e.Error(resp))
	}
	return &appResp, nil
}

// ListApplications retrieves a page of applications.
func (e *eaa) ListApplications(ctx context.Context, params ListApplicationsRequest) (*ListApplicationsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListApplications")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListApplications, ErrStructValidation, err)
	}

	limit := params.Limit

	req, err := request.NewGet(ctx, "/crux/v3/mgmt-pop/apps").
		AddQueryParam("fields", "name,uuid_url").
		AddQueryParam("ordering", "name").
		AddQueryParam("limit", strconv.FormatInt(limit, 10)).
		AddQueryParam("offset", strconv.FormatInt(params.Offset, 10)).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListApplications, err)
	}

	var response ListApplicationsResponse
	resp, err := e.Exec(req, &response)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListApplications, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListApplications, e.Error(resp))
	}

	return &response, nil
}
