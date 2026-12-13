// Package api wires the REST interfaces the model defines — the Products API,
// the Orders API and Authentication — to the Echo router.
package api

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"acme-erp/internal/auth"
	"acme-erp/internal/model"
	"acme-erp/internal/store"
)

// Server holds the dependencies the handlers need.
type Server struct {
	store *store.Store
	auth  *auth.Service
}

// RegisterRoutes mounts every endpoint on the router.
func RegisterRoutes(e *echo.Echo, st *store.Store, a *auth.Service) {
	s := &Server{store: st, auth: a}

	// Authentication
	e.POST("/api/auth/register", s.register)
	e.POST("/api/auth/login", s.login)
	e.GET("/api/auth/me", s.me, s.requireAuth)

	// Products API
	products := e.Group("/api/products", s.requireAuth)
	products.GET("", s.listProducts)
	products.POST("", s.createProduct)
	products.GET("/:id", s.getProduct)
	products.PUT("/:id", s.updateProduct)
	products.DELETE("/:id", s.deleteProduct)

	// Product categories served under the Products API
	categories := e.Group("/api/product-categories", s.requireAuth)
	categories.GET("", s.listCategories)
	categories.POST("", s.createCategory)
	categories.PUT("/:id", s.updateCategory)
	categories.DELETE("/:id", s.deleteCategory)

	// Orders API
	orders := e.Group("/api/orders", s.requireAuth)
	orders.GET("", s.listOrders)
	orders.POST("", s.createOrder)
	orders.GET("/:id", s.getOrder)
	orders.PATCH("/:id/status", s.updateOrderStatus)
}

// requireAuth rejects requests without a valid bearer token.
func (s *Server) requireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := c.Request().Header.Get("Authorization")
		raw, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || raw == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing bearer token"})
		}
		claims, err := s.auth.ParseToken(raw)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		}
		c.Set("claims", claims)
		return next(c)
	}
}

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

func (s *Server) register(c echo.Context) error {
	var in credentials
	if err := c.Bind(&in); err != nil || in.Username == "" || in.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username and password are required"})
	}
	role := in.Role
	if role == "" {
		role = "Product Manager"
	}
	u, err := s.auth.Register(in.Username, in.Password, in.Name, role)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "username already taken"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, u)
}

func (s *Server) login(c echo.Context) error {
	var in credentials
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	token, u, err := s.auth.Login(in.Username, in.Password)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]any{"token": token, "user": u})
}

func (s *Server) me(c echo.Context) error {
	claims := c.Get("claims").(*auth.Claims)
	u, err := s.store.FindUserByID(claims.UserID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
	}
	return c.JSON(http.StatusOK, u)
}

// productView joins a product with its category name for the UI.
type productView struct {
	model.Product
	Category string `json:"category"`
}

func (s *Server) view(p *model.Product) productView {
	name := ""
	if cat, err := s.store.GetCategory(p.CategoryID); err == nil {
		name = cat.Name
	}
	return productView{Product: *p, Category: name}
}

func (s *Server) listProducts(c echo.Context) error {
	products := s.store.ListProducts()
	out := make([]productView, 0, len(products))
	for _, p := range products {
		out = append(out, s.view(p))
	}
	return c.JSON(http.StatusOK, out)
}

func (s *Server) getProduct(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	p, err := s.store.GetProduct(id)
	if err != nil {
		return s.notFound(c, err)
	}
	return c.JSON(http.StatusOK, s.view(p))
}

type productInput struct {
	Slug        string  `json:"slug"`
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Stock       int     `json:"stock"`
	CategoryID  int     `json:"categoryId"`
}

func currencyOrUSD(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return "USD"
	}
	return value
}

func (s *Server) createProduct(c echo.Context) error {
	var in productInput
	if err := c.Bind(&in); err != nil || in.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}
	p, err := s.store.CreateProduct(&model.Product{
		Slug:        strings.TrimSpace(in.Slug),
		Name:        in.Name,
		SKU:         in.SKU,
		Description: in.Description,
		Price:       in.Price,
		Currency:    currencyOrUSD(in.Currency),
		Stock:       in.Stock,
		CategoryID:  in.CategoryID,
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "unknown category"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, s.view(p))
}

func (s *Server) updateProduct(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	var in productInput
	if err := c.Bind(&in); err != nil || in.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}
	p, err := s.store.UpdateProduct(id, &model.Product{
		Slug:        strings.TrimSpace(in.Slug),
		Name:        in.Name,
		SKU:         in.SKU,
		Description: in.Description,
		Price:       in.Price,
		Currency:    currencyOrUSD(in.Currency),
		Stock:       in.Stock,
		CategoryID:  in.CategoryID,
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "product or category not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, s.view(p))
}

func (s *Server) deleteProduct(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := s.store.DeleteProduct(id); err != nil {
		return s.notFound(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (s *Server) listCategories(c echo.Context) error {
	return c.JSON(http.StatusOK, s.store.ListCategories())
}

type categoryInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) createCategory(c echo.Context) error {
	var in categoryInput
	if err := c.Bind(&in); err != nil || in.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}
	cat, err := s.store.CreateCategory(&model.ProductCategory{Name: in.Name, Description: in.Description})
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "category already exists"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, cat)
}

func (s *Server) updateCategory(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	var in categoryInput
	if err := c.Bind(&in); err != nil || in.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}
	cat, err := s.store.UpdateCategory(id, &model.ProductCategory{Name: in.Name, Description: in.Description})
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "category already exists"})
		}
		return s.notFound(c, err)
	}
	return c.JSON(http.StatusOK, cat)
}

func (s *Server) deleteCategory(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := s.store.DeleteCategory(id); err != nil {
		return s.notFound(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

// listOrders returns the captured orders, optionally scoped to one customer.
func (s *Server) listOrders(c echo.Context) error {
	orders := s.store.ListOrders(c.QueryParam("customerEmail"))
	return c.JSON(http.StatusOK, map[string]any{"orders": orders, "total": len(orders)})
}

// createOrder captures an order and prices it from the catalog.
func (s *Server) createOrder(c echo.Context) error {
	var in model.CreateOrderRequest
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "enter valid order details"})
	}
	if message := validateOrder(&in); message != "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": message})
	}

	order, err := s.store.CreateOrder(in)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "one of the selected products no longer exists"})
		case errors.Is(err, store.ErrConflict):
			return c.JSON(http.StatusBadRequest, map[string]string{"error": strings.TrimPrefix(err.Error(), store.ErrConflict.Error()+": ")})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
	}
	return c.JSON(http.StatusCreated, order)
}

func (s *Server) getOrder(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	order, err := s.store.GetOrder(id)
	if err != nil {
		return s.notFound(c, err)
	}
	return c.JSON(http.StatusOK, order)
}

func (s *Server) updateOrderStatus(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&in); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "enter a valid order status"})
	}
	order, err := s.store.UpdateOrderStatus(id, strings.ToLower(strings.TrimSpace(in.Status)))
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "status must be processing, confirmed, fulfilled or cancelled"})
		}
		return s.notFound(c, err)
	}
	return c.JSON(http.StatusOK, order)
}

func validateOrder(in *model.CreateOrderRequest) string {
	in.Customer.Name = strings.TrimSpace(in.Customer.Name)
	in.Customer.Email = strings.ToLower(strings.TrimSpace(in.Customer.Email))
	in.Shipping.Address = strings.TrimSpace(in.Shipping.Address)
	in.Shipping.City = strings.TrimSpace(in.Shipping.City)
	in.Shipping.PostalCode = strings.TrimSpace(in.Shipping.PostalCode)
	in.Shipping.Country = strings.TrimSpace(in.Shipping.Country)

	if in.Customer.Name == "" {
		return "customer name is required"
	}
	if in.Customer.Email == "" {
		return "customer email is required"
	}
	if _, err := mail.ParseAddress(in.Customer.Email); err != nil {
		return "enter a valid customer email"
	}
	if in.Shipping.Address == "" {
		return "shipping address is required"
	}
	if in.Shipping.City == "" {
		return "shipping city is required"
	}
	if in.Shipping.PostalCode == "" {
		return "shipping postal code is required"
	}
	if in.Shipping.Country == "" {
		return "shipping country is required"
	}
	if len(in.Items) == 0 {
		return "add at least one product to the order"
	}
	if len(in.Items) > 50 {
		return "orders can contain at most 50 items"
	}
	for i := range in.Items {
		in.Items[i].ProductID = strings.TrimSpace(in.Items[i].ProductID)
		if in.Items[i].ProductID == "" {
			return "every order item needs a product"
		}
		if in.Items[i].Quantity < 1 || in.Items[i].Quantity > 99 {
			return "every order item needs a quantity between 1 and 99"
		}
	}
	return ""
}

func (s *Server) notFound(c echo.Context, err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}
