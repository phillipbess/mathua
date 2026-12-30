package server

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

// The original CAT selects each item. These are controlled response patterns
// for the engine, never placement results for a real learner.
func TestGrade4PlacementLevels(t *testing.T) {
	for _, pattern := range []string{"foundations", "strong", "unknown", "single", "double", "groups", "gap",
		"also_sums", "first_sum_unknown", "second_sum_unknown"} {
		t.Run(pattern, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			tok, id := quizGuest(t, h.mux)
			a := restartIdentity{id, tok}
			const diag = "/api/goal/diagnostic"
			familyRequest(t, h, restartIdentity{}, "GET", "/api/next", "", 401)
			alsoSums := pattern == "also_sums" || pattern == "first_sum_unknown" || pattern == "second_sum_unknown"
			goal := `{"concept_ids":["arith.mult.double"]}`
			if alsoSums {
				goal = `{"concept_ids":["arith.mult.double","arith.add.triple"]}`
			}
			q := quizPost(t, h.mux, diag, goal, tok)
			familyRequest(t, h, a, "POST", "/api/quiz/session", "{}", 409)
			sid := lanternString(q, "session_id")
			var path []string
			sumProbes := 0
			for !lanternBool(q, "done") && len(path) < 40 {
				cid := lanternString(q, "concept_id")
				session := h.app.loadDiagnosticSession(sid)
				if cid == "" || session == nil || session.LastProblem == nil {
					t.Fatal(q)
				}
				correct := pattern == "strong" || (pattern == "foundations" && cid != productConcept)
				switch pattern {
				case "also_sums", "first_sum_unknown", "second_sum_unknown":
					correct = true
					if cid == "arith.add.triple" {
						sumProbes++
						correct = !(pattern == "first_sum_unknown" && sumProbes == 1 || pattern == "second_sum_unknown" && sumProbes == 2)
					}
				case "single":
					correct = cid == "arith.add.single"
				case "double":
					correct = cid == "arith.add.single" || cid == "arith.add.double"
				case "groups":
					correct = strings.HasPrefix(cid, "arith.add.") || cid == "arith.mult.concept"
				case "gap":
					correct = cid != "arith.mult.2_5_10" && cid != productConcept
				}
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
			want := map[string]string{
				"foundations": productConcept, "strong": "arith.add.triple",
				"also_sums": "arith.add.four_digit", "first_sum_unknown": "arith.add.triple", "second_sum_unknown": "arith.add.triple",
				"unknown": "arith.add.single", "single": "arith.add.double",
				"double": "arith.add.carry", "groups": "arith.mult.2_5_10",
				"gap": "arith.mult.2_5_10",
			}
			if head.ConceptID != want[pattern] || head.Action.Href != "/learn?concept="+head.ConceptID {
				t.Fatalf("unexpected frontier after %s: %+v", pattern, head)
			}
			// A placement timestamp belongs to the batch, not the last served
			// practice item. Reading it again cannot change the recommendation.
			for i := 0; i < 8; i++ {
				if i == 4 {
					h = reboot()
				}
				resumed, next := grade4Home(t, h, a)
				if resumed.Resume != "" || next.ConceptID != head.ConceptID || next.Action.Href != head.Action.Href || next.Reason != head.Reason {
					t.Fatalf("placement %s changed after %d reads from %s (%s) to %s (%s)", pattern, i+1, head.ConceptID, head.Reason, next.ConceptID, next.Reason)
				}
			}
			all, err := h.db.GetAllProgress(id)
			if err != nil || len(all) == 0 {
				t.Fatalf("missing placement rows: %v", err)
			}
			if alsoSums {
				p := all["arith.add.triple"]
				if sumProbes != 2 || p == nil || p.IsProvisional || !p.PlacementSeeded {
					t.Fatalf("want two direct three-digit probes, got %v and %+v", path, p)
				}
				if pattern == "also_sums" {
					if p.Status != "PRACTICING" || head.Reason != "new" {
						t.Fatalf("direct success should open new work, got %s and %q", p.Status, head.Reason)
					}
				} else if p.Status != "LEARNING" || head.Reason != "needs_practice" {
					t.Fatalf("mixed responses need support, got %s and %q", p.Status, head.Reason)
				}
			}
			if pattern == "strong" {
				// Solving two products does not demonstrate three-digit sums.
				if !reflect.DeepEqual(path, []string{productConcept, productConcept}) || all["arith.add.triple"] != nil || head.Reason != "new" {
					t.Fatalf("unexpected placement evidence for three-digit addition after %v", path)
				}
				for cid, ready := range map[string]bool{"arith.add.triple": true, "arith.add.four_digit": false} {
					entry, err := h.app.eng.EligibilityFor(id, cid)
					if err != nil || entry.Eligible != ready {
						t.Fatalf("%s after only multiplication probes: want eligible=%v, got %+v, err=%v", cid, ready, entry, err)
					}
				}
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

// The check for a learner who knows the tables through twelve probes each
// of these skills twice. The separate three-digit addition lesson is not
// evidence for equal groups, and completing the check must not credit it.
var throughTwelveTopics = [...]string{
	"arith.add.single", "arith.add.double", "arith.add.carry",
	"arith.mult.concept", "arith.mult.2_5_10", "arith.mult.tables", productConcept,
}

const throughTwelveCount = 2 * len(throughTwelveTopics)

// Answer the displayed numbers, never their concept labels. An ordinary
// times-table fact cannot stand in for a two-digit multiplication check.
func placeThroughTwelve(t *testing.T, h *restartHost) (restartIdentity, map[int]bool) {
	t.Helper()
	token, id := quizGuest(t, h.mux)
	who := restartIdentity{id, token}
	const diag = "/api/goal/diagnostic"
	q := quizPost(t, h.mux, diag, `{"concept_ids":["arith.mult.double"]}`, token)
	sid := lanternString(q, "session_id")
	digits := regexp.MustCompile("[0-9]+")
	seen := map[string]int{}
	type probe struct {
		concept, question, answer string
	}
	sent := map[probe]int{}
	knownSix := map[int]bool{}
	for n := 0; !lanternBool(q, "done") && n < 40; n++ {
		cid, stem := lanternString(q, "concept_id"), lanternString(q, "question")
		values := digits.FindAllString(strings.ReplaceAll(stem, ",", ""), -1)
		if len(values) != 2 {
			t.Fatal("unexpected starting check", stem)
		}
		a, _ := strconv.Atoi(values[0])
		b, _ := strconv.Atoi(values[1])
		seen[cid]++
		answer := ""
		switch {
		case strings.Contains(stem, "+"):
			answer = strconv.Itoa(a + b)
		case strings.Contains(stem, "groups of") || strings.Contains(stem, "\\times"):
			if max(a, b) <= 12 {
				answer = strconv.Itoa(a * b)
				if a == 6 || b == 6 {
					knownSix[a*b/6] = true
				}
			}
			if cid != productConcept && (min(a, b) < 2 || answer == "") {
				t.Errorf("prerequisite %s sampled an identity or an out-of-scope fact %s", cid, stem)
			}
			if cid == productConcept && (a < 21 || a > 29 || b < 2 || b > 9) {
				t.Errorf("two-digit placement should sample the opening skill, got %s", stem)
			}
		default:
			t.Fatal("unexpected expression", stem)
		}
		sent[probe{cid, stem, answer}]++
		req, _ := json.Marshal(map[string]any{"session_id": sid, "work_id": q["work_id"], "concept_id": cid, "answer": answer, "dont_know": answer == "", "elapsed": 3})
		q = quizPost(t, h.mux, diag+"/answer", string(req), token)
		if lanternBool(q, "correct") != (answer != "") {
			t.Fatalf("unexpected grade on %s for %q", stem, answer)
		}
	}
	if !lanternBool(q, "done") {
		t.Fatal("starting check did not finish")
	}
	for _, cid := range throughTwelveTopics {
		if seen[cid] != 2 {
			t.Errorf("%s had %d probes", cid, seen[cid])
		}
	}
	req, _ := json.Marshal(map[string]any{"session_id": sid})
	familyRequest(t, h, who, "POST", "/api/goal/plan", string(req), 200)
	_, head := grade4Home(t, h, who)
	if head.ConceptID != productConcept {
		t.Errorf("ready for two-digit multiplication, assigned %s", head.ConceptID)
	}
	got := captureGrade4Storage(t, h.app, id)
	if len(got.attempts) != throughTwelveCount || got.xp != 0 {
		t.Fatalf("placement saved %d attempts, %d XP", len(got.attempts), got.xp)
	}

	for _, row := range got.attempts {
		key := probe{row.ConceptID, row.Question, row.Answer}
		if row.Source != "diagnostic" || row.Correct != (row.Answer != "") || sent[key] == 0 {
			t.Fatalf("unexpected placement record for %s, question %q, answer %q", key.concept, key.question, key.answer)
		}
		sent[key]--
	}
	for key, count := range sent {
		if count != 0 {
			t.Fatalf("unrecorded placement probe on %s: %q", key.concept, key.question)
		}
	}

	return who, knownSix
}

func TestGrade4FirstLessonRestart(t *testing.T) {
	// Run the full placement and quiz in milliseconds in this fixture only.
	t.Setenv("MATHUA_LOADTEST", "1")
	for _, early := range []bool{false, true} {
		name := "same-session"
		if early {
			name = "reopen-before-lesson"
		}
		t.Run(name, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			who, _ := placeThroughTwelve(t, h)
			if early {
				h = reboot()
			}
			first := openLessonCheck(t, h.mux, who.Token)
			second := answerLesson(t, h.mux, who.Token, first, "92")
			choice, counts := fiveRowsChoice(t, second)
			third := quizPost(t, h.mux, "/api/quiz/answer", lessonRequest(t, second, "", choice, counts...), who.Token)
			if result := answerLesson(t, h.mux, who.Token, third, "154"); !lanternBool(result, "done") {
				t.Fatal("unfinished first check")
			}
			before := captureGrade4Storage(t, h.app, who.ID)
			if len(before.attempts) != throughTwelveCount+3 {
				t.Fatalf("want %d probes plus three quiz answers, got %d", throughTwelveCount, len(before.attempts))
			}
			_, next := grade4Home(t, h, who)
			h = reboot()
			_, resumed := grade4Home(t, h, who)
			if next.Reason != "new" || next.Action != resumed.Action || next.ConceptID != resumed.ConceptID || next.Reason != resumed.Reason {
				t.Fatalf("after 3 correct answers, expected the same new task across restart, got %s (%s) then %s (%s)", next.ConceptID, next.Reason, resumed.ConceptID, resumed.Reason)
			}
			t.Log("new task after the lesson check", next.ConceptID)
			assertGrade4StorageUnchanged(t, h.app, who.ID, before)
		})
	}
}

func TestGrade4TablesThroughTwelve(t *testing.T) {
	h, reboot := durableFixture(t, true)
	who, knownSix := placeThroughTwelve(t, h)
	token, id := who.Token, who.ID
	got := captureGrade4Storage(t, h.app, id)

	// This specific learner answered both groups probes and every visible
	// fact through twelve. Reopen after every answer and keep the separate
	// place-value check even if the numerical fact 6 × 2 was seen.
	for _, n := range []int{2, 3, 4, 6} {
		if knownSix[n] {
			continue
		}
		want := "fact" + strconv.Itoa(n)
		if step := openLantern(t, h.mux, token); step != want {
			t.Fatalf("first unchecked component %s, got %s (sixes seen %v)", want, step, knownSix)
		}
		body, _ := json.Marshal(map[string]string{"step": want, "answer": strconv.Itoa(6 * n)})
		if !lanternBool(quizPost(t, h.mux, "/api/study/lantern", string(body), token), "correct") {
			t.Fatalf("incorrect grade for %s", want)
		}
		h = reboot()
	}
	if step := openLantern(t, h.mux, token); step != "tens" {
		t.Fatalf("expected the separate tens check, got %s", step)
	}
	assertGrade4StorageUnchanged(t, h.app, id, got)
}

func TestGrade4PlacementWarmups(t *testing.T) {
	// Only a single identifiable current local-day starting check that probed
	// the target can omit directly demonstrated warm-up components. Unrelated
	// non-multiplication work is ignored without refreshing the placement clock;
	// relevant multiplication work, contradictions, mixed sessions, unknown or
	// stale/future timing and 6 x 20 stay protected under regular quiz rules.
	s := &Server{}
	loc := time.FixedZone("LocalTest", -5*3600)
	now := time.Date(2026, 4, 15, 14, 0, 0, 0, loc)
	probeAt := func(cid, q string, correct bool, ts time.Time) storage.AttemptEntry {
		return storage.AttemptEntry{
			SessionID: "starting",
			Source:    "diagnostic",
			ConceptID: "arith.mult." + cid,
			Question:  q,
			Correct:   correct,
			Timestamp: ts,
		}
	}
	probe := func(cid, q string, correct bool) storage.AttemptEntry {
		return probeAt(cid, q, correct, now.Add(-5*time.Minute))
	}
	first, second := probe("concept", "3 groups of 4 = ?", true), probe("concept", "5 groups of 6 = ?", true)
	f2 := probe("2_5_10", "2 × 6 = ?", true)
	f3 := probe("tables", "3 × 6 = ?", true)
	f4 := probe("concept", "4 groups of 6 = ?", true)
	f6 := probe("tables", "6 × 6 = ?", true)
	target := probe("double", "22 × 4 = ?", false)
	miss := probe("tables", "6 × 2 = ?", false)
	failedQuiz := miss
	failedQuiz.Source = "quiz"
	other := second
	other.SessionID = "another"
	tests := []struct {
		label, after, want string
		rows               []storage.AttemptEntry
	}{
		{"one grouping", "", "groups", []storage.AttemptEntry{target, first, f2}},
		{"repeated grouping", "", "groups", []storage.AttemptEntry{target, first, first}},
		{"two sessions", "", "groups", []storage.AttemptEntry{target, first, other}},
		{"unrelated placement", "", "groups", []storage.AttemptEntry{first, second, f2}},
		{"uncertain grouping", "", "groups", []storage.AttemptEntry{target, first, probe("concept", "7 groups of 8 = ?", false)}},
		{"mixed grouping", "", "groups", []storage.AttemptEntry{target, probe("concept", "3 groups of 4 = ?", false), first, second}},
		{"not a grouping prompt", "", "groups", []storage.AttemptEntry{target, first, probe("concept", "5 × 6 = ?", true)}},
		{"unknown exact fact", "", "fact2", []storage.AttemptEntry{target, first, second, f3, f6}},
		{"reversed fact", "", "fact3", []storage.AttemptEntry{target, first, second, f2}},
		{"grouped fact", "", "fact6", []storage.AttemptEntry{target, first, f4, f2, f3}},
		{"repaired earlier step", "fact2", "fact4", []storage.AttemptEntry{target, first, second, f3, f6}},
		{"contradiction", "", "fact2", []storage.AttemptEntry{target, first, second, f2, miss}},
		{"mixed history", "groups", "fact2", []storage.AttemptEntry{target, first, second, f2, failedQuiz}},
		{"tens separate", "", "tens", []storage.AttemptEntry{target, first, f4, f2, f3, f6}},
	}
	for _, tt := range tests {
		t.Run(tt.label, func(t *testing.T) {
			if got := s.nextWallCheckAt(tt.rows, tt.after, now); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}

	remainingWarmups := func(rows []storage.AttemptEntry) []string {
		var steps []string
		after := ""
		for {
			step := s.nextWallCheckAt(rows, after, now)
			steps = append(steps, step)
			if step == "tens" || step == "amber" || step == "units" || step == "bundles" || len(steps) > 8 {
				break
			}
			after = step
		}
		return steps
	}

	allSix := []string{"groups", "fact2", "fact3", "fact4", "fact6", "tens"}
	unrelatedFrac := storage.AttemptEntry{
		SessionID: "practice-frac",
		Source:    "practice",
		ConceptID: "frac.basics.equivalent",
		Question:  "1/2 = ?/8",
		Correct:   true,
		Timestamp: now.Add(-1 * time.Minute),
	}
	unrelatedAdd := storage.AttemptEntry{
		SessionID: "practice-add",
		Source:    "practice",
		ConceptID: "arith.add.carry",
		Question:  "248 + 175 = ?",
		Correct:   true,
		Timestamp: now.Add(-2 * time.Minute),
	}
	relevantMultPractice := storage.AttemptEntry{
		SessionID: "practice-mult",
		Source:    "practice",
		ConceptID: "arith.mult.tables",
		Question:  "7 × 8 = ?",
		Correct:   true,
		Timestamp: now.Add(-1 * time.Minute),
	}
	relevantMultHelp := storage.AttemptEntry{
		SessionID: "lantern-help",
		Source:    "practice",
		ConceptID: productConcept,
		Question:  "6 × 23 = ?",
		Correct:   false,
		Timestamp: now.Add(-1 * time.Minute),
	}
	unattributedWork := storage.AttemptEntry{
		SessionID: "unknown-work",
		Source:    "practice",
		ConceptID: "",
		Question:  "?",
		Correct:   true,
		Timestamp: now.Add(-1 * time.Minute),
	}
	// Yesterday 23:55 local time is 04:55 UTC on the same UTC calendar date as
	// now (14:00 local = 19:00 UTC), proving local-day rather than UTC checks.
	yesterdayLocal := time.Date(2026, 4, 14, 23, 55, 0, 0, loc)
	futureTS := now.Add(1 * time.Minute)
	otherDiagUnrelated := storage.AttemptEntry{
		SessionID: "starting-2",
		Source:    "diagnostic",
		ConceptID: "arith.add.single",
		Question:  "4 + 5 = ?",
		Correct:   true,
		Timestamp: now.Add(-3 * time.Minute),
	}

	// Matched history 1: 22 x 3 right, 26 x 8 missed, 6 x 6 right -> 5 warm-ups (fact6 omitted).
	profile5 := []storage.AttemptEntry{
		probe("double", "22 × 3 = ?", true),
		probe("double", "26 × 8 = ?", false),
		f6,
	}
	// Matched history 2: target + two correct grouping prompts + 2 x 6 right -> 4 warm-ups (groups + fact2 omitted).
	profile4 := []storage.AttemptEntry{target, first, second, f2}

	matched := []struct {
		label string
		rows  []storage.AttemptEntry
		want  []string
	}{
		{
			label: "matched_profile_5_placement_only",
			rows:  profile5,
			want:  []string{"groups", "fact2", "fact3", "fact4", "tens"},
		},
		{
			label: "matched_profile_5_with_unrelated_fraction_practice",
			rows:  append(append([]storage.AttemptEntry{}, profile5...), unrelatedFrac),
			want:  []string{"groups", "fact2", "fact3", "fact4", "tens"},
		},
		{
			label: "matched_profile_4_placement_only",
			rows:  profile4,
			want:  []string{"fact3", "fact4", "fact6", "tens"},
		},
		{
			label: "matched_profile_4_with_unrelated_fraction_and_addition_practice",
			rows:  append(append([]storage.AttemptEntry{}, profile4...), unrelatedFrac, unrelatedAdd),
			want:  []string{"fact3", "fact4", "fact6", "tens"},
		},
		{
			label: "stale_prior_local_day_placement_not_refreshed_by_unrelated_practice",
			rows: []storage.AttemptEntry{
				probeAt("double", "22 × 4 = ?", false, yesterdayLocal),
				probeAt("concept", "3 groups of 4 = ?", true, yesterdayLocal),
				probeAt("concept", "5 groups of 6 = ?", true, yesterdayLocal),
				probeAt("2_5_10", "2 × 6 = ?", true, yesterdayLocal),
				unrelatedFrac,
			},
			want: allSix,
		},
		{
			label: "future_placement_timestamp_stays_protected",
			rows: []storage.AttemptEntry{
				probeAt("double", "22 × 4 = ?", false, futureTS),
				probeAt("concept", "3 groups of 4 = ?", true, futureTS),
				probeAt("concept", "5 groups of 6 = ?", true, futureTS),
				probeAt("2_5_10", "2 × 6 = ?", true, futureTS),
			},
			want: allSix,
		},
		{
			label: "unknown_zero_timestamp_stays_protected",
			rows: []storage.AttemptEntry{
				probeAt("double", "22 × 4 = ?", false, time.Time{}),
				probeAt("concept", "3 groups of 4 = ?", true, time.Time{}),
				probeAt("concept", "5 groups of 6 = ?", true, time.Time{}),
				probeAt("2_5_10", "2 × 6 = ?", true, time.Time{}),
			},
			want: allSix,
		},
		{
			label: "relevant_multiplication_practice_stays_protected",
			rows:  append(append([]storage.AttemptEntry{}, profile4...), relevantMultPractice),
			want:  allSix,
		},
		{
			label: "relevant_multiplication_help_stays_protected",
			rows:  append(append([]storage.AttemptEntry{}, profile4...), relevantMultHelp),
			want:  allSix,
		},
		{
			label: "later_multiplication_quiz_miss_stays_protected",
			rows:  append(append([]storage.AttemptEntry{}, profile4...), failedQuiz),
			want:  allSix,
		},
		{
			label: "mixed_diagnostic_sessions_even_on_unrelated_concept_stay_protected",
			rows:  append(append([]storage.AttemptEntry{}, profile4...), otherDiagUnrelated),
			want:  allSix,
		},
		{
			label: "unattributed_non_diagnostic_row_stays_protected",
			rows:  append(append([]storage.AttemptEntry{}, profile4...), unattributedWork),
			want:  allSix,
		},
		{
			label: "tens_6x20_always_separate_even_with_all_wall_facts_and_6x20_probe",
			rows: []storage.AttemptEntry{
				target, first, f4, f2, f3, f6,
				probe("double", "6 × 20 = ?", true),
				unrelatedFrac,
			},
			want: []string{"tens"},
		},
	}
	for _, tc := range matched {
		t.Run(tc.label, func(t *testing.T) {
			if got := remainingWarmups(tc.rows); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got warmups %v, want %v", got, tc.want)
			}
		})
	}
}
