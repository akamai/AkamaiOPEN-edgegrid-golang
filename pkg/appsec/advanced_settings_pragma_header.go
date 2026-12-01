package appsec

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// The AdvancedSettingsPragma interface supports retrieving or modifying the pragma header
	// excluded conditions for a configuration or policy.
	AdvancedSettingsPragma interface {
		// GetAdvancedSettingsPragma returns the Pragma header's excluded conditions.
		//
		// See:https://techdocs.akamai.com/application-security/reference/get-policies-pragma-header
		GetAdvancedSettingsPragma(ctx context.Context, params GetAdvancedSettingsPragmaRequest) (*GetAdvancedSettingsPragmaResponse, error)

		// UpdateAdvancedSettingsPragma updates the pragma header excluded conditions.
		//
		// See: https://techdocs.akamai.com/application-security/reference/put-policies-pragma-header
		UpdateAdvancedSettingsPragma(ctx context.Context, params UpdateAdvancedSettingsPragmaRequest) (*UpdateAdvancedSettingsPragmaResponse, error)
	}

	// GetAdvancedSettingsPragmaRequest is used to retrieve the pragma settings for a security policy.
	GetAdvancedSettingsPragmaRequest struct {
		ConfigID int64  `json:"-"`
		Version  int64  `json:"-"`
		PolicyID string `json:"-"`
		Group    string `json:"group"`
	}

	// GetAdvancedSettingsPragmaResponse is returned from a call to GetAdvancedSettingsPragma.
	GetAdvancedSettingsPragmaResponse struct {
		Action            string             `json:"action,omitempty"`
		ConditionOperator string             `json:"conditionOperator,omitempty"`
		ExcludeCondition  []ExcludeCondition `json:"excludeCondition,omitempty"`
	}

	// ExcludeCondition describes the pragma header's excluded conditions.
	ExcludeCondition struct {
		Type          string   `json:"type"`
		PositiveMatch bool     `json:"positiveMatch"`
		Header        string   `json:"header"`
		Value         []string `json:"value"`
		Name          string   `json:"name"`
		ValueCase     bool     `json:"valueCase"`
		ValueWildcard bool     `json:"valueWildcard"`
		UseHeaders    bool     `json:"useHeaders"`
	}

	// UpdateAdvancedSettingsPragmaRequest is used to modify the pragma settings for a security policy.
	UpdateAdvancedSettingsPragmaRequest struct {
		ConfigID       int64           `json:"-"`
		Version        int64           `json:"-"`
		PolicyID       string          `json:"-"`
		JsonPayloadRaw json.RawMessage `json:"-"`
	}

	// UpdateAdvancedSettingsPragmaResponse is returned from a call to UpdateAdvancedSettingsPragma.
	UpdateAdvancedSettingsPragmaResponse struct {
		Action            string             `json:"action"`
		ConditionOperator string             `json:"conditionOperator"`
		ExcludeCondition  []ExcludeCondition `json:"excludeCondition"`
	}
)

// Validate validates a GetAdvancedSettingsPragmaRequest.
func (v GetAdvancedSettingsPragmaRequest) Validate() error {
	return validation.Errors{
		"ConfigID": validation.Validate(v.ConfigID, validation.Required),
		"Version":  validation.Validate(v.Version, validation.Required),
	}.Filter()
}

// Validate validates an UpdateAdvancedSettingsPragmaRequest.
func (v UpdateAdvancedSettingsPragmaRequest) Validate() error {
	return validation.Errors{
		"ConfigID": validation.Validate(v.ConfigID, validation.Required),
		"Version":  validation.Validate(v.Version, validation.Required),
	}.Filter()
}

func (p *appsec) GetAdvancedSettingsPragma(ctx context.Context, params GetAdvancedSettingsPragmaRequest) (*GetAdvancedSettingsPragmaResponse, error) {
	logger := p.Log(ctx)
	logger.Debug("GetAdvancedSettingsPragma")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	path, pathArgs := getPragmaHeaderURI(params.ConfigID, params.Version, params.PolicyID)

	req, err := request.NewGet(ctx, path, pathArgs...).
		AddHeader("Content-Type", "application/json").
		Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create GetAdvancedSettingsPragma request: %w", err)
	}

	var result GetAdvancedSettingsPragmaResponse
	resp, err := p.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("get advanced settings pragma request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, p.Error(resp)
	}

	return &result, nil
}

func (p *appsec) UpdateAdvancedSettingsPragma(ctx context.Context, params UpdateAdvancedSettingsPragmaRequest) (*UpdateAdvancedSettingsPragmaResponse, error) {
	logger := p.Log(ctx)
	logger.Debug("UpdateAdvancedSettingsPragma")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	path, pathArgs := getPragmaHeaderURI(params.ConfigID, params.Version, params.PolicyID)

	req, err := request.NewPut(ctx, path, pathArgs...).
		WithBody(params.JsonPayloadRaw).
		Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create UpdateAdvancedSettingsPragma request: %w", err)
	}

	var result UpdateAdvancedSettingsPragmaResponse
	resp, err := p.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("update advanced settings pragma request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, p.Error(resp)
	}

	return &result, nil
}

func getPragmaHeaderURI(configID, configVersion int64, policyID string) (string, []any) {
	if policyID != "" {
		return "/appsec/v1/configs/%d/versions/%d/security-policies/%s/advanced-settings/pragma-header", []any{configID, configVersion, policyID}
	}
	return "/appsec/v1/configs/%d/versions/%d/advanced-settings/pragma-header", []any{configID, configVersion}
}
