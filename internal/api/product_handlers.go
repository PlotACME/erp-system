package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/acme/erp/internal/domain"
	"github.com/acme/erp/internal/store"
)

var productCategories = []string{"Everyday Goods", "Explosives & Weapons", "Vehicles & Gadgets"}
var productStatuses = []string{domain.StatusActive, domain.StatusArchived}

func (s *Server) listProducts(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("pageSize"))
	result, err := s.store.ListProducts(c.Request().Context(), domain.ProductFilter{
		Search:   c.QueryParam("search"),
		FamilyID: c.QueryParam("familyId"),
		Category: c.QueryParam("category"),
		Status:   c.QueryParam("status"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

func (s *Server) getProduct(c echo.Context) error {
	product, err := s.store.GetProduct(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleStoreError(err, "Product not found.")
	}
	return c.JSON(http.StatusOK, product)
}

func (s *Server) createProduct(c echo.Context) error {
	input, err := bindProduct(c)
	if err != nil {
		return err
	}
	product, err := s.store.CreateProduct(c.Request().Context(), input)
	if err != nil {
		return handleStoreError(err, "A product with that SKU already exists.")
	}
	return c.JSON(http.StatusCreated, product)
}

func (s *Server) updateProduct(c echo.Context) error {
	input, err := bindProduct(c)
	if err != nil {
		return err
	}
	product, err := s.store.UpdateProduct(c.Request().Context(), c.Param("id"), input)
	if err != nil {
		return handleStoreError(err, "A product with that SKU already exists.")
	}
	return c.JSON(http.StatusOK, product)
}

func (s *Server) deleteProduct(c echo.Context) error {
	if err := s.store.DeleteProduct(c.Request().Context(), c.Param("id")); err != nil {
		return handleStoreError(err, "Product not found.")
	}
	return c.NoContent(http.StatusNoContent)
}

func bindProduct(c echo.Context) (domain.ProductInput, error) {
	var input domain.ProductInput
	if err := c.Bind(&input); err != nil {
		return domain.ProductInput{}, badRequest("Enter valid product details.")
	}
	input.Name = strings.TrimSpace(input.Name)
	input.SKU = strings.ToUpper(strings.TrimSpace(input.SKU))
	input.Description = strings.TrimSpace(input.Description)
	input.Category = strings.TrimSpace(input.Category)
	input.FamilyID = strings.TrimSpace(input.FamilyID)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))

	if input.Name == "" {
		return domain.ProductInput{}, badRequest("Product name is required.")
	}
	if input.SKU == "" {
		return domain.ProductInput{}, badRequest("SKU is required.")
	}
	if input.Category == "" {
		input.Category = productCategories[0]
	}
	if !contains(productCategories, input.Category) {
		return domain.ProductInput{}, badRequest("Category must be Everyday Goods, Explosives & Weapons or Vehicles & Gadgets.")
	}
	if input.Currency == "" {
		input.Currency = "USD"
	}
	if len(input.Currency) != 3 {
		return domain.ProductInput{}, badRequest("Currency must be a three-letter code.")
	}
	if input.Status == "" {
		input.Status = domain.StatusActive
	}
	if !contains(productStatuses, input.Status) {
		return domain.ProductInput{}, badRequest("Status must be active or archived.")
	}
	if input.PriceCents < 0 {
		return domain.ProductInput{}, badRequest("Price cannot be negative.")
	}
	if input.Stock < 0 {
		return domain.ProductInput{}, badRequest("Stock cannot be negative.")
	}
	return input, nil
}

func handleStoreError(err error, conflictMessage string) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return notFound("Record not found.")
	case errors.Is(err, store.ErrConflict):
		return conflict(conflictMessage)
	default:
		return err
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
