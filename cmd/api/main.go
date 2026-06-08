package main

import (
	"go-boilerplate/config"
	// Import generated docs
	"go-boilerplate/internal/infrastructure/container"
	internalHttp "go-boilerplate/internal/interfaces/http"
	internalMiddleware "go-boilerplate/internal/interfaces/http/middleware"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Initialize DI Container
	ctn := container.NewContainer()
	defer ctn.Delete()

	cfg := ctn.Get("config").(*config.Config)

	// Initialize Echo App
	e := echo.New()

	// Middlewares
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
	e.Use(internalMiddleware.RateLimitMiddleware())

	// Setup Router
	internalHttp.SetupRouter(e, ctn)

	// Static files
	e.Static("/uploads", "uploads")

	// Start Server
	log.Printf("Server starting on port %s", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
