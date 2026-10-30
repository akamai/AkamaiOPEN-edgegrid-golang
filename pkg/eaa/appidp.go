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
	// AssignAppIDPBody is the request body for assigning an IDP.
	AssignAppIDPBody struct {

		// App is the application UUID URL.
		App string `json:"app"`

		// IDP is the identity provider UUID URL.
		IDP string `json:"idp"`
	}

	// AssignAppIDPRequest contains parameters for assigning an IDP to an application.
	AssignAppIDPRequest struct {

		// Body is the request body.
		Body AssignAppIDPBody

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}

	// AssignAppIDPApp represents the application in an AssignAppIDP response.
	AssignAppIDPApp struct {

		// AppUUIDURL is the application UUID URL.
		AppUUIDURL string `json:"app_uuid_url"`

		// Name is the application name.
		Name string `json:"name"`
	}

	// AssignAppIDPIDP represents the identity provider in an AssignAppIDP response.
	AssignAppIDPIDP struct {

		// IDPUUIDURL is the identity provider UUID URL.
		IDPUUIDURL string `json:"idp_uuid_url"`

		// Name is the identity provider name.
		Name string `json:"name"`
	}

	// AssignAppIDPResourceURI represents the resource URI in an AssignAppIDP response.
	AssignAppIDPResourceURI struct {

		// Apps is the URI for the associated application.
		Apps string `json:"apps"`

		// Href is the URI for this app-IDP association.
		Href string `json:"href"`

		// IDP is the URI for the associated identity provider.
		IDP string `json:"idp"`
	}

	// AssignAppIDPResponse represents the API response for assigning an IDP to an application.
	AssignAppIDPResponse struct {

		// App is the associated application.
		App AssignAppIDPApp `json:"app"`

		// EnableMFA is the MFA setting for this association.
		EnableMFA string `json:"enable_mfa"`

		// IDP is the associated identity provider.
		IDP AssignAppIDPIDP `json:"idp"`

		// Resource is the resource type.
		Resource string `json:"resource"`

		// ResourceURI contains URIs for related resources.
		ResourceURI AssignAppIDPResourceURI `json:"resource_uri"`

		// UUIDURL is the UUID URL for this app-IDP association.
		UUIDURL string `json:"uuid_url"`
	}

	// BulkUnAssignAppIDPBody is the request body for unassigning IDPs.
	BulkUnAssignAppIDPBody struct {

		// AppIDPUUIDURLs is the list of app-IDP association UUID URLs to delete,
		// as returned by AssignAppIDPResponse.UUIDURL.
		AppIDPUUIDURLs []string `json:"deleted_objects"`
	}

	// BulkUnAssignAppIDPRequest contains parameters for unassigning IDPs from an application.
	BulkUnAssignAppIDPRequest struct {

		// Body is the request body.
		Body BulkUnAssignAppIDPBody

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}
)

// Validate validates AssignAppIDPRequest.
func (r AssignAppIDPRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body.App": validation.Validate(r.Body.App, validation.Required),
		"Body.IDP": validation.Validate(r.Body.IDP, validation.Required),
	})
}

// Validate validates BulkUnAssignAppIDPRequest.
func (r BulkUnAssignAppIDPRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body.AppIDPUUIDURLs": validation.Validate(r.Body.AppIDPUUIDURLs, validation.Required, validation.Length(1, 0)),
	})
}

// AssignAppIDP assigns an IDP to an application.
func (e *eaa) AssignAppIDP(ctx context.Context, params AssignAppIDPRequest) (*AssignAppIDPResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("AssignAppIDP")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrAssignAppIDP, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/appidp").
		AddQueryParam("expand", "true").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrAssignAppIDP, err)
	}

	var result AssignAppIDPResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrAssignAppIDP, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrAssignAppIDP, e.Error(resp))
	}

	return &result, nil
}

// BulkUnAssignAppIDP unassigns IDPs from an application.
func (e *eaa) BulkUnAssignAppIDP(ctx context.Context, params BulkUnAssignAppIDPRequest) error {
	logger := e.Log(ctx)
	logger.Debug("BulkUnAssignAppIDP")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrBulkUnAssignAppIDP, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/appidp").
		AddQueryParam("method", "DELETE").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrBulkUnAssignAppIDP, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrBulkUnAssignAppIDP, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %w", ErrBulkUnAssignAppIDP, e.Error(resp))
	}

	return nil
}
