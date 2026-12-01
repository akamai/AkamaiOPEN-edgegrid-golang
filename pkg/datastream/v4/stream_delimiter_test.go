package v4

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeliveryConfiguration_Validate_FieldDelimiter(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		delimiter FieldDelimiter
		withError string
	}{
		"tab":                         {delimiter: FieldDelimiterTab},
		"space":                       {delimiter: FieldDelimiterSpace},
		"TAB, the V3 name":            {delimiter: "TAB"},
		"SPACE, the V3 name":          {delimiter: "SPACE"},
		"tab in mixed case":           {delimiter: "Tab"},
		"no delimiter":                {},
		"comma":                       {delimiter: "comma", withError: "FieldDelimiter: value 'comma' is invalid. Must be one of: 'space' or 'tab'."},
		"pipe":                        {delimiter: "pipe", withError: "FieldDelimiter: value 'pipe' is invalid. Must be one of: 'space' or 'tab'."},
		"a tab character, not a name": {delimiter: "\t", withError: "FieldDelimiter: value '\t' is invalid. Must be one of: 'space' or 'tab'."},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			err := DeliveryConfiguration{Format: DeliveryFormatStructured, FieldDelimiter: test.delimiter}.Validate()
			if test.withError == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, test.withError)
		})
	}
}

// TestCreateStreamBody_FieldDelimiterTab checks that a create body with a tab delimiter is valid and sends the
// delimiter as the caller set it.
func TestCreateStreamBody_FieldDelimiterTab(t *testing.T) {
	t.Parallel()

	for name, delimiter := range map[string]FieldDelimiter{"tab": FieldDelimiterTab, "TAB": "TAB"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body := validCDNCreateStreamBody()
			body.Delivery = &DeliveryConfiguration{Format: DeliveryFormatStructured, FieldDelimiter: delimiter, UploadIntervalSeconds: 30}
			require.NoError(t, body.Validate())

			raw, err := json.Marshal(body)
			require.NoError(t, err)
			var got struct {
				Delivery map[string]any `json:"delivery"`
			}
			require.NoError(t, json.Unmarshal(raw, &got))
			assert.Equal(t, string(delimiter), got.Delivery["fieldDelimiter"])
			assert.Equal(t, "structured", got.Delivery["format"])
		})
	}
}

// TestStream_FieldDelimiterTab checks that a stream read with a tab delimiter keeps it.
func TestStream_FieldDelimiterTab(t *testing.T) {
	t.Parallel()

	var got Stream
	require.NoError(t, json.Unmarshal([]byte(`{"id": 1, "name": "s", "streamType": "cdn", "delivery": {"format": "structured", "fieldDelimiter": "tab"}}`), &got))
	require.NotNil(t, got.Delivery)
	require.NotNil(t, got.Delivery.FieldDelimiter)
	assert.Equal(t, "tab", *got.Delivery.FieldDelimiter)
}
