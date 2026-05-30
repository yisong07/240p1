package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/react-go-mvp/backend/internal/config"
	"github.com/react-go-mvp/backend/internal/model"
	"github.com/react-go-mvp/backend/internal/pkg/jwt"
	"github.com/react-go-mvp/backend/internal/pkg/response"
	"github.com/react-go-mvp/backend/internal/database"
)

func AuthMiddleware(cfg *config.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return response.Unauthorized(c)
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if !(len(parts) == 2 && parts[0] == "Bearer") {
				return response.Unauthorized(c)
			}

			claims, err := jwt.ParseToken(parts[1], cfg.JWT.Secret)
			if err != nil {
				return response.Unauthorized(c)
			}

			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
			c.Set("role", claims.Role)

			return next(c)
		}
	}
}

func HRDOnlyMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role := jwt.GetRoleFromContext(c)
			if role != model.RoleHRD {
				return response.Forbidden(c)
			}
			return next(c)
		}
	}
}

func HRBPOrHRDMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role := jwt.GetRoleFromContext(c)
			if role != model.RoleHRBP && role != model.RoleHRD {
				return response.Forbidden(c)
			}
			return next(c)
		}
	}
}

func AuthUserMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		userID := jwt.GetUserIDFromContext(c)
		if userID == 0 {
			return response.Unauthorized(c)
		}

		var user model.User
		if err := database.GetDB().First(&user, userID).Error; err != nil {
			return response.Unauthorized(c)
		}

		c.Set("user", &user)
		return next(c)
	}
}
