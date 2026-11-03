// Package eaa provides access to Akamai Enterprise Application Access (EAA) APIs.
package eaa

import (
	"context"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

type (
	// EAA is the API interface for Enterprise Application Access.
	EAA interface {
		//
		//
		// --------------------------------------------------------------------
		// POPs.
		// --------------------------------------------------------------------

		// ListPops retrieves a list of points of presence (POPs).
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-pops
		ListPops(ctx context.Context, params ListPopsRequest) (*ListPopsResponse, error)

		//
		//
		// --------------------------------------------------------------------
		// App Categories.
		// --------------------------------------------------------------------

		// ListAppCategories retrieves a list of application categories.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-app-categories
		ListAppCategories(ctx context.Context, params ListAppCategoriesRequest) (*ListAppCategoriesResponse, error)

		//
		//
		// --------------------------------------------------------------------
		// App Bundles.
		// --------------------------------------------------------------------

		// ListAppBundles retrieves all app bundles.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-appbundles
		ListAppBundles(ctx context.Context, params ListAppBundlesRequest) (*ListAppBundlesResponse, error)

		//
		//
		// --------------------------------------------------------------------
		// Applications.
		// --------------------------------------------------------------------

		// ListApplications retrieves a page of applications.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-apps
		ListApplications(ctx context.Context, params ListApplicationsRequest) (*ListApplicationsResponse, error)

		// GetApplication retrieves a single application by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-app
		GetApplication(ctx context.Context, params GetApplicationRequest) (*GetApplicationResponse, error)

		// CreateApplication creates an application from a request payload.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app
		CreateApplication(ctx context.Context, request CreateApplicationRequest) (*CreateApplicationResponse, error)

		// UpdateG2O enables or refreshes G2O state for an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-g2o
		UpdateG2O(ctx context.Context, params UpdateG2ORequest) (*UpdateG2OResponse, error)

		// UpdateApplication updates an application from a request payload.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/put-app
		UpdateApplication(ctx context.Context, appUpdateReq UpdateApplicationRequest) (*UpdateApplicationResponse, error)

		// DeployApplication deploys an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-deploy
		DeployApplication(ctx context.Context, params DeployApplicationRequest) (*DeployApplicationResponse, error)

		// RevokeApplication removes the configuration of a deployed application from deployment.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-revoke
		RevokeApplication(ctx context.Context, params RevokeApplicationRequest) (*RevokeApplicationResponse, error)

		// DeleteApplication deletes an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/delete-app
		DeleteApplication(ctx context.Context, params DeleteApplicationRequest) error

		// ListAppIDPMembership retrieves IDP membership for an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-app-idp-membership
		ListAppIDPMembership(ctx context.Context, params ListAppIDPMembershipRequest) (*ListAppIDPMembershipResponse, error)

		// ListAppDirectoryMembership retrieves directory membership for an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-idp-directories-membership
		ListAppDirectoryMembership(ctx context.Context, params ListAppDirectoryMembershipRequest) (*ListAppDirectoryMembershipResponse, error)

		// ListAppGroupMembership retrieves group membership for an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-groups-per-app
		ListAppGroupMembership(ctx context.Context, params ListAppGroupMembershipRequest) (*ListAppGroupMembershipResponse, error)

		// ListAppAgents retrieves agents assigned to an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-app-connectors
		ListAppAgents(ctx context.Context, params ListAppAgentsRequest) (*ListAppAgentsResponse, error)

		// AssignAgents assigns agents to an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-connectors
		AssignAgents(ctx context.Context, params AssignAgentsRequest) (AssignAgentsResponse, error)

		// UnAssignAgents unassigns agents from an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-connectors
		UnAssignAgents(ctx context.Context, params UnAssignAgentsRequest) error

		//
		//
		// --------------------------------------------------------------------
		// Connectors.
		// --------------------------------------------------------------------

		// ListConnectors retrieves a list of connectors/agents.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-connectors
		ListConnectors(ctx context.Context, params ListConnectorsRequest) (*ListConnectorsResponse, error)

		// GetConnector retrieves a single connector by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-connector
		GetConnector(ctx context.Context, params GetConnectorRequest) (*GetConnectorResponse, error)

		// CreateConnector creates a new connector.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-connector
		CreateConnector(ctx context.Context, params CreateConnectorRequest) (*CreateConnectorResponse, error)

		// UpdateConnector updates a connector by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/put-connector
		UpdateConnector(ctx context.Context, params UpdateConnectorRequest) (*UpdateConnectorResponse, error)

		// DeleteConnector deletes a connector by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/delete-connector
		DeleteConnector(ctx context.Context, params DeleteConnectorRequest) error

		// ApproveConnector approves a connector by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-connector-approve
		ApproveConnector(ctx context.Context, params ApproveConnectorRequest) (*ApproveConnectorResponse, error)

		//
		//
		// --------------------------------------------------------------------
		// Identity Providers (IDP)
		// --------------------------------------------------------------------

		// ListIDPs retrieves a list of identity providers.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-idps
		ListIDPs(ctx context.Context, params ListIDPsRequest) (*ListIDPsResponse, error)

		// ListIDPDirectories retrieves directories for a specific IDP.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-idp-directories
		ListIDPDirectories(ctx context.Context, params ListIDPDirectoriesRequest) (*ListIDPDirectoriesResponse, error)

		// AssignAppIDP assigns an IDP to an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-idp
		AssignAppIDP(ctx context.Context, params AssignAppIDPRequest) (*AssignAppIDPResponse, error)

		// BulkUnAssignAppIDP unassigns IDPs from an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-idp
		BulkUnAssignAppIDP(ctx context.Context, params BulkUnAssignAppIDPRequest) error

		// AssignIDPDirectory assigns directories to an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-app-directory
		AssignIDPDirectory(ctx context.Context, params AssignIDPDirectoryRequest) (AssignIDPDirectoryResponse, error)

		// AssignIDPDirectoryGroups assigns selected groups from a directory to an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-assign-app-groups
		AssignIDPDirectoryGroups(ctx context.Context, params AssignIDPDirectoryGroupsRequest) (AssignIDPDirectoryGroupsResponse, error)

		//
		//
		// --------------------------------------------------------------------
		// Certificates.
		// --------------------------------------------------------------------

		// GetCertificate retrieves a certificate by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-certificate
		GetCertificate(ctx context.Context, params GetCertificateRequest) (*GetCertificateResponse, error)

		// ListCertificates retrieves all certificates.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-certificates
		ListCertificates(ctx context.Context, params ListCertificatesRequest) (*ListCertificatesResponse, error)

		// ListThinCertificates retrieves all certificates (thin list).
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-certificates-thin
		ListThinCertificates(ctx context.Context, params ListThinCertificatesRequest) (*ListThinCertificatesResponse, error)

		// CreateCertificate creates a certificate.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-certificate
		CreateCertificate(ctx context.Context, params CreateCertificateRequest) (*CreateCertificateResponse, error)

		// DeleteCertificate deletes a certificate by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/delete-certificate
		DeleteCertificate(ctx context.Context, params DeleteCertificateRequest) error

		// UpdateCertificate updates a certificate by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/put-certificate
		UpdateCertificate(ctx context.Context, params UpdateCertificateRequest) (*UpdateCertificateResponse, error)

		// DeployCertificate deploys a certificate.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-certificate-deploy
		DeployCertificate(ctx context.Context, params DeployCertificateRequest) error

		//
		//
		// --------------------------------------------------------------------
		// Registration Tokens.
		// --------------------------------------------------------------------

		// ListRegistrationTokens retrieves registration tokens for a connector pool.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-registration-tokens
		ListRegistrationTokens(ctx context.Context, params ListRegistrationTokensRequest) (*ListRegistrationTokensResponse, error)

		// CreateRegistrationToken creates a new registration token.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-registration-token
		CreateRegistrationToken(ctx context.Context, params CreateRegistrationTokenRequest) (*CreateRegistrationTokenResponse, error)

		// DeleteRegistrationTokenByUUID deletes a registration token by UUID.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/delete-registration-token
		DeleteRegistrationTokenByUUID(ctx context.Context, params DeleteRegistrationTokenByUUIDRequest) error

		//
		//
		// --------------------------------------------------------------------
		// Access Control / Services.
		// --------------------------------------------------------------------

		// GetACLService retrieves the ACL service for an application.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-app-services
		GetACLService(ctx context.Context, params GetACLServiceRequest) (*GetACLServiceResponse, error)

		// ListAccessControlRules retrieves access control rules for a service.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/get-access-control-rules
		ListAccessControlRules(ctx context.Context, params ListAccessControlRulesRequest) (*ListAccessControlRulesResponse, error)

		// ModifyRule modifies a rule.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/put-rule
		ModifyRule(ctx context.Context, params ModifyRuleRequest) (*ModifyRuleResponse, error)

		// CreateAccessRule creates an access control rule.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/post-access-control-rule
		CreateAccessRule(ctx context.Context, params CreateAccessRuleRequest) (*CreateAccessRuleResponse, error)

		// ModifyAccessRule modifies an existing access control rule.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/put-access-control-rule
		ModifyAccessRule(ctx context.Context, params ModifyAccessRuleRequest) (*ModifyAccessRuleResponse, error)

		// DeleteAccessRule deletes an access control rule.
		//
		// See: https://techdocs.akamai.com/eaa-api/reference/delete-access-control-rule
		DeleteAccessRule(ctx context.Context, params DeleteAccessRuleRequest) error
	}

	eaa struct {
		session.Session
	}

	// Option defines an EAA option.
	Option func(*eaa)
)

// Client returns a new EAA Client instance with the specified session.
func Client(sess session.Session, opts ...Option) EAA {
	e := &eaa{
		Session: sess,
	}

	for _, opt := range opts {
		opt(e)
	}
	return e
}
