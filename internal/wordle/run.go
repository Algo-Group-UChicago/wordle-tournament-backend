package wordle

import (
	"errors"
	"math/rand"
	"strings"
	"time"

	"wordle-tournament-backend/internal/common"
	"wordle-tournament-backend/internal/wordle/corpus"
)

const ActiveRunTTL = 10 * time.Minute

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

func newRun(teamID, runID string, randomSeed *int64) *Run {
	answers := corpus.GetGradingAnswerKey()
	words := make([]string, 0, len(answers))
	for word := range answers {
		words = append(words, word)
	}

	seed := time.Now().UnixNano()
	if randomSeed != nil {
		seed = *randomSeed
	}
	rng := rand.New(rand.NewSource(seed))
	selected := make(map[string]bool)
	games := make([]Game, 0, common.NumTargetWords)
	for len(games) < common.NumTargetWords {
		answer := words[rng.Intn(len(words))]
		if !selected[answer] {
			selected[answer] = true
			games = append(games, Game{Answer: answer})
		}
	}

	return &Run{
		TeamID: teamID,
		RunID:  runID,
		Games:  games,
		TTL:    time.Now().Add(ActiveRunTTL).Unix(),
	}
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
