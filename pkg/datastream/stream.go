package datastream

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/request"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/edgegriderr"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// DetailedStreamVersion is returned from GetStream
	DetailedStreamVersion struct {
		ContractID            string                 `json:"contractId"`
		CreatedBy             string                 `json:"createdBy"`
		CreatedDate           string                 `json:"createdDate"`
		CollectMidgress       bool                   `json:"collectMidgress,omitempty"`
		DatasetFields         []DataSetField         `json:"datasetFields"`
		DeliveryConfiguration DeliveryConfiguration  `json:"deliveryConfiguration"`
		Destination           Destination            `json:"destination"`
		GroupID               int                    `json:"groupId,omitempty"`
		LatestVersion         int                    `json:"latestVersion"`
		ModifiedBy            string                 `json:"modifiedBy"`
		ModifiedDate          string                 `json:"modifiedDate"`
		NotificationEmails    []string               `json:"notificationEmails"`
		ProductID             string                 `json:"productId"`
		Properties            []Property             `json:"properties"`
		AppSecConfigs         []AppSecConfig         `json:"appSecConfigs"`
		AnswerXServiceIDs     []AnswerXServiceDetail `json:"serviceSubletterIds"`
		// Zones are the Edge DNS zones monitored by an EDNS stream. A nil list, as for other log types, is omitted from
		// the JSON, while an empty list that the API returned is kept.
		Zones              []Zone       `json:"zones,omitzero"`
		StreamID           int64        `json:"streamId"`
		StreamName         string       `json:"streamName"`
		StreamVersion      int64        `json:"streamVersion"`
		StreamStatus       StreamStatus `json:"streamStatus"`
		IntegrationType    string       `json:"integrationType"`
		SamplingPercentage int          `json:"samplingPercentage"`
		LogType            LogType      `json:"-"`

		// EnableFasterLatency tells whether a CDN stream uses the faster latency profile, and EnableCompleteness whether
		// it uses the completeness one. The API reports the profile only for the CDN streams of the accounts in the
		// latency coexistence program, so both are nil for the other accounts and for the other log types.
		EnableFasterLatency *bool `json:"enableFasterLatency,omitzero"`
		EnableCompleteness  *bool `json:"enableCompleteness,omitzero"`

		// EnvironmentConfigsPresent tells whether a CDN stream also monitors Delivery Manager environments. The API
		// returns a stream that monitors both properties and environments with its properties only, so only this
		// flag tells that the stream must be read with the pkg/datastream/v4 package to get its environments. A
		// stream that monitors only environments is rejected with [ErrDeliveryManagerStream] instead. The API
		// returns the flag only for CDN streams.
		EnvironmentConfigsPresent *bool `json:"environmentConfigsPresent,omitzero"`
	}

	// Destination provides detailed information about the destination’s configuration in the stream
	Destination struct {
		AuthenticationType AuthenticationType `json:"authenticationType"`
		CompressLogs       bool               `json:"compressLogs"`
		DestinationType    DestinationType    `json:"destinationType"`
		DisplayName        string             `json:"displayName"`
		Path               string             `json:"path"`
		Endpoint           string             `json:"endpoint"`
		IndexName          string             `json:"indexName"`
		ServiceAccountName string             `json:"serviceAccountName"`
		ProjectID          string             `json:"projectId"`
		Service            string             `json:"service"`
		Bucket             string             `json:"bucket"`
		Tags               string             `json:"tags"`
		Region             string             `json:"region"`
		AccountName        string             `json:"accountName"`
		Namespace          string             `json:"namespace"`
		ContainerName      string             `json:"containerName"`
		Source             string             `json:"source"`
		ContentType        string             `json:"contentType"`
		CustomHeaderName   string             `json:"customHeaderName"`
		CustomHeaderValue  string             `json:"customHeaderValue"`
		TLSHostname        string             `json:"tlsHostname"`
		MTLS               string             `json:"mTLS"`
	}

	// StreamConfiguration is used in CreateStream as a request body
	StreamConfiguration struct {
		ContractID            string                `json:"contractId,omitempty"`
		CollectMidgress       bool                  `json:"collectMidgress,omitempty"`
		DatasetFields         []DatasetFieldID      `json:"datasetFields,omitempty"`
		Destination           AbstractConnector     `json:"destination"`
		DeliveryConfiguration DeliveryConfiguration `json:"deliveryConfiguration"`
		GroupID               int                   `json:"groupId,omitempty"`
		NotificationEmails    []string              `json:"notificationEmails,omitempty"`
		Properties            []PropertyID          `json:"properties,omitempty"`
		// GTMProperties are the GTM properties to monitor. Required for GTM streams and omitted for other log types.
		// CreateStream and UpdateStream send them to the API in the properties field, so don't set Properties for GTM
		// streams. The gtmProperties JSON name only keeps them when the configuration itself is encoded and decoded.
		GTMProperties     []PropertyName     `json:"gtmProperties,omitempty"`
		AppSecConfigs     []AppSecConfigID   `json:"appSecConfigs,omitempty"`
		AnswerXServiceIDs []AnswerXServiceID `json:"serviceSubletterIds,omitempty"`
		// Zones are the Edge DNS zones to monitor. Required for EDNS streams and omitted for other log types.
		Zones              []ZoneName `json:"zones,omitempty"`
		StreamName         string     `json:"streamName"`
		SamplingPercentage int        `json:"samplingPercentage,omitempty"`
		// EnableFasterLatency selects the faster latency profile of a CDN stream, and EnableCompleteness the
		// completeness one. Set at most one of them, and only to true: the API rejects false. The API accepts them only
		// from the accounts in the latency profile program. The profile can't be changed after the stream is created,
		// and an update that sets neither keeps it.
		EnableFasterLatency *bool `json:"enableFasterLatency,omitempty"`
		EnableCompleteness  *bool `json:"enableCompleteness,omitempty"`
	}

	// DeliveryConfiguration of the configuration of log lines, names of the files sent to a destination, and delivery frequency for these files
	DeliveryConfiguration struct {
		// Delimiter separates the fields of the log lines: [DelimiterTypeSpace] or [DelimiterTypeTab]. It's required for
		// the [FormatTypeStructured] format and must be nil for the [FormatTypeJson] format.
		Delimiter        *DelimiterType `json:"fieldDelimiter,omitempty"`
		Format           FormatType     `json:"format"`
		Frequency        Frequency      `json:"frequency"`
		UploadFilePrefix string         `json:"uploadFilePrefix,omitempty"`
		UploadFileSuffix string         `json:"uploadFileSuffix,omitempty"`
	}

	// The Frequency of collecting logs from each uploader and sending these logs to a destination.
	Frequency struct {
		IntervalInSeconds IntervalInSeconds `json:"intervalInSeconds"`
	}

	// DataSets is a list of fields selected from the associated template that the stream monitors in logs
	DataSets struct {
		DataSetFields []DataSetField `json:"datasetFields"`
	}

	// DataSetField is a data set field selected from the associated template that the stream monitors in logs
	DataSetField struct {
		DatasetFieldID          int    `json:"datasetFieldId"`
		DatasetFieldDescription string `json:"datasetFieldDescription"`
		DatasetFieldJsonKey     string `json:"datasetFieldJsonKey"`
		DatasetFieldName        string `json:"datasetFieldName"`
		DatasetFieldGroup       string `json:"datasetFieldGroup"`
	}

	// DatasetFieldID is a dataset field value used in create stream request
	DatasetFieldID struct {
		DatasetFieldID int `json:"datasetFieldId"`
	}

	// Property identifies brief info about the properties monitored in the stream.
	Property struct {
		PropertyID      int    `json:"propertyId"`
		PropertyName    string `json:"propertyName"`
		IntegrationType string `json:"integrationType"`
	}

	// AppSecConfig holds the AppSec configuration associated with a stream.
	AppSecConfig struct {
		AppSecID   int    `json:"appSecId"`
		AppSecName string `json:"appSecName"`
	}

	// Zone identifies an Edge DNS zone monitored in an EDNS stream.
	Zone struct {
		// ZoneID is the ID of the Edge DNS zone.
		ZoneID int64 `json:"zoneId"`

		// ZoneName is the name of the Edge DNS zone.
		ZoneName string `json:"zoneName"`
	}

	// PropertyID identifies property details required in the create stream request.
	PropertyID struct {
		PropertyID int `json:"propertyId"`
	}

	// PropertyName identifies a GTM property by its name in the create stream request of a GTM stream.
	PropertyName struct {
		// PropertyName is the name of the GTM property to monitor.
		PropertyName string `json:"propertyName"`
	}

	// ZoneName identifies an Edge DNS zone by its name in an EDNS stream creation request.
	ZoneName struct {
		// ZoneName is the name of the Edge DNS zone to monitor.
		ZoneName string `json:"zoneName"`
	}

	// AppSecConfigID identifies AppSec config details required in the create stream request.
	AppSecConfigID struct {
		AppSecID int `json:"appSecId"`
	}

	// AnswerXServiceDetail contains information about an AnswerX service ID available for streaming.
	AnswerXServiceDetail struct {
		// SSID is the AnswerX service ID.
		SSID int64 `json:"ssid"`

		// Name is the display name of the AnswerX service.
		Name string `json:"name"`

		// Product is the product associated with the AnswerX service.
		Product string `json:"product"`
	}

	// AnswerXServiceID identifies an AnswerX service ID required in the create/update stream request.
	AnswerXServiceID struct {
		// SSID is the AnswerX service identifier to associate with the stream.
		SSID int64 `json:"ssid"`
	}

	// StreamStatus is used to create an enum of possible StreamStatus values
	StreamStatus string

	// AbstractConnector is an interface for all Connector types
	AbstractConnector interface {
		SetDestinationType()
		Validate() error
	}

	// DelimiterType enum
	DelimiterType string

	// FormatType enum
	FormatType string

	// IntervalInSeconds enum
	IntervalInSeconds int

	// CreateStreamRequest is passed to CreateStream
	CreateStreamRequest struct {
		StreamConfiguration StreamConfiguration
		Activate            bool
		LogType             LogType
	}

	// GetStreamRequest is passed to GetStream
	GetStreamRequest struct {
		StreamID int64
		Version  *int64
		LogType  LogType
	}

	// UpdateStreamRequest is passed to UpdateStream
	UpdateStreamRequest struct {
		StreamID            int64
		StreamConfiguration StreamConfiguration
		Activate            bool
		LogType             LogType
	}

	// StreamUpdate contains information about stream ID and version
	StreamUpdate struct {
		StreamID      int64 `json:"streamId"`
		StreamVersion int64 `json:"streamVersion"`
	}

	// DeleteStreamRequest is passed to DeleteStream
	DeleteStreamRequest struct {
		StreamID int64
		LogType  LogType
	}

	// ListStreamsRequest is passed to ListStreams
	ListStreamsRequest struct {
		// GroupID limits the streams to a group. Required for EDGEWORKERS streams.
		GroupID *int
		LogType LogType
	}

	// StreamDetails contains information about stream
	StreamDetails struct {
		ContractID         string                 `json:"contractId"`
		CreatedBy          string                 `json:"createdBy"`
		CreatedDate        string                 `json:"createdDate"`
		GroupID            int                    `json:"groupId"`
		LatestVersion      int64                  `json:"latestVersion"`
		ModifiedBy         string                 `json:"modifiedBy"`
		ModifiedDate       string                 `json:"modifiedDate"`
		Properties         []Property             `json:"properties"`
		ProductID          string                 `json:"productId"`
		StreamID           int64                  `json:"streamId"`
		StreamName         string                 `json:"streamName"`
		StreamStatus       StreamStatus           `json:"streamStatus"`
		StreamVersion      int64                  `json:"streamVersion"`
		IntegrationType    string                 `json:"integrationType"`
		SamplingPercentage int                    `json:"samplingPercentage"`
		LogType            LogType                `json:"-"`
		AppSecConfigs      []AppSecConfig         `json:"appSecConfigs"`
		AnswerXServiceIDs  []AnswerXServiceDetail `json:"serviceSubletterIds"`
		// Zones are the Edge DNS zones monitored by an EDNS stream. A nil list, as for other log types, is omitted from
		// the JSON, while an empty list that the API returned is kept.
		Zones []Zone `json:"zones,omitzero"`

		// EnvironmentConfigsPresent tells whether a CDN stream also monitors Delivery Manager environments, which the
		// API leaves out of the stream. See [DetailedStreamVersion.EnvironmentConfigsPresent].
		EnvironmentConfigsPresent *bool `json:"environmentConfigsPresent,omitzero"`
	}

	// LogType enumeration
	LogType string
)

const (
	// LogTypeCDN is the log type for CDN streams.
	LogTypeCDN LogType = "CDN"
	// LogTypeAppSec is the log type for AppSec streams.
	LogTypeAppSec LogType = "APPSEC"
	// LogTypeAnswerX is the log type for ANSWERX streams.
	LogTypeAnswerX LogType = "ANSWERX"
	// LogTypeEdgeWorkers is the log type for EDGEWORKERS streams. ListStreams requires GroupID for this log type,
	// because the API returns no streams without it.
	// The API selects all data set fields and ignores DatasetFields and Properties supplied on create or update, so
	// GetDatasetFields doesn't support this log type.
	LogTypeEdgeWorkers LogType = "EDGEWORKERS"
	// LogTypeEDNS is the log type for EDNS streams.
	LogTypeEDNS LogType = "EDNS"
	// LogTypeGTM is the log type for GTM streams.
	LogTypeGTM LogType = "GTM"
)

const (
	// StreamStatusActivated const
	StreamStatusActivated StreamStatus = "ACTIVATED"
	// StreamStatusDeactivated const
	StreamStatusDeactivated StreamStatus = "DEACTIVATED"
	// StreamStatusActivating const
	StreamStatusActivating StreamStatus = "ACTIVATING"
	// StreamStatusDeactivating const state
	StreamStatusDeactivating StreamStatus = "DEACTIVATING"
	// StreamStatusInactive const
	StreamStatusInactive StreamStatus = "INACTIVE"

	// DelimiterTypeSpace const
	DelimiterTypeSpace DelimiterType = "SPACE"
	// DelimiterTypeTab separates the fields of STRUCTURED log lines with a tab character. The API takes the name, not
	// the character.
	DelimiterTypeTab DelimiterType = "TAB"

	// FormatTypeStructured const
	FormatTypeStructured FormatType = "STRUCTURED"
	// FormatTypeJson const
	FormatTypeJson FormatType = "JSON"

	// IntervalInSeconds30 const
	IntervalInSeconds30 IntervalInSeconds = 30
	// IntervalInSeconds60 const
	IntervalInSeconds60 IntervalInSeconds = 60
)

// Validate validates LogType.
func (logType LogType) Validate() error {
	return validation.In(LogTypeCDN, LogTypeAppSec, LogTypeAnswerX, LogTypeEdgeWorkers, LogTypeEDNS, LogTypeGTM).
		Error(fmt.Sprintf("value '%s' is invalid. Must be one of: '%s', '%s', '%s', '%s', '%s' or '%s'",
			logType, LogTypeCDN, LogTypeAppSec, LogTypeAnswerX, LogTypeEdgeWorkers, LogTypeEDNS, LogTypeGTM)).
		Validate(logType)
}

// ToPathValue converts the LogType enum to the lowercase string used in URL paths.
func (logType LogType) ToPathValue() string {
	return strings.ToLower(string(logType))
}

// Validate validates ListStreamsRequest.
func (r ListStreamsRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		// check that the LogType field is not empty and is a valid value.
		"LogType": validation.Validate(r.LogType, validation.Required),
		"GroupID": validation.Validate(r.GroupID, validation.When(r.LogType == LogTypeEdgeWorkers, validation.Required, validation.Min(1))),
	})
}

// Validate validates PropertyID. Create and update requests validate the property IDs of CDN streams only, because
// the API ignores them for the other log types.
func (p PropertyID) Validate() error {
	return validation.Errors{
		"PropertyID": validation.Validate(p.PropertyID, validation.Required),
	}.Filter()
}

// Validate validates PropertyName.
func (p PropertyName) Validate() error {
	return validation.Errors{
		"PropertyName": validation.Validate(p.PropertyName, validation.Required),
	}.Filter()
}

// requestBody returns the body of a create or update request. GTM streams send their property names in the properties
// field, which other log types use for property IDs, so only a GTM configuration needs a different body.
func (c StreamConfiguration) requestBody() any {
	if len(c.GTMProperties) == 0 {
		return c
	}
	return struct {
		StreamConfiguration
		Properties []PropertyName `json:"properties"`
		// GTMProperties is always empty. It hides the gtmProperties field of the embedded configuration.
		GTMProperties []PropertyName `json:"gtmProperties,omitempty"`
	}{StreamConfiguration: c, Properties: c.GTMProperties}
}

// propertiesRules returns the validation rules of the property IDs in a create or update request. Only CDN streams
// require them and validate each ID. EDNS and GTM streams reject them, and the other log types ignore them.
func propertiesRules(logType LogType) []validation.Rule {
	switch logType {
	case LogTypeCDN:
		return []validation.Rule{validation.Required}
	case LogTypeEDNS, LogTypeGTM:
		return []validation.Rule{validation.Empty}
	default:
		return []validation.Rule{validation.Skip}
	}
}

// Validate validates ZoneName.
func (z ZoneName) Validate() error {
	return validation.Errors{
		"ZoneName": validation.Validate(z.ZoneName, validation.Required),
	}.Filter()
}

// Validate validates CreateStreamRequest
func (r CreateStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamConfiguration.DeliveryConfiguration":                             validation.Validate(r.StreamConfiguration.DeliveryConfiguration, validation.Required),
		"StreamConfiguration.DeliveryConfiguration.Delimiter":                   validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Delimiter, validation.When(r.StreamConfiguration.DeliveryConfiguration.Format == FormatTypeStructured, validation.Required, validation.In(DelimiterTypeSpace, DelimiterTypeTab)), validation.When(r.StreamConfiguration.DeliveryConfiguration.Format == FormatTypeJson, validation.Nil)),
		"StreamConfiguration.DeliveryConfiguration.Format":                      validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Format, validation.Required, validation.In(FormatTypeStructured, FormatTypeJson), validation.When(r.StreamConfiguration.DeliveryConfiguration.Delimiter != nil, validation.Required, validation.In(FormatTypeStructured))),
		"StreamConfiguration.DeliveryConfiguration.Frequency":                   validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Frequency, validation.Required),
		"StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds": validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds, validation.Required, validation.In(IntervalInSeconds30, IntervalInSeconds60)),
		"StreamConfiguration.Destination":                                       validation.Validate(r.StreamConfiguration.Destination, validation.Required),
		"StreamConfiguration.ContractId":                                        validation.Validate(r.StreamConfiguration.ContractID, validation.When(r.LogType != LogTypeCDN, validation.Required)),
		"StreamConfiguration.DatasetFields":                                     validation.Validate(r.StreamConfiguration.DatasetFields, validation.When(r.LogType == LogTypeCDN || r.LogType == LogTypeAnswerX || r.LogType == LogTypeEDNS || r.LogType == LogTypeGTM, validation.Required), validation.When(r.LogType == LogTypeAppSec, validation.Empty)),
		"StreamConfiguration.GroupID":                                           validation.Validate(r.StreamConfiguration.GroupID, validation.When(r.LogType == LogTypeCDN, validation.When(r.StreamConfiguration.GroupID != 0, validation.Min(1))), validation.When(r.LogType != LogTypeCDN, validation.Required, validation.Min(1))),
		"StreamConfiguration.Properties":                                        validation.Validate(r.StreamConfiguration.Properties, propertiesRules(r.LogType)...),
		"StreamConfiguration.GTMProperties":                                     validation.Validate(r.StreamConfiguration.GTMProperties, validation.When(r.LogType == LogTypeGTM, validation.Required).Else(validation.Empty)),
		"StreamConfiguration.Zones":                                             validation.Validate(r.StreamConfiguration.Zones, validation.When(r.LogType == LogTypeEDNS, validation.Required).Else(validation.Empty)),
		"StreamConfiguration.AppSecConfigs":                                     validation.Validate(r.StreamConfiguration.AppSecConfigs, validation.When(r.LogType == LogTypeAppSec, validation.Required), validation.When(r.LogType == LogTypeEDNS || r.LogType == LogTypeGTM, validation.Empty)),
		"StreamConfiguration.AnswerXServiceIDs":                                 validation.Validate(r.StreamConfiguration.AnswerXServiceIDs, validation.When(r.LogType == LogTypeAnswerX, validation.Required), validation.When(r.LogType == LogTypeEDNS || r.LogType == LogTypeGTM, validation.Empty)),
		"StreamConfiguration.StreamName":                                        validation.Validate(r.StreamConfiguration.StreamName, validation.Required),
		"StreamConfiguration.SamplingPercentage":                                validation.Validate(r.StreamConfiguration.SamplingPercentage, validation.When(r.StreamConfiguration.SamplingPercentage != 0, validation.Min(1), validation.Max(100))),
		"StreamConfiguration.EnableFasterLatency":                               validation.Validate(r.StreamConfiguration.EnableFasterLatency, latencyProfileRule(r.LogType == LogTypeCDN, r.StreamConfiguration.EnableFasterLatency, r.StreamConfiguration.EnableCompleteness, "EnableCompleteness")),
		"StreamConfiguration.EnableCompleteness":                                validation.Validate(r.StreamConfiguration.EnableCompleteness, latencyProfileRule(r.LogType == LogTypeCDN, r.StreamConfiguration.EnableCompleteness, nil, "")),
		"LogType":                                                               validation.Validate(r.LogType, validation.Required),
	})
}

// latencyProfileRule returns the validation rule of one latency profile flag, EnableFasterLatency or
// EnableCompleteness. The API accepts a flag only when it is true, the stream is a CDN stream, and the other flag
// isn't true as well. other and otherName are the other flag and its name for the error message. Pass a nil other
// for one of the two flags, so that setting both flags is reported once, not twice.
func latencyProfileRule(cdn bool, flag, other *bool, otherName string) validation.Rule {
	return validation.By(func(any) error {
		switch {
		case flag == nil:
			return nil
		case !*flag:
			return errors.New("must be true when set; omit it instead")
		case !cdn:
			return fmt.Errorf("is supported only for %s streams", LogTypeCDN)
		case other != nil && *other:
			return fmt.Errorf("can't be enabled together with %s", otherName)
		}
		return nil
	})
}

// Validate validates GetStreamRequest
func (r GetStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"streamId": validation.Validate(r.StreamID, validation.Required),
		"LogType":  validation.Validate(r.LogType, validation.Required),
	})
}

// Validate validates UpdateStreamRequest
func (r UpdateStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"StreamConfiguration.DeliveryConfiguration":                             validation.Validate(r.StreamConfiguration.DeliveryConfiguration, validation.Required),
		"StreamConfiguration.DeliveryConfiguration.Delimiter":                   validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Delimiter, validation.When(r.StreamConfiguration.DeliveryConfiguration.Format == FormatTypeStructured, validation.Required, validation.In(DelimiterTypeSpace, DelimiterTypeTab)), validation.When(r.StreamConfiguration.DeliveryConfiguration.Format == FormatTypeJson, validation.Nil)),
		"StreamConfiguration.DeliveryConfiguration.Format":                      validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Format, validation.In(FormatTypeStructured, FormatTypeJson)),
		"StreamConfiguration.DeliveryConfiguration.Frequency":                   validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Frequency, validation.Required),
		"StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds": validation.Validate(r.StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds, validation.Required, validation.In(IntervalInSeconds30, IntervalInSeconds60)),
		"StreamConfiguration.Destination":                                       validation.Validate(r.StreamConfiguration.Destination, validation.Required),
		"StreamConfiguration.ContractId":                                        validation.Validate(r.StreamConfiguration.ContractID, validation.When(r.LogType != LogTypeCDN, validation.Required)),
		"StreamConfiguration.DatasetFields":                                     validation.Validate(r.StreamConfiguration.DatasetFields, validation.When(r.LogType == LogTypeCDN || r.LogType == LogTypeAnswerX || r.LogType == LogTypeEDNS || r.LogType == LogTypeGTM, validation.Required), validation.When(r.LogType == LogTypeAppSec, validation.Empty)),
		"StreamConfiguration.GroupID":                                           validation.Validate(r.StreamConfiguration.GroupID, validation.When(r.LogType == LogTypeCDN, validation.When(r.StreamConfiguration.GroupID != 0, validation.Min(1))), validation.When(r.LogType != LogTypeCDN, validation.In(0))),
		"StreamConfiguration.Properties":                                        validation.Validate(r.StreamConfiguration.Properties, propertiesRules(r.LogType)...),
		"StreamConfiguration.GTMProperties":                                     validation.Validate(r.StreamConfiguration.GTMProperties, validation.When(r.LogType == LogTypeGTM, validation.Required).Else(validation.Empty)),
		"StreamConfiguration.Zones":                                             validation.Validate(r.StreamConfiguration.Zones, validation.When(r.LogType == LogTypeEDNS, validation.Required).Else(validation.Empty)),
		"StreamConfiguration.AppSecConfigs":                                     validation.Validate(r.StreamConfiguration.AppSecConfigs, validation.When(r.LogType == LogTypeAppSec, validation.Required), validation.When(r.LogType == LogTypeEDNS || r.LogType == LogTypeGTM, validation.Empty)),
		"StreamConfiguration.AnswerXServiceIDs":                                 validation.Validate(r.StreamConfiguration.AnswerXServiceIDs, validation.When(r.LogType == LogTypeAnswerX, validation.Required), validation.When(r.LogType == LogTypeEDNS || r.LogType == LogTypeGTM, validation.Empty)),
		"StreamConfiguration.StreamName":                                        validation.Validate(r.StreamConfiguration.StreamName, validation.Required),
		"StreamConfiguration.SamplingPercentage":                                validation.Validate(r.StreamConfiguration.SamplingPercentage, validation.When(r.StreamConfiguration.SamplingPercentage != 0, validation.Min(1), validation.Max(100))),
		"StreamConfiguration.EnableFasterLatency":                               validation.Validate(r.StreamConfiguration.EnableFasterLatency, latencyProfileRule(r.LogType == LogTypeCDN, r.StreamConfiguration.EnableFasterLatency, r.StreamConfiguration.EnableCompleteness, "EnableCompleteness")),
		"StreamConfiguration.EnableCompleteness":                                validation.Validate(r.StreamConfiguration.EnableCompleteness, latencyProfileRule(r.LogType == LogTypeCDN, r.StreamConfiguration.EnableCompleteness, nil, "")),
		"LogType":                                                               validation.Validate(r.LogType, validation.Required),
	})
}

// Validate validates DeleteStreamRequest
func (r DeleteStreamRequest) Validate() error {
	return edgegriderr.ParseValidationErrors(validation.Errors{
		"streamId": validation.Validate(r.StreamID, validation.Required),
		"LogType":  validation.Validate(r.LogType, validation.Required),
	})
}

// prepareCreateStreamRequest checks the destination, sets its type, trims ContractID, and validates the request. It
// rejects a nil or typed-nil destination before SetDestinationType is called on it.
func prepareCreateStreamRequest(params *CreateStreamRequest) error {
	if err := validation.Required.Validate(params.StreamConfiguration.Destination); err != nil {
		return fmt.Errorf("StreamConfiguration.Destination: %w", err)
	}
	params.StreamConfiguration.Destination.SetDestinationType()
	params.StreamConfiguration.ContractID = strings.TrimSpace(params.StreamConfiguration.ContractID)
	return params.Validate()
}

// prepareUpdateStreamRequest checks the destination, sets its type, trims ContractID, and validates the request. It
// rejects a nil or typed-nil destination before SetDestinationType is called on it.
func prepareUpdateStreamRequest(params *UpdateStreamRequest) error {
	if err := validation.Required.Validate(params.StreamConfiguration.Destination); err != nil {
		return fmt.Errorf("StreamConfiguration.Destination: %w", err)
	}
	params.StreamConfiguration.Destination.SetDestinationType()
	params.StreamConfiguration.ContractID = strings.TrimSpace(params.StreamConfiguration.ContractID)
	return params.Validate()
}

func (d *ds) CreateStream(ctx context.Context, params CreateStreamRequest) (*DetailedStreamVersion, error) {
	logger := d.Log(ctx)
	logger.Debug("CreateStream")

	if err := prepareCreateStreamRequest(&params); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrCreateStream, ErrStructValidation, err)
	}

	req, err := request.NewPost(ctx, "/datastream-config-api/v3/log/%s/streams", params.LogType.ToPathValue()).
		AddQueryParam("activate", strconv.FormatBool(params.Activate)).
		WithBody(params.StreamConfiguration.requestBody()).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %s", ErrCreateStream, err)
	}

	var rval DetailedStreamVersion
	resp, err := d.Exec(req, &rval)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrCreateStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("%w: %w", ErrCreateStream, d.Error(resp))
	}

	// echo the log type back in the response since the API does not return it.
	rval.LogType = params.LogType

	return &rval, nil
}

func (d *ds) GetStream(ctx context.Context, params GetStreamRequest) (*DetailedStreamVersion, error) {
	logger := d.Log(ctx)
	logger.Debug("GetStream")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %s", ErrGetStream, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/datastream-config-api/v3/log/%s/streams/%d", params.LogType.ToPathValue(), params.StreamID).
		AddQueryParamFunc("version", func() string { return strconv.FormatInt(*params.Version, 10) }, params.Version != nil).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %s", ErrGetStream, err)
	}

	var rval DetailedStreamVersion
	resp, err := d.Exec(req, &rval)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrGetStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrGetStream, d.streamError(resp))
	}

	// propagate log type to stream details since GetStreamRequest requires log type and the API does not return it
	rval.LogType = params.LogType

	return &rval, nil
}

func (d *ds) UpdateStream(ctx context.Context, params UpdateStreamRequest) (*DetailedStreamVersion, error) {
	logger := d.Log(ctx)
	logger.Debug("UpdateStream")

	if err := prepareUpdateStreamRequest(&params); err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrUpdateStream, ErrStructValidation, err)
	}

	req, err := request.NewPut(ctx, "/datastream-config-api/v3/log/%s/streams/%d", params.LogType.ToPathValue(), params.StreamID).
		AddQueryParam("activate", strconv.FormatBool(params.Activate)).
		WithBody(params.StreamConfiguration.requestBody()).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %s", ErrUpdateStream, err)
	}

	var rval DetailedStreamVersion
	resp, err := d.Exec(req, &rval)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrUpdateStream, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrUpdateStream, d.streamError(resp))
	}

	// echo the log type back in the response since the API does not return it.
	rval.LogType = params.LogType

	return &rval, nil
}

func (d *ds) DeleteStream(ctx context.Context, params DeleteStreamRequest) error {
	logger := d.Log(ctx)
	logger.Debug("DeleteStream")

	if err := params.Validate(); err != nil {
		return fmt.Errorf("%w: %w: %s", ErrDeleteStream, ErrStructValidation, err)
	}

	req, err := request.NewDelete(ctx, "/datastream-config-api/v3/log/%s/streams/%d", params.LogType.ToPathValue(), params.StreamID).Build()
	if err != nil {
		return fmt.Errorf("%w: failed to create request: %s", ErrDeleteStream, err)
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

func (d *ds) ListStreams(ctx context.Context, params ListStreamsRequest) ([]StreamDetails, error) {
	logger := d.Log(ctx)
	logger.Debug("ListStreams")

	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w: %s", ErrListStreams, ErrStructValidation, err)
	}

	req, err := request.NewGet(ctx, "/datastream-config-api/v3/log/%s/streams", params.LogType.ToPathValue()).
		AddQueryParamFunc("groupId", func() string { return strconv.Itoa(*params.GroupID) }, params.GroupID != nil).
		Build()
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create request: %s", ErrListStreams, err)
	}

	var result []StreamDetails
	resp, err := d.Exec(req, &result)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed: %w", ErrListStreams, err)
	}
	defer session.CloseResponseBody(resp)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %w", ErrListStreams, d.Error(resp))
	}

	// propagate log type to stream details since ListStreamsRequest requires log type and the API does not return it
	for i := range result {
		result[i].LogType = params.LogType
	}

	return result, nil
}
