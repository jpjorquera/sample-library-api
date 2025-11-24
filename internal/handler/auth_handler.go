package handler

import (
	"library/internal/middleware"
	"library/internal/service"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	userService service.UserService
	jwtService  service.JWTService
}

func NewAuthHandler(userService service.UserService, jwtService service.JWTService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtService:  jwtService,
	}
}

type LoginRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	user, err := h.userService.GetUserByID(req.UserID)
	if err != nil {
		if err == service.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		ErrServer.Respond(c)
		return
	}

	// Get role name from user
	roleName := "user"
	if user.Role != nil {
		roleName = user.Role.RoleName
	}

	token, err := h.jwtService.GenerateToken(user.ID, user.Name, roleName)
	if err != nil {
		ErrServer.Respond(c)
		return
	}

	// Set JWT token in HTTP-only cookie
	c.SetCookie(
		middleware.AuthCookieName,
		token,
		int(24*time.Hour.Seconds()), // 24 hours
		"/",                         // path
		"",                          // domain (empty for current domain)
		false,                       // secure (set to true in production with HTTPS)
		true,                        // httpOnly
	)

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie(
		middleware.AuthCookieName,
		"",
		-1,    // MaxAge: -1 means delete immediately
		"/",   // path
		"",    // domain
		false, // secure
		true,  // httpOnly
	)

	c.JSON(http.StatusOK, gin.H{"message": "logged out successfully"})
}
