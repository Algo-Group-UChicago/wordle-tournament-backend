package wordle

import (
	"errors"
	"fmt"

	"wordle-tournament-backend/internal/common"
	"wordle-tournament-backend/internal/wordle/corpus"
)

var (
	ErrInvalidGuessLength = errors.New("invalid number of guesses")
	ErrWordNotInCorpus    = errors.New("word not in corpus")
	ErrInvalidWordLength  = errors.New("word must be exactly 5 characters")
	ErrInvalidTeamId      = errors.New("invalid team_id")
)

// TODO: Implement actual team validation logic.
func ValidateTeamId(teamid string) error {
	// Placeholder: always returns nil (valid)
	// In production, this would check against a database or auth service
	if teamid == "" {
		return fmt.Errorf("%w: team_id cannot be empty", ErrInvalidTeamId)
	}
	return nil
}

func ValidateGuesses(guesses []string) error {
	if len(guesses) != common.NumTargetWords {
		return fmt.Errorf("%w: expected %d, got %d", ErrInvalidGuessLength, common.NumTargetWords, len(guesses))
	}

	for _, guess := range guesses {
		if err := validateGuess(guess); err != nil {
			return err
		}
	}
	return nil
}

func validateGuess(guess string) error {
	if guess == common.DummyGuess {
		return nil
	}

	if len(guess) != common.WordLength {
		return fmt.Errorf("%w: %s", ErrInvalidWordLength, guess)
	}

	if !corpus.IsValidWord(guess) {
		return fmt.Errorf("%w: %s", ErrWordNotInCorpus, guess)
	}

	return nil
}
