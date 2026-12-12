package api

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/acme/erp/internal/store"
)

func (s *Server) listFamilies(c echo.Context) error {
	families, err := s.store.ListProductFamilies(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": families})
}

func (s *Server) getFamily(c echo.Context) error {
	family, err := s.store.GetProductFamily(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleStoreError(err, "Product family not found.")
	}
	return c.JSON(http.StatusOK, family)
}

func (s *Server) createFamily(c echo.Context) error {
	input, err := bindFamily(c)
	if err != nil {
		return err
	}
	family, err := s.store.CreateProductFamily(c.Request().Context(), input)
	if err != nil {
		return handleStoreError(err, "A product family with that name already exists.")
	}
	return c.JSON(http.StatusCreated, family)
}

func (s *Server) updateFamily(c echo.Context) error {
	input, err := bindFamily(c)
	if err != nil {
		return err
	}
	family, err := s.store.UpdateProductFamily(c.Request().Context(), c.Param("id"), input)
	if err != nil {
		return handleStoreError(err, "A product family with that name already exists.")
	}
	return c.JSON(http.StatusOK, family)
}

func (s *Server) deleteFamily(c echo.Context) error {
	if err := s.store.DeleteProductFamily(c.Request().Context(), c.Param("id")); err != nil {
		return handleStoreError(err, "Product family not found.")
	}
	return c.NoContent(http.StatusNoContent)
}

func bindFamily(c echo.Context) (store.FamilyInput, error) {
	var input store.FamilyInput
	if err := c.Bind(&input); err != nil {
		return store.FamilyInput{}, badRequest("Enter valid product family details.")
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" {
		return store.FamilyInput{}, badRequest("Family name is required.")
	}
	return input, nil
}
