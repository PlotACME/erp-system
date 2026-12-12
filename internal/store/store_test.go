package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/acme/erp/internal/auth"
	"github.com/acme/erp/internal/domain"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "erp.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.Seed(context.Background(), struct {
		AdminEmail    string
		AdminName     string
		AdminPassword string
	}{
		AdminEmail: "admin@example.test", AdminName: "Test Admin", AdminPassword: "secret",
	}); err != nil {
		t.Fatalf("seed store: %v", err)
	}
	return st
}

func TestSeedAndAuthentication(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()

	user, err := st.GetUserByEmail(ctx, "admin@example.test")
	if err != nil {
		t.Fatalf("get admin: %v", err)
	}
	if !auth.CheckPassword(user.PasswordHash, "secret") {
		t.Fatal("admin password did not verify")
	}
	if user.Role != domain.RoleAdmin {
		t.Fatalf("admin role = %q", user.Role)
	}

	products, err := st.ListProducts(ctx, domain.ProductFilter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list products: %v", err)
	}
	if products.Total == 0 || len(products.Items) == 0 {
		t.Fatal("expected seeded products")
	}
}

func TestProductFamiliesAndProducts(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()

	family, err := st.CreateProductFamily(ctx, FamilyInput{Name: "Test Family", Description: "Testing"})
	if err != nil {
		t.Fatalf("create family: %v", err)
	}
	if family.ProductCount != 0 {
		t.Fatalf("new family product count = %d", family.ProductCount)
	}

	product, err := st.CreateProduct(ctx, domain.ProductInput{
		Name: "Test Widget", SKU: "TW-1", Category: "Everyday Goods", FamilyID: family.ID,
		PriceCents: 1250, Currency: "USD", Stock: 7, Status: domain.StatusActive,
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	if product.FamilyName != family.Name {
		t.Fatalf("product family name = %q", product.FamilyName)
	}

	updated, err := st.UpdateProduct(ctx, product.ID, domain.ProductInput{
		Name: "Test Widget Pro", SKU: "TW-1", Category: "Vehicles & Gadgets", FamilyID: family.ID,
		PriceCents: 2500, Currency: "USD", Stock: 2, Status: domain.StatusActive,
	})
	if err != nil {
		t.Fatalf("update product: %v", err)
	}
	if updated.PriceCents != 2500 || updated.Name != "Test Widget Pro" {
		t.Fatalf("unexpected updated product: %+v", updated)
	}

	list, err := st.ListProducts(ctx, domain.ProductFilter{Search: "Widget Pro", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("search products: %v", err)
	}
	if list.Total != 1 || list.Items[0].ID != product.ID {
		t.Fatalf("search result = %+v", list)
	}

	if _, err := st.CreateProduct(ctx, domain.ProductInput{
		Name: "Duplicate SKU", SKU: "TW-1", Category: "Everyday Goods", PriceCents: 1,
		Currency: "USD", Status: domain.StatusActive,
	}); err == nil {
		t.Fatal("expected duplicate SKU to fail")
	}
}

func TestOrdersAndDashboard(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	products, err := st.ListProducts(ctx, domain.ProductFilter{Page: 1, PageSize: 1})
	if err != nil {
		t.Fatalf("list products: %v", err)
	}
	product := products.Items[0]

	order, err := st.CreateOrder(ctx, domain.OrderInput{
		CustomerName: "Test Customer", CustomerEmail: "customer@example.test",
		Items: []domain.OrderItemInput{{ProductID: product.ID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.TotalCents != product.PriceCents*2 {
		t.Fatalf("order total = %d, want %d", order.TotalCents, product.PriceCents*2)
	}
	if len(order.Items) != 1 || order.Items[0].Quantity != 2 {
		t.Fatalf("order items = %+v", order.Items)
	}

	updated, err := st.UpdateOrderStatus(ctx, order.ID, domain.OrderConfirmed)
	if err != nil {
		t.Fatalf("update order status: %v", err)
	}
	if updated.Status != domain.OrderConfirmed {
		t.Fatalf("order status = %q", updated.Status)
	}

	summary, err := st.Dashboard(ctx)
	if err != nil {
		t.Fatalf("dashboard: %v", err)
	}
	if summary.OrderCount < 4 || summary.ProductCount == 0 || summary.RevenueCents == 0 {
		t.Fatalf("unexpected dashboard: %+v", summary)
	}
}
