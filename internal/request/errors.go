package request

import "errors"

// ErrMarshaling represents a request body marshaling error.
var ErrMarshaling = errors.New("marshaling input")
