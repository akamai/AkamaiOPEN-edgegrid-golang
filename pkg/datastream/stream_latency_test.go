package datastream

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// latencyProfileValidationCases are the latency profile flags of a stream configuration, and the validation error
// that each one gets for a CDN stream.
var latencyProfileValidationCases = map[string]struct {
	faster, completeness *bool
	withError            string
}{
	"no latency profile":           {},
	"faster latency profile":       {faster: ptr.To(true)},
	"completeness latency profile": {completeness: ptr.To(true)},
	"faster latency set to false": {
		faster:    ptr.To(false),
		withError: "StreamConfiguration.EnableFasterLatency: must be true when set; omit it instead",
	},
	"completeness set to false": {
		completeness: ptr.To(false),
		withError:    "StreamConfiguration.EnableCompleteness: must be true when set; omit it instead",
	},
	"both latency profiles": {
		faster:       ptr.To(true),
		completeness: ptr.To(true),
		withError:    "StreamConfiguration.EnableFasterLatency: can't be enabled together with EnableCompleteness",
	},
	"both latency profiles set to false": {
		faster:       ptr.To(false),
		completeness: ptr.To(false),
		withError:    "StreamConfiguration.EnableFasterLatency: must be true when set; omit it instead",
	},
	"faster latency set to true and completeness to false": {
		faster:       ptr.To(true),
		completeness: ptr.To(false),
		withError:    "StreamConfiguration.EnableCompleteness: must be true when set; omit it instead",
	},
}

func TestCreateStreamRequest_Validate_LatencyProfile(t *testing.T) {
	t.Parallel()

	for name, test := range latencyProfileValidationCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validCDNCreateStreamRequest()
			req.StreamConfiguration.EnableFasterLatency = test.faster
			req.StreamConfiguration.EnableCompleteness = test.completeness
			err := prepareAndValidateCreateStreamRequest(req)
			if test.withError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.withError)
		})
	}
}

func TestUpdateStreamRequest_Validate_LatencyProfile(t *testing.T) {
	t.Parallel()

	for name, test := range latencyProfileValidationCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validCDNUpdateStreamRequest()
			req.StreamConfiguration.EnableFasterLatency = test.faster
			req.StreamConfiguration.EnableCompleteness = test.completeness
			err := prepareAndValidateUpdateStreamRequest(req)
			if test.withError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.withError)
		})
	}
	t.Run("non-CDN stream rejects a latency profile", func(t *testing.T) {
		t.Parallel()
		req := validCDNUpdateStreamRequest()
		req.LogType = LogTypeAppSec
		req.StreamConfiguration.DatasetFields = nil
		req.StreamConfiguration.AppSecConfigs = []AppSecConfigID{{AppSecID: 1}}
		req.StreamConfiguration.EnableFasterLatency = ptr.To(true)
		err := prepareAndValidateUpdateStreamRequest(req)
		require.ErrorContains(t, err, "StreamConfiguration.EnableFasterLatency: is supported only for CDN streams")
	})
}

func TestCreateStreamRequest_Validate_LatencyProfileOnlyForCDN(t *testing.T) {
	t.Parallel()

	for name, set := range map[string]func(*StreamConfiguration){
		"faster latency": func(c *StreamConfiguration) { c.EnableFasterLatency = ptr.To(true) },
		"completeness":   func(c *StreamConfiguration) { c.EnableCompleteness = ptr.To(true) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validAppSecCreateStreamRequest()
			set(&req.StreamConfiguration)
			err := prepareAndValidateCreateStreamRequest(req)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "is supported only for CDN streams")
		})
	}

	t.Run("no latency profile", func(t *testing.T) {
		t.Parallel()
		require.NoError(t, prepareAndValidateCreateStreamRequest(validAppSecCreateStreamRequest()))
	})

	// a log type that isn't CDN, including a missing or unknown one, never accepts a profile.
	for name, logType := range map[string]LogType{
		"missing log type": "",
		"unknown log type": "UNKNOWN",
		"lower-case cdn":   "cdn",
		"EDGEWORKERS":      LogTypeEdgeWorkers,
		"ANSWERX":          LogTypeAnswerX,
		"EDNS":             LogTypeEDNS,
		"GTM":              LogTypeGTM,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validCDNCreateStreamRequest()
			req.LogType = logType
			req.StreamConfiguration.EnableFasterLatency = ptr.To(true)
			err := req.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "StreamConfiguration.EnableFasterLatency: is supported only for CDN streams")
		})
	}
}

// TestValidate_LatencyProfileDoesntChangeOtherLogTypes checks that the requests without a profile validate as before,
// for every log type.
func TestValidate_LatencyProfileDoesntChangeOtherLogTypes(t *testing.T) {
	t.Parallel()

	require.NoError(t, prepareAndValidateCreateStreamRequest(validCDNCreateStreamRequest()))
	require.NoError(t, prepareAndValidateUpdateStreamRequest(validCDNUpdateStreamRequest()))
	require.NoError(t, prepareAndValidateCreateStreamRequest(validAppSecCreateStreamRequest()))
}

func TestStreamConfiguration_JSONLatencyProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		faster, completeness *bool
		expected             map[string]any
	}{
		"omitted when not set": {expected: map[string]any{}},
		"faster latency":       {faster: ptr.To(true), expected: map[string]any{"enableFasterLatency": true}},
		"completeness":         {completeness: ptr.To(true), expected: map[string]any{"enableCompleteness": true}},
		"false is sent when set": {
			faster:   ptr.To(false),
			expected: map[string]any{"enableFasterLatency": false},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			config := validCDNCreateStreamRequest().StreamConfiguration
			config.EnableFasterLatency = test.faster
			config.EnableCompleteness = test.completeness
			body, err := json.Marshal(config)
			require.NoError(t, err)
			var got map[string]any
			require.NoError(t, json.Unmarshal(body, &got))
			for _, key := range []string{"enableFasterLatency", "enableCompleteness"} {
				want, ok := test.expected[key]
				if !ok {
					assert.NotContains(t, got, key)
					continue
				}
				assert.Equal(t, want, got[key], key)
			}
		})
	}
}

func TestDetailedStreamVersion_JSONLatencyProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		body                 string
		faster, completeness *bool
	}{
		"faster latency":   {body: `{"enableFasterLatency": true}`, faster: ptr.To(true)},
		"completeness":     {body: `{"enableCompleteness": true}`, completeness: ptr.To(true)},
		"not reported":     {body: `{}`},
		"reported as null": {body: `{"enableFasterLatency": null, "enableCompleteness": null}`},
		"faster latency false, completeness true": {body: `{"enableFasterLatency": false, "enableCompleteness": true}`, faster: ptr.To(false), completeness: ptr.To(true)},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got DetailedStreamVersion
			require.NoError(t, json.Unmarshal([]byte(test.body), &got))
			assert.Equal(t, test.faster, got.EnableFasterLatency)
			assert.Equal(t, test.completeness, got.EnableCompleteness)
		})
	}
}

func TestDs_CreateStream_LatencyProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		faster, completeness *bool
		expectedFields       map[string]any
	}{
		"faster latency": {faster: ptr.To(true), expectedFields: map[string]any{"enableFasterLatency": true}},
		"completeness":   {completeness: ptr.To(true), expectedFields: map[string]any{"enableCompleteness": true}},
		"no profile":     {expectedFields: map[string]any{}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/datastream-config-api/v3/log/cdn/streams?activate=true", r.URL.String())
				assert.Equal(t, http.MethodPost, r.Method)
				raw, err := io.ReadAll(r.Body)
				if !assert.NoError(t, err) {
					return
				}
				var body map[string]any
				if !assert.NoError(t, json.Unmarshal(raw, &body)) {
					return
				}
				for _, key := range []string{"enableFasterLatency", "enableCompleteness"} {
					want, ok := test.expectedFields[key]
					if !ok {
						assert.NotContains(t, body, key)
						continue
					}
					assert.Equal(t, want, body[key], key)
				}
				w.WriteHeader(http.StatusCreated)
				_, err = w.Write([]byte(`{"streamId": 7050, "streamName": "TestStream", "enableFasterLatency": true}`))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			req := validCDNCreateStreamRequest()
			req.StreamConfiguration.EnableFasterLatency = test.faster
			req.StreamConfiguration.EnableCompleteness = test.completeness
			got, err := mockAPIClient(t, mockServer).CreateStream(context.Background(), req)
			require.NoError(t, err)
			assert.Equal(t, ptr.To(true), got.EnableFasterLatency)
		})
	}
}

func TestDs_CreateStream_LatencyProfileValidationErrorIsNotSent(t *testing.T) {
	t.Parallel()

	mockServer := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the request mustn't reach the API")
	}))
	defer mockServer.Close()

	req := validCDNCreateStreamRequest()
	req.StreamConfiguration.EnableFasterLatency = ptr.To(true)
	req.StreamConfiguration.EnableCompleteness = ptr.To(true)
	_, err := mockAPIClient(t, mockServer).CreateStream(context.Background(), req)
	require.ErrorIs(t, err, ErrStructValidation)
	assert.Contains(t, err.Error(), "can't be enabled together with EnableCompleteness")
}

func TestDs_GetStream_LatencyProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		response             string
		faster, completeness *bool
	}{
		"faster latency": {response: `{"streamId": 1, "enableFasterLatency": true}`, faster: ptr.To(true)},
		"completeness":   {response: `{"streamId": 1, "enableCompleteness": true}`, completeness: ptr.To(true)},
		"not reported":   {response: `{"streamId": 1}`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/datastream-config-api/v3/log/cdn/streams/1", r.URL.String())
				assert.Equal(t, http.MethodGet, r.Method)
				w.WriteHeader(http.StatusOK)
				_, err := w.Write([]byte(test.response))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			got, err := mockAPIClient(t, mockServer).GetStream(context.Background(), GetStreamRequest{LogType: LogTypeCDN, StreamID: 1})
			require.NoError(t, err)
			assert.Equal(t, test.faster, got.EnableFasterLatency)
			assert.Equal(t, test.completeness, got.EnableCompleteness)
		})
	}
}

// TestDs_UpdateStream_LatencyProfile checks that an update sends the latency profile flags only when they are set, so
// that an update without them keeps the profile of the stream.
func TestDs_UpdateStream_LatencyProfile(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		faster, completeness *bool
		expectedFields       map[string]any
	}{
		"no profile keeps the profile of the stream": {expectedFields: map[string]any{}},
		"faster latency": {faster: ptr.To(true), expectedFields: map[string]any{"enableFasterLatency": true}},
		"completeness":   {completeness: ptr.To(true), expectedFields: map[string]any{"enableCompleteness": true}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				raw, err := io.ReadAll(r.Body)
				if !assert.NoError(t, err) {
					return
				}
				var body map[string]any
				if !assert.NoError(t, json.Unmarshal(raw, &body)) {
					return
				}
				for _, key := range []string{"enableFasterLatency", "enableCompleteness"} {
					want, ok := test.expectedFields[key]
					if !ok {
						assert.NotContains(t, body, key)
						continue
					}
					assert.Equal(t, want, body[key], key)
				}
				w.WriteHeader(http.StatusOK)
				_, err = w.Write([]byte(`{"streamId": 7050, "streamName": "TestStream"}`))
				assert.NoError(t, err)
			}))
			defer mockServer.Close()

			req := validCDNUpdateStreamRequest()
			req.StreamConfiguration.EnableFasterLatency = test.faster
			req.StreamConfiguration.EnableCompleteness = test.completeness
			_, err := mockAPIClient(t, mockServer).UpdateStream(context.Background(), req)
			require.NoError(t, err)
		})
	}
}

// TestDs_ResponseFlagsKeepTheJSONShape checks that re-encoding a response keeps its JSON shape: a flag that the API
// omits stays omitted instead of becoming null, and a flag that the API returns as false stays false.
func TestDs_ResponseFlagsKeepTheJSONShape(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		value    any
		absent   []string
		expected map[string]any
	}{
		"stream version without the flags": {
			value:  DetailedStreamVersion{StreamID: 1},
			absent: []string{"enableFasterLatency", "enableCompleteness", "environmentConfigsPresent"},
		},
		"stream version with false flags": {
			value: DetailedStreamVersion{StreamID: 1, EnableFasterLatency: ptr.To(false), EnableCompleteness: ptr.To(false),
				EnvironmentConfigsPresent: ptr.To(false)},
			expected: map[string]any{"enableFasterLatency": false, "enableCompleteness": false, "environmentConfigsPresent": false},
		},
		"stream version with true flags": {
			value:    DetailedStreamVersion{StreamID: 1, EnableFasterLatency: ptr.To(true), EnvironmentConfigsPresent: ptr.To(true)},
			absent:   []string{"enableCompleteness"},
			expected: map[string]any{"enableFasterLatency": true, "environmentConfigsPresent": true},
		},
		"listed stream without the flag": {
			value:  StreamDetails{StreamID: 1},
			absent: []string{"environmentConfigsPresent"},
		},
		"listed stream with a false flag": {
			value:    StreamDetails{StreamID: 1, EnvironmentConfigsPresent: ptr.To(false)},
			expected: map[string]any{"environmentConfigsPresent": false},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(test.value)
			require.NoError(t, err)
			var fields map[string]any
			require.NoError(t, json.Unmarshal(data, &fields))
			for _, key := range test.absent {
				assert.NotContains(t, fields, key)
			}
			for key, want := range test.expected {
				assert.Equal(t, want, fields[key], key)
			}
		})
	}
}
