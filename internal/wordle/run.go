package wordle

import (
	"errors"
	"strings"

	"wordle-tournament-backend/internal/common"
	"wordle-tournament-backend/internal/wordle/corpus"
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

// Result contains the weighted score and unweighted average for a finished run.
type Result struct {
	Score          float64
	AverageGuesses float64
	Solved         bool
}

func (r *Run) result() Result {
	var guesses, weightedGuesses, weights float64
	for _, game := range r.Games {
		if !game.Solved {
			return Result{}
		}
		weight := corpus.GetWordWeight(game.Answer)
		guesses += float64(game.NumGuesses)
		weightedGuesses += weight * float64(game.NumGuesses)
		weights += weight
	}

	result := Result{Solved: true, AverageGuesses: guesses / float64(common.NumTargetWords)}
	if len(r.Games) > 0 {
		result.Score = weightedGuesses / weights
	}
	return result
}
