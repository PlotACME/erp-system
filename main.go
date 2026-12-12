// Command acme-erp serves the ACME-ERP application: the Products API, the
// Orders API and Authentication over Echo, plus the ERP UI built with Radix UI.
package main

import (
	"log"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"acme-erp/internal/api"
	"acme-erp/internal/auth"
	"acme-erp/internal/store"
)

func main() {
	st := store.New()
	a := auth.New(os.Getenv("JWT_SECRET"), st)

	// Seed the demo Product Manager account so the preview can sign in.
	if _, err := st.FindUserByUsername("manager"); err != nil {
		if _, err := a.Register("manager", "acme123", "Product Manager", "Product Manager"); err != nil {
			log.Printf("seed demo user: %v", err)
		}
	}

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	api.RegisterRoutes(e, st, a)

	// Serve the built ERP UI from the filesystem with an SPA fallback. The
	// /api prefix is reserved for the REST interfaces above.
	dist := os.Getenv("WEB_DIST")
	if dist == "" {
		dist = "web/dist"
	}
	e.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		Root:   dist,
		Index:  "index.html",
		HTML5:  true,
		Browse: false,
		Skipper: func(c echo.Context) bool {
			return strings.HasPrefix(c.Path(), "/api")
		},
	}))

	addr := "0.0.0.0:" + port()
	log.Printf("ACME-ERP listening on %s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatal(err)
	}
}

// port reads the listen port from the environment, defaulting to 3000.
func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "3000"
}
