package appsec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

type (
	// The ContractsGroups interface supports listing the contracts and groups for the current
	// account. Each object contains the contract, groups associated with the contract, and whether
	// Kona Site Defender or Web Application Protector is the product for that contract.
	ContractsGroups interface {
		// GetContractsGroups lists the contracts and groups for your account.
		//
		// See: https://techdocs.akamai.com/application-security/reference/get-contracts-groups
		GetContractsGroups(ctx context.Context, params GetContractsGroupsRequest) (*GetContractsGroupsResponse, error)
	}

	// GetContractsGroupsRequest is used to retrieve the list of contracts and groups for your account.
	GetContractsGroupsRequest struct {
		ConfigID   int64  `json:"-"`
		Version    int64  `json:"-"`
		PolicyID   string `json:"-"`
		ContractID string `json:"-"`
		GroupID    int    `json:"-"`
	}

	// GetContractsGroupsResponse is returned from a call to GetContractsGroups.
	GetContractsGroupsResponse struct {
		ContractGroups []ContractGroup `json:"contract_groups"`
	}

	// ContractGroup represents an individual contract and group item.
	ContractGroup struct {
		ContractID  string `json:"contractId"`
		DisplayName string `json:"displayName"`
		GroupID     int    `json:"groupId"`
	}
)

func (p *appsec) GetContractsGroups(ctx context.Context, params GetContractsGroupsRequest) (*GetContractsGroupsResponse, error) {
	logger := p.Log(ctx)
	logger.Debug("GetContractsGroups")

	req, err := request.NewGet(ctx, "/appsec/v1/contracts-groups").Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create GetContractsGroups request: %w", err)
	}

	var result GetContractsGroupsResponse
	resp, err := p.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("get contracts groups request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, p.Error(resp)
	}

	if params.GroupID != 0 {
		var filteredResult GetContractsGroupsResponse
		for _, val := range result.ContractGroups {
			if val.ContractID == params.ContractID && val.GroupID == params.GroupID {
				filteredResult.ContractGroups = append(filteredResult.ContractGroups, val)
			}
		}
		return &filteredResult, nil
	}

	return &result, nil
}
