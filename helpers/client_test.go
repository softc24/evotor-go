package helpers_test

import (
	"errors"
	"iter"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/capcom6/go-restkit"
	"github.com/softc24/evotor-go/helpers"
)

func TestGetPagedDataWalksPages(t *testing.T) {
	t.Parallel()

	var queries []url.Values

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Query().Get("cursor") {
		case "":
			_, _ = w.Write([]byte(`{"items":[1,2],"paging":{"next_cursor":"c2"}}`))
		case "c2":
			_, _ = w.Write([]byte(`{"items":[3],"paging":{"next_cursor":"c3"}}`))
		case "c3":
			_, _ = w.Write([]byte(`{"items":[4],"paging":{"next_cursor":""}}`))
		default:
			t.Error("unexpected cursor")
		}
	}))
	defer srv.Close()

	seq, errFn := helpers.GetPagedData[int](
		t.Context(),
		newPagedClient(t, srv),
		"/items",
		url.Values{"limit": []string{"2"}},
		nil,
	)

	count := drainSeqForTest(seq)
	if err := errFn(); err != nil {
		t.Fatal("paging failed")
	}
	if count != 4 {
		t.Error("unexpected item count")
	}
	if len(queries) != 3 {
		t.Fatal("unexpected request count")
	}
	if queries[0].Get("limit") != "2" {
		t.Error("first-page filter lost")
	}
	for i := 1; i < len(queries); i++ {
		if queries[i].Get("limit") != "" {
			t.Error("filter must be sent on page 1 only")
		}
		if queries[i].Get("cursor") == "" {
			t.Error("cursor missing on paged request")
		}
	}
}

func TestGetPagedDataDetectsCursorCycle(t *testing.T) {
	t.Parallel()

	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[1],"paging":{"next_cursor":"same"}}`))
	}))
	defer srv.Close()

	seq, errFn := helpers.GetPagedData[int](
		t.Context(),
		newPagedClient(t, srv),
		"/items",
		url.Values{},
		nil,
		helpers.WithMaxPages(10),
	)

	drainSeqForTest(seq)
	err := errFn()
	if !errors.Is(err, helpers.ErrCursorCycle) {
		t.Error("expected cursor cycle error")
	}
	var pagedErr *helpers.PaginationError
	if !errors.As(err, &pagedErr) {
		t.Error("expected typed pagination error")
	}
	if requests != 2 {
		t.Error("cycle must stop on the repeated cursor")
	}
}

func TestGetPagedDataDetectsMaxPages(t *testing.T) {
	t.Parallel()

	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		response := `{"items":[1],"paging":{"next_cursor":"c` + strconv.Itoa(requests) + `"}}`
		_, _ = w.Write([]byte(response))
	}))
	defer srv.Close()

	seq, errFn := helpers.GetPagedData[int](
		t.Context(),
		newPagedClient(t, srv),
		"/items",
		url.Values{},
		nil,
		helpers.WithMaxPages(3),
	)

	drainSeqForTest(seq)
	err := errFn()
	if !errors.Is(err, helpers.ErrMaxPagesExceeded) {
		t.Error("expected max pages error")
	}
	var pagedErr *helpers.PaginationError
	if !errors.As(err, &pagedErr) {
		t.Error("expected typed pagination error")
	}
	if requests != 3 {
		t.Error("depth cap must stop at the configured bound")
	}
}

func TestGetPagedDataDefaultMaxPagesIsFinite(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"paging":{"next_cursor":"same"}}`))
	}))
	defer srv.Close()

	seq, errFn := helpers.GetPagedData[int](
		t.Context(),
		newPagedClient(t, srv),
		"/items",
		url.Values{},
		nil,
	)

	drainSeqForTest(seq)
	if err := errFn(); !errors.Is(err, helpers.ErrCursorCycle) {
		t.Error("default config must still guard cursor cycles")
	}
}
func drainSeqForTest[T any](seq iter.Seq[T]) int {
	count := 0
	for range seq {
		count++
	}

	return count
}

func newPagedClient(t *testing.T, srv *httptest.Server) *restkit.Client {
	t.Helper()

	client, err := restkit.NewClient(restkit.Config{
		Client:  srv.Client(),
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatal("failed to create client")
	}

	return client
}
