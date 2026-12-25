package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// TestGoalDiagnosticAnswer_DuplicatePostReplaysTheVerdict is the duplicate
// submission case: the second POST of the same concept must return exactly the
// verdict the first one produced, not a second grading and not an error.
func TestGoalDiagnosticAnswer_DuplicatePostReplaysTheVerdict(t *testing.T) {
	_, mux := twoConceptServer(t)

	code, start := postJSON(t, mux, "/api/goal/diagnostic", `{"name":"tester","concept_ids":["a","b"]}`)
	if code != 200 {
		t.Fatalf("start: %d %v", code, start)
	}
	sid, _ := start["session_id"].(string)
	cid, _ := start["concept_id"].(string)
	body := fmt.Sprintf(`{"session_id":%q,"concept_id":%q,"answer":"4","elapsed":5.0}`, sid, cid)

	firstCode, first := postJSON(t, mux, "/api/goal/diagnostic/answer", body)
	if firstCode != 200 {
		t.Fatalf("first answer: %d %v", firstCode, first)
	}
	secondCode, second := postJSON(t, mux, "/api/goal/diagnostic/answer", body)
	if secondCode != 200 {
		t.Fatalf("replayed answer: %d %v", secondCode, second)
	}

	firstJSON, _ := json.Marshal(first)
	secondJSON, _ := json.Marshal(second)
	if string(firstJSON) != string(secondJSON) {
		t.Errorf("replay differs from the first verdict:\nfirst  %s\nsecond %s", firstJSON, secondJSON)
	}
}

// TestGrade4DiagnosticReplayIntegritySentinel locks EU-02 across duplicate-tab
// replays, arrival orders, dont_know conflicts, simultaneous races, cross-learner
// isolation and timed-quiz payload mismatch:
//   - Identical lost-response retry (with different elapsed) replays 200 with
//     1 durable SQLite row and zero internal metadata leaked.
//   - Conflicting wrong answer after right (105 -> 12) returns 409, 1 row.
//   - Conflicting right answer after wrong (> -> =) returns 409, 1 row.
//   - Conflicting dont_know vs typed answer returns 409; identical dont_know replays 200.
//   - Simultaneous duplicate-tab requests yield exactly one 200, one 409 and 1 row.
//   - Another learner cannot answer or steal the session (403).
func TestGrade4DiagnosticReplayIntegritySentinel(t *testing.T) {
	h, _ := durableFixture(t, true)
	tok1, id1 := quizGuest(t, h.mux)
	tok2, id2 := quizGuest(t, h.mux)
	learner := restartIdentity{ID: id1, Token: tok1}
	other := restartIdentity{ID: id2, Token: tok2}

	postAs := func(p restartIdentity, path, body string) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+p.Token)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	startCode, start := postAs(learner, "/api/goal/diagnostic",
		`{"concept_ids":["arith.mult.double","arith.sub.zeros","frac.ops.compare"]}`)
	if startCode != 200 {
		t.Fatalf("start diagnostic: %d %v", startCode, start)
	}
	sid, _ := start["session_id"].(string)
	cid1, _ := start["concept_id"].(string)
	work1, _ := start["work_id"].(string)
	if sid == "" || cid1 == "" || work1 == "" {
		t.Fatalf("missing session/concept/work_id on start: %v", start)
	}

	currentExpected := func() string {
		t.Helper()
		sess := h.app.loadDiagnosticSession(sid)
		if sess == nil || sess.LastProblem == nil {
			t.Fatalf("expected active diagnostic session %s", sid)
		}
		return sess.LastProblem.Answer
	}
	wrongFor := func(exp string) string {
		if strings.TrimSpace(exp) == "999999" {
			return "888888"
		}
		return "999999"
	}

	// Probe 1: Tab 1 submits right answer -> 200.
	exp1 := currentExpected()
	ansBody := func(cid, work, ans string, dk bool, elapsed float64) string {
		b, _ := json.Marshal(map[string]any{
			"session_id": sid, "concept_id": cid, "work_id": work,
			"answer": ans, "dont_know": dk, "elapsed": elapsed,
		})
		return string(b)
	}

	// Cross-learner control must fail with 403 before mutating anything.
	cOther, _ := postAs(other, "/api/goal/diagnostic/answer", ansBody(cid1, work1, exp1, false, 4.0))
	if cOther != 403 {
		t.Fatalf("cross-learner diagnostic submit got %d, want 403", cOther)
	}

	c1, r1 := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid1, work1, exp1, false, 4.0))
	if c1 != 200 || r1["correct"] != true {
		t.Fatalf("probe 1 right answer: %d %v", c1, r1)
	}
	if _, leaked := r1["_submitted_answer"]; leaked {
		t.Fatalf("internal _submitted_answer leaked in response: %v", r1)
	}
	if _, leaked := r1["_submitted_dont_know"]; leaked {
		t.Fatalf("internal _submitted_dont_know leaked in response: %v", r1)
	}

	// Identical lost-response retry (different elapsed, surrounding spaces) replays 200 with 1 row.
	c1Dup, r1Dup := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid1, work1, " "+exp1+" ", false, 9.5))
	if c1Dup != 200 || r1Dup["correct"] != true {
		t.Fatalf("identical retry should replay 200 true: %d %v", c1Dup, r1Dup)
	}
	if _, leaked := r1Dup["_submitted_answer"]; leaked {
		t.Fatalf("internal _submitted_answer leaked in replay: %v", r1Dup)
	}

	// Conflicting wrong answer on same probe (105 -> 12) must return 409, never replay Correct.
	c1Conflict, r1Conflict := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid1, work1, wrongFor(exp1), false, 5.0))
	if c1Conflict != 409 {
		t.Fatalf("conflicting wrong answer after right must return 409, got %d %v", c1Conflict, r1Conflict)
	}
	// Conflicting dont_know after typed answer must also return 409.
	c1DK, _ := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid1, work1, "", true, 5.0))
	if c1DK != 409 {
		t.Fatalf("conflicting dont_know after typed answer must return 409, got %d", c1DK)
	}
	atts, err := h.db.GetAttemptsForStudent(learner.ID)
	if err != nil || len(atts) != 1 {
		t.Fatalf("expected 1 durable attempt after probe 1 replays/conflicts, got %d (err=%v)", len(atts), err)
	}

	// Probe 2 (reverse order: wrong first, then conflicting right answer -> 409).
	cid2, _ := r1["concept_id"].(string)
	work2, _ := r1["work_id"].(string)
	exp2 := currentExpected()
	wrong2 := wrongFor(exp2)
	c2, r2 := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid2, work2, wrong2, false, 4.0))
	if c2 != 200 || r2["correct"] != false {
		t.Fatalf("probe 2 wrong answer: %d %v", c2, r2)
	}
	c2Conflict, r2Conflict := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid2, work2, exp2, false, 6.0))
	if c2Conflict != 409 {
		t.Fatalf("conflicting right answer after wrong must return 409, got %d %v", c2Conflict, r2Conflict)
	}
	c2Dup, r2Dup := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid2, work2, wrong2, false, 7.0))
	if c2Dup != 200 || r2Dup["correct"] != false {
		t.Fatalf("identical wrong retry should replay 200 false: %d %v", c2Dup, r2Dup)
	}
	atts, err = h.db.GetAttemptsForStudent(learner.ID)
	if err != nil || len(atts) != 2 {
		t.Fatalf("expected 2 durable attempts after probe 2, got %d (err=%v)", len(atts), err)
	}

	// Probe 3: dont_know identical replay succeeds; conflicting typed answer returns 409.
	cid3, _ := r2["concept_id"].(string)
	work3, _ := r2["work_id"].(string)
	exp3 := currentExpected()
	c3, r3 := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid3, work3, "", true, 3.0))
	if c3 != 200 {
		t.Fatalf("probe 3 dont_know: %d %v", c3, r3)
	}
	c3Dup, _ := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid3, work3, "", true, 6.0))
	if c3Dup != 200 {
		t.Fatalf("identical dont_know retry must replay 200, got %d", c3Dup)
	}
	c3Conflict, _ := postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid3, work3, exp3, false, 6.0))
	if c3Conflict != 409 {
		t.Fatalf("conflicting typed answer after dont_know must return 409, got %d", c3Conflict)
	}

	// Probe 4: simultaneous conflicting duplicate-tab race -> exactly one 200, one 409, +1 row.
	if done, _ := r3["done"].(bool); !done {
		cid4, _ := r3["concept_id"].(string)
		work4, _ := r3["work_id"].(string)
		exp4 := currentExpected()
		wrong4 := wrongFor(exp4)
		beforeRace, _ := h.db.GetAttemptsForStudent(learner.ID)

		var wg sync.WaitGroup
		codes := make([]int, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			codes[0], _ = postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid4, work4, exp4, false, 5.0))
		}()
		go func() {
			defer wg.Done()
			codes[1], _ = postAs(learner, "/api/goal/diagnostic/answer", ansBody(cid4, work4, wrong4, false, 5.0))
		}()
		wg.Wait()

		okCount, conflictCount := 0, 0
		for _, c := range codes {
			if c == 200 {
				okCount++
			} else if c == 409 {
				conflictCount++
			}
		}
		if okCount != 1 || conflictCount != 1 {
			t.Fatalf("simultaneous conflicting submit must yield one 200 and one 409, got %v", codes)
		}
		afterRace, _ := h.db.GetAttemptsForStudent(learner.ID)
		if len(afterRace) != len(beforeRace)+1 {
			t.Fatalf("simultaneous conflicting submit must write exactly 1 row, got delta %d", len(afterRace)-len(beforeRace))
		}
	}

	// Timed Quiz payload conflict and identical dont_know retry checks under Grade 4.
	tqUser := h.profile(t, true)
	for _, cid := range []string{"arith.add.single", "arith.sub.single"} {
		seedQuizLearned(t, h.db, tqUser.ID, cid, "PRACTICING", 0.5)
	}
	if err := h.db.AwardXP(tqUser.ID, 500, "test", "seed"); err != nil {
		t.Fatal(err)
	}
	tqStartCode, tqStart := postAs(tqUser, "/api/timed-quiz/session", `{}`)
	if tqStartCode != 200 {
		t.Fatalf("start timed quiz: %d %v", tqStartCode, tqStart)
	}
	runID, _ := tqStart["run_id"].(string)
	rawItems, _ := tqStart["items"].([]any)
	if runID == "" || len(rawItems) < 2 {
		t.Fatalf("expected timed quiz run with >=2 items, got %v", tqStart)
	}
	item1, _ := rawItems[0].(map[string]any)
	item2, _ := rawItems[1].(map[string]any)
	item1ID, _ := item1["item_id"].(string)
	item2ID, _ := item2["item_id"].(string)

	// Blank non-dont_know answer rejected with 400 under Grade 4.
	cBlank, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"   ","dont_know":false,"elapsed":5,"submission_id":"tq-blank"}`, runID, item1ID))
	if cBlank != 400 {
		t.Fatalf("blank non-dont_know timed quiz answer got %d, want 400", cBlank)
	}

	// Item 1: typed answer -> identical replay 200, conflicting answer 409, conflicting dont_know 409.
	cTQ1, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"7","dont_know":false,"elapsed":5,"submission_id":"tq-sub-1"}`, runID, item1ID))
	if cTQ1 != 200 {
		t.Fatalf("timed quiz item 1 answer: %d", cTQ1)
	}
	cTQ1Dup, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":" 7 ","dont_know":false,"elapsed":8,"submission_id":"tq-sub-1"}`, runID, item1ID))
	if cTQ1Dup != 200 {
		t.Fatalf("timed quiz item 1 identical replay got %d, want 200", cTQ1Dup)
	}
	cTQ1Diff, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"9","dont_know":false,"elapsed":8,"submission_id":"tq-sub-1"}`, runID, item1ID))
	if cTQ1Diff != 409 {
		t.Fatalf("timed quiz item 1 conflicting answer got %d, want 409", cTQ1Diff)
	}
	cTQ1DK, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"","dont_know":true,"elapsed":8,"submission_id":"tq-sub-1"}`, runID, item1ID))
	if cTQ1DK != 409 {
		t.Fatalf("timed quiz item 1 conflicting dont_know got %d, want 409", cTQ1DK)
	}

	// Item 2: dont_know with leftover answer text -> identical dont_know retry replays 200,
	// conflicting typed answer returns 409.
	cTQ2, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"42","dont_know":true,"elapsed":5,"submission_id":"tq-sub-2"}`, runID, item2ID))
	if cTQ2 != 200 {
		t.Fatalf("timed quiz item 2 dont_know: %d", cTQ2)
	}
	cTQ2Dup, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"42","dont_know":true,"elapsed":9,"submission_id":"tq-sub-2"}`, runID, item2ID))
	if cTQ2Dup != 200 {
		t.Fatalf("timed quiz item 2 identical dont_know retry got %d, want 200", cTQ2Dup)
	}
	cTQ2Conflict, _ := postAs(tqUser, "/api/timed-quiz/answer",
		fmt.Sprintf(`{"run_id":%q,"item_id":%q,"answer":"42","dont_know":false,"elapsed":9,"submission_id":"tq-sub-2"}`, runID, item2ID))
	if cTQ2Conflict != 409 {
		t.Fatalf("timed quiz item 2 conflicting typed answer after dont_know got %d, want 409", cTQ2Conflict)
	}

	// R2 legacy/partial/malformed diagnostic verdict identity controls in an isolated
	// disposable file-backed restartHost (avoids writeLimiter overlap with main run).
	t.Run("LegacyAndMalformedIdentity", func(t *testing.T) {
		r2DB := filepath.Join(t.TempDir(), "r2_legacy.db")
		r2Host := openRestartHost(t, r2DB, true)
		defer r2Host.db.Close()
		r2Tok, r2ID := quizGuest(t, r2Host.mux)
		r2Post := func(path, body string) (int, map[string]any) {
			t.Helper()
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+r2Tok)
			rec := httptest.NewRecorder()
			r2Host.mux.ServeHTTP(rec, req)
			var out map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &out)
			return rec.Code, out
		}
		sc, st := r2Post("/api/goal/diagnostic", `{"concept_ids":["arith.mult.double","arith.sub.zeros"]}`)
		if sc != 200 {
			t.Fatalf("r2 start: %d %v", sc, st)
		}
		r2SID, _ := st["session_id"].(string)
		r2CID, _ := st["concept_id"].(string)
		r2Work, _ := st["work_id"].(string)
		sess := r2Host.app.loadDiagnosticSession(r2SID)
		if sess == nil || sess.LastProblem == nil {
			t.Fatalf("expected active r2 session")
		}
		r2Exp := sess.LastProblem.Answer
		r2Wrong := wrongFor(r2Exp)
		r2Body := func(ans string) string {
			b, _ := json.Marshal(map[string]any{
				"session_id": r2SID, "concept_id": r2CID, "work_id": r2Work,
				"answer": ans, "dont_know": false, "elapsed": 5.0,
			})
			return string(b)
		}
		if c, r := r2Post("/api/goal/diagnostic/answer", r2Body(r2Exp)); c != 200 || r["correct"] != true {
			t.Fatalf("r2 initial answer: %d %v", c, r)
		}
		if c, r := r2Post("/api/goal/diagnostic/answer", r2Body(r2Exp)); c != 200 || r["correct"] != true {
			t.Fatalf("r2 current-format identical retry: %d %v", c, r)
		}

		pKey := r2SID + ":probe:" + r2Work
		origRaw, found, err := r2Host.db.DiagnosticAttemptResponse(pKey)
		if err != nil || !found {
			t.Fatalf("expected stored verdict for %s: found=%v err=%v", pKey, found, err)
		}
		rawSQL, err := sql.Open("sqlite3", r2DB)
		if err != nil {
			t.Fatalf("open r2 sqlite: %v", err)
		}
		defer rawSQL.Close()
		var baseVerdict map[string]any
		if err := json.Unmarshal([]byte(origRaw), &baseVerdict); err != nil {
			t.Fatalf("unmarshal r2 verdict: %v", err)
		}
		updateRow := func(mutated map[string]any) {
			t.Helper()
			b, _ := json.Marshal(mutated)
			res, uerr := rawSQL.Exec(`UPDATE diagnostic_answers SET response = ? WHERE attempt_id = ?`, string(b), pKey)
			if uerr != nil {
				t.Fatalf("update diagnostic_answers: %v", uerr)
			}
			if n, _ := res.RowsAffected(); n != 1 {
				t.Fatalf("expected 1 updated row, got %d", n)
			}
		}
		clone := func() map[string]any {
			cp := make(map[string]any, len(baseVerdict))
			for k, v := range baseVerdict {
				cp[k] = v
			}
			return cp
		}
		for _, tc := range []struct {
			name   string
			mutate func(map[string]any)
		}{
			{"legacy_missing_both", func(m map[string]any) { delete(m, "_submitted_answer"); delete(m, "_submitted_dont_know") }},
			{"partial_missing_dont_know", func(m map[string]any) { delete(m, "_submitted_dont_know") }},
			{"partial_missing_answer", func(m map[string]any) { delete(m, "_submitted_answer") }},
			{"malformed_answer_type", func(m map[string]any) { m["_submitted_answer"] = 12345 }},
			{"malformed_dont_know_type", func(m map[string]any) { m["_submitted_dont_know"] = "false" }},
			{"malformed_answer_null", func(m map[string]any) { m["_submitted_answer"] = nil }},
			{"malformed_dont_know_null", func(m map[string]any) { m["_submitted_dont_know"] = nil }},
		} {
			m := clone()
			tc.mutate(m)
			updateRow(m)
			if c, r := r2Post("/api/goal/diagnostic/answer", r2Body(r2Wrong)); c != 409 {
				t.Fatalf("EU-02 R2 [%s] conflicting wrong answer must return 409, got %d %v", tc.name, c, r)
			}
			if c, r := r2Post("/api/goal/diagnostic/answer", r2Body(r2Exp)); c != 409 {
				t.Fatalf("EU-02 R2 [%s] unverifiable replay must return 409 neutral recovery, got %d %v", tc.name, c, r)
			}
		}
		updateRow(clone())
		if c, r := r2Post("/api/goal/diagnostic/answer", r2Body(r2Exp)); c != 200 || r["correct"] != true {
			t.Fatalf("EU-02 R2 restored current-format identical retry must replay 200 true, got %d %v", c, r)
		}
		if attsR2, aerr := r2Host.db.GetAttemptsForStudent(r2ID); aerr != nil || len(attsR2) != 1 {
			t.Fatalf("EU-02 R2 must preserve exactly 1 attempt row, got %d (err=%v)", len(attsR2), aerr)
		}
	})
}
