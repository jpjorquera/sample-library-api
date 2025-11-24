package server

import (
	"fmt"
	"library/internal/config"
	"library/internal/handler"
	"library/internal/middleware"
	"library/internal/repository"
	"library/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	engine *gin.Engine
	cfg    *config.Config
}

func NewServer(cfg *config.Config, db *gorm.DB) *Server {
	r := gin.Default()
	r.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	// Register non-API routes (health checks, etc.)
	handler.RegisterHealthRoutes(r)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	bookRepo := repository.NewBookRepository(db)
	loanRepo := repository.NewLoanRepository(db)
	rbacRepo := repository.NewRBACRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)
	bookService := service.NewBookService(bookRepo, loanRepo)
	loanService := service.NewLoanService(loanRepo)
	rbacService := service.NewRBACService(rbacRepo)
	jwtService := service.NewJWTService(cfg.JWTSecret)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userService, jwtService)
	userHandler := handler.NewUserHandler(userService, loanService)
	bookHandler := handler.NewBookHandler(bookService)

	// Public routes (no auth required)
	publicAPI := r.Group("/api")
	publicAPI.POST("/login", authHandler.Login)
	publicAPI.POST("/logout", authHandler.Logout)

	// Protected API routes (require auth)
	protectedAPI := r.Group("/api")
	protectedAPI.Use(middleware.AuthMiddleware(jwtService))
	handler.RegisterUserRoutes(protectedAPI, userHandler, rbacService)
	handler.RegisterBookRoutes(protectedAPI, bookHandler, rbacService)

	return &Server{
		engine: r,
		cfg:    cfg,
	}
}

func (s *Server) Run() error {
	return s.engine.Run(fmt.Sprintf(":%s", s.cfg.Port))
}
