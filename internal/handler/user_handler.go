package handler

import (
	"library/internal/middleware"
	"library/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
	loanService service.LoanService
}

func NewUserHandler(userService service.UserService, loanService service.LoanService) *UserHandler {
	return &UserHandler{
		userService: userService,
		loanService: loanService,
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

func (h *UserHandler) GetMyLoans(c *gin.Context) {
	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		ErrUnauthorized.Respond(c)
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		ErrServer.Respond(c)
		return
	}

	loans, err := h.loanService.GetUserLoans(userIDUint)
	if err != nil {
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"loans": loans,
	})
}

func (h *UserHandler) ReturnLoan(c *gin.Context) {
	loanIDParam := c.Param("id")
	loanID, err := strconv.ParseUint(loanIDParam, 10, 32)
	if err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	userID, exists := c.Get(middleware.UserIDKey)
	if !exists {
		ErrUnauthorized.Respond(c)
		return
	}

	userIDUint, ok := userID.(uint)
	if !ok {
		ErrServer.Respond(c)
		return
	}

	loan, err := h.loanService.ReturnLoan(uint(loanID), userIDUint)
	if err != nil {
		if err == service.ErrNotFound {
			ErrNotFound.Respond(c)
			return
		}
		if err == service.ErrForbidden {
			ErrForbidden.Respond(c)
			return
		}
		if err == service.ErrAlreadyReturned {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"loan": loan,
	})
}

func RegisterUserRoutes(api *gin.RouterGroup, userHandler *UserHandler, rbacService service.RBACService) {
	api.GET("/users", middleware.RequireAccess(rbacService, "view_users"), userHandler.GetUsersWithRoles)
	api.GET("/users/me/loans", middleware.RequireAccess(rbacService, "view_own_book_loans"), userHandler.GetMyLoans)
	api.POST("/users/me/loans/:id/return", middleware.RequireAccess(rbacService, "return_own_loan"), userHandler.ReturnLoan)
}
