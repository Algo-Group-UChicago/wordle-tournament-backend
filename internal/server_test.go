package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostOnlyRoutes(t *testing.T) {
	handler := New(nil).Handler()
	for _, path := range []string{"/api/start", "/api/guesses", "/api/end"} {
		t.Run(path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			if w.Code != http.StatusMethodNotAllowed || w.Body.String() != "HTTP Method not allowed\n" {
				t.Errorf("GET %s returned %d %q", path, w.Code, w.Body.String())
			}
		})
	}
}

func TestStartEmptyTeamID(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/start", strings.NewReader("{}"))
	New(nil).Handler().ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized || w.Body.String() != "invalid team_id: team_id cannot be empty\n" {
		t.Errorf("POST /api/start returned %d %q", w.Code, w.Body.String())
	}
}
