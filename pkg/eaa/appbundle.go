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
	// AppBundle represents an application bundle in EAA.
	// An application bundle is a collection of related applications that can be managed together.
	AppBundle struct {

		// AppDetails is the list of application details within the bundle.
		AppDetails []AppBundleDetail `json:"app_details"`

		// CreatedAt is the timestamp when the bundle was created.
		CreatedAt time.Time `json:"created_at"`

		// Description is the human-readable description of the bundle.
		Description string `json:"description"`

		// GroupApps is the list of grouped application identifiers.
		GroupApps []string `json:"group_apps"`

		// ModifiedAt is the timestamp when the bundle was last modified.
		ModifiedAt time.Time `json:"modified_at"`

		// Name is the display name of the application bundle.
		Name string `json:"name"`

		// ResourceURI contains URI references to related resources.
		ResourceURI ResourceURI `json:"resource_uri"`

		// SingleHostEnable indicates whether single-host mode is enabled.
		SingleHostEnable bool `json:"single_host_enable"`

		// SingleHostFQDN is the fully qualified domain name for single-host mode.
		SingleHostFQDN string `json:"single_host_fqdn"`

		// Status is the current status code of the bundle.
		Status int64 `json:"status"`

		// UUIDURL is the UUID URL identifier of the bundle.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAppBundlesRequest contains request parameters for ListAppBundles.
	ListAppBundlesRequest struct {
		// Offset is the pagination offset.
		Offset int64

		// Limit is the maximum number of app bundles to return.
		Limit int64

		// ContractID is the contract identifier.
		ContractID string
	}

	// AppBundleDetail represents application details within a bundle.
	// This structure contains information about individual applications that are part of an application bundle.
	AppBundleDetail struct {

		// AppDeployed indicates whether the application has been deployed.
		AppDeployed bool `json:"app_deployed"`

		// AppOperational is the operational status code of the application.
		AppOperational int64 `json:"app_operational"`

		// AppProfile is the application profile type identifier.
		AppProfile int64 `json:"app_profile"`

		// AppStatus is the current deployment status code.
		AppStatus int64 `json:"app_status"`

		// AppType is the application type identifier (e.g., web, tunnel, RDP).
		AppType int64 `json:"app_type"`

		// Localization is the locale or region setting for the application.
		Localization string `json:"localization"`

		// Name is the display name of the application.
		Name string `json:"name"`

		// SingleHostContentRW indicates whether content rewriting is enabled in single-host mode.
		SingleHostContentRW bool `json:"single_host_content_rw"`

		// SingleHostPath is the URL path prefix for single-host mode.
		SingleHostPath string `json:"single_host_path"`

		// UUIDURL is the UUID URL identifier of the application.
		UUIDURL string `json:"uuid_url"`
	}

	// ListAppBundlesResponse represents the API response structure for retrieving app bundles.
	// This structure includes pagination metadata and a list of app bundle objects.
	ListAppBundlesResponse struct {

		// Meta contains pagination metadata for the response.
		Meta PaginationMeta `json:"meta"`

		// Objects is the list of application bundles returned.
		Objects []AppBundle `json:"objects"`
	}
)

// Validate validates ListAppBundlesRequest.
func (r ListAppBundlesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Limit":  validation.Validate(r.Limit, validation.Min(int64(0))),
		"Offset": validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// ListAppBundles retrieves all app bundles.
func (e *eaa) ListAppBundles(ctx context.Context, params ListAppBundlesRequest) (*ListAppBundlesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListAppBundles")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetAppBundles, ErrStructValidation, err)
	}

	reqBuilder := request.NewGet(ctx, "/crux/v1/mgmt-pop/appbundle")

	reqBuilder.AddQueryParam("limit", strconv.FormatInt(params.Limit, 10))
	reqBuilder.AddQueryParam("offset", strconv.FormatInt(params.Offset, 10))
	reqBuilder.AddQueryParamIf("contractId", params.ContractID, params.ContractID != "")

	req, err := reqBuilder.Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetAppBundles, err)
	}

	var appBundleResp ListAppBundlesResponse
	resp, err := e.Exec(req, &appBundleResp)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetAppBundles, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetAppBundles, e.Error(resp))
	}

	return &appBundleResp, nil
}
