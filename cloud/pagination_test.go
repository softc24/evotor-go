package cloud_test

import (
	"errors"
	"iter"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/softc24/evotor-go/cloud"
	"github.com/softc24/evotor-go/helpers"
)

const (
	paginationToken = "synthetic-token"
	paginationStore = "store-1"
)

func TestPagedGetPreservesAcceptHeader(t *testing.T) {
	t.Parallel()

	var accepts []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accepts = append(accepts, r.Header.Get("Accept"))
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Query().Get("cursor") == "" {
			_, _ = w.Write([]byte(`{"items":[{"code":"1001"}],"paging":{"next_cursor":"c2"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"code":"1002"}],"paging":{"next_cursor":""}}`))
	}))
	defer srv.Close()

	client, err := cloud.NewClient(cloud.ClientConfig{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	})
	if err != nil {
		t.Fatal("failed to create client")
	}

	seq, errFn := client.GetDocuments(t.Context(), paginationToken, paginationStore, 0, 0, "")
	count := drainSeqForCloudPaging(seq)
	err = errFn()
	if err != nil {
		t.Fatal("paged get failed")
	}
	if count != 2 {
		t.Error("unexpected item count")
	}
	if len(accepts) != 2 {
		t.Fatal("unexpected request count")
	}
	for i := range accepts {
		if accepts[i] != "application/vnd.evotor.v2+json;charset=UTF-8" {
			t.Error("Accept header must keep the charset suffix")
		}
	}
}

func TestPagedGetReturnsTypedCycleError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"paging":{"next_cursor":"same"}}`))
	}))
	defer srv.Close()

	client, err := cloud.NewClient(cloud.ClientConfig{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	})
	if err != nil {
		t.Fatal("failed to create client")
	}

	seq, errFn := client.GetDocuments(t.Context(), paginationToken, paginationStore, 0, 0, "")
	drainSeqForCloudPaging(seq)
	err = errFn()
	if !errors.Is(err, helpers.ErrCursorCycle) {
		t.Error("expected cursor cycle error from paged get")
	}
}

func TestGetDocumentsForwardsMaxPages(t *testing.T) {
	t.Parallel()

	requests := 0
	cursor := "c1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"paging":{"next_cursor":"` + cursor + `"}}`))
		cursor += "x"
	}))
	defer srv.Close()

	client, err := cloud.NewClient(cloud.ClientConfig{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	})
	if err != nil {
		t.Fatal("failed to create client")
	}

	seq, errFn := client.GetDocuments(t.Context(), paginationToken, paginationStore, 0, 0, "", helpers.WithMaxPages(3))
	drainSeqForCloudPaging(seq)
	err = errFn()
	if !errors.Is(err, helpers.ErrMaxPagesExceeded) {
		t.Error("expected max pages error from documents read")
	}
	if requests != 3 {
		t.Error("depth cap must stop at the configured bound")
	}
}

func TestGetProductsForwardsMaxPages(t *testing.T) {
	t.Parallel()

	requests := 0
	cursor := "c1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"paging":{"next_cursor":"` + cursor + `"}}`))
		cursor += "x"
	}))
	defer srv.Close()

	client, err := cloud.NewClient(cloud.ClientConfig{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	})
	if err != nil {
		t.Fatal("failed to create client")
	}

	seq, errFn := client.GetProducts(
		t.Context(),
		paginationToken,
		paginationStore,
		0,
		false,
		nil,
		nil,
		helpers.WithMaxPages(3),
	)
	for range seq {
	}
	err = errFn()
	if !errors.Is(err, helpers.ErrMaxPagesExceeded) {
		t.Error("expected max pages error from products read")
	}
	if requests != 3 {
		t.Error("depth cap must stop at the configured bound")
	}
}

func drainSeqForCloudPaging(seq iter.Seq[cloud.Document]) int {
	count := 0
	for range seq {
		count++
	}

	return count
}
