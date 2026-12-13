package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4Batch1Lessons(t *testing.T) {
	expected := []struct {
		id       string
		mustHave string
		svgFile  string
	}{
		{"arith.add.four_digit", "4{,}175", "add-four-digit-nightfall.svg"},
		{"arith.add.single", "5 + 4 = 9", "add-single-nightfall.svg"},
		{"arith.add.double", "24 + 31 = 55", "add-double-nightfall.svg"},
		{"arith.add.carry", "27 + 36 = 63", "add-carry-nightfall.svg"},
		{"arith.add.triple", "246 + 378 = 624", "add-triple-nightfall.svg"},
		{"arith.mult.concept", `3 \times 8 = 24`, "mult-concept-nightfall.svg"},
		{"arith.mult.2_5_10", `10 \times 2 = 20`, "mult-2-5-10-nightfall.svg"},
		{"arith.mult.tables", `3 \times 4 = 12`, "mult-tables-nightfall.svg"},
	}

	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	for _, tc := range expected {
		t.Run("enabled/"+tc.id, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.id+"/kp", nil)
			rec := httptest.NewRecorder()
			h.mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			var body struct {
				ConceptID        string           `json:"concept_id"`
				KPs              []grade4LessonKP `json:"kps"`
				Diagram          string           `json:"diagram"`
				DiagramAlt       string           `json:"diagram_alt"`
				DiagramMaxHeight int              `json:"diagram_max_height"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.ConceptID != tc.id || len(body.KPs) == 0 {
				t.Fatalf("missing KPs for %s: %+v", tc.id, body)
			}
			wantDiag := "/diagrams/arithmetic/" + tc.svgFile
			if body.Diagram != wantDiag || body.DiagramAlt == "" || body.DiagramMaxHeight < 200 {
				t.Fatalf("unexpected diagram metadata: %+v", body)
			}
			joined := body.DiagramAlt
			for _, kp := range body.KPs {
				joined += "\n" + kp.Label + "\n" + kp.WorkedExample + "\n" + strings.Join(kp.Subgoals, "\n")
				checkLearnerCopy(t, kp.Label, kp.WorkedExample)
			}
			if tc.id == "arith.add.single" {
				if !strings.Contains(joined, "Start with the larger number") || !strings.Contains(joined, "Count on by the other number") || strings.Contains(strings.ToLower(joined), "second number") {
					t.Fatalf("arith.add.single subgoals must work for either addend order: %q", joined)
				}
			}
			if !strings.Contains(joined, tc.mustHave) {
				t.Fatalf("expected %q in lesson %s, got %q", tc.mustHave, tc.id, joined)
			}
			for _, banned := range []string{"fraction or a sine", "part-time", "Figure 1.11", "pennies"} {
				if strings.Contains(strings.ToLower(joined), strings.ToLower(banned)) {
					t.Fatalf("lesson %s still contains legacy boilerplate %q", tc.id, banned)
				}
			}
			svgPath := filepath.Join("..", "..", "web", "next-app", "public", filepath.FromSlash(strings.TrimPrefix(body.Diagram, "/")))
			raw, err := os.ReadFile(svgPath)
			if err != nil {
				t.Fatalf("missing SVG %s: %v", svgPath, err)
			}
			svg := string(raw)
			if !strings.Contains(svg, "<title>") || !strings.Contains(svg, "<desc>") {
				t.Fatalf("SVG %s missing <title> or <desc>", svgPath)
			}
			if strings.Contains(strings.ToLower(svg), "<script") || strings.Contains(strings.ToLower(svg), "<foreignobject") {
				t.Fatalf("SVG %s contains unsafe element", svgPath)
			}
		})
	}

	// Flag-off must serve the original upstream lessons without Nightfall overrides.
	ll, err := lessons.Load(filepath.Join("..", "..", "data", "lessons"))
	if err != nil {
		t.Fatal(err)
	}
	off := openHostWithLessons(t, filepath.Join(t.TempDir(), "off.db"), false, ll)
	defer off.db.Close()
	off.app.grade4 = false
	for _, id := range []string{"arith.add.four_digit", "arith.mult.tables"} {
		t.Run("disabled/"+id, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+id+"/kp", nil)
			rec := httptest.NewRecorder()
			off.mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d", rec.Code)
			}
			if strings.Contains(rec.Body.String(), "-nightfall.svg") {
				t.Fatalf("flag-off returned nightfall diagram for %s: %s", id, rec.Body.String())
			}
		})
	}
}

func TestGrade4TopicCoverage(t *testing.T) {
	now := time.Date(2026, time.December, 13, 18, 0, 0, 0, time.UTC)
	history := []storage.AttemptEntry{
		{ConceptID: "arith.add.single", Source: "diagnostic", Correct: true, Timestamp: now.Add(-2 * time.Hour)},
		{ConceptID: "arith.add.four_digit", Source: "practice", Correct: true, Timestamp: now.Add(-time.Hour)},
		{ConceptID: "arith.add.carry", Source: "quiz", Correct: true, Timestamp: now.Add(-5 * 24 * time.Hour)},
		// Newer practice on an already-demonstrated topic must not pull forward its demonstrated date.
		{ConceptID: "arith.add.carry", Source: "practice", Correct: true, Timestamp: now.Add(-10 * time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "quiz", Correct: false, Timestamp: now.Add(-15 * time.Minute)},
		// Future-dated answer must be ignored by clock-rollback guard.
		{ConceptID: "arith.mult.tables", Source: "quiz", Correct: true, Timestamp: now.Add(time.Hour)},
	}
	got := grade4TopicCoverage(history, now)
	byID := map[string]reviewedTopicSummary{}
	for _, row := range got {
		byID[row.ConceptID] = row
		checkLearnerCopy(t, row.Title)
	}
	if byID["arith.add.single"].Status != "placement" || byID["arith.add.single"].Placement != 1 {
		t.Fatalf("single placement mismatch: %+v", byID["arith.add.single"])
	}
	if byID["arith.add.four_digit"].Status != "practiced" || byID["arith.add.four_digit"].Practice != 1 || byID["arith.add.four_digit"].Independent != 0 {
		t.Fatalf("four_digit practiced mismatch: %+v", byID["arith.add.four_digit"])
	}
	if byID["arith.add.carry"].Status != "demonstrated" || byID["arith.add.carry"].Correct != 1 || byID["arith.add.carry"].Independent != 1 || byID["arith.add.carry"].Date != "2026-12-08" {
		t.Fatalf("carry demonstrated/date mismatch: %+v", byID["arith.add.carry"])
	}
	if byID["arith.mult.tables"].Status != "needs_check" || byID["arith.mult.tables"].Independent != 1 || byID["arith.mult.tables"].Correct != 0 {
		t.Fatalf("tables clock guard / needs_check mismatch: %+v", byID["arith.mult.tables"])
	}
	if byID["arith.add.double"].Status != "untested" {
		t.Fatalf("double untested mismatch: %+v", byID["arith.add.double"])
	}
}
