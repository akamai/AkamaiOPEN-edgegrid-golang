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

// Validate validates connector advanced settings.
func (r ConnAdvancedSettings) Validate() error {
	return validation.Errors{
		"NetworkInfo": validation.Validate(r.NetworkInfo, validation.Each(validation.Required)),
	}.Filter()
}

type (
	// Connector represents a connector (agent) in EAA.
	// A connector is a software component that enables secure access to applications behind a firewall.
	// This structure contains all properties of a connector including its configuration, status,
	// network information, and associated resources.
	Connector struct {

		// Name of the connector.
		Name string `json:"name"`

		// ActivationCode is the activation code for the connector.
		ActivationCode *string `json:"activation_code"`

		// AdvancedSettings contains advanced configuration settings.
		AdvancedSettings ConnAdvancedSettings `json:"advanced_settings"`

		// AgentInfraType is the infrastructure type of the agent.
		AgentInfraType int64 `json:"agent_infra_type"`

		// AgentType is the type of the agent.
		AgentType int64 `json:"agent_type"`

		// AgentUpgradeEnabled indicates whether agent upgrades are enabled.
		AgentUpgradeEnabled bool `json:"agent_upgrade_enabled"`

		// AgentUpgradeSuspended indicates whether agent upgrades are suspended.
		AgentUpgradeSuspended bool `json:"agent_upgrade_suspended"`

		// AgentVersion is the version of the agent software.
		AgentVersion *string `json:"agent_version"`

		// CPU is the CPU information.
		CPU *string `json:"cpu"`

		// DataService indicates whether data service is enabled.
		DataService bool `json:"data_service"`

		// DebugChannelPermitted indicates whether debug channel is permitted.
		DebugChannelPermitted bool `json:"debug_channel_permitted"`

		// Description of the connector.
		Description *string `json:"description"`

		// DHCP is the DHCP configuration.
		DHCP string `json:"dhcp"`

		// DiskSize contains disk size information.
		DiskSize *string `json:"disk_size"`

		// DownloadURL is the URL for downloading connector software.
		DownloadURL *string `json:"download_url"`

		// Gateway is the gateway address.
		Gateway *string `json:"gateway"`

		// GeoLocation is the geographic location.
		GeoLocation *string `json:"geo_location"`

		// Hostname of the connector.
		Hostname *string `json:"hostname"`

		// IPAddr is the IP address of the connector.
		IPAddr *string `json:"ip_addr"`

		// LastCheckin is the timestamp of the last check-in.
		LastCheckin *Timestamp `json:"last_checkin"`

		// LoadStatus is the current load status.
		LoadStatus *string `json:"load_status"`

		// MAC is the MAC address.
		MAC *string `json:"mac"`

		// ManualOverride indicates whether manual override is enabled.
		ManualOverride bool `json:"manual_override"`

		// OSUpgradesUpToDate indicates whether OS upgrades are up to date.
		OSUpgradesUpToDate bool `json:"os_upgrades_up_to_date"`

		// OSVersion is the operating system version.
		OSVersion *string `json:"os_version"`

		// Package is the package type (e.g., vmware, docker).
		Package int64 `json:"package"`

		// Policy is the policy associated with the connector.
		Policy string `json:"policy"`

		// PrivateIP is the private IP address of the connector.
		PrivateIP *string `json:"private_ip"`

		// PublicIP is the public IP address of the connector.
		PublicIP *string `json:"public_ip"`

		// RAMSize is the RAM size of the connector.
		RAMSize *string `json:"ram_size"`

		// Reach is the reachability status of the connector.
		Reach int64 `json:"reach"`

		// Region is the region where the connector is located.
		Region *string `json:"region"`

		// State is the current state of the connector.
		State int64 `json:"state"`

		// Status is the current status of the connector.
		Status int64 `json:"status"`

		// Subnet contains subnet information.
		Subnet *string `json:"subnet"`

		// Timezone is the timezone of the connector.
		Timezone *string `json:"tz"`

		// UnificationStatus is the unification status of the connector.
		UnificationStatus int64 `json:"unification_status"`

		// UpAppsCount is the count of applications that are up.
		UpAppsCount int64 `json:"up_apps_count"`

		// UpDirCount is the count of directories that are up.
		UpDirCount int64 `json:"up_dir_count"`

		// UUID is the UUID of the connector.
		UUID string `json:"uuid"`

		// UUIDURL is the UUID URL of the connector.
		UUIDURL string `json:"uuid_url"`
	}

	// ConnAdvancedSettings represents advanced settings for a connector.
	// These settings provide additional configuration options beyond the basic connector properties.
	ConnAdvancedSettings struct {
		// NetworkInfo contains network information associated with the connector.
		NetworkInfo []string `json:"network_info"`
	}

	// CreateConnectorRequest contains the parameters required to create a new connector.
	CreateConnectorRequest struct {
		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Body contains the request body fields for creating a connector.
		Body CreateConnectorBody
	}

	// CreateConnectorBody contains the request body fields for CreateConnector.
	CreateConnectorBody struct {
		// Name of the connector (required).
		Name string `json:"name"`

		// Description of the connector.
		Description *string `json:"description"`

		// Status of the connector (e.g., pending, approved).
		Status int64 `json:"status"`

		// AdvancedSettings contains advanced configuration settings.
		AdvancedSettings ConnAdvancedSettings `json:"advanced_settings"`

		// AuthService indicates whether authentication service is enabled.
		AuthService bool `json:"auth_service"`

		// DataService indicates whether data service is enabled.
		DataService bool `json:"data_service"`

		// DebugChannelPermitted indicates whether debug channel is permitted.
		DebugChannelPermitted bool `json:"debug_channel_permitted"`

		// Package is the package type (e.g., vmware, docker).
		Package int64 `json:"package"`
	}

	// GetConnectorRequest contains request parameters for GetConnector.
	GetConnectorRequest struct {
		// UUID URL of the connector to retrieve.
		ConnectorUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// DeleteConnectorRequest contains request parameters for DeleteConnector.
	DeleteConnectorRequest struct {
		// UUID URL of the connector to delete.
		ConnectorUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// ApproveConnectorRequest contains request parameters for ApproveConnector.
	ApproveConnectorRequest struct {
		// UUID URL of the connector to approve.
		ConnectorUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// UpdateConnectorBody contains the request body fields for UpdateConnector.
	UpdateConnectorBody struct {
		// Name is the connector name.
		Name string `json:"name"`

		// Description is the connector description.
		Description *string `json:"description"`

		// AdvancedSettings contains advanced configuration settings.
		AdvancedSettings ConnAdvancedSettings `json:"advanced_settings"`

		// DebugChannelPermitted indicates whether the debug channel is permitted.
		DebugChannelPermitted bool `json:"debug_channel_permitted"`

		// Package is the connector package type.
		Package int64 `json:"package"`

		// UUIDURL is the UUID URL of the connector.
		UUIDURL string `json:"uuid_url"`
	}

	// UpdateConnectorRequest contains the parameters required to update an existing connector.
	UpdateConnectorRequest struct {
		// ConnectorUUIDURL is the UUID URL of the connector to update (path parameter).
		ConnectorUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Body contains the request body fields for updating the connector.
		Body UpdateConnectorBody
	}

	// ListConnectorsRequest contains request parameters for ListConnectors.
	ListConnectorsRequest struct {
		// Offset is the pagination offset.
		Offset int64

		// Limit is the maximum number of connectors to return.
		Limit int64

		// ContractID is the contract identifier.
		ContractID string
	}

	// ListConnectorsResponse is the API response for listing connectors.
	ListConnectorsResponse struct {
		// Meta contains pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Connectors is the list of connectors returned by the API.
		Connectors []Connector `json:"objects"`
	}

	// ApproveConnectorResponse represents the API response for connector assignment operations.
	ApproveConnectorResponse struct {
		// Message is the response message from the API.
		Message string `json:"message"`
	}

	// GetConnectorResponse is the response type for GetConnector.
	GetConnectorResponse = Connector

	// CreateConnectorResponse is the response type for CreateConnector.
	CreateConnectorResponse = Connector

	// UpdateConnectorResponse is the response type for UpdateConnector.
	UpdateConnectorResponse = Connector
)

// Validate validates ListConnectorsRequest.
func (r ListConnectorsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Limit":  validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset": validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates GetConnectorRequest.
func (r GetConnectorRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConnectorUUIDURL": validation.Validate(r.ConnectorUUIDURL, validation.Required),
	})
}

// Validate validates DeleteConnectorRequest.
func (r DeleteConnectorRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConnectorUUIDURL": validation.Validate(r.ConnectorUUIDURL, validation.Required),
	})
}

// Validate validates ApproveConnectorRequest.
func (r ApproveConnectorRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConnectorUUIDURL": validation.Validate(r.ConnectorUUIDURL, validation.Required),
	})
}

// Validate validates UpdateConnectorRequest.
func (r UpdateConnectorRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConnectorUUIDURL": validation.Validate(r.ConnectorUUIDURL, validation.Required),
		"Body":             validation.Validate(r.Body),
	})
}

// Validate validates UpdateConnectorBody.
func (r UpdateConnectorBody) Validate() error {
	return validation.Errors{
		"Name":             validation.Validate(r.Name, validation.Required),
		"Package":          validation.Validate(r.Package, validation.Required),
		"AdvancedSettings": validation.Validate(r.AdvancedSettings),
	}.Filter()
}

// Validate validates CreateConnectorRequest.
func (r CreateConnectorRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body": validation.Validate(r.Body),
	})
}

// Validate validates CreateConnectorBody.
func (r CreateConnectorBody) Validate() error {
	return validation.Errors{
		"Name":             validation.Validate(r.Name, validation.Required),
		"Package":          validation.Validate(r.Package, validation.Required),
		"AdvancedSettings": validation.Validate(r.AdvancedSettings),
	}.Filter()
}

// UpdateConnector updates a connector by UUID.
func (e *eaa) UpdateConnector(ctx context.Context, params UpdateConnectorRequest) (*UpdateConnectorResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("UpdateConnector", "ConnectorUUIDURL", params.ConnectorUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateConnector, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/crux/v1/mgmt-pop/agents/%s", params.ConnectorUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrUpdateConnector, err)
	}

	var connResp Connector
	resp, err := e.Exec(req, &connResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateConnector, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateConnector, e.Error(resp))
	}

	return &connResp, nil
}

// CreateConnector creates a new connector.
func (e *eaa) CreateConnector(ctx context.Context, params CreateConnectorRequest) (*CreateConnectorResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("CreateConnector", "Name", params.Body.Name)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateConnector, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/agents").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrCreateConnector, err)
	}

	var connResp Connector
	resp, err := e.Exec(req, &connResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateConnector, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrCreateConnector, e.Error(resp))
	}

	return &connResp, nil
}

// GetConnector retrieves a single connector by UUID.
func (e *eaa) GetConnector(ctx context.Context, params GetConnectorRequest) (*GetConnectorResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("GetConnector", "ConnectorUUIDURL", params.ConnectorUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetConnector, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/agents/%s", params.ConnectorUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetConnector, err)
	}

	var connResp Connector
	resp, err := e.Exec(req, &connResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetConnector, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetConnector, e.Error(resp))
	}
	return &connResp, nil
}

// DeleteConnector deletes a connector by UUID.
func (e *eaa) DeleteConnector(ctx context.Context, params DeleteConnectorRequest) error {
	logger := e.Log(ctx)
	logger.Debug("DeleteConnector", "ConnectorUUIDURL", params.ConnectorUUIDURL)

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeleteConnector, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, "/crux/v1/mgmt-pop/agents/%s", params.ConnectorUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeleteConnector, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeleteConnector, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrDeleteConnector, e.Error(resp))
	}
	return nil
}

// ApproveConnector approves a connector by UUID.
func (e *eaa) ApproveConnector(ctx context.Context, params ApproveConnectorRequest) (*ApproveConnectorResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ApproveConnector", "ConnectorUUIDURL", params.ConnectorUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrApproveConnector, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/agents/%s/approve", params.ConnectorUUIDURL).WithBody(struct{}{}).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrApproveConnector, err)
	}

	var assignConnResp ApproveConnectorResponse
	resp, err := e.Exec(req, &assignConnResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrApproveConnector, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrApproveConnector, e.Error(resp))
	}
	return &assignConnResp, nil
}

// ListConnectors retrieves a list of connectors/agents.
func (e *eaa) ListConnectors(ctx context.Context, params ListConnectorsRequest) (*ListConnectorsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListConnectors")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListConnectors, ErrStructValidation, err)
	}

	reqBuilder := request.NewGet(ctx, "/crux/v1/mgmt-pop/agents")

	reqBuilder.AddQueryParam("expand", "true")
	reqBuilder.AddQueryParam("limit", strconv.FormatInt(params.Limit, 10))
	reqBuilder.AddQueryParam("offset", strconv.FormatInt(params.Offset, 10))
	reqBuilder.AddQueryParamIf("contractId", params.ContractID, params.ContractID != "")

	req, err := reqBuilder.Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListConnectors, err)
	}

	var response ListConnectorsResponse

	resp, err := e.Exec(req, &response)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListConnectors, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListConnectors, e.Error(resp))
	}

	return &response, nil
}
