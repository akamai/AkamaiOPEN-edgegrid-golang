package appsec

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// The BehavioralDDoS interface supports retrieving, creating, updating, and removing
	// Behavioral DDoS (adaptive-rate) profiles for a configuration version.
	BehavioralDDoS interface {
		// ListBehavioralDDoSProfiles returns all Behavioral DDoS profiles for a configuration version.
		ListBehavioralDDoSProfiles(ctx context.Context, params ListBehavioralDDoSProfilesRequest) (*ListBehavioralDDoSProfilesResponse, error)

		// GetBehavioralDDoSProfile returns a single Behavioral DDoS profile.
		GetBehavioralDDoSProfile(ctx context.Context, params GetBehavioralDDoSProfileRequest) (*BehavioralDDoSProfileDetails, error)

		// CreateBehavioralDDoSProfile creates a new Behavioral DDoS profile.
		CreateBehavioralDDoSProfile(ctx context.Context, params CreateBehavioralDDoSProfileRequest) (*BehavioralDDoSProfileDetails, error)

		// UpdateBehavioralDDoSProfile updates an existing Behavioral DDoS profile.
		UpdateBehavioralDDoSProfile(ctx context.Context, params UpdateBehavioralDDoSProfileRequest) (*BehavioralDDoSProfileDetails, error)

		// DeleteBehavioralDDoSProfile removes a Behavioral DDoS profile.
		DeleteBehavioralDDoSProfile(ctx context.Context, params DeleteBehavioralDDoSProfileRequest) error
	}

	// BehavioralDDoSException represents a host/path bypass exception for a Behavioral DDoS profile.
	BehavioralDDoSException struct {
		// Hosts is the list of hostnames to bypass.
		Hosts []string `json:"hosts,omitempty"`

		// Paths is the list of paths to bypass.
		Paths []string `json:"paths,omitempty"`
	}

	// BehavioralDDoSSensitivityOverride overrides sensitivity for a specific host/path.
	BehavioralDDoSSensitivityOverride struct {
		// Host is the hostname for the override.
		Host string `json:"host,omitempty"`

		// Path is the path for the override.
		Path string `json:"path,omitempty"`

		// Sensitivity is the sensitivity level for the override.
		Sensitivity string `json:"sensitivity,omitempty"`
	}

	// BehavioralDDoSSuspend defines a scheduled suspension window for specific hostnames.
	// FromDate and ToDate are ISO-8601 strings (yyyy-MM-dd'T'HH:mm:ss'Z').
	BehavioralDDoSSuspend struct {
		// Hostnames is the list of hostnames to suspend.
		Hostnames []string `json:"hostnames,omitempty"`

		// FromDate is the start of the suspension window in ISO-8601 format.
		FromDate string `json:"fromDate,omitempty"`

		// ToDate is the end of the suspension window in ISO-8601 format.
		ToDate string `json:"toDate,omitempty"`
	}

	// BDEAtomicCondition represents one condition in a BDE bypass condition set (write model).
	BDEAtomicCondition struct {
		// CheckIPs specifies which IPs to check.
		CheckIPs *string `json:"checkIps,omitempty"`

		// Type is the class name of the condition.
		Type string `json:"className"`

		// Index is the position of the condition.
		Index *int64 `json:"index,omitempty"`

		// Names is the list of header or parameter names to match.
		Names []string `json:"name,omitempty"`

		// NameWildcard indicates whether to use wildcard matching for names.
		NameWildcard *bool `json:"nameWildcard,omitempty"`

		// PositiveMatch indicates whether to match positively or negatively.
		PositiveMatch *bool `json:"positiveMatch,omitempty"`

		// Values is the list of values to match.
		Values []string `json:"value,omitempty"`

		// ValueCase indicates whether matching is case-sensitive.
		ValueCase *bool `json:"valueCase,omitempty"`

		// ValueWildcard indicates whether to use wildcard matching for values.
		ValueWildcard *bool `json:"valueWildcard,omitempty"`
	}

	// BDEBypassCondition wraps atomic conditions for writing to the BDE bypass condition API field.
	BDEBypassCondition struct {
		// AtomicConditions is the list of individual conditions.
		AtomicConditions []BDEAtomicCondition `json:"atomicConditions,omitempty"`
	}

	// BDEAtomicConditionResp represents one condition in a BDE bypass condition API response.
	BDEAtomicConditionResp struct {
		// CheckIPs specifies which IPs to check.
		CheckIPs *string `json:"checkIps"`

		// Type is the class name of the condition.
		Type string `json:"className"`

		// Index is the position of the condition.
		Index int64 `json:"index"`

		// Names is the list of header or parameter names to match.
		Names []string `json:"name"`

		// NameWildcard indicates whether to use wildcard matching for names.
		NameWildcard *bool `json:"nameWildcard"`

		// PositiveMatch indicates whether to match positively or negatively.
		PositiveMatch bool `json:"positiveMatch"`

		// Values is the list of values to match.
		Values []string `json:"value"`

		// ValueCase indicates whether matching is case-sensitive.
		ValueCase *bool `json:"valueCase"`

		// ValueWildcard indicates whether to use wildcard matching for values.
		ValueWildcard *bool `json:"valueWildcard"`
	}

	// BDEBypassConditionResp wraps atomic conditions from a BDE bypass condition API response.
	BDEBypassConditionResp struct {
		// AtomicConditions is the list of individual conditions.
		AtomicConditions []BDEAtomicConditionResp `json:"atomicConditions"`
	}

	// BehavioralDDoSProfileDetails holds the profile fields exposed by the open API.
	// CreateDate and UpdateDate are ISO-8601 strings (yyyy-MM-dd'T'HH:mm:ss'Z').
	BehavioralDDoSProfileDetails struct {
		// ProfileID is the unique identifier of the profile.
		ProfileID int64 `json:"profileId,omitempty"`

		// Name is the name of the profile.
		Name string `json:"name,omitempty"`

		// Description is the description of the profile.
		Description string `json:"description,omitempty"`

		// Used indicates whether the profile is in use.
		Used *bool `json:"used,omitempty"`

		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"configId,omitempty"`

		// ConfigVersion is the configuration version.
		ConfigVersion int64 `json:"configVersion,omitempty"`

		// Hostnames is the list of hostnames the profile applies to.
		Hostnames []string `json:"hostnames,omitempty"`

		// Sensitivity is the detection sensitivity level.
		Sensitivity string `json:"sensitivity,omitempty"`

		// BypassCondition holds the raw bypass condition JSON.
		BypassCondition json.RawMessage `json:"bypassCondition,omitempty"`

		// Exceptions is the list of host/path bypass exceptions.
		Exceptions []BehavioralDDoSException `json:"exceptions,omitempty"`

		// SensitivityOverrides is the list of per-host/path sensitivity overrides.
		SensitivityOverrides []BehavioralDDoSSensitivityOverride `json:"sensitivityOverrides,omitempty"`

		// Suspend defines a scheduled suspension window.
		Suspend *BehavioralDDoSSuspend `json:"suspend,omitempty"`

		// CreateDate is the ISO-8601 creation timestamp.
		CreateDate string `json:"createDate,omitempty"`

		// CreatedBy is the user who created the profile.
		CreatedBy string `json:"createdBy,omitempty"`

		// UpdateDate is the ISO-8601 last-update timestamp.
		UpdateDate string `json:"updateDate,omitempty"`

		// UpdatedBy is the user who last updated the profile.
		UpdatedBy string `json:"updatedBy,omitempty"`
	}

	// ListBehavioralDDoSProfilesRequest is used to list all profiles for a config version.
	ListBehavioralDDoSProfilesRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`
	}

	// ListBehavioralDDoSProfilesResponse is returned from a call to ListBehavioralDDoSProfiles.
	ListBehavioralDDoSProfilesResponse struct {
		// BehavioralDdosProfiles is the list of Behavioral DDoS profiles.
		BehavioralDdosProfiles []BehavioralDDoSProfileDetails `json:"behavioralDdosProfiles"`
	}

	// GetBehavioralDDoSProfileRequest is used to retrieve a single profile.
	GetBehavioralDDoSProfileRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// ProfileID is the unique identifier of the profile.
		ProfileID int64 `json:"-"`
	}

	// CreateBehavioralDDoSProfileRequest is used to create a new profile.
	CreateBehavioralDDoSProfileRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// Body contains the profile details for the create request.
		Body BehavioralDDoSProfileDetails `json:"-"`
	}

	// UpdateBehavioralDDoSProfileRequest is used to update an existing profile.
	UpdateBehavioralDDoSProfileRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// ProfileID is the unique identifier of the profile.
		ProfileID int64 `json:"-"`

		// Body contains the profile details for the update request.
		Body BehavioralDDoSProfileDetails `json:"-"`
	}

	// DeleteBehavioralDDoSProfileRequest is used to delete a profile.
	DeleteBehavioralDDoSProfileRequest struct {
		// ConfigID is the configuration identifier.
		ConfigID int64 `json:"-"`

		// Version is the configuration version.
		Version int64 `json:"-"`

		// ProfileID is the unique identifier of the profile.
		ProfileID int64 `json:"-"`
	}
)

// Validate validates a ListBehavioralDDoSProfilesRequest.
func (v ListBehavioralDDoSProfilesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID": validation.Validate(v.ConfigID, validation.Required),
		"Version":  validation.Validate(v.Version, validation.Required),
	})
}

// Validate validates a GetBehavioralDDoSProfileRequest.
func (v GetBehavioralDDoSProfileRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID":  validation.Validate(v.ConfigID, validation.Required),
		"Version":   validation.Validate(v.Version, validation.Required),
		"ProfileID": validation.Validate(v.ProfileID, validation.Required),
	})
}

// Validate validates a CreateBehavioralDDoSProfileRequest.
func (v CreateBehavioralDDoSProfileRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID": validation.Validate(v.ConfigID, validation.Required),
		"Version":  validation.Validate(v.Version, validation.Required),
	})
}

// Validate validates an UpdateBehavioralDDoSProfileRequest.
func (v UpdateBehavioralDDoSProfileRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID":  validation.Validate(v.ConfigID, validation.Required),
		"Version":   validation.Validate(v.Version, validation.Required),
		"ProfileID": validation.Validate(v.ProfileID, validation.Required),
	})
}

// Validate validates a DeleteBehavioralDDoSProfileRequest.
func (v DeleteBehavioralDDoSProfileRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConfigID":  validation.Validate(v.ConfigID, validation.Required),
		"Version":   validation.Validate(v.Version, validation.Required),
		"ProfileID": validation.Validate(v.ProfileID, validation.Required),
	})
}

func (a *appsec) ListBehavioralDDoSProfiles(ctx context.Context, params ListBehavioralDDoSProfilesRequest) (*ListBehavioralDDoSProfilesResponse, error) {
	logger := a.Log(ctx)
	logger.Debug("ListBehavioralDDoSProfiles")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewGet(ctx,
		"/appsec/v1/configs/%d/versions/%d/behavioral-ddos",
		params.ConfigID, params.Version).Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create ListBehavioralDDoSProfiles request: %w", err)
	}

	var result ListBehavioralDDoSProfilesResponse
	resp, err := a.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("list behavioral DDoS profiles request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, a.Error(resp)
	}

	return &result, nil
}

func (a *appsec) GetBehavioralDDoSProfile(ctx context.Context, params GetBehavioralDDoSProfileRequest) (*BehavioralDDoSProfileDetails, error) {
	logger := a.Log(ctx)
	logger.Debug("GetBehavioralDDoSProfile")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewGet(ctx,
		"/appsec/v1/configs/%d/versions/%d/behavioral-ddos/%d",
		params.ConfigID, params.Version, params.ProfileID).Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create GetBehavioralDDoSProfile request: %w", err)
	}

	var result BehavioralDDoSProfileDetails
	resp, err := a.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("get behavioral DDoS profile request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, a.Error(resp)
	}

	return &result, nil
}

func (a *appsec) CreateBehavioralDDoSProfile(ctx context.Context, params CreateBehavioralDDoSProfileRequest) (*BehavioralDDoSProfileDetails, error) {
	logger := a.Log(ctx)
	logger.Debug("CreateBehavioralDDoSProfile")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewPost(ctx,
		"/appsec/v1/configs/%d/versions/%d/behavioral-ddos",
		params.ConfigID, params.Version).
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create CreateBehavioralDDoSProfile request: %w", err)
	}

	var result BehavioralDDoSProfileDetails
	resp, err := a.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("create behavioral DDoS profile request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, a.Error(resp)
	}

	return &result, nil
}

func (a *appsec) UpdateBehavioralDDoSProfile(ctx context.Context, params UpdateBehavioralDDoSProfileRequest) (*BehavioralDDoSProfileDetails, error) {
	logger := a.Log(ctx)
	logger.Debug("UpdateBehavioralDDoSProfile")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewPut(ctx,
		"/appsec/v1/configs/%d/versions/%d/behavioral-ddos/%d",
		params.ConfigID, params.Version, params.ProfileID).
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("failed to create UpdateBehavioralDDoSProfile request: %w", err)
	}

	var result BehavioralDDoSProfileDetails
	resp, err := a.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("update behavioral DDoS profile request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, a.Error(resp)
	}

	return &result, nil
}

func (a *appsec) DeleteBehavioralDDoSProfile(ctx context.Context, params DeleteBehavioralDDoSProfileRequest) error {
	logger := a.Log(ctx)
	logger.Debug("DeleteBehavioralDDoSProfile")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %s", ErrStructValidation, err.Error())
	}

	req, err := request.NewDelete(ctx,
		"/appsec/v1/configs/%d/versions/%d/behavioral-ddos/%d",
		params.ConfigID, params.Version, params.ProfileID).Build()
	if err != nil {
		return fmt.Errorf("failed to create DeleteBehavioralDDoSProfile request: %w", err)
	}

	resp, err := a.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("delete behavioral DDoS profile request failed: %w", err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return a.Error(resp)
	}

	return nil
}
