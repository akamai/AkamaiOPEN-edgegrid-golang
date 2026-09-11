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
	// GetTLSCipherSuitesResponse represents the API response for TLS cipher suites.
	GetTLSCipherSuitesResponse struct {

		// TLSCipherSuite is a map of cipher suite names to their configurations.
		TLSCipherSuite map[string]TLSCipherSuite `json:"tls_cipher_suite"`

		// TLSSuiteName is the name of the active TLS cipher suite.
		TLSSuiteName string `json:"tls_suite_name"`
	}

	// GetTLSCipherSuitesRequest contains request parameters for GetTLSCipherSuites.
	GetTLSCipherSuitesRequest struct {
		// AppUUIDURL is the UUID URL of the application.
		AppUUIDURL string

		// ContractID is the optional Akamai contract identifier scoping the request.
		ContractID string
	}
)

// Validate validates GetTLSCipherSuitesRequest.
func (r GetTLSCipherSuitesRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"AppUUIDURL": validation.Validate(r.AppUUIDURL, validation.Required),
	})
}

// GetTLSCipherSuites retrieves TLS cipher suites for a specific application.
func (e *eaa) GetTLSCipherSuites(ctx context.Context, params GetTLSCipherSuitesRequest) (*GetTLSCipherSuitesResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("GetTLSCipherSuites")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetTLSCipherSuites, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v1/mgmt-pop/apps/%s/tls-suite", params.AppUUIDURL).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetTLSCipherSuites, err)
	}

	var result GetTLSCipherSuitesResponse
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetTLSCipherSuites, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetTLSCipherSuites, e.Error(resp))
	}

	return &result, nil
}
