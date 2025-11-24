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
	AuthCookieName      = "auth_token"
)

func AuthMiddleware(jwtService service.JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenString string

		cookieToken, err := c.Cookie(AuthCookieName)
		if err == nil && cookieToken != "" {
			tokenString = cookieToken
		} else {
			authHeader := c.GetHeader(AuthorizationHeader)
			if authHeader != "" && strings.HasPrefix(authHeader, BearerPrefix) {
				tokenString = strings.TrimPrefix(authHeader, BearerPrefix)
			}
		}

		// If no token provided, set guest context (allows guest access)
		if tokenString == "" {
			c.Set(UserIDKey, uint(0))
			c.Set(UserRoleKey, GuestRole)
			c.Set(UserNameKey, "Guest")
			c.Next()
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
