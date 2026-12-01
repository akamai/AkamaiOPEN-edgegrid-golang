package eaa

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimestamp_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input        string
		expectedTime time.Time
		expectError  bool
	}{
		"unix epoch integer": {
			input:        `1700000000`,
			expectedTime: time.Unix(1700000000, 0).UTC(),
		},
		"RFC3339 with Z suffix": {
			input:        `"2024-06-15T10:30:00Z"`,
			expectedTime: time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC),
		},
		"RFC3339 with timezone offset": {
			input:        `"2024-06-15T10:30:00+02:00"`,
			expectedTime: time.Date(2024, 6, 15, 8, 30, 0, 0, time.UTC),
		},
		"ISO-8601 with millisecond precision": {
			input:        `"2024-06-15T10:30:00.123Z"`,
			expectedTime: time.Date(2024, 6, 15, 10, 30, 0, 123000000, time.UTC),
		},
		"ISO-8601 with microsecond precision": {
			input:        `"2024-06-15T10:30:00.123456Z"`,
			expectedTime: time.Date(2024, 6, 15, 10, 30, 0, 123456000, time.UTC),
		},
		"naive ISO-8601 without timezone": {
			input:        `"2024-06-15T10:30:00"`,
			expectedTime: time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC),
		},
		"naive ISO-8601 with microsecond precision": {
			input:        `"2024-06-15T10:30:00.123456"`,
			expectedTime: time.Date(2024, 6, 15, 10, 30, 0, 123456000, time.UTC),
		},
		"null value": {
			input:        `null`,
			expectedTime: time.Time{},
		},
		"empty string": {
			input:        `""`,
			expectedTime: time.Time{},
		},
		"unparseable value": {
			input:       `"not-a-date"`,
			expectError: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var et Timestamp
			err := json.Unmarshal([]byte(test.input), &et)
			if test.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "unable to parse EAA time")
				return
			}
			require.NoError(t, err)
			assert.True(t, et.Equal(test.expectedTime), "got %v, want %v", et.Time, test.expectedTime)
		})
	}
}

func TestTimestamp_MarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input    Timestamp
		expected string
	}{
		"non-zero time": {
			input:    Timestamp{time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC)},
			expected: `"2024-06-15T10:30:00Z"`,
		},
		"zero time": {
			input:    Timestamp{},
			expected: `null`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, err := json.Marshal(test.input)
			require.NoError(t, err)
			assert.Equal(t, test.expected, string(b))
		})
	}
}

func TestTimestamp_RoundTrip(t *testing.T) {
	t.Parallel()
	original := Timestamp{time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC)}

	b, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded Timestamp
	err = json.Unmarshal(b, &decoded)
	require.NoError(t, err)

	assert.True(t, original.Equal(decoded.Time))
}

func TestTimestamp_InStruct(t *testing.T) {
	t.Parallel()

	type wrapper struct {
		Created  Timestamp  `json:"created"`
		Modified *Timestamp `json:"modified"`
	}

	tests := map[string]struct {
		input           string
		expectedCreated time.Time
		modifiedNil     bool
		expectedMod     time.Time
	}{
		"epoch and RFC3339": {
			input:           `{"created":1700000000,"modified":"2024-01-01T00:00:00Z"}`,
			expectedCreated: time.Unix(1700000000, 0).UTC(),
			expectedMod:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		"null modified": {
			input:           `{"created":"2024-06-15T10:30:00","modified":null}`,
			expectedCreated: time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC),
			modifiedNil:     true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var w wrapper
			err := json.Unmarshal([]byte(test.input), &w)
			require.NoError(t, err)
			assert.True(t, w.Created.Equal(test.expectedCreated))
			if test.modifiedNil {
				assert.Nil(t, w.Modified)
			} else {
				require.NotNil(t, w.Modified)
				assert.True(t, w.Modified.Equal(test.expectedMod))
			}
		})
	}
}
