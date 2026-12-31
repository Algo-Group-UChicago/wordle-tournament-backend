package wordle

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"wordle-tournament-backend/internal/common"
	"wordle-tournament-backend/internal/wordle/corpus"
)

type testStore struct {
	teamID, runID       string
	run, saved          *Run
	getErr, putErr      error
	result              Result
	writes              []string
	scoreErr, removeErr error
}

func (s *testStore) GetActiveRun(teamID, runID string) (*Run, error) {
	s.teamID, s.runID = teamID, runID
	return s.run, s.getErr
}

func (s *testStore) PutActiveRun(run *Run) error {
	s.saved = run
	return s.putErr
}

func (s *testStore) AppendScore(teamID, runID string, result Result) error {
	s.writes = append(s.writes, "score "+teamID+"/"+runID)
	s.result = result
	return s.scoreErr
}

func (s *testStore) RemoveActiveRun(teamID, runID string) error {
	s.writes = append(s.writes, "remove "+teamID+"/"+runID)
	return s.removeErr
}

func TestStart(t *testing.T) {
	store := &testStore{}
	tournament := NewTournament(store, nil)
	earliestExpiry := time.Now().Add(10 * time.Minute).Unix()
	id, err := tournament.Start("team")
	if err != nil {
		t.Fatal(err)
	}
	run := store.saved
	if uuid.Validate(id) != nil || run == nil || run.TeamID != "team" || run.RunID != id {
		t.Fatalf("expected the returned run %q to be stored for team", id)
	}
	if run.TTL < earliestExpiry || run.TTL > time.Now().Add(10*time.Minute).Unix() {
		t.Fatalf("expected a ten-minute lifetime, got expiry %d", run.TTL)
	}
	if len(run.Games) != common.NumTargetWords {
		t.Fatalf("got %d games, want %d", len(run.Games), common.NumTargetWords)
	}
	answers := corpus.GetGradingAnswerKey()
	seen := make(map[string]bool)
	for _, game := range run.Games {
		if _, ok := answers[game.Answer]; !ok || seen[game.Answer] || game.Solved || game.NumGuesses != 0 {
			t.Fatalf("invalid initial game: %+v", game)
		}
		seen[game.Answer] = true
	}

	store.putErr = errors.New("write failed")
	if id, err := tournament.Start("team"); id != "" || !errors.Is(err, store.putErr) {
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
	tournament := NewTournament(store, nil)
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
	tournament := NewTournament(store, nil)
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

func TestEnd(t *testing.T) {
	const n = common.NumTargetWords
	run := &Run{Games: make([]Game, n)}
	for i := range run.Games {
		run.Games[i] = Game{Answer: "about", Solved: true, NumGuesses: 1}
	}
	run.Games[0] = Game{Answer: "other", Solved: true, NumGuesses: 3}
	store := &testStore{run: run}
	got, err := NewTournament(store, nil).End("team", "run")
	if err != nil {
		t.Fatal(err)
	}
	// The corpus weights "about" at 6 and "other" at 5.
	want := Result{
		Score:          float64((n-1)*6+3*5) / float64((n-1)*6+5),
		AverageGuesses: float64(n+2) / n,
		Solved:         true,
	}
	if got != want || store.result != want {
		t.Fatalf("returned %+v, saved %+v, want %+v", got, store.result, want)
	}
	if !slices.Equal(store.writes, []string{"score team/run", "remove team/run"}) {
		t.Fatalf("unexpected writes: %v", store.writes)
	}
}

func TestEndStopsOnStorageError(t *testing.T) {
	failure := errors.New("storage failure")
	for _, tc := range []struct {
		name   string
		store  testStore
		writes []string
	}{
		{"lookup", testStore{getErr: failure}, nil},
		{"score", testStore{scoreErr: failure}, []string{"score team/run"}},
		{"remove", testStore{removeErr: failure}, []string{"score team/run", "remove team/run"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.store.run = &Run{Games: []Game{{Solved: false}}}
			_, err := NewTournament(&tc.store, nil).End("team", "run")
			if !errors.Is(err, failure) || !slices.Equal(tc.store.writes, tc.writes) {
				t.Fatalf("got writes %v and error %v", tc.store.writes, err)
			}
		})
	}
}
