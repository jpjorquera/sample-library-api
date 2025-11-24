package middleware

import (
	"library/internal/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	AuthorizationHeader = "Authorization"
	BearerPrefix        = "Bearer "
)

func AuthMiddleware(jwtService service.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from Authorization header
		authHeader := c.GetHeader(AuthorizationHeader)

		// If no token provided, set guest context (allows guest access)
		if authHeader == "" {
			c.Set(UserIDKey, uint(0))
			c.Set(UserRoleKey, GuestRole)
			c.Set(UserNameKey, "Guest")
			c.Next()
			return
		}

		// Extract token from "Bearer <token>" format
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token not provided"})
			c.Abort()
			return
		}

		// Validate and parse JWT token
		claims, err := jwtService.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		// Set user context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UserRoleKey, claims.Role)
		c.Set(UserNameKey, claims.UserName)

		c.Next()
	}
}
