package v4

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cdnStreamResponse = `
{
	"id": 7050,
	"name": "cdn-stream",
	"streamType": "cdn",
	"samplingPercentage": 100,
	"notificationEmails": ["ops@example.com"],
	"fields": [
		{
			"id": 1000,
			"name": "CP code",
			"jsonKey": "cp",
			"group": "general",
			"label": "CP code",
			"description": "Content provider code.",
			"type": "general",
			"supportedProducts": ["Download_Delivery"]
		}
	],
	"destination": {"destinationType": "S3", "bucket": "logs", "region": "us-east-1", "path": "ds"},
	"delivery": {
		"format": "json",
		"compression": "gzip",
		"uploadIntervalSeconds": 30,
		"uploadFilePrefix": "ak",
		"uploadFileSuffix": "ds",
		"sizeInMb": 50,
		"numberOfRecords": 1000
	},
	"status": "active",
	"createdBy": "creator",
	"createdAt": "2026-07-01T10:00:00Z",
	"updatedBy": "editor",
	"updatedAt": "2026-07-02T11:00:00Z",
	"latestVersion": 3,
	"productId": "Download_Delivery",
	"productName": "Download Delivery",
	"enableFasterLatency": false,
	"enableCompleteness": true,
	"integrationType": "DS_MANAGED",
	"collectMidgress": false,
	"objects": [
		{
			"objectType": "Property",
			"propertyId": 123,
			"name": "example.com",
			"integrationType": "DS_MANAGED",
			"productId": "Download_Delivery",
			"productName": "Download Delivery"
		},
		{
			"objectType": "Environment",
			"environmentId": 9,
			"workspaceId": 4,
			"workspaceName": "workspace",
			"name": "production",
			"hostnameList": ["www.example.com"],
			"integrationType": "DS_MANAGED"
		}
	]
}`

	minimalStreamResponse = `{"id": 7052, "name": "min-stream", "streamType": "cdn"}`
)

func cdnStream(t *testing.T) Stream {
	return Stream{
		ID:                 7050,
		Name:               "cdn-stream",
		StreamType:         "cdn",
		SamplingPercentage: new(int64(100)),
		NotificationEmails: []string{"ops@example.com"},
		Fields: []Field{{
			ID:                1000,
			Name:              new("CP code"),
			JSONKey:           new("cp"),
			Group:             new("general"),
			Label:             new("CP code"),
			Description:       new("Content provider code."),
			Type:              new("general"),
			SupportedProducts: []string{"Download_Delivery"},
		}},
		Destination: &StreamDestinationDetails{
			Details: map[string]any{"destinationType": "S3", "bucket": "logs", "region": "us-east-1", "path": "ds"},
		},
		Delivery: &DeliveryDetails{
			Format:                new("json"),
			Compression:           new("gzip"),
			UploadIntervalSeconds: new(int64(30)),
			UploadFilePrefix:      new("ak"),
			UploadFileSuffix:      new("ds"),
			SizeInMB:              new(int64(50)),
			NumberOfRecords:       new(int64(1000)),
		},
		Status:              new("active"),
		CreatedBy:           new("creator"),
		CreatedAt:           new(test.NewTimeFromString(t, "2026-07-01T10:00:00Z")),
		UpdatedBy:           new("editor"),
		UpdatedAt:           new(test.NewTimeFromString(t, "2026-07-02T11:00:00Z")),
		LatestVersion:       new(int64(3)),
		ProductID:           new("Download_Delivery"),
		ProductName:         new("Download Delivery"),
		EnableFasterLatency: new(false),
		EnableCompleteness:  new(true),
		IntegrationType:     new("DS_MANAGED"),
		CollectMidgress:     new(false),
		Objects: []StreamObjectDetails{
			{
				ObjectType:      new("Property"),
				PropertyID:      new(int64(123)),
				Name:            new("example.com"),
				IntegrationType: new("DS_MANAGED"),
				ProductID:       new("Download_Delivery"),
				ProductName:     new("Download Delivery"),
			},
			{
				ObjectType:      new("Environment"),
				EnvironmentID:   new(int64(9)),
				WorkspaceID:     new(int64(4)),
				WorkspaceName:   new("workspace"),
				Name:            new("production"),
				HostnameList:    []string{"www.example.com"},
				IntegrationType: new("DS_MANAGED"),
			},
		},
	}
}

func minimalStream() Stream {
	return Stream{ID: 7052, Name: "min-stream", StreamType: "cdn"}
}

func validCDNCreateStreamBody() CreateStreamBody {
	return CreateStreamBody{
		StreamType:  StreamTypeCDN,
		Name:        "cdn-stream",
		Fields:      map[string][]int64{"general": {1000}},
		Destination: S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"},
		Objects:     []StreamObject{StreamObjectProperty{PropertyID: 123}},
	}
}

func TestDs_ListStreams(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          ListStreamsRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListStreamsResponse
		expectNoRequest  bool
		withError        func(*testing.T, error)
	}{
		"200 OK - CDN first page with next cursor": {
			request:        ListStreamsRequest{StreamType: StreamTypeCDN, Limit: 2},
			responseStatus: http.StatusOK,
			responseBody:   fmt.Sprintf(`{"data": [%s, %s], "pagination": {"nextCursor": "Mg=="}}`, cdnStreamResponse, cdnStreamResponse),
			expectedPath:   "/datastream-config-api/v4/streams?limit=2&streamType=cdn",
			expectedResponse: &ListStreamsResponse{
				Streams:    []Stream{cdnStream(t), cdnStream(t)},
				Pagination: &Pagination{NextCursor: new("Mg==")},
			},
		},
		"200 OK - all query parameters, last page": {
			request: ListStreamsRequest{
				StreamType:  StreamTypeCDN,
				Status:      "ACTIVATED",
				ObjectNames: []string{"example.com", "example.net"},
				Limit:       10,
				Cursor:      "MTA=",
			},
			responseStatus:   http.StatusOK,
			responseBody:     fmt.Sprintf(`{"data": [%s], "pagination": {}}`, cdnStreamResponse),
			expectedPath:     "/datastream-config-api/v4/streams?cursor=MTA%3D&limit=10&objectName=example.com%2Cexample.net&status=ACTIVATED&streamType=cdn",
			expectedResponse: &ListStreamsResponse{Streams: []Stream{cdnStream(t)}, Pagination: &Pagination{}},
		},
		"200 OK - deactivated status, case-insensitive": {
			request:          ListStreamsRequest{StreamType: StreamTypeCDN, Status: "deactivated"},
			responseStatus:   http.StatusOK,
			responseBody:     `{"data": []}`,
			expectedPath:     "/datastream-config-api/v4/streams?status=deactivated&streamType=cdn",
			expectedResponse: &ListStreamsResponse{Streams: []Stream{}},
		},
		"200 OK - in progress status": {
			request:          ListStreamsRequest{StreamType: StreamTypeCDN, Status: ListStreamsStatusInProgress},
			responseStatus:   http.StatusOK,
			responseBody:     `{"data": []}`,
			expectedPath:     "/datastream-config-api/v4/streams?status=IN_PROGRESS&streamType=cdn",
			expectedResponse: &ListStreamsResponse{Streams: []Stream{}},
		},
		"200 OK - maximum number of object names, null cursor": {
			request:          ListStreamsRequest{StreamType: StreamTypeCDN, ObjectNames: namesAtLimit()},
			responseStatus:   http.StatusOK,
			responseBody:     `{"data": [], "pagination": {"nextCursor": null}}`,
			expectedPath:     "/datastream-config-api/v4/streams?objectName=" + url.QueryEscape(strings.Join(namesAtLimit(), ",")) + "&streamType=cdn",
			expectedResponse: &ListStreamsResponse{Streams: []Stream{}, Pagination: &Pagination{}},
		},
		"200 OK - empty list without pagination": {
			request:          ListStreamsRequest{StreamType: StreamTypeCDN},
			responseStatus:   http.StatusOK,
			responseBody:     `{"data": []}`,
			expectedPath:     "/datastream-config-api/v4/streams?streamType=cdn",
			expectedResponse: &ListStreamsResponse{Streams: []Stream{}},
		},
		"validation error - invalid status": {
			request:         ListStreamsRequest{StreamType: StreamTypeCDN, Status: "active"},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListStreams,
					"Status: value 'active' is invalid. Must be one of: 'ACTIVATED', 'DEACTIVATED' or 'IN_PROGRESS'")
			},
		},
		"503 - V4 not enabled": {
			request:        ListStreamsRequest{StreamType: StreamTypeCDN},
			responseStatus: http.StatusServiceUnavailable,
			responseBody:   serviceUnavailableResponse,
			expectedPath:   "/datastream-config-api/v4/streams?streamType=cdn",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrListStreams, serviceUnavailableError())
				assert.ErrorIs(t, err, ErrServiceUnavailable)
			},
		},
		"malformed response": {
			request:        ListStreamsRequest{StreamType: StreamTypeCDN},
			responseStatus: http.StatusOK,
			responseBody:   `{"data": {}}`,
			expectedPath:   "/datastream-config-api/v4/streams?streamType=cdn",
			withError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrListStreams)
				assert.Contains(t, err.Error(), "request failed")
			},
		},
		"validation error - missing stream type": {
			request:         ListStreamsRequest{},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListStreams, "StreamType: cannot be blank")
			},
		},
		"validation error - invalid values": {
			expectNoRequest: true,
			request: ListStreamsRequest{
				StreamType:  "siem",
				ObjectNames: namesExceedingLimit(),
				Limit:       MinListStreamsLimit - 1,
			},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListStreams, fmt.Sprintf("Limit: must be no less than %d\n", MinListStreamsLimit)+
					fmt.Sprintf("ObjectNames: the length must be no more than %d\n", MaxObjectNames)+
					"StreamType: value 'siem' is invalid. Must be: 'cdn'")
			},
		},
		"validation error - empty object name": {
			request:         ListStreamsRequest{StreamType: StreamTypeCDN, ObjectNames: []string{"example.com", ""}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListStreams, "ObjectNames: must not contain empty names")
			},
		},
		"validation error - comma in object name": {
			request:         ListStreamsRequest{StreamType: StreamTypeCDN, ObjectNames: []string{"one.example,two.example"}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListStreams, "ObjectNames: must not contain names with commas")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var requestCount atomic.Int32
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				if test.expectNoRequest {
					t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL)
					return
				}
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.ListStreams(context.Background(), test.request)
			if test.expectNoRequest {
				assert.Zero(t, requestCount.Load())
			} else {
				assert.Equal(t, int32(1), requestCount.Load())
			}
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestDs_CreateStream(t *testing.T) {
	t.Parallel()

	cdnBody := CreateStreamBody{
		StreamType:          StreamTypeCDN,
		Name:                "cdn-stream",
		SamplingPercentage:  100,
		NotificationEmails:  []string{"ops@example.com"},
		Fields:              map[string][]int64{"general": {1000}},
		Destination:         S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", Path: "ds", AccessKey: "access", SecretAccessKey: "secret"},
		Delivery:            &DeliveryConfiguration{Format: DeliveryFormatJSON, Compression: CompressionGzip, UploadIntervalSeconds: 30, UploadFilePrefix: new("ak"), UploadFileSuffix: new("ds")},
		EnableCompleteness:  new(true),
		SkipIPACLValidation: new(false),
		CollectMidgress:     new(false),
		Objects: []StreamObject{
			StreamObjectProperty{PropertyID: 123, IntegrationType: IntegrationTypeDSManaged},
			StreamObjectEnvironment{EnvironmentID: 9},
		},
	}
	cdnRequestBody := `
{
	"streamType": "cdn",
	"name": "cdn-stream",
	"samplingPercentage": 100,
	"notificationEmails": ["ops@example.com"],
	"fields": {"general": [1000]},
	"destination": {"destinationType": "S3", "displayName": "destination", "bucket": "logs", "region": "us-east-1", "path": "ds", "accessKey": "access", "secretAccessKey": "secret"},
	"delivery": {"format": "json", "compression": "gzip", "uploadIntervalSeconds": 30, "uploadFilePrefix": "ak", "uploadFileSuffix": "ds"},
	"enableCompleteness": true,
	"skipIpAclValidation": false,
	"collectMidgress": false,
	"objects": [
		{"objectType": "Property", "propertyId": 123, "integrationType": "DS_MANAGED"},
		{"objectType": "Environment", "environmentId": 9}
	]
}`

	tests := map[string]struct {
		request          CreateStreamRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedBody     string
		expectedResponse *CreateStreamResponse
		expectNoRequest  bool
		withError        func(*testing.T, error)
	}{
		"201 Created - CDN stream with all fields, activated": {
			request:          CreateStreamRequest{Activate: true, Body: cdnBody},
			responseStatus:   http.StatusCreated,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams?activate=true",
			expectedBody:     cdnRequestBody,
			expectedResponse: new(CreateStreamResponse(cdnStream(t))),
		},
		"201 Created - CDN stream with required fields only": {
			request:          CreateStreamRequest{Body: validCDNCreateStreamBody()},
			responseStatus:   http.StatusCreated,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams",
			expectedBody:     `{"streamType": "cdn", "name": "cdn-stream", "fields": {"general": [1000]}, "destination": {"destinationType": "S3", "displayName": "destination", "bucket": "logs", "region": "us-east-1", "accessKey": "access", "secretAccessKey": "secret"}, "objects": [{"objectType": "Property", "propertyId": 123}]}`,
			expectedResponse: new(CreateStreamResponse(cdnStream(t))),
		},
		"validation error - missing fields": {
			expectNoRequest: true,
			request: CreateStreamRequest{Body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Fields = nil
				return b
			}()},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrCreateStream, "Body: {\n\tFields: cannot be blank\n}")
			},
		},
		"validation error - only empty field groups": {
			expectNoRequest: true,
			request: CreateStreamRequest{Body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Fields = map[string][]int64{"general": {}}
				return b
			}()},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrCreateStream, "Body: {\n\tFields: must contain at least one field ID\n}")
			},
		},
		"400 - API validation error": {
			request:        CreateStreamRequest{Body: cdnBody},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams",
			expectedBody:   cdnRequestBody,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrCreateStream, badRequestError())
			},
		},
		"403 - forbidden": {
			request:        CreateStreamRequest{Body: cdnBody},
			responseStatus: http.StatusForbidden,
			responseBody:   forbiddenResponse,
			expectedPath:   "/datastream-config-api/v4/streams",
			expectedBody:   cdnRequestBody,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrCreateStream, forbiddenError())
				assert.ErrorIs(t, err, ErrForbidden)
			},
		},
		"unexpected 202 Accepted status": {
			request:        CreateStreamRequest{Body: validCDNCreateStreamBody()},
			responseStatus: http.StatusAccepted,
			responseBody:   `{"type": "accepted", "title": "Accepted"}`,
			expectedPath:   "/datastream-config-api/v4/streams",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrCreateStream, &Error{Type: "accepted", Title: "Accepted", Status: http.StatusAccepted})
			},
		},
		"validation error - empty body": {
			expectNoRequest: true,
			request:         CreateStreamRequest{},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrCreateStream, "Body: {\n"+
					"\tDestination: cannot be blank\n"+
					"\tFields: cannot be blank\n"+
					"\tName: cannot be blank\n"+
					"\tObjects: cannot be blank\n"+
					"\tStreamType: cannot be blank\n"+
					"}")
			},
		},
		"validation error - nested fields": {
			expectNoRequest: true,
			request: CreateStreamRequest{Body: CreateStreamBody{
				StreamType:  StreamTypeCDN,
				Name:        "s",
				Fields:      map[string][]int64{"general": {1000}},
				Destination: S3Destination{DisplayName: "destination", Bucket: "logs"},
				Objects:     []StreamObject{StreamObjectProperty{}},
			}},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrCreateStream, "Body: {\n"+
					"\tDestination: {\n"+
					"\t\tAccessKey: cannot be blank\n"+
					"\t\tRegion: cannot be blank\n"+
					"\t\tSecretAccessKey: cannot be blank\n"+
					"\t}\n"+
					"\tObjects[0]: {\n"+
					"\t\tPropertyID: cannot be blank\n"+
					"\t}\n"+
					"}")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var requestCount atomic.Int32
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				if test.expectNoRequest {
					t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL)
					return
				}
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				if test.expectedBody != "" {
					body, err := io.ReadAll(r.Body)
					if !assert.NoError(t, err) {
						return
					}
					assert.JSONEq(t, test.expectedBody, string(body))
				}
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.CreateStream(context.Background(), test.request)
			if test.expectNoRequest {
				assert.Zero(t, requestCount.Load())
			} else {
				assert.Equal(t, int32(1), requestCount.Load())
			}
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestCreateStreamBody_Validate(t *testing.T) {
	t.Parallel()

	s3 := S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"}
	fields := map[string][]int64{"general": {1000}}

	tests := map[string]struct {
		body      CreateStreamBody
		withError string
	}{
		"valid CDN body": {
			body: validCDNCreateStreamBody(),
		},
		"valid CDN body with environment object, delivery, and one latency profile": {
			body: CreateStreamBody{
				StreamType:          StreamTypeCDN,
				Name:                "s",
				Fields:              fields,
				Destination:         s3,
				Delivery:            &DeliveryConfiguration{Format: DeliveryFormatStructured, FieldDelimiter: FieldDelimiterSpace, UploadFileSuffix: new(strings.Repeat("a", MaxUploadFileSuffixLength))},
				EnableFasterLatency: new(true),
				EnableCompleteness:  new(false),
				CollectMidgress:     new(true),
				Objects:             []StreamObject{StreamObjectEnvironment{EnvironmentID: 9}},
			},
		},
		"valid CDN body with maximum number of objects": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Objects = make([]StreamObject, MaxCDNObjects)
				for i := range b.Objects {
					b.Objects[i] = StreamObjectProperty{PropertyID: int64(i + 1)}
				}
				return b
			}(),
		},
		"CDN body without objects, delivery format, and with both latency profiles": {
			body: CreateStreamBody{
				StreamType:          StreamTypeCDN,
				Name:                "s",
				Fields:              fields,
				Destination:         s3,
				Delivery:            &DeliveryConfiguration{UploadIntervalSeconds: 30},
				EnableFasterLatency: new(true),
				EnableCompleteness:  new(true),
			},
			withError: "Delivery: (Format: cannot be blank.); EnableFasterLatency: can't be enabled together with EnableCompleteness; Objects: cannot be blank.",
		},
		"CDN body without fields": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Fields = nil
				return b
			}(),
			withError: "Fields: cannot be blank.",
		},
		"CDN body with empty fields": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Fields = map[string][]int64{}
				return b
			}(),
			withError: "Fields: cannot be blank.",
		},
		"CDN body with only empty field groups": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Fields = map[string][]int64{"general": {}, "headers": nil}
				return b
			}(),
			withError: "Fields: must contain at least one field ID.",
		},
		"CDN body with an empty group next to selected fields": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Fields = map[string][]int64{"general": {1000}, "headers": {}}
				return b
			}(),
		},
		"CDN body with empty objects": {
			body:      CreateStreamBody{StreamType: StreamTypeCDN, Name: "s", Fields: fields, Destination: s3, Objects: []StreamObject{}},
			withError: "Objects: cannot be blank.",
		},
		"delivery values in uppercase, as V3 sends them": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Delivery = &DeliveryConfiguration{Format: "STRUCTURED", Compression: "GZIP", FieldDelimiter: "SPACE"}
				return b
			}(),
		},
		"delivery values in mixed case": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Delivery = &DeliveryConfiguration{Format: "Json", Compression: "None", FieldDelimiter: "Tab"}
				return b
			}(),
		},
		"invalid delivery values in uppercase keep their case in the error": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.Delivery = &DeliveryConfiguration{Format: "CSV", Compression: "ZIP", FieldDelimiter: "COMMA"}
				return b
			}(),
			withError: "Delivery: (Compression: value 'ZIP' is invalid. Must be one of: 'none' or 'gzip'; " +
				"FieldDelimiter: value 'COMMA' is invalid. Must be one of: 'space' or 'tab'; " +
				"Format: value 'CSV' is invalid. Must be one of: 'json' or 'structured'.).",
		},
		"invalid delivery configuration": {
			body: CreateStreamBody{
				StreamType:  StreamTypeCDN,
				Name:        "s",
				Fields:      fields,
				Destination: s3,
				Objects:     []StreamObject{StreamObjectProperty{PropertyID: 1}},
				Delivery: &DeliveryConfiguration{
					Format:                "csv",
					Compression:           "zip",
					UploadIntervalSeconds: MinUploadIntervalSeconds - 1,
					FieldDelimiter:        "comma",
					UploadFileSuffix:      new(strings.Repeat("a", MaxUploadFileSuffixLength+1)),
				},
			},
			withError: "Delivery: (Compression: value 'zip' is invalid. Must be one of: 'none' or 'gzip'; " +
				"FieldDelimiter: value 'comma' is invalid. Must be one of: 'space' or 'tab'; " +
				"Format: value 'csv' is invalid. Must be one of: 'json' or 'structured'; " +
				"UploadFileSuffix: the length must be no more than 10; " +
				fmt.Sprintf("UploadIntervalSeconds: must be no less than %d.).", MinUploadIntervalSeconds),
		},
		"invalid CDN objects": {
			body: CreateStreamBody{
				StreamType:  StreamTypeCDN,
				Name:        "s",
				Fields:      fields,
				Destination: s3,
				Objects: []StreamObject{
					StreamObjectProperty{IntegrationType: "PM_DEPENDENT"},
					StreamObjectEnvironment{},
					nil,
					(*StreamObjectProperty)(nil),
				},
			},
			withError: "Objects: (0: (IntegrationType: value 'PM_DEPENDENT' is invalid. Must be: 'DS_MANAGED'; PropertyID: cannot be blank.); " +
				"1: (EnvironmentID: cannot be blank.); " +
				"2: object must be a StreamObjectProperty or a StreamObjectEnvironment, got <nil>; " +
				"3: object must not be nil.).",
		},
		"sampling percentage at bounds": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.SamplingPercentage = MaxSamplingPercentage
				return b
			}(),
		},
		"sampling percentage above maximum": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.SamplingPercentage = MaxSamplingPercentage + 1
				return b
			}(),
			withError: "SamplingPercentage: must be no greater than 100.",
		},
		"sampling percentage below minimum": {
			body: func() CreateStreamBody {
				b := validCDNCreateStreamBody()
				b.SamplingPercentage = MinSamplingPercentage - 2
				return b
			}(),
			withError: "SamplingPercentage: must be no less than 1.",
		},
		"too many CDN objects": {
			body: CreateStreamBody{
				StreamType:  StreamTypeCDN,
				Name:        "s",
				Fields:      fields,
				Destination: s3,
				Objects:     make([]StreamObject, MaxCDNObjects+1),
			},
			withError: "Objects: the length must be no more than 1000.",
		},
		"invalid stream type": {
			body:      CreateStreamBody{StreamType: "siem", Name: "s", Fields: fields, Destination: s3},
			withError: "Objects: cannot be blank; StreamType: value 'siem' is invalid. Must be: 'cdn'.",
		},
		"invalid inline destination": {
			body:      CreateStreamBody{StreamType: StreamTypeCDN, Name: "s", Fields: fields, Destination: S3Destination{}, Objects: []StreamObject{StreamObjectProperty{PropertyID: 1}}},
			withError: "Destination: (AccessKey: cannot be blank; Bucket: cannot be blank; DisplayName: cannot be blank; Region: cannot be blank; SecretAccessKey: cannot be blank.).",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := test.body.Validate()
			if test.withError == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, test.withError)
		})
	}
}

func TestDs_GetStream(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          GetStreamRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *GetStreamResponse
		withError        func(*testing.T, error)
	}{
		"200 OK - latest version of CDN stream": {
			request:          GetStreamRequest{StreamID: 7050},
			responseStatus:   http.StatusOK,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams/7050",
			expectedResponse: new(GetStreamResponse(cdnStream(t))),
		},
		"200 OK - specific version, only required fields returned": {
			request:          GetStreamRequest{StreamID: 7052, Version: new(int64(2))},
			responseStatus:   http.StatusOK,
			responseBody:     minimalStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams/7052?version=2",
			expectedResponse: new(GetStreamResponse(minimalStream())),
		},
		"200 OK - null fields": {
			request:        GetStreamRequest{StreamID: 7052},
			responseStatus: http.StatusOK,
			responseBody: `{"id": 7052, "name": "min-stream", "streamType": "cdn", "destination": null, "delivery": null,
				"status": null, "createdAt": null, "notificationEmails": null, "objects": null}`,
			expectedPath:     "/datastream-config-api/v4/streams/7052",
			expectedResponse: new(GetStreamResponse(minimalStream())),
		},
		"malformed destination ID": {
			request:        GetStreamRequest{StreamID: 7052},
			responseStatus: http.StatusOK,
			responseBody:   `{"id": 7052, "destination": {"id": 5}}`,
			expectedPath:   "/datastream-config-api/v4/streams/7052",
			withError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrGetStream)
				assert.Contains(t, err.Error(), "destination id: expected a string, got float64")
			},
		},
		"malformed timestamp": {
			request:        GetStreamRequest{StreamID: 7052},
			responseStatus: http.StatusOK,
			responseBody:   `{"id": 7052, "createdAt": "04-11-2022 00:49:45 GMT"}`,
			expectedPath:   "/datastream-config-api/v4/streams/7052",
			withError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.ErrorIs(t, err, ErrGetStream)
				assert.Contains(t, err.Error(), "request failed")
			},
		},
		"404 - stream not found": {
			request:        GetStreamRequest{StreamID: 1},
			responseStatus: http.StatusNotFound,
			responseBody:   notFoundResponse,
			expectedPath:   "/datastream-config-api/v4/streams/1",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrGetStream, notFoundError())
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"validation error": {
			request: GetStreamRequest{Version: new(int64(0))},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrGetStream, "StreamID: cannot be blank\nVersion: cannot be blank")
			},
		},
		"validation error - version below minimum": {
			request: GetStreamRequest{StreamID: 1, Version: new(int64(MinStreamVersion - 2))},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrGetStream, fmt.Sprintf("Version: must be no less than %d", MinStreamVersion))
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.GetStream(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestDs_ReplaceStream(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          ReplaceStreamRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedBody     string
		expectedResponse *ReplaceStreamResponse
		expectNoRequest  bool
		withError        func(*testing.T, error)
	}{
		"200 OK - replace active stream": {
			request: ReplaceStreamRequest{StreamID: 7050, Activate: true, Body: ReplaceStreamBody{
				StreamType:  StreamTypeCDN,
				Name:        "cdn-stream",
				Destination: s3Destination(),
				Objects:     []StreamObject{StreamObjectProperty{PropertyID: 123}},
			}},
			responseStatus:   http.StatusOK,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams/7050?activate=true",
			expectedBody:     `{"streamType": "cdn", "name": "cdn-stream", "destination": ` + s3DestinationRequest + `, "objects": [{"objectType": "Property", "propertyId": 123}]}`,
			expectedResponse: new(ReplaceStreamResponse(cdnStream(t))),
		},
		"200 OK - replace CDN stream with delivery and fields": {
			request: ReplaceStreamRequest{StreamID: 7050, Body: ReplaceStreamBody{
				StreamType:  StreamTypeCDN,
				Name:        "cdn-stream",
				Fields:      map[string][]int64{"general": {1000}},
				Destination: S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"},
				Delivery:    &DeliveryConfiguration{Format: DeliveryFormatJSON, UploadIntervalSeconds: 60},
				Objects:     []StreamObject{StreamObjectProperty{PropertyID: 123}},
			}},
			responseStatus: http.StatusOK,
			responseBody:   cdnStreamResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			expectedBody: `{"streamType": "cdn", "name": "cdn-stream", "fields": {"general": [1000]},
				"destination": {"destinationType": "S3", "displayName": "destination", "bucket": "logs", "region": "us-east-1", "accessKey": "access", "secretAccessKey": "secret"},
				"delivery": {"format": "json", "uploadIntervalSeconds": 60}, "objects": [{"objectType": "Property", "propertyId": 123}]}`,
			expectedResponse: new(ReplaceStreamResponse(cdnStream(t))),
		},
		"200 OK - all replacement fields": {
			request: ReplaceStreamRequest{StreamID: 7050, Body: ReplaceStreamBody{
				StreamType:          StreamTypeCDN,
				Name:                "cdn-stream",
				SamplingPercentage:  50,
				NotificationEmails:  []string{"ops@example.com"},
				Fields:              map[string][]int64{"general": {1000, 1100}},
				Destination:         s3Destination(),
				Delivery:            &DeliveryConfiguration{Format: DeliveryFormatStructured, FieldDelimiter: FieldDelimiterTab},
				EnableCompleteness:  new(true),
				SkipIPACLValidation: new(true),
				CollectMidgress:     new(true),
				Objects:             []StreamObject{StreamObjectProperty{PropertyID: 123}},
			}},
			responseStatus: http.StatusOK,
			responseBody:   cdnStreamResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			expectedBody: `{"streamType": "cdn", "name": "cdn-stream", "samplingPercentage": 50,
				"notificationEmails": ["ops@example.com"], "fields": {"general": [1000, 1100]},
				"destination": ` + s3DestinationRequest + `,
				"delivery": {"format": "structured", "fieldDelimiter": "tab"},
				"enableCompleteness": true, "skipIpAclValidation": true, "collectMidgress": true,
				"objects": [{"objectType": "Property", "propertyId": 123}]}`,
			expectedResponse: new(ReplaceStreamResponse(cdnStream(t))),
		},
		"200 OK - empty collections and false pointers are sent": {
			request: ReplaceStreamRequest{StreamID: 7050, Activate: true, Body: ReplaceStreamBody{
				StreamType:          StreamTypeCDN,
				Name:                "cdn-stream",
				Destination:         s3Destination(),
				NotificationEmails:  []string{},
				Fields:              map[string][]int64{},
				Objects:             []StreamObject{},
				Delivery:            &DeliveryConfiguration{UploadFilePrefix: new(""), UploadFileSuffix: new("")},
				SkipIPACLValidation: new(false),
				CollectMidgress:     new(false),
			}},
			responseStatus: http.StatusOK,
			responseBody:   cdnStreamResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050?activate=true",
			expectedBody: `{"streamType": "cdn", "name": "cdn-stream", "destination": ` + s3DestinationRequest + `,
				"notificationEmails": [], "fields": {}, "objects": [], "delivery": {"uploadFilePrefix": "", "uploadFileSuffix": ""},
				"skipIpAclValidation": false, "collectMidgress": false}`,
			expectedResponse: new(ReplaceStreamResponse(cdnStream(t))),
		},
		"400 - explicit false latency flags are sent and the API rejects them": {
			request: ReplaceStreamRequest{StreamID: 7050, Body: ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "cdn-stream",
				Destination: s3Destination(), EnableFasterLatency: new(false), EnableCompleteness: new(false)}},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			expectedBody: `{"streamType": "cdn", "name": "cdn-stream", "destination": ` + s3DestinationRequest + `,
				"enableFasterLatency": false, "enableCompleteness": false}`,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrReplaceStream, badRequestError())
			},
		},
		"400 - active stream replaced without activate": {
			request:        ReplaceStreamRequest{StreamID: 7050, Body: ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "renamed", Destination: s3Destination()}},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			expectedBody:   `{"streamType": "cdn", "name": "renamed", "destination": ` + s3DestinationRequest + `}`,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrReplaceStream, badRequestError())
			},
		},
		"404 - stream not found": {
			request:        ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: s3Destination()}},
			responseStatus: http.StatusNotFound,
			responseBody:   notFoundResponse,
			expectedPath:   "/datastream-config-api/v4/streams/1",
			expectedBody:   `{"streamType": "cdn", "name": "s", "destination": ` + s3DestinationRequest + `}`,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrReplaceStream, notFoundError())
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"validation error - name and destination required, body rules applied": {
			request:         ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{StreamType: StreamTypeCDN, Objects: []StreamObject{StreamObjectProperty{}}}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n"+
					"\tDestination: cannot be blank\n"+
					"\tName: cannot be blank\n"+
					"\tObjects[0]: {\n\t\tPropertyID: cannot be blank\n\t}\n"+
					"}")
			},
		},
		"validation error - invalid destination reported once": {
			request:         ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: HTTPSDestination{}}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n\tDestination: {\n\t\tDisplayName: cannot be blank\n\t\tEndpoint: cannot be blank\n\t}\n}")
			},
		},
		"validation error - missing stream ID and type": {
			request:         ReplaceStreamRequest{Body: ReplaceStreamBody{Name: "s", Destination: s3Destination()}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n\tStreamType: cannot be blank\n}\nStreamID: cannot be blank")
			},
		},
		"validation error - sampling percentage above maximum": {
			expectNoRequest: true,
			request: ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{
				StreamType: StreamTypeCDN, Name: "s", Destination: s3Destination(), SamplingPercentage: MaxSamplingPercentage + 1,
			}},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n\tSamplingPercentage: must be no greater than 100\n}")
			},
		},
		"validation error - sampling percentage below minimum": {
			expectNoRequest: true,
			request: ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{
				StreamType: StreamTypeCDN, Name: "s", Destination: s3Destination(), SamplingPercentage: -1,
			}},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n\tSamplingPercentage: must be no less than 1\n}")
			},
		},
		"validation error - missing stream type": {
			expectNoRequest: true,
			request:         ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{Name: "renamed", Destination: s3Destination()}},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n\tStreamType: cannot be blank\n}")
			},
		},
		"validation error - delivery, latency, and destination": {
			expectNoRequest: true,
			request: ReplaceStreamRequest{StreamID: 1, Body: ReplaceStreamBody{
				StreamType: StreamTypeCDN, Name: "s",
				Destination:         DatadogDestination{DisplayName: "destination", Endpoint: "https://e"},
				Delivery:            &DeliveryConfiguration{FieldDelimiter: "pipe"},
				EnableFasterLatency: new(true),
				EnableCompleteness:  new(true),
			}},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrReplaceStream, "Body: {\n"+
					"\tDelivery: {\n\t\tFieldDelimiter: value 'pipe' is invalid. Must be one of: 'space' or 'tab'\n\t}\n"+
					"\tDestination: {\n\t\tAuthToken: cannot be blank\n\t}\n"+
					"\tEnableFasterLatency: can't be enabled together with EnableCompleteness\n}")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var requestCount atomic.Int32
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				if test.expectNoRequest {
					t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL)
					return
				}
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPut, r.Method)
				if test.expectedBody != "" {
					body, err := io.ReadAll(r.Body)
					if !assert.NoError(t, err) {
						return
					}
					assert.JSONEq(t, test.expectedBody, string(body))
				}
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.ReplaceStream(context.Background(), test.request)
			if test.expectNoRequest {
				assert.Zero(t, requestCount.Load())
			} else {
				assert.Equal(t, int32(1), requestCount.Load())
			}
			if test.withError != nil {
				test.withError(t, err)
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestDs_PatchStream(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          PatchStreamRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedBody     string
		expectedResponse *PatchStreamResponse
		expectNoRequest  bool
		withError        func(*testing.T, error)
	}{
		"200 OK - rename only": {
			request:          PatchStreamRequest{StreamID: 7050, Body: PatchStreamBody{StreamType: StreamTypeCDN, Name: "renamed"}},
			responseStatus:   http.StatusOK,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams/7050",
			expectedBody:     `{"streamType": "cdn", "name": "renamed"}`,
			expectedResponse: new(PatchStreamResponse(cdnStream(t))),
		},
		"200 OK - active stream kept active": {
			request:          PatchStreamRequest{StreamID: 7050, Activate: true, Body: PatchStreamBody{StreamType: StreamTypeCDN, Name: "renamed"}},
			responseStatus:   http.StatusOK,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams/7050?activate=true",
			expectedBody:     `{"streamType": "cdn", "name": "renamed"}`,
			expectedResponse: new(PatchStreamResponse(cdnStream(t))),
		},
		"200 OK - all patchable fields": {
			request: PatchStreamRequest{StreamID: 7050, Body: PatchStreamBody{
				StreamType:          StreamTypeCDN,
				Name:                "renamed",
				SamplingPercentage:  50,
				NotificationEmails:  []string{"ops@example.com"},
				Fields:              map[string][]int64{"general": {1000, 1100}},
				Destination:         S3Destination{DisplayName: "logs", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"},
				Delivery:            &DeliveryConfiguration{Format: DeliveryFormatStructured, FieldDelimiter: FieldDelimiterTab},
				SkipIPACLValidation: new(true),
				CollectMidgress:     new(true),
				Objects:             []StreamObject{StreamObjectProperty{PropertyID: 123}},
			}},
			responseStatus: http.StatusOK,
			responseBody:   cdnStreamResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			expectedBody: `{"streamType": "cdn", "name": "renamed", "samplingPercentage": 50,
				"notificationEmails": ["ops@example.com"], "fields": {"general": [1000, 1100]},
				"destination": {"destinationType": "S3", "displayName": "logs", "bucket": "logs", "region": "us-east-1", "accessKey": "access", "secretAccessKey": "secret"},
				"delivery": {"format": "structured", "fieldDelimiter": "tab"}, "skipIpAclValidation": true, "collectMidgress": true,
				"objects": [{"objectType": "Property", "propertyId": 123}]}`,
			expectedResponse: new(PatchStreamResponse(cdnStream(t))),
		},
		"200 OK - empty collections and false pointers are sent": {
			request: PatchStreamRequest{StreamID: 7050, Body: PatchStreamBody{
				StreamType:          StreamTypeCDN,
				NotificationEmails:  []string{},
				Fields:              map[string][]int64{},
				Objects:             []StreamObject{},
				SkipIPACLValidation: new(false),
				CollectMidgress:     new(false),
			}},
			responseStatus:   http.StatusOK,
			responseBody:     cdnStreamResponse,
			expectedPath:     "/datastream-config-api/v4/streams/7050",
			expectedBody:     `{"streamType": "cdn", "notificationEmails": [], "fields": {}, "objects": [], "skipIpAclValidation": false, "collectMidgress": false}`,
			expectedResponse: new(PatchStreamResponse(cdnStream(t))),
		},
		"400 - rejected by the API": {
			request:        PatchStreamRequest{StreamID: 7050, Body: PatchStreamBody{StreamType: StreamTypeCDN, Name: "renamed"}},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			expectedBody:   `{"streamType": "cdn", "name": "renamed"}`,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrPatchStream, badRequestError())
			},
		},
		"404 - stream not found": {
			request:        PatchStreamRequest{StreamID: 1, Body: PatchStreamBody{StreamType: StreamTypeCDN, Name: "s"}},
			responseStatus: http.StatusNotFound,
			responseBody:   notFoundResponse,
			expectedPath:   "/datastream-config-api/v4/streams/1",
			expectedBody:   `{"streamType": "cdn", "name": "s"}`,
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrPatchStream, notFoundError())
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"validation error - missing stream ID and type": {
			request:         PatchStreamRequest{Body: PatchStreamBody{Name: "s"}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrPatchStream, "Body: {\n\tStreamType: cannot be blank\n}\nStreamID: cannot be blank")
			},
		},
		"validation error - invalid environment object": {
			// The second object is invalid, so the error tells its index, and the PATCH isn't sent.
			request: PatchStreamRequest{StreamID: 1, Body: PatchStreamBody{
				StreamType: StreamTypeCDN,
				Objects:    []StreamObject{StreamObjectProperty{PropertyID: 1}, StreamObjectEnvironment{}},
			}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrPatchStream, "Body: {\n\tObjects[1]: {\n\t\tEnvironmentID: cannot be blank\n\t}\n}")
			},
		},
		"validation error - invalid destination": {
			request:         PatchStreamRequest{StreamID: 1, Body: PatchStreamBody{StreamType: StreamTypeCDN, Destination: HTTPSDestination{}}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrPatchStream, "Body: {\n\tDestination: {\n\t\tDisplayName: cannot be blank\n\t\tEndpoint: cannot be blank\n\t}\n}")
			},
		},
		"validation error - sampling percentage above maximum": {
			request:         PatchStreamRequest{StreamID: 1, Body: PatchStreamBody{StreamType: StreamTypeCDN, SamplingPercentage: MaxSamplingPercentage + 1}},
			expectNoRequest: true,
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrPatchStream, "Body: {\n\tSamplingPercentage: must be no greater than 100\n}")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var requestCount atomic.Int32
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				if test.expectNoRequest {
					t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL)
					return
				}
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodPatch, r.Method)
				body, err := io.ReadAll(r.Body)
				if !assert.NoError(t, err) {
					return
				}
				assert.JSONEq(t, test.expectedBody, string(body))
				w.WriteHeader(test.responseStatus)
				_, err = w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.PatchStream(context.Background(), test.request)
			if test.expectNoRequest {
				assert.Zero(t, requestCount.Load())
			} else {
				assert.Equal(t, int32(1), requestCount.Load())
			}
			if test.withError != nil {
				test.withError(t, err)
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestDs_DeleteStream(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request        DeleteStreamRequest
		responseStatus int
		responseBody   string
		expectedPath   string
		withError      func(*testing.T, error)
	}{
		"204 No Content": {
			request:        DeleteStreamRequest{StreamID: 7050},
			responseStatus: http.StatusNoContent,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
		},
		"400 - active stream": {
			request:        DeleteStreamRequest{StreamID: 7050},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrDeleteStream, badRequestError())
			},
		},
		"404 - stream not found": {
			request:        DeleteStreamRequest{StreamID: 1},
			responseStatus: http.StatusNotFound,
			responseBody:   notFoundResponse,
			expectedPath:   "/datastream-config-api/v4/streams/1",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrDeleteStream, notFoundError())
				assert.ErrorIs(t, err, ErrNotFound)
			},
		},
		"unexpected 200 OK status": {
			request:        DeleteStreamRequest{StreamID: 7050},
			responseStatus: http.StatusOK,
			responseBody:   `{}`,
			expectedPath:   "/datastream-config-api/v4/streams/7050",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrDeleteStream, &Error{Status: http.StatusOK})
			},
		},
		"validation error": {
			request: DeleteStreamRequest{},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrDeleteStream, "StreamID: cannot be blank")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodDelete, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			err := client.DeleteStream(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestDs_ListFields(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          ListFieldsRequest
		responseStatus   int
		responseBody     string
		expectedPath     string
		expectedResponse *ListFieldsResponse
		withError        func(*testing.T, error)
	}{
		"200 OK - filtered by product and type": {
			request:        ListFieldsRequest{StreamType: StreamTypeCDN, ProductID: "Download_Delivery", Type: "general"},
			responseStatus: http.StatusOK,
			responseBody: `
{
	"streamType": "cdn",
	"productId": "Download_Delivery",
	"data": [
		{
			"id": 1000,
			"name": "CP code",
			"jsonKey": "cp",
			"group": "general",
			"label": "CP code",
			"description": "Content provider code.",
			"type": "general",
			"supportedProducts": ["Download_Delivery"]
		},
		{"id": 1100}
	]
}`,
			expectedPath: "/datastream-config-api/v4/fields?productId=Download_Delivery&streamType=cdn&type=general",
			expectedResponse: &ListFieldsResponse{
				StreamType: new("cdn"),
				ProductID:  new("Download_Delivery"),
				Fields:     []Field{cdnStream(t).Fields[0], {ID: 1100}},
			},
		},
		"200 OK - a field that general and WebSocket logs share is listed once for each type": {
			request:        ListFieldsRequest{StreamType: StreamTypeCDN},
			responseStatus: http.StatusOK,
			responseBody: `
{
	"streamType": "cdn",
	"data": [
		{"id": 1000, "group": "general", "type": "General"},
		{"id": 1000, "group": "general", "type": "WebSocket"},
		{"id": 3000, "group": "general", "type": "websocket"}
	]
}`,
			expectedPath: "/datastream-config-api/v4/fields?streamType=cdn",
			expectedResponse: &ListFieldsResponse{
				StreamType: new("cdn"),
				Fields: []Field{
					{ID: 1000, Group: new("general"), Type: new("General")},
					{ID: 1000, Group: new("general"), Type: new("WebSocket")},
					{ID: 3000, Group: new("general"), Type: new("websocket")},
				},
			},
		},
		"200 OK - only the WebSocket fields": {
			request:        ListFieldsRequest{StreamType: StreamTypeCDN, Type: "websocket"},
			responseStatus: http.StatusOK,
			responseBody:   `{"streamType": "cdn", "data": [{"id": 1000, "group": "general", "type": "WebSocket"}]}`,
			expectedPath:   "/datastream-config-api/v4/fields?streamType=cdn&type=websocket",
			expectedResponse: &ListFieldsResponse{
				StreamType: new("cdn"),
				Fields:     []Field{{ID: 1000, Group: new("general"), Type: new("WebSocket")}},
			},
		},
		"200 OK - all fields of a stream type": {
			request:          ListFieldsRequest{StreamType: StreamTypeCDN},
			responseStatus:   http.StatusOK,
			responseBody:     `{"streamType": "cdn", "data": []}`,
			expectedPath:     "/datastream-config-api/v4/fields?streamType=cdn",
			expectedResponse: &ListFieldsResponse{StreamType: new("cdn"), Fields: []Field{}},
		},
		"400 - API validation error": {
			request:        ListFieldsRequest{StreamType: StreamTypeCDN},
			responseStatus: http.StatusBadRequest,
			responseBody:   badRequestResponse,
			expectedPath:   "/datastream-config-api/v4/fields?streamType=cdn",
			withError: func(t *testing.T, err error) {
				assertAPIError(t, err, ErrListFields, badRequestError())
			},
		},
		"validation error": {
			request: ListFieldsRequest{},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListFields, "StreamType: cannot be blank")
			},
		},
		"validation error - invalid stream type": {
			request: ListFieldsRequest{StreamType: "CDN"},
			withError: func(t *testing.T, err error) {
				assertValidationError(t, err, ErrListFields, "StreamType: value 'CDN' is invalid. Must be: 'cdn'")
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, test.expectedPath, r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(test.responseStatus)
				_, err := w.Write([]byte(test.responseBody))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()
			client := mockAPIClient(t, mockServer)
			result, err := client.ListFields(context.Background(), test.request)
			if test.withError != nil {
				test.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestStreamBody_JSONOptionalFields(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		body     any
		expected string
	}{
		"create - zero values of optional fields are omitted": {
			body:     CreateStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"}},
			expected: `{"streamType": "cdn", "name": "s", "destination": {"destinationType": "HTTPS", "displayName": "destination", "endpoint": "https://e", "compressLogs": false}}`,
		},
		"create - false booleans and empty strings behind pointers are sent": {
			body: CreateStreamBody{
				StreamType:          StreamTypeCDN,
				Name:                "s",
				Destination:         HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"},
				Delivery:            &DeliveryConfiguration{Format: DeliveryFormatJSON, UploadFilePrefix: new(""), UploadFileSuffix: new("")},
				EnableFasterLatency: new(false),
				EnableCompleteness:  new(false),
				SkipIPACLValidation: new(false),
				CollectMidgress:     new(false),
			},
			expected: `{"streamType": "cdn", "name": "s", "destination": {"destinationType": "HTTPS", "displayName": "destination", "endpoint": "https://e", "compressLogs": false},
				"delivery": {"format": "json", "uploadFilePrefix": "", "uploadFileSuffix": ""},
				"enableFasterLatency": false, "enableCompleteness": false, "skipIpAclValidation": false, "collectMidgress": false}`,
		},
		"create - empty collections are omitted": {
			body:     CreateStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"}, NotificationEmails: []string{}, Fields: map[string][]int64{}, Objects: []StreamObject{}},
			expected: `{"streamType": "cdn", "name": "s", "destination": {"destinationType": "HTTPS", "displayName": "destination", "endpoint": "https://e", "compressLogs": false}}`,
		},
		"replace - nil collections are omitted": {
			body:     ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"}},
			expected: `{"streamType": "cdn", "name": "s", "destination": {"destinationType": "HTTPS", "displayName": "destination", "endpoint": "https://e", "compressLogs": false}}`,
		},
		"replace - empty collections are sent to clear values": {
			body:     ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"}, NotificationEmails: []string{}, Fields: map[string][]int64{}, Objects: []StreamObject{}},
			expected: `{"streamType": "cdn", "name": "s", "destination": {"destinationType": "HTTPS", "displayName": "destination", "endpoint": "https://e", "compressLogs": false}, "notificationEmails": [], "fields": {}, "objects": []}`,
		},
		"replace - empty field group is sent": {
			body:     ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"}, Fields: map[string][]int64{"general": {}}},
			expected: `{"streamType": "cdn", "name": "s", "destination": {"destinationType": "HTTPS", "displayName": "destination", "endpoint": "https://e", "compressLogs": false}, "fields": {"general": []}}`,
		},
		"objects - only the fields of the object are sent": {
			body: []StreamObject{
				StreamObjectProperty{PropertyID: 1},
				StreamObjectEnvironment{EnvironmentID: 2},
			},
			expected: `[{"objectType": "Property", "propertyId": 1}, {"objectType": "Environment", "environmentId": 2}]`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(requestJSON(t, test.body))
			require.NoError(t, err)
			assert.JSONEq(t, test.expected, string(data))
		})
	}
}

func TestStream_JSONOptionalFields(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response string
		expected Stream
	}{
		"missing optional fields are nil": {
			response: `{"id": 1, "name": "s", "streamType": "cdn"}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn"},
		},
		"null optional fields are nil": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "enableFasterLatency": null, "fields": null}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn"},
		},
		"zero, false, and empty values are kept": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "samplingPercentage": 0,
				"enableFasterLatency": false, "collectMidgress": false, "notificationEmails": [], "fields": [], "objects": [],
				"delivery": {"uploadFilePrefix": "", "uploadIntervalSeconds": 0}}`,
			expected: Stream{
				ID:                  1,
				Name:                "s",
				StreamType:          "cdn",
				SamplingPercentage:  new(int64(0)),
				EnableFasterLatency: new(false),
				CollectMidgress:     new(false),
				NotificationEmails:  []string{},
				Fields:              []Field{},
				Objects:             []StreamObjectDetails{},
				Delivery:            &DeliveryDetails{UploadFilePrefix: new(""), UploadIntervalSeconds: new(int64(0))},
			},
		},
		"inline destination without ID": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "destination": {"destinationType": "HTTPS", "endpoint": "https://e", "compressLogs": true}}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn", Destination: &StreamDestinationDetails{
				Details: map[string]any{"destinationType": "HTTPS", "endpoint": "https://e", "compressLogs": true},
			}},
		},
		"saved destination with ID only": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "destination": {"id": "dst-1"}}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn", Destination: &StreamDestinationDetails{ID: new("dst-1"), Details: map[string]any{}}},
		},
		"saved destination with null ID": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "destination": {"id": null, "destinationType": "S3"}}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn", Destination: &StreamDestinationDetails{Details: map[string]any{"destinationType": "S3"}}},
		},
		"empty destination": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "destination": {}}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn", Destination: &StreamDestinationDetails{Details: map[string]any{}}},
		},
		"unknown fields are ignored": {
			response: `{"id": 1, "name": "s", "streamType": "cdn", "version": 2, "changeNotes": "n", "futureField": true}`,
			expected: Stream{ID: 1, Name: "s", StreamType: "cdn"},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var stream Stream
			require.NoError(t, json.Unmarshal([]byte(test.response), &stream))
			assert.Equal(t, test.expected, stream)
		})
	}
}

func TestStreamDestinationDetails_UnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input     string
		withError string
	}{
		"not an object": {input: `"dst-1"`, withError: "json: cannot unmarshal string into Go value of type map[string]interface {}"},
		"numeric ID":    {input: `{"id": 1}`, withError: "destination id: expected a string, got float64"},
		"trailing data": {input: `{"id": "dst-1"} {}`, withError: "destination: unexpected data after the JSON object"},
		"invalid JSON":  {input: `{"id": `, withError: "unexpected EOF"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Call UnmarshalJSON directly: json.Unmarshal rejects invalid JSON and trailing data before calling it.
			var details StreamDestinationDetails
			assert.EqualError(t, details.UnmarshalJSON([]byte(test.input)), test.withError)
		})
	}
}

func TestStreamOptionalFields_ConcurrentMarshal(t *testing.T) {
	t.Parallel()
	body := ReplaceStreamBody{
		StreamType:         StreamTypeCDN,
		Name:               "s",
		NotificationEmails: []string{},
		Destination:        S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"},
		Delivery:           &DeliveryConfiguration{Format: DeliveryFormatJSON},
	}

	const workers = 32
	errCh := make(chan error, workers)
	for range workers {
		go func() {
			data, err := json.Marshal(body.requestBody())
			if err != nil {
				errCh <- err
				return
			}
			s := string(data)
			if !strings.Contains(s, `"notificationEmails":[]`) || !strings.Contains(s, `"destinationType":"S3"`) || strings.Contains(s, "fields") {
				errCh <- errors.New("unexpected body: " + s)
				return
			}
			errCh <- nil
		}()
	}
	timeout := time.After(10 * time.Second)
	for range workers {
		select {
		case err := <-errCh:
			require.NoError(t, err)
		case <-timeout:
			t.Fatal("timed out waiting for the concurrent marshal workers")
		}
	}
}

// namesAtLimit returns as many object names as ListStreams accepts.
func namesAtLimit() []string {
	names := make([]string, MaxObjectNames)
	for i := range names {
		names[i] = fmt.Sprintf("object-%d", i)
	}
	return names
}

// namesExceedingLimit returns one more object name than ListStreams accepts.
func namesExceedingLimit() []string {
	names := make([]string, MaxObjectNames+1)
	for i := range names {
		names[i] = fmt.Sprintf("object-%d", i)
	}
	return names
}

func TestNoEmptyNames(t *testing.T) {
	t.Parallel()

	assert.NoError(t, validateObjectNames([]string{"a", "b"}))
	assert.ErrorContains(t, validateObjectNames([]string{"a", ""}), "must not contain empty names")
	assert.ErrorContains(t, validateObjectNames([]string{"a", "b,c"}), "must not contain names with commas")
	assert.ErrorContains(t, validateObjectNames("a"), "expected a list of names")
}

func TestValidateCDNObject_Pointers(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		object    StreamObject
		wantError string
	}{
		"property value":                 {object: StreamObjectProperty{PropertyID: 1}},
		"property pointer":               {object: &StreamObjectProperty{PropertyID: 1}},
		"environment value":              {object: StreamObjectEnvironment{EnvironmentID: 1}},
		"environment pointer":            {object: &StreamObjectEnvironment{EnvironmentID: 1}},
		"property pointer without ID":    {object: &StreamObjectProperty{}, wantError: "PropertyID: cannot be blank"},
		"environment pointer without ID": {object: &StreamObjectEnvironment{}, wantError: "EnvironmentID: cannot be blank"},
		"nil property pointer":           {object: (*StreamObjectProperty)(nil), wantError: "object must not be nil"},
		"nil environment pointer":        {object: (*StreamObjectEnvironment)(nil), wantError: "object must not be nil"},
		"nil object":                     {object: nil, wantError: "object must be a StreamObjectProperty or a StreamObjectEnvironment"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := validateCDNObject(test.object)
			if test.wantError == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, test.wantError)
		})
	}
}

func TestStreamObjects_Validate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		object    interface{ Validate() error }
		wantError string
	}{
		"property": {
			object: StreamObjectProperty{PropertyID: 1},
		},
		"property with DS managed": {
			object: StreamObjectProperty{PropertyID: 1, IntegrationType: IntegrationTypeDSManaged},
		},
		"property without ID": {
			object:    StreamObjectProperty{},
			wantError: "PropertyID: cannot be blank",
		},
		"property with unsupported integration type": {
			object:    StreamObjectProperty{PropertyID: 1, IntegrationType: "OTHER"},
			wantError: "IntegrationType: value 'OTHER' is invalid",
		},
		"environment": {
			object: StreamObjectEnvironment{EnvironmentID: 1},
		},
		"environment without ID": {
			object:    StreamObjectEnvironment{},
			wantError: "EnvironmentID: cannot be blank",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := test.object.Validate()
			// A stream body applies the same rules to its objects.
			assert.Equal(t, err, validateCDNObject(test.object))
			if test.wantError == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, test.wantError)
		})
	}
}

func TestStreamObjects_JSON(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(withObjectTypes([]StreamObject{&StreamObjectProperty{PropertyID: 1}, &StreamObjectEnvironment{EnvironmentID: 2}}))
	require.NoError(t, err)
	assert.JSONEq(t, `[{"objectType":"Property","propertyId":1},{"objectType":"Environment","environmentId":2}]`, string(data))
}

// selfTypedDestination is a destination outside this package that encodes its own destinationType, in lower case.
type selfTypedDestination struct{}

func (selfTypedDestination) Validate() error                  { return nil }
func (selfTypedDestination) DestinationType() DestinationType { return DestinationTypeS3 }
func (selfTypedDestination) MarshalJSON() ([]byte, error) {
	return []byte(`{"destinationType": "s3", "bucket": "b"}`), nil
}

// requestJSON returns a request body, or a list of objects, in the form that the methods send.
func requestJSON(t *testing.T, body any) any {
	t.Helper()
	switch b := body.(type) {
	case CreateStreamBody:
		return b.requestBody()
	case ReplaceStreamBody:
		return b.requestBody()
	case PatchStreamBody:
		return b.requestBody()
	case []StreamObject:
		return withObjectTypes(b)
	default:
		require.Failf(t, "unsupported body", "%T", body)
		return nil
	}
}

// TestRequestTypes_Embedding checks that a struct that embeds a destination or an object keeps its own fields in
// JSON, because only the request bodies add the destinationType and the objectType.
func TestRequestTypes_Embedding(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value    any
		expected string
	}{
		"destination": {
			value: struct {
				S3Destination
				Note string `json:"note"`
			}{S3Destination: S3Destination{DisplayName: "d", AccessKey: "a", Bucket: "b", Region: "r", SecretAccessKey: "s"}, Note: "kept"},
			expected: `{"displayName": "d", "accessKey": "a", "bucket": "b", "region": "r", "secretAccessKey": "s", "note": "kept"}`,
		},
		"property": {
			value: struct {
				StreamObjectProperty
				Note string `json:"note"`
			}{StreamObjectProperty: StreamObjectProperty{PropertyID: 1}, Note: "kept"},
			expected: `{"propertyId": 1, "note": "kept"}`,
		},
		"environment": {
			value: struct {
				StreamObjectEnvironment
				Note string `json:"note"`
			}{StreamObjectEnvironment: StreamObjectEnvironment{EnvironmentID: 2}, Note: "kept"},
			expected: `{"environmentId": 2, "note": "kept"}`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(test.value)
			require.NoError(t, err)
			assert.JSONEq(t, test.expected, string(data))
		})
	}
}

func TestRequestBody_Types(t *testing.T) {
	t.Parallel()

	t.Run("the destination and the objects get their types", func(t *testing.T) {
		t.Parallel()
		body := CreateStreamBody{
			StreamType:  StreamTypeCDN,
			Name:        "s",
			Destination: &S3Destination{DisplayName: "d", AccessKey: "a", Bucket: "b", Region: "r", SecretAccessKey: "s"},
			Fields:      map[string][]int64{"general": {1000}},
			Objects:     []StreamObject{StreamObjectProperty{PropertyID: 1}, &StreamObjectEnvironment{EnvironmentID: 2}},
		}
		data, err := json.Marshal(body.requestBody())
		require.NoError(t, err)
		assert.JSONEq(t, `{"streamType": "cdn", "name": "s", "fields": {"general": [1000]},
			"destination": {"destinationType": "S3", "displayName": "d", "accessKey": "a", "bucket": "b", "region": "r", "secretAccessKey": "s"},
			"objects": [{"objectType": "Property", "propertyId": 1}, {"objectType": "Environment", "environmentId": 2}]}`, string(data))
		assert.Equal(t, StreamObjectProperty{PropertyID: 1}, body.Objects[0], "the caller's body is not changed")
	})

	t.Run("an omitted destination and omitted objects stay omitted", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(PatchStreamBody{StreamType: StreamTypeCDN}.requestBody())
		require.NoError(t, err)
		assert.JSONEq(t, `{"streamType": "cdn"}`, string(data))
	})

	t.Run("empty objects are still sent to remove all objects", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(PatchStreamBody{StreamType: StreamTypeCDN, Objects: []StreamObject{}}.requestBody())
		require.NoError(t, err)
		assert.JSONEq(t, `{"streamType": "cdn", "objects": []}`, string(data))
	})

	t.Run("nil pointers are encoded as null", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(PatchStreamBody{StreamType: StreamTypeCDN, Destination: (*S3Destination)(nil),
			Objects: []StreamObject{(*StreamObjectProperty)(nil)}}.requestBody())
		require.NoError(t, err)
		assert.JSONEq(t, `{"streamType": "cdn", "destination": null, "objects": [null]}`, string(data))
	})

	t.Run("a destination that encodes its own type sends it once", func(t *testing.T) {
		t.Parallel()
		data, err := json.Marshal(withType(selfTypedDestination{}))
		require.NoError(t, err)
		assert.Equal(t, 1, strings.Count(string(data), `"destinationType"`))
		assert.JSONEq(t, `{"destinationType": "S3", "bucket": "b"}`, string(data))
	})

	t.Run("wrapping is idempotent", func(t *testing.T) {
		t.Parallel()
		body := CreateStreamBody{Destination: S3Destination{DisplayName: "d"}, Objects: []StreamObject{StreamObjectProperty{PropertyID: 1}}}
		once := body.requestBody()
		assert.Equal(t, once, once.requestBody())
	})
}

func TestStreamDestinationDetails_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	const flattened = `{"id":"saved-1","destinationType":"S3","bucket":"logs"}`
	var destination StreamDestinationDetails
	require.NoError(t, json.Unmarshal([]byte(flattened), &destination))
	require.NotNil(t, destination.ID)
	assert.Equal(t, "saved-1", *destination.ID)

	data, err := json.Marshal(destination)
	require.NoError(t, err)
	assert.JSONEq(t, flattened, string(data))

	inline := StreamDestinationDetails{Details: map[string]any{"destinationType": "S3", "id": "ignored"}}
	data, err = json.Marshal(inline)
	require.NoError(t, err)
	assert.JSONEq(t, `{"destinationType":"S3"}`, string(data))
}

func TestDestinations_CustomHeaderValidation(t *testing.T) {
	t.Parallel()

	destinations := map[string]func(name, value string) Destination{
		"Splunk": func(n, v string) Destination {
			return SplunkDestination{DisplayName: "d", Endpoint: "https://e", EventCollectorToken: "t", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"SumoLogic": func(n, v string) Destination {
			return SumoLogicDestination{DisplayName: "d", Endpoint: "https://e", CollectorCode: "c", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"Loggly": func(n, v string) Destination {
			return LogglyDestination{DisplayName: "d", Endpoint: "https://e", AuthToken: "t", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"NewRelic": func(n, v string) Destination {
			return NewRelicDestination{DisplayName: "d", Endpoint: "https://e", AuthToken: "t", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"Elasticsearch": func(n, v string) Destination {
			return ElasticsearchDestination{DisplayName: "d", Endpoint: "https://e", IndexName: "i", UserName: "u", Password: "p", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"Dynatrace": func(n, v string) Destination {
			return DynatraceDestination{DisplayName: "d", Endpoint: "https://e", AuthToken: "t", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"TrafficPeak": func(n, v string) Destination {
			return TrafficPeakDestination{DisplayName: "d", Endpoint: "https://e", AuthenticationType: AuthenticationTypeBasic, UserName: "u", Password: "p", CustomHeaderName: n, CustomHeaderValue: v}
		},
		"HTTPS": func(n, v string) Destination {
			return HTTPSDestination{DisplayName: "d", Endpoint: "https://e", AuthenticationType: AuthenticationTypeNone, CustomHeaderName: n, CustomHeaderValue: v}
		},
	}
	for name, newDestination := range destinations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, newDestination("", "").Validate(), "valid without a header")
			require.NoError(t, newDestination("X-Header_1", "value").Validate(), "valid with a header")
			assert.ErrorContains(t, newDestination("X-Header", "").Validate(), "CustomHeaderValue: cannot be blank")
			assert.ErrorContains(t, newDestination("", "value").Validate(), "CustomHeaderName: cannot be blank")
			assert.ErrorContains(t, newDestination("bad header!", "value").Validate(), "CustomHeaderName")
		})
	}
}

func TestRequireFieldID(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value     any
		wantError bool
	}{
		"nil map is left to Required":      {value: map[string][]int64(nil)},
		"empty map is left to Required":    {value: map[string][]int64{}},
		"one field":                        {value: map[string][]int64{"general": {1000}}},
		"fields in several groups":         {value: map[string][]int64{"general": {1000}, "headers": {2000, 2001}}},
		"empty group next to a field":      {value: map[string][]int64{"general": {}, "headers": {2000}}},
		"one empty group":                  {value: map[string][]int64{"general": {}}, wantError: true},
		"one nil group":                    {value: map[string][]int64{"general": nil}, wantError: true},
		"only empty and nil groups":        {value: map[string][]int64{"general": {}, "headers": nil}, wantError: true},
		"another type is left to Validate": {value: "not a map"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := requireFieldID(test.value)
			if !test.wantError {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, "must contain at least one field ID")
		})
	}
}

// TestFieldIDRequiredOnlyOnCreate checks that only CreateStream requires a field ID. ReplaceStream and PatchStream send
// the fields they're given, including empty groups.
func TestFieldIDRequiredOnlyOnCreate(t *testing.T) {
	t.Parallel()

	emptyGroup := map[string][]int64{"general": {}}
	destination := HTTPSDestination{DisplayName: "destination", Endpoint: "https://e"}

	create := validCDNCreateStreamBody()
	create.Fields = emptyGroup
	assert.ErrorContains(t, create.Validate(), "Fields: must contain at least one field ID")

	assert.NoError(t, ReplaceStreamBody{StreamType: StreamTypeCDN, Name: "s", Destination: destination, Fields: emptyGroup}.Validate())
	assert.NoError(t, PatchStreamBody{StreamType: StreamTypeCDN, Fields: emptyGroup}.Validate())
}

// requestFieldsFromStream builds the Fields map of a request from the fields of a stream, following the
// [Field.Group] documentation: a WebSocket field goes under the `websocket` key and any other field under its Group.
func requestFieldsFromStream(fields []Field) map[string][]int64 {
	result := map[string][]int64{}
	for _, field := range fields {
		key := ""
		if field.Group != nil {
			key = *field.Group
		}
		if field.Type != nil && strings.EqualFold(*field.Type, "websocket") {
			key = "websocket"
		}
		result[key] = append(result[key], field.ID)
	}
	return result
}

// TestDs_SharedWebSocketFieldRoundTrip checks that a full replacement built from GetStream keeps the WebSocket
// selection of a field that general and WebSocket logs share. The API returns such a field twice with the same
// catalog group, so only its Type tells the WebSocket copy apart.
func TestDs_SharedWebSocketFieldRoundTrip(t *testing.T) {
	t.Parallel()
	const streamResponse = `{
		"id": 7050,
		"name": "cdn-stream",
		"streamType": "cdn",
		"fields": [
			{"id": 1000, "group": "general", "type": "General"},
			{"id": 1000, "group": "general", "type": "WebSocket"},
			{"id": 3000, "group": "WebSocket", "type": "WebSocket"}
		],
		"objects": [{"objectType": "Property", "propertyId": 123}]
	}`

	var replaceBody []byte
	mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/datastream-config-api/v4/streams/7050", r.URL.Path)
		if r.Method == http.MethodPut {
			var err error
			replaceBody, err = io.ReadAll(r.Body)
			assert.NoError(t, err)
		}
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(streamResponse))
		assert.NoError(t, err)
	}))
	defer mockServer.Close()
	client := mockAPIClient(t, mockServer)

	got, err := client.GetStream(context.Background(), GetStreamRequest{StreamID: 7050})
	require.NoError(t, err)
	require.Len(t, got.Fields, 3, "the shared field is returned once for each type")

	fields := requestFieldsFromStream(got.Fields)
	assert.Equal(t, map[string][]int64{"general": {1000}, "websocket": {1000, 3000}}, fields)

	_, err = client.ReplaceStream(context.Background(), ReplaceStreamRequest{StreamID: 7050, Body: ReplaceStreamBody{
		StreamType:  StreamTypeCDN,
		Name:        got.Name,
		Fields:      fields,
		Destination: S3Destination{DisplayName: "destination", Bucket: "logs", Region: "us-east-1", AccessKey: "access", SecretAccessKey: "secret"},
		Objects:     []StreamObject{StreamObjectProperty{PropertyID: 123}},
	}})
	require.NoError(t, err)
	// Close waits for the handlers to return, so replaceBody is safe to read.
	mockServer.Close()

	var sent struct {
		Fields map[string][]int64 `json:"fields"`
	}
	require.NoError(t, json.Unmarshal(replaceBody, &sent))
	assert.Equal(t, []int64{1000}, sent.Fields["general"], "the general selection of the shared field")
	assert.Equal(t, []int64{1000, 3000}, sent.Fields["websocket"], "the WebSocket selection, including the shared field")
}
