package http

import (
	"go-boilerplate/internal/domain/user"
	"go-boilerplate/internal/domain/user/auth"
	"go-boilerplate/internal/interfaces/http/handler"
	"go-boilerplate/internal/interfaces/http/middleware"

	"github.com/labstack/echo/v4"
	"github.com/sarulabs/di/v2"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func SetupRouter(e *echo.Echo, ctn di.Container) {
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	userUsecase := ctn.Get("user-usecase").(user.Usecase)
	authSvc := ctn.Get("auth-service").(auth.Service)

	userHandler := handler.NewUserHandler(userUsecase)
	authHandler := handler.NewAuthHandler(userUsecase)
	authHandler.SetOAuthService(ctn.Get("google-oauth-service").(user.OAuthService))

	api := e.Group("/api")
	api.POST("/register", authHandler.Register)
	api.POST("/login", authHandler.Login)
	api.GET("/google-login", authHandler.GoogleLogin)
	api.GET("/google-callback", authHandler.GoogleCallback)
	api.POST("/verify-email", authHandler.VerifyEmail)

	protected := api.Group("", middleware.AuthMiddleware(authSvc))
	protected.GET("/profile", userHandler.Profile)
	protected.POST("/logout", authHandler.Logout)
}
