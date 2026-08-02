package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/pkg/response"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

func AuthMiddleware(jwtSecret string, requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.JSONError(c, http.StatusUnauthorized, "ERR_AUTH_REQUIRED", "Otentikasi dibutuhkan. Harap kirimkan JWT Bearer token.", nil)
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.JSONError(c, http.StatusUnauthorized, "ERR_INVALID_HEADER", "Format Authorization header harus 'Bearer <token>'", nil)
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims := &usecase.Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			response.JSONError(c, http.StatusUnauthorized, "ERR_AUTH_INVALID_TOKEN", "Token JWT tidak sah atau telah kedaluwarsa.", nil)
			c.Abort()
			return
		}

		// Check Roles
		if len(requiredRoles) > 0 {
			roleAllowed := false
			for _, role := range requiredRoles {
				if claims.Role == role || claims.Role == "SYSTEM_ADMIN" {
					roleAllowed = true
					break
				}
			}

			if !roleAllowed {
				response.JSONError(c, http.StatusForbidden, "ERR_AUTH_FORBIDDEN", "Anda tidak memiliki wewenang untuk mengakses endpoint ini.", nil)
				c.Abort()
				return
			}
		}

		// Inject User Claims into Gin Context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}

func GetAuthUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}
