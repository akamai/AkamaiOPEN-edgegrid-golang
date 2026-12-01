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
	// IDPMembership represents an IDP membership entry.
	IDPMembership struct {

		// IDPUUIDURL is the UUID URL identifier of the identity provider.
		IDPUUIDURL string `json:"idp_uuid_url"`

		// Name is the display name of the identity provider.
		Name string `json:"name"`
	}

	// AppMembership represents an application membership entry.
	AppMembership struct {

		// AppUUIDURL is the UUID URL identifier of the application.
		AppUUIDURL string `json:"app_uuid_url"`

		// Name is the display name of the application.
		Name string `json:"name"`
	}

	// ListAppIDPMembershipRequest contains request parameters for ListAppIDPMembership.
	ListAppIDPMembershipRequest struct {
		// AppUUIDURL is the URL-safe UUID of the application.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the optional maximum number of memberships to return. Omitted when 0 (API default page size).
		Limit int64

		// Offset is the optional pagination offset. Omitted when 0.
		Offset int64
	}

	// ListAppDirectoryMembershipRequest contains request parameters for ListAppDirectoryMembership.
	ListAppDirectoryMembershipRequest struct {
		// AppUUIDURL is the URL-safe UUID of the application.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the optional maximum number of memberships to return. Omitted when 0 (API default page size).
		Limit int64

		// Offset is the optional pagination offset. Omitted when 0.
		Offset int64
	}

	// ListAppGroupMembershipRequest contains request parameters for ListAppGroupMembership.
	ListAppGroupMembershipRequest struct {
		// AppUUIDURL is the URL-safe UUID of the application.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string

		// Limit is the optional maximum number of memberships to return. Omitted when 0 (API default page size).
		Limit int64

		// Offset is the optional pagination offset. Omitted when 0.
		Offset int64
	}

	// AppIDPMembership represents the IDP membership for an application.
	AppIDPMembership struct {

		// App associated through the App-IDP Membership.
		App AppMembership `json:"app"`

		// EnableMFA indicates whether MFA is enabled for this App-IDP membership.
		EnableMFA string `json:"enable_mfa"`

		// IDP associated through the App-IDP Membership.
		IDP IDPMembership `json:"idp"`

		// UUIDURL is the UUID URL of App-IDP Membership.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAppIDPMembershipResponse represents the API response for app IDP membership.
	ListAppIDPMembershipResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// AppIDPMemberships is the list of IDP memberships for the application.
		AppIDPMemberships []AppIDPMembership `json:"objects"`
	}

	// DirectoryMembership represents a directory membership entry.
	DirectoryMembership struct {

		// DirectoryUUIDURL is the UUID URL identifier of the directory.
		DirectoryUUIDURL string `json:"directory_uuid_url"`

		// Name is the display name of the directory.
		Name string `json:"name"`
	}

	// AppDirectoryMembership represents the directory membership for an application.
	AppDirectoryMembership struct {

		// App associated through the App-Directory Membership.
		App AppMembership `json:"app"`

		// Directory associated through the App-Directory Membership.
		Directory DirectoryMembership `json:"directory"`

		// EnableMFA indicates whether MFA is enabled for this App-Directory membership.
		EnableMFA string `json:"enable_mfa"`

		// UUIDURL is the UUID URL of the App-Directory Membership.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAppDirectoryMembershipResponse represents the API response for app directory membership.
	ListAppDirectoryMembershipResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// AppDirectoryMemberships is the list of directory memberships for the application.
		AppDirectoryMemberships []AppDirectoryMembership `json:"objects"`
	}

	// GroupMembership represents a group membership entry.
	GroupMembership struct {

		// DirName is the directory name.
		DirName string `json:"dir_name"`

		// DirUUIDURL is the directory UUID URL.
		DirUUIDURL string `json:"dir_uuid_url"`

		// GroupUUIDURL is the group UUID URL.
		GroupUUIDURL string `json:"group_uuid_url"`

		// GroupName is the group name.
		GroupName string `json:"name"`
	}

	// AppGroupMembership represents the group membership for an application.
	AppGroupMembership struct {

		// App is the application associated through App-Group Membership.
		App AppMembership `json:"app"`

		// EnableMFA indicates whether MFA is enabled for the App-Group Membership.
		EnableMFA string `json:"enable_mfa"`

		// Group is the group associated through App-Group Membership.
		Group GroupMembership `json:"group"`

		// UUIDURL is the UUID URL of App-Group Membership.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAppGroupMembershipResponse represents the API response for app group membership.
	ListAppGroupMembershipResponse struct {

		// Meta is the pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// AppGroupMemberships is the list of group memberships for the application.
		AppGroupMemberships []AppGroupMembership `json:"objects"`
	}
)

// Validate validates ListAppIDPMembershipRequest.
func (r ListAppIDPMembershipRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
		"Limit":      validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":     validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates ListAppDirectoryMembershipRequest.
func (r ListAppDirectoryMembershipRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
		"Limit":      validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":     validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates ListAppGroupMembershipRequest.
func (r ListAppGroupMembershipRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
		"Limit":      validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset":     validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// ListAppIDPMembership retrieves IDP membership for an application.
func (e *eaa) ListAppIDPMembership(ctx context.Context, params ListAppIDPMembershipRequest) (*ListAppIDPMembershipResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAppIDPMembership", "AppUUIDURL", params.AppUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetAppIDPMembership, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s/idp_membership", params.AppUUIDURL).
		AddQueryParam("expand", "true").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetAppIDPMembership, err)
	}

	var result ListAppIDPMembershipResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetAppIDPMembership, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetAppIDPMembership, e.Error(resp))
	}

	return &result, nil
}

// ListAppDirectoryMembership retrieves directory membership for an application.
func (e *eaa) ListAppDirectoryMembership(ctx context.Context, params ListAppDirectoryMembershipRequest) (*ListAppDirectoryMembershipResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAppDirectoryMembership", "AppUUIDURL", params.AppUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetAppDirectoryMembership, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s/directories_membership", params.AppUUIDURL).
		AddQueryParam("expand", "true").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetAppDirectoryMembership, err)
	}

	var result ListAppDirectoryMembershipResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetAppDirectoryMembership, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetAppDirectoryMembership, e.Error(resp))
	}

	return &result, nil
}

// ListAppGroupMembership retrieves group membership for an application.
func (e *eaa) ListAppGroupMembership(ctx context.Context, params ListAppGroupMembershipRequest) (*ListAppGroupMembershipResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAppGroupMembership", "AppUUIDURL", params.AppUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetAppGroupMembership, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s/groups", params.AppUUIDURL).
		AddQueryParam("expand", "true").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset > 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetAppGroupMembership, err)
	}

	var result ListAppGroupMembershipResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetAppGroupMembership, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetAppGroupMembership, e.Error(resp))
	}

	return &result, nil
}
