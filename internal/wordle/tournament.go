package wordle

import "github.com/google/uuid"

// Store persists tournament runs.
type Store interface {
	GetActiveRun(teamID, runID string) (*Run, error)
	PutActiveRun(run *Run) error
	AppendScore(teamID, runID string, result Result) error
	RemoveActiveRun(teamID, runID string) error
}

// Tournament coordinates Wordle runs across teams.
type Tournament struct {
	store      Store
	randomSeed *int64
}

// NewTournament uses a fresh time-based seed for each run when randomSeed is nil.
func NewTournament(store Store, randomSeed *int64) *Tournament {
	return &Tournament{store: store, randomSeed: randomSeed}
}

// Start creates a run for the team and returns its ID.
func (t *Tournament) Start(teamID string) (string, error) {
	runID := uuid.New().String()
	run := newRun(teamID, runID, t.randomSeed)
	if err := t.store.PutActiveRun(run); err != nil {
		return "", err
	}
	return runID, nil
}

// SubmitGuesses validates a round and saves the updated games before returning hints.
func (t *Tournament) SubmitGuesses(teamID, runID string, guesses []string) ([]string, error) {
	if err := ValidateGuesses(guesses); err != nil {
		return nil, err
	}

	run, err := t.store.GetActiveRun(teamID, runID)
	if err != nil {
		return nil, err
	}

	hints := run.applyGuesses(guesses)
	if err := t.store.PutActiveRun(run); err != nil {
		return nil, err
	}
	return hints, nil
}

// End records the result before removing the active run.
func (t *Tournament) End(teamID, runID string) (Result, error) {
	run, err := t.store.GetActiveRun(teamID, runID)
	if err != nil {
		return Result{}, err
	}

	result := run.result()
	if err := t.store.AppendScore(teamID, runID, result); err != nil {
		return Result{}, err
	}
	if err := t.store.RemoveActiveRun(teamID, runID); err != nil {
		return Result{}, err
	}
	return result, nil
}
