package server

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Keep the guest mint and local parent login on a clean store, independent
// of the simulated review histories and the deterministic one-concept quiz.
func experienceBrowserUsers(t *testing.T) (func(http.ResponseWriter, *http.Request) bool, []string) {
	t.Helper()
	ll, err := lessons.Load("../../data/lessons")
	if err != nil {
		t.Fatal(err)
	}
	h := openHostWithLessons(t, filepath.Join(t.TempDir(), "arrival.db"), true, ll)
	t.Cleanup(func() { h.db.Close() })
	const password = "Synthetic-Only-947!"
	_, owner, err := h.app.auth.Signup("Sample parent", "localparent", password)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	env := []string{"GRADE4_TEST_PARENT_PW=" + password}
	for _, key := range []string{"BOOK", "DESK", "HOLD", "DUE", "NEXT", "REOPEN", "FRESH"} {
		who := h.profile(t, true)
		env = append(env, "GRADE4_"+key+"_ID="+who.ID, "GRADE4_"+key+"_TOKEN="+who.Token)
		switch key {
		case "HOLD":
			date := time.Now().UTC().Add(72 * time.Hour).Format(time.DateOnly)
			if err := h.db.UpdateSettings(who.ID, fmt.Sprintf(`{"pause_until":%q}`, date)); err != nil {
				t.Fatal(err)
			}
		case "DUE":
			seedDelayedHistory(t, h.app, who.ID, 8*24*time.Hour, -time.Minute)
		case "BOOK", "DESK":
			seedLanternFacts(t, h.app, who.ID)
			seedTens(t, h.app, who.ID, "120")
		case "NEXT":
			seedReadyProducts(t, h.app, who.ID, 6, 25, 27, 42)
		}
	}
	route := func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != "/api/auth/guest" && r.URL.Path != "/api/auth/login" {
			token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if token == "" {
				return false
			}
			id, err := h.app.auth.ValidateToken(token)
			if err != nil {
				return false
			}
			if st, err := h.db.GetStudent(id); err != nil || st == nil {
				return false
			}
		}
		h.mux.ServeHTTP(w, r)
		return true
	}
	return route, env
}
