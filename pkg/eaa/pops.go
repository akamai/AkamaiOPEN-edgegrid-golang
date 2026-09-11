package eaa

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// PopResourceURI represents resource URI information for a POP.
	PopResourceURI struct {

		// Href is the hyperlink reference for this POP resource.
		Href string `json:"href"`

		// LogicalPops is the URI path for associated logical POPs.
		LogicalPops *string `json:"logicalpops"`
	}

	// Pop represents a point of presence.
	Pop struct {

		// CreatedAt is the timestamp when the POP was created.
		CreatedAt time.Time `json:"created_at"`

		// Description is a human-readable description of the POP.
		Description *string `json:"description"`

		// Facility is the physical facility or data center location.
		Facility string `json:"facility"`

		// ModifiedAt is the timestamp when the POP was last modified.
		ModifiedAt time.Time `json:"modified_at"`

		// Name is the display name of the POP.
		Name string `json:"name"`

		// PopCategory is the list of categories this POP belongs to.
		PopCategory []string `json:"pop_category"`

		// PopType is the type of the point of presence.
		PopType string `json:"pop_type"`

		// Region is the geographic region of the POP.
		Region string `json:"region"`

		// RelatedFailoverPop is the UUID of the related failover POP.
		RelatedFailoverPop string `json:"related_failover_pop"`

		// RelatedFailoverName is the display name of the related failover POP.
		RelatedFailoverName string `json:"related_failover_pop_name"`

		// ResourceURI contains URI references to related POP resources.
		ResourceURI PopResourceURI `json:"resource_uri"`

		// Settings is a map of additional POP configuration settings.
		Settings map[string]any `json:"settings"`

		// UUIDURL is the UUID URL identifier of the POP.
		UUIDURL string `json:"uuid_url"`
	}

	// ListPopsRequest contains request parameters for ListPops.
	ListPopsRequest struct {

		// Shared returns tenant's private POPs plus POPs from the tenant's logical POP domain selections.
		Shared string

		// Partner returns partner-visible POPs (partner's private + all global shared).
		Partner string

		// GlobalShared returns all globally shared POPs (pop_type="shared").
		GlobalShared string

		// Q is a free-text filter on POP name or region (case-insensitive contains). Only works when GlobalShared is set.
		Q string

		// Localization filters by localization. Known values: "DF" (Default), "CN" (China).
		Localization string

		// Expand includes nested logical_pops data in each POP response.
		Expand string

		// Limit is the maximum number of POPs to return.
		Limit int64

		// Offset is the pagination offset.
		Offset int64
	}

	// ListPopsResponse represents the API response for POPs.
	ListPopsResponse struct {

		// Meta contains pagination metadata for the response.
		Meta PaginationMeta `json:"meta"`

		// Pops is the list of points of presence returned.
		Pops []Pop `json:"objects"`
	}
)

// Validate validates ListPopsRequest.
func (r ListPopsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Shared":       validation.Validate(r.Shared, validation.In("", "true")),
		"Partner":      validation.Validate(r.Partner, validation.In("", "true")),
		"GlobalShared": validation.Validate(r.GlobalShared, validation.In("", "true")),
		"Localization": validation.Validate(r.Localization, validation.In("", "DF", "CN")),
		"Expand":       validation.Validate(r.Expand, validation.In("", "true")),
		"Limit":        validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":       validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// ListPops retrieves a list of points of presence (POPs).
func (e *eaa) ListPops(ctx context.Context, params ListPopsRequest) (*ListPopsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListPops")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetPops, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/pops").
		AddQueryParamIf("shared", params.Shared, params.Shared != "").
		AddQueryParamIf("partner", params.Partner, params.Partner != "").
		AddQueryParamIf("global_shared", params.GlobalShared, params.GlobalShared != "").
		AddQueryParamIf("q", params.Q, params.Q != "").
		AddQueryParamIf("localization", params.Localization, params.Localization != "").
		AddQueryParamIf("expand", params.Expand, params.Expand != "").
		AddQueryParamFunc("limit", func() string { return strconv.FormatInt(params.Limit, 10) }, params.Limit > 0).
		AddQueryParamFunc("offset", func() string { return strconv.FormatInt(params.Offset, 10) }, params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetPops, err)
	}

	var result ListPopsResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetPops, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetPops, e.Error(resp))
	}

	return &result, nil
}
