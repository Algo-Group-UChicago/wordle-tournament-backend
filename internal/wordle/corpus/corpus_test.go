package corpus_test

import (
	"testing"

	"wordle-tournament-backend/internal/wordle"
	"wordle-tournament-backend/internal/wordle/corpus"
)

func TestCorpusLoads(t *testing.T) {
	words := corpus.GetCorpus()

	if len(words) == 0 {
		t.Error("Corpus should not be empty")
	}

	if len(words) <= 1000 {
		t.Errorf("Corpus should have many words, got %d", len(words))
	}
}

func TestAllWordsCorrectLength(t *testing.T) {
	words := corpus.GetCorpus()

	for word := range words {
		if len(word) != wordle.WordLength {
			t.Errorf("Word '%s' is not %d letters", word, wordle.WordLength)
		}
	}
}

func TestIsValidWord(t *testing.T) {
	tests := []struct {
		word  string
		valid bool
	}{
		{"crane", true},
		{"hello", true},
		{"zzzzz", false},
		{"notinlist", false},
	}

	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			result := corpus.IsValidWord(tt.word)
			if result != tt.valid {
				t.Errorf("IsValidWord(%q) = %v, want %v", tt.word, result, tt.valid)
			}
		})
	}
}

func TestCaseSensitive(t *testing.T) {
	// Assuming corpus is lowercase
	if !corpus.IsValidWord("crane") {
		t.Error("Expected 'crane' to be valid")
	}

	if corpus.IsValidWord("CRANE") {
		t.Error("Expected 'CRANE' to be invalid (case sensitive)")
	}
}
