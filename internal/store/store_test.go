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
