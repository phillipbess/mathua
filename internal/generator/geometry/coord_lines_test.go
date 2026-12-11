package geometry

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func loadCoordLinesRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func parseLineEquation(eq string) (*big.Rat, *big.Rat, error) {
	re := regexp.MustCompile(`^y=(?:(\(-?\d+/\d+\)|-?\d+/\d+|-?\d+)?)x([+-]\d+(?:/\d+)?)?$`)
	m := re.FindStringSubmatch(eq)
	if m == nil {
		return nil, nil, fmt.Errorf("cannot parse line equation %q", eq)
	}
	slopeToken := strings.TrimPrefix(strings.TrimSuffix(m[1], ")"), "(")
	if slopeToken == "" {
		slopeToken = "1"
	} else if slopeToken == "-" {
		slopeToken = "-1"
	}
	slope, ok := new(big.Rat).SetString(slopeToken)
	if !ok {
		return nil, nil, fmt.Errorf("bad slope token %q in %q", slopeToken, eq)
	}
	intercept := new(big.Rat)
	if m[2] != "" {
		bStr := strings.TrimPrefix(m[2], "+")
		if _, ok := intercept.SetString(bStr); !ok {
			return nil, nil, fmt.Errorf("bad intercept token %q in %q", m[2], eq)
		}
	}
	return slope, intercept, nil
}

func ratEvalLine(m, b *big.Rat, x int64) *big.Rat {
	out := new(big.Rat).Mul(m, big.NewRat(x, 1))
	return out.Add(out, b)
}

type lineEquationCase struct {
	x1, y1, x2, y2 int64
	wantIntercept  string
	draw           int
}

func checkCoordLinesEquationBranch(t *testing.T, router *grader.Router, typ grader.GradingType, p generator.Problem, tc lineEquationCase) {
	t.Helper()
	if strings.Contains(p.Answer, "+-") || strings.Contains(p.Answer, "+0") {
		t.Fatalf("draw %d: uncleaned sign formatting in answer %q", tc.draw, p.Answer)
	}
	gotM, gotB, err := parseLineEquation(p.Answer)
	if err != nil {
		t.Fatalf("draw %d: %v", tc.draw, err)
	}
	if ratEvalLine(gotM, gotB, tc.x1).Cmp(big.NewRat(tc.y1, 1)) != 0 {
		t.Fatalf("draw %d: equation %q does not pass through (%d,%d)", tc.draw, p.Answer, tc.x1, tc.y1)
	}
	if ratEvalLine(gotM, gotB, tc.x2).Cmp(big.NewRat(tc.y2, 1)) != 0 {
		t.Fatalf("draw %d: equation %q does not pass through (%d,%d)", tc.draw, p.Answer, tc.x2, tc.y2)
	}
	if p.Facts["intercept"] != tc.wantIntercept {
		t.Fatalf("draw %d: fact intercept=%q, want %q", tc.draw, p.Facts["intercept"], tc.wantIntercept)
	}
	if p.Facts["equation"] != p.Answer || p.Facts["answer"] != p.Answer {
		t.Fatalf("draw %d: facts equation=%q answer=%q disagree with Answer=%q", tc.draw, p.Facts["equation"], p.Facts["answer"], p.Answer)
	}
	wantStep := fmt.Sprintf("gives y-intercept %s, so the line is %s.", tc.wantIntercept, p.Answer)
	wantClose := fmt.Sprintf("So the answer is %s.", p.Answer)
	if !strings.Contains(p.Explanation, wantStep) || !strings.Contains(p.Explanation, wantClose) {
		t.Fatalf("draw %d: explanation %q missing %q or %q", tc.draw, p.Explanation, wantStep, wantClose)
	}
	if strings.Contains(p.Explanation, "The slope is y=") {
		t.Fatalf("draw %d: explanation %q prints equation as slope", tc.draw, p.Explanation)
	}
	res := router.Grade(typ, p.Answer, p.Answer)
	if res.Unavailable || !res.Correct {
		t.Fatalf("draw %d: grader rejected canonical answer %q (unavailable=%v feedback=%q)", tc.draw, p.Answer, res.Unavailable, res.Feedback)
	}
}

func TestCoordLinesSlopeFactAndFormatting(t *testing.T) {
	reg := loadCoordLinesRegistry(t)
	typ := grader.GradingType(geometryShippedTypes(t)["geo.coord.lines"])
	router := grader.NewRouter()
	defer router.Close()

	rePts := regexp.MustCompile(`(?:\$|\\\()\((-?\d+),(-?\d+)\)(?:\$|\\\)) and (?:\$|\\\()\((-?\d+),(-?\d+)\)(?:\$|\\\))`)
	slopeCount, eqCount, negInterceptCount, fracSlopeCount := 0, 0, 0, 0

	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("geo.coord.lines", generator.GeneratorContext{
			Difficulty: float64(i%11) / 10.0,
			Seed:       int64(7000 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate failed: %v", i, err)
		}
		if strings.Contains(p.Explanation, "[[") || strings.Contains(p.Explanation, "+-") {
			t.Fatalf("draw %d: invalid explanation %q", i, p.Explanation)
		}
		m := rePts.FindStringSubmatch(p.Question)
		if m == nil {
			t.Fatalf("draw %d: unexpected question %q", i, p.Question)
		}
		x1, _ := strconv.ParseInt(m[1], 10, 64)
		y1, _ := strconv.ParseInt(m[2], 10, 64)
		x2, _ := strconv.ParseInt(m[3], 10, 64)
		y2, _ := strconv.ParseInt(m[4], 10, 64)

		slopeRat := big.NewRat(y2-y1, x2-x1)
		interceptRat := new(big.Rat).Sub(big.NewRat(y1, 1), new(big.Rat).Mul(slopeRat, big.NewRat(x1, 1)))
		wantSlope := slopeRat.RatString()
		wantIntercept := interceptRat.RatString()

		if p.Facts["slope"] != wantSlope {
			t.Fatalf("draw %d: fact slope=%q, want %q for (%d,%d) to (%d,%d)", i, p.Facts["slope"], wantSlope, x1, y1, x2, y2)
		}
		wantSlopeLine := fmt.Sprintf("That gives a slope of %s.", wantSlope)
		if !strings.Contains(p.Explanation, wantSlopeLine) {
			t.Fatalf("draw %d: explanation %q missing %q", i, p.Explanation, wantSlopeLine)
		}

		if strings.HasPrefix(p.Question, "What is the slope") {
			slopeCount++
			if p.Answer != wantSlope || strings.Contains(p.Explanation, "y-intercept") {
				t.Fatalf("draw %d: slope branch answer=%q explanation=%q", i, p.Answer, p.Explanation)
			}
			res := router.Grade(typ, p.Answer, wantSlope)
			if res.Unavailable || !res.Correct {
				t.Fatalf("draw %d: slope branch rejected %q against %q", i, wantSlope, p.Answer)
			}
			continue
		}
		eqCount++
		if interceptRat.Sign() < 0 {
			negInterceptCount++
		}
		if !slopeRat.IsInt() {
			fracSlopeCount++
		}
		checkCoordLinesEquationBranch(t, router, typ, p, lineEquationCase{
			x1: x1, y1: y1, x2: x2, y2: y2,
			wantIntercept: wantIntercept,
			draw:          i,
		})
	}
	if slopeCount == 0 || eqCount == 0 || negInterceptCount == 0 || fracSlopeCount == 0 {
		t.Fatalf("insufficient branch coverage: slope=%d eq=%d negB=%d fracM=%d", slopeCount, eqCount, negInterceptCount, fracSlopeCount)
	}
}
