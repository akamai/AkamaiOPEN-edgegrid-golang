package datastream

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// delimiterValidationCases are the field delimiters of a delivery configuration, and the validation error that each
// one gets with the format of the case.
var delimiterValidationCases = map[string]struct {
	format    FormatType
	delimiter *DelimiterType
	withError string
}{
	"STRUCTURED with SPACE": {format: FormatTypeStructured, delimiter: DelimiterTypePtr(DelimiterTypeSpace)},
	"STRUCTURED with TAB":   {format: FormatTypeStructured, delimiter: DelimiterTypePtr(DelimiterTypeTab)},
	"STRUCTURED without a delimiter": {
		format:    FormatTypeStructured,
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: cannot be blank",
	},
	"STRUCTURED with an empty delimiter": {
		format: FormatTypeStructured, delimiter: DelimiterTypePtr(""),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: cannot be blank",
	},
	// the API names the delimiter; the tab character itself isn't a delimiter name.
	"STRUCTURED with a tab character": {
		format: FormatTypeStructured, delimiter: DelimiterTypePtr("\t"),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be a valid value",
	},
	"STRUCTURED with an escaped tab": {
		format: FormatTypeStructured, delimiter: DelimiterTypePtr(`\t`),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be a valid value",
	},
	// the V3 API takes the upper-case names only, as for SPACE.
	"STRUCTURED with tab in lower case": {
		format: FormatTypeStructured, delimiter: DelimiterTypePtr("tab"),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be a valid value",
	},
	"STRUCTURED with COMMA": {
		format: FormatTypeStructured, delimiter: DelimiterTypePtr("COMMA"),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be a valid value",
	},
	"STRUCTURED with PIPE": {
		format: FormatTypeStructured, delimiter: DelimiterTypePtr("PIPE"),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be a valid value",
	},
	"JSON without a delimiter": {format: FormatTypeJson},
	"JSON with TAB": {
		format: FormatTypeJson, delimiter: DelimiterTypePtr(DelimiterTypeTab),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be blank",
	},
	"JSON with SPACE": {
		format: FormatTypeJson, delimiter: DelimiterTypePtr(DelimiterTypeSpace),
		withError: "StreamConfiguration.DeliveryConfiguration.Delimiter: must be blank",
	},
}

func TestCreateStreamRequest_Validate_Delimiter(t *testing.T) {
	t.Parallel()

	for name, test := range delimiterValidationCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validCDNCreateStreamRequest()
			req.StreamConfiguration.DeliveryConfiguration.Format = test.format
			req.StreamConfiguration.DeliveryConfiguration.Delimiter = test.delimiter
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

func TestUpdateStreamRequest_Validate_Delimiter(t *testing.T) {
	t.Parallel()

	for name, test := range delimiterValidationCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validCDNUpdateStreamRequest()
			req.StreamConfiguration.DeliveryConfiguration.Format = test.format
			req.StreamConfiguration.DeliveryConfiguration.Delimiter = test.delimiter
			err := prepareAndValidateUpdateStreamRequest(req)
			if test.withError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.withError)
		})
	}
}

// TestCreateStreamRequest_Validate_DelimiterForEveryLogType checks that TAB is accepted wherever SPACE is, for every
// log type with a STRUCTURED format.
func TestCreateStreamRequest_Validate_DelimiterForEveryLogType(t *testing.T) {
	t.Parallel()

	for name, delimiter := range map[string]DelimiterType{"SPACE": DelimiterTypeSpace, "TAB": DelimiterTypeTab} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := validAppSecCreateStreamRequest()
			req.StreamConfiguration.DeliveryConfiguration.Format = FormatTypeStructured
			req.StreamConfiguration.DeliveryConfiguration.Delimiter = DelimiterTypePtr(delimiter)
			require.NoError(t, prepareAndValidateCreateStreamRequest(req))
		})
	}
}

func TestDeliveryConfiguration_JSONDelimiter(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		delimiter *DelimiterType
		expected  string
	}{
		"TAB is sent by name":     {delimiter: DelimiterTypePtr(DelimiterTypeTab), expected: `"TAB"`},
		"SPACE is sent by name":   {delimiter: DelimiterTypePtr(DelimiterTypeSpace), expected: `"SPACE"`},
		"no delimiter isn't sent": {},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body, err := json.Marshal(DeliveryConfiguration{Format: FormatTypeStructured, Delimiter: test.delimiter})
			require.NoError(t, err)
			var got map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(body, &got))
			if test.expected == "" {
				assert.NotContains(t, got, "fieldDelimiter")
				return
			}
			assert.JSONEq(t, test.expected, string(got["fieldDelimiter"]))
		})
	}

	t.Run("TAB is read back", func(t *testing.T) {
		t.Parallel()
		var got DeliveryConfiguration
		require.NoError(t, json.Unmarshal([]byte(`{"fieldDelimiter": "TAB", "format": "STRUCTURED"}`), &got))
		require.NotNil(t, got.Delimiter)
		assert.Equal(t, DelimiterTypeTab, *got.Delimiter)
	})
}

// TestDs_StreamDelimiterTab checks that TAB is sent to the API by create and update, and read back from it.
func TestDs_StreamDelimiterTab(t *testing.T) {
	t.Parallel()

	// assertTabSent runs in the handler of the mock server, which isn't the goroutine of the test, so it uses only
	// assert, never require.
	assertTabSent := func(t *testing.T, r *http.Request) {
		t.Helper()
		raw, err := io.ReadAll(r.Body)
		if !assert.NoError(t, err) {
			return
		}
		var body struct {
			DeliveryConfiguration map[string]any `json:"deliveryConfiguration"`
		}
		if !assert.NoError(t, json.Unmarshal(raw, &body)) {
			return
		}
		assert.Equal(t, "TAB", body.DeliveryConfiguration["fieldDelimiter"])
		assert.Equal(t, "STRUCTURED", body.DeliveryConfiguration["format"])
	}
	const response = `{"streamId": 7050, "streamName": "TestStream", "deliveryConfiguration": {"fieldDelimiter": "TAB", "format": "STRUCTURED", "frequency": {"intervalInSeconds": 30}}}`

	t.Run("create", func(t *testing.T) {
		t.Parallel()
		mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			assertTabSent(t, r)
			w.WriteHeader(http.StatusCreated)
			_, err := w.Write([]byte(response))
			assert.NoError(t, err)
		}))
		defer mockServer.Close()

		req := validCDNCreateStreamRequest()
		req.StreamConfiguration.DeliveryConfiguration.Delimiter = DelimiterTypePtr(DelimiterTypeTab)
		got, err := mockAPIClient(t, mockServer).CreateStream(context.Background(), req)
		require.NoError(t, err)
		require.NotNil(t, got.DeliveryConfiguration.Delimiter)
		assert.Equal(t, DelimiterTypeTab, *got.DeliveryConfiguration.Delimiter)
	})

	t.Run("update", func(t *testing.T) {
		t.Parallel()
		mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPut, r.Method)
			assertTabSent(t, r)
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte(response))
			assert.NoError(t, err)
		}))
		defer mockServer.Close()

		req := validCDNUpdateStreamRequest()
		req.StreamConfiguration.DeliveryConfiguration.Delimiter = DelimiterTypePtr(DelimiterTypeTab)
		_, err := mockAPIClient(t, mockServer).UpdateStream(context.Background(), req)
		require.NoError(t, err)
	})

	t.Run("get", func(t *testing.T) {
		t.Parallel()
		mockServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			w.WriteHeader(http.StatusOK)
			_, err := w.Write([]byte(response))
			assert.NoError(t, err)
		}))
		defer mockServer.Close()

		got, err := mockAPIClient(t, mockServer).GetStream(context.Background(), GetStreamRequest{LogType: LogTypeCDN, StreamID: 7050})
		require.NoError(t, err)
		require.NotNil(t, got.DeliveryConfiguration.Delimiter)
		assert.Equal(t, DelimiterTypeTab, *got.DeliveryConfiguration.Delimiter)
	})
}
