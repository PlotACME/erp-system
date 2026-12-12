package api

import (
	_ "embed"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/acme/erp/internal/auth"
	"github.com/acme/erp/internal/store"
)

//go:embed openapi.yaml
var openAPISpec []byte

type Server struct {
	store  *store.Store
	tokens *auth.Manager
	assets fs.FS
	logger *slog.Logger
}

func New(st *store.Store, tokens *auth.Manager, assets fs.FS, logger *slog.Logger) *echo.Echo {
	s := &Server{store: st, tokens: tokens, assets: assets, logger: logger}
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.HTTPErrorHandler = s.httpErrorHandler
	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${time_rfc3339} ${method} ${uri} ${status} ${latency_human}\n",
	}))
	e.Use(middleware.SecureWithConfig(middleware.SecureConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "SAMEORIGIN",
		ContentSecurityPolicy: "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:",
	}))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
	e.Use(middleware.BodyLimit("2M"))

	e.GET("/api/health", s.health)
	e.GET("/api/openapi.yaml", func(c echo.Context) error {
		return c.Blob(http.StatusOK, "application/yaml", openAPISpec)
	})
	e.POST("/api/auth/login", s.login)

	protected := e.Group("/api", s.requireAuth)
	protected.GET("/auth/me", s.me)
	protected.GET("/users", s.listUsers, s.requireAdmin)
	protected.GET("/dashboard", s.dashboard)

	protected.GET("/product-families", s.listFamilies)
	protected.POST("/product-families", s.createFamily)
	protected.GET("/product-families/:id", s.getFamily)
	protected.PUT("/product-families/:id", s.updateFamily)
	protected.DELETE("/product-families/:id", s.deleteFamily)

	protected.GET("/products", s.listProducts)
	protected.POST("/products", s.createProduct)
	protected.GET("/products/:id", s.getProduct)
	protected.PUT("/products/:id", s.updateProduct)
	protected.DELETE("/products/:id", s.deleteProduct)

	protected.GET("/orders", s.listOrders)
	protected.POST("/orders", s.createOrder)
	protected.GET("/orders/:id", s.getOrder)
	protected.PATCH("/orders/:id/status", s.updateOrderStatus)

	e.GET("/*", s.spa)
	return e
}

func (s *Server) spa(c echo.Context) error {
	if strings.HasPrefix(c.Request().URL.Path, "/api/") {
		return notFound("API route not found.")
	}
	requestPath := strings.TrimPrefix(c.Request().URL.Path, "/")
	if requestPath == "" {
		requestPath = "index.html"
	}
	if info, err := fs.Stat(s.assets, requestPath); err == nil && !info.IsDir() {
		http.FileServer(http.FS(s.assets)).ServeHTTP(c.Response(), c.Request())
		return nil
	}
	index, err := fs.ReadFile(s.assets, "index.html")
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "user interface not built")
	}
	c.Response().Header().Set(echo.HeaderCacheControl, "no-cache")
	return c.HTMLBlob(http.StatusOK, index)
}

func (s *Server) httpErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	status := http.StatusInternalServerError
	message := "Something went wrong."
	var echoErr *echo.HTTPError
	if errors.As(err, &echoErr) {
		status = echoErr.Code
		if text, ok := echoErr.Message.(string); ok {
			message = text
		}
	}
	var apiErr *apiError
	if errors.As(err, &apiErr) {
		status = apiErr.Status
		message = apiErr.Message
	}
	if status >= 500 {
		s.logger.Error("request failed", "error", err, "path", c.Request().URL.Path, "requestId", c.Response().Header().Get(echo.HeaderXRequestID))
	}
	_ = c.JSON(status, map[string]any{
		"error": map[string]string{
			"message":   message,
			"requestId": c.Response().Header().Get(echo.HeaderXRequestID),
		},
	})
}
