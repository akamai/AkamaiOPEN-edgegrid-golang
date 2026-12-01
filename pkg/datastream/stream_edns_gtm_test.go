package datastream

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const ednsStreamJSON = `{
    "contractId": "2-AB1234",
    "createdBy": "dns_user",
    "createdDate": "2026-01-01T08:00:00Z",
    "datasetFields": [
        {"datasetFieldId": 4002, "datasetFieldName": "Epoch timestamp", "datasetFieldJsonKey": "timeStamp"},
        {"datasetFieldId": 4004, "datasetFieldName": "Resolver IP", "datasetFieldJsonKey": "requestIP"}
    ],
    "deliveryConfiguration": {"format": "JSON", "frequency": {"intervalInSeconds": 60}},
    "destination": {"destinationType": "S3", "displayName": "dns-display-name", "bucket": "dns-bucket", "path": "/dns", "region": "us-east-1", "compressLogs": true},
    "groupId": 5678,
    "latestVersion": 3,
    "modifiedBy": "dns_user2",
    "modifiedDate": "2026-01-01T09:00:00Z",
    "notificationEmails": ["dns@akamai.com"],
    "streamId": 9101,
    "streamName": "edns-stream",
    "streamStatus": "ACTIVATED",
    "streamVersion": 3,
    "zones": [{"zoneId": 11, "zoneName": "one.example.test"}, {"zoneId": 12, "zoneName": "two.example.test"}]
}`

const gtmStreamJSON = `{
    "contractId": "2-AB1234",
    "createdBy": "dns_user",
    "createdDate": "2026-01-01T08:00:00Z",
    "datasetFields": [
        {"datasetFieldId": 5002, "datasetFieldName": "Epoch timestamp", "datasetFieldJsonKey": "timeStamp"}
    ],
    "deliveryConfiguration": {"fieldDelimiter": "SPACE", "format": "STRUCTURED", "frequency": {"intervalInSeconds": 30}},
    "destination": {"destinationType": "S3", "displayName": "dns-display-name", "bucket": "dns-bucket", "path": "/dns", "region": "us-east-1", "compressLogs": true},
    "groupId": 5678,
    "latestVersion": 1,
    "modifiedBy": "dns_user2",
    "modifiedDate": "2026-01-01T09:00:00Z",
    "notificationEmails": ["dns@akamai.com"],
    "properties": [{"propertyId": 21, "propertyName": "www.one.example.test"}, {"propertyId": 22, "propertyName": "www.two.example.test"}],
    "streamId": 9201,
    "streamName": "gtm-stream",
    "streamStatus": "DEACTIVATED",
    "streamVersion": 1
}`

// dnsLogType describes one of the two log types that identify their objects differently from CDN streams.
type dnsLogType struct {
	logType    LogType
	pathValue  string
	streamID   int64
	streamJSON string
	// configure sets the objects that the log type requires on a valid stream configuration.
	configure func(*StreamConfiguration)
	// missing clears the objects that the log type requires.
	missing func(*StreamConfiguration)
	// missingField is the name of the field that the validation reports when the objects are missing.
	missingField string
}

func dnsLogTypes() []dnsLogType {
	return []dnsLogType{
		{
			logType:    LogTypeEDNS,
			pathValue:  "edns",
			streamID:   9101,
			streamJSON: ednsStreamJSON,
			configure: func(c *StreamConfiguration) {
				c.Properties = nil
				c.Zones = []ZoneName{{ZoneName: "one.example.test"}, {ZoneName: "two.example.test"}}
			},
			missing:      func(c *StreamConfiguration) { c.Zones = nil },
			missingField: "Zones",
		},
		{
			logType:    LogTypeGTM,
			pathValue:  "gtm",
			streamID:   9201,
			streamJSON: gtmStreamJSON,
			configure: func(c *StreamConfiguration) {
				c.Zones = nil
				c.Properties = nil
				c.GTMProperties = []PropertyName{{PropertyName: "www.one.example.test"}, {PropertyName: "www.two.example.test"}}
			},
			missing:      func(c *StreamConfiguration) { c.GTMProperties = nil },
			missingField: "GTMProperties",
		},
	}
}

func (l dnsLogType) createRequest() CreateStreamRequest {
	req := validCDNCreateStreamRequest()
	req.LogType = l.logType
	req.StreamConfiguration.CollectMidgress = false
	l.configure(&req.StreamConfiguration)
	return req
}

func (l dnsLogType) updateRequest() UpdateStreamRequest {
	req := validCDNUpdateStreamRequest()
	req.LogType = l.logType
	req.StreamConfiguration.CollectMidgress = false
	l.configure(&req.StreamConfiguration)
	req.StreamConfiguration.GroupID = 0
	return req
}

// assertRequestObjects checks that the request body identifies the monitored objects in the log type's format.
func (l dnsLogType) assertRequestObjects(t *testing.T, body map[string]any) {
	t.Helper()
	switch l.logType {
	case LogTypeEDNS:
		assertRequestField(t, body, "zones", `[{"zoneName": "one.example.test"}, {"zoneName": "two.example.test"}]`)
		assert.NotContains(t, body, "properties")
	case LogTypeGTM:
		assertRequestField(t, body, "properties", `[{"propertyName": "www.one.example.test"}, {"propertyName": "www.two.example.test"}]`)
		assert.NotContains(t, body, "zones")
	}
	assert.NotContains(t, body, "gtmProperties")
	assert.NotContains(t, body, "appSecConfigs")
	assert.NotContains(t, body, "serviceSubletterIds")
}

func (l dnsLogType) path(suffix string) string {
	return "/datastream-config-api/v3/log/" + l.pathValue + "/streams" + suffix
}

func TestEDNSAndGTM_LogType(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()
			require.NoError(t, l.logType.Validate())
			assert.Equal(t, l.pathValue, l.logType.ToPathValue())
		})
	}
	assert.EqualError(t, LogType("edns").Validate(),
		"value 'edns' is invalid. Must be one of: 'CDN', 'APPSEC', 'ANSWERX', 'EDGEWORKERS', 'EDNS' or 'GTM'")
}

func TestEDNSAndGTM_CreateStreamRequest_Validate(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()

			tests := map[string]struct {
				change    func(*CreateStreamRequest)
				wantError string
			}{
				"valid request": {change: func(*CreateStreamRequest) {}},
				"missing objects": {
					change:    func(r *CreateStreamRequest) { l.missing(&r.StreamConfiguration) },
					wantError: l.missingField,
				},
				"missing dataset fields": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.DatasetFields = nil },
					wantError: "DatasetFields",
				},
				"missing contract ID": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.ContractID = "" },
					wantError: "ContractId",
				},
				"missing group ID": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.GroupID = 0 },
					wantError: "GroupID",
				},
				"missing stream name": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.StreamName = "" },
					wantError: "StreamName",
				},
				"missing destination": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.Destination = nil },
					wantError: "Destination",
				},
				"typed nil destination": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.Destination = (*S3Connector)(nil) },
					wantError: "Destination",
				},
				"invalid sampling percentage": {
					change:    func(r *CreateStreamRequest) { r.StreamConfiguration.SamplingPercentage = 101 },
					wantError: "SamplingPercentage",
				},
				"invalid frequency": {
					change: func(r *CreateStreamRequest) {
						r.StreamConfiguration.DeliveryConfiguration.Frequency.IntervalInSeconds = 45
					},
					wantError: "IntervalInSeconds",
				},
			}
			for name, test := range tests {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					req := l.createRequest()
					test.change(&req)
					err := prepareAndValidateCreateStreamRequest(req)
					if test.wantError == "" {
						require.NoError(t, err)
						return
					}
					require.Error(t, err)
					assert.ErrorContains(t, err, test.wantError)
				})
			}
		})
	}

	t.Run("EDNS zone without a name", func(t *testing.T) {
		t.Parallel()
		req := dnsLogTypes()[0].createRequest()
		req.StreamConfiguration.Zones = []ZoneName{{ZoneName: "one.example.test"}, {}}
		err := prepareAndValidateCreateStreamRequest(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "ZoneName")
	})

	t.Run("GTM property without a name", func(t *testing.T) {
		t.Parallel()
		req := dnsLogTypes()[1].createRequest()
		req.StreamConfiguration.GTMProperties = []PropertyName{{PropertyName: "www.one.example.test"}, {}}
		err := prepareAndValidateCreateStreamRequest(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "PropertyName")
	})
}

func TestEDNSAndGTM_UpdateStreamRequest_Validate(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()

			tests := map[string]struct {
				change    func(*UpdateStreamRequest)
				wantError string
			}{
				"valid request": {change: func(*UpdateStreamRequest) {}},
				"missing objects": {
					change:    func(r *UpdateStreamRequest) { l.missing(&r.StreamConfiguration) },
					wantError: l.missingField,
				},
				"missing dataset fields": {
					change:    func(r *UpdateStreamRequest) { r.StreamConfiguration.DatasetFields = nil },
					wantError: "DatasetFields",
				},
				"missing contract ID": {
					change:    func(r *UpdateStreamRequest) { r.StreamConfiguration.ContractID = "" },
					wantError: "ContractId",
				},
				"group ID is not allowed": {
					change:    func(r *UpdateStreamRequest) { r.StreamConfiguration.GroupID = 1234 },
					wantError: "GroupID",
				},
				"typed nil destination": {
					change:    func(r *UpdateStreamRequest) { r.StreamConfiguration.Destination = (*S3Connector)(nil) },
					wantError: "Destination",
				},
			}
			for name, test := range tests {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					req := l.updateRequest()
					test.change(&req)
					err := prepareAndValidateUpdateStreamRequest(req)
					if test.wantError == "" {
						require.NoError(t, err)
						return
					}
					require.Error(t, err)
					assert.ErrorContains(t, err, test.wantError)
				})
			}
		})
	}
}

func TestEDNSAndGTM_OtherRequests_Validate(t *testing.T) {
	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			assert.NoError(t, GetStreamRequest{LogType: l.logType, StreamID: 1}.Validate())
			assert.NoError(t, DeleteStreamRequest{LogType: l.logType, StreamID: 1}.Validate())
			assert.NoError(t, ActivateStreamRequest{LogType: l.logType, StreamID: 1}.Validate())
			assert.NoError(t, DeactivateStreamRequest{LogType: l.logType, StreamID: 1}.Validate())
			assert.NoError(t, GetActivationHistoryRequest{LogType: l.logType, StreamID: 1}.Validate())
			assert.NoError(t, ListStreamsRequest{LogType: l.logType}.Validate())
			assert.NoError(t, GetDatasetFieldsRequest{LogType: l.logType}.Validate())
			assert.ErrorContains(t, GetDatasetFieldsRequest{LogType: l.logType, ProductID: "PROD"}.Validate(), "ProductID")
			assert.ErrorContains(t, GetStreamRequest{LogType: l.logType}.Validate(), "streamId")
		})
	}
}

func TestEDNSAndGTM_ObjectValidation(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		logType LogType
		change  func(*StreamConfiguration)
		want    string
	}{
		"EDNS properties":           {LogTypeEDNS, func(c *StreamConfiguration) { c.Properties = []PropertyID{{PropertyID: 1}} }, "Properties"},
		"EDNS appsec configs":       {LogTypeEDNS, func(c *StreamConfiguration) { c.AppSecConfigs = []AppSecConfigID{{}} }, "AppSecConfigs"},
		"EDNS answerx services":     {LogTypeEDNS, func(c *StreamConfiguration) { c.AnswerXServiceIDs = []AnswerXServiceID{{}} }, "AnswerXServiceIDs"},
		"GTM zones":                 {LogTypeGTM, func(c *StreamConfiguration) { c.Zones = []ZoneName{{ZoneName: "example.test"}} }, "Zones"},
		"GTM appsec configs":        {LogTypeGTM, func(c *StreamConfiguration) { c.AppSecConfigs = []AppSecConfigID{{}} }, "AppSecConfigs"},
		"GTM answerx services":      {LogTypeGTM, func(c *StreamConfiguration) { c.AnswerXServiceIDs = []AnswerXServiceID{{}} }, "AnswerXServiceIDs"},
		"EDNS GTM properties":       {LogTypeEDNS, func(c *StreamConfiguration) { c.GTMProperties = []PropertyName{{PropertyName: "name"}} }, "GTMProperties"},
		"GTM property IDs":          {LogTypeGTM, func(c *StreamConfiguration) { c.Properties = []PropertyID{{PropertyID: 1}} }, "Properties"},
		"CDN GTM properties":        {LogTypeCDN, func(c *StreamConfiguration) { c.GTMProperties = []PropertyName{{PropertyName: "name"}} }, "GTMProperties"},
		"GTM missing property name": {LogTypeGTM, func(c *StreamConfiguration) { c.GTMProperties[0].PropertyName = "" }, "PropertyName"},
		"EDNS empty zone name":      {LogTypeEDNS, func(c *StreamConfiguration) { c.Zones[0].ZoneName = "" }, "ZoneName"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var create CreateStreamRequest
			var update UpdateStreamRequest
			if test.logType == LogTypeCDN {
				create = validCDNCreateStreamRequest()
				update = validCDNUpdateStreamRequest()
			} else {
				l := dnsLogTypes()[0]
				if test.logType == LogTypeGTM {
					l = dnsLogTypes()[1]
				}
				create = l.createRequest()
				update = l.updateRequest()
			}
			test.change(&create.StreamConfiguration)
			assert.ErrorContains(t, prepareAndValidateCreateStreamRequest(create), test.want)
			test.change(&update.StreamConfiguration)
			assert.ErrorContains(t, prepareAndValidateUpdateStreamRequest(update), test.want)
		})
	}
	for _, logType := range []LogType{LogTypeCDN, LogTypeAppSec, LogTypeAnswerX, LogTypeEdgeWorkers} {
		t.Run(string(logType)+" rejects zones", func(t *testing.T) {
			t.Parallel()
			create := validCDNCreateStreamRequest()
			create.LogType = logType
			create.StreamConfiguration.Zones = []ZoneName{{ZoneName: "example.test"}}
			assert.ErrorContains(t, prepareAndValidateCreateStreamRequest(create), "Zones")
			update := validCDNUpdateStreamRequest()
			update.LogType = logType
			update.StreamConfiguration.Zones = create.StreamConfiguration.Zones
			assert.ErrorContains(t, prepareAndValidateUpdateStreamRequest(update), "Zones")
		})
	}
}

func TestEDNSAndGTM_CreateStream(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()

			t.Run("201 Created - request URI, body and response", func(t *testing.T) {
				t.Parallel()
				var capture bodyCapture
				client := edgeWorkersServer(t, http.MethodPost, l.path("?activate=true"), http.StatusCreated, l.streamJSON,
					capture.record)

				result, err := client.CreateStream(context.Background(), l.createRequest())
				require.NoError(t, err)

				assert.Equal(t, "TestStream", capture.get()["streamName"])
				assert.Equal(t, "2-AB1234", capture.get()["contractId"])
				assert.EqualValues(t, 1234, capture.get()["groupId"])
				assertRequestField(t, capture.get(), "datasetFields", `[{"datasetFieldId": 2020}]`)
				assertRequestField(t, capture.get(), "destination", expectedCreateDestinationJSON)
				assertRequestField(t, capture.get(), "deliveryConfiguration", expectedDeliveryConfigurationJSON)
				assertRequestField(t, capture.get(), "notificationEmails", `["useremail1@akamai.com"]`)
				l.assertRequestObjects(t, capture.get())

				assert.Equal(t, l.logType, result.LogType)
				assert.Equal(t, l.streamID, result.StreamID)
				assert.Equal(t, "2-AB1234", result.ContractID)
				assert.Equal(t, 5678, result.GroupID)
				assert.Equal(t, []string{"dns@akamai.com"}, result.NotificationEmails)
				assert.Equal(t, DestinationTypeS3, result.Destination.DestinationType)
				assert.NotEmpty(t, result.DatasetFields)
			})

			t.Run("201 Created - activate false", func(t *testing.T) {
				t.Parallel()
				req := l.createRequest()
				req.Activate = false
				client := edgeWorkersServer(t, http.MethodPost, l.path("?activate=false"), http.StatusCreated, l.streamJSON, nil)
				_, err := client.CreateStream(context.Background(), req)
				require.NoError(t, err)
			})

			t.Run("400 - API error with the reason", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodPost, l.path("?activate=true"), http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400,"errors":[{"detail":"Dataset Field Identifiers cannot be blank or empty."}]}`, nil)
				result, err := client.CreateStream(context.Background(), l.createRequest())
				require.Error(t, err)
				assert.Nil(t, result)
				assert.ErrorIs(t, err, ErrCreateStream)
				assert.False(t, errors.Is(err, ErrNotFound))
			})

			t.Run("validation error sends no request", func(t *testing.T) {
				t.Parallel()
				req := l.createRequest()
				l.missing(&req.StreamConfiguration)
				result, err := noRequestClient(t).CreateStream(context.Background(), req)
				require.Error(t, err)
				assert.Nil(t, result)
				assert.True(t, errors.Is(err, ErrStructValidation))
			})
		})
	}
}

func TestEDNSAndGTM_GetStream(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()

			t.Run("200 OK", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("/")+itoa(l.streamID), http.StatusOK, l.streamJSON, nil)

				result, err := client.GetStream(context.Background(), GetStreamRequest{LogType: l.logType, StreamID: l.streamID})
				require.NoError(t, err)
				assert.Equal(t, l.logType, result.LogType)
				assert.Equal(t, l.streamID, result.StreamID)
				assert.Empty(t, result.AppSecConfigs)
				assert.Empty(t, result.AnswerXServiceIDs)
				switch l.logType {
				case LogTypeEDNS:
					assert.Equal(t, []Zone{{ZoneID: 11, ZoneName: "one.example.test"}, {ZoneID: 12, ZoneName: "two.example.test"}}, result.Zones)
					assert.Empty(t, result.Properties)
					assert.Equal(t, StreamStatusActivated, result.StreamStatus)
					assert.Equal(t, IntervalInSeconds60, result.DeliveryConfiguration.Frequency.IntervalInSeconds)
				case LogTypeGTM:
					assert.Equal(t, []Property{{PropertyID: 21, PropertyName: "www.one.example.test"}, {PropertyID: 22, PropertyName: "www.two.example.test"}}, result.Properties)
					assert.Empty(t, result.Zones)
					assert.Equal(t, StreamStatusDeactivated, result.StreamStatus)
					assert.Equal(t, FormatTypeStructured, result.DeliveryConfiguration.Format)
				}
			})

			t.Run("200 OK - version", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("/")+itoa(l.streamID)+"?version=2", http.StatusOK, l.streamJSON, nil)
				_, err := client.GetStream(context.Background(), GetStreamRequest{LogType: l.logType, StreamID: l.streamID, Version: ptr.To(int64(2))})
				require.NoError(t, err)
			})

			t.Run("400 - the stream doesn't exist", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("/1"), http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400,"errors":[{"type":"bad-request","title":"Bad Request","detail":"The stream (ID: 1) does not exist. Enter a valid stream ID."}]}`, nil)
				result, err := client.GetStream(context.Background(), GetStreamRequest{LogType: l.logType, StreamID: 1})
				require.Error(t, err)
				assert.Nil(t, result)
				assert.True(t, errors.Is(err, ErrNotFound))
			})

			t.Run("400 - the stream was deleted", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("/1"), http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400,"errors":[{"detail":"Stream is already deleted.Please provide valid stream."}]}`, nil)
				_, err := client.GetStream(context.Background(), GetStreamRequest{LogType: l.logType, StreamID: 1})
				assert.True(t, errors.Is(err, ErrNotFound))
			})

			t.Run("500 is not a missing stream", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("/1"), http.StatusInternalServerError,
					`{"type":"internal-server-error","title":"Internal Server Error","statusCode":500}`, nil)
				_, err := client.GetStream(context.Background(), GetStreamRequest{LogType: l.logType, StreamID: 1})
				require.Error(t, err)
				assert.False(t, errors.Is(err, ErrNotFound))
			})
		})
	}
}

func TestEDNSAndGTM_UpdateStream(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()

			t.Run("200 OK - request URI, body and response", func(t *testing.T) {
				t.Parallel()
				var capture bodyCapture
				req := l.updateRequest()
				req.StreamID = l.streamID
				client := edgeWorkersServer(t, http.MethodPut, l.path("/")+itoa(l.streamID)+"?activate=true", http.StatusOK, l.streamJSON,
					capture.record)

				result, err := client.UpdateStream(context.Background(), req)
				require.NoError(t, err)
				assert.Equal(t, l.logType, result.LogType)
				assert.Equal(t, l.streamID, result.StreamID)
				switch l.logType {
				case LogTypeEDNS:
					assert.Equal(t, []Zone{{ZoneID: 11, ZoneName: "one.example.test"}, {ZoneID: 12, ZoneName: "two.example.test"}}, result.Zones)
				case LogTypeGTM:
					assert.Equal(t, []Property{{PropertyID: 21, PropertyName: "www.one.example.test"}, {PropertyID: 22, PropertyName: "www.two.example.test"}}, result.Properties)
				}
				assert.NotContains(t, capture.get(), "groupId")
				assert.Equal(t, "TestStream", capture.get()["streamName"])
				assert.Equal(t, "P-1324", capture.get()["contractId"])
				assertRequestField(t, capture.get(), "datasetFields", `[{"datasetFieldId": 1}]`)
				assertRequestField(t, capture.get(), "destination", expectedUpdateDestinationJSON)
				assertRequestField(t, capture.get(), "deliveryConfiguration", expectedDeliveryConfigurationJSON)
				assertRequestField(t, capture.get(), "notificationEmails", `["test@aka.mai"]`)
				l.assertRequestObjects(t, capture.get())
			})

			t.Run("400 - API error", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodPut, l.path("/7050?activate=true"), http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400}`, nil)
				result, err := client.UpdateStream(context.Background(), l.updateRequest())
				require.Error(t, err)
				assert.Nil(t, result)
				assert.ErrorIs(t, err, ErrUpdateStream)
			})

			t.Run("validation error sends no request", func(t *testing.T) {
				t.Parallel()
				req := l.updateRequest()
				l.missing(&req.StreamConfiguration)
				_, err := noRequestClient(t).UpdateStream(context.Background(), req)
				require.Error(t, err)
				assert.True(t, errors.Is(err, ErrStructValidation))
			})
		})
	}
}

func TestEDNSAndGTM_DeleteStream(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()

			t.Run("204 No Content", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodDelete, l.path("/")+itoa(l.streamID), http.StatusNoContent, "", nil)
				require.NoError(t, client.DeleteStream(context.Background(), DeleteStreamRequest{LogType: l.logType, StreamID: l.streamID}))
			})

			t.Run("400 - already deleted", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodDelete, l.path("/1"), http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400,"errors":[{"detail":"Stream is already deleted.Please provide valid stream."}]}`, nil)
				err := client.DeleteStream(context.Background(), DeleteStreamRequest{LogType: l.logType, StreamID: 1})
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrDeleteStream)
				assert.True(t, errors.Is(err, ErrNotFound))
			})

			t.Run("validation error", func(t *testing.T) {
				t.Parallel()
				err := noRequestClient(t).DeleteStream(context.Background(), DeleteStreamRequest{LogType: l.logType})
				require.Error(t, err)
				assert.True(t, errors.Is(err, ErrStructValidation))
			})
		})
	}
}

func TestEDNSAndGTM_ListStreams(t *testing.T) {
	t.Parallel()

	const ednsList = `[
		{"streamId": 9101, "streamName": "edns-1", "streamStatus": "ACTIVATED", "streamVersion": 3, "latestVersion": 3, "contractId": "2-AB1234", "groupId": 5678, "createdBy": "u", "createdDate": "d", "modifiedBy": "u", "modifiedDate": "d", "zones": [{"zoneId": 11, "zoneName": "one.example.test"}]},
		{"streamId": 9102, "streamName": "edns-2", "streamStatus": "DEACTIVATED", "streamVersion": 1, "latestVersion": 1, "contractId": "2-AB1234", "groupId": 5678, "createdBy": "u", "createdDate": "d", "modifiedBy": "u", "modifiedDate": "d", "zones": []}
	]`
	const gtmList = `[
		{"streamId": 9201, "streamName": "gtm-1", "streamStatus": "ACTIVATED", "streamVersion": 1, "latestVersion": 1, "contractId": "2-AB1234", "groupId": 5678, "createdBy": "u", "createdDate": "d", "modifiedBy": "u", "modifiedDate": "d", "properties": [{"propertyId": 21, "propertyName": "www.one.example.test"}]}
	]`

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()
			body := ednsList
			if l.logType == LogTypeGTM {
				body = gtmList
			}

			t.Run("200 OK", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path(""), http.StatusOK, body, nil)
				result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: l.logType})
				require.NoError(t, err)
				require.NotEmpty(t, result)
				for _, stream := range result {
					assert.Equal(t, l.logType, stream.LogType)
				}
				assert.Equal(t, l.streamID, result[0].StreamID)
				switch l.logType {
				case LogTypeEDNS:
					require.Len(t, result, 2)
					assert.Equal(t, []Zone{{ZoneID: 11, ZoneName: "one.example.test"}}, result[0].Zones)
					assert.Empty(t, result[1].Zones)
				case LogTypeGTM:
					assert.Equal(t, []Property{{PropertyID: 21, PropertyName: "www.one.example.test"}}, result[0].Properties)
				}
			})

			t.Run("200 OK - group filter", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("?groupId=5678"), http.StatusOK, body, nil)
				result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: l.logType, GroupID: ptr.To(5678)})
				require.NoError(t, err)
				assert.NotEmpty(t, result)
			})

			t.Run("200 OK - empty list", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path(""), http.StatusOK, `[]`, nil)
				result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: l.logType})
				require.NoError(t, err)
				assert.Empty(t, result)
			})

			t.Run("403 forbidden", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path(""), http.StatusForbidden,
					`{"type":"forbidden","title":"Forbidden","statusCode":403}`, nil)
				result, err := client.ListStreams(context.Background(), ListStreamsRequest{LogType: l.logType})
				require.Error(t, err)
				assert.Nil(t, result)
				assert.ErrorIs(t, err, ErrListStreams)
			})
		})
	}
}

func TestEDNSAndGTM_Activation(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()
			id := itoa(l.streamID)

			t.Run("activate", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodPost, l.path("/")+id+"/activate", http.StatusOK, l.streamJSON, nil)
				result, err := client.ActivateStream(context.Background(), ActivateStreamRequest{LogType: l.logType, StreamID: l.streamID})
				require.NoError(t, err)
				assert.Equal(t, l.logType, result.LogType)
				assert.Equal(t, l.streamID, result.StreamID)
			})

			t.Run("deactivate", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodPost, l.path("/")+id+"/deactivate", http.StatusOK, l.streamJSON, nil)
				result, err := client.DeactivateStream(context.Background(), DeactivateStreamRequest{LogType: l.logType, StreamID: l.streamID})
				require.NoError(t, err)
				assert.Equal(t, l.logType, result.LogType)
			})

			t.Run("activation history", func(t *testing.T) {
				t.Parallel()
				body := `[{"modifiedBy": "u1", "modifiedDate": "2026-01-01T08:00:00Z", "status": "ACTIVATED", "streamId": ` + id + `, "streamVersion": 2}]`
				client := edgeWorkersServer(t, http.MethodGet, l.path("/")+id+"/activation-history", http.StatusOK, body, nil)
				result, err := client.GetActivationHistory(context.Background(), GetActivationHistoryRequest{LogType: l.logType, StreamID: l.streamID})
				require.NoError(t, err)
				assert.Equal(t, []ActivationHistoryEntry{{ModifiedBy: "u1", ModifiedDate: "2026-01-01T08:00:00Z", Status: StreamStatusActivated, StreamID: l.streamID, StreamVersion: 2}}, result)
			})

			t.Run("activate - 400 is returned as an error", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodPost, l.path("/")+id+"/activate", http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400}`, nil)
				result, err := client.ActivateStream(context.Background(), ActivateStreamRequest{LogType: l.logType, StreamID: l.streamID})
				require.Error(t, err)
				assert.Nil(t, result)
			})

			t.Run("history - 400 for a missing stream", func(t *testing.T) {
				t.Parallel()
				client := edgeWorkersServer(t, http.MethodGet, l.path("/1/activation-history"), http.StatusBadRequest,
					`{"type":"bad-request","title":"Bad Request","statusCode":400,"errors":[{"detail":"The stream (ID: 1) does not exist. Enter a valid stream ID."}]}`, nil)
				result, err := client.GetActivationHistory(context.Background(), GetActivationHistoryRequest{LogType: l.logType, StreamID: 1})
				require.Error(t, err)
				assert.Nil(t, result)
				assert.True(t, errors.Is(err, ErrNotFound))
			})
		})
	}
}

func TestEDNSAndGTM_GetDatasetFields(t *testing.T) {
	t.Parallel()

	for _, l := range dnsLogTypes() {
		t.Run(string(l.logType), func(t *testing.T) {
			t.Parallel()
			body := `{"datasetFields": [
				{"datasetFieldId": 4002, "datasetFieldName": "Epoch timestamp", "datasetFieldJsonKey": "timeStamp", "datasetFieldGroup": "Log information", "datasetFieldDescription": "Epoch timestamp."},
				{"datasetFieldId": 4003, "datasetFieldName": "Date", "datasetFieldJsonKey": "dateTime", "datasetFieldGroup": "Log information", "datasetFieldDescription": "Date."}
			]}`
			client := edgeWorkersServer(t, http.MethodGet, "/datastream-config-api/v3/log/"+l.pathValue+"/datasets-fields", http.StatusOK, body, nil)

			result, err := client.GetDatasetFields(context.Background(), GetDatasetFieldsRequest{LogType: l.logType})
			require.NoError(t, err)
			require.Len(t, result.DataSetFields, 2)
			assert.Equal(t, 4002, result.DataSetFields[0].DatasetFieldID)
			assert.Equal(t, "Log information", result.DataSetFields[0].DatasetFieldGroup)
		})
	}
}

// TestEDNSAndGTM_ExistingRequestsAreUnchanged makes sure that supporting the two log types didn't change what the other
// log types send or accept.
func TestEDNSAndGTM_ExistingRequestsAreUnchanged(t *testing.T) {
	t.Parallel()

	t.Run("CDN property is sent by ID only", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(PropertyID{PropertyID: 1234})
		require.NoError(t, err)
		assert.JSONEq(t, `{"propertyId":1234}`, string(data))
	})

	t.Run("GTM properties are sent in the properties field by name", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(StreamConfiguration{GTMProperties: []PropertyName{{PropertyName: "www.example.test"}}}.requestBody())
		require.NoError(t, err)
		assert.Contains(t, string(data), `"properties":[{"propertyName":"www.example.test"}]`)
		assert.NotContains(t, string(data), "gtmProperties")
		assert.NotContains(t, string(data), "GTMProperties")
	})

	t.Run("zones are not sent by the other log types", func(t *testing.T) {
		t.Parallel()
		for _, logType := range []LogType{LogTypeCDN, LogTypeAppSec, LogTypeAnswerX, LogTypeEdgeWorkers} {
			req := validCDNCreateStreamRequest()
			req.LogType = logType
			data, err := json.Marshal(req.StreamConfiguration)
			require.NoError(t, err)
			assert.NotContains(t, string(data), "zones", logType)
			assert.Contains(t, string(data), `"properties":[{"propertyId":1234}]`)
		}
	})

	t.Run("responses of the other log types are encoded without zones", func(t *testing.T) {
		t.Parallel()
		for name, response := range map[string]any{
			"DetailedStreamVersion": DetailedStreamVersion{StreamID: 1, LogType: LogTypeCDN},
			"StreamDetails":         StreamDetails{StreamID: 1, LogType: LogTypeCDN},
		} {
			data, err := json.Marshal(response)
			require.NoError(t, err)
			assert.NotContains(t, string(data), "zones", name)
		}
	})

	t.Run("responses of EDNS streams keep their zones", func(t *testing.T) {
		t.Parallel()
		zones := []Zone{{ZoneID: 11, ZoneName: "one.example.test"}}
		for name, response := range map[string]any{
			"DetailedStreamVersion": DetailedStreamVersion{Zones: zones},
			"StreamDetails":         StreamDetails{Zones: zones},
		} {
			data, err := json.Marshal(response)
			require.NoError(t, err)
			assert.Contains(t, string(data), `"zones":[{"zoneId":11,"zoneName":"one.example.test"}]`, name)
		}
	})

	t.Run("an empty zone list survives a round trip", func(t *testing.T) {
		t.Parallel()
		for name, decode := range map[string]func([]byte) ([]Zone, []byte, error){
			"DetailedStreamVersion": func(data []byte) ([]Zone, []byte, error) {
				var response DetailedStreamVersion
				if err := json.Unmarshal(data, &response); err != nil {
					return nil, nil, err
				}
				encoded, err := json.Marshal(response)
				return response.Zones, encoded, err
			},
			"StreamDetails": func(data []byte) ([]Zone, []byte, error) {
				var response StreamDetails
				if err := json.Unmarshal(data, &response); err != nil {
					return nil, nil, err
				}
				encoded, err := json.Marshal(response)
				return response.Zones, encoded, err
			},
		} {
			zones, encoded, err := decode([]byte(`{"streamId": 1, "zones": []}`))
			require.NoError(t, err, name)
			assert.NotNil(t, zones, name)
			assert.Empty(t, zones, name)
			assert.Contains(t, string(encoded), `"zones":[]`, name)

			zones, encoded, err = decode([]byte(`{"streamId": 1}`))
			require.NoError(t, err, name)
			assert.Nil(t, zones, name)
			assert.NotContains(t, string(encoded), "zones", name)
		}
	})

	t.Run("the other log types still reject what they rejected", func(t *testing.T) {
		t.Parallel()
		req := validCDNCreateStreamRequest()
		req.StreamConfiguration.Properties = nil
		assert.ErrorContains(t, prepareAndValidateCreateStreamRequest(req), "Properties")

		req = validCDNCreateStreamRequest()
		req.LogType = LogTypeAppSec
		req.StreamConfiguration.DatasetFields = []DatasetFieldID{{DatasetFieldID: 1}}
		assert.ErrorContains(t, prepareAndValidateCreateStreamRequest(req), "DatasetFields")
	})

	t.Run("EdgeWorkers, AppSec and AnswerX don't require zones or properties by name", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, prepareAndValidateCreateStreamRequest(validEdgeWorkersCreateStreamRequest()))
		assert.NoError(t, prepareAndValidateCreateStreamRequest(validAppSecCreateStreamRequest()))
	})
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestEDNSAndGTM_LogTypeValidation(t *testing.T) {
	t.Parallel()

	const invalid = LogType("invalid")

	t.Run("invalid log type is rejected by every request", func(t *testing.T) {
		t.Parallel()
		create := validCDNCreateStreamRequest()
		create.LogType = invalid
		assert.ErrorContains(t, prepareAndValidateCreateStreamRequest(create), "LogType")
		update := validCDNUpdateStreamRequest()
		update.LogType = invalid
		assert.ErrorContains(t, prepareAndValidateUpdateStreamRequest(update), "LogType")
		assert.ErrorContains(t, ListStreamsRequest{LogType: invalid}.Validate(), "LogType")
		assert.ErrorContains(t, GetDatasetFieldsRequest{LogType: invalid}.Validate(), "LogType")
	})

	t.Run("empty log type is rejected", func(t *testing.T) {
		t.Parallel()
		assert.ErrorContains(t, ListStreamsRequest{}.Validate(), "LogType")
		assert.ErrorContains(t, GetDatasetFieldsRequest{}.Validate(), "LogType")
	})

	t.Run("dataset fields are available for the log types that have a catalog", func(t *testing.T) {
		t.Parallel()
		for _, logType := range []LogType{LogTypeCDN, LogTypeAnswerX, LogTypeEDNS, LogTypeGTM} {
			assert.NoError(t, GetDatasetFieldsRequest{LogType: logType}.Validate(), string(logType))
		}
		for _, logType := range []LogType{LogTypeAppSec, LogTypeEdgeWorkers} {
			assert.ErrorContains(t, GetDatasetFieldsRequest{LogType: logType}.Validate(), "has no data set fields catalog", string(logType))
		}
	})
}
