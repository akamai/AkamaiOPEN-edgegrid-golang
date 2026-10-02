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
	// GroupData represents group information.
	GroupData struct {

		// Name is the group name.
		Name string `json:"name"`

		// UUIDURL is the group UUID URL.
		UUIDURL string `json:"uuid_url"`
	}

	// DirectoryData represents directory information.
	DirectoryData struct {

		// Name is the directory name.
		Name string `json:"name"`

		// UUID is the directory UUID identifier.
		UUID string `json:"uuid_url"`

		// Groups is the list of groups in this directory.
		Groups []GroupData `json:"groups"`
	}

	// IDPData represents identity provider data.
	IDPData struct {

		// Name is the identity provider name.
		Name string `json:"name"`

		// UUIDURL is the identity provider UUID URL.
		UUIDURL string `json:"uuid_url"`

		// DirectoryUUIDs are the UUID URLs of the directories attached to this IDP.
		DirectoryUUIDs []string `json:"directory_list"`
	}

	// PaginationMeta represents pagination metadata from the API.
	PaginationMeta struct {

		// Limit is the maximum number of items per page.
		Limit int64 `json:"limit"`

		// Next is the URL for the next page of results.
		Next *string `json:"next"`

		// Offset is the current offset in the result set.
		Offset int64 `json:"offset"`

		// Previous is the URL for the previous page of results.
		Previous *string `json:"previous"`

		// TotalCount is the total number of items available.
		TotalCount int64 `json:"total_count"`
	}

	// ListIDPsRequest contains request parameters for ListIDPs.
	ListIDPsRequest struct {
		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the maximum number of identity providers to return.
		Limit int64

		// Offset is the pagination offset.
		Offset int64
	}

	// ListIDPDirectoriesRequest contains request parameters for ListIDPDirectories.
	ListIDPDirectoriesRequest struct {
		// IDPUUID is the UUID of the identity provider.
		IDPUUID string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the maximum number of directories to return.
		Limit int64

		// Offset is the pagination offset.
		Offset int64
	}

	// ListIDPsResponse contains the response from ListIDPs.
	ListIDPsResponse struct {

		// Meta contains pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// IDPs is the list of identity providers.
		IDPs []IDPData `json:"objects"`
	}

	// ListIDPDirectoriesResponse contains the response from ListIDPDirectories.
	ListIDPDirectoriesResponse struct {

		// Meta contains pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Directories is the list of directories.
		Directories []DirectoryData `json:"objects"`
	}
)

// Validate validates ListIDPsRequest.
func (r ListIDPsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Limit":  validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset": validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates ListIDPDirectoriesRequest.
func (r ListIDPDirectoriesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"IDPUUID": validation.Validate(r.IDPUUID, validation.Required),
		"Limit":   validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":  validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// ListIDPs retrieves a single page of identity providers.
func (e *eaa) ListIDPs(ctx context.Context, params ListIDPsRequest) (*ListIDPsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListIDPs")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListIDPs, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/idp").
		AddQueryParam("expand", "true").
		AddQueryParam("limit", strconv.FormatInt(params.Limit, 10)).
		AddQueryParam("offset", strconv.FormatInt(params.Offset, 10)).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListIDPs, err)
	}

	var response ListIDPsResponse
	resp, err := e.Exec(req, &response)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListIDPs, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListIDPs, e.Error(resp))
	}

	return &response, nil
}

// ListIDPDirectories retrieves a single page of directories for a specific IDP.
func (e *eaa) ListIDPDirectories(ctx context.Context, params ListIDPDirectoriesRequest) (*ListIDPDirectoriesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListIDPDirectories", "IDPUUID", params.IDPUUID)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListIDPDirectories, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/idp/%s/directories", params.IDPUUID).
		AddQueryParam("expand", "true").
		AddQueryParam("limit", strconv.FormatInt(params.Limit, 10)).
		AddQueryParam("offset", strconv.FormatInt(params.Offset, 10)).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListIDPDirectories, err)
	}

	var response ListIDPDirectoriesResponse
	resp, err := e.Exec(req, &response)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListIDPDirectories, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListIDPDirectories, e.Error(resp))
	}

	return &response, nil
}
