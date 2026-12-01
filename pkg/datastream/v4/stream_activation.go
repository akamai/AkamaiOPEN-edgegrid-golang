package v4

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

type (
	// ActivateStreamRequest contains parameters for ActivateStream.
	ActivateStreamRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64
	}

	// DeactivateStreamRequest contains parameters for DeactivateStream.
	DeactivateStreamRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64
	}

	// ListActivationHistoryRequest contains parameters for ListActivationHistory.
	ListActivationHistoryRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64
	}

	// ListActivationHistoryResponse contains the activation history of a stream.
	ListActivationHistoryResponse struct {
		// Activations are the activation and deactivation requests of the stream.
		Activations []ActivationHistoryEntry `json:"data"`
	}

	// ActivationHistoryEntry is an activation or deactivation request of a stream.
	ActivationHistoryEntry struct {
		// ActivationID is the ID of the request.
		ActivationID *string `json:"activationId"`

		// StreamID is the ID of the stream.
		StreamID *int64 `json:"streamId"`

		// Version is the version of the stream the request applies to.
		Version *int64 `json:"version"`

		// Action is the requested action, e.g. `activate` or `deactivate`.
		Action *string `json:"action"`

		// Status is the status of the request, e.g. `pending`, `succeeded`, or `failed`.
		Status *string `json:"status"`

		// RequestedBy is the user who made the request.
		RequestedBy *string `json:"requestedBy"`

		// RequestedAt is when the request was made.
		RequestedAt *time.Time `json:"requestedAt"`

		// CompletedAt is when the request completed.
		CompletedAt *time.Time `json:"completedAt"`

		// Notes are notes about the request.
		Notes *string `json:"notes"`
	}
)

// Validate validates ActivateStreamRequest.
func (r ActivateStreamRequest) Validate() error {
	return validateStreamID(r.StreamID)
}

// Validate validates DeactivateStreamRequest.
func (r DeactivateStreamRequest) Validate() error {
	return validateStreamID(r.StreamID)
}

// Validate validates ListActivationHistoryRequest.
func (r ListActivationHistoryRequest) Validate() error {
	return validateStreamID(r.StreamID)
}

func (d *ds) ActivateStream(ctx context.Context, params ActivateStreamRequest) error {
	logger := d.Log(ctx)
	logger.Debug("ActivateStream")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrActivateStream, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, basePath+"/streams/%d/activate", params.StreamID).Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrActivateStream, err)
	}

	resp, err := d.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrActivateStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %w", ErrActivateStream, d.streamError(resp))
	}

	return nil
}

func (d *ds) DeactivateStream(ctx context.Context, params DeactivateStreamRequest) error {
	logger := d.Log(ctx)
	logger.Debug("DeactivateStream")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeactivateStream, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, basePath+"/streams/%d/deactivate", params.StreamID).Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeactivateStream, err)
	}

	resp, err := d.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeactivateStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %w", ErrDeactivateStream, d.streamError(resp))
	}

	return nil
}

func (d *ds) ListActivationHistory(ctx context.Context, params ListActivationHistoryRequest) (*ListActivationHistoryResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("ListActivationHistory")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListActivationHistory, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, basePath+"/streams/%d/activation-history", params.StreamID).Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListActivationHistory, err)
	}

	var result ListActivationHistoryResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListActivationHistory, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListActivationHistory, d.streamError(resp))
	}

	return &result, nil
}
