package eaa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// RegistrationToken represents a registration token for a connector pool.
	RegistrationToken struct {
		// UUIDURL is the unique URL identifier of the registration token.
		UUIDURL string `json:"uuid_url"`

		// Name is the human-readable name of the registration token.
		Name string `json:"name"`

		// MaxUse is the maximum number of times the token can be used.
		MaxUse int64 `json:"max_use"`

		// ConnectorPool is the UUID of the connector pool associated with this token.
		ConnectorPool string `json:"connector_pool"`

		// Agents is the list of agent identifiers associated with this token.
		Agents []string `json:"agents"`

		// ExpiresAt is the timestamp at which the token expires.
		ExpiresAt time.Time `json:"expires_at"`

		// ImageURL is the URL of the QR code or embedded image for the token.
		ImageURL string `json:"image_url"`

		// Token is the raw token string value.
		Token string `json:"token"`

		// UsedCount is the number of times the token has already been used.
		UsedCount int64 `json:"used_count"`

		// TokenSuffix is the suffix portion of the token string.
		TokenSuffix string `json:"token_suffix"`

		// ModifiedAt is the timestamp of the last modification to the token.
		ModifiedAt time.Time `json:"modified_at"`

		// GenerateEmbeddedImg indicates whether an embedded QR image should be generated.
		GenerateEmbeddedImg bool `json:"generate_embedded_img"`
	}

	// ListRegistrationTokensRequest contains request parameters for ListRegistrationTokens.
	ListRegistrationTokensRequest struct {
		// ConnectorPoolUUID is the UUID of the connector pool whose tokens are listed.
		ConnectorPoolUUID string

		// ContractID is the optional contract identifier used to scope the request.
		ContractID string
	}

	// ListRegistrationTokensResponse represents the API response for registration tokens.
	ListRegistrationTokensResponse struct {
		// Meta contains pagination metadata for the response.
		Meta PaginationMeta `json:"meta"`

		// Tokens is the list of registration tokens returned by the API.
		Tokens []RegistrationToken `json:"objects"`
	}

	// CreateRegistrationTokenRequest represents the request to create a registration token.
	CreateRegistrationTokenRequest struct {
		// Name is the human-readable name for the new registration token.
		Name string `json:"name"`

		// MaxUse is the maximum number of times the token may be used.
		MaxUse int64 `json:"max_use"`

		// ExpiresAt is the timestamp at which the new token will expire.
		ExpiresAt time.Time `json:"expires_at"`

		// ConnectorPool is the UUID of the connector pool to associate with the token.
		ConnectorPool string `json:"connector_pool"`

		// GenerateEmbeddedImg indicates whether an embedded QR image should be generated for the token.
		GenerateEmbeddedImg bool `json:"generate_embedded_img"`
	}

	// DeleteRegistrationTokenByUUIDRequest contains request parameters for DeleteRegistrationTokenByUUID.
	DeleteRegistrationTokenByUUIDRequest struct {
		// TokenUUID is the UUID of the registration token to delete.
		TokenUUID string

		// ContractID is the optional contract identifier used to scope the request.
		ContractID string
	}

	// CreateRegistrationTokenResponse is the response type for CreateRegistrationToken.
	CreateRegistrationTokenResponse = RegistrationToken
)

// Validate validates ListRegistrationTokensRequest.
func (r ListRegistrationTokensRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"ConnectorPoolUUID": validation.Validate(r.ConnectorPoolUUID, validation.Required),
	})
}

// Validate validates CreateRegistrationTokenRequest.
func (r CreateRegistrationTokenRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Name":          validation.Validate(r.Name, validation.Required),
		"ConnectorPool": validation.Validate(r.ConnectorPool, validation.Required),
		"ExpiresAt": validation.Validate(r.ExpiresAt, validation.By(func(value any) error {
			expiresAt, ok := value.(time.Time)
			if !ok || expiresAt.IsZero() {
				return errors.New("cannot be blank")
			}
			return nil
		})),
	})
}

// Validate validates DeleteRegistrationTokenByUUIDRequest.
func (r DeleteRegistrationTokenByUUIDRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"TokenUUID": validation.Validate(r.TokenUUID, validation.Required),
	})
}

// ListRegistrationTokens retrieves all registration tokens for a connector pool.
func (e *eaa) ListRegistrationTokens(ctx context.Context, params ListRegistrationTokensRequest) (*ListRegistrationTokensResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("ListRegistrationTokens", "ConnectorPoolUUID", params.ConnectorPoolUUID)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetRegistrationTokens, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/crux/v3/mgmt-pop/registrationtokens").
		AddQueryParam("connector_pool_id", params.ConnectorPoolUUID).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetRegistrationTokens, err)
	}

	var response ListRegistrationTokensResponse
	resp, err := e.Exec(req, &response)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetRegistrationTokens, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetRegistrationTokens, e.Error(resp))
	}
	return &response, nil
}

// CreateRegistrationToken creates a new registration token using the EAA interface.
func (e *eaa) CreateRegistrationToken(ctx context.Context, params CreateRegistrationTokenRequest) (*CreateRegistrationTokenResponse, error) {
	logger := e.Log(ctx)
	logger.Debug("CreateRegistrationToken", "Name", params.Name, "ConnectorPool", params.ConnectorPool)

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateRegistrationToken, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/crux/v1/zt/registration-token").WithBody(params).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrCreateRegistrationToken, err)
	}

	var result RegistrationToken
	resp, err := e.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateRegistrationToken, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("%w: %w", ErrCreateRegistrationToken, e.Error(resp))
	}

	return &result, nil
}

// DeleteRegistrationTokenByUUID deletes a registration token by UUID using the EAA interface.
func (e *eaa) DeleteRegistrationTokenByUUID(ctx context.Context, params DeleteRegistrationTokenByUUIDRequest) error {
	logger := e.Log(ctx)
	logger.Debug("DeleteRegistrationTokenByUUID", "TokenUUID", params.TokenUUID)

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeleteRegistrationToken, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, "/crux/v3/mgmt-pop/registrationtokens/%s", params.TokenUUID).
		AddQueryParamIf("contractId", params.ContractID, params.ContractID != "").
		Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeleteRegistrationToken, err)
	}

	resp, err := e.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeleteRegistrationToken, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrDeleteRegistrationToken, e.Error(resp))
	}
	return nil
}
