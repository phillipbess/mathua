package server

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Start without XP or a manufactured quiz. Each row finishes the same
// check and then reopens the family profile in a new server process.
func finishPlacedLesson(t *testing.T, h *restartHost, who restartIdentity, gap string) {
	t.Helper()
	post := func(q map[string]any, a string) map[string]any {
		return answerLesson(t, h.mux, who.Token, q, a)
	}
	q := openLessonCheck(t, h.mux, who.Token)
	switch gap {
	case "calculation", "several":
		q = post(q, "93")
	case "clue":
		q = post(q, "clue")
	}
	q = post(q, "92")
	choice, parts := fiveRowsChoice(t, q)
	split := func(q map[string]any, answer string, counts ...string) map[string]any {
		return quizPost(t, h.mux, "/api/quiz/answer", lessonRequest(t, q, answer, choice, counts...), who.Token)
	}
	switch gap {
	case "reasoning", "several":
		q = split(q, "", parts[1], parts[0])
	case "partial":
		q = split(q, "clue", parts[0], "")
	}
	q = split(q, "", parts...)
	if gap == "application" || gap == "several" {
		q = post(q, "144")
	}
	if !lanternBool(post(q, "154"), "done") {
		t.Fatal("lesson did not close")
	}
}

func TestGrade4LessonFollowUp(t *testing.T) {
	t.Setenv("MATHUA_LOADTEST", "1")
	for _, tc := range []struct {
		gap             string
		dim             quiz.LanternDimension
		original        string
		correct, scored int
	}{
		{"calculation", quiz.Calculation, "4 × 23 = ?", 2, 3},
		{"reasoning", quiz.Reasoning, "There are 5 rows of 26 lights.", 2, 3},
		{"application", quiz.Application, "7 trays", 2, 3},
		{"clue", quiz.Calculation, "4 × 23 = ?", 2, 2},
		{"partial", quiz.Reasoning, "There are 5 rows of 26 lights.", 2, 2},
		{"several", quiz.Calculation, "4 × 23 = ?", 0, 3},
		{"none", "", "", 3, 3},
	} {
		t.Run(tc.gap, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			who, _ := placeThroughTwelve(t, h)
			finishPlacedLesson(t, h, who, tc.gap)
			original := captureGrade4Storage(t, h.app, who.ID)
			if len(original.attempts) != throughTwelveCount+tc.scored {
				t.Fatal("first responses", len(original.attempts))
			}
			out, err := h.app.lanternWeekly(who.ID)
			if err != nil || out.Correct != tc.correct || out.Independent != tc.scored {
				t.Fatalf("summary %+v %v", out, err)
			}
			if tc.dim == "" {
				v, _ := grade4Home(t, h, who)
				if v.Resume != "" {
					t.Fatal("repeated successful work", v)
				}
				return
			}
			for i := 0; i < 2; i++ {
				if i == 1 {
					h = reboot()
				}
				v, head := grade4Home(t, h, who)
				normal, err := h.app.studyNext(who.ID, nil)
				if err != nil || normal.Primary == nil || normal.Primary.Action != head.Action || normal.Primary.Reason != head.Reason {
					t.Fatal("replaced native head")
				}
				if v.Resume != "followup" || v.Href != lanternCheckHref || v.FollowupSkill != string(tc.dim) {
					t.Fatalf("expected the pending %s check, got %+v before %s (%s)", tc.dim, v, head.ConceptID, head.Reason)
				}
				if tc.gap == "several" {
					if v.FollowupPrior != "" {
						t.Fatalf("no verified prior skill should exist when all three missed, got %+v", v)
					}
				} else if v.FollowupPrior == "" || v.FollowupPrior == string(tc.dim) {
					t.Fatalf("expected a verified prior skill distinct from %s, got %+v", tc.dim, v)
				}
				for _, priority := range []scheduler.Recommendation{
					{ID: "paused"}, {ID: "diagnostic"}, {Kind: scheduler.KindReview}, {Kind: scheduler.KindMasteryCheck},
				} {
					view, err := h.app.homeFor(who.ID, &priority)
					if err != nil || view.Resume == "followup" {
						t.Fatal("displaced prior task", priority, view, err)
					}
				}
				note, err := h.app.lanternWeekly(who.ID)
				wantSkill := map[quiz.LanternDimension]string{
					quiz.Calculation: "the calculation",
					quiz.Reasoning:   "matching each part of a split to its count",
					quiz.Application: "solving a story problem",
				}[tc.dim]
				if err != nil || wantSkill == "" || !strings.Contains(note.Next, wantSkill) || !strings.Contains(note.Next, "fresh") {
					t.Fatal("parent forecast", note.Next, err)
				}
				assertGrade4StorageUnchanged(t, h.app, who.ID, original)
			}
			q := openLessonCheck(t, h.mux, who.Token)
			item := lanternMapField(q, "lesson")
			stem := lanternString(item, "prompt")
			if lanternInt(item, "total") != 1 || quiz.LanternSkill(stem) != tc.dim || strings.Contains(stem, tc.original) || item["phase"] != "question" || item["draft"] != nil || item["guidance"] != nil {
				t.Fatal("not a single new independent question", item)
			}
			h = reboot()
			if v, _ := grade4Home(t, h, who); v.Resume != "lesson" || v.Href != lanternCheckHref+"&resume=1" {
				t.Fatal("saved question lost priority", v)
			}
			var result map[string]any
			switch tc.dim {
			case quiz.Calculation:
				if stem != "3 × 24 = ?" {
					t.Fatal(stem)
				}
				result = answerLesson(t, h.mux, who.Token, q, "72")
			case quiz.Application:
				if !strings.Contains(stem, "8 trays holds 22 muffins") {
					t.Fatal(stem)
				}
				result = answerLesson(t, h.mux, who.Token, q, "176")
			case quiz.Reasoning:
				if !strings.Contains(stem, "5 rows of 24") {
					t.Fatal(stem)
				}
				choice, counts := chooseFiveRows(t, q, 4)
				result = quizPost(t, h.mux, "/api/quiz/answer", lessonRequest(t, q, "", choice, counts...), who.Token)
			}
			if !lanternBool(result, "done") || !lanternBool(result, "correct") {
				t.Fatal("fresh result", result)
			}
			if note, err := h.app.lanternWeekly(who.ID); err != nil || note.Correct != tc.correct+1 || note.Independent != tc.scored+1 {
				t.Fatal("expected just one new result", note, err)
			}
			h = reboot()
			v, _ := grade4Home(t, h, who)
			if tc.gap == "several" {
				if v.Resume != "followup" || v.FollowupSkill != string(quiz.Reasoning) || v.FollowupPrior != string(quiz.Calculation) {
					t.Fatal("lost the other gaps or verified prior", v)
				}
				next := lanternMapField(openLessonCheck(t, h.mux, who.Token), "lesson")
				if lanternInt(next, "total") != 1 || quiz.LanternSkill(lanternString(next, "prompt")) != quiz.Reasoning {
					t.Fatal("next gap", next)
				}
			} else if v.Resume == "followup" {
				t.Fatal("repeated a passed check", v)
			}
		})
	}

	t.Run("blind_followup_distinct_skills_and_story_miss_cue", func(t *testing.T) {
		h, reboot := durableFixture(t, true)
		who, _ := placeThroughTwelve(t, h)
		post := func(q map[string]any, a string) map[string]any {
			return answerLesson(t, h.mux, who.Token, q, a)
		}
		q := openLessonCheck(t, h.mux, who.Token)
		// 1. Calculation answered independently right.
		q = post(q, "92")
		// 2. Reasoning uses a clue and finishes as guided practice (no independent credit).
		choice, parts := fiveRowsChoice(t, q)
		split := func(q map[string]any, answer string, counts ...string) map[string]any {
			return quizPost(t, h.mux, "/api/quiz/answer", lessonRequest(t, q, answer, choice, counts...), who.Token)
		}
		q = split(q, "clue", parts[0], "")
		q = split(q, "", parts...)
		// 3. Application misses with 142 (added ones once instead of 7 times), gets post-verdict story cue, then corrects to 154.
		if lanternMapField(q, "lesson")["guidance"] != nil {
			t.Fatalf("live story item leaked guidance before verdict: %v", q)
		}
		missed := post(q, "142")
		guide := lanternString(lanternMapField(missed, "lesson"), "guidance")
		if !strings.Contains(guide, "Each tray has 20 and 2 more. How many trays have those extra 2?") || strings.Contains(guide, "154") {
			t.Fatalf("expected post-verdict ones-once story coaching without answer reveal, got %q", guide)
		}
		if !lanternBool(post(missed, "154"), "done") {
			t.Fatal("lesson did not close after story correction")
		}
		// Home names reasoning next, referencing calculation as the verified prior success.
		h = reboot()
		v1, _ := grade4Home(t, h, who)
		if v1.Resume != "followup" || v1.FollowupSkill != string(quiz.Reasoning) || v1.FollowupPrior != string(quiz.Calculation) {
			t.Fatalf("expected reasoning follow-up with calculation prior, got %+v", v1)
		}
		// Pass fresh reasoning check.
		q1 := openLessonCheck(t, h.mux, who.Token)
		c1, p1 := chooseFiveRows(t, q1, 4)
		res1 := quizPost(t, h.mux, "/api/quiz/answer", lessonRequest(t, q1, "", c1, p1...), who.Token)
		if !lanternBool(res1, "done") || !lanternBool(res1, "correct") {
			t.Fatalf("fresh reasoning check failed: %v", res1)
		}
		// Home now transitions to application next, naming reasoning as the latest verified prior success.
		h = reboot()
		v2, _ := grade4Home(t, h, who)
		if v2.Resume != "followup" || v2.FollowupSkill != string(quiz.Application) || v2.FollowupPrior != string(quiz.Reasoning) {
			t.Fatalf("expected application follow-up with reasoning prior, got %+v", v2)
		}
		// Pass fresh application check.
		q2 := openLessonCheck(t, h.mux, who.Token)
		if !strings.Contains(lanternString(lanternMapField(q2, "lesson"), "prompt"), "8 trays holds 22 muffins") {
			t.Fatalf("expected fresh story problem, got %v", q2)
		}
		res2 := post(q2, "176")
		if !lanternBool(res2, "done") || !lanternBool(res2, "correct") {
			t.Fatalf("fresh application check failed: %v", res2)
		}
		h = reboot()
		if v3, _ := grade4Home(t, h, who); v3.Resume == "followup" {
			t.Fatalf("follow-up should clear after all three skills are verified: %+v", v3)
		}
		// Reconcile parent summary: 4 independent scored answers (calc right, app miss 142, reasoning right, app right -> 3/4).
		note, err := h.app.lanternWeekly(who.ID)
		if err != nil || note.Independent != 4 || note.Correct != 3 {
			t.Fatalf("unexpected weekly summary after blind follow-up sequence: %+v %v", note, err)
		}
	})
}

func TestGrade4RepeatedLessonHelp(t *testing.T) {
	t.Setenv("MATHUA_LOADTEST", "1")
	for _, tc := range []struct{ gap, second, answer, part string }{
		{"calculation", "clue", "72", "3 × 12"},
		{"clue", "73", "72", "3 × 12"},
		{"partial", "clue", "", "3 rows of 12 lights"},
		{"application", "clue", "176", "3 trays of 12 muffins"},
	} {
		t.Run(tc.gap, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			who, _ := placeThroughTwelve(t, h)
			finishPlacedLesson(t, h, who, tc.gap)
			q := openLessonCheck(t, h.mux, who.Token)
			item := lanternMapField(q, "lesson")
			if item["guidance"] != nil || item["example"] != nil || item["draft"] != nil {
				t.Fatal("example leaked before help")
			}
			first := captureGrade4Storage(t, h.app, who.ID)
			practice := answerLesson(t, h.mux, who.Token, q, tc.second)
			guide := lanternString(lanternMapField(practice, "lesson"), "guidance")
			example := lanternMapField(lanternMapField(practice, "lesson"), "example")
			want := map[string]any{"title": tc.part, "split": "12 = 10 + 2", "tens": "3 × 10 = 30", "ones": "3 × 2 = 6", "total": "30 + 6 = 36"}
			if !reflect.DeepEqual(example, want) || !strings.Contains(guide, "20") || strings.Contains(guide, "72") || strings.Contains(guide, "176") {
				t.Errorf("smaller example and a separate turn required, got %v and %s", example, guide)
			}
			if tc.second == "clue" {
				assertGrade4StorageUnchanged(t, h.app, who.ID, first)
			}
			beforeCorrection := captureGrade4Storage(t, h.app, who.ID)
			h = reboot()
			practice = openLessonCheck(t, h.mux, who.Token)
			if lanternMapField(practice, "lesson")["guidance"] != guide || !reflect.DeepEqual(lanternMapField(practice, "lesson")["example"], want) {
				t.Fatal("lost explicit teaching on restart")
			}
			var done map[string]any
			if tc.gap == "partial" {
				if !strings.Contains(lanternString(item, "prompt"), "5 rows of 24") {
					t.Fatal(item)
				}
				choice, counts := chooseFiveRows(t, practice, 4)
				done = quizPost(t, h.mux, "/api/quiz/answer", lessonRequest(t, practice, "", choice, counts...), who.Token)
			} else {
				done = answerLesson(t, h.mux, who.Token, practice, tc.answer)
			}
			if !lanternBool(done, "done") {
				t.Fatal("practice correction unfinished")
			}
			h = reboot()
			assertGrade4StorageUnchanged(t, h.app, who.ID, beforeCorrection)
			if v, _ := grade4Home(t, h, who); v.Resume == "followup" {
				t.Fatal("another immediate check after a second correction", v)
			}
			if f, err := h.app.availableLanternForms(who.ID); err != nil || len(f) > 0 {
				t.Fatal("practice loop", f, err)
			}
			assertGrade4StorageUnchanged(t, h.app, who.ID, beforeCorrection)
		})
	}
}

func TestGrade4FollowUpAfterOtherWork(t *testing.T) {
	now := time.Now().UTC().Add(-time.Minute)
	calc := quiz.LanternForm{Dimension: quiz.Calculation, Rows: 3, Width: 26}
	forms := []quiz.LanternForm{calc}
	seen := []lanternExposure{
		{Question: "4 × 23 = ?", Correction: "92", CorrectedAt: now.Add(-time.Minute).UnixNano()},
		{Question: "3 × 24 = ?", Correction: "72", CorrectedAt: now.UnixNano()},
	}
	rows := []storage.AttemptEntry{{Source: "quiz", Timestamp: now.Add(-time.Second)}, {Source: "diagnostic", Timestamp: now.Add(time.Second)}}
	if got, offer := lessonRecheck(forms, seen, rows); offer || len(got) != 0 {
		t.Fatal("earlier work or placement opened another check")
	}
	// Use the engine's stored Learn attempt. A submission's operation
	// name and its attempt source are different.
	s, _, _, id := lessonFixture(t)
	const next = "arith.add.four_digit"
	s.eng.SetStudyAnchor(id, next, "2767")
	if result, err := s.eng.SubmitStudyAnswer(id, next, "2767", 8, "2341 + 426 = ?"); err != nil || result == nil || !result.Correct {
		t.Fatalf("could not answer the next task: %v %v", result, err)
	}
	later, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range later {
		if row.ConceptID == next {
			rows = append(rows, row)
		}
	}
	if got, offer := lessonRecheck(forms, seen, rows); !offer || len(got) != 1 || got[0] != calc {
		t.Fatal("still blocked after new work")
	}
	for _, x := range []lanternExposure{
		{Question: "4 × 23 = ?", Correction: "92", Reported: true},
		{Question: "4 × 23 = ?", Correction: "92", Mixed: true},
		{Question: "4 × 23 = ?", Correction: "92", Product: &quiz.ProductTask{}},
		{Question: "4 × 23 = ?", Correction: "92", ReviewSession: "review"},
		{Question: "4 × 23 = ?", Clue: &quiz.LanternDraft{}},
	} {
		if _, offer := lessonRecheck(forms, []lanternExposure{x}, rows); offer {
			t.Fatal("unrelated help", x)
		}
	}
	if _, offer := lessonRecheck(nil, seen, rows); offer {
		t.Fatal("promised an unavailable question")
	}
}

// A learner can go straight to the check while practice is in progress.
// If all three skills are demonstrated, the old practice bookmark is not
// an assignment. It must not hide Mathua's next task, even after restart.
func TestGrade4CheckDuringPractice(t *testing.T) {
	t.Setenv("MATHUA_LOADTEST", "1")
	for _, gap := range []string{"none", "calculation"} {
		t.Run(gap, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			who, _ := placeThroughTwelve(t, h)
			first := openLantern(t, h.mux, who.Token)
			facts := map[string]string{"fact2": "12", "fact3": "18", "fact4": "24", "fact6": "36"}
			answer, ok := facts[first]
			if !ok {
				t.Fatal(first)
			}
			body := `{"step":"` + first + `","answer":"` + answer + `"}`
			if !lanternBool(quizPost(t, h.mux, "/api/study/lantern", body, who.Token), "correct") {
				t.Fatal("first warm-up")
			}
			_, p, _ := openLanternMode(t, h.mux, who.Token, "1")
			if p.AssessmentHref != lanternCheckHref {
				t.Fatal("missing check before the example", p.Step)
			}
			if v, _ := grade4Home(t, h, who); v.Resume != "practice" {
				t.Fatal("real bookmark", v)
			}
			finishPlacedLesson(t, h, who, gap)
			if gap == "calculation" {
				if v, _ := grade4Home(t, h, who); v.Resume != "followup" {
					t.Fatal("fresh check displaced", v)
				}
				q := openLessonCheck(t, h.mux, who.Token)
				if !lanternBool(answerLesson(t, h.mux, who.Token, q, "72"), "done") {
					t.Fatal("check unfinished")
				}
			}
			before := captureGrade4Storage(t, h.app, who.ID)
			for round := 0; round < 2; round++ {
				if round == 1 {
					h = reboot()
				}
				v, next := grade4Home(t, h, who)
				if v.Resume != "" {
					t.Errorf("practice resumed after proof, hid %s (%s)", next.ConceptID, v.Resume)
				}
				if got := openLantern(t, h.mux, who.Token); got != "return" && got != "stretch" {
					t.Errorf("old bookmark repeated %s after proof", got)
				}
				assertGrade4StorageUnchanged(t, h.app, who.ID, before)
			}
		})
	}
}

// A question can be unscored even though its saved route is a quiz.
func TestGrade4GuidedHome(t *testing.T) {
	t.Setenv("MATHUA_LOADTEST", "1")
	h, reboot := durableFixture(t, true)
	who, _ := placeThroughTwelve(t, h)
	first := openLessonCheck(t, h.mux, who.Token)
	check := func(want bool) {
		t.Helper()
		v, _ := grade4Home(t, h, who)
		if v.Guided != want || v.Resume != "lesson" || v.Href != lanternCheckHref+"&resume=1" {
			t.Error("wrong scoring context", want, v)
		}
	}
	check(false)
	assisted := answerLesson(t, h.mux, who.Token, first, "clue")
	if lanternMapField(assisted, "lesson")["example"] != nil {
		t.Fatal("smaller model shown during first clue")
	}
	check(true)
	h = reboot()
	check(true)
	answerLesson(t, h.mux, who.Token, assisted, "92")
	check(false)
}

func TestGrade4GuidedQuizHome(t *testing.T) {
	t.Setenv("MATHUA_LOADTEST", "1")
	for _, mixed := range []bool{false, true} {
		h, reboot := durableFixture(t, mixed)
		who := h.profile(t, mixed)
		if mixed {
			seedMixedHistory(t, h.app, who.ID)
		}
		q := quizPost(t, h.mux, "/api/quiz/session", "{}", who.Token)
		before := captureGrade4Storage(t, h.app, who.ID)
		if v, _ := grade4Home(t, h, who); v.Resume != "quiz" || v.Guided {
			t.Fatal("unassisted", mixed, v)
		}
		var clue string
		if mixed {
			clue = lessonRequest(t, q, "clue", "")
		} else {
			clue = productRequest(q, "", true, 18)
		}
		quizPost(t, h.mux, "/api/quiz/answer", clue, who.Token)
		h = reboot()
		if v, _ := grade4Home(t, h, who); v.Resume != "quiz" || v.Href != "/goals?quiz=1&resume=1" || !v.Guided {
			t.Fatal("restart", mixed, v)
		}
		assertGrade4StorageUnchanged(t, h.app, who.ID, before)
	}
}
