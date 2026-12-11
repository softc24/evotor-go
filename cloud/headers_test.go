package cloud_test

import (
	"context"
	"iter"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/softc24/evotor-go/cloud"
)

const (
	acceptHeader       = "application/vnd.evotor.v2+json;charset=UTF-8"
	legacyAcceptHeader = "application/json"
	cloudToken         = "synthetic-token"
)

func TestCloudSingleAuthHeaderOnCallSites(t *testing.T) {
	t.Parallel()

	for _, site := range authCallSites() {
		t.Run(site.name, func(t *testing.T) {
			t.Parallel()
			runSingleHeaderCallSite(t, site)
		})
	}
}

func TestCloudSingleAuthHeaderOnWriteMethods(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		method string
		path   string
		accept string
		call   func(*cloud.Client) error
	}{
		{
			name:   "UpsertProducts",
			method: http.MethodPut,
			path:   "/stores/store-1/products",
			accept: acceptHeader,
			call: func(c *cloud.Client) error {
				_, err := c.UpsertProducts(
					t.Context(), cloudToken, "store-1", []cloud.Product{goldenProduct()},
				)
				return err
			},
		},
		{
			name:   "DeleteProducts",
			method: http.MethodDelete,
			path:   "/stores/store-1/products",
			accept: acceptHeader,
			call: func(c *cloud.Client) error {
				return c.DeleteProducts(t.Context(), cloudToken, "store-1", []string{"id-1"})
			},
		},
		{
			name:   "GetBulkTaskStatus",
			method: http.MethodGet,
			path:   "/bulks/bulk-1",
			accept: acceptHeader,
			call: func(c *cloud.Client) error {
				_, err := c.GetBulkTaskStatus(t.Context(), cloudToken, "bulk-1")
				return err
			},
		},
		{
			name:   "ClearAllProducts",
			method: http.MethodPost,
			path:   "/api/v1/inventories/stores/store-1/products/delete",
			accept: legacyAcceptHeader,
			call: func(c *cloud.Client) error {
				return c.ClearAllProducts(t.Context(), cloudToken, "store-1")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var gotMethod string
			var gotPath string
			var gotHeaders http.Header

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotHeaders = r.Header.Clone()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			defer srv.Close()

			client := newCloudTestClient(t, srv)
			err := tc.call(client)
			if err != nil {
				t.Fatal("write call failed")
			}
			if gotMethod != tc.method {
				t.Error("unexpected request method")
			}
			if gotPath != tc.path {
				t.Error("unexpected request path")
			}
			if got := gotHeaders.Get("Accept"); got != tc.accept {
				t.Error("unexpected Accept header")
			}
			assertSingleAuthHeader(t, gotHeaders)
		})
	}
}

type authCallSite struct {
	name string
	path string
	call func(context.Context, *cloud.Client, string) error
}

func drainSeq[T any](seq iter.Seq[T]) int {
	count := 0
	for range seq {
		count++
	}

	return count
}

func newCloudTestClient(t *testing.T, srv *httptest.Server) *cloud.Client {
	t.Helper()

	client, err := cloud.NewClient(cloud.ClientConfig{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	})
	if err != nil {
		t.Fatal("failed to create client")
	}

	return client
}

func assertSingleAuthHeader(t *testing.T, headers http.Header) {
	t.Helper()

	values, present := headers["Authorization"]
	if !present {
		t.Error("Authorization header missing")
	} else if len(values) != 1 || values[0] != "Bearer "+cloudToken {
		t.Error("Authorization must carry a Bearer token")
	}

	for name := range headers {
		if strings.Contains(strings.ToLower(name), "authorization") && name != "Authorization" {
			t.Error("unexpected authorization header variant")
		}
	}
}

func authCallSites() []authCallSite {
	return []authCallSite{
		{
			name: "GetDevices",
			path: "/devices",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetDevices(ctx, token)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetStores",
			path: "/stores",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetStores(ctx, token)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetEmployees",
			path: "/employees",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetEmployees(ctx, token)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetEmployee",
			path: "/employees/employee-1",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				_, err := c.GetEmployee(ctx, token, "employee-1")
				return err
			},
		},
		{
			name: "GetRoles",
			path: "/employees/roles",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetRoles(ctx, token)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetDocuments",
			path: "/stores/store-1/documents",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetDocuments(ctx, token, "store-1", 0, 0, "")
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetDocument",
			path: "/stores/store-1/documents/document-1",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				_, err := c.GetDocument(ctx, token, "store-1", "document-1")
				return err
			},
		},
		{
			name: "GetProductGroups",
			path: "/stores/store-1/product-groups",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetProductGroups(ctx, token, "store-1", 0, false, nil)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetProductGroup",
			path: "/stores/store-1/product-groups/group-1",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				_, err := c.GetProductGroup(ctx, token, "store-1", "group-1")
				return err
			},
		},
		{
			name: "GetProducts",
			path: "/stores/store-1/products",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetProducts(ctx, token, "store-1", 0, false, nil, nil)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetProduct",
			path: "/stores/store-1/products/product-1",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				_, err := c.GetProduct(ctx, token, "store-1", "product-1")
				return err
			},
		},
		{
			name: "GetBulkTasks",
			path: "/bulks",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				items, errFn := c.GetBulkTasks(ctx, token, "product", nil)
				drainSeq(items)
				return errFn()
			},
		},
		{
			name: "GetBulkTask",
			path: "/bulks/bulk-1",
			call: func(ctx context.Context, c *cloud.Client, token string) error {
				_, err := c.GetBulkTask(ctx, token, "bulk-1")
				return err
			},
		},
	}
}

func runSingleHeaderCallSite(t *testing.T, site authCallSite) {
	t.Helper()

	var gotMethod string
	var gotHeaders http.Header

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != site.path {
			t.Error("unexpected request path")
		}
		gotMethod = r.Method
		gotHeaders = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[],"paging":{}}`))
	}))
	defer srv.Close()

	client := newCloudTestClient(t, srv)
	err := site.call(t.Context(), client, cloudToken)
	if err != nil {
		t.Fatal("call failed")
	}
	if gotMethod != http.MethodGet {
		t.Error("expected a GET request")
	}
	assertSingleAuthHeader(t, gotHeaders)
	if got := gotHeaders.Get("Accept"); got != acceptHeader {
		t.Error("unexpected Accept header")
	}
}
