package cloud_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/softc24/evotor-go/cloud"
	"github.com/softc24/evotor-go/helpers"
)

func TestGetDocumentsMultiPageQueryAndShape(t *testing.T) {
	t.Parallel()

	const pageOne = `{"items":[{"type":"SELL","id":"doc-1","close_date":"2017-01-10T09:33:19.757+0000","body":{}}],"paging":{"next_cursor":"CUR-2"}}`
	const pageTwo = `{"items":[{"type":"PAYBACK","id":"doc-2","close_date":"2017-01-11T09:33:19.757+0000","body":{}}],"paging":{}}`

	srv, record := newReadServer(t, pageOne, pageTwo)
	client := newCloudTestClient(t, srv)

	seq, errFn := client.GetDocuments(t.Context(), "synthetic-token", "store-1", 1000, 2000, "SELL,PAYBACK")
	var documents []cloud.Document
	for doc := range seq {
		documents = append(documents, doc)
	}
	if err := errFn(); err != nil {
		t.Fatal("documents walk failed")
	}
	if len(documents) != 2 {
		t.Fatal("unexpected document count")
	}
	if documents[0].Type != cloud.DocumentTypeSell || documents[0].ID != "doc-1" {
		t.Error("unexpected document mapping")
	}
	want := time.Date(2017, 1, 10, 9, 33, 19, 757000000, time.UTC)
	if !documents[0].CloseDate.Equal(want) {
		t.Error("document close date must parse documented Cloud format")
	}
	if record.method != http.MethodGet || record.path != "/stores/store-1/documents" {
		t.Error("unexpected method or path")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
	if len(record.queries) != 2 {
		t.Fatal("unexpected page count")
	}
	first := record.queries[0]
	if first.Get("since") != "1000" || first.Get("until") != "2000" {
		t.Error("since/until query encoding mismatch")
	}
	if first.Get("type") != "SELL,PAYBACK" {
		t.Error("multiple document types must be comma-joined")
	}
	second := record.queries[1]
	if second.Get("cursor") != "CUR-2" {
		t.Error("cursor must be passed through on page 2")
	}
	if second.Get("since") != "" || second.Get("until") != "" || second.Get("type") != "" {
		t.Error("filters must be sent on page 1 only")
	}
}

func TestGetDocumentsCursorCycleGuard(t *testing.T) {
	t.Parallel()

	const response = `{"items":[],"paging":{"next_cursor":"SAME"}}`

	srv, _ := newReadServer(t, response)
	client := newCloudTestClient(t, srv)

	seq, errFn := client.GetDocuments(t.Context(), "synthetic-token", "store-1", 0, 0, "")
	drainSeq(seq)
	err := errFn()
	if !errors.Is(err, helpers.ErrCursorCycle) {
		t.Error("expected cursor cycle error on documents read")
	}
	var pagedErr *helpers.PaginationError
	if !errors.As(err, &pagedErr) {
		t.Error("expected typed PaginationError")
	}
}

func TestGetStoresShapeAndPaging(t *testing.T) {
	t.Parallel()

	const pageOne = `{"items":[{"id":"store-1","name":"Shop-1","address":"Main St 1","user_id":"user-1","created_at":"2018-04-17T10:11:49.393+0000","updated_at":"2018-07-16T16:00:10.663+0000"}],"paging":{"next_cursor":"NEXT"}}`
	const pageTwo = `{"items":[{"id":"store-2","name":"Shop-2"}],"paging":{}}`

	srv, record := newReadServer(t, pageOne, pageTwo)
	client := newCloudTestClient(t, srv)

	seq, errFn := client.GetStores(t.Context(), "synthetic-token")
	var stores []cloud.Store
	for store := range seq {
		stores = append(stores, store)
	}
	if err := errFn(); err != nil {
		t.Fatal("stores walk failed")
	}
	if len(stores) != 2 {
		t.Fatal("unexpected store count")
	}
	if stores[0].ID != "store-1" || stores[0].Name != "Shop-1" || stores[0].Address != "Main St 1" {
		t.Error("unexpected store mapping")
	}
	want := time.Date(2018, 4, 17, 10, 11, 49, 393000000, time.UTC)
	if !stores[0].CreatedAt.Equal(want) {
		t.Error("store created_at must parse documented Cloud format")
	}
	if record.method != http.MethodGet || record.path != "/stores" {
		t.Error("unexpected method or path")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
	if len(record.queries) != 2 || record.queries[1].Get("cursor") != "NEXT" {
		t.Error("stores cursor must be passed through")
	}
}

// TestGetProductGroupsLiveTimestampShape pins decoding of the live group list
// response: +0000 offsets without a colon, which plain [time.Time] rejects.
func TestGetProductGroupsLiveTimestampShape(t *testing.T) {
	t.Parallel()

	const page = `{"items":[{"parent_id":"1ddea16b-971b-dee5-3798-1b29a7aa2e27","name":"группа1",` +
		`"code":"3","barcodes":[],"id":"8c405347-7002-40ac-a134-b21435fc44c5",` +
		`"store_id":"20260616-C2EA-40A8-8045-911A2711EACB","user_id":"01-000000000443160",` +
		`"created_at":"2026-06-25T04:07:42.506+0000","updated_at":"2026-07-21T08:35:01.030+0000"}],` +
		`"paging":{}}`

	srv, record := newReadServer(t, page)
	client := newCloudTestClient(t, srv)

	seq, errFn := client.GetProductGroups(t.Context(), "synthetic-token", "store-1", 0, false, nil)
	var groups []cloud.ProductGroup
	for group := range seq {
		groups = append(groups, group)
	}
	if err := errFn(); err != nil {
		t.Fatalf("product groups walk failed: %v", err)
	}
	if len(groups) != 1 || groups[0].ID != "8c405347-7002-40ac-a134-b21435fc44c5" ||
		groups[0].Code != "3" || groups[0].Name != "группа1" {
		t.Fatalf("groups = %#v", groups)
	}
	want := time.Date(2026, 6, 25, 4, 7, 42, 506000000, time.UTC)
	if !groups[0].CreatedAt.Equal(want) {
		t.Errorf("group created_at = %s, want %s", groups[0].CreatedAt, want)
	}
	if record.method != http.MethodGet || record.path != "/stores/store-1/product-groups" {
		t.Errorf("unexpected method or path: %s %s", record.method, record.path)
	}
	assertSingleAuthHeader(t, record.headers)
}

type readRecord struct {
	method  string
	path    string
	queries []url.Values
	headers http.Header
}

func newReadServer(t *testing.T, responses ...string) (*httptest.Server, *readRecord) {
	t.Helper()

	record := &readRecord{method: "", path: "", queries: nil, headers: nil}
	page := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		record.method = r.Method
		record.path = r.URL.Path
		record.queries = append(record.queries, r.URL.Query())
		record.headers = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")

		response := responses[min(page, len(responses)-1)]
		page++
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)

	return srv, record
}
