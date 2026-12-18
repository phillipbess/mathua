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
	for i, q := range []string{"1200 + 2300 = ?", "1400 + 2500 = ?"} {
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
		// Skill demonstrated independently, retained 12 days later, THEN missed later:
		// earned golden star MUST remain permanent (never extinguished).
		{ConceptID: "arith.add.carry", Question: "1200 + 2300 = ?", Correct: true, Source: "quiz", Timestamp: d1},
		{ConceptID: "arith.add.carry", Question: "1400 + 2500 = ?", Correct: true, Source: "quiz", Timestamp: d1.Add(time.Minute)},
		{ConceptID: "arith.add.carry", Question: "3100 + 1800 = ?", Correct: true, Source: "review", Timestamp: d3},
		{ConceptID: "arith.add.carry", Question: "4200 + 3900 = ?", Correct: false, Source: "review", Timestamp: d3.Add(2 * time.Hour)},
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
		{ConceptID: "arith.add.carry", Question: "1200 + 2300 = ?", Correct: true, Source: "quiz", Timestamp: d1},
		{ConceptID: "arith.add.carry", Question: "1400 + 2500 = ?", Correct: true, Source: "quiz", Timestamp: d1.Add(time.Minute)},
		{ConceptID: "arith.add.carry", Question: "3100 + 1800 = ?", Correct: true, Source: "quiz", Timestamp: d2},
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
