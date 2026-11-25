package v4

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// latencyProfileCases are the latency profile flags of a stream body, and the validation error that each one gets. A
// flag set to false isn't rejected by the client, which keeps its earlier behavior; the API rejects it.
var latencyProfileCases = map[string]struct {
	streamType           StreamType
	faster, completeness *bool
	withError            string
}{
	"no latency profile":                      {streamType: StreamTypeCDN},
	"faster latency profile":                  {streamType: StreamTypeCDN, faster: new(true)},
	"completeness latency profile":            {streamType: StreamTypeCDN, completeness: new(true)},
	"faster latency set to false":             {streamType: StreamTypeCDN, faster: new(false)},
	"faster latency true, completeness false": {streamType: StreamTypeCDN, faster: new(true), completeness: new(false)},
	// the V4 API serves only CDN streams, so a profile for another stream type is rejected with the stream type.
	"faster latency for another stream type": {
		streamType: "edgeworkers", faster: new(true),
		withError: "StreamType: value 'edgeworkers' is invalid. Must be: 'cdn'",
	},
	"both latency profiles": {
		streamType: StreamTypeCDN, faster: new(true), completeness: new(true),
		withError: "EnableFasterLatency: can't be enabled together with EnableCompleteness.",
	},
}

func TestCreateStreamBody_Validate_LatencyProfile(t *testing.T) {
	t.Parallel()

	for name, test := range latencyProfileCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body := validCDNCreateStreamBody()
			body.StreamType = test.streamType
			body.EnableFasterLatency = test.faster
			body.EnableCompleteness = test.completeness
			err := body.Validate()
			if test.withError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.withError)
		})
	}
}

func TestReplaceStreamBody_Validate_LatencyProfile(t *testing.T) {
	t.Parallel()

	for name, test := range latencyProfileCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			create := validCDNCreateStreamBody()
			body := ReplaceStreamBody{
				StreamType:          test.streamType,
				Name:                create.Name,
				Fields:              create.Fields,
				Destination:         create.Destination,
				Objects:             create.Objects,
				EnableFasterLatency: test.faster,
				EnableCompleteness:  test.completeness,
			}
			err := body.Validate()
			if test.withError == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.withError)
		})
	}
}
