package server

import (
	"encoding/json"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"net/http"
	"testing"
)

func nextForLantern(t *testing.T, mux *http.ServeMux, token string) scheduler.RecommendationResponse {
	t.Helper()
	w := authedGet(t, mux, "/api/next", token)
	var resp scheduler.RecommendationResponse
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &resp) != nil || resp.Primary == nil {
		t.Fatalf("next: %d %s", w.Code, w.Body)
	}
	return resp
}

func TestGrade4LanternNextWithoutRepeat(t *testing.T) {
	s, mux, tok, id := productFixture(t, "1")
	seedLanternFacts(t, s, id)
	seedTens(t, s, id, "120")
	if err := s.eng.RecordQuizCompletion(id); err != nil {
		t.Fatal(err)
	}
	if err := s.repo.SetDiagnosticCompleted(id); err != nil {
		t.Fatal(err)
	}
	before := captureGrade4Storage(t, s, id)
	_, p, _ := openLanternMode(t, mux, tok, "1")
	for _, c := range [][2]string{{"amber", "24"}, {"total", "144"}, {"independent", "156"}} {
		if p.Step != c[0] {
			t.Fatal(p)
		}
		if r := nextForLantern(t, mux, tok); r.Primary.ConceptID != productID {
			t.Fatalf("unfinished lesson lost its place: %+v", r.Primary)
		}
		p = decodeLanternResp(t, quizPost(t, mux, "/api/study/lantern", `{"step":"`+c[0]+`","answer":"`+c[1]+`"}`, tok))
	}
	if p.Step != "done" {
		t.Fatal(p)
	}
	for i := 0; i < 2; i++ {
		rec := nextForLantern(t, mux, tok)
		if rec.Primary.Action.Href != "/graph" || rec.Primary.Badge != "Practice complete for now" {
			t.Fatalf("finished practice repeated or overstated: %+v", rec.Primary)
		}
		_, p, _ = openLanternMode(t, mux, tok, "1")
		if p.Step != "done" {
			t.Fatal(p)
		}
	}
	assertGrade4StorageUnchanged(t, s, id, before)
	// A later quiz provides the missing facts. Do not exclude a newly eligible wall.
	if available, _, err := s.lanternPracticeAvailable(id, s.eng.RecommendNext); err != nil || available {
		t.Fatalf("completed round offered as new practice: available=%v, err=%v", available, err)
	}
	seedCombineSum(t, s, id, 130, 124)
	if available, _, err := s.lanternPracticeAvailable(id, s.eng.RecommendNext); err != nil || !available {
		t.Fatalf("newly available practice still on hold: available=%v, err=%v", available, err)
	}
	if r := nextForLantern(t, mux, tok); r.Primary.ConceptID != productID {
		t.Fatalf("fresh practice skipped: %+v", r.Primary)
	}
	_, p, _ = openLanternMode(t, mux, tok, "1")
	if p.Step != "context" {
		t.Fatalf("fresh practice: %+v", p)
	}
}

func TestGrade4NextKeepsEligibleMixedCheck(t *testing.T) {
	h, reopen := durableFixture(t, true)
	who := h.profile(t, true)
	seedMixedHistory(t, h.app, who.ID)
	before := captureGrade4Storage(t, h.app, who.ID)
	for i := 0; i < 2; i++ {
		decision, err := h.app.eng.RecommendNext(who.ID, nil)
		if err != nil || decision.Primary == nil {
			t.Fatal("missing native choice", err)
		}
		view := nextForLantern(t, h.mux, who.Token)
		t.Logf("native %s %s, family %s %s", decision.Primary.Kind, decision.Primary.Action.Href, view.Primary.Kind, view.Primary.Action.Href)
		if decision.Primary.Kind != scheduler.KindMasteryCheck || decision.Primary.Action != view.Primary.Action {
			t.Errorf("the original recommendation must reach Home")
		}
		for _, alternative := range view.Alternatives {
			if alternative.ConceptID == productConcept {
				t.Error("completed practice resurfaced as an alternative")
			}
		}
		assertGrade4StorageUnchanged(t, h.app, who.ID, before)
		h = reopen()
	}
}
