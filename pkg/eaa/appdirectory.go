package eaa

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
	// DirectoryAssignment represents a directory assignment target in the API payload.
	DirectoryAssignment struct {

		// UUIDURL is the directory UUID URL.
		UUIDURL string `json:"uuid_url"`

		// EnableMFA is the MFA setting for this directory.
		EnableMFA string `json:"enable_mfa"`
	}

	// AppGroupAssignment represents a group assignment with MFA setting.
	AppGroupAssignment struct {

		// UUIDURL is the group UUID URL.
		UUIDURL string `json:"uuid_url"`

		// EnableMFA is the MFA setting for this group.
		EnableMFA string `json:"enable_mfa"`
	}

	// AssignIDPDirectoryBodyItem is a single item in the AssignIDPDirectory request body.
	AssignIDPDirectoryBodyItem struct {

		// Apps is the list of application UUID URLs.
		Apps []string `json:"apps"`

		// Directories is the list of directory assignment targets.
		Directories []DirectoryAssignment `json:"directories,omitempty"`
	}

	// AssignIDPDirectoryBody is the request body for AssignIDPDirectory.
	AssignIDPDirectoryBody struct {

		// Data is the assignment data.
		Data []AssignIDPDirectoryBodyItem `json:"data"`
	}

	// AssignIDPDirectoryRequest contains parameters for assigning a directory to an application.
	AssignIDPDirectoryRequest struct {

		// Body contains the request body for the directory assignment.
		Body AssignIDPDirectoryBody
	}

	// AssignIDPDirectoryGroupsBodyItem is a single item in the AssignIDPDirectoryGroups request body.
	AssignIDPDirectoryGroupsBodyItem struct {

		// Apps is the list of application UUID URLs.
		Apps []string `json:"apps"`

		// Groups is the list of group assignment targets.
		Groups []AppGroupAssignment `json:"groups,omitempty"`
	}

	// AssignIDPDirectoryGroupsBody is the request body for AssignIDPDirectoryGroups.
	AssignIDPDirectoryGroupsBody struct {

		// Data is the assignment data.
		Data []AssignIDPDirectoryGroupsBodyItem `json:"data"`
	}

	// AssignIDPDirectoryGroupsRequest contains parameters for assigning groups to an application.
	AssignIDPDirectoryGroupsRequest struct {

		// Body contains the request body for the group assignment.
		Body AssignIDPDirectoryGroupsBody
	}

	// AssignIDPDirectoryApp represents the application in an AssignIDPDirectory response.
	AssignIDPDirectoryApp struct {

		// AppUUIDURL is the application UUID URL.
		AppUUIDURL string `json:"app_uuid_url"`

		// Name is the application name.
		Name string `json:"name"`
	}

	// AssignIDPDirectoryDirectory represents the directory in an AssignIDPDirectory response.
	AssignIDPDirectoryDirectory struct {

		// DirectoryUUIDURL is the directory UUID URL.
		DirectoryUUIDURL string `json:"directory_uuid_url"`

		// Name is the directory name.
		Name string `json:"name"`
	}

	// AssignIDPDirectoryResourceURI represents the resource URI in an AssignIDPDirectory response.
	AssignIDPDirectoryResourceURI struct {

		// Apps is the URI for the associated application.
		Apps string `json:"apps"`

		// Directories is the URI for the associated directory.
		Directories string `json:"directories"`

		// Href is the URI for this app-directory association.
		Href string `json:"href"`
	}

	// AssignIDPDirectoryResponse represents the API response for assigning a directory to an application.
	AssignIDPDirectoryResponse struct {

		// App is the associated application.
		App AssignIDPDirectoryApp `json:"app"`

		// Directory is the associated directory.
		Directory AssignIDPDirectoryDirectory `json:"directory"`

		// EnableMFA is the MFA setting for this association.
		EnableMFA string `json:"enable_mfa"`

		// Resource is the resource type.
		Resource string `json:"resource"`

		// ResourceURI contains URIs for related resources.
		ResourceURI AssignIDPDirectoryResourceURI `json:"resource_uri"`

		// UUIDURL is the UUID URL for this app-directory association.
		UUIDURL string `json:"uuid_url"`
	}

	// AppGroupResourceURI represents the resource URI in an app group assignment response.
	AppGroupResourceURI struct {

		// Apps is the URI for the associated application.
		Apps string `json:"apps"`

		// Groups is the URI for the associated group.
		Groups string `json:"groups"`

		// Href is the URI for this app-group association.
		Href string `json:"href"`
	}

	// AppGroupObject represents a single object in an app group assignment response.
	AppGroupObject struct {

		// App is the application UUID URL.
		App string `json:"app"`

		// EnableMFA is the MFA setting for this association.
		EnableMFA string `json:"enable_mfa"`

		// Group is the group UUID URL.
		Group string `json:"group"`

		// ResourceURI contains URIs for related resources.
		ResourceURI AppGroupResourceURI `json:"resource_uri"`

		// UUIDURL is the UUID URL for this app-group association.
		UUIDURL string `json:"uuid_url"`
	}

	// AssignIDPDirectoryGroupsResponse is the response element type for AssignIDPDirectoryGroups.
	AssignIDPDirectoryGroupsResponse = []AppGroupObject
)

// Validate validates AppGroupAssignment.
func (a AppGroupAssignment) Validate() error {
	return validation.Errors{
		"UUIDURL":   validation.Validate(a.UUIDURL, validation.Required),
		"EnableMFA": validation.Validate(a.EnableMFA, validation.Required, validation.In("inherit", "enable", "disable")),
	}.Filter()
}

// Validate validates DirectoryAssignment.
func (d DirectoryAssignment) Validate() error {
	return validation.Errors{
		"UUIDURL":   validation.Validate(d.UUIDURL, validation.Required),
		"EnableMFA": validation.Validate(d.EnableMFA, validation.Required, validation.In("inherit", "enable", "disable")),
	}.Filter()
}

// Validate validates AssignIDPDirectoryBodyItem.
func (item AssignIDPDirectoryBodyItem) Validate() error {
	return validation.Errors{
		"Apps":        validation.Validate(item.Apps, validation.Each(validation.Required)),
		"Directories": validation.Validate(item.Directories, validation.Each()),
	}.Filter()
}

// Validate validates AssignIDPDirectoryBody.
func (b AssignIDPDirectoryBody) Validate() error {
	return validation.Errors{
		"Data": validation.Validate(b.Data, validation.Required, validation.Each()),
	}.Filter()
}

// Validate validates AssignIDPDirectoryRequest.
func (r AssignIDPDirectoryRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body": validation.Validate(r.Body),
	})
}

// Validate validates AssignIDPDirectoryGroupsBodyItem.
func (item AssignIDPDirectoryGroupsBodyItem) Validate() error {
	return validation.Errors{
		"Apps":   validation.Validate(item.Apps, validation.Each(validation.Required)),
		"Groups": validation.Validate(item.Groups, validation.Each()),
	}.Filter()
}

// Validate validates AssignIDPDirectoryGroupsBody.
func (b AssignIDPDirectoryGroupsBody) Validate() error {
	return validation.Errors{
		"Data": validation.Validate(b.Data, validation.Required, validation.Each()),
	}.Filter()
}

// Validate validates AssignIDPDirectoryGroupsRequest.
func (r AssignIDPDirectoryGroupsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body": validation.Validate(r.Body),
	})
}

// AssignIDPDirectory assigns a single directory to an application.
func (e *eaa) AssignIDPDirectory(ctx context.Context, params AssignIDPDirectoryRequest) (*AssignIDPDirectoryResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("AssignIDPDirectory")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrAssignDirectoryFailure, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/appdirectories").WithBody(params.Body).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrAssignDirectoryFailure, err)
	}

	var result AssignIDPDirectoryResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrAssignDirectoryFailure, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrAssignDirectoryFailure, e.Error(resp))
	}

	return &result, nil
}

// AssignIDPDirectoryGroups assigns selected groups from a directory to an application.
func (e *eaa) AssignIDPDirectoryGroups(ctx context.Context, params AssignIDPDirectoryGroupsRequest) (AssignIDPDirectoryGroupsResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("AssignIDPDirectoryGroups")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrAssignGroupFailure, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/appgroups").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrAssignGroupFailure, err)
	}

	var result []AppGroupObject
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrAssignGroupFailure, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrAssignGroupFailure, e.Error(resp))
	}

	return result, nil
}
