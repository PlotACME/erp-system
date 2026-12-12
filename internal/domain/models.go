package domain

const (
	RoleAdmin = "admin"
	RoleStaff = "staff"

	StatusActive   = "active"
	StatusArchived = "archived"

	OrderPending   = "pending"
	OrderConfirmed = "confirmed"
	OrderFulfilled = "fulfilled"
	OrderCancelled = "cancelled"
)

// User is the authenticated person operating ACME-ERP.
type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Name         string `json:"name"`
	Role         string `json:"role"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"createdAt"`
}

// ProductFamily groups related products.
type ProductFamily struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ProductCount int    `json:"productCount"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

// Product is an item offered by ACME. Category mirrors the business object
// specialisations of Product: Everyday Goods, Explosives & Weapons and
// Vehicles & Gadgets.
type Product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Description string `json:"description"`
	Category    string `json:"category"`
	FamilyID    string `json:"familyId,omitempty"`
	FamilyName  string `json:"familyName,omitempty"`
	PriceCents  int64  `json:"priceCents"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type ProductInput struct {
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Description string `json:"description"`
	Category    string `json:"category"`
	FamilyID    string `json:"familyId"`
	PriceCents  int64  `json:"priceCents"`
	Currency    string `json:"currency"`
	Stock       int    `json:"stock"`
	Status      string `json:"status"`
}

type ProductFilter struct {
	Search   string
	FamilyID string
	Category string
	Status   string
	Page     int
	PageSize int
}

type ProductList struct {
	Items    []Product `json:"items"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
}

type OrderItem struct {
	ID             string `json:"id"`
	ProductID      string `json:"productId"`
	ProductName    string `json:"productName"`
	SKU            string `json:"sku"`
	UnitPriceCents int64  `json:"unitPriceCents"`
	Quantity       int    `json:"quantity"`
	SubtotalCents  int64  `json:"subtotalCents"`
}

type Order struct {
	ID            string      `json:"id"`
	OrderNumber   string      `json:"orderNumber"`
	CustomerName  string      `json:"customerName"`
	CustomerEmail string      `json:"customerEmail"`
	Status        string      `json:"status"`
	Notes         string      `json:"notes"`
	TotalCents    int64       `json:"totalCents"`
	Currency      string      `json:"currency"`
	Items         []OrderItem `json:"items"`
	CreatedAt     string      `json:"createdAt"`
	UpdatedAt     string      `json:"updatedAt"`
}

type OrderItemInput struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type OrderInput struct {
	CustomerName  string           `json:"customerName"`
	CustomerEmail string           `json:"customerEmail"`
	Notes         string           `json:"notes"`
	Items         []OrderItemInput `json:"items"`
}

type DashboardSummary struct {
	ProductCount      int          `json:"productCount"`
	FamilyCount       int          `json:"familyCount"`
	OrderCount        int          `json:"orderCount"`
	PendingOrderCount int          `json:"pendingOrderCount"`
	RevenueCents      int64        `json:"revenueCents"`
	LowStockCount     int          `json:"lowStockCount"`
	RecentOrders      []Order      `json:"recentOrders"`
	LowStockProducts  []Product    `json:"lowStockProducts"`
	OrdersByStatus    []StatusStat `json:"ordersByStatus"`
}

type StatusStat struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}
