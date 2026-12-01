package v4

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// ListStreamsRequest contains parameters for ListStreams.
	ListStreamsRequest struct {
		// StreamType selects the type of streams to list. Required.
		StreamType StreamType

		// Status limits the streams to a status. For CDN streams, the API accepts [ListStreamsStatusActivated],
		// [ListStreamsStatusDeactivated], and [ListStreamsStatusInProgress] (case-insensitive).
		Status string

		// ObjectNames limits the streams to those that include any of the named objects (case-insensitive exact
		// match). At most [MaxObjectNames] names are allowed. The names are sent as one comma-separated query
		// parameter, so they can't be empty or contain commas.
		ObjectNames []string

		// Limit is the maximum number of streams on a page. The API uses its default page size when omitted.
		Limit int64

		// Cursor is the NextCursor returned with the previous page. Omit it to fetch the first page.
		Cursor string
	}

	// ListStreamsResponse contains a page of streams.
	ListStreamsResponse struct {
		// Streams are the streams on this page.
		Streams []Stream `json:"data"`

		// Pagination contains the cursor of the next page.
		Pagination *Pagination `json:"pagination"`
	}

	// Pagination contains the paging information of a list.
	Pagination struct {
		// NextCursor is the cursor of the next page. It's nil on the last page.
		NextCursor *string `json:"nextCursor"`
	}

	// CreateStreamRequest contains parameters for CreateStream.
	CreateStreamRequest struct {
		// Activate activates the stream right after creating it.
		Activate bool

		// Body is the stream to create.
		Body CreateStreamBody
	}

	// CreateStreamBody is the definition of a new stream.
	CreateStreamBody struct {
		// StreamType is the type of the stream. Required.
		StreamType StreamType `json:"streamType"`

		// Name is the name of the stream. Required.
		Name string `json:"name"`

		// SamplingPercentage is the percentage of log lines to deliver, from [MinSamplingPercentage] to
		// [MaxSamplingPercentage]. The API uses its default when omitted.
		SamplingPercentage int64 `json:"samplingPercentage,omitempty"`

		// NotificationEmails are the email addresses to notify about stream activation and deactivation.
		NotificationEmails []string `json:"notificationEmails,omitempty"`

		// Fields are the data set field IDs to deliver, keyed by field group. Use the group names that ListFields
		// returns, except for WebSocket fields, which go under the `websocket` key: the API delivers a field as a
		// WebSocket field only when it's listed under that key. A field that general and WebSocket logs share is
		// listed under its group and under `websocket` to deliver it in both. See [Field.Group] for building this map
		// from the fields of a stream.
		// Required: at least one field ID must be selected.
		Fields map[string][]int64 `json:"fields,omitempty"`

		// Destination is the inline destination where logs are delivered, such as [S3Destination]. Required.
		Destination Destination `json:"destination"`

		// Delivery is the format and frequency of log delivery.
		Delivery *DeliveryConfiguration `json:"delivery,omitempty"`

		// EnableFasterLatency selects the faster latency profile of a CDN stream. Mutually exclusive with
		// EnableCompleteness. Set it only to true, because the API rejects false. The API accepts it only from the
		// accounts in the latency profile program. It can't be changed after the stream is created.
		EnableFasterLatency *bool `json:"enableFasterLatency,omitempty"`

		// EnableCompleteness selects the completeness latency profile of a CDN stream. Mutually exclusive with
		// EnableFasterLatency, and set only to true, like it. It can't be changed after the stream is created.
		EnableCompleteness *bool `json:"enableCompleteness,omitempty"`

		// SkipIPACLValidation skips the live validation of the destination endpoint. The API honors it only for
		// accounts allowed to skip the validation.
		SkipIPACLValidation *bool `json:"skipIpAclValidation,omitempty"`

		// CollectMidgress enables the collection of midgress traffic logs.
		CollectMidgress *bool `json:"collectMidgress,omitempty"`

		// Objects are the objects whose logs the stream delivers. Required. See [StreamObject] for the fields of each
		// object type.
		Objects []StreamObject `json:"objects,omitempty"`
	}

	// GetStreamRequest contains parameters for GetStream.
	GetStreamRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64

		// Version is the version of the stream to return. The latest version is returned when omitted.
		Version *int64
	}

	// ReplaceStreamBody is the new representation of a stream. A nil slice or map is omitted, while an empty,
	// non-nil one is sent explicitly.
	ReplaceStreamBody struct {
		// StreamType is the type of the stream. It must match the type of the existing stream. Required.
		StreamType StreamType `json:"streamType"`

		// Name is the name of the stream. Required.
		Name string `json:"name,omitempty"`

		// SamplingPercentage is the percentage of log lines to deliver, from [MinSamplingPercentage] to
		// [MaxSamplingPercentage].
		SamplingPercentage int64 `json:"samplingPercentage,omitempty"`

		// NotificationEmails are the email addresses to notify about stream activation and deactivation.
		NotificationEmails []string `json:"notificationEmails,omitzero"`

		// Fields are the data set field IDs to deliver, keyed by field group. Use the group names that ListFields
		// returns, except for WebSocket fields, which go under the `websocket` key: the API delivers a field as a
		// WebSocket field only when it's listed under that key. A field that general and WebSocket logs share is
		// listed under its group and under `websocket` to deliver it in both. See [Field.Group] for building this map
		// from the fields of a stream.
		Fields map[string][]int64 `json:"fields,omitzero"`

		// Destination is the inline destination where logs are delivered, such as [S3Destination]. Required.
		Destination Destination `json:"destination,omitempty"`

		// Delivery contains the log delivery settings.
		Delivery *DeliveryConfiguration `json:"delivery,omitempty"`

		// EnableFasterLatency must match the value the stream was created with, if set. Set it only to true: the
		// API rejects false. Omit both latency profile flags to keep the profile of the stream.
		EnableFasterLatency *bool `json:"enableFasterLatency,omitempty"`

		// EnableCompleteness must match the value the stream was created with, if set, and only to true.
		EnableCompleteness *bool `json:"enableCompleteness,omitempty"`

		// SkipIPACLValidation skips the live validation of the destination endpoint when the destination
		// changes. The API honors it only for accounts allowed to skip the validation.
		SkipIPACLValidation *bool `json:"skipIpAclValidation,omitempty"`

		// CollectMidgress enables or disables the collection of midgress traffic logs.
		CollectMidgress *bool `json:"collectMidgress,omitempty"`

		// Objects replace all objects of the stream.
		Objects []StreamObject `json:"objects,omitzero"`
	}

	// ReplaceStreamRequest contains parameters for ReplaceStream.
	ReplaceStreamRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64

		// Activate keeps an active stream active through the update, and activates an inactive one. The API rejects
		// updates of active streams without it.
		Activate bool

		// Body is the new representation of the stream.
		Body ReplaceStreamBody
	}

	// PatchStreamBody contains the stream attributes to change. Only StreamType is required; the API keeps the
	// attributes that are omitted. A nil slice or map is omitted, while an empty, non-nil one is sent explicitly.
	PatchStreamBody struct {
		// StreamType is the type of the stream. It must match the type of the existing stream. Required.
		StreamType StreamType `json:"streamType"`

		// Name is the new name of the stream.
		Name string `json:"name,omitempty"`

		// SamplingPercentage is the percentage of log lines to deliver, from [MinSamplingPercentage] to
		// [MaxSamplingPercentage].
		SamplingPercentage int64 `json:"samplingPercentage,omitempty"`

		// NotificationEmails are the email addresses to notify about stream activation and deactivation.
		NotificationEmails []string `json:"notificationEmails,omitzero"`

		// Fields are the data set field IDs to deliver, keyed by field group. Use the group names that ListFields
		// returns, except for WebSocket fields, which go under the `websocket` key: the API delivers a field as a
		// WebSocket field only when it's listed under that key. A field that general and WebSocket logs share is
		// listed under its group and under `websocket` to deliver it in both. See [Field.Group] for building this map
		// from the fields of a stream.
		Fields map[string][]int64 `json:"fields,omitzero"`

		// Destination is the inline destination where logs are delivered, such as [S3Destination].
		Destination Destination `json:"destination,omitempty"`

		// Delivery contains the log delivery settings.
		Delivery *DeliveryConfiguration `json:"delivery,omitempty"`

		// SkipIPACLValidation skips the live validation of the destination endpoint when the destination
		// changes. The API honors it only for accounts allowed to skip the validation.
		SkipIPACLValidation *bool `json:"skipIpAclValidation,omitempty"`

		// CollectMidgress enables or disables the collection of midgress traffic logs.
		CollectMidgress *bool `json:"collectMidgress,omitempty"`

		// Objects replace all objects of the stream.
		Objects []StreamObject `json:"objects,omitzero"`
	}

	// PatchStreamRequest contains parameters for PatchStream.
	PatchStreamRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64

		// Activate keeps an active stream active through the update, and activates an inactive one. The API rejects
		// updates of active streams without it.
		Activate bool

		// Body contains the attributes to change.
		Body PatchStreamBody
	}

	// DeleteStreamRequest contains parameters for DeleteStream.
	DeleteStreamRequest struct {
		// StreamID is the ID of the stream. Required.
		StreamID int64
	}

	// ListFieldsRequest contains parameters for ListFields.
	ListFieldsRequest struct {
		// StreamType selects the stream type whose fields are returned. Required.
		StreamType StreamType

		// ProductID limits the fields to those that support the product.
		ProductID string

		// Type limits the fields to a field type, e.g. `general` or `websocket` (case-insensitive).
		Type string
	}

	// ListFieldsResponse contains the data set fields of a stream type.
	ListFieldsResponse struct {
		// StreamType is the stream type of the fields.
		StreamType *string `json:"streamType"`

		// ProductID is the product the fields were limited to.
		ProductID *string `json:"productId"`

		// Fields are the data set fields.
		Fields []Field `json:"data"`
	}

	// StreamObject is an object whose logs a stream delivers. It is either a [StreamObjectProperty] or a
	// [StreamObjectEnvironment].
	StreamObject interface {
		isStreamObject()
	}

	// StreamObjectProperty is a CDN property whose logs a stream delivers. The methods that send a stream add its
	// objectType.
	StreamObjectProperty struct {
		// PropertyID is the ID of the CDN property.
		PropertyID int64 `json:"propertyId"`

		// IntegrationType is the integration type of a CDN property. Only [IntegrationTypeDSManaged] is
		// accepted.
		IntegrationType IntegrationType `json:"integrationType,omitempty"`
	}

	// StreamObjectEnvironment is a CDN environment whose logs a stream delivers. The methods that send a stream add
	// its objectType.
	StreamObjectEnvironment struct {
		// EnvironmentID is the ID of the CDN environment. The API resolves its workspace.
		EnvironmentID int64 `json:"environmentId"`
	}

	// DeliveryConfiguration contains the log delivery settings of a stream.
	DeliveryConfiguration struct {
		// Format is the format of the log files. Required when creating a stream with Delivery set.
		Format DeliveryFormat `json:"format,omitempty"`

		// Compression is the compression of the log files. The API compresses the files only for
		// [CompressionGzip].
		Compression Compression `json:"compression,omitempty"`

		// UploadIntervalSeconds is how often log files are uploaded. The allowed values depend on the destination
		// type and the account, and are validated by the API.
		UploadIntervalSeconds int64 `json:"uploadIntervalSeconds,omitempty"`

		// FieldDelimiter separates fields in [DeliveryFormatStructured] log files.
		FieldDelimiter FieldDelimiter `json:"fieldDelimiter,omitempty"`

		// UploadFilePrefix is the prefix of the uploaded file names.
		UploadFilePrefix *string `json:"uploadFilePrefix,omitempty"`

		// UploadFileSuffix is the suffix of the uploaded file names. At most [MaxUploadFileSuffixLength]
		// characters.
		UploadFileSuffix *string `json:"uploadFileSuffix,omitempty"`
	}

	// Stream is a stream returned by the API.
	Stream struct {
		// ID is the ID of the stream.
		ID int64 `json:"id"`

		// Name is the name of the stream.
		Name string `json:"name"`

		// StreamType is the type of the stream, e.g. `cdn`.
		StreamType string `json:"streamType"`

		// SamplingPercentage is the percentage of log lines delivered.
		SamplingPercentage *int64 `json:"samplingPercentage"`

		// NotificationEmails are the email addresses notified about activation and deactivation. The API
		// doesn't preserve their order.
		NotificationEmails []string `json:"notificationEmails"`

		// Fields are the data set fields delivered by the stream.
		Fields []Field `json:"fields"`

		// Destination describes where logs are delivered.
		Destination *StreamDestinationDetails `json:"destination"`

		// Delivery contains the log delivery settings.
		Delivery *DeliveryDetails `json:"delivery"`

		// Status is the activation status of the stream: `inactive` (never activated), `activating`, `active`,
		// `deactivating`, or `deactivated` (activated, then deactivated).
		Status *string `json:"status"`

		// CreatedBy is the user who created the stream.
		CreatedBy *string `json:"createdBy"`

		// CreatedAt is when the stream was created.
		CreatedAt *time.Time `json:"createdAt"`

		// UpdatedBy is the user who last updated the stream.
		UpdatedBy *string `json:"updatedBy"`

		// UpdatedAt is when the stream was last updated.
		UpdatedAt *time.Time `json:"updatedAt"`

		// LatestVersion is the latest version of the stream.
		LatestVersion *int64 `json:"latestVersion"`

		// ProductID is the ID of the product the stream logs.
		ProductID *string `json:"productId"`

		// ProductName is the name of the product the stream logs.
		ProductName *string `json:"productName"`

		// EnableFasterLatency tells whether the stream uses the faster latency profile. The API reports the profile
		// only for the CDN streams of the accounts in the latency coexistence program; both flags are nil otherwise.
		EnableFasterLatency *bool `json:"enableFasterLatency"`

		// EnableCompleteness tells whether the stream uses the completeness latency profile.
		EnableCompleteness *bool `json:"enableCompleteness"`

		// IntegrationType is the integration type of the stream, e.g. `DS_MANAGED`, `PM_DEPENDENT`, or `HYBRID`.
		IntegrationType *string `json:"integrationType"`

		// CollectMidgress tells whether midgress traffic logs are collected.
		CollectMidgress *bool `json:"collectMidgress"`

		// Objects are the objects whose logs the stream delivers.
		Objects []StreamObjectDetails `json:"objects"`
	}

	// CreateStreamResponse is the stream created by CreateStream.
	CreateStreamResponse Stream

	// GetStreamResponse is the stream returned by GetStream.
	GetStreamResponse Stream

	// ReplaceStreamResponse is the stream updated by ReplaceStream.
	ReplaceStreamResponse Stream

	// PatchStreamResponse is the stream updated by PatchStream.
	PatchStreamResponse Stream

	// StreamObjectDetails is an object of a stream returned by the API. Only the fields of the stream type are
	// returned; see [StreamObject].
	StreamObjectDetails struct {
		// ObjectType is the type of a CDN object, e.g. `Property` or `Environment`.
		ObjectType *string `json:"objectType"`

		// PropertyID is the ID of a CDN property.
		PropertyID *int64 `json:"propertyId"`

		// EnvironmentID is the ID of a CDN environment.
		EnvironmentID *int64 `json:"environmentId"`

		// WorkspaceID is the ID of the workspace of a CDN environment.
		WorkspaceID *int64 `json:"workspaceId"`

		// WorkspaceName is the name of the workspace of a CDN environment.
		WorkspaceName *string `json:"workspaceName"`

		// Name is the name of a CDN property or CDN environment.
		Name *string `json:"name"`

		// HostnameList contains the hostnames of a CDN environment.
		HostnameList []string `json:"hostnameList"`

		// IntegrationType is the integration type of a CDN object, e.g. `DS_MANAGED`.
		IntegrationType *string `json:"integrationType"`

		// ProductID is the ID of the product of a CDN object.
		ProductID *string `json:"productId"`

		// ProductName is the name of the product of a CDN object.
		ProductName *string `json:"productName"`
	}

	// DeliveryDetails contains the log delivery settings of a stream returned by the API.
	DeliveryDetails struct {
		// Format is the format of the log files, e.g. `json` or `structured`.
		Format *string `json:"format"`

		// Compression is the compression of the log files, e.g. `none` or `gzip`.
		Compression *string `json:"compression"`

		// UploadIntervalSeconds is how often log files are uploaded.
		UploadIntervalSeconds *int64 `json:"uploadIntervalSeconds"`

		// FieldDelimiter separates fields in structured log files.
		FieldDelimiter *string `json:"fieldDelimiter"`

		// UploadFilePrefix is the prefix of the uploaded file names.
		UploadFilePrefix *string `json:"uploadFilePrefix"`

		// UploadFileSuffix is the suffix of the uploaded file names.
		UploadFileSuffix *string `json:"uploadFileSuffix"`

		// SizeInMB is the maximum size of a log file, derived from the destination type.
		SizeInMB *int64 `json:"sizeInMb"`

		// NumberOfRecords is the maximum number of records in a log file, derived from the destination type.
		NumberOfRecords *int64 `json:"numberOfRecords"`
	}

	// StreamDestinationDetails describes the destination of a stream returned by the API. It has custom JSON
	// encoding and decoding, so don't embed it in another struct: the embedding struct would be encoded and decoded
	// as the destination alone.
	StreamDestinationDetails struct {
		// ID is the ID of the saved destination. It's nil when the stream uses an inline destination.
		ID *string

		// Details are the non-secret settings of the destination, keyed by their API names, e.g.
		// `destinationType`, `bucket`, or `endpoint`. The set of keys depends on the destination type. Details keeps
		// exactly what the API returned, so a missing key means that the setting is absent. Use
		// [StreamDestinationDetails.Destination] to read the known settings as a typed destination; it doesn't keep
		// that distinction or the settings that the typed destinations don't model.
		Details map[string]any
	}

	// Field is a data set field.
	Field struct {
		// ID is the ID of the field.
		ID int64 `json:"id"`

		// Name is the name of the field.
		Name *string `json:"name"`

		// JSONKey is the key of the field in JSON log lines.
		JSONKey *string `json:"jsonKey"`

		// Group is the name of the catalog field group. To build the Fields map of a request from the fields of a
		// stream, key each field by its Type, not only by its Group: put a WebSocket field (Type `WebSocket`,
		// compared case-insensitively) under the `websocket` key and every other field under its Group. A field
		// that general and WebSocket logs share appears twice, once for each Type and with the same Group, so keep
		// both entries; deduplicating them by ID or grouping them by Group alone drops the WebSocket selection.
		Group *string `json:"group"`

		// Label is the display label of the field.
		Label *string `json:"label"`

		// Description is the description of the field.
		Description *string `json:"description"`

		// Type is the type of the field, `General` or `WebSocket`. The API compares it case-insensitively.
		Type *string `json:"type"`

		// SupportedProducts are the products that support the field.
		SupportedProducts []string `json:"supportedProducts"`
	}

	// StreamType is the type of stream.
	StreamType string

	// ObjectType is the type of a CDN stream object.
	ObjectType string

	// IntegrationType is the integration type of a CDN property object.
	IntegrationType string

	// DeliveryFormat is the format of log files.
	DeliveryFormat string

	// Compression is the compression of log files.
	Compression string

	// FieldDelimiter separates fields in structured log files.
	FieldDelimiter string
)

const (
	// StreamTypeCDN is the stream type of CDN logs. It's the only stream type that the API serves.
	StreamTypeCDN StreamType = "cdn"

	// ListStreamsStatusActivated is a status filter accepted by ListStreams.
	ListStreamsStatusActivated = "ACTIVATED"

	// ListStreamsStatusDeactivated is a status filter accepted by ListStreams.
	ListStreamsStatusDeactivated = "DEACTIVATED"

	// ListStreamsStatusInProgress is a status filter accepted by ListStreams.
	ListStreamsStatusInProgress = "IN_PROGRESS"

	// ObjectTypeProperty is a CDN property object.
	ObjectTypeProperty ObjectType = "Property"

	// ObjectTypeEnvironment is a CDN environment object.
	ObjectTypeEnvironment ObjectType = "Environment"

	// IntegrationTypeDSManaged is the only integration type accepted for CDN property objects.
	IntegrationTypeDSManaged IntegrationType = "DS_MANAGED"

	// DeliveryFormatJSON delivers log lines as JSON.
	DeliveryFormatJSON DeliveryFormat = "json"

	// DeliveryFormatStructured delivers log lines as delimited fields.
	DeliveryFormatStructured DeliveryFormat = "structured"

	// CompressionNone delivers uncompressed log files.
	CompressionNone Compression = "none"

	// CompressionGzip delivers gzip-compressed log files.
	CompressionGzip Compression = "gzip"

	// FieldDelimiterSpace separates fields with a space.
	FieldDelimiterSpace FieldDelimiter = "space"

	// FieldDelimiterTab separates fields with a tab.
	FieldDelimiterTab FieldDelimiter = "tab"

	// MaxObjectNames is the maximum number of object names in ListStreamsRequest.
	MaxObjectNames = 5

	// MaxCDNObjects is the maximum number of objects of a CDN stream.
	MaxCDNObjects = 1000

	// MinSamplingPercentage is the minimum sampling percentage of a stream.
	MinSamplingPercentage = 1

	// MaxSamplingPercentage is the maximum sampling percentage of a stream.
	MaxSamplingPercentage = 100

	// MaxUploadFileSuffixLength is the maximum length of DeliveryConfiguration.UploadFileSuffix.
	MaxUploadFileSuffixLength = 10

	// MinUploadIntervalSeconds is the minimum of DeliveryConfiguration.UploadIntervalSeconds. Zero leaves the upload
	// interval to the API.
	MinUploadIntervalSeconds = 0

	// MinListStreamsLimit is the minimum of ListStreamsRequest.Limit. Zero leaves the page size to the API.
	MinListStreamsLimit = 0

	// MinStreamVersion is the minimum of GetStreamRequest.Version.
	MinStreamVersion = 1
)

// Validate validates StreamType.
func (t StreamType) Validate() error {
	return validation.In(StreamTypeCDN).
		Error(fmt.Sprintf("value '%s' is invalid. Must be: '%s'", t, StreamTypeCDN)).
		Validate(t)
}

// Validate validates DeliveryConfiguration.
func (d DeliveryConfiguration) Validate() error {
	// The API accepts these values in any letter case, for example the uppercase V3 values, so they're compared in
	// lowercase. The request keeps the values as the caller set them.
	return validation.Errors{
		"Format": validation.Validate(DeliveryFormat(strings.ToLower(string(d.Format))), validation.In(DeliveryFormatJSON, DeliveryFormatStructured).
			Error(fmt.Sprintf("value '%s' is invalid. Must be one of: '%s' or '%s'", d.Format, DeliveryFormatJSON, DeliveryFormatStructured))),
		"Compression": validation.Validate(Compression(strings.ToLower(string(d.Compression))), validation.In(CompressionNone, CompressionGzip).
			Error(fmt.Sprintf("value '%s' is invalid. Must be one of: '%s' or '%s'", d.Compression, CompressionNone, CompressionGzip))),
		"UploadIntervalSeconds": validation.Validate(d.UploadIntervalSeconds, validation.Min(MinUploadIntervalSeconds)),
		"FieldDelimiter": validation.Validate(FieldDelimiter(strings.ToLower(string(d.FieldDelimiter))), validation.In(FieldDelimiterSpace, FieldDelimiterTab).
			Error(fmt.Sprintf("value '%s' is invalid. Must be one of: '%s' or '%s'", d.FieldDelimiter, FieldDelimiterSpace, FieldDelimiterTab))),
		"UploadFileSuffix": validation.Validate(d.UploadFileSuffix, validation.RuneLength(0, MaxUploadFileSuffixLength)),
	}.Filter()
}

// Validate validates ListStreamsRequest.
func (r ListStreamsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamType":  validation.Validate(r.StreamType, validation.Required),
		"ObjectNames": validation.Validate(r.ObjectNames, validation.Length(0, MaxObjectNames), validation.By(validateObjectNames)),
		"Limit":       validation.Validate(r.Limit, validation.Min(MinListStreamsLimit)),
		"Status": validation.Validate(strings.ToUpper(r.Status),
			validation.When(r.Status != "", validation.In(
				ListStreamsStatusActivated,
				ListStreamsStatusDeactivated,
				ListStreamsStatusInProgress,
			).Error(fmt.Sprintf("value '%s' is invalid. Must be one of: '%s', '%s' or '%s'",
				r.Status, ListStreamsStatusActivated, ListStreamsStatusDeactivated, ListStreamsStatusInProgress))),
		),
	})
}

// Validate validates CreateStreamRequest.
func (r CreateStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"Body": validation.Validate(r.Body),
	})
}

// requireFieldID reports a field selection without any field ID, such as a group with an empty list.
func requireFieldID(value any) error {
	fields, _ := value.(map[string][]int64)
	for _, ids := range fields {
		if len(ids) > 0 {
			return nil
		}
	}
	if len(fields) == 0 {
		return nil // Required reports the empty map.
	}
	return errors.New("must contain at least one field ID")
}

// Validate validates CreateStreamBody.
func (b CreateStreamBody) Validate() error {
	return validation.Errors{
		"StreamType":         validation.Validate(b.StreamType, validation.Required),
		"Name":               validation.Validate(b.Name, validation.Required),
		"SamplingPercentage": validation.Validate(b.SamplingPercentage, validation.Min(MinSamplingPercentage), validation.Max(MaxSamplingPercentage)),
		"Fields":             validation.Validate(b.Fields, validation.Required, validation.By(requireFieldID)),
		"Destination":        validation.Validate(b.Destination, validation.Required),
		"Delivery":           validation.Validate(b.Delivery, validation.By(requireDeliveryFormat)),
		"EnableFasterLatency": validation.Validate(b.EnableFasterLatency,
			validation.By(latencyProfilesExclusive(b.EnableFasterLatency, b.EnableCompleteness))),
		"Objects": validation.Validate(b.Objects, objectsRules(true)...),
	}.Filter()
}

// Validate validates GetStreamRequest.
func (r GetStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamID": validation.Validate(r.StreamID, validation.Required),
		"Version":  validation.Validate(r.Version, validation.NilOrNotEmpty, validation.Min(int64(MinStreamVersion))),
	})
}

// Validate validates ReplaceStreamBody.
func (b ReplaceStreamBody) Validate() error {
	return validation.Errors{
		"StreamType":         validation.Validate(b.StreamType, validation.Required),
		"Name":               validation.Validate(b.Name, validation.Required),
		"SamplingPercentage": validation.Validate(b.SamplingPercentage, validation.Min(MinSamplingPercentage), validation.Max(MaxSamplingPercentage)),
		"Destination":        validation.Validate(b.Destination, validation.Required),
		"Delivery":           validation.Validate(b.Delivery),
		"EnableFasterLatency": validation.Validate(b.EnableFasterLatency,
			validation.By(latencyProfilesExclusive(b.EnableFasterLatency, b.EnableCompleteness))),
		"Objects": validation.Validate(b.Objects, objectsRules(false)...),
	}.Filter()
}

// Validate validates ReplaceStreamRequest.
func (r ReplaceStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamID": validation.Validate(r.StreamID, validation.Required),
		"Body":     validation.Validate(r.Body),
	})
}

// Validate validates PatchStreamBody.
func (b PatchStreamBody) Validate() error {
	return validation.Errors{
		"StreamType":         validation.Validate(b.StreamType, validation.Required),
		"SamplingPercentage": validation.Validate(b.SamplingPercentage, validation.Min(MinSamplingPercentage), validation.Max(MaxSamplingPercentage)),
		"Destination":        validation.Validate(b.Destination),
		"Delivery":           validation.Validate(b.Delivery),
		"Objects":            validation.Validate(b.Objects, objectsRules(false)...),
	}.Filter()
}

// Validate validates PatchStreamRequest.
func (r PatchStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamID": validation.Validate(r.StreamID, validation.Required),
		"Body":     validation.Validate(r.Body),
	})
}

// Validate validates DeleteStreamRequest.
func (r DeleteStreamRequest) Validate() error {
	return validateStreamID(r.StreamID)
}

// Validate validates ListFieldsRequest.
func (r ListFieldsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamType": validation.Validate(r.StreamType, validation.Required),
	})
}

func validateStreamID(streamID int64) error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamID": validation.Validate(streamID, validation.Required),
	})
}

// requireDeliveryFormat reports a missing format of a delivery configuration given on create.
func requireDeliveryFormat(value any) error {
	delivery, ok := value.(*DeliveryConfiguration)
	if !ok || delivery == nil || delivery.Format != "" {
		return nil
	}
	return validation.Errors{"Format": validation.ErrRequired}
}

// latencyProfilesExclusive reports enabling both latency profiles at once. The API also rejects a flag set to false,
// which the client still sends, so that existing callers keep their behavior.
func latencyProfilesExclusive(fasterLatency, completeness *bool) validation.RuleFunc {
	return func(any) error {
		if fasterLatency != nil && completeness != nil && *fasterLatency && *completeness {
			return errors.New("can't be enabled together with EnableCompleteness")
		}
		return nil
	}
}

// objectsRules returns the validation rules of the objects of a stream. Objects are required on create.
func objectsRules(create bool) []validation.Rule {
	return []validation.Rule{validation.When(create, validation.Required), validation.Length(0, MaxCDNObjects), validation.Each(validation.By(validateCDNObject))}
}

// validateCDNObject checks that an object of a stream is a non-nil StreamObjectProperty or StreamObjectEnvironment,
// and validates it.
func validateCDNObject(value any) error {
	switch o := value.(type) {
	case *StreamObjectProperty:
		if o == nil {
			return errors.New("object must not be nil")
		}
		return o.Validate()
	case *StreamObjectEnvironment:
		if o == nil {
			return errors.New("object must not be nil")
		}
		return o.Validate()
	case StreamObjectProperty:
		return o.Validate()
	case StreamObjectEnvironment:
		return o.Validate()
	default:
		return fmt.Errorf("object must be a StreamObjectProperty or a StreamObjectEnvironment, got %T", value)
	}
}

// Validate validates a StreamObjectProperty.
func (o StreamObjectProperty) Validate() error {
	return validation.Errors{
		"PropertyID": validation.Validate(o.PropertyID, validation.Required),
		"IntegrationType": validation.Validate(o.IntegrationType, validation.In(IntegrationTypeDSManaged).
			Error(fmt.Sprintf("value '%s' is invalid. Must be: '%s'", o.IntegrationType, IntegrationTypeDSManaged))),
	}.Filter()
}

// Validate validates a StreamObjectEnvironment.
func (o StreamObjectEnvironment) Validate() error {
	return validation.Errors{
		"EnvironmentID": validation.Validate(o.EnvironmentID, validation.Required),
	}.Filter()
}

// validateObjectNames reports a name that can't be sent in the comma-separated objectName query parameter.
func validateObjectNames(value any) error {
	names, ok := value.([]string)
	if !ok {
		return fmt.Errorf("expected a list of names, got %T", value)
	}
	if slices.Contains(names, "") {
		return errors.New("must not contain empty names")
	}
	if slices.ContainsFunc(names, func(name string) bool { return strings.Contains(name, ",") }) {
		return errors.New("must not contain names with commas")
	}
	return nil
}

// UnmarshalJSON decodes the destination of a stream, separating the saved destination ID from its details. It
// replaces the ID and the details of a reused value, so a destination without an ID doesn't keep an earlier one.
// JSON null leaves the value unchanged, like the standard decoder.
func (d *StreamDestinationDetails) UnmarshalJSON(data []byte) error {
	var raw map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&raw); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("destination: unexpected data after the JSON object")
	}
	if raw == nil {
		return nil
	}
	*d = StreamDestinationDetails{}
	if id, ok := raw["id"]; ok {
		delete(raw, "id")
		if id != nil {
			s, ok := id.(string)
			if !ok {
				return fmt.Errorf("destination id: expected a string, got %T", id)
			}
			d.ID = &s
		}
	}
	d.Details = raw
	return nil
}

// MarshalJSON encodes a destination in the API's flattened format.
func (d StreamDestinationDetails) MarshalJSON() ([]byte, error) {
	fields := make(map[string]any, len(d.Details)+1)
	for key, value := range d.Details {
		if key != "id" {
			fields[key] = value
		}
	}
	if d.ID != nil {
		fields["id"] = *d.ID
	}
	return json.Marshal(fields)
}

// Destination returns the destination settings as the typed destination of their destinationType, such as
// [S3Destination]. It's a convenience view for reading the settings, and it loses field presence: a setting that the
// response doesn't contain has the zero value, e.g. an empty DisplayName, just like a setting that the API returned
// empty. Use Details to tell absent settings from empty ones. The API doesn't return secrets, so secret fields such as
// SecretAccessKey are empty. Settings that the typed destination doesn't model are dropped, so even with the secrets supplied the result isn't a lossless destination to send in a request: Details is the only copy that keeps every returned setting. It returns nil for a
// stream without destination settings, and an error for a destination type that this package doesn't support.
func (d StreamDestinationDetails) Destination() (Destination, error) {
	if len(d.Details) == 0 {
		return nil, nil
	}
	rawType, ok := d.Details["destinationType"]
	if !ok {
		return nil, errors.New("destination: missing destinationType")
	}
	destinationType, ok := rawType.(string)
	if !ok {
		return nil, fmt.Errorf("destination: expected a string destinationType, got %T", rawType)
	}
	decode, ok := responseDestinations[DestinationType(strings.ToUpper(destinationType))]
	if !ok {
		return nil, fmt.Errorf("destination: unsupported destination type %q", destinationType)
	}
	data, err := json.Marshal(d.Details)
	if err != nil {
		return nil, fmt.Errorf("destination: %w", err)
	}
	destination, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("destination %s: %w", destinationType, err)
	}
	return destination, nil
}

// decodeDestination decodes the settings of a destination into the typed destination T.
func decodeDestination[T Destination](data []byte) (Destination, error) {
	var destination T
	if err := json.Unmarshal(data, &destination); err != nil {
		return nil, err
	}
	return destination, nil
}

// responseDestinations decodes the settings of each destination type into its typed destination.
var responseDestinations = map[DestinationType]func([]byte) (Destination, error){
	DestinationTypeS3:                 decodeDestination[S3Destination],
	DestinationTypeAzure:              decodeDestination[AzureDestination],
	DestinationTypeGCS:                decodeDestination[GCSDestination],
	DestinationTypeOracleCloudStorage: decodeDestination[OracleCloudStorageDestination],
	DestinationTypeS3Compatible:       decodeDestination[S3CompatibleDestination],
	DestinationTypeDatadog:            decodeDestination[DatadogDestination],
	DestinationTypeSplunk:             decodeDestination[SplunkDestination],
	DestinationTypeSumoLogic:          decodeDestination[SumoLogicDestination],
	DestinationTypeLoggly:             decodeDestination[LogglyDestination],
	DestinationTypeNewRelic:           decodeDestination[NewRelicDestination],
	DestinationTypeElasticsearch:      decodeDestination[ElasticsearchDestination],
	DestinationTypeDynatrace:          decodeDestination[DynatraceDestination],
	DestinationTypeTrafficPeak:        decodeDestination[TrafficPeakDestination],
	DestinationTypeHTTPS:              decodeDestination[HTTPSDestination],
}

func (d *ds) ListStreams(ctx context.Context, params ListStreamsRequest) (*ListStreamsResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("ListStreams")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListStreams, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, basePath+"/streams").
		AddQueryParam("streamType", string(params.StreamType)).
		AddQueryParamIf("status", params.Status, params.Status != "").
		AddQueryParamIf("objectName", strings.Join(params.ObjectNames, ","), len(params.ObjectNames) > 0).
		AddQueryParamIf("limit", strconv.FormatInt(params.Limit, 10), params.Limit > 0).
		AddQueryParamIf("cursor", params.Cursor, params.Cursor != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListStreams, err)
	}

	var result ListStreamsResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListStreams, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListStreams, d.Error(resp))
	}

	return &result, nil
}

func (d *ds) CreateStream(ctx context.Context, params CreateStreamRequest) (*CreateStreamResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("CreateStream")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateStream, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, basePath+"/streams").
		AddQueryParamIf("activate", "true", params.Activate).
		WithBody(params.Body.requestBody()).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrCreateStream, err)
	}

	var result CreateStreamResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("%w: %w", ErrCreateStream, d.Error(resp))
	}

	return &result, nil
}

func (d *ds) GetStream(ctx context.Context, params GetStreamRequest) (*GetStreamResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("GetStream")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrGetStream, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, basePath+"/streams/%d", params.StreamID).
		AddQueryParamFunc("version", func() string { return strconv.FormatInt(*params.Version, 10) }, params.Version != nil).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrGetStream, err)
	}

	var result GetStreamResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetStream, d.streamError(resp))
	}

	return &result, nil
}

func (d *ds) ReplaceStream(ctx context.Context, params ReplaceStreamRequest) (*ReplaceStreamResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("ReplaceStream")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrReplaceStream, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, basePath+"/streams/%d", params.StreamID).
		AddQueryParamIf("activate", "true", params.Activate).
		WithBody(params.Body.requestBody()).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrReplaceStream, err)
	}

	var result ReplaceStreamResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrReplaceStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrReplaceStream, d.streamError(resp))
	}

	return &result, nil
}

func (d *ds) PatchStream(ctx context.Context, params PatchStreamRequest) (*PatchStreamResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("PatchStream")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrPatchStream, ErrStructValidation, err)
	}

	req, err := request.NewPatch(ctx, basePath+"/streams/%d", params.StreamID).
		AddQueryParamIf("activate", "true", params.Activate).
		WithBody(params.Body.requestBody()).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrPatchStream, err)
	}

	var result PatchStreamResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrPatchStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrPatchStream, d.streamError(resp))
	}

	return &result, nil
}

func (d *ds) DeleteStream(ctx context.Context, params DeleteStreamRequest) error {
	logger := d.Log(ctx)
	logger.Debug("DeleteStream")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrDeleteStream, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, basePath+"/streams/%d", params.StreamID).Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %w", ErrDeleteStream, err)
	}

	resp, err := d.Exec(req, nil)
	if err != nil {
		return fmt.Errorf("%w: request failed: %w", ErrDeleteStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("%w: %w", ErrDeleteStream, d.streamError(resp))
	}

	return nil
}

func (d *ds) ListFields(ctx context.Context, params ListFieldsRequest) (*ListFieldsResponse, error) {
	logger := d.Log(ctx)
	logger.Debug("ListFields")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrListFields, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, basePath+"/fields").
		AddQueryParam("streamType", string(params.StreamType)).
		AddQueryParamIf("productId", params.ProductID, params.ProductID != "").
		AddQueryParamIf("type", params.Type, params.Type != "").
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %w", ErrListFields, err)
	}

	var result ListFieldsResponse
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListFields, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListFields, d.Error(resp))
	}

	return &result, nil
}

func (StreamObjectProperty) isStreamObject() {}

func (StreamObjectEnvironment) isStreamObject() {}

// typedObject is a stream object as the API receives it, with its type in the objectType field. Only the request
// bodies use it, so the exported object types don't need a MarshalJSON method.
type typedObject struct {
	StreamObject
}

// MarshalJSON encodes the object with its objectType. A nil object pointer is encoded as null.
func (o typedObject) MarshalJSON() ([]byte, error) {
	body, err := json.Marshal(o.StreamObject)
	if err != nil || string(body) == "null" {
		return body, err
	}
	switch o.StreamObject.(type) {
	case StreamObjectProperty, *StreamObjectProperty:
		return withTypeField(body, "objectType", ObjectTypeProperty)
	case StreamObjectEnvironment, *StreamObjectEnvironment:
		return withTypeField(body, "objectType", ObjectTypeEnvironment)
	default:
		return nil, fmt.Errorf("object must be a StreamObjectProperty or a StreamObjectEnvironment, got %T", o.StreamObject)
	}
}

// withObjectTypes returns the objects as the API receives them. It keeps a nil slice nil and an empty slice empty,
// because PatchStreamBody sends an empty slice to remove all objects.
func withObjectTypes(objects []StreamObject) []StreamObject {
	if objects == nil {
		return nil
	}
	typed := make([]StreamObject, len(objects))
	for i, object := range objects {
		if t, ok := object.(typedObject); ok {
			typed[i] = t
			continue
		}
		typed[i] = typedObject{object}
	}
	return typed
}

// requestBody returns the body as the API receives it, with the types of the destination and the objects.
func (b CreateStreamBody) requestBody() CreateStreamBody {
	b.Destination = withType(b.Destination)
	b.Objects = withObjectTypes(b.Objects)
	return b
}

// requestBody returns the body as the API receives it, with the types of the destination and the objects.
func (b ReplaceStreamBody) requestBody() ReplaceStreamBody {
	b.Destination = withType(b.Destination)
	b.Objects = withObjectTypes(b.Objects)
	return b
}

// requestBody returns the body as the API receives it, with the types of the destination and the objects.
func (b PatchStreamBody) requestBody() PatchStreamBody {
	b.Destination = withType(b.Destination)
	b.Objects = withObjectTypes(b.Objects)
	return b
}
