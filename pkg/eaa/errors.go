package eaa

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/errs"
)

// decoupleCertAppFeatureKey is the tenant feature that certificate deployment requires.
// The API names it in the error returned when the feature is not enabled.
const decoupleCertAppFeatureKey = "DecoupleCertAppFeatureKey"

var (
	// ErrNotFound is returned when the requested EAA object does not exist.
	ErrNotFound = errors.New("not found")

	// ErrGetConnector is returned when getting a single connector fails.
	ErrGetConnector = errors.New("get connector failed")

	// ErrListConnectors is returned when listing connectors fails.
	ErrListConnectors = errors.New("list connectors failed")

	// ErrListAppAgents is returned when listing app agents fails.
	ErrListAppAgents = errors.New("list app agents failed")

	// ErrListAccessControlRules is returned when listing access control rules fails.
	ErrListAccessControlRules = errors.New("list access control rules failed")

	// ErrCreateConnector is returned when creating a connector fails.
	ErrCreateConnector = errors.New("create connector failed")

	// ErrUpdateConnector is returned when updating a connector fails.
	ErrUpdateConnector = errors.New("update connector failed")

	// ErrDeleteConnector is returned when deleting a connector fails.
	ErrDeleteConnector = errors.New("delete connector failed")

	// ErrApproveConnector is returned when approving a connector fails.
	ErrApproveConnector = errors.New("approve connector failed")

	// ErrStructValidation indicates that struct validation failed.
	ErrStructValidation = errors.New("struct validation")

	// ErrCreateApplication is returned when creating an application fails.
	ErrCreateApplication = errors.New("create application failed")

	// ErrUpdateApplication is returned when updating an application fails.
	ErrUpdateApplication = errors.New("update application failed")

	// ErrUpdateG2O is returned when updating G2O for an application fails.
	ErrUpdateG2O = errors.New("update G2O failed")

	// ErrUpdateEdgeAuthentication is returned when updating edge authentication for an application fails.
	ErrUpdateEdgeAuthentication = errors.New("update edge authentication failed")

	// ErrDeleteApplication is returned when deleting an application fails.
	ErrDeleteApplication = errors.New("delete application failed")

	// ErrGetApplication is returned when getting an application fails.
	ErrGetApplication = errors.New("get application failed")

	// ErrListApplications is returned when listing applications fails.
	ErrListApplications = errors.New("list applications failed")

	// ErrAssignAppIDP is returned when assigning an IDP to an application fails.
	ErrAssignAppIDP = errors.New("assign app IDP failed")

	// ErrBulkUnAssignAppIDP is returned when unassigning IDPs from an application fails.
	ErrBulkUnAssignAppIDP = errors.New("bulk unassign app IDP failed")

	// ErrAssignDirectoryFailure is returned when assigning directory to the app fails.
	ErrAssignDirectoryFailure = errors.New("assigning directory to the app failed")

	// ErrDeployApplication is returned when deploying an application fails.
	ErrDeployApplication = errors.New("deploy application failed")

	// ErrRevokeApplication is returned when revoking an application from deployment fails.
	ErrRevokeApplication = errors.New("revoke application failed")

	// ErrAssignGroupFailure is returned when assigning groups to the app fails.
	ErrAssignGroupFailure = errors.New("assigning groups to the app failed")

	// ErrListIDPs is returned when listing IDPs fails.
	ErrListIDPs = errors.New("list idps failed")

	// ErrListIDPDirectories is returned when listing IDP directories fails.
	ErrListIDPDirectories = errors.New("list idp directories failed")

	// ErrGetAppServices indicates that retrieving app services failed.
	ErrGetAppServices = errors.New("get app services failed")

	// ErrModifyRule is returned when modifying a rule fails.
	ErrModifyRule = errors.New("modify rule failed")

	// ErrCreateAccessRule is returned when creating an access rule failed.
	ErrCreateAccessRule = errors.New("create access rule failed")

	// ErrModifyAccessRule is returned when modifying an access rule failed.
	ErrModifyAccessRule = errors.New("modify access rule failed")

	// ErrDeleteAccessRule is returned when deleting an access rule failed.
	ErrDeleteAccessRule = errors.New("delete access rule failed")

	// ErrGetAppIDPMembership is returned when getting app IDP membership fails.
	ErrGetAppIDPMembership = errors.New("unable to get app idp membership")

	// ErrGetAppDirectoryMembership is returned when getting app directory membership fails.
	ErrGetAppDirectoryMembership = errors.New("unable to get app directory membership")

	// ErrGetAppGroupMembership is returned when getting app group membership fails.
	ErrGetAppGroupMembership = errors.New("unable to get app group membership")

	// ErrGetAppBundles is returned when getting app bundles fails.
	ErrGetAppBundles = errors.New("get app bundles failed")

	// ErrListAppCategories is returned when listing app categories fails.
	ErrListAppCategories = errors.New("list app categories failed")

	// ErrListCertificates is returned when listing certificates fails.
	ErrListCertificates = errors.New("list certificates failed")

	// ErrListThinCertificates is returned when listing thin certificates fails.
	ErrListThinCertificates = errors.New("list thin certificates failed")

	// ErrGetCertificate is returned when getting a certificate fails.
	ErrGetCertificate = errors.New("get certificate failed")

	// ErrCreateCertificate is returned when creating a certificate failed.
	ErrCreateCertificate = errors.New("create certificate failed")

	// ErrDeleteCertificate is returned when deleting a certificate failed.
	ErrDeleteCertificate = errors.New("delete certificate failed")

	// ErrUpdateCertificate is returned when updating a certificate failed.
	ErrUpdateCertificate = errors.New("update certificate failed")

	// ErrDeployCertificate is returned when deploying a certificate failed.
	ErrDeployCertificate = errors.New("deploy certificate failed")

	// ErrCertDeploymentNotEnabled is returned when DecoupleCertAppFeatureKey is disabled.
	ErrCertDeploymentNotEnabled = errors.New("certificate deployment not enabled for tenant")

	// ErrGetPops is returned when getting POPs fails.
	ErrGetPops = errors.New("get pops failed")

	// ErrCreateRegistrationToken is returned when creating a registration token fails.
	ErrCreateRegistrationToken = errors.New("create registration token failed")

	// ErrGetRegistrationTokens is returned when getting registration tokens fails.
	ErrGetRegistrationTokens = errors.New("get registration tokens failed")

	// ErrDeleteRegistrationToken is returned when deleting a registration token fails.
	ErrDeleteRegistrationToken = errors.New("delete registration token failed")

	// ErrAssignAgents is returned when assigning agents fails.
	ErrAssignAgents = errors.New("assign agents failed")

	// ErrUnAssignAgents is returned when unassigning agents fails.
	ErrUnAssignAgents = errors.New("unassign agents failed")
)

type (
	// Error is an EAA error response structure.
	Error struct {

		// Type is the error type identifier.
		Type string `json:"type"`

		// Title is the error title.
		Title string `json:"title"`

		// Detail is the error detail message.
		Detail string `json:"detail"`

		// Instance is the error instance identifier.
		Instance string `json:"instance"`

		// ProblemID is the problem identifier.
		ProblemID string `json:"problemId"`

		// StatusCode is the HTTP status code.
		StatusCode int `json:"-"`
	}
)

func (e *eaa) Error(r *http.Response) error {
	var errResp Error

	body, err := io.ReadAll(r.Body)
	if err != nil {
		e.Log(r.Request.Context()).Errorf("reading error response body: %s", err)
		errResp.StatusCode = r.StatusCode
		errResp.Title = "Failed to read error body"
		errResp.Detail = err.Error()
		return &errResp
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		e.Log(r.Request.Context()).Errorf("could not unmarshal API error: %s", err)
		errResp.Title = "Failed to unmarshal error body. EAA API failed. Check details for more information."
		errResp.Detail = errs.UnescapeContent(string(body))
	} else if errResp.Detail == "" {
		// Some endpoints, such as certificate deployment, return {"message": "..."} instead of a problem detail.
		var msgResp struct {
			Message string `json:"message"`
		}
		if err := json.Unmarshal(body, &msgResp); err == nil {
			errResp.Detail = msgResp.Message
		}
	}

	errResp.StatusCode = r.StatusCode

	return &errResp
}

// Error returns a string formatted using a given title, type, and detail information.
func (e *Error) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("Title: %s; Type: %s; Detail: %s", e.Title, e.Type, e.Detail)
	}
	return fmt.Sprintf("Title: %s; Type: %s", e.Title, e.Type)
}

// Is handles error comparisons.
func (e *Error) Is(target error) bool {
	if errors.Is(target, ErrNotFound) {
		return e.StatusCode == http.StatusNotFound
	}
	if errors.Is(target, ErrCertDeploymentNotEnabled) {
		return e.StatusCode == http.StatusForbidden && strings.Contains(e.Detail, decoupleCertAppFeatureKey)
	}

	var t *Error
	if !errors.As(target, &t) {
		return false
	}

	if t.Type == "" && t.Title == "" && t.StatusCode == 0 {
		return false
	}

	ignoreType := t.Type == ""
	ignoreStatusCode := t.StatusCode == 0
	ignoreTitle := t.Title == ""
	matchType := t.Type == e.Type
	matchStatusCode := t.StatusCode == e.StatusCode
	matchTitle := t.Title == e.Title

	return (matchType || ignoreType) &&
		(matchStatusCode || ignoreStatusCode) &&
		(matchTitle || ignoreTitle)
}
