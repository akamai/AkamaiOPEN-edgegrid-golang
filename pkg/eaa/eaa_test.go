package eaa

import (
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient(t *testing.T) {
	t.Parallel()
	sess, err := session.New()
	require.NoError(t, err)
	tests := map[string]struct {
		options  []Option
		expected *eaa
	}{
		"no options provided, return default": {
			options: nil,
			expected: &eaa{
				Session: sess,
			},
		},
		"option provided, overwrite session": {
			options: []Option{func(e *eaa) {
				e.Session = nil
			}},
			expected: &eaa{
				Session: nil,
			},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := Client(sess, test.options...)
			assert.Equal(t, test.expected, res)
		})
	}
}
