package http

import (
	"net/http"
	"strings"

	"anditakaesar.com/bank-saving-system/internal/config"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	cfg := config.Load()

	return func(c echo.Context) error {
		auth := c.Request().Header.Get("Authorization")
		if auth == "" {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"message": "missing Authorization header",
				"body":    nil,
			})
		}

		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"message": "invalid Authorization header format",
				"body":    nil,
			})
		}

		if parts[1] != cfg.ApiToken {
			return c.JSON(http.StatusUnauthorized, map[string]interface{}{
				"message": "invalid token",
				"body":    nil,
			})
		}

		return next(c)
	}
}

func CORSMiddleware() echo.MiddlewareFunc {
	return middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	})
}
