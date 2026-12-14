package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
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
				if !strings.Contains(joined, "Start with the larger number") || !strings.Contains(joined, "Count on by the other number") || strings.Contains(strings.ToLower(joined), "second number") {
					t.Fatalf("arith.add.single subgoals must work for either addend order: %q", joined)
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
	for _, id := range []string{"arith.add.four_digit", "arith.mult.tables", "arith.div.concept", "arith.sub.zeros", "arith.ops.compensation", "frac.basics.equivalent", "arith.dec.compare", "geo.basic.angles", "geo.quad.area", "geo.transform.symmetry", "arith.factor.prime", "arith.mult.two_by_two", "arith.ops.doubling_halving", "arith.place.expanded", "arith.time.elapsed", "arith.money.change"} {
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
		// 1 of 1 independent -> early_check (must not overstate as demonstrated), and newer practice must not pull forward its date.
		{ConceptID: "arith.add.carry", Source: "quiz", Correct: true, Timestamp: now.Add(-5 * 24 * time.Hour)},
		{ConceptID: "arith.add.carry", Source: "practice", Correct: true, Timestamp: now.Add(-10 * time.Minute)},
		// 1 of 5 independent (latest correct after 4 misses) -> mixed, NOT demonstrated.
		{ConceptID: "arith.sub.zeros", Source: "quiz", Correct: false, Timestamp: now.Add(-4 * 24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "quiz", Correct: false, Timestamp: now.Add(-3 * 24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "review", Correct: false, Timestamp: now.Add(-2 * 24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "review", Correct: false, Timestamp: now.Add(-24 * time.Hour)},
		{ConceptID: "arith.sub.zeros", Source: "review", Correct: true, Timestamp: now.Add(-2 * time.Hour)},
		// 2 of 2 same-day independent -> demonstrated.
		{ConceptID: "arith.add.triple", Source: "quiz", Correct: true, Timestamp: now.Add(-3 * time.Hour)},
		{ConceptID: "arith.add.triple", Source: "review", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Sustained independent success spanning >= 7 days -> retained.
		{ConceptID: "arith.mult.2_5_10", Source: "quiz", Correct: true, Timestamp: now.Add(-10 * 24 * time.Hour)},
		{ConceptID: "arith.mult.2_5_10", Source: "review", Correct: true, Timestamp: now.Add(-2 * 24 * time.Hour)},
		{ConceptID: "arith.mult.2_5_10", Source: "review", Correct: true, Timestamp: now.Add(-1 * time.Hour)},
		// Latest independent miss -> needs_check; future-dated answer ignored by clock-rollback guard.
		{ConceptID: "arith.mult.tables", Source: "quiz", Correct: false, Timestamp: now.Add(-15 * time.Minute)},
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
		t.Fatalf("mult.2_5_10 >=7d retained mismatch: %+v", byID["arith.mult.2_5_10"])
	}
	if byID["arith.mult.tables"].Status != "needs_check" || byID["arith.mult.tables"].Independent != 1 || byID["arith.mult.tables"].Correct != 0 {
		t.Fatalf("tables clock guard / needs_check mismatch: %+v", byID["arith.mult.tables"])
	}
	if byID["arith.add.double"].Status != "untested" {
		t.Fatalf("double untested mismatch: %+v", byID["arith.add.double"])
	}
	if byID["arith.div.concept"].Status != "untested" || byID["arith.place.millions"].Status != "untested" || byID["frac.basics.equivalent"].Status != "untested" || byID["arith.dec.compare"].Status != "untested" || byID["geo.basic.points_lines"].Status != "untested" || byID["geo.transform.symmetry"].Status != "untested" || byID["arith.factor.prime"].Status != "untested" || byID["arith.ops.fact_families"].Status != "untested" || byID["arith.place.expanded"].Status != "untested" || byID["arith.time.elapsed"].Status != "untested" || byID["arith.money.change"].Status != "untested" {
		t.Fatalf("batch 2/3/4/5/6 topic coverage entries missing: div=%+v millions=%+v equiv=%+v dec=%+v geo=%+v sym=%+v prime=%+v ff=%+v exp=%+v time=%+v money=%+v", byID["arith.div.concept"], byID["arith.place.millions"], byID["frac.basics.equivalent"], byID["arith.dec.compare"], byID["geo.basic.points_lines"], byID["geo.transform.symmetry"], byID["arith.factor.prime"], byID["arith.ops.fact_families"], byID["arith.place.expanded"], byID["arith.time.elapsed"], byID["arith.money.change"])
	}
	if len(got) != 62 {
		t.Fatalf("expected 62 reviewed topics across Batches 1 to 6, got %d", len(got))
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
