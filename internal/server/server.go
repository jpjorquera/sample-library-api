package server

import (
	"fmt"
	"library/internal/config"
	"library/internal/handler"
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

	// Create centralized API route group
	api := r.Group("/api")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)

	// Initialize handlers and register API routes
	userHandler := handler.NewUserHandler(userService)
	handler.RegisterUserRoutes(api, userHandler)

	return &Server{
		engine: r,
		cfg:    cfg,
	}
}

func (s *Server) Run() error {
	return s.engine.Run(fmt.Sprintf(":%s", s.cfg.Port))
}
