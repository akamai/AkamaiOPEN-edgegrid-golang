package v4

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamDestinationDetails_Destination(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response  string
		expected  Destination
		withError string
	}{
		"S3 without secrets": {
			response: `{"destinationType": "S3", "displayName": "logs", "bucket": "bucket", "region": "us-east-1", "path": "ds"}`,
			expected: S3Destination{DisplayName: "logs", Bucket: "bucket", Region: "us-east-1", Path: "ds"},
		},
		"HTTPS with compression": {
			response: `{"destinationType": "HTTPS", "displayName": "logs", "endpoint": "https://example.test", "compressLogs": true}`,
			expected: HTTPSDestination{DisplayName: "logs", Endpoint: "https://example.test", CompressLogs: true},
		},
		"lowercase destination type": {
			response: `{"destinationType": "gcs", "displayName": "logs", "bucket": "bucket"}`,
			expected: GCSDestination{DisplayName: "logs", Bucket: "bucket"},
		},
		"saved destination without settings": {
			response: `{"id": "5"}`,
		},
		"missing destination type": {
			response:  `{"displayName": "logs"}`,
			withError: "missing destinationType",
		},
		"destination type isn't a string": {
			response:  `{"destinationType": 1}`,
			withError: "expected a string destinationType",
		},
		"unsupported destination type": {
			response:  `{"destinationType": "FTP"}`,
			withError: `unsupported destination type "FTP"`,
		},
		"setting with the wrong type": {
			response:  `{"destinationType": "S3", "bucket": 1}`,
			withError: "destination S3",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var details StreamDestinationDetails
			require.NoError(t, json.Unmarshal([]byte(test.response), &details))
			destination, err := details.Destination()
			if test.withError != "" {
				assert.ErrorContains(t, err, test.withError)
				assert.Nil(t, destination)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expected, destination)
		})
	}
}

// TestStreamDestinationDetails_DestinationTypes checks that every destination type is decoded into its typed
// destination with the settings that the API returns. Each response sets every non-secret setting to a distinct value,
// so a setting that the decoder drops fails the test. The API doesn't return secrets, so they stay empty.
func TestStreamDestinationDetails_DestinationTypes(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response string
		expected Destination
	}{
		"S3": {
			response: `{"destinationType": "S3", "displayName": "s3", "bucket": "logs", "path": "ds/{%Y}", "region": "us-east-1", "accessKey": "AKIA"}`,
			expected: S3Destination{DisplayName: "s3", Bucket: "logs", Path: "ds/{%Y}", Region: "us-east-1", AccessKey: "AKIA"},
		},
		"AZURE": {
			response: `{"destinationType": "AZURE", "displayName": "azure", "accountName": "account", "containerName": "container", "path": "ds"}`,
			expected: AzureDestination{DisplayName: "azure", AccountName: "account", ContainerName: "container", Path: "ds"},
		},
		"GCS": {
			response: `{"destinationType": "GCS", "displayName": "gcs", "bucket": "logs", "path": "ds", "projectId": "project", "serviceAccountName": "account"}`,
			expected: GCSDestination{DisplayName: "gcs", Bucket: "logs", Path: "ds", ProjectID: "project", ServiceAccountName: "account"},
		},
		"Oracle Cloud Storage": {
			response: `{"destinationType": "Oracle_Cloud_Storage", "displayName": "oracle", "bucket": "logs", "namespace": "ns", "path": "ds", "region": "us-ashburn-1", "accessKey": "access"}`,
			expected: OracleCloudStorageDestination{DisplayName: "oracle", Bucket: "logs", Namespace: "ns", Path: "ds", Region: "us-ashburn-1", AccessKey: "access"},
		},
		"S3 compatible": {
			response: `{"destinationType": "S3_COMPATIBLE", "displayName": "s3c", "bucket": "logs", "endpoint": "https://s3.example.test", "path": "ds", "region": "eu", "accessKey": "access"}`,
			expected: S3CompatibleDestination{DisplayName: "s3c", Bucket: "logs", Endpoint: "https://s3.example.test", Path: "ds", Region: "eu", AccessKey: "access"},
		},
		"DATADOG": {
			response: `{"destinationType": "DATADOG", "displayName": "dd", "compressLogs": true, "endpoint": "https://dd.example.test", "service": "svc", "source": "src", "tags": "a:b"}`,
			expected: DatadogDestination{DisplayName: "dd", CompressLogs: true, Endpoint: "https://dd.example.test", Service: "svc", Source: "src", Tags: "a:b"},
		},
		"SPLUNK": {
			response: `{"destinationType": "SPLUNK", "displayName": "splunk", "compressLogs": true, "endpoint": "https://splunk.example.test", "customHeaderName": "X-H", "customHeaderValue": "v", "tlsHostname": "splunk.example.test", "caCert": "ca", "clientCert": "cert"}`,
			expected: SplunkDestination{DisplayName: "splunk", CompressLogs: true, Endpoint: "https://splunk.example.test", CustomHeaderName: "X-H", CustomHeaderValue: "v", TLSHostname: "splunk.example.test", CACert: "ca", ClientCert: "cert"},
		},
		"SUMO_LOGIC": {
			response: `{"destinationType": "SUMO_LOGIC", "displayName": "sumo", "compressLogs": true, "contentType": "application/json", "endpoint": "https://sumo.example.test", "customHeaderName": "X-H", "customHeaderValue": "v"}`,
			expected: SumoLogicDestination{DisplayName: "sumo", CompressLogs: true, ContentType: "application/json", Endpoint: "https://sumo.example.test", CustomHeaderName: "X-H", CustomHeaderValue: "v"},
		},
		"LOGGLY": {
			response: `{"destinationType": "LOGGLY", "displayName": "loggly", "endpoint": "https://loggly.example.test", "tags": "t", "contentType": "application/json", "customHeaderName": "X-H", "customHeaderValue": "v"}`,
			expected: LogglyDestination{DisplayName: "loggly", Endpoint: "https://loggly.example.test", Tags: "t", ContentType: "application/json", CustomHeaderName: "X-H", CustomHeaderValue: "v"},
		},
		"NEWRELIC": {
			response: `{"destinationType": "NEWRELIC", "displayName": "nr", "endpoint": "https://nr.example.test", "contentType": "application/json", "customHeaderName": "X-H", "customHeaderValue": "v"}`,
			expected: NewRelicDestination{DisplayName: "nr", Endpoint: "https://nr.example.test", ContentType: "application/json", CustomHeaderName: "X-H", CustomHeaderValue: "v"},
		},
		"ELASTICSEARCH": {
			response: `{"destinationType": "ELASTICSEARCH", "displayName": "es", "endpoint": "https://es.example.test", "indexName": "logs", "userName": "user", "contentType": "application/json", "customHeaderName": "X-H", "customHeaderValue": "v", "tlsHostname": "es.example.test", "caCert": "ca", "clientCert": "cert"}`,
			expected: ElasticsearchDestination{DisplayName: "es", Endpoint: "https://es.example.test", IndexName: "logs", UserName: "user", ContentType: "application/json", CustomHeaderName: "X-H", CustomHeaderValue: "v", TLSHostname: "es.example.test", CACert: "ca", ClientCert: "cert"},
		},
		"DYNATRACE": {
			response: `{"destinationType": "DYNATRACE", "displayName": "dt", "endpoint": "https://dt.example.test", "customHeaderName": "X-H", "customHeaderValue": "v"}`,
			expected: DynatraceDestination{DisplayName: "dt", Endpoint: "https://dt.example.test", CustomHeaderName: "X-H", CustomHeaderValue: "v"},
		},
		"TRAFFICPEAK": {
			response: `{"destinationType": "TRAFFICPEAK", "displayName": "tp", "authenticationType": "BASIC", "compressLogs": true, "contentType": "application/json", "endpoint": "https://tp.example.test", "userName": "user", "customHeaderName": "X-H", "customHeaderValue": "v"}`,
			expected: TrafficPeakDestination{DisplayName: "tp", AuthenticationType: AuthenticationTypeBasic, CompressLogs: true, ContentType: "application/json", Endpoint: "https://tp.example.test", UserName: "user", CustomHeaderName: "X-H", CustomHeaderValue: "v"},
		},
		"HTTPS": {
			response: `{"destinationType": "HTTPS", "displayName": "https", "authenticationType": "BASIC", "compressLogs": true, "contentType": "application/json", "endpoint": "https://logs.example.test", "userName": "user", "customHeaderName": "X-H", "customHeaderValue": "v", "tlsHostname": "logs.example.test", "caCert": "ca", "clientCert": "cert"}`,
			expected: HTTPSDestination{DisplayName: "https", AuthenticationType: AuthenticationTypeBasic, CompressLogs: true, ContentType: "application/json", Endpoint: "https://logs.example.test", UserName: "user", CustomHeaderName: "X-H", CustomHeaderValue: "v", TLSHostname: "logs.example.test", CACert: "ca", ClientCert: "cert"},
		},
	}
	assert.Len(t, responseDestinations, len(tests), "every supported destination type has a case")
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var details StreamDestinationDetails
			require.NoError(t, json.Unmarshal([]byte(test.response), &details))
			destination, err := details.Destination()
			require.NoError(t, err)
			assert.Equal(t, test.expected, destination)
			assert.Equal(t, test.expected.DestinationType(), destination.DestinationType())
		})
	}
}

// TestStreamDestinationDetails_FieldPresence checks that Details keeps which settings the API returned, while the
// typed destination has the zero value of an absent setting.
func TestStreamDestinationDetails_FieldPresence(t *testing.T) {
	t.Parallel()

	var details StreamDestinationDetails
	require.NoError(t, json.Unmarshal([]byte(`{"destinationType": "S3", "bucket": "logs", "region": "us-east-1"}`), &details))
	assert.NotContains(t, details.Details, "displayName", "the API didn't return displayName")

	destination, err := details.Destination()
	require.NoError(t, err)
	assert.Equal(t, S3Destination{Bucket: "logs", Region: "us-east-1"}, destination)

	data, err := json.Marshal(details)
	require.NoError(t, err)
	assert.JSONEq(t, `{"destinationType": "S3", "bucket": "logs", "region": "us-east-1"}`, string(data),
		"encoding the details keeps the settings as the API returned them")
}

// TestStreamDestinationDetails_UnmarshalJSONReuse checks that decoding into a reused destination replaces its ID and
// details, so an inline destination doesn't look like the saved one decoded before it.
func TestStreamDestinationDetails_UnmarshalJSONReuse(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		second          string
		expectedID      *string
		expectedDetails map[string]any
	}{
		"null ID clears the ID": {
			second:          `{"id": null}`,
			expectedDetails: map[string]any{},
		},
		"missing ID clears the ID and the old details": {
			second:          `{"destinationType": "HTTPS", "endpoint": "https://e"}`,
			expectedDetails: map[string]any{"destinationType": "HTTPS", "endpoint": "https://e"},
		},
		"another ID replaces the ID": {
			second:          `{"id": "dst-2"}`,
			expectedID:      new("dst-2"),
			expectedDetails: map[string]any{},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var destination StreamDestinationDetails
			require.NoError(t, json.Unmarshal([]byte(`{"id": "dst-1", "destinationType": "S3", "bucket": "logs"}`), &destination))
			require.NotNil(t, destination.ID)

			require.NoError(t, json.Unmarshal([]byte(test.second), &destination))
			assert.Equal(t, test.expectedID, destination.ID)
			assert.Equal(t, test.expectedDetails, destination.Details)
		})
	}

	t.Run("JSON null leaves the destination unchanged", func(t *testing.T) {
		t.Parallel()
		destination := StreamDestinationDetails{ID: new("dst-1"), Details: map[string]any{"destinationType": "S3"}}
		require.NoError(t, destination.UnmarshalJSON([]byte(`null`)))
		assert.Equal(t, StreamDestinationDetails{ID: new("dst-1"), Details: map[string]any{"destinationType": "S3"}}, destination)
	})

	t.Run("a reused stream response drops the old destination ID", func(t *testing.T) {
		t.Parallel()
		var stream Stream
		require.NoError(t, json.Unmarshal([]byte(`{"id": 1, "destination": {"id": "dst-1"}}`), &stream))
		require.NoError(t, json.Unmarshal([]byte(`{"id": 1, "destination": {"id": null, "destinationType": "HTTPS"}}`), &stream))
		require.NotNil(t, stream.Destination)
		assert.Nil(t, stream.Destination.ID)
	})
}
