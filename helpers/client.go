package helpers

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"

	"github.com/capcom6/go-restkit"
	"github.com/softc24/evotor-go"
)

const (
	defaultMaxPages = 1000
)

func GetPagedData[T any](
	ctx context.Context,
	client *restkit.Client,
	path string,
	params url.Values,
	headers http.Header,
	opts ...PagedOption,
) (iter.Seq[T], func() error) {
	cfg := pagedConfig{maxPages: defaultMaxPages}
	for _, opt := range opts {
		opt(&cfg)
	}

	var err error
	return func(yield func(T) bool) {
			seen := make(map[string]struct{}, cfg.maxPages)
			if cursor := params.Get("cursor"); cursor != "" {
				seen[cursor] = struct{}{}
			}
			pages := 0

			for {
				res := new(evotor.PagedResponse[T])

				if err = client.Do(
					ctx,
					http.MethodGet,
					fmt.Sprintf("%s?%s", path, params.Encode()),
					headers,
					nil,
					res,
				); err != nil {
					return
				}
				pages++

				if !yieldAll(res.Items, yield) {
					return
				}

				if !res.HasNext() {
					return
				}

				cursor, nextErr := guardedCursor(res.Paging.NextCursor, seen, pages, cfg.maxPages)
				if nextErr != nil {
					err = nextErr
					return
				}

				params = url.Values{
					"cursor": []string{cursor},
				}
			}
		}, func() error {
			if err == nil {
				return nil
			}

			return fmt.Errorf("failed to get paged data: %w", err)
		}
}

// PagedOption configures a paged walk.
type PagedOption func(*pagedConfig)

// WithMaxPages bounds how many pages a walk may fetch.
func WithMaxPages(maxPages int) PagedOption {
	return func(cfg *pagedConfig) {
		cfg.maxPages = max(maxPages, 1)
	}
}

type pagedConfig struct {
	maxPages int
}

func guardedCursor(cursor string, seen map[string]struct{}, pages, maxPages int) (string, error) {
	if _, ok := seen[cursor]; ok {
		return "", &PaginationError{Err: ErrCursorCycle, Cursor: cursor, Pages: pages}
	}
	seen[cursor] = struct{}{}

	if pages >= maxPages {
		return "", &PaginationError{Err: ErrMaxPagesExceeded, Cursor: cursor, Pages: pages}
	}

	return cursor, nil
}

func yieldAll[T any](items []T, yield func(T) bool) bool {
	for _, item := range items {
		if !yield(item) {
			return false
		}
	}

	return true
}
