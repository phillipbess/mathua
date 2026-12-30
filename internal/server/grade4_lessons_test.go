package server

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/diagnostic"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	genall "github.com/chuma-beep/mathua/internal/generator/all"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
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
		{"arith.sub.single", "9 - 3 = 6", "sub-single-nightfall.svg"},
		{"arith.add.double", "24 + 31 = 55", "add-double-nightfall.svg"},
		{"arith.add.carry", "27 + 36 = 63", "add-carry-nightfall.svg"},
		{"arith.add.triple", "246 + 378 = 624", "add-triple-nightfall.svg"},
		{"arith.mult.concept", `3 \times 8 = 24`, "mult-concept-nightfall.svg"},
		{"arith.mult.2_5_10", `10 \times 2 = 20`, "mult-2-5-10-nightfall.svg"},
		{"arith.mult.tables", `3 \times 4 = 12`, "mult-tables-nightfall.svg"},
		// Batch 2: Counting House Complete
		{"arith.place.hundreds", "347 = 300 + 40 + 7", "place-hundreds-nightfall.svg"},
		{"arith.place.thousands", "4{,}382 = 4{,}000 + 300 + 80 + 2", "place-thousands-nightfall.svg"},
		{"arith.place.millions", "3{,}425{,}618", "place-millions-nightfall.svg"},
		{"arith.round.hundreds", "342", "round-hundreds-nightfall.svg"},
		{"arith.round.thousands", "4{,}500", "round-thousands-nightfall.svg"},
		{"arith.sub.borrow", "25 + 27 = 52", "sub-borrow-nightfall.svg"},
		{"arith.sub.zeros", "400 - 158 = 242", "sub-zeros-nightfall.svg"},
		{"arith.ops.compensation", "47 + 9 = 56", "ops-compensation-nightfall.svg"},
		{"arith.ops.near_doubles", "7 + 8 = 15", "ops-near-doubles-nightfall.svg"},
		// Batch 2: Ferry Harbor division
		{"arith.div.concept", "lights per row", "div-concept-nightfall.svg"},
		{"arith.div.basic", `42 \div 6 = 7`, "div-basic-nightfall.svg"},
		{"arith.div.remainder", "23 - 20 = 3", "div-remainder-nightfall.svg"},
		{"arith.div.interpret_remainder", "6 + 1 = 7", "div-interpret-remainder-nightfall.svg"},
		{"arith.div.partial_quotients", "10 + 6 = 16", "div-partial-quotients-nightfall.svg"},
		{"arith.div.long", `2{,}418 \div 6`, "div-long-nightfall.svg"},
		// Batch 3: Fraction Pier
		{"frac.basics.concept", `\frac{3}{5}`, "frac-concept-nightfall.svg"},
		{"frac.basics.parts", "Numerator", "frac-parts-nightfall.svg"},
		{"frac.basics.number_line", `\frac{4}{4}`, "frac-number-line-nightfall.svg"},
		{"frac.basics.equivalent", `\frac{4}{6}`, "frac-equivalent-nightfall.svg"},
		{"frac.ops.compare", `\frac{8}{12}`, "frac-compare-nightfall.svg"},
		{"frac.ops.benchmark", `2 \times 3 = 6 < 8`, "frac-benchmark-nightfall.svg"},
		{"frac.add.same", `\frac{5}{8}`, "frac-add-same-nightfall.svg"},
		{"frac.sub.same", `\frac{1}{2}`, "frac-sub-same-nightfall.svg"},
		{"frac.mixed.convert", `\frac{11}{4}`, "frac-mixed-convert-nightfall.svg"},
		{"frac.mixed.add", `4\frac{2}{5}`, "frac-mixed-add-nightfall.svg"},
		{"frac.mixed.sub", `2\frac{3}{5}`, "frac-mixed-sub-nightfall.svg"},
		{"frac.mult.whole", `\frac{6}{5}`, "frac-mult-whole-nightfall.svg"},
		{"arith.dec.intro", `2\frac{3}{10}`, "dec-intro-nightfall.svg"},
		{"arith.dec.compare", "0.4 > 0.38", "dec-compare-nightfall.svg"},
		// Batch 4: Geometry Dock
		{"geo.basic.points_lines", "Perpendicular lines", "geo-points-lines-nightfall.svg"},
		{"geo.basic.angles", "amount of turn", "geo-angles-nightfall.svg"},
		{"geo.basic.angle_measure", `75^\circ - 20^\circ = 55^\circ`, "geo-angle-measure-nightfall.svg"},
		{"geo.triangle.types", "Scalene", "geo-triangle-types-nightfall.svg"},
		{"geo.quad.types", "counterexample", "geo-quad-types-nightfall.svg"},
		{"geo.quad.perimeter", `12 \div 2 = 6`, "geo-quad-perimeter-nightfall.svg"},
		{"geo.quad.area", `56 \div 8 = 7`, "geo-quad-area-nightfall.svg"},
		{"geo.transform.symmetry", "non-square rectangle", "geo-symmetry-nightfall.svg"},
		// Batch 5: Clockwork Gardens
		{"arith.factor.even_odd", "ones digit", "factor-even-odd-nightfall.svg"},
		{"arith.factor.find", "factor rainbow", "factor-find-nightfall.svg"},
		{"arith.factor.multiple", "skip-count", "factor-multiple-nightfall.svg"},
		{"arith.factor.prime", "neither prime nor composite", "factor-prime-nightfall.svg"},
		{"arith.factor.composite", `7 \times 7 = 49`, "factor-composite-nightfall.svg"},
		{"arith.factor.divisibility", "2 + 3 + 4 = 9", "factor-divisibility-nightfall.svg"},
		{"arith.mult.triple", "8{,}000", "mult-triple-nightfall.svg"},
		{"arith.mult.area_model", "240 + 144 = 384", "mult-area-model-nightfall.svg"},
		{"arith.mult.two_by_two", "600 + 160 + 180 + 48", "mult-two-by-two-nightfall.svg"},
		{"arith.ops.doubling_halving", `3 \times 100 = 300`, "ops-doubling-halving-nightfall.svg"},
		{"arith.ops.fact_families", `48 \div 6 = 8`, "ops-fact-families-nightfall.svg"},
		// Batch 6: Counting House & Surveyor's Trail Finale
		{"arith.place.tens", "40", "place-tens-nightfall.svg"},
		{"arith.place.expanded", "4000, 300, 5", "place-expanded-nightfall.svg"},
		{"arith.compare.whole", "4{,}820", "compare-whole-nightfall.svg"},
		{"arith.estimate.sum", "400 + 400 = 800", "estimate-sum-nightfall.svg"},
		{"arith.add.missing_addend", "79 - 34", "add-missing-addend-nightfall.svg"},
		{"arith.ops.making_ten", "28 + 2 = 30", "ops-making-ten-nightfall.svg"},
		{"arith.sub.double", "60 - 20", "sub-double-nightfall.svg"},
		{"arith.order_ops.basic", "20 - 12 = 8", "order-ops-basic-nightfall.svg"},
		{"arith.time.elapsed", "15 + 20 = 35", "time-elapsed-nightfall.svg"},
		{"arith.money.change", "135", "money-change-nightfall.svg"},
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
				steps := strings.Join(body.KPs[0].Subgoals, " ")
				if !strings.Contains(steps, "Start with the larger number") || !strings.Contains(steps, "Count on by the other number") ||
					!strings.Contains(steps, "equal") || !strings.Contains(steps, "either") || strings.Contains(strings.ToLower(steps), "second number") {
					t.Fatalf("arith.add.single subgoals must cover both orders and equal addends: %q", steps)
				}
			}
			if tc.id == "arith.div.concept" {
				if len(body.KPs) != 2 || !strings.Contains(joined, "lights per row") || !strings.Contains(joined, "How many rows do we need?") {
					t.Fatalf("arith.div.concept must teach both sharing and grouping with explicit units: %q", joined)
				}
			}
			if tc.id == "arith.div.interpret_remainder" {
				if len(body.KPs) != 2 || !strings.Contains(joined, "full boats") || !strings.Contains(joined, "6 + 1 = 7") || !strings.Contains(joined, "only when leftovers remain") {
					t.Fatalf("arith.div.interpret_remainder must cover both full and needed modes safely: %q", joined)
				}
			}
			if tc.id == "arith.ops.compensation" {
				if strings.Contains(joined, "increases the tens digit by $1$") || !strings.Contains(joined, "90 + 10 = 100") {
					t.Fatalf("arith.ops.compensation KP3 must teach regrouping 10 tens into 1 hundred for 90 + 10 = 100: %q", joined)
				}
			}
			if tc.id == "arith.round.thousands" {
				if strings.Contains(joined, "Round down below 500") || !strings.Contains(joined, "Round down below the midpoint") {
					t.Fatalf("arith.round.thousands subgoals must compare like quantities: %q", joined)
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
			if tc.id == "arith.place.millions" {
				if strings.Contains(svg, ">4 = 400,000<") || !strings.Contains(svg, "4 × 100,000 = 400,000") {
					t.Fatalf("place-millions SVG must show 4 × 100,000 = 400,000 without false equality 4 = 400,000")
				}
			}
			if tc.id == "arith.round.thousands" {
				if strings.Contains(svg, "hundreds digit against 4,500") || !strings.Contains(svg, "Below 4,500 rounds down to 4,000") {
					t.Fatalf("round-thousands SVG must compare number to 4,500, not hundreds digit to 4,500")
				}
			}
			if tc.id == "geo.basic.angles" {
				if !strings.Contains(svg, `x2="59.3" y2="239.2"`) || strings.Contains(svg, `x2="54" y2="242"`) {
					t.Fatalf("geo-angles SVG obtuse ray must match 130.00 degrees, not 134.03 degrees")
				}
				if strings.Contains(strings.ToLower(svg), "ray length") {
					t.Fatalf("geo-angles SVG footer must not contradict infinite rays with 'ray length'")
				}
			}
			if tc.id == "geo.quad.types" {
				if strings.Contains(svg, "Every square is a rectangle") {
					t.Fatalf("geo-quad-types SVG footer must not spoil square-inclusion practice")
				}
			}
			if tc.id == "geo.transform.symmetry" {
				if strings.Contains(svg, "vertical fold") || !strings.Contains(svg, "vertex-to-mid") {
					t.Fatalf("geo-symmetry SVG must use rotation-safe vertex-to-midpoint wording")
				}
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
	for _, id := range []string{"arith.add.four_digit", "arith.mult.tables", "arith.div.concept", "arith.div.long", "arith.sub.zeros", "arith.ops.compensation", "frac.basics.equivalent", "frac.mixed.add", "frac.mixed.sub", "arith.dec.compare", "geo.basic.angles", "geo.quad.area", "geo.transform.symmetry", "arith.factor.prime", "arith.mult.triple", "arith.mult.two_by_two", "arith.ops.doubling_halving", "arith.place.expanded", "arith.time.elapsed", "arith.money.change"} {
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
		{ConceptID: "arith.add.single", Source: "diagnostic", Question: "What is 6 + 7?", Correct: true, Timestamp: now.Add(-2 * time.Hour)},
		{ConceptID: "arith.add.four_digit", Source: "practice", Question: "What is 1,245 + 2,130?", Correct: true, Timestamp: now.Add(-time.Hour)},
		// 1 of 1 independent -> early_check (must not overstate as demonstrated), and newer practice must not pull forward its date.
		{ConceptID: "arith.add.carry", Source: "quiz", Question: "What is 38 + 47?", Correct: true, Timestamp: now.Add(-5 * 24 * time.Hour)},
		{ConceptID: "arith.add.carry", Source: "practice", Question: "What is 29 + 56?", Correct: true, Timestamp: now.Add(-10 * time.Minute)},
		// 1 of 5 independent (latest correct after 4 misses) -> mixed, NOT demonstrated.
		{ConceptID: "arith.sub.zeros", Source: "quiz", Question: "What is 400 - 157?", Correct: false, Timestamp: now.Add(-4 * 24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "quiz", Question: "What is 500 - 238?", Correct: false, Timestamp: now.Add(-3 * 24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 600 - 149?", Correct: false, Timestamp: now.Add(-2 * 24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 700 - 362?", Correct: false, Timestamp: now.Add(-24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 800 - 275?", Correct: true, Timestamp: now.Add(-2 * time.Hour)},
		// 2 of 2 fresh same-day independent -> demonstrated.
		{ConceptID: "arith.add.triple", Source: "quiz", Question: "What is 234 + 345?", Correct: true, Timestamp: now.Add(-3 * time.Hour)},
		{ConceptID: "arith.add.triple", Source: "review", Question: "What is 418 + 261?", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Sustained fresh independent success spanning >= 7 days -> retained.
		{ConceptID: "arith.mult.2_5_10", Source: "quiz", Question: "What is 5 x 7?", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.mult.2_5_10", Source: "review", Question: "What is 2 x 9?", Correct: true, Timestamp: now.Add(-2 * 24 * time.Hour)},
		{ConceptID: "arith.mult.2_5_10", Source: "review", Question: "What is 10 x 8?", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Negative 1 (same-day recovery after misses): 4 correct 10d ago, 2 misses today, 2 fresh correct 10 min apart today -> demonstrated (6/8), NOT retained.
		{ConceptID: "arith.mult.tables", Source: "quiz", Question: "What is 4 x 6?", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.mult.tables", Source: "quiz", Question: "What is 6 x 7?", Correct: true, Timestamp: now.Add(-10*24*time.Hour + 2*time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "quiz", Question: "What is 7 x 8?", Correct: true, Timestamp: now.Add(-10*24*time.Hour + 4*time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "quiz", Question: "What is 8 x 9?", Correct: true, Timestamp: now.Add(-10*24*time.Hour + 6*time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "review", Question: "What is 7 x 9?", Correct: false, Timestamp: now.Add(-30 * time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "review", Question: "What is 6 x 8?", Correct: false, Timestamp: now.Add(-25 * time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "review", Question: "What is 4 x 9?", Correct: true, Timestamp: now.Add(-15 * time.Minute)},
		{ConceptID: "arith.mult.tables", Source: "review", Question: "What is 5 x 8?", Correct: true, Timestamp: now.Add(-5 * time.Minute)},
		// Negative 2 (exact repeated item 10d apart): 42 / 6 repeated -> limited (2/2), NOT retained or demonstrated.
		{ConceptID: "arith.div.basic", Source: "quiz", Question: "What is 42 ÷ 6?", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.div.basic", Source: "review", Question: "What is 42 ÷ 6?", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Negative 3 (freshness unknown / unrecorded prompt text 10d apart) -> limited (3/3), NOT retained or demonstrated.
		{ConceptID: "arith.add.double", Source: "quiz", Question: "", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.add.double", Source: "review", Question: "", Correct: true, Timestamp: now.Add(-3 * 24 * time.Hour)},
		{ConceptID: "arith.add.double", Source: "review", Question: "", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Negative 4 (shuffled MC choices with identical stem 10d apart) -> limited (2/2), NOT retained.
		{ConceptID: "frac.ops.compare", Source: "quiz", Question: "Which fraction is larger?\n\nA) 3/8\nB) 5/8\nC) 1/8\nD) 2/8", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "frac.ops.compare", Source: "review", Question: "Which fraction is larger?\n\nA) 5/8\nB) 2/8\nC) 3/8\nD) 1/8", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Negative 5 (2 fresh 10d ago then only a repeat today) -> demonstrated (3/3), NOT retained.
		{ConceptID: "arith.sub.double", Source: "quiz", Question: "What is 68 - 24?", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.sub.double", Source: "quiz", Question: "What is 79 - 35?", Correct: true, Timestamp: now.Add(-10*24*time.Hour + 5*time.Minute)},
		{ConceptID: "arith.sub.double", Source: "review", Question: "What is 68 - 24?", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Positive control after recovery: miss 10d ago, fresh recovery 9d ago, fresh delayed check today -> retained (3/4).
		{ConceptID: "arith.place.hundreds", Source: "quiz", Question: "What is the value of 4 in 425?", Correct: true, Timestamp: now.Add(-14 * 24 * time.Hour)},
		{ConceptID: "arith.place.hundreds", Source: "review", Question: "What is the value of 7 in 718?", Correct: false, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.place.hundreds", Source: "review", Question: "What is the value of 6 in 642?", Correct: true, Timestamp: now.Add(-9 * 24 * time.Hour)},
		{ConceptID: "arith.place.hundreds", Source: "review", Question: "What is the value of 9 in 931?", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Latest independent miss -> needs_check; future-dated answer ignored by clock-rollback guard.
		{ConceptID: "arith.mult.concept", Source: "quiz", Question: "How many are in 4 equal groups of 6?", Correct: false, Timestamp: now.Add(-15 * time.Minute)},
		{ConceptID: "arith.mult.concept", Source: "quiz", Question: "How many are in 5 equal groups of 7?", Correct: true, Timestamp: now.Add(time.Hour)},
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
	if byID["arith.add.carry"].Status != "early_check" || byID["arith.add.carry"].Correct != 1 || byID["arith.add.carry"].Independent != 1 || byID["arith.add.carry"].Date != "2026-12-08" {
		t.Fatalf("carry 1/1 early_check/date mismatch: %+v", byID["arith.add.carry"])
	}
	if byID["arith.sub.zeros"].Status != "mixed" || byID["arith.sub.zeros"].Correct != 1 || byID["arith.sub.zeros"].Independent != 5 {
		t.Fatalf("sub.zeros 1/5 mixed mismatch: %+v", byID["arith.sub.zeros"])
	}
	if byID["arith.add.triple"].Status != "demonstrated" || byID["arith.add.triple"].Correct != 2 || byID["arith.add.triple"].Independent != 2 {
		t.Fatalf("triple 2/2 demonstrated mismatch: %+v", byID["arith.add.triple"])
	}
	if byID["arith.mult.2_5_10"].Status != "retained" || byID["arith.mult.2_5_10"].Correct != 3 || byID["arith.mult.2_5_10"].Independent != 3 {
		t.Fatalf("mult.2_5_10 >=7d fresh retained mismatch: %+v", byID["arith.mult.2_5_10"])
	}
	if byID["arith.mult.tables"].Status != "demonstrated" || byID["arith.mult.tables"].Correct != 6 || byID["arith.mult.tables"].Independent != 8 {
		t.Fatalf("tables same-day recovery must be demonstrated (not retained): %+v", byID["arith.mult.tables"])
	}
	if byID["arith.div.basic"].Status != "limited" || byID["arith.div.basic"].Correct != 2 || byID["arith.div.basic"].Independent != 2 {
		t.Fatalf("div.basic exact repeat must be limited (not retained/demonstrated): %+v", byID["arith.div.basic"])
	}
	if byID["arith.add.double"].Status != "limited" || byID["arith.add.double"].Correct != 3 || byID["arith.add.double"].Independent != 3 {
		t.Fatalf("add.double unrecorded prompts must be limited (not retained/demonstrated): %+v", byID["arith.add.double"])
	}
	if byID["frac.ops.compare"].Status != "limited" || byID["frac.ops.compare"].Correct != 2 || byID["frac.ops.compare"].Independent != 2 {
		t.Fatalf("frac.ops.compare shuffled repeat stem must be limited: %+v", byID["frac.ops.compare"])
	}
	if byID["arith.sub.double"].Status != "demonstrated" || byID["arith.sub.double"].Correct != 3 || byID["arith.sub.double"].Independent != 3 {
		t.Fatalf("sub.double delayed repeat after 2 early fresh items must stay demonstrated (not retained): %+v", byID["arith.sub.double"])
	}
	if byID["arith.place.hundreds"].Status != "retained" || byID["arith.place.hundreds"].Correct != 3 || byID["arith.place.hundreds"].Independent != 4 {
		t.Fatalf("place.hundreds fresh delayed success >=7d after recovery must be retained: %+v", byID["arith.place.hundreds"])
	}
	if byID["arith.mult.concept"].Status != "needs_check" || byID["arith.mult.concept"].Independent != 1 || byID["arith.mult.concept"].Correct != 0 {
		t.Fatalf("mult.concept clock guard / needs_check mismatch: %+v", byID["arith.mult.concept"])
	}
	if byID["arith.div.concept"].Status != "untested" || byID["arith.place.millions"].Status != "untested" || byID["frac.basics.equivalent"].Status != "untested" || byID["arith.dec.compare"].Status != "untested" || byID["geo.basic.points_lines"].Status != "untested" || byID["geo.transform.symmetry"].Status != "untested" || byID["arith.factor.prime"].Status != "untested" || byID["arith.ops.fact_families"].Status != "untested" || byID["arith.place.expanded"].Status != "untested" || byID["arith.time.elapsed"].Status != "untested" || byID["arith.money.change"].Status != "untested" {
		t.Fatalf("batch 2/3/4/5/6 topic coverage entries missing: div=%+v millions=%+v equiv=%+v dec=%+v geo=%+v sym=%+v prime=%+v ff=%+v exp=%+v time=%+v money=%+v", byID["arith.div.concept"], byID["arith.place.millions"], byID["frac.basics.equivalent"], byID["arith.dec.compare"], byID["geo.basic.points_lines"], byID["geo.transform.symmetry"], byID["arith.factor.prime"], byID["arith.ops.fact_families"], byID["arith.place.expanded"], byID["arith.time.elapsed"], byID["arith.money.change"])
	}
	if byID["arith.div.long"].Status != "untested" || byID["frac.mixed.add"].Status != "untested" || byID["frac.mixed.sub"].Status != "untested" {
		t.Fatalf("slice 4 topic coverage entries missing: divLong=%+v mixedAdd=%+v mixedSub=%+v", byID["arith.div.long"], byID["frac.mixed.add"], byID["frac.mixed.sub"])
	}
	if byID["arith.dec.add"].Status != "untested" || byID["prealg.measure.convert"].Status != "untested" || byID["stat.data.line_plot"].Status != "untested" {
		t.Fatalf("atlas slice 2 topic coverage entries missing: decAdd=%+v convert=%+v linePlot=%+v", byID["arith.dec.add"], byID["prealg.measure.convert"], byID["stat.data.line_plot"])
	}
	if len(got) != 73 {
		t.Fatalf("expected 73 reviewed non-Lantern topics across Batches 1 to 6 plus Slice 3, Slice 4, Atlas Slice 1 and Atlas Slice 2 promotions, got %d", len(got))
	}

	t.Run("PlacementNeverStartsIndependentRetentionClock", func(t *testing.T) {
		findTopic := func(rows []reviewedTopicSummary, cid string) reviewedTopicSummary {
			for _, r := range rows {
				if r.ConceptID == cid {
					return r
				}
			}
			t.Fatalf("missing topic %s in coverage rows", cid)
			return reviewedTopicSummary{}
		}

		// Negative 1 (wave 4 Pair 08): placement 21d ago + first correct review today, zero practice -> early_check, never retained.
		negReview := findTopic(grade4TopicCoverage([]storage.AttemptEntry{
			{ConceptID: "arith.sub.zeros", Source: "diagnostic", Question: "What is 800 - 275?", Correct: true, Timestamp: now.Add(-21 * 24 * time.Hour)},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 900 - 376?", Correct: true, Timestamp: now},
		}, now), "arith.sub.zeros")
		if negReview.Status != "early_check" || negReview.Placement != 1 || negReview.Practice != 0 || negReview.Independent != 1 || negReview.Correct != 1 {
			t.Fatalf("placement + first independent review must stay early_check (placement=1 practice=0 indep=1 correct=1), got %+v", negReview)
		}

		// Negative 2 (sibling): placement 21d ago + first correct quiz today, zero practice -> early_check, never retained.
		negQuiz := findTopic(grade4TopicCoverage([]storage.AttemptEntry{
			{ConceptID: "arith.sub.zeros", Source: "diagnostic", Question: "What is 800 - 275?", Correct: true, Timestamp: now.Add(-21 * 24 * time.Hour)},
			{ConceptID: "arith.sub.zeros", Source: "quiz", Question: "What is 900 - 376?", Correct: true, Timestamp: now},
		}, now), "arith.sub.zeros")
		if negQuiz.Status != "early_check" || negQuiz.Placement != 1 || negQuiz.Practice != 0 || negQuiz.Independent != 1 || negQuiz.Correct != 1 {
			t.Fatalf("placement + first independent quiz must stay early_check (placement=1 practice=0 indep=1 correct=1), got %+v", negQuiz)
		}

		// Negative 3 (clock boundary): placement 21d ago + 2 fresh independent reviews only 6d apart -> demonstrated, NOT retained.
		negShortSpan := findTopic(grade4TopicCoverage([]storage.AttemptEntry{
			{ConceptID: "arith.sub.zeros", Source: "diagnostic", Question: "What is 800 - 275?", Correct: true, Timestamp: now.Add(-21 * 24 * time.Hour)},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 900 - 376?", Correct: true, Timestamp: now.Add(-6 * 24 * time.Hour)},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 704 - 289?", Correct: true, Timestamp: now},
		}, now), "arith.sub.zeros")
		if negShortSpan.Status != "demonstrated" || negShortSpan.Placement != 1 || negShortSpan.Practice != 0 || negShortSpan.Independent != 2 || negShortSpan.Correct != 2 {
			t.Fatalf("placement 21d ago must not start the 7d retention clock when 2 independent reviews are only 6d apart (want demonstrated), got %+v", negShortSpan)
		}

		// Positive control: placement 21d ago + first independent review 8d ago + second fresh independent review today (>=7d after first review) -> retained.
		posRetained := findTopic(grade4TopicCoverage([]storage.AttemptEntry{
			{ConceptID: "arith.sub.zeros", Source: "diagnostic", Question: "What is 800 - 275?", Correct: true, Timestamp: now.Add(-21 * 24 * time.Hour)},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 900 - 376?", Correct: true, Timestamp: now.Add(-8 * 24 * time.Hour)},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 704 - 289?", Correct: true, Timestamp: now},
		}, now), "arith.sub.zeros")
		if posRetained.Status != "retained" || posRetained.Placement != 1 || posRetained.Practice != 0 || posRetained.Independent != 2 || posRetained.Correct != 2 {
			t.Fatalf("second fresh independent review >=7d after first independent review must earn retained, got %+v", posRetained)
		}
	})

	t.Run("RetainedDateAndTimestampIgnoreNewerPractice", func(t *testing.T) {
		findTopic := func(rows []reviewedTopicSummary, cid string) reviewedTopicSummary {
			for _, r := range rows {
				if r.ConceptID == cid {
					return r
				}
			}
			t.Fatalf("missing topic %s in coverage rows", cid)
			return reviewedTopicSummary{}
		}

		dec1 := time.Date(2026, time.December, 1, 18, 0, 0, 0, time.UTC)
		dec9 := time.Date(2026, time.December, 9, 18, 0, 0, 0, time.UTC)
		dec12 := time.Date(2026, time.December, 12, 18, 0, 0, 0, time.UTC)

		// Wave 6 Pair 15: newer practice after a retained topic must never overwrite independent Date or Timestamp.
		got := findTopic(grade4TopicCoverage([]storage.AttemptEntry{
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 900 - 376?", Correct: true, Timestamp: dec1},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 704 - 289?", Correct: true, Timestamp: dec9},
			{ConceptID: "arith.sub.zeros", Source: "practice", Question: "What is 706 - 389?", Correct: true, Timestamp: dec12},
		}, now), "arith.sub.zeros")
		if got.Status != "retained" || got.Independent != 2 || got.Correct != 2 || got.Practice != 1 || got.Date != "2026-12-09" || got.Timestamp != "2026-12-09T18:00:00Z" {
			t.Fatalf("retained topic date/timestamp must stay on latest independent review 2026-12-09 after newer practice, got %+v", got)
		}

		// Control: moving practice within the same day without altering independent evidence keeps Dec 9 intact.
		ctrl := findTopic(grade4TopicCoverage([]storage.AttemptEntry{
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 900 - 376?", Correct: true, Timestamp: dec1},
			{ConceptID: "arith.sub.zeros", Source: "review", Question: "What is 704 - 289?", Correct: true, Timestamp: dec9},
			{ConceptID: "arith.sub.zeros", Source: "practice", Question: "What is 706 - 389?", Correct: true, Timestamp: dec9.Add(2 * time.Hour)},
		}, now), "arith.sub.zeros")
		if ctrl.Status != "retained" || ctrl.Independent != 2 || ctrl.Correct != 2 || ctrl.Practice != 1 || ctrl.Date != "2026-12-09" || ctrl.Timestamp != "2026-12-09T18:00:00Z" {
			t.Fatalf("retained topic control date/timestamp mismatch, got %+v", ctrl)
		}
	})
}

func TestGrade4TopicCoverageIgnoresNoTradeCarryCredit(t *testing.T) {
	now := time.Date(2026, time.December, 14, 18, 0, 0, 0, time.UTC)

	findCarry := func(rows []reviewedTopicSummary) reviewedTopicSummary {
		for _, r := range rows {
			if r.ConceptID == "arith.add.carry" {
				return r
			}
		}
		t.Fatal("arith.add.carry missing from topic coverage")
		return reviewedTopicSummary{}
	}

	// Case 1: practice plus a saved no-trade quiz pass (15 + 22) must stay practiced, not early_check 1/1.
	h1 := []storage.AttemptEntry{
		{ConceptID: "arith.add.carry", Source: "practice", Question: `\(48 + 37 = ?\)`, Correct: false, Timestamp: now.Add(-48 * time.Hour)},
		{ConceptID: "arith.add.carry", Source: "practice", Question: `\(56 + 29 = ?\)`, Correct: true, Timestamp: now.Add(-47 * time.Hour)},
		{ConceptID: "arith.add.carry", Source: "quiz", Question: `\(15 + 22 = ?\)`, Correct: true, Timestamp: now.Add(-2 * time.Hour)},
	}
	c1 := findCarry(grade4TopicCoverage(h1, now))
	if c1.Status != "practiced" || c1.Independent != 0 || c1.Correct != 0 {
		t.Fatalf("no-trade 15+22 quiz pass earned carrying credit: %+v", c1)
	}
	if len(h1) != 3 || h1[2].Question != `\(15 + 22 = ?\)` {
		t.Fatalf("saved history was mutated: %+v", h1)
	}

	// Case 2: a real carry miss followed by a saved no-trade pass (61 + 27) must remain needs_check.
	h2 := []storage.AttemptEntry{
		{ConceptID: "arith.add.carry", Source: "quiz", Question: `\(38 + 47 = ?\)`, Correct: false, Timestamp: now.Add(-24 * time.Hour)},
		{ConceptID: "arith.add.carry", Source: "review", Question: `\(61 + 27 = ?\)`, Correct: true, Timestamp: now.Add(-1 * time.Hour)},
	}
	c2 := findCarry(grade4TopicCoverage(h2, now))
	if c2.Status != "needs_check" || c2.Independent != 1 || c2.Correct != 0 {
		t.Fatalf("no-trade 61+27 review retired a real carry miss: %+v", c2)
	}

	// Case 3: one real carry pass plus a saved no-trade pass (24 + 22) must stay early_check 1/1, not demonstrated 2/2.
	h3 := []storage.AttemptEntry{
		{ConceptID: "arith.add.carry", Source: "quiz", Question: `\(38 + 47 = ?\)`, Correct: true, Timestamp: now.Add(-24 * time.Hour)},
		{ConceptID: "arith.add.carry", Source: "review", Question: `\(24 + 22 = ?\)`, Correct: true, Timestamp: now.Add(-1 * time.Hour)},
	}
	c3 := findCarry(grade4TopicCoverage(h3, now))
	if c3.Status != "early_check" || c3.Independent != 1 || c3.Correct != 1 {
		t.Fatalf("no-trade 24+22 review inflated carrying to demonstrated: %+v", c3)
	}
}

func TestGrade4PracticeExcludeShuffledChoiceStem(t *testing.T) {
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	reg := h.app.eng.GetGeneratorRegistry()
	geometry.Register(reg)
	reg.SetGrade4(true)
	g := h.profile(t, true)
	id, tok := g.ID, g.Token
	for _, pre := range []string{"geo.basic.points_lines", "geo.basic.angles"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: id,
			ConceptID: pre,
			Status:    "MASTERED",
			Attempts:  4,
			Streak:    4,
		}); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		cid string
		kp  string
	}{
		{"geo.basic.angles", "1"},
		{"geo.basic.angles", "2"},
		{"geo.quad.types", "2"},
	} {
		t.Run(tc.cid+"/kp"+tc.kp, func(t *testing.T) {
			req1 := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/practice?student_id="+id+"&count=3&kp_ordinal="+tc.kp+"&seed=42", nil)
			req1.Header.Set("Authorization", "Bearer "+tok)
			req1.Header.Set("X-Guest-Token", tok)
			rec1 := httptest.NewRecorder()
			h.mux.ServeHTTP(rec1, req1)
			if rec1.Code != http.StatusOK {
				t.Fatalf("first fetch status=%d body=%s", rec1.Code, rec1.Body.String())
			}
			var body1 struct {
				Questions []struct {
					Question string `json:"question"`
				} `json:"questions"`
			}
			if err := json.Unmarshal(rec1.Body.Bytes(), &body1); err != nil {
				t.Fatal(err)
			}
			if len(body1.Questions) < 3 {
				t.Fatalf("expected 3 questions, got %d", len(body1.Questions))
			}
			seen := map[string]bool{}
			q := url.Values{}
			q.Set("student_id", id)
			q.Set("count", "2")
			q.Set("kp_ordinal", tc.kp)
			q.Set("seed", "99")
			for _, item := range body1.Questions {
				stem := generator.QuestionStem(item.Question)
				if seen[stem] {
					t.Fatalf("first batch repeated stem with shuffled choices: %q", stem)
				}
				seen[stem] = true
				q.Add("exclude", item.Question)
			}

			req2 := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/practice?"+q.Encode(), nil)
			req2.Header.Set("Authorization", "Bearer "+tok)
			req2.Header.Set("X-Guest-Token", tok)
			rec2 := httptest.NewRecorder()
			h.mux.ServeHTTP(rec2, req2)
			if rec2.Code != http.StatusOK {
				t.Fatalf("second fetch status=%d body=%s", rec2.Code, rec2.Body.String())
			}
			var body2 struct {
				Questions []struct {
					Question string `json:"question"`
				} `json:"questions"`
			}
			if err := json.Unmarshal(rec2.Body.Bytes(), &body2); err != nil {
				t.Fatal(err)
			}
			if len(body2.Questions) == 0 {
				t.Fatalf("second fetch returned empty questions")
			}
			for _, item := range body2.Questions {
				stem := generator.QuestionStem(item.Question)
				if seen[stem] {
					t.Fatalf("excluded stem leaked back with shuffled choices: %q", stem)
				}
			}
		})
	}
}

func TestGrade4Slice3MultiplicationFlow(t *testing.T) {
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	g := h.profile(t, true)
	id, tok := g.ID, g.Token

	// 1. All 8 Slice 3 KPs expose non-empty ThinkPrompt when Grade 4 is enabled.
	for _, tc := range []struct {
		cid     string
		wantKPs int
	}{
		{"arith.mult.triple", 3},
		{"arith.mult.area_model", 2},
		{"arith.mult.two_by_two", 3},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/kp", nil)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s /kp status=%d body=%s", tc.cid, rec.Code, rec.Body.String())
		}
		var body struct {
			DiagramAlt string `json:"diagram_alt"`
			KPs        []struct {
				ThinkPrompt   string `json:"think_prompt"`
				WorkedExample string `json:"worked_example"`
			} `json:"kps"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.KPs) != tc.wantKPs {
			t.Fatalf("%s expected %d KPs, got %d", tc.cid, tc.wantKPs, len(body.KPs))
		}
		for i, kp := range body.KPs {
			if strings.TrimSpace(kp.ThinkPrompt) == "" {
				t.Fatalf("%s KP %d missing think_prompt", tc.cid, i+1)
			}
		}
		// Section 2 ThinkPrompts must use fresh prediction examples not already solved in Section 1 scrollback.
		if tc.cid == "arith.mult.triple" {
			sec1 := body.KPs[0].WorkedExample + "\n" + body.DiagramAlt
			if !strings.Contains(body.KPs[1].ThinkPrompt, "3,204") || strings.Contains(body.KPs[1].ThinkPrompt, "2,305") || strings.Contains(sec1, "3,204") {
				t.Fatalf("arith.mult.triple KP 2 ThinkPrompt must use unseen 3,204 (not diagram 2,305): tp=%q sec1=%q", body.KPs[1].ThinkPrompt, sec1)
			}
		}
		if tc.cid == "arith.mult.area_model" {
			sec1 := body.KPs[0].WorkedExample + "\n" + body.DiagramAlt
			if !strings.Contains(body.KPs[1].ThinkPrompt, "23 × 14") || strings.Contains(body.KPs[1].ThinkPrompt, "24 × 16") || strings.Contains(sec1, "23") {
				t.Fatalf("arith.mult.area_model KP 2 ThinkPrompt must use unseen 23 x 14 (not diagram 24 x 16): tp=%q sec1=%q", body.KPs[1].ThinkPrompt, sec1)
			}
		}
	}

	// 2. Fresh student without prerequisites is locked out of arith.mult.triple with all 3 Grade 4 prerequisites named.
	lockReq := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.mult.triple/practice?student_id="+id+"&count=1&kp_ordinal=1", nil)
	lockReq.Header.Set("Authorization", "Bearer "+tok)
	lockReq.Header.Set("X-Guest-Token", tok)
	lockRec := httptest.NewRecorder()
	h.mux.ServeHTTP(lockRec, lockReq)
	if lockRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 TOPIC_LOCKED before prereqs, got %d body=%s", lockRec.Code, lockRec.Body.String())
	}
	for _, pre := range []string{"arith.mult.double", "arith.place.thousands", "arith.add.four_digit"} {
		if !strings.Contains(lockRec.Body.String(), pre) {
			t.Fatalf("TOPIC_LOCKED response missing prerequisite %s: %s", pre, lockRec.Body.String())
		}
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: id,
			ConceptID: pre,
			Status:    "MASTERED",
			Attempts:  4,
			Streak:    4,
		}); err != nil {
			t.Fatal(err)
		}
	}

	// 3. focus=interior_zero serves fresh interior-zero items matching kp_ordinal=1 (3-digit) and kp_ordinal=2 (4-digit).
	for _, kpOrd := range []string{"1", "2"} {
		q := url.Values{}
		q.Set("student_id", id)
		q.Set("count", "3")
		q.Set("kp_ordinal", kpOrd)
		q.Set("focus", "interior_zero")
		q.Set("seed", "77")
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.mult.triple/practice?"+q.Encode(), nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("X-Guest-Token", tok)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("kp=%s focus=interior_zero status=%d body=%s", kpOrd, rec.Code, rec.Body.String())
		}
		var body struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Questions) != 3 {
			t.Fatalf("kp=%s expected 3 focused items, got %d", kpOrd, len(body.Questions))
		}
		for _, item := range body.Questions {
			// Parse visible question directly (API intentionally omits internal Facts).
			qClean := strings.ReplaceAll(item.Question, ",", "")
			parts := strings.SplitN(strings.TrimPrefix(qClean, "What is "), " × ", 2)
			if len(parts) != 2 {
				t.Fatalf("kp=%s unexpected question format: %q", kpOrd, item.Question)
			}
			aStr := strings.TrimSpace(parts[0])
			if kpOrd == "1" && len(aStr) != 3 {
				t.Fatalf("kp=1 expected 3-digit factor, got %q (%q)", aStr, item.Question)
			}
			if kpOrd == "2" && len(aStr) != 4 {
				t.Fatalf("kp=2 expected 4-digit factor, got %q (%q)", aStr, item.Question)
			}
			if !strings.Contains(aStr[1:len(aStr)-1], "0") || aStr[len(aStr)-1] == '0' {
				t.Fatalf("kp=%s focus=interior_zero returned non-interior-zero factor %q (%q)", kpOrd, aStr, item.Question)
			}
		}
	}

	// 4. Copier cue survives answerExplanation in /api/study/answer for all 3 Slice 3 concepts.
	for _, cid := range []string{"arith.mult.triple", "arith.mult.area_model", "arith.mult.two_by_two"} {
		if cid == "arith.mult.two_by_two" {
			_ = h.db.UpsertProgress(&storage.ConceptProgress{StudentID: id, ConceptID: "arith.mult.area_model", Status: "MASTERED", Attempts: 4, Streak: 4})
		}
		qReq := httptest.NewRequest(http.MethodGet, "/api/lessons/"+cid+"/practice?student_id="+id+"&count=1&kp_ordinal=1&seed=55", nil)
		qReq.Header.Set("Authorization", "Bearer "+tok)
		qReq.Header.Set("X-Guest-Token", tok)
		qRec := httptest.NewRecorder()
		h.mux.ServeHTTP(qRec, qReq)
		if qRec.Code != http.StatusOK {
			t.Fatalf("%s practice status=%d body=%s", cid, qRec.Code, qRec.Body.String())
		}
		var qBody struct {
			Questions []struct {
				Question      string `json:"question"`
				QuestionToken string `json:"question_token"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(qRec.Body.Bytes(), &qBody); err != nil || len(qBody.Questions) == 0 {
			t.Fatalf("%s empty practice response: %v", cid, err)
		}
		payload, _ := json.Marshal(map[string]any{
			"student_id":     id,
			"concept_id":     cid,
			"submission_id":  "copier-check-" + cid,
			"question_token": qBody.Questions[0].QuestionToken,
			"question":       qBody.Questions[0].Question,
			"answer":         "20 * 10",
			"elapsed":        5.0,
		})
		sReq := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(payload)))
		sReq.Header.Set("Content-Type", "application/json")
		sReq.Header.Set("Authorization", "Bearer "+tok)
		sReq.Header.Set("X-Guest-Token", tok)
		sRec := httptest.NewRecorder()
		h.mux.ServeHTTP(sRec, sReq)
		if sRec.Code != http.StatusOK {
			t.Fatalf("%s study/answer status=%d body=%s", cid, sRec.Code, sRec.Body.String())
		}
		var sBody struct {
			Correct     bool   `json:"correct"`
			Explanation string `json:"explanation"`
		}
		if err := json.Unmarshal(sRec.Body.Bytes(), &sBody); err != nil {
			t.Fatal(err)
		}
		if sBody.Correct || !strings.Contains(sBody.Explanation, "Finish the calculation to write one single number.") {
			t.Fatalf("%s copier cue missing from study/answer explanation: %+v", cid, sBody)
		}
	}
}

func TestGrade4Slice4DivisionAndMixedFlow(t *testing.T) {
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	g := h.profile(t, true)
	id, tok := g.ID, g.Token

	// 1. All 10 Slice 4 KPs expose non-empty ThinkPrompts with zero Section 1 scrollback spoilers.
	for _, tc := range []struct {
		cid     string
		wantKPs int
	}{
		{"arith.div.long", 4},
		{"arith.div.partial_quotients", 3},
		{"frac.mixed.add", 2},
		{"frac.mixed.sub", 2},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/kp", nil)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s /kp status=%d body=%s", tc.cid, rec.Code, rec.Body.String())
		}
		var body struct {
			DiagramAlt string `json:"diagram_alt"`
			KPs        []struct {
				ThinkPrompt   string `json:"think_prompt"`
				WorkedExample string `json:"worked_example"`
			} `json:"kps"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.KPs) != tc.wantKPs {
			t.Fatalf("%s expected %d KPs, got %d", tc.cid, tc.wantKPs, len(body.KPs))
		}
		for i, kp := range body.KPs {
			if strings.TrimSpace(kp.ThinkPrompt) == "" {
				t.Fatalf("%s KP %d missing think_prompt", tc.cid, i+1)
			}
		}
		sec1 := body.KPs[0].WorkedExample + "\n" + body.DiagramAlt
		switch tc.cid {
		case "arith.div.long":
			if !strings.Contains(body.KPs[1].ThinkPrompt, "3,216") || strings.Contains(sec1, "3,216") {
				t.Fatalf("arith.div.long KP 2 ThinkPrompt spoiled or drifted: %q", body.KPs[1].ThinkPrompt)
			}
			prior123 := sec1 + "\n" + body.KPs[1].WorkedExample + "\n" + body.KPs[2].WorkedExample
			if !strings.Contains(body.KPs[3].ThinkPrompt, "1,219") || strings.Contains(prior123, "1,219") {
				t.Fatalf("arith.div.long KP 4 ThinkPrompt spoiled or drifted: %q", body.KPs[3].ThinkPrompt)
			}
		case "arith.div.partial_quotients":
			if !strings.Contains(body.KPs[1].ThinkPrompt, "75") || strings.Contains(sec1, "75") || !strings.Contains(body.KPs[2].ThinkPrompt, "86") || strings.Contains(sec1, "86") {
				t.Fatalf("arith.div.partial_quotients KP 2/3 ThinkPrompt spoiled or drifted")
			}
		case "frac.mixed.add":
			if !strings.Contains(body.KPs[1].ThinkPrompt, "1 5/6") || strings.Contains(sec1, "5/6") {
				t.Fatalf("frac.mixed.add KP 2 ThinkPrompt spoiled or drifted: %q", body.KPs[1].ThinkPrompt)
			}
		case "frac.mixed.sub":
			if !strings.Contains(body.KPs[1].ThinkPrompt, "5 2/8") || strings.Contains(sec1, "5 2/8") {
				t.Fatalf("frac.mixed.sub KP 2 ThinkPrompt spoiled or drifted: %q", body.KPs[1].ThinkPrompt)
			}
		}
	}

	// 2. Prerequisite TOPIC_LOCKED enforcement on arith.div.long, frac.mixed.add and frac.mixed.sub.
	for _, tc := range []struct {
		cid     string
		prereqs []string
	}{
		{"arith.div.long", []string{"arith.div.partial_quotients", "arith.mult.triple", "arith.sub.zeros"}},
		{"frac.mixed.add", []string{"frac.add.same", "frac.mixed.convert"}},
		{"frac.mixed.sub", []string{"frac.sub.same", "frac.mixed.add"}},
	} {
		lockReq := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/practice?student_id="+id+"&count=1&kp_ordinal=1", nil)
		lockReq.Header.Set("Authorization", "Bearer "+tok)
		lockReq.Header.Set("X-Guest-Token", tok)
		lockRec := httptest.NewRecorder()
		h.mux.ServeHTTP(lockRec, lockReq)
		if lockRec.Code != http.StatusForbidden {
			t.Fatalf("%s expected 403 TOPIC_LOCKED before prereqs, got %d", tc.cid, lockRec.Code)
		}
		for _, pre := range tc.prereqs {
			if !strings.Contains(lockRec.Body.String(), pre) {
				t.Fatalf("%s TOPIC_LOCKED missing prerequisite %s: %s", tc.cid, pre, lockRec.Body.String())
			}
		}
	}

	// Seed prerequisites for focus & study/answer checks.
	for _, pre := range []string{
		"arith.div.partial_quotients", "arith.mult.triple", "arith.sub.zeros",
		"arith.div.remainder", "arith.sub.borrow", "arith.mult.double",
		"frac.add.same", "frac.sub.same", "frac.mixed.convert", "frac.mixed.add",
	} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{StudentID: id, ConceptID: pre, Status: "MASTERED", Attempts: 4, Streak: 4}); err != nil {
			t.Fatal(err)
		}
	}

	// 3. focus=quotient_zero on arith.div.long KP 1 & KP 2 returns 100% interior-zero quotients.
	for _, kpOrd := range []string{"1", "2"} {
		q := url.Values{}
		q.Set("student_id", id)
		q.Set("count", "3")
		q.Set("kp_ordinal", kpOrd)
		q.Set("focus", "quotient_zero")
		q.Set("seed", "88")
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.div.long/practice?"+q.Encode(), nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("X-Guest-Token", tok)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("div.long kp=%s focus=quotient_zero status=%d body=%s", kpOrd, rec.Code, rec.Body.String())
		}
		var body struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Questions) != 3 {
			t.Fatalf("div.long kp=%s expected 3 focused items, got %d err=%v", kpOrd, len(body.Questions), err)
		}
		for _, item := range body.Questions {
			qClean := strings.ReplaceAll(item.Question, ",", "")
			parts := strings.SplitN(strings.TrimPrefix(qClean, "What is "), " ÷ ", 2)
			if len(parts) != 2 {
				t.Fatalf("div.long unexpected question format: %q", item.Question)
			}
			aStr := strings.TrimSpace(parts[0])
			bStr := strings.TrimSuffix(strings.SplitN(parts[1], "?", 2)[0], " ")
			a, _ := strconv.Atoi(aStr)
			b, _ := strconv.Atoi(bStr)
			if b <= 0 || a%b != 0 {
				t.Fatalf("div.long non-exact pair: %q", item.Question)
			}
			qStr := strconv.Itoa(a / b)
			if len(qStr) < 3 || !strings.Contains(qStr[1:len(qStr)-1], "0") || qStr[len(qStr)-1] == '0' {
				t.Fatalf("div.long kp=%s focus=quotient_zero returned non-zero quotient %s (%q)", kpOrd, qStr, item.Question)
			}
		}
	}

	// 3b. kp_ordinal=4 on arith.div.long serves 100% remainder prompts over HTTP.
	qRem := url.Values{}
	qRem.Set("student_id", id)
	qRem.Set("count", "3")
	qRem.Set("kp_ordinal", "4")
	qRem.Set("seed", "92")
	remReq := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.div.long/practice?"+qRem.Encode(), nil)
	remReq.Header.Set("Authorization", "Bearer "+tok)
	remReq.Header.Set("X-Guest-Token", tok)
	remRec := httptest.NewRecorder()
	h.mux.ServeHTTP(remRec, remReq)
	if remRec.Code != http.StatusOK {
		t.Fatalf("div.long kp=4 status=%d body=%s", remRec.Code, remRec.Body.String())
	}
	var remBody struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(remRec.Body.Bytes(), &remBody); err != nil || len(remBody.Questions) != 3 {
		t.Fatalf("div.long kp=4 expected 3 remainder items, got %d err=%v", len(remBody.Questions), err)
	}
	for _, item := range remBody.Questions {
		if !strings.Contains(item.Question, "letter R") {
			t.Fatalf("div.long kp=4 HTTP served non-remainder prompt: %q", item.Question)
		}
	}

	// 4. focus=borrow_whole on frac.mixed.sub KP 2 returns 100% n1 < n2 items.
	qSub := url.Values{}
	qSub.Set("student_id", id)
	qSub.Set("count", "3")
	qSub.Set("kp_ordinal", "2")
	qSub.Set("focus", "borrow_whole")
	qSub.Set("seed", "91")
	sReq := httptest.NewRequest(http.MethodGet, "/api/lessons/frac.mixed.sub/practice?"+qSub.Encode(), nil)
	sReq.Header.Set("Authorization", "Bearer "+tok)
	sReq.Header.Set("X-Guest-Token", tok)
	sRec := httptest.NewRecorder()
	h.mux.ServeHTTP(sRec, sReq)
	if sRec.Code != http.StatusOK {
		t.Fatalf("frac.mixed.sub focus=borrow_whole status=%d body=%s", sRec.Code, sRec.Body.String())
	}
	var subBody struct {
		Questions []struct {
			Question      string `json:"question"`
			QuestionToken string `json:"question_token"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(sRec.Body.Bytes(), &subBody); err != nil || len(subBody.Questions) != 3 {
		t.Fatalf("frac.mixed.sub expected 3 focused items, got %d err=%v", len(subBody.Questions), err)
	}
	for _, item := range subBody.Questions {
		m := regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*-\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`).FindStringSubmatch(item.Question)
		if m == nil {
			t.Fatalf("frac.mixed.sub unexpected prompt: %q", item.Question)
		}
		n1, _ := strconv.Atoi(m[2])
		n2, _ := strconv.Atoi(m[5])
		if n1 >= n2 {
			t.Fatalf("frac.mixed.sub focus=borrow_whole returned non-borrow item %q", item.Question)
		}
	}

	// 5. Copier cue survives /api/study/answer explanation on arith.div.long, arith.div.partial_quotients, frac.mixed.add and frac.mixed.sub.
	for _, tc := range []struct {
		cid      string
		badInput string
		wantCue  string
	}{
		{"arith.div.long", "600 / 6", "Finish the calculation to write one single number."},
		{"arith.div.partial_quotients", "98 - 60", "Finish the calculation to write one single number."},
		{"frac.mixed.add", "2 3/5 + 1 4/5", "Finish the calculation"},
		{"frac.mixed.sub", "4 1/5 - 1 3/5", "Finish the calculation"},
	} {
		qReq := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/practice?student_id="+id+"&count=1&kp_ordinal=1&seed=61", nil)
		qReq.Header.Set("Authorization", "Bearer "+tok)
		qReq.Header.Set("X-Guest-Token", tok)
		qRec := httptest.NewRecorder()
		h.mux.ServeHTTP(qRec, qReq)
		if qRec.Code != http.StatusOK {
			t.Fatalf("%s practice status=%d body=%s", tc.cid, qRec.Code, qRec.Body.String())
		}
		var qb struct {
			Questions []struct {
				Question      string `json:"question"`
				QuestionToken string `json:"question_token"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(qRec.Body.Bytes(), &qb); err != nil || len(qb.Questions) == 0 {
			t.Fatalf("%s empty practice response", tc.cid)
		}
		payload, _ := json.Marshal(map[string]any{
			"student_id":     id,
			"concept_id":     tc.cid,
			"submission_id":  "slice4-copier-" + tc.cid,
			"question_token": qb.Questions[0].QuestionToken,
			"question":       qb.Questions[0].Question,
			"answer":         tc.badInput,
			"elapsed":        5.0,
		})
		aReq := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(payload)))
		aReq.Header.Set("Content-Type", "application/json")
		aReq.Header.Set("Authorization", "Bearer "+tok)
		aReq.Header.Set("X-Guest-Token", tok)
		aRec := httptest.NewRecorder()
		h.mux.ServeHTTP(aRec, aReq)
		if aRec.Code != http.StatusOK {
			t.Fatalf("%s study/answer status=%d body=%s", tc.cid, aRec.Code, aRec.Body.String())
		}
		var ab struct {
			Correct     bool   `json:"correct"`
			Explanation string `json:"explanation"`
		}
		if err := json.Unmarshal(aRec.Body.Bytes(), &ab); err != nil {
			t.Fatal(err)
		}
		if ab.Correct || !strings.Contains(ab.Explanation, tc.wantCue) {
			t.Fatalf("%s copier cue %q missing from study/answer explanation: %+v", tc.cid, tc.wantCue, ab)
		}
	}
}

func TestGrade4Stage3BridgeBinaryEvidenceAndInterleavedQuiz(t *testing.T) {
	// 1. Binary 2-choice concepts require 3 fresh independent successes to reach
	// "demonstrated" or "retained" (2/2 stays "limited"). Non-binary still passes at 2/2.
	now := time.Date(2026, time.December, 15, 16, 0, 0, 0, time.UTC)
	history := []storage.AttemptEntry{
		// even_odd: 2/2 fresh independent -> MUST stay "limited", NOT "demonstrated".
		{ConceptID: "arith.factor.even_odd", Source: "quiz", Question: "Is 27 + 14 even or odd?\n\nA) Even\n\nB) Odd", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.factor.even_odd", Source: "review", Question: "Is 33 x 15 even or odd?\n\nA) Even\n\nB) Odd", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// frac.ops.compare: 3/3 fresh same-day -> "demonstrated".
		{ConceptID: "frac.ops.compare", Source: "quiz", Question: `Compare \(\frac{2}{5}\) and \(\frac{2}{7}\) using < or >.`, Correct: true, Timestamp: now.Add(-3 * time.Hour)},
		{ConceptID: "frac.ops.compare", Source: "quiz", Question: `Compare \(\frac{3}{8}\) and \(\frac{2}{5}\) using < or >.`, Correct: true, Timestamp: now.Add(-2 * time.Hour)},
		{ConceptID: "frac.ops.compare", Source: "review", Question: `Compare \(\frac{5}{6}\) and \(\frac{7}{8}\) using < or >.`, Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// arith.factor.prime with 2-option Yes/No prompts: 3/3 spanning 9 days -> "retained".
		{ConceptID: "arith.factor.prime", Source: "quiz", Question: "Is 29 prime?\n\nA) Yes\n\nB) No", Correct: true, Timestamp: now.Add(-9 * 24 * time.Hour)},
		{ConceptID: "arith.factor.prime", Source: "quiz", Question: "Is 31 prime?\n\nA) Yes\n\nB) No", Correct: true, Timestamp: now.Add(-4 * 24 * time.Hour)},
		{ConceptID: "arith.factor.prime", Source: "review", Question: "Is 37 prime?\n\nA) Yes\n\nB) No", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Mixed binary + non-binary topic (frac.basics.concept): 1 non-binary bar + 1 binary
		// Yes/No plank 10 days apart MUST stay "limited" (cannot bypass via a 50/50 guess).
		{ConceptID: "frac.basics.concept", Source: "quiz", Question: "A bar is divided into 5 equal parts and 3 parts are shaded. What fraction is shaded?", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "frac.basics.concept", Source: "review", Question: "A wooden plank is cut into 4 unequal pieces and 1 piece is painted. Does that show 1/4?\n\nA) Yes\n\nB) No", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Non-binary arith.add.triple: 2/2 fresh same-day -> still "demonstrated".
		{ConceptID: "arith.add.triple", Source: "quiz", Question: "What is 234 + 345?", Correct: true, Timestamp: now.Add(-2 * time.Hour)},
		{ConceptID: "arith.add.triple", Source: "quiz", Question: "What is 418 + 261?", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
	}
	cov := grade4TopicCoverage(history, now)
	byID := map[string]reviewedTopicSummary{}
	for _, row := range cov {
		byID[row.ConceptID] = row
	}
	if byID["arith.factor.even_odd"].Status != "limited" {
		t.Fatalf("binary 2/2 even_odd must stay limited, got %+v", byID["arith.factor.even_odd"])
	}
	if byID["frac.basics.concept"].Status != "limited" {
		t.Fatalf("mixed 1 non-binary + 1 binary Yes/No frac.basics.concept must stay limited, got %+v", byID["frac.basics.concept"])
	}
	if byID["frac.ops.compare"].Status != "demonstrated" {
		t.Fatalf("binary 3/3 same-day frac.ops.compare expected demonstrated, got %+v", byID["frac.ops.compare"])
	}
	if byID["arith.factor.prime"].Status != "retained" {
		t.Fatalf("binary 3/3 >=7d arith.factor.prime expected retained, got %+v", byID["arith.factor.prime"])
	}
	if byID["arith.add.triple"].Status != "demonstrated" {
		t.Fatalf("non-binary 2/2 arith.add.triple expected demonstrated, got %+v", byID["arith.add.triple"])
	}

	// 2. Unit test grade4InterleaveQuizConcepts: never back-to-back, never duplicates Lantern,
	// preserves 1-concept quizzes at length 1.
	mkC := func(ids ...string) []*concepts.Concept {
		out := make([]*concepts.Concept, len(ids))
		for i, id := range ids {
			c := &concepts.Concept{ID: id}
			if id == productConcept {
				c.Prerequisites = []string{"arith.mult.tables"}
			}
			out[i] = c
		}
		return out
	}
	idsOf := func(cs []*concepts.Concept) string {
		out := make([]string, len(cs))
		for i, c := range cs {
			out[i] = c.ID
		}
		return strings.Join(out, ",")
	}
	if got := idsOf(grade4InterleaveQuizConcepts(mkC("arith.sub.zeros"))); got != "arith.sub.zeros" {
		t.Fatalf("1-concept quiz must stay length 1, got %s", got)
	}
	if got := idsOf(grade4InterleaveQuizConcepts(mkC("arith.sub.zeros", "arith.add.carry"))); got != "arith.sub.zeros,arith.add.carry,arith.sub.zeros,arith.add.carry" {
		t.Fatalf("2-concept interleaved quiz mismatch: got %s", got)
	}
	if got := idsOf(grade4InterleaveQuizConcepts(mkC("arith.sub.zeros", "arith.add.carry", "arith.round.thousands"))); got != "arith.sub.zeros,arith.add.carry,arith.round.thousands,arith.sub.zeros,arith.add.carry" {
		t.Fatalf("3-concept interleaved quiz mismatch: got %s", got)
	}
	gotLantern := grade4InterleaveQuizConcepts(mkC(productConcept, "arith.sub.zeros", "arith.add.carry"))
	lanternCount := 0
	for i, c := range gotLantern {
		if c.ID == productConcept {
			lanternCount++
		}
		if i > 0 && gotLantern[i-1].ID == c.ID {
			t.Fatalf("back-to-back duplicate %s in %s", c.ID, idsOf(gotLantern))
		}
	}
	if lanternCount != 1 {
		t.Fatalf("Lantern concept must never be duplicated in interleaved quiz, got %s", idsOf(gotLantern))
	}

	// 3. Live Grade 4 /api/quiz/session + /api/quiz/answer serves 2 distinct unseen items
	// for the top priority concept (never back-to-back) and earns "demonstrated" in export.
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	g := h.profile(t, true)
	id, tok := g.ID, g.Token
	for _, cid := range []string{"arith.add.triple", "arith.mult.tables"} {
		seedQuizLearned(t, h.db, id, cid, "PRACTICING", 0.6)
	}
	if err := h.db.AwardXP(id, 60, "test", "seed-interleaved-xp"); err != nil {
		t.Fatal(err)
	}
	startReq := httptest.NewRequest(http.MethodPost, "/api/quiz/session", strings.NewReader(`{}`))
	startReq.Header.Set("Content-Type", "application/json")
	startReq.Header.Set("Authorization", "Bearer "+tok)
	startReq.Header.Set("X-Guest-Token", tok)
	startRec := httptest.NewRecorder()
	h.mux.ServeHTTP(startRec, startReq)
	if startRec.Code != http.StatusOK {
		t.Fatalf("quiz start failed (%d): %s", startRec.Code, startRec.Body.String())
	}
	var qStart struct {
		SessionID string `json:"session_id"`
		Total     int    `json:"questions_total"`
		ConceptID string `json:"concept_id"`
		Question  string `json:"question"`
		WorkID    string `json:"work_id"`
	}
	if err := json.Unmarshal(startRec.Body.Bytes(), &qStart); err != nil {
		t.Fatal(err)
	}
	if qStart.Total != 4 {
		t.Fatalf("expected interleaved 2-concept quiz length 4 in Grade 4 mode, got %d", qStart.Total)
	}
	seenPrompts := map[string]map[string]bool{}
	var order []string
	curCID, curQ, curWork := qStart.ConceptID, qStart.Question, qStart.WorkID
	for step := 0; step < qStart.Total; step++ {
		if step > 0 && order[step-1] == curCID {
			t.Fatalf("back-to-back quiz concept %s in %v", curCID, order)
		}
		order = append(order, curCID)
		if seenPrompts[curCID] == nil {
			seenPrompts[curCID] = map[string]bool{}
		}
		if seenPrompts[curCID][curQ] {
			t.Fatalf("interleaved quiz repeated identical prompt %q for %s", curQ, curCID)
		}
		seenPrompts[curCID][curQ] = true

		ans, ok := vc2x2PureSolve(curCID, curQ)
		if !ok {
			t.Fatalf("could not solve quiz item %s: %q", curCID, curQ)
		}
		payload, _ := json.Marshal(map[string]any{
			"session_id": qStart.SessionID,
			"concept_id": curCID,
			"work_id":    curWork,
			"answer":     ans,
			"elapsed":    4.0,
		})
		aReq := httptest.NewRequest(http.MethodPost, "/api/quiz/answer", strings.NewReader(string(payload)))
		aReq.Header.Set("Content-Type", "application/json")
		aReq.Header.Set("Authorization", "Bearer "+tok)
		aReq.Header.Set("X-Guest-Token", tok)
		aRec := httptest.NewRecorder()
		h.mux.ServeHTTP(aRec, aReq)
		if aRec.Code != http.StatusOK {
			t.Fatalf("quiz answer step %d failed (%d): %s", step, aRec.Code, aRec.Body.String())
		}
		var aResp struct {
			Correct   bool   `json:"correct"`
			Done      bool   `json:"done"`
			ConceptID string `json:"concept_id"`
			Question  string `json:"question"`
			WorkID    string `json:"work_id"`
		}
		if err := json.Unmarshal(aRec.Body.Bytes(), &aResp); err != nil {
			t.Fatal(err)
		}
		if !aResp.Correct {
			t.Fatalf("quiz answer step %d graded wrong: %s (%q) ans=%s", step, curCID, curQ, ans)
		}
		curCID, curQ, curWork = aResp.ConceptID, aResp.Question, aResp.WorkID
	}
	atts, err := h.db.GetAttemptsForStudent(id)
	if err != nil {
		t.Fatal(err)
	}
	afterCov := grade4TopicCoverage(atts, time.Now().UTC())
	demoFound := 0
	for _, row := range afterCov {
		if (row.ConceptID == "arith.add.triple" || row.ConceptID == "arith.mult.tables") && row.Status == "demonstrated" {
			demoFound++
		}
	}
	if demoFound != 2 {
		t.Fatalf("expected both interleaved non-binary concepts to reach demonstrated (2/2 unseen), got %d", demoFound)
	}

	// 4. Flag-off /api/quiz/session keeps upstream 1-item-per-concept length (2, not 4).
	hOff, _ := durableFixture(t, true)
	hOff.app.grade4 = false
	gOff := hOff.profile(t, true)
	offID, offTok := gOff.ID, gOff.Token
	for _, cid := range []string{"arith.add.triple", "arith.mult.tables"} {
		seedQuizLearned(t, hOff.db, offID, cid, "PRACTICING", 0.6)
	}
	if err := hOff.db.AwardXP(offID, 60, "test", "seed-flag-off-xp"); err != nil {
		t.Fatal(err)
	}
	offReq := httptest.NewRequest(http.MethodPost, "/api/quiz/session", strings.NewReader(`{}`))
	offReq.Header.Set("Content-Type", "application/json")
	offReq.Header.Set("Authorization", "Bearer "+offTok)
	offReq.Header.Set("X-Guest-Token", offTok)
	offRec := httptest.NewRecorder()
	hOff.mux.ServeHTTP(offRec, offReq)
	if offRec.Code != http.StatusOK {
		t.Fatalf("flag-off quiz start failed (%d): %s", offRec.Code, offRec.Body.String())
	}
	var offStart struct {
		Total int `json:"questions_total"`
	}
	if err := json.Unmarshal(offRec.Body.Bytes(), &offStart); err != nil {
		t.Fatal(err)
	}
	if offStart.Total != 2 {
		t.Fatalf("flag-off 2-concept quiz must keep upstream length 2, got %d", offStart.Total)
	}
}

func TestGrade4Stage3AtlasSlice1Lessons(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	g := h.profile(t, true)
	id, tok := g.ID, g.Token

	for _, tc := range []struct {
		cid     string
		wantSVG string
		wantKPs int
		prereqs []string
	}{
		{"arith.word.comparison", "/diagrams/arithmetic/word-comparison-nightfall.svg", 3, []string{"arith.mult.double", "arith.div.partial_quotients"}},
		{"arith.word.multi_step", "/diagrams/arithmetic/word-multi-step-nightfall.svg", 4, []string{"arith.mult.double", "arith.div.interpret_remainder", "arith.sub.zeros"}},
		{"prealg.func.rule", "/diagrams/arithmetic/pattern-rule-nightfall.svg", 3, []string{"arith.sub.borrow", "arith.mult.double", "arith.factor.even_odd"}},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/kp", nil)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s /kp status=%d body=%s", tc.cid, rec.Code, rec.Body.String())
		}
		var body struct {
			ConceptID string `json:"concept_id"`
			Diagram   string `json:"diagram"`
			KPs       []struct {
				Label         string `json:"label"`
				ThinkPrompt   string `json:"think_prompt"`
				WorkedExample string `json:"worked_example"`
			} `json:"kps"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.KPs) != tc.wantKPs || body.Diagram != tc.wantSVG {
			t.Fatalf("%s expected %d KPs and diagram %s, got %d KPs and %q", tc.cid, tc.wantKPs, tc.wantSVG, len(body.KPs), body.Diagram)
		}
		if tc.cid == "arith.word.multi_step" {
			kp4 := strings.ToLower(body.KPs[3].Label + " " + body.KPs[3].ThinkPrompt + " " + body.KPs[3].WorkedExample)
			if !strings.Contains(kp4, "equation") && !strings.Contains(kp4, "letter") {
				t.Fatalf("arith.word.multi_step KP 4 should cover 4.OA.3 letter-for-unknown equations, got %+v", body.KPs[3])
			}
		}
		for idx, kp := range body.KPs {
			if strings.TrimSpace(kp.ThinkPrompt) == "" || strings.TrimSpace(kp.WorkedExample) == "" {
				t.Fatalf("%s KP %d missing ThinkPrompt or WorkedExample", tc.cid, idx+1)
			}
			if strings.Contains(strings.ToLower(kp.ThinkPrompt+kp.WorkedExample), "parity") {
				t.Fatalf("%s KP %d leaked 'parity' jargon", tc.cid, idx+1)
			}
		}

		// TOPIC_LOCKED before prerequisites are satisfied.
		lockReq := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/practice?student_id="+id+"&count=1&kp_ordinal=1", nil)
		lockReq.Header.Set("Authorization", "Bearer "+tok)
		lockReq.Header.Set("X-Guest-Token", tok)
		lockRec := httptest.NewRecorder()
		h.mux.ServeHTTP(lockRec, lockReq)
		if lockRec.Code != http.StatusForbidden {
			t.Fatalf("%s expected 403 TOPIC_LOCKED before prereqs, got %d", tc.cid, lockRec.Code)
		}
		for _, pre := range tc.prereqs {
			if !strings.Contains(lockRec.Body.String(), pre) {
				t.Fatalf("%s TOPIC_LOCKED missing prerequisite %s: %s", tc.cid, pre, lockRec.Body.String())
			}
		}
	}
}

func TestGrade4Stage3AtlasSlice2Lessons(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	g := h.profile(t, true)
	id, tok := g.ID, g.Token

	for _, tc := range []struct {
		cid     string
		wantSVG string
		wantKPs int
		prereqs []string
	}{
		{"arith.dec.add", "/diagrams/arithmetic/dec-tenths-hundredths-nightfall.svg", 3, []string{"arith.dec.intro", "frac.basics.equivalent", "frac.add.same"}},
		{"prealg.measure.convert", "/diagrams/arithmetic/measure-convert-nightfall.svg", 4, []string{"arith.mult.double", "arith.place.thousands", "arith.time.elapsed", "arith.sub.zeros", "arith.add.four_digit"}},
		{"stat.data.line_plot", "/diagrams/arithmetic/stat-line-plot-nightfall.svg", 4, []string{"frac.basics.number_line", "frac.mixed.add", "frac.mixed.sub"}},
		{"geo.basic.angle_measure", "/diagrams/arithmetic/geo-angle-measure-nightfall.svg", 3, []string{"geo.basic.angles"}},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/kp", nil)
		rec := httptest.NewRecorder()
		h.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s /kp status=%d body=%s", tc.cid, rec.Code, rec.Body.String())
		}
		var body struct {
			ConceptID string `json:"concept_id"`
			Diagram   string `json:"diagram"`
			KPs       []struct {
				Label         string `json:"label"`
				ThinkPrompt   string `json:"think_prompt"`
				WorkedExample string `json:"worked_example"`
			} `json:"kps"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.KPs) != tc.wantKPs || body.Diagram != tc.wantSVG {
			t.Fatalf("%s expected %d KPs and diagram %s, got %d KPs and %q", tc.cid, tc.wantKPs, tc.wantSVG, len(body.KPs), body.Diagram)
		}
		for idx, kp := range body.KPs {
			if strings.TrimSpace(kp.ThinkPrompt) == "" || strings.TrimSpace(kp.WorkedExample) == "" {
				t.Fatalf("%s KP %d missing ThinkPrompt or WorkedExample", tc.cid, idx+1)
			}
		}
		if tc.cid == "prealg.measure.convert" {
			kp4 := strings.ToLower(body.KPs[3].Label + " " + body.KPs[3].ThinkPrompt + " " + body.KPs[3].WorkedExample)
			if !strings.Contains(kp4, "table") {
				t.Fatalf("prealg.measure.convert KP 4 should cover 4.MD.1 conversion tables, got %+v", body.KPs[3])
			}
		}
		if tc.cid == "stat.data.line_plot" {
			kp4 := strings.ToLower(body.KPs[3].Label + " " + body.KPs[3].ThinkPrompt + " " + body.KPs[3].WorkedExample)
			if !strings.Contains(kp4, "categorical") && !strings.Contains(kp4, "numerical") && !strings.Contains(kp4, "bar graph") {
				t.Fatalf("stat.data.line_plot KP 4 should cover NC.4.MD.4 whole-number data / survey / bar graph, got %+v", body.KPs[3])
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

		// TOPIC_LOCKED before prerequisites are satisfied.
		lockReq := httptest.NewRequest(http.MethodGet, "/api/lessons/"+tc.cid+"/practice?student_id="+id+"&count=1&kp_ordinal=1", nil)
		lockReq.Header.Set("Authorization", "Bearer "+tok)
		lockReq.Header.Set("X-Guest-Token", tok)
		lockRec := httptest.NewRecorder()
		h.mux.ServeHTTP(lockRec, lockReq)
		if lockRec.Code != http.StatusForbidden {
			t.Fatalf("%s expected 403 TOPIC_LOCKED before prereqs, got %d", tc.cid, lockRec.Code)
		}
		for _, pre := range tc.prereqs {
			if !strings.Contains(lockRec.Body.String(), pre) {
				t.Fatalf("%s TOPIC_LOCKED missing prerequisite %s: %s", tc.cid, pre, lockRec.Body.String())
			}
		}
	}
}

func TestGrade4SweepSliceBLessonsAndSVGs(t *testing.T) {
	// 1. Verify upgraded fraction lessons have full ThinkPrompt + KP counts.
	for _, tc := range []struct {
		cid     string
		wantKPs int
	}{
		{"frac.add.same", 3},
		{"frac.sub.same", 2},
		{"frac.mult.whole", 3},
	} {
		def, ok := grade4ReviewedLessons[tc.cid]
		if !ok {
			t.Fatalf("missing Grade 4 lesson %s", tc.cid)
		}
		if len(def.KPs) != tc.wantKPs {
			t.Fatalf("%s expected %d KPs, got %d", tc.cid, tc.wantKPs, len(def.KPs))
		}
		for i, kp := range def.KPs {
			if strings.TrimSpace(kp.ThinkPrompt) == "" || strings.TrimSpace(kp.WorkedExample) == "" {
				t.Fatalf("%s KP %d missing ThinkPrompt or WorkedExample", tc.cid, i+1)
			}
		}
	}
	if addKP2 := grade4ReviewedLessons["frac.add.same"].KPs[1].WorkedExample; strings.Contains(addKP2, "Any fraction can be") || !strings.Contains(addKP2, "into eighths in more than one way. The numerators must add to $5$") {
		t.Fatalf("frac.add.same KP 2 must avoid false 'Any fraction' decomposition claim: %q", addKP2)
	}
	if mulKP2 := grade4ReviewedLessons["frac.mult.whole"].KPs[1].ThinkPrompt; !strings.Contains(mulKP2, "more than 1 full cup") {
		t.Fatalf("frac.mult.whole KP 2 ThinkPrompt should invite fresh estimate: %q", mulKP2)
	}

	// 2. Verify the worked-example <-> diagram alignment bridges and 2-digit comparison KP 3.
	for _, tc := range []struct {
		cid, needle string
		kpIdx       int
	}{
		{"frac.mixed.add", `2\frac{3}{5} + 1\frac{4}{5}`, 1},
		{"frac.mixed.sub", `4\frac{1}{5} - 1\frac{3}{5}`, 1},
		{"arith.word.comparison", `$84$ crates`, 2},
		{"arith.sub.zeros", `diagram for **$400 - 158$**`, 0},
		{"arith.div.long", `2{,}418 \div 6 = 403`, 0},
		{"arith.mult.triple", `2{,}305 \times 4 = 9{,}220`, 0},
		{"arith.ops.compensation", `In the diagram`, 0},
		{"arith.factor.multiple", `bottom panel of the diagram`, 0},
		{"arith.round.thousands", `in the diagram`, 0},
		{"frac.ops.compare", `in the diagram`, 0},
	} {
		def, ok := grade4ReviewedLessons[tc.cid]
		if !ok || tc.kpIdx >= len(def.KPs) {
			t.Fatalf("missing lesson/KP for %s[%d]", tc.cid, tc.kpIdx)
		}
		if !strings.Contains(def.KPs[tc.kpIdx].WorkedExample, tc.needle) {
			t.Fatalf("%s KP %d missing diagram alignment needle %q", tc.cid, tc.kpIdx+1, tc.needle)
		}
	}
	if strings.Contains(grade4ReviewedLessons["arith.word.comparison"].KPs[2].WorkedExample, "144") {
		t.Fatalf("arith.word.comparison KP 3 still contains old 3-digit 144 worked example")
	}

	// 3. Verify every Nightfall SVG has min font-size >= 13.5.
	matches, err := filepath.Glob(filepath.Join("..", "..", "web", "next-app", "public", "diagrams", "arithmetic", "*-nightfall.svg"))
	if err != nil || len(matches) < 70 {
		t.Fatalf("expected >=70 Nightfall SVGs, got %d (err=%v)", len(matches), err)
	}
	fsRe := regexp.MustCompile(`font-size="([0-9.]+)"`)
	for _, path := range matches {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fsRe.FindAllStringSubmatch(string(raw), -1) {
			v, err := strconv.ParseFloat(m[1], 64)
			if err == nil && v < 13.5 {
				t.Fatalf("SVG %s has tiny font-size=%q (< 13.5)", filepath.Base(path), m[1])
			}
		}
	}
}

func TestGrade4EndStateAndPostMissRetention(t *testing.T) {
	// 1. Exact Seat 2 blind-audit counterexample: failed 1/2 quiz (11-22), later practice miss (12-05),
	//    1 fresh review (12-07) + 1 recycled practice MC stem (12-13) MUST NOT claim "retained".
	day := func(d int) time.Time {
		return time.Date(2026, 11, 12, 12, 0, 0, 0, time.UTC).Add(time.Duration(d) * 24 * time.Hour)
	}
	nowRef := day(40)
	findTopic := func(rows []reviewedTopicSummary, cid string) reviewedTopicSummary {
		for _, r := range rows {
			if r.ConceptID == cid {
				return r
			}
		}
		t.Fatalf("missing topic %s", cid)
		return reviewedTopicSummary{}
	}
	mcStem := "In the expression 7 + 5 x 3, which calculation must you do first?\n\nA) 5 x 3\n\nB) 7 + 5"
	mcStemShuffled := "In the expression 7 + 5 x 3, which calculation must you do first?\n\nA) 7 + 5\n\nB) 5 x 3"
	rowsL4 := grade4TopicCoverage([]storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.order_ops.basic", Source: "quiz", Correct: false, Timestamp: day(10), Question: "Evaluate: 57 - 3 x 2"},
		{ID: 2, ConceptID: "arith.order_ops.basic", Source: "quiz", Correct: true, Timestamp: day(10), Question: "Which expression matches 5 plus 4 crates of 6?"},
		{ID: 3, ConceptID: "arith.order_ops.basic", Source: "practice", Correct: false, Timestamp: day(23), Question: "Evaluate: 6 x 7 - 2"},
		{ID: 4, ConceptID: "arith.order_ops.basic", Source: "practice", Correct: true, Timestamp: day(24), Question: mcStem},
		{ID: 5, ConceptID: "arith.order_ops.basic", Source: "review", Correct: true, Timestamp: day(25), Question: "Evaluate: 15 + 7 x 4"},
		{ID: 6, ConceptID: "arith.order_ops.basic", Source: "review", Correct: true, Timestamp: day(31), Question: mcStemShuffled},
	}, nowRef)
	if got := findTopic(rowsL4, "arith.order_ops.basic"); got.Status == "retained" || got.Status == "demonstrated" {
		t.Fatalf("intervening practice miss + recycled stem must not claim retained/demonstrated, got %+v", got)
	}

	// 2. Same-sitting failed quiz guard (even without later practice miss): partial pass inside a
	//    failed quiz (same timestamp as quiz miss) cannot anchor a 7-day retention window.
	rowsSameQuiz := grade4TopicCoverage([]storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.order_ops.basic", Source: "quiz", Correct: true, Timestamp: day(1), Question: "Evaluate: 2 + 3 x 4"},
		{ID: 2, ConceptID: "arith.order_ops.basic", Source: "quiz", Correct: true, Timestamp: day(2), Question: "Evaluate: 3 + 4 x 5"},
		{ID: 3, ConceptID: "arith.order_ops.basic", Source: "quiz", Correct: false, Timestamp: day(10), Question: "Evaluate: 57 - 3 x 2"},
		{ID: 4, ConceptID: "arith.order_ops.basic", Source: "quiz", Correct: true, Timestamp: day(10), Question: "Evaluate: 12 + 3 x 5"},
		{ID: 5, ConceptID: "arith.order_ops.basic", Source: "review", Correct: true, Timestamp: day(25), Question: "Evaluate: 15 + 7 x 4"},
	}, nowRef)
	if got := findTopic(rowsSameQuiz, "arith.order_ops.basic"); got.Status == "retained" {
		t.Fatalf("partial pass in same failed quiz sitting must not anchor retained, got %+v", got)
	}

	// 3. Positive control: practice miss followed by 2 fresh independent successes >= 7 days apart -> retained.
	rowsPos := grade4TopicCoverage([]storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.sub.zeros", Source: "practice", Correct: false, Timestamp: day(1), Question: "300 - 145 = ?"},
		{ID: 2, ConceptID: "arith.sub.zeros", Source: "quiz", Correct: true, Timestamp: day(4), Question: "400 - 172 = ?"},
		{ID: 3, ConceptID: "arith.sub.zeros", Source: "review", Correct: true, Timestamp: day(12), Question: "500 - 238 = ?"},
	}, nowRef)
	if got := findTopic(rowsPos, "arith.sub.zeros"); got.Status != "retained" {
		t.Fatalf("two fresh delayed successes strictly after practice miss should be retained, got %+v", got)
	}

	// 3b. Recycled-stem accuracy inflation guard (Seat 2 cert2 counterexample):
	//     5 fresh passes + 2 misses (71.4% fresh) diluted by 2 recycled-stem passes to 7/9 (77.8% raw)
	//     MUST report "mixed", not "demonstrated".
	rowsRecycledAcc := grade4TopicCoverage([]storage.AttemptEntry{
		{ID: 1, ConceptID: "arith.time.elapsed", Source: "practice", Correct: true, Timestamp: day(6), Question: "Music practice starts at 4:40 p.m. and lasts 35 minutes. When does it end?"},
		{ID: 2, ConceptID: "arith.time.elapsed", Source: "quiz", Correct: true, Timestamp: day(9), Question: "A boat race ends at 10:20 a.m. after lasting 45 minutes. When did it start?"},
		{ID: 3, ConceptID: "arith.time.elapsed", Source: "quiz", Correct: true, Timestamp: day(9), Question: "A workshop session starts at 9:25 a.m. and ends at 9:50 a.m. How long?"},
		{ID: 4, ConceptID: "arith.time.elapsed", Source: "review", Correct: false, Timestamp: day(10), Question: "A workshop session starts at 5:40 p.m. and ends at 6:10 p.m. How long?"},
		{ID: 5, ConceptID: "arith.time.elapsed", Source: "review", Correct: true, Timestamp: day(10), Question: "A workshop session starts at 6:45 a.m. and ends at 7:05 a.m. How long?"},
		{ID: 6, ConceptID: "arith.time.elapsed", Source: "review", Correct: true, Timestamp: day(11), Question: "Music practice starts at 4:40 p.m. and lasts 35 minutes. When does it end?"},
		{ID: 7, ConceptID: "arith.time.elapsed", Source: "review", Correct: true, Timestamp: day(22), Question: "A boat race ends at 10:20 a.m. after lasting 45 minutes. When did it start?"},
		{ID: 8, ConceptID: "arith.time.elapsed", Source: "review", Correct: false, Timestamp: day(33), Question: "A workshop session starts at 5:35 a.m. and ends at 6:20 a.m. How long?"},
		{ID: 9, ConceptID: "arith.time.elapsed", Source: "review", Correct: true, Timestamp: day(33), Question: "A workshop session starts at 10:30 a.m. and ends at 11:15 a.m. How long?"},
		{ID: 10, ConceptID: "arith.time.elapsed", Source: "review", Correct: true, Timestamp: day(34), Question: "A workshop session starts at 2:50 p.m. and ends at 3:20 p.m. How long?"},
	}, nowRef)
	if got := findTopic(rowsRecycledAcc, "arith.time.elapsed"); got.Status != "mixed" {
		t.Fatalf("recycled passes must not inflate 5/7 (71.4%%) fresh accuracy above 75%%, want mixed got %+v", got)
	}

	// 4. refineGrade4EndState: "mastered" vs "cleared" vs non-inflation on Attempts > 0 unmastered row.
	h := openVCHost(t, filepath.Join(t.TempDir(), "endstate.db"))
	defer h.db.Close()
	st, err := h.db.CreateStudent("endstate-learner")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	allApproved := append([]string{productConcept}, func() []string {
		ids := make([]string, 0, len(grade4ReviewedTopicOrder))
		for _, tp := range grade4ReviewedTopicOrder {
			ids = append(ids, tp.id)
		}
		return ids
	}()...)
	for _, cid := range allApproved {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: st.ID, ConceptID: cid, Status: "MASTERED", Streak: 10, Attempts: 10, SM2EFactor: 2.5, MasteredAt: &now, LastAttempted: &now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	pMastered := &scheduler.Recommendation{ID: "graph"}
	h.app.refineGrade4EndState(st.ID, pMastered, "")
	if pMastered.Badge != grade4PracticeCaughtUp || strings.Contains(pMastered.Detail, "mastered") || !strings.Contains(pMastered.Detail, "on your own") {
		t.Fatalf("all-mastered end state mismatch: %+v", pMastered)
	}
	// Replace one Grade 1-3 foundation with placement-inferred -> "Assigned Grade 4 path complete for now"
	// stating exact mastered vs earlier foundations on placement (never falsely calling all topics "cleared").
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: true, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	pCoreDone := &scheduler.Recommendation{ID: "graph"}
	h.app.refineGrade4EndState(st.ID, pCoreDone, "")
	if pCoreDone.Badge != "Assigned Grade 4 path complete for now" || !strings.Contains(pCoreDone.Detail, "earlier foundation") || !strings.Contains(pCoreDone.Detail, "parent decision") {
		t.Fatalf("all-core-mastered + foundation-placement end state mismatch: %+v", pCoreDone)
	}
	// Replace one core Grade 4 skill with placement-inferred pending confirmation -> states core pending count.
	futureDue := now.AddDate(0, 0, 14)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "arith.round.thousands", Status: "PRACTICING", PlacementSeeded: true, IsProvisional: true, Streak: 0, Attempts: 0, SM2EFactor: 2.5, LastAttempted: &now, NextReviewDue: &futureDue,
	}); err != nil {
		t.Fatal(err)
	}
	pCorePending := &scheduler.Recommendation{ID: "graph"}
	h.app.refineGrade4EndState(st.ID, pCorePending, "")
	if pCorePending.Badge != "Assigned Grade 4 path complete for now" || !strings.Contains(pCorePending.Detail, "1 core skill from the starting check") {
		t.Fatalf("core-pending-confirmation end state mismatch: %+v", pCorePending)
	}
	// Restore core topic and replace foundation with failed-then-practiced (Attempts=3, no LastReviewed) -> MUST NOT claim course/path complete.
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "arith.round.thousands", Status: "MASTERED", Streak: 10, Attempts: 10, SM2EFactor: 2.5, MasteredAt: &now, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: st.ID, ConceptID: "arith.add.single", Status: "PRACTICING", PlacementSeeded: true, Streak: 3, Attempts: 3, WeaknessScore: 0.1, SM2EFactor: 2.5, LastAttempted: &now,
	}); err != nil {
		t.Fatal(err)
	}
	pIncomplete := &scheduler.Recommendation{ID: "graph"}
	h.app.refineGrade4EndState(st.ID, pIncomplete, "")
	if pIncomplete.Badge == "Grade 4 course complete" || pIncomplete.Badge == "Assigned Grade 4 path complete for now" {
		t.Fatalf("unmastered Attempts>0 row must not claim course or path complete: %+v", pIncomplete)
	}
}

// TestGrade4ConflictingPlacementFollowUp reproduces the exact 24b08bac QA blocker:
// a learner answers 83 x 8 -> 643 (missing ones multiplication) then 20 x 3 -> 60
// in placement, and verifies BOTH native follow-up outcomes:
//   - Slip branch: immediate fresh nonzero-ones lesson check (no compulsory reteaching)
//     permits progress once solved.
//   - Repeated misconception branch: missing the nonzero-ones check with the same
//     shortcut (4 x 20 + 3 = 83 for 4 x 23) surfaces targeted guided support.
func TestGrade4ConflictingPlacementFollowUp(t *testing.T) {
	setupConflicting := func(t *testing.T) (*Server, *http.ServeMux, string, string) {
		t.Helper()
		s, mux, token, id := lessonFixture(t)
		// Reset arith.mult.double and its prerequisite chain to UNSEEN so ApplyGoalResults
		// seeds realistic placement: prerequisites passed fast, while arith.mult.double
		// had conflicting evidence (83 x 8 -> 643 miss, then 20 x 3 -> 60 fast pass).
		prereqIDs := []string{
			"arith.add.single", "arith.add.double", "arith.add.carry", "arith.place.tens",
			"arith.mult.concept", "arith.mult.2_5_10", "arith.mult.tables",
		}
		for _, cid := range append(append([]string{}, prereqIDs...), productConcept) {
			if err := s.repo.UpsertProgress(&storage.ConceptProgress{
				StudentID: id, ConceptID: cid, Status: "UNSEEN", SM2EFactor: 2.5,
			}); err != nil {
				t.Fatal(err)
			}
		}
		now := time.Now().UTC()
		diagSessRec, err := s.repo.CreateSession(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range []storage.AttemptEntry{
			{SessionID: diagSessRec.ID, StudentID: id, ConceptID: productConcept, Question: "What is 83 × 8?", Expected: "664", Answer: "643", Correct: false, Source: "diagnostic", Timestamp: now},
			{SessionID: diagSessRec.ID, StudentID: id, ConceptID: productConcept, Question: "What is 20 × 3?", Expected: "60", Answer: "60", Correct: true, Source: "diagnostic", Timestamp: now},
		} {
			if _, err := s.repo.RecordAttempt(a); err != nil {
				t.Fatal(err)
			}
		}
		diagAttempts := make([]diagnostic.Attempt, 0, len(prereqIDs)+2)
		for _, cid := range prereqIDs {
			diagAttempts = append(diagAttempts, diagnostic.Attempt{ConceptID: cid, Correct: true, Fast: true})
		}
		diagAttempts = append(diagAttempts,
			diagnostic.Attempt{ConceptID: productConcept, Correct: false, Fast: false},
			diagnostic.Attempt{ConceptID: productConcept, Correct: true, Fast: true},
		)
		if err := s.eng.ApplyGoalResults(id, &diagnostic.Session{Attempts: diagAttempts}); err != nil {
			t.Fatalf("ApplyGoalResults: %v", err)
		}
		return s, mux, token, id
	}

	// Branch A: slip -> immediate fresh nonzero-ones check succeeds without compulsory reteaching.
	t.Run("slip-clears-without-compulsory-reteach", func(t *testing.T) {
		s, mux, token, id := setupConflicting(t)
		rec, err := s.studyNext(id, nil)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Primary == nil || rec.Primary.ConceptID != productConcept {
			t.Fatalf("conflicting placement must surface %s next, got %+v", productConcept, rec.Primary)
		}
		// Visible "Take lesson check" must be immediately available without forced reteaching.
		forms, err := s.availableLanternForms(id)
		if err != nil || len(forms) == 0 {
			t.Fatalf("expected immediate fresh Lantern check after conflicting placement, forms=%v err=%v", forms, err)
		}
		if forms[0].Dimension != quiz.Calculation || forms[0].Width%10 == 0 {
			t.Fatalf("first follow-up form must test nonzero ones, got %+v", forms[0])
		}
		res := openLessonCheck(t, mux, token)
		item := lanternMapField(res, "lesson")
		prompt, _ := item["prompt"].(string)
		rows, width, ok := quiz.LanternProduct(prompt)
		if !ok || width%10 == 0 {
			t.Fatalf("served calculation check must test nonzero ones, got %q", prompt)
		}
		// Solve all 3 independent dimensions cleanly without entering guided reteaching.
		res = answerLesson(t, mux, token, res, strconv.Itoa(rows*width))
		if lanternBool(res, "done") {
			t.Fatalf("expected reasoning and application dimensions next: %v", res)
		}
		choice, counts := fiveRowsChoice(t, res)
		res = quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, res, "", choice, counts...), token)
		item = lanternMapField(res, "lesson")
		appPrompt, _ := item["prompt"].(string)
		var appAns string
		for _, f := range quiz.LanternForms {
			if f.Prompt() == appPrompt {
				appAns = strconv.Itoa(f.Rows * f.Width)
				break
			}
		}
		if appAns == "" {
			t.Fatalf("unmatched application prompt %q", appPrompt)
		}
		res = answerLesson(t, mux, token, res, appAns)
		if !lanternBool(res, "done") {
			t.Fatalf("expected clean completion after fresh nonzero-ones check, got %v", res)
		}
		attempts, err := s.repo.GetAttemptsForStudent(id)
		if err != nil {
			t.Fatal(err)
		}
		if !quiz.EvidenceForLantern(attempts).Complete() {
			t.Fatalf("expected complete Lantern evidence after passing fresh check")
		}
		nextRec, err := s.studyNext(id, nil)
		if err != nil {
			t.Fatal(err)
		}
		if nextRec.Primary != nil && nextRec.Primary.ConceptID == productConcept {
			t.Fatalf("after passing fresh check, learner must advance past %s, got %+v", productConcept, nextRec.Primary)
		}
	})

	// Branch B: repeated structural miss (forgetting to multiply ones) surfaces targeted support.
	t.Run("repeated-misconception-surfaces-targeted-support", func(t *testing.T) {
		_, mux, token, _ := setupConflicting(t)
		res := openLessonCheck(t, mux, token)
		item := lanternMapField(res, "lesson")
		prompt, _ := item["prompt"].(string)
		rows, width, ok := quiz.LanternProduct(prompt)
		if !ok || width%10 == 0 {
			t.Fatalf("served calculation check must test nonzero ones, got %q", prompt)
		}
		// Apply the exact same misconception: multiply tens only and add raw ones (e.g. 4 x 20 + 3 = 83).
		wrongOnes := rows*(width/10*10) + (width % 10)
		miss := answerLesson(t, mux, token, res, strconv.Itoa(wrongOnes))
		if lanternBool(miss, "correct") {
			t.Fatalf("misconception answer %d for %q must be rejected", wrongOnes, prompt)
		}
		lesson := lanternMapField(miss, "lesson")
		if lesson == nil {
			t.Fatalf("expected guided practice response after repeated miss: %v", miss)
		}
		if phase, _ := lesson["phase"].(string); phase != "practice" {
			t.Fatalf("expected phase=practice targeted support after repeated miss, got %q (%v)", phase, lesson)
		}
		guidance, _ := lesson["guidance"].(string)
		if !strings.Contains(guidance, strconv.Itoa(width/10*10)) || !strings.Contains(guidance, strconv.Itoa(width%10)) {
			t.Fatalf("expected targeted tens/ones guidance naming %d and %d, got %q", width/10*10, width%10, guidance)
		}
	})
}

func TestGrade4NarrowAnswerGuardAndExpandedPools(t *testing.T) {
	// 1. Narrow-answer formats (near_doubles KP 2 gap 1|2 and add.four_digit KP 2 trade count)
	// must be classified as narrow/binary so 2 lucky guesses stay "limited" and 3 fresh pass.
	if !grade4IsBinaryChoiceItem("arith.ops.near_doubles", "How much more than the double \\(9 + 9\\) is \\(9 + 10\\)? (enter a number)") {
		t.Fatal("expected near_doubles KP 2 gap prompt to require 3 fresh independent checks")
	}
	if grade4IsBinaryChoiceItem("arith.ops.near_doubles", "What is \\(9 + 10\\)? (enter a number)") {
		t.Fatal("ordinary near_doubles sum should remain standard non-binary")
	}
	if !grade4IsBinaryChoiceItem("arith.add.four_digit", "In 2,418 + 1,355, how many columns need a trade? (enter a number)") {
		t.Fatal("expected add.four_digit trade-count prompt to require 3 fresh independent checks")
	}
	if grade4IsBinaryChoiceItem("arith.add.four_digit", "What is 2,418 + 1,355?") {
		t.Fatal("ordinary add.four_digit sum should remain standard non-binary")
	}

	base := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	twoNarrow := []storage.AttemptEntry{
		{ConceptID: "arith.ops.near_doubles", Question: "How much more than the double \\(9 + 9\\) is \\(9 + 10\\)? (enter a number)", Correct: true, Source: "quiz", Timestamp: base},
		{ConceptID: "arith.ops.near_doubles", Question: "How much more than the double \\(11 + 11\\) is \\(11 + 13\\)? (enter a number)", Correct: true, Source: "review", Timestamp: base.Add(24 * time.Hour)},
	}
	for _, row := range grade4TopicCoverage(twoNarrow, base.Add(48*time.Hour)) {
		if row.ConceptID == "arith.ops.near_doubles" && row.Status != "limited" {
			t.Fatalf("2 narrow near_doubles checks must stay limited, got %q", row.Status)
		}
	}
	threeNarrow := append(twoNarrow, storage.AttemptEntry{
		ConceptID: "arith.ops.near_doubles", Question: "How much more than the double \\(14 + 14\\) is \\(14 + 15\\)? (enter a number)", Correct: true, Source: "review", Timestamp: base.Add(48 * time.Hour),
	})
	for _, row := range grade4TopicCoverage(threeNarrow, base.Add(72*time.Hour)) {
		if row.ConceptID == "arith.ops.near_doubles" && row.Status != "demonstrated" {
			t.Fatalf("3 fresh narrow near_doubles checks must reach demonstrated, got %q", row.Status)
		}
	}

	// 2. Check the variety a learner can receive through the registry.
	reg := generator.NewRegistry()
	genall.Register(reg)
	type poolTarget struct {
		cid     string
		kp      int
		minUniq int
	}
	targets := []poolTarget{
		{"arith.ops.doubling_halving", 1, 45},
		{"arith.ops.doubling_halving", 2, 45},
		{"arith.ops.doubling_halving", 3, 45},
		{"arith.ops.making_ten", 1, 70},
		{"arith.ops.making_ten", 2, 90},
		{"arith.ops.making_ten", 3, 90},
		{"geo.transform.symmetry", 1, 90},
		// KP 2 intentionally replaced fake cm side-length swaps with authentic,
		// unworked Grade 4 shapes and 24 unworked block capital letters (B-R, T-Z;
		// A and S are reserved for the KP 2 ThinkPrompt).
		{"geo.transform.symmetry", 2, 40},
		// KP 1 is intentionally bounded to 1- and 2-whole hundred-grid capacity
		// (1..9 and 11..19 tenths, symmetrically excluding worked examples and
		// ThinkPrompts in both directions): exact 24 distinct stems (12 per direction).
		{"arith.dec.add", 1, 24},
		{"arith.factor.find", 1, 60},
		{"arith.factor.find", 2, 70},
	}
	for _, tc := range targets {
		seen := map[string]bool{}
		draws := 400
		if tc.cid == "geo.transform.symmetry" && tc.kp == 2 {
			// A one-line shape has only a 1/72 chance per draw. Use the
			// letter check's sample size. TestGrade4SymmetryCountPool also
			// checks all 41 prompts without depending on chance.
			draws = 1200
		}
		for i := 0; i < draws; i++ {
			p, err := reg.GenerateContext(tc.cid, generator.GeneratorContext{
				Difficulty: 0.5,
				Seed:       int64(71000 + tc.kp*1000 + i),
				KPOrdinal:  tc.kp,
				Grade4:     true,
			})
			if err != nil {
				t.Fatalf("%s kp=%d generate: %v", tc.cid, tc.kp, err)
			}
			seen[generator.QuestionStem(p.Question)] = true
		}
		t.Logf("pool variety: %s KP %d -> %d distinct stems in %d draws", tc.cid, tc.kp, len(seen), draws)
		if len(seen) < tc.minUniq {
			t.Errorf("%s KP %d distinct stems = %d, want >= %d", tc.cid, tc.kp, len(seen), tc.minUniq)
		}
	}

	// 2b. Verify arith.dec.add KP 1 exact two-grid structure: 12 tenths->hundredths +
	// 12 hundredths->tenths = 24 distinct visible stems matching generator facts and answers,
	// both sides of 1 whole (<1 and >1), worked/ThinkPrompt exclusions honored symmetrically
	// in both directions and every item within 2-whole grid capacity.
	decT2HProper := map[int]bool{}
	decT2HImproper := map[int]bool{}
	decH2TProper := map[int]bool{}
	decH2TImproper := map[int]bool{}
	seenDecStems := map[string]bool{}
	excludedBothDirs := map[int]bool{3: true, 4: true, 5: true, 7: true, 10: true, 12: true, 14: true}
	excludedT2H := excludedBothDirs
	excludedH2T := excludedBothDirs
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("arith.dec.add", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(79000 + i),
			KPOrdinal:  1,
			Grade4:     true,
		})
		if err != nil {
			t.Fatalf("arith.dec.add kp=1 structural check: %v", err)
		}
		a, err := strconv.Atoi(p.Facts["a"])
		if err != nil || a < 1 || a > 19 || a == 10 {
			t.Fatalf("arith.dec.add KP 1 exceeded 2-whole non-whole grid capacity (a=%q): %q", p.Facts["a"], p.Question)
		}
		stem := generator.QuestionStem(p.Question)
		seenDecStems[stem] = true
		switch p.Facts["kind"] {
		case "tenths_to_hundredths":
			wantStem := fmt.Sprintf("Write %d/10 as an equivalent fraction with denominator 100.", a)
			wantAns := fmt.Sprintf("%d/100", a*10)
			if stem != wantStem || p.Answer != wantAns {
				t.Fatalf("arith.dec.add KP 1 tenths->hundredths stem/answer mismatch: got (%q, %q), want (%q, %q)", stem, p.Answer, wantStem, wantAns)
			}
			if excludedT2H[a] {
				t.Fatalf("arith.dec.add KP 1 tenths->hundredths leaked excluded value %d/10: %q", a, p.Question)
			}
			if a < 10 {
				decT2HProper[a] = true
			} else {
				decT2HImproper[a] = true
			}
		case "hundredths_to_tenths":
			wantStem := fmt.Sprintf("Write %d/100 as an equivalent fraction with denominator 10.", a*10)
			wantAns := fmt.Sprintf("%d/10", a)
			if stem != wantStem || p.Answer != wantAns {
				t.Fatalf("arith.dec.add KP 1 hundredths->tenths stem/answer mismatch: got (%q, %q), want (%q, %q)", stem, p.Answer, wantStem, wantAns)
			}
			if excludedH2T[a] {
				t.Fatalf("arith.dec.add KP 1 hundredths->tenths leaked excluded value %d/100: %q", a*10, p.Question)
			}
			if a < 10 {
				decH2TProper[a] = true
			} else {
				decH2TImproper[a] = true
			}
		default:
			t.Fatalf("arith.dec.add KP 1 unexpected kind %q: %q", p.Facts["kind"], p.Question)
		}
	}
	if len(seenDecStems) != 24 {
		t.Fatalf("arith.dec.add KP 1 distinct visible stems = %d, want exact 24", len(seenDecStems))
	}
	if len(decT2HProper) != 5 || len(decT2HImproper) != 7 {
		t.Fatalf("arith.dec.add KP 1 tenths->hundredths coverage = (%d proper, %d improper), want (5, 7)", len(decT2HProper), len(decT2HImproper))
	}
	if len(decH2TProper) != 5 || len(decH2TImproper) != 7 {
		t.Fatalf("arith.dec.add KP 1 hundredths->tenths coverage = (%d proper, %d improper), want (5, 7)", len(decH2TProper), len(decH2TImproper))
	}
}

func TestGrade4HoldRepairsAndFourDigitDiagnosis(t *testing.T) {
	reg := generator.NewRegistry()
	genall.Register(reg)

	// 1. Doubling and halving KP 1 must use direct numeric missing-factor prompts
	// (no multiple-choice option scanning or trailing-zero shortcuts) across all 62 pairs.
	seenDH := map[string]bool{}
	halveAsked, doubleAsked := 0, 0
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(81000 + i), KPOrdinal: 1, Grade4: true,
		})
		if err != nil {
			t.Fatalf("doubling_halving kp1: %v", err)
		}
		if opts := generator.ChoiceOptions(p.Question); len(opts) != 0 {
			t.Fatalf("doubling_halving KP 1 must not expose MC options, got %q", p.Question)
		}
		seenDH[generator.QuestionStem(p.Question)] = true
		if strings.Contains(p.Question, "you halve ") {
			halveAsked++
		} else if strings.Contains(p.Question, "you double ") {
			doubleAsked++
		} else {
			t.Fatalf("unexpected doubling_halving KP 1 prompt: %q", p.Question)
		}
		a, _ := strconv.Atoi(p.Facts["a"])
		b, _ := strconv.Atoi(p.Facts["b"])
		ans, err := strconv.Atoi(p.Answer)
		wantAns := b * 2
		if strings.Contains(p.Question, "you double ") {
			wantAns = a / 2
		}
		if err != nil || ans != wantAns {
			t.Fatalf("doubling_halving KP 1 invalid answer %q (want %d) for (%d,%d): %q", p.Answer, wantAns, a, b, p.Question)
		}
	}
	if len(seenDH) < 55 {
		t.Fatalf("expected >=55 distinct doubling_halving KP 1 pairs, got %d", len(seenDH))
	}
	if halveAsked == 0 || doubleAsked == 0 {
		t.Fatalf("expected both halve and double prompts, got halve=%d double=%d", halveAsked, doubleAsked)
	}

	// 2. Symmetry KP 2 block capital letters must share one uniform prefix across
	// both positive-line and zero-line letters with no "symmetric" wording clue,
	// serving the exact 24 unworked letters (B-R and T-Z; A and S are reserved for ThinkPrompt).
	const wantPrefix = "How many lines of symmetry does the block capital letter "
	seenLetters := map[byte]bool{}
	for i := 0; i < 1200; i++ {
		p, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(91000 + i), KPOrdinal: 2, Grade4: true,
		})
		if err != nil {
			t.Fatalf("symmetry kp2: %v", err)
		}
		stem := generator.QuestionStem(p.Question)
		if !strings.Contains(stem, "capital letter") {
			continue
		}
		if !strings.HasPrefix(stem, wantPrefix) {
			t.Fatalf("symmetry KP 2 letter stem lacks uniform prefix: %q", stem)
		}
		if strings.Contains(strings.ToLower(stem), "symmetric") {
			t.Fatalf("symmetry KP 2 letter stem leaks 'symmetric': %q", stem)
		}
		rest := stem[len(wantPrefix):]
		if len(rest) == 0 || rest[0] < 'A' || rest[0] > 'Z' {
			t.Fatalf("symmetry KP 2 letter stem missing capital letter after prefix: %q", stem)
		}
		seenLetters[rest[0]] = true
	}
	if seenLetters['A'] || seenLetters['S'] {
		t.Fatalf("symmetry KP 2 must exclude ThinkPrompt letters A and S, got A=%v S=%v", seenLetters['A'], seenLetters['S'])
	}
	for ch := byte('A'); ch <= 'Z'; ch++ {
		if ch == 'A' || ch == 'S' {
			continue
		}
		if !seenLetters[ch] {
			t.Fatalf("symmetry KP 2 missing expected block capital letter %c (seen %d letters)", ch, len(seenLetters))
		}
	}
	if len(seenLetters) != 24 {
		t.Fatalf("expected exact 24 unworked block capital letters (excluding A and S), got %d", len(seenLetters))
	}

	// 3. Report rows must preserve exact RFC3339 timestamps alongside UTC Date
	// so the browser localizes late-evening instants (e.g. 2026-12-04T03:12:11Z -> Dec 3 EST).
	instant := time.Date(2026, 12, 4, 3, 12, 11, 0, time.UTC)
	history := []storage.AttemptEntry{
		{ConceptID: "arith.sub.zeros", Question: "What is 4,005 minus 1,638?", Answer: "2367", Correct: true, Source: "quiz", Timestamp: instant},
		{ConceptID: productConcept, Question: "6 × 25 = ?", Answer: "150", Correct: true, Source: "quiz", Timestamp: instant},
	}
	cov := grade4TopicCoverage(history, instant.Add(time.Hour))
	foundSub := false
	for _, row := range cov {
		if row.ConceptID == "arith.sub.zeros" {
			foundSub = true
			if row.Timestamp != "2026-12-04T03:12:11Z" || row.Date != "2026-12-04" {
				t.Fatalf("arith.sub.zeros timestamp/date = (%q, %q), want (2026-12-04T03:12:11Z, 2026-12-04)", row.Timestamp, row.Date)
			}
		}
	}
	if !foundSub {
		t.Fatal("missing arith.sub.zeros row")
	}
	notes := lanternNotesAt(history, nil, instant.Add(time.Hour))
	if len(notes) == 0 || notes[0].Timestamp != "2026-12-04T03:12:11Z" {
		t.Fatalf("expected lantern note RFC3339 timestamp, got %+v", notes)
	}
	ex := weeklyAttempt(history[1])
	if ex.Timestamp != "2026-12-04T03:12:11Z" {
		t.Fatalf("expected weeklyAttempt RFC3339 timestamp, got %+v", ex)
	}

	// 4. Four-digit addition miss (4430 for 3763 + 777) must highlight the missed tens trade.
	h, _ := durableFixture(t, true)
	_, id := quizGuest(t, h.mux)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{StudentID: id, ConceptID: "arith.add.triple", Status: "MASTERED"}); err != nil {
		t.Fatal(err)
	}
	h.app.eng.SetStudyAnchorBatch(id, "arith.add.four_digit", map[string]engine.Anchor{
		"What is 3,763 + 777?":   {Answer: "4540", Explanation: "3,763 + 777 = 4,540."},
		"What is 2,326 + 1,437?": {Answer: "3763", Explanation: "2,326 + 1,437 = 3,763."},
		"What is 6,500 + 5,500?": {Answer: "12000", Explanation: "6,500 + 5,500 = 12,000."},
		"Round each number to the nearest hundred. About how much is 1299 + 1201 altogether? (enter a number)": {Answer: "2500", Explanation: "1299 rounds to 1300 and 1201 rounds to 1200. Add 1300 + 1200 = 2500."},
	})
	res, err := h.app.eng.SubmitStudyAnswer(id, "arith.add.four_digit", "4430", 5, "What is 3,763 + 777?")
	if err != nil {
		t.Fatalf("SubmitStudyAnswer: %v", err)
	}
	if res.Correct {
		t.Fatalf("expected 4430 incorrect for 3763 + 777")
	}
	if !strings.Contains(res.Diagnosis, "tens column") || !strings.Contains(res.Diagnosis, "6 + 7 + 1 = 14") || strings.Contains(res.Diagnosis, "trade 0") {
		t.Fatalf("expected tens trade diagnosis without 'trade 0', got %q", res.Diagnosis)
	}
	resNoCarry, err := h.app.eng.SubmitStudyAnswer(id, "arith.add.four_digit", "3753", 5, "What is 2,326 + 1,437?")
	if err != nil {
		t.Fatalf("SubmitStudyAnswer (no carry): %v", err)
	}
	if strings.Contains(resNoCarry.Diagnosis, "trade 0") || !strings.Contains(resNoCarry.Diagnosis, "2 + 3 + 1 = 6") {
		t.Fatalf("expected clean no-trade-0 diagnosis for 2326+1437->3753, got %q", resNoCarry.Diagnosis)
	}
	resTenK, err := h.app.eng.SubmitStudyAnswer(id, "arith.add.four_digit", "2000", 5, "What is 6,500 + 5,500?")
	if err != nil {
		t.Fatalf("SubmitStudyAnswer (ten-thousands): %v", err)
	}
	if strings.Contains(resTenK.Diagnosis, "trade 0") || !strings.Contains(resTenK.Diagnosis, "ten-thousands") {
		t.Fatalf("expected clean ten-thousands trade diagnosis for 6500+5500->2000, got %q", resTenK.Diagnosis)
	}
	resEst, err := h.app.eng.SubmitStudyAnswer(id, "arith.add.four_digit", "2400", 5, "Round each number to the nearest hundred. About how much is 1299 + 1201 altogether? (enter a number)")
	if err != nil {
		t.Fatalf("SubmitStudyAnswer (estimation coincidence): %v", err)
	}
	// The cue should invite both rounding decisions. Only the worked
	// solution should supply the rounded numbers and their sum.
	cue := strings.ToLower(strings.ReplaceAll(resEst.Diagnosis, ",", ""))
	for _, want := range []string{"1299", "1201", "nearest hundred", "add"} {
		if !strings.Contains(cue, want) {
			t.Fatalf("estimation cue missing %q: %q", want, resEst.Diagnosis)
		}
	}
	for _, reveal := range []string{"1300", "1200", "2500", "trade", "tens"} {
		if strings.Contains(cue, reveal) {
			t.Fatalf("estimation cue reveals a step or coaches an exact sum: %q", resEst.Diagnosis)
		}
	}
	if resEst.Correct || !strings.Contains(strings.ReplaceAll(resEst.Explanation, ",", ""), "1300 + 1200 = 2500") {
		t.Fatalf("wrong estimate must retain the worked sum on reveal, got %+v", resEst)
	}
}

func TestGrade4B7A1HoldRepairs(t *testing.T) {
	reg := generator.NewRegistry()
	genall.Register(reg)

	// 1A. Order-of-operations KP 2 lesson must model BOTH when parentheses do NOT belong
	// and when parentheses DO belong using the lantern crate contrast.
	lesson, ok := grade4ReviewedLessons["arith.order_ops.basic"]
	if !ok || len(lesson.KPs) < 2 {
		t.Fatalf("missing arith.order_ops.basic KP 2 lesson")
	}
	ex2 := lesson.KPs[1].WorkedExample
	if !strings.Contains(ex2, "20 - 3 \\times 4") || !strings.Contains(ex2, "(20 - 4) \\times 3 = 48") {
		t.Fatalf("arith.order_ops.basic KP 2 worked example missing both sides of lantern contrast: %q", ex2)
	}

	// 1B. Order-of-operations KP 2 story expression choices must never share an equal total value.
	evalSimple := func(expr string) (int, bool) {
		e := strings.TrimSpace(strings.ReplaceAll(expr, "×", "x"))
		if m := regexp.MustCompile(`^\((\d+)\s*([+\-])\s*(\d+)\)\s*x\s*(\d+)$`).FindStringSubmatch(e); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			c, _ := strconv.Atoi(m[4])
			if m[2] == "+" {
				return (a + b) * c, true
			}
			return (a - b) * c, true
		}
		if m := regexp.MustCompile(`^(\d+)\s*([+\-])\s*(\d+)\s*x\s*(\d+)$`).FindStringSubmatch(e); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			c, _ := strconv.Atoi(m[4])
			if m[2] == "+" {
				return a + b*c, true
			}
			return a - b*c, true
		}
		if m := regexp.MustCompile(`^(\d+)\s*x\s*(\d+)\s*\+\s*(\d+)$`).FindStringSubmatch(e); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			c, _ := strconv.Atoi(m[3])
			return a*b + c, true
		}
		return 0, false
	}
	storySeen := 0
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("arith.order_ops.basic", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(82000 + i), KPOrdinal: 2, Grade4: true,
		})
		if err != nil {
			t.Fatalf("order_ops kp2: %v", err)
		}
		if !strings.Contains(strings.ToLower(p.Question), "which expression") {
			continue
		}
		storySeen++
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) != 4 {
			t.Fatalf("order_ops KP 2 expected 4 choices, got %d in %q", len(opts), p.Question)
		}
		vals := map[int]string{}
		for _, txt := range opts {
			v, ok := evalSimple(txt)
			if !ok {
				t.Fatalf("could not evaluate order_ops story option %q in %q", txt, p.Question)
			}
			if prev, dup := vals[v]; dup {
				t.Fatalf("order_ops KP 2 equal-value collision (%d) between %q and %q in %q", v, prev, txt, p.Question)
			}
			vals[v] = txt
		}
	}
	if storySeen < 200 {
		t.Fatalf("expected >= 200 order_ops story draws, got %d", storySeen)
	}

	// 2. Triangle classification: largest angle appears across positions 0, 1 and 2,
	// and all 3 side-length classes share one uniform question suffix.
	maxPos := [3]int{}
	sideSuffixes := map[string]bool{}
	degRe := regexp.MustCompile(`measuring (\d+) degrees, (\d+) degrees and (\d+) degrees`)
	for i := 0; i < 600; i++ {
		p, err := reg.GenerateContext("geo.triangle.types", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(83000 + i), KPOrdinal: 1, Grade4: true,
		})
		if err != nil {
			t.Fatalf("triangle kp1: %v", err)
		}
		stem := generator.QuestionStem(p.Question)
		if m := degRe.FindStringSubmatch(stem); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			c, _ := strconv.Atoi(m[3])
			idx := 0
			if b >= a && b >= c {
				idx = 1
			} else if c >= a && c >= b {
				idx = 2
			}
			maxPos[idx]++
		}
		if strings.Contains(stem, "side lengths") && !strings.Contains(stem, "Which pair") {
			dot := strings.Index(stem, ". ")
			if dot > 0 {
				sideSuffixes[stem[dot+2:]] = true
			}
		}
	}
	for pos, cnt := range maxPos {
		if cnt < 15 {
			t.Fatalf("triangle angle classification largest-angle position %d under-represented: %v", pos, maxPos)
		}
	}
	if len(sideSuffixes) != 1 {
		t.Fatalf("expected uniform side-length question suffix across equilateral/isosceles/scalene, got %v", sideSuffixes)
	}

	// 3. Exact VC pure-solver match on "worth 5" vs "worth 50" (must pick D, not A).
	q51 := "How does the value of the digit 5 in 51 compare with the value of the digit 5 in 15?\n\nA) In 51 it is worth 50; in 15 it is worth 50\n\nB) In 51 it is worth 5; in 15 it is worth 50\n\nC) In 51 it is worth 5; in 15 it is worth 5\n\nD) In 51 it is worth 50; in 15 it is worth 5"
	if got, ok := vc2x2PureSolve("arith.place.tens", q51); !ok || got != "D" {
		t.Fatalf("vc2x2PureSolve(arith.place.tens, 51 vs 15) = (%q, %v), want (\"D\", true)", got, ok)
	}
	// Verify both tens->ones and ones->tens directions occur cleanly across 300 KP 2 draws.
	dirTensFirst, dirOnesFirst := 0, 0
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("arith.place.tens", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(84000 + i), KPOrdinal: 2, Grade4: true,
		})
		if err != nil {
			t.Fatalf("place.tens kp2: %v", err)
		}
		if !strings.Contains(p.Question, "How does the value of the digit") {
			continue
		}
		m := regexp.MustCompile(`worth (\d+);.*worth (\d+)`).FindStringSubmatch(p.Answer)
		if m != nil {
			if len(m[1]) == 2 && len(m[2]) == 1 {
				dirTensFirst++
			} else if len(m[1]) == 1 && len(m[2]) == 2 {
				dirOnesFirst++
			}
		}
	}
	if dirTensFirst < 25 || dirOnesFirst < 25 {
		t.Fatalf("expected balanced arith.place.tens digit-comparison directions, got tensFirst=%d onesFirst=%d", dirTensFirst, dirOnesFirst)
	}
}

func TestGrade4FactorMultipleKP2Integrity(t *testing.T) {
	reg := generator.NewRegistry()
	genall.Register(reg)

	numRe := regexp.MustCompile(`\d+`)
	rankCounts := [4]int{}
	firstRankCounts := [4]int{}
	listCount, evenKeyCount, evenDistCount := 0, 0, 0
	relCount, relProdFirst, relFacFirst := 0, 0, 0

	for i := 0; i < 800; i++ {
		p, err := reg.GenerateContext("arith.factor.multiple", generator.GeneratorContext{
			Difficulty: 0.5, Seed: int64(85000 + i), KPOrdinal: 2, Grade4: true,
		})
		if err != nil {
			t.Fatalf("factor.multiple kp2: %v", err)
		}
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) != 4 {
			t.Fatalf("expected 4 choices, got %d in %q", len(opts), p.Question)
		}
		uniqOpts := map[string]bool{}
		for _, txt := range opts {
			uniqOpts[strings.TrimSpace(txt)] = true
		}
		if len(uniqOpts) != 4 {
			t.Fatalf("duplicate option texts in %q", p.Question)
		}
		stem := generator.QuestionStem(p.Question)
		if strings.Contains(stem, "ONLY multiples of") {
			listCount++
			mStr := numRe.FindString(stem)
			mVal, _ := strconv.Atoi(mStr)
			var firsts, lasts []int
			keyFirst, keyLast, keyHits := -1, -1, 0
			for _, txt := range opts {
				if strings.Contains(txt, "-") {
					t.Fatalf("negative sign in multiple list option %q", txt)
				}
				ns := numRe.FindAllString(txt, -1)
				if len(ns) != 4 {
					t.Fatalf("expected 4 numbers in list option %q", txt)
				}
				vals := [4]int{}
				for k := 0; k < 4; k++ {
					vals[k], _ = strconv.Atoi(ns[k])
				}
				if !(vals[0] >= 10 && vals[0] < vals[1] && vals[1] < vals[2] && vals[2] < vals[3]) {
					t.Fatalf("list option not >=10 and strictly ascending: %q", txt)
				}
				isEven := (vals[1]-vals[0] == vals[2]-vals[1]) && (vals[2]-vals[1] == vals[3]-vals[2])
				isKey := strings.EqualFold(strings.TrimSpace(txt), strings.TrimSpace(p.Answer))
				allDiv := vals[0]%mVal == 0 && vals[1]%mVal == 0 && vals[2]%mVal == 0 && vals[3]%mVal == 0
				if isKey {
					keyHits++
					if !allDiv {
						t.Fatalf("key list not all multiples of %d: %q", mVal, txt)
					}
					keyFirst, keyLast = vals[0], vals[3]
					if isEven {
						evenKeyCount++
					}
				} else {
					if allDiv {
						t.Fatalf("distractor list accidentally all multiples of %d: %q", mVal, txt)
					}
					if isEven {
						evenDistCount++
					}
				}
				firsts = append(firsts, vals[0])
				lasts = append(lasts, vals[3])
			}
			if keyHits != 1 {
				t.Fatalf("expected exactly 1 key hit, got %d in %q", keyHits, p.Question)
			}
			smallerLast := 0
			for _, v := range lasts {
				if v < keyLast {
					smallerLast++
				}
			}
			rankCounts[smallerLast]++
			smallerFirst := 0
			for _, v := range firsts {
				if v < keyFirst {
					smallerFirst++
				}
			}
			firstRankCounts[smallerFirst]++
		} else if strings.Contains(stem, "which statement correctly describes") {
			relCount++
			stemNums := numRe.FindAllString(stem, -1)
			if len(stemNums) < 5 {
				t.Fatalf("unexpected relationship stem: %q", stem)
			}
			s3, _ := strconv.Atoi(stemNums[3])
			s4, _ := strconv.Atoi(stemNums[4])
			if len(stemNums[3]) != len(stemNums[4]) || len(stemNums[3]) != 2 {
				t.Fatalf("relationship subjects must share 2-digit width to prevent masked-length cues: %q and %q in %q", stemNums[3], stemNums[4], stem)
			}
			wantOrder := strings.Join([]string{stemNums[3], stemNums[4], stemNums[4], stemNums[3]}, ",")
			for _, txt := range opts {
				ons := numRe.FindAllString(txt, -1)
				if len(ons) != 4 || strings.Join(ons, ",") != wantOrder {
					t.Fatalf("relationship option broke uniform number order (want %s): %q in %q", wantOrder, txt, p.Question)
				}
			}
			if strings.Contains(strings.ToLower(p.Answer), stemNums[3]+" is a multiple of "+stemNums[4]) {
				if !(s3 > s4 && s3%s4 == 0) {
					t.Fatalf("multiple claim mathematically wrong: %q", p.Answer)
				}
				relProdFirst++
			} else if strings.Contains(strings.ToLower(p.Answer), stemNums[3]+" is a factor of "+stemNums[4]) {
				if !(s3 < s4 && s4%s3 == 0) {
					t.Fatalf("factor claim mathematically wrong: %q", p.Answer)
				}
				relFacFirst++
			} else {
				t.Fatalf("unexpected relationship answer: %q", p.Answer)
			}
		}
	}
	if listCount < 120 {
		t.Fatalf("expected >= 120 multiple-list draws, got %d", listCount)
	}
	for r, cnt := range rankCounts {
		if cnt < 15 {
			t.Fatalf("multiple-list key final-value rank %d under-represented: %v", r, rankCounts)
		}
	}
	for r, cnt := range firstRankCounts {
		if cnt < 15 {
			t.Fatalf("multiple-list key first-value rank %d under-represented: %v", r, firstRankCounts)
		}
	}
	if evenKeyCount < 15 || evenKeyCount > listCount/2 || evenDistCount < 30 {
		t.Fatalf("expected both evenly-spaced and unevenly-spaced keys plus evenly-spaced distractors: evenKey=%d evenDist=%d listCount=%d", evenKeyCount, evenDistCount, listCount)
	}
	if relCount < 120 || relProdFirst < 35 || relFacFirst < 35 {
		t.Fatalf("expected balanced relationship order: total=%d prodFirst=%d facFirst=%d", relCount, relProdFirst, relFacFirst)
	}
}

func TestGrade4Step3Tier1ThinkPrompts(t *testing.T) {
	upgraded := []string{
		"arith.add.carry", "arith.sub.borrow", "arith.div.concept",
		"arith.div.remainder", "arith.div.interpret_remainder", "frac.ops.benchmark",
		"frac.mixed.convert", "arith.dec.intro", "arith.dec.compare",
		"geo.quad.perimeter", "geo.quad.area", "arith.factor.prime",
		"arith.order_ops.basic",
	}
	for _, cid := range upgraded {
		spec, ok := grade4ReviewedLessons[cid]
		if !ok {
			t.Fatalf("missing Grade 4 lesson spec for %s", cid)
		}
		if len(spec.KPs) == 0 {
			t.Fatalf("empty KPs for %s", cid)
		}
		if strings.TrimSpace(spec.KPs[0].ThinkPrompt) == "" {
			t.Fatalf("expected non-empty ThinkPrompt on %s KP 1", cid)
		}
		for i, kp := range spec.KPs {
			if kp.ThinkPrompt == "" {
				continue
			}
			if strings.Contains(kp.ThinkPrompt, "\u2014") {
				t.Fatalf("%s KP %d ThinkPrompt contains em dash: %q", cid, i+1, kp.ThinkPrompt)
			}
		}
	}
}

func TestGrade4HonestCompletionCopy(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	s := h.app
	s.grade4 = true
	dag := s.eng.GetDAG()
	var approved []string
	for _, c := range dag.Order() {
		if concepts.IsGrade4Approved(c.ID) {
			approved = append(approved, c.ID)
		}
	}
	now := time.Now().UTC()
	future := now.AddDate(0, 0, 20)

	seedAndCheck := func(name string, configure func(cid string) *storage.ConceptProgress) (string, string) {
		t.Helper()
		st, err := s.eng.CreateStudent(name)
		if err != nil {
			t.Fatalf("CreateStudent %s: %v", name, err)
		}
		for _, cid := range approved {
			p := configure(cid)
			p.StudentID = st.ID
			p.ConceptID = cid
			if err := s.repo.UpsertProgress(p); err != nil {
				t.Fatalf("UpsertProgress %s/%s: %v", name, cid, err)
			}
		}
		rec := &scheduler.Recommendation{ID: "graph", Badge: "All caught up", Detail: "placeholder"}
		s.refineGrade4EndState(st.ID, rec, "")
		return rec.Badge, rec.Detail
	}

	// 1. The queue is quiet. No independent answers support a course completion claim.
	b1, d1 := seedAndCheck("complete-all-74", func(cid string) *storage.ConceptProgress {
		return &storage.ConceptProgress{Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
	})
	if b1 != grade4PracticeCaughtUp || strings.Contains(d1, "mastered") || !strings.Contains(d1, "parent decision") {
		t.Fatalf("all-mastered got badge=%q detail=%q", b1, d1)
	}

	// 2. Placement-seeded core skills scheduled for confirmation + Grade 1-3 foundations.
	b2, d2 := seedAndCheck("complete-core-scheduled", func(cid string) *storage.ConceptProgress {
		if cid == "arith.round.thousands" || cid == "frac.ops.compare" {
			return &storage.ConceptProgress{Status: "PRACTICING", PlacementSeeded: true, WeaknessScore: 0.1, NextReviewDue: &future, LastAttempted: &now}
		}
		if !concepts.IsGrade4Core(cid) {
			return &storage.ConceptProgress{Status: "PRACTICING", PlacementSeeded: true, WeaknessScore: 0.1, LastAttempted: &now}
		}
		return &storage.ConceptProgress{Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
	})
	if b2 != "Assigned Grade 4 path complete for now" || !strings.Contains(d2, "2 core skills from the starting check are scheduled") || strings.Contains(d2, "All core Grade 4 topics are mastered") {
		t.Fatalf("core-scheduled got badge=%q detail=%q", b2, d2)
	}

	// 3. Placement-only Lantern core (arith.mult.double, NextReviewDue=nil) + foundations:
	//    must NOT falsely claim "All core Grade 4 topics are mastered".
	b3, d3 := seedAndCheck("complete-lantern-placement", func(cid string) *storage.ConceptProgress {
		if cid == "arith.mult.double" || !concepts.IsGrade4Core(cid) {
			return &storage.ConceptProgress{Status: "PRACTICING", PlacementSeeded: true, WeaknessScore: 0.1, LastAttempted: &now}
		}
		return &storage.ConceptProgress{Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
	})
	if b3 != "Assigned Grade 4 path complete for now" || strings.Contains(d3, "All core Grade 4 topics are mastered") || !strings.Contains(d3, "1 core skill and ") || !strings.Contains(d3, "parent decision") {
		t.Fatalf("lantern-placement got badge=%q detail=%q", b3, d3)
	}

	// 4. All core Grade 4 topics have scheduler credit only; only Grade 1-3 foundations rest on placement.
	b4, d4 := seedAndCheck("complete-all-core-mastered", func(cid string) *storage.ConceptProgress {
		if !concepts.IsGrade4Core(cid) {
			return &storage.ConceptProgress{Status: "PRACTICING", PlacementSeeded: true, WeaknessScore: 0.1, LastAttempted: &now}
		}
		return &storage.ConceptProgress{Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
	})
	if b4 != "Assigned Grade 4 path complete for now" || strings.Contains(d4, "mastered") || !strings.Contains(d4, "on your own") || !strings.Contains(d4, "parent decision") {
		t.Fatalf("all-core-mastered got badge=%q detail=%q", b4, d4)
	}

	// 5. A lapsed half-repaired confirmation row (Attempts>0, NextReviewDue==nil or <=LastReviewed)
	//    must NOT falsely report course or assigned-path completion.
	b5, d5 := seedAndCheck("incomplete-lapsed-confirm", func(cid string) *storage.ConceptProgress {
		if cid == "frac.ops.compare" {
			return &storage.ConceptProgress{Status: "PRACTICING", PlacementSeeded: true, Attempts: 2, WeaknessScore: 0.1, LastReviewed: &now, NextReviewDue: &now, LastAttempted: &now}
		}
		return &storage.ConceptProgress{Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
	})
	if b5 != "Practice complete for now" {
		t.Fatalf("lapsed half-repaired placement row falsely claimed completion: badge=%q detail=%q", b5, d5)
	}

	// 6. 57/74 holding engine MASTERED credit where 2 topics currently need a fresh check
	//    (frac.basics.equivalent and geo.basic.points_lines) must NOT say "57 of 74 Grade 4
	//    topics are mastered" without explicitly separating course credit and naming both skills.
	st6, err := s.eng.CreateStudent("complete-57-with-2-needs-check")
	if err != nil {
		t.Fatalf("CreateStudent st6: %v", err)
	}
	sess6, err := s.repo.CreateSession(st6.ID)
	if err != nil {
		t.Fatalf("CreateSession st6: %v", err)
	}
	for _, cid := range approved {
		var p *storage.ConceptProgress
		if cid == "arith.mult.double" || !concepts.IsGrade4Core(cid) {
			p = &storage.ConceptProgress{StudentID: st6.ID, ConceptID: cid, Status: "PRACTICING", PlacementSeeded: true, WeaknessScore: 0.1, LastAttempted: &now}
		} else {
			p = &storage.ConceptProgress{StudentID: st6.ID, ConceptID: cid, Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
		}
		if err := s.repo.UpsertProgress(p); err != nil {
			t.Fatalf("UpsertProgress st6/%s: %v", cid, err)
		}
	}
	for _, att := range []storage.AttemptEntry{
		{SessionID: sess6.ID, StudentID: st6.ID, ConceptID: "frac.basics.equivalent", Source: "review", Question: "Which fraction equals 2/3?", Answer: "1/2", Expected: "4/6", Correct: false, Timestamp: now.Add(-2 * time.Hour)},
		{SessionID: sess6.ID, StudentID: st6.ID, ConceptID: "geo.basic.points_lines", Source: "review", Question: "Which figure has 1 endpoint?", Answer: "Line", Expected: "Ray", Correct: false, Timestamp: now.Add(-1 * time.Hour)},
	} {
		if _, err := s.repo.RecordAttempt(att); err != nil {
			t.Fatalf("RecordAttempt st6: %v", err)
		}
	}
	rec6 := &scheduler.Recommendation{ID: "graph", Badge: "All caught up", Detail: "placeholder"}
	s.refineGrade4EndState(st6.ID, rec6, "")
	if rec6.Badge != "Assigned Grade 4 path complete for now" {
		t.Fatalf("st6 badge=%q, want Assigned Grade 4 path complete for now", rec6.Badge)
	}
	if strings.Contains(rec6.Detail, "topics are mastered") {
		t.Fatalf("st6 must separate course credit from needs-check evidence: %q", rec6.Detail)
	}
	if !strings.Contains(rec6.Detail, "2 topics currently need a fresh check (Equivalent fractions; Points, lines, rays and segments)") {
		t.Fatalf("st6 detail missing explicit 2 needs-check skills: %q", rec6.Detail)
	}

	// 7. 74/74 engine MASTERED credit where arith.mult.double (Lantern) currently has a missed check
	//    must NOT say "Every approved Grade 4 topic is mastered" and must name Two-digit multiplication.
	st7, err := s.eng.CreateStudent("complete-74-with-lantern-needs-check")
	if err != nil {
		t.Fatalf("CreateStudent st7: %v", err)
	}
	sess7, err := s.repo.CreateSession(st7.ID)
	if err != nil {
		t.Fatalf("CreateSession st7: %v", err)
	}
	for _, cid := range approved {
		if err := s.repo.UpsertProgress(&storage.ConceptProgress{
			StudentID: st7.ID, ConceptID: cid, Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future,
		}); err != nil {
			t.Fatalf("UpsertProgress st7/%s: %v", cid, err)
		}
	}
	if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
		SessionID: sess7.ID, StudentID: st7.ID, ConceptID: productConcept, Source: "quiz",
		Question: "6 × 24 = ?", Answer: "120", Expected: "144", Correct: false, Timestamp: now.Add(-1 * time.Hour),
	}); err != nil {
		t.Fatalf("RecordAttempt st7 lantern: %v", err)
	}
	rec7 := &scheduler.Recommendation{ID: "graph", Badge: "All caught up", Detail: "placeholder"}
	s.refineGrade4EndState(st7.ID, rec7, "")
	if rec7.Badge != grade4PracticeCaughtUp ||
		strings.Contains(rec7.Detail, "Every approved Grade 4 topic is mastered") ||
		!strings.Contains(rec7.Detail, "1 topic currently needs a fresh check (Two-digit multiplication)") {
		t.Fatalf("st7 detail failed Lantern parity: badge=%q detail=%q", rec7.Badge, rec7.Detail)
	}

	// 8. Default branch (all core mastered, foundations on placement) with 4 needs-check skills
	//    must use +1 more truncation and must NOT say "All core Grade 4 topics are mastered".
	st8, err := s.eng.CreateStudent("complete-58-with-4-needs-check")
	if err != nil {
		t.Fatalf("CreateStudent st8: %v", err)
	}
	sess8, err := s.repo.CreateSession(st8.ID)
	if err != nil {
		t.Fatalf("CreateSession st8: %v", err)
	}
	for _, cid := range approved {
		var p *storage.ConceptProgress
		if !concepts.IsGrade4Core(cid) {
			p = &storage.ConceptProgress{StudentID: st8.ID, ConceptID: cid, Status: "PRACTICING", PlacementSeeded: true, WeaknessScore: 0.1, LastAttempted: &now}
		} else {
			p = &storage.ConceptProgress{StudentID: st8.ID, ConceptID: cid, Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future}
		}
		if err := s.repo.UpsertProgress(p); err != nil {
			t.Fatalf("UpsertProgress st8/%s: %v", cid, err)
		}
	}
	for _, cid := range []string{"arith.place.thousands", "arith.round.thousands", "frac.basics.equivalent", "geo.basic.points_lines"} {
		if _, err := s.repo.RecordAttempt(storage.AttemptEntry{
			SessionID: sess8.ID, StudentID: st8.ID, ConceptID: cid, Source: "review",
			Question: "Check " + cid, Answer: "0", Expected: "1", Correct: false, Timestamp: now.Add(-1 * time.Hour),
		}); err != nil {
			t.Fatalf("RecordAttempt st8 %s: %v", cid, err)
		}
	}
	rec8 := &scheduler.Recommendation{ID: "graph", Badge: "All caught up", Detail: "placeholder"}
	s.refineGrade4EndState(st8.ID, rec8, "")
	if strings.Contains(rec8.Detail, "All core Grade 4 topics are mastered") ||
		!strings.Contains(rec8.Detail, "4 topics currently need a fresh check") ||
		!strings.Contains(rec8.Detail, "+1 more") {
		t.Fatalf("st8 detail failed 4-skill truncation check: %q", rec8.Detail)
	}

	// 9. All core + Grade 1-3 foundations mastered (72/74), leaving the 2 optional
	//    enrichment topics unstarted: must report assigned Grade 4 path complete and
	//    label them as optional enrichment (never "earlier foundations").
	st9, err := s.eng.CreateStudent("complete-72-enrichment-open")
	if err != nil {
		t.Fatalf("CreateStudent st9: %v", err)
	}
	for _, cid := range approved {
		if concepts.IsGrade4Enrichment(cid) {
			continue
		}
		if err := s.repo.UpsertProgress(&storage.ConceptProgress{
			StudentID: st9.ID, ConceptID: cid, Status: "MASTERED", Streak: 3, Attempts: 4, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &future,
		}); err != nil {
			t.Fatalf("UpsertProgress st9/%s: %v", cid, err)
		}
	}
	rec9 := &scheduler.Recommendation{ID: "graph", Badge: "All caught up", Detail: "placeholder"}
	s.refineGrade4EndState(st9.ID, rec9, "")
	if rec9.Badge != "Assigned Grade 4 path complete for now" ||
		strings.Contains(rec9.Detail, "mastered") || !strings.Contains(rec9.Detail, "on your own") ||
		!strings.Contains(rec9.Detail, "2 optional enrichment topics remain available without blocking Grade 4 completion") ||
		strings.Contains(rec9.Detail, "earlier foundation") {
		t.Fatalf("st9 enrichment-open failed: badge=%q detail=%q", rec9.Badge, rec9.Detail)
	}

	// 10. Placement-seeded foundations + placement-seeded enrichment must NEVER count
	//     enrichment topics (arith.order_ops.basic, arith.factor.divisibility) inside
	//     "earlier foundations".
	if !strings.Contains(d4, "optional enrichment") || strings.Contains(d4, "28 earlier foundations") {
		t.Fatalf("d4 must separate enrichment from earlier foundations: %q", d4)
	}
}

func TestGrade4LanternLessonKPFallbackAvoidsAdultTextbook(t *testing.T) {
	spec, ok := grade4LessonSpecFor("arith.mult.double")
	if !ok || len(spec.KPs) == 0 {
		t.Fatalf("grade4LessonSpecFor(arith.mult.double) missing Grade 4 fallback spec")
	}
	kp := spec.KPs[0]
	if !strings.Contains(kp.WorkedExample, "6 \\times 23") || !strings.Contains(kp.WorkedExample, "120") || !strings.Contains(kp.WorkedExample, "18") {
		t.Fatalf("arith.mult.double KP fallback missing partial-product worked example: %q", kp.WorkedExample)
	}
	if strings.Contains(strings.ToLower(kp.WorkedExample), "parentheses") || strings.Contains(strings.ToLower(kp.WorkedExample), "blue counters") {
		t.Fatalf("arith.mult.double KP fallback leaked adult OpenStax prose: %q", kp.WorkedExample)
	}
	// Preserve 73 reviewed lessons + 1 Lantern = 74 approved topics invariant.
	if len(grade4ReviewedLessons) != 73 {
		t.Fatalf("grade4ReviewedLessons len = %d, want 73", len(grade4ReviewedLessons))
	}
	// Grade 4 fraction lessons must not teach unintroduced "Simplify the result" steps.
	for _, cid := range []string{"frac.add.same", "frac.sub.same"} {
		for _, sub := range grade4ReviewedLessons[cid].KPs {
			for _, g := range sub.Subgoals {
				if strings.Contains(strings.ToLower(g), "simplify") {
					t.Fatalf("%s subgoal still teaches unintroduced simplification: %q", cid, g)
				}
			}
		}
	}
	// Live HTTP check on GET /api/lessons/arith.mult.double/kp (flag-on serves Grade 4 spec, flag-off untouched).
	hOn, _ := durableFixture(t, true)
	recOn := httptest.NewRecorder()
	hOn.mux.ServeHTTP(recOn, httptest.NewRequest(http.MethodGet, "/api/lessons/arith.mult.double/kp", nil))
	if recOn.Code != http.StatusOK || !strings.Contains(recOn.Body.String(), "partial products") || strings.Contains(strings.ToLower(recOn.Body.String()), "blue counters") {
		t.Fatalf("flag-on /api/lessons/arith.mult.double/kp failed: code=%d body=%s", recOn.Code, recOn.Body.String())
	}
	hOff, _ := durableFixture(t, false)
	hOff.app.grade4 = false
	recOff := httptest.NewRecorder()
	hOff.mux.ServeHTTP(recOff, httptest.NewRequest(http.MethodGet, "/api/lessons/arith.mult.double/kp", nil))
	if strings.Contains(recOff.Body.String(), "Multiply a 2-digit number by a 1-digit number using partial products") || (recOff.Code != http.StatusOK && recOff.Code != http.StatusServiceUnavailable) {
		t.Fatalf("flag-off /api/lessons/arith.mult.double/kp leaked Grade 4 fallback: code=%d body=%s", recOff.Code, recOff.Body.String())
	}
}

func checkMatchedHomeQuestion(t *testing.T) {
	h, _ := durableFixture(t, true)
	const cid = "arith.div.interpret_remainder"
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.Local)
	for _, tc := range []struct{ kinds, want string }{
		{"ffff", "completely full"},
		{"nnnn", "everyone"},
		{"nffn", "both"},
	} {
		u := h.profile(t, true)
		sess, err := h.db.CreateSession(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		var rows []storage.AttemptEntry
		for i, kind := range tc.kinds {
			q := fmt.Sprintf("You have %d muffins. You put 3 muffins in each tray. How many full trays can you fill?", 21+i)
			if kind == 'n' {
				q = fmt.Sprintf("You have %d muffins. Each tray holds 3 muffins. How many trays are needed to hold all of them?", 21+i)
			}
			expected := (21 + i) / 3
			if kind == 'n' {
				expected = (23 + i) / 3
			}
			row := storage.AttemptEntry{SessionID: sess.ID, StudentID: u.ID, ConceptID: cid, Source: "practice", Question: q, Expected: fmt.Sprint(expected), Answer: fmt.Sprint(expected + 1), Timestamp: now.Add(time.Duration(i-5) * time.Minute)}
			if _, err := h.db.RecordAttempt(row); err != nil {
				t.Fatal(err)
			}
			rows = append(rows, row)
		}
		for _, delay := range []int{0, 1} {
			at := now.AddDate(0, 0, delay)
			weekly := weeklyEvidence{Next: "Learn a different topic."}
			_, _, stance := h.app.buildGrade4Insights(u.ID, rows, nil, &weekly, nil, nil, nil, grade4TopicCoverage(rows, at), at.UTC())
			if stance == nil || stance.FocusConceptID != cid || stance.Mode != "home_check" {
				t.Fatalf("missing remainder home check: %+v", stance)
			}
			both := stance.Ask + " " + stance.Offline
			if !strings.Contains(stance.Ask, "24 campers") || !strings.Contains(stance.Ask, "6 seats") || !strings.Contains(both, tc.want) ||
				strings.Contains(both, "53") || strings.Contains(both, "groups of 3") || strings.Contains(both, "watching especially") {
				t.Errorf("mismatched example for %s: %s", tc.kinds, both)
			}
			if strings.Contains(stance.Reason, "on a break") != (delay == 0) {
				t.Errorf("break at day +%d: %s", delay, stance.Reason)
			}
		}
	}
}

func TestGrade4ExperienceSprintParentInsightAndReviewCap(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	t.Run("matched-home-question", checkMatchedHomeQuestion)
	t.Run("starting-check-context", func(t *testing.T) {
		zero := 0
		row := reviewedTopicSummary{Placement: 2, PlacementCorrect: &zero, PlacementDontKnow: 1}
		why := practicePlacementReason(&row)
		if !strings.Contains(why, "0 right, 1 wrong and 1 “I don’t know”") {
			t.Fatalf("lost starting check context: %q", why)
		}
		noUnsure := reviewedTopicSummary{Placement: 2, PlacementCorrect: &zero}
		if got := practicePlacementReason(&noUnsure); !strings.Contains(got, "0 of 2 attempts right") {
			t.Fatalf("lost plain starting check context: %q", got)
		}
		row.Practice = 1
		if practicePlacementReason(&row) != "" {
			t.Fatal("past practice described as starting check only")
		}
		row.Practice, row.Independent = 0, 1
		if practicePlacementReason(&row) != "" || practicePlacementReason(&reviewedTopicSummary{PlacementSeeded: true}) != "" {
			t.Fatal("independent evidence or inferred rows described as starting check only")
		}
	})
	h, _ := durableFixture(t, true)
	now := time.Now().UTC()

	// 1. Placement misses vs passes are preserved in topic summaries, weekly activity,
	// parent stance and natural "Ask at home" guidance (no pasted DiagramAlt).
	u, err := h.app.eng.CreateStudent("Parent Insight Learner")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	attempts := []storage.AttemptEntry{
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.zeros", Source: "diagnostic", Question: "What is 400 minus 158?", Answer: "352", Expected: "242", Correct: false, Timestamp: now.Add(-20 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.zeros", Source: "diagnostic", Question: "What is 3,000 minus 1,458?", Answer: "2,652", Expected: "1,542", Correct: false, Timestamp: now.Add(-19 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.place.hundreds", Source: "diagnostic", Question: "In 836, what is the value of the digit 6?", Answer: "6", Expected: "6", Correct: true, Timestamp: now.Add(-18 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.place.hundreds", Source: "diagnostic", Question: "In 439, what is the value of the digit 4?", Answer: "400", Expected: "400", Correct: true, Timestamp: now.Add(-17 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.borrow", Source: "diagnostic", Question: "What is 52 minus 27?", Answer: "35", Expected: "25", Correct: false, Timestamp: now.Add(-16 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.borrow", Source: "practice", Question: "What is 61 minus 28?", Answer: "47", Expected: "33", Correct: false, Timestamp: now.Add(-10 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.borrow", Source: "practice", Question: "What is 74 minus 39?", Answer: "35", Expected: "35", Correct: true, Timestamp: now.Add(-9 * time.Minute)},
		{SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.sub.borrow", Source: "practice", Question: "What is 83 minus 46?", Answer: "37", Expected: "37", Correct: true, Timestamp: now.Add(-8 * time.Minute)},
	}
	for _, a := range attempts {
		if _, err := h.db.RecordAttempt(a); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.db.SetDiagnosticCompleted(u.ID); err != nil {
		t.Fatal(err)
	}
	body, _, _, _, _, err := h.app.familyRecordWithDiag(u.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	topics, _ := body["topics"].([]reviewedTopicSummary)
	byID := map[string]reviewedTopicSummary{}
	for _, item := range topics {
		byID[item.ConceptID] = item
	}
	if z := byID["arith.sub.zeros"]; z.Placement != 2 || z.PlacementCorrect == nil || *z.PlacementCorrect != 0 {
		t.Fatalf("arith.sub.zeros placement counts = %v/%d, want 0/2", z.PlacementCorrect, z.Placement)
	}
	if ph := byID["arith.place.hundreds"]; ph.Placement != 2 || ph.PlacementCorrect == nil || *ph.PlacementCorrect != 2 {
		t.Fatalf("arith.place.hundreds placement counts = %v/%d, want 2/2", ph.PlacementCorrect, ph.Placement)
	}
	if sb := byID["arith.sub.borrow"]; sb.Placement != 1 || sb.PlacementCorrect == nil || *sb.PlacementCorrect != 0 || sb.Practice != 3 || sb.PracticeCorrect == nil || *sb.PracticeCorrect != 2 {
		t.Fatalf("arith.sub.borrow counts = placement %v/%d practice %v/%d, want 0/1 and 2/3", sb.PlacementCorrect, sb.Placement, sb.PracticeCorrect, sb.Practice)
	}
	// Verify JSON round-trip preserves explicit 0 for placement_correct so 0/N
	// misses are never silently dropped by omitempty in the live parent report.
	rawJSON, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawJSON), `"concept_id":"arith.sub.zeros"`) || !strings.Contains(string(rawJSON), `"placement_correct":0`) {
		t.Fatalf("JSON export dropped explicit placement_correct:0 for 0/2 miss: %s", string(rawJSON))
	}
	cw, _ := body["course_weekly"].(*grade4CourseWeekly)
	if cw == nil || cw.PlacementItems != 5 || cw.PlacementCorrect == nil || *cw.PlacementCorrect != 2 || cw.PlacementTopics != 3 {
		t.Fatalf("course_weekly placement summary = %+v, want 2/5 across 3 topics", cw)
	}
	stance, _ := body["stance"].(*grade4ParentStance)
	if stance == nil || !strings.Contains(stance.Reason, "starting check flagged") ||
		!strings.Contains(stance.Reason, "independent check") || !strings.Contains(stance.Reason, "another lesson") {
		t.Fatalf("expected parent stance to surface starting-check misses, got %+v", stance)
	}
	// A starting-check miss can still be waiting for an independent check
	// after practice. Only borrowing has been practiced in this history.
	if !strings.Contains(stance.Reason, "practiced 1 of these 2 topics") {
		t.Fatalf("placement flags lost subsequent practice: %q", stance.Reason)
	}
	if strings.Contains(stance.Offline, "Two-step trade of 400") || strings.Contains(stance.Offline, "Sketch a quick picture for") {
		t.Fatalf("Ask at home offline guidance must not paste DiagramAlt: %q", stance.Offline)
	}

	// 2. Local pause date validation accepts tomorrow without requiring UTC wording.
	tomorrow := time.Now().In(time.Local).AddDate(0, 0, 1).Format(time.DateOnly)
	if !isFuturePauseDate(tomorrow) {
		t.Fatalf("expected tomorrow (%s) to be accepted as a future local pause date", tomorrow)
	}
	today := time.Now().In(time.Local).Format(time.DateOnly)
	if isFuturePauseDate(today) {
		t.Fatalf("expected today (%s) to be rejected as a future local pause date", today)
	}
}

func TestGrade4ElapsedPredictionMatchesTimeline(t *testing.T) {
	spec := grade4ReviewedLessons["arith.time.elapsed"]
	kp := spec.KPs[0]
	for _, clock := range []string{"2:45", "3:20"} {
		if !strings.Contains(kp.ThinkPrompt, clock) || !strings.Contains(kp.WorkedExample, clock) || !strings.Contains(spec.DiagramAlt, clock) {
			t.Errorf("missing shared endpoint %s", clock)
		}
	}
}

func TestGrade4MoneyThinkPromptMathAndEscaping(t *testing.T) {
	spec, ok := grade4ReviewedLessons["arith.money.change"]
	if !ok || len(spec.KPs) < 2 {
		t.Fatalf("arith.money.change lesson missing or incomplete: ok=%v len=%d", ok, len(spec.KPs))
	}
	tp1 := spec.KPs[0].ThinkPrompt
	// Verify every currency '$' in both money ThinkPrompts is escaped as '\$' for KaTeX.
	for idx, kp := range spec.KPs {
		tp := kp.ThinkPrompt
		if strings.TrimSpace(tp) == "" {
			t.Fatalf("arith.money.change KP %d missing ThinkPrompt", idx+1)
		}
		for i := 0; i < len(tp); i++ {
			if tp[i] == '$' && (i == 0 || tp[i-1] != '\\') {
				t.Fatalf("arith.money.change KP %d ThinkPrompt has unescaped '$' at %d: %q", idx+1, i, tp)
			}
		}
	}
	// Use the offered values, including the cents, rather than verifying an
	// arithmetic example independent of what the child was shown.
	bridge := regexp.MustCompile(`from \\\$(\d+)\.(\d\d) to \\\$(\d+)\.(\d\d), do you add (\d+) cents or (\d+) cents\?`).FindStringSubmatch(tp1)
	if len(bridge) != 7 {
		t.Fatalf("missing first hop or whole-dollar target in %q", tp1)
	}
	number := func(s string) int {
		n, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	start := number(bridge[1])*100 + number(bridge[2])
	target := number(bridge[3])*100 + number(bridge[4])
	correct := target - start
	if correct <= 0 || correct >= 100 || target%100 != 0 || (number(bridge[5]) == correct) == (number(bridge[6]) == correct) {
		t.Fatalf("exactly one choice must reach the next dollar in %q", tp1)
	}
	hop := fmt.Sprintf("First hop counts up %d cents to $%s.%s", correct, bridge[3], bridge[4])
	if !strings.Contains(spec.DiagramAlt, "from $"+bridge[1]+"."+bridge[2]+" ") ||
		!strings.Contains(spec.DiagramAlt, hop) ||
		!strings.Contains(spec.KPs[0].WorkedExample, fmt.Sprintf(`\mathbf{%d\text{¢}}`, correct)) {
		t.Errorf("the prediction, diagram and worked first hop must agree on %s", hop)
	}
	checkChangeAcrossDollars(t, spec.KPs[1])
}

func checkChangeAcrossDollars(t *testing.T, kp grade4LessonKP) {
	t.Helper()
	// Read the price, bill and both predictions from the lesson in cents.
	amounts := regexp.MustCompile(`\\\$(\d+)\.(\d\d)`).FindAllStringSubmatch(kp.ThinkPrompt, -1)
	if len(amounts) != 4 {
		t.Fatalf("expected a price, bill and two change choices in %q", kp.ThinkPrompt)
	}
	var cents [4]int
	for i, match := range amounts {
		n, err := strconv.Atoi(match[1] + match[2])
		if err != nil {
			t.Fatal(err)
		}
		cents[i] = n
	}
	price, bill := cents[0], cents[1]
	hop := 100 - price%100
	bridge := price + hop
	change := bill - price
	if hop == 100 || bill%100 != 0 || bridge >= bill || (cents[2] == change) == (cents[3] == change) {
		t.Fatalf("need a cents hop, whole dollars and exactly one correct change choice in %q", kp.ThinkPrompt)
	}
	dollars := func(n int) string { return fmt.Sprintf("$%d.%02d", n/100, n%100) }
	worked := strings.NewReplacer("**", "", "\\$", "$").Replace(kp.WorkedExample)
	for _, step := range []string{
		fmt.Sprintf("%s + %d¢ = %s", dollars(price), hop, dollars(bridge)),
		fmt.Sprintf("%d¢ + %s = %s", hop, dollars(bill-bridge), dollars(change)),
		fmt.Sprintf("%s + %s = %s", dollars(price), dollars(change), dollars(bill)),
	} {
		if !strings.Contains(worked, step) {
			t.Errorf("missing change step %q in %q", step, worked)
		}
	}
	if strings.Contains(worked, "uses one of the dollars") || strings.Contains(strings.Join(kp.Subgoals, " "), "dollar used") {
		t.Error("the first hop adds cents to reach the next dollar, not a whole dollar")
	}
}

func TestGrade4BlindReviewLessonBatchAndMetadataGuards(t *testing.T) {
	// m1: Section 1 place-tens diagram and DiagramAlt must not spoil Section 2's 2 tens + 13 ones = 33.
	spec, ok := grade4LessonSpecFor("arith.place.tens")
	if !ok {
		t.Fatal("missing arith.place.tens lesson spec")
	}
	if strings.Contains(spec.DiagramAlt, "13 ones") || strings.Contains(spec.DiagramAlt, "33") {
		t.Fatalf("m1: arith.place.tens DiagramAlt still spoils Section 2: %q", spec.DiagramAlt)
	}
	svgBytes, err := os.ReadFile(filepath.Join("..", "..", "web", "next-app", "public", "diagrams", "arithmetic", "place-tens-nightfall.svg"))
	if err != nil {
		t.Fatalf("read place-tens-nightfall.svg: %v", err)
	}
	svgText := string(svgBytes)
	if strings.Contains(svgText, "13 ones") || strings.Contains(svgText, "= 33") {
		t.Fatalf("m1: place-tens-nightfall.svg still contains Section 2 spoiler")
	}
	if !strings.Contains(svgText, "47") || !strings.Contains(svgText, "74") {
		t.Fatalf("m1: place-tens-nightfall.svg lost 47/74 diagram labels")
	}

	// m3: arith.round.thousands Grade 4 title matches multi-place rounding accurately.
	foundRoundTitle := ""
	for _, topic := range concepts.Grade4ReviewedTopics() {
		if topic.ID == "arith.round.thousands" {
			foundRoundTitle = topic.Title
			break
		}
	}
	if foundRoundTitle != "Rounding multi-digit numbers" {
		t.Fatalf("m3: arith.round.thousands Grade 4 title = %q, want %q", foundRoundTitle, "Rounding multi-digit numbers")
	}

	// m5: handleLessonPractice mixes tens/ones on arith.place.tens KP 1 and avoids
	// repeating the same base fraction in a 6-item frac.basics.equivalent batch.
	h, _ := durableFixture(t, true)
	h.app.grade4 = true
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	g := h.profile(t, true)
	tok := g.Token

	sawNonAlternating := false
	for _, s := range []int{101, 102, 103, 104, 105, 106, 107, 108} {
		reqTens := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/lessons/arith.place.tens/practice?count=4&kp_ordinal=1&seed=%d", s), nil)
		reqTens.Header.Set("Authorization", "Bearer "+tok)
		recTens := httptest.NewRecorder()
		h.mux.ServeHTTP(recTens, reqTens)
		if recTens.Code != http.StatusOK {
			t.Fatalf("arith.place.tens practice seed=%d status=%d body=%s", s, recTens.Code, recTens.Body.String())
		}
		var tensResp struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(recTens.Body.Bytes(), &tensResp); err != nil {
			t.Fatal(err)
		}
		if len(tensResp.Questions) < 4 {
			t.Fatalf("expected 4 place.tens KP 1 prompts, got %d", len(tensResp.Questions))
		}
		tensCount, onesCount := 0, 0
		var seq []string
		for _, q := range tensResp.Questions {
			var num, dig int
			if _, err := fmt.Sscanf(q.Question, "In the number %d, what is the value of the digit %d?", &num, &dig); err == nil {
				if num/10 == dig {
					tensCount++
					seq = append(seq, "T")
				} else if num%10 == dig {
					onesCount++
					seq = append(seq, "O")
				}
			}
		}
		if tensCount == 0 || onesCount == 0 {
			t.Fatalf("m5: arith.place.tens KP 1 batch seed=%d failed to mix tens and ones: tens=%d ones=%d (%+v)", s, tensCount, onesCount, tensResp.Questions)
		}
		pattern := strings.Join(seq, "")
		if pattern != "TOTO" && pattern != "OTOT" {
			sawNonAlternating = true
		}
	}
	if !sawNonAlternating {
		t.Fatalf("m5: arith.place.tens KP 1 batches were strictly alternating across all seeds")
	}

	// Unlock frac.basics.equivalent prerequisites and verify a 6-item batch uses distinct base fractions.
	for _, prereq := range []string{"arith.mult.tables", "arith.div.basic", "frac.basics.concept", "frac.basics.parts", "frac.basics.number_line"} {
		seedQuizLearned(t, h.db, g.ID, prereq, "MASTERED", 0.0)
	}
	reqEq := httptest.NewRequest(http.MethodGet, "/api/lessons/frac.basics.equivalent/practice?count=6&kp_ordinal=1&seed=202", nil)
	reqEq.Header.Set("Authorization", "Bearer "+tok)
	recEq := httptest.NewRecorder()
	h.mux.ServeHTTP(recEq, reqEq)
	if recEq.Code != http.StatusOK {
		t.Fatalf("frac.basics.equivalent practice status=%d body=%s", recEq.Code, recEq.Body.String())
	}
	var eqResp struct {
		Questions []struct {
			Question string `json:"question"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(recEq.Body.Bytes(), &eqResp); err != nil {
		t.Fatal(err)
	}
	baseRe := regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	seenBases := map[string]bool{}
	for _, q := range eqResp.Questions {
		if m := baseRe.FindStringSubmatch(q.Question); len(m) == 3 {
			seenBases[m[1]+"/"+m[2]] = true
		}
	}
	if len(seenBases) < 5 {
		t.Fatalf("m5: frac.basics.equivalent 6-item batch repeated base fractions too often: unique=%d (%v)", len(seenBases), seenBases)
	}
}

type g4LeakArithFact struct {
	kind        string // "addsub" or "muldiv"
	big, p1, p2 int
	raw         string
}

type g4LeakFracTriple struct {
	den, big, p1, p2 int
	raw              string
}

type g4LeakEquivPair struct {
	a, b string
	raw  string
}

var (
	g4LeakFracLatexRe = regexp.MustCompile(`\\(?:d|t)?frac\{([^{}]+)\}\{([^{}]+)\}`)
	g4LeakCommaNumRe  = regexp.MustCompile(`(\d),(\d{3})\b`)
	g4LeakSVGTagRe    = regexp.MustCompile(`<[^>]+>`)
	g4LeakSVGTextRe   = regexp.MustCompile(`(?s)<(?:text|title|desc)\b[^>]*>(.*?)</(?:text|title|desc)>`)
	g4LeakIntEqRe     = regexp.MustCompile(`\b(\d+)\s*([+\-*/])\s*(\d+)\s*=\s*(\d+)\b`)
	g4LeakFracEqRe    = regexp.MustCompile(`\b(\d+)/(\d+)\s*([+\-])\s*(\d+)/(\d+)\s*=\s*(\d+)/(\d+)\b`)
	g4LeakEquivRe     = regexp.MustCompile(`\b(\d+\.\d+|\d+/\d+)\s*=\s*(\d+\.\d+|\d+/\d+)\b`)
	g4LeakIntRe       = regexp.MustCompile(`\b\d+\b`)
	g4LeakFracRe      = regexp.MustCompile(`\b\d+/\d+\b`)
	g4LeakMixedRe     = regexp.MustCompile(`\b\d+\s+\d+/\d+\b`)
	g4LeakDecRe       = regexp.MustCompile(`\b\d+\.\d+\b`)
	g4LeakProtractRe  = regexp.MustCompile(`\[protractor:(\d+),(\d+)\]`)
)

// Match specific worked quantities. A definition (e.g. all squares have four
// right angles) or one shared number is not a worked-instance match.
type g4WorkedInstance func(generator.Problem, string) bool

func g4ExampleFractions(keys ...string) g4WorkedInstance {
	return func(p generator.Problem, _ string) bool {
		n, d := p.Facts["num"], p.Facts["den"]
		if d == "" {
			n, d = p.Facts["filled"], p.Facts["parts"]
		}
		for _, k := range keys {
			if k == n+"/"+d {
				return true
			}
		}
		return false
	}
}

// Keep side and angle units separate. Reversing the order of the same three
// sides or taking the opposite end of a line does not create a fresh example.
func g4ShapeValues(q string) []int {
	var v []int
	for _, raw := range g4LeakIntRe.FindAllString(q, -1) {
		n, _ := strconv.Atoi(raw)
		v = append(v, n)
	}
	return v
}

func g4ShapeMatch(v []int, want ...int) bool {
	if len(v) != len(want) {
		return false
	}
	sort.Ints(v)
	for i, n := range want {
		if v[i] != n {
			return false
		}
	}
	return true
}

func g4WorkedFold(_ generator.Problem, q string) bool {
	v := g4ShapeValues(q)
	switch {
	case strings.Contains(q, "block capital letter"):
		return strings.HasSuffix(q, "letter a?") || strings.HasSuffix(q, "letter s?")
	case strings.HasPrefix(q, "a rectangle"):
		return g4ShapeMatch(v, 3, 6)
	case strings.HasPrefix(q, "a rhombus") && len(v) >= 2:
		return g4ShapeMatch(v[len(v)-2:], 60, 120)
	case strings.HasPrefix(q, "a triangle"):
		return g4ShapeMatch(v, 5, 5, 8)
	case strings.HasPrefix(q, "a parallelogram") && len(v) >= 4:
		return g4ShapeMatch(v[:4], 5, 5, 8, 8)
	}
	return false
}

var g4WorkedInstances = map[string]g4WorkedInstance{
	"frac.basics.concept":     g4ExampleFractions("3/5"),
	"frac.basics.parts":       g4ExampleFractions("3/4", "4/3"),
	"frac.basics.number_line": g4ExampleFractions("3/4"),
	"arith.place.expanded": func(p generator.Problem, _ string) bool {
		switch p.Facts["n"] {
		case "4305", "6048", "42308", "305074":
			return true
		}
		return false
	},
	"arith.factor.prime": func(_ generator.Problem, q string) bool {
		// Lists require reasoning about more than one number.
		if !strings.HasPrefix(q, "is ") || !strings.HasSuffix(q, " prime or composite?") {
			return false
		}
		v := g4ShapeValues(q)
		return len(v) == 1 && (v[0] == 1 || v[0] == 2 || v[0] == 13 || v[0] == 15)
	},
	"geo.basic.points_lines": func(_ generator.Problem, q string) bool {
		return strings.Contains(q, "angles") && g4ShapeMatch(g4ShapeValues(q), 50, 130)
	},
	"geo.triangle.types": func(_ generator.Problem, q string) bool {
		v := g4ShapeValues(q)
		if strings.Contains(q, "side lengths") {
			return g4ShapeMatch(v, 4, 6, 7) || g4ShapeMatch(v, 5, 5, 8)
		}
		return strings.Contains(q, "degrees") && (g4ShapeMatch(v, 40, 51, 89) || g4ShapeMatch(v, 25, 35, 120) || g4ShapeMatch(v, 55, 60, 65))
	},
	"geo.quad.types": func(_ generator.Problem, q string) bool {
		return strings.Contains(q, "parallel sides") && strings.Contains(q, "no right angles") && g4ShapeMatch(g4ShapeValues(q), 3, 3, 7, 7)
	},
	"geo.transform.symmetry": g4WorkedFold,
	"frac.mixed.convert": func(p generator.Problem, _ string) bool {
		w, errW := strconv.Atoi(p.Facts["whole"])
		n, errN := strconv.Atoi(p.Facts["num"])
		d, errD := strconv.Atoi(p.Facts["den"])
		imp, errI := strconv.Atoi(p.Facts["improper"])
		if errW != nil || errN != nil || errD != nil || errI != nil || d <= 0 || w*d+n != imp {
			return false
		}
		return (w == 2 && n == 3 && d == 4 && imp == 11) ||
			(w == 3 && n == 2 && d == 5 && imp == 17)
	},
	"arith.add.four_digit": func(p generator.Problem, _ string) bool {
		a, errA := strconv.Atoi(p.Facts["a"])
		b, errB := strconv.Atoi(p.Facts["b"])
		if errA != nil || errB != nil || a <= 0 || b <= 0 {
			return false
		}
		lo, hi := g4OrderPair(a, b)
		switch {
		case lo == 1527 && hi == 2648:
			return true
		case lo == 2348 && hi == 4875:
			return true
		case lo == 2329 && hi == 3864:
			return true
		case lo == 138475 && hi == 245680:
			return true
		}
		return false
	},
}

type g4TopicLeakRuleSet struct {
	instance      g4WorkedInstance
	arithFacts    []g4LeakArithFact
	fracTriples   []g4LeakFracTriple
	equivPairs    []g4LeakEquivPair
	protractorBan [][2]int
	roundBan      []string
}

func (r g4TopicLeakRuleSet) hasActiveGuard() bool {
	return r.instance != nil || len(r.arithFacts) > 0 || len(r.fracTriples) > 0 || len(r.equivPairs) > 0 || len(r.protractorBan) > 0 || len(r.roundBan) > 0
}

func g4NormalizeLeakText(s string) string {
	r := strings.NewReplacer(
		"{,}", "",
		"^\\circ", "",
		"°", "",
		"\\times", "*",
		"×", "*",
		"\\div", "/",
		"÷", "/",
		"−", "-",
		"–", "-",
		"\\cdot", "*",
		" plus ", " + ",
		" minus ", " - ",
		" times ", " * ",
		" divided by ", " / ",
		" equals ", " = ",
		"**", "",
		"$", "",
		"\\(", " ",
		"\\)", " ",
		"\\mathbf{", "",
		"\\text{", " ",
	)
	out := r.Replace(s)
	for g4LeakFracLatexRe.MatchString(out) {
		out = g4LeakFracLatexRe.ReplaceAllString(out, " $1/$2 ")
	}
	for g4LeakCommaNumRe.MatchString(out) {
		out = g4LeakCommaNumRe.ReplaceAllString(out, "$1$2")
	}
	return out
}

func g4OrderPair(a, b int) (int, int) {
	if a > b {
		return b, a
	}
	return a, b
}

func g4ExtractSVGLeakText(svgPath string) (string, error) {
	b, err := os.ReadFile(svgPath)
	if err != nil {
		return "", err
	}
	var parts []string
	for _, m := range g4LeakSVGTextRe.FindAllStringSubmatch(string(b), -1) {
		clean := strings.TrimSpace(g4LeakSVGTagRe.ReplaceAllString(m[1], " "))
		if clean != "" {
			parts = append(parts, clean)
		}
	}
	return strings.Join(parts, "\n"), nil
}

func g4ExtractLessonArithFacts(norm string) []g4LeakArithFact {
	var facts []g4LeakArithFact
	for _, m := range g4LeakIntEqRe.FindAllStringSubmatch(norm, -1) {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[3])
		c, _ := strconv.Atoi(m[4])
		switch m[2] {
		case "+":
			if a+b == c && a > 0 && b > 0 {
				x, y := g4OrderPair(a, b)
				facts = append(facts, g4LeakArithFact{"addsub", c, x, y, m[0]})
			}
		case "-":
			if a-b == c && b > 0 && c > 0 {
				x, y := g4OrderPair(b, c)
				facts = append(facts, g4LeakArithFact{"addsub", a, x, y, m[0]})
			}
		case "*":
			if a*b == c && a > 1 && b > 1 {
				x, y := g4OrderPair(a, b)
				facts = append(facts, g4LeakArithFact{"muldiv", c, x, y, m[0]})
			}
		case "/":
			if b > 1 && c > 1 && b*c == a {
				x, y := g4OrderPair(b, c)
				facts = append(facts, g4LeakArithFact{"muldiv", a, x, y, m[0]})
			}
		}
	}
	return facts
}

func g4ExtractLessonFracTriples(norm string) []g4LeakFracTriple {
	var out []g4LeakFracTriple
	for _, m := range g4LeakFracEqRe.FindAllStringSubmatch(norm, -1) {
		n1, _ := strconv.Atoi(m[1])
		d1, _ := strconv.Atoi(m[2])
		n2, _ := strconv.Atoi(m[4])
		d2, _ := strconv.Atoi(m[5])
		n3, _ := strconv.Atoi(m[6])
		d3, _ := strconv.Atoi(m[7])
		if d1 != d2 || d2 != d3 || d1 < 2 {
			continue
		}
		if m[3] == "+" && n1+n2 == n3 && n1 > 0 && n2 > 0 {
			x, y := g4OrderPair(n1, n2)
			out = append(out, g4LeakFracTriple{d1, n3, x, y, m[0]})
		} else if m[3] == "-" && n1-n2 == n3 && n2 > 0 && n3 > 0 {
			x, y := g4OrderPair(n2, n3)
			out = append(out, g4LeakFracTriple{d1, n1, x, y, m[0]})
		}
	}
	return out
}

func g4ExtractLessonEquivPairs(norm string) []g4LeakEquivPair {
	var out []g4LeakEquivPair
	for _, m := range g4LeakEquivRe.FindAllStringSubmatch(norm, -1) {
		if m[1] != m[2] {
			out = append(out, g4LeakEquivPair{m[1], m[2], m[0]})
		}
	}
	return out
}

func g4BuildTopicLeakRules(cid string, spec grade4LessonSpec) (g4TopicLeakRuleSet, error) {
	var lessonBuf strings.Builder
	if spec.Diagram != "" {
		svgPath := filepath.Join("..", "..", "web", "next-app", "public", filepath.FromSlash(strings.TrimPrefix(spec.Diagram, "/")))
		svgText, err := g4ExtractSVGLeakText(svgPath)
		if err != nil {
			return g4TopicLeakRuleSet{}, fmt.Errorf("%s required SVG %s: %w", cid, svgPath, err)
		}
		lessonBuf.WriteString(g4NormalizeLeakText(svgText))
		lessonBuf.WriteByte('\n')
	}
	lessonBuf.WriteString(g4NormalizeLeakText(spec.DiagramAlt))
	for _, kp := range spec.KPs {
		lessonBuf.WriteByte('\n')
		lessonBuf.WriteString(g4NormalizeLeakText(kp.ThinkPrompt))
		lessonBuf.WriteByte('\n')
		lessonBuf.WriteString(g4NormalizeLeakText(kp.WorkedExample))
		lessonBuf.WriteByte('\n')
		lessonBuf.WriteString(g4NormalizeLeakText(strings.Join(kp.Subgoals, "\n")))
	}
	normAll := lessonBuf.String()
	rules := g4TopicLeakRuleSet{
		instance:    g4WorkedInstances[cid],
		arithFacts:  g4ExtractLessonArithFacts(normAll),
		fracTriples: g4ExtractLessonFracTriples(normAll),
		equivPairs:  g4ExtractLessonEquivPairs(normAll),
	}
	// Supplement prose/structured worked facts not written as a single A op B = C equation.
	switch cid {
	case "arith.mult.double":
		rules.arithFacts = append(rules.arithFacts,
			g4LeakArithFact{"muldiv", 138, 6, 23, "6 * 23 = 138 (Lantern worked)"},
			g4LeakArithFact{"muldiv", 300, 6, 50, "50 * 6 = 300 (Lantern zero-ones worked)"},
		)
	case "arith.sub.borrow":
		rules.arithFacts = append(rules.arithFacts, g4LeakArithFact{"addsub", 61, 28, 33, "61 - 28 = 33 (ThinkPrompt)"})
	case "arith.div.partial_quotients":
		// KP 2 teaches 75 / 4 = 18 R 3 via 40 + 32 = 72; Diagram checks 6 * 16 = 96.
		rules.arithFacts = append(rules.arithFacts,
			g4LeakArithFact{"muldiv", 96, 6, 16, "6 * 16 = 96 (98 / 6 check)"},
			g4LeakArithFact{"muldiv", 72, 4, 18, "4 * 18 = 72 (75 / 4 check)"},
		)
	case "geo.basic.angle_measure":
		rules.protractorBan = [][2]int{{20, 75}, {35, 90}, {20, 55}, {30, 110}}
	case "arith.round.hundreds":
		rules.roundBan = []string{"342", "350", "368"}
	case "arith.round.thousands":
		rules.roundBan = []string{"4,320", "4,680", "4,500", "24,500", "24,680", "548,260", "545,000", "49,962", "49,950"}
	}
	return rules, nil
}

func g4MatchPairArithFacts(n1, n2, ansInt int, arithFacts []g4LeakArithFact) (string, bool) {
	var pFacts []g4LeakArithFact
	if n1+n2 == ansInt && n1 > 0 && n2 > 0 {
		x, y := g4OrderPair(n1, n2)
		pFacts = append(pFacts, g4LeakArithFact{"addsub", ansInt, x, y, ""})
	} else if n1-n2 == ansInt && n2 > 0 && ansInt > 0 {
		x, y := g4OrderPair(n2, ansInt)
		pFacts = append(pFacts, g4LeakArithFact{"addsub", n1, x, y, ""})
	} else if n2-n1 == ansInt && n1 > 0 && ansInt > 0 {
		x, y := g4OrderPair(n1, ansInt)
		pFacts = append(pFacts, g4LeakArithFact{"addsub", n2, x, y, ""})
	}
	if n1*n2 == ansInt && n1 > 1 && n2 > 1 {
		x, y := g4OrderPair(n1, n2)
		pFacts = append(pFacts, g4LeakArithFact{"muldiv", ansInt, x, y, ""})
	} else if n2 > 1 && ansInt > 1 && n2*ansInt == n1 {
		x, y := g4OrderPair(n2, ansInt)
		pFacts = append(pFacts, g4LeakArithFact{"muldiv", n1, x, y, ""})
	} else if n1 > 1 && ansInt > 1 && n1*ansInt == n2 {
		x, y := g4OrderPair(n1, ansInt)
		pFacts = append(pFacts, g4LeakArithFact{"muldiv", n2, x, y, ""})
	}
	for _, pf := range pFacts {
		for _, lf := range arithFacts {
			if lf.kind == pf.kind && lf.big == pf.big && lf.p1 == pf.p1 && lf.p2 == pf.p2 {
				return fmt.Sprintf("arith fact %s (%s)", lf.raw, lf.kind), true
			}
		}
	}
	return "", false
}

func g4MatchArithLeak(normQ, normA string, arithFacts []g4LeakArithFact) (string, bool) {
	lowQ := strings.ToLower(normQ)
	if strings.Contains(lowQ, "ones digit") || strings.Contains(lowQ, "pattern") {
		return "", false
	}
	ansInt, err := strconv.Atoi(normA)
	if err != nil {
		return "", false
	}
	qInts := g4LeakIntRe.FindAllString(normQ, -1)
	if len(qInts) != 2 {
		return "", false
	}
	n1, _ := strconv.Atoi(qInts[0])
	n2, _ := strconv.Atoi(qInts[1])
	return g4MatchPairArithFacts(n1, n2, ansInt, arithFacts)
}

func g4MatchStructuredLeak(cid string, p generator.Problem, rules g4TopicLeakRuleSet) (string, bool) {
	// Protractor prompts carry [protractor:start,end] in raw Question and start/end in Facts.
	if len(rules.protractorBan) > 0 || cid == "geo.basic.angle_measure" {
		var a, b int
		hasRays := false
		if m := g4LeakProtractRe.FindStringSubmatch(p.Question); len(m) == 3 {
			a, _ = strconv.Atoi(m[1])
			b, _ = strconv.Atoi(m[2])
			hasRays = true
		} else if p.Facts["start"] != "" && p.Facts["end"] != "" {
			v1, err1 := strconv.Atoi(p.Facts["start"])
			v2, err2 := strconv.Atoi(p.Facts["end"])
			if err1 == nil && err2 == nil {
				a, b = v1, v2
				hasRays = true
			}
		}
		if hasRays {
			lo, hi := g4OrderPair(a, b)
			for _, bp := range rules.protractorBan {
				if lo == bp[0] && hi == bp[1] {
					return fmt.Sprintf("worked protractor [%d,%d]", bp[0], bp[1]), true
				}
			}
			if ansInt, err := strconv.Atoi(strings.TrimSpace(p.Answer)); err == nil {
				if reason, hit := g4MatchPairArithFacts(lo, hi, ansInt, rules.arithFacts); hit {
					return "protractor " + reason, true
				}
			}
		}
	}
	// Partial-quotients scaffolded prompts contain >2 numbers in prose, so also check
	// structured dividend/divisor/quotient facts on exact-multiple worked checks.
	if cid == "arith.div.partial_quotients" && p.Facts["dividend"] != "" && p.Facts["divisor"] != "" && p.Facts["quotient"] != "" {
		divd, err1 := strconv.Atoi(p.Facts["dividend"])
		divr, err2 := strconv.Atoi(p.Facts["divisor"])
		quot, err3 := strconv.Atoi(p.Facts["quotient"])
		if err1 == nil && err2 == nil && err3 == nil {
			if reason, hit := g4MatchPairArithFacts(divd, divr, quot, rules.arithFacts); hit {
				return "structured " + reason, true
			}
		}
	}
	return "", false
}

func g4MatchFracLeak(normQ, normA string, fracTriples []g4LeakFracTriple) (string, bool) {
	qFracs := g4LeakFracRe.FindAllString(normQ, -1)
	if len(qFracs) != 2 || !g4LeakFracRe.MatchString(normA) {
		return "", false
	}
	p1 := strings.Split(qFracs[0], "/")
	p2 := strings.Split(qFracs[1], "/")
	pa := strings.Split(normA, "/")
	if len(p1) != 2 || len(p2) != 2 || len(pa) != 2 || p1[1] != p2[1] || p2[1] != pa[1] {
		return "", false
	}
	den, _ := strconv.Atoi(p1[1])
	a, _ := strconv.Atoi(p1[0])
	b, _ := strconv.Atoi(p2[0])
	c, _ := strconv.Atoi(pa[0])
	var pTrips []g4LeakFracTriple
	if a+b == c && a > 0 && b > 0 {
		x, y := g4OrderPair(a, b)
		pTrips = append(pTrips, g4LeakFracTriple{den, c, x, y, ""})
	} else if a-b == c && b > 0 && c > 0 {
		x, y := g4OrderPair(b, c)
		pTrips = append(pTrips, g4LeakFracTriple{den, a, x, y, ""})
	} else if b-a == c && a > 0 && c > 0 {
		x, y := g4OrderPair(a, c)
		pTrips = append(pTrips, g4LeakFracTriple{den, b, x, y, ""})
	}
	for _, pt := range pTrips {
		for _, lt := range fracTriples {
			if lt.den == pt.den && lt.big == pt.big && lt.p1 == pt.p1 && lt.p2 == pt.p2 {
				return fmt.Sprintf("fraction fact %s", lt.raw), true
			}
		}
	}
	return "", false
}

func g4MatchEquivLeak(normQ, normA string, equivPairs []g4LeakEquivPair) (string, bool) {
	if !g4LeakFracRe.MatchString(normA) && !g4LeakDecRe.MatchString(normA) {
		return "", false
	}
	qFracs := g4LeakFracRe.FindAllString(normQ, -1)
	qDecs := g4LeakDecRe.FindAllString(normQ, -1)
	var singleVal string
	if len(qFracs) == 1 && len(qDecs) == 0 {
		singleVal = qFracs[0]
	} else if len(qDecs) == 1 && len(qFracs) == 0 {
		singleVal = qDecs[0]
	}
	if singleVal == "" {
		return "", false
	}
	for _, eq := range equivPairs {
		if (singleVal == eq.a && normA == eq.b) || (singleVal == eq.b && normA == eq.a) {
			return fmt.Sprintf("equiv pair %s", eq.raw), true
		}
	}
	return "", false
}

// These comparisons read generator facts. A missing value is a coverage
// failure, never evidence that the question differs from the example.
var g4RequiredWorkedFacts = map[string][]string{
	"frac.basics.concept":     {"filled", "parts"},
	"frac.basics.parts":       {"num", "den"},
	"frac.basics.number_line": {"num", "den"},
	"frac.mixed.convert":      {"whole", "num", "den", "improper"},
	"arith.add.four_digit":    {"a", "b"},
	"arith.place.expanded":    {"n"},
}

func g4CheckGeneratedProblemLeak(cid string, p generator.Problem, rules g4TopicLeakRuleSet) (string, bool) {
	for _, field := range g4RequiredWorkedFacts[cid] {
		raw := p.Facts[field]
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || strconv.Itoa(n) != raw {
			return "missing or invalid worked-example field " + field, true
		}
	}
	if reason, hit := g4MatchStructuredLeak(cid, p, rules); hit {
		return reason, true
	}
	stem := generator.QuestionStem(p.Question)
	for _, bad := range rules.roundBan {
		if strings.Contains(stem, "Round "+bad+" ") {
			return fmt.Sprintf("worked rounding target %s", bad), true
		}
	}
	normQ := g4NormalizeLeakText(stem)
	if rules.instance != nil && rules.instance(p, strings.ToLower(strings.TrimSpace(normQ))) {
		return "worked instance from lesson or diagram", true
	}
	normA := strings.TrimSpace(g4NormalizeLeakText(p.Answer))
	if reason, hit := g4MatchArithLeak(normQ, normA, rules.arithFacts); hit {
		return reason, true
	}
	// Never strip whole parts off mixed numbers (e.g. 3 2/6 - 2 5/6 or 1 3/10).
	if g4LeakMixedRe.MatchString(normQ) || g4LeakMixedRe.MatchString(normA) {
		return "", false
	}
	if reason, hit := g4MatchFracLeak(normQ, normA, rules.fracTriples); hit {
		return reason, true
	}
	return g4MatchEquivLeak(normQ, normA, rules.equivPairs)
}

func assertG4LeakControls(t *testing.T, rulesByTopic map[string]g4TopicLeakRuleSet) {
	t.Helper()
	// Missing required SVG must fail through g4BuildTopicLeakRules instead of returning empty text.
	if _, err := g4BuildTopicLeakRules("test.missing.svg", grade4LessonSpec{Diagram: "/diagrams/arithmetic/does-not-exist-nightfall.svg"}); err == nil {
		t.Fatal("missing required SVG file must return an error")
	}

	type ctrl struct {
		cid        string
		prob       generator.Problem
		wantHit    bool
		wantReason string
		label      string
	}
	cases := []ctrl{
		// Each guard must distinguish a taught example from a nearby fresh question.
		{"frac.basics.number_line", generator.Problem{Facts: map[string]string{"num": "3"}}, true, "missing or invalid worked-example field den", "incomplete comparison data"},
		{"arith.place.expanded", generator.Problem{Facts: map[string]string{"n": "06,048"}}, true, "missing or invalid worked-example field n", "noncanonical quantity"},
		{"arith.add.single", generator.Problem{Question: "4 + 5 = ?", Answer: "9"}, true, "arith fact", "reversed shells"},
		{"arith.add.single", generator.Problem{Question: "3 + 6 = ?", Answer: "9"}, false, "", "same sum"},
		{"arith.sub.single", generator.Problem{Question: "9 - 6 = ?", Answer: "3"}, true, "arith fact", "reverse single-digit fact"},
		{"arith.sub.single", generator.Problem{Question: "9 - 3 = ?", Answer: "6"}, true, "arith fact", "single-digit directly taught"},
		{"arith.sub.single", generator.Problem{Question: "9 - 7 = ?", Answer: "2"}, false, "", "other subtrahend"},
		{"arith.round.hundreds", generator.Problem{Question: "Round 350 to the nearest 100.", Answer: "400"}, true, "worked rounding", "tie in lesson"},
		{"arith.round.hundreds", generator.Problem{Question: "Round 351 to the nearest 100.", Answer: "400"}, false, "", "adjacent"},
		{"frac.basics.concept", generator.Problem{Facts: map[string]string{"filled": "3", "parts": "5"}}, true, "worked instance", "painted parts"},
		{"frac.basics.concept", generator.Problem{Facts: map[string]string{"filled": "2", "parts": "5"}}, false, "", "nearby parts"},
		{"frac.basics.parts", generator.Problem{Facts: map[string]string{"num": "4", "den": "3"}}, true, "worked instance", "swapped parts"},
		{"frac.basics.parts", generator.Problem{Facts: map[string]string{"num": "4", "den": "13"}}, false, "", "not a suffix"},
		{"frac.basics.number_line", generator.Problem{Facts: map[string]string{"num": "3", "den": "4", "direction": "left_of_one"}}, true, "worked instance", "leftward jumps"},
		{"frac.basics.number_line", generator.Problem{Facts: map[string]string{"num": "2", "den": "4"}}, false, "", "new point"},
		{"arith.factor.prime", generator.Problem{Question: "Is 15 prime or composite?"}, true, "worked instance", "prime diagram"},
		{"arith.factor.prime", generator.Problem{Question: "Is 51 prime or composite?"}, false, "", "digit reversal"},
		{"arith.place.expanded", generator.Problem{Facts: map[string]string{"n": "6048"}}, true, "worked instance", "expanded target"},
		{"arith.place.expanded", generator.Problem{Facts: map[string]string{"n": "16048"}}, false, "", "expanded near miss"},
		{"geo.basic.points_lines", generator.Problem{Question: "Two lines cross, making angles of 130 degrees and 50 degrees."}, true, "worked instance", "crossing"},
		{"geo.basic.points_lines", generator.Problem{Question: "Two lines cross, making angles of 140 degrees and 40 degrees."}, false, "", "different crossing"},
		{"geo.triangle.types", generator.Problem{Question: "A triangle has angles measuring 35 degrees, 120 degrees and 25 degrees."}, true, "worked instance", "triangle permutation"},
		{"geo.triangle.types", generator.Problem{Question: "A triangle has angles measuring 35 degrees, 115 degrees and 30 degrees."}, false, "", "different angles"},
		{"geo.quad.types", generator.Problem{Question: "Two pairs of parallel sides, side lengths 3 m, 7 m, 3 m and 7 m plus no right angles."}, true, "worked instance", "parallelogram"},
		{"geo.quad.types", generator.Problem{Question: "Two pairs of parallel sides, side lengths 3 m, 17 m, 3 m and 17 m plus no right angles."}, false, "", "larger quadrilateral"},
		{"geo.transform.symmetry", generator.Problem{Question: "A rectangle is 6 cm long and 3 cm wide."}, true, "worked instance", "folded rectangle"},
		{"geo.transform.symmetry", generator.Problem{Question: "A rectangle is 16 cm long and 3 cm wide."}, false, "", "different rectangle"},
		{"arith.sub.zeros", generator.Problem{Question: "400 minus a number equals 158. What is the number?", Answer: "242"}, true, "400 - 158 = 242", "sub.zeros reverse 400-?=158"},
		{"arith.sub.borrow", generator.Problem{Question: `\(58 - 35 = ?\)`, Answer: "23"}, true, "58 - 23 = 35", "sub.borrow prose reverse 58-35"},
		{"arith.sub.borrow", generator.Problem{Question: `\(52 - 25 = ?\)`, Answer: "27"}, true, "52 - 27 = 25", "sub.borrow reverse 52-25"},
		{"arith.sub.borrow", generator.Problem{Question: `\(61 - 33 = ?\)`, Answer: "28"}, true, "61 - 28 = 33", "sub.borrow ThinkPrompt reverse 61-33"},
		{"arith.mult.double", generator.Problem{Question: `\(23 \times 6 = ?\)`, Answer: "138"}, true, "6 * 23 = 138", "mult.double worked 23x6"},
		{"arith.mult.double", generator.Problem{Question: `\(50 \times 6 = ?\)`, Answer: "300"}, true, "50 * 6 = 300", "mult.double worked 50x6"},
		{"arith.ops.fact_families", generator.Problem{Question: "6 times what number equals 48?", Answer: "8"}, true, "48", "fact_families reverse-order division"},
		{"arith.div.partial_quotients", generator.Problem{Question: "Divide 96 by 6 using partial quotients. What is the whole-number quotient? (enter a number)", Answer: "16"}, true, "6 * 16 = 96", "partial_quotients 96/6"},
		{"arith.div.partial_quotients", generator.Problem{
			Question: "To divide 96 by 6 using partial quotients, first take away 10 groups of 6 (60), leaving 36. How many total groups of 6 fit in 96? (enter a number)",
			Answer:   "16",
			Facts:    map[string]string{"dividend": "96", "divisor": "6", "quotient": "16", "remainder": "0"},
		}, true, "structured arith fact 6 * 16 = 96", "partial_quotients scaffolded 96/6"},
		{"arith.div.partial_quotients", generator.Problem{Question: "Divide 72 by 4 using partial quotients. What is the whole-number quotient? (enter a number)", Answer: "18"}, true, "4 * 18 = 72", "partial_quotients 72/4"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Use the protractor to measure the angle shown, in degrees. [protractor:35,90]", Answer: "55"}, true, "worked protractor [35,90]", "angle_measure protractor [35,90]"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Use the protractor to measure the angle shown, in degrees. [protractor:20,55]", Answer: "35"}, true, "worked protractor [20,55]", "angle_measure protractor [20,55]"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Use the protractor to measure the angle shown, in degrees. [protractor:20,75]", Answer: "55"}, true, "worked protractor [20,75]", "angle_measure protractor [20,75]"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Two angles sit side by side without overlapping. One measures 20 degrees and the other measures 55 degrees. What is the measure of the combined angle, in degrees?", Answer: "75"}, true, "75 - 20 = 55", "angle_measure additive 20+55"},
		{"frac.sub.same", generator.Problem{Question: `\(\frac{7}{8} - \frac{4}{8} =\) ?`, Answer: "3/8"}, true, "7/8 - 3/8 = 4/8", "frac.sub.same reverse 7/8-4/8"},
		{"arith.dec.add", generator.Problem{Question: "Write 30/100 as an equivalent fraction with denominator 10.", Answer: "3/10"}, true, "3/10 = 30/100", "dec.add reverse 30/100->3/10"},
		{"arith.dec.intro", generator.Problem{Question: "Write 0.1 as a fraction.", Answer: "1/10"}, true, "0.1 = 1/10", "dec.intro worked 0.1->1/10"},
		{"arith.round.thousands", generator.Problem{Question: "Round 545,000 to the nearest 10,000. (enter a number)", Answer: "550000"}, true, "worked rounding target 545,000", "round.thousands worked 545,000"},
		// Group B exact worked conversions (both directions) and 4-digit estimate/sum pairs (both orientations).
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(2 \frac{3}{4}\) to an improper fraction.`, Answer: "11/4", Facts: map[string]string{"whole": "2", "num": "3", "den": "4", "improper": "11"}}, true, "worked instance", "mixed.convert 2 3/4 -> 11/4"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(\frac{11}{4}\) to a mixed number.`, Answer: "2 3/4", Facts: map[string]string{"whole": "2", "num": "3", "den": "4", "improper": "11"}}, true, "worked instance", "mixed.convert 11/4 -> 2 3/4"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(3 \frac{2}{5}\) to an improper fraction.`, Answer: "17/5", Facts: map[string]string{"whole": "3", "num": "2", "den": "5", "improper": "17"}}, true, "worked instance", "mixed.convert 3 2/5 -> 17/5"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(\frac{17}{5}\) to a mixed number.`, Answer: "3 2/5", Facts: map[string]string{"whole": "3", "num": "2", "den": "5", "improper": "17"}}, true, "worked instance", "mixed.convert 17/5 -> 3 2/5"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(\frac{17}{5}\) to a mixed number.`, Answer: "3 2/5", Facts: map[string]string{"whole": "3", "num": "2", "den": "5"}}, true, "missing or invalid worked-example field improper", "mixed.convert incomplete facts"},
		{"arith.add.four_digit", generator.Problem{Question: "Round each number to the nearest hundred first, then add to estimate 3,864 + 2,329. (enter a number)", Answer: "6200", Facts: map[string]string{"a": "3864", "b": "2329"}}, true, "worked instance", "add.four_digit estimate 3864+2329"},
		{"arith.add.four_digit", generator.Problem{Question: "Round each number to the nearest hundred first, then add to estimate 2,329 + 3,864. (enter a number)", Answer: "6200", Facts: map[string]string{"a": "2329", "b": "3864"}}, true, "worked instance", "add.four_digit reversed estimate 2329+3864"},
		{"arith.add.four_digit", generator.Problem{Question: "What is 1,527 + 2,648?", Answer: "4175", Facts: map[string]string{"a": "1527", "b": "2648"}}, true, "worked instance", "add.four_digit reversed 1527+2648"},
		{"arith.add.four_digit", generator.Problem{Question: "What is 4,875 + 2,348?", Answer: "7223", Facts: map[string]string{"a": "4875", "b": "2348"}}, true, "worked instance", "add.four_digit worked 4875+2348"},
		// Nearby clean negative controls (must NOT trigger false alarms).
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(\frac{16}{5}\) to a mixed number.`, Answer: "3 1/5", Facts: map[string]string{"whole": "3", "num": "1", "den": "5", "improper": "16"}}, false, "", "mixed.convert neighbor 3 1/5"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(2 \frac{3}{5}\) to an improper fraction.`, Answer: "13/5", Facts: map[string]string{"whole": "2", "num": "3", "den": "5", "improper": "13"}}, false, "", "mixed.convert neighbor 2 3/5"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(\frac{7}{5}\) to a mixed number.`, Answer: "1 2/5", Facts: map[string]string{"whole": "1", "num": "2", "den": "5", "improper": "7"}}, false, "", "mixed.convert neighbor 1 2/5"},
		{"frac.mixed.convert", generator.Problem{Question: `Convert \(4 \frac{2}{5}\) to an improper fraction.`, Answer: "22/5", Facts: map[string]string{"whole": "4", "num": "2", "den": "5", "improper": "22"}}, false, "", "mixed.convert neighbor 4 2/5"},
		{"arith.add.four_digit", generator.Problem{Question: "Round each number to the nearest hundred first, then add to estimate 3,865 + 2,328. (enter a number)", Answer: "6200", Facts: map[string]string{"a": "3865", "b": "2328"}}, false, "", "add.four_digit same-sum/estimate neighbor 3865+2328"},
		{"arith.sub.zeros", generator.Problem{Question: "What is 400,766 minus 331,158? (enter a number)", Answer: "69608"}, false, "", "sub.zeros benign large 400,766-331,158"},
		{"arith.sub.borrow", generator.Problem{Question: `\(58 - 24 = ?\)`, Answer: "34"}, false, "", "sub.borrow nearby clean 58-24"},
		{"arith.sub.borrow", generator.Problem{Question: `\(52 - 26 = ?\)`, Answer: "26"}, false, "", "sub.borrow nearby clean 52-26"},
		{"arith.mult.double", generator.Problem{Question: `\(24 \times 6 = ?\)`, Answer: "144"}, false, "", "mult.double nearby clean 24x6"},
		{"arith.div.partial_quotients", generator.Problem{
			Question: "Divide 90 by 6 using partial quotients. What is the whole-number quotient? (enter a number)",
			Answer:   "15",
			Facts:    map[string]string{"dividend": "90", "divisor": "6", "quotient": "15", "remainder": "0"},
		}, false, "", "partial_quotients nearby clean 90/6"},
		{"arith.div.partial_quotients", generator.Problem{Question: "Divide 76 by 4 using partial quotients. What is the whole-number quotient? (enter a number)", Answer: "19"}, false, "", "partial_quotients nearby clean 76/4"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Use the protractor to measure the angle shown, in degrees. [protractor:35,85]", Answer: "50"}, false, "", "angle_measure nearby clean [35,85]"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Use the protractor to measure the angle shown, in degrees. [protractor:20,65]", Answer: "45"}, false, "", "angle_measure nearby clean [20,65]"},
		{"geo.basic.angle_measure", generator.Problem{Question: "Two angles sit side by side without overlapping. One measures 25 degrees and the other measures 55 degrees. What is the measure of the combined angle, in degrees?", Answer: "80"}, false, "", "angle_measure nearby clean 25+55"},
		{"frac.mixed.sub", generator.Problem{Question: `Subtract the mixed numbers $3 \frac{2}{6} - 2 \frac{5}{6}$.`, Answer: "3/6"}, false, "", "mixed.sub benign spaced mixed"},
		{"frac.mixed.sub", generator.Problem{Question: `Subtract the mixed numbers $3\frac{2}{6} - 2\frac{5}{6}$.`, Answer: "3/6"}, false, "", "mixed.sub benign adjacent mixed"},
		{"arith.dec.add", generator.Problem{Question: `Write $1\frac{3}{10}$ as hundredths.`, Answer: "30/100"}, false, "", "dec.add benign mixed 1 3/10"},
		{"arith.round.thousands", generator.Problem{Question: "Round 546,000 to the nearest 10,000. (enter a number)", Answer: "550000"}, false, "", "round.thousands nearby clean 546,000"},
	}
	for _, tc := range cases {
		rules, ok := rulesByTopic[tc.cid]
		if !ok {
			t.Fatalf("missing extracted rules for control topic %s", tc.cid)
		}
		reason, hit := g4CheckGeneratedProblemLeak(tc.cid, tc.prob, rules)
		if hit != tc.wantHit {
			t.Fatalf("control %s (%s): got hit=%v reason=%q, want hit=%v", tc.label, tc.cid, hit, reason, tc.wantHit)
		}
		if tc.wantReason != "" && !strings.Contains(reason, tc.wantReason) {
			t.Fatalf("control %s (%s): got reason=%q, want substring %q", tc.label, tc.cid, reason, tc.wantReason)
		}
	}
}

// Exercise the choices actually offered by each replayed item. KP 0 can
// share a stem with a rare guided variant. A correct worked solution cannot
// stand in for a first cue on a wrong option.
func checkGrade4ChoiceCues(t *testing.T, app *Server, cid string, kp int, p generator.Problem) int {
	t.Helper()
	rows := vcNativeOptionRe.FindAllStringSubmatch(p.Question, -1)
	if len(rows) == 0 {
		return 0
	}
	matched := 0
	for _, row := range rows {
		letter := row[1]
		key := strings.EqualFold(letter, p.Answer) || strings.EqualFold(strings.TrimSpace(row[2]), p.Answer)
		if key {
			matched++
		}
		r := app.eng.GradeAnswerForQuestion(cid, p.Question, p.Answer, letter)
		if r.Correct != key {
			t.Errorf("%s KP %d: letter %s disagrees with key %q for %q", cid, kp, letter, p.Answer, p.Question)
		}
		if !key && !isSubstantiveGrade4Feedback(r.Diagnosis) && !isSubstantiveGrade4Feedback(r.Feedback) {
			t.Errorf("%s KP %d: bare first cue for choice %s on %q", cid, kp, letter, p.Question)
		}
	}
	if len(rows) < 2 || matched != 1 {
		t.Fatalf("%s KP %d: expected a single correct choice for %q, key %q", cid, kp, p.Question, p.Answer)
	}
	return len(rows) - 1
}

// Probe both directions. A missing ten and an extra ten can follow different
// feedback paths, even on the same question. Letters, lists and non-integer
// keys have different contracts and do not belong in this count.
var grade4IntegerKey = regexp.MustCompile("^(?:[0-9]+|[1-9][0-9]{0,2}(?:,[0-9]{3})+)$")

func checkGrade4NeighborCues(t *testing.T, app *Server, cid string, kp int, p generator.Problem) int {
	t.Helper()
	raw := strings.TrimSpace(p.Answer)
	if !grade4IntegerKey.MatchString(raw) || vcNativeOptionRe.MatchString(p.Question) {
		return 0
	}
	key, err := strconv.Atoi(strings.ReplaceAll(raw, ",", ""))
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, delta := range []int{-10, -1, 1, 10} {
		if key+delta < 0 || (key < 10 && delta == 10) {
			continue
		}
		sub := strconv.Itoa(key + delta)
		r := app.eng.GradeAnswerForQuestion(cid, p.Question, p.Answer, sub)
		if r.Correct || (!isSubstantiveGrade4Feedback(r.Diagnosis) && !isSubstantiveGrade4Feedback(r.Feedback)) {
			t.Errorf("%s KP %d: wrong neighboring answer %s on %q (key %q) correct=%v cue=%q feedback=%q", cid, kp, sub, p.Question, p.Answer, r.Correct, r.Diagnosis, r.Feedback)
		}
		count++
	}
	return count
}

// TestGrade4CourseWide74LessonLeakSentinel scans all 74 Grade 4 topics
// (73 reviewed topics plus Lantern arith.mult.double) across every KP ordinal
// against each topic's on-disk SVG, DiagramAlt, ThinkPrompt, WorkedExample and
// Subgoals to ensure no lesson prints an exact practice problem or its reverse
// fact above the active practice card.
func TestGrade4CourseWide74LessonLeakSentinel(t *testing.T) {
	reg := generator.NewRegistry()
	genall.Register(reg)
	reg.SetGrade4(true)

	reviewed := concepts.Grade4ReviewedTopics()
	topicIDs := make([]string, 0, len(reviewed)+1)
	seenTopic := map[string]bool{}
	for _, tp := range reviewed {
		if !seenTopic[tp.ID] {
			seenTopic[tp.ID] = true
			topicIDs = append(topicIDs, tp.ID)
		}
	}
	if !seenTopic["arith.mult.double"] {
		topicIDs = append(topicIDs, "arith.mult.double")
	}
	if len(topicIDs) != 74 {
		t.Fatalf("expected 74 Grade 4 topics in course-wide Sentinel scan, got %d", len(topicIDs))
	}

	rulesByTopic := make(map[string]g4TopicLeakRuleSet, len(topicIDs))
	activeGuardTopics := 0
	var noRuleTopics []string
	for _, cid := range topicIDs {
		spec, ok := grade4LessonSpecFor(cid)
		if !ok {
			t.Fatalf("missing Grade 4 lesson spec for %s", cid)
		}
		rules, err := g4BuildTopicLeakRules(cid, spec)
		if err != nil {
			t.Fatal(err)
		}
		rulesByTopic[cid] = rules
		if rules.hasActiveGuard() {
			activeGuardTopics++
		} else {
			noRuleTopics = append(noRuleTopics, cid)
		}
	}

	if len(noRuleTopics) != 0 {
		t.Fatalf("no worked-example controls for %v", noRuleTopics)
	}
	assertG4LeakControls(t, rulesByTopic)

	totalDraws := 0
	for _, cid := range topicIDs {
		spec, _ := grade4LessonSpecFor(cid)
		rules := rulesByTopic[cid]
		kps := make([]int, 0, len(spec.KPs)+1)
		kps = append(kps, 0)
		for k := 1; k <= len(spec.KPs); k++ {
			kps = append(kps, k)
		}
		for _, kpOrd := range kps {
			for i := 0; i < 300; i++ {
				p, err := reg.GenerateContext(cid, generator.GeneratorContext{
					Difficulty: 0.35 + float64(i%3)*0.25,
					Seed:       int64(82000 + kpOrd*1000 + i),
					KPOrdinal:  kpOrd,
					Grade4:     true,
				})
				if err != nil {
					t.Fatalf("%s KP %d generate failed: %v", cid, kpOrd, err)
				}
				totalDraws++
				if reason, hit := g4CheckGeneratedProblemLeak(cid, p, rules); hit {
					t.Errorf("Course-wide Sentinel leak on %s KP %d (%s): Q=%q A=%q", cid, kpOrd, reason, p.Question, p.Answer)
					break
				}
			}
		}
	}
	t.Logf("Course-wide Sentinel visited %d topics (%d with active worked-example guards, %d without worked-example guards: %v), scanned %d generated Grade 4 items",
		len(topicIDs), activeGuardTopics, len(noRuleTopics), noRuleTopics, totalDraws)

	// Keep the normal draws above. Independently replay a smaller set across
	// every section, including KP 0, and bind its full contents to the receipt.
	base := int64(86753090)
	if raw, ok := os.LookupEnv("NIGHTFALL_REPLAY_SEED"); ok {
		var err error
		base, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || base < 1 || base > 1_000_000_000 {
			t.Fatal("NIGHTFALL_REPLAY_SEED must be an integer in 1..1000000000")
		}
	}
	// Isolated to this non-parallel test. Recent Go versions otherwise ignore
	// the registry's rand.Seed call. The learner runtime keeps its defaults.
	t.Setenv("GODEBUG", os.Getenv("GODEBUG")+",randseednop=0")
	digest := sha256.New()
	enc := json.NewEncoder(digest)
	sort.Strings(topicIDs)
	// Hand off the very same generated prompts to the production TS form guard.
	// Never use learner answers or a generator replica as the cross-language oracle.
	type formProbe struct {
		Topic, Question, Answer, Hint string
		KP                            int
		Whole                         bool
	}
	var probes []formProbe
	out := os.Getenv("NIGHTFALL_SENTINEL_FORMS")
	h, _ := durableFixture(t, true)
	app := h.app
	var guidedChoices, defaultChoices int
	var guidedNeighbors, defaultNeighbors int
	pairs := 0
	for _, cid := range topicIDs {
		spec, _ := grade4LessonSpecFor(cid)
		for kp := 0; kp <= len(spec.KPs); kp++ {
			for i := 0; i < 12; i++ {
				ctx := generator.GeneratorContext{
					Difficulty: 0.35 + float64(i%3)*0.25,
					Seed:       base + int64(kp*1000+i), KPOrdinal: kp, Grade4: true,
				}
				p, err := reg.GenerateContext(cid, ctx)
				if err != nil {
					t.Fatalf("%s KP %d seed %d: %v", cid, kp, ctx.Seed, err)
				}
				q, err := reg.GenerateContext(cid, ctx)
				if err != nil || !reflect.DeepEqual(p, q) {
					t.Fatalf("%s KP %d seed %d did not replay: %q vs %q (%v)", cid, kp, ctx.Seed, p.Question, q.Question, err)
				}
				if reason, hit := g4CheckGeneratedProblemLeak(cid, p, rulesByTopic[cid]); hit {
					t.Errorf("replay seed %d %s KP %d (%s): Q=%q A=%q", ctx.Seed, cid, kp, reason, p.Question, p.Answer)
				}
				wrongChoices := checkGrade4ChoiceCues(t, app, cid, kp, p)
				neighbors := checkGrade4NeighborCues(t, app, cid, kp, p)
				if kp == 0 {
					defaultChoices += wrongChoices
					defaultNeighbors += neighbors
				} else {
					guidedChoices += wrongChoices
					guidedNeighbors += neighbors
				}
				if out != "" {
					if result := app.eng.GradeAnswerForQuestion(cid, p.Question, p.Answer, p.Answer); !result.Correct {
						t.Errorf("%s KP %d: canonical answer %q refused for %q", cid, kp, p.Answer, p.Question)
					}
					payload := app.withAnswerFormat(map[string]any{"question": p.Question}, cid)
					hint, _ := payload["answer_hint"].(string)
					probes = append(probes, formProbe{cid, p.Question, p.Answer, hint, kp, engine.IsGrade4WholeNumberPrompt(cid, p.Question)})
				}
				if err := enc.Encode([]any{cid, kp, ctx.Seed, p}); err != nil {
					t.Fatal(err)
				}
				pairs++
			}
		}
	}
	if guidedChoices == 0 || defaultChoices == 0 {
		t.Fatal("missing choice checks for default or guided questions")
	}
	t.Logf("Grade 4 wrong choices checked: default=%d guided=%d", defaultChoices, guidedChoices)
	if guidedNeighbors == 0 || defaultNeighbors == 0 {
		t.Fatal("missing neighboring-answer checks for default or guided questions")
	}
	t.Logf("Grade 4 neighboring answers checked: default=%d guided=%d", defaultNeighbors, guidedNeighbors)
	if out != "" {
		data, err := json.Marshal(probes)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(out, data, 0600); err != nil {
			t.Fatal(err)
		}
		t.Logf("Grade 4 answer forms=%d digest=%x", len(probes), sha256.Sum256(data))
	}
	t.Logf("Grade 4 replay seed=%d pairs=%d digest=%x", base, pairs, digest.Sum(nil))
}

func TestGrade4PatternPredictionMatchesWorkedJumps(t *testing.T) {
	lesson := grade4ReviewedLessons["prealg.func.rule"]
	first := lesson.KPs[0]
	banner, parity := lesson.KPs[1], lesson.KPs[2]
	if !strings.Contains(banner.ThinkPrompt, "2 permanent") || !strings.Contains(banner.ThinkPrompt, "4 stars per panel") || !strings.Contains(banner.WorkedExample, `2 + 5 \times 4 = \mathbf{22}`) {
		t.Fatal("the banner must use the same corners and panels throughout")
	}
	if !strings.Contains(parity.ThinkPrompt, "starts at 3") || !strings.Contains(parity.ThinkPrompt, "add 5") || !strings.Contains(parity.WorkedExample, "3, 8, 13, 18") {
		t.Fatal("the parity prediction must match the worked sequence")
	}
	if !strings.Contains(first.ThinkPrompt, "4, 10, 16") || !strings.Contains(first.WorkedExample, "4, 10, 16, 22, "+`\mathbf{28}`) || !strings.Contains(lesson.DiagramAlt, "4, 10, 16, 22, 28") {
		t.Fatal("The fifth-term prediction must be resolved by the worked jumps and diagram")
	}
}

// These prompts ask for a prediction immediately before the diagram or proof
// appears. Check the quantities and units that actually resolve that prediction.
func TestGrade4DiagramPredictionsMatchWorkedExamples(t *testing.T) {
	// A shared topic image is normally supporting material. A leading
	// picture must resolve the very problem a child is being asked about.
	for id, lesson := range grade4ReviewedLessons {
		for i, kp := range lesson.KPs {
			if !kp.DiagramFirst {
				if strings.Contains(kp.WorkedExample, "chart above") {
					t.Errorf("%s section %d points above to a chart which follows it", id, i+1)
				}
				continue
			}
			if id != "arith.add.four_digit" || i != 0 {
				t.Errorf("%s section %d needs evidence for a leading diagram", id, i+1)
				continue
			}
			for _, n := range []string{"2,648", "1,527", "4,175"} {
				if !strings.Contains(lesson.DiagramAlt, n) || !strings.Contains(strings.ReplaceAll(kp.WorkedExample, "{,}", ","), n) ||
					(n != "4,175" && !strings.Contains(kp.ThinkPrompt, n)) {
					t.Errorf("%s leading chart does not resolve the same addition at %s", id, n)
				}
			}
		}
	}
	// The shared picture trades fifths. Never present that second example
	// as the model for the initial no-trade prediction.
	for _, id := range []string{"frac.mixed.add", "frac.mixed.sub"} {
		kps := grade4ReviewedLessons[id].KPs
		if strings.Contains(kps[0].WorkedExample, "diagram") || !strings.Contains(kps[1].WorkedExample, "the diagram") {
			t.Errorf("%s: keep the lesson's fifths diagram with the separate trading example", id)
		}
	}
	for _, c := range []struct {
		id                 string
		kp                 int
		prediction, worked []string
	}{
		{"geo.basic.angle_measure", 1, []string{"20 degrees", "75 degrees"}, []string{`75^\circ - 20^\circ = 55^\circ`}},
		{"geo.basic.angle_measure", 2, []string{"38 degrees", "27 degrees"}, []string{`38^\circ + 27^\circ = 65^\circ`}},
		{"geo.basic.angle_measure", 3, []string{"90-degree", "32 degrees"}, []string{`90^\circ - 32^\circ = 58^\circ`}},
		{"stat.data.line_plot", 1, []string{"three", "at least 1 inch"}, []string{`3 + 2 = \mathbf{5}`}},
		{"stat.data.line_plot", 2, []string{"1/4", "1 3/4", "Cover"}, []string{`1 - \frac{1}{4} = \frac{3}{4}`, `1 + \frac{4}{4}`}},
		{"stat.data.line_plot", 3, []string{"Two shells", "1 3/4 inches"}, []string{`1\frac{3}{4} + 1\frac{3}{4}`, `2 + \frac{6}{4}`, `\mathbf{3\frac{1}{2}}`}},
		{"frac.mixed.add", 1, []string{"1 2/8 + 2 3/8"}, []string{`1\frac{2}{8} + 2\frac{3}{8}`, `3\frac{5}{8}`}},
		{"frac.mixed.add", 2, []string{"1 5/6 + 2 4/6"}, []string{`1\frac{5}{6} + 2\frac{4}{6}`, `4\frac{3}{6}`}},
		{"frac.mixed.sub", 1, []string{"4 5/6 − 1 2/6"}, []string{`4\frac{5}{6} - 1\frac{2}{6}`, `3\frac{3}{6}`}},
		{"frac.mixed.sub", 2, []string{"5 2/8 − 1 5/8"}, []string{`5\frac{2}{8} - 1\frac{5}{8}`, `3\frac{5}{8}`}},
		{"prealg.measure.convert", 1, []string{"2 km 50 m", "250"}, []string{`2{,}050`, `250`}},
		{"prealg.measure.convert", 2, []string{"3 hr 20 min", "320"}, []string{`180 + 20 = \mathbf{200`, `320`}},
		{"prealg.measure.convert", 3, []string{"2 m 35 cm", "180 cm"}, []string{`235 - 180 = \mathbf{55`, `415`}},
		{"arith.add.four_digit", 3, []string{"3,864 + 2,329", "5,000 or 6,200"}, []string{`3{,}900 + 2{,}300 = 6{,}200`, `6{,}193`}},
		{"frac.mixed.convert", 2, []string{`\frac{17}{5}`}, []string{`\frac{17}{5} = 3\frac{2}{5}`, `3 2/5`}},
		// These examples follow a shared diagram. Ask a new question so
		// reading the earlier worked result cannot settle the prediction.
		{"arith.ops.compensation", 2, []string{"47 + 7", "57"}, []string{"10 - 7 = 3", "57 - 3 = 54"}},
		{"arith.factor.even_odd", 2, []string{"8 + 7", "pairs"}, []string{"8 + 7 = 15", "odd"}},
		{"arith.factor.multiple", 2, []string{"26", "13", "both"}, []string{"13 \\times 2 = 26", "13 \\times 1 = 13"}},
		{"arith.ops.making_ten", 2, []string{"28 + 9", "30"}, []string{"28 + 2 = 30", "9 - 2 = 7"}},
		{"arith.ops.making_ten", 3, []string{"35 + 8", "two hops"}, []string{"35 + 5 = 40", "40 + 3 = 43"}},
		{"arith.add.single", 1, []string{"5 blue shells", "4 amber shells"}, []string{`5 + 4 = 9`}},
		{"arith.sub.single", 1, []string{"Nine lanterns", "3 are taken inside"}, []string{`9 - 3 = 6`, `6 + 3 = 9`}},
	} {
		kp := grade4ReviewedLessons[c.id].KPs[c.kp-1]
		for _, s := range c.prediction {
			if !strings.Contains(kp.ThinkPrompt, s) {
				t.Errorf("%s section %d prediction should use diagram quantity %q", c.id, c.kp, s)
			}
		}
		for _, s := range c.worked {
			if !strings.Contains(kp.WorkedExample, s) {
				t.Errorf("%s section %d explanation missing %q", c.id, c.kp, s)
			}
		}
	}
}

// Check each prediction against its own reveal, never against the union of a
// whole lesson. Preserve a fraction as well as its parts so that 1/4 and 3/8
// cannot stand in for 1/8 just because both digits occur on the page.
var g4PredictionNumbers = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)?`)
var g4PredictionFractions = regexp.MustCompile(`[0-9]+/[0-9]+`)

func g4PredictionValues(text string) map[string]bool {
	values := make(map[string]bool)
	normalized := g4NormalizeLeakText(strings.NewReplacer(`\div`, " ", "÷", " ").Replace(text))
	for _, pattern := range []*regexp.Regexp{g4PredictionNumbers, g4PredictionFractions} {
		for _, value := range pattern.FindAllString(normalized, -1) {
			values[value] = true
		}
	}
	return values
}

func TestGrade4PredictionQuantitiesReachReveal(t *testing.T) {
	// Alternatives the learner is invited to rule out or compare against.
	// Only individual numbers can be exempted, never an entire example.
	contrasts := map[string][]string{
		// Comparison bounds and rounding places, not input values.
		"arith.add.four_digit.1":        {"3000", "4000"},
		"arith.round.thousands.2":       {"1000"},
		"arith.div.partial_quotients.1": {"20"},
		"arith.mult.triple.1":           {"120"},
		// Wrong proposals, such as the hundreds digit without the carry.
		"arith.add.triple.1":           {"5"},
		"arith.mult.concept.1":         {"11"},
		"arith.mult.double.1":          {"123"},
		"arith.mult.area_model.1":      {"224"},
		"arith.ops.doubling_halving.2": {"24"},
		"frac.sub.same.1":              {"0", "4/0"},
	}
	prompts, numeric := 0, 0
	check := func(cid string, lesson grade4LessonSpec) {
		for i, kp := range lesson.KPs {
			if kp.ThinkPrompt == "" {
				continue
			}
			prompts++
			key := fmt.Sprintf("%s.%d", cid, i+1)
			if strings.TrimSpace(kp.WorkedExample) == "" {
				t.Errorf("%s has no reveal", key)
			}
			q := g4PredictionValues(kp.ThinkPrompt)
			if len(q) == 0 {
				continue
			}
			numeric++
			answer := g4PredictionValues(kp.WorkedExample)
			for _, value := range contrasts[key] {
				delete(q, value)
			}
			if len(q) == 0 {
				t.Errorf("%s no prediction quantities left to check", key)
			}
			for value := range q {
				if !answer[value] {
					t.Errorf("%s unresolved %s", key, value)
				}
			}
		}
	}
	for cid, lesson := range grade4ReviewedLessons {
		check(cid, lesson)
	}
	check("arith.mult.double", grade4LanternFallbackLesson)
	t.Logf("Checked %d prediction/reveal pairs, %d with numeric anchors", prompts, numeric)
	if prompts < 150 || numeric < 146 {
		t.Error("prediction coverage fell below the reviewed course")
	}
}

func TestGrade4PracticeRestartPrefersUnseenStems(t *testing.T) {
	// Go 1.26 ignores rand.Seed by default. Reuse one pool across these HTTP requests only.
	t.Setenv("GODEBUG", os.Getenv("GODEBUG")+",randseednop=0")
	t.Run("story_calculations", verifyPracticeStoryFreshness)
	h, restart := durableFixture(t, true)
	learner, sibling := h.profile(t, true), h.profile(t, true)
	const topic = "arith.mult.concept"
	for _, g := range []restartIdentity{learner, sibling} {
		el, err := h.app.eng.EligibilityFor(g.ID, topic)
		if err != nil {
			t.Fatal(err)
		}
		for _, pre := range el.Prerequisites {
			if err := h.db.UpsertProgress(&storage.ConceptProgress{
				StudentID: g.ID, ConceptID: pre.ConceptID, Status: "MASTERED", Attempts: 6, Streak: 6,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	open := func(g restartIdentity) []string {
		t.Helper()
		// The same reachable pool is deliberate. No client exclusions survive a restart.
		req := httptest.NewRequest(http.MethodGet, "/api/lessons/"+topic+"/practice?count=3&kp_ordinal=1&difficulty=0.4&seed=437", nil)
		req.Header.Set("Authorization", "Bearer "+g.Token)
		res := httptest.NewRecorder()
		h.mux.ServeHTTP(res, req)
		var body struct{ Questions []struct{ Question string } }
		if res.Code != http.StatusOK || json.Unmarshal(res.Body.Bytes(), &body) != nil || len(body.Questions) < 2 {
			t.Fatalf("practice reopen: status %d, got %d items", res.Code, len(body.Questions))
		}
		return []string{body.Questions[0].Question, body.Questions[1].Question}
	}
	first := open(learner)
	history := map[string]bool{}
	for round := 0; round < 3; round++ {
		questions := first
		if round > 0 {
			questions = open(learner)
		}
		session, err := h.db.CreateSession(learner.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range questions {
			if history[q] {
				t.Fatalf("round %d repeated %q despite available alternatives", round+1, q)
			}
			history[q] = true
			var n, size int
			if _, err := fmt.Sscanf(q, "%d groups of %d = ?", &n, &size); err != nil {
				t.Fatalf("unexpected groups item %q", q)
			}
			answer := strconv.Itoa(n * size)
			if _, err := h.db.RecordAttempt(storage.AttemptEntry{
				SessionID: session.ID, StudentID: learner.ID, ConceptID: topic, Source: "practice",
				Question: q, Answer: answer, Expected: answer, Correct: true, Timestamp: time.Now(),
			}); err != nil {
				t.Fatal(err)
			}
		}
		if round == 0 {
			h = restart()
		}
	}
	// Seeing the same stem with different option order is still a repeat.
	other := storage.Question{Question: "How many groups?\n\nA) 3\nB) 2"}
	seen := storage.Question{Question: "How many groups?\n\nA) 2\nB) 3"}
	clean := storage.Question{Question: "How many rows?"}
	recent := map[string]bool{generator.QuestionStem(seen.Question): true}
	prompt := func(q storage.Question) string { return q.Question }
	if got := preferUnseenPractice([]storage.Question{other, clean}, recent, prompt); len(got) != 1 || got[0].Question != clean.Question {
		t.Fatalf("option shuffle was treated as new: %v", got)
	}
	if got := preferUnseenPractice([]storage.Question{other}, recent, prompt); len(got) != 1 || got[0].Question != other.Question {
		t.Fatalf("exhausted pool stranded learner: %v", got)
	}

	if !reflect.DeepEqual(open(sibling), first) {
		t.Fatal("one learner's practice changed another's first questions")
	}
	h.app.grade4 = false
	if !reflect.DeepEqual(open(learner), first) {
		t.Fatal("flag-off used the family practice history")
	}
}
