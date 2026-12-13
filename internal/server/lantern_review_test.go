package server

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// All evidence precedes the check. Neither order nor subsequent forms are
// assigned by the fixture.
func seedMixedHistory(t *testing.T, s *Server, id string) {
	t.Helper()
	seedReadyProducts(t, s, id, 3, 28, 29, 42)
	session, err := s.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	then := time.Now().UTC().Add(-30 * time.Hour)
	add := func(cid, q, a string) {
		then = then.Add(time.Minute)
		_, err := s.repo.RecordAttempt(storage.AttemptEntry{StudentID: id, SessionID: session.ID, ConceptID: cid, Question: q, Expected: a, Answer: a, Correct: true, Timestamp: then, Source: "quiz", ElapsedSeconds: 8})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range [][2]int{{7, 3}, {7, 8}, {7, 2}, {5, 7}, {5, 9}, {5, 2}, {8, 2}, {9, 2}} {
		add("arith.mult.tables", fmt.Sprintf("$%d \\times %d = ?$", f[0], f[1]), strconv.Itoa(f[0]*f[1]))
	}
	for _, n := range []int{5, 7} {
		add(productID, fmt.Sprintf("$20 \\times %d = ?$", n), strconv.Itoa(n*20))
	}
	add("arith.add.triple", "$130 + 124 = ?$", "254")
	add(productID, "3 × 25 = ?", "75")
}

// An independent key derived from the visible quantities only.
func mixedResponse(t *testing.T, q map[string]any, wrong bool) string {
	t.Helper()
	item := lanternMapField(q, "lesson")
	prompt := lanternString(item, "prompt")
	if strings.HasPrefix(prompt, "There are 5 rows") {
		part, subtotal := "7", "35"
		if strings.Contains(prompt, "29 lights") {
			part, subtotal = "9", "45"
		}
		for _, raw := range item["options"].([]any) {
			opt := raw.(map[string]any)
			var counts []string
			for _, term := range opt["terms"].([]any) {
				switch term.(string) {
				case "5 × 20", "20 × 5":
					counts = append(counts, "100")
				case "5 × " + part, part + " × 5":
					counts = append(counts, subtotal)
				}
			}
			if len(counts) == 2 {
				if wrong {
					counts[0], counts[1] = counts[1], counts[0]
				}
				return lessonRequest(t, q, "", lanternString(opt, "id"), counts...)
			}
		}
		t.Fatal("no valid expression", item)
	}
	key := map[string]string{"3 × 28 = ?": "84", "3 × 29 = ?": "87", "8 × 20 = ?": "160", "9 × 20 = ?": "180", "Each of 7 shelves holds 23 books. How many books are there altogether?": "161", "Each of 7 shelves holds 28 books. How many books are there altogether?": "196"}
	ans, ok := key[prompt]
	if !ok {
		t.Fatalf("unexpected stem %q", prompt)
	}
	if wrong {
		ans = "1"
	}
	return lessonRequest(t, q, ans, "")
}

func TestGrade4MixedResults(t *testing.T) {
	for _, miss := range []quiz.LanternDimension{"", quiz.Calculation, quiz.Application, quiz.Reasoning, quiz.Component, "help"} {
		t.Run(string(miss), func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a := h.profile(t, true)
			seedMixedHistory(t, h.app, a.ID)
			start := func() map[string]any { return quizPost(t, h.mux, "/api/quiz/session", "{}", a.Token) }
			send := func(req string) map[string]any { return quizPost(t, h.mux, "/api/quiz/answer", req, a.Token) }
			q := start()
			asked := map[quiz.LanternDimension]string{}
			for i := 1; i <= 4; i++ {
				item := lanternMapField(q, "lesson")
				if item["phase"] != "question" || item["guidance"] != nil || item["mixed"] != true || item["position"] != float64(i) || item["total"] != float64(4) {
					t.Fatal("invalid mixed assessment", q)
				}
				stem := lanternString(item, "prompt")
				dim := quiz.LanternSkill(stem)
				if dim == "" || asked[dim] != "" {
					t.Fatal("repeated or unknown", item)
				}
				asked[dim] = stem
				askedHelp := miss == "help" && dim == quiz.Calculation
				var req string
				if askedHelp {
					req = lessonRequest(t, q, "clue", "")
				} else {
					req = mixedResponse(t, q, dim == miss)
				}
				req = strings.TrimSuffix(req, "}") + `,"work_id":` + quoteJSON(lanternString(item, "work_id")) + `}`
				q = send(req)
				if askedHelp || dim == miss {
					practice := lanternMapField(q, "lesson")
					if practice["phase"] != "practice" || practice["prompt"] != stem || q["correct"] == true {
						t.Fatal("miss or help counted", q)
					}
					h = reboot()
					q = start()
					if !reflect.DeepEqual(lanternMapField(q, "lesson"), practice) {
						t.Fatal("changed after re-open", q)
					}
					code, _ := postJSONRaw(t, h.mux, "/api/quiz/answer", req, a.Token)
					if code == 200 && !askedHelp {
						t.Fatal("old question accepted")
					}
					before := captureGrade4Storage(t, h.app, a.ID)
					q = send(mixedResponse(t, q, false))
					// The terminal transaction can consume the earned gate but never
					// earns XP for changing an answer after help.
					after := captureGrade4Storage(t, h.app, a.ID)
					if len(before.attempts) != len(after.attempts) || !reflect.DeepEqual(before.progress, after.progress) {
						t.Fatal("correction changed first attempts")
					}
				}
			}
			if q["done"] != true || lanternMapField(q, "lesson")["mixed"] != true {
				t.Fatal("failed to close mixed check", q)
			}
			h = reboot()
			if due, err := h.app.eng.QuizDue(a.ID); err != nil || due {
				t.Fatal("gate was not consumed once", due, err)
			}
			rows, err := h.db.GetAttemptsForStudent(a.ID)
			if err != nil {
				t.Fatal(err)
			}
			for d, stem := range asked {
				n := 0
				for _, r := range rows {
					if r.Question == stem && r.Source == "quiz" {
						n++
						if r.Correct == (miss == d) {
							t.Fatalf("wrong first result %+v", r)
						}
					}
				}
				want := 1
				if miss == "help" && d == quiz.Calculation {
					want = 0
				}
				if n != want {
					t.Fatalf("got %d results for %v, want %d", n, d, want)
				}
			}
			if miss == "" {
				if v, _ := grade4Home(t, h, a); v.Resume == "followup" {
					t.Fatal("an all-correct check created extra work", v)
				}
				if code, _ := postJSONRaw(t, h.mux, "/api/quiz/session", lessonPurpose, a.Token); code != 409 {
					t.Fatal("repeated completed check", code)
				}
				return
			}
			gap := miss
			if gap == "help" {
				gap = quiz.Calculation
			}
			if lanternMapField(q, "lesson")["next_href"] != lanternCheckHref {
				t.Fatal("no fresh follow-up", q)
			}
			// Opening the result or introduction has not started a quiz.
			// The same single action must survive a restart at either point.
			before := captureGrade4Storage(t, h.app, a.ID)
			for i := 0; i < 2; i++ {
				v, head := grade4Home(t, h, a)
				native, err := h.app.studyNext(a.ID, nil)
				if err != nil || native.Primary == nil || head.Action != native.Primary.Action || head.Reason != native.Primary.Reason {
					t.Fatal("changed native recommendation", head, err)
				}
				if v.Resume != "followup" || v.Href != lanternCheckHref {
					t.Fatalf("lost %s after mixed check, got %+v", gap, v)
				}
				for _, priority := range []scheduler.Recommendation{
					{ID: "paused"}, {ID: "diagnostic"}, {Kind: scheduler.KindReview}, {Kind: scheduler.KindMasteryCheck},
					{Kind: scheduler.KindPractice, Reason: scheduler.ReasonPrerequisite},
				} {
					if v, err := h.app.homeFor(a.ID, &priority); err != nil || v.Resume == "followup" {
						t.Fatal("displaced priority", priority, v, err)
					}
				}
				week, err := h.app.lanternWeekly(a.ID)
				want := map[quiz.LanternDimension]string{
					quiz.Calculation: "the calculation", quiz.Component: "multiplying by tens",
					quiz.Reasoning: "matching each part of a split", quiz.Application: "solving a story problem",
				}[gap]
				if err != nil || want == "" || !strings.Contains(week.Next, want) || !strings.Contains(week.Next, "fresh") || strings.Contains(week.Next, "addition") {
					t.Fatal("parent forecast", week.Next, err)
				}
				if miss != "help" && !strings.Contains(week.Next, "corrected") {
					t.Error("missing correction for an actual miss", week.Next)
				}
				if miss == "help" && (strings.Contains(week.Next, "corrected") || !strings.Contains(week.Next, "with help")) {
					t.Error("clue without a miss described as a correction", week.Next)
				}
				assertGrade4StorageUnchanged(t, h.app, a.ID, before)
				h = reboot()
			}
			fresh := openLessonCheck(t, h.mux, a.Token)
			h = reboot()
			if v, _ := grade4Home(t, h, a); v.Resume != "lesson" || v.Href != lanternCheckHref+"&resume=1" {
				t.Fatal("active question lost priority", v)
			}
			resumed := openLessonCheck(t, h.mux, a.Token)
			if !reflect.DeepEqual(lanternMapField(resumed, "lesson"), lanternMapField(fresh, "lesson")) {
				t.Fatal("fresh question changed")
			}
			data := lanternMapField(fresh, "lesson")
			next := lanternString(data, "prompt")
			if next == asked[gap] || quiz.LanternSkill(next) != gap || data["total"] != float64(1) {
				t.Fatal("wrong follow-up", next, data, asked)
			}
			if done := send(mixedResponse(t, fresh, false)); done["done"] != true {
				t.Fatal("repeated follow-up", done)
			}
			if code, _ := postJSONRaw(t, h.mux, "/api/quiz/session", lessonPurpose, a.Token); code != 409 {
				t.Fatal("loop after successful confirmation", code)
			}
			h = reboot()
			if v, _ := grade4Home(t, h, a); v.Resume == "followup" {
				t.Fatal("continued after fresh success", v)
			}
			t.Logf("%s %q confirmed independently with %q", miss, asked[gap], next)
		})
	}
}

// A second miss calls for teaching with the units of this specific
// question. Reopening a correction must never start a scoring loop.
func TestGrade4MixedFollowUpPractice(t *testing.T) {
	for _, dim := range []quiz.LanternDimension{quiz.Calculation, quiz.Component, quiz.Reasoning, quiz.Application} {
		t.Run(string(dim), func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a := h.profile(t, true)
			seedMixedHistory(t, h.app, a.ID)
			send := func(body string) map[string]any {
				return quizPost(t, h.mux, "/api/quiz/answer", body, a.Token)
			}
			q := quizPost(t, h.mux, "/api/quiz/session", "{}", a.Token)
			for range 4 {
				item := lanternMapField(q, "lesson")
				miss := quiz.LanternSkill(lanternString(item, "prompt")) == dim
				q = send(mixedResponse(t, q, miss))
				if miss {
					q = send(mixedResponse(t, q, false))
				}
			}
			if !lanternBool(q, "done") {
				t.Fatal("mixed check incomplete")
			}
			if dim == quiz.Component {
				if err := h.db.EnqueueRemedial(a.ID, "arith.add.triple"); err != nil {
					t.Fatal(err)
				}
				h = reboot()
				home, pick := grade4Home(t, h, a)
				if pick.Kind != scheduler.KindPractice || pick.Reason != scheduler.ReasonPrerequisite || home.Resume != "" {
					t.Fatal("lost a prerequisite", home, pick)
				}
				saved := captureGrade4Storage(t, h.app, a.ID)
				if code, _ := postJSONRaw(t, h.mux, "/api/quiz/session", lessonPurpose, a.Token); code != 409 {
					t.Fatal("direct entry displaced a prerequisite", code)
				}
				assertGrade4StorageUnchanged(t, h.app, a.ID, saved)
				if err := h.db.RemoveRemedial(a.ID, "arith.add.triple"); err != nil {
					t.Fatal(err)
				}
			}
			fresh := openLessonCheck(t, h.mux, a.Token)
			item := lanternMapField(fresh, "lesson")
			if item["example"] != nil || item["guidance"] != nil || quiz.LanternSkill(lanternString(item, "prompt")) != dim {
				t.Fatal("fresh item was not independent", item)
			}
			practice := send(mixedResponse(t, fresh, true))
			saved := captureGrade4Storage(t, h.app, a.ID)
			lesson := lanternMapField(practice, "lesson")
			if lesson["phase"] != "practice" || lesson["example"] == nil {
				t.Fatalf("second %s miss needs a smaller example", dim)
			}
			example := lanternMapField(lesson, "example")
			guide := lanternString(lesson, "guidance")
			expected := map[quiz.LanternDimension]string{
				quiz.Calculation: "3 × 12", quiz.Component: "3 × 20",
				quiz.Reasoning: "3 rows of 12 lights", quiz.Application: "3 shelves of 12 books",
			}
			total := "30 + 6 = 36"
			if dim == quiz.Component {
				total = "3 × 20 = 60"
			}
			if example["title"] != expected[dim] || example["total"] != total ||
				(dim == quiz.Application && (!strings.Contains(guide, "shelves") || strings.Contains(guide, "muffins"))) ||
				(dim == quiz.Component && !strings.Contains(guide, "tens")) {
				t.Fatal("example or units", dim, example, guide)
			}
			h = reboot()
			reopened := openLessonCheck(t, h.mux, a.Token)
			if !reflect.DeepEqual(lanternMapField(reopened, "lesson"), lesson) {
				t.Fatal("changed practice on return")
			}
			done := send(mixedResponse(t, reopened, false))
			if !lanternBool(done, "done") || lanternMapField(done, "lesson")["next_href"] != "/learn" {
				t.Fatal("practice did not return to native work", done)
			}
			h = reboot()
			if v, _ := grade4Home(t, h, a); v.Resume == "followup" {
				t.Fatal("another immediate check", v)
			}
			week, err := h.app.lanternWeekly(a.ID)
			if err != nil || !strings.Contains(week.Next, skillName(dim)) || !strings.Contains(week.Next, "still needs") {
				t.Errorf("lost unresolved %s in report: %s (%v)", dim, week.Next, err)
			}
			if strings.Contains(lanternString(lanternMapField(done, "lesson"), "guidance"), "We’ll check it again") {
				t.Error("promised another fresh item after a second correction")
			}
			if forms, err := h.app.availableLanternForms(a.ID); err != nil || len(forms) != 0 {
				t.Fatal("another immediate check through direct entry", forms, err)
			}
			assertGrade4StorageUnchanged(t, h.app, a.ID, saved)
		})
	}
}

// A product needs a demonstrated explanation and story. A gap in one of
// them must not be hidden behind a calculation that needs that very skill.
func TestGrade4MixedTwoGaps(t *testing.T) {
	s, _, _, id := lessonFixture(t)
	seedMixedHistory(t, s, id)
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, skill := range []quiz.LanternDimension{quiz.Reasoning, quiz.Application} {
		for _, reverse := range []bool{false, true} {
			task, err := quiz.RoutineProduct(s.repo, id)
			if err != nil || task == nil {
				t.Fatal("missing product", err)
			}
			work := quiz.MixedSequence(rows, nil, task, reverse)
			if len(work) != 4 {
				t.Fatal("missing mixed questions", work)
			}
			var seen []lanternExposure
			history := append([]storage.AttemptEntry(nil), rows...)
			now := time.Now()
			for _, f := range work {
				miss := f.Dimension == quiz.Calculation || f.Dimension == skill
				seen = append(seen, lanternExposure{Mixed: true, Question: f.Prompt()})
				history = append(history, storage.AttemptEntry{ConceptID: productID, Question: f.Prompt(), Source: "quiz", Timestamp: now, Correct: !miss})
			}
			for i, want := range []quiz.LanternDimension{skill, quiz.Calculation} {
				forms, pending := quiz.MixedFollowUp(history, seen, nil)
				if !pending || len(forms) != 1 || forms[0].Dimension != want {
					t.Fatalf("order %v: missing %s, got %v", reverse, want, forms)
				}
				stem := forms[0].Prompt()
				seen = append(seen, lanternExposure{Question: stem})
				history = append(history, storage.AttemptEntry{ConceptID: productID, Question: stem, Source: "quiz", Timestamp: now.Add(time.Duration(i+1) * time.Second), Correct: true})
			}
			if forms, pending := quiz.MixedFollowUp(history, seen, nil); pending || len(forms) != 0 {
				t.Fatal("repeated a completed check", forms)
			}
		}
	}
}

func TestGrade4MixedWaitingSkill(t *testing.T) {
	s, _, _, id := lessonFixture(t)
	seedMixedHistory(t, s, id)
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, item := range []struct {
		concept, prompt, answer, expected string
	}{
		{"arith.mult.tables", "$3 \\times 7 = ?$", "21", "21"},
		{"arith.add.triple", "$60 + 21 = ?$", "81", "81"},
		{productID, "3 × 27 = ?", "80", "81"},
		{productID, "8 × 20 = ?", "140", "160"},
		{productID, "3 × 28 = ?", "70", "84"},
	} {
		rows = append(rows, storage.AttemptEntry{
			ConceptID: item.concept, Question: item.prompt, Answer: item.answer, Expected: item.expected,
			Source: "quiz", Timestamp: now, Correct: item.expected == item.answer,
		})
	}
	seen := []lanternExposure{
		{Question: "3 × 27 = ?", Correction: "81", Mixed: true, CorrectedAt: now.UnixNano()},
		{Question: "8 × 20 = ?", Correction: "160", Mixed: true, CorrectedAt: now.UnixNano()},
		{Question: "3 × 28 = ?", Correction: "84", CorrectedAt: now.UnixNano()},
	}
	check := func(want string) {
		t.Helper()
		forms, pending := mixedRecheck(rows, seen)
		if !pending || len(forms) != 1 || forms[0].Prompt() != want {
			t.Fatalf("want %s, got %v", want, forms)
		}
	}
	check("9 × 20 = ?")
	// Reporting the last eligible item cannot earn credit, repeat the item
	// or release the skill that still needs a break.
	reported := append(seen, lanternExposure{Question: "9 × 20 = ?", Reported: true})
	if forms, pending := mixedRecheck(rows, reported); !pending || len(forms) != 0 || len(quiz.MixedGaps(rows, reported)) != 2 {
		t.Fatal("a reported item changed the pending checks", forms, pending)
	}
	rows = append(rows, storage.AttemptEntry{ConceptID: productID, Question: "9 × 20 = ?", Answer: "180", Expected: "180", Correct: true, Source: "quiz", Timestamp: now.Add(time.Minute)})
	check("3 × 29 = ?")
}

func TestGrade4MixedOrder(t *testing.T) {
	s, _, _, id := lessonFixture(t)
	seedMixedHistory(t, s, id)
	p, err := quiz.RoutineProduct(s.repo, id)
	if err != nil || p == nil {
		t.Fatal("routine slot", p, err)
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	a, b := quiz.MixedSequence(rows, nil, p, true), quiz.MixedSequence(rows, nil, p, false)
	if len(a) != 4 || len(b) != 4 || a[0].Dimension == b[0].Dimension {
		t.Fatal(a, b)
	}
	for _, f := range a {
		if f.Dimension == quiz.Calculation {
			continue
		}
		previous := fmt.Sprintf("$%d \\times %d = ?$", f.Width, f.Rows)
		more := quiz.MixedSequence(rows, []lanternExposure{{Question: previous}}, p, false)
		for _, j := range more {
			if j == f {
				t.Fatal("same quantities", more)
			}
		}
	}
}

func seedDelayedHistory(t *testing.T, s *Server, id string, age, untilDue time.Duration) {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Second)
	then, due := now.Add(-age), now.Add(untilDue)
	session, err := s.repo.CreateSession(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range [][3]string{
		{"arith.mult.concept", "3 groups of 4 = ?", "12"},
		{"arith.mult.tables", "$2 \\times 6 = ?$", "12"}, {"arith.mult.tables", "$5 \\times 6 = ?$", "30"},
		{"arith.mult.tables", "$6 \\times 7 = ?$", "42"}, {"arith.mult.tables", "$8 \\times 6 = ?$", "48"},
		{"arith.mult.tables", "$6 \\times 9 = ?$", "54"}, {"arith.add.triple", "$130 + 124 = ?$", "254"},
		{productID, "$20 \\times 6 = ?$", "120"},
		{productID, "There are 5 rows of 26 lights. Which expression counts all the lights by splitting each row into tens and ones?", "split,5 × 20: 100,5 × 6: 30"},
		{productID, "Each of 7 trays holds 22 muffins. How many muffins are there altogether?", "154"},
		{productID, "6 × 25 = ?", "150"},
	} {
		if _, err := s.repo.RecordAttempt(storage.AttemptEntry{StudentID: id, SessionID: session.ID, ConceptID: r[0], Source: "quiz", Question: r[1], Answer: r[2], Expected: r[2], Correct: true, Timestamp: then, ElapsedSeconds: 8}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.repo.UpsertProgress(&storage.ConceptProgress{StudentID: id, ConceptID: productID, Status: "MASTERED", Streak: 10, Attempts: 10, AvgResponseTime: 8, MasteredAt: &then, LastAttempted: &then, LastReviewed: &then, NextReviewDue: &due, SM2Interval: max(1, int(age/(24*time.Hour))), SM2EFactor: 2.5, SM2Repetitions: 1}); err != nil {
		t.Fatal(err)
	}
}

func reviewPostBody(q map[string]any, a string) string {
	return fmt.Sprintf(`{"session_id":"%s","attempt_id":"%s","answer":"%s","elapsed":9}`, q["session_id"], lanternMapField(q, "question")["attempt_id"], a)
}

func TestGrade4DelayedReview(t *testing.T) {
	day := 24 * time.Hour
	for _, tc := range []struct {
		name          string
		age, untilDue time.Duration
		ans, state    string
	}{
		{"before due", 7 * day, day, "", "waiting"},
		{"day 2", 2 * day, -time.Minute, "162", "early"},
		{"almost 7", 7*day - time.Minute, -time.Minute, "162", "early"},
		{"one week", 7 * day, -time.Second, "162", "retained"},
		{"after 7", 7*day + time.Minute, -time.Minute, "162", "retained"},
		{"overdue", 12 * day, -5 * day, "162", "retained"},
		{"day 28", 28 * day, -time.Minute, "162", "retained"},
		{"day 7 miss", 7 * day, -time.Minute, "127", "needs_check"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a, b := h.profile(t, true), h.profile(t, true)
			seedDelayedHistory(t, h.app, a.ID, tc.age, tc.untilDue)
			open := func() map[string]any { return quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token) }
			first, err := h.app.studyNext(a.ID, nil)
			if err != nil || first.Primary == nil {
				t.Fatal(err)
			}
			q := open()
			if tc.ans == "" {
				if q["question"] != nil || first.Primary.Kind == "review" {
					t.Fatal("premature item", q, first.Primary)
				}
				return
			}
			item := lanternMapField(q, "question")
			if first.Primary.Kind != "review" || item["family_check"] != true || item["question"] != `\(27 \times 6 = ?\)` || item["lesson"] != nil || item["diagram"] != nil || item["concept_name"] != "Independent check" {
				t.Fatalf("bad initial review %+v %v", first.Primary, q)
			}
			body := reviewPostBody(q, tc.ans)
			h = reboot()
			if again := open(); !reflect.DeepEqual(again, q) {
				t.Fatal("refresh changed review", q, again)
			}
			if code, _ := postJSONRaw(t, h.mux, "/api/reviews/answer", body, b.Token); code != 403 {
				t.Fatal("profile crossing", code)
			}
			if code, _ := postJSONRaw(t, h.mux, "/api/reviews/answer", reviewPostBody(q, "6*27"), a.Token); code != 400 {
				t.Fatal("invalid expression", code)
			}
			before := captureGrade4Storage(t, h.app, a.ID)
			result := quizPost(t, h.mux, "/api/reviews/answer", body, a.Token)
			if lanternMapField(result, "result")["correct"] != (tc.ans == "162") || result["review_note"] == nil {
				t.Fatal("incorrect review result", result)
			}
			h = reboot()
			after := captureGrade4Storage(t, h.app, a.ID)
			if len(after.attempts) != len(before.attempts)+1 {
				t.Fatalf("wrong review count %d %d", len(before.attempts), len(after.attempts))
			}
			if code, _ := postJSONRaw(t, h.mux, "/api/reviews/answer", body, a.Token); code != 409 {
				t.Fatal("duplicate review accepted", code)
			}
			assertGrade4StorageUnchanged(t, h.app, a.ID, after)
			note, err := h.app.lanternWeekly(a.ID)
			assertGrade4StorageUnchanged(t, h.app, a.ID, after)
			if err != nil || note.Retention.State != tc.state || note.Retention.Latest == nil || note.Retention.Latest.First != tc.ans || note.Retention.NextDue == "" {
				latest, _ := h.db.GetRecentAttemptsForConcept(a.ID, productID, 2)
				t.Fatalf("wrong delayed status want %s got %+v err %v rows %+v", tc.state, note.Retention, err, latest)
			}
			if after.progress.NextReviewDue == nil || note.Retention.NextDue != after.progress.NextReviewDue.UTC().Format(time.DateOnly) {
				t.Fatal("invented schedule", note.Retention)
			}
			baseline, err := h.app.lanternEvidenceNotes(a.ID)
			if err != nil || baseline[0].First != "150" || baseline[0].Attempts != 1 {
				t.Fatal("overwrote acquisition", baseline, err)
			}
			next, err := h.app.studyNext(a.ID, nil)
			if err != nil || next.Primary == nil {
				t.Fatal(err)
			}
			t.Logf("%s served %s, independent %s, state %s next due %s next task %s %s", tc.name, item["question"], tc.ans, note.Retention.State, note.Retention.NextDue, next.Primary.Kind, next.Primary.ConceptID)
			if tc.ans == "162" {
				if next.Primary.ConceptTitle == "" || !strings.Contains(note.Next, next.Primary.ConceptTitle) {
					t.Fatal("parent forecast differs from learner", note.Next, next.Primary)
				}
				if result["done"] != true || next.Primary.Kind == "review" || !after.progress.NextReviewDue.After(time.Now()) {
					t.Fatal("review did not finish", result, next.Primary)
				}
				return
			}
			if result["done"] != false || next.Primary.Kind != "review" {
				t.Fatal("no targeted confirmation", result, next.Primary)
			}
			retry := open()
			if lanternMapField(retry, "question")["question"] != `\(28 \times 6 = ?\)` || !reflect.DeepEqual(retry["question"], result["next_question"]) {
				t.Fatal("lost fresh confirmation", retry)
			}
			follow := quizPost(t, h.mux, "/api/reviews/answer", reviewPostBody(retry, "168"), a.Token)
			if follow["done"] != true {
				t.Fatal("review loop", follow)
			}
			note, err = h.app.lanternWeekly(a.ID)
			if err != nil || note.Retention.State == "retained" || note.Retention.Latest.First != "168" {
				t.Fatal("same-day recovery labeled retained", note.Retention, err)
			}
		})
	}
}

func TestGrade4RepeatedDelayedMiss(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a := h.profile(t, true)
	seedDelayedHistory(t, h.app, a.ID, 7*24*time.Hour, -time.Minute)
	for i, answer := range []string{"127", "128"} {
		q := quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token)
		item := lanternMapField(q, "question")
		if item["question"] != fmt.Sprintf(`\(%d \times 6 = ?\)`, 27+i) || item["family_check"] != true {
			t.Fatal("unexpected item", q)
		}
		result := quizPost(t, h.mux, "/api/reviews/answer", reviewPostBody(q, answer), a.Token)
		h = reboot()
		next, err := h.app.studyNext(a.ID, nil)
		if err != nil || next.Primary == nil {
			t.Fatal(err)
		}
		weekly, err := h.app.lanternWeekly(a.ID)
		if err != nil || weekly.Retention.State != "needs_check" || weekly.Retention.Latest == nil || weekly.Retention.Latest.First != answer {
			t.Fatal("miss missing", weekly.Retention, err)
		}
		if i == 0 && weekly.Retention.Previous != nil {
			t.Fatal("a single miss must not imply another review")
		}
		if i == 1 {
			earlier := weekly.Retention.Previous
			if earlier == nil || earlier.Question != "What is 27 × 6?" || earlier.First != "127" || earlier.Correct == nil || *earlier.Correct ||
				weekly.Retention.Latest.Question != "What is 28 × 6?" || weekly.Independent != 2 || weekly.Correct != 0 {
				t.Fatal("keep each independent review with its own result", weekly)
			}
			if !strings.Contains(weekly.Retention.Summary, "both") {
				t.Fatal("the second fresh miss should be visible", weekly.Retention)
			}
		}
		reply := lanternMapField(result, "result")
		if result["done"] != (i == 1) || reply["correct"] != false {
			t.Fatal("incorrect review length or credit", result)
		}
		if i == 0 {
			if next.Primary.Kind != "review" || strings.Contains(lanternString(reply, "explanation"), "168") {
				t.Fatal("confirmation lost or cued", next.Primary, reply)
			}
			continue
		}
		t.Logf("after two misses native task %s, delayed state %s, due %s", next.Primary.ConceptID, weekly.Retention.State, weekly.Retention.NextDue)
		for _, line := range []string{"28 × 6 = 6 × 28", "28 = 20 + 8", "6 × 20 = 120", "6 × 8 = 48", "120 + 48 = 168"} {
			if !strings.Contains(lanternString(reply, "explanation"), line) {
				t.Errorf("missing worked step %s in %v", line, reply["explanation"])
			}
		}
	}
	after := captureGrade4Storage(t, h.app, a.ID)
	n, err := h.app.eng.ReviewsDueReadOnly(a.ID)
	if err != nil || n == 0 || after.progress.NextReviewDue == nil || after.progress.NextReviewDue.After(time.Now()) {
		t.Fatal("the missed skill should still be due", after.progress, n, err)
	}
	candidate, err := quiz.ReviewProduct(h.app.repo, a.ID)
	if err != nil || candidate == nil || candidate.AfterClue || strings.Contains(candidate.Reason, "clue") || len(candidate.Proof) == 0 {
		t.Fatal("independent review mislabeled or missing supporting evidence", candidate, err)
	}
	// The main recommendation can interleave another skill. The next
	// review must still be a fresh check through the ordinary scheduler.
	h = reboot()
	later := quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token)
	item := lanternMapField(later, "question")
	if item["question"] != `\(29 \times 6 = ?\)` || item["family_check"] != true || item["explanation"] != nil || item["lesson"] != nil {
		t.Fatal("later review missing, repeated or cued", later)
	}
	result := quizPost(t, h.mux, "/api/reviews/answer", reviewPostBody(later, "174"), a.Token)
	if result["done"] != true || lanternMapField(result, "result")["correct"] != true {
		t.Fatal("fresh review failed", result)
	}
	h = reboot()
	final := captureGrade4Storage(t, h.app, a.ID)
	weekly, err := h.app.lanternWeekly(a.ID)
	if err != nil || weekly.Retention.State != "waiting" || weekly.Retention.Latest == nil || weekly.Retention.Latest.First != "174" {
		t.Fatal("same-day success must still await delayed evidence", weekly.Retention, err)
	}
	if weekly.Retention.Previous == nil || weekly.Retention.Previous.First != "128" || strings.Contains(weekly.Retention.Summary, "missed both") {
		t.Fatal("the next fresh success must update the comparison", weekly.Retention)
	}
	if len(final.attempts) != len(after.attempts)+1 || final.progress.NextReviewDue == nil || !final.progress.NextReviewDue.After(time.Now()) {
		t.Fatal("duplicate attempt or missing later check", final.progress)
	}
	seen := map[string]string{}
	for _, row := range final.attempts {
		if row.Source == "review" {
			seen[row.Answer] = row.Explanation
		}
	}
	if len(seen) != 3 || !strings.Contains(seen["128"], "120 + 48 = 168") {
		t.Fatal("saved feedback must match the served problem", seen)
	}
	baseline, err := h.app.lanternEvidenceNotes(a.ID)
	if err != nil || baseline[0].First != "150" || baseline[0].Attempts != 1 {
		t.Fatal("overwrote acquisition", baseline, err)
	}
	t.Logf("new review %s correct 174, retention %s, next due %s", item["question"], weekly.Retention.State, weekly.Retention.NextDue)
}

func reviewBrowserUsers(t *testing.T, s *Server, mux *http.ServeMux) (map[string]bool, []string, func()) {
	t.Helper()
	ids := map[string]string{}
	bearer := map[string]bool{}
	var env []string
	before := map[string]grade4StorageSnapshot{}
	for _, tag := range []string{"MIXED", "EARLY", "WEEK", "MISS", "PARENT", "FLAG", "BROKEN", "ISSUE", "EMPTY"} {
		tok, id := addFullGraphZeroXPGuest(t, s, mux)
		if err := s.repo.SetDiagnosticCompleted(id); err != nil {
			t.Fatal(err)
		}
		if err := s.repo.UpdateStudentName(id, "Sample "+tag); err != nil {
			t.Fatal(err)
		}
		ids[tag] = id
		env = append(env, "GRADE4_"+tag+"_ID="+id, "GRADE4_"+tag+"_TOKEN="+tok)
		bearer["Bearer "+tok] = true
		switch tag {
		case "MIXED", "BROKEN":
			seedMixedHistory(t, s, id)
		case "ISSUE":
			seedReadyProducts(t, s, id, 6, 25, 27, 42)
		case "EMPTY":
			seedDelayedHistory(t, s, id, 7*24*time.Hour, -time.Minute)
			reserveDelayedPeers(t, s, id, 0)
		case "PARENT":
			if err := s.repo.SetStudentRole(id, storage.RoleOwner); err != nil {
				t.Fatal(err)
			}
		case "EARLY":
			seedDelayedHistory(t, s, id, 2*24*time.Hour, -time.Minute)
		default:
			seedDelayedHistory(t, s, id, 7*24*time.Hour, -time.Minute)
		}
		before[tag] = captureGrade4Storage(t, s, id)
	}
	return bearer, env, func() {
		assertGrade4StorageUnchanged(t, s, ids["EMPTY"], before["EMPTY"])
		for _, tag := range []string{"FLAG", "BROKEN", "ISSUE"} {
			id := ids[tag]
			assertGrade4StorageUnchanged(t, s, id, before[tag])
			seen, err := s.lanternSeen(id)
			if err != nil || len(seen) == 0 || !seen[0].Reported {
				t.Fatal("report was not held", tag, err)
			}
		}
		if paused(ids["WEEK"], s.repo) {
			t.Fatal("browser did not resume")
		}
		log, err := s.repo.ListAdminAudit(5, 0)
		if err != nil || len(log) < 3 || log[0].Action != storage.ActionFamilyResume || log[1].Action != storage.ActionFamilyExport || log[2].Action != storage.ActionFamilyPause {
			t.Fatal("control actions", log, err)
		}
		for tag, state := range map[string]string{"EARLY": "early", "WEEK": "retained", "MISS": "needs_check"} {
			note, err := s.lanternWeekly(ids[tag])
			if err != nil || note.Retention.State != state {
				t.Fatal(tag, note, err)
			}
		}
		note, err := s.lanternWeekly(ids["MIXED"])
		if err != nil || note.Corrections != 1 || note.Example == nil || note.Example.First != "1" || note.Example.Correction != "84" {
			t.Fatal(note, err)
		}
		if users, err := s.lanternEvidenceNotes(ids["MIXED"]); err != nil || len(users) != 4 || users[0].First != "87" {
			t.Fatal("fresh response lost", users, err)
		}
	}
}

func reserveDelayedPeers(t *testing.T, s *Server, id string, except int) {
	t.Helper()
	var updates []lanternExposure
	for i := 2; i <= 9; i++ {
		if i == except {
			continue
		}
		updates = append(updates, lanternExposure{Question: fmt.Sprintf("6 × 2%d = ?", i), ItemID: fmt.Sprintf("past-%d", i)})
	}
	ledger, err := s.updatedLanternExposures(id, updates)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.repo.UpsertServerSession(storage.QuizExposures, id, ledger, ""); err != nil {
		t.Fatal(err)
	}
}

func TestGrade4ReviewNoFresh(t *testing.T) {
	for _, one := range []bool{false, true} {
		t.Run(fmt.Sprintf("one=%v", one), func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a := h.profile(t, true)
			seedDelayedHistory(t, h.app, a.ID, 9*24*time.Hour, -time.Minute)
			skip := 0
			if one {
				skip = 7
			}
			reserveDelayedPeers(t, h.app, a.ID, skip)
			open := func() map[string]any { return quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token) }
			before := captureGrade4Storage(t, h.app, a.ID)
			if one {
				q := open()
				if q["question"] == nil {
					t.Fatal("last item not offered")
				}
				result := quizPost(t, h.mux, "/api/reviews/answer", reviewPostBody(q, "127"), a.Token)
				if result["done"] != true || !strings.Contains(lanternString(result, "review_note"), "fresh question") || result["next_question"] != nil {
					t.Fatal("missing hold", result)
				}
				after := captureGrade4Storage(t, h.app, a.ID)
				if len(after.attempts) != len(before.attempts)+1 {
					t.Fatal("miss lost")
				}
				before = after
			}
			h = reboot()
			q := open()
			if q["question"] != nil || !strings.Contains(lanternString(q, "review_note"), "fresh question") {
				t.Fatal("wrong empty state", q)
			}
			note, err := h.app.lanternWeekly(a.ID)
			if err != nil || !strings.Contains(note.Next, "fresh question") || note.Retention.State == "retained" {
				t.Fatal(note, err)
			}
			assertGrade4StorageUnchanged(t, h.app, a.ID, before)
		})
	}
}
