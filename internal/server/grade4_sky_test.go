package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4SkyRouteGatingAndIsolation(t *testing.T) {
	// Standard build (flag off) must return 404 for /api/grade4/sky.
	hOff, _ := durableFixture(t, false)
	hOff.app.grade4 = false
	whoOff := hOff.profile(t, false)
	familyRequest(t, hOff, whoOff, http.MethodGet, "/api/grade4/sky", "", http.StatusNotFound)

	// Grade 4 build requires auth and isolates learners cleanly.
	h, _ := durableFixture(t, true)
	unauth := httptest.NewRecorder()
	h.mux.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/api/grade4/sky", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", unauth.Code)
	}

	a := h.profile(t, true)
	b := h.profile(t, true)
	sessA, err := h.app.repo.CreateSession(a.ID)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	base := time.Now().Add(-10 * 24 * time.Hour)
	for i, q := range []string{"28 + 37 = ?", "49 + 36 = ?"} {
		if _, err := h.app.repo.RecordAttempt(storage.AttemptEntry{
			SessionID: sessA.ID,
			StudentID: a.ID,
			ConceptID: "arith.add.carry",
			Question:  q,
			Answer:    "3500",
			Expected:  "3500",
			Correct:   true,
			Source:    "quiz",
			Timestamp: base.Add(time.Duration(i) * time.Minute),
		}); err != nil {
			t.Fatalf("RecordAttempt: %v", err)
		}
	}

	fetchSky := func(who restartIdentity) grade4SkyResponse {
		raw := familyRequest(t, h, who, http.MethodGet, "/api/grade4/sky", "", http.StatusOK)
		if strings.Contains(raw, who.ID) || strings.Contains(raw, who.Token) {
			t.Fatalf("sky leaked learner identity: %s", raw)
		}
		var out grade4SkyResponse
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("decode sky: %v", err)
		}
		return out
	}

	// Placement opens the same next lesson in Learn and Sky, without earning credit.
	placed := h.profile(t, true)
	for _, pre := range h.app.eng.GetDAG().Concept("arith.add.four_digit").Prerequisites {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: placed.ID, ConceptID: pre, Status: string(mastery.StatusPracticing), PlacementSeeded: true,
		}); err != nil {
			t.Fatal(err)
		}
	}
	el, err := h.app.eng.EligibilityFor(placed.ID, "arith.add.four_digit")
	if err != nil || !el.Eligible {
		t.Fatalf("expected accessible lesson: %v %v", el, err)
	}
	report, err := h.app.familyRecord(placed.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	estimates := report["weekly"].(weeklyEvidence).SkyEstimatedIDs
	if len(estimates) == 0 {
		t.Error("parent report omitted inferred Sky topics")
	}
	expected := map[string]bool{}
	for _, star := range fetchSky(placed).Stars {
		if star.ChartedReason == "placed_inferred" {
			expected[star.ConceptID] = true
		}
		if star.ConceptID == el.ConceptID && (!star.Unlocked || star.LessonSaved || star.Tier != "unlit") {
			t.Fatalf("eligibility must match Learn without credit: %+v", star)
		}
	}

	for _, id := range estimates {
		if !expected[id] {
			t.Errorf("unexpected estimate %s", id)
		}
		delete(expected, id)
	}
	if len(expected) > 0 {
		t.Errorf("missing estimates %v", expected)
	}

	// Saving an unanswered item permits resume but earns no star.
	token, id := quizGuest(t, h.mux)
	fresh := restartIdentity{id, token}
	familyRequest(t, h, fresh, http.MethodPost, "/api/study/lesson-state",
		`{"concept_id":"arith.add.single","kp_index":0,"draft":"4","pending_question":{"question":"1 + 7 = ?"},"client_seq":1}`, http.StatusOK)
	for _, who := range []restartIdentity{b, fresh} {
		saved := false
		for _, star := range fetchSky(who).Stars {
			if star.ConceptID == "arith.add.single" {
				raw, _ := json.Marshal(star)
				saved = strings.Contains(string(raw), `"lesson_saved":true`)
				if saved && (!star.Unlocked || star.Tier != "unlit") {
					t.Fatalf("draft changed evidence or cannot resume: %+v", star)
				}
			}
		}
		if saved != (who.ID == fresh.ID) {
			t.Fatalf("saved lesson visibility mismatch, saved=%v", saved)
		}
	}
	skyA := fetchSky(a)
	skyB := fetchSky(b)
	if skyA.TotalStars != len(grade4ReviewedTopicOrder)+1 || skyB.TotalStars != len(grade4ReviewedTopicOrder)+1 {
		t.Fatalf("total stars mismatch: A=%d B=%d want %d", skyA.TotalStars, skyB.TotalStars, len(grade4ReviewedTopicOrder)+1)
	}
	if len(skyA.Constellations) != 6 {
		t.Fatalf("constellations = %d, want 6", len(skyA.Constellations))
	}
	if skyA.LitStars != 1 || skyA.Observatory.LitLanterns != 1 {
		t.Fatalf("learner A lit=%d lanterns=%d, want 1 and 1", skyA.LitStars, skyA.Observatory.LitLanterns)
	}
	if skyB.LitStars != 0 || skyB.Observatory.LitLanterns != 0 {
		t.Fatalf("learner B leaked lit state: %+v", skyB)
	}
}

func TestGrade4SkyPermanentStarsComebackAndMilestones(t *testing.T) {
	h, _ := durableFixture(t, true)
	dag := h.app.eng.GetDAG()
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.Local)
	d1 := now.Add(-14 * 24 * time.Hour)
	d2 := now.Add(-10 * 24 * time.Hour)
	d3 := now.Add(-2 * 24 * time.Hour)

	history := []storage.AttemptEntry{
		// Placement-only skill stays "charted" (never inflated to starlit).
		{ConceptID: "arith.round.thousands", Question: "Round 4,300", Correct: true, Source: "diagnostic", Timestamp: d1},
		// Skill demonstrated independently (real carrying pairs), retained 12 days later,
		// THEN missed later: earned golden star MUST remain permanent (never extinguished).
		{ConceptID: "arith.add.carry", Question: "28 + 37 = ?", Correct: true, Source: "quiz", Timestamp: d1},
		{ConceptID: "arith.add.carry", Question: "49 + 36 = ?", Correct: true, Source: "quiz", Timestamp: d1.Add(time.Minute)},
		{ConceptID: "arith.add.carry", Question: "58 + 27 = ?", Correct: true, Source: "review", Timestamp: d3},
		{ConceptID: "arith.add.carry", Question: "67 + 19 = ?", Correct: false, Source: "review", Timestamp: d3.Add(2 * time.Hour)},
		// Same-question retry after miss must NOT award The Comeback.
		{ConceptID: "arith.sub.zeros", Question: "4000 - 125 = ?", Correct: false, Source: "practice", Timestamp: d2},
		{ConceptID: "arith.sub.zeros", Question: "4000 - 125 = ?", Correct: true, Source: "quiz", Timestamp: d2.Add(time.Minute)},
	}

	sky1 := projectGrade4Sky(dag, history, nil, map[string]*storage.ConceptProgress{}, now)
	stars1 := make(map[string]grade4SkyStar, len(sky1.Stars))
	for _, st := range sky1.Stars {
		stars1[st.ConceptID] = st
	}
	if stars1["arith.round.thousands"].Tier != "charted" {
		t.Fatalf("placement-only tier = %q, want charted", stars1["arith.round.thousands"].Tier)
	}
	if stars1["arith.add.carry"].Tier != "golden" {
		t.Fatalf("retained then missed tier = %q, want permanent golden", stars1["arith.add.carry"].Tier)
	}
	ach1 := make(map[string]grade4SkyAchievement, len(sky1.Achievements))
	for _, a := range sky1.Achievements {
		ach1[a.ID] = a
	}
	if !ach1["first_light"].Earned || !ach1["star_keeper"].Earned || !ach1["steady_lantern"].Earned {
		t.Fatalf("expected first_light, star_keeper and steady_lantern earned: %+v", ach1)
	}
	if ach1["the_comeback"].Earned || sky1.Observatory.Fireflies {
		t.Fatalf("repeated identical question must not earn the_comeback or fireflies")
	}
	if !sky1.Observatory.Lighthouse {
		t.Fatalf("star_keeper should light the distant harbor lighthouse")
	}

	// Now solve a FRESH unseen question independently on arith.sub.zeros -> earns The Comeback + fireflies.
	history = append(history, storage.AttemptEntry{
		ConceptID: "arith.sub.zeros",
		Question:  "6000 - 248 = ?",
		Correct:   true,
		Source:    "quiz",
		Timestamp: d3.Add(3 * time.Hour),
	})
	// Light every core fraction skill to verify Fraction Navigator + Constellation Keeper + Aurora.
	for _, topic := range grade4ReviewedTopicOrder {
		if !concepts.IsGrade4Core(topic.id) || !strings.HasPrefix(topic.id, "frac.") {
			continue
		}
		history = append(history,
			storage.AttemptEntry{ConceptID: topic.id, Question: topic.id + " q1", Correct: true, Source: "quiz", Timestamp: d2},
			storage.AttemptEntry{ConceptID: topic.id, Question: topic.id + " q2", Correct: true, Source: "quiz", Timestamp: d2.Add(time.Minute)},
			storage.AttemptEntry{ConceptID: topic.id, Question: topic.id + " q3", Correct: true, Source: "quiz", Timestamp: d2.Add(2 * time.Minute)},
		)
	}
	// Also light remaining core skills in Fractions and decimals (arith.dec.*) so The Prism completes.
	for _, topic := range grade4ReviewedTopicOrder {
		if !concepts.IsGrade4Core(topic.id) || grade4StrandFor(dag, topic.id) != "Fractions and decimals" || strings.HasPrefix(topic.id, "frac.") {
			continue
		}
		history = append(history,
			storage.AttemptEntry{ConceptID: topic.id, Question: topic.id + " q1", Correct: true, Source: "quiz", Timestamp: d2},
			storage.AttemptEntry{ConceptID: topic.id, Question: topic.id + " q2", Correct: true, Source: "quiz", Timestamp: d2.Add(time.Minute)},
			storage.AttemptEntry{ConceptID: topic.id, Question: topic.id + " q3", Correct: true, Source: "quiz", Timestamp: d2.Add(2 * time.Minute)},
		)
	}

	sky2 := projectGrade4Sky(dag, history, nil, map[string]*storage.ConceptProgress{}, now)
	ach2 := make(map[string]grade4SkyAchievement, len(sky2.Achievements))
	for _, a := range sky2.Achievements {
		ach2[a.ID] = a
	}
	if !ach2["the_comeback"].Earned || !sky2.Observatory.Fireflies {
		t.Fatalf("fresh post-miss independent solve should earn the_comeback and fireflies")
	}
	if !ach2["fraction_navigator"].Earned {
		t.Fatalf("all core frac.* skills lit should earn fraction_navigator")
	}
	if !ach2["constellation_keeper"].Earned || ach2["constellation_keeper"].EarnedAt == "" || !sky2.Observatory.Aurora {
		t.Fatalf("completed Prism constellation should earn constellation_keeper with date and aurora: %+v", ach2["constellation_keeper"])
	}
	if !sky2.Observatory.TelescopeGleam {
		t.Fatalf("5+ lit stars should enable telescope_gleam")
	}
}

func TestGrade4SkyHonestTiersAndUppercaseMasteryStatus(t *testing.T) {
	h, _ := durableFixture(t, true)
	dag := h.app.eng.GetDAG()
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.Local)
	d1 := now.Add(-14 * 24 * time.Hour)
	d2 := now.Add(-4 * 24 * time.Hour)

	// Verify real uppercase mastery.Status* rows (MASTERED / LEARNING / UNSEEN)
	// and anti-inflation rules for repeated stems and non-review late quizzes.
	progress := map[string]*storage.ConceptProgress{
		// Placement-seeded MASTERED row with zero attempts stays "charted", never "unlit" or "starlit".
		"arith.place.thousands": {
			ConceptID: "arith.place.thousands",
			Status:    string(mastery.StatusMastered),
			Attempts:  0,
		},
		// UNSEEN row with zero attempts stays "unlit" and locked when prerequisites are unmet.
		"geo.basic.angles": {
			ConceptID: "geo.basic.angles",
			Status:    string(mastery.StatusUnseen),
			Attempts:  0,
		},
		// LEARNING row with zero attempts counts as active -> "charted".
		"arith.add.four_digit": {
			ConceptID: "arith.add.four_digit",
			Status:    string(mastery.StatusLearning),
			Attempts:  0,
		},
	}
	// Mark all prerequisites of arith.round.thousands as MASTERED (uppercase) to test unlocking.
	if node := dag.Concept("arith.round.thousands"); node != nil {
		for _, pre := range node.Prerequisites {
			progress[pre] = &storage.ConceptProgress{
				ConceptID: pre,
				Status:    string(mastery.StatusMastered),
				Attempts:  0,
			}
		}
	}

	history := []storage.AttemptEntry{
		// Two identical quiz questions must NOT earn starlit (only 1 distinct stem).
		{ConceptID: "arith.sub.zeros", Question: "5000 - 245 = ?", Correct: true, Source: "quiz", Timestamp: d1},
		{ConceptID: "arith.sub.zeros", Question: "5000 - 245 = ?", Correct: true, Source: "quiz", Timestamp: d1.Add(2 * time.Minute)},
		// A later quiz (not review) 10 days later after starlit must NOT earn golden or star_keeper.
		{ConceptID: "arith.add.carry", Question: "28 + 37 = ?", Correct: true, Source: "quiz", Timestamp: d1},
		{ConceptID: "arith.add.carry", Question: "49 + 36 = ?", Correct: true, Source: "quiz", Timestamp: d1.Add(time.Minute)},
		{ConceptID: "arith.add.carry", Question: "58 + 27 = ?", Correct: true, Source: "quiz", Timestamp: d2},
	}

	sky := projectGrade4Sky(dag, history, nil, progress, now)
	stars := make(map[string]grade4SkyStar, len(sky.Stars))
	for _, st := range sky.Stars {
		stars[st.ConceptID] = st
	}
	if stars["arith.place.thousands"].Tier != "charted" {
		t.Fatalf("placement-seeded MASTERED tier = %q, want charted", stars["arith.place.thousands"].Tier)
	}
	if stars["geo.basic.angles"].Tier != "unlit" || stars["geo.basic.angles"].Unlocked {
		t.Fatalf("UNSEEN zero-attempt skill should stay unlit and locked: %+v", stars["geo.basic.angles"])
	}
	if stars["arith.add.four_digit"].Tier != "charted" {
		t.Fatalf("LEARNING status tier = %q, want charted", stars["arith.add.four_digit"].Tier)
	}
	if !stars["arith.round.thousands"].Unlocked {
		t.Fatalf("uppercase MASTERED prerequisites must unlock arith.round.thousands: %+v", stars["arith.round.thousands"])
	}
	if stars["arith.sub.zeros"].Tier != "charted" {
		t.Fatalf("repeated identical quiz stem must stay charted, got %q", stars["arith.sub.zeros"].Tier)
	}
	if stars["arith.add.carry"].Tier != "starlit" {
		t.Fatalf("late quiz (non-review) must stay starlit, not golden: %+v", stars["arith.add.carry"])
	}
	for _, a := range sky.Achievements {
		if a.ID == "star_keeper" && a.Earned {
			t.Fatalf("late quiz (non-review) must not earn star_keeper: %+v", a)
		}
	}
}

func TestGrade4SkyRetentionParityWithParent(t *testing.T) {
	h, _ := durableFixture(t, true)
	dag := h.app.eng.GetDAG()
	now := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)

	parentStatus := func(cid string, rows []storage.AttemptEntry) string {
		for _, row := range grade4TopicCoverage(rows, now) {
			if row.ConceptID == cid {
				return row.Status
			}
		}
		return ""
	}
	skyFor := func(rows []storage.AttemptEntry) (map[string]grade4SkyStar, map[string]grade4SkyAchievement) {
		sky := projectGrade4Sky(dag, rows, nil, map[string]*storage.ConceptProgress{}, now)
		stars := make(map[string]grade4SkyStar, len(sky.Stars))
		for _, st := range sky.Stars {
			stars[st.ConceptID] = st
		}
		ach := make(map[string]grade4SkyAchievement, len(sky.Achievements))
		for _, a := range sky.Achievements {
			ach[a.ID] = a
		}
		return stars, ach
	}

	// Case 1 (REVIEW.md Return 1 exact repro): quiz day -10 correct, review day -6 MISSED,
	// fresh review day -1 correct. Parent is mixed; Sky must NOT award golden or star_keeper.
	histMiss := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2746? (enter a number)", Correct: true, Source: "quiz", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ID: 2, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2747? (enter a number)", Correct: false, Source: "review", Timestamp: now.Add(-6 * 24 * time.Hour)},
		{ID: 3, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2748? (enter a number)", Correct: true, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
	}
	if ps := parentStatus("arith.add.four_digit", histMiss); ps != "mixed" {
		t.Fatalf("case 1 parent status = %q, want mixed", ps)
	}
	stars1, ach1 := skyFor(histMiss)
	if stars1["arith.add.four_digit"].Tier != "charted" || ach1["star_keeper"].Earned {
		t.Fatalf("case 1 intervening miss must not earn starlit/golden/star_keeper: star=%+v keeper=%+v", stars1["arith.add.four_digit"], ach1["star_keeper"])
	}

	// Case 2 (Clean control): remove the miss -> parent retained, Sky golden + star_keeper.
	histClean := []storage.AttemptEntry{histMiss[0], histMiss[2]}
	if ps := parentStatus("arith.add.four_digit", histClean); ps != "retained" {
		t.Fatalf("case 2 clean control parent status = %q, want retained", ps)
	}
	stars2, ach2 := skyFor(histClean)
	if stars2["arith.add.four_digit"].Tier != "golden" || !ach2["star_keeper"].Earned {
		t.Fatalf("case 2 clean control must earn golden + star_keeper: star=%+v keeper=%+v", stars2["arith.add.four_digit"], ach2["star_keeper"])
	}

	// Case 3 (Preserves genuinely earned past gold through a later slip):
	histCleanThenSlip := append(append([]storage.AttemptEntry{}, histClean...), storage.AttemptEntry{
		ID: 4, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2749? (enter a number)", Correct: false, Source: "review", Timestamp: now.Add(-2 * time.Hour),
	})
	if ps := parentStatus("arith.add.four_digit", histCleanThenSlip); ps != "needs_check" {
		t.Fatalf("case 3 later slip parent status = %q, want needs_check", ps)
	}
	stars3, ach3 := skyFor(histCleanThenSlip)
	if stars3["arith.add.four_digit"].Tier != "golden" || !ach3["star_keeper"].Earned {
		t.Fatalf("case 3 genuinely earned past gold must stay permanent: star=%+v keeper=%+v", stars3["arith.add.four_digit"], ach3["star_keeper"])
	}

	// Case 4 (Practiced first stem 12 days ago before quiz/review, no miss):
	// Parent is limited; Sky must NOT award golden or starlit.
	histPracticedFirst := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2746? (enter a number)", Correct: true, Source: "practice", Timestamp: now.Add(-12 * 24 * time.Hour)},
		{ID: 2, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2746? (enter a number)", Correct: true, Source: "quiz", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ID: 3, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2748? (enter a number)", Correct: true, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
	}
	if ps := parentStatus("arith.add.four_digit", histPracticedFirst); ps != "limited" {
		t.Fatalf("case 4 practiced-first parent status = %q, want limited", ps)
	}
	stars4, ach4 := skyFor(histPracticedFirst)
	if stars4["arith.add.four_digit"].Tier != "charted" || ach4["star_keeper"].Earned {
		t.Fatalf("case 4 practiced-first stem must not earn golden/starlit: star=%+v keeper=%+v", stars4["arith.add.four_digit"], ach4["star_keeper"])
	}

	// Case 5 (Two binary checks 10 days apart): parent limited; Sky must NOT award golden/starlit.
	// Adding a 3rd fresh binary review reaches retained in both parent and Sky.
	histTwoBinary := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.factor.even_odd", Question: "Is 44 even or odd?\n\nA) Even\n\nB) Odd", Correct: true, Source: "quiz", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ID: 2, ConceptID: "arith.factor.even_odd", Question: "Is 57 even or odd?\n\nA) Even\n\nB) Odd", Correct: true, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
	}
	if ps := parentStatus("arith.factor.even_odd", histTwoBinary); ps != "limited" {
		t.Fatalf("case 5 two-binary parent status = %q, want limited", ps)
	}
	stars5, ach5 := skyFor(histTwoBinary)
	if stars5["arith.factor.even_odd"].Tier != "charted" || ach5["star_keeper"].Earned {
		t.Fatalf("case 5 two binary checks must not earn golden/starlit: star=%+v keeper=%+v", stars5["arith.factor.even_odd"], ach5["star_keeper"])
	}
	histThreeBinary := append(append([]storage.AttemptEntry{}, histTwoBinary...), storage.AttemptEntry{
		ID: 3, ConceptID: "arith.factor.even_odd", Question: "Is 68 even or odd?\n\nA) Even\n\nB) Odd", Correct: true, Source: "review", Timestamp: now.Add(-2 * time.Hour),
	})
	if ps := parentStatus("arith.factor.even_odd", histThreeBinary); ps != "retained" {
		t.Fatalf("case 5b three-binary parent status = %q, want retained", ps)
	}
	stars5b, ach5b := skyFor(histThreeBinary)
	if stars5b["arith.factor.even_odd"].Tier != "golden" || !ach5b["star_keeper"].Earned {
		t.Fatalf("case 5b three fresh binary checks across >=7d should earn golden + star_keeper: star=%+v keeper=%+v", stars5b["arith.factor.even_odd"], ach5b["star_keeper"])
	}

	// Case 6 (Non-qualifying carry review after late quiz must NOT promote starlit -> golden):
	histNonCarryRev := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.add.carry", Question: "28 + 37 = ?", Correct: true, Source: "quiz", Timestamp: now.Add(-11 * 24 * time.Hour)},
		{ID: 2, ConceptID: "arith.add.carry", Question: "49 + 36 = ?", Correct: true, Source: "quiz", Timestamp: now.Add(-24 * time.Hour)},
		{ID: 3, ConceptID: "arith.add.carry", Question: "1200 + 2300 = ?", Correct: true, Source: "review", Timestamp: now.Add(-2 * time.Hour)},
	}
	stars6, ach6 := skyFor(histNonCarryRev)
	if stars6["arith.add.carry"].Tier != "starlit" || ach6["star_keeper"].Earned {
		t.Fatalf("case 6 non-carrying review must stay starlit without star_keeper: star=%+v keeper=%+v", stars6["arith.add.carry"], ach6["star_keeper"])
	}

	// Case 7 (Repeated review stem after late quiz must NOT promote starlit -> golden):
	histRepeatRev := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2746? (enter a number)", Correct: true, Source: "quiz", Timestamp: now.Add(-11 * 24 * time.Hour)},
		{ID: 2, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2748? (enter a number)", Correct: true, Source: "quiz", Timestamp: now.Add(-24 * time.Hour)},
		{ID: 3, ConceptID: "arith.add.four_digit", Question: "What is 1278 + 2746? (enter a number)", Correct: true, Source: "review", Timestamp: now.Add(-23 * time.Hour)},
	}
	stars7, ach7 := skyFor(histRepeatRev)
	if stars7["arith.add.four_digit"].Tier != "starlit" || ach7["star_keeper"].Earned {
		t.Fatalf("case 7 repeated review stem must stay starlit without star_keeper: star=%+v keeper=%+v", stars7["arith.add.four_digit"], ach7["star_keeper"])
	}

	// Case 8 (Non-crossing arith.sub.zeros review must NOT promote starlit -> golden):
	histNonCrossSub := []storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.sub.zeros", Question: "What is 208,600 minus 169,258? (enter a number)", Correct: true, Source: "quiz", Timestamp: now.Add(-11 * 24 * time.Hour)},
		{ID: 2, ConceptID: "arith.sub.zeros", Question: "What is 502,400 minus 168,736? (enter a number)", Correct: true, Source: "quiz", Timestamp: now.Add(-24 * time.Hour)},
		{ID: 3, ConceptID: "arith.sub.zeros", Question: "What is 205,200 minus 130,530? (enter a number)", Correct: true, Source: "review", Timestamp: now.Add(-2 * time.Hour)},
	}
	stars8, ach8 := skyFor(histNonCrossSub)
	if stars8["arith.sub.zeros"].Tier != "starlit" || ach8["star_keeper"].Earned {
		t.Fatalf("case 8 non-crossing subtraction review must stay starlit without star_keeper: star=%+v keeper=%+v", stars8["arith.sub.zeros"], ach8["star_keeper"])
	}

	// Case 9 (Lantern arith.mult.double parity): intervening miss blocks premature gold;
	// clean delayed review earns permanent gold preserved through a later slip.
	var reasonPrompt, appPrompt string
	for _, f := range quiz.LanternForms {
		if f.Dimension == quiz.Reasoning && reasonPrompt == "" {
			reasonPrompt = f.Prompt()
		}
		if f.Dimension == quiz.Application && appPrompt == "" {
			appPrompt = f.Prompt()
		}
	}
	if reasonPrompt == "" || appPrompt == "" {
		t.Fatalf("missing Lantern reasoning/application forms")
	}
	histLanternBase := []storage.AttemptEntry{
		{ID: 1, SessionID: "q-1", ConceptID: productConcept, Question: "6 × 24 = ?", Correct: true, Source: "quiz", Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ID: 2, SessionID: "q-1", ConceptID: productConcept, Question: reasonPrompt, Correct: true, Source: "quiz", Timestamp: now.Add(-10*24*time.Hour + time.Minute)},
		{ID: 3, SessionID: "q-1", ConceptID: productConcept, Question: appPrompt, Correct: true, Source: "quiz", Timestamp: now.Add(-10*24*time.Hour + 2*time.Minute)},
	}
	seenLanternMiss := []lanternExposure{
		{ReviewSession: "r-1", Question: "7 × 26 = ?"},
		{ReviewSession: "r-2", Question: "8 × 29 = ?"},
	}
	histLanternMiss := append(append([]storage.AttemptEntry{}, histLanternBase...),
		storage.AttemptEntry{ID: 4, SessionID: "r-1", ConceptID: productConcept, Question: "7 × 26 = ?", Correct: false, Source: "review", Timestamp: now.Add(-5 * 24 * time.Hour)},
		storage.AttemptEntry{ID: 5, SessionID: "r-2", ConceptID: productConcept, Question: "8 × 29 = ?", Correct: true, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
	)
	if got := summarizeLantern(histLanternMiss, seenLanternMiss, now).Retention.State; got != "waiting" {
		t.Fatalf("case 9a Lantern parent retention after intervening miss = %q, want waiting", got)
	}
	sky9a := projectGrade4Sky(dag, histLanternMiss, seenLanternMiss, map[string]*storage.ConceptProgress{}, now)
	var star9a grade4SkyStar
	var keeper9a grade4SkyAchievement
	for _, st := range sky9a.Stars {
		if st.ConceptID == productConcept {
			star9a = st
		}
	}
	for _, a := range sky9a.Achievements {
		if a.ID == "star_keeper" {
			keeper9a = a
		}
	}
	if star9a.Tier != "starlit" || keeper9a.Earned {
		t.Fatalf("case 9a Lantern intervening miss must stay starlit without gold: star=%+v keeper=%+v", star9a, keeper9a)
	}

	seenLanternClean := []lanternExposure{
		{ReviewSession: "r-2", Question: "8 × 29 = ?"},
		{ReviewSession: "r-3", Question: "9 × 27 = ?"},
	}
	histLanternCleanThenSlip := append(append([]storage.AttemptEntry{}, histLanternBase...),
		storage.AttemptEntry{ID: 4, SessionID: "r-2", ConceptID: productConcept, Question: "8 × 29 = ?", Correct: true, Source: "review", Timestamp: now.Add(-24 * time.Hour)},
		storage.AttemptEntry{ID: 5, SessionID: "r-3", ConceptID: productConcept, Question: "9 × 27 = ?", Correct: false, Source: "review", Timestamp: now.Add(-2 * time.Hour)},
	)
	if got := summarizeLantern(histLanternCleanThenSlip, seenLanternClean, now).Retention.State; got != "needs_check" {
		t.Fatalf("case 9b Lantern parent retention after later slip = %q, want needs_check", got)
	}
	sky9b := projectGrade4Sky(dag, histLanternCleanThenSlip, seenLanternClean, map[string]*storage.ConceptProgress{}, now)
	var star9b grade4SkyStar
	var keeper9b grade4SkyAchievement
	for _, st := range sky9b.Stars {
		if st.ConceptID == productConcept {
			star9b = st
		}
	}
	for _, a := range sky9b.Achievements {
		if a.ID == "star_keeper" {
			keeper9b = a
		}
	}
	if star9b.Tier != "golden" || !keeper9b.Earned {
		t.Fatalf("case 9b Lantern genuinely earned gold must stay permanent through later slip: star=%+v keeper=%+v", star9b, keeper9b)
	}
}

func TestGrade4SkyChartedReasonDistinction(t *testing.T) {
	h, _ := durableFixture(t, true)
	dag := h.app.eng.GetDAG()
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, time.Local)
	d1 := now.Add(-2 * time.Hour)

	history := []storage.AttemptEntry{
		{ConceptID: "arith.round.hundreds", Question: "Round 450", Correct: false, Source: "diagnostic", Timestamp: d1},
		{ConceptID: "arith.round.hundreds", Question: "Round 450", Correct: true, Source: "diagnostic", Timestamp: d1.Add(time.Minute)},
		// Placement missed (0/2) -> charted with placed_missed.
		{ConceptID: "arith.sub.zeros", Question: "4000 - 125 = ?", Correct: false, Source: "diagnostic", Timestamp: d1},
		{ConceptID: "arith.sub.zeros", Question: "5000 - 248 = ?", Correct: false, Source: "diagnostic", Timestamp: d1.Add(time.Minute)},
		// Placement passed (2/2) -> charted with placed_clear.
		{ConceptID: "arith.round.thousands", Question: "Round 4,300", Correct: true, Source: "diagnostic", Timestamp: d1},
		{ConceptID: "arith.round.thousands", Question: "Round 7,800", Correct: true, Source: "diagnostic", Timestamp: d1.Add(time.Minute)},
		// Practice started -> charted with practiced.
		{ConceptID: "arith.sub.borrow", Question: "42 - 17 = ?", Correct: true, Source: "practice", Timestamp: d1},
		// Starlit -> charted_reason omitted.
		{ConceptID: "arith.add.carry", Question: "28 + 37 = ?", Correct: true, Source: "quiz", Timestamp: d1},
		{ConceptID: "arith.add.carry", Question: "49 + 36 = ?", Correct: true, Source: "quiz", Timestamp: d1.Add(time.Minute)},
	}

	sky := projectGrade4Sky(dag, history, nil, map[string]*storage.ConceptProgress{}, now)
	byID := make(map[string]grade4SkyStar, len(sky.Stars))
	for _, st := range sky.Stars {
		byID[st.ConceptID] = st
	}
	if star := byID["arith.round.hundreds"]; star.Tier != "charted" || star.ChartedReason != "placed_mixed" {
		t.Errorf("miss plus success: %+v", star)
	}
	if byID["arith.sub.zeros"].Tier != "charted" || byID["arith.sub.zeros"].ChartedReason != "placed_missed" {
		t.Fatalf("missed placement star = %+v, want charted/placed_missed", byID["arith.sub.zeros"])
	}
	if byID["arith.round.thousands"].Tier != "charted" || byID["arith.round.thousands"].ChartedReason != "placed_clear" {
		t.Fatalf("passed placement star = %+v, want charted/placed_clear", byID["arith.round.thousands"])
	}
	if byID["arith.sub.borrow"].Tier != "charted" || byID["arith.sub.borrow"].ChartedReason != "practiced" {
		t.Fatalf("practiced star = %+v, want charted/practiced", byID["arith.sub.borrow"])
	}
	if byID["arith.add.carry"].Tier != "starlit" || byID["arith.add.carry"].ChartedReason != "" {
		t.Fatalf("starlit star must omit charted_reason: %+v", byID["arith.add.carry"])
	}
	if byID["geo.basic.angles"].Tier != "unlit" || byID["geo.basic.angles"].ChartedReason != "" {
		t.Fatalf("unlit star must omit charted_reason: %+v", byID["geo.basic.angles"])
	}
}
