package server

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
)

var (
	p1DivisibilityRe = regexp.MustCompile(`Is (\d+) divisible by (\d+)\?`)
	p1WholeCompareRe = regexp.MustCompile(`makes (.+?) ___ (.+?) true`)
	p1IntTokenRe     = regexp.MustCompile(`[\d,]+`)
)

func p1SolveDivisibilitySemantic(q string) (string, bool) {
	m := p1DivisibilityRe.FindStringSubmatch(generator.QuestionStem(q))
	if m == nil {
		return "", false
	}
	n, e1 := strconv.Atoi(m[1])
	d, e2 := strconv.Atoi(m[2])
	if e1 != nil || e2 != nil || d <= 0 {
		return "", false
	}
	if n%d == 0 {
		return "Yes", true
	}
	return "No", true
}

func p1SolveWholeCompareSemantic(q string) (string, bool) {
	m := p1WholeCompareRe.FindStringSubmatch(generator.QuestionStem(q))
	if m == nil {
		return "", false
	}
	evalSide := func(s string) (int, bool) {
		toks := p1IntTokenRe.FindAllString(s, 8)
		if len(toks) == 0 {
			return 0, false
		}
		sum := 0
		for _, tok := range toks {
			v, err := strconv.Atoi(strings.ReplaceAll(tok, ",", ""))
			if err != nil {
				return 0, false
			}
			sum += v
		}
		return sum, true
	}
	lv, okL := evalSide(m[1])
	rv, okR := evalSide(m[2])
	if !okL || !okR {
		return "", false
	}
	if lv < rv {
		return "<", true
	}
	if lv > rv {
		return ">", true
	}
	return "=", true
}

type p1TransitionStats struct {
	batches         int
	firstChanges    int
	allChanges      int
	boundaryChanges int
	boundaryPairs   int
	marginal        map[string]int
	pos0TotalByAns  map[string]int
	pos0RepeatByAns map[string]int
}

func p1ComputeTransitionStats(batches [][]string) p1TransitionStats {
	st := p1TransitionStats{
		marginal:        map[string]int{},
		pos0TotalByAns:  map[string]int{},
		pos0RepeatByAns: map[string]int{},
	}
	for i, b := range batches {
		if len(b) < 3 {
			continue
		}
		st.batches++
		for _, a := range b[:3] {
			st.marginal[a]++
		}
		st.pos0TotalByAns[b[0]]++
		if b[0] == b[1] {
			st.pos0RepeatByAns[b[0]]++
		} else {
			st.firstChanges++
			st.allChanges++
		}
		if b[1] != b[2] {
			st.allChanges++
		}
		if i > 0 && len(batches[i-1]) >= 3 {
			st.boundaryPairs++
			if batches[i-1][2] != b[0] {
				st.boundaryChanges++
			}
		}
	}
	return st
}

// p1ValidateOrdinaryTransitions checks whether within-batch adjacent semantic
// answers match the natural independent base rate and cross-batch boundary rate,
// rejecting forced alternation and token-repeat regressions without imposing a
// rigid 50/50 quota.
func p1ValidateOrdinaryTransitions(batches [][]string) error {
	st := p1ComputeTransitionStats(batches)
	if st.batches < 20 {
		return fmt.Errorf("too few batches (%d)", st.batches)
	}
	totalItems := float64(st.batches * 3)
	sumSq := 0.0
	for _, c := range st.marginal {
		p := float64(c) / totalItems
		sumSq += p * p
	}
	baseChange := 1.0 - sumSq
	firstRate := float64(st.firstChanges) / float64(st.batches)
	allRate := float64(st.allChanges) / float64(st.batches*2)
	if math.Abs(firstRate-baseChange) > 0.16 {
		return fmt.Errorf("pos0->pos1 change rate %.3f diverges from base %.3f", firstRate, baseChange)
	}
	if math.Abs(allRate-baseChange) > 0.16 {
		return fmt.Errorf("adjacent change rate %.3f diverges from base %.3f", allRate, baseChange)
	}
	if st.boundaryPairs > 0 {
		boundaryRate := float64(st.boundaryChanges) / float64(st.boundaryPairs)
		if math.Abs(firstRate-boundaryRate) > 0.20 {
			return fmt.Errorf("within-batch change %.3f diverges from cross-batch %.3f", firstRate, boundaryRate)
		}
	}
	for ans, total := range st.pos0TotalByAns {
		if total < 25 {
			continue
		}
		pAns := float64(st.marginal[ans]) / totalItems
		if pAns <= 0 || float64(total)*pAns < 6.0 {
			continue
		}
		se := math.Sqrt(pAns * (1.0 - pAns) / float64(total))
		minRate := math.Max(0.02, pAns-3.5*se)
		repRate := float64(st.pos0RepeatByAns[ans]) / float64(total)
		if st.pos0RepeatByAns[ans] == 0 || repRate < minRate {
			return fmt.Errorf("prior answer %q repeated only %d/%d (%.3f < %.3f, base %.3f)",
				ans, st.pos0RepeatByAns[ans], total, repRate, minRate, pAns)
		}
	}
	return nil
}

func checkP1TransitionOracleNegativeControls(t *testing.T) {
	t.Helper()
	// 1. Alternating-only binary sequence (199/200 flips, token 1 repeat) must fail.
	altBin := make([][]string, 200)
	for i := range altBin {
		if i == 0 {
			altBin[i] = []string{"Yes", "Yes", "No"}
		} else if i%2 == 0 {
			altBin[i] = []string{"Yes", "No", "Yes"}
		} else {
			altBin[i] = []string{"No", "Yes", "No"}
		}
	}
	if err := p1ValidateOrdinaryTransitions(altBin); err == nil {
		t.Fatal("transition oracle failed to reject 199/200 alternating binary regression")
	}
	// 2. Alternating-only 3-symbol comparison (200/200 flips) must fail.
	altCmp := make([][]string, 200)
	syms := []string{"<", ">", "="}
	for i := range altCmp {
		altCmp[i] = []string{syms[i%3], syms[(i+1)%3], syms[(i+2)%3]}
	}
	if err := p1ValidateOrdinaryTransitions(altCmp); err == nil {
		t.Fatal("transition oracle failed to reject 200/200 alternating comparison regression")
	}
	// 3. Natural balanced binary sequence with repeats passes cleanly.
	natBin := make([][]string, 200)
	patterns := [][]string{
		{"Yes", "Yes", "No"}, {"Yes", "No", "No"},
		{"No", "No", "Yes"}, {"No", "Yes", "Yes"},
	}
	for i := range natBin {
		natBin[i] = patterns[i%len(patterns)]
	}
	if err := p1ValidateOrdinaryTransitions(natBin); err != nil {
		t.Fatalf("transition oracle rejected valid natural binary sequence: %v", err)
	}
}

func checkP1LiveSemanticTransitions(t *testing.T, h *restartHost, who restartIdentity) {
	t.Helper()
	seedRanges := [][2]int{{712000, 712099}, {834311, 834410}}
	cases := []struct {
		name  string
		cid   string
		kp    int
		solve func(string) (string, bool)
	}{
		{"divisibility-kp1", "arith.factor.divisibility", 1, p1SolveDivisibilitySemantic},
		{"divisibility-kp3", "arith.factor.divisibility", 3, p1SolveDivisibilitySemantic},
		{"compare-whole-kp1", "arith.compare.whole", 1, p1SolveWholeCompareSemantic},
	}
	for _, tc := range cases {
		var allBatches [][]string
		for _, sr := range seedRanges {
			for seed := sr[0]; seed <= sr[1]; seed++ {
				url := fmt.Sprintf("/api/lessons/%s/practice?count=3&kp_ordinal=%d&difficulty=0.4&seed=%d", tc.cid, tc.kp, seed)
				raw := familyRequest(t, h, who, http.MethodGet, url, "", http.StatusOK)
				var resp struct {
					Questions []struct {
						Question string `json:"question"`
					} `json:"questions"`
				}
				if err := json.Unmarshal([]byte(raw), &resp); err != nil {
					t.Fatalf("%s seed %d decode: %v", tc.name, seed, err)
				}
				if len(resp.Questions) != 3 {
					t.Fatalf("%s seed %d returned %d items, want 3", tc.name, seed, len(resp.Questions))
				}
				row := make([]string, 0, 3)
				for idx, q := range resp.Questions {
					sem, ok := tc.solve(q.Question)
					if !ok {
						t.Fatalf("%s seed %d item %d unparsed: %q", tc.name, seed, idx, q.Question)
					}
					row = append(row, sem)
				}
				allBatches = append(allBatches, row)
			}
		}
		if err := p1ValidateOrdinaryTransitions(allBatches); err != nil {
			t.Fatalf("%s failed ordinary semantic transition check: %v", tc.name, err)
		}
		st := p1ComputeTransitionStats(allBatches)
		t.Logf("%s: pos0->pos1 change=%d/%d all=%d/%d boundary=%d/%d marginal=%v repeats=%v",
			tc.name, st.firstChanges, st.batches, st.allChanges, st.batches*2,
			st.boundaryChanges, st.boundaryPairs, st.marginal, st.pos0RepeatByAns)
	}
}
