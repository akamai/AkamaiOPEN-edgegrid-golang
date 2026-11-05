package edgeworkers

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
	// ListEnvironmentsRequest contains parameters used to list environments for an EdgeWorker.
	ListEnvironmentsRequest struct {
		// EdgeWorkerID is the identifier of the EdgeWorker.
		EdgeWorkerID int64

		// ActiveOnly when set to true, filters results to include only environments
		// where any version is currently active on Production, Staging, or Dev-Test.
		ActiveOnly bool
	}

	// ListEnvironmentsResponse represents a response object returned by ListEnvironments.
	ListEnvironmentsResponse struct {
		// LimitedAccessToEnvironments indicates whether the results are limited due to access restrictions.
		LimitedAccessToEnvironments bool `json:"limitedAccessToEnvironments"`

		// Environments is the list of environments where the EdgeWorker is attached.
		Environments []Environment `json:"environments"`
	}

	// Environment represents a single environment where an EdgeWorker is attached.
	Environment struct {
		// EnvironmentName is the unique internal name of the environment.
		EnvironmentName string `json:"environmentName"`

		// EnvironmentDisplayName is the human-readable display name of the environment.
		EnvironmentDisplayName string `json:"environmentDisplayName"`

		// ProfileType is the type of the environment profile (e.g. "Production", "Dev-test", "Load-test").
		ProfileType string `json:"profileType"`

		// WorkspaceName is the unique internal name of the workspace in Edge Studio.
		WorkspaceName string `json:"workspaceName"`

		// WorkspaceDisplayName is the human-readable display name of the workspace.
		WorkspaceDisplayName string `json:"workspaceDisplayName"`

		// LatestVersion is the most recently created version of the environment.
		LatestVersion int64 `json:"latestVersion"`

		// StagingVersion is the version currently active on the staging network.
		// It is nil when no version is active on staging.
		StagingVersion *int64 `json:"stagingVersion"`

		// StagingVersionLink is the link to the generated rule tree for the staging version.
		// It is nil when no version is active on staging.
		StagingVersionLink *string `json:"stagingVersionLink"`

		// ProductionVersion is the version currently active on the production network.
		// It is nil when no version is active on production.
		ProductionVersion *int64 `json:"productionVersion"`

		// ProductionVersionLink is the link to the generated rule tree for the production version.
		// It is nil when no version is active on production.
		ProductionVersionLink *string `json:"productionVersionLink"`

		// DevTestVersion is the version currently active on the dev-test network.
		// It is nil when no version is active on dev-test.
		DevTestVersion *int64 `json:"devTestVersion"`

		// DevTestVersionLink is the link to the generated rule tree for the dev-test version.
		// It is nil when no version is active on dev-test.
		DevTestVersionLink *string `json:"devTestVersionLink"`
	}

	// ListEdgeWorkerLocationsForEnvironmentRequest contains parameters used to get EdgeWorker behavior locations
	// within a specific environment version.
	ListEdgeWorkerLocationsForEnvironmentRequest struct {
		// EdgeWorkerID is the identifier of the EdgeWorker.
		EdgeWorkerID int64

		// WorkspaceName is the name of the workspace in Edge Studio.
		WorkspaceName string

		// EnvironmentName is the name of the environment within the workspace.
		EnvironmentName string

		// EnvironmentVersion is the version number of the environment.
		EnvironmentVersion int64
	}

	// ListEdgeWorkerLocationsForEnvironmentResponse represents a response object returned by ListEdgeWorkerLocationsForEnvironment.
	ListEdgeWorkerLocationsForEnvironmentResponse struct {
		// Locations is the list of ruleset locations where the EdgeWorker is referenced.
		Locations []EdgeWorkerLocation `json:"locations"`
	}

	// EdgeWorkerLocation represents a single ruleset location where an EdgeWorker is referenced.
	EdgeWorkerLocation struct {
		// Location is the JSON pointer path within the ruleset where the EdgeWorker behavior appears.
		Location string `json:"location"`

		// ContinueOnError indicates whether the EdgeWorker behavior has "continue on error" enabled.
		ContinueOnError bool `json:"continueOnError"`
	}
)

// Validate validates ListEnvironmentsRequest.
func (r ListEnvironmentsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"EdgeWorkerID": validation.Validate(r.EdgeWorkerID, validation.Required),
	})
}

// Validate validates ListEdgeWorkerLocationsForEnvironmentRequest.
func (r ListEdgeWorkerLocationsForEnvironmentRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"EdgeWorkerID":       validation.Validate(r.EdgeWorkerID, validation.Required),
		"WorkspaceName":      validation.Validate(r.WorkspaceName, validation.Required),
		"EnvironmentName":    validation.Validate(r.EnvironmentName, validation.Required),
		"EnvironmentVersion": validation.Validate(r.EnvironmentVersion, validation.Required, validation.Min(0)),
	})
}

func (e *edgeworkers) ListEnvironments(ctx context.Context, params ListEnvironmentsRequest) (*ListEnvironmentsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListEnvironments")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListEnvironments, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/edgeworkers/v1/ids/%d/environments", params.EdgeWorkerID).
		AddQueryParam("activeOnly", strconv.FormatBool(params.ActiveOnly)).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListEnvironments, err)
	}

	var result ListEnvironmentsResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListEnvironments, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListEnvironments, e.Error(resp))
	}

	return &result, nil
}

func (e *edgeworkers) ListEdgeWorkerLocationsForEnvironment(ctx context.Context, params ListEdgeWorkerLocationsForEnvironmentRequest) (*ListEdgeWorkerLocationsForEnvironmentResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListEdgeWorkerLocationsForEnvironment")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListEdgeWorkerLocationsForEnvironment, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/edgeworkers/v1/ids/%d/environments/edgeworker-locations", params.EdgeWorkerID).
		AddQueryParam("workspaceName", params.WorkspaceName).
		AddQueryParam("environmentName", params.EnvironmentName).
		AddQueryParam("environmentVersion", fmt.Sprintf("%d", params.EnvironmentVersion)).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListEdgeWorkerLocationsForEnvironment, err)
	}

	var result ListEdgeWorkerLocationsForEnvironmentResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListEdgeWorkerLocationsForEnvironment, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListEdgeWorkerLocationsForEnvironment, e.Error(resp))
	}

	return &result, nil
}
