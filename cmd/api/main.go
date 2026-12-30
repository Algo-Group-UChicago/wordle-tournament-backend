package main

import (
	"log"

	server "wordle-tournament-backend/internal"
	"wordle-tournament-backend/internal/config"
	"wordle-tournament-backend/internal/storage"
	"wordle-tournament-backend/internal/wordle"
)

func main() {
	cfg := config.Get()

	log.Printf("Starting Wordle Tournament API...")
	log.Printf("Port: %s", cfg.Port)

	store := storage.NewStore(cfg.Region, cfg.DynamoDBEndpoint)
	tournament := wordle.NewTournament(store)
	srv := server.New(tournament)

	log.Printf("Server listening on :%s", cfg.Port)
	if err := srv.Start(cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
