package main

import (
	"library/internal/config"
	"library/internal/repository/model"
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

	if err := dbConn.AutoMigrate(model.AllModels()...); err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	srv := server.NewServer(cfg)
	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
