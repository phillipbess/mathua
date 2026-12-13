package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestGrade4ReviewReport(t *testing.T) {
	for _, kind := range []string{"review", "mixed", "routine"} {
		t.Run(kind, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a, b := h.profile(t, true), h.profile(t, true)
			source, start, submit := "quiz", "/api/quiz/session", "/api/quiz/answer"
			if kind == "review" {
				source, start, submit = "review", "/api/reviews/session", "/api/reviews/answer"
				seedDelayedHistory(t, h.app, a.ID, 7*24*time.Hour, -time.Minute)
			} else if kind == "mixed" {
				seedMixedHistory(t, h.app, a.ID)
			} else {
				seedReadyProducts(t, h.app, a.ID, 6, 25, 27, 42)
			}
			open := func() map[string]any { return quizPost(t, h.mux, start, "{}", a.Token) }
			q := open()
			var item, stem, answer string
			switch kind {
			case "review":
				item = lanternString(lanternMapField(q, "question"), "attempt_id")
				stem = lanternString(lanternMapField(q, "question"), "question")
				answer = reviewPostBody(q, "162")
			case "mixed":
				// Retire the second question after a scored first one.
				q = quizPost(t, h.mux, submit, mixedResponse(t, q, false), a.Token)
				item = lanternString(lanternMapField(q, "lesson"), "item_id")
				stem = lanternString(lanternMapField(q, "lesson"), "prompt")
				answer = mixedResponse(t, q, false)
			case "routine":
				item = lanternString(q, "work_id")
				stem = lanternString(q, "question")
				answer = fmt.Sprintf(`{"session_id":%q,"work_id":%q,"concept_id":%q,"question":%s,"answer":"150","elapsed":7}`, q["session_id"], item, productID, quoteJSON(stem))
			}
			if stem == "" || item == "" {
				t.Fatal(q)
			}
			before := captureGrade4Storage(t, h.app, a.ID)
			other := captureGrade4Storage(t, h.app, b.ID)
			h = reboot()
			report, _ := json.Marshal(map[string]any{"reporter_id": a.ID, "kind": "question", "reason": "formatting", "source": source, "session_id": q["session_id"], "concept_id": productID, "attempt_id": item, "question": stem})
			for _, x := range []struct {
				who  restartIdentity
				data string
			}{
				{b, string(report)}, {a, strings.Replace(string(report), item, "wrong", 1)}, {a, strings.Replace(string(report), q["session_id"].(string), "other", 1)},
			} {
				if row := quizPost(t, h.mux, "/api/reports", x.data, x.who.Token); row["held"] != nil {
					t.Fatal("invalid report affected check", row)
				}
			}
			out := quizPost(t, h.mux, "/api/reports", string(report), a.Token)
			if out["held"] != true {
				t.Fatalf("unconfirmed report %+v %s %s", out, stem, item)
			}
			saved, err := h.db.GetReport(int64(out["id"].(float64)))
			if err != nil || saved == nil || saved.Question != stem || saved.ReporterID != a.ID || saved.Status != "open" {
				t.Fatal("report missing", err, saved)
			}
			for i := 0; i < 2; i++ {
				if code, body := postJSONRaw(t, h.mux, submit, answer, a.Token); code < 400 || code >= 500 {
					t.Fatal("held response accepted", code, body)
				}
				assertGrade4StorageUnchanged(t, h.app, a.ID, before)
				assertGrade4StorageUnchanged(t, h.app, b.ID, other)
				if i == 0 {
					h = reboot()
				}
			}
			seen, err := h.app.lanternSeen(a.ID)
			if err != nil || len(seen) == 0 || !seen[len(seen)-1].Reported {
				t.Fatal("held exposure lost", err, seen)
			}
			if kind == "review" {
				fresh := open()
				if got := lanternString(lanternMapField(fresh, "question"), "question"); got != `\(28 \times 6 = ?\)` {
					t.Fatal("unexpected replacement", fresh)
				}
				if r, err := h.app.lanternWeekly(a.ID); err != nil || r.Retention.Latest != nil {
					t.Fatal(r, err)
				}
			} else if due, err := h.app.eng.QuizDue(a.ID); err != nil || !due {
				t.Fatal("report consumed quiz", err)
			}
		})
	}
}
