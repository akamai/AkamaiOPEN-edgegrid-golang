package appsec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// The ApiHostnameCoverageMatchTargets interface supports retrieving the API and website
	// match targets that protect a hostname.
	ApiHostnameCoverageMatchTargets interface {
		// GetApiHostnameCoverageMatchTargets lists the API and website match targets that protect a hostname.
		//
		// See: https://techdocs.akamai.com/application-security/reference/get-coverage-match-targets
		GetApiHostnameCoverageMatchTargets(ctx context.Context, params GetApiHostnameCoverageMatchTargetsRequest) (*GetApiHostnameCoverageMatchTargetsResponse, error)
	}

	// GetApiHostnameCoverageMatchTargetsRequest is used to retrieve the API and website match targets that protect a hostname.
	GetApiHostnameCoverageMatchTargetsRequest struct {
		ConfigID int64  `json:"-"`
		Version  int64  `json:"-"`
		Hostname string `json:"-"`
	}

	// GetApiHostnameCoverageMatchTargetsResponse is returned from a call to GetApiHostnameCoverageMatchTargets.
	GetApiHostnameCoverageMatchTargetsResponse struct {
		MatchTargets HostnameCoverageMatchTargets `json:"matchTargets"`
	}

	// HostnameCoverageMatchTargets contains website and API match targets for a hostname.
	HostnameCoverageMatchTargets struct {
		WebsiteTargets []HostnameCoverageWebsiteTarget `json:"websiteTargets"`
		APITargets     []interface{}                   `json:"apiTargets"`
	}

	// HostnameCoverageWebsiteTarget describes a website match target in hostname coverage.
	HostnameCoverageWebsiteTarget struct {
		Type                         string                                                `json:"type"`
		BypassNetworkLists           *HostnameCoverageMatchTargetBypassNetworkLists        `json:"bypassNetworkLists,omitempty"`
		ConfigID                     int64                                                 `json:"configId"`
		ConfigVersion                int64                                                 `json:"configVersion"`
		DefaultFile                  string                                                `json:"defaultFile"`
		EffectiveSecurityControls    *HostnameCoverageMatchTargetEffectiveSecurityControls `json:"effectiveSecurityControls,omitempty"`
		FilePaths                    []string                                              `json:"filePaths"`
		Hostnames                    []string                                              `json:"hostnames"`
		IsNegativeFileExtensionMatch bool                                                  `json:"isNegativeFileExtensionMatch"`
		IsNegativePathMatch          bool                                                  `json:"isNegativePathMatch"`
		SecurityPolicy               HostnameCoverageMatchTargetSecurityPolicy             `json:"securityPolicy"`
		Sequence                     int                                                   `json:"sequence"`
		TargetID                     int                                                   `json:"targetId"`
	}

	// HostnameCoverageMatchTargetSecurityPolicy describes the security policy associated with a target.
	HostnameCoverageMatchTargetSecurityPolicy struct {
		PolicyID string `json:"policyId"`
	}

	// HostnameCoverageMatchTargetBypassNetworkListsItem describes a single network list item in bypass network lists.
	HostnameCoverageMatchTargetBypassNetworkListsItem struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	// HostnameCoverageMatchTargetBypassNetworkLists describes a network list included in the list of bypass network lists.
	HostnameCoverageMatchTargetBypassNetworkLists []HostnameCoverageMatchTargetBypassNetworkListsItem

	// HostnameCoverageMatchTargetEffectiveSecurityControls describes the effective security controls for a website target.
	HostnameCoverageMatchTargetEffectiveSecurityControls struct {
		ApplyAccountProtectionControls bool `json:"applyAccountProtectionControls"`
		ApplyApplicationLayerControls  bool `json:"applyApplicationLayerControls"`
		ApplyBotmanControls            bool `json:"applyBotmanControls"`
		ApplyNetworkLayerControls      bool `json:"applyNetworkLayerControls"`
		ApplyRateControls              bool `json:"applyRateControls"`
		ApplyReputationControls        bool `json:"applyReputationControls"`
		ApplySlowPostControls          bool `json:"applySlowPostControls"`
	}
)

// Validate validates a GetApiHostnameCoverageMatchTargetsRequest.
func (v GetApiHostnameCoverageMatchTargetsRequest) Validate() error {
	return validation.Errors{
		"ConfigID": validation.Validate(v.ConfigID, validation.Required),
		"Version":  validation.Validate(v.Version, validation.Required),
	}.Filter()
}

func (p *appsec) GetApiHostnameCoverageMatchTargets(ctx context.Context, params GetApiHostnameCoverageMatchTargetsRequest) (*GetApiHostnameCoverageMatchTargetsResponse, error) {
	logger := p.Log(ctx)
	logger.Debug("GetApiHostnameCoverageMatchTargets")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewGet(ctx, "/appsec/v1/configs/%d/versions/%d/hostname-coverage/match-targets", params.ConfigID, params.Version).
		AddQueryParam("hostname", params.Hostname).
		Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create GetApiHostnameCoverageMatchTargets request: %w", err)
	}

	var result GetApiHostnameCoverageMatchTargetsResponse
	resp, err := p.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("get API hostname coverage match targets request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, p.Error(resp)
	}

	return &result, nil
}
