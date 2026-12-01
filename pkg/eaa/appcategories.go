package eaa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

type (
	// AppCategory represents an application category.
	AppCategory struct {

		// Name is the category name.
		Name string `json:"name"`

		// UUIDURL is the uuid URL.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAppCategoriesRequest contains request parameters for ListAppCategories.
	ListAppCategoriesRequest struct {
		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// ListAppCategoriesResponse represents the API response for listing app categories.
	ListAppCategoriesResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Categories is the list of application categories.
		Categories []AppCategory `json:"objects"`
	}
)

// Validate validates ListAppCategoriesRequest.
func (r ListAppCategoriesRequest) Validate() error {
	return nil
}

// ListAppCategories retrieves a list of application categories.
func (e *eaa) ListAppCategories(ctx context.Context, params ListAppCategoriesRequest) (*ListAppCategoriesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAppCategories")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListAppCategories, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/appcategories").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParam("expand", "true").
		AddQueryParam("limit", "0").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListAppCategories, err)
	}

	var result ListAppCategoriesResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListAppCategories, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListAppCategories, e.Error(resp))
	}

	return &result, nil
}
