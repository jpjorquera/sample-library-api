package main

import (
	"library/internal/config"
	"library/internal/server"
	"log"
)

func main() {
	cfg := config.LoadConfig()

	srv := server.NewServer(cfg)
	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
