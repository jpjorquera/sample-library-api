package main

import (
	"library/internal/config"
	"library/internal/server"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.LoadConfig()

	dbConn, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	srv := server.NewServer(cfg, dbConn)
	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
