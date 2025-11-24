package handler

import (
	"library/internal/middleware"
	"library/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) GetUsersWithRoles(c *gin.Context) {
	users, err := h.userService.GetUsersWithRoles()
	if err != nil {
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

func RegisterUserRoutes(api *gin.RouterGroup, userHandler *UserHandler, rbacService service.RBACService) {
	api.GET("/users", middleware.RequireAccess(rbacService, "view_users"), userHandler.GetUsersWithRoles)
}
