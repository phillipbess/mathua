package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

const controlPath = "/api/admin/lantern/controls"
const notePath = "/api/admin/lantern/evidence"

func familyRequest(t *testing.T, h *restartHost, p restartIdentity, method, path, body string, status int) string {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if p.Token != "" {
		r.Header.Set("Authorization", "Bearer "+p.Token)
	}
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.mux.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s got %d expected %d %s", method, path, w.Code, status, w.Body.String())
	}
	if (path == notePath || path == controlPath) && status == 200 && w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("cacheable family response")
	}
	return w.Body.String()
}

func TestGrade4ReviewControls(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a, b, owner := h.profile(t, true), h.profile(t, true), h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	if err := h.db.UpdateSettings(a.ID, `{"theme":"dark","other":"private value"}`); err != nil {
		t.Fatal(err)
	}
	seedDelayedHistory(t, h.app, a.ID, 7*24*time.Hour, -time.Minute)
	first := quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token)
	before := captureGrade4Storage(t, h.app, a.ID)
	other := captureGrade4Storage(t, h.app, b.ID)
	date := time.Now().UTC().Add(96 * time.Hour).Format(time.DateOnly)
	body := func(action string) string {
		return fmt.Sprintf(`{"student_id":%q,"action":%q,"until":%q}`, a.ID, action, date)
	}
	for _, path := range []string{notePath, controlPath} {
		for _, who := range []restartIdentity{a, b} {
			familyRequest(t, h, who, "POST", path, body("pause"), 403)
			familyRequest(t, h, who, "GET", path+"?student_id="+a.ID, "", 403)
		}
		familyRequest(t, h, restartIdentity{}, "POST", path, body("export"), 401)
		familyRequest(t, h, owner, "GET", path, "", 405)
	}
	familyRequest(t, h, owner, "POST", controlPath, strings.Replace(body("pause"), date, "1999-11-22", 1), 400)
	familyRequest(t, h, owner, "POST", controlPath, body("mastered"), 400)
	familyRequest(t, h, owner, "POST", controlPath, body("clear_placement"), 409)
	familyRequest(t, h, owner, "POST", controlPath, body("pause"), 200)
	h = reboot()
	raw := familyRequest(t, h, a, "GET", "/api/settings", "", 200)
	if !strings.Contains(raw, date) || !strings.Contains(raw, "private value") {
		t.Fatal("settings overwritten", raw)
	}
	raw = familyRequest(t, h, a, "PUT", "/api/settings", `{"theme":"bright","PAUSE_UNTIL":""}`, 200)
	if !strings.Contains(raw, date) || !strings.Contains(raw, "bright") {
		t.Fatal("settings bypass", raw)
	}
	for _, path := range []string{"/api/reviews/session", "/api/reviews/answer", "/api/quiz/session", "/api/quiz/answer", "/api/study/answer", "/api/study/lantern", "/api/goal/diagnostic"} {
		familyRequest(t, h, a, "POST", path, "{}", 409)
	}
	familyRequest(t, h, a, "GET", "/api/lessons/"+productID+"/practice", "", 409)
	if paused(b.ID, h.db) {
		t.Fatal("pause crossed profile")
	}
	raw = familyRequest(t, h, owner, "POST", controlPath, body("export"), 200)
	for _, forbidden := range []string{a.ID, owner.ID, a.Token, b.ID, "password", "expected", "attempt_id", "student_id", "private value", "session_id", "27 × 6", "162"} {
		if strings.Contains(raw, forbidden) {
			t.Fatal("private disclosure", forbidden)
		}
	}
	if !strings.Contains(raw, date) || !strings.Contains(raw, "Lessons are paused") || !strings.Contains(raw, "150") {
		t.Fatal("wrong export", raw)
	}
	familyRequest(t, h, owner, "POST", controlPath, body("resume"), 200)
	if paused(a.ID, h.db) {
		t.Fatal("pause persisted")
	}
	if second := quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token); !reflect.DeepEqual(first, second) {
		t.Fatal("lost active work")
	}
	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
	assertGrade4StorageUnchanged(t, h.app, b.ID, other)
	entries, err := h.db.ListAdminAudit(20, 0)
	if err != nil || len(entries) != 3 {
		t.Fatal("audit", entries, err)
	}
	for _, entry := range entries {
		if entry.EntityID != a.ID || entry.ActorID != owner.ID || strings.Contains(entry.BeforeJSON+entry.AfterJSON, "private value") {
			t.Fatal(entry)
		}
	}
	// A staff role with read access is still not the owner.
	if err = h.db.SetStudentRole(b.ID, storage.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if note := familyRequest(t, h, b, "POST", notePath, body("export"), 200); strings.Contains(note, `"controls"`) {
		t.Fatal("staff got controls")
	}
	familyRequest(t, h, b, "POST", controlPath, body("pause"), 403)
}

func TestGrade4ReviewPlacement(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a, parent := h.profile(t, true), h.profile(t, true)
	if err := h.db.SetStudentRole(parent.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	seed := storage.ConceptProgress{StudentID: a.ID, ConceptID: productID, Status: string(mastery.StatusLearning), PlacementSeeded: true}
	if err := h.db.UpsertProgress(&seed); err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"student_id":%q,"action":"clear_placement"}`, a.ID)
	note := familyRequest(t, h, parent, "POST", notePath, body, 200)
	if !strings.Contains(note, `"placement_seeded":true`) {
		t.Fatal(note)
	}
	familyRequest(t, h, parent, "POST", controlPath, body, 200)
	h = reboot()
	if row, err := h.db.GetProgress(a.ID, productID); err != nil || row != nil {
		t.Fatal("seed retained", row, err)
	}
	familyRequest(t, h, parent, "POST", controlPath, body, 409)
	seedMixedHistory(t, h.app, a.ID)
	// Simulate an old placement bit left alongside genuine attempt rows.
	if err := h.db.UpsertProgress(&seed); err != nil {
		t.Fatal(err)
	}
	before := captureGrade4Storage(t, h.app, a.ID)
	familyRequest(t, h, parent, "POST", controlPath, body, 409)
	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
	entries, err := h.db.ListAdminAudit(5, 0)
	if err != nil || len(entries) != 1 || entries[0].Action != storage.ActionFamilyPlacement {
		t.Fatal(entries, err)
	}
}

func TestGrade4ReviewRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.db")
	h := openRestartHost(t, path, true)
	a, b, owner := h.profile(t, true), h.profile(t, true), h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	seedMixedHistory(t, h.app, a.ID)
	seedDelayedHistory(t, h.app, b.ID, 2*24*time.Hour, -time.Minute)
	active := quizPost(t, h.mux, "/api/quiz/session", "{}", a.Token)
	if err := h.db.UpsertServerSession(lanternBookmark, a.ID, `{"step":"done"}`, ""); err != nil {
		t.Fatal(err)
	}
	before := captureGrade4Storage(t, h.app, a.ID)
	other := captureGrade4Storage(t, h.app, b.ID)
	body := fmt.Sprintf(`{"student_id":%q,"action":"export"}`, a.ID)
	report := familyRequest(t, h, owner, "POST", controlPath, body, 200)
	if !json.Valid([]byte(report)) {
		t.Fatal("invalid export")
	}
	if err := h.db.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	restore := filepath.Join(dir, "restore.db")
	if err = os.WriteFile(restore, data, 0600); err != nil {
		t.Fatal(err)
	}
	h = openRestartHost(t, path, true)
	defer h.db.Close()
	familyRequest(t, h, a, "POST", "/api/account/reset", `{"phrase":"wrong"}`, 400)
	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
	familyRequest(t, h, a, "POST", "/api/account/reset", `{"phrase":"reset my progress"}`, 200)
	empty := func() {
		t.Helper()
		if rows, err := h.db.GetAttemptsForStudent(a.ID); err != nil || len(rows) != 0 {
			t.Fatal("attempts survived", err)
		}
		for _, k := range []string{storage.QuizExposures, storage.QuizBookmark, lanternBookmark} {
			if _, _, ok, err := h.db.GetServerSession(k, a.ID); ok || err != nil {
				t.Fatal("private work survived", k, err)
			}
		}
		assertGrade4StorageUnchanged(t, h.app, b.ID, other)
	}
	empty()
	if row, err := h.db.GetStudent(a.ID); err != nil || row == nil {
		t.Fatal("reset deleted identity")
	}
	// Reset removed the old prerequisites too. Seed an independent
	// due check for deletion instead of bypassing quiz eligibility.
	seedDelayedHistory(t, h.app, a.ID, 2*24*time.Hour, -time.Minute)
	pending := quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token)
	if pending["question"] == nil {
		t.Fatal("missing deletion fixture")
	}
	familyRequest(t, h, a, "DELETE", "/api/account", `{"phrase":"delete my account"}`, 200)
	if row, err := h.db.GetActiveSession(lanternString(pending, "session_id")); err != nil || row != nil {
		t.Fatal("review survived deletion", err)
	}
	empty()
	familyRequest(t, h, owner, "POST", controlPath, body, 404)
	recovered := openRestartHost(t, restore, true)
	defer recovered.db.Close()
	assertGrade4StorageUnchanged(t, recovered.app, a.ID, before)
	assertGrade4StorageUnchanged(t, recovered.app, b.ID, other)
	if second := familyRequest(t, recovered, owner, "POST", controlPath, body, 200); second != report {
		t.Fatal("report did not recover", second)
	}
	if again := quizPost(t, recovered.mux, "/api/quiz/session", "{}", a.Token); !reflect.DeepEqual(active, again) {
		t.Fatal("quiz did not recover")
	}
}
