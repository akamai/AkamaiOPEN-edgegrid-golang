package cloudaccess

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v14/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v14/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v14/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// GetAccessKeyVersionAssociationsRequest holds parameters for GetAccessKeyVersionAssociations.
	GetAccessKeyVersionAssociationsRequest struct {
		AccessKeyUID int64
		Version      int64
	}

	// GetAccessKeyVersionAssociationsResponse contains usage associations for a specific access key version.
	GetAccessKeyVersionAssociationsResponse struct {
		AccessKeyUID int64               `json:"accessKeyUid"`
		Version      int64               `json:"version"`
		Associations []UsageAssociations `json:"associations"`
	}

	// UsageAssociations contains Property Manager and Delivery Manager usage details.
	UsageAssociations struct {
		Properties   []AssociatedProperty    `json:"properties"`
		Environments []AssociatedEnvironment `json:"environments"`
	}

	// AssociatedProperty contains property usage details.
	AssociatedProperty struct {
		PropertyID        string `json:"propertyId"`
		PropertyName      string `json:"propertyName"`
		StagingVersion    *int64 `json:"stagingVersion"`
		ProductionVersion *int64 `json:"productionVersion"`
	}

	// AssociatedEnvironment contains Delivery Manager environment usage details.
	AssociatedEnvironment struct {
		WorkspaceName          string `json:"workspaceName"`
		WorkspaceDisplayName   string `json:"workspaceDisplayName"`
		EnvironmentName        string `json:"environmentName"`
		EnvironmentDisplayName string `json:"environmentDisplayName"`
		StagingVersion         *int64 `json:"stagingVersion"`
		ProductionVersion      *int64 `json:"productionVersion"`
	}
)

// Validate validates GetAccessKeyVersionAssociationsRequest.
func (r GetAccessKeyVersionAssociationsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AccessKeyUID": validation.Validate(r.AccessKeyUID, validation.Required),
		"Version":      validation.Validate(r.Version, validation.Required),
	})
}

var (
	_ validation.Validatable = GetAccessKeyVersionAssociationsRequest{}
)

var (
	// ErrGetAccessKeyVersionAssociations is returned when GetAccessKeyVersionAssociations fails.
	ErrGetAccessKeyVersionAssociations = errors.New("get access key version associations")
)

func (c *cloudaccess) GetAccessKeyVersionAssociations(ctx context.Context, params GetAccessKeyVersionAssociationsRequest) (*GetAccessKeyVersionAssociationsResponse, error) {
	logger := c.Log(ctx)
	logger.Debug("GetAccessKeyVersionAssociations")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetAccessKeyVersionAssociations, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/cam/v1/access-keys/%d/versions/%d/associations", params.AccessKeyUID, params.Version).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetAccessKeyVersionAssociations, err)
	}

	var result GetAccessKeyVersionAssociationsResponse
	resp, err := c.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetAccessKeyVersionAssociations, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetAccessKeyVersionAssociations, c.Error(resp))
	}

	return &result, nil
}
