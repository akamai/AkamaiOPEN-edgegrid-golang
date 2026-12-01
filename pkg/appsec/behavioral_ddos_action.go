package appsec

import (
	"context"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// The BehavioralDDoSAction interface supports retrieving and updating the Behavioral DDoS
	// profile action assigned to a security policy.
	BehavioralDDoSAction interface {
		// ListBehavioralDDoSActions returns all Behavioral DDoS profile actions for a security policy.
		ListBehavioralDDoSActions(ctx context.Context, params ListBehavioralDDoSActionsRequest) (*ListBehavioralDDoSActionsResponse, error)

		// GetBehavioralDDoSAction returns the action for a single Behavioral DDoS profile on a security policy.
		GetBehavioralDDoSAction(ctx context.Context, params GetBehavioralDDoSActionRequest) (*BehavioralDDoSActionDetails, error)

		// UpdateBehavioralDDoSAction assigns a Behavioral DDoS profile to a security policy with an action.
		UpdateBehavioralDDoSAction(ctx context.Context, params UpdateBehavioralDDoSActionRequest) (*BehavioralDDoSActionDetails, error)
	}

	// BehavioralDDoSActionDetails holds the full action response returned by the single-profile GET and PUT endpoints.
	BehavioralDDoSActionDetails struct {
		// Action is the action assigned to the profile (e.g. alert, deny).
		Action string `json:"action"`

		// HostnameCount is the number of hostnames the profile applies to.
		HostnameCount int64 `json:"hostnameCount"`

		// Name is the name of the Behavioral DDoS profile.
		Name string `json:"name"`

		// ProfileID is the unique identifier of the Behavioral DDoS profile.
		ProfileID int64 `json:"profileId"`

		// Sensitivity is the detection sensitivity level of the profile.
		Sensitivity string `json:"sensitivity"`
	}

	// ListBehavioralDDoSActionsRequest is used to list all BDE profile actions for a policy.
	ListBehavioralDDoSActionsRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// PolicyID is the security policy identifier.
		PolicyID string `json:"-"`
	}

	// ListBehavioralDDoSActionsResponse is returned from a call to ListBehavioralDDoSActions.
	ListBehavioralDDoSActionsResponse struct {
		// BehavioralDdosActions is the list of Behavioral DDoS profile actions.
		BehavioralDdosActions []BehavioralDDoSActionDetails `json:"behavioralDdosActions"`
	}

	// GetBehavioralDDoSActionRequest is used to retrieve the action for a single BDE profile on a policy.
	GetBehavioralDDoSActionRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// PolicyID is the security policy identifier.
		PolicyID string `json:"-"`

		// ProfileID is the unique identifier of the Behavioral DDoS profile.
		ProfileID int64 `json:"-"`
	}

	// UpdateBehavioralDDoSActionBody is the request body for UpdateBehavioralDDoSAction.
	UpdateBehavioralDDoSActionBody struct {
		// Action is the action to assign to the profile (e.g. alert, deny).
		Action string `json:"action"`
	}

	// UpdateBehavioralDDoSActionRequest is used to assign a BDE profile to a policy with an action.
	UpdateBehavioralDDoSActionRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// PolicyID is the security policy identifier.
		PolicyID string `json:"-"`

		// ProfileID is the unique identifier of the Behavioral DDoS profile.
		ProfileID int64 `json:"-"`

		// Body contains the action details for the update request.
		Body UpdateBehavioralDDoSActionBody `json:"-"`
	}
)

// Validate validates a ListBehavioralDDoSActionsRequest.
func (v ListBehavioralDDoSActionsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID": validation.Validate(v.ConfigID, validation.Required),
		"Version":  validation.Validate(v.Version, validation.Required),
		"PolicyID": validation.Validate(v.PolicyID, validation.Required),
	})
}

// Validate validates a GetBehavioralDDoSActionRequest.
func (v GetBehavioralDDoSActionRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID":  validation.Validate(v.ConfigID, validation.Required),
		"Version":   validation.Validate(v.Version, validation.Required),
		"PolicyID":  validation.Validate(v.PolicyID, validation.Required),
		"ProfileID": validation.Validate(v.ProfileID, validation.Required),
	})
}

// Validate validates an UpdateBehavioralDDoSActionRequest.
func (v UpdateBehavioralDDoSActionRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID":    validation.Validate(v.ConfigID, validation.Required),
		"Version":     validation.Validate(v.Version, validation.Required),
		"PolicyID":    validation.Validate(v.PolicyID, validation.Required),
		"ProfileID":   validation.Validate(v.ProfileID, validation.Required),
		"Body.Action": validation.Validate(v.Body.Action, validation.Required),
	})
}

func (a *appsec) ListBehavioralDDoSActions(ctx context.Context, params ListBehavioralDDoSActionsRequest) (*ListBehavioralDDoSActionsResponse, error) {
	logger := a.Log(ctx)
	logger.Debug("ListBehavioralDDoSActions")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewGet(ctx,
		"/appsec/v1/configs/%d/versions/%d/security-policies/%s/behavioral-ddos",
		params.ConfigID, params.Version, params.PolicyID).Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create ListBehavioralDDoSActions request: %w", err)
	}

	var result ListBehavioralDDoSActionsResponse
	resp, err := a.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("list behavioral DDoS actions request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, a.Error(resp)
	}

	return &result, nil
}

func (a *appsec) GetBehavioralDDoSAction(ctx context.Context, params GetBehavioralDDoSActionRequest) (*BehavioralDDoSActionDetails, error) {
	logger := a.Log(ctx)
	logger.Debug("GetBehavioralDDoSAction")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	// The per-profile action endpoint (GET .../behavioral-ddos/{profileId}) returns 405.
	// Use the collection endpoint and filter by profileId instead.
	listResp, err := a.ListBehavioralDDoSActions(ctx, ListBehavioralDDoSActionsRequest{
		ConfigID: params.ConfigID,
		Version:  params.Version,
		PolicyID: params.PolicyID,
	})
	if err != nil {
		return nil, fmt.Errorf("get behavioral DDoS action request failed: %w", err)
	}

	for _, entry := range listResp.BehavioralDdosActions {
		if entry.ProfileID == params.ProfileID {
			result := entry
			return &result, nil
		}
	}

	return nil, fmt.Errorf("get behavioral DDoS action: profile with ID %d not found", params.ProfileID)
}

func (a *appsec) UpdateBehavioralDDoSAction(ctx context.Context, params UpdateBehavioralDDoSActionRequest) (*BehavioralDDoSActionDetails, error) {
	logger := a.Log(ctx)
	logger.Debug("UpdateBehavioralDDoSAction")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewPut(ctx,
		"/appsec/v1/configs/%d/versions/%d/security-policies/%s/behavioral-ddos/%d",
		params.ConfigID, params.Version, params.PolicyID, params.ProfileID).
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create UpdateBehavioralDDoSAction request: %w", err)
	}

	var result BehavioralDDoSActionDetails
	resp, err := a.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("update behavioral DDoS action request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, a.Error(resp)
	}

	return &result, nil
}
