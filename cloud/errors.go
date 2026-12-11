package cloud

import "errors"

// ErrInvalidBatch flags a batch outside the documented Cloud limits.
var ErrInvalidBatch = errors.New("invalid cloud batch")
