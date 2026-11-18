package appsec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

type (
	// The SelectableHostnames interface supports retrieving the hostnames that a given configuration version
	// has the ability to protect. Hostnames may show as error hosts when they aren’t currently available. for
	// example, when a contract expires.
	SelectableHostnames interface {
		// GetSelectableHostnames lists the hostnames that a given configuration version has the ability to protect.
		//
		// See: https://techdocs.akamai.com/application-security/reference/get-selectable-hostnames
		GetSelectableHostnames(ctx context.Context, params GetSelectableHostnamesRequest) (*GetSelectableHostnamesResponse, error)
	}

	// GetSelectableHostnamesRequest is used to retrieve the selectable hostnames for a configuration.
	GetSelectableHostnamesRequest struct {
		ConfigID   int64  `json:"configId"`
		Version    int64  `json:"version"`
		ContractID string `json:"-"`
		GroupID    int    `json:"-"`
	}

	// GetSelectableHostnamesResponse is returned from a call to GetSelectableHostnames.
	GetSelectableHostnamesResponse struct {
		ConfigID                int64 `json:"configId,omitempty"`
		ConfigVersion           int64 `json:"configVersion,omitempty"`
		ProtectARLInclusionHost bool  `json:"protectARLInclusionHost,omitempty"`

		AvailableSet []GetSelectableHostnamesResponseAvailableSetItem `json:"availableSet,omitempty"`
	}

	// GetSelectableHostnamesResponseAvailableSetItem describes an available hostname item.
	GetSelectableHostnamesResponseAvailableSetItem struct {
		ActiveInProduction     bool   `json:"activeInProduction,omitempty"`
		ActiveInStaging        bool   `json:"activeInStaging,omitempty"`
		ArlInclusion           bool   `json:"arlInclusion,omitempty"`
		Hostname               string `json:"hostname,omitempty"`
		ConfigIDInProduction   int    `json:"configIdInProduction,omitempty"`
		ConfigNameInProduction string `json:"configNameInProduction,omitempty"`
	}
)

func (p *appsec) GetSelectableHostnames(ctx context.Context, params GetSelectableHostnamesRequest) (*GetSelectableHostnamesResponse, error) {
	logger := p.Log(ctx)
	logger.Debug("GetSelectableHostnamess")

	path := "/appsec/v1/contracts/%s/groups/%d/selectable-hostnames"
	pathArgs := []any{params.ContractID, params.GroupID}

	if params.ConfigID != 0 {
		path = "/appsec/v1/configs/%d/versions/%d/selectable-hostnames"
		pathArgs = []any{params.ConfigID, params.Version}
	}

	req, err := request.NewGet(ctx, path, pathArgs...).Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create GetSelectableHostnames request: %w", err)
	}

	var result GetSelectableHostnamesResponse
	resp, err := p.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("get selectable hostnames request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, p.Error(resp)
	}

	return &result, nil
}
