package appsec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

type (
	// The FailoverHostnames interface supports retrieving the failover hostnames in a configuration.
	FailoverHostnames interface {
		// GetFailoverHostnames returns a list of the failover hostnames in a configuration.
		//
		// See: https://techdocs.akamai.com/application-security/reference/get-failover-hostnames
		GetFailoverHostnames(ctx context.Context, params GetFailoverHostnamesRequest) (*GetFailoverHostnamesResponse, error)
	}

	// GetFailoverHostnamesRequest is used to retrieve the failover hostnames for a configuration.
	GetFailoverHostnamesRequest struct {
		ConfigID int64 `json:"-"`
	}

	// GetFailoverHostnamesResponse is returned from a call to GetFailoverHostnames.
	GetFailoverHostnamesResponse struct {
		ConfigID      int64              `json:"-"`
		ConfigVersion int64              `json:"-"`
		HostnameList  []HostnameListItem `json:"hostnameList"`
	}

	// HostnameListItem represents an individual hostname item.
	HostnameListItem struct {
		Hostname string `json:"hostname"`
	}
)

func (p *appsec) GetFailoverHostnames(ctx context.Context, params GetFailoverHostnamesRequest) (*GetFailoverHostnamesResponse, error) {
	logger := p.Log(ctx)
	logger.Debug("GetFailoverHostnames")

	req, err := request.NewGet(ctx, "/appsec/v1/configs/%d/failover-hostnames", params.ConfigID).Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create GetFailoverHostnames request: %w", err)
	}

	var result GetFailoverHostnamesResponse
	resp, err := p.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("get failover hostnames request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, p.Error(resp)
	}

	return &result, nil
}
