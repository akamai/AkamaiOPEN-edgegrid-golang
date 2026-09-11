package eaa

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNumericString_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input    string
		expected NumericString
		hasError bool
	}{
		"quoted number string": {
			input:    `"42"`,
			expected: 42,
		},
		"quoted negative number string": {
			input:    `"-100"`,
			expected: -100,
		},
		"quoted zero string": {
			input:    `"0"`,
			expected: 0,
		},
		"bare number": {
			input:    `42`,
			expected: 42,
		},
		"bare negative number": {
			input:    `-100`,
			expected: -100,
		},
		"bare zero": {
			input:    `0`,
			expected: 0,
		},
		"null": {
			input:    `null`,
			expected: 0,
		},
		"empty quoted string": {
			input:    `""`,
			expected: 0,
		},
		"large number string": {
			input:    `"9223372036854775807"`,
			expected: 9223372036854775807,
		},
		"non-numeric string": {
			input:    `"abc"`,
			hasError: true,
		},
		"boolean value": {
			input:    `true`,
			hasError: true,
		},
		"array value": {
			input:    `[1]`,
			hasError: true,
		},
		"object value": {
			input:    `{"a":1}`,
			hasError: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var n NumericString
			err := json.Unmarshal([]byte(tc.input), &n)
			if tc.hasError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expected, n)
			}
		})
	}
}

func TestNumericString_MarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input    NumericString
		expected string
	}{
		"positive number": {
			input:    42,
			expected: `"42"`,
		},
		"negative number": {
			input:    -100,
			expected: `"-100"`,
		},
		"zero": {
			input:    0,
			expected: `"0"`,
		},
		"large number": {
			input:    9223372036854775807,
			expected: `"9223372036854775807"`,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			result, err := json.Marshal(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, string(result))
		})
	}
}

func TestNumericString_RoundTrip(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		value NumericString
	}{
		"positive":  {value: 42},
		"negative":  {value: -100},
		"zero":      {value: 0},
		"large":     {value: 9223372036854775807},
		"large neg": {value: -9223372036854775808},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := json.Marshal(tc.value)
			require.NoError(t, err)

			var result NumericString
			err = json.Unmarshal(data, &result)
			require.NoError(t, err)
			assert.Equal(t, tc.value, result)
		})
	}
}
