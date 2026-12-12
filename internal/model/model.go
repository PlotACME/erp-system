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
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	Description string  `json:"description,omitempty"`
	Price       float64 `json:"price"`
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
