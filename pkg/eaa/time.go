package eaa

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Timestamp wraps time.Time with custom JSON unmarshaling that handles
// the multiple timestamp formats returned by the EAA API:
//   - Unix epoch integer (oidc_clients)
//   - Naive ISO-8601 without timezone (Tastypie endpoints)
//   - ISO-8601 with Z suffix, millisecond precision (DjangoJSONEncoder)
//   - ISO-8601 with Z suffix, microsecond precision (DRF v3 API)
type Timestamp struct {
	time.Time
}

// UnmarshalJSON handles all EAA API timestamp formats.
func (t *Timestamp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}

	s := strings.Trim(string(b), `"`)
	if s == "" {
		return nil
	}

	if epoch, err := strconv.ParseInt(s, 10, 64); err == nil {
		t.Time = time.Unix(epoch, 0).UTC()
		return nil
	}

	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05",
	} {
		if parsed, err := time.Parse(layout, s); err == nil {
			t.Time = parsed.UTC()
			return nil
		}
	}

	return fmt.Errorf("unable to parse EAA time %q", s)
}

// MarshalJSON outputs the time in RFC3339 format.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return json.Marshal(nil)
	}
	return json.Marshal(t.Format(time.RFC3339))
}
