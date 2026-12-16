package cloud_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/softc24/evotor-go/cloud"
)

const (
	productsPath           = "/stores/store-1/products"
	productGroupsPath      = "/stores/store-1/product-groups"
	deletePath             = "/stores/store-1/products"
	bulkTaskID             = "bulk-1"
	bulkMax                = 5000
	deleteMax              = 1000
	goldenProductJSON      = `{"type":"NORMAL","name":"Product-01","code":"1001","price":123.12,"quantity":12.345,"measure_name":"pcs","tax":"VAT_18","allow_to_sell":true,"id":"client-1","store_id":"","user_id":"","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`
	goldenProductGroupJSON = `{"id":"client-1","name":"Group-01","code":"00026","store_id":"","user_id":"","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`
)

func TestUpsertProductsContract(t *testing.T) {
	t.Parallel()

	const response = `{"id":"bulk-1","type":"product","status":"ACCEPTED","modified_at":"2026-01-01T00:00:00Z"}`

	srv, record := newWriteServer(t, http.StatusAccepted, response, false)
	client := newCloudTestClient(t, srv)

	task, err := client.UpsertProducts(t.Context(), "synthetic-token", "store-1", []cloud.Product{goldenProduct()})
	if err != nil {
		t.Fatal("upsert failed")
	}
	if task.ID != bulkTaskID || task.Status != cloud.BulkTaskStatusAccepted {
		t.Error("unexpected bulk task response")
	}
	if record.method != http.MethodPut {
		t.Error("expected PUT")
	}
	if record.path != productsPath {
		t.Error("unexpected path")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
	if got := record.headers.Get("Content-Type"); got != "application/vnd.evotor.v2+bulk+json" {
		t.Error("unexpected bulk Content-Type")
	}
	if string(record.body) != "["+goldenProductJSON+"]" {
		t.Error("body bytes mismatch")
	}
}

func TestUpsertProductsBatchBoundary(t *testing.T) {
	t.Parallel()

	srv, record := newWriteServer(t, http.StatusAccepted, `{"id":"bulk-1"}`, false)
	client := newCloudTestClient(t, srv)

	products := make([]cloud.Product, bulkMax)
	for i := range products {
		products[i] = goldenProduct()
		products[i].Code = strconv.Itoa(i)
	}

	_, err := client.UpsertProducts(t.Context(), "synthetic-token", "store-1", products)
	if err != nil {
		t.Fatal("max batch upsert failed")
	}
	var got []cloud.Product
	err = json.Unmarshal(record.body, &got)
	if err != nil {
		t.Fatal("decode batch failed")
	}
	if len(got) != bulkMax {
		t.Error("unexpected batch size")
	}
}

func TestUpsertProductsRejectsOversizeBatch(t *testing.T) {
	t.Parallel()

	srv, _ := newWriteServer(t, http.StatusAccepted, `{"id":"bulk-1"}`, false)
	client := newCloudTestClient(t, srv)

	products := make([]cloud.Product, bulkMax+1)
	for i := range products {
		products[i] = goldenProduct()
	}

	_, err := client.UpsertProducts(t.Context(), "synthetic-token", "store-1", products)
	if !errors.Is(err, cloud.ErrInvalidBatch) {
		t.Error("expected ErrInvalidBatch for oversize bulk")
	}
}

func TestUpsertProductGroupsContract(t *testing.T) {
	t.Parallel()

	const response = `{"id":"bulk-1","type":"product-group","status":"ACCEPTED","modified_at":"2026-01-01T00:00:00Z"}`

	srv, record := newWriteServer(t, http.StatusAccepted, response, false)
	client := newCloudTestClient(t, srv)

	task, err := client.UpsertProductGroups(
		t.Context(), "synthetic-token", "store-1", []cloud.ProductGroup{goldenProductGroup()},
	)
	if err != nil {
		t.Fatal("upsert failed")
	}
	if task.ID != bulkTaskID || task.Status != cloud.BulkTaskStatusAccepted {
		t.Error("unexpected bulk task response")
	}
	if record.method != http.MethodPut {
		t.Error("expected PUT")
	}
	if record.path != productGroupsPath {
		t.Error("unexpected path")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
	if got := record.headers.Get("Content-Type"); got != "application/vnd.evotor.v2+bulk+json" {
		t.Error("unexpected bulk Content-Type")
	}
	if string(record.body) != "["+goldenProductGroupJSON+"]" {
		t.Error("body bytes mismatch")
	}
}

func TestUpsertProductGroupsBatchBoundary(t *testing.T) {
	t.Parallel()

	srv, record := newWriteServer(t, http.StatusAccepted, `{"id":"bulk-1"}`, false)
	client := newCloudTestClient(t, srv)

	groups := make([]cloud.ProductGroup, bulkMax)
	for i := range groups {
		groups[i] = goldenProductGroup()
		groups[i].ID = strconv.Itoa(i)
	}

	_, err := client.UpsertProductGroups(t.Context(), "synthetic-token", "store-1", groups)
	if err != nil {
		t.Fatal("max batch upsert failed")
	}
	var got []cloud.ProductGroup
	err = json.Unmarshal(record.body, &got)
	if err != nil {
		t.Fatal("decode batch failed")
	}
	if len(got) != bulkMax {
		t.Error("unexpected batch size")
	}
}

func TestUpsertProductGroupsRejectsOversizeBatch(t *testing.T) {
	t.Parallel()

	srv, _ := newWriteServer(t, http.StatusAccepted, `{"id":"bulk-1"}`, false)
	client := newCloudTestClient(t, srv)

	groups := make([]cloud.ProductGroup, bulkMax+1)
	for i := range groups {
		groups[i] = goldenProductGroup()
	}

	_, err := client.UpsertProductGroups(t.Context(), "synthetic-token", "store-1", groups)
	if !errors.Is(err, cloud.ErrInvalidBatch) {
		t.Error("expected ErrInvalidBatch for oversize bulk")
	}
}

func TestUpsertProductGroupsRejectsEmptyBatch(t *testing.T) {
	t.Parallel()

	srv, _ := newWriteServer(t, http.StatusAccepted, `{"id":"bulk-1"}`, false)
	client := newCloudTestClient(t, srv)

	_, err := client.UpsertProductGroups(t.Context(), "synthetic-token", "store-1", nil)
	if !errors.Is(err, cloud.ErrInvalidBatch) {
		t.Error("expected ErrInvalidBatch for empty bulk")
	}
}

func TestDeleteProductsContract(t *testing.T) {
	t.Parallel()

	srv, record := newWriteServer(t, http.StatusNoContent, "", false)
	client := newCloudTestClient(t, srv)

	ids := []string{"id-1", "id-2"}
	err := client.DeleteProducts(t.Context(), "synthetic-token", "store-1", ids)
	if err != nil {
		t.Fatal("delete failed")
	}
	if record.method != http.MethodDelete {
		t.Error("expected DELETE")
	}
	if record.path != deletePath {
		t.Error("unexpected path")
	}
	if got := record.query; !strings.Contains(got, "id=") || !strings.Contains(got, "id-1%2Cid-2") {
		t.Error("expected comma-joined ids in query")
	}
	if len(record.body) != 0 {
		t.Error("delete body must be empty")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
	if got := record.headers.Get("Content-Type"); got != "" {
		t.Error("delete must not set Content-Type")
	}
}

func TestDeleteProductsRejectsOversizeIDList(t *testing.T) {
	t.Parallel()

	srv, _ := newWriteServer(t, http.StatusNoContent, "", false)
	client := newCloudTestClient(t, srv)

	ids := make([]string, deleteMax+1)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}

	err := client.DeleteProducts(t.Context(), "synthetic-token", "store-1", ids)
	if !errors.Is(err, cloud.ErrInvalidBatch) {
		t.Error("expected ErrInvalidBatch for oversize id list")
	}
}

func TestGetBulkTaskStatus(t *testing.T) {
	t.Parallel()

	const response = `{"id":"bulk-1","type":"product","status":"COMPLETED","modified_at":"2026-01-01T00:00:00Z"}`

	srv, record := newWriteServer(t, http.StatusOK, response, false)
	client := newCloudTestClient(t, srv)

	status, err := client.GetBulkTaskStatus(t.Context(), "synthetic-token", bulkTaskID)
	if err != nil {
		t.Fatal("bulk status failed")
	}
	if status != cloud.BulkTaskStatusCompleted {
		t.Error("unexpected bulk task status")
	}
	if record.method != http.MethodGet {
		t.Error("expected GET")
	}
	if record.path != "/bulks/"+bulkTaskID {
		t.Error("unexpected path")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
}

func TestClearAllProductsException(t *testing.T) {
	t.Parallel()

	srv, record := newWriteServer(t, http.StatusOK, `{}`, true)
	client := newCloudTestClient(t, srv)

	err := client.ClearAllProducts(t.Context(), "synthetic-token", "store-1")
	if err != nil {
		t.Fatal("clear-all failed")
	}
	if record.method != http.MethodPost {
		t.Error("expected POST")
	}
	if record.path != "/api/v1/inventories/stores/store-1/products/delete" {
		t.Error("unexpected v1 clear path")
	}
	if string(record.body) != "[]" {
		t.Error("clear-all body must be []")
	}
	assertSingleAuthHeader(t, record.headers)
	if got := record.headers.Get("Accept"); got != legacyAcceptHeader {
		t.Error("unexpected v1 Accept header")
	}
	if got := record.headers.Get("Content-Type"); got != "application/json" {
		t.Error("unexpected v1 Content-Type header")
	}
}

func TestBulkTaskModifiedAtCloudTimestamps(t *testing.T) {
	t.Parallel()

	want := time.Date(2018, 4, 25, 12, 6, 21, 523000000, time.UTC)
	tests := []struct {
		name  string
		value string
	}{
		{name: "cloud offset", value: "2018-04-25T12:06:21.523+0000"},
		{name: "rfc3339 z", value: "2018-04-25T12:06:21.523Z"},
		{name: "rfc3339 offset", value: "2018-04-25T12:06:21.523+00:00"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			payload := `{"id":"bulk-1","type":"product","status":"COMPLETED","modified_at":"` + tc.value + `"}`
			var task cloud.BulkTask
			if err := json.Unmarshal([]byte(payload), &task); err != nil {
				t.Fatal("failed to decode bulk task")
			}
			if !task.ModifiedAt.Equal(want) {
				t.Error("unexpected modified_at")
			}
		})
	}
}

func TestBulkTaskModifiedAtEmptyAndInvalid(t *testing.T) {
	t.Parallel()

	var empty cloud.BulkTask
	if err := json.Unmarshal([]byte(`{"modified_at":""}`), &empty); err != nil {
		t.Fatal("empty modified_at must not fail")
	}
	if !empty.ModifiedAt.IsZero() {
		t.Error("empty modified_at must remain unset")
	}

	var invalid cloud.BulkTask
	payload := `{"modified_at":"2018-04-25T12:06:21.523+000"}`
	if err := json.Unmarshal([]byte(payload), &invalid); err == nil {
		t.Error("invalid modified_at must return an error")
	}
}

func TestProductMarshalBytes(t *testing.T) {
	t.Parallel()

	body, err := json.Marshal(goldenProduct())
	if err != nil {
		t.Fatal("marshal failed")
	}
	if string(body) != goldenProductJSON {
		t.Error("product wire bytes mismatch")
	}
}

func TestContextIsHonored(t *testing.T) {
	t.Parallel()

	srv, record := newWriteServer(t, http.StatusAccepted, `{"id":"bulk-1"}`, false)
	client := newCloudTestClient(t, srv)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := client.UpsertProducts(ctx, "synthetic-token", "store-1", []cloud.Product{goldenProduct()})
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
	if record.method != "" {
		t.Error("cancelled request must not reach the server")
	}
}

type writeRecord struct {
	method  string
	path    string
	query   string
	headers http.Header
	body    []byte
}

func decimalPtr[T cloud.Precision](value int64) *cloud.Decimal[T] {
	decimal := cloud.NewDecimalForTest[T](value)

	return &decimal
}

func goldenProductGroup() cloud.ProductGroup {
	return cloud.ProductGroup{
		ID:      "client-1",
		Name:    "Group-01",
		Code:    "00026",
		StoreID: "",
	}
}

func goldenProduct() cloud.Product {
	return cloud.Product{
		Type:              "NORMAL",
		Name:              "Product-01",
		Code:              "1001",
		Price:             cloud.NewDecimalForTest[cloud.Price](12312),
		CostPrice:         nil,
		Quantity:          decimalPtr[cloud.Quantity](12345),
		MeasureName:       "pcs",
		IsExcisable:       false,
		IsAgeLimited:      false,
		Tax:               "VAT_18",
		AllowToSell:       true,
		Description:       "",
		ArticleNumber:     "",
		ParentID:          "",
		Barcodes:          nil,
		AttributesChoices: nil,
		ID:                "client-1",
		StoreID:           "",
		UserID:            "",
		CreatedAt:         time.Time{},
		UpdatedAt:         time.Time{},
	}
}

func newWriteServer(t *testing.T, status int, response string, warning bool) (*httptest.Server, *writeRecord) {
	t.Helper()

	record := &writeRecord{method: "", path: "", query: "", headers: nil, body: nil}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error("failed to read request body")
		}
		record.method = r.Method
		record.path = r.URL.Path
		record.query = r.URL.RawQuery
		record.headers = r.Header.Clone()
		record.body = body
		if warning {
			w.Header().Set("Warning", `299 Evotor "deprecated path"`)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)

	return srv, record
}
