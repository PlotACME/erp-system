package api

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/acme/erp/internal/auth"
	"github.com/acme/erp/internal/store"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) login(c echo.Context) error {
	var request loginRequest
	if err := c.Bind(&request); err != nil {
		return badRequest("Enter a valid email and password.")
	}
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	if request.Email == "" || request.Password == "" {
		return badRequest("Email and password are required.")
	}
	user, err := s.store.GetUserByEmail(c.Request().Context(), request.Email)
	if err != nil {
		if err == store.ErrNotFound {
			return unauthorized("Email or password is incorrect.")
		}
		return err
	}
	if !auth.CheckPassword(user.PasswordHash, request.Password) {
		return unauthorized("Email or password is incorrect.")
	}
	token, expiresAt, err := s.tokens.Issue(user)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{
		"token":     token,
		"expiresAt": expiresAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		"user":      user,
	})
}

func (s *Server) me(c echo.Context) error {
	claims, ok := currentClaims(c)
	if !ok {
		return unauthorized("Sign in to continue.")
	}
	user, err := s.store.GetUserByID(c.Request().Context(), claims.UserID)
	if err != nil {
		return unauthorized("Your account is no longer available.")
	}
	return c.JSON(http.StatusOK, user)
}

func (s *Server) listUsers(c echo.Context) error {
	users, err := s.store.ListUsers(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, map[string]any{"items": users})
}
