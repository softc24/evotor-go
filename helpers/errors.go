package helpers

import "errors"

var (
	ErrCursorCycle      = errors.New("pagination cursor cycle")
	ErrMaxPagesExceeded = errors.New("pagination max pages exceeded")
)

// PaginationError describes why a paged walk stopped early.
type PaginationError struct {
	Err    error
	Cursor string
	Pages  int
}

func (e *PaginationError) Error() string {
	return e.Err.Error()
}

func (e *PaginationError) Unwrap() error {
	return e.Err
}
