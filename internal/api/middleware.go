package api

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/acme/erp/internal/auth"
	"github.com/acme/erp/internal/domain"
)

func (s *Server) requireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := c.Request().Header.Get(echo.HeaderAuthorization)
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			return unauthorized("Sign in to continue.")
		}
		claims, err := s.tokens.Parse(strings.TrimSpace(parts[1]))
		if err != nil {
			return unauthorized("Your session has expired. Sign in again.")
		}
		if _, err := s.store.GetUserByID(c.Request().Context(), claims.UserID); err != nil {
			return unauthorized("Your account is no longer available.")
		}
		c.Set("claims", claims)
		return next(c)
	}
}

func (s *Server) requireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		claims, ok := currentClaims(c)
		if !ok {
			return unauthorized("Sign in to continue.")
		}
		if claims.Role != domain.RoleAdmin {
			return forbidden("This action requires an administrator.")
		}
		return next(c)
	}
}

func currentClaims(c echo.Context) (*auth.Claims, bool) {
	claims, ok := c.Get("claims").(*auth.Claims)
	return claims, ok
}

func (s *Server) health(c echo.Context) error {
	if err := s.store.Ping(c.Request().Context()); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok", "service": "ACME-ERP"})
}
