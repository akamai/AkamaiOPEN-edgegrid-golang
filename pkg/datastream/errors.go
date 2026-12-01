package datastream

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/errs"
)

type (
	// Error is a ds error interface
	Error struct {
		Type       string          `json:"type"`
		Title      string          `json:"title"`
		Detail     string          `json:"detail"`
		Instance   string          `json:"instance"`
		StatusCode int             `json:"statusCode"`
		Errors     []RequestErrors `json:"errors"`
	}

	// RequestErrors is an optional errors array that lists potentially more than one problem detected in the request
	RequestErrors struct {
		Type     string `json:"type"`
		Title    string `json:"title"`
		Instance string `json:"instance,omitempty"`
		Detail   string `json:"detail"`
	}
)

var (
	// ErrGetProperties is returned when GetProperties fails
	ErrGetProperties = errors.New("list properties")

	// ErrGetDatasetFields is returned when GetDatasetFields fails
	ErrGetDatasetFields = errors.New("list data set fields")

	// ErrGetAppSecConfigs is returned when GetAppSecConfigs fails
	ErrGetAppSecConfigs = errors.New("list appsec configs")

	// ErrListAnswerXServiceIDs is returned when ListAnswerXServiceIDs fails
	ErrListAnswerXServiceIDs = errors.New("list answerx service ids")

	// ErrCreateStream represents an error when stream creation fails
	ErrCreateStream = errors.New("creating stream")

	// ErrGetStream represents error when fetching stream fails
	ErrGetStream = errors.New("fetching stream information")

	// ErrUpdateStream represents error when updating stream fails
	ErrUpdateStream = errors.New("updating stream")

	// ErrDeleteStream represents error when deleting stream fails
	ErrDeleteStream = errors.New("deleting stream")

	// ErrListStreams represents error when listing streams fails
	ErrListStreams = errors.New("listing streams")

	// ErrActivateStream is returned when ActivateStream fails
	ErrActivateStream = errors.New("activate stream")

	// ErrDeactivateStream is returned when DeactivateStream fails
	ErrDeactivateStream = errors.New("deactivate stream")

	// ErrGetActivationHistory is returned when GetActivationHistory fails
	ErrGetActivationHistory = errors.New("view activation history")

	// ErrNotFound is returned when the stream doesn't exist. It matches the 404 error and the 400 error that the API
	// returns for a stream that doesn't exist or has been deleted, but only from the operations on an existing stream:
	// GetStream, UpdateStream, DeleteStream, ActivateStream, DeactivateStream, and GetActivationHistory. It doesn't
	// match the errors of other operations, such as CreateStream or ListStreams, where a 404 means another missing
	// resource.
	ErrNotFound = errors.New("stream not found")

	// ErrDeliveryManagerStream is returned when the API rejects a request for a stream that has Delivery Manager
	// configurations, which only the DataStream V4 API in the `pkg/datastream/v4` package serves. It matches the 400
	// error whose details all say that the stream contains delivery manager configurations.
	ErrDeliveryManagerStream = errors.New("stream requires the DataStream V4 API")

	// ErrServerError matches the errors with a 5xx status code, which tell that the API failed to handle a request
	// that might have been correct.
	ErrServerError = errors.New("server error")

	// ErrForbidden matches the errors with a 403 status code, which tell that the client isn't allowed to access the
	// requested resource, for example a log type without the grant for it, whatever the type of the problem.
	ErrForbidden = errors.New("forbidden")
)

// deliveryManagerStreamDetail is the detail of the error that the API returns for a stream with Delivery Manager
// configurations.
const deliveryManagerStreamDetail = "The selected stream contains delivery manager configurations. Please use the V4 API to manage your streams."

// Error parses an error from the response
func (d *ds) Error(r *http.Response) error {
	var e Error

	var body []byte

	body, err := io.ReadAll(r.Body)
	if err != nil {
		d.Log(r.Request.Context()).Errorf("reading error response body: %s", err)
		e.StatusCode = r.StatusCode
		e.Title = "Failed to read error body"
		e.Detail = err.Error()
		return &e
	}

	if err := json.Unmarshal(body, &e); err != nil {
		d.Log(r.Request.Context()).Errorf("could not unmarshal API error: %s", err)
		e = Error{}
		e.Title = "Failed to unmarshal error body. DataStream2 API failed. Check details for more information."
		e.Detail = errs.UnescapeContent(string(body))
	}

	e.StatusCode = r.StatusCode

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

func (e *Error) Error() string {
	msg, err := json.MarshalIndent(e, "", "\t")
	if err != nil {
		return fmt.Sprintf("error marshaling API error: %s", err)
	}
	return fmt.Sprintf("API error: \n%s", msg)
}

// Is handles error comparisons
func (e *Error) Is(target error) bool {
	switch target {
	case ErrDeliveryManagerStream:
		return e.isDeliveryManagerStream()
	case ErrServerError:
		return e.StatusCode >= http.StatusInternalServerError && e.StatusCode <= 599
	case ErrForbidden:
		return e.StatusCode == http.StatusForbidden
	}

	var t *Error
	if !errors.As(target, &t) {
		return false
	}

	if e == t {
		return true
	}

	if e.StatusCode != t.StatusCode {
		return false
	}

	return e.Error() == t.Error()
}

// isDeliveryManagerStream reports the rejection of a stream with Delivery Manager configurations. Every detail of the
// error must be that rejection, so that an error that also reports another problem doesn't match.
func (e *Error) isDeliveryManagerStream() bool {
	if e.StatusCode != http.StatusBadRequest || e.Type != "bad-request" {
		return false
	}
	matches := func(detail string) bool {
		return strings.EqualFold(strings.TrimSpace(detail), deliveryManagerStreamDetail)
	}
	matched := matches(e.Detail)
	if e.Detail != "" && !matched {
		return false
	}
	for _, problem := range e.Errors {
		if !matches(problem.Detail) {
			return false
		}
		matched = true
	}
	return matched
}

var missingStreamDetail = regexp.MustCompile(`(?i)^\s*(?:the\s+)?stream(?:\s*\([^)\r\n]*\))?\s+(?:does not exist|(?:is\s+)?already deleted)\b`)

// isNotFound reports a missing stream, including the API's structured 400 response.
func (e *Error) isNotFound() bool {
	if e.StatusCode == http.StatusNotFound {
		return true
	}
	if e.StatusCode != http.StatusBadRequest || e.Type != "bad-request" {
		return false
	}
	if missingStreamDetail.MatchString(e.Detail) {
		return true
	}
	for _, problem := range e.Errors {
		if (problem.Type == "" || problem.Type == "bad-request") && missingStreamDetail.MatchString(problem.Detail) {
			return true
		}
	}
	return false
}
