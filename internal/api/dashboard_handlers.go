package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *Server) dashboard(c echo.Context) error {
	summary, err := s.store.Dashboard(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, summary)
}
