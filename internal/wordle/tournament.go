package wordle

import "github.com/google/uuid"

// Store persists tournament runs.
type Store interface {
	PutDefaultActiveRun(teamID, runID string) error
}

// Tournament coordinates Wordle runs across teams.
type Tournament struct {
	store Store
}

// NewTournament creates a tournament backed by store.
func NewTournament(store Store) *Tournament {
	return &Tournament{store: store}
}

// Start creates a run for the team and returns its ID.
func (t *Tournament) Start(teamID string) (string, error) {
	runID := uuid.New().String()
	if err := t.store.PutDefaultActiveRun(teamID, runID); err != nil {
		return "", err
	}
	return runID, nil
}
