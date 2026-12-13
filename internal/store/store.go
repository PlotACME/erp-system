// Package store provides the in-memory repository the APIs read and write.
//
// The model names no database, so the delivery keeps its data objects in
// memory and seeds them with the categories the model defines.
package store

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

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
	orders     map[int64]*model.Order

	nextUserID     int
	nextCategoryID int
	nextProductID  int
	nextOrderID    int64
}

// New returns a Store seeded with the product categories the model defines
// and a demo product manager account.
func New() *Store {
	s := &Store{
		users:      map[int]*model.User{},
		categories: map[int]*model.ProductCategory{},
		products:   map[int]*model.Product{},
		orders:     map[int64]*model.Order{},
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
		{Slug: "acme-tote-01", Name: "Everyday Tote", SKU: "ACME-TOTE-01", Description: "A sturdy, unbleached cotton tote with reinforced handles and room for the daily essentials.", Price: 48.00, Currency: "USD", Stock: 24, CategoryID: 1},
		{Slug: "acme-mug-02", Name: "Stoneware Mug", SKU: "ACME-MUG-02", Description: "Hand-glazed stoneware with a comfortable handle and a warm, speckled finish.", Price: 22.00, Currency: "USD", Stock: 64, CategoryID: 1},
		{Slug: "acme-throw-03", Name: "Linen Throw", SKU: "ACME-THROW-03", Description: "A lightweight, breathable linen throw woven in a soft natural palette.", Price: 89.00, Currency: "USD", Stock: 12, CategoryID: 1},
		{Slug: "acme-multitool-04", Name: "Pocket Multitool", SKU: "ACME-MULTITOOL-04", Description: "Ten essential tools in a compact stainless-steel frame that fits in your pocket.", Price: 54.00, Currency: "USD", Stock: 38, CategoryID: 3},
		{Slug: "acme-powerbank-05", Name: "Solar Power Bank", SKU: "ACME-POWERBANK-05", Description: "A rugged 20,000 mAh power bank with fold-out solar charging panels for off-grid days.", Price: 79.00, Currency: "USD", Stock: 17, CategoryID: 3},
		{Slug: "acme-dashcam-06", Name: "Compact Dash Cam", SKU: "ACME-DASHCAM-06", Description: "A discreet 1440p dash cam with night vision and reliable loop recording.", Price: 129.00, Currency: "USD", Stock: 9, CategoryID: 3},
		{Slug: "acme-flares-07", Name: "Signal Flare Pack", SKU: "ACME-FLARES-07", Description: "A weatherproof three-pack of long-burning signal flares for outdoor safety.", Price: 34.00, Currency: "USD", Stock: 45, CategoryID: 2},
		{Slug: "acme-case-08", Name: "Range Safety Case", SKU: "ACME-CASE-08", Description: "A lockable, impact-resistant case sized for tools and range accessories.", Price: 67.00, Currency: "USD", Stock: 21, CategoryID: 2},
		{Slug: "acme-compass-09", Name: "Precision Compass", SKU: "ACME-COMPASS-09", Description: "A luminous, shock-resistant compass with a machined aluminum bezel.", Price: 42.00, Currency: "USD", Stock: 30, CategoryID: 2},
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

// CreateOrder prices an order from the product catalog and stores it.
func (s *Store) CreateOrder(input model.CreateOrderRequest) (*model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	customerName := strings.TrimSpace(input.Customer.Name)
	customerEmail := strings.ToLower(strings.TrimSpace(input.Customer.Email))
	shipping := model.ShippingAddress{
		Address:    strings.TrimSpace(input.Shipping.Address),
		City:       strings.TrimSpace(input.Shipping.City),
		PostalCode: strings.TrimSpace(input.Shipping.PostalCode),
		Country:    strings.TrimSpace(input.Shipping.Country),
	}

	if customerName == "" || customerEmail == "" {
		return nil, fmt.Errorf("%w: customer name and email are required", ErrConflict)
	}
	if shipping.Address == "" || shipping.City == "" || shipping.PostalCode == "" || shipping.Country == "" {
		return nil, fmt.Errorf("%w: a complete shipping address is required", ErrConflict)
	}
	if len(input.Items) == 0 {
		return nil, fmt.Errorf("%w: order needs at least one item", ErrConflict)
	}
	if len(input.Items) > 50 {
		return nil, fmt.Errorf("%w: order has too many items", ErrConflict)
	}

	lines := make([]model.OrderItem, 0, len(input.Items))
	var subtotal float64
	currency := "USD"
	for _, item := range input.Items {
		if item.Quantity < 1 || item.Quantity > 99 {
			return nil, fmt.Errorf("%w: item quantity must be between 1 and 99", ErrConflict)
		}
		product, err := s.productForOrderLocked(item.ProductID)
		if err != nil {
			return nil, err
		}
		lineTotal := product.Price * float64(item.Quantity)
		subtotal += lineTotal
		currency = product.Currency
		lines = append(lines, model.OrderItem{
			ProductID: product.Slug,
			Name:      product.Name,
			UnitPrice: product.Price,
			Quantity:  item.Quantity,
			LineTotal: roundMoney(lineTotal),
			Currency:  product.Currency,
		})
	}

	s.nextOrderID++
	id := s.nextOrderID
	now := time.Now().UTC()
	order := &model.Order{
		ID:     id,
		Number: fmt.Sprintf("ORD-%s-%04d", now.Format("20060102"), id),
		Status: model.OrderProcessing,
		Customer: model.OrderCustomer{
			Name:  customerName,
			Email: customerEmail,
		},
		Shipping: shipping,
		Items:    lines,
		Subtotal: roundMoney(subtotal),
		Total:    roundMoney(subtotal),
		Currency: currency,
		PlacedAt: now.Unix(),
	}
	s.orders[id] = cloneOrder(order)
	return cloneOrder(order), nil
}

// ListOrders returns orders newest first, optionally filtered by customer email.
func (s *Store) ListOrders(customerEmail string) []*model.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	email := strings.ToLower(strings.TrimSpace(customerEmail))
	out := make([]*model.Order, 0, len(s.orders))
	for _, order := range s.orders {
		if email == "" || strings.EqualFold(order.Customer.Email, email) {
			out = append(out, cloneOrder(order))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PlacedAt == out[j].PlacedAt {
			return out[i].ID > out[j].ID
		}
		return out[i].PlacedAt > out[j].PlacedAt
	})
	return out
}

// GetOrder returns a single order.
func (s *Store) GetOrder(id int64) (*model.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	order, ok := s.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneOrder(order), nil
}

// UpdateOrderStatus changes an order's workflow status.
func (s *Store) UpdateOrderStatus(id int64, status string) (*model.Order, error) {
	switch status {
	case model.OrderProcessing, model.OrderConfirmed, model.OrderFulfilled, model.OrderCancelled:
	default:
		return nil, fmt.Errorf("%w: invalid order status", ErrConflict)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	order, ok := s.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	order.Status = status
	return cloneOrder(order), nil
}

func (s *Store) productForOrderLocked(productID string) (*model.Product, error) {
	productID = strings.TrimSpace(productID)
	for _, product := range s.products {
		if product.Slug == productID {
			return product, nil
		}
	}
	if id, err := strconv.Atoi(productID); err == nil {
		if product, ok := s.products[id]; ok {
			return product, nil
		}
	}
	return nil, fmt.Errorf("%w: product %s", ErrNotFound, productID)
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}

func cloneOrder(o *model.Order) *model.Order {
	c := *o
	c.Items = append([]model.OrderItem(nil), o.Items...)
	return &c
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
