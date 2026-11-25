package datastream

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const edgeWorkersStreamJSON = `{
    "contractId": "2-AB1234",
    "createdBy": "ew_user",
    "createdDate": "2026-01-01T08:00:00Z",
    "datasetFields": [
        {"datasetFieldId": 3000, "datasetFieldName": "ew_field_1", "datasetFieldJsonKey": "ew_key_1"},
        {"datasetFieldId": 3001, "datasetFieldName": "ew_field_2", "datasetFieldJsonKey": "ew_key_2"}
    ],
    "deliveryConfiguration": {
        "fieldDelimiter": "SPACE",
        "format": "STRUCTURED",
        "frequency": {"intervalInSeconds": 30},
        "uploadFilePrefix": "ew",
        "uploadFileSuffix": "ds"
    },
    "destination": {
        "bucket": "ew-bucket",
        "compressLogs": true,
        "destinationType": "S3",
        "displayName": "ew-display-name",
        "path": "/ew-path",
        "region": "us-east-1"
    },
    "groupId": 5678,
    "latestVersion": 2,
    "modifiedBy": "ew_user2",
    "modifiedDate": "2026-01-01T09:00:00Z",
    "notificationEmails": ["ew@akamai.com"],
    "productId": "EdgeWorkers",
    "streamId": 9001,
    "streamName": "ew-stream",
    "streamStatus": "ACTIVATED",
    "streamVersion": 2
}`

func validEdgeWorkersCreateStreamRequest() CreateStreamRequest {
	req := validCDNCreateStreamRequest()
	req.LogType = LogTypeEdgeWorkers
	req.StreamConfiguration.Properties = nil
	req.StreamConfiguration.DatasetFields = nil
	req.StreamConfiguration.CollectMidgress = false
	return req
}

func validEdgeWorkersUpdateStreamRequest() UpdateStreamRequest {
	req := validCDNUpdateStreamRequest()
	req.LogType = LogTypeEdgeWorkers
	req.StreamConfiguration.Properties = nil
	req.StreamConfiguration.DatasetFields = nil
	return req
}

// bodyCapture keeps the last JSON request body that the test server received. The server handler and the test run in
// different goroutines, so the access is synchronized.
type bodyCapture struct {
	mu   sync.Mutex
	body map[string]any
}

// record decodes the request body. It is the onBody callback of [edgeWorkersServer].
func (c *bodyCapture) record(t *testing.T, data []byte) {
	var body map[string]any
	// the callback runs in the server goroutine, where require would stop the wrong goroutine.
	if !assert.NoError(t, json.Unmarshal(data, &body)) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.body = body
}

// get returns the last recorded request body.
func (c *bodyCapture) get() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.body
}

// expectedCreateDestinationJSON is the destination that validCDNCreateStreamRequest sends.
const expectedCreateDestinationJSON = `{"destinationType": "S3", "displayName": "sample-display-name", "path": "sample-path/{%Y/%m/%d}", "bucket": "datastream.com", "region": "ap-south-1", "accessKey": "1234ABCD", "secretAccessKey": "1234ABCD"}`

// expectedUpdateDestinationJSON is the destination that validCDNUpdateStreamRequest sends.
const expectedUpdateDestinationJSON = `{"destinationType": "S3", "displayName": "sample-display-name", "path": "sample-path/{%Y/%m/%d}", "bucket": "datastream.com", "region": "ap-south-1", "accessKey": "ABC", "secretAccessKey": "XYZ"}`

// expectedDeliveryConfigurationJSON is the delivery configuration that validCDNCreateStreamRequest and
// validCDNUpdateStreamRequest send.
const expectedDeliveryConfigurationJSON = `{"fieldDelimiter": "SPACE", "format": "STRUCTURED", "frequency": {"intervalInSeconds": 30}, "uploadFilePrefix": "logs", "uploadFileSuffix": "ak"}`

// assertRequestField checks that the recorded request body has the field with the given JSON value.
func assertRequestField(t *testing.T, body map[string]any, field, expectedJSON string) {
	t.Helper()
	require.Contains(t, body, field)
	actual, err := json.Marshal(body[field])
	require.NoError(t, err)
	assert.JSONEq(t, expectedJSON, string(actual), field)
}

// edgeWorkersServer starts a TLS server that checks the HTTP method and request URI and replies with the given response.
func edgeWorkersServer(t *testing.T, method, uri string, status int, body string, onBody func(*testing.T, []byte)) DS {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, method, r.Method)
		assert.Equal(t, uri, r.URL.String())
		if onBody != nil {
			data, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			onBody(t, data)
		}
		w.WriteHeader(status)
		_, err := w.Write([]byte(body))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	return mockAPIClient(t, server)
}

// noRequestClient returns a client whose server fails the test on any request.
func noRequestClient(t *testing.T) DS {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("unexpected HTTP request")
	}))
	t.Cleanup(server.Close)
	return mockAPIClient(t, server)
}

func TestLogType_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		logType  LogType
		expected string
	}{
		"CDN":         {LogTypeCDN, ""},
		"APPSEC":      {LogTypeAppSec, ""},
		"ANSWERX":     {LogTypeAnswerX, ""},
		"EDGEWORKERS": {LogTypeEdgeWorkers, ""},
		"empty":       {"", ""},
		"unknown":     {"INVALID", "value 'INVALID' is invalid. Must be one of: 'CDN', 'APPSEC', 'ANSWERX', 'EDGEWORKERS', 'EDNS' or 'GTM'"},
		"lower case":  {"cdn", "value 'cdn' is invalid. Must be one of: 'CDN', 'APPSEC', 'ANSWERX', 'EDGEWORKERS', 'EDNS' or 'GTM'"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := tc.logType.Validate()
			if tc.expected == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tc.expected)
		})
	}
}

func TestEdgeWorkers_LogType(t *testing.T) {
	t.Parallel()

	assert.Equal(t, LogType("EDGEWORKERS"), LogTypeEdgeWorkers)
	assert.Equal(t, "edgeworkers", LogTypeEdgeWorkers.ToPathValue())
	assert.NotEqual(t, LogTypeCDN, LogTypeEdgeWorkers)
	assert.NotEqual(t, LogTypeAppSec, LogTypeEdgeWorkers)
	assert.NotEqual(t, LogTypeAnswerX, LogTypeEdgeWorkers)
}

func TestEdgeWorkers_CreateStreamRequest_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		modify    func(*CreateStreamRequest)
		wantError string
	}{
		"valid - no properties and no dataset fields": {},
		"valid - dataset fields are accepted and ignored by the API": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DatasetFields = []DatasetFieldID{{DatasetFieldID: 1}, {DatasetFieldID: 2}}
			},
		},
		"valid - properties are not validated": {
			modify: func(r *CreateStreamRequest) { r.StreamConfiguration.Properties = []PropertyID{{PropertyID: 1}} },
		},
		"valid - activate false": {
			modify: func(r *CreateStreamRequest) { r.Activate = false },
		},
		"valid - 60 second frequency": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds = IntervalInSeconds60
			},
		},
		"valid - JSON format without delimiter": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = FormatTypeJson
				r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			},
		},
		"valid - sampling percentage within range": {
			modify: func(r *CreateStreamRequest) { r.StreamConfiguration.SamplingPercentage = 50 },
		},
		"valid - contract ID with surrounding spaces is trimmed": {
			modify: func(r *CreateStreamRequest) { r.StreamConfiguration.ContractID = "  2-AB1234  " },
		},
		"valid - no notification emails": {
			modify: func(r *CreateStreamRequest) { r.StreamConfiguration.NotificationEmails = nil },
		},
		"invalid - contract ID is required": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.ContractID = "" },
			wantError: "ContractId",
		},
		"invalid - blank contract ID": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.ContractID = "   " },
			wantError: "ContractId",
		},
		"invalid - group ID is required": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.GroupID = 0 },
			wantError: "GroupID",
		},
		"invalid - negative group ID": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.GroupID = -1 },
			wantError: "GroupID",
		},
		"invalid - missing stream name": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.StreamName = "" },
			wantError: "StreamName",
		},
		"invalid - missing destination": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.Destination = nil },
			wantError: "Destination",
		},
		"invalid - missing frequency": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.DeliveryConfiguration.Frequency = Frequency{} },
			wantError: "Frequency",
		},
		"invalid - unsupported frequency": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds = 45
			},
			wantError: "IntervalInSeconds",
		},
		"invalid - structured format without delimiter": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil },
			wantError: "Delimiter",
		},
		"invalid - JSON format with delimiter": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = FormatTypeJson
			},
			wantError: "Delimiter",
		},
		"invalid - OTEL format is not supported": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = FormatType("OTEL")
				r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			},
			wantError: "Format",
		},
		"invalid - missing format": {
			modify: func(r *CreateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = ""
				r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			},
			wantError: "Format",
		},
		"invalid - sampling percentage above 100": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.SamplingPercentage = 101 },
			wantError: "SamplingPercentage",
		},
		"invalid - negative sampling percentage": {
			modify:    func(r *CreateStreamRequest) { r.StreamConfiguration.SamplingPercentage = -1 },
			wantError: "SamplingPercentage",
		},
		"invalid - lower case log type": {
			modify:    func(r *CreateStreamRequest) { r.LogType = LogType("edgeworkers") },
			wantError: "LogType",
		},
		"invalid - misspelled log type": {
			modify:    func(r *CreateStreamRequest) { r.LogType = LogType("EDGE_WORKERS") },
			wantError: "LogType",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validEdgeWorkersCreateStreamRequest()
			if test.modify != nil {
				test.modify(&req)
			}
			err := prepareAndValidateCreateStreamRequest(req)
			if test.wantError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, test.wantError)
		})
	}
}

func TestEdgeWorkers_UpdateStreamRequest_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		modify    func(*UpdateStreamRequest)
		wantError string
	}{
		"valid - no properties and no dataset fields": {},
		"valid - dataset fields are accepted and ignored by the API": {
			modify: func(r *UpdateStreamRequest) {
				r.StreamConfiguration.DatasetFields = []DatasetFieldID{{DatasetFieldID: 1}}
			},
		},
		"valid - activate false": {
			modify: func(r *UpdateStreamRequest) { r.Activate = false },
		},
		"valid - JSON format without delimiter": {
			modify: func(r *UpdateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = FormatTypeJson
				r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			},
		},
		"valid - format is optional on update": {
			modify: func(r *UpdateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = ""
				r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			},
		},
		"invalid - contract ID is required": {
			modify:    func(r *UpdateStreamRequest) { r.StreamConfiguration.ContractID = "" },
			wantError: "ContractId",
		},
		"invalid - group ID is not allowed on update": {
			modify:    func(r *UpdateStreamRequest) { r.StreamConfiguration.GroupID = 1234 },
			wantError: "GroupID",
		},
		"invalid - missing stream name": {
			modify:    func(r *UpdateStreamRequest) { r.StreamConfiguration.StreamName = "" },
			wantError: "StreamName",
		},
		"invalid - missing destination": {
			modify:    func(r *UpdateStreamRequest) { r.StreamConfiguration.Destination = nil },
			wantError: "Destination",
		},
		"invalid - unsupported frequency": {
			modify: func(r *UpdateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds = 10
			},
			wantError: "IntervalInSeconds",
		},
		"invalid - OTEL format is not supported": {
			modify: func(r *UpdateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = FormatType("OTEL")
				r.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			},
			wantError: "Format",
		},
		"invalid - JSON format with delimiter": {
			modify: func(r *UpdateStreamRequest) {
				r.StreamConfiguration.DeliveryConfiguration.Format = FormatTypeJson
			},
			wantError: "Delimiter",
		},
		"invalid - sampling percentage above 100": {
			modify:    func(r *UpdateStreamRequest) { r.StreamConfiguration.SamplingPercentage = 150 },
			wantError: "SamplingPercentage",
		},
		"invalid - lower case log type": {
			modify:    func(r *UpdateStreamRequest) { r.LogType = LogType("edgeworkers") },
			wantError: "LogType",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validEdgeWorkersUpdateStreamRequest()
			if test.modify != nil {
				test.modify(&req)
			}
			err := prepareAndValidateUpdateStreamRequest(req)
			if test.wantError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, test.wantError)
		})
	}
}

func TestEdgeWorkers_OtherRequests_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		validate  func() error
		wantError string
	}{
		"get - valid":                    {validate: GetStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 1}.Validate},
		"get - missing stream ID":        {validate: GetStreamRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "streamId"},
		"get - lower case log type":      {validate: GetStreamRequest{LogType: "edgeworkers", StreamID: 1}.Validate, wantError: "LogType"},
		"delete - valid":                 {validate: DeleteStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 1}.Validate},
		"delete - missing stream ID":     {validate: DeleteStreamRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "streamId"},
		"list - valid":                   {validate: ListStreamsRequest{LogType: LogTypeEdgeWorkers, GroupID: ptr.To(5678)}.Validate},
		"list - missing group":           {validate: ListStreamsRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "GroupID"},
		"list - invalid group":           {validate: ListStreamsRequest{LogType: LogTypeEdgeWorkers, GroupID: ptr.To(0)}.Validate, wantError: "GroupID"},
		"list - valid with group":        {validate: ListStreamsRequest{LogType: LogTypeEdgeWorkers, GroupID: ptr.To(5)}.Validate},
		"list - lower case":              {validate: ListStreamsRequest{LogType: "edgeworkers"}.Validate, wantError: "LogType"},
		"activate - valid":               {validate: ActivateStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 1}.Validate},
		"activate - missing stream":      {validate: ActivateStreamRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "streamId"},
		"deactivate - valid":             {validate: DeactivateStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 1}.Validate},
		"deactivate - missing":           {validate: DeactivateStreamRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "streamId"},
		"history - valid":                {validate: GetActivationHistoryRequest{LogType: LogTypeEdgeWorkers, StreamID: 1}.Validate},
		"history - missing stream":       {validate: GetActivationHistoryRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "streamId"},
		"dataset fields - not supported": {validate: GetDatasetFieldsRequest{LogType: LogTypeEdgeWorkers}.Validate, wantError: "LogType"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := test.validate()
			if test.wantError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, test.wantError)
		})
	}
}

func TestEdgeWorkers_CreateStream(t *testing.T) {
	t.Parallel()

	t.Run("201 Created - request URI, body and response", func(t *testing.T) {
		t.Parallel()
		var capture bodyCapture
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams?activate=true", http.StatusCreated, edgeWorkersStreamJSON,
			capture.record)

		result, err := client.CreateStream(context.Background(), validEdgeWorkersCreateStreamRequest())
		require.NoError(t, err)

		assert.Equal(t, "TestStream", capture.get()["streamName"])
		assert.Equal(t, "2-AB1234", capture.get()["contractId"])
		assert.EqualValues(t, 1234, capture.get()["groupId"])
		assertRequestField(t, capture.get(), "destination", expectedCreateDestinationJSON)
		assertRequestField(t, capture.get(), "deliveryConfiguration", expectedDeliveryConfigurationJSON)
		assertRequestField(t, capture.get(), "notificationEmails", `["useremail1@akamai.com"]`)
		assert.NotContains(t, capture.get(), "datasetFields")
		assert.NotContains(t, capture.get(), "properties")

		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
		assert.Equal(t, int64(9001), result.StreamID)
		assert.Equal(t, "ew-stream", result.StreamName)
		assert.Equal(t, StreamStatusActivated, result.StreamStatus)
		assert.Equal(t, "2-AB1234", result.ContractID)
		assert.Equal(t, 5678, result.GroupID)
		assert.Equal(t, "EdgeWorkers", result.ProductID)
		assert.Equal(t, int64(2), result.StreamVersion)
		assert.Equal(t, 2, result.LatestVersion)
		assert.Equal(t, FormatTypeStructured, result.DeliveryConfiguration.Format)
		assert.Equal(t, Frequency{IntervalInSeconds: IntervalInSeconds30}, result.DeliveryConfiguration.Frequency)
		assert.Equal(t, DestinationTypeS3, result.Destination.DestinationType)
		assert.Equal(t, []string{"ew@akamai.com"}, result.NotificationEmails)
		assert.Equal(t, []DataSetField{
			{DatasetFieldID: 3000, DatasetFieldName: "ew_field_1", DatasetFieldJsonKey: "ew_key_1"},
			{DatasetFieldID: 3001, DatasetFieldName: "ew_field_2", DatasetFieldJsonKey: "ew_key_2"},
		}, result.DatasetFields)
		assert.Empty(t, result.Properties)
	})

	t.Run("201 Created - activate false", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersCreateStreamRequest()
		req.Activate = false
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams?activate=false", http.StatusCreated, edgeWorkersStreamJSON, nil)

		result, err := client.CreateStream(context.Background(), req)
		require.NoError(t, err)
		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
	})

	t.Run("201 Created - JSON delivery format", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersCreateStreamRequest()
		req.StreamConfiguration.DeliveryConfiguration.Format = FormatTypeJson
		req.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
		var capture bodyCapture
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams?activate=true", http.StatusCreated, edgeWorkersStreamJSON,
			capture.record)

		_, err := client.CreateStream(context.Background(), req)
		require.NoError(t, err)
		delivery, ok := capture.get()["deliveryConfiguration"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "JSON", delivery["format"])
		assert.NotContains(t, delivery, "fieldDelimiter")
	})

	t.Run("201 Created - contract ID is trimmed", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersCreateStreamRequest()
		req.StreamConfiguration.ContractID = "  2-AB1234 "
		var capture bodyCapture
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams?activate=true", http.StatusCreated, edgeWorkersStreamJSON,
			capture.record)

		_, err := client.CreateStream(context.Background(), req)
		require.NoError(t, err)
		assert.Equal(t, "2-AB1234", capture.get()["contractId"])
	})

	t.Run("missing destination is a validation error and not a panic", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersCreateStreamRequest()
		req.StreamConfiguration.Destination = nil

		_, err := noRequestClient(t).CreateStream(context.Background(), req)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrStructValidation), "got: %s", err)
	})

	t.Run("validation error sends no request", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersCreateStreamRequest()
		req.StreamConfiguration.ContractID = ""

		_, err := noRequestClient(t).CreateStream(context.Background(), req)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrStructValidation), "got: %s", err)
	})

	for name, status := range map[string]int{"400": http.StatusBadRequest, "403": http.StatusForbidden, "500": http.StatusInternalServerError} {
		t.Run(name+" is returned as an error", func(t *testing.T) {
			t.Parallel()
			client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams?activate=true", status,
				`{"type":"error","title":"Failed","detail":"rejected"}`, nil)
			result, err := client.CreateStream(context.Background(), validEdgeWorkersCreateStreamRequest())
			require.Error(t, err)
			assert.Nil(t, result)
			assert.ErrorIs(t, err, ErrCreateStream)
			var apiErr *Error
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, "rejected", apiErr.Detail)
			assert.Equal(t, status, apiErr.StatusCode)
		})
	}
}

func TestEdgeWorkers_GetStream(t *testing.T) {
	t.Parallel()

	t.Run("200 OK", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams/9001", http.StatusOK, edgeWorkersStreamJSON, nil)

		result, err := client.GetStream(context.Background(), GetStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001})
		require.NoError(t, err)
		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
		assert.Equal(t, int64(9001), result.StreamID)
		assert.Equal(t, StreamStatusActivated, result.StreamStatus)
		assert.Len(t, result.DatasetFields, 2)
		assert.Empty(t, result.Properties)
		assert.Empty(t, result.AppSecConfigs)
		assert.Empty(t, result.AnswerXServiceIDs)
	})

	t.Run("200 OK - requested version", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams/9001?version=1", http.StatusOK, edgeWorkersStreamJSON, nil)

		result, err := client.GetStream(context.Background(), GetStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001, Version: ptr.To(int64(1))})
		require.NoError(t, err)
		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
	})

	t.Run("200 OK - inactive stream", func(t *testing.T) {
		t.Parallel()
		body := `{"streamId": 9002, "streamName": "inactive", "streamStatus": "INACTIVE", "contractId": "2-AB1234", "groupId": 5678, "productId": "EdgeWorkers"}`
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams/9002", http.StatusOK, body, nil)

		result, err := client.GetStream(context.Background(), GetStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9002})
		require.NoError(t, err)
		assert.Equal(t, StreamStatusInactive, result.StreamStatus)
	})

	t.Run("404 not found", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams/1", http.StatusNotFound,
			`{"type":"not-found","title":"Not Found","detail":"Stream does not exist.","statusCode":404}`, nil)

		result, err := client.GetStream(context.Background(), GetStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 1})
		require.Error(t, err)
		assert.Nil(t, result)
		var apiErr *Error
		require.True(t, errors.As(err, &apiErr), "got: %s", err)
		assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
	})

	t.Run("validation error", func(t *testing.T) {
		t.Parallel()
		_, err := noRequestClient(t).GetStream(context.Background(), GetStreamRequest{LogType: LogTypeEdgeWorkers})
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrStructValidation))
	})
}

func TestEdgeWorkers_UpdateStream(t *testing.T) {
	t.Parallel()

	t.Run("200 OK - request URI, body and response", func(t *testing.T) {
		t.Parallel()
		var capture bodyCapture
		client := edgeWorkersServer(t, http.MethodPut, "/datastream-config-api/v3/log/edgeworkers/streams/7050?activate=true", http.StatusOK, edgeWorkersStreamJSON,
			capture.record)

		result, err := client.UpdateStream(context.Background(), validEdgeWorkersUpdateStreamRequest())
		require.NoError(t, err)
		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
		assert.Equal(t, int64(9001), result.StreamID)
		assert.Equal(t, "ew-stream", result.StreamName)
		assert.Equal(t, "TestStream", capture.get()["streamName"])
		assert.Equal(t, "P-1324", capture.get()["contractId"])
		assertRequestField(t, capture.get(), "destination", expectedUpdateDestinationJSON)
		assertRequestField(t, capture.get(), "deliveryConfiguration", expectedDeliveryConfigurationJSON)
		assertRequestField(t, capture.get(), "notificationEmails", `["test@aka.mai"]`)
		assert.NotContains(t, capture.get(), "groupId")
		assert.NotContains(t, capture.get(), "datasetFields")
		assert.NotContains(t, capture.get(), "properties")
	})

	t.Run("200 OK - activate false", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersUpdateStreamRequest()
		req.Activate = false
		client := edgeWorkersServer(t, http.MethodPut, "/datastream-config-api/v3/log/edgeworkers/streams/7050?activate=false", http.StatusOK, edgeWorkersStreamJSON, nil)

		_, err := client.UpdateStream(context.Background(), req)
		require.NoError(t, err)
	})

	t.Run("missing destination is a validation error and not a panic", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersUpdateStreamRequest()
		req.StreamConfiguration.Destination = nil

		_, err := noRequestClient(t).UpdateStream(context.Background(), req)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrStructValidation), "got: %s", err)
	})

	t.Run("validation error sends no request", func(t *testing.T) {
		t.Parallel()
		req := validEdgeWorkersUpdateStreamRequest()
		req.StreamConfiguration.GroupID = 99

		_, err := noRequestClient(t).UpdateStream(context.Background(), req)
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrStructValidation), "got: %s", err)
	})

	t.Run("400 is returned as an error", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodPut, "/datastream-config-api/v3/log/edgeworkers/streams/7050?activate=true", http.StatusBadRequest,
			`{"type":"bad-request","title":"Bad Request","detail":"rejected","statusCode":400}`, nil)

		result, err := client.UpdateStream(context.Background(), validEdgeWorkersUpdateStreamRequest())
		require.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrUpdateStream)
	})
}

func TestEdgeWorkers_DeleteStream(t *testing.T) {
	t.Parallel()

	t.Run("204 No Content", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodDelete, "/datastream-config-api/v3/log/edgeworkers/streams/9001", http.StatusNoContent, "", nil)
		require.NoError(t, client.DeleteStream(context.Background(), DeleteStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001}))
	})

	t.Run("404 not found", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodDelete, "/datastream-config-api/v3/log/edgeworkers/streams/1", http.StatusNotFound,
			`{"type":"not-found","title":"Not Found","statusCode":404}`, nil)
		err := client.DeleteStream(context.Background(), DeleteStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 1})
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrDeleteStream)
	})

	t.Run("validation error", func(t *testing.T) {
		t.Parallel()
		err := noRequestClient(t).DeleteStream(context.Background(), DeleteStreamRequest{LogType: LogTypeEdgeWorkers})
		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrStructValidation))
	})
}

func TestEdgeWorkers_ListStreams(t *testing.T) {
	t.Parallel()

	const listBody = `[
		{"streamId": 9001, "streamName": "ew-1", "streamStatus": "ACTIVATED", "streamVersion": 2, "latestVersion": 2, "contractId": "2-AB1234", "groupId": 5678, "productId": "EdgeWorkers", "createdBy": "u", "createdDate": "d", "modifiedBy": "u", "modifiedDate": "d"},
		{"streamId": 9002, "streamName": "ew-2", "streamStatus": "INACTIVE", "streamVersion": 1, "latestVersion": 1, "contractId": "2-AB1234", "groupId": 5678, "productId": "EdgeWorkers", "createdBy": "u", "createdDate": "d", "modifiedBy": "u", "modifiedDate": "d"}
	]`

	t.Run("200 OK - group filter", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams?groupId=5678", http.StatusOK, listBody, nil)

		result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: LogTypeEdgeWorkers, GroupID: ptr.To(5678)})
		require.NoError(t, err)
		require.Len(t, result, 2)
		for _, stream := range result {
			assert.Equal(t, LogTypeEdgeWorkers, stream.LogType)
			assert.Equal(t, "EdgeWorkers", stream.ProductID)
		}
		assert.Equal(t, int64(9001), result[0].StreamID)
		assert.Equal(t, StreamStatusActivated, result[0].StreamStatus)
		assert.Equal(t, StreamStatusInactive, result[1].StreamStatus)
	})

	t.Run("200 OK - empty list", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams?groupId=5678", http.StatusOK, `[]`, nil)

		result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: LogTypeEdgeWorkers, GroupID: ptr.To(5678)})
		require.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("missing group is a validation error and sends no request", func(t *testing.T) {
		t.Parallel()
		result, err := noRequestClient(t).ListStreams(context.Background(), ListStreamsRequest{LogType: LogTypeEdgeWorkers})
		require.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrStructValidation)
		assert.ErrorContains(t, err, "GroupID")
	})

	t.Run("403 forbidden", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams?groupId=5678", http.StatusForbidden,
			`{"type":"forbidden","title":"Forbidden","statusCode":403}`, nil)

		result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: LogTypeEdgeWorkers, GroupID: ptr.To(5678)})
		require.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrListStreams)
		assert.ErrorIs(t, err, ErrForbidden)
	})
}

func TestEdgeWorkers_Activation(t *testing.T) {
	t.Parallel()

	t.Run("activate", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams/9001/activate", http.StatusOK, edgeWorkersStreamJSON, nil)

		result, err := client.ActivateStream(context.Background(), ActivateStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001})
		require.NoError(t, err)
		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
		assert.Equal(t, int64(9001), result.StreamID)
	})

	t.Run("deactivate", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams/9001/deactivate", http.StatusOK, edgeWorkersStreamJSON, nil)

		result, err := client.DeactivateStream(context.Background(), DeactivateStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001})
		require.NoError(t, err)
		assert.Equal(t, LogTypeEdgeWorkers, result.LogType)
	})

	t.Run("activation history", func(t *testing.T) {
		t.Parallel()
		body := `[
			{"modifiedBy": "u1", "modifiedDate": "2026-01-01T08:00:00Z", "status": "ACTIVATED", "streamId": 9001, "streamVersion": 2},
			{"modifiedBy": "u2", "modifiedDate": "2025-12-31T08:00:00Z", "status": "DEACTIVATED", "streamId": 9001, "streamVersion": 1}
		]`
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams/9001/activation-history", http.StatusOK, body, nil)

		result, err := client.GetActivationHistory(context.Background(), GetActivationHistoryRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001})
		require.NoError(t, err)
		assert.Equal(t, []ActivationHistoryEntry{
			{ModifiedBy: "u1", ModifiedDate: "2026-01-01T08:00:00Z", Status: StreamStatusActivated, StreamID: 9001, StreamVersion: 2},
			{ModifiedBy: "u2", ModifiedDate: "2025-12-31T08:00:00Z", Status: StreamStatusDeactivated, StreamID: 9001, StreamVersion: 1},
		}, result)
	})

	t.Run("activate - 400 is returned as an error", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams/9001/activate", http.StatusBadRequest,
			`{"type":"bad-request","title":"Bad Request","statusCode":400}`, nil)
		result, err := client.ActivateStream(context.Background(), ActivateStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001})
		require.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("deactivate - 400 is returned as an error", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodPost, "/datastream-config-api/v3/log/edgeworkers/streams/9001/deactivate", http.StatusBadRequest,
			`{"type":"bad-request","title":"Bad Request","statusCode":400}`, nil)
		result, err := client.DeactivateStream(context.Background(), DeactivateStreamRequest{LogType: LogTypeEdgeWorkers, StreamID: 9001})
		require.Error(t, err)
		assert.Nil(t, result)
	})

	t.Run("history - 404 is returned as an error", func(t *testing.T) {
		t.Parallel()
		client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/edgeworkers/streams/1/activation-history", http.StatusNotFound,
			`{"type":"not-found","title":"Not Found","statusCode":404}`, nil)
		result, err := client.GetActivationHistory(context.Background(), GetActivationHistoryRequest{LogType: LogTypeEdgeWorkers, StreamID: 1})
		require.Error(t, err)
		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrGetActivationHistory)
	})
}

// TestEdgeWorkers_ExistingLogTypesUnaffected makes sure adding EdgeWorkers didn't change what the other log types accept.
func TestEdgeWorkers_ExistingLogTypesUnaffected(t *testing.T) {
	t.Parallel()

	t.Run("CDN still requires properties and dataset fields", func(t *testing.T) {
		t.Parallel()
		req := validCDNCreateStreamRequest()
		req.StreamConfiguration.Properties = nil
		req.StreamConfiguration.DatasetFields = nil
		err := prepareAndValidateCreateStreamRequest(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "Properties")
		assert.ErrorContains(t, err, "DatasetFields")
	})

	t.Run("AppSec still requires AppSec configs and rejects dataset fields", func(t *testing.T) {
		t.Parallel()
		req := validAppSecCreateStreamRequest()
		req.StreamConfiguration.AppSecConfigs = nil
		req.StreamConfiguration.DatasetFields = []DatasetFieldID{{DatasetFieldID: 1}}
		err := prepareAndValidateCreateStreamRequest(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "AppSecConfigs")
		assert.ErrorContains(t, err, "DatasetFields")
	})

	t.Run("AnswerX still requires service IDs and dataset fields", func(t *testing.T) {
		t.Parallel()
		req := validCDNCreateStreamRequest()
		req.LogType = LogTypeAnswerX
		req.StreamConfiguration.Properties = nil
		req.StreamConfiguration.DatasetFields = nil
		err := prepareAndValidateCreateStreamRequest(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "AnswerXServiceIDs")
		assert.ErrorContains(t, err, "DatasetFields")
	})

	t.Run("unknown log types are still rejected", func(t *testing.T) {
		t.Parallel()
		for _, logType := range []LogType{"", "INVALID", "edgeworkers", "EdgeWorkers", "edns", "gtm"} {
			req := validEdgeWorkersCreateStreamRequest()
			req.LogType = logType
			err := prepareAndValidateCreateStreamRequest(req)
			require.Error(t, err, "log type %q", logType)
			assert.ErrorContains(t, err, "LogType", "log type %q", logType)
		}
	})

	t.Run("OTEL is rejected for every supported log type", func(t *testing.T) {
		t.Parallel()
		for _, logType := range []LogType{LogTypeCDN, LogTypeAppSec, LogTypeAnswerX, LogTypeEdgeWorkers} {
			req := validEdgeWorkersCreateStreamRequest()
			req.LogType = logType
			req.StreamConfiguration.DeliveryConfiguration.Format = FormatType("OTEL")
			req.StreamConfiguration.DeliveryConfiguration.Delimiter = nil
			err := prepareAndValidateCreateStreamRequest(req)
			require.Error(t, err, "log type %q", logType)
			assert.ErrorContains(t, err, "Format", "log type %q", logType)
		}
	})
}
