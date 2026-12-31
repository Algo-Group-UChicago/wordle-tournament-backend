package main

import (
	"log"
	server "wordle-tournament-backend/internal"
	"wordle-tournament-backend/internal/config"
)

func main() {
	cfg := config.Get()

	log.Printf("Starting Wordle Tournament API...")
	log.Printf("Port: %s", cfg.Port)

	srv := server.New()

	log.Printf("Server listening on :%s", cfg.Port)
	if err := srv.Start(cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
