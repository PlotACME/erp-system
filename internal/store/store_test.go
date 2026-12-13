package store

import (
	"errors"
	"testing"

	"acme-erp/internal/model"
)

func TestSeededCategories(t *testing.T) {
	s := New()
	cats := s.ListCategories()
	if len(cats) != 3 {
		t.Fatalf("want 3 seeded categories, got %d", len(cats))
	}
	names := map[string]bool{}
	for _, c := range cats {
		names[c.Name] = true
	}
	for _, want := range []string{"Everyday Goods", "Explosives & Weapons", "Vehicles & Gadgets"} {
		if !names[want] {
			t.Errorf("missing seeded category %q", want)
		}
	}
}

func TestProductCRUD(t *testing.T) {
	s := New()
	created, err := s.CreateProduct(&model.Product{Name: "Widget", SKU: "W-1", Price: 9.99, Stock: 3, CategoryID: 1})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected assigned id")
	}

	got, err := s.GetProduct(created.ID)
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}
	if got.Name != "Widget" {
		t.Fatalf("want Widget, got %q", got.Name)
	}

	got.Name = "Widget Pro"
	if _, err := s.UpdateProduct(got.ID, got); err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}
	updated, _ := s.GetProduct(got.ID)
	if updated.Name != "Widget Pro" {
		t.Fatalf("want Widget Pro, got %q", updated.Name)
	}

	if err := s.DeleteProduct(got.ID); err != nil {
		t.Fatalf("DeleteProduct: %v", err)
	}
	if _, err := s.GetProduct(got.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound after delete, got %v", err)
	}
}

func TestProductRequiresExistingCategory(t *testing.T) {
	s := New()
	if _, err := s.CreateProduct(&model.Product{Name: "Orphan", CategoryID: 999}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound for unknown category, got %v", err)
	}
}

func TestCategoryConflict(t *testing.T) {
	s := New()
	if _, err := s.CreateCategory(&model.ProductCategory{Name: "Everyday Goods"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("want ErrConflict for duplicate category, got %v", err)
	}
}

func TestUserConflict(t *testing.T) {
	s := New()
	if _, err := s.CreateUser(&model.User{Username: "manager"}); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if _, err := s.CreateUser(&model.User{Username: "manager"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("want ErrConflict for duplicate username, got %v", err)
	}
}

func TestCreateOrderSnapshotsProductsAndShipping(t *testing.T) {
	s := New()
	order, err := s.CreateOrder(model.CreateOrderRequest{
		Customer: model.OrderCustomer{Name: "  Ada Lovelace ", Email: " Ada@Example.com "},
		Shipping: model.ShippingAddress{
			Address:    " 1 ACME Way ",
			City:       " Springfield ",
			PostalCode: " 12345 ",
			Country:    " United States ",
		},
		Items: []model.OrderItemInput{{ProductID: "acme-tote-01", Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}

	if order.ID == 0 || order.Number == "" {
		t.Fatalf("expected generated id and number, got %+v", order)
	}
	if order.Status != model.OrderProcessing {
		t.Fatalf("want %q, got %q", model.OrderProcessing, order.Status)
	}
	if order.Customer.Name != "Ada Lovelace" || order.Customer.Email != "ada@example.com" {
		t.Fatalf("unexpected customer: %+v", order.Customer)
	}
	if order.Shipping.Address != "1 ACME Way" || order.Shipping.PostalCode != "12345" {
		t.Fatalf("unexpected shipping: %+v", order.Shipping)
	}
	if len(order.Items) != 1 {
		t.Fatalf("want 1 item, got %d", len(order.Items))
	}
	item := order.Items[0]
	if item.ProductID != "acme-tote-01" || item.Name != "Everyday Tote" || item.Quantity != 2 {
		t.Fatalf("unexpected item: %+v", item)
	}
	if item.UnitPrice != 48 || item.LineTotal != 96 || order.Total != 96 {
		t.Fatalf("unexpected totals: item=%+v order=%+v", item, order)
	}

	stored, err := s.GetOrder(order.ID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if stored.Customer.Email != order.Customer.Email || stored.Total != order.Total {
		t.Fatalf("stored order mismatch: %+v", stored)
	}
}

func TestCreateOrderRejectsUnknownProduct(t *testing.T) {
	s := New()
	_, err := s.CreateOrder(model.CreateOrderRequest{
		Customer: model.OrderCustomer{Name: "Ada", Email: "ada@example.com"},
		Shipping: model.ShippingAddress{Address: "1 ACME Way", City: "Springfield", PostalCode: "12345", Country: "US"},
		Items:    []model.OrderItemInput{{ProductID: "missing-product", Quantity: 1}},
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestListOrdersFiltersByCustomer(t *testing.T) {
	s := New()
	create := func(email string) {
		if _, err := s.CreateOrder(model.CreateOrderRequest{
			Customer: model.OrderCustomer{Name: "Customer", Email: email},
			Shipping: model.ShippingAddress{Address: "1 ACME Way", City: "Springfield", PostalCode: "12345", Country: "US"},
			Items:    []model.OrderItemInput{{ProductID: "acme-mug-02", Quantity: 1}},
		}); err != nil {
			t.Fatalf("CreateOrder(%s): %v", email, err)
		}
	}
	create("one@example.com")
	create("two@example.com")

	orders := s.ListOrders("ONE@example.com")
	if len(orders) != 1 || orders[0].Customer.Email != "one@example.com" {
		t.Fatalf("unexpected filtered orders: %+v", orders)
	}
	if all := s.ListOrders(""); len(all) != 2 {
		t.Fatalf("want 2 orders without a filter, got %d", len(all))
	}
}
