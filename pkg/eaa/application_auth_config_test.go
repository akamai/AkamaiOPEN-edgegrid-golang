package eaa

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOIDCClientSecretUnmarshalTimestamp(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input         string
		expectError   bool
		expectedTime  time.Time
		expectedValue string
	}{
		"valid RFC3339 timestamp": {
			input:         `{"timestamp":"2026-04-01T00:00:00Z","value":"secret"}`,
			expectedTime:  time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
			expectedValue: "secret",
		},
		"missing value field": {
			input:         `{"timestamp":"2026-04-01T00:00:00Z"}`,
			expectedTime:  time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
			expectedValue: "",
		},
		"empty JSON object": {
			input:         `{}`,
			expectedTime:  time.Time{},
			expectedValue: "",
		},
		"null timestamp": {
			input:         `{"timestamp":null,"value":"secret"}`,
			expectedTime:  time.Time{},
			expectedValue: "secret",
		},
		"invalid timestamp format": {
			input:       `{"timestamp":"not-a-date","value":"secret"}`,
			expectError: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var secret OIDCClientSecret
			err := json.Unmarshal([]byte(test.input), &secret)
			if test.expectError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.True(t, secret.Timestamp.Equal(test.expectedTime))
			assert.Equal(t, test.expectedValue, secret.Value)
		})
	}
}
