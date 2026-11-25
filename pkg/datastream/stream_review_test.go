package datastream

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCreateAndUpdateStream_TypedNilDestination calls the public methods with a nil and a typed-nil destination for
// every log type. They must return a validation error without panicking and without sending a request.
func TestCreateAndUpdateStream_TypedNilDestination(t *testing.T) {
	t.Parallel()

	createRequests := map[string]CreateStreamRequest{
		"CDN":         validCDNCreateStreamRequest(),
		"APPSEC":      validAppSecCreateStreamRequest(),
		"EDGEWORKERS": validEdgeWorkersCreateStreamRequest(),
	}
	answerX := validCDNCreateStreamRequest()
	answerX.LogType = LogTypeAnswerX
	answerX.StreamConfiguration.CollectMidgress = false
	answerX.StreamConfiguration.Properties = nil
	answerX.StreamConfiguration.AnswerXServiceIDs = []AnswerXServiceID{{SSID: 1}}
	createRequests["ANSWERX"] = answerX
	appSecUpdate := validCDNUpdateStreamRequest()
	appSecUpdate.LogType = LogTypeAppSec
	appSecUpdate.StreamConfiguration = createRequests["APPSEC"].StreamConfiguration
	appSecUpdate.StreamConfiguration.CollectMidgress = false
	appSecUpdate.StreamConfiguration.GroupID = 0
	answerXUpdate := validCDNUpdateStreamRequest()
	answerXUpdate.LogType = LogTypeAnswerX
	answerXUpdate.StreamConfiguration = answerX.StreamConfiguration
	answerXUpdate.StreamConfiguration.GroupID = 0
	updateRequests := map[string]UpdateStreamRequest{
		"CDN":         validCDNUpdateStreamRequest(),
		"APPSEC":      appSecUpdate,
		"ANSWERX":     answerXUpdate,
		"EDGEWORKERS": validEdgeWorkersUpdateStreamRequest(),
	}
	for _, l := range dnsLogTypes() {
		createRequests[string(l.logType)] = l.createRequest()
		updateRequests[string(l.logType)] = l.updateRequest()
	}
	// The fixtures pass the validation of the methods with their destination, so that the destination is the only
	// validation failure below. The checks run before the subtests, because preparing a request sets the type of its
	// destination.
	for logType, req := range createRequests {
		require.NoError(t, prepareCreateStreamRequest(&req), "create %s", logType)
	}
	for logType, req := range updateRequests {
		require.NoError(t, prepareUpdateStreamRequest(&req), "update %s", logType)
	}
	destinations := map[string]AbstractConnector{
		"nil":                nil,
		"typed nil S3":       (*S3Connector)(nil),
		"typed nil Splunk":   (*SplunkConnector)(nil),
		"typed nil custom":   (*CustomHTTPSConnector)(nil),
		"typed nil Datadog":  (*DatadogConnector)(nil),
		"typed nil Azure":    (*AzureConnector)(nil),
		"typed nil GCS":      (*GCSConnector)(nil),
		"typed nil Loggly":   (*LogglyConnector)(nil),
		"typed nil NewRelic": (*NewRelicConnector)(nil),
	}

	for logType, req := range createRequests {
		for name, destination := range destinations {
			t.Run("CreateStream/"+logType+"/"+name, func(t *testing.T) {
				t.Parallel()
				req := req
				req.StreamConfiguration.Destination = destination
				var result *DetailedStreamVersion
				var err error
				require.NotPanics(t, func() { result, err = noRequestClient(t).CreateStream(context.Background(), req) })
				assert.Nil(t, result)
				assert.ErrorIs(t, err, ErrCreateStream)
				assert.ErrorIs(t, err, ErrStructValidation)
				assert.EqualError(t, err, "creating stream: struct validation: StreamConfiguration.Destination: cannot be blank")
			})
		}
	}
	for logType, req := range updateRequests {
		for name, destination := range destinations {
			t.Run("UpdateStream/"+logType+"/"+name, func(t *testing.T) {
				t.Parallel()
				req := req
				req.StreamConfiguration.Destination = destination
				var result *DetailedStreamVersion
				var err error
				require.NotPanics(t, func() { result, err = noRequestClient(t).UpdateStream(context.Background(), req) })
				assert.Nil(t, result)
				assert.ErrorIs(t, err, ErrUpdateStream)
				assert.ErrorIs(t, err, ErrStructValidation)
				assert.EqualError(t, err, "updating stream: struct validation: StreamConfiguration.Destination: cannot be blank")
			})
		}
	}
}

func TestCDNPropertyIDRequired(t *testing.T) {
	t.Parallel()

	t.Run("CreateStream", func(t *testing.T) {
		t.Parallel()
		req := validCDNCreateStreamRequest()
		req.StreamConfiguration.Properties = []PropertyID{{}}
		_, err := noRequestClient(t).CreateStream(context.Background(), req)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrStructValidation)
		assert.ErrorContains(t, err, "PropertyID")
	})

	t.Run("UpdateStream", func(t *testing.T) {
		t.Parallel()
		req := validCDNUpdateStreamRequest()
		req.StreamConfiguration.Properties = []PropertyID{{}}
		_, err := noRequestClient(t).UpdateStream(context.Background(), req)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrStructValidation)
		assert.ErrorContains(t, err, "PropertyID")
	})
}

func TestNonCDNPropertyIDsAreNotValidated(t *testing.T) {
	t.Parallel()

	for _, logType := range []LogType{LogTypeEdgeWorkers, LogTypeAppSec, LogTypeAnswerX} {
		t.Run(string(logType), func(t *testing.T) {
			t.Parallel()
			create := validCDNCreateStreamRequest()
			create.LogType = logType
			create.StreamConfiguration.CollectMidgress = false
			create.StreamConfiguration.DatasetFields = nil
			create.StreamConfiguration.Properties = []PropertyID{{}}
			update := validCDNUpdateStreamRequest()
			update.LogType = logType
			update.StreamConfiguration.DatasetFields = nil
			update.StreamConfiguration.Properties = []PropertyID{{}}
			switch logType {
			case LogTypeAppSec:
				create.StreamConfiguration.AppSecConfigs = []AppSecConfigID{{AppSecID: 1}}
				update.StreamConfiguration.AppSecConfigs = []AppSecConfigID{{AppSecID: 1}}
			case LogTypeAnswerX:
				create.StreamConfiguration.DatasetFields = []DatasetFieldID{{DatasetFieldID: 1}}
				create.StreamConfiguration.AnswerXServiceIDs = []AnswerXServiceID{{SSID: 1}}
				update.StreamConfiguration.DatasetFields = []DatasetFieldID{{DatasetFieldID: 1}}
				update.StreamConfiguration.AnswerXServiceIDs = []AnswerXServiceID{{SSID: 1}}
			}
			assert.NoError(t, prepareAndValidateCreateStreamRequest(create))
			assert.NoError(t, prepareAndValidateUpdateStreamRequest(update))
		})
	}
}

// TestStreamConfiguration_PropertiesJSONRoundTrip checks that CDN property IDs and GTM property names survive a JSON
// round trip of the configuration. It leaves Destination nil, because an interface destination can't be decoded.
func TestStreamConfiguration_PropertiesJSONRoundTrip(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		configuration StreamConfiguration
		expectedJSON  string
	}{
		"CDN property IDs": {
			configuration: StreamConfiguration{StreamName: "cdn", Properties: []PropertyID{{PropertyID: 123}}},
			expectedJSON:  `{"streamName": "cdn", "destination": null, "deliveryConfiguration": {"format": "", "frequency": {"intervalInSeconds": 0}}, "properties": [{"propertyId": 123}]}`,
		},
		"GTM property names": {
			configuration: StreamConfiguration{StreamName: "gtm", GTMProperties: []PropertyName{{PropertyName: "www.example.test"}}},
			expectedJSON:  `{"streamName": "gtm", "destination": null, "deliveryConfiguration": {"format": "", "frequency": {"intervalInSeconds": 0}}, "gtmProperties": [{"propertyName": "www.example.test"}]}`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(test.configuration)
			require.NoError(t, err)
			assert.JSONEq(t, test.expectedJSON, string(data))

			var decoded StreamConfiguration
			require.NoError(t, json.Unmarshal(data, &decoded))
			assert.Equal(t, test.configuration, decoded)
		})
	}
}

func TestStreamConfiguration_RequestBody(t *testing.T) {
	t.Parallel()

	t.Run("CDN configuration is sent unchanged", func(t *testing.T) {
		t.Parallel()
		configuration := StreamConfiguration{StreamName: "cdn", Properties: []PropertyID{{PropertyID: 123}}}
		assert.Equal(t, configuration, configuration.requestBody())
	})

	t.Run("GTM property names are sent in the properties field", func(t *testing.T) {
		t.Parallel()
		configuration := StreamConfiguration{StreamName: "gtm", GTMProperties: []PropertyName{{PropertyName: "www.example.test"}}}
		data, err := json.Marshal(configuration.requestBody())
		require.NoError(t, err)
		assert.JSONEq(t, `{"streamName": "gtm", "destination": null, "deliveryConfiguration": {"format": "", "frequency": {"intervalInSeconds": 0}}, "properties": [{"propertyName": "www.example.test"}]}`, string(data))
	})
}

// TestStreamConfiguration_EmbeddedJSON checks that a struct embedding StreamConfiguration keeps its own fields in JSON.
func TestStreamConfiguration_EmbeddedJSON(t *testing.T) {
	t.Parallel()

	wrapper := struct {
		StreamConfiguration
		Extra string `json:"extra"`
	}{StreamConfiguration: StreamConfiguration{StreamName: "cdn"}, Extra: "kept"}
	data, err := json.Marshal(wrapper)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"extra":"kept"`)
	assert.Contains(t, string(data), `"streamName":"cdn"`)
}
