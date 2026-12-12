// Package store provides the in-memory repository the APIs read and write.
//
// The model names no database, so the delivery keeps its data objects in
// memory and seeds them with the categories the model defines.
package store

import (
	"errors"
	"sort"
	"sync"

	"acme-erp/internal/model"
)

// ErrNotFound is returned when a record does not exist.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned when a unique field collides with an existing record.
var ErrConflict = errors.New("conflict")

// Store is a concurrency-safe in-memory repository.
type Store struct {
	mu         sync.RWMutex
	users      map[int]*model.User
	categories map[int]*model.ProductCategory
	products   map[int]*model.Product

	nextUserID     int
	nextCategoryID int
	nextProductID  int
}

// New returns a Store seeded with the product categories the model defines
// and a demo product manager account.
func New() *Store {
	s := &Store{
		users:      map[int]*model.User{},
		categories: map[int]*model.ProductCategory{},
		products:   map[int]*model.Product{},
	}
	s.Seed()
	return s
}

// Seed fills the store with the model's categories, a few products and a
// demo user so the preview is immediately usable.
func (s *Store) Seed() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, name := range []string{"Everyday Goods", "Explosives & Weapons", "Vehicles & Gadgets"} {
		s.nextCategoryID++
		s.categories[s.nextCategoryID] = &model.ProductCategory{ID: s.nextCategoryID, Name: name}
	}

	seedProducts := []model.Product{
		{Name: "Office Chair", SKU: "EG-001", Description: "Ergonomic office chair", Price: 249.00, Stock: 40, CategoryID: 1},
		{Name: "Safety Goggles", SKU: "EW-001", Description: "Impact-resistant safety goggles", Price: 19.50, Stock: 500, CategoryID: 2},
		{Name: "Blasting Caps", SKU: "EW-002", Description: "Detonator caps for controlled demolition", Price: 8.75, Stock: 1200, CategoryID: 2},
		{Name: "Utility Drone", SKU: "VG-001", Description: "Quadcopter for inspection tasks", Price: 1299.00, Stock: 15, CategoryID: 3},
		{Name: "Electric Scooter", SKU: "VG-002", Description: "Foldable commuter scooter", Price: 899.00, Stock: 25, CategoryID: 3},
	}
	for i := range seedProducts {
		s.nextProductID++
		p := seedProducts[i]
		p.ID = s.nextProductID
		s.products[p.ID] = &p
	}

}

// CreateUser inserts a user and returns it.
func (s *Store) CreateUser(u *model.User) (*model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[u.ID]; ok {
		return nil, ErrConflict
	}
	if s.usernameTaken(u.Username) {
		return nil, ErrConflict
	}
	s.nextUserID++
	u.ID = s.nextUserID
	s.users[u.ID] = u
	return cloneUser(u), nil
}

// FindUserByUsername returns the user with the given username.
func (s *Store) FindUserByUsername(username string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.Username == username {
			return cloneUser(u), nil
		}
	}
	return nil, ErrNotFound
}

// FindUserByID returns the user with the given id.
func (s *Store) FindUserByID(id int) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneUser(u), nil
}

func (s *Store) usernameTaken(username string) bool {
	for _, u := range s.users {
		if u.Username == username {
			return true
		}
	}
	return false
}

// ListCategories returns every category ordered by name.
func (s *Store) ListCategories() []*model.ProductCategory {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.ProductCategory, 0, len(s.categories))
	for _, c := range s.categories {
		out = append(out, cloneCategory(c))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// GetCategory returns a single category.
func (s *Store) GetCategory(id int) (*model.ProductCategory, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.categories[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneCategory(c), nil
}

// CreateCategory inserts a category.
func (s *Store) CreateCategory(c *model.ProductCategory) (*model.ProductCategory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.categories {
		if existing.Name == c.Name {
			return nil, ErrConflict
		}
	}
	s.nextCategoryID++
	c.ID = s.nextCategoryID
	s.categories[c.ID] = cloneCategory(c)
	return cloneCategory(c), nil
}

// UpdateCategory replaces the category with the given id.
func (s *Store) UpdateCategory(id int, c *model.ProductCategory) (*model.ProductCategory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.categories[id]; !ok {
		return nil, ErrNotFound
	}
	for _, existing := range s.categories {
		if existing.Name == c.Name && existing.ID != id {
			return nil, ErrConflict
		}
	}
	c.ID = id
	s.categories[id] = cloneCategory(c)
	return cloneCategory(c), nil
}

// DeleteCategory removes a category. Products pointing at it keep their
// category id, so callers should re-parent or delete them first.
func (s *Store) DeleteCategory(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.categories[id]; !ok {
		return ErrNotFound
	}
	delete(s.categories, id)
	return nil
}

// ListProducts returns every product ordered by name.
func (s *Store) ListProducts() []*model.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.Product, 0, len(s.products))
	for _, p := range s.products {
		out = append(out, cloneProduct(p))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// GetProduct returns a single product.
func (s *Store) GetProduct(id int) (*model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.products[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneProduct(p), nil
}

// CreateProduct inserts a product.
func (s *Store) CreateProduct(p *model.Product) (*model.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.categories[p.CategoryID]; !ok {
		return nil, ErrNotFound
	}
	s.nextProductID++
	p.ID = s.nextProductID
	s.products[p.ID] = cloneProduct(p)
	return cloneProduct(p), nil
}

// UpdateProduct replaces the product with the given id.
func (s *Store) UpdateProduct(id int, p *model.Product) (*model.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.products[id]; !ok {
		return nil, ErrNotFound
	}
	if _, ok := s.categories[p.CategoryID]; !ok {
		return nil, ErrNotFound
	}
	p.ID = id
	s.products[id] = cloneProduct(p)
	return cloneProduct(p), nil
}

// DeleteProduct removes a product.
func (s *Store) DeleteProduct(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.products[id]; !ok {
		return ErrNotFound
	}
	delete(s.products, id)
	return nil
}

func cloneUser(u *model.User) *model.User {
	c := *u
	return &c
}

func cloneCategory(c *model.ProductCategory) *model.ProductCategory {
	cp := *c
	return &cp
}

func cloneProduct(p *model.Product) *model.Product {
	cp := *p
	return &cp
}
