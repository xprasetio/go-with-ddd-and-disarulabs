package middleware

import (
	"go-boilerplate/internal/domain/user/auth"
	"go-boilerplate/internal/interfaces/http/response"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func AuthMiddleware(authSvc auth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return response.Unauthorized(c, "unauthorized")
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return response.Unauthorized(c, "invalid auth header")
			}

			tokenString := parts[1]
			token, err := authSvc.ValidateAccessToken(c.Request().Context(), tokenString)
			if err != nil {
				return response.Unauthorized(c, "invalid or expired token")
			}

			if !token.Valid {
				return response.Unauthorized(c, "invalid token")
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return response.Unauthorized(c, "invalid token claims")
			}

			c.Set("user_id", claims["user_id"])
			c.Set("role", claims["role"])

			return next(c)
		}
	}
}

func RoleMiddleware(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole, ok := c.Get("role").(string)
			if !ok {
				return response.Forbidden(c, "access denied")
			}

			authorized := false
			for _, role := range roles {
				if userRole == role {
					authorized = true
					break
				}
			}

			if !authorized {
				return response.Forbidden(c, "access denied")
			}

			return next(c)
		}
	}
}
