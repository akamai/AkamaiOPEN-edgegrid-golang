package cps

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// GetDeploymentScheduleRequest contains parameters for GetDeploymentSchedule
	GetDeploymentScheduleRequest struct {
		ChangeID     int
		EnrollmentID int
	}

	// UpdateDeploymentScheduleRequest contains parameters for UpdateDeploymentSchedule
	UpdateDeploymentScheduleRequest struct {
		ChangeID     int
		EnrollmentID int
		DeploymentSchedule
	}

	// UpdateDeploymentScheduleResponse contains response for UpdateDeploymentSchedule
	UpdateDeploymentScheduleResponse struct {
		Change string `json:"change"`
	}

	// DeploymentSchedule contains the schedule for when you want this change deploy
	DeploymentSchedule struct {
		NotAfter  *string `json:"notAfter,omitempty"`
		NotBefore *string `json:"notBefore,omitempty"`
	}
)

// Validate validates GetDeploymentScheduleRequest
func (c GetDeploymentScheduleRequest) Validate() error {
	return validation.Errors{
		"ChangeID":     validation.Validate(c.ChangeID, validation.Required),
		"EnrollmentID": validation.Validate(c.EnrollmentID, validation.Required),
	}.Filter()
}

// Validate validates UpdateDeploymentScheduleRequest
func (c UpdateDeploymentScheduleRequest) Validate() error {
	return validation.Errors{
		"ChangeID":     validation.Validate(c.ChangeID, validation.Required),
		"EnrollmentID": validation.Validate(c.EnrollmentID, validation.Required),
	}.Filter()
}

var (
	// ErrGetDeploymentSchedule is returned when GetDeploymentSchedule fails
	ErrGetDeploymentSchedule = errors.New("get deployment schedule")
	// ErrUpdateDeploymentSchedule is returned when UpdateDeploymentSchedule fails
	ErrUpdateDeploymentSchedule = errors.New("update deployment schedule")
)

func (c *cps) GetDeploymentSchedule(ctx context.Context, params GetDeploymentScheduleRequest) (*DeploymentSchedule, error) {
	logger := c.Log(ctx)
	logger.Debug("GetDeploymentSchedule")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetDeploymentSchedule, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/cps/v2/enrollments/%d/changes/%d/deployment-schedule", params.EnrollmentID, params.ChangeID).
		AddHeader("Accept", "application/vnd.akamai.cps.deployment-schedule.v1+json").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetDeploymentSchedule, err)
	}

	var result DeploymentSchedule
	resp, err := c.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetDeploymentSchedule, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetDeploymentSchedule, c.Error(resp))
	}

	return &result, nil
}

func (c *cps) UpdateDeploymentSchedule(ctx context.Context, params UpdateDeploymentScheduleRequest) (*UpdateDeploymentScheduleResponse, error) {
	logger := c.Log(ctx)
	logger.Debug("UpdateDeploymentSchedule")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateDeploymentSchedule, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/cps/v2/enrollments/%d/changes/%d/deployment-schedule", params.EnrollmentID, params.ChangeID).
		AddHeader("Accept", "application/vnd.akamai.cps.change-id.v1+json").
		AddHeader("Content-Type", "application/vnd.akamai.cps.deployment-schedule.v1+json; charset=utf-8").
		WithBody(params.DeploymentSchedule).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrUpdateDeploymentSchedule, err)
	}

	var result UpdateDeploymentScheduleResponse
	resp, err := c.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateDeploymentSchedule, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateDeploymentSchedule, c.Error(resp))
	}

	return &result, nil
}
