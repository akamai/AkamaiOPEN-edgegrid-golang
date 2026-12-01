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
	// AppAgent represents an agent entry in an application agent response.
	AppAgent struct {

		// Name of the Application Agent.
		Name string `json:"name"`

		// UUID URL of the Application Agent.
		UUIDURL string `json:"uuid_url"`
	}

	// AppAgentResourceURI represents resource URI information for an application agent entry.
	AppAgentResourceURI struct {

		// Href of the Application Agent.
		Href string `json:"href"`
	}

	// AppAgentObject represents a single object in an application agent response.
	AppAgentObject struct {

		// Agent is the agent associated with this application agent entry.
		Agent AppAgent `json:"agent"`

		// ResourceURI of the Agent.
		ResourceURI AppAgentResourceURI `json:"resource_uri"`
	}

	// ListAppAgentsResponse represents the API response for retrieving agents assigned to an application.
	ListAppAgentsResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Agents is the list of agent objects.
		Agents []AppAgentObject `json:"objects"`
	}

	// AgentUUIDURL represents an agent UUID URL used in API request bodies.
	AgentUUIDURL struct {
		// UUIDURL is the UUID URL of the agent.
		UUIDURL string `json:"uuid_url"`
	}

	// AssignAgentsBody is the request body for AssignAgents.
	AssignAgentsBody struct {
		// Agents is the list of agent UUID URLs to assign.
		Agents []AgentUUIDURL `json:"agents"`
	}

	// AssignAgentsRequest contains request parameters for AssignAgents.
	AssignAgentsRequest struct {
		// AppUUIDURL is the UUID URL of the application.
		AppUUIDURL string

		// Body is the request body.
		Body AssignAgentsBody

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// ListAppAgentsRequest contains request parameters for ListAppAgents.
	ListAppAgentsRequest struct {
		// AppUUIDURL is the UUID URL of the application.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the optional maximum number of agents to return. Omitted when 0 (API default page size).
		Limit int64

		// Offset is the optional pagination offset. Omitted when 0.
		Offset int64
	}

	// UnAssignAgentsRequest contains request parameters for UnAssignAgents.
	UnAssignAgentsRequest struct {
		// AppUUIDURL is the UUID URL of the application.
		AppUUIDURL string

		// Body is the request body.
		Body UnAssignAgentsBody

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// UnAssignAgentsBody is the request body for UnAssignAgents.
	UnAssignAgentsBody struct {
		// Agents is the list of agent UUID URLs to unassign.
		Agents []string `json:"agents"`
	}

	// AssignAgentsResponse is the response type for AssignAgents.
	AssignAgentsResponse []AppAgentObject
)

// Validate validates AssignAgentsRequest.
func (r AssignAgentsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL":  validation.Validate(r.AppUUIDURL, validation.Required),
		"Body.Agents": validation.Validate(r.Body.Agents, validation.Required, validation.Length(1, 0)),
	})
}

// Validate validates ListAppAgentsRequest.
func (r ListAppAgentsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
		"Limit":      validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":     validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates UnAssignAgentsRequest.
func (r UnAssignAgentsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL":  validation.Validate(r.AppUUIDURL, validation.Required),
		"Body.Agents": validation.Validate(r.Body.Agents, validation.Required, validation.Length(1, 0)),
	})
}

// ListAppAgents retrieves agents assigned to an application.
func (e *eaa) ListAppAgents(ctx context.Context, params ListAppAgentsRequest) (*ListAppAgentsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAppAgents")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListAppAgents, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s/agents", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListAppAgents, err)
	}

	var result ListAppAgentsResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListAppAgents, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListAppAgents, e.Error(resp))
	}

	return &result, nil
}

// AssignAgents assigns agents to an application.
func (e *eaa) AssignAgents(ctx context.Context, params AssignAgentsRequest) (AssignAgentsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("AssignAgents")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrAssignAgents, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps/%s/agents", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrAssignAgents, err)
	}

	var assignAgentResp AssignAgentsResponse
	resp, err := e.Exec(req, &assignAgentResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrAssignAgents, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("%w: %w", ErrAssignAgents, e.Error(resp))
	}
	return assignAgentResp, nil
}

// UnAssignAgents unassigns agents from an application.
func (e *eaa) UnAssignAgents(ctx context.Context, params UnAssignAgentsRequest) error {
	logger := e.Log(ctx)
	logger.Debug("UnAssignAgents")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrUnAssignAgents, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/apps/%s/agents", params.AppUUIDURL).
		AddQueryParam("method", "delete").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrUnAssignAgents, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrUnAssignAgents, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrUnAssignAgents, e.Error(resp))
	}
	return nil
}
