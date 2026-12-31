package wordle

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"wordle-tournament-backend/internal/common"
)

type testStore struct {
	teamID, runID  string
	createErr      error
	run, saved     *Run
	getErr, putErr error
}

func (s *testStore) PutDefaultActiveRun(teamID, runID string) error {
	s.teamID, s.runID = teamID, runID
	return s.createErr
}

func (s *testStore) GetActiveRun(teamID, runID string) (*Run, error) {
	s.teamID, s.runID = teamID, runID
	return s.run, s.getErr
}

func (s *testStore) PutActiveRun(run *Run) error {
	s.saved = run
	return s.putErr
}

func TestStart(t *testing.T) {
	store := &testStore{}
	tournament := NewTournament(store)
	id, err := tournament.Start("team")
	if err != nil {
		t.Fatal(err)
	}
	if uuid.Validate(id) != nil || store.teamID != "team" || store.runID != id {
		t.Fatalf("returned %q, stored team %q and run %q", id, store.teamID, store.runID)
	}

	store.createErr = errors.New("write failed")
	if id, err := tournament.Start("team"); id != "" || !errors.Is(err, store.createErr) {
		t.Fatalf("failed start returned %q, %v", id, err)
	}
}

func TestSubmitGuesses(t *testing.T) {
	run := &Run{Games: make([]Game, common.NumTargetWords)}
	guesses := make([]string, len(run.Games))
	for i := range guesses {
		run.Games[i].Answer = "crane"
		guesses[i] = common.DummyGuess
	}
	guesses[0], guesses[1] = "crane", "built"
	run.Games[2].Solved, run.Games[2].NumGuesses = true, 2

	store := &testStore{run: run}
	tournament := NewTournament(store)
	hints, err := tournament.SubmitGuesses("team", "run", guesses)
	if err != nil {
		t.Fatal(err)
	}
	if store.teamID != "team" || store.runID != "run" || store.saved != run {
		t.Fatal("expected the requested run to be updated")
	}
	if len(hints) != len(guesses) || hints[0] != "OOOOO" || hints[1] != "XXXXX" {
		t.Fatal("unexpected hints for the round")
	}
	if !run.Games[0].Solved || run.Games[1].Solved || run.Games[0].NumGuesses != 1 || run.Games[1].NumGuesses != 1 {
		t.Fatalf("unexpected game state: %+v", run.Games[:2])
	}
	for i := 2; i < len(hints); i++ {
		want := 0
		if i == 2 {
			want = 2
		}
		if hints[i] != "OOOOO" || !run.Games[i].Solved || run.Games[i].NumGuesses != want {
			t.Fatalf("dummy guess %d: %q, %+v", i, hints[i], run.Games[i])
		}
	}

	store.putErr = errors.New("write failed")
	if hints, err := tournament.SubmitGuesses("team", "run", guesses); hints != nil || !errors.Is(err, store.putErr) {
		t.Fatalf("expected no hints on write failure, got %d hints and %v", len(hints), err)
	}
}

func TestSubmitGuessesValidatesBeforeLookup(t *testing.T) {
	store := &testStore{getErr: ErrRunNotFound}
	tournament := NewTournament(store)
	if _, err := tournament.SubmitGuesses("team", "run", nil); !errors.Is(err, ErrInvalidGuessLength) || store.runID != "" {
		t.Fatalf("invalid round reached storage or returned the wrong error: %v", err)
	}
	guesses := make([]string, common.NumTargetWords)
	for i := range guesses {
		guesses[i] = common.DummyGuess
	}
	if _, err := tournament.SubmitGuesses("team", "run", guesses); !errors.Is(err, ErrRunNotFound) || store.saved != nil {
		t.Fatalf("missing run was saved or returned the wrong error: %v", err)
	}
}
