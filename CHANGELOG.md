# RELEASE NOTES

## X.X.X (X X, X)

### BREAKING CHANGES:

* mTLS Keystore
  * [`ListClientCertificates`](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-certs) was updated to accept `ListClientCertificatesRequest`.
    Existing callers that don't need version summaries should pass `mtlskeystore.ListClientCertificatesRequest{}`.
  * `ListClientCertificatesResponse.Certificates` now contains `ListClientCertificatesResponseItem` values instead of `Certificate` values.
    The list-specific response item embeds `Certificate` and exposes the list-only `AssociationsCount`, `PropertiesCount`, and `Versions` fields.








### FEATURES/ENHANCEMENTS:

* mTLS Keystore
  * Added support for Delivery Manager environments and certificate version associations in [`ListClientCertificateVersions`](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-cert-versions).
  * Extended `ListClientCertificateVersionsRequest` with the `IncludeAssociations` field and `ClientCertificateVersion` with the `Associations` field, which uses the new `CertificateVersionAssociations` and `DeliveryManagerEnvironment` types. 
    When both `IncludeAssociations` and `IncludeAssociatedProperties` are true, the API returns associations in the `Associations` field; use `IncludeAssociatedProperties` alone to receive the legacy `AssociatedProperties` field.
  * Extended `DeliveryManagerEnvironment` with the `WorkspaceDisplayName` and `EnvironmentDisplayName` fields.
  * Extended [`ListClientCertificates`](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-certs) with `ListClientCertificatesRequest.IncludeVersions` and `ListClientCertificatesResponseItem.Versions`.
    `ListClientCertificatesResponseItem` also exposes association and legacy property usage counts.
    When enabled, `Versions` contains `ClientCertificateVersionSummary` values with association and property usage counts, expiry dates, and version numbers.



* Appsec
  * Added Behavioral DDoS (BDE) Profiles API:
    * `ListBehavioralDDoSProfiles`
    * `GetBehavioralDDoSProfile`
    * `CreateBehavioralDDoSProfile`
    * `UpdateBehavioralDDoSProfile`
    * `DeleteBehavioralDDoSProfile`
  * Added Behavioral DDoS (BDE) Actions API:
    * `ListBehavioralDDoSActions`
    * `GetBehavioralDDoSAction`
    * `UpdateBehavioralDDoSAction`
  * (Beta) Added Client-Side Protection Rules API:
    * `CreateClientSideProtectionRule`
    * `ListClientSideProtectionRules`
    * `UpdateClientSideProtectionRule`
    * `DeleteClientSideProtectionRule`
  * (Beta) Added Clientside Protection Configuration API:
    * `GetClientsideProtectionConfiguration`
    * `UpdateClientsideProtectionConfiguration`
  * Added to `UpdateReputationProfileResponse` the following fields: `context`, `threshold`, `sharedIpHandling`, `condition`, `enabled`.















* Cloud Access
    * Deprecated `LookupProperties` in favor of `GetAccessKeyVersionAssociations`.
    * Added `GetAccessKeyVersionAssociations` method that returns unified usage associations for a specific access key version, covering both Property Manager properties and Delivery Manager environments.


























* Edgeworkers
  * Added `ListEnvironments` and `ListEdgeWorkerLocationsForEnvironment` methods.























* EAA (Beta)
    * Added support for the Enterprise Application Access methods:
      * POPs
        * [ListPops](https://techdocs.akamai.com/eaa-api/reference/get-pops): Retrieved POPs.
      * App Categories
        * [ListAppCategories](https://techdocs.akamai.com/eaa-api/reference/get-app-categories): Retrieved app categories.
      * App Bundles
        * [ListAppBundles](https://techdocs.akamai.com/eaa-api/reference/get-appbundles): Retrieved app bundles.
      * Applications
        * [CreateApplication](https://techdocs.akamai.com/eaa-api/reference/post-app): Created an application.
        * [ListApplications](https://techdocs.akamai.com/eaa-api/reference/get-apps): Retrieved applications.
        * [GetApplication](https://techdocs.akamai.com/eaa-api/reference/get-app): Retrieved an application by UUID.
        * [ListAppIDPMembership](https://techdocs.akamai.com/eaa-api/reference/get-app-idp-membership): Retrieved application IDP membership.
        * [ListAppDirectoryMembership](https://techdocs.akamai.com/eaa-api/reference/get-idp-directories-membership): Retrieved application directory membership.
        * [ListAppGroupMembership](https://techdocs.akamai.com/eaa-api/reference/get-groups-per-app): Retrieved application group membership.
        * [ListAppAgents](https://techdocs.akamai.com/eaa-api/reference/get-app-connectors): Retrieved agents assigned to an application.
        * [UpdateApplication](https://techdocs.akamai.com/eaa-api/reference/put-app): Updated an application.
        * [UpdateG2O](https://techdocs.akamai.com/eaa-api/reference/post-app-g2o): Enabled or refreshed G2O state for an application.
        * [DeployApplication](https://techdocs.akamai.com/eaa-api/reference/post-app-deploy): Deployed an application.
        * [RevokeApplication](https://techdocs.akamai.com/eaa-api/reference/post-app-revoke): Removed the configuration of a deployed application from deployment.
        * [DeleteApplication](https://techdocs.akamai.com/eaa-api/reference/delete-app): Deleted an application.
        * [AssignAgents](https://techdocs.akamai.com/eaa-api/reference/post-app-connectors): Assigned agents to an application.
        * [UnAssignAgents](https://techdocs.akamai.com/eaa-api/reference/post-app-connectors): Unassigned agents from an application.
      * Connectors
        * [CreateConnector](https://techdocs.akamai.com/eaa-api/reference/post-connector): Created a connector.
        * [ListConnectors](https://techdocs.akamai.com/eaa-api/reference/get-connectors): Retrieved connectors.
        * [GetConnector](https://techdocs.akamai.com/eaa-api/reference/get-connector): Retrieved a connector by UUID.
        * [UpdateConnector](https://techdocs.akamai.com/eaa-api/reference/put-connector): Updated a connector.
        * [DeleteConnector](https://techdocs.akamai.com/eaa-api/reference/delete-connector): Deleted a connector.
        * [ApproveConnector](https://techdocs.akamai.com/eaa-api/reference/post-connector-approve): Approved a connector.
      * Identity Providers (IDP)
        * [ListIDPs](https://techdocs.akamai.com/eaa-api/reference/get-idps): Retrieved identity providers.
        * [ListIDPDirectories](https://techdocs.akamai.com/eaa-api/reference/get-idp-directories): Retrieved IDP directories.
        * [AssignAppIDP](https://techdocs.akamai.com/eaa-api/reference/post-app-idp): Assigned an IDP to an application.
        * [BulkUnAssignAppIDP](https://techdocs.akamai.com/eaa-api/reference/post-app-idp): Unassigned IDPs from an application.
        * [AssignIDPDirectory](https://techdocs.akamai.com/eaa-api/reference/post-app-directory): Assigned a directory to an application.
        * [AssignIDPDirectoryGroups](https://techdocs.akamai.com/eaa-api/reference/post-assign-app-groups): Assigned selected groups from a directory to an application.
      * Certificates
        * [CreateCertificate](https://techdocs.akamai.com/eaa-api/reference/post-certificate): Created a certificate.
        * [ListCertificates](https://techdocs.akamai.com/eaa-api/reference/get-certificates): Retrieved certificates.
        * [ListThinCertificates](https://techdocs.akamai.com/eaa-api/reference/get-certificates-thin): Retrieved all certificates (thin list).
        * [GetCertificate](https://techdocs.akamai.com/eaa-api/reference/get-certificate): Retrieved a certificate by UUID.
        * [DeleteCertificate](https://techdocs.akamai.com/eaa-api/reference/delete-certificate): Deleted a certificate by UUID.
        * [UpdateCertificate](https://techdocs.akamai.com/eaa-api/reference/put-certificate): Updated a certificate by UUID.
        * [DeployCertificate](https://techdocs.akamai.com/eaa-api/reference/post-certificate-deploy): Deployed a certificate.
      * Registration Tokens
        * [CreateRegistrationToken](https://techdocs.akamai.com/eaa-api/reference/post-registration-token): Created a registration token.
        * [ListRegistrationTokens](https://techdocs.akamai.com/eaa-api/reference/get-registration-tokens): Retrieved registration tokens.
        * [DeleteRegistrationTokenByUUID](https://techdocs.akamai.com/eaa-api/reference/delete-registration-token): Deleted a registration token by UUID.
      * Access Control / Services
        * [CreateAccessRule](https://techdocs.akamai.com/eaa-api/reference/post-access-control-rule): Created an access control rule.
        * [GetACLService](https://techdocs.akamai.com/eaa-api/reference/get-app-services): Retrieved ACL service for an application.
        * [ListAccessControlRules](https://techdocs.akamai.com/eaa-api/reference/get-access-control-rules): Retrieved access control rules.
        * [ModifyAccessRule](https://techdocs.akamai.com/eaa-api/reference/put-access-control-rule): Modified an access control rule.
        * [ModifyRule](https://techdocs.akamai.com/eaa-api/reference/put-rule): Modified a rule.
        * [DeleteAccessRule](https://techdocs.akamai.com/eaa-api/reference/delete-access-control-rule): Deleted an access control rule.

* IVM
  * Added support for Delivery Usability - added the read-only `Environments` field in the `PolicySet` structure, returned by the following methods:
    * `CreatePolicySet`
    * `GetPolicySet`
    * `ListPolicySets`
    * `UpdatePolicySet`























* DataStream

  **Beta**

  Added DataStream v4, `pkg/datastream/v4`, to support CDN streams. Use requires v4 API enablement and returns `HTTP 503` otherwise.
    * Full CRUD for the stream methods, to include activation, deactivation, history, replacement, and stream fields.
    * `StreamObjectProperty` and `StreamObjectEnvironment` include validation that applies the stream's body rules to its objects.
    * `StreamDestinationDetails.Destination` returns the destination settings by type without secrets or settings that don't match the type's model. Does not support updates.
    * `StreamDestinationDetails.Details` returns full API response and holds numbers as `json.Number` values so large integers keep exact values.
    * `ErrNotFound` matches the API return for a stream that does not exist or was deleted for `GetStream`, `DeleteStream`, `ActivateStream`, `DeactivateStream`, `ReplaceStream`, `PatchStream`, and `ListActivationHistory`.
    * `ErrDeliveryManagerStream` matches the error that the API returns for a stream with Delivery Manager.

  **Updates**

  Added support for multiple items in `pkg/datastream`.

  * Three additional log types.

    * `EDGEWORKERS`, (`LogTypeEdgeWorkers`), support for the stream methods, including the activation, deactivation, and history methods. The create and update methods ignore any details or properties sent as part of the declaration.
    * `EDNS` and `GTM` log types (`LogTypeEDNS` and `LogTypeGTM`) support to the stream operations and `GetDatasetFields`.
      * `EDNS` requires `DatasetFields` and DNS zones in `Zones`.
      * `GTM` requires GTM properties in `GTMProperties`, a list of `PropertyName`, and
      * Both require `DatasetFields` and leaving `Properties` empty.
  * Latency profile flags, `EnableFasterLatency` and `EnableCompleteness`, to `StreamConfiguration` and `DetailedStreamVersion`.
      * `CreateStream` and `UpdateStream` reject a flag set to `false`, both flags set together, or a flag for a log type other than `CDN` before sending the request.
      * Use is only for accounts in the latency profile program.
      * A stream's profile cannot be changed after creation.
      * Omit both flags on update to retain it.
  * `ErrNotFound`
      * Matches the API return for a stream that does not exist or was deleted for `GetStream`, `DeleteStream`, `ActivateStream`, `DeactivateStream`, `UpdateStream` and `GetActivationHistory`.
      * All other stream operations return a `404` for a resource not found.
  * Errors returned now wrap their method errors, such as `ErrGetStream`, so `errors.Is` matches them when the API or the validation rejects a request.
  * `ErrDeliveryManagerStream`, `ErrServerError`, and `ErrForbidden`.
      * `ErrServerError` matches the errors with a `5xx` status code.
      * `ErrForbidden` matches the errors with a `403` status code.
  * `EnvironmentConfigsPresent` added to `DetailedStreamVersion` and `StreamDetails` so that `CDN` streams that monitor both propertyies and Delivery Manager environments is read with the v4 package instead.




























### BUG FIXES:

* Appsec
  * Added `AIRuleIDCMD` (3001002) to `validAIRuleIDs` so `GetAIRuleAction` and `UpdateAIRuleAction` accept the AI-Detected CMD Injection rule without client-side validation failure.

* DataStream
  * Fixed the errors of the `pkg/datastream` methods when request execution fails, such as when a connection is refused. They now wrap the execution error, so `errors.Is` and `errors.As` match it, and their message is unchanged.
  * Fixed the validation of `DeliveryConfiguration.Delimiter` in the `CreateStream` and `UpdateStream` methods of the `pkg/datastream` package, which rejected `TAB` for the `STRUCTURED` format although the API accepts it. Added the `DelimiterTypeTab` constant. The `pkg/datastream/v4` package already accepted `tab`.


* DNS
  * Fixed an infinite loop in `ParseRData` when parsing `DNSKEY` and `DS` records whose public key is split into space-separated fragments.



































* DNS
  * Fixed `ParseRData` silently truncating the `HINFO` (`hardware`, `software`) and `RP` (`mailbox`, `txt`) fields when they contained whitespace. Double-quoted (`HINFO`) and backslash-escaped (`RP`) values are now kept intact.

















## 15.0.0 (Nov 2, 2026)

### BREAKING CHANGES:

* Appsec
  * Dropped from `UpdateReputationProfileResponse` never populated fields: `policyId`, `configId`, `configVersion`, `matchType`, `type`, `averageThreshold`, `burstThreshold`, `clientIdentifier`, `useXForwardForHeaders`, `requestType`, `sameActionOnIpv6`, `path`, `pathMatchType`, `pathUriPositiveMatch`, `fileExtensions`, `hostNames`, `additionalMatchOptions`, `queryParameters`, `createDate`, `updateDate`, `used`.
  * Dropped `ReputationProfileResponsePath` and `QueryParameter` structs.
  * Refactored the request and response structures to use named types instead of inline anonymous structures.
  * Changed `ConfigID` and `ConfigVersion` field types from `int` to `int64` in all appsec request and response structs to align with API integer precision requirements.
  * Renamed `ReputationProfileId` to `ReputationProfileID` and changed its type from `int` to `int64` in `GetReputationProfileRequest`, `GetReputationProfilesRequest`, `UpdateReputationProfileRequest`, and `RemoveReputationProfileRequest`.
  * Changed `ID` field type from `int` to `int64` in `GetReputationProfilesResponseReputationProfile`.

* HAPI
  * Renamed the `GetChangeRequest` request struct to `GetChangeRequestRequest` and changed the `GetChangeRequest` method's return type from `*ChangeRequest` to `*GetChangeRequestResponse`.
  * Changed the `GetEdgeHostname` method to accept the `GetEdgeHostnameRequest` struct instead of an integer ID, with an `int64` `EdgeHostnameID` field and optional `IncludeDeliveryPolicy` support.
  * Renamed the `EdgeHostname.ProductId` field to `ProductID` and the `GetEdgeHostnameResponse.ChinaCdn` field to `ChinaCDN`.
  * Changed the `Error.Status` field from `int` to `int64` and the `Error.RequestTime` field from `string` to `time.Time`.
  * Changed the following integer fields from `int` to `int64`:
    * The `ChangeID` field in the `GetChangeRequestRequest`, `DeleteEdgeHostnameResponse`, and `UpdateEdgeHostnameResponse` structs.
    * The `EdgeHostnameID`, `TTL` and `SerialNumber` fields in the `EdgeHostname` and `GetEdgeHostnameResponse` structs.
  * Changed the `StatusUpdateDate` and `SubmitDate` fields from `string` to `time.Time` in the `DeleteEdgeHostnameResponse`, `UpdateEdgeHostnameResponse`, and `GetChangeRequestResponse` structs.
  * Added required-ID validation to the `GetEdgeHostnameRequest` and `GetChangeRequestRequest` structs.
  * Changed the following fields to pointers:
    * The `SlotNumber` (from `int` to `*int64`), `CustomTarget`, `MapAlias`, and `IsEdgeIPBindingEnabled` fields in the `EdgeHostname`, `GetEdgeHostnameResponse`, `GetChangeRequestResponse`, `UpdateEdgeHostnameResponse`, and `DeleteEdgeHostnameResponse` structs.
    * The `CustomChinaCDNMap` field in the `ChinaCDN` struct.
    * The `StatusUpdateEmail` field in the `GetChangeRequestResponse`, `UpdateEdgeHostnameResponse`, and `DeleteEdgeHostnameResponse` structs.

* IAM
  * Changed the `SecondaryEmail` field in the `UserBasicInfo` structure from `string` to `*string` to distinguish an omitted value from an explicitly cleared one ([I#699](https://github.com/akamai/terraform-provider-akamai/issues/699)).

* mTLS Keystore
  * [`ListClientCertificates`](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-certs) was updated to accept `ListClientCertificatesRequest`.
  * Changed the type of `ListClientCertificatesResponse.Certificates` from `Certificate` to `ListClientCertificatesResponseItem`. `ListClientCertificatesResponseItem` embedds `Certificate`.

* Networklists
  * Refactored the request and response structures to use named types instead of inline anonymous structures.

* PAPI
  * Changed the `Options` field in `GetEdgeHostnames` and `GetEdgeHostname` requests from `[]string` to `string`.
  * Removed the `Options` field from `CreateEdgeHostnameRequest`.

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.

* Appsec
  * (Beta) Added Client-Side Protection Rules API:
    * `CreateClientSideProtectionRule`
    * `ListClientSideProtectionRules`
    * `UpdateClientSideProtectionRule`
    * `DeleteClientSideProtectionRule`
  * (Beta) Added Clientside Protection Configuration API:
    * `GetClientsideProtectionConfiguration`
    * `UpdateClientsideProtectionConfiguration`
  * Added to `UpdateReputationProfileResponse` the following fields: `context`, `threshold`, `sharedIpHandling`, `condition`, `enabled`.

* Cloud Certificates (Beta)
  * Replaced the `ErrorTypes` string field on `GetActivationStatusResponse` (also returned via `ListActivationsResponse.Items`)
    with an `Errors` field of the new `ActivationError` type, to surface structured error details.
  * Removed the `CertificateStatusCertUploadProcessing` and `ActivityEventTypeLineageDeleted` constants, as well as the
    `ErrCSRExpired`, `ErrCertSANMismatch`, `ErrHeadDeployedOnNetwork`, and `ErrCertSubjectMismatch` error variables, none of which are returned by the API.
  * Removed the `TotalHostnameCount` and `InProgressHostnameCount` fields from the `GetActivationStatusResponse` structure, as they are no longer returned by the API.
  * Added the `GeoClassContiguousUS` and `GeoClassReservedGlobal` values for the `GeoClass`. Both require `SecureNetwork` to be `ENHANCED_TLS`.
  * The `/error-types/single-generation-no-complete` error is now matched by the new `ErrSingleGenerationNoComplete` error variable.
  * `UploadSignedCertificate` no longer sends a custom vendor `Accept` header; the API now rejects it (406) and only accepts the session's default `application/json`.

* EdgeWorkers
  * Added `ActiveOnNetwork` and `Network` filters to the `ListActivationsRequest`.

* HAPI
  * Added the following methods:
    * [`ListChangeRequests`](https://techdocs.akamai.com/edge-hostnames/reference/get-change-requests) - Lists pending change requests.
    * [`ListChangeRequestsPerEdgeHostname`](https://techdocs.akamai.com/edge-hostnames/reference/get-edgehostname-change-requests) - Lists all change requests for the specified edge hostname.
  * Added the optional `IncludeDeliveryPolicy` field to the `GetChangeRequestRequest` struct.
  * Added the `OptimizationStatus` field to the `GetChangeRequestResponse` and `UpdateEdgeHostnameResponse` structs.
  * Added the `DeliveryPolicy` and `DNSSerial` fields to the `EdgeHostname` and `GetEdgeHostnameResponse` structs. These fields are also available in the nested `EdgeHostnames` entries in the following response structures:
    * `GetChangeRequestResponse`
    * `ListChangeRequestsResponse`
    * `ListChangeRequestsPerEdgeHostnameResponse`
    * `UpdateEdgeHostnameResponse`
    * `DeleteEdgeHostnameResponse`
  * Added the `ChinaPartner` and `GTMDomain` fields to the `ChinaCDN` struct.
  * Added the `ChangeID` and `ExtensionFields` fields to the `Error` struct.
  * Added the following constants for change request status and optimization status:
    * `ChangeRequestStatusSucceeded`
    * `ChangeRequestStatusFailed`
    * `ChangeRequestStatusIgnored`
    * `ChangeRequestOptimizationStatusProcessing`
    * `ChangeRequestOptimizationStatusProcessed`
    * `ChangeRequestOptimizationStatusRejected`
    * `ChangeRequestOptimizationStatusRetryFailed`
    * `ChangeRequestOptimizationStatusIgnored`

* PAPI
  * Added the `DeliveryPolicy` field and map detail fields (`MapDetailsSerialNumber`, `MapDetailsSlotNumber`, and `MapDetailsMapDomain`) to responses from `GetEdgeHostnames` and `GetEdgeHostname`. The map detail fields are returned when the request's `Options` value is `mapDetails`.

### BUG FIXES:

* Appsec
  * Fixed `GetRatePolicyResponse.ID` and `GetReputationProfileResponse.ID` incorrectly tagged with `json:"-"`, causing the `ID` field to always deserialize as `0` even when the API response includes it.
  * Fixed `GetMatchTargetResponse.Sequence`, `CreateMatchTargetResponse.Sequence`, `UpdateMatchTargetResponse.Sequence`, and `GetMatchTargetsResponseMatchTargetsWebsiteTargetsItem.Sequence` incorrectly tagged with `json:"-"`, causing the `Sequence` field to always deserialize as `0` even when the API response includes it.

## 14.1.0 (Sep 28, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.26`.
  * Adopted Go toolchain `1.26.8`.
  * Updated various dependencies.

* Appsec
  * Extended the `GetExportConfiguration` response to include rapid rules data for security policies.

* Cloud Certificates (Beta)
  * Replaced the legacy certificate API with the current certificate API. As a result, the following methods and types have been removed: `CreateCertificate`, `GetCertificate`, `UpdateCertificate`, `PatchCertificate`, `DeleteCertificate`, `ListCertificates`, `ListCertificateBindings`, `ListBindings`, `CertificateBinding`, `Links`, `ResourceLimitsMetadata`, `ErrCertificateResourceNotFound`, and `SortFieldPat`.
  * Added the following methods. Public API documentation for these endpoints isn't available yet; it's planned for a later release.
    * `CreateLineage` - Creates a new certificate lineage, generating a certificate signing request (CSR) for each requested key type.
    * `GetLineage` - Retrieves a single certificate lineage by its lineage ID, optionally expanding its head, current production, current staging, and previous production generations.
    * `ListLineages` - Returns a paginated, filterable, and sortable list of certificate lineages accessible to the requesting user.
    * `RenameLineage` - Updates the name of a certificate lineage.
    * `DeleteLineage` - Permanently deletes a certificate lineage. The lineage must have no active production or staging generation and no pending activation in progress.
    * `ListLineageActivity` - Returns a paginated, newest-first list of activity events recorded for a certificate lineage.
    * `RenewLineage` - Creates a new head generation for a lineage, generating fresh CSRs for all key types in the lineage's key specs. Any existing head generation is abandoned as part of the renewal.
    * `CompleteLineage` - Adds the second algorithm (e.g. ECDSA) to a `MULTIPLE_STACK` lineage where only one algorithm (e.g. RSA) is currently live on production, creating a new generation with the completed algorithm ready for use.
    * `GetGeneration` - Retrieves a single certificate generation within a lineage, including full algorithm instance details.
    * `ListArchivedGenerations` - Returns the unpaginated list of archived and abandoned generations for a certificate lineage. Optionally accepts an `IncludeAlgorithms` flag to return full algorithm instance details (CSR/signed certificate PEM, issuer, validity dates, etc.) instead of identifier-only fields for each generation's algorithms.
    * `DeleteGeneration` - Permanently deletes a single certificate generation within a lineage. The generation must not be currently deployed on staging or production, and must not be the only generation in the lineage.
    * `UploadSignedCertificate` - Uploads a PEM-encoded signed certificate and optional trust chain for one or more key types of a lineage generation. Optionally accepts an `AutoActivate` list of target networks (`STAGING`/`PRODUCTION`) to immediately promote the generation to those networks after a successful upload.
    * `PromoteLineage` - Promotes a lineage's head generation to one or more networks (`STAGING`/`PRODUCTION`). Defaults to promoting to production only when no networks are given.
    * `RollbackLineage` - Rolls a lineage's production generation back to its previous production generation.
    * `ReplaceStagingLineage` - Replaces the generation currently deployed on staging with the lineage's current production or previous production generation.
    * `GetActivationStatus` - Retrieves the status of a lineage activation request, as returned by `PromoteLineage`, `RollbackLineage`, or `ReplaceStagingLineage`.
    * `ListActivations` - Returns a paginated, newest-first list of activation requests (`PROMOTE`, `ROLLBACK`, or `REPLACE_STAGING`) recorded for a certificate lineage.
    * `ListLineageBindings` - Returns a paginated list of hostname bindings for a certificate lineage, optionally filtered by network and sorted chronologically.

* Cloudlets
  * Added support for the `AkaRuleID` field to all V3 match rule types.

* PAPI
  * Added `CCMCertID` to `Hostname` and `HostnameAdd` to bind a single Cloud Certificates certificate lineage to a property hostname using the `ccmCertId` JSON field.
  * Added `CCMCertID`, `CCMCertLink`, and `CCMCertStatuses` to `HostnameResponseItem`, and added the `CCMCertStatusItem` type, to expose the bound lineage and its deployment statuses.
  * Deprecated `CCMCertificates` and `CCMCertificatesResp`, including their corresponding fields, in favor of `CCMCertID`.

### BUG FIXES:

* General
  * Removed an unmaintained `github.com/mitchellh/go-homedir` dependency, replacing its usage in the `edgegrid` package with the standard library's `os.UserHomeDir()` ([I#227](https://github.com/akamai/AkamaiOPEN-edgegrid-golang/issues/227)).

* PAPI
  * Fixed `GetIncludeActivation` to fail when the API validation summary reports an error, including when no structured validation error can be extracted.

## 14.0.0 (Sep 7, 2026)

### BREAKING CHANGES:

* Datastream
  * `GetDatasetFieldsRequest.ProductID` changed from `*string` to `string` — callers that previously passed a pointer (e.g. `ProductID: ptr.To("value")`) must now pass the value directly (e.g. `ProductID: "value"`), and any pointer dereference on the field must be removed.
  * `GetDatasetFieldsRequest` now has a required `LogType` field — existing code that constructs this struct without `LogType` will fail validation. Valid values are `CDN` and `ANSWERX`.

* DNS
  * Renamed `GetZoneNames` to `ListRecordSetNames` and `GetZoneNameTypes` to `ListRecordSetTypes` to clarify their true purpose of retrieving record set names and types rather than zone names.
  * Renamed `ZoneName` field to `RecordName` in `ListRecordSetTypesRequest` struct to accurately reflect the parameter's semantic meaning.
  * Replaced error variables `ErrGetZoneNames` and `ErrGetZoneNameTypes` with `ErrListRecordSetNames` and `ErrListRecordSetTypes` in recordsets package.
  * Changed `GroupID` field type from `int` to `int64` in `Group` struct.

* EdgeWorkers
  * Changed `GroupID` field type from `int` to `int64` in `EdgeWorkerIDRequestBody`, `CreateEdgeWorkerIDRequest`, and `ListEdgeWorkersIDRequest` structs.
  * Changed `GroupID` field type from `*int` to `*int64` in `GetNamespaceResponse`, `ListEdgeKVNamespacesResponse`, `Namespace`, `NamespaceRequest`, and `UpdateNamespace` structs.

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.

* Appsec
  * (Beta) Added URL Evasion Defense API.
  * Added support for the AI Rules API:
    * `ListAIRules`
    * `GetAIRulesStatus`
    * `GetAIRuleAction`
    * `UpdateAIRulesStatus`
    * `UpdateAIRuleAction`
  * Extended the `GetExportConfiguration` response to include AI rules data for security policies.

* BOTMAN
  * Added `BotAnalyticsSettings` interface containing the following methods:
    * [GetBotAnalyticsSettings](https://techdocs.akamai.com/bot-manager/reference/get-bot-analytics-settings)
    * [UpdateBotAnalyticsSettings](https://techdocs.akamai.com/bot-manager/reference/put-bot-analytics-settings)
  * Added `BotAnalyticsSettingsValues` interface containing the following method:
    * [GetBotAnalyticsSettingsValues](https://techdocs.akamai.com/bot-manager/reference/get-bot-analytics-settings-values)

* DataStream
  * Added support for managing and listing `AnswerX` streams.
  * Added the [`ListAnswerXServiceIDs`](https://techdocs.akamai.com/datastream2/reference/get-answerx-ssids/) method to list `AnswerX` service IDs.
  * Added `AnswerXServiceID` and `AnswerXServiceDetail` types, and the related `AnswerXServiceIDs` fields on `StreamConfiguration`, `DetailedStreamVersion`, `StreamDetails`, and `ListAnswerXServiceIDsResponse`, to support `AnswerX` service IDs in request and response payloads.
  * Extended [`CreateStream`](https://techdocs.akamai.com/datastream2/reference/post-stream-answerx), [`UpdateStream`](https://techdocs.akamai.com/datastream2/reference/put-stream-answerx ), `GetStream`, `DeleteStream`, `ListStreams`, `ActivateStream`, `DeactivateStream`, and `GetActivationHistory` to support `ANSWERX` as a valid `LogType` value.

* DNS
  * Added the `MultiProviderDNSSEC` struct to `ZoneCreate` and `ZoneResponse` structs to support multi-signer DNSSEC configuration on Edge DNS zones.

### BUG FIXES:

* DNS
  * Fixed an issue in the `CreateZone` and `UpdateZone` methods where passing an empty `SignAndServeAlgorithm` field resulted in an API error.

## 13.4.0 (Jul 27, 2026)

### FEATURES/ENHANCEMENTS:

* Cloud Certificates (Beta)
  * Added support for the `GeoClass` field to the following structures:
    * `CreateCertificateRequestBody`
    * `CreateCertificateResponse`
    * `GetCertificateResponse`
    * `ListCertificatesResponse`
    * `UpdateCertificateResponse`
    * `PatchCertificateResponse`

* DataStream
  * Made `ContractID` and `GroupID` optional when creating or updating streams with log type `CDN`. Either or both fields could be omitted for CDN. If `GroupID` was set for CDN, it had to be greater than zero. For non-CDN log types (such as `APPSEC`), `ContractID` remained required on create and update, and `GroupID` remained required on create (must be greater than zero) and was not accepted on update.

* PurgeCache
  * Added methods to the `purgecache` package:
    * [DeleteByURL](https://techdocs.akamai.com/purge-cache/reference/post-delete-url) - Deletes content on the selected URL or ARL.
    * [DeleteByTag](https://techdocs.akamai.com/purge-cache/reference/post-delete-tag) - Deletes content on the selected set of cache tags.
    * [DeleteByCPCode](https://techdocs.akamai.com/purge-cache/reference/post-delete-cpcode) - Deletes content on the selected CP code.
    * [InvalidateByURL](https://techdocs.akamai.com/purge-cache/reference/post-invalidate-url) - Invalidates content on the selected URL or ARL.
    * [InvalidateByTag](https://techdocs.akamai.com/purge-cache/reference/post-invalidate-tag) - Invalidates content on the selected set of cache tags.
    * [InvalidateByCPCode](https://techdocs.akamai.com/purge-cache/reference/post-invalidate-cpcode) - Invalidates content on the selected CP code.
    * [RateLimitStatus](https://techdocs.akamai.com/purge-cache/reference/post-rate-limit-status) - Checks the rate and object limit statuses for a given purge type.

## 13.3.0 (Jun 29, 2026)

### FEATURES/ENHANCEMENTS:

* General
  * Updated various dependencies.

* ClientLists
  * Added support for the `REQUEST_HEADER_NAME_VALUE` client lists type.

* Cloud Access
  * Added support for the new authentication method `G2O` (Akamai Signature Header Authentication).

* Datastream
  * Added support for managing and listing `AppSec` streams in addition to `CDN` streams.
  * Added the [GetAppSecConfigs](https://techdocs.akamai.com/datastream2/reference/get-configs-appsec) method to list Application Security configurations.
  * Added the `LogType` enum and the `LogType` field to stream request and response structures to support `CDN` and `APPSEC` stream operations.
  * Added the `AppSecConfig`, `AppSecConfigID`, and `AppSecConfigDetails` types, along with related `AppSecConfigs` fields, to support Application Security configurations in requests and responses.
  * Updated validation for `DatasetFields` and `Properties` to apply only to `CDN` stream operations.


* Edgeworkers
  * Added sentinel errors `ErrNamespaceNoScheduledDelete` and `ErrNamespaceNotFound`.

### BUG FIXES:

* General
  * Fixed incorrect Authorization header generation for POST requests when `Config.MaxBody` was not set (defaulted to 0).
    `SignRequest` now defaults `MaxBody` to `MaxBodySize` (131072) when the value is 0 or negative.
    ([I#234](https://github.com/akamai/AkamaiOPEN-edgegrid-golang/issues/234)).

### DEPRECATIONS:

* General
  * The `in` parameter of `session.Exec` is deprecated and will be removed in a future release. Please pass body within `*http.Request` instead.

* Edgeworkers
  * Deprecated the `Sync` field in `DeleteEdgeKVNamespaceRequest`.

## 13.2.0 (May 11, 2026)

### FEATURES/ENHANCEMENTS:

* Appsec
  * Relaxed validation of the `UpdatePenaltyBoxRequest` structure to allow the `deny_custom_{custom_deny_id}` value.
  * Added the `ApplyAccountProtectionControls` field to the `UpdatePolicyProtectionsRequest` structure.

* Edgeworkers
  * Added support for the `autoPin` attribute in the Edgeworkers activation requests.

* mTLS Truststore
  * Added the `CASetStatuses` field to the `ListCASetsRequest` structure that allows filtering CA sets by their statuses, including `NOT_DELETED`, `DELETING`, and `DELETED`.
  * Added support for the `RemovalDate` field to the following structures:
    * `CASetResponse`
    * `CreateCASetResponse`
    * `GetCASetResponse`
    * `ListCASetResponse`
    * `CloneCASetResponse`
    * `GetCASetDeletionStatusResponse`
    * `CASetVersion`
    * `CreateCASetVersionResponse`
    * `GetCASetVersionResponse`
    * `CloneCASetVersionResponse`
    * `ListCASetVersionsResponse`
    * `UpdateCASetVersionResponse`
  * Added support for the `CASetVersionStatus` field to the following structures:
    * `CASetVersion`
    * `CreateCASetVersionResponse`
    * `GetCASetVersionResponse`
    * `CloneCASetVersionResponse`
    * `ListCASetVersionsResponse`
    * `UpdateCASetVersionResponse`
  * Added support for the `CASetVersionStatuses` query parameter to the `ListCASetVersions` method to filter CA set versions by their statuses, either `NOT_DELETED` or `DELETED`.
  * Added support for the [DeleteCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/delete-ca-set-version) endpoint.

* PAPI
  * Added the `AccessGroup` field to the `CPCodeDetailResponse` structure, returned by the following methods:
    * `GetCPCodeDetail`
    * `UpdateCPCode`

* Reporting Groups (Beta)
  * Added support for the Reporting Groups API:
    * [CreateReportingGroup](https://techdocs.akamai.com/cp-codes/reference/post-reporting-groups) - Creates a new reporting group.
    * [GetReportingGroup](https://techdocs.akamai.com/cp-codes/reference/get-reporting-group) - Gets details of a specific reporting group.
    * [ListReportingGroups](https://techdocs.akamai.com/cp-codes/reference/get-reporting-groups) - Lists all reporting groups.
    * [ListProducts](https://techdocs.akamai.com/cp-codes/reference/get-reporting-group-products) - Lists products and services assigned to a specific reporting group.
    * [UpdateReportingGroup](https://techdocs.akamai.com/cp-codes/reference/put-reporting-group) - Updates an existing reporting group.
    * [DeleteReportingGroup](https://techdocs.akamai.com/cp-codes/reference/delete-reporting-group) - Deletes a reporting group.
    * [GetReportingGroupsWaterMarkLimits](https://techdocs.akamai.com/cp-codes/reference/get-reporting-groups-watermark-limits) - Gets water-mark limits for reporting groups.
    * [GetCPCodesWaterMarkLimits](https://techdocs.akamai.com/cp-codes/reference/get-cpcodes-watermark-limits) - Gets water-mark limits for CP codes.
  * Added support for the CP Codes API:
    * [ListCPCodes](https://techdocs.akamai.com/cp-codes/reference/get-cpcodes) - Lists CP codes.
    * [GetCPCode](https://techdocs.akamai.com/cp-codes/reference/get-cpcode) - Gets details of a specific CP code.
    * [UpdateCPCode](https://techdocs.akamai.com/cp-codes/reference/put-cpcode) - Updates a specific CP code.

### BUG FIXES:

* Appsec
  * Removed the incorrectly allowed `StatusCreated` response status from the `UpdatePolicyProtections` method.

### Deprecations:

* PAPI
  * Deprecated `GetCPCodeDetail`. Use `reportinggroups.GetCPCode` instead.
  * Deprecated `UpdateCPCode`. Use `reportinggroups.UpdateCPCode` instead.

## 13.1.0 (Mar 30, 2026)

### FEATURES/ENHANCEMENTS:

* General
    * Migrated to Go `1.25`.
    * Adopted toolchain Go `1.25.7`.

* Appsec
  * (Beta) Added WAF Ruleset APIs:
    * [GetWAFPolicyRuleSet](https://techdocs.akamai.com/application-security/reference/get-waf-policy-ruleset-composite)
    * [UpdateWAFPolicyRuleSet](https://techdocs.akamai.com/application-security/reference/patch-waf-policy-ruleset-composite)
  * (Beta) Added URL Protection APIs to manage URL protection policies:
    * [CreateURLProtectionPolicy](https://techdocs.akamai.com/application-security/reference/post-url-protection-policies)
    * [ListURLProtectionPolicies](https://techdocs.akamai.com/application-security/reference/get-url-protection-policies)
    * [GetURLProtectionPolicy](https://techdocs.akamai.com/application-security/reference/get-url-protection-policy)
    * [UpdateURLProtectionPolicy](https://techdocs.akamai.com/application-security/reference/put-url-protection-policy)
    * [RemoveURLProtectionPolicy](https://techdocs.akamai.com/application-security/reference/delete-url-protection-policy)
  * (Beta) Added URL Protection Action APIs to manage actions for URL protection policies:
    * [ListURLProtectionPoliciesActions](https://techdocs.akamai.com/application-security/reference/get-url-protection-policies-actions)
    * [GetURLProtectionPolicyActions](https://techdocs.akamai.com/application-security/reference/get-url-protection-policies-actions)
    * [UpdateURLProtectionPolicyActions](https://techdocs.akamai.com/application-security/reference/put-url-protection-policy-action)
  * (Beta) Updated [ExportConfiguration](https://techdocs.akamai.com/application-security/reference/get-export-config-version) to include `URLProtectionPolicies` and `URLProtectionPoliciesActions`.
  * (Beta) Updated [PolicyProtections](https://techdocs.akamai.com/application-security/reference/get-policy-protections) to support a new attribute `applyUrlProtectionControls`.

* Cloud Access
  * Added support for a new authentication method `VP_QUEUE_IT`.
  * Added a `note` field to the `GetAccessKeyResponse` structure.
  * Deprecated the `AuthenticationMethod` field in the `GetAccessKeyStatusResponse` structure. It is no longer populated by the API and will always be empty. It will be removed in the nearest breaking release.

* Cloud Certificates (Beta)
  * Added support for the `STANDARD_TLS` secure network type.
  * Added support for the `P-384` key size in the ECDSA certificates.

* GTM
  * Updated the default API schema version to `1.7`.
  * Added support for the `StateChangeNotificationWebhook` object in `Property`.

* HAPI
  * Added support for the `HTTPSServiceBinding`:
    * Added the `HTTPSServiceBinding` field to the `EdgeHostname` and `GetEdgeHostnameResponse` structures.
    * Enabled using `/httpsServiceBinding` as the `Path` field with one of the values `H2`, `H3`, or `H2_AND_H3` in the `UpdateEdgeHostnameRequestBody` structure with the `replace` and `add` as the `Op` field.
    * Enabled using `remove` as the `Op` field with the `/httpsServiceBinding` in the `Path` field within the `UpdateEdgeHostnameRequestBody` structure.

* PAPI
  * Added the `HTTPSServiceBinding` field to the `EdgeHostnameGetItem` and `EdgeHostnameCreate` structures.

## 13.0.0 (Feb 23, 2026)

### BREAKING CHANGES:

* Appsec
  * Refactored the `GetConfigurationVersionsResponse.VersionList` structure to use the named `EnvironmentStatus` type for the `Production` and `Staging` fields instead of inline anonymous structures.

* DNS
  * Changed the type of the `TTL` field in the `RecordBody` structure from `int` to `*int` to allow explicitly setting TTL to `0`.

* CPS
  * Renamed the `ErrEnrollmentNotFound` error to `ErrNotFound`.

* PAPI
  * Changed the type of the `CCMCertificates` field into `*CCMCertificatesResp` and the `MTLS` field into `*MTLSResp` in the `HostnameItem` structure.
  * Changed the type of the `CertStatus` field into `CertStatusPatchBucketItem` in the `PatchHostnameItem` structure.
  * Changed the type of the `Items` field into the slice of `HostnameResponseItem` in the `HostnameResponseItems` structure.
  * Removed the `CertStatus`, `DomainOwnershipVerification` and `CCMCertStatus` fields from the `Hostname` structure.
  * Removed the `ECDSACertLink` and `RSACertLink` fields from the `CCMCertificates` structure.
  * Removed the `CASetLink` field from the `MTLS` structure.

### FEATURES/ENHANCEMENTS:

* PAPI
  * Added the `Authorization` field to the `CertStatusItem` structure.

* PAPI Domain Ownership Validation (Beta)
  * Defined constants for the `SYSTEM` and `MANUAL` validation methods.

## 12.3.0 (Jan 19, 2026)

### FEATURES/ENHANCEMENTS:

* General
    * Migrated to Go `1.24`.
    * Updated various dependencies.
    * Adopted toolchain Go `1.24.10`.

* ClientLists
  * Added support for the `DOMAIN` client list type.

* Cloud Access
  * Added support for a new Akamai Video Manager Cloudinary authentication method (`AVM_CLOUDINARY`).

* PAPI Domain Ownership Validation (Beta)
  * Made the `ValidationMethod` field required in the `ValidateDomain` method.
  * Changed the `ValidationMethod` field from a pointer to a value type in the `ValidateDomain` structure.
  * Added the `DomainOwnershipVerification` field to the `Hostname` structure. Details about the domain ownership are visible in the following method responses:
    * `GetPropertyVersionHostnames`
    * `UpdatePropertyVersionHostnames`
    * `PatchPropertyVersionHostnames`
  * Added support for the [ValidateDomainsOwnership](https://techdocs.akamai.com/property-mgr/reference/post-domain-ownership-challenges) method.

* PAPI
  * Added support for the [ListActiveAccountHostnames](https://techdocs.akamai.com/property-mgr/reference/get-hostnames) method.
  * Added support for the [GetAuditHistory](https://techdocs.akamai.com/property-mgr/reference/get-hostname-audit-history) method.
  * Added the `PropertyName` field to the following method responses:
    * `GetPropertyVersionHostnames`
    * `UpdatePropertyVersionHostnames`

* DataStream
  * Added enhancements for Property Manager decoupling. The enhancements enable you to specify the sampling percentage in the stream's create and update requests, and get both the sampling percentage and integration type in the stream's responses (create, update, and read). The changes include:
    * Added the `SamplingPercentage` field to these structures:
        * `DetailedStreamVersion`
        * `StreamConfiguration`
        * `StreamDetails`
    * Added the `IntegrationType` field to these structures:
        * `DetailedStreamVersion`
        * `StreamDetails`
        * `Property`

### BUG FIXES:

* PAPI
    * Relaxed validation of edge hostname domain prefixes to allow beginning those prefixes with a digit in the `akamai_edge_hostname` resource ([I#668](https://github.com/akamai/terraform-provider-akamai/issues/668)).

## 12.2.0 (Nov 10, 2025)

### FEATURES/ENHANCEMENTS:

* Appsec
  * Added an enum value of `StatusInactive` to the `StatusValue` enum when activating APIs.
  * Added new methods `GetHostMoveValidation` and `CreateActivationsWithHostMove`.

* Cloud Certificates (Beta)
  * Added support for the Cloud Certificates API:
    * [CreateCertificate](https://techdocs.akamai.com/ccm/reference/post-certificates) - Creates a third party certificate.
    * [GetCertificate](https://techdocs.akamai.com/ccm/reference/get-cert) - Retrieves a single certificate by its certificate ID.
    * [UpdateCertificate](https://techdocs.akamai.com/ccm/reference/put-cert) - Uploads a PEM-encoded signed certificate and optionally a trust chain and renames or resets the certificate name.
    * [PatchCertificate](https://techdocs.akamai.com/ccm/reference/patch-certificate) - Uploads a PEM-encoded signed certificate and optionally a trust chain and renames or resets the certificate name.
    * [DeleteCertificate](https://techdocs.akamai.com/ccm/reference/delete-certificate) - Deletes a certificate by its certificate ID. Note that only certificates that are not `ACTIVE` can be deleted.
    * [ListCertificates](https://techdocs.akamai.com/ccm/reference/get-certificates) - Lists all certificates that are accessible for the requesting user.
    * [ListCertificateBindings](https://techdocs.akamai.com/ccm/reference/get-single-cert-bindings) - Provides hostname bindings for the given certificate.
    * [ListBindings](https://techdocs.akamai.com/ccm/reference/get-all-cert-bindings) - Provides hostname bindings for certificates accessible to the requesting user, optionally filtered by contract, group, domain, or expiration days.
  * Added support for the `Akamai-RateLimit-Limit` and `Akamai-RateLimit-Remaining` headers in the Cloud Certificates API responses to help monitor and manage the API rate limits.
  * Added support for the `Akamai-RateLimit-Next` header which is returned when the rate limit is exceeded, indicating when the next request can be made.

* Datastream
  * Added support for the `S3-Compatible`, `TrafficPeak`, and `Dynatrace` destinations. See [Supported destinations](https://techdocs.akamai.com/datastream2/v3/reference/destinations).
  * Migrated Datastream APIs from `V2` to `V3` for `CDN` log types. Other log types available in `V3` APIs (`eDNS`, `GTM`, and `Edgeworkers`) are not yet supported.

* PAPI Domain Ownership Validation (Beta)
  * Added support for the Domain Ownership methods:
    * [ListDomains](https://techdocs.akamai.com/domain-validation/reference/get-domains) - Lists available domains.
    * [SearchDomains](https://techdocs.akamai.com/domain-validation/reference/post-search-domains) - Returns the status of specified domains.
    * [AddDomains](https://techdocs.akamai.com/domain-validation/reference/post-domains) - Adds domains to validate.
    * [GetDomain](https://techdocs.akamai.com/domain-validation/reference/get-domain) - Gets details of a specific domain.
    * [DeleteDomain](https://techdocs.akamai.com/domain-validation/reference/delete-domain) - Deletes a domain validation.
    * [DeleteDomains](https://techdocs.akamai.com/domain-validation/reference/delete-domains) - Deletes a batch of domains validation.
    * [ValidateDomains](https://techdocs.akamai.com/domain-validation/reference/post-validate-domains) - Immediately validates the domains using the DNS CNAME, DNS TXT, and HTTP methods.
    * [InvalidateDomain](https://techdocs.akamai.com/domain-validation/reference/post-invalidate-domain) - Invalidates the specified domain.
    * [InvalidateDomains](https://techdocs.akamai.com/domain-validation/reference/post-invalidate-domains) - Invalidates the specified domains.

* PAPI
  * Added new fields for the `Hostname` structure:
    * `CCMCertStatus`
    * `CCMCertificates`
    * `MTLS`
    * `TLSConfiguration`
  * Added new fields for the `HostnameAdd` structure:
    * `MTLS`
    * `TLSConfiguration`
    * `CCMCertificates`
  * Added a new certificate type `CertTypeCCM` for certificates created via Cloud Certificates API.
  * Added fields specific to Cloud Certificates API in the response of the `ListActivePropertyHostnames` method.

## 12.1.0 (Oct 13, 2025)

### FEATURES/ENHANCEMENTS:

* Appsec
    * Added the [GetCustomRuleUsage](https://techdocs.akamai.com/application-security/reference/post-config-custom-rules-usage) method.
    * Added the `GetConfigurationVersion` method to get a specific config version and fixed a bug where the Terraform provider doesn't create a new config version but tries to update it ([I#653](https://github.com/akamai/terraform-provider-akamai/issues/653)).

* Cloud Access
    * Added support for the new authentication method, Akamai Object Storage (`AOS4_HMAC_SHA256`).

* mTLS Truststore (Beta)
  * Enhanced validation rules for these fields:
    * The `CASetName` field in the `CreateCASetRequest` structure now requires 3 to 64 characters.
    * The `CASetNamePrefix` field in the `ListCASetsRequest` structure can be empty or requires 1 to 64 characters.
    * The `Description` field in the `CreateCASetRequest`, `CreateCASetVersionRequestBody`, and `UpdateCASetVersionRequestBody` structures can be null, or it requires 1 to 255 characters.
    * The `NewDescription` field in the `CloneCASetRequest` structure can be null or requires 1 to 255 characters.
  * Added these custom errors:
    * `ErrCASetVersionNotActiveOnNetworkCannotBeDeactivated`
    * `ErrCASetVersionIstActiveOnNetworkCannotBeActivated`
  * Added support for the optional `AssociationType` field in the `ListCASetAssociations` method to filter results based on the association type.
    Possible values are `properties` or `enrollments`. If not specified, all associations are returned.
  * Added the `PropertyLink` field to the `AssociationProperty` structure.
  * Added documentation links for these methods:
    * [CreateCASet](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-ca-set)
    * [CreateCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-ca-set-version)
    * [CloneCASet](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-clone-ca-set)
    * [CloneCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-clone-ca-set-version)
    * [ActivateCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-activate-ca-set-version)
    * [DeactivateCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-deactivate-ca-set-version)
    * [ValidateCertificates](https://techdocs.akamai.com/mtls-edge-truststore/reference/post-validate-certificates)
    * [GetCASet](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-set)
    * [ListCASets](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-sets)
    * [GetCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-set-version)
    * [ListCASetVersions](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-set-versions)
    * [GetCASetVersionCertificates](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-set-version-certificates)
    * [GetCASetVersionActivation](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-deployment-request-details)
    * [ListCASetVersionActivations](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-version-deployment-request-details)
    * [ListCASetActivations](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-deployment-request-for-ca-set)
    * [GetCASetDeletionStatus](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-deletion-request-for-ca-set)
    * [ListCASetActivities](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-set-activities)
    * [ListCASetAssociations](https://techdocs.akamai.com/mtls-edge-truststore/reference/get-ca-set-associations)
    * [UpdateCASetVersion](https://techdocs.akamai.com/mtls-edge-truststore/reference/put-ca-set-version)
    * [DeleteCASet](https://techdocs.akamai.com/mtls-edge-truststore/reference/delete-ca-set)

* PAPI
  * Added the new [PatchPropertyVersionHostnames](https://techdocs.akamai.com/property-mgr/reference/patch-property-version-hostnames) method.

## 12.0.0 (Sep 1, 2025)

### BREAKING CHANGES:

* EdgeKV
  * Replaced the response structure in `GetEdgeKVNamespace` as `*GetNamespaceResponse`.
  * Replaced the response structure in `UpdateEdgeKVNamespace` as `*UpdateNamespaceResponse`.
  * Replaced the `Namespace` field with the `NamespaceRequest` structure in `CreateEdgeKVNamespaceRequest`.

### FEATURES/ENHANCEMENTS:

* Account Protector
  * Added new methods for the Account Protector API (Beta):
    * [ListProtectedOperations](https://techdocs.akamai.com/account-protector/reference/get-account-protection-settings)
    * [UpsertGeneralSettings](https://techdocs.akamai.com/account-protector/reference/put-account-protection-settings)
    * [ListTransactionalEndpoints](https://techdocs.akamai.com/account-protector/reference/get-account-protection)
    * [GetProtectedOperationByID](https://techdocs.akamai.com/account-protector/reference/get-account-protection-op)
    * [CreateProtectedOperations](https://techdocs.akamai.com/account-protector/reference/post-account-protection)
    * [UpdateProtectedOperation](https://techdocs.akamai.com/account-protector/reference/put-account-protection-op)
    * [RemoveProtectedOperation](https://techdocs.akamai.com/account-protector/reference/delete-account-protection-op)
    * [GetUserRiskResponseStrategy](https://techdocs.akamai.com/account-protector/reference/get-user-risk-response-strategy)
    * [UpsertUserRiskResponseStrategy](https://techdocs.akamai.com/account-protector/reference/put-user-risk-response-strategy)
    * [GetUserAllowListID](https://techdocs.akamai.com/account-protector/reference/get-user-allow-list)
    * [UpsertUserAllowListID](https://techdocs.akamai.com/account-protector/reference/put-get-user-allow-list)
    * [DeleteUserAllowListID](https://techdocs.akamai.com/account-protector/reference/delete-get-user-allow-list)

* API Definitions
  * Added support for the API Definitions API (Beta):
    * Endpoints
      * [RegisterEndpoint](https://techdocs.akamai.com/api-definitions/reference/post-endpoints)
      * [RegisterEndpointFromFile](https://techdocs.akamai.com/api-definitions/reference/post-endpoints-file)
      * [ShowEndpoint](https://techdocs.akamai.com/api-definitions/reference/post-endpoint-show)
      * [HideEndpoint](https://techdocs.akamai.com/api-definitions/reference/post-endpoint-hide)
      * [DeleteEndpoint](https://techdocs.akamai.com/api-definitions/reference/delete-endpoint)
      * [ListEndpoints](https://techdocs.akamai.com/api-definitions/reference/get-endpoints)
    * Endpoint versions
      * [ListEndpointVersions](https://techdocs.akamai.com/api-definitions/reference/get-endpoint-versions)
      * [GetEndpointVersion](https://techdocs.akamai.com/api-definitions/reference/get-version-details)
      * [UpdateEndpointVersion](https://techdocs.akamai.com/api-definitions/reference/put-endpoint-version)
      * [CloneEndpointVersion](https://techdocs.akamai.com/api-definitions/reference/post-endpoint-version-clone)
      * [DeleteEndpointVersion](https://techdocs.akamai.com/api-definitions/reference/delete-endpoint-version)
    * Activations
      * [ActivateVersion](https://techdocs.akamai.com/api-definitions/reference/post-endpoint-version-activate)
      * [DeactivateVersion](https://techdocs.akamai.com/api-definitions/reference/post-endpoint-version-deactivate)

* Appsec
  * Added the `Action` field to the `IPGeoNetworkLists` structure to block requests from a specified IP, GEO, or ASN with a `deny` or `custom_deny` action in `blockSpecific` mode.
  * Added the `BlockAllAction` field to the `IPGeoFirewall` and `UpdateIPGeoRequest` structures to block all requests with a `deny` or `custom_deny` action in the IP/GEO except from the `allowedLists` in `blockAll` mode.
  * Added the `IncludeExpiryDetails` field to the `GetRapidRulesRequest` structure.
  * Added the `Expired` and `ExpireInDays` fields to the following structures:
    * `PolicyRapidRule`
    * `RapidRuleDetails`
  * Added ASE Penalty Box methods:
    * `GetAdvancedSettingsAsePenaltyBox`
    * `UpdateAdvancedSettingsAsePenaltyBox`
    * `RemoveAdvancedSettingsAsePenaltyBox`
  * Added JA4 Client TLS Fingerprint methods:
    * [GetAdvancedSettingsJA4Fingerprint](https://techdocs.akamai.com/application-security/reference/get-ja4-fingerprint-settings)
    * [UpdateAdvancedSettingsJA4Fingerprint](https://techdocs.akamai.com/application-security/reference/put-ja4-fingerprint-settings)
    * [RemoveAdvancedSettingsJA4Fingerprint](https://techdocs.akamai.com/application-security/reference/put-ja4-fingerprint-settings)
  * Added the `IncludeJA4FingerprintToSiem` field to the following structures:
    * `GetSiemSettingsResponse`
    * `GetSiemSettingResponse`
    * `UpdateSiemSettingsRequest`
    * `UpdateSiemSettingsResponse`
    * `RemoveSiemSettingsRequest`
    * `RemoveSiemSettingsResponse`
  * Added the `JA4Fingerprint` field to the following structures:
    * `AdvancedOptionsexp`
    * `Siemexp`
    * `JA4Fingerprintexp`
  * Added `ApplyAccountProtectionControls` in all security controls.
  * Added `AccountProtection` in export configuration.
  * Added the `UsernameToSiem` field in SIEM settings.

* ClientLists
  * Added support for `USER` type client lists.
  * Added a new method `TranslateUsernames`.
  * Added a new method [GetClientListItems](https://techdocs.akamai.com/client-lists/reference/get-items).

* EdgeKV
  * Added `ScheduledDeleteTime` and `NamespaceStatus` fields to the following structures:
    * `GetNamespaceResponse`
    * `UpdateNamespaceResponse`

* mTLS Truststore (Beta)
  * Added support for the Mutual TLS Edge Truststore V2 API.
    * `CreateCASet` - Creates a new CA set.
    * `GetCASet` - Fetches details of a CA set.
    * `ListCASets` - Lists all the available CA sets created under the account.
    * `DeleteCASet` - Deletes a CA set.
    * `GetCASetDeletionStatus` - Retrieves a deletion status of a CA set.
    * `ListCASetActivities` - Lists activities of a CA set.
    * `ListCASetAssociations` - Lists properties and enrollments associated with a CA set.
    * `CreateCASetVersion` - Creates a new CA set version.
    * `CloneCASetVersion` - Creates a clone of a CA set version.
    * `GetCASetVersion` - Fetches details of a CA sets version.
    * `ListCASetVersions` - Lists all the available CA set versions created under the account.
    * `UpdateCASetVersion` - Updates a CA sets version.
    * `GetCASetVersionCertificates` - Lists certificates for a CA sets version.
    * `ActivateCASetVersion` - Activates a CA set version.
    * `DeactivateCASetVersion` - Deactivates a CA set version.
    * `GetCASetVersionActivation` - Fetches a CA set version's activation.
    * `ListCASetVersionActivations` - Lists activations for a CA set version.
    * `ListCASetActivations` - Lists activations for a CA set.
    * `CloneCASet` - Clones a CA set.
    * `ValidateCertificates` - Validates a list of certificates.

## 11.1.0 (Aug 4, 2025)

### FEATURES/ENHANCEMENTS:

* ClientLists
  * Added support for deactivation per network:
    * [CreateDeactivation](https://techdocs.akamai.com/client-lists/reference/post-activate-list-1) - Deactivates a client list on the staging or production network.
    * Added the `DEACTIVATE` value to the `clientlists.ActivationAction` enum.
    * Added the `PENDING_DEACTIVATION` and `DEACTIVATED` values to the `clientlists.ActivationStatus` enum.
  * Updated documentation links for these methods:
    * [GetActivation](https://techdocs.akamai.com/client-lists/reference/get-retrieve-activation-status)
    * [GetActivationStatus](https://techdocs.akamai.com/client-lists/reference/get-activation-status)
    * [CreateActivation](https://techdocs.akamai.com/client-lists/reference/post-activate-list)
    * [GetClientLists](https://techdocs.akamai.com/client-lists/reference/get-lists)
    * [GetClientList](https://techdocs.akamai.com/client-lists/reference/get-list)
    * [CreateClientList](https://techdocs.akamai.com/client-lists/reference/post-create-list)
    * [UpdateClientList](https://techdocs.akamai.com/client-lists/reference/put-update-list)
    * [UpdateClientListItems](https://techdocs.akamai.com/client-lists/reference/post-update-items)
    * [DeleteClientList](https://techdocs.akamai.com/client-lists/reference/delete-list)

* EdgeKV
  * Added new methods:
    * [GetNamespaceScheduledDeleteTime](https://techdocs.akamai.com/edgekv/reference/get-scheduled-delete) - Displays the scheduled deletion time for the namespace.
    * [RescheduleNamespaceDelete](https://techdocs.akamai.com/edgekv/reference/put-scheduled-delete) - Reschedules the namespace deletion time.
    * [CancelScheduledNamespaceDelete](https://techdocs.akamai.com/edgekv/reference/delete-scheduled-delete) - Cancels the scheduled namespace deletion by removing the pending delete operation, effectively aborting the deletion process.

* mTLS Keystore
  * Added support for the Mutual TLS Origin Keystore API.
    * [CreateClientCertificate](https://techdocs.akamai.com/mtls-origin-keystore/reference/post-client-cert) - Creates a client certificate with the provided name.
    * [GetClientCertificate](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-cert) - Gets details of a client certificate.
    * [PatchClientCertificate](https://techdocs.akamai.com/mtls-origin-keystore/reference/patch-client-cert) - Updates the client certificate's name or notification emails.
    * [DeleteClientCertificateVersion](https://techdocs.akamai.com/mtls-origin-keystore/reference/delete-client-certificate) - Deletes a client certificate version with the provided certificateId and version.
    * [ListClientCertificates](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-certs) - Lists client certificates under the account.
    * [ListAccountCACertificates](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-ca-certs) - Lists CA certificates under the account.
    * [UploadSignedClientCertificate](https://techdocs.akamai.com/mtls-origin-keystore/reference/post-cert-block) - Uploads a signed `THIRD_PARTY` client certificate.
    * [RotateClientCertificateVersion](https://techdocs.akamai.com/mtls-origin-keystore/reference/post-client-cert-version) - Creates a new version for the client certificate.
    * [ListClientCertificateVersions](https://techdocs.akamai.com/mtls-origin-keystore/reference/get-client-cert-versions) - Lists versions of the client certificate for a specified `certificateID`.

### BUG FIXES:

* IVM
  * Removed `/` at the end of the `ListPolicies`, `ListPolicySets`, and `CreatePolicySet` method URLs ([#660](https://github.com/akamai/terraform-provider-akamai/issues/660)).

## 11.0.0 (May 26, 2025)

### BREAKING CHANGES:
* Appsec
  * Renamed the `ClientIdentifier` field to `ClientIdentifiers` and changed its type from a string to an array of strings in the following structures:
    * `CreateRatePolicyResponse`
    * `UpdateRatePolicyResponse`
    * `RemoveRatePolicyResponse`
    * `GetRatePoliciesResponse`
    * `GetRatePolicyResponse`
    * `GetExportConfigurationResponse`

* IAM
  * Renamed the `EditIPAcl` field to `EditIPACL` in the `APIClientActions` structure.
  * Changed the `IPACL` and `PurgeOptions` fields from value types to pointer types, `*IPACL` and `*PurgeOptions`, in the `CreateAPIClientResponse`, `GetAPIClientResponse` and `UpdateAPIClientResponse` structures.
  * Removed the `ServiceProviderID` field from the `CreateAPIClientResponse`, `GetAPIClientResponse` and `UpdateAPIClientResponse` structures.
  * Removed the following fields from the `CreateAPIClientRequest` and `UpdateAPIClientRequest` structures:
    * From the `APIAccess` structure:
      * `APIName`
      * `Description`
      * `DocumentationURL`
      * `Endpoint`
    * From the `GroupAccess` structure:
      * `GroupName`
      * `IsBlocked`
      * `ParentGroupID`
      * `RoleDescription`
      * `RoleName`
  * Changed the `AccessLevel` field type to a string in the `API` structure.
  * Changed the structure type in the `CreateAPIClientRequest` and `UpdateAPIClientRequest` structures:
    * From `APIAccess` to `APIAccessRequest`.
    * From `GroupAccess` to `GroupAccessRequest`.
  * Changed the structure type in the `ListAllowedCPCodesRequestBody` of `Groups` from `[]AllowedCPCodesGroup` to `[]ClientGroupRequestItem`.

### FEATURES/ENHANCEMENTS:

* Appsec
  * Added the `PenaltyBoxDuration` field to the following structures:
    * `GetRatePoliciesResponse`
    * `GetRatePolicyResponse`
    * `CreateRatePolicyResponse`
    * `UpdateRatePolicyResponse`
    * `RemoveRatePolicyResponse`
    * `GetExportConfigurationResponse`
  * Added the `CounterType` field to the `GetExportConfigurationResponse` structure.
  * Added the `StagingOnly` field in the following structures:
    * `CustomRuleResponse`
    * `CreateCustomRuleResponse`
    * `GetCustomRulesResponse`

* EdgeKV
  * Added a new method [DeleteEdgeKVNamespace](https://techdocs.akamai.com/edgekv/reference/delete-namespace).

* GTM
  * Added support for domain deletion, enabling users to submit requests to delete one or more GTM domains.
  * New endpoints:
    * `DeleteDomains` - submits a request to delete specified domain(s).
    * `GetDeleteDomainsStatus` - retrieves the status of a submitted domain deletion request.
  * Deprecated:
    * `DeleteDomain` – this method is now deprecated and may be removed in a future release.

* IAM
  * Added the `READ`, `CREDENTIAL-READ-ONLY` and `CREDENTIAL-READ-WRITE` values for the `API.AccessLevel` field.

## 10.1.0 (Mar 31, 2025)

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.23`.
  * Updated various dependencies.
  * Adopted toolchain Go `1.23.6` and a semver-compliant Go directive.

* Cloudlets
  * Added new methods:
    * [GetPolicyVersionRule](https://techdocs.akamai.com/cloudlets/v2/reference/get-policy-version-rule)
    * [CreatePolicyVersionRule](https://techdocs.akamai.com/cloudlets/v2/reference/post-policy-version-rules)
    * [UpdatePolicyVersionRule](https://techdocs.akamai.com/cloudlets/v2/reference/put-policy-version-rule)
  * Added new fields for V2, including `AkaRuleID` and `Location` for all the types of match rules.

* PAPI
  * Added name format validations and a size limit for the domain prefix.
  * Added support for the hostname bucket feature. This includes:
    * New endpoints:
      * [ListActivePropertyHostnames](https://techdocs.akamai.com/property-mgr/reference/get-property-hostnames) - Lists active property hostnames.
      * [GetActivePropertyHostnamesDiff](https://techdocs.akamai.com/property-mgr/reference/get-property-hostnames-diff) - Retrieves the property hostnames diff.
      * [ListPropertyHostnameActivations](https://techdocs.akamai.com/property-mgr/reference/get-property-hostname-activations) - Lists property hostname activations.
      * [GetPropertyHostnameActivation](https://techdocs.akamai.com/property-mgr/reference/get-property-hostname-activation) - Gets a property hostname activation.
      * [CancelPropertyHostnameActivation](https://techdocs.akamai.com/property-mgr/reference/delete-property-hostname-activations) - Cancels a pending property hostname activation.
      * [PatchPropertyHostnameBucket](https://techdocs.akamai.com/property-mgr/reference/patch-property-hostnames) - Adds or removes hostnames for a property's hostname bucket.
    * A new `UseHostnameBucket` field in the `CreatePropertyRequest` structure.
    * A new `PropertyType` attribute which is returned when the property is of the `HOSTNAME_BUCKET` type in these endpoints:
      * `GetProperties`
      * `GetProperty`
      * `GetPropertyVersions`
      * `GetPropertyVersion`
      * `GetLatestVersion`

## 10.0.0 (Feb 3, 2025)

### BREAKING CHANGES:

* APPSEC
  * Renamed field `FirewallPolicyIds` to `FirewallPolicyIDs` in the following structures:
    * `Siemexp`
    * `RatePolicyAPISelectors`
    * `GetSiemSettingsResponse`
    * `UpdateSiemSettingsRequest`
    * `RemoveSiemSettingsRequest`
  * Removed the deprecated `NetworkLayerProtection` interface containing these methods:
    * `GetNetworkLayerProtections`
    * `GetNetworkLayerProtection`
    * `UpdateNetworkLayerProtection`
    * `RemoveNetworkLayerProtection`
  * Removed these deprecated methods:
    * `GetExportConfigurations`
    * `GetPenaltyBoxes`
    * `GetRatePolicyAction`
    * `RemovePolicyProtections`
    * `GetSlowPostProtectionSetting`
    * `GetWAFModes`

* BOTMAN
  * Removed the deprecated `ChallengeInterceptionRules` interface containing these methods:
    * `GetChallengeInterceptionRules`
    * `UpdateChallengeInterceptionRules`

* CPS
  * Removed the deprecated `UpdateChange` method.

* IAM
  * Removed the deprecated `UpdateTFA` method.

* Logging
  * Changed logger from apex to the custom interface
    * Logger method differences:
      *  A new method `With` has been added that condenses the apex methods (`WithError`, `WithField`, `WithFields`, `WithDuration`) into one.
          * `WithError`, `WithField`, `WithFields`, `WithDuration` methods are not included in the new logger.
          * The `Entry` ([documentation](https://pkg.go.dev/github.com/apex/log#Entry)) type no longer exists in the new logger, `With` instead of `Entry` returns a new logger instance with new fields.
      * Logging methods (`Fatal`, `Error`, `Warn`, `Info`, `Debug`) can accept key-value pairs in addition to a message,
          * The attribute arguments are processed as follows: If an argument is a string and this is not the last argument, the following argument is treated as the value and the two are combined into an key - value pair. Otherwise, the argument is treated as a value with key "!BADKEY".
          * formatted logging methods (`Fatalf`, `Errorf`, `Warnf`, `Infof`, `Debugf`) remain unchanged.
  * By default `slog` with custom handler is used.
  * `log.Interface` allows users to define default logger with `SetLogger` method and provides option to use different logger backend.
    * Instructions on using different logger backends can be found in `pkg/log/README.md` file
  * Log output structure have changed slightly,
    * Time format was adjusted, logger will use 24-hour clock with milliseconds instead of 12-hour clock used previously.

* Networklists
  * Renamed field `UniqueIds` to `UniqueIDs` in the following structures:
    * `GetNetworkListSubscriptionRequest`
    * `UpdateNetworkListSubscriptionRequest`
    * `RemoveNetworkListSubscriptionRequest`

### FEATURES/ENHANCEMENTS:

* General
  * Migrated to Go `1.22`.
  * Improved formatting of validation errors.
  * Added an ability to return an error for `session.Option`.
  * Improved formatting of validation errors.
  * Updated vulnerable dependencies.
  * Improved code by resolving issues reported by linter.

* APPSEC
  * Added Rapid Rules API Support
    * [GetRapidRules](https://techdocs.akamai.com/application-security/reference/get-rapid-rules)
    * [GetRapidRulesDefaultAction](https://techdocs.akamai.com/application-security/reference/get-rapid-rules-action)
    * [GetRapidRulesStatus](https://techdocs.akamai.com/application-security/reference/get-rapid-rules-status)
    * [UpdateRapidRulesStatus](https://techdocs.akamai.com/application-security/reference/put-rapid-rules-status)
    * [UpdateRapidRulesDefaultAction](https://techdocs.akamai.com/application-security/reference/put-rapid-rules-action)
    * [UpdateRapidRuleActionLock](https://techdocs.akamai.com/application-security/reference/put-rapid-rule-lock)
    * [UpdateRapidRuleAction](https://techdocs.akamai.com/application-security/reference/put-rapid-rule-action)
    * [UpdateRapidRuleException](https://techdocs.akamai.com/application-security/reference/put-rapid-rule-condition-exception)

* PAPI
  * Added the `OriginalInput` parameter in the `GetRuleTreeRequest` to allow returning upgraded content of rules. When omitted it is equal to true, meaning that returned rules are exactly as sent.

### BUG FIXES:

* DNS
  * Fixed an incorrect URL for the `ListGroups` method.

## 9.1.0 (Nov 14, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Added a configurable `WithRetries` option for creating new sessions with global GET retries. It can be configured with these parameters:
    * `retryMax`  - The maximum number of API request retries.
    * `retryWaitMin` - The minimum wait time in `time.Duration` between API requests retries.
    * `retryWaitMax` - The maximum wait time in `time.Duration` between API requests retries.
    * `excludedEndpoints` - The list of path expressions defining endpoints which should be excluded from the retry feature.
  * Added logic responsible for closing the response body in each method.

* APPSEC
  * Added the following content protection fields to `GetExportConfigurationResponse` under the `BotManagement` section:
    * `ContentProtectionRules`
    * `ContentProtectionRuleSequence`
    * `ContentProtectionJavaScriptInjectionRules`
  * Changed `EnabledBotmanSiemEvents` to `*bool` and omitted from the following structures when empty:
    * `GetSiemSettingResponse`
    * `RemoveSiemSettingsRequest`
    * `RemoveSiemSettingsResponse`
    * `UpdateSiemSettingsRequest`
    * `UpdateSiemSettingsResponse`

* DNS
  * Added support for the `OutboundZoneTransfer` field in requests and responses for these methods:
    * `CreateBulkZones`
    * `CreateZone`
    * `GetZone`
    * `ListZones`
    * `UpdateZone`

### BUG FIXES:

* APPSEC
  * Fixed SIEM exception validation for the `Exceptions` field.

* Cloud Access
  * Added a custom error `ErrAccessKeyNotFound` to easier verify if the provided access key does not exist.

## 9.0.0 (Oct 3, 2024)

### BREAKING CHANGES:

* General
  * Consolidated multiple sub-interfaces into a single interface for each sub-provider.
  * Renamed the `NTWRKLISTS` interface to `NetworkList` for the `networklists` provider.
  * Removed the `tools` package in favor of the `ptr` package.

* Cloudaccess
  * Changed naming of the request body fields for the `CreateAccessKeyVersionRequest` structure:
    * From `BodyParams` to `Body`.
    * From `CreateAccessKeyVersionBodyParams` to `CreateAccessKeyVersionRequestBody`.

* Cloudlets
  * Changed naming of the request body fields for the `UpdatePolicyRequest` structure:
    * From `BodyParams` to `Body`.
    * From `UpdatePolicyBodyParams` to `UpdatePolicyRequestBody`.
  * Changed naming of the request body fields for the `ClonePolicyRequest` structure:
    * From `BodyParams` to `Body`.
    * From `ClonePolicyBodyParams` to `ClonePolicyRequestBody`.

* Cloudwrapper
  * Changed naming of the request body field for the `CreateConfigurationRequest` structure:
    * From`CreateConfigurationBody` to `CreateConfigurationRequestBody`.
  * Changed naming of the request body field for the `UpdateConfigurationRequest` structure:
    * From `UpdateConfigurationBody` to `UpdateConfigurationRequestBody`.

* DNS
  * Refactored parameters in these methods:
    * `GetAuthorities` - from (context.Context, string) into (context.Context, `GetAuthoritiesRequest`)
    * `GetNameServerRecordList` - from (context.Context, string) into (context.Context, `GetNameServerRecordListRequest`)
    * `GetRecord` - from (context.Context, string, string, string) into (context.Context, `GetRecordRequest`)
    * `GetRecordList` - from (context.Context, string, string, string) into (context.Context, `GetRecordListRequest`)
    * `CreateRecord` - from (context.Context, *RecordBody, string, ...bool) into (context.Context, `CreateRecordRequest`)
    * `UpdateRecord` - from (context.Context, *RecordBody, string, ...bool) into (context.Context, `UpdateRecordRequest`)
    * `DeleteRecord` - from (context.Context, *RecordBody, string, ...bool) into (context.Context, `DeleteRecordRequest`)
    * `GetRecordSets` - from (context.Context, string, ...RecordSetQueryArgs) into (context.Context, `GetRecordSetsRequest`)
    * `CreateRecordSets` - from (context.Context, *RecordSets, string, ...bool) into (context.Context, `CreateRecordSetsRequest`)
    * `UpdateRecordSets` - from (context.Context, *RecordSets, string, ...bool) into (context.Context, `UpdateRecordSetsRequest`)
    * `ListTSIGKeys` - from (context.Context, *TSIGQueryString) into (context.Context, `ListTSIGKeysRequest`)
    * `GetTSIGKeyZones` - from (context.Context, *TSIGKey) into (context.Context, `GetTSIGKeyZonesRequest`)
    * `GetTSIGKeyAliases` - from (context.Context, string) into (context.Context, `GetTSIGKeyAliasesRequest`)
    * `UpdateTSIGKeyBulk` - from (context.Context, *TSIGKeyBulkPost) into (context.Context, `UpdateTSIGKeyBulkRequest`)
    * `GetTSIGKey` - from (context.Context, string) into (context.Context, `GetTSIGKeyRequest`)
    * `DeleteTSIGKey` - from (context.Context, string) into (context.Context, `DeleteTSIGKeyRequest`)
    * `UpdateTSIGKey` - from (context.Context, *TSIGKey, string) into (context.Context, `UpdateTSIGKeyRequest`)
    * `ListZones` - from (context.Context, ...ZoneListQueryArgs) into (context.Context, `ListZonesRequest`)
    * `GetZone` - from (context.Context, string) into (context.Context, `GetZoneRequest`)
    * `GetChangeList` - from (context.Context, string) into (context.Context, `GetChangeListRequest`)
    * `GetMasterZoneFile` - from (context.Context, string) into (context.Context, `GetMasterZoneFileRequest`)
    * `PostMasterZoneFile` - from (context.Context, string, string) into (context.Context, `PostMasterZoneFileRequest`)
    * `CreateZone` - from (context.Context, *ZoneCreate, ZoneQueryString, ...bool) into (context.Context, `CreateZoneRequest`)
    * `SaveChangeList` - from (context.Context, *ZoneCreate) into (context.Context, `SaveChangeListRequest`)
    * `SubmitChangeList` - from (context.Context, *ZoneCreate) into (context.Context, `SubmitChangeListRequest`)
    * `UpdateZone` - from (context.Context, *ZoneCreate) into (context.Context, `UpdateZoneRequest`)
    * `GetZoneNames` - from (context.Context, string) into (context.Context, `GetZoneNamesRequest`)
    * `GetZoneNameTypes` - from (context.Context, string, string) into (context.Context, `GetZoneNameTypesRequest`)
    * `GetBulkZoneCreateStatus` - from (context.Context, string) into (context.Context, `GetBulkZoneCreateStatusRequest`)
    * `GetBulkZoneDeleteStatus` - from (context.Context, string) into (context.Context, `GetBulkZoneDeleteStatusRequest`)
    * `GetBulkZoneCreateResult` - from (context.Context, string) into (context.Context, `GetBulkZoneCreateResultRequest`)
    * `GetBulkZoneDeleteResult` - from (context.Context, string) into (context.Context, `GetBulkZoneDeleteResultRequest`)
    * `CreateBulkZones` - from (context.Context, *BulkZonesCreate, ZoneQueryString) into (context.Context, `CreateBulkZonesRequest`)
    * `DeleteBulkZones` - from (context.Context, *ZoneNameListResponse, ...bool) into (context.Context, `DeleteBulkZonesRequest`)
    * `GetRdata` - from (context.Context, string, string, string) into (context.Context, `GetRdataRequest`)
  * Refactored the responses in these methods:
    * `GetAuthorities` - from `*AuthorityResponse` into `*GetAuthoritiesResponse`
    * `GetRecord` - `*RecordBody` into `*GetRecordResponse`
    * `GetRecordList` - from `*RecordSetResponse` into `*GetRecordListResponse`
    * `GetRecordSets` - from `*RecordSetResponse` into `*GetRecordSetsResponse`
    * `GetTSIGKey` - from `*TSIGKeyResponse` into `*GetTSIGKeyResponse`
    * `ListTSIGKeys` - from `*TSIGReportResponse` into `*ListTSIGKeysResponse`
    * `GetTSIGKeyZones` - from **`*ZoneNameListResponse` into `*GetTSIGKeyZonesResponse`
    * `GetTSIGKeyAliases` - from `*ZoneNameListResponse` into `*GetTSIGKeyAliasesResponse`
    * `GetZone` - from `*ZoneResponse` into `*GetZoneResponse`
    * `GetChangeList` - from `*ChangeListResponse` into `*GetChangeListResponse`
    * `GetZoneNames` - from `*ZoneNamesResponse` into `*GetZoneNamesResponse`
    * `GetZoneNameTypes` - from `*ZoneNameTypesResponse` into `*GetZoneNameTypesResponse`
    * `GetBulkZoneCreateStatus` - from `*BulkStatusResponse` into `*GetBulkZoneCreateStatusResponse`
    * `GetBulkZoneDeleteStatus` - from `*BulkStatusResponse` into `*GetBulkZoneDeleteStatusResponse`
    * `GetBulkZoneCreateResult` - from `*BulkCreateResultResponse` into `*GetBulkZoneCreateResultResponse`
    * `GetBulkZoneDeleteResult` - from `*BulkDeleteResultResponse` into `*GetBulkZoneDeleteResultResponse`
    * `CreateBulkZones` - from `*BulkZonesResponse` into `*CreateBulkZonesResponse`
    * `DeleteBulkZones` - from `*BulkZonesResponse` into `*DeleteBulkZonesResponse`
  * Removed these interfaces:
    * `Authorities`
    * `Data`
    * `Records`
    * `Recordsets`
    * `TSIGKeys`
    * `Zones`
  * Renamed these methods:
    * From `SaveChangelist` into `SaveChangeList`
    * From `SubmitChangelist` into `SubmitChangeList`
    * From `TSIGKeyBulkUpdate` into `UpdateTSIGKeyBulk`

* EdgeKV
  * For the `CreateEdgeKVAccessTokenRequest` structure, removed the `Expiry` field and added the `RestrictToEdgeWorkerIDs` field.
  * For the `CreateEdgeKVAccessTokenResponse` structure, removed the `Expiry` and `Value` fields, and added these fields:
    * `AllowOnProduction`
    * `AllowOnStaging`
    * `CPCode`
    * `IssueDate`
    * `LatestRefreshDate`
    * `NamespacePermissions`
    * `NextScheduledRefreshDate`
    * `RestrictToEdgeWorkerIDs`
    * `TokenActivationStatus`
  * Added these fields to the `EdgeKVAccessToken` structure:
    * `TokenActivationStatus`
    * `IssueDate`
    * `LatestRefreshDate`
    * `NextScheduledRefreshDate`

* Edgeworkers
  * Changed naming of request body field for this structure:
    * From `EdgeWorkerIDBodyRequest` to `EdgeWorkerIDRequestBody`.

* GTM
  * Refactored parameters in these methods:
    * `ListASMaps` - from (context.Context, string) into (context.Context, `ListASMapsRequest`)
    * `GetASMap` - from (context.Context, string, string) into (context.Context, `GetASMapRequests`)
    * `CreateASMap` - from (context.Context, *ASMap, string) into (context.Context, `CreateASMapRequest`)
    * `UpdateASMap` - from (context.Context, *ASMap, string) into (context.Context, `UpdateASMapRequest`)
    * `DeleteASMap` - from (context.Context, *ASMap, string) into (context.Context, `DeleteASMapRequest`)
    * `ListCIDRMaps` - from (context.Context, string) into (context.Context, `ListCIDRMapsRequest`)
    * `GetCIDRMap` - from (context.Context, string, string) into (context.Context, `GetCIDRMapRequest`)
    * `CreateCIDRMap` - from (context.Context, *CIDRMap, string) into (context.Context, `CreateCIDRMapRequest`)
    * `UpdateCIDRMap` - from (context.Context, *CIDRMap, string) into (context.Context, `UpdateCIDRMapRequest`)
    * `DeleteCIDRMap` - from (context.Context, *CIDRMap, string) into (context.Context, `DeleteCIDRMapRequest`)
    * `ListDatacenters` - from (context.Context, string) into (context.Context, `ListDatacentersRequest`)
    * `GetDatacenter` - from (context.Context, int, string) into (context.Context, `GetDatacenterRequest`)
    * `CreateDatacenter` - from (context.Context, *Datacenter, string) into (context.Context, `CreateDatacenterRequest`)
    * `UpdateDatacenter` - from (context.Context, *Datacenter, string) into (context.Context, `UpdateDatacenterRequest`)
    * `DeleteDatacenter` - from (context.Context, *Datacenter, string) into (context.Context, `DeleteDatacenterRequest`)
    * `GetDomainStatus` - from (context.Context, string) into (context.Context, `GetDomainStatusRequest`)
    * `GetDomain` - from (context.Context, string) into (context.Context, `GetDomainRequest`)
    * `CreateDomain` - from (context.Context, *Domain, map[string]string) into (context.Context, `CreateDomainRequest`)
    * `UpdateDomain` - from (context.Context, *Domain, map[string]string) into (context.Context, `UpdateDomainRequest`)
    * `DeleteDomain` - from (context.Context, *Domain) into (context.Context, `DeleteDomainRequest`)
    * `ListGeoMaps` - from (context.Context, string) into (context.Context, `ListGeoMapsRequest`)
    * `GetGeoMap` - from (context.Context, string, string) into (context.Context, `GetGeoMapRequest`)
    * `CreateGeoMap` - from (context.Context, *GeoMap, string) into (context.Context, `CreateGeoMapRequest`)
    * `UpdateGeoMap` - from (context.Context, *GeoMap, string) into (context.Context, `UpdateGeoMapRequest`)
    * `DeleteGeoMap` - from (context.Context, *GeoMap, string) into (context.Context, `DeleteGeoMapRequest`)
    * `ListProperties` - from (context.Context, string) into (context.Context, `ListPropertiesRequest`)
    * `GetProperty` - from (context.Context, string, string) into (context.Context, `GetPropertyRequest`)
    * `CreateProperty` - from (context.Context, *Property, string) into (context.Context, `CreatePropertyRequest`)
    * `UpdateProperty` - from (context.Context, *Property, string) into (context.Context, `UpdatePropertyRequest`)
    * `DeleteProperty` - from (context.Context, *Property, string) into (context.Context, `DeletePropertyRequest`)
    * `ListResources` - from (context.Context, string) into (context.Context, `ListResourcesRequest`)
    * `GetResource` - from (context.Context, string, string) into (context.Context, `GetResourceRequest`)
    * `CreateResource` - from (context.Context, *Resource, string) into (context.Context, `CreateResourceRequest`)
    * `UpdateResource` - from (context.Context, *Resource, string) into (context.Context, `UpdateResourceRequest`)
    * `DeleteResource` - from (context.Context, *Resource, string) into (context.Context, `DeleteResourceRequest`)
  * Refactored the responses in these methods:
    * `ListASMaps` - from `[]*ASMap` into `[]ASMap`
    * `GetASMap` - from`*ASMap` into `*GetASMapResponse`
    * `CreateASMap` - from `*ASMapResponse` into `*CreateASMapResponse`
    * `UpdateASMap` - from `*ResponseStatus` into `*UpdateASMapResponse`
    * `DeleteASMap` - from`*ResponseStatus` into `*DeleteASMapResponse`
    * `ListCIDRMaps` - from `[]*CIDRMap` into `[]CIDRMap`
    * `GetCIDRMap` - from `*CIDRMap` into `*GetCIDRMapResponse`
    * `CreateCIDRMap` - from `*CIDRMapResponse` into `*CreateCIDRMapResponse`
    * `UpdateCIDRMap` - from `*ResponseStatus` into `*UpdateCIDRMapResponse`
    * `DeleteCIDRMap` - from `*ResponseStatus` into `*DeleteCIDRMapResponse`
    * `ListDatacenters` - from `[]*Datacenter` into `[]Datacenter`
    * `CreateDatacenter` - from `*DatacenterResponse` into `*CreateDatacenterResponse`
    * `UpdateDatacenter` - from `*ResponseStatus` into `*UpdateDatacenterResponse`
    * `DeleteDatacenter` - from `*ResponseStatus` into `*DeleteDatacenterResponse`
    * `ListDomains` - from `[]*DomainItem` into `[]DomainItem`
    * `GetDomain` - `*Domain` into `*GetDomainResponse`
    * `CreateDomain` - from `*DomainResponse` into `*CreateDomainResponse`
    * `UpdateDomain` - from `*ResponseStatus` into `*UpdateDomainResponse`
    * `DeleteDomain` - `*ResponseStatus` into `*DeleteDomainResponse`
    * `GetDomainStatus` - from `*ResponseStatus` into `*GetDomainStatusResponse`
    * `ListGeoMaps` - from `[]*GeoMap` into `[]GeoMap`
    * `GetGeoMap` - from `*GeoMap` into `*GetGeoMapResponse`
    * `CreateGeoMap` - from `*GeoMapResponse` into `*CreateGeoMapResponse`
    * `UpdateGeoMap` - from `*ResponseStatus` into `*UpdateGeoMapResponse`
    * `DeleteGeoMap` - from `*ResponseStatus` into `*DeleteGeoMapResponse`
    * `ListProperties` - from `[]*Property` into `[]Property`
    * `GetProperty` - from `*Property` into `*GetPropertyResponse`
    * `CreateProperty` - from `*PropertyResponse` into `*CreatePropertyResponse`
    * `UpdateProperty` - from `*ResponseStatus` into `*UpdatePropertyResponse`
    * `DeleteProperty` - from `*ResponseStatus` into `*DeletePropertyResponse`
    * `ListResources` - from `[]*Resource` into `[]Resource`
    * `GetResource` - from `*Resource` into `*GetResourceResponse`
    * `CreateResource` - from `*ResourceResponse` into `*CreateResourceResponse`
    * `UpdateResource` - from `*ResponseStatus` into `*UpdateResourceResponse`
    * `DeleteResource` - from `*ResponseStatus` into `*DeleteResourceResponse`
  * Extended the response for these methods - previously only the status was returned, now the status and resource are returned:
    * `UpdateASMap`
    * `DeleteASMap`
    * `UpdateCIDRMap`
    * `DeleteCIDRMap`
    * `UpdateDatacenter`
    * `DeleteDatacenter`
    * `UpdateDomain`
    * `UpdateGeoMap`
    * `DeleteGeoMap`
    * `UpdateProperty`
    * `DeleteProperty`
    * `UpdateResource`
    * `DeleteResource`
  * Removed these interfaces:
    * `ASMaps`
    * `CIDRMaps`
    * `Datacenters`
    * `Domains`
    * `GeoMaps`
    * `Properties`
    * `Resources`

* IAM
  * Migrated V2 endpoints to V3.
  * Improved date handling to use `time.Time` instead of `string`.
    * Changed field types in these structures:
      * `Users`
        * `LastLoginDate`. Changed the field data type from `string` to `time.Time`.
        * `PasswordExpiryDate`. Changed the field data type from `string` to `time.Time`.
      * `UserListItem`
        * `LastLoginDate`. Changed the field data type from `string` to `time.Time`.
      * `Role`
        * `CreatedDate`. Changed the field data type from `string` to `time.Time`.
        * `ModifiedDate`. Changed the field data type from `string` to `time.Time`.
      * `RoleUser`
        * `LastLoginDate`. Changed the field data type from `string` to `time.Time`.
      * `GroupUser`
        * `LastLoginDate`. Changed the field data type from `string` to `time.Time`.
  * Changed the `Notifications` field to a pointer type in these structures:
    * `CreateUserRequest`
    * `UpdateUserNotificationsRequest`
  * Added the required `AdditionalAuthentication` field to the `CreateUserRequest` method.
  * Made the `Notifications` field required in the `UpdateUserNotifications` method.

* PAPI
  * Removed the `rule_format` and `product_id` fields from the `Property` structure, as this information is populated in the `GetPropertyVersion` method.

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `Exceptions` field to these structures:
    * `GetSiemSettingsResponse`
    * `GetSiemSettingResponse`
    * `UpdateSiemSettingsRequest`
    * `UpdateSiemSettingsResponse`
  * Added the `Source` field to the `GetExportConfigurationRequest` structure and the `TargetProduct` field to the `GetExportConfigurationResponse` structure.

* IAM
  * Updated these structures:
    * `User` with the `AdditionalAuthenticationConfigured` and `Actions` parameters.
    * `UserListItem` with the `AdditionalAuthenticationConfigured` and `AdditionalAuthentication` parameters.
    * `UserBasicInfo` with the `AdditionalAuthentication` parameter.
    * `UserActions` with the `CanGenerateBypassCode` parameter.
    * `UserNotificationOptions` with the `APIClientCredentialExpiry` parameter.
  * Added new methods:
    * [UpdateMFA](https://techdocs.akamai.com/iam-api/reference/put-user-profile-additional-authentication)
    * [ResetMFA](https://techdocs.akamai.com/iam-api/reference/put-ui-identity-reset-additional-authentication)
  * Added API Client Credentials methods:
    * [CreateYourCredential](https://techdocs.akamai.com/iam-api/reference/post-self-credentials) and [CreateCredential](https://techdocs.akamai.com/iam-api/reference/post-client-credentials)
    * [GetYourCredential](https://techdocs.akamai.com/iam-api/reference/get-self-credential) and [GetCredential](https://techdocs.akamai.com/iam-api/reference/get-client-credential)
    * [UpdateYourCredential](https://techdocs.akamai.com/iam-api/reference/put-self-credential) and [UpdateCredential](https://techdocs.akamai.com/iam-api/reference/put-client-credential)
    * [DeleteYourCredential](https://techdocs.akamai.com/iam-api/reference/delete-self-credential) and [DeleteCredential](https://techdocs.akamai.com/iam-api/reference/delete-client-credential)
    * [ListYourCredentials](https://techdocs.akamai.com/iam-api/reference/get-self-credentials) and [ListCredentials](https://techdocs.akamai.com/iam-api/reference/get-client-credentials)
    * [DeactivateYourCredential](https://techdocs.akamai.com/iam-api/reference/post-self-credential-deactivate) and [DeactivateCredential](https://techdocs.akamai.com/iam-api/reference/post-client-credential-deactivate)
    * [DeactivateYourCredentials](https://techdocs.akamai.com/iam-api/reference/post-self-credentials-deactivate) and [DeactivateCredentials](https://techdocs.akamai.com/iam-api/reference/post-client-credentials-deactivate)
  * Added the `UserStatus` and `AccountID` parameters to the `User` structure.
  * Added the [GetPasswordPolicy](https://techdocs.akamai.com/iam-api/reference/get-common-password-policy) method to get a password policy for an account.
  * Added Helper APIs:
    * [ListAllowedCPCodes](https://techdocs.akamai.com/iam-api/reference/post-api-clients-users-allowed-cpcodes)
    * [ListAuthorizedUsers](https://techdocs.akamai.com/iam-api/reference/get-api-clients-users)
    * [ListAllowedAPIs](https://techdocs.akamai.com/iam-api/reference/get-api-clients-users-allowed-apis)
    * [ListAccessibleGroups](https://techdocs.akamai.com/iam-api/reference/get-api-clients-users-group-access)
  * Added new methods:
    * [ListUsersForProperty](https://techdocs.akamai.com/iam-api/reference/get-property-users)
    * [BlockUsers](https://techdocs.akamai.com/iam-api/reference/put-property-users-block)
    * [DisableIPAllowlist](https://techdocs.akamai.com/iam-api/reference/post-allowlist-disable)
    * [EnableIPAllowlist](https://techdocs.akamai.com/iam-api/reference/post-allowlist-enable)
    * [GetIPAllowlistStatus](https://techdocs.akamai.com/iam-api/reference/get-allowlist-status)
    * `ListAccountSwitchKeys` based on [ListAccountSwitchKeys](https://techdocs.akamai.com/iam-api/reference/get-client-account-switch-keys) and [ListYourAccountSwitchKeys](https://techdocs.akamai.com/iam-api/reference/get-self-account-switch-keys)
    * `LockAPIClient` based on [LockAPIClient](https://techdocs.akamai.com/iam-api/reference/put-lock-api-client) and [LockYourAPIClient](https://techdocs.akamai.com/iam-api/reference/put-lock-api-client-self)
    * [UnlockAPIClient](https://techdocs.akamai.com/iam-api/reference/put-unlock-api-client)
    * [ListAPIClients](https://techdocs.akamai.com/iam-api/reference/get-api-clients)
    * [CreateAPIClient](https://techdocs.akamai.com/iam-api/reference/post-api-clients)
    * `GetAPIClient` based on [GetAPIClient](https://techdocs.akamai.com/iam-api/reference/get-api-client) and [GetYourAPIClient](https://techdocs.akamai.com/iam-api/reference/get-api-client-self)
    * `UpdateAPIClient` based on [UpdateAPIClient](https://techdocs.akamai.com/iam-api/reference/put-api-clients) and [UpdateYourAPIClient](https://techdocs.akamai.com/iam-api/reference/put-api-clients-self)
    * `DeleteAPIClient` based on [DeleteAPIClient](https://techdocs.akamai.com/iam-api/reference/delete-api-client) and [DeleteYourAPIClient](https://techdocs.akamai.com/iam-api/reference/delete-api-client-self)
    * [ListCIDRBlocks](https://techdocs.akamai.com/iam-api/reference/get-allowlist)
    * [CreateCIDRBlock](https://techdocs.akamai.com/iam-api/reference/post-allowlist)
    * [GetCIDRBlock](https://techdocs.akamai.com/iam-api/reference/get-allowlist-cidrblockid)
    * [UpdateCIDRBlock](https://techdocs.akamai.com/iam-api/reference/put-allowlist-cidrblockid)
    * [DeleteCIDRBlock](https://techdocs.akamai.com/iam-api/reference/delete-allowlist-cidrblockid)
    * [ValidateCIDRBlock](https://techdocs.akamai.com/iam-api/reference/get-allowlist-validate)

## 8.4.0 (Aug 22, 2024)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `ClientLists` field to the `RuleConditions` and `AttackGroupConditions` structures.
  * Added the `RequestBodyInspectionLimitOverride` field to these structures:
    * `GetAdvancedSettingsRequestBodyResponse`
    * `UpdateAdvancedSettingsRequestBodyRequest`
    * `UpdateAdvancedSettingsRequestBodyResponse`
    * `RemoveAdvancedSettingsRequestBodyRequest`
    * `RemoveAdvancedSettingsRequestBodyResponse`

* IAM
  * Added new methods:
    * [GetProperty](https://techdocs.akamai.com/iam-api/reference/get-property)
    * [ListProperties](https://techdocs.akamai.com/iam-api/reference/get-properties)
    * [MoveProperty](https://techdocs.akamai.com/iam-api/reference/put-property)
    * `MapPropertyIDToName` - to provide a property name for a given IAM property ID

* PAPI
  * Added a new method `MapPropertyNameToID` to provide a PAPI property ID for a given property name.

## 8.3.0 (July 09, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Added the `To` utility function in the `ptr` package to facilitate creating value pointers.

* BOTMAN
  * Added Content Protection APIs:
    * [CreateContentProtectionRule](https://techdocs.akamai.com/content-protector/reference/post-content-protection-rule)
    * [GetContentProtectionRuleList](https://techdocs.akamai.com/content-protector/reference/get-content-protection-rules)
    * [GetContentProtectionRule](https://techdocs.akamai.com/content-protector/reference/get-content-protection-rule)
    * [UpdateContentProtectionRule](https://techdocs.akamai.com/content-protector/reference/put-content-protection-rule)
    * [RemoveContentProtectionRule](https://techdocs.akamai.com/content-protector/reference/delete-content-protection-rule)
    * [GetContentProtectionRuleSequence](https://techdocs.akamai.com/content-protector/reference/get-content-protection-rule-sequence)
    * [UpdateContentProtectionRuleSequence](https://techdocs.akamai.com/content-protector/reference/put-content-protection-rule-sequence)
    * [GetContentProtectionJavaScriptInjectionRuleList](https://techdocs.akamai.com/content-protector/reference/get-content-protection-javascript-injection-rules)
    * [GetContentProtectionJavaScriptInjectionRule](https://techdocs.akamai.com/content-protector/reference/get-content-protection-javascript-injection-rule)
    * [CreateContentProtectionJavaScriptInjectionRule](https://techdocs.akamai.com/content-protector/reference/post-content-protection-javascript-injection-rule)
    * [UpdateContentProtectionJavaScriptInjectionRule](https://techdocs.akamai.com/content-protector/reference/put-content-protection-javascript-injection-rule)
    * [RemoveContentProtectionJavaScriptInjectionRule](https://techdocs.akamai.com/content-protector/reference/delete-content-protection-javascript-injection-rule)

* Added Cloud Access Manager API support:
  * Access Keys
    * [GetAccessKeyStatus](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-key-create-request)
    * [CreateAccessKey](https://techdocs.akamai.com/cloud-access-mgr/reference/post-access-key)
    * [GetAccessKey](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-key)
    * [ListAccessKeys](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-keys)
    * [UpdateAccessKey](https://techdocs.akamai.com/cloud-access-mgr/reference/put-access-key)
    * [DeleteAccessKey](https://techdocs.akamai.com/cloud-access-mgr/reference/delete-access-key)
  * Access Key Versions
    * [GetAccessKeyVersionStatus](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-key-version-create-request)
    * [GetAccessKeyVersion](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-key-version)
    * [CreateAccessKeyVersion](https://techdocs.akamai.com/cloud-access-mgr/reference/post-access-key-version)
    * [ListAccessKeyVersions](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-key-versions)
    * [DeleteAccessKeyVersion](https://techdocs.akamai.com/cloud-access-mgr/reference/delete-access-key-version)
  * Properties using Access Key
    * [LookupProperties](https://techdocs.akamai.com/cloud-access-mgr/reference/get-access-key-version-properties)
    * [GetAsyncPropertiesLookupID](https://techdocs.akamai.com/cloud-access-mgr/reference/get-async-version-property-lookup)
    * [PerformAsyncPropertiesLookup](https://techdocs.akamai.com/cloud-access-mgr/reference/get-property-lookup)

* DNS
  * Added the [GetZonesDNSSecStatus](https://techdocs.akamai.com/edge-dns/reference/post-zones-dns-sec-status) method returning the current DNSSEC status for one or more zones.

### Deprecations

* Deprecated these functions in the `tools` package (use `ptr.To` instead):
  * `BoolPtr`
  * `IntPtr`
  * `Int64Ptr`
  * `Float32Ptr`
  * `Float64Ptr`
  * `StringPtr`

## 8.2.0 (May 21, 2024)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `CounterType` field to the `CreateRatePolicyResponse`, `UpdateRatePolicyResponse`, `RemoveRatePolicyResponse`, `GetRatePoliciesResponse`, and `GetRatePolicyResponse` structures to support managing the rate policy counter type.

* BOTMAN
  * Added the [GetCustomBotCategoryItemSequence](https://techdocs.akamai.com/bot-manager/reference/get-custom-bot-category-item-sequence) and [UpdateCustomBotCategoryItemSequence](https://techdocs.akamai.com/bot-manager/reference/put-custom-bot-category-item-sequence) methods.

* HAPI
  * Added a new method to return a certificate for an edge hostname.
    * [GetCertificate](https://techdocs.akamai.com/edge-hostnames/reference/get-edge-hostname-certificate)
  * Added the `ProductID`, `MapAlias`, and `UseCases` fields to the `GetEdgeHostnameResponse` structure.

### BUG FIXES:

* APPSEC
  * Updated the `Override` field in these structures from a pointer to a value type within the `AdvancedSettingsAttackPayloadLogging` interface:
    * `GetAdvancedSettingsAttackPayloadLoggingResponse`
    * `UpdateAdvancedSettingsAttackPayloadLoggingResponse`
    * `RemoveAdvancedSettingsAttackPayloadLoggingRequest`
    * `RemoveAdvancedSettingsAttackPayloadLoggingResponse`
      This update was made to address a drift issue related to the policy level settings.
  * Omitted `Prefetch` within `AdvancedOptions` in the `GetExportConfigurationResponse` structure when empty.

* CLOUDLETS
  * Added validation that `ObjectMatchValue` is not supported with `MatchType` `query` in `MatchRuleER` ([#535](https://github.com/akamai/terraform-provider-akamai/issues/535)).

## 8.1.0 (April 11, 2024)

### FEATURES/ENHANCEMENTS:

* DNS
  * Modified the `ParseRData` method to remove priority, weight, and port from targets **only** when those values are same for all `SRV` targets.
    Otherwise, targets are returned untouched and `priority`, `weight`, and `port` in the map are not populated.

* Image and Video Manager
  * Added `SmartCrop` transformation.

## 8.0.0 (March 19, 2024)

### BREAKING CHANGES:

* Migrated to go 1.21.

* CPS
  * Split the request and response structures for create and update enrollment operations.

* DNS
  * Renamed these structures:
    * `RecordsetQueryArgs` into `RecordSetQueryArgs`
    * `Recordsets` into `RecordSets`
    * `Recordset` into `RecordSet`
    * `MetadataH` into `Metadata`
  * Renamed these fields:
    * `GroupId` into `GroupID` in `ListGroupRequest`
    * `Recordsets` into `RecordSets` in `RecordSetResponse`
    * `ContractIds` into `ContractIDs` in `TSIGQueryString`
    * `Gid` into `GID` in `TSIGQueryString` and `TSIGReportMeta`
    * `TsigKey` into `TSIGKey` in `ZoneCreate` and `ZoneResponse`
    * `VersionId` into `VersionID` in `ZoneResponse`
    * `RequestId` into `RequestID` in `BulkZonesResponse`, `BulkStatusResponse`, `BulkCreateResultResponse`, and `BulkDeleteResultResponse`
  * Renamed the `RecordSets` interface into `Recordsets`.
  * Renamed these methods:
    * `ListTsigKeys` into `ListTSIGKeys`
    * `GetTsigKeyZones` into `GetTSIGKeyZones`
    * `GetTsigKeyAliases` into `GetTSIGKeyAliases`
    * `TsigKeyBulkUpdate` into `TSIGKeyBulkUpdate`
    * `GetTsigKey` into `GetTSIGKey`
    * `DeleteTsigKey` into `DeleteTSIGKey`
    * `UpdateTsigKey` into `UpdateTSIGKey`
    * `GetRecordsets` into `GetRecordSets`
    * `CreateRecordsets` into `CreateRecordSets`
    * `UpdateRecordsets` into `UpdateRecordSets`
  * Deleted these methods:
    * `NewAuthorityResponse`
    * `NewChangeListResponse`
    * `NewRecordBody`
    * `NewRecordSetResponse`
    * `NewTsigKey`
    * `NewTsigQueryString`
    * `NewZone`
    * `NewZoneQueryString`
    * `NewZoneResponse`
    * `RecordToMap`
  * Unexported these methods:
    * `FullIPv6`
    * `PadCoordinates`
    * `ValidateZone`

* GTM
  * Renamed these structures:
    * `AsAssignment` into `ASAssignment`
    * `AsMap` into `ASMap`
    * `AsMapList` into `ASMapList`
    * `CidrAssignment` into `CIDRAssignment`
    * `CidrMap` into `CIDRMap`
    * `CidrMapList` into `CIDRMapList`
    * `CidrMapResponse` into `CIDRMapResponse`
    * `AsMapResponse` into `ASMapResponse`
    * `HttpHeader` into `HTTPHeader`
  * Renamed these fields:
    * `AsNumbers` into `ASNumbers` in `ASAssignment`
    * `AsMapItems` into `ASMapItems` in `ASMapList`
    * `CidrMapItems` into `CIDRMapItems` in `CIDRMapList`
    * `ChangeId` into `ChangeID` in `ResponseStatus`
    * `DatacenterId` into `DatacenterID` in `DatacenterBase`, `Datacenter`, `TrafficTarget`, and `ResourceInstance`
    * `AsMaps` into `ASMaps` in `Domain`
    * `DefaultSslClientPrivateKey` into `DefaultSSLClientPrivateKey` in `Domain`
    * `CnameCoalescingEnabled` into `CNameCoalescingEnabled` in `Domain`
    * `CidrMaps` into `CIDRMaps` in `Domain`
    * `DefaultSslClientCertificate` into `DefaultSSLClientCertificate` in `Domain`
    * `AcgId` into `AcgID` in `DomainItem`
    * `HttpError3xx` into `HTTPError3xx` in `LivenessTest`
    * `HttpError4xx` into `HTTPError4xx` in `LivenessTest`
    * `HttpError5xx` into `HTTPError5xx` in `LivenessTest`
    * `SslClientPrivateKey` into `SSLClientPrivateKey` in `LivenessTest`
    * `SslClientCertificate` into `SSLClientCertificate` in `LivenessTest`
    * `HttpHeaders` into `HTTPHeaders` in `LivenessTest`
    * `Ipv6` into `IPv6` in `Property`
    * `BackupIp` into `BackupIP` in `Property`
  * Renamed the `CidrMaps` interface into `CIDRMaps`.
  * Renamed these methods:
    * `ListAsMaps` into `ListASMaps`
    * `GetAsMap` into `GetASMap`
    * `CreateAsMap` into `CreateASMap`
    * `DeleteAsMap` into `DeleteASMap`
    * `UpdateAsMap` into `UpdateASMap`
    * `ListCidrMaps` into `ListCIDRMaps`
    * `GetCidrMap` into `GetCIDRMap`
    * `CreateCidrMap` into `CreateCIDRMap`
    * `DeleteCidrMap` into `DeleteCIDRMap`
    * `UpdateCidrMap` into `UpdateCIDRMap`
  * Deleted these methods:
    * `NewASAssignment`
    * `NewAsMap`
    * `NewCidrAssignment`
    * `NewCidrMap`
    * `NewDatacenter`
    * `NewDatacenterBase`
    * `NewDatacenterResponse`
    * `NewDefaultDatacenter`
    * `NewDomain`
    * `NewGeoAssignment`
    * `NewHttpHeader`
    * `NewGeoMap`
    * `NewLivenessTest`
    * `NewLoadObject`
    * `NewProperty`
    * `NewResource`
    * `NewResourceInstance`
    * `NewResponseStatus`
    * `NewStaticRRSet`
    * `NewTrafficTarget`

### FEATURES/ENHANCEMENTS:

* Added the default value of `application/json` for the `Accept` header for all requests sent to API.

* APPSEC
  * Added the `PenaltyBoxConditions` API - read and update.
  * Added the `EvalPenaltyBoxConditions` API - read and update.

* CPS
  * Added the `ID`, `OrgID`, `ProductionSlots`, `StagingSlots`, and `AssignedSlots` fields to the response structures of the `GetEnrollment` and `ListEnrollment` operations.

* GTM
  * Added new fields:
    * `SignAndServe` and `SignAndServeAlgorithm` for the `Domain`
    * `HTTPMethod`, `HTTPRequestBody`, `Pre2023SecurityPosture`, and `AlternateCACertificates` for the `LivenessTest` in `Property`
    * `Precedence` for `TrafficTarget` in `Property`
  * Enhanced error details by adding the `Errors` field in the `Error` structure.
  * Added support for the creation of the `ranked-failover` properties.

### BUG FIXES:

* DNS
  * Removed the `DeleteZone` method that was not working.
*
* PAPI
  * Updated the documentation link for the `GetProperties` method.

## 7.6.1 (February 14, 2024)

### BUG FIXES:

* Edgeworkers
  * Fixed the case when not providing an optional `note` field in the `ActivateVersion` method would cause activation to fail.

## 7.6.0 (February 8, 2024)

### FEATURES/ENHANCEMENTS:

* General
  * Enhanced error handling when Error is not in standard format.

* Added Cloudlets V3 API support.
  * Cloudlet Info
    * [ListCloudlets](https://techdocs.akamai.com/cloudlets/reference/get-cloudlets)
  * Policies
    * [ListPolicies](https://techdocs.akamai.com/cloudlets/reference/get-policies)
    * [CreatePolicy](https://techdocs.akamai.com/cloudlets/reference/post-policy)
    * [DeletePolicy](https://techdocs.akamai.com/cloudlets/reference/delete-policy)
    * [GetPolicy](https://techdocs.akamai.com/cloudlets/reference/get-policy)
    * [UpdatePolicy](https://techdocs.akamai.com/cloudlets/reference/put-policy)
    * [ClonePolicy](https://techdocs.akamai.com/cloudlets/reference/post-policy-clone)
  * Policy Properties
    * [ListActivePolicyProperties](https://techdocs.akamai.com/cloudlets/reference/get-policy-properties)
  * Policy Versions
    * [ListPolicyVersions](https://techdocs.akamai.com/cloudlets/reference/get-policy-versions)
    * [GetPolicyVersion](https://techdocs.akamai.com/cloudlets/reference/get-policy-version)
    * [CreatePolicyVersion](https://techdocs.akamai.com/cloudlets/reference/post-policy-version)
    * [DeletePolicyVersion](https://techdocs.akamai.com/cloudlets/reference/delete-policy-version)
    * [UpdatePolicyVersion](https://techdocs.akamai.com/cloudlets/reference/put-policy-version)
  * Policy Activations
    * [ListPolicyActivations](https://techdocs.akamai.com/cloudlets/reference/get-policy-activations)
    * [GetPolicyActivation](https://techdocs.akamai.com/cloudlets/reference/get-policy-activation)
    * [ActivatePolicy and DeactivatePolicy](https://techdocs.akamai.com/cloudlets/reference/post-policy-activations)
  * Supported cloudlet types
    * API Prioritization (AP)
    * Application Segmentation (AS)
    * Edge Redirector (ER)
    * Forward Rewrite (FR)
    * Phased Release (PR aka CD)
    * Request Control (RC aka IG)

* DNS
  * Added the `ListGroups` method.
    * [ListGroups](https://techdocs.akamai.com/edge-dns/reference/get-data-groups)

* Edgeworkers
  * Added the `note` field to the `Activation` and `ActivateVersion` structures for EdgeWorkers Activation.

* GTM
  * Added new fields to the `DomainItem` structure.

* IVM
  * Extended `OutputImage` for support of `AllowPristineOnDownsize` and `PreferModernFormats`.
  * Extended `PolicyInputImage` for support of `ServeStaleDuration`.
  * Extended `RolloutInfo` for support of `ServeStaleEndTime`.

### BUG FIXES:

* APPSEC
  * Added the `updateLatestNetworkStatus` query parameter in the `GetActivations` request to resolve drift on manual changes to infrastructure.

## 7.5.0 (November 28, 2023)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `ASNControls` field to the UpdateIPGeoRequest` and `IPGeoFirewall` structures to support firewall blocking by ASN client lists.

* BOTMAN
  * Added the API support for Custom Code - read and update.

## 7.4.0 (October 24, 2023)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Updated the `GetExportConfigurationResponse` structure to export the rate policy `burstWindow` and `condition` fields.

* Cloudlets
  * Added the `MatchesAlways` field to the ER cloudlet.

* IAM
  * Phone number is no longer required for IAM user for the `CreateUser` and `UpdateUserInfo` methods.

## 7.3.0 (September 19, 2023)

### FEATURES/ENHANCEMENTS:

* ClientLists
  * Updated the `GetClientListResponse` and `UpdateClientListResponse` structures to include the `GroupID` field.

* GTM
  * Added a custom error `ErrNotFound` that can be used to check if GTM API returned a 404 not found.

* HAPI
  * Added `GetChangeRequest`.

* Updated the `yaml.v3` dependency.

## 7.2.1 (August 25, 2023)

### BUG FIXES:

* CloudWrapper
  * Fixed the build for 32-bit systems.

## 7.2.0 (August 22, 2023)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Added CloudWrapper API support:
  * Capacities
    * [ListCapacities](https://techdocs.akamai.com/cloud-wrapper/reference/get-capacity-inventory)
  * Configurations
    * [GetConfiguration](https://techdocs.akamai.com/cloud-wrapper/reference/get-configuration)
    * [ListConfigurations](https://techdocs.akamai.com/cloud-wrapper/reference/get-configurations)
    * [CreateConfiguration](https://techdocs.akamai.com/cloud-wrapper/reference/post-configuration)
    * [UpdateConfiguration](https://techdocs.akamai.com/cloud-wrapper/reference/put-configuration)
    * [ActivateConfiguration](https://techdocs.akamai.com/cloud-wrapper/reference/post-configuration-activations)
  * Locations
    * [ListLocations](https://techdocs.akamai.com/cloud-wrapper/reference/get-locations)
  * MultiCDN
    * [ListAuthKeys](https://techdocs.akamai.com/cloud-wrapper/reference/get-auth-keys)
    * [ListCDNProviders](https://techdocs.akamai.com/cloud-wrapper/reference/get-providers)
  * Properties
    * [ListProperties](https://techdocs.akamai.com/cloud-wrapper/reference/get-properties)
    * [ListOrigins](https://techdocs.akamai.com/cloud-wrapper/reference/get-origins)

* [IMPORTANT] Added Client Lists API Support
  * ClientLists
    * [GetClientLists](https://techdocs.akamai.com/client-lists/reference/get-lists)
      * Support filter by name or type
    * [GetClientList](https://techdocs.akamai.com/client-lists/reference/get-list)
    * [UpdateClientList](https://techdocs.akamai.com/client-lists/reference/put-update-list)
    * [UpdateClientListItems](https://techdocs.akamai.com/client-lists/reference/post-update-items)
    * [CreateClientList](https://techdocs.akamai.com/client-lists/reference/post-create-list)
    * [DeleteClientList](https://techdocs.akamai.com/client-lists/reference/delete-list)
  * Activations
    * [GetActivation](https://techdocs.akamai.com/client-lists/reference/get-retrieve-activation-status)
    * [GetActivationStatus](https://techdocs.akamai.com/client-lists/reference/get-activation-status)
    * [CreateActivation](https://techdocs.akamai.com/client-lists/reference/post-activate-list)

* APPSEC
  * Added Bot Management API Support:
    * Custom Client Sequence - read and update.

## 7.1.0 (July 25, 2023)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added Bot Management API Support:
    * Challenge Injection Rules - read and update.
    * Added the `CreateSecurityPolicyWithDefaultProtections` method to the `SecurityPolicy` interface to support creating a security policy with all available protections enabled.
  * Updated marshaling of the PII learning setting.

### Deprecations

* Deprecated the Challenge Interceptions Rules.
* Deprecated these interfaces used to maintain individual policy protections:
  * `ApiConstraintsProtection`
  * `IPGeoProtection`
  * `MalwareProtection`
  * `NetworkLayerProtection`
  * `RateProtection`
  * `ReputationProtection`
  * `SlowPostProtection`
  * `WAFProtection`
* Deprecated the `CreateSecurityPolicy` method of the `SecurityPolicy` interface.

## 7.0.0 (June 20, 2023)

### BREAKING CHANGES:

* DataStream
  * Updated the `connectors` details in the DataStream 2 API v2.
  * Updated the `GetProperties` and `GetDatasetFields` methods in the DataStream 2 API v2.
  * Updated the `CreateStream`, `GetStream`, `UpdateStream`, `DeleteStream`, and `ListStreams` methods in the DataStream 2 API v2.
  * Updated the `Activate`, `Deactivate`, `ActivationHistory`, and `Stream` details in the DataStream 2 API v2 and changed their corresponding response objects.

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Updated the Geo control to include Action for Ukraine.
  * Added the `AdvancedSettingsPIILearning` interface to support reading and updating of the PII learning setting.

### BUG FIXES:

* APPSEC
  * Added error handling for the failed NetworkList client calls.

## 6.0.0 (May 23, 2023)

### BREAKING CHANGES:

* APPSEC
  * Updated the malware policy `ContentTypes` to include `EncodedContentAttributes`.
  * Malware policy's `ContentTypes` is reported as part of an individual policy but is no longer included in the bulk report of all policies.

* CLOUDLETS
  * Updated `ActivatePolicyVersion` to also return list of triggered activations.

* PAPI
  * Fixed the property variables fields – empty and null values are ignored.
  * Removed the `ProductID` field from the `GetEdgeHostname` response.

### BUG FIXES:

* APPSEC
  * Omitted the `clientIdentifier` and `additionalMatchOptions` fields in `GetExportConfigurationResponse` when empty.

## 5.0.0 (March 28, 2023)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `AdvancedSettingsRequestBody` interface to support configuring the request size inspection limit.

* EDGEKV
  * [ListGroupsWithinNamespace](https://techdocs.akamai.com/edgekv/reference/get-groups)

* Image and Video Manager
  * Added a possible value of `avif` for the `forcedFormats` and `allowedFormats` fields.

* PAPI
  * Added the `complianceRecord` field to the `Activation` structure for PAPI activation.

### BREAKING CHANGES:

* APPSEC
  * Removed the deprecated `EvalHost` and `EvalProtectHost` interfaces. (Use the `WAPSelectedHostnames` interface instead.)
  * Removed the deprecated `BypassNetworkList` interface. (Use the `WAPBypassNetworkList` interface instead.)

## 4.1.0 (Feb 27, 2023)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added these BotManager fields to `GetExportConfigurationResponse`:
    * `BotManagement`
    * `CustomBotCategories`
    * `CustomDefinedBots`
    * `CustomBotCategorySequence`
    * `CustomClients`
    * `ResponseActions`
    * `AdvancedSettings`
  * Added the `AdvancedSettingsAttackPayloadLogging` interface.

### BUG FIXES:

* Fixed an issue in Edgegrid v4 with parsing a hostname ([#182](https://github.com/akamai/AkamaiOPEN-edgegrid-golang/pull/182)).

## 4.0.0 (Jan 31, 2023)

### BREAKING CHANGES:

* Migrated to go 1.18.

* PAPI
  * Fixed the response structures for `GetAvailableBehaviors` and `GetAvailableCriteria`:
    * [GetAvailableCriteria](https://techdocs.akamai.com/property-mgr/reference/get-available-criteria)
    * [GetAvailableBehaviors](https://techdocs.akamai.com/property-mgr/reference/get-available-behaviors)

* CPS
  * Updated the `Accept` header to the latest schema `application/vnd.akamai.cps.enrollment.v11+json` for these endpoints:
    * [ListEnrollments](https://techdocs.akamai.com/cps/reference/get-enrollments)
    * [GetEnrollment](https://techdocs.akamai.com/cps/reference/get-enrollment)

* APPSEC
  * Fixed an incorrect return type structure in `UpdateBypassNetworkListsResponse`.
  * Returned `RatePolicyCondition` via a pointer in the response structures of the `RatePolicy` APIs.

### FEATURES/ENHANCEMENTS:

* Replaced obsolete APIs documentation links with the new ones from [https://techdocs.akamai.com](https://techdocs.akamai.com).

* APPSEC
  * Added the `burstWindow` and `condition` fields to `RatePolicy`.

* CPS
  * Added the `preferredTrustChain` field to the `csr` structure ([#351](https://github.com/akamai/terraform-provider-akamai/issues/351)).
  * Set `utf-8 charset` in the `content-type` header for requests.

### BUG FIXES:

* Fixed code errors in documentation examples ([#177](https://github.com/akamai/AkamaiOPEN-edgegrid-golang/pull/177)).

* IAM
  * Issued updating user information – removed validation on user update.

## 3.1.0 (Dec 12, 2022)

### FEATURES/ENHANCEMENTS:

* General
  * Added badges to readme and improved code quality.

* [IMPORTANT] Added Property Include API support:
  * Includes
    * [ListIncludes](https://techdocs.akamai.com/property-mgr/reference/get-includes)
    * [ListIncludeParents](https://techdocs.akamai.com/property-mgr/reference/get-include-parents)
    * [GetInclude](https://techdocs.akamai.com/property-mgr/reference/get-include)
    * [CreateInclude](https://techdocs.akamai.com/property-mgr/reference/post-includes)
    * [DeleteInclude](https://techdocs.akamai.com/property-mgr/reference/delete-include)
  * Include Activations
    * [ActivateInclude](https://techdocs.akamai.com/property-mgr/reference/post-include-activation)
    * [DeactivateInclude](https://techdocs.akamai.com/property-mgr/reference/post-include-activation)
    * [CancelIncludeActivation](https://techdocs.akamai.com/property-mgr/reference/delete-include-activation)
    * [GetIncludeActivation](https://techdocs.akamai.com/property-mgr/reference/get-include-activation)
    * [ListIncludeActivations](https://techdocs.akamai.com/property-mgr/reference/get-include-activations)
  * Include Rules
    * [GetIncludeRuleTree](https://techdocs.akamai.com/property-mgr/reference/get-include-version-rules)
    * [UpdateIncludeRuleTree](https://techdocs.akamai.com/property-mgr/reference/patch-include-version-rules)
  * Include Versions
    * [CreateIncludeVersion](https://techdocs.akamai.com/property-mgr/reference/post-include-versions)
    * [GetIncludeVersion](https://techdocs.akamai.com/property-mgr/reference/get-include-version)
    * [ListIncludeVersions](https://techdocs.akamai.com/property-mgr/reference/get-include-versions)
    * [ListIncludeVersionAvailableCriteria](https://techdocs.akamai.com/property-mgr/reference/get-include-available-criteria)
    * [ListIncludeVersionAvailableBehaviors](https://techdocs.akamai.com/property-mgr/reference/get-include-available-behaviors)

### BREAKING CHANGES:

* APPSEC
  * Factored out the `PolicySecurityControls` structure.

## 3.0.0 (November 28, 2022)

### Deprecations

* CPS
  * Deprecated the `UpdateChange()` function.

### FEATURES/ENHANCEMENTS:

* CPS
  * `ChangeManagementInfo` - get or acknowledge the change management information, get the change deployment information.
  * `Deployments` - list deployments, get the production deployment, get the staging deployment.
  * `DeploymentSchedules` - get the deployment schedule, update the deployment schedule.
  * `History` - get the DV history, get the certificate history, get the change history.
  * `PostVerification` - get or acknowledge the post verification warnings.
  * `ThirdPartyCSR` - get the third-party CSR, upload a certificate.

### BREAKING CHANGES:

* Renamed the `configdns` package to `dns`.
* Rename the `configgtm` package to `gtm`.
* CPS
  * Renamed these structures: `Challenges` to `Challenge` and `ValidationRecords` to `ValidationRecord`.
  * Changed the fields' type: `NotAfter` and `NotBefore` fields in the `DeploymentSchedule` structure used in the response for `GetChangeStatus` are `*string` instead of `string`.

## 2.17.0 (October 24, 2022)

### FEATURES/ENHANCEMENTS:

* Datastream
  * Added the `ListStreams` method.
  * Added new connectors: `Elasticsearch`, `NewRelic`, and `Loggly`.
  * Extended the Splunk and Custom HTTPS connectors mTLS certificates configuration.
  * Extended the SumoLogic, Splunk, and Custom HTTPS connectors with the ability to specify custom HTTP headers.

### BUG FIXES:

* APPSEC
  * Fixed an incorrect JSON sent when applying the `appsec_ip_geo` resource in allow mode.

## 2.16.0 (September 26, 2022)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added new interfaces to support file malware scanning (FMS):
    * `MalwareContentTypes`
    * `MalwarePolicy`
    * `MalwarePolicyAction`
    * `MalwareProtection`
  * Added the `GetRuleRecommendations` method to the `TuningRecommendations` interface.
  * Added the deprecation notes for these:
    * methods:
      * `GetIPGeoProtections`
      * `GetNetworkLayerProtections`
      * `GetRateProtections`
      * `GetReputationProtections`
      * `GetSlowPostProtectionSetting`
      * `GetSlowPostProtections`
      * `GetWAFProtections`
      * `RemoveNetworkLayerProtection`
      * `RemovePolicyProtections`
      * `RemoveReputationProtection`
    * structures:
      * `GetIPGeoProtectionsRequest`
      * `GetNetworkLayerProtectionsRequest`
      * `GetRateProtectionsRequest`
      * `GetReputationProtectionsRequest`
      * `GetSlowPostProtectionSettingRequest`
      * `GetSlowPostProtectionSettingResponse`
      * `GetSlowPostProtectionsRequest`
      * `GetWAFProtectionsRequest`
      * `RemoveNetworkLayerProtectionRequest`
      * `RemovePolicyProtectionsRequest`
      * `RemoveReputationProtectionRequest`

* [IMPORTANT] Added Bot Management API Support:
    * Akamai Bot Category - read
    * Akamai Bot Category Action - read, update
    * Akamai Defined Bot - read
    * Bot Analytics Cookie - read, update
    * Bot Analytics Cookie Values - read
    * Bot Category Exception - read, update
    * Bot Detection - read
    * Bot Detection Action - read, update
    * Bot Endpoint Coverage Report - read
    * Bot Management Setting - read, update
    * Challenge Action - create, read, update, delete
    * Challenge Interception Rules - read, update
    * Client Side Security - read, update
    * Conditional Action - create, read, update, delete
    * Custom Bot Category - create, read, update, delete
    * Custom Bot Category Action - read, update
    * Custom Bot Category Sequence - read, update
    * Custom Client - create, read, update, delete
    * Custom Defined Bot - create, read, update, delete
    * Custom Deny Action - create, read, update, delete
    * Javascript Injection - read, update
    * Recategorized Akamai Defined Bot - create, read, update, delete
    * Response Action - read
    * Serve Alternate Action - create, read, update, delete
    * Transactional Endpoint - create, read, update, delete
    * Transactional Endpoint Protection - read, update

## 2.15.0 (August 22, 2022)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `xff` field to the custom rule conditions.
  * Added the `NotificationEmails` field to the `Activation` structure.

* GTM
  * Improved error messages.

* CPS
  * Added cps ListEnrollments.
  * Extended `CreateEnrollment` with the `AllowDuplicateCN` option.

## 2.14.1 (July 26, 2022)

### BUG FIXES:

* IAM
  * Changed the IAM `GroupID` type to `int64`.

## 2.14.0 (June 28, 2022)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the penalty box support for the security policy in evaluation mode.

* HAPI
  * EdgeHostname - update

* IAM
  * Blocked properties - read, update
  * Group - create, read, update, delete
  * Role - create, read, update, delete
  * User - lock, unlock, TFA, set password, reset password

### BUG FIXES:

* APPSEC
  * Fixed an incorrect error message on the activation failure.
  * The `EffectiveTimePeriod`, `SamplingRate`, `LoggingOptions`, and `Operation` fields of the various `CustomRule` response structures are now marshaled correctly.

## 2.13.0 (May 31, 2022)

### FEATURES/ENHANCEMENTS:

* Image and Video Manager
  * Added the new `ImQuery` transformation.
  * Added the new `PostBreakPointTransformationType`.

### BUG FIXES:

* Image and Video Manager
  * The `default_value` field on variable in image policy should not be required.
  * Changed all primitive optional parameters to pointers.
  * Corrected the `Anchor` field in `RectangleShapeType`.
  * Value field for `NumberVariableInline` should be defined as `float64`.
  * Renamed `PointShapeType.True` to `PointShapeType.Y`, to match the OpenAPI definition.
  * Added the `Composite` transformation to `PostBreakpointTransformations`.
  * Fixed `PostBreakpointTransformations.PolicyInputImage`.

## 2.12.0 (Apr. 25, 2022)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Added the `WAPBypassNetworkLists` interface, to be used in preference to the deprecated `BypassNetworkLists` interface.

* Added support for the account switch keys from environment ([#149](https://github.com/akamai/AkamaiOPEN-edgegrid-golang/pull/149)).

## 2.11.0 (March 24, 2022)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Added Image and Video Manager API support
  * Policy Set - create, read, update, delete
  * Policy - create, read, update, delete, rollback to previous version, view policy history

* CLOUDLETS
  * Support for RC cloudlet type (Request Control)

* PAPI
  * CP code - read, update

## 2.10.0 (Feb. 28, 2022)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Added EdgeWorkers and EdgeKV API support:
  * EDGEWORKERS
    * Ids - create, read, update, delete, clone
    * Versions - create, read, delete, validate version bundle
    * Activations - create, read, delete
    * Deactivations - read, delete
    * Resource tiers - read
    * Reports - read
    * Secure token - create
    * Permission groups - read
    * Properties - read
    * Contracts - read
  * EDGEKV
    * Items - create, read, update, delete
    * Namespaces - create, read, update
    * Initialization - create, read
    * Access token - create, read, delete

* APPSEC
  * Updated the source for the evasive path match interface with links to documentation.

* CLOUDLETS
  * Added support for the AS (Audience Segmentation) cloudlet type.

## 2.9.1 (Feb. 7, 2022)

### FEATURES/ENHANCEMENTS:

* APPSEC
  * Removed the deprecation notes for individual policy protection methods.

### BUG FIXES:

* CLOUDLETS
  * Fixed validation for the ALB version DataCenter percent.

## 2.9.0 (Jan. 24, 2022)

### FEATURES/ENHANCEMENTS:

* CLOUDLETS
  * Added support for VP cloudlet type (Visitor Prioritization).
  * Added support for CD cloudlet type (Continuous Deployment / Phased Release).
  * Added support for FR cloudlet type (Forward Rewrite).
  * Added support for AP cloudlet type (API Prioritization).

* APPSEC
  * Added support for Evasive Path Match feature.
  * Deprecated the individual policy protection interface methods.

* NETWORK LISTS
  * Included `ContractID` and `GroupID` in `GetNetworkListResponse`.

## 2.8.1 (Nov. 30, 2021)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Added Cloudlets API support:
  * Policy (Application Load Balancer) -  create, read, update, delete policy
  * Policy (Edge Redirector) -  create, read, update, delete policy
  * Policy activation - create, read
  * Application Load Balancer configuration - create, update, read
  * Activation for Application Load Balancer configuration - create, read

* APPSEC
  * Added support for advanced exceptions in ASE rules.
  * Updated the `bypass-network-list` data source and resource for the multi-policy WAP.

## 2.7.0 (Oct 19, 2021)

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] Added the DataStream API support:
  * Stream operations
  * Stream activation operations
  * Read access to various DataStream properties
* Added the HAPI v1 support:
  * Delete edge hostname

## 2.6.0 (Aug 16, 2021)

### BUG FIXES:

* APPSEC
  * Fixed incorrect comments/URL references in inline documentation.

### FEATURES/ENHANCEMENTS

* APPSEC
  * Got an evaluation attack group's or risk score group's action.

* NETWORK LISTS
  * Added support for `contract_id` and `group_id` for network list create/update.

## 2.5.0 (Jun 15, 2021)

### BREAKING CHANGES:

* APPSEC
  * Removed these packages along with their unit tests and test data:
    * `pkg/appsec/attack_group_action.go`
    * `pkg/appsec/attack_group_condition_exception.go`
    * `pkg/appsec/eval_rule_action.go`
    * `pkg/appsec/eval_rule_condition_exception.go`
    * `pkg/appsec/rule_action.go`
    * `pkg/appsec/rule_condition_exception.go`

### BUG FIXES:

* DNSv2
    * Fixed parsing SVCB, HTTPS rdata.

### FEATURES/ENHANCEMENTS:

* [IMPORTANT] CPS - Added Certificate Provisioning API support:
  * Enrollments - create, read, update, delete enrollments
  * Change status API - get change status, cancel change
  * DV certificate API - get and acknowledge DV challenges
  * Pre verification warnings - get and acknowledge pre verification warnings

* APPSEC
  * Removed these packages along with their unit tests and test data:
    * `pkg/appsec/api_constraints_protection.go`
    * `pkg/appsec/advanced_settings_pragma_header.go`
    * `pkg/appsec/attack_group.go`
    * `pkg/appsec/eval_rule.go`
    * `pkg/appsec/rule.go`
    * `pkg/appsec/ip_geo_protection.go`

## 2.4.1 (Apr 19, 2021)

### BUG FIXES:

* APPSEC
  * Suppressed the 'null' text on output of empty/false values.
  * Prevented configuration drift when reapplying configuration after importing or creating resources.

## 2.4.0 (Mar 29, 2021) PAPI - Secure by default

* PAPI
   * Added support to provision default certs as part of the hostname request.
   * Added a new cert status object in the hostname response if it exists.

## 2.3.0 (Mar 15, 2021) Network Lists

Added support for the these operations in the Network Lists API v2:

* Create a network list.
* Update an existing network list.
* Get the existing network lists, including optional filtering by name or type.
* Subscribe to a network list.
* Activate a network list.

## 2.2.1 (Mar 3, 2021)

* PAPI - Fixed an issue with rules causing advanced locked behaviors to fail.

## 2.2.0 (Feb 23, 2021) APPSEC - Extended list of supported list endpoints from APPSEC API

### BUG FIXES:

* PAPI
    * Fixed an issue with the version and rule comments being dropped.
    * Fixed client side validation to allow certain PAPI errors to pass through.

### FEATURES/ENHANCEMENTS:

* APPSEC
    * Custom Deny
    * SIEM Setting
    * Advanced Options Settings
    * API Match Target
    * API Request Constraint
    * Create/Delete/Rename Security Policy
    * Host Coverage / Edit Version Notes
    * All WAP Features / WAP Hostname Evaluation
    * Create Security Configuration
    * Rename Security Configuration Version
    * Delete Security Configuration Version
    * Clone Security Configuration
    * Import tool for adding existing resources to Terraform state
* DNS
    * Added support for HTTPS, SVCB records to ParseRData.

## 2.1.1 (Feb 3, 2021)

* PAPI - Fixed validation on empty rule behaviors causing some properties with nested behaviors to fail.

## 2.1.0 (Jan 13, 2021)

* [IMPORTANT] IAM - New Identity and Access Management API Support.

## 2.0.4 (Dec 23, 2020)

* APPSEC - Extended list of supported endpoints from the APPSEC API:
  * DDoS Protection - Rate Policy & Action
  * DDoS Protection - Slowpost setting & Action
  * Application Layer Protection - Rule Action, Exceptions & Conditions
  * Application Layer Protection - Rule Evaluation Action, Exceptions & Conditions
  * Application Layer Protection - Attack Group Action, Exceptions & Conditions
  * Application Layer Protection - Rule Upgrade & Change Mode for Rule Eval
  * Reputation Profile & Action
  * Network Layer Control - IP & GEO setting

## 2.0.3 (Dec 7, 2020)

* PAPI - fixed property hostname validation for missing hostnames.
* PAPI - fixed minor typos in rules error messages.

## 2.0.2 (Nov 19, 2020)

* [IMPORTANT] APPSEC - added the Application Security API.
* [ENHANCEMENT] DNS - added the Bulk API endpoints.
* ALL - re-enabled global account switch key support in the `.edgerc` files.
* PAPI - Edgehostname IPV6 support fix.  Added enums with allowed values.
* PAPI - Edgehostname blank cname or egdehostname id fix.
* PAPI - propertyversion blank etag field fix.

## 2.0.1 (Oct 15, 2020)

* [IMPORTANT] Breaking changes from earlier clients. Updated the library to use the v2 directory structure.
* [ENHANCEMENT] PAPI - API error returns to the user when an activation or validation error occurs.
* [NOTE] Reorganized the library to prepare for additional APIs to be included in future versions.

## 1.0.0 (Oct 15, 2020)

* Official release for the EdgeGrid Golang library.
* DNSv2 - Zone create signature to pass blank instead of nil.
* PAPI - Return nil instead of error if no cp code was found.
* GTM - Datacenter API requires blank instead of nil.

## 0.9.18 (Jul 13, 2020)

* [AT-40][Add] Preliminary Logging CorrelationID.

## 0.9.17 (Jun 9, 2020)

* Corrected AKAMAICDN target parsing.
* Addeded endpoints for listing zones, creating, and updating multiple recordsets.
* Refactored recordsets into a separate source file.

## 0.9.16 (May 29, 2020)

* Added updates to Client-v1, Papi-v1.
* Added a lock around the http request creation.
* PAPI - added logging to PAPI endpoints.

## 0.9.15 (May 15, 2020)

* DNSv2 - Added CERT and TSLA record parsing. Removed MX record parsing.

## 0.9.14 (May 12, 2020)

* DNSv2 - Enhanced the RecordError functions.

## 0.9.13 (Apr 26, 2020)

* DNSv2 - filterZoneCreate check upper case Type.

## 0.9.12 (Apr 21, 2020)

* DNSv2 - Added an optional `arg` to bypass dns record lock for the create, update, and delete functions. The default preserves the prior behavior.

## 0.9.11 (Apr 13 , 2020)

* DNSv2 Updates:
  * Added additional fields, including TSIG, to a zone.
  * Added support for alias zone types.
  * Added the utility functions for rdata parsing and process.
  * Added the `GetRecord` and `GetRecordSet` functions.
  * Add an additional recordset metadata.
* Added http request/response logging.

## 0.9.10 (Mar 5, 2020)

* Added support for caching Edgehostnames and Products.
* Added support for cache in PAPI library for edgehostnames and products to minimize round trips to fetch repeated common data to avoid the WAF deny rule IPBLOCK-BURST4-54013 issue.

## 0.9.9 (Feb 29, 2020)

* Added support for caching Contract, Groups, and Cp Codes.
* cache to minimize round trips on repeated common data fetches to avoid the WAF deny rule IPBLOCK-BURST4-54013 issue.

## 0.9.0 (Aug 6, 2019)

* Added support for GTM.
