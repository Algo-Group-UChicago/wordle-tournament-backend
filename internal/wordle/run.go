package wordle

import (
	"errors"
	"strings"

	"wordle-tournament-backend/internal/common"
)

var ErrRunNotFound = errors.New("run expired or not found")

// Game represents a single Wordle game within a run.
type Game struct {
	Solved     bool   `json:"solved" dynamodbav:"solved"`
	NumGuesses int    `json:"num_guesses" dynamodbav:"num_guesses"`
	Answer     string `json:"answer" dynamodbav:"answer"`
}

// Run tracks the games in a single tournament attempt.
type Run struct {
	TeamID string `dynamodbav:"team_id"`
	RunID  string `dynamodbav:"run_id"`
	Games  []Game `dynamodbav:"games"`
	TTL    int64  `dynamodbav:"ttl"`
}

func (r *Run) applyGuesses(guesses []string) []string {
	answers := make([]string, len(r.Games))
	for i := range r.Games {
		answers[i] = r.Games[i].Answer
	}
	hints := GradeGuesses(guesses, answers)
	correct := strings.Repeat("O", common.WordLength)
	for i, hint := range hints {
		game := &r.Games[i]
		// The middleware uses DummyGuess for solved games, including in the first round.
		if !game.Solved && guesses[i] != common.DummyGuess {
			game.NumGuesses++
		}
		if hint == correct {
			game.Solved = true
		}
	}
	return hints
}
