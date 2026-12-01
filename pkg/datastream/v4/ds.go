// Package v4 provides access to the Akamai DataStream V4 API.
//
// This package is in Beta. The DataStream V4 API isn't generally available yet, so the package API may change in
// a backward-incompatible way before it is.
//
// This package covers the V3-equivalent stream lifecycle and field operations for CDN streams, which are the only
// streams that the API serves. Standalone destination management, metrics, and stream version/configuration
// history are outside its scope. Property discovery remains in pkg/datastream.
//
// The API is served only on hosts where it has been enabled; on other hosts every operation fails with HTTP 503
// (see [ErrServiceUnavailable]).
//
// This package is independent of the DataStream V3 package (`pkg/datastream`). Differences from V3 that affect
// migrations:
//   - Streams have a single streamType instead of a V3 log type path segment, and CDN streams are account-wide:
//     they have no contract or group.
//   - Streams monitor properties, environments, or both; only DS_MANAGED properties can be written.
//   - Fields are sent as IDs grouped by field group name and returned as a list of field details.
//   - Delivery settings are flat (uploadIntervalSeconds instead of frequency.intervalInSeconds); fieldDelimiter
//     accepts only `space` or `tab`.
//   - Destinations have the same fields as the V3 destinations; the type is sent as destinationType.
//   - Updating an active stream requires the activate query parameter, and activation calls don't return the stream.
//
// See: https://techdocs.akamai.com/datastream2/v4/reference/api
package v4

import (
	"context"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/session"
)

// basePath is the public path prefix of the DataStream V4 API.
const basePath = "/datastream-config-api/v4"

type (
	// DS is the DataStream V4 API interface.
	DS interface {
		// Streams.

		// ListStreams returns a page of streams of the given stream type. Use the returned NextCursor to fetch
		// the next page.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/get-streams
		ListStreams(ctx context.Context, params ListStreamsRequest) (*ListStreamsResponse, error)

		// CreateStream creates a stream and, optionally, activates it.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/post-stream
		CreateStream(ctx context.Context, params CreateStreamRequest) (*CreateStreamResponse, error)

		// GetStream returns the latest version of a stream, or the requested version.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/get-stream
		GetStream(ctx context.Context, params GetStreamRequest) (*GetStreamResponse, error)

		// ReplaceStream replaces a stream with the given representation, matching the full-replacement
		// semantics of the V3 UpdateStream operation. Updating an active stream requires Activate to be true;
		// otherwise, the API rejects the request.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/put-stream
		ReplaceStream(ctx context.Context, params ReplaceStreamRequest) (*ReplaceStreamResponse, error)

		// PatchStream changes the given attributes of a stream and keeps the others. Unlike ReplaceStream, it
		// doesn't require the complete representation of the stream.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/patch-stream
		PatchStream(ctx context.Context, params PatchStreamRequest) (*PatchStreamResponse, error)

		// DeleteStream deletes a stream.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/delete-stream
		DeleteStream(ctx context.Context, params DeleteStreamRequest) error

		// Activation.

		// ActivateStream starts the activation of a stream. The API doesn't return the stream; call GetStream
		// to follow its status.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/post-stream-activate
		ActivateStream(ctx context.Context, params ActivateStreamRequest) error

		// DeactivateStream starts the deactivation of a stream. The API doesn't return the stream; call
		// GetStream to follow its status.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/post-stream-deactivate
		DeactivateStream(ctx context.Context, params DeactivateStreamRequest) error

		// ListActivationHistory returns the activation and deactivation history of a stream.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/get-stream-activation-history
		ListActivationHistory(ctx context.Context, params ListActivationHistoryRequest) (*ListActivationHistoryResponse, error)

		// Fields.

		// ListFields returns the data set fields available for a stream type.
		//
		// See: https://techdocs.akamai.com/datastream2/v4/reference/get-fields
		ListFields(ctx context.Context, params ListFieldsRequest) (*ListFieldsResponse, error)
	}

	ds struct {
		session.Session
	}

	// Option defines a DS option.
	Option func(*ds)
)

// Client returns a new DataStream V4 client instance with the specified session.
func Client(sess session.Session, opts ...Option) DS {
	d := &ds{
		Session: sess,
	}

	for _, opt := range opts {
		opt(d)
	}
	return d
}
