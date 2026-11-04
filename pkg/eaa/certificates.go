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

// Certificate type integer constants.
const (
	CertTypeAppInt int64 = 1 + iota
	CertTypeAgentInt
	CertTypeInternalInt
	CertTypeUserInt
	CertTypeAppSSCInt
	CertTypeCAInt
)

// Certificate deployment status integer constants, as reported per POP in CertificateDeployStatus.
const (
	CertDeployStatusInProgressInt int64 = 1 + iota
	CertDeployStatusCompletedInt
	CertDeployStatusFailedInt
)

type (
	// CertificateDeployStatus represents the deployment status of a certificate on a single POP.
	CertificateDeployStatus struct {
		// LogicalPopID is the unique URL identifier of the logical POP. It can be empty if the logical POP was removed.
		LogicalPopID string `json:"logical_pop_id"`

		// PopName is the region of the POP. It can be empty if the logical POP was removed.
		PopName string `json:"pop_name"`

		// Status is the deployment status on the POP: CertDeployStatusInProgressInt, CertDeployStatusCompletedInt,
		// or CertDeployStatusFailedInt.
		Status int64 `json:"status"`
	}

	// AssociatedCertificateObject represents an application or IDP associated with a certificate.
	AssociatedCertificateObject struct {
		// Name is the display name of the associated object.
		Name string `json:"name"`

		// UUIDURL is the unique URL identifier for the associated object.
		UUIDURL string `json:"uuid_url"`

		// AppStatus is the status of the associated application. It is set only for entries in Apps.
		AppStatus int64 `json:"app_status"`

		// IDPStatus is the status of the associated IDP. It is set only for entries in the IDP lists.
		IDPStatus int64 `json:"idp_status"`
	}

	// ThinCertificateResponse represents the subset of certificate fields returned by the ListThinCertificates endpoint.
	ThinCertificateResponse struct {
		// Name is the display name of the certificate.
		Name string `json:"name"`

		// UUIDURL is the unique URL identifier for the certificate.
		UUIDURL string `json:"uuid_url"`

		// CertType is the numeric type identifier for the certificate.
		CertType int64 `json:"cert_type"`

		// ExpiredAt is the timestamp when the certificate expires.
		ExpiredAt Timestamp `json:"expired_at"`

		// CreatedAt is the timestamp when the certificate was created.
		CreatedAt Timestamp `json:"created_at"`

		// Associated indicates whether the certificate is associated with any application or IDP.
		// This field is only returned when the DecoupleCertAppFeatureKey feature flag is enabled.
		Associated *bool `json:"associated"`

		// DeployStatus is the deployment status of the certificate on each POP that serves it. Deployment is
		// asynchronous, so the list reflects the most recent deployment attempt only. It is empty when the
		// certificate has never been deployed or the deployment has not started yet, and nil when the API
		// omits the field.
		DeployStatus []CertificateDeployStatus `json:"deploy_status"`
	}

	// CertificateResourceURI represents the resource URI in a certificate response.
	CertificateResourceURI struct {
		// Href is the URI for this certificate.
		Href string `json:"href"`
	}

	// CertificateResponse represents a certificate returned by GetCertificate and ListCertificates.
	CertificateResponse struct {
		// AppCount is the number of applications associated with the certificate.
		AppCount int64 `json:"app_count"`

		// Cert is the PEM-encoded certificate content.
		Cert string `json:"cert"`

		// CertType is the numeric type identifier for the certificate.
		CertType int64 `json:"cert_type"`

		// CertFile is the optional file name of the certificate.
		CertFile *string `json:"cert_file_name"`

		// CN is the common name of the certificate subject.
		CN string `json:"cn"`

		// CreatedAt is the timestamp when the certificate was created.
		CreatedAt Timestamp `json:"created_at"`

		// DaysLeft is the number of days remaining before the certificate expires.
		DaysLeft int64 `json:"days_left"`

		// Description is an optional human-readable description of the certificate.
		Description *string `json:"description"`

		// DirCount is the number of directories associated with the certificate.
		DirCount int64 `json:"dir_count"`

		// ExpiredAt is the timestamp when the certificate expires.
		ExpiredAt Timestamp `json:"expired_at"`

		// HostName is the host name for which the certificate was issued.
		HostName *string `json:"host_name"`

		// IssuedAt is the timestamp when the certificate was issued.
		IssuedAt Timestamp `json:"issued_at"`

		// Issuer is the distinguished name of the certificate issuer.
		Issuer string `json:"issuer"`

		// ModifiedAt is the timestamp when the certificate was last modified.
		ModifiedAt Timestamp `json:"modified_at"`

		// Name is the display name of the certificate.
		Name string `json:"name"`

		// Resource is the resource identifier for the certificate.
		Resource string `json:"resource"`

		// ResourceURI contains URIs for related resources.
		ResourceURI CertificateResourceURI `json:"resource_uri"`

		// Status is the numeric status code of the certificate.
		Status int64 `json:"status"`

		// Subject is the distinguished name of the certificate subject.
		Subject string `json:"subject"`

		// Uploaded is the optional timestamp or indicator of when the certificate was uploaded.
		Uploaded *string `json:"uploaded"`

		// UUIDURL is the unique URL identifier for the certificate.
		UUIDURL string `json:"uuid_url"`

		// Apps is the list of applications associated with the certificate.
		Apps []AssociatedCertificateObject `json:"apps"`

		// IDPs is the list of IDPs associated with the certificate.
		IDPs []AssociatedCertificateObject `json:"idps"`

		// CertIDPs is the list of certificate IDPs associated with the certificate.
		CertIDPs []AssociatedCertificateObject `json:"cert_idps"`

		// ClientCertIDPs is the list of client certificate IDPs associated with the certificate.
		ClientCertIDPs []AssociatedCertificateObject `json:"client_cert_idps"`

		// SAMLCertIDPs is the list of SAML certificate IDPs associated with the certificate.
		SAMLCertIDPs []AssociatedCertificateObject `json:"saml_cert_idps"`

		// SAMLCustomSignCertIDPs is the list of SAML custom sign certificate IDPs associated with the certificate.
		SAMLCustomSignCertIDPs []AssociatedCertificateObject `json:"saml_custom_sign_cert_idps"`
	}

	// ListCertificatesResponse represents the API response for listing certificates.
	ListCertificatesResponse struct {
		// Meta contains pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Objects is the list of certificates returned by the API.
		Objects []CertificateResponse `json:"objects"`
	}

	// ListThinCertificatesResponse represents the API response for listing thin certificates.
	ListThinCertificatesResponse struct {
		// Meta contains pagination metadata.
		Meta PaginationMeta `json:"meta"`

		// Objects is the list of thin certificates returned by the API.
		Objects []ThinCertificateResponse `json:"objects"`
	}

	// CreateCertificateRequest contains request parameters for CreateCertificate.
	CreateCertificateRequest struct {

		// Body contains the certificate creation payload.
		Body CreateCertificateBody

		// ContractID is the optional contract identifier used as a query parameter.
		ContractID string
	}

	// CreateCertificateBody contains the body parameters for CreateCertificate.
	CreateCertificateBody struct {

		// HostName is the host name for which the certificate will be created.
		HostName string `json:"host_name,omitempty"`

		// CertType is the numeric type identifier for the certificate to create.
		CertType int64 `json:"cert_type"`

		// Name is the display name for the certificate.
		Name string `json:"name,omitempty"`

		// Cert is the PEM-encoded certificate content.
		Cert string `json:"cert,omitempty"`

		// PrivateKey is the PEM-encoded private key.
		PrivateKey string `json:"private_key,omitempty"`

		// Password is the password for the private key.
		Password *string `json:"password,omitempty"`
	}

	// GetCertificateRequest contains request parameters for GetCertificate.
	GetCertificateRequest struct {
		// CertUUIDURL is the unique URL identifier of the certificate to retrieve.
		CertUUIDURL string

		// ContractID is the optional contract identifier to scope the request.
		ContractID string

		// Expand includes the associated applications and IDPs in the response.
		Expand bool
	}

	// ListCertificatesRequest contains request parameters for ListCertificates.
	ListCertificatesRequest struct {
		// ContractID is the optional contract identifier to filter certificates.
		ContractID string

		// CertType is the optional certificate type filter.
		CertType int64

		// Search is the optional search string to filter certificates by name.
		Search string

		// Limit is the maximum number of certificates to return.
		Limit int64

		// Offset is the pagination offset.
		Offset int64
	}

	// ListThinCertificatesRequest contains request parameters for ListThinCertificates.
	ListThinCertificatesRequest struct {
		// ContractID is the optional contract identifier to filter certificates.
		ContractID string

		// CertType is the optional certificate type filter.
		CertType int64

		// Search is the optional search string to filter certificates by name.
		Search string

		// Limit is the maximum number of certificates to return.
		Limit int64

		// Offset is the pagination offset.
		Offset int64
	}

	// DeleteCertificateRequest contains request parameters for DeleteCertificate.
	DeleteCertificateRequest struct {
		// CertUUIDURL is the unique URL identifier of the certificate to delete.
		CertUUIDURL string

		// ContractID is the optional contract identifier to scope the request.
		ContractID string
	}

	// UpdateCertificateRequest contains request parameters for UpdateCertificate.
	UpdateCertificateRequest struct {
		// CertUUIDURL is the unique URL identifier of the certificate to update.
		CertUUIDURL string

		// ContractID is the optional contract identifier to scope the request.
		ContractID string

		// Body contains the certificate update payload.
		Body UpdateCertificateBody
	}

	// UpdateCertificateBody contains the body parameters for UpdateCertificate.
	UpdateCertificateBody struct {
		// Name is the display name for the certificate.
		Name string `json:"name,omitempty"`

		// Cert is the PEM-encoded certificate content.
		Cert string `json:"cert,omitempty"`

		// PrivateKey is the PEM-encoded private key.
		PrivateKey string `json:"private_key"`

		// Password is the password for the private key.
		Password *string `json:"password,omitempty"`

		// CertType is the numeric type identifier for the certificate.
		CertType int64 `json:"cert_type"`
	}

	// DeployCertificateRequest contains request parameters for DeployCertificate.
	DeployCertificateRequest struct {
		// CertUUIDURL is the unique URL identifier of the certificate to deploy.
		CertUUIDURL string

		// ContractID is the optional contract identifier to scope the request.
		ContractID string
	}

	// GetCertificateResponse is the response type for GetCertificate.
	GetCertificateResponse = CertificateResponse

	// CreateCertificateResponse is the response type for CreateCertificate.
	CreateCertificateResponse struct {
		CertificateResponse

		// Password echoes the password for the private key sent in the request.
		Password *string `json:"password"`
	}

	// UpdateCertificateResponse is the response type for UpdateCertificate, which has the same shape as the
	// CreateCertificate response.
	UpdateCertificateResponse = CreateCertificateResponse
)

// Validate validates CreateCertificateRequest.
func (r CreateCertificateRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body": validation.Validate(r.Body),
	})
}

// Validate validates CreateCertificateBody.
func (r CreateCertificateBody) Validate() error {
	errs := validation.Errors{
		"CertType": validation.Validate(r.CertType, validation.Required,
			validation.In(CertTypeAppInt, CertTypeAgentInt, CertTypeInternalInt, CertTypeUserInt, CertTypeAppSSCInt, CertTypeCAInt)),
	}
	switch r.CertType {
	case CertTypeAppSSCInt:
		errs["HostName"] = validation.Validate(r.HostName, validation.Required)
	case CertTypeAppInt:
		errs["Name"] = validation.Validate(r.Name, validation.Required)
		errs["Cert"] = validation.Validate(r.Cert, validation.Required)
		errs["PrivateKey"] = validation.Validate(r.PrivateKey, validation.Required)
	case CertTypeAgentInt, CertTypeInternalInt, CertTypeUserInt, CertTypeCAInt:
		errs["Name"] = validation.Validate(r.Name, validation.Required)
		errs["Cert"] = validation.Validate(r.Cert, validation.Required)
	}
	return errs.Filter()
}

// Validate validates GetCertificateRequest.
func (r GetCertificateRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"CertUUIDURL": validation.Validate(r.CertUUIDURL, validation.Required),
	})
}

// Validate validates ListCertificatesRequest.
func (r ListCertificatesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Limit":  validation.Validate(r.Limit, validation.Required, validation.Min(int64(1))),
		"Offset": validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates ListThinCertificatesRequest.
func (r ListThinCertificatesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Limit":  validation.Validate(r.Limit, validation.Required, validation.Min(int64(1))),
		"Offset": validation.Validate(r.Offset, validation.Min(int64(0))),
	})
}

// Validate validates DeleteCertificateRequest.
func (r DeleteCertificateRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"CertUUIDURL": validation.Validate(r.CertUUIDURL, validation.Required),
	})
}

// Validate validates UpdateCertificateRequest.
func (r UpdateCertificateRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"CertUUIDURL": validation.Validate(r.CertUUIDURL, validation.Required),
		"Body":        validation.Validate(r.Body),
	})
}

// Validate validates UpdateCertificateBody.
func (r UpdateCertificateBody) Validate() error {
	errs := validation.Errors{
		"CertType": validation.Validate(r.CertType, validation.Required,
			validation.In(CertTypeAppInt, CertTypeAgentInt, CertTypeInternalInt, CertTypeUserInt, CertTypeAppSSCInt, CertTypeCAInt)),
	}
	switch r.CertType {
	case CertTypeAppInt:
		errs["Name"] = validation.Validate(r.Name, validation.Required)
		errs["Cert"] = validation.Validate(r.Cert, validation.Required)
		errs["PrivateKey"] = validation.Validate(r.PrivateKey, validation.Required)
	case CertTypeAgentInt, CertTypeInternalInt, CertTypeUserInt, CertTypeAppSSCInt, CertTypeCAInt:
		errs["Name"] = validation.Validate(r.Name, validation.Required)
		errs["Cert"] = validation.Validate(r.Cert, validation.Required)
	}
	return errs.Filter()
}

// Validate validates DeployCertificateRequest.
func (r DeployCertificateRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"CertUUIDURL": validation.Validate(r.CertUUIDURL, validation.Required),
	})
}

// CreateCertificate creates a certificate.
func (e *eaa) CreateCertificate(ctx context.Context, params CreateCertificateRequest) (*CreateCertificateResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("CreateCertificate")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateCertificate, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/certificates").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrCreateCertificate, err)
	}

	var result CreateCertificateResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateCertificate, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrCreateCertificate, e.Error(resp))
	}
	return &result, nil
}

// ListCertificates retrieves all certificates.
func (e *eaa) ListCertificates(ctx context.Context, params ListCertificatesRequest) (*ListCertificatesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListCertificates")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListCertificates, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/certificates").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("cert_type", strconv.FormatInt(params.CertType, 10), params.CertType != 0).
		AddQueryParamIf("search", params.Search, params.Search != "").
		AddQueryParam("limit", strconv.FormatInt(params.Limit, 10)).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset != 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListCertificates, err)
	}

	var result ListCertificatesResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListCertificates, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListCertificates, e.Error(resp))
	}

	return &result, nil
}

// ListThinCertificates retrieves all certificates (thin list).
func (e *eaa) ListThinCertificates(ctx context.Context, params ListThinCertificatesRequest) (*ListThinCertificatesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListThinCertificates")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListThinCertificates, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/certificates/thin").
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("cert_type", strconv.FormatInt(params.CertType, 10), params.CertType != 0).
		AddQueryParamIf("search", params.Search, params.Search != "").
		AddQueryParam("limit", strconv.FormatInt(params.Limit, 10)).
		AddQueryParamIf("offset", strconv.FormatInt(params.Offset, 10), params.Offset != 0).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListThinCertificates, err)
	}

	var result ListThinCertificatesResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListThinCertificates, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListThinCertificates, e.Error(resp))
	}

	return &result, nil
}

// GetCertificate retrieves a certificate by UUID.
func (e *eaa) GetCertificate(ctx context.Context, params GetCertificateRequest) (*GetCertificateResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("GetCertificate", "CertUUIDURL", params.CertUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetCertificate, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/certificates/%s", params.CertUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		AddQueryParamIf("expand", "true", params.Expand).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetCertificate, err)
	}

	var certResponse CertificateResponse
	resp, err := e.Exec(req, &certResponse)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetCertificate, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetCertificate, e.Error(resp))
	}

	return &certResponse, nil
}

// DeleteCertificate deletes a certificate by UUID.
func (e *eaa) DeleteCertificate(ctx context.Context, params DeleteCertificateRequest) error {
	logger := e.Log(ctx)
	logger.Debug("DeleteCertificate", "CertUUIDURL", params.CertUUIDURL)

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeleteCertificate, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, "/crux/v1/mgmt-pop/certificates/%s", params.CertUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeleteCertificate, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeleteCertificate, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrDeleteCertificate, e.Error(resp))
	}
	return nil
}

// UpdateCertificate updates a certificate by UUID.
func (e *eaa) UpdateCertificate(ctx context.Context, params UpdateCertificateRequest) (*UpdateCertificateResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("UpdateCertificate", "CertUUIDURL", params.CertUUIDURL)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateCertificate, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/crux/v1/mgmt-pop/certificates/%s", params.CertUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(params.Body).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrUpdateCertificate, err)
	}

	var result UpdateCertificateResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateCertificate, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateCertificate, e.Error(resp))
	}
	return &result, nil
}

// DeployCertificate deploys a certificate.
func (e *eaa) DeployCertificate(ctx context.Context, params DeployCertificateRequest) error {
	logger := e.Log(ctx)
	logger.Debug("DeployCertificate", "CertUUIDURL", params.CertUUIDURL)

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeployCertificate, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/mgmt-pop/certificates/%s/deploy", params.CertUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		WithBody(struct{}{}).
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeployCertificate, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeployCertificate, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %w", ErrDeployCertificate, e.Error(resp))
	}
	return nil
}
