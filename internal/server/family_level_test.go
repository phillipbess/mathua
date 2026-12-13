package server

import (
	"encoding/json"
	"strings"
	"testing"
)

// The original CAT selects each item. These are controlled response patterns
// for the engine, never placement results for a real learner.
func TestGrade4PlacementLevels(t *testing.T) {
	for _, pattern := range []string{"foundations", "strong", "unknown"} {
		t.Run(pattern, func(t *testing.T) {
			h, _ := durableFixture(t, true)
			tok, id := quizGuest(t, h.mux)
			a := restartIdentity{id, tok}
			const diag = "/api/goal/diagnostic"
			familyRequest(t, h, restartIdentity{}, "GET", "/api/next", "", 401)
			q := quizPost(t, h.mux, diag, `{"concept_ids":["arith.mult.double"]}`, tok)
			familyRequest(t, h, a, "POST", "/api/quiz/session", "{}", 409)
			sid := lanternString(q, "session_id")
			var path []string
			for !lanternBool(q, "done") && len(path) < 40 {
				cid := lanternString(q, "concept_id")
				session := h.app.loadDiagnosticSession(sid)
				if cid == "" || session == nil || session.LastProblem == nil {
					t.Fatal(q)
				}
				correct := pattern == "strong" || (pattern == "foundations" && cid != productConcept)
				answer := ""
				if correct {
					answer = session.LastProblem.Answer
				}
				req, _ := json.Marshal(map[string]any{"session_id": sid, "concept_id": cid, "work_id": q["work_id"], "answer": answer, "dont_know": !correct, "elapsed": 3})
				path = append(path, cid)
				q = quizPost(t, h.mux, diag+"/answer", string(req), tok)
				if lanternBool(q, "correct") != correct {
					t.Fatalf("unexpected grade on %s, expected %t, got %v", cid, correct, q)
				}
			}
			if !lanternBool(q, "done") || len(path) == 0 {
				t.Fatal("incomplete", path)
			}
			if progress, err := h.db.GetAllProgress(id); err != nil || len(progress) > 0 {
				t.Fatalf("starting answers changed progress before plan: %v, %v", progress, err)
			}
			if got := captureGrade4Storage(t, h.app, id); got.xp != 0 || len(got.attempts) != len(path) {
				t.Fatalf("placement earned %d XP, %d attempts for %d answers", got.xp, len(got.attempts), len(path))
			}
			req, _ := json.Marshal(map[string]any{"session_id": sid})
			familyRequest(t, h, a, "POST", "/api/goal/plan", string(req), 200)
			view, head := grade4Home(t, h, a)
			if head.ID == "diagnostic" || view.Resume != "" || head.ID == "graph" {
				t.Fatal(view, head)
			}
			// These are observations for this graph and these controlled histories.
			// Do not preselect a recommendation for the scheduler.
			want := map[string]string{"foundations": productConcept, "strong": "arith.add.four_digit", "unknown": "arith.add.carry"}
			if head.ConceptID != want[pattern] || head.Action.Href != "/learn?concept="+head.ConceptID {
				t.Fatalf("unexpected frontier after %s: %+v", pattern, head)
			}
			all, err := h.db.GetAllProgress(id)
			if err != nil || len(all) == 0 {
				t.Fatalf("missing placement rows: %v", err)
			}
			for key, item := range all {
				if strings.EqualFold(item.Status, "mastered") {
					t.Fatalf("placement alone granted mastery of %s", key)
				}
			}
			if xp, _, err := h.db.GetXP(id); err != nil || xp != 0 {
				t.Fatalf("placement plan earned %d XP (%v)", xp, err)
			}
			status := "unprobed"
			if p, err := h.db.GetProgress(id, productConcept); err != nil {
				t.Fatal(err)
			} else if p != nil {
				status = p.Status
			}
			t.Logf("%s, %d checks, multiplication %s, next %s (%s). Sequence %s", pattern, len(path), status, head.Action.Href, head.Reason, strings.Join(path, ", "))
		})
	}
}

func TestGrade4PlacementSkipRecovery(t *testing.T) {
	h, reboot := durableFixture(t, true)
	tok, id := quizGuest(t, h.mux)
	const path = "/api/goal/diagnostic"
	q := quizPost(t, h.mux, path, `{"concept_ids":["arith.mult.double"]}`, tok)
	sid := lanternString(q, "session_id")
	body, _ := json.Marshal(map[string]any{"session_id": sid, "work_id": q["work_id"]})
	next := quizPost(t, h.mux, path+"/skip", string(body), tok)
	if next["work_id"] == q["work_id"] || next["question"] == nil {
		t.Fatal("skip did not advance")
	}
	h = reboot()
	if code, _ := postJSONRaw(t, h.mux, path+"/skip", string(body), tok); code != 409 {
		t.Fatalf("expected stale skip, got %d", code)
	}
	resume, _ := json.Marshal(map[string]any{"session_id": sid})
	current := quizPost(t, h.mux, path+"/resume", string(resume), tok)
	rows, err := h.db.GetAttemptsForStudent(id)
	if err != nil || len(rows) != 0 || next["work_id"] != current["work_id"] || next["question"] != current["question"] {
		t.Fatal("resuming a committed skip must preserve the next task without recording evidence")
	}
}

func TestGrade4PlacementReplay(t *testing.T) {
	h, reboot := durableFixture(t, true)
	tok, id := quizGuest(t, h.mux)
	const path = "/api/goal/diagnostic"
	q := quizPost(t, h.mux, path, `{"concept_ids":["arith.mult.double"]}`, tok)
	sid := lanternString(q, "session_id")
	body, _ := json.Marshal(map[string]any{
		"session_id": sid, "concept_id": q["concept_id"], "work_id": q["work_id"], "dont_know": true, "elapsed": 3,
	})
	next := quizPost(t, h.mux, path+"/answer", string(body), tok)
	h = reboot()
	again := quizPost(t, h.mux, path+"/answer", string(body), tok)
	rows, err := h.db.GetAttemptsForStudent(id)
	if err != nil || len(rows) != 1 || next["question"] != again["question"] || again["work_id"] != next["work_id"] {
		t.Fatalf("sent first response twice after restart, stored %d attempts (%v), second question changed %t", len(rows), err, next["question"] != again["question"])
	}
}
