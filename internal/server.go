package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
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
	s.mux.HandleFunc("/api/end", s.postEnd)
	s.mux.HandleFunc("/api/guesses", s.postGuesses)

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

type GuessesRequest struct {
	TeamId  string   `json:"team_id"`
	RunId   string   `json:"run_id"`
	Guesses []string `json:"guesses"`
}

type GuessesResponse struct {
	Hints []string `json:"hints"`
}

func (s *Server) postGuesses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "HTTP Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req GuessesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid json body", http.StatusBadRequest)
		return
	}

	if req.TeamId == "" {
		http.Error(w, "team_id cannot be empty", http.StatusBadRequest)
		return
	}

	if req.RunId == "" {
		http.Error(w, "run_id cannot be empty", http.StatusBadRequest)
		return
	}

	log.Printf("guesses: TeamID=%s RunID=%s", req.TeamId, req.RunId)

	hints, err := s.tournament.SubmitGuesses(req.TeamId, req.RunId, req.Guesses)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, wordle.ErrRunNotFound) || errors.Is(err, wordle.ErrInvalidGuessLength) ||
			errors.Is(err, wordle.ErrInvalidWordLength) || errors.Is(err, wordle.ErrWordNotInCorpus) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}

	response := GuessesResponse{
		Hints: hints,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

type EndRequest struct {
	TeamID string `json:"team_id"`
	RunID  string `json:"run_id"`
}

type EndResponse struct {
	Score          float64 `json:"score"`
	AverageGuesses float64 `json:"average_guesses"`
	Solved         bool    `json:"solved"`
}

func (s *Server) postEnd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "HTTP Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req EndRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid json body", http.StatusBadRequest)
		return
	}

	if req.TeamID == "" {
		http.Error(w, "team_id cannot be empty", http.StatusBadRequest)
		return
	}

	if req.RunID == "" {
		http.Error(w, "run_id cannot be empty", http.StatusBadRequest)
		return
	}

	result, err := s.tournament.End(req.TeamID, req.RunID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, wordle.ErrRunNotFound) {
			status = http.StatusBadRequest
		}
		http.Error(w, err.Error(), status)
		return
	}

	response := EndResponse{
		Score:          result.Score,
		AverageGuesses: result.AverageGuesses,
		Solved:         result.Solved,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
