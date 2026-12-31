package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"wordle-tournament-backend/internal/handlers"
	"wordle-tournament-backend/internal/wordle"
)

type Server struct {
	mux        *http.ServeMux
	tournament *wordle.Tournament
}

func New(tournament *wordle.Tournament) *Server {
	s := &Server{
		mux:        http.NewServeMux(),
		tournament: tournament,
	}

	s.setupRoutes()
	return s
}

// Handler returns the HTTP handler for the server (for testing)
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) setupRoutes() {
	s.mux.HandleFunc("/health", handlers.HealthHandler())
	s.mux.HandleFunc("/api/start", s.postStart)
	s.mux.HandleFunc("/api/end", handlers.EndHandler())
	s.mux.HandleFunc("/api/guesses", handlers.GuessesHandler())

	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"message":"Wordle Tournament API","version":"1.0.0"}`)
	})
}

func (s *Server) Start(port string) error {
	addr := ":" + port
	return http.ListenAndServe(addr, s.mux)
}

type StartRequest struct {
	TeamID string `json:"team_id"`
}

type StartResponse struct {
	RunID string `json:"run_id"`
}

func (s *Server) postStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "HTTP Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req StartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid json body", http.StatusBadRequest)
		return
	}

	if err := wordle.ValidateTeamId(req.TeamID); err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	runID, err := s.tournament.Start(req.TeamID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(StartResponse{RunID: runID})
}
