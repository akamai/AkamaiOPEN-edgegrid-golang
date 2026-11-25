package v4

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDestination_RequestJSON checks the JSON of every destination type as the request bodies send it.
func TestDestination_RequestJSON(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		destination Destination
		expected    string
	}{
		"s3 - all fields": {
			destination: S3Destination{DisplayName: "displayName-value", AccessKey: "accessKey-value", Bucket: "bucket-value", Path: "path-value", Region: "region-value", SecretAccessKey: "secretAccessKey-value"},
			expected:    `{"destinationType": "S3", "displayName": "displayName-value", "accessKey": "accessKey-value", "bucket": "bucket-value", "path": "path-value", "region": "region-value", "secretAccessKey": "secretAccessKey-value"}`,
		},
		"azure - all fields": {
			destination: AzureDestination{DisplayName: "displayName-value", AccessKey: "accessKey-value", AccountName: "accountName-value", ContainerName: "containerName-value", Path: "path-value"},
			expected:    `{"destinationType": "AZURE", "displayName": "displayName-value", "accessKey": "accessKey-value", "accountName": "accountName-value", "containerName": "containerName-value", "path": "path-value"}`,
		},
		"gcs - all fields": {
			destination: GCSDestination{DisplayName: "displayName-value", Bucket: "bucket-value", Path: "path-value", PrivateKey: "privateKey-value", ProjectID: "projectId-value", ServiceAccountName: "serviceAccountName-value"},
			expected:    `{"destinationType": "GCS", "displayName": "displayName-value", "bucket": "bucket-value", "path": "path-value", "privateKey": "privateKey-value", "projectId": "projectId-value", "serviceAccountName": "serviceAccountName-value"}`,
		},
		"oracle_cloud_storage - all fields": {
			destination: OracleCloudStorageDestination{DisplayName: "displayName-value", AccessKey: "accessKey-value", Bucket: "bucket-value", Namespace: "namespace-value", Path: "path-value", Region: "region-value", SecretAccessKey: "secretAccessKey-value"},
			expected:    `{"destinationType": "ORACLE_CLOUD_STORAGE", "displayName": "displayName-value", "accessKey": "accessKey-value", "bucket": "bucket-value", "namespace": "namespace-value", "path": "path-value", "region": "region-value", "secretAccessKey": "secretAccessKey-value"}`,
		},
		"s3_compatible - all fields": {
			destination: S3CompatibleDestination{DisplayName: "displayName-value", AccessKey: "accessKey-value", Bucket: "bucket-value", Endpoint: "endpoint-value", Path: "path-value", Region: "region-value", SecretAccessKey: "secretAccessKey-value"},
			expected:    `{"destinationType": "S3_COMPATIBLE", "displayName": "displayName-value", "accessKey": "accessKey-value", "bucket": "bucket-value", "endpoint": "endpoint-value", "path": "path-value", "region": "region-value", "secretAccessKey": "secretAccessKey-value"}`,
		},
		"datadog - all fields": {
			destination: DatadogDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", CompressLogs: true, Endpoint: "endpoint-value", Service: "service-value", Source: "source-value", Tags: "tags-value"},
			expected:    `{"destinationType": "DATADOG", "displayName": "displayName-value", "authToken": "authToken-value", "compressLogs": true, "endpoint": "endpoint-value", "service": "service-value", "source": "source-value", "tags": "tags-value"}`,
		},
		"splunk - all fields": {
			destination: SplunkDestination{DisplayName: "displayName-value", CompressLogs: true, Endpoint: "endpoint-value", EventCollectorToken: "eventCollectorToken-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value", TLSHostname: "tlsHostname-value", CACert: "caCert-value", ClientCert: "clientCert-value", ClientKey: "clientKey-value"},
			expected:    `{"destinationType": "SPLUNK", "displayName": "displayName-value", "compressLogs": true, "endpoint": "endpoint-value", "eventCollectorToken": "eventCollectorToken-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value", "tlsHostname": "tlsHostname-value", "caCert": "caCert-value", "clientCert": "clientCert-value", "clientKey": "clientKey-value"}`,
		},
		"sumo_logic - all fields": {
			destination: SumoLogicDestination{DisplayName: "displayName-value", CollectorCode: "collectorCode-value", CompressLogs: true, ContentType: "contentType-value", Endpoint: "endpoint-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value"},
			expected:    `{"destinationType": "SUMO_LOGIC", "displayName": "displayName-value", "collectorCode": "collectorCode-value", "compressLogs": true, "contentType": "contentType-value", "endpoint": "endpoint-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value"}`,
		},
		"loggly - all fields": {
			destination: LogglyDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value", Tags: "tags-value", ContentType: "contentType-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value"},
			expected:    `{"destinationType": "LOGGLY", "displayName": "displayName-value", "authToken": "authToken-value", "endpoint": "endpoint-value", "tags": "tags-value", "contentType": "contentType-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value"}`,
		},
		"newrelic - all fields": {
			destination: NewRelicDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value", ContentType: "contentType-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value"},
			expected:    `{"destinationType": "NEWRELIC", "displayName": "displayName-value", "authToken": "authToken-value", "endpoint": "endpoint-value", "contentType": "contentType-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value"}`,
		},
		"elasticsearch - all fields": {
			destination: ElasticsearchDestination{DisplayName: "displayName-value", Endpoint: "endpoint-value", IndexName: "indexName-value", Password: "password-value", UserName: "userName-value", ContentType: "contentType-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value", TLSHostname: "tlsHostname-value", CACert: "caCert-value", ClientCert: "clientCert-value", ClientKey: "clientKey-value"},
			expected:    `{"destinationType": "ELASTICSEARCH", "displayName": "displayName-value", "endpoint": "endpoint-value", "indexName": "indexName-value", "password": "password-value", "userName": "userName-value", "contentType": "contentType-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value", "tlsHostname": "tlsHostname-value", "caCert": "caCert-value", "clientCert": "clientCert-value", "clientKey": "clientKey-value"}`,
		},
		"dynatrace - all fields": {
			destination: DynatraceDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value"},
			expected:    `{"destinationType": "DYNATRACE", "displayName": "displayName-value", "authToken": "authToken-value", "endpoint": "endpoint-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value"}`,
		},
		"trafficpeak - all fields": {
			destination: TrafficPeakDestination{DisplayName: "displayName-value", AuthenticationType: AuthenticationTypeBasic, CompressLogs: true, ContentType: "contentType-value", Endpoint: "endpoint-value", Password: "password-value", UserName: "userName-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value"},
			expected:    `{"destinationType": "TRAFFICPEAK", "displayName": "displayName-value", "authenticationType": "BASIC", "compressLogs": true, "contentType": "contentType-value", "endpoint": "endpoint-value", "password": "password-value", "userName": "userName-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value"}`,
		},
		"https - all fields": {
			destination: HTTPSDestination{DisplayName: "displayName-value", AuthenticationType: AuthenticationTypeBasic, CompressLogs: true, ContentType: "contentType-value", Endpoint: "endpoint-value", Password: "password-value", UserName: "userName-value", CustomHeaderName: "customHeaderName-value", CustomHeaderValue: "customHeaderValue-value", TLSHostname: "tlsHostname-value", CACert: "caCert-value", ClientCert: "clientCert-value", ClientKey: "clientKey-value"},
			expected:    `{"destinationType": "HTTPS", "displayName": "displayName-value", "authenticationType": "BASIC", "compressLogs": true, "contentType": "contentType-value", "endpoint": "endpoint-value", "password": "password-value", "userName": "userName-value", "customHeaderName": "customHeaderName-value", "customHeaderValue": "customHeaderValue-value", "tlsHostname": "tlsHostname-value", "caCert": "caCert-value", "clientCert": "clientCert-value", "clientKey": "clientKey-value"}`,
		},
		"https - required fields only": {
			destination: HTTPSDestination{DisplayName: "d", Endpoint: "https://e"},
			expected:    `{"destinationType": "HTTPS", "displayName": "d", "endpoint": "https://e", "compressLogs": false}`,
		},
		"s3 - optional path is omitted": {
			destination: S3Destination{DisplayName: "d", AccessKey: "a", Bucket: "b", Region: "r", SecretAccessKey: "s"},
			expected:    `{"destinationType": "S3", "displayName": "d", "accessKey": "a", "bucket": "b", "region": "r", "secretAccessKey": "s"}`,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(withType(tc.destination))
			require.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(data))
		})
	}
}

func TestDestination_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		destination Destination
		expected    string
	}{
		"s3 - nothing set":                        {S3Destination{}, "AccessKey: cannot be blank; Bucket: cannot be blank; DisplayName: cannot be blank; Region: cannot be blank; SecretAccessKey: cannot be blank."},
		"s3 - required fields":                    {S3Destination{DisplayName: "displayName-value", AccessKey: "accessKey-value", Bucket: "bucket-value", Region: "region-value", SecretAccessKey: "secretAccessKey-value"}, ""},
		"azure - nothing set":                     {AzureDestination{}, "AccessKey: cannot be blank; AccountName: cannot be blank; ContainerName: cannot be blank; DisplayName: cannot be blank; Path: cannot be blank."},
		"azure - required fields":                 {AzureDestination{DisplayName: "displayName-value", AccessKey: "accessKey-value", AccountName: "accountName-value", ContainerName: "containerName-value", Path: "path-value"}, ""},
		"gcs - nothing set":                       {GCSDestination{}, "Bucket: cannot be blank; DisplayName: cannot be blank; PrivateKey: cannot be blank; ProjectID: cannot be blank; ServiceAccountName: cannot be blank."},
		"gcs - required fields":                   {GCSDestination{DisplayName: "displayName-value", Bucket: "bucket-value", PrivateKey: "privateKey-value", ProjectID: "projectId-value", ServiceAccountName: "serviceAccountName-value"}, ""},
		"oracle_cloud_storage - nothing set":      {OracleCloudStorageDestination{}, "AccessKey: cannot be blank; Bucket: cannot be blank; DisplayName: cannot be blank; Namespace: cannot be blank; Path: cannot be blank; Region: cannot be blank; SecretAccessKey: cannot be blank."},
		"oracle_cloud_storage - required fields":  {OracleCloudStorageDestination{DisplayName: "displayName-value", AccessKey: "accessKey-value", Bucket: "bucket-value", Namespace: "namespace-value", Path: "path-value", Region: "region-value", SecretAccessKey: "secretAccessKey-value"}, ""},
		"s3_compatible - nothing set":             {S3CompatibleDestination{}, "AccessKey: cannot be blank; Bucket: cannot be blank; DisplayName: cannot be blank; Endpoint: cannot be blank; Region: cannot be blank; SecretAccessKey: cannot be blank."},
		"s3_compatible - required fields":         {S3CompatibleDestination{DisplayName: "displayName-value", AccessKey: "accessKey-value", Bucket: "bucket-value", Endpoint: "endpoint-value", Region: "region-value", SecretAccessKey: "secretAccessKey-value"}, ""},
		"datadog - nothing set":                   {DatadogDestination{}, "AuthToken: cannot be blank; DisplayName: cannot be blank; Endpoint: cannot be blank."},
		"datadog - required fields":               {DatadogDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value"}, ""},
		"splunk - nothing set":                    {SplunkDestination{}, "DisplayName: cannot be blank; Endpoint: cannot be blank; EventCollectorToken: cannot be blank."},
		"splunk - required fields":                {SplunkDestination{DisplayName: "displayName-value", Endpoint: "endpoint-value", EventCollectorToken: "eventCollectorToken-value"}, ""},
		"sumo_logic - nothing set":                {SumoLogicDestination{}, "CollectorCode: cannot be blank; DisplayName: cannot be blank; Endpoint: cannot be blank."},
		"sumo_logic - required fields":            {SumoLogicDestination{DisplayName: "displayName-value", CollectorCode: "collectorCode-value", Endpoint: "endpoint-value"}, ""},
		"loggly - nothing set":                    {LogglyDestination{}, "AuthToken: cannot be blank; DisplayName: cannot be blank; Endpoint: cannot be blank."},
		"loggly - required fields":                {LogglyDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value"}, ""},
		"newrelic - nothing set":                  {NewRelicDestination{}, "AuthToken: cannot be blank; DisplayName: cannot be blank; Endpoint: cannot be blank."},
		"newrelic - required fields":              {NewRelicDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value"}, ""},
		"elasticsearch - nothing set":             {ElasticsearchDestination{}, "DisplayName: cannot be blank; Endpoint: cannot be blank; IndexName: cannot be blank; Password: cannot be blank; UserName: cannot be blank."},
		"elasticsearch - required fields":         {ElasticsearchDestination{DisplayName: "displayName-value", Endpoint: "endpoint-value", IndexName: "indexName-value", Password: "password-value", UserName: "userName-value"}, ""},
		"dynatrace - nothing set":                 {DynatraceDestination{}, "AuthToken: cannot be blank; DisplayName: cannot be blank; Endpoint: cannot be blank."},
		"dynatrace - required fields":             {DynatraceDestination{DisplayName: "displayName-value", AuthToken: "authToken-value", Endpoint: "endpoint-value"}, ""},
		"trafficpeak - nothing set":               {TrafficPeakDestination{}, "DisplayName: cannot be blank; Endpoint: cannot be blank; Password: cannot be blank; UserName: cannot be blank."},
		"trafficpeak - required fields":           {TrafficPeakDestination{DisplayName: "displayName-value", Endpoint: "endpoint-value", Password: "password-value", UserName: "userName-value"}, ""},
		"https - nothing set":                     {HTTPSDestination{}, "DisplayName: cannot be blank; Endpoint: cannot be blank."},
		"https - required fields":                 {HTTPSDestination{DisplayName: "displayName-value", Endpoint: "endpoint-value"}, ""},
		"https basic without credentials":         {HTTPSDestination{DisplayName: "d", Endpoint: "https://e", AuthenticationType: AuthenticationTypeBasic}, "Password: cannot be blank; UserName: cannot be blank."},
		"https basic with credentials":            {HTTPSDestination{DisplayName: "d", Endpoint: "https://e", AuthenticationType: AuthenticationTypeBasic, UserName: "user", Password: "password"}, ""},
		"https none without credentials":          {HTTPSDestination{DisplayName: "d", Endpoint: "https://e", AuthenticationType: AuthenticationTypeNone}, ""},
		"https unknown authentication type":       {HTTPSDestination{DisplayName: "d", Endpoint: "https://e", AuthenticationType: "DIGEST"}, "AuthenticationType: value 'DIGEST' is invalid. Must be one of: 'NONE' or 'BASIC'."},
		"trafficpeak unknown authentication type": {TrafficPeakDestination{DisplayName: "d", Endpoint: "https://e", UserName: "u", Password: "p", AuthenticationType: "DIGEST"}, "AuthenticationType: value 'DIGEST' is invalid. Must be one of: 'NONE' or 'BASIC'."},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := tc.destination.Validate()
			if tc.expected == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tc.expected)
		})
	}
}

func TestAuthenticationType_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		authenticationType AuthenticationType
		expected           string
	}{
		"none":    {AuthenticationTypeNone, ""},
		"basic":   {AuthenticationTypeBasic, ""},
		"omitted": {"", ""},
		"invalid": {"DIGEST", "value 'DIGEST' is invalid. Must be one of: 'NONE' or 'BASIC'"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := tc.authenticationType.Validate()
			if tc.expected == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tc.expected)
		})
	}
}

const s3DestinationRequest = `{"destinationType": "S3", "displayName": "logs", "bucket": "logs", "region": "us-east-1", "path": "ds", "accessKey": "access", "secretAccessKey": "secret"}`

func s3Destination() S3Destination {
	return S3Destination{DisplayName: "logs", Bucket: "logs", Region: "us-east-1", Path: "ds", AccessKey: "access", SecretAccessKey: "secret"}
}

// TestDestinations_DestinationType checks that every destination is sent with the destination type of the API.
func TestDestinations_DestinationType(t *testing.T) {
	t.Parallel()

	tests := map[DestinationType]Destination{
		"S3":                   S3Destination{},
		"AZURE":                AzureDestination{},
		"GCS":                  GCSDestination{},
		"ORACLE_CLOUD_STORAGE": OracleCloudStorageDestination{},
		"S3_COMPATIBLE":        S3CompatibleDestination{},
		"DATADOG":              DatadogDestination{},
		"SPLUNK":               SplunkDestination{},
		"SUMO_LOGIC":           SumoLogicDestination{},
		"LOGGLY":               LogglyDestination{},
		"NEWRELIC":             NewRelicDestination{},
		"ELASTICSEARCH":        ElasticsearchDestination{},
		"DYNATRACE":            DynatraceDestination{},
		"TRAFFICPEAK":          TrafficPeakDestination{},
		"HTTPS":                HTTPSDestination{},
	}

	for expected, destination := range tests {
		t.Run(string(expected), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, expected, destination.DestinationType())
		})
	}
}
