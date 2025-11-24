package handler

import (
	"library/internal/domain"
	"library/internal/middleware"
	"library/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BookHandler struct {
	bookService service.BookService
}

func NewBookHandler(bookService service.BookService) *BookHandler {
	return &BookHandler{bookService: bookService}
}

func (h *BookHandler) GetAllBooks(c *gin.Context) {
	books, err := h.bookService.GetAllBooks()
	if err != nil {
		if err == service.ErrNotFound {
			ErrNotFound.Respond(c)
			return
		}
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"books": books,
	})
}

func (h *BookHandler) CreateBook(c *gin.Context) {
	var book domain.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	createdBook, err := h.bookService.CreateBook(&book)
	if err != nil {
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"book": createdBook,
	})
}

func (h *BookHandler) UpdateBook(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	var book domain.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	book.ID = uint(id)
	updatedBook, err := h.bookService.UpdateBook(&book)
	if err != nil {
		if err == service.ErrNotFound {
			ErrNotFound.Respond(c)
			return
		}
		if err == service.ErrCannotReduceInventory {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"book": updatedBook,
	})
}

func (h *BookHandler) DeleteBook(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	err = h.bookService.DeleteBook(uint(id))
	if err != nil {
		if err == service.ErrNotFound {
			ErrNotFound.Respond(c)
			return
		}
		if err == service.ErrCannotDeleteBook {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "book deleted successfully",
	})
}

func (h *BookHandler) ReserveBook(c *gin.Context) {
	bookIDParam := c.Param("id")
	bookID, err := strconv.ParseUint(bookIDParam, 10, 32)
	if err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	// Get user ID from context (set by auth middleware)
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

	loan, err := h.bookService.ReserveBook(uint(bookID), userIDUint)
	if err != nil {
		if err == service.ErrNotFound {
			ErrNotFound.Respond(c)
			return
		}
		if err == service.ErrNoAvailableCopies ||
			err == service.ErrAlreadyHasLoan ||
			err == service.ErrNoInventoryTracking {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"loan": loan,
	})
}

func (h *BookHandler) LoanBook(c *gin.Context) {
	bookIDParam := c.Param("id")
	bookID, err := strconv.ParseUint(bookIDParam, 10, 32)
	if err != nil {
		ErrBadRequest.Respond(c)
		return
	}

	// Get user ID from context (set by auth middleware)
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

	loan, err := h.bookService.LoanBook(uint(bookID), userIDUint)
	if err != nil {
		if err == service.ErrNotFound {
			ErrNotFound.Respond(c)
			return
		}
		if err == service.ErrNoAvailableCopies ||
			err == service.ErrAlreadyHasActiveLoan ||
			err == service.ErrNoInventoryTracking {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ErrServer.Respond(c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"loan": loan,
	})
}

func RegisterBookRoutes(api *gin.RouterGroup, bookHandler *BookHandler, rbacService service.RBACService) {
	api.GET("/books", middleware.RequireAccess(rbacService, "view_books"), bookHandler.GetAllBooks)
	api.POST("/books", middleware.RequireAccess(rbacService, "create_book"), bookHandler.CreateBook)
	api.PUT("/books/:id", middleware.RequireAccess(rbacService, "update_book"), bookHandler.UpdateBook)
	api.DELETE("/books/:id", middleware.RequireAccess(rbacService, "delete_book"), bookHandler.DeleteBook)
	api.POST("/books/:id/reserve", middleware.RequireAccess(rbacService, "reserve_book"), bookHandler.ReserveBook)
	api.POST("/books/:id/loan", middleware.RequireAccess(rbacService, "loan_book"), bookHandler.LoanBook)
}
