package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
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

// Only the exact reference field and its 12-hex opaque ID may contain
// coincidental answer digits. Keep scanning all other fields and prose.
var opaqueExportRefs = regexp.MustCompile(`"(?:attempt_ref":"att|session_ref":"sess|item_ref":"item|event_id":"ev|placement_probe_ref":"probe)_[0-9a-f]{12}"`)

func exportHasUpcomingAnswer(raw string) bool {
	return strings.Contains(opaqueExportRefs.ReplaceAllString(raw, ""), "162")
}

func TestGrade4ExportAnswerContrast(t *testing.T) {
	for field, ref := range map[string]string{"attempt_ref": "att", "session_ref": "sess", "item_ref": "item", "event_id": "ev", "placement_probe_ref": "probe"} {
		if exportHasUpcomingAnswer(fmt.Sprintf(`{"%s":"%s_00162abc0123"}`, field, ref)) {
			t.Errorf("opaque %s treated as a solution", field)
		}
	}
	for _, raw := range []string{`{"answer":162}`, `{"hint":"Try 162 lights"}`, `{"item_ref":"162"}`, `{"item_ref":"item_00162abc0123","answer":"162"}`} {
		if !exportHasUpcomingAnswer(raw) {
			t.Errorf("missed actual solution in %s", raw)
		}
	}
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
	for _, forbidden := range []string{a.ID, owner.ID, a.Token, b.ID, "password", "expected", "attempt_id", "student_id", "private value", "session_id", "27 × 6"} {
		if strings.Contains(raw, forbidden) {
			t.Fatal("private disclosure", forbidden)
		}
	}
	if exportHasUpcomingAnswer(raw) {
		t.Fatal("upcoming answer in export")
	}
	if !strings.Contains(raw, date) || !strings.Contains(raw, "Lessons are paused") || !strings.Contains(opaqueExportRefs.ReplaceAllString(raw, ""), "150") {
		t.Fatal("wrong export", raw)
	}
	resumed := familyRequest(t, h, owner, "POST", controlPath, body("resume"), 200)
	var snapshot map[string]json.RawMessage
	if err := json.Unmarshal([]byte(resumed), &snapshot); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"stance", "weekly", "topics", "dimensions", "course_weekly", "strands"} {
		if _, ok := snapshot[field]; !ok {
			t.Errorf("resumed report missing %s", field)
		}
	}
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
	// A restored record must contain exactly the same facts. Each export
	// gets its own current reporting window, checked before comparing.
	export := func(host *restartHost) map[string]any {
		t.Helper()
		started := time.Now().UTC().Truncate(time.Second)
		raw := familyRequest(t, host, owner, "POST", controlPath, body, 200)
		var facts map[string]any
		if err := json.Unmarshal([]byte(raw), &facts); err != nil {
			t.Fatal("invalid export", err)
		}
		stripExportReportClocks(t, facts, started)
		return facts
	}
	report := export(h)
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
	if second := export(recovered); !reflect.DeepEqual(report, second) {
		t.Fatal("report did not recover", second)
	}
	if again := quizPost(t, recovered.mux, "/api/quiz/session", "{}", a.Token); !reflect.DeepEqual(active, again) {
		t.Fatal("quiz did not recover")
	}
}

func stripExportReportClocks(t *testing.T, facts map[string]any, started time.Time) {
	t.Helper()
	weekly, _ := facts["weekly"].(map[string]any)
	from, err := time.Parse(time.RFC3339, fmt.Sprint(weekly["window_start"]))
	if err != nil {
		t.Fatal("missing window start", err)
	}
	asOf, err := time.Parse(time.RFC3339, fmt.Sprint(weekly["as_of"]))
	if err != nil || asOf.Before(started) || asOf.After(time.Now()) || asOf.Sub(from) != 7*24*time.Hour {
		t.Fatal("wrong reporting window", from, asOf, err)
	}
	delete(weekly, "window_start")
	delete(weekly, "as_of")
	checkWindow := func(label string, m map[string]any) {
		if m == nil {
			return
		}
		var winStart, winAsOf time.Time
		var hasStart, hasAsOf bool
		for _, field := range []string{"window_start", "as_of"} {
			rawVal, ok := m[field]
			if !ok {
				continue
			}
			ts, parseErr := time.Parse(time.RFC3339, fmt.Sprint(rawVal))
			if parseErr != nil {
				t.Fatalf("invalid %s.%s timestamp %v: %v", label, field, rawVal, parseErr)
			}
			if field == "window_start" {
				winStart, hasStart = ts, true
			}
			if field == "as_of" {
				winAsOf, hasAsOf = ts, true
				if ts.Before(started) || ts.After(time.Now().Add(time.Second)) {
					t.Fatalf("out-of-range %s.as_of %v", label, rawVal)
				}
			}
			delete(m, field)
		}
		if hasStart && hasAsOf && winAsOf.Sub(winStart) != 7*24*time.Hour {
			t.Fatalf("wrong %s reporting window: %v to %v", label, winStart, winAsOf)
		}
	}
	if cw, ok := facts["course_weekly"].(map[string]any); ok {
		checkWindow("course_weekly", cw)
	}
	if sum, ok := facts["summary"].(map[string]any); ok {
		if rawExp, exists := sum["exported_at"]; exists {
			expAt, parseErr := time.Parse(time.RFC3339, fmt.Sprint(rawExp))
			if parseErr != nil || expAt.Before(started) || expAt.After(time.Now().Add(time.Second)) {
				t.Fatal("wrong summary exported_at", rawExp, parseErr)
			}
			delete(sum, "exported_at")
		}
		if wd, ok := sum["weekly_delta"].(map[string]any); ok {
			checkWindow("summary.weekly_delta", wd)
		}
	}
	if diag, ok := facts["diagnostics"].(map[string]any); ok {
		if meta, ok := diag["meta"].(map[string]any); ok {
			if rawExp, exists := meta["exported_at"]; exists {
				expAt, parseErr := time.Parse(time.RFC3339, fmt.Sprint(rawExp))
				if parseErr != nil || expAt.Before(started) || expAt.After(time.Now().Add(time.Second)) {
					t.Fatal("wrong diagnostics exported_at", rawExp, parseErr)
				}
				delete(meta, "exported_at")
			}
		}
	}
}

func TestGrade4ReviewExportStripsPendingDecision(t *testing.T) {
	h, _ := durableFixture(t, true)
	a, b, c, owner := h.profile(t, true), h.profile(t, true), h.profile(t, true), h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	if err := h.db.SetStudentRole(b.ID, storage.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	// Learner a completes 25 x 6 independently (150) and has pending 6 x 42 stretch wall.
	seedReadyProducts(t, h.app, a.ID, 6, 25, 27, 42)
	first := quizPost(t, h.mux, "/api/quiz/session", "{}", a.Token)
	quizPost(t, h.mux, "/api/quiz/answer", productRequest(first, "150", false, 18), a.Token)
	code, page, _ := openLanternMode(t, h.mux, a.Token, "1")
	if code != 200 || page.Step != "stretch" || page.Rows != 6 || page.Width != 42 {
		t.Fatalf("expected pending 6x42 stretch wall, got code=%d page=%+v", code, page)
	}

	reqA := fmt.Sprintf(`{"student_id":%q,"action":"export"}`, a.ID)
	// Role checks stay enforced for export.
	familyRequest(t, h, restartIdentity{}, "POST", controlPath, reqA, 401)
	familyRequest(t, h, a, "POST", controlPath, reqA, 403)
	familyRequest(t, h, b, "POST", controlPath, reqA, 403)

	decodeMap := func(raw string) map[string]any {
		t.Helper()
		var out map[string]any
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("invalid json: %v body=%s", err, raw)
		}
		return out
	}
	findCalcDim := func(doc map[string]any) map[string]any {
		t.Helper()
		dims, _ := doc["dimensions"].([]any)
		for _, item := range dims {
			m, _ := item.(map[string]any)
			if m["dimension"] == "calculation" {
				return m
			}
		}
		t.Fatalf("missing calculation dimension in %v", doc)
		return nil
	}

	// Normal private on-screen evidence still shows the pending stretch decision and saved evidence.
	onScreenRaw := familyRequest(t, h, owner, "POST", notePath, fmt.Sprintf(`{"student_id":%q}`, a.ID), 200)
	onScreen := decodeMap(onScreenRaw)
	onScreenDecision, _ := onScreen["decision"].(map[string]any)
	checkLearnerCopy(t, onScreenRaw)
	if onScreenDecision["reason"] == "" || onScreenDecision["question"] != "6 rows of 42 lights. How many lights altogether?" {
		t.Fatalf("on-screen decision missing pending stretch details: %v", onScreenDecision)
	}
	onScreenCalc := findCalcDim(onScreen)
	if _, err := time.Parse(time.DateOnly, fmt.Sprint(onScreenCalc["date"])); err != nil {
		t.Fatal("missing date for original quiz answer", onScreenCalc)
	}
	if onScreenCalc["question"] != "What is 25 × 6?" || onScreenCalc["first"] != "150" {
		t.Fatalf("on-screen calculation evidence mismatch: %v", onScreenCalc)
	}
	// Staff admin can still view on-screen evidence without owner controls.
	staffRaw := familyRequest(t, h, b, "POST", notePath, fmt.Sprintf(`{"student_id":%q}`, a.ID), 200)
	if strings.Contains(staffRaw, `"controls"`) {
		t.Fatalf("staff on-screen evidence exposed controls: %s", staffRaw)
	}

	// Owner JSON export must strip upcoming question and decision.first while keeping completed evidence.
	exportRaw := familyRequest(t, h, owner, "POST", controlPath, reqA, 200)
	for _, forbidden := range []string{"6 rows of 42", "lights altogether"} {
		if strings.Contains(exportRaw, forbidden) {
			t.Fatalf("owner export leaked upcoming stretch prompt %q: %s", forbidden, exportRaw)
		}
	}
	checkLearnerCopy(t, exportRaw)
	exported := decodeMap(exportRaw)
	if _, hasControls := exported["controls"]; !hasControls {
		t.Fatalf("owner export missing controls: %s", exportRaw)
	}
	exportDecision, _ := exported["decision"].(map[string]any)
	if exportDecision["reason"] == "" {
		t.Fatalf("owner export missing decision.reason: %v", exportDecision)
	}
	if _, hasQuestion := exportDecision["question"]; hasQuestion {
		t.Fatalf("owner export leaked decision.question: %v", exportDecision)
	}
	if _, hasFirst := exportDecision["first"]; hasFirst {
		t.Fatalf("owner export leaked decision.first: %v", exportDecision)
	}
	exportCalc := findCalcDim(exported)
	if exportCalc["question"] != "What is 25 × 6?" || exportCalc["first"] != "150" {
		t.Fatalf("owner export lost completed calculation evidence: %v", exportCalc)
	}
	exportWeekly, _ := exported["weekly"].(map[string]any)
	exportExample, _ := exportWeekly["example"].(map[string]any)
	if exportExample["question"] != "What is 25 × 6?" || exportExample["first"] != "150" {
		t.Fatalf("owner export lost weekly example evidence: %v", exportExample)
	}
	// Exporting must not alter subsequent private on-screen evidence.
	afterExportDecision, _ := decodeMap(familyRequest(t, h, owner, "POST", notePath, fmt.Sprintf(`{"student_id":%q}`, a.ID), 200))["decision"].(map[string]any)
	if afterExportDecision["question"] != "6 rows of 42 lights. How many lights altogether?" {
		t.Fatalf("on-screen decision changed after export: %v", afterExportDecision)
	}

	// Learner c uses a clue on 25 x 6 and has pending 6 x 27 follow-up quiz question.
	seedReadyProducts(t, h.app, c.ID, 6, 25, 27, 42)
	qC := quizPost(t, h.mux, "/api/quiz/session", "{}", c.Token)
	quizPost(t, h.mux, "/api/quiz/answer", productRequest(qC, "", true, 18), c.Token)
	guidedC := quizPost(t, h.mux, "/api/quiz/session", "{}", c.Token)
	quizPost(t, h.mux, "/api/quiz/answer", productRequest(guidedC, "150", false, 18), c.Token)
	quizPost(t, h.mux, "/api/quiz/session", "{}", c.Token)

	onScreenCRaw := familyRequest(t, h, owner, "POST", notePath, fmt.Sprintf(`{"student_id":%q}`, c.ID), 200)
	onScreenCDecision, _ := decodeMap(onScreenCRaw)["decision"].(map[string]any)
	if onScreenCDecision["question"] != "What is 6 × 27?" || onScreenCDecision["assisted"] != true {
		t.Fatalf("on-screen follow-up decision mismatch: %v", onScreenCDecision)
	}

	exportCRaw := familyRequest(t, h, owner, "POST", controlPath, fmt.Sprintf(`{"student_id":%q,"action":"export"}`, c.ID), 200)
	for _, forbidden := range []string{"6 × 27", "27 × 6"} {
		if strings.Contains(exportCRaw, forbidden) {
			t.Fatalf("owner export leaked upcoming quiz prompt %q: %s", forbidden, exportCRaw)
		}
	}
	exportCDecision, _ := decodeMap(exportCRaw)["decision"].(map[string]any)
	checkLearnerCopy(t, fmt.Sprint(exportCDecision["reason"]))
	if exportCDecision["reason"] == "" || exportCDecision["assisted"] != true {
		t.Fatalf("owner export lost follow-up reason/assisted: %v", exportCDecision)
	}
	if _, hasQuestion := exportCDecision["question"]; hasQuestion {
		t.Fatalf("owner export leaked follow-up decision.question: %v", exportCDecision)
	}
	if _, hasFirst := exportCDecision["first"]; hasFirst {
		t.Fatalf("owner export leaked follow-up decision.first: %v", exportCDecision)
	}

	entries, err := h.db.ListAdminAudit(10, 0)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 export audit entries, got len=%d err=%v entries=%+v", len(entries), err, entries)
	}
	for _, entry := range entries {
		if entry.ActorID != owner.ID || entry.Action != storage.ActionFamilyExport || (entry.EntityID != a.ID && entry.EntityID != c.ID) {
			t.Fatalf("unexpected audit entry: %+v", entry)
		}
	}
}
