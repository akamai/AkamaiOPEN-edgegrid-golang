package eaa

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingReadCloser struct{}

func (failingReadCloser) Read(_ []byte) (int, error) {
	return 0, errors.New("read failed")
}

func (failingReadCloser) Close() error {
	return nil
}

func TestNewError(t *testing.T) {
	t.Parallel()
	sess, err := session.New()
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodGet, "/", nil)
	require.NoError(t, err)

	tests := map[string]struct {
		response *http.Response
		expected *Error
	}{
		"valid error response": {
			response: &http.Response{
				Status:     "Bad Request",
				StatusCode: http.StatusBadRequest,
				Body: io.NopCloser(strings.NewReader(`{
	"type": "bad-request",
	"title": "Bad Request",
	"detail": "invalid input",
	"instance": "instance-123",
	"problemId": "problem-456"
}`)),
				Request: req,
			},
			expected: &Error{
				Type:       "bad-request",
				Title:      "Bad Request",
				Detail:     "invalid input",
				Instance:   "instance-123",
				ProblemID:  "problem-456",
				StatusCode: http.StatusBadRequest,
			},
		},
		"invalid response body falls back to raw detail": {
			response: &http.Response{
				Status:     "Internal Server Error",
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(strings.NewReader(`test`)),
				Request:    req,
			},
			expected: &Error{
				Title:      "Failed to unmarshal error body. EAA API failed. Check details for more information.",
				Detail:     "test",
				StatusCode: http.StatusInternalServerError,
			},
		},
		"read body failure": {
			response: &http.Response{
				Status:     "Internal Server Error",
				StatusCode: http.StatusInternalServerError,
				Body:       failingReadCloser{},
				Request:    req,
			},
			expected: &Error{
				Title:      "Failed to read error body",
				Detail:     "read failed",
				StatusCode: http.StatusInternalServerError,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := Client(sess).(*eaa).Error(test.response)
			assert.Equal(t, test.expected, res)
		})
	}
}

func TestErrorString(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		err      *Error
		expected string
	}{
		"with detail": {
			err:      &Error{Title: "Bad Request", Type: "bad-request", Detail: "invalid input"},
			expected: "Title: Bad Request; Type: bad-request; Detail: invalid input",
		},
		"without detail": {
			err:      &Error{Title: "Not Found", Type: "not-found"},
			expected: "Title: Not Found; Type: not-found",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.expected, test.err.Error())
		})
	}
}

func TestSentinelErrorsIs(t *testing.T) {
	t.Parallel()
	sentinels := map[string]error{
		// errors.go
		"ErrGetConnector":             ErrGetConnector,
		"ErrListConnectors":           ErrListConnectors,
		"ErrListAppAgents":            ErrListAppAgents,
		"ErrListAccessControlRules":   ErrListAccessControlRules,
		"ErrCreateConnector":          ErrCreateConnector,
		"ErrUpdateConnector":          ErrUpdateConnector,
		"ErrDeleteConnector":          ErrDeleteConnector,
		"ErrApproveConnector":         ErrApproveConnector,
		"ErrStructValidation":         ErrStructValidation,
		"ErrCreateApplication":        ErrCreateApplication,
		"ErrUpdateApplication":        ErrUpdateApplication,
		"ErrDeleteApplication":        ErrDeleteApplication,
		"ErrGetApplication":           ErrGetApplication,
		"ErrAssignDirectoryFailure":   ErrAssignDirectoryFailure,
		"ErrDeployApplication":        ErrDeployApplication,
		"ErrAssignGroupFailure":       ErrAssignGroupFailure,
		"ErrListIDPs":                 ErrListIDPs,
		"ErrListIDPDirectories":       ErrListIDPDirectories,
		"ErrUpdateG2O":                ErrUpdateG2O,
		"ErrUpdateEdgeAuthentication": ErrUpdateEdgeAuthentication,
		"ErrListApplications":         ErrListApplications,
		"ErrAssignAppIDP":             ErrAssignAppIDP,
		"ErrBulkUnAssignAppIDP":       ErrBulkUnAssignAppIDP,
		// appcategories.go
		"ErrListAppCategories": ErrListAppCategories,
		// appagent.go
		"ErrAssignAgents":   ErrAssignAgents,
		"ErrUnAssignAgents": ErrUnAssignAgents,
		// appservices.go
		"ErrGetAppServices":   ErrGetAppServices,
		"ErrModifyRule":       ErrModifyRule,
		"ErrCreateAccessRule": ErrCreateAccessRule,
		"ErrModifyAccessRule": ErrModifyAccessRule,
		"ErrDeleteAccessRule": ErrDeleteAccessRule,
		// certificates.go
		"ErrListCertificates":     ErrListCertificates,
		"ErrListThinCertificates": ErrListThinCertificates,
		"ErrGetCertificate":       ErrGetCertificate,
		"ErrCreateCertificate":    ErrCreateCertificate,
		"ErrDeleteCertificate":    ErrDeleteCertificate,
		"ErrUpdateCertificate":    ErrUpdateCertificate,
		"ErrDeployCertificate":    ErrDeployCertificate,
		// appauthmembership.go
		"ErrGetAppIDPMembership":       ErrGetAppIDPMembership,
		"ErrGetAppDirectoryMembership": ErrGetAppDirectoryMembership,
		"ErrGetAppGroupMembership":     ErrGetAppGroupMembership,
		// registrationtoken.go
		"ErrCreateRegistrationToken": ErrCreateRegistrationToken,
		"ErrGetRegistrationTokens":   ErrGetRegistrationTokens,
		"ErrDeleteRegistrationToken": ErrDeleteRegistrationToken,
		// appbundle.go
		"ErrGetAppBundles": ErrGetAppBundles,
		// tls_cipher_suites.go
		"ErrGetTLSCipherSuites": ErrGetTLSCipherSuites,
		// pops.go
		"ErrGetPops": ErrGetPops,
	}

	for name, sentinel := range sentinels {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wrapped := fmt.Errorf("%w: some context", sentinel)
			assert.True(t, errors.Is(wrapped, sentinel), "errors.Is should match wrapped %s", name)
		})
	}
}

func TestIs(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		err      *Error
		target   error
		expected bool
	}{
		"different status code": {
			err:      &Error{StatusCode: http.StatusNotFound},
			target:   &Error{StatusCode: http.StatusUnauthorized},
			expected: false,
		},
		"same status code": {
			err:      &Error{StatusCode: http.StatusNotFound},
			target:   &Error{StatusCode: http.StatusNotFound},
			expected: true,
		},
		"same status code and title": {
			err:      &Error{StatusCode: http.StatusNotFound, Title: "some error"},
			target:   &Error{StatusCode: http.StatusNotFound, Title: "some error"},
			expected: true,
		},
		"same status code and different message": {
			err:      &Error{StatusCode: http.StatusNotFound, Title: "some error"},
			target:   &Error{StatusCode: http.StatusNotFound, Title: "other error"},
			expected: false,
		},
		"non EAA error target": {
			err:      &Error{StatusCode: http.StatusNotFound},
			target:   errors.New("other error"),
			expected: false,
		},
		"match by type only": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{Type: "bad-request"},
			expected: true,
		},
		"match by title only": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{Title: "Bad Request"},
			expected: true,
		},
		"no match by type": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{Type: "not-found"},
			expected: false,
		},
		"match by status code only": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{StatusCode: http.StatusBadRequest},
			expected: true,
		},
		"no match by status code only": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{StatusCode: http.StatusNotFound},
			expected: false,
		},
		"match by type and status code": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{Type: "bad-request", StatusCode: http.StatusBadRequest},
			expected: true,
		},
		"partial mismatch type and status code": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{Type: "bad-request", StatusCode: http.StatusNotFound},
			expected: false,
		},
		"detail is not used for matching": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", Detail: "field 'name' is required", StatusCode: http.StatusBadRequest},
			target:   &Error{Type: "bad-request", Title: "Bad Request", Detail: "field 'cert_type' is invalid", StatusCode: http.StatusBadRequest},
			expected: true,
		},
		"zero-value target does not match": {
			err:      &Error{Type: "bad-request", Title: "Bad Request", StatusCode: http.StatusBadRequest},
			target:   &Error{},
			expected: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.expected, test.err.Is(test.target))
		})
	}
}
