//revive:disable:exported

package eaa

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// Mock implements the EAA interface for testing.
type Mock struct {
	mock.Mock
}

var _ EAA = &Mock{}

// ListPops retrieves a list of points of presence (POPs).
func (m *Mock) ListPops(ctx context.Context, params ListPopsRequest) (*ListPopsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListPopsResponse), args.Error(1)
}

// ListAppCategories retrieves a list of application categories.
func (m *Mock) ListAppCategories(ctx context.Context, params ListAppCategoriesRequest) (*ListAppCategoriesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAppCategoriesResponse), args.Error(1)
}

// ListConnectors retrieves a list of connectors/agents.
func (m *Mock) ListConnectors(ctx context.Context, params ListConnectorsRequest) (*ListConnectorsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListConnectorsResponse), args.Error(1)
}

// ListIDPs retrieves a list of identity providers.
func (m *Mock) ListIDPs(ctx context.Context, params ListIDPsRequest) (*ListIDPsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListIDPsResponse), args.Error(1)
}

// ListIDPDirectories retrieves directories for a specific IDP.
func (m *Mock) ListIDPDirectories(ctx context.Context, params ListIDPDirectoriesRequest) (*ListIDPDirectoriesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListIDPDirectoriesResponse), args.Error(1)
}

// GetTLSCipherSuites retrieves TLS cipher suites for a specific application.
func (m *Mock) GetTLSCipherSuites(ctx context.Context, params GetTLSCipherSuitesRequest) (*GetTLSCipherSuitesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GetTLSCipherSuitesResponse), args.Error(1)
}

// ListApplications retrieves a page of applications.
func (m *Mock) ListApplications(ctx context.Context, params ListApplicationsRequest) (*ListApplicationsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListApplicationsResponse), args.Error(1)
}

// DeployApplication deploys an application.
func (m *Mock) DeployApplication(ctx context.Context, params DeployApplicationRequest) (*DeployApplicationResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*DeployApplicationResponse), args.Error(1)
}

// DeleteApplication deletes an application.
func (m *Mock) DeleteApplication(ctx context.Context, params DeleteApplicationRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// ListAppAgents retrieves agents assigned to an application.
func (m *Mock) ListAppAgents(ctx context.Context, params ListAppAgentsRequest) (*ListAppAgentsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAppAgentsResponse), args.Error(1)
}

// AssignAgents assigns agents to an application.
func (m *Mock) AssignAgents(ctx context.Context, params AssignAgentsRequest) (*AssignAgentsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*AssignAgentsResponse), args.Error(1)
}

// UnAssignAgents unassigns agents from an application.
func (m *Mock) UnAssignAgents(ctx context.Context, params UnAssignAgentsRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// GetACLService retrieves the ACL service for an application.
func (m *Mock) GetACLService(ctx context.Context, params GetACLServiceRequest) (*GetACLServiceResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GetACLServiceResponse), args.Error(1)
}

// ListRegistrationTokens retrieves registration tokens for a connector pool.
func (m *Mock) ListRegistrationTokens(ctx context.Context, params ListRegistrationTokensRequest) (*ListRegistrationTokensResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListRegistrationTokensResponse), args.Error(1)
}

// GetCertificate retrieves a certificate.
func (m *Mock) GetCertificate(ctx context.Context, params GetCertificateRequest) (*GetCertificateResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GetCertificateResponse), args.Error(1)
}

// ListCertificates retrieves all certificates.
func (m *Mock) ListCertificates(ctx context.Context, params ListCertificatesRequest) (*ListCertificatesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListCertificatesResponse), args.Error(1)
}

// ListThinCertificates retrieves all certificates (thin list).
func (m *Mock) ListThinCertificates(ctx context.Context, params ListThinCertificatesRequest) (*ListThinCertificatesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListThinCertificatesResponse), args.Error(1)
}

// ListAppIDPMembership retrieves IDP membership for an application.
func (m *Mock) ListAppIDPMembership(ctx context.Context, params ListAppIDPMembershipRequest) (*ListAppIDPMembershipResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAppIDPMembershipResponse), args.Error(1)
}

// ListAppDirectoryMembership retrieves directory membership for an application.
func (m *Mock) ListAppDirectoryMembership(ctx context.Context, params ListAppDirectoryMembershipRequest) (*ListAppDirectoryMembershipResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAppDirectoryMembershipResponse), args.Error(1)
}

// ListAppGroupMembership retrieves group membership for an application.
func (m *Mock) ListAppGroupMembership(ctx context.Context, params ListAppGroupMembershipRequest) (*ListAppGroupMembershipResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAppGroupMembershipResponse), args.Error(1)
}

// ListAccessControlRules retrieves access control rules for an application service.
func (m *Mock) ListAccessControlRules(ctx context.Context, params ListAccessControlRulesRequest) (*ListAccessControlRulesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAccessControlRulesResponse), args.Error(1)
}

// ListAppBundles retrieves application bundles.
func (m *Mock) ListAppBundles(ctx context.Context, params ListAppBundlesRequest) (*ListAppBundlesResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ListAppBundlesResponse), args.Error(1)
}

// GetApplication retrieves an application by UUID.
func (m *Mock) GetApplication(ctx context.Context, params GetApplicationRequest) (*GetApplicationResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GetApplicationResponse), args.Error(1)
}

// GetConnector retrieves a connector by UUID.
func (m *Mock) GetConnector(ctx context.Context, params GetConnectorRequest) (*GetConnectorResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*GetConnectorResponse), args.Error(1)
}

// UpdateConnector updates a connector by UUID.
func (m *Mock) UpdateConnector(ctx context.Context, params UpdateConnectorRequest) (*UpdateConnectorResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UpdateConnectorResponse), args.Error(1)
}

// DeleteConnector deletes a connector.
func (m *Mock) DeleteConnector(ctx context.Context, params DeleteConnectorRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// ApproveConnector approves a connector.
func (m *Mock) ApproveConnector(ctx context.Context, params ApproveConnectorRequest) (*ApproveConnectorResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ApproveConnectorResponse), args.Error(1)
}

// ModifyRule modifies a rule.
func (m *Mock) ModifyRule(ctx context.Context, params ModifyRuleRequest) (*ModifyRuleResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ModifyRuleResponse), args.Error(1)
}

// CreateAccessRule creates an access control rule.
func (m *Mock) CreateAccessRule(ctx context.Context, params CreateAccessRuleRequest) (*CreateAccessRuleResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CreateAccessRuleResponse), args.Error(1)
}

// ModifyAccessRule modifies an existing access control rule.
func (m *Mock) ModifyAccessRule(ctx context.Context, params ModifyAccessRuleRequest) (*ModifyAccessRuleResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ModifyAccessRuleResponse), args.Error(1)
}

// DeleteAccessRule deletes an access rule for an application service.
func (m *Mock) DeleteAccessRule(ctx context.Context, params DeleteAccessRuleRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// CreateConnector creates a new connector.
func (m *Mock) CreateConnector(ctx context.Context, params CreateConnectorRequest) (*CreateConnectorResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CreateConnectorResponse), args.Error(1)
}

// CreateRegistrationToken creates a new registration token.
func (m *Mock) CreateRegistrationToken(ctx context.Context, params CreateRegistrationTokenRequest) (*CreateRegistrationTokenResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CreateRegistrationTokenResponse), args.Error(1)
}

// DeleteRegistrationTokenByUUID deletes a registration token by UUID.
func (m *Mock) DeleteRegistrationTokenByUUID(ctx context.Context, params DeleteRegistrationTokenByUUIDRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// CreateApplication creates an application.
func (m *Mock) CreateApplication(ctx context.Context, request CreateApplicationRequest) (*CreateApplicationResponse, error) {
	args := m.Called(ctx, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CreateApplicationResponse), args.Error(1)
}

// UpdateG2O enables or refreshes G2O state for an application.
func (m *Mock) UpdateG2O(ctx context.Context, params UpdateG2ORequest) (*UpdateG2OResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UpdateG2OResponse), args.Error(1)
}

// UpdateEdgeAuthentication enables or refreshes edge authentication state for an application.
func (m *Mock) UpdateEdgeAuthentication(ctx context.Context, params UpdateEdgeAuthenticationRequest) (*UpdateEdgeAuthenticationResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UpdateEdgeAuthenticationResponse), args.Error(1)
}

// UpdateApplication updates an application.
func (m *Mock) UpdateApplication(ctx context.Context, params UpdateApplicationRequest) (*UpdateApplicationResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UpdateApplicationResponse), args.Error(1)
}

// AssignAppIDP assigns an IDP to an application.
func (m *Mock) AssignAppIDP(ctx context.Context, params AssignAppIDPRequest) (*AssignAppIDPResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*AssignAppIDPResponse), args.Error(1)
}

// BulkUnAssignAppIDP unassigns IDPs from an application.
func (m *Mock) BulkUnAssignAppIDP(ctx context.Context, params BulkUnAssignAppIDPRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// AssignIDPDirectory assigns a single directory to an application.
func (m *Mock) AssignIDPDirectory(ctx context.Context, params AssignIDPDirectoryRequest) (*AssignIDPDirectoryResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*AssignIDPDirectoryResponse), args.Error(1)
}

// AssignIDPDirectoryGroups assigns selected groups from a directory to an application.
func (m *Mock) AssignIDPDirectoryGroups(ctx context.Context, params AssignIDPDirectoryGroupsRequest) (AssignIDPDirectoryGroupsResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(AssignIDPDirectoryGroupsResponse), args.Error(1)
}

// CreateCertificate creates a certificate.
func (m *Mock) CreateCertificate(ctx context.Context, params CreateCertificateRequest) (*CreateCertificateResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*CreateCertificateResponse), args.Error(1)
}

// DeleteCertificate deletes a certificate.
func (m *Mock) DeleteCertificate(ctx context.Context, params DeleteCertificateRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

// UpdateCertificate updates a certificate.
func (m *Mock) UpdateCertificate(ctx context.Context, params UpdateCertificateRequest) (*UpdateCertificateResponse, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UpdateCertificateResponse), args.Error(1)
}

// DeployCertificate deploys a certificate.
func (m *Mock) DeployCertificate(ctx context.Context, params DeployCertificateRequest) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}
