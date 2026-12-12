// Package api wires the REST interfaces the model defines — the Products API,
// the Orders API and Authentication — to the Echo router.
package api

import (
	"errors"
	"net/http"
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

	// Orders API. The model defines no order data object, so v1 exposes the
	// interface with an empty result set rather than inventing a domain type.
	orders := e.Group("/api/orders", s.requireAuth)
	orders.GET("", s.listOrders)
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
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	CategoryID  int     `json:"categoryId"`
}

func (s *Server) createProduct(c echo.Context) error {
	var in productInput
	if err := c.Bind(&in); err != nil || in.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}
	p, err := s.store.CreateProduct(&model.Product{
		Name:        in.Name,
		SKU:         in.SKU,
		Description: in.Description,
		Price:       in.Price,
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
		Name:        in.Name,
		SKU:         in.SKU,
		Description: in.Description,
		Price:       in.Price,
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

// listOrders returns the Orders API's empty result set: the model defines no
// order data object for ERP v1.
func (s *Server) listOrders(c echo.Context) error {
	return c.JSON(http.StatusOK, []any{})
}

func (s *Server) notFound(c echo.Context, err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}
