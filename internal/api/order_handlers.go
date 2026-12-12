package api

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/acme/erp/internal/domain"
	"github.com/acme/erp/internal/store"
)

var orderStatuses = []string{domain.OrderPending, domain.OrderConfirmed, domain.OrderFulfilled, domain.OrderCancelled}

func (s *Server) listOrders(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	orders, err := s.store.ListOrders(c.Request().Context(), limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": orders})
}

func (s *Server) getOrder(c echo.Context) error {
	order, err := s.store.GetOrder(c.Request().Context(), c.Param("id"))
	if err != nil {
		return handleStoreError(err, "Order not found.")
	}
	return c.JSON(http.StatusOK, order)
}

func (s *Server) createOrder(c echo.Context) error {
	var input domain.OrderInput
	if err := c.Bind(&input); err != nil {
		return badRequest("Enter valid order details.")
	}
	input.CustomerName = strings.TrimSpace(input.CustomerName)
	input.CustomerEmail = strings.ToLower(strings.TrimSpace(input.CustomerEmail))
	input.Notes = strings.TrimSpace(input.Notes)
	if input.CustomerName == "" {
		return badRequest("Customer name is required.")
	}
	if input.CustomerEmail == "" {
		return badRequest("Customer email is required.")
	}
	if _, err := mail.ParseAddress(input.CustomerEmail); err != nil {
		return badRequest("Enter a valid customer email.")
	}
	if len(input.Items) == 0 {
		return badRequest("Add at least one product to the order.")
	}
	for i := range input.Items {
		input.Items[i].ProductID = strings.TrimSpace(input.Items[i].ProductID)
		if input.Items[i].ProductID == "" {
			return badRequest("Every order item needs a product.")
		}
		if input.Items[i].Quantity < 1 {
			return badRequest("Every order item needs a quantity of at least 1.")
		}
	}
	order, err := s.store.CreateOrder(c.Request().Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return badRequest("One of the selected products no longer exists.")
		case errors.Is(err, store.ErrConflict):
			return conflict(strings.TrimPrefix(err.Error(), store.ErrConflict.Error()+": "))
		default:
			return err
		}
	}
	return c.JSON(http.StatusCreated, order)
}

func (s *Server) updateOrderStatus(c echo.Context) error {
	var input struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&input); err != nil {
		return badRequest("Enter a valid order status.")
	}
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if !contains(orderStatuses, status) {
		return badRequest("Status must be pending, confirmed, fulfilled or cancelled.")
	}
	order, err := s.store.UpdateOrderStatus(c.Request().Context(), c.Param("id"), status)
	if err != nil {
		return handleStoreError(err, "Order not found.")
	}
	return c.JSON(http.StatusOK, order)
}
