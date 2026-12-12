package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/acme/erp/internal/auth"
	"github.com/acme/erp/internal/store"
)

type testAPI struct {
	e     *echo.Echo
	store *store.Store
}

func newTestAPI(t *testing.T) testAPI {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.Seed(context.Background(), struct {
		AdminEmail    string
		AdminName     string
		AdminPassword string
	}{AdminEmail: "admin@example.test", AdminName: "Admin", AdminPassword: "secret"}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	assets := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<!doctype html><title>ACME-ERP</title>")},
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return testAPI{
		e:     New(st, auth.NewManager("test-secret", time.Hour), assets, logger),
		store: st,
	}
}

func (a testAPI) request(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.e.ServeHTTP(rec, req)
	return rec
}

func (a testAPI) login(t *testing.T) string {
	t.Helper()
	rec := a.request(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email": "admin@example.test", "password": "secret",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	if response.Token == "" {
		t.Fatal("expected login token")
	}
	return response.Token
}

func TestHealthAndProtectedRoutes(t *testing.T) {
	a := newTestAPI(t)
	if rec := a.request(t, http.MethodGet, "/api/health", "", nil); rec.Code != http.StatusOK {
		t.Fatalf("health status = %d", rec.Code)
	}
	if rec := a.request(t, http.MethodGet, "/api/products", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized products status = %d", rec.Code)
	}
}

func TestLoginAndProducts(t *testing.T) {
	a := newTestAPI(t)
	token := a.login(t)

	rec := a.request(t, http.MethodPost, "/api/products", token, map[string]any{
		"name": "API Widget", "sku": "api-1", "category": "Everyday Goods",
		"priceCents": 999, "currency": "usd", "stock": 4, "status": "active",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create product status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = a.request(t, http.MethodGet, "/api/products?search=API+Widget", token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list products status = %d", rec.Code)
	}
	var list struct {
		Total int `json:"total"`
		Items []struct {
			SKU string `json:"sku"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode products: %v", err)
	}
	if list.Total < 1 || len(list.Items) == 0 || list.Items[0].SKU != "API-1" {
		t.Fatalf("unexpected product list: %+v", list)
	}

	rec = a.request(t, http.MethodGet, "/api/dashboard", token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("dashboard status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestOrdersAndFamilies(t *testing.T) {
	a := newTestAPI(t)
	token := a.login(t)

	rec := a.request(t, http.MethodPost, "/api/product-families", token, map[string]string{
		"name": "API Family", "description": "Created by test",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create family status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var family struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &family); err != nil {
		t.Fatalf("decode family: %v", err)
	}

	rec = a.request(t, http.MethodPost, "/api/products", token, map[string]any{
		"name": "Order Widget", "sku": "ORD-W", "category": "Vehicles & Gadgets",
		"familyId": family.ID, "priceCents": 1500, "currency": "USD", "stock": 10, "status": "active",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create product status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var product struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatalf("decode product: %v", err)
	}

	rec = a.request(t, http.MethodPost, "/api/orders", token, map[string]any{
		"customerName": "API Customer", "customerEmail": "api@example.test",
		"items": []map[string]any{{"productId": product.ID, "quantity": 3}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create order status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var order struct {
		ID         string `json:"id"`
		TotalCents int64  `json:"totalCents"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatalf("decode order: %v", err)
	}
	if order.TotalCents != 4500 {
		t.Fatalf("order total = %d", order.TotalCents)
	}

	rec = a.request(t, http.MethodPatch, "/api/orders/"+order.ID+"/status", token, map[string]string{"status": "confirmed"})
	if rec.Code != http.StatusOK {
		t.Fatalf("update order status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "confirmed") {
		t.Fatalf("unexpected order body: %s", rec.Body.String())
	}
}

func TestSPAFallback(t *testing.T) {
	a := newTestAPI(t)
	for _, path := range []string{"/", "/products", "/products/some-id"} {
		rec := a.request(t, http.MethodGet, path, "", nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ACME-ERP") {
			t.Fatalf("%s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestUnknownAPIReturnsJSONNotFound(t *testing.T) {
	a := newTestAPI(t)
	token := a.login(t)
	rec := a.request(t, http.MethodGet, "/api/does-not-exist", token, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown API status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("unexpected unknown API body: %s", rec.Body.String())
	}
}

func TestOpenAPISpecIsServed(t *testing.T) {
	a := newTestAPI(t)
	rec := a.request(t, http.MethodGet, "/api/openapi.yaml", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("openapi status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "openapi: 3.1.0") {
		t.Fatalf("unexpected openapi body: %s", rec.Body.String())
	}
}
