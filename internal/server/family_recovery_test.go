package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

func TestFamilyRecoveryAuthGatingAndRestore(t *testing.T) {
	// Flag-off server must return 404 on both recovery endpoints.
	hOff, _ := durableFixture(t, false)
	hOff.app.grade4 = false
	ownerOffTok, ownerOff, err := hOff.app.auth.Signup("Parent", "parentoff", "Synthetic-Only-947!")
	if err != nil {
		t.Fatal(err)
	}
	if err := hOff.db.SetStudentRole(ownerOff.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/admin/family/learners", ""},
		{http.MethodPost, "/api/admin/family/recover", `{"student_id":"guest_1"}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set("Authorization", "Bearer "+ownerOffTok)
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		hOff.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("flag-off %s %s = %d, want 404", tc.method, tc.path, rec.Code)
		}
	}

	// Flag-on server: verify auth, role isolation, listing and full recovery.
	h, _ := durableFixture(t, true)
	ownerTok, owner, err := h.app.auth.Signup("Parent", "localparent", "Synthetic-Only-947!")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	regTok, regUser, err := h.app.auth.Signup("Registered", "regstudent", "Synthetic-Only-947!")
	if err != nil {
		t.Fatal(err)
	}
	adminTok, adminUser, err := h.app.auth.Signup("AdminStaff", "adminstaff", "Synthetic-Only-947!")
	if err != nil {
		t.Fatal(err)
	}
	if err := h.db.SetStudentRole(adminUser.ID, storage.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	learnerA := h.profile(t, true)
	learnerB := h.profile(t, true)
	// Completed Lantern bookmark on learnerB must NOT mark has_pending=true.
	if err := h.db.UpsertServerSession(lanternBookmark, learnerB.ID, `{"step":"done","wall23_done":true}`, ""); err != nil {
		t.Fatal(err)
	}

	// Cleared lesson revisions survive completion to prevent stale writes.
	if err := h.db.UpsertServerSession(grade4LessonBookmark, learnerB.ID, `{"max_seq":57,"concepts":{"arith.add.four_digit":{"concept_id":"arith.add.four_digit","cleared":true,"client_seq":57}}}`, ""); err != nil {
		t.Fatal(err)
	}

	// Seed real attempts and an active lesson bookmark with a typed draft on learnerA only.
	sessA, err := h.db.CreateSession(learnerA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sessA.ID,
		StudentID: learnerA.ID,
		ConceptID: "arith.sub.zeros",
		Question:  "3,000 - 1,458 = ?",
		Answer:    "1542",
		Expected:  "1542",
		Correct:   true,
		Source:    "practice",
		Timestamp: time.Now().Add(-5 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	saveBody := `{"concept_id":"arith.sub.zeros","kp_index":1,"consecutive":1,"answered":1,"correct":1,"draft":"2542","client_seq":1,"pending_question":{"question":"4,000 - 1,458 = ?","answer_hint":"Enter one whole number."}}`
	familyRequest(t, h, learnerA, http.MethodPost, "/api/study/lesson-state", saveBody, http.StatusOK)

	// Unauthenticated and non-owner calls must be rejected.
	unauth := httptest.NewRecorder()
	h.mux.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/api/admin/family/learners", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated learners = %d, want 401", unauth.Code)
	}
	for _, tok := range []string{learnerA.Token, regTok, adminTok} {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/family/learners", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("non-owner learners = %d, want 403", rec.Code)
		}
	}

	// Owner listing returns only recoverable guest learners, ranked with learnerA first.
	listReq := httptest.NewRequest(http.MethodGet, "/api/admin/family/learners", nil)
	listReq.Header.Set("Authorization", "Bearer "+ownerTok)
	listRec := httptest.NewRecorder()
	h.mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("owner learners = %d: %s", listRec.Code, listRec.Body.String())
	}
	var listRes struct {
		Learners []familyLearnerSummary `json:"learners"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listRes); err != nil {
		t.Fatalf("decode learners: %v", err)
	}
	if len(listRes.Learners) != 2 {
		t.Fatalf("learners len = %d, want 2 (only guest learners): %+v", len(listRes.Learners), listRes.Learners)
	}
	if listRes.Learners[0].StudentID != learnerA.ID || !listRes.Learners[0].HasProgress || !listRes.Learners[0].HasPending || listRes.Learners[0].Attempts != 1 {
		t.Fatalf("unexpected first learner summary: %+v", listRes.Learners[0])
	}
	if listRes.Learners[1].StudentID != learnerB.ID || listRes.Learners[1].HasPending {
		t.Fatalf("completed Lantern profile must not report has_pending=true: %+v", listRes.Learners[1])
	}
	for _, item := range listRes.Learners {
		if item.StudentID == owner.ID || item.StudentID == regUser.ID || item.StudentID == adminUser.ID {
			t.Fatalf("non-guest account leaked into recoverable list: %+v", item)
		}
	}

	// Owner cannot recover their own account, a registered password account or an unknown ID.
	for _, tc := range []struct {
		id   string
		want int
	}{
		{owner.ID, http.StatusForbidden},
		{regUser.ID, http.StatusForbidden},
		{"guest_missing", http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/admin/family/recover", bytes.NewBufferString(`{"student_id":"`+tc.id+`"}`))
		req.Header.Set("Authorization", "Bearer "+ownerTok)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("recover(%s) = %d, want %d: %s", tc.id, rec.Code, tc.want, rec.Body.String())
		}
	}

	// Owner recovers learnerA onto a fresh browser (new bearer token, same student_id).
	recReq := httptest.NewRequest(http.MethodPost, "/api/admin/family/recover", bytes.NewBufferString(`{"student_id":"`+learnerA.ID+`"}`))
	recReq.Header.Set("Authorization", "Bearer "+ownerTok)
	recReq.Header.Set("Content-Type", "application/json")
	recRec := httptest.NewRecorder()
	h.mux.ServeHTTP(recRec, recReq)
	if recRec.Code != http.StatusOK {
		t.Fatalf("recover(learnerA) = %d: %s", recRec.Code, recRec.Body.String())
	}
	var recovered struct {
		StudentID string `json:"student_id"`
		Token     string `json:"token"`
	}
	if err := json.Unmarshal(recRec.Body.Bytes(), &recovered); err != nil {
		t.Fatalf("decode recover: %v", err)
	}
	if recovered.StudentID != learnerA.ID || recovered.Token == "" {
		t.Fatalf("bad recover payload: %+v", recovered)
	}

	// Using ONLY the recovered bearer token returns learnerA's exact pending draft without touching learnerB.
	freshBrowser := restartIdentity{ID: recovered.StudentID, Token: recovered.Token}
	stateRaw := familyRequest(t, h, freshBrowser, http.MethodGet, "/api/study/lesson-state", "", http.StatusOK)
	var stateRes struct {
		State *struct {
			ConceptID string `json:"concept_id"`
			Draft     string `json:"draft"`
		} `json:"state"`
	}
	if err := json.Unmarshal([]byte(stateRaw), &stateRes); err != nil || stateRes.State == nil {
		t.Fatalf("recovered lesson state decode failed: err=%v body=%s", err, stateRaw)
	}
	if stateRes.State.ConceptID != "arith.sub.zeros" || stateRes.State.Draft != "2542" {
		t.Fatalf("recovered state mismatch: %+v", stateRes.State)
	}
	// Learner B remains completely isolated and empty.
	stateBRaw := familyRequest(t, h, learnerB, http.MethodGet, "/api/study/lesson-state", "", http.StatusOK)
	var stateBRes struct {
		State *struct {
			ConceptID string `json:"concept_id"`
		} `json:"state"`
	}
	if err := json.Unmarshal([]byte(stateBRaw), &stateBRes); err != nil {
		t.Fatalf("decode learnerB state: %v", err)
	}
	if stateBRes.State != nil {
		t.Fatalf("learnerB leaked learnerA state: %+v", stateBRes.State)
	}
}

func TestLanternScratchLessonScope(t *testing.T) {
	// Flag-off returns 404.
	hOff, _ := durableFixture(t, false)
	hOff.app.grade4 = false
	uOff := hOff.profile(t, false)
	familyRequest(t, hOff, uOff, http.MethodPost, "/api/study/scratch", `{"scope":"lesson","item":"arith.sub.zeros"}`, http.StatusNotFound)

	h, _ := durableFixture(t, true)
	u1 := h.profile(t, true)
	u2 := h.profile(t, true)

	// Save scratch for a standard Grade 4 lesson, reload it and verify optimistic concurrency.
	put1 := familyRequest(t, h, u1, http.MethodPost, "/api/study/scratch", `{"scope":"lesson","item":"arith.sub.zeros","text":"3000 - 1400 = 1600","revision":0}`, http.StatusOK)
	var r1 struct {
		Text     string `json:"text"`
		Revision int    `json:"revision"`
	}
	if err := json.Unmarshal([]byte(put1), &r1); err != nil || r1.Revision != 1 || r1.Text != "3000 - 1400 = 1600" {
		t.Fatalf("unexpected put1: err=%v body=%s", err, put1)
	}

	get1 := familyRequest(t, h, u1, http.MethodPost, "/api/study/scratch", `{"scope":"lesson","item":"arith.sub.zeros"}`, http.StatusOK)
	var g1 struct {
		Text     string `json:"text"`
		Revision int    `json:"revision"`
	}
	if err := json.Unmarshal([]byte(get1), &g1); err != nil || g1.Revision != 1 || g1.Text != "3000 - 1400 = 1600" {
		t.Fatalf("unexpected get1: err=%v body=%s", err, get1)
	}

	// Stale revision conflicts cleanly with 409.
	familyRequest(t, h, u1, http.MethodPost, "/api/study/scratch", `{"scope":"lesson","item":"arith.sub.zeros","text":"stale","revision":0}`, http.StatusConflict)

	// Separate learner stays empty.
	get2 := familyRequest(t, h, u2, http.MethodPost, "/api/study/scratch", `{"scope":"lesson","item":"arith.sub.zeros"}`, http.StatusOK)
	var g2 struct {
		Text     string `json:"text"`
		Revision int    `json:"revision"`
	}
	if err := json.Unmarshal([]byte(get2), &g2); err != nil || g2.Text != "" || g2.Revision != 0 {
		t.Fatalf("learner u2 leaked u1 lesson scratch: %s", get2)
	}
}

func TestLanternWeeklyMethodPromptAndGuidedItems(t *testing.T) {
	if got := lanternPracticePromptLabel("independent26"); got != "6 × 26" {
		t.Fatalf("independent26 label = %q, want 6 × 26", got)
	}
	if got := lanternPracticePromptLabel("guided24"); got != "6 × 24" {
		t.Fatalf("guided24 label = %q, want 6 × 24", got)
	}
	if got := lanternPracticePromptLabel("transfer24"); got != "7 × 24" {
		t.Fatalf("transfer24 label = %q, want 7 × 24", got)
	}

	h, _ := durableFixture(t, true)
	u := h.profile(t, true)
	now := time.Now().UTC()
	progressPayload := map[string]any{
		"items": map[string]any{
			"guided24":      map[string]any{"done": true},
			"independent26": map[string]any{"done": true, "method": "6x20=120, 6x6=36", "method_at": now.UnixNano()},
		},
	}
	rawProg, _ := json.Marshal(progressPayload)
	if err := h.db.UpsertServerSession(lanternBookmark, u.ID, string(rawProg), ""); err != nil {
		t.Fatal(err)
	}
	weekly, _, err := h.app.lanternWeeklyWithRec(u.ID, nil, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if weekly.GuidedItems != 2 {
		t.Fatalf("weekly.GuidedItems = %d, want 2", weekly.GuidedItems)
	}
	if weekly.Method != "6x20=120, 6x6=36" || weekly.MethodPrompt != "6 × 26" {
		t.Fatalf("weekly method mismatch: method=%q prompt=%q", weekly.Method, weekly.MethodPrompt)
	}
}
