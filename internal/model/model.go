// Package model holds the domain types of the ACME-ERP application.
//
// The types here mirror the data objects the model defines: Product,
// Product Category and User. Product Category aggregates Product, and
// Authentication accesses User.
package model

// ProductCategory is a category that aggregates products. The seeded
// categories are the specializations of the Product business object:
// Everyday Goods, Explosives & Weapons and Vehicles & Gadgets.
type ProductCategory struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Product is a sellable item that belongs to a ProductCategory.
type Product struct {
	ID          int     `json:"id"`
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	Description string  `json:"description,omitempty"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Stock       int     `json:"stock"`
	CategoryID  int     `json:"categoryId"`
}

// User is an account that Authentication grants access to.
type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Name         string `json:"name"`
	Role         string `json:"role"`
}

// Order statuses used by the Orders API.
const (
	OrderProcessing = "processing"
	OrderConfirmed  = "confirmed"
	OrderFulfilled  = "fulfilled"
	OrderCancelled  = "cancelled"
)

// OrderCustomer is the person placing an order.
type OrderCustomer struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ShippingAddress is where an order is delivered.
type ShippingAddress struct {
	Address    string `json:"address"`
	City       string `json:"city"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// OrderItemInput is a requested product and quantity.
type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int64  `json:"quantity"`
}

// CreateOrderRequest is the Orders API create payload.
type CreateOrderRequest struct {
	Items    []OrderItemInput `json:"items"`
	Customer OrderCustomer    `json:"customer"`
	Shipping ShippingAddress  `json:"shipping"`
}

// OrderItem is a priced order line.
type OrderItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	UnitPrice float64 `json:"unit_price"`
	Quantity  int64   `json:"quantity"`
	LineTotal float64 `json:"line_total"`
	Currency  string  `json:"currency"`
}

// Order is a captured customer order.
type Order struct {
	ID       int64           `json:"id"`
	Number   string          `json:"number"`
	Status   string          `json:"status"`
	Customer OrderCustomer   `json:"customer"`
	Shipping ShippingAddress `json:"shipping"`
	Items    []OrderItem     `json:"items"`
	Subtotal float64         `json:"subtotal"`
	Total    float64         `json:"total"`
	Currency string          `json:"currency"`
	PlacedAt int64           `json:"placed_at"`
}
