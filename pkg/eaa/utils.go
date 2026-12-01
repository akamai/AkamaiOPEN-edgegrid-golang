package eaa

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// NumericString stores an integer value that EAA serializes as a quoted JSON string.
type NumericString int64

// MarshalJSON encodes NumericString as a quoted JSON number string.
func (n NumericString) MarshalJSON() ([]byte, error) {
	return json.Marshal(strconv.FormatInt(int64(n), 10))
}

// UnmarshalJSON accepts either a quoted number string, a bare number, or null.
func (n *NumericString) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*n = 0
		return nil
	}

	var stringValue string
	stringErr := json.Unmarshal(data, &stringValue)
	if stringErr == nil {
		if stringValue == "" {
			*n = 0
			return nil
		}

		parsedValue, err := strconv.ParseInt(stringValue, 10, 64)
		if err != nil {
			return fmt.Errorf("parse numeric string %q: %w", stringValue, err)
		}
		*n = NumericString(parsedValue)
		return nil
	}

	var intValue int64
	intErr := json.Unmarshal(data, &intValue)
	if intErr == nil {
		*n = NumericString(intValue)
		return nil
	}

	return fmt.Errorf("unsupported numeric string value: %s (string err: %w, int err: %w)", string(data), stringErr, intErr)
}
