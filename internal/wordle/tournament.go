package wordle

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
