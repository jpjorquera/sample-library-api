package middleware

import (
	"fmt"
	"library/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey   = "user_id"
	UserRoleKey = "user_role"
	UserNameKey = "user_name"
	GuestRole   = "guest"
)

func RequireAccess(rbacService service.RBACService, accessName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get(UserRoleKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user role"})
			c.Abort()
			return
		}

		fmt.Println("role", role)
		fmt.Println("accessName", accessName)
		hasAccess, err := rbacService.HasRoleAccess(role, accessName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check access"})
			c.Abort()
			return
		}

		if !hasAccess {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}
