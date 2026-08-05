package edgeworkers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/errs"
)

type (
	// Error is an edgeworkers error implementation
	// For details on possible error types, refer to: https://techdocs.akamai.com/edgeworkers/reference/api-errors
	Error struct {
		Type             string     `json:"type,omitempty"`
		Title            string     `json:"title,omitempty"`
		Detail           string     `json:"detail,omitempty"`
		Instance         string     `json:"instance,omitempty"`
		Status           int        `json:"status,omitempty"`
		ErrorCode        string     `json:"errorCode,omitempty"`
		Method           string     `json:"method,omitempty"`
		ServerIP         string     `json:"serverIp,omitempty"`
		ClientIP         string     `json:"clientIp,omitempty"`
		RequestID        string     `json:"requestId,omitempty"`
		RequestTime      string     `json:"requestTime,omitempty"`
		AuthzRealm       string     `json:"authzRealm,omitempty"`
		AdditionalDetail Additional `json:"additionalDetail,omitempty"`
	}

	// Additional holds request_id for edgekv errors
	Additional struct {
		RequestID string `json:"requestId,omitempty"`
	}
)

const (
	errorCodeNotFound                   = "EKV_9000"
	errorCodeEnvironmentsAPINotEnabled  = "EW0601"
	errorCodeWorkspaceNameRequired      = "EW0602"
	errorCodeEnvironmentNameRequired    = "EW0603"
	errorCodeEnvironmentVersionRequired = "EW0604"
	errorCodeVersionIsBeingDeactivated  = "EW1031"
	errorCodeVersionAlreadyDeactivated  = "EW1032"

	errorDetailNamespaceNotFound     = "The requested namespace does not exist."
	errorDetailNoScheduledDeletePart = "No current scheduled delete"
)

var (
	// ErrNotFound is returned when edgeKV resource does not exist.
	ErrNotFound = errors.New("specified edgeKV resource does not exist")
	// ErrVersionBeingDeactivated is returned when edgeworkers version is currently being deactivated.
	ErrVersionBeingDeactivated = errors.New("version is being deactivated")
	// ErrVersionAlreadyDeactivated is returned when edgeworkers version is already deactivated.
	ErrVersionAlreadyDeactivated = errors.New("version is already deactivated")
	// ErrNamespaceNoScheduledDelete is returned when there is no current scheduled delete for an edgeKV resource
	// and an attempt is made to modify it.
	ErrNamespaceNoScheduledDelete = errors.New("no current scheduled delete for the specified edgeKV resource")
	// ErrNamespaceNotFound is returned when the requested edgeKV namespace does not exist.
	ErrNamespaceNotFound = errors.New("the requested edgeKV namespace does not exist")
	// ErrListEnvironments is returned when an error occurs on ListEnvironments operation.
	ErrListEnvironments = errors.New("list environments")
	// ErrListEdgeWorkerLocationsForEnvironment is returned when an error occurs on ListEdgeWorkerLocationsForEnvironment operation.
	ErrListEdgeWorkerLocationsForEnvironment = errors.New("list edgeworker locations for environment")
	// ErrEnvironmentsAPINotEnabled is returned when the Environments API is not enabled for the account.
	ErrEnvironmentsAPINotEnabled = errors.New("environments API is not enabled for this account")
	// ErrWorkspaceNameRequired is returned when the workspaceName query parameter is missing.
	ErrWorkspaceNameRequired = errors.New("workspaceName query parameter is required")
	// ErrEnvironmentNameRequired is returned when the environmentName query parameter is missing.
	ErrEnvironmentNameRequired = errors.New("environmentName query parameter is required")
	// ErrEnvironmentVersionRequired is returned when the environmentVersion query parameter is missing or not a valid unsigned integer.
	ErrEnvironmentVersionRequired = errors.New("environmentVersion query parameter is required and must be a valid unsigned integer")
)

// Error parses an error from the response
func (e *edgeworkers) Error(r *http.Response) error {
	var result Error
	var body []byte
	body, err := io.ReadAll(r.Body)
	if err != nil {
		e.Log(r.Request.Context()).Errorf("reading error response body: %s", err)
		result.Status = r.StatusCode
		result.Title = "Failed to read error body"
		result.Detail = err.Error()
		return &result
	}

	if err := json.Unmarshal(body, &result); err != nil {
		e.Log(r.Request.Context()).Errorf("could not unmarshal API error: %s", err)
		result.Title = "Failed to unmarshal error body. Edgeworkers API failed. Check details for more information."
		result.Detail = errs.UnescapeContent(string(body))
		result.Status = r.StatusCode
	}
	return &result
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
	if errors.Is(target, ErrNotFound) {
		return e.Status == http.StatusNotFound && e.ErrorCode == errorCodeNotFound
	}
	if errors.Is(target, ErrNamespaceNoScheduledDelete) {
		return e.Status == http.StatusBadRequest && e.ErrorCode == errorCodeNotFound && strings.Contains(e.Detail, errorDetailNoScheduledDeletePart)
	}
	if errors.Is(target, ErrNamespaceNotFound) {
		return e.Status == http.StatusBadRequest && e.ErrorCode == errorCodeNotFound && e.Detail == errorDetailNamespaceNotFound
	}
	if errors.Is(target, ErrVersionBeingDeactivated) {
		return e.ErrorCode == errorCodeVersionIsBeingDeactivated
	}
	if errors.Is(target, ErrVersionAlreadyDeactivated) {
		return e.ErrorCode == errorCodeVersionAlreadyDeactivated
	}
	if errors.Is(target, ErrEnvironmentsAPINotEnabled) {
		return e.ErrorCode == errorCodeEnvironmentsAPINotEnabled
	}
	if errors.Is(target, ErrWorkspaceNameRequired) {
		return e.ErrorCode == errorCodeWorkspaceNameRequired
	}
	if errors.Is(target, ErrEnvironmentNameRequired) {
		return e.ErrorCode == errorCodeEnvironmentNameRequired
	}
	if errors.Is(target, ErrEnvironmentVersionRequired) {
		return e.ErrorCode == errorCodeEnvironmentVersionRequired
	}

	var t *Error
	if !errors.As(target, &t) {
		return false
	}

	if e == t {
		return true
	}

	if e.Status != t.Status {
		return false
	}

	return e.Error() == t.Error()
}
