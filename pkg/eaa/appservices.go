package eaa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var validAccessRuleSettingTypes = []any{
	AccessRuleSettingURL,
	AccessRuleSettingGroup,
	AccessRuleSettingUser,
	AccessRuleSettingClientIP,
	AccessRuleSettingCountry,
	AccessRuleSettingTime,
	AccessRuleSettingMethod,
	AccessRuleSettingBrowser,
	AccessRuleSettingOS,
	AccessRuleSettingDevice,
	AccessRuleSettingEAAClientAppHost,
	AccessRuleSettingEAAClientAppPort,
	AccessRuleSettingEAAClientAppProtocol,
	AccessRuleSettingDevicePosture,
	AccessRuleSettingDeviceRiskTier,
	AccessRuleSettingDeviceRiskTag,
}

var validServiceTypes = map[int64]bool{
	ServiceTypeWAFInt:          true,
	ServiceTypeAccelerationInt: true,
	ServiceTypeAVInt:           true,
	ServiceTypeIPSInt:          true,
	ServiceTypeSLBInt:          true,
	ServiceTypeAccessCtrlInt:   true,
	ServiceTypeRewriteInt:      true,
}

var validServiceStatuses = map[string]bool{
	RuleOn:     true,
	RuleOff:    true,
	"enabled":  true,
	"disabled": true,
}

type (
	// GetACLServiceRequest contains request parameters for GetACLService.
	GetACLServiceRequest struct {
		// AppUUIDURL is the URL-safe UUID of the application whose ACL service is retrieved.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the optional maximum number of objects to return. Omitted when 0 (API default page size).
		Limit int64

		// Offset is the optional pagination offset. Omitted when 0.
		Offset int64
	}

	// ListAccessControlRulesRequest contains request parameters for ListAccessControlRules.
	ListAccessControlRulesRequest struct {
		// ServiceUUIDURL is the URL-safe UUID of the service whose access control rules are listed.
		ServiceUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the optional maximum number of objects to return. Omitted when 0 (API default page size).
		Limit int64

		// Offset is the optional pagination offset. Omitted when 0.
		Offset int64
	}

	// RuleBody contains the request body fields for Creating and Modifying Rule.
	RuleBody struct {

		// Action is the action the rule takes.
		Action int64 `json:"action"`

		// Description is a description of the rule.
		Description *string `json:"description"`

		// GlobalRule indicates whether the rule is global.
		GlobalRule bool `json:"global_rule"`

		// MergeGlobal indicates whether to merge global rules.
		MergeGlobal bool `json:"merge_global"`

		// Name is the rule name.
		Name string `json:"name,omitempty"`

		// RuleType is the rule type.
		RuleType int64 `json:"rule_type"`

		// Settings is the list of defined rule settings.
		Settings []ACLSetting `json:"settings,omitzero"`

		// Status is the rule status (0 for disabled, 1 for enabled).
		Status int64 `json:"status"`
	}

	// RuleResourceURI represents the resource URI in a ModifyRule response.
	RuleResourceURI struct {

		// Href is the URI for this rule.
		Href string `json:"href"`

		// Service is the URI for the associated service.
		Service string `json:"service"`
	}

	// ServiceRuleResponse represents the API response containing a service access rule.
	ServiceRuleResponse struct {

		// Action is the action the rule takes.
		Action int64 `json:"action"`

		// Description is a description of the rule.
		Description *string `json:"description"`

		// GlobalRule indicates whether the rule is global.
		GlobalRule bool `json:"global_rule"`

		// MergeGlobal indicates whether to merge global rules.
		MergeGlobal bool `json:"merge_global"`

		// ModifiedAt is the timestamp marking the last rule modification.
		ModifiedAt Timestamp `json:"modified_at"`

		// Name is the rule name.
		Name string `json:"name"`

		// ResourceURI contains URIs for related resources.
		ResourceURI RuleResourceURI `json:"resource_uri"`

		// RuleType is the rule type.
		RuleType int64 `json:"rule_type"`

		// Settings is the list of defined rule settings.
		Settings []ACLSetting `json:"settings"`

		// Status is the rule status (0 for disabled, 1 for enabled).
		Status int64 `json:"status"`

		// UUIDURL is the uuid URL for this rule.
		UUIDURL string `json:"uuid_url"`
	}

	// ModifyRuleResponse represents the service returned by ModifyRule.
	ModifyRuleResponse struct {

		// Description is a description of the service.
		Description *string `json:"description"`

		// Name is the service name.
		Name string `json:"name"`

		// ServiceType is the numeric identifier for the service type.
		ServiceType int64 `json:"service_type"`

		// Settings are the service-specific settings. They are empty for the access control service.
		Settings map[string]any `json:"settings"`

		// Status is the service state: RuleOn or RuleOff.
		Status string `json:"status"`

		// UUIDURL is the URL-safe UUID of the service.
		UUIDURL string `json:"uuid_url"`
	}

	// ServiceBody contains the request body fields for ModifyRule, which enables or disables a service.
	ServiceBody struct {

		// Name is the service name. The name is left unchanged when empty.
		Name string `json:"name,omitempty"`

		// Status is the service state: RuleOn or RuleOff. It is always sent because the API disables a service
		// whose status is missing.
		Status string `json:"status"`
	}

	// CreateAccessRuleResponse is the response type for CreateAccessRule.
	CreateAccessRuleResponse = ServiceRuleResponse

	// ModifyAccessRuleResponse is the response type for ModifyAccessRule.
	ModifyAccessRuleResponse = ServiceRuleResponse

	// ModifyRuleRequest contains request parameters for ModifyRule.
	ModifyRuleRequest struct {

		// ServiceUUIDURL is the URL-safe UUID of the service to enable or disable (path parameter).
		ServiceUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request (query parameter).
		ContractID string

		// Body contains the request body fields for enabling or disabling the service.
		Body ServiceBody
	}

	// CreateAccessRuleRequest contains request parameters for CreateAccessRule.
	CreateAccessRuleRequest struct {

		// ServiceUUIDURL is the URL-safe UUID of the service to which the rule is added.
		ServiceUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Body contains the request body fields for creating the access control rule.
		Body RuleBody
	}

	// ModifyAccessRuleRequest contains request parameters for ModifyAccessRule.
	ModifyAccessRuleRequest struct {

		// ServiceUUIDURL is the URL-safe UUID of the service that owns the rule.
		ServiceUUIDURL string

		// RuleUUIDURL is the URL-safe UUID of the access control rule to modify.
		RuleUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Body contains the request body fields for modifying the access control rule.
		Body RuleBody
	}

	// DeleteAccessRuleRequest contains request parameters for DeleteAccessRule.
	DeleteAccessRuleRequest struct {
		// ServiceUUIDURL is the URL-safe UUID of the service that owns the rule.
		ServiceUUIDURL string

		// RuleUUIDURL is the URL-safe UUID of the access control rule to delete.
		RuleUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// GetACLServiceObject represents a single service object in a GetACLService response.
	GetACLServiceObject struct {

		// Service is the application service details.
		Service AppService `json:"service"`

		// Status is the current status code of the service.
		Status int64 `json:"status"`

		// UUIDURL is the UUID URL identifier.
		UUIDURL string `json:"uuid_url"`
	}

	// GetACLServiceResponse represents the API response for GetACLService.
	GetACLServiceResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Objects is the list of services associated with the application.
		Objects []GetACLServiceObject `json:"objects"`
	}

	// ACLSetting represents a single access control list setting.
	ACLSetting struct {

		// Operator is the comparison operator (e.g., "==", "!=").
		Operator string `json:"operator"`

		// Type is the ACL setting type (e.g., url, group, clientip).
		Type string `json:"type"`

		// Value is the comparison value for the ACL condition.
		Value string `json:"value"`
	}

	// AccessRule represents an access control rule.
	AccessRule struct {

		// Name is the display name of the access control rule.
		Name string `json:"name"`

		// Status is the rule status code (enabled/disabled).
		Status int64 `json:"status"`

		// Settings is the list of ACL conditions for this rule.
		Settings []ACLSetting `json:"settings"`

		// UUIDURL is the UUID URL identifier of the rule.
		UUIDURL string `json:"uuid_url"`
	}

	// AppService represents an application service.
	AppService struct {
		// Name is the human-readable name of the service.
		Name string `json:"name"`

		// ServiceType is the numeric identifier for the service type.
		ServiceType int64 `json:"service_type"`

		// Status is the current state of the service (e.g. "enabled" or "disabled").
		Status string `json:"status"`

		// UUIDURL is the URL-safe UUID of the service.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAccessControlRulesResponse represents the response from the ListAccessControlRules API call.
	ListAccessControlRulesResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// ACLRules is the list of access control rules for the service.
		ACLRules []AccessRule `json:"objects"`
	}
)

// Validate validates GetACLServiceRequest.
func (r GetACLServiceRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
		"Limit":      validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":     validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates ListAccessControlRulesRequest.
func (r ListAccessControlRulesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ServiceUUIDURL": validation.Validate(r.ServiceUUIDURL, validation.Required),
		"Limit":          validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":         validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates RuleBody.
func (r RuleBody) Validate() error {
	return validation.Errors{
		"Name":     validation.Validate(r.Name, validation.Required),
		"Settings": validation.Validate(r.Settings, validation.Each(validation.By(validateACLSetting))),
	}.Filter()
}

// Validate validates ServiceBody.
func (b ServiceBody) Validate() error {
	return validation.Errors{
		"Status": validation.Validate(b.Status, validation.Required, validation.In(RuleOn, RuleOff)),
	}.Filter()
}

// Validate validates ModifyRuleRequest.
func (r ModifyRuleRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ServiceUUIDURL": validation.Validate(r.ServiceUUIDURL, validation.Required),
		"Body":           validation.Validate(r.Body),
	})
}

// Validate validates CreateAccessRuleRequest.
func (r CreateAccessRuleRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ServiceUUIDURL": validation.Validate(r.ServiceUUIDURL, validation.Required),
		"Body":           validation.Validate(r.Body),
	})
}

// Validate validates ModifyAccessRuleRequest.
func (r ModifyAccessRuleRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ServiceUUIDURL": validation.Validate(r.ServiceUUIDURL, validation.Required),
		"RuleUUIDURL":    validation.Validate(r.RuleUUIDURL, validation.Required),
		"Body":           validation.Validate(r.Body),
	})
}

// Validate validates DeleteAccessRuleRequest.
func (r DeleteAccessRuleRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ServiceUUIDURL": validation.Validate(r.ServiceUUIDURL, validation.Required),
		"RuleUUIDURL":    validation.Validate(r.RuleUUIDURL, validation.Required),
	})
}

// Validate validates the ACL setting configuration.
func (r ACLSetting) Validate() error {
	return validation.Errors{
		"Operator": validation.Validate(r.Operator, validation.Required, validation.In(OperatorIs, OperatorIsNot)),
		"Type":     validation.Validate(r.Type, validation.Required, validation.In(validAccessRuleSettingTypes...)),
		"Value":    validation.Validate(r.Value, validation.Required),
	}.Filter()
}

// UnmarshalJSON decodes an ACL setting. The API returns the values of some setting types, such as device posture,
// as numbers or objects instead of strings; those values are kept as their JSON text.
func (r *ACLSetting) UnmarshalJSON(data []byte) error {
	var raw struct {
		Operator string          `json:"operator"`
		Type     string          `json:"type"`
		Value    json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Operator, r.Type, r.Value = raw.Operator, raw.Type, ""
	if len(raw.Value) == 0 || string(raw.Value) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw.Value, &r.Value); err != nil {
		r.Value = string(raw.Value)
	}
	return nil
}

// Validate validates an access control rule.
func (r AccessRule) Validate() error {
	return validation.Errors{
		"Name":     validation.Validate(r.Name, validation.Required),
		"Settings": validation.Validate(r.Settings, validation.Each(validation.By(validateACLSetting))),
	}.Filter()
}

// Validate validates an application service.
func (r AppService) Validate() error {
	return validation.Errors{
		"ServiceType": validation.Validate(r.ServiceType, validation.By(validateServiceType)),
		"Status":      validation.Validate(r.Status, validation.Required, validation.By(validateServiceStatus)),
	}.Filter()
}

func validateACLSetting(value any) error {
	setting, ok := value.(ACLSetting)
	if !ok {
		return errors.New("must be a valid ACL setting")
	}
	return setting.Validate()
}

func validateServiceType(value any) error {
	serviceType, ok := value.(int64)
	if !ok || !validServiceTypes[serviceType] {
		return errors.New("must be a valid service type")
	}
	return nil
}

func validateServiceStatus(value any) error {
	status, ok := value.(string)
	if !ok || !validServiceStatuses[status] {
		return errors.New("must be a valid service status")
	}
	return nil
}

// CreateAccessRule creates an access control rule.
func (e *eaa) CreateAccessRule(ctx context.Context, params CreateAccessRuleRequest) (*CreateAccessRuleResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("CreateAccessRule", "serviceUUIDURL", params.ServiceUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateAccessRule, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/services/%s/rules", params.ServiceUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrCreateAccessRule, err)
	}

	var result CreateAccessRuleResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateAccessRule, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrCreateAccessRule, e.Error(resp))
	}

	return &result, nil
}

// DeleteAccessRule deletes an access control rule.
func (e *eaa) DeleteAccessRule(ctx context.Context, params DeleteAccessRuleRequest) error {
	logger := e.Log(ctx)
	logger.Debug("DeleteAccessRule", "serviceUUIDURL", params.ServiceUUIDURL, "ruleUUIDURL", params.RuleUUIDURL)

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeleteAccessRule, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, "/crux/v1/mgmt-pop/services/%s/rules/%s", params.ServiceUUIDURL, params.RuleUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeleteAccessRule, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeleteAccessRule, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrDeleteAccessRule, e.Error(resp))
	}
	logger.Debug("delete Access Rule succeeded")
	return nil
}

// ModifyAccessRule modifies an existing access control rule.
func (e *eaa) ModifyAccessRule(ctx context.Context, params ModifyAccessRuleRequest) (*ModifyAccessRuleResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ModifyAccessRule", "serviceUUIDURL", params.ServiceUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrModifyAccessRule, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/crux/v1/mgmt-pop/services/%s/rules/%s", params.ServiceUUIDURL, params.RuleUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrModifyAccessRule, err)
	}

	var result ModifyAccessRuleResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrModifyAccessRule, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrModifyAccessRule, e.Error(resp))
	}

	return &result, nil
}

// ModifyRule enables or disables a service.
func (e *eaa) ModifyRule(ctx context.Context, params ModifyRuleRequest) (*ModifyRuleResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ModifyRule", "serviceUUIDURL", params.ServiceUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrModifyRule, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/crux/v1/mgmt-pop/services/%s", params.ServiceUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrModifyRule, err)
	}

	var result ModifyRuleResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrModifyRule, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrModifyRule, e.Error(resp))
	}

	return &result, nil
}

// GetACLService retrieves the ACL service for an application.
func (e *eaa) GetACLService(ctx context.Context, params GetACLServiceRequest) (*GetACLServiceResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("GetACLService", "AppUUIDURL", params.AppUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetAppServices, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s/services", params.AppUUIDURL).
		AddQueryParam("expand", "true").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetAppServices, err)
	}

	var result GetACLServiceResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetAppServices, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetAppServices, e.Error(resp))
	}

	return &result, nil
}

// ListAccessControlRules retrieves access control rules for a service.
func (e *eaa) ListAccessControlRules(ctx context.Context, params ListAccessControlRulesRequest) (*ListAccessControlRulesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAccessControlRules", "ServiceUUIDURL", params.ServiceUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListAccessControlRules, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/services/%s/rules", params.ServiceUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListAccessControlRules, err)
	}

	var asResponse ListAccessControlRulesResponse
	resp, err := e.Exec(req, &asResponse)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListAccessControlRules, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListAccessControlRules, e.Error(resp))
	}
	return &asResponse, nil
}
