package v4

import (
	"encoding/json"
	"fmt"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// Destination is an inline destination, one of [S3Destination], [AzureDestination], [GCSDestination],
	// [OracleCloudStorageDestination], [S3CompatibleDestination], [DatadogDestination], [SplunkDestination],
	// [SumoLogicDestination], [LogglyDestination], [NewRelicDestination], [ElasticsearchDestination],
	// [DynatraceDestination], [TrafficPeakDestination], or [HTTPSDestination]. Its fields are named like those of
	// the DataStream V3 destinations. The methods that send a stream add its type as the `destinationType` field, so
	// the destination types have no MarshalJSON method of their own, and a struct that embeds one keeps its fields.
	Destination interface {
		// Validate validates the destination.
		Validate() error

		// DestinationType returns the type of the destination.
		DestinationType() DestinationType
	}

	// DestinationType is the type of destination.
	DestinationType string

	// AuthenticationType is the authentication type of the endpoint of a destination.
	AuthenticationType string

	// S3Destination delivers logs to an Amazon S3 bucket.
	S3Destination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AccessKey is the access key of the bucket. Required.
		AccessKey string `json:"accessKey"`

		// Bucket is the name of the bucket. Required.
		Bucket string `json:"bucket"`

		// Path is the path to the folder in the bucket.
		Path string `json:"path,omitempty"`

		// Region is the region of the bucket. Required.
		Region string `json:"region"`

		// SecretAccessKey is the secret access key of the bucket. Required.
		SecretAccessKey string `json:"secretAccessKey"`
	}

	// AzureDestination delivers logs to an Azure Storage container.
	AzureDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AccessKey is the access key of the storage account. Required.
		AccessKey string `json:"accessKey"`

		// AccountName is the name of the storage account. Required.
		AccountName string `json:"accountName"`

		// ContainerName is the name of the container. Required.
		ContainerName string `json:"containerName"`

		// Path is the path to the folder in the container. Required.
		Path string `json:"path"`
	}

	// GCSDestination delivers logs to a Google Cloud Storage bucket.
	GCSDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// Bucket is the name of the bucket. Required.
		Bucket string `json:"bucket"`

		// Path is the path to the folder in the bucket.
		Path string `json:"path,omitempty"`

		// PrivateKey is the private key of the service account. Required.
		PrivateKey string `json:"privateKey"`

		// ProjectID is the ID of the Google Cloud project. Required.
		ProjectID string `json:"projectId"`

		// ServiceAccountName is the name of the service account. Required.
		ServiceAccountName string `json:"serviceAccountName"`
	}

	// OracleCloudStorageDestination delivers logs to an Oracle Cloud Storage bucket.
	OracleCloudStorageDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AccessKey is the access key of the bucket. Required.
		AccessKey string `json:"accessKey"`

		// Bucket is the name of the bucket. Required.
		Bucket string `json:"bucket"`

		// Namespace is the namespace of the bucket. Required.
		Namespace string `json:"namespace"`

		// Path is the path to the folder in the bucket. Required.
		Path string `json:"path"`

		// Region is the region of the bucket. Required.
		Region string `json:"region"`

		// SecretAccessKey is the secret access key of the bucket. Required.
		SecretAccessKey string `json:"secretAccessKey"`
	}

	// S3CompatibleDestination delivers logs to a bucket in an S3-compatible storage service.
	S3CompatibleDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AccessKey is the access key of the bucket. Required.
		AccessKey string `json:"accessKey"`

		// Bucket is the name of the bucket. Required.
		Bucket string `json:"bucket"`

		// Endpoint is the host name of the storage. Required.
		Endpoint string `json:"endpoint"`

		// Path is the path to the folder in the bucket.
		Path string `json:"path,omitempty"`

		// Region is the region of the bucket. Required.
		Region string `json:"region"`

		// SecretAccessKey is the secret access key of the bucket. Required.
		SecretAccessKey string `json:"secretAccessKey"`
	}

	// DatadogDestination delivers logs to Datadog.
	DatadogDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AuthToken is the API key of the Datadog account. Required.
		AuthToken string `json:"authToken"`

		// CompressLogs compresses the logs before delivery.
		CompressLogs bool `json:"compressLogs"`

		// Endpoint is the Datadog logs intake URL. Required.
		Endpoint string `json:"endpoint"`

		// Service is the service name attached to the logs.
		Service string `json:"service,omitempty"`

		// Source is the source attached to the logs.
		Source string `json:"source,omitempty"`

		// Tags are the tags attached to the logs.
		Tags string `json:"tags,omitempty"`
	}

	// SplunkDestination delivers logs to Splunk.
	SplunkDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// CompressLogs compresses the logs before delivery.
		CompressLogs bool `json:"compressLogs"`

		// Endpoint is the URL of the HTTP Event Collector. Required.
		Endpoint string `json:"endpoint"`

		// EventCollectorToken is the token of the HTTP Event Collector. Required.
		EventCollectorToken string `json:"eventCollectorToken"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`

		// TLSHostname is the host name in the certificate of the endpoint, for mutual TLS.
		TLSHostname string `json:"tlsHostname,omitempty"`

		// CACert is the certificate of the authority that signed the certificate of the endpoint, for mutual TLS.
		CACert string `json:"caCert,omitempty"`

		// ClientCert is the client certificate, for mutual TLS.
		ClientCert string `json:"clientCert,omitempty"`

		// ClientKey is the private key of the client certificate, for mutual TLS.
		ClientKey string `json:"clientKey,omitempty"`
	}

	// SumoLogicDestination delivers logs to Sumo Logic.
	SumoLogicDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// CollectorCode is the unique code of the HTTP source collector. Required.
		CollectorCode string `json:"collectorCode"`

		// CompressLogs compresses the logs before delivery.
		CompressLogs bool `json:"compressLogs"`

		// ContentType is the content type of the logs, such as `application/json`.
		ContentType string `json:"contentType,omitempty"`

		// Endpoint is the URL of the HTTP source collector. Required.
		Endpoint string `json:"endpoint"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`
	}

	// LogglyDestination delivers logs to Loggly.
	LogglyDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AuthToken is the customer token of the Loggly account. Required.
		AuthToken string `json:"authToken"`

		// Endpoint is the Loggly bulk upload URL. Required.
		Endpoint string `json:"endpoint"`

		// Tags are the tags attached to the logs.
		Tags string `json:"tags,omitempty"`

		// ContentType is the content type of the logs, such as `application/json`.
		ContentType string `json:"contentType,omitempty"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`
	}

	// NewRelicDestination delivers logs to New Relic.
	NewRelicDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AuthToken is the Log API token of the New Relic account. Required.
		AuthToken string `json:"authToken"`

		// Endpoint is the New Relic Log API URL. Required.
		Endpoint string `json:"endpoint"`

		// ContentType is the content type of the logs, such as `application/json`.
		ContentType string `json:"contentType,omitempty"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`
	}

	// ElasticsearchDestination delivers logs to Elasticsearch.
	ElasticsearchDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// Endpoint is the bulk API URL of the Elasticsearch cluster. Required.
		Endpoint string `json:"endpoint"`

		// IndexName is the name of the index that receives the logs. Required.
		IndexName string `json:"indexName"`

		// Password is the password of the user. Required.
		Password string `json:"password"`

		// UserName is the name of the user. Required.
		UserName string `json:"userName"`

		// ContentType is the content type of the logs, such as `application/json`.
		ContentType string `json:"contentType,omitempty"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`

		// TLSHostname is the host name in the certificate of the endpoint, for mutual TLS.
		TLSHostname string `json:"tlsHostname,omitempty"`

		// CACert is the certificate of the authority that signed the certificate of the endpoint, for mutual TLS.
		CACert string `json:"caCert,omitempty"`

		// ClientCert is the client certificate, for mutual TLS.
		ClientCert string `json:"clientCert,omitempty"`

		// ClientKey is the private key of the client certificate, for mutual TLS.
		ClientKey string `json:"clientKey,omitempty"`
	}

	// DynatraceDestination delivers logs to Dynatrace.
	DynatraceDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AuthToken is the API token of the Dynatrace account. Required.
		AuthToken string `json:"authToken"`

		// Endpoint is the URL of the Dynatrace log ingestion API. Required.
		Endpoint string `json:"endpoint"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`
	}

	// TrafficPeakDestination delivers logs to TrafficPeak.
	TrafficPeakDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AuthenticationType is the authentication type of the endpoint. The API uses [AuthenticationTypeBasic] when
		// omitted.
		AuthenticationType AuthenticationType `json:"authenticationType,omitempty"`

		// CompressLogs compresses the logs before delivery.
		CompressLogs bool `json:"compressLogs"`

		// ContentType is the content type of the logs, such as `application/json`.
		ContentType string `json:"contentType,omitempty"`

		// Endpoint is the TrafficPeak ingestion URL. Required.
		Endpoint string `json:"endpoint"`

		// Password is the password of the user. Required.
		Password string `json:"password"`

		// UserName is the name of the user. Required.
		UserName string `json:"userName"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`
	}

	// HTTPSDestination delivers logs to a custom HTTPS endpoint.
	HTTPSDestination struct {
		// DisplayName is the display name of the destination. Required.
		DisplayName string `json:"displayName"`

		// AuthenticationType is the authentication type of the endpoint. It's [AuthenticationTypeNone] or
		// [AuthenticationTypeBasic]. With [AuthenticationTypeBasic], UserName and Password are required.
		AuthenticationType AuthenticationType `json:"authenticationType,omitempty"`

		// CompressLogs compresses the logs before delivery.
		CompressLogs bool `json:"compressLogs"`

		// ContentType is the content type of the logs, such as `application/json`.
		ContentType string `json:"contentType,omitempty"`

		// Endpoint is the HTTPS endpoint. Required.
		Endpoint string `json:"endpoint"`

		// Password is the password for basic authentication.
		Password string `json:"password,omitempty"`

		// UserName is the user name for basic authentication.
		UserName string `json:"userName,omitempty"`

		// CustomHeaderName is the name of a custom header sent with the logs.
		CustomHeaderName string `json:"customHeaderName,omitempty"`

		// CustomHeaderValue is the value of the custom header. Set it together with CustomHeaderName.
		CustomHeaderValue string `json:"customHeaderValue,omitempty"`

		// TLSHostname is the host name in the certificate of the endpoint, for mutual TLS.
		TLSHostname string `json:"tlsHostname,omitempty"`

		// CACert is the certificate of the authority that signed the certificate of the endpoint, for mutual TLS.
		CACert string `json:"caCert,omitempty"`

		// ClientCert is the client certificate, for mutual TLS.
		ClientCert string `json:"clientCert,omitempty"`

		// ClientKey is the private key of the client certificate, for mutual TLS.
		ClientKey string `json:"clientKey,omitempty"`
	}
)

const (
	// AuthenticationTypeNone is the authentication type for an endpoint without authentication.
	AuthenticationTypeNone AuthenticationType = "NONE"

	// AuthenticationTypeBasic is the authentication type for an endpoint with basic authentication, which needs a
	// user name and a password.
	AuthenticationTypeBasic AuthenticationType = "BASIC"
)

const (
	// DestinationTypeS3 is the type of [S3Destination].
	DestinationTypeS3 DestinationType = "S3"

	// DestinationTypeAzure is the type of [AzureDestination].
	DestinationTypeAzure DestinationType = "AZURE"

	// DestinationTypeGCS is the type of [GCSDestination].
	DestinationTypeGCS DestinationType = "GCS"

	// DestinationTypeOracleCloudStorage is the type of [OracleCloudStorageDestination].
	DestinationTypeOracleCloudStorage DestinationType = "ORACLE_CLOUD_STORAGE"

	// DestinationTypeS3Compatible is the type of [S3CompatibleDestination].
	DestinationTypeS3Compatible DestinationType = "S3_COMPATIBLE"

	// DestinationTypeDatadog is the type of [DatadogDestination].
	DestinationTypeDatadog DestinationType = "DATADOG"

	// DestinationTypeSplunk is the type of [SplunkDestination].
	DestinationTypeSplunk DestinationType = "SPLUNK"

	// DestinationTypeSumoLogic is the type of [SumoLogicDestination].
	DestinationTypeSumoLogic DestinationType = "SUMO_LOGIC"

	// DestinationTypeLoggly is the type of [LogglyDestination].
	DestinationTypeLoggly DestinationType = "LOGGLY"

	// DestinationTypeNewRelic is the type of [NewRelicDestination].
	DestinationTypeNewRelic DestinationType = "NEWRELIC"

	// DestinationTypeElasticsearch is the type of [ElasticsearchDestination].
	DestinationTypeElasticsearch DestinationType = "ELASTICSEARCH"

	// DestinationTypeDynatrace is the type of [DynatraceDestination].
	DestinationTypeDynatrace DestinationType = "DYNATRACE"

	// DestinationTypeTrafficPeak is the type of [TrafficPeakDestination].
	DestinationTypeTrafficPeak DestinationType = "TRAFFICPEAK"

	// DestinationTypeHTTPS is the type of [HTTPSDestination].
	DestinationTypeHTTPS DestinationType = "HTTPS"
)

var (
	_ Destination = S3Destination{}
	_ Destination = AzureDestination{}
	_ Destination = GCSDestination{}
	_ Destination = OracleCloudStorageDestination{}
	_ Destination = S3CompatibleDestination{}
	_ Destination = DatadogDestination{}
	_ Destination = SplunkDestination{}
	_ Destination = SumoLogicDestination{}
	_ Destination = LogglyDestination{}
	_ Destination = NewRelicDestination{}
	_ Destination = ElasticsearchDestination{}
	_ Destination = DynatraceDestination{}
	_ Destination = TrafficPeakDestination{}
	_ Destination = HTTPSDestination{}
)

// DestinationType returns [DestinationTypeS3].
func (d S3Destination) DestinationType() DestinationType { return DestinationTypeS3 }

// Validate validates S3Destination.
func (d S3Destination) Validate() error {
	return validation.Errors{
		"DisplayName":     validation.Validate(d.DisplayName, validation.Required),
		"AccessKey":       validation.Validate(d.AccessKey, validation.Required),
		"Bucket":          validation.Validate(d.Bucket, validation.Required),
		"Region":          validation.Validate(d.Region, validation.Required),
		"SecretAccessKey": validation.Validate(d.SecretAccessKey, validation.Required),
	}.Filter()
}

// DestinationType returns [DestinationTypeAzure].
func (d AzureDestination) DestinationType() DestinationType { return DestinationTypeAzure }

// Validate validates AzureDestination.
func (d AzureDestination) Validate() error {
	return validation.Errors{
		"DisplayName":   validation.Validate(d.DisplayName, validation.Required),
		"AccessKey":     validation.Validate(d.AccessKey, validation.Required),
		"AccountName":   validation.Validate(d.AccountName, validation.Required),
		"ContainerName": validation.Validate(d.ContainerName, validation.Required),
		"Path":          validation.Validate(d.Path, validation.Required),
	}.Filter()
}

// DestinationType returns [DestinationTypeGCS].
func (d GCSDestination) DestinationType() DestinationType { return DestinationTypeGCS }

// Validate validates GCSDestination.
func (d GCSDestination) Validate() error {
	return validation.Errors{
		"DisplayName":        validation.Validate(d.DisplayName, validation.Required),
		"Bucket":             validation.Validate(d.Bucket, validation.Required),
		"PrivateKey":         validation.Validate(d.PrivateKey, validation.Required),
		"ProjectID":          validation.Validate(d.ProjectID, validation.Required),
		"ServiceAccountName": validation.Validate(d.ServiceAccountName, validation.Required),
	}.Filter()
}

// DestinationType returns [DestinationTypeOracleCloudStorage].
func (d OracleCloudStorageDestination) DestinationType() DestinationType {
	return DestinationTypeOracleCloudStorage
}

// Validate validates OracleCloudStorageDestination.
func (d OracleCloudStorageDestination) Validate() error {
	return validation.Errors{
		"DisplayName":     validation.Validate(d.DisplayName, validation.Required),
		"AccessKey":       validation.Validate(d.AccessKey, validation.Required),
		"Bucket":          validation.Validate(d.Bucket, validation.Required),
		"Namespace":       validation.Validate(d.Namespace, validation.Required),
		"Path":            validation.Validate(d.Path, validation.Required),
		"Region":          validation.Validate(d.Region, validation.Required),
		"SecretAccessKey": validation.Validate(d.SecretAccessKey, validation.Required),
	}.Filter()
}

// DestinationType returns [DestinationTypeS3Compatible].
func (d S3CompatibleDestination) DestinationType() DestinationType {
	return DestinationTypeS3Compatible
}

// Validate validates S3CompatibleDestination.
func (d S3CompatibleDestination) Validate() error {
	return validation.Errors{
		"DisplayName":     validation.Validate(d.DisplayName, validation.Required),
		"AccessKey":       validation.Validate(d.AccessKey, validation.Required),
		"Bucket":          validation.Validate(d.Bucket, validation.Required),
		"Endpoint":        validation.Validate(d.Endpoint, validation.Required),
		"Region":          validation.Validate(d.Region, validation.Required),
		"SecretAccessKey": validation.Validate(d.SecretAccessKey, validation.Required),
	}.Filter()
}

// DestinationType returns [DestinationTypeDatadog].
func (d DatadogDestination) DestinationType() DestinationType { return DestinationTypeDatadog }

// Validate validates DatadogDestination.
func (d DatadogDestination) Validate() error {
	return validation.Errors{
		"DisplayName": validation.Validate(d.DisplayName, validation.Required),
		"AuthToken":   validation.Validate(d.AuthToken, validation.Required),
		"Endpoint":    validation.Validate(d.Endpoint, validation.Required),
	}.Filter()
}

// DestinationType returns [DestinationTypeSplunk].
func (d SplunkDestination) DestinationType() DestinationType { return DestinationTypeSplunk }

// Validate validates SplunkDestination.
func (d SplunkDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName":         validation.Validate(d.DisplayName, validation.Required),
		"Endpoint":            validation.Validate(d.Endpoint, validation.Required),
		"EventCollectorToken": validation.Validate(d.EventCollectorToken, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeSumoLogic].
func (d SumoLogicDestination) DestinationType() DestinationType { return DestinationTypeSumoLogic }

// Validate validates SumoLogicDestination.
func (d SumoLogicDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName":   validation.Validate(d.DisplayName, validation.Required),
		"CollectorCode": validation.Validate(d.CollectorCode, validation.Required),
		"Endpoint":      validation.Validate(d.Endpoint, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeLoggly].
func (d LogglyDestination) DestinationType() DestinationType { return DestinationTypeLoggly }

// Validate validates LogglyDestination.
func (d LogglyDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName": validation.Validate(d.DisplayName, validation.Required),
		"AuthToken":   validation.Validate(d.AuthToken, validation.Required),
		"Endpoint":    validation.Validate(d.Endpoint, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeNewRelic].
func (d NewRelicDestination) DestinationType() DestinationType { return DestinationTypeNewRelic }

// Validate validates NewRelicDestination.
func (d NewRelicDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName": validation.Validate(d.DisplayName, validation.Required),
		"AuthToken":   validation.Validate(d.AuthToken, validation.Required),
		"Endpoint":    validation.Validate(d.Endpoint, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeElasticsearch].
func (d ElasticsearchDestination) DestinationType() DestinationType {
	return DestinationTypeElasticsearch
}

// Validate validates ElasticsearchDestination.
func (d ElasticsearchDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName": validation.Validate(d.DisplayName, validation.Required),
		"Endpoint":    validation.Validate(d.Endpoint, validation.Required),
		"IndexName":   validation.Validate(d.IndexName, validation.Required),
		"Password":    validation.Validate(d.Password, validation.Required),
		"UserName":    validation.Validate(d.UserName, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeDynatrace].
func (d DynatraceDestination) DestinationType() DestinationType { return DestinationTypeDynatrace }

// Validate validates DynatraceDestination.
func (d DynatraceDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName": validation.Validate(d.DisplayName, validation.Required),
		"AuthToken":   validation.Validate(d.AuthToken, validation.Required),
		"Endpoint":    validation.Validate(d.Endpoint, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeTrafficPeak].
func (d TrafficPeakDestination) DestinationType() DestinationType { return DestinationTypeTrafficPeak }

// Validate validates TrafficPeakDestination.
func (d TrafficPeakDestination) Validate() error {
	return withCustomHeader(validation.Errors{
		"DisplayName":        validation.Validate(d.DisplayName, validation.Required),
		"AuthenticationType": validation.Validate(d.AuthenticationType),
		"Endpoint":           validation.Validate(d.Endpoint, validation.Required),
		"Password":           validation.Validate(d.Password, validation.Required),
		"UserName":           validation.Validate(d.UserName, validation.Required),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// DestinationType returns [DestinationTypeHTTPS].
func (d HTTPSDestination) DestinationType() DestinationType { return DestinationTypeHTTPS }

// Validate validates HTTPSDestination.
func (d HTTPSDestination) Validate() error {
	basicAuth := d.AuthenticationType == AuthenticationTypeBasic
	return withCustomHeader(validation.Errors{
		"DisplayName":        validation.Validate(d.DisplayName, validation.Required),
		"AuthenticationType": validation.Validate(d.AuthenticationType),
		"Endpoint":           validation.Validate(d.Endpoint, validation.Required),
		"Password":           validation.Validate(d.Password, validation.When(basicAuth, validation.Required)),
		"UserName":           validation.Validate(d.UserName, validation.When(basicAuth, validation.Required)),
	}, d.CustomHeaderName, d.CustomHeaderValue)
}

// Validate validates AuthenticationType.
func (t AuthenticationType) Validate() error {
	return validation.In(AuthenticationTypeNone, AuthenticationTypeBasic).
		Error(fmt.Sprintf("value '%s' is invalid. Must be one of: '%s' or '%s'", t, AuthenticationTypeNone, AuthenticationTypeBasic)).
		Validate(t)
}

// typedDestination is a destination as the API receives it, with its type in the destinationType field. Only the
// request bodies use it, so the exported destination types don't need a MarshalJSON method.
type typedDestination struct {
	Destination
}

// MarshalJSON encodes the destination with its destinationType. A nil destination pointer is encoded as null.
func (d typedDestination) MarshalJSON() ([]byte, error) {
	body, err := json.Marshal(d.Destination)
	if err != nil || string(body) == "null" {
		return body, err
	}
	return withTypeField(body, "destinationType", d.DestinationType())
}

// withType returns the destination as the API receives it. It returns nil for a nil destination, so that an omitted
// destination stays omitted.
func withType(destination Destination) Destination {
	if destination == nil {
		return nil
	}
	if typed, ok := destination.(typedDestination); ok {
		return typed
	}
	return typedDestination{destination}
}

// withTypeField sets the field of the encoded JSON object to the given value. It replaces the field when the object
// already has it, such as a destination with its own MarshalJSON, so that the field is sent once.
func withTypeField(object []byte, field string, value any) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(object, &fields); err != nil {
		return nil, fmt.Errorf("adding %s: %w", field, err)
	}
	if fields == nil {
		return nil, fmt.Errorf("adding %s: expected a JSON object, got %s", field, object)
	}
	typ, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	fields[field] = typ
	return json.Marshal(fields)
}

var customHeaderNameRegexp = regexp.MustCompile("^[A-Za-z0-9_-]+$")

// withCustomHeader adds the validation of the custom header to the errors of a destination. The name and the value
// of the header are set together, and the name has only letters, digits, hyphens, and underscores.
func withCustomHeader(errs validation.Errors, name, value string) error {
	errs["CustomHeaderName"] = validation.Validate(name, validation.Required.When(value != ""), validation.When(name != "", validation.Match(customHeaderNameRegexp)))
	errs["CustomHeaderValue"] = validation.Validate(value, validation.Required.When(name != ""))
	return errs.Filter()
}
