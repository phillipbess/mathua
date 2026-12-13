package server

import (
	"encoding/json"
	"fmt"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/latex"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
	"strconv"
	"strings"
	"testing"
	"time"
)

func seedReadyProducts(t *testing.T, s *Server, id string, rows, width, peer, harder int) {
	t.Helper()
	prior, err := s.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	then := time.Now().UTC().Add(-36 * time.Hour)
	add := func(cid, q, ans string) {
		then = then.Add(time.Minute)
		if _, err := s.repo.RecordAttempt(storage.AttemptEntry{SessionID: prior.ID, StudentID: id, ConceptID: cid, Source: "quiz", Question: latex.Canonicalize(q, latex.Generators), Answer: ans, Expected: ans, Correct: true, ElapsedSeconds: 9, Timestamp: then}); err != nil {
			t.Fatal(err)
		}
	}
	add("arith.mult.concept", "3 groups of 4 = ?", "12")
	for _, n := range []int{width % 10, peer % 10, harder % 10, width / 10, harder / 10} {
		p := arithmetic.MultiplicationProblem(rows, n)
		add("arith.mult.tables", p.Question, p.Answer)
	}
	for _, n := range []int{width / 10 * 10, harder / 10 * 10} {
		p := arithmetic.MultiplicationProblem(n, rows)
		add(productID, p.Question, p.Answer)
	}
	for _, n := range []int{width, peer, harder} {
		a, b := n/10*10*rows, n%10*rows
		add("arith.add.triple", fmt.Sprintf(`\(%d + %d = ?\)`, a, b), strconv.Itoa(a+b))
	}
	add(productID, "There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?", "split,5 × 20: 100,5 × 6: 30")
	add(productID, "Each of 7 trays holds 22 muffins. How many muffins are there altogether?", "154")
	if err := s.repo.UpsertProgress(&storage.ConceptProgress{StudentID: id, ConceptID: productID, Status: string(mastery.StatusPracticing), LastAttempted: &then, Attempts: 4, Streak: 2, WeaknessScore: 0.78}); err != nil {
		t.Fatal(err)
	}
	if err := s.repo.AwardXP(id, engine.QuizGateXP, "test", "routine"); err != nil {
		t.Fatal(err)
	}
}

func productRequest(start map[string]any, answer string, help bool, elapsed float64) string {
	b, _ := json.Marshal(map[string]any{"concept_id": productID, "session_id": start["session_id"], "question": start["question"], "work_id": start["work_id"], "answer": answer, "clue": help, "elapsed": elapsed, "scratch": "my own working"})
	return string(b)
}

func TestGrade4ProgressionPair(t *testing.T) {
	for _, tc := range []struct {
		name    string
		elapsed float64
		draft   string
	}{
		{"independent", 18, ""}, {"slow", 72, ""}, {"fast", 8, ""}, {"help", 18, ""}, {"second", 18, "12"}, {"wrong with help", 18, ""}, {"miss", 18, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a := h.profile(t, true)
			seedReadyProducts(t, h.app, a.ID, 6, 25, 27, 42)
			before := captureGrade4Storage(t, h.app, a.ID)
			start := func() map[string]any { return quizPost(t, h.mux, "/api/quiz/session", "{}", a.Token) }
			answer := func(q map[string]any, response string, clue bool) map[string]any {
				return quizPost(t, h.mux, "/api/quiz/answer", productRequest(q, response, clue, tc.elapsed), a.Token)
			}
			q := start()
			if q["question"] != arithmetic.MultiplicationProblem(25, 6).Question || q["closed_book"] != true || q["work_id"] == nil {
				t.Fatal("unmatched initial question", q)
			}
			first := q
			h = reboot()
			q = start()
			if first["work_id"] != q["work_id"] || first["question"] != q["question"] {
				t.Fatal("lost initial assignment", q)
			}
			want := "150"
			help := tc.name == "help" || tc.name == "second" || tc.name == "wrong with help"
			if help {
				answer(q, tc.draft, true)
				h = reboot()
				practice := start()
				if practice["practice"] == nil || lanternMapField(practice, "draft")["scratch"] != "my own working" {
					t.Fatal("lost practice", practice)
				}
				decision, err := h.app.productDecisionFor(a.ID)
				if err != nil || decision == nil || !decision.Assisted || decision.First != "" {
					t.Fatal("draft is not a first attempt", decision, err)
				}
				if tc.name == "wrong with help" {
					failed := answer(practice, "125", false)
					if failed["replacement"] != nil || failed["practice"] == nil || failed["practice_correct"] != false {
						t.Fatal(failed)
					}
					assertGrade4StorageUnchanged(t, h.app, a.ID, before)
					return
				}
				res := answer(practice, "150", false)
				if res["replacement"] != arithmetic.MultiplicationProblem(27, 6).Question {
					t.Fatal("unjustified peer", res)
				}
				h = reboot()
				q = start()
				if q["question"] != res["replacement"] || q["practice"] != nil || q["work_id"] != res["work_id"] {
					t.Fatal("lost peer", q)
				}
				if code, _ := postJSONRaw(t, h.mux, "/api/quiz/answer", productRequest(first, "150", false, 18), a.Token); code != 409 {
					t.Fatal("old work", code)
				}
				assertGrade4StorageUnchanged(t, h.app, a.ID, before)
				notes, err := h.app.lanternEvidenceNotes(a.ID)
				if err != nil || notes[0].First != "" || notes[0].Helped != 1 || notes[0].Attempts != 0 {
					t.Fatal("assisted evidence", notes, err)
				}
				seen, err := h.app.lanternSeen(a.ID)
				if err != nil || len(seen) != 2 || seen[0].Clue == nil || seen[0].Clue.Answer != tc.draft || seen[0].Correction != "150" || seen[1].Product == nil || !seen[1].Product.AfterClue || len(seen[1].Product.Proof) < 6 {
					t.Fatal("persistent decision", seen, err)
				}
				if tc.name == "second" {
					answer(q, "", true)
					h = reboot()
					result := answer(start(), "162", false)
					if result["replacement"] != nil || lanternMapField(result, "practice")["model"] != true {
						t.Fatal("no smaller model", result)
					}
					h = reboot()
					if lanternMapField(start(), "practice")["model"] != true {
						t.Fatal("model lost")
					}
					assertGrade4StorageUnchanged(t, h.app, a.ID, before)
					return
				}
				want = "162"
			}
			if tc.name == "miss" {
				want = "125"
			}
			verdict := answer(q, want, false)
			if verdict["done"] != true || verdict["correct"] != (tc.name != "miss") {
				t.Fatal("terminal result", verdict)
			}
			h = reboot()
			rows, err := h.db.GetAttemptsForStudent(a.ID)
			if err != nil {
				t.Fatal(err)
			}
			e := quiz.EvidenceForLantern(rows)
			notes, err := h.app.lanternEvidenceNotes(a.ID)
			if err != nil || notes[0].First != want || notes[0].Attempts != 1 || !e[quiz.Reasoning].Correct || !e[quiz.Application].Correct || e[quiz.Calculation].Correct != (tc.name != "miss") {
				t.Fatal("dimension change", notes, e, err)
			}
			if code, _ := postJSONRaw(t, h.mux, "/api/quiz/answer", productRequest(q, want, false, 18), a.Token); code == 200 {
				t.Fatal("replay")
			}
			rec, err := h.app.eng.RecommendNext(a.ID, nil)
			if err != nil || rec.Primary == nil {
				t.Fatal("no native next action", err)
			}
			t.Logf("help %t elapsed %.0f first %s → %s %s %s, link %v", help, tc.elapsed, want, rec.Primary.Kind, rec.Primary.ConceptID, rec.Primary.Reason, verdict["next_href"])
			if tc.name == "miss" || rec.Primary.ConceptID != productID || rec.Primary.Kind != "practice" && rec.Primary.Kind != "learn" {
				if verdict["next_href"] != nil {
					t.Fatal("displaced native task", verdict)
				}
				if tc.name == "fast" {
					if _, page, _ := openLanternMode(t, h.mux, a.Token, "1"); page.Step != "return" {
						t.Fatal("restarted instruction after demonstration", page)
					}
				}
				if tc.name == "independent" || tc.name == "slow" {
					t.Fatal("pair not controlled", rec.Primary)
				}
				return
			}
			if verdict["next_href"] != productLearnHref || verdict["next_label"] != "Try the next wall" {
				t.Fatal("next action", verdict)
			}
			after := captureGrade4Storage(t, h.app, a.ID)
			code, page, _ := openLanternMode(t, h.mux, a.Token, "1")
			if code != 200 || page.Step != "stretch" || page.Rows != 6 || page.Width != 42 || page.Stretch != nil || page.Reason != "" || page.Result != "" || page.First != "" || page.Revision == 0 {
				t.Fatal("unsupported change", code, page)
			}
			saved, ok := readLanternBookmark(t, h.app, a.ID)
			if !ok || saved.Stretch == nil || saved.Stretch.Origin != e[quiz.Calculation].ID || len(saved.Stretch.Proof) < 7 {
				t.Fatal("missing assignment record", saved)
			}
			decision, err := h.app.productDecisionFor(a.ID)
			if err != nil || decision == nil || decision.First != want || !strings.Contains(decision.Question, "42") || decision.Assisted {
				t.Fatal("missing explanation", decision, err)
			}
			post := func(rev uint64, action, ans string) lanternPage {
				data, _ := json.Marshal(map[string]any{"step": "stretch", "revision": rev, "answer": ans, "draft": "25", "method": "I added my parts", "action": action})
				return decodeLanternResp(t, quizPost(t, h.mux, "/api/study/lantern", string(data), a.Token))
			}
			post(page.Revision, "draft", "")
			h = reboot()
			_, restored, _ := openLanternMode(t, h.mux, a.Token, "1")
			if restored.Draft != "25" || restored.Method != "I added my parts" || restored.Revision != page.Revision || restored.Width != 42 {
				t.Fatal("lost stretch draft", restored)
			}
			if tc.name == "slow" {
				restored = post(page.Revision, "hint", "")
				stale := post(page.Revision, "answer", "252")
				if stale.Step != "stretch" || !stale.Assisted || stale.First != "" {
					t.Fatal("stale response", stale)
				}
			}
			done := post(restored.Revision, "answer", "252")
			if done.Step != "stretch-done" || done.First != "252" || done.Result != "252" || done.Assisted != (tc.name == "slow") {
				t.Fatal("completion", done)
			}
			h = reboot()
			if _, end, _ := openLanternMode(t, h.mux, a.Token, "1"); end.Step != "return" || end.Result != "" {
				t.Fatal("repeated wall", end)
			}
			assertGrade4StorageUnchanged(t, h.app, a.ID, after)
		})
	}
}

func TestGrade4ProgressionKnownCalculation(t *testing.T) {
	s, mux, tok, id := lessonFixture(t)
	seedProductFact(t, s, id, 23, 4, "92")
	res := openLessonCheck(t, mux, tok)
	if prompt := lanternMapField(res, "lesson")["prompt"]; prompt != "There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?" {
		t.Fatal("repeated known calculation", prompt)
	}
}

func TestGrade4ProgressionHeldOut(t *testing.T) {
	for _, help := range []bool{false, true} {
		t.Run(fmt.Sprint(help), func(t *testing.T) {
			s, mux, tok, id := lessonFixture(t)
			seedReadyProducts(t, s, id, 7, 25, 26, 42)
			q := quizPost(t, mux, "/api/quiz/session", "{}", tok)
			if q["question"] != arithmetic.MultiplicationProblem(25, 7).Question {
				t.Fatal("held-out starting product", q)
			}
			answer := func(in map[string]any, a string, clue bool) map[string]any {
				return quizPost(t, mux, "/api/quiz/answer", productRequest(in, a, clue, 18), tok)
			}
			if help {
				answer(q, "", true)
				guided := quizPost(t, mux, "/api/quiz/session", "{}", tok)
				if res := answer(guided, "175", false); res["replacement"] != arithmetic.MultiplicationProblem(26, 7).Question {
					t.Fatal("wrong regrouping", res)
				}
				peer := quizPost(t, mux, "/api/quiz/session", "{}", tok)
				if res := answer(peer, "182", false); res["correct"] != true || res["done"] != true {
					t.Fatal(res)
				}
			} else {
				if result := answer(q, "175", false); result["next_href"] != productLearnHref {
					t.Fatal("no transfer", result)
				}
				_, page, _ := openLanternMode(t, mux, tok, "1")
				if page.Step != "stretch" || page.Width != 42 || page.Rows != 7 {
					t.Fatal(page)
				}
				result := quizPost(t, mux, "/api/study/lantern", fmt.Sprintf(`{"step":"stretch","revision":%d,"answer":"294"}`, page.Revision), tok)
				if got := decodeLanternResp(t, result); got.Step != "stretch-done" || got.Result != "294" {
					t.Fatal(got)
				}
			}
		})
	}
}

func TestGrade4ProgressionGuardrails(t *testing.T) {
	s, mux, tok, id := lessonFixture(t)
	seedReadyProducts(t, s, id, 6, 25, 27, 42)
	history, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, cid, q, correct, answer string }{
		{"fact either order", "arith.mult.tables", arithmetic.MultiplicationProblem(7, 6).Question, "42", "35"},
		{"inverted addition", "arith.add.triple", `\(42 + 120 = ?\)`, "162", "160"},
		{"new tens error", productID, arithmetic.MultiplicationProblem(6, 20).Question, "120", "12"},
		{"grouping error", "arith.mult.concept", "3 groups of 4 = ?", "12", "7"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := append([]storage.AttemptEntry(nil), history...)
			h = append(h, storage.AttemptEntry{ID: 9989, Timestamp: time.Now(), Source: "quiz", ConceptID: tc.cid, Question: tc.q, Expected: tc.correct, Answer: tc.answer})
			if peer := quiz.PickProduct(h, nil, quiz.ParallelProduct, 6, 25); peer != nil {
				t.Fatal("overrode newer miss", peer)
			}
		})
	}
	// One independent, structurally comparable add may replace a previously
	// unseen sum. Neither a fresh miss nor a guided answer does so.
	var analogous []storage.AttemptEntry
	for _, r := range history {
		if strings.HasPrefix(r.ConceptID, "arith.add.") {
			continue
		}
		if r.Question == latex.Canonicalize(arithmetic.MultiplicationProblem(40, 6).Question, latex.Generators) {
			continue
		}
		analogous = append(analogous, r)
	}
	if p := quiz.PickProduct(analogous, nil, quiz.ParallelProduct, 6, 25); p != nil {
		t.Fatal("no addition evidence", p)
	}
	witness := storage.AttemptEntry{ID: 9990, Timestamp: time.Now(), Source: "study", ConceptID: "arith.add.triple", Question: `\(130 + 124 = ?\)`, Expected: "254", Answer: "254", Correct: true}
	if p := quiz.PickProduct(append(analogous, witness), nil, quiz.ParallelProduct, 6, 25); p != nil {
		t.Fatal("practice credited", p)
	}
	witness.Source = "quiz"
	analogous = append(analogous, witness)
	if p := quiz.PickProduct(analogous, nil, quiz.ParallelProduct, 6, 25); p == nil || p.Width != 27 {
		t.Fatal("equivalent sum did not transfer", p)
	}
	if p := quiz.PickProduct(analogous, []lanternExposure{{Question: "6 × 27 = ?"}}, quiz.ParallelProduct, 6, 25); p != nil {
		t.Fatal("same pair reused", p)
	}
	analogous = append(analogous, storage.AttemptEntry{ID: 9991, Timestamp: time.Now(), Source: "quiz", ConceptID: productID, Question: "6 × 25 = ?", Expected: "150", Answer: "150", Correct: true})
	if p := quiz.PickProduct(analogous, nil, quiz.HigherTens, 6, 25); p == nil || p.Width != 42 {
		t.Fatal("tens transfer blocked", p)
	}
	miss := storage.AttemptEntry{ID: 9992, Timestamp: time.Now(), Source: "quiz", ConceptID: productID, Question: "6 × 40 = ?", Expected: "240", Answer: "24"}
	if p := quiz.PickProduct(append(analogous, miss), nil, quiz.HigherTens, 6, 25); p != nil {
		t.Fatal("bypassed a tens miss", p)
	}
	markPrereqDueForReview(t, s, id)
	if code, _ := postJSONRaw(t, mux, "/api/quiz/session", "{}", tok); code != 409 {
		t.Fatal("routine before due review", code)
	}
	if ready, _ := s.eng.QuizDue(id); !ready {
		t.Fatal("lost gate")
	}
}

func TestGrade4ProgressionEmptyPool(t *testing.T) {
	s, mux, tok, id := lessonFixture(t)
	seedReadyProducts(t, s, id, 6, 25, 27, 42)
	seedQuizResponse(t, s, id, "arith.mult.concept", "3 groups of 4 = ?", "12", "8")
	if code, _ := postJSONRaw(t, mux, "/api/quiz/session", "{}", tok); code != 422 {
		t.Fatal("unjustified random product", code)
	}
	if ready, _ := s.eng.QuizDue(id); !ready {
		t.Fatal("lost gate")
	}
	rec, err := s.eng.RecommendNext(id, nil)
	if err != nil || rec.Primary == nil || rec.Primary.Kind == "mastery_check" {
		t.Fatal("dangling quiz offer", rec, err)
	}
	if _, page, _ := openLanternMode(t, mux, tok, "1"); page.Step != "groups" || page.AssessmentHref != "" {
		t.Fatal("missing component skipped", page)
	}
}
func TestGrade4ProgressionDisabled(t *testing.T) {
	s, mux, tok, id := fullGraphWithFamilyFlag(t, "")
	if err := s.repo.SetDiagnosticCompleted(id); err != nil {
		t.Fatal(err)
	}
	seedReadyProducts(t, s, id, 6, 25, 27, 42)
	seedQuizResponse(t, s, id, "arith.mult.concept", "3 groups of 4 = ?", "12", "8")
	start := quizPost(t, mux, "/api/quiz/session", "{}", tok)
	if start["question"] == nil || start["work_id"] != nil || start["grade4"] != nil || start["practice"] != nil {
		t.Fatal("disabled path changed", start)
	}
	seen, err := s.lanternSeen(id)
	if err != nil || len(seen) > 0 {
		t.Fatal("exposure on disabled path", err, seen)
	}
}

func TestGrade4ProgressionReturn(t *testing.T) {
	s, mux, tok, id := lessonFixture(t)
	seedReadyProducts(t, s, id, 6, 25, 27, 42)
	first := quizPost(t, mux, "/api/quiz/session", "{}", tok)
	quizPost(t, mux, "/api/quiz/answer", productRequest(first, "150", false, 18), tok)
	_, page, _ := openLanternMode(t, mux, tok, "1")
	if page.Step != "stretch" {
		t.Fatal(page)
	}
	quizPost(t, mux, "/api/study/lantern", fmt.Sprintf(`{"step":"stretch","revision":%d,"answer":"252"}`, page.Revision), tok)
	next, err := s.studyNext(id, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, after, _ := openLanternMode(t, mux, tok, "1")
	t.Logf("Learn action %s %s, opening product gives step %s", next.Primary.Kind, next.Primary.ConceptID, after.Step)
	if next.Primary.ConceptID == productID && after.Step == "return" {
		t.Fatal("completed practice sends learner to a return-only page")
	}
}
func TestGrade4ProgressionNativeNotation(t *testing.T) {
	for _, q := range []string{`$23 \times 4 = ?$`, `\(4 \times 23 = ?\)`, "4 × 23 = ?"} {
		if !quiz.LanternForms[0].PreviouslySeen(map[string]bool{q: true}) || quiz.LanternSkill(q) != quiz.Calculation {
			t.Fatal("missed native quantity", q)
		}
	}
	for _, q := range []string{`$23 \times 4 = ?`, `\(4 \times 23 = ?$`, "4 × 23 = ? and more", "4 × 20 = ?"} {
		if quiz.LanternSkill(q) == quiz.Calculation {
			t.Fatal("false calculation", q)
		}
	}
}
