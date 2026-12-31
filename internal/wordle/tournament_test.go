package wordle

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

type testStore struct {
	teamID, runID string
	createErr     error
}

func (s *testStore) PutDefaultActiveRun(teamID, runID string) error {
	s.teamID, s.runID = teamID, runID
	return s.createErr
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
