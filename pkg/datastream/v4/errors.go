package v4

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/errs"
)

var (
	// ErrStructValidation is returned when given struct validation failed.
	ErrStructValidation = errors.New("struct validation")

	// ErrListStreams is returned when ListStreams fails.
	ErrListStreams = errors.New("list streams")

	// ErrCreateStream is returned when CreateStream fails.
	ErrCreateStream = errors.New("create stream")

	// ErrGetStream is returned when GetStream fails.
	ErrGetStream = errors.New("get stream")

	// ErrReplaceStream is returned when ReplaceStream fails.
	ErrReplaceStream = errors.New("replace stream")

	// ErrPatchStream is returned when PatchStream fails.
	ErrPatchStream = errors.New("patch stream")

	// ErrDeleteStream is returned when DeleteStream fails.
	ErrDeleteStream = errors.New("delete stream")

	// ErrActivateStream is returned when ActivateStream fails.
	ErrActivateStream = errors.New("activate stream")

	// ErrDeactivateStream is returned when DeactivateStream fails.
	ErrDeactivateStream = errors.New("deactivate stream")

	// ErrListActivationHistory is returned when ListActivationHistory fails.
	ErrListActivationHistory = errors.New("list activation history")

	// ErrListFields is returned when ListFields fails.
	ErrListFields = errors.New("list fields")
)

const (
	// Error types used to classify API responses.
	errorTypeBadRequest = "bad-request"
	errorTypeForbidden  = "forbidden"
)

var (
	// ErrBadRequest is returned when the API rejects a request as invalid, e.g. an unrecognized field or a value
	// that fails validation.
	ErrBadRequest = errors.New("bad request")

	// ErrForbidden is returned when the client is authenticated but not authorized to access DataStream for the
	// account, group, or stream.
	ErrForbidden = errors.New("forbidden request")

	// ErrNotFound matches HTTP 404 and the structured HTTP 400 bad-request errors for a stream that doesn't
	// exist or has been deleted, but only from the operations on an existing stream: GetStream, ReplaceStream,
	// PatchStream, DeleteStream, ActivateStream, DeactivateStream, and ListActivationHistory. It doesn't match the
	// errors of other operations, such as CreateStream, ListStreams, or ListFields, where a 404 means another missing
	// resource.
	ErrNotFound = errors.New("stream not found")

	// ErrServiceUnavailable is returned when the operation isn't available on this host. The API returns it for
	// every operation while DataStream V4 isn't enabled on the host. It matches every HTTP 503 response, including
	// one from a gateway with an empty or non-JSON body.
	ErrServiceUnavailable = errors.New("service unavailable")
)

// Error is a DataStream V4 API error. The API returns errors as RFC 7807 problem details.
type Error struct {
	// Type is a URI reference that identifies the error type.
	Type string `json:"type"`

	// Title is a short, human-readable summary of the error type.
	Title string `json:"title"`

	// Instance is a URI reference that identifies the specific occurrence of the error.
	Instance string `json:"instance"`

	// Status is the HTTP status code of the response. Entries of Errors don't have it.
	Status int `json:"status"`

	// Detail is a human-readable explanation specific to this occurrence of the error. The API usually returns
	// it in the entries of Errors.
	Detail string `json:"detail"`

	// ProblemID identifies the error occurrence for support purposes.
	ProblemID string `json:"problemId"`

	// Errors lists the individual problems when the API detects more than one.
	Errors []Error `json:"errors"`
}

// Error parses an error from the response.
func (d *ds) Error(r *http.Response) error {
	var e Error

	body, err := io.ReadAll(r.Body)
	if err != nil {
		d.Log(r.Request.Context()).Errorf("reading error response body: %s", err)
		e.Status = r.StatusCode
		e.Title = "Failed to read error body"
		e.Detail = err.Error()
		return fmt.Errorf("%w: %w", &e, err)
	}

	if err := json.Unmarshal(body, &e); err != nil {
		d.Log(r.Request.Context()).Errorf("could not unmarshal API error: %s", err)
		e = Error{}
		e.Title = "Failed to unmarshal error body. DataStream API failed. Check details for more information."
		e.Detail = errs.UnescapeContent(string(body))
	}

	e.Status = r.StatusCode

	return &e
}

// streamError parses an error from the response of an operation on an existing stream. Only these errors match
// ErrNotFound, because a 404 from another operation means another missing resource, not a missing stream.
func (d *ds) streamError(r *http.Response) error {
	return &streamOperationError{err: d.Error(r)}
}

// streamOperationError is the API error of an operation on an existing stream. It matches ErrNotFound when the
// stream doesn't exist, and otherwise behaves as the error it wraps.
type streamOperationError struct {
	err error
}

func (e *streamOperationError) Error() string { return e.err.Error() }

func (e *streamOperationError) Unwrap() error { return e.err }

func (e *streamOperationError) Is(target error) bool {
	if target != ErrNotFound {
		return false
	}
	var apiErr *Error
	return errors.As(e.err, &apiErr) && apiErr.isNotFound()
}

// Error returns the string representation of the error.
func (e *Error) Error() string {
	msg, err := json.MarshalIndent(e, "", "\t")
	if err != nil {
		return fmt.Sprintf("error marshaling API error: %s", err)
	}
	return fmt.Sprintf("API error: \n%s", msg)
}

// Is handles error comparisons. ErrServiceUnavailable matches every HTTP 503 response. ErrBadRequest and ErrForbidden
// match the HTTP status and error type. Other targets are compared as *Error, ignoring their empty fields, so a target
// with only Status set matches every error with that status. Set fields, including the nested errors, must all match.
// ErrNotFound is matched by the errors of the operations on an existing stream, not by Error itself.
func (e *Error) Is(target error) bool {
	switch target {
	case ErrBadRequest:
		return e.Status == http.StatusBadRequest && e.Type == errorTypeBadRequest
	case ErrForbidden:
		return e.Status == http.StatusForbidden && e.Type == errorTypeForbidden
	case ErrServiceUnavailable:
		return e.Status == http.StatusServiceUnavailable
	}

	var t *Error
	if !errors.As(target, &t) || t == nil {
		return false
	}

	if len(t.Errors) > 0 {
		if len(t.Errors) != len(e.Errors) {
			return false
		}
		for i := range t.Errors {
			if !e.Errors[i].Is(&t.Errors[i]) {
				return false
			}
		}
	}
	return (t.Type == "" || t.Type == e.Type) &&
		(t.Status == 0 || t.Status == e.Status) &&
		(t.Title == "" || t.Title == e.Title) &&
		(t.Instance == "" || t.Instance == e.Instance) &&
		(t.Detail == "" || t.Detail == e.Detail) &&
		(t.ProblemID == "" || t.ProblemID == e.ProblemID)
}

var missingStreamDetail = regexp.MustCompile(`(?i)^\s*(?:the\s+)?stream(?:\s*\([^)\r\n]*\))?\s+(?:does not exist|(?:is\s+)?already deleted)\b`)

// isNotFound reports a missing stream, including the API's structured 400 response.
func (e *Error) isNotFound() bool {
	if e.Status == http.StatusNotFound {
		return true
	}
	if e.Status != http.StatusBadRequest || e.Type != errorTypeBadRequest {
		return false
	}
	if missingStreamDetail.MatchString(e.Detail) {
		return true
	}
	for _, problem := range e.Errors {
		if (problem.Type == "" || problem.Type == errorTypeBadRequest) && missingStreamDetail.MatchString(problem.Detail) {
			return true
		}
	}
	return false
}
