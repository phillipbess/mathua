package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/diagnostic"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/planning"
	"github.com/chuma-beep/mathua/internal/storage"
)

type g4PlacementTrace struct {
	probes         int
	probeOrder     []string
	probedConcepts map[string]bool
	firstNextCID   string
	firstNextKind  string
	firstFiveCIDs  []string
	unnecessary    int
}

func openAccelFixture(t *testing.T) (*restartHost, func() *restartHost) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "accel.db")
	cur := openUnthrottledRestartHost(t, dbPath)
	t.Cleanup(func() {
		if cur != nil && cur.db != nil {
			_ = cur.db.Close()
		}
	})
	return cur, func() *restartHost {
		if cur != nil && cur.db != nil {
			_ = cur.db.Close()
		}
		cur = openUnthrottledRestartHost(t, dbPath)
		return cur
	}
}

func collectAccelRecommendations(t *testing.T, h *restartHost, who restartIdentity, trace *g4PlacementTrace) {
	t.Helper()
	nextMap := auditDecodeMap(t, familyRequest(t, h, who, http.MethodGet, "/api/next", "", http.StatusOK))
	if prim, _ := nextMap["primary"].(map[string]any); prim != nil {
		trace.firstNextCID, _ = prim["conceptId"].(string)
		trace.firstNextKind, _ = prim["kind"].(string)
		if trace.firstNextCID != "" {
			trace.firstFiveCIDs = append(trace.firstFiveCIDs, trace.firstNextCID)
		}
	}
	if alts, _ := nextMap["alternatives"].([]any); len(alts) > 0 {
		for _, rawAlt := range alts {
			if am, ok := rawAlt.(map[string]any); ok {
				if id, _ := am["conceptId"].(string); id != "" && len(trace.firstFiveCIDs) < 5 {
					trace.firstFiveCIDs = append(trace.firstFiveCIDs, id)
				}
			}
		}
	}
	for _, recCID := range trace.firstFiveCIDs {
		if concepts.IsGrade4Core(recCID) {
			break
		}
		trace.unnecessary++
	}
}

func runGrade4AccelPlacement(
	t *testing.T,
	h *restartHost,
	restart func() *restartHost,
	who restartIdentity,
	restartAfter int,
	policy func(cid, q string, idx int) (correct bool, elapsed float64),
) (*restartHost, g4PlacementTrace) {
	t.Helper()
	const goalsBody = `{"concept_ids":["arith.mult.double","arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`
	raw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic", goalsBody, http.StatusOK)
	var cur struct {
		SessionID string `json:"session_id"`
		ConceptID string `json:"concept_id"`
		Question  string `json:"question"`
		WorkID    string `json:"work_id"`
		Done      bool   `json:"done"`
	}
	if err := json.Unmarshal([]byte(raw), &cur); err != nil {
		t.Fatalf("decode start: %v (%s)", err, raw)
	}
	trace := g4PlacementTrace{probedConcepts: map[string]bool{}}
	sid := cur.SessionID
	for !cur.Done && cur.ConceptID != "" && trace.probes < 25 {
		trace.probes++
		trace.probeOrder = append(trace.probeOrder, cur.ConceptID)
		trace.probedConcepts[cur.ConceptID] = true
		wantRight, elapsed := policy(cur.ConceptID, cur.Question, trace.probes)
		if elapsed <= 0 {
			elapsed = 4.0
		}
		ans := "999999"
		if wantRight {
			solved, ok := vc2x2PureSolve(cur.ConceptID, cur.Question)
			if !ok {
				t.Fatalf("vc2x2PureSolve failed on %s: %q", cur.ConceptID, cur.Question)
			}
			ans = solved
		}
		payload, _ := json.Marshal(map[string]any{
			"session_id": sid, "concept_id": cur.ConceptID, "answer": ans,
			"elapsed": elapsed, "work_id": cur.WorkID,
		})
		ansRaw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic/answer", string(payload), http.StatusOK)
		cur = struct {
			SessionID string `json:"session_id"`
			ConceptID string `json:"concept_id"`
			Question  string `json:"question"`
			WorkID    string `json:"work_id"`
			Done      bool   `json:"done"`
		}{SessionID: sid}
		if err := json.Unmarshal([]byte(ansRaw), &cur); err != nil {
			t.Fatalf("decode answer: %v (%s)", err, ansRaw)
		}
		if restartAfter > 0 && trace.probes == restartAfter && !cur.Done && restart != nil {
			h = restart()
			resRaw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic/resume",
				fmt.Sprintf(`{"session_id":%q}`, sid), http.StatusOK)
			if err := json.Unmarshal([]byte(resRaw), &cur); err != nil {
				t.Fatalf("decode resume: %v (%s)", err, resRaw)
			}
		}
	}
	if !cur.Done {
		t.Fatalf("placement did not finish within 25 probes: %v", trace.probeOrder)
	}
	familyRequest(t, h, who, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, sid), http.StatusOK)
	collectAccelRecommendations(t, h, who, &trace)
	return h, trace
}

func checkAdvancedAccelProfile(t *testing.T) {
	h, restart := openAccelFixture(t)
	tok, id := quizGuest(t, h.mux)
	who := restartIdentity{ID: id, Token: tok}
	h, tr := runGrade4AccelPlacement(t, h, restart, who, 9, func(_, _ string, _ int) (bool, float64) {
		return true, 4.0
	})
	if tr.probes <= 8 || tr.probes > 12 {
		t.Fatalf("advanced learner should explore upper Grade 4 anchors within 12-probe compact budget, got %d probes: %v",
			tr.probes, tr.probeOrder)
	}
	upperAnchors := []string{"arith.div.remainder", "arith.mult.area_model", "frac.add.same", "geo.basic.angles"}
	for _, cid := range upperAnchors {
		if !tr.probedConcepts[cid] {
			t.Fatalf("expected advanced placement to probe %s: %v", cid, tr.probeOrder)
		}
	}
	if tr.firstNextCID == "" || !concepts.IsGrade4Core(tr.firstNextCID) || tr.unnecessary != 0 {
		t.Fatalf("advanced learner must start on core Grade 4 with zero foundational detours, got %q (%v)",
			tr.firstNextCID, tr.firstFiveCIDs)
	}
	prog, err := h.app.repo.GetAllProgress(who.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, cid := range upperAnchors {
		p := prog[cid]
		if p == nil || !p.PlacementSeeded || p.Status != string(mastery.StatusPracticing) || p.NextReviewDue == nil {
			t.Fatalf("expanded upper core anchor %s must schedule delayed confirmation review, got %+v", cid, p)
		}
	}
	for _, inferred := range []string{"arith.div.basic", "arith.div.concept", "arith.add.double"} {
		p := prog[inferred]
		if p == nil || !p.PlacementSeeded || !p.IsProvisional || p.Status == string(mastery.StatusMastered) {
			t.Fatalf("inferred ancestor %s must be provisional non-mastered PRACTICING, got %+v", inferred, p)
		}
	}
	stars, _ := auditSkyMaps(t, h, who)
	for cid, p := range prog {
		if p != nil && p.PlacementSeeded && p.Attempts == 0 && stars[cid].Tier != "charted" {
			t.Fatalf("placement-seeded %s must stay charted on Sky, got %+v", cid, stars[cid])
		}
	}
}

func checkUnevenAccelProfile(t *testing.T) {
	h, restart := openAccelFixture(t)
	tok, id := quizGuest(t, h.mux)
	who := restartIdentity{ID: id, Token: tok}
	_, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(cid, _ string, _ int) (bool, float64) {
		if len(cid) >= 5 && cid[:5] == "frac." {
			return false, 5.0
		}
		return true, 4.0
	})
	if !tr.probedConcepts["arith.div.remainder"] && !tr.probedConcepts["arith.mult.area_model"] {
		t.Fatalf("uneven learner with fluent arithmetic should still probe upper arithmetic, got %v", tr.probeOrder)
	}
	if tr.probedConcepts["frac.add.same"] {
		t.Fatalf("uneven learner with weak fractions must not expand upper fraction anchors, got %v", tr.probeOrder)
	}
	if len(tr.firstNextCID) < 5 || tr.firstNextCID[:5] != "frac." {
		t.Fatalf("uneven learner with weak fractions should receive fraction instruction first, got %q (%v)",
			tr.firstNextCID, tr.firstFiveCIDs)
	}
}

func checkWeakFluencyProfile(t *testing.T) {
	for _, tc := range []struct {
		name    string
		elapsed float64
	}{
		{"mid_slow_band_2_5x_to_4x", 45.0},
		{"very_slow_over_4x", 95.0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, restart := openAccelFixture(t)
			tok, id := quizGuest(t, h.mux)
			who := restartIdentity{ID: id, Token: tok}
			h, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(cid, _ string, _ int) (bool, float64) {
				if cid == "arith.mult.double" || cid == "arith.sub.zeros" {
					return true, tc.elapsed
				}
				return true, 4.0
			})
			if tr.probedConcepts["arith.div.remainder"] || tr.probedConcepts["arith.mult.area_model"] {
				t.Fatalf("severely slow arithmetic fluency must not expand upper fluency anchors, got %v", tr.probeOrder)
			}
			prog, err := h.app.repo.GetAllProgress(who.ID)
			if err != nil {
				t.Fatal(err)
			}
			pm := prog["arith.mult.double"]
			if pm == nil || pm.Status != string(mastery.StatusLearning) || pm.WeaknessScore < 0.2 || pm.IsProvisional {
				t.Fatalf("severely slow arith.mult.double must stay non-provisional LEARNING for fluency support, got %+v", pm)
			}
			if tr.firstNextCID != "arith.mult.double" && tr.firstNextCID != "arith.sub.zeros" {
				t.Fatalf("weak-fluency learner should receive targeted fluency support first, got %q (%v)",
					tr.firstNextCID, tr.firstFiveCIDs)
			}
		})
	}
}

func checkCarelessAndStrugglingProfiles(t *testing.T) {
	t.Run("one_careless_mistake_avoids_deep_prereq_chain", func(t *testing.T) {
		h, restart := openAccelFixture(t)
		tok, id := quizGuest(t, h.mux)
		who := restartIdentity{ID: id, Token: tok}
		slipped := false
		_, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(cid, _ string, _ int) (bool, float64) {
			if cid == "arith.round.thousands" && !slipped {
				slipped = true
				return false, 4.0
			}
			return true, 4.0
		})
		for _, deepFound := range []string{"arith.add.single", "arith.sub.single", "arith.place.tens"} {
			if tr.probedConcepts[deepFound] {
				t.Fatalf("one careless slip on arith.round.thousands must not drag learner into %s: %v",
					deepFound, tr.probeOrder)
			}
		}
		if tr.firstNextCID != "arith.round.thousands" {
			t.Fatalf("one careless slip should target arith.round.thousands directly, got %q (%v)",
				tr.firstNextCID, tr.firstFiveCIDs)
		}
	})

	t.Run("struggling_multi_strand_retains_foundational_support", func(t *testing.T) {
		h, restart := openAccelFixture(t)
		tok, id := quizGuest(t, h.mux)
		who := restartIdentity{ID: id, Token: tok}
		_, tr := runGrade4AccelPlacement(t, h, restart, who, 0, func(_, _ string, _ int) (bool, float64) {
			return false, 6.0
		})
		for _, upper := range []string{"arith.div.remainder", "arith.mult.area_model", "frac.add.same", "geo.basic.angles"} {
			if tr.probedConcepts[upper] {
				t.Fatalf("struggling learner must never receive upper expansion probe %s: %v", upper, tr.probeOrder)
			}
		}
		if tr.firstNextCID == "" || concepts.IsGrade4Core(tr.firstNextCID) {
			t.Fatalf("struggling learner should start on foundational support, got %q (%v)",
				tr.firstNextCID, tr.firstFiveCIDs)
		}
	})
}

func checkRetryPreservesExpandedBeliefsAndFlagOff(t *testing.T) {
	t.Run("retry_after_expand_preserves_prior_belief", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "1")
		dag, planner := cachedGrade4Graph(t)
		reg := generator.NewRegistry()
		genall.Register(reg)
		reg.SetGrade4(true)
		diagEng := diagnostic.NewEngine(dag, reg)
		basePath, err := planner.PrerequisitesOf([]string{"arith.mult.double"})
		if err != nil {
			t.Fatal(err)
		}
		sess := diagEng.StartWithPathFocus(basePath.Concepts, []string{"arith.mult.double"})
		sess.SetMaxQuestions(20)
		_, cid, err := diagEng.NextQuestion(sess)
		if err != nil {
			t.Fatal(err)
		}
		diagEng.RecordAnswerTimed(sess, cid, false, 4.0, 10.0)
		extraPath, err := planner.PrerequisitesOf([]string{"arith.div.remainder"})
		if err != nil {
			t.Fatal(err)
		}
		sess.ExpandFocus(extraPath.Concepts, []string{"arith.div.remainder"})
		if _, _, err := diagEng.NextQuestion(sess); err != nil {
			t.Fatalf("NextQuestion after expand failed: %v", err)
		}
		if _, _, _, err := diagEng.RetryServe(sess, cid); err != nil {
			t.Fatalf("RetryServe failed: %v", err)
		}
		if b := sess.Belief("arith.div.basic"); b != 0.5 {
			t.Fatalf("RetryServe must keep expanded ancestor belief at 0.5, got %v", b)
		}
	})

	t.Run("flag_off_keeps_upstream_behavior", func(t *testing.T) {
		t.Setenv("MATHUA_GRADE4", "0")
		dag, err := concepts.LoadDir(filepath.Join("..", "..", "data", "concepts"))
		if err != nil {
			t.Fatal(err)
		}
		reg := generator.NewRegistry()
		genall.Register(reg)
		db, err := storage.NewSQLiteStore(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		srv := New(engine.New(db, dag, reg, nil, planning.New(dag)), db, auth.New(db))
		mux := http.NewServeMux()
		srv.Register(mux)
		h := &restartHost{db: db, app: srv, mux: mux}
		tok, id := quizGuest(t, h.mux)
		who := restartIdentity{ID: id, Token: tok}
		raw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic",
			`{"concept_ids":["arith.mult.double","arith.sub.zeros","arith.round.thousands","frac.ops.compare"]}`, http.StatusOK)
		var cur struct {
			SessionID string `json:"session_id"`
			ConceptID string `json:"concept_id"`
			Question  string `json:"question"`
			Done      bool   `json:"done"`
		}
		if err := json.Unmarshal([]byte(raw), &cur); err != nil {
			t.Fatal(err)
		}
		sid, probes, probed := cur.SessionID, 0, map[string]bool{}
		for !cur.Done && cur.ConceptID != "" && probes < 12 {
			probes++
			probed[cur.ConceptID] = true
			ans, ok := vc2x2PureSolve(cur.ConceptID, cur.Question)
			if !ok {
				ans = "1"
			}
			payload, _ := json.Marshal(map[string]any{
				"session_id": sid, "concept_id": cur.ConceptID, "answer": ans, "elapsed": 4.0,
			})
			ansRaw := familyRequest(t, h, who, http.MethodPost, "/api/goal/diagnostic/answer", string(payload), http.StatusOK)
			_ = json.Unmarshal([]byte(ansRaw), &cur)
		}
		if probes == 0 || probed["arith.div.remainder"] || probed["geo.basic.angles"] {
			t.Fatalf("flag-off diagnostic must not expand Grade 4 upper anchors: probes=%d probed=%v", probes, probed)
		}
	})
}

// TestGrade4PlacementAccelerationSentinel verifies all five required placement
// profiles (advanced, uneven arithmetic/fractions, strong reasoning with weak
// fluency, one careless mistake and multi-strand struggle), provisional
// integrity, mid-placement restart survival, retry belief preservation and
// flag-off parity.
func TestGrade4PlacementAccelerationSentinel(t *testing.T) {
	t.Run("advanced_reaches_grade4_challenge_with_restart", checkAdvancedAccelProfile)
	t.Run("uneven_advanced_arithmetic_weak_fractions", checkUnevenAccelProfile)
	t.Run("strong_reasoning_weak_fluency_receives_fluency_support", checkWeakFluencyProfile)
	checkCarelessAndStrugglingProfiles(t)
	checkRetryPreservesExpandedBeliefsAndFlagOff(t)
}
