package arithmetic

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/solutions"
)

func tier2LiveRegistry(t *testing.T) *generator.Registry {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	return reg
}

func roundHalfUp(n, unit int) int {
	return ((n + unit/2) / unit) * unit
}

func roundHalfEven(n, unit int) int {
	q := n / unit
	r := n % unit
	if 2*r > unit {
		return (q + 1) * unit
	}
	if 2*r < unit {
		return q * unit
	}
	if q%2 != 0 {
		return (q + 1) * unit
	}
	return q * unit
}

func latticeProductFromDiagonals(a, b int) (unitsDiag, tensDiag, fullProduct int) {
	t, u := a/10, a%10
	v, w := b/10, b%10
	tv, uv, tw, uw := t*v, u*v, t*w, u*w
	unitsDiag = uw % 10
	tensDiag = tw%10 + uw/10 + uv%10
	hundredsDiag := tw/10 + tv%10 + uv/10
	thousandsDiag := tv / 10
	d0 := unitsDiag
	tSum := tensDiag
	d1 := tSum % 10
	hSum := hundredsDiag + tSum/10
	d2 := hSum % 10
	d3 := thousandsDiag + hSum/10
	fullProduct = d3*1000 + d2*100 + d1*10 + d0
	return unitsDiag, tensDiag, fullProduct
}

func TestTier2AuditTimeDurationStaysWithinDay(t *testing.T) {
	reg := tier2LiveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`starts at minute (\d+) of the day and ends at minute (\d+)`)
	rand.Seed(20260401)
	for kp := 1; kp <= 3; kp++ {
		draws := 300
		if kp == 3 {
			draws = 2000
		}
		for i := 0; i < draws; i++ {
			p, err := reg.GenerateContext("arith.time.duration", generator.GeneratorContext{KPOrdinal: kp})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected prompt: %q", kp, p.Question)
			}
			start, _ := strconv.Atoi(m[1])
			end, _ := strconv.Atoi(m[2])
			if start < 0 || end <= start || end > 1439 {
				t.Fatalf("kp%d out-of-day minute range [%d, %d] in %q", kp, start, end, p.Question)
			}
			want := end - start
			wantStr := strconv.Itoa(want)
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d prompt %q rejected independent answer %s (expected %q)", kp, p.Question, wantStr, p.Answer)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
				t.Fatalf("kp%d prompt %q accepted wrong answer %d", kp, p.Question, want+1)
			}
			if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
				t.Fatalf("kp%d unresolved placeholders %v in %q", kp, left, p.Explanation)
			}
			for _, tok := range []string{strconv.Itoa(start), strconv.Itoa(end), wantStr} {
				if !strings.Contains(p.Explanation, tok) {
					t.Fatalf("kp%d rendered explanation missing %s: %q", kp, tok, p.Explanation)
				}
			}
		}
	}
}

func TestTier2AuditEstimateQuotientExactUnambiguousDivision(t *testing.T) {
	reg := tier2LiveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	reEst := regexp.MustCompile(`Estimate (\d+) divided by (\d+)`)
	reExact := regexp.MustCompile(`exact quotient when (\d+) is divided by (\d+)`)
	rand.Seed(20260402)
	for kp := 1; kp <= 3; kp++ {
		draws := 600
		if kp == 3 {
			draws = 100
		}
		for i := 0; i < draws; i++ {
			p, err := reg.GenerateContext("arith.estimate.quotient", generator.GeneratorContext{KPOrdinal: kp})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			if kp == 3 {
				m := reExact.FindStringSubmatch(p.Question)
				if m == nil {
					t.Fatalf("kp3 unexpected prompt: %q", p.Question)
				}
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				if b == 0 || a%b != 0 {
					t.Fatalf("kp3 non-exact division %d / %d", a, b)
				}
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(a/b)); !res.Correct {
					t.Fatalf("kp3 rejected %d for %q", a/b, p.Question)
				}
				continue
			}
			m := reEst.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d unexpected prompt: %q", kp, p.Question)
			}
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			aUnit := 10
			if kp == 1 {
				aUnit = 100
			}
			a0 := roundHalfUp(a, aUnit)
			b0 := roundHalfUp(b, 10)
			if a0 != roundHalfEven(a, aUnit) || b0 != roundHalfEven(b, 10) {
				t.Fatalf("kp%d midpoint rounding tie on %d / %d in %q", kp, a, b, p.Question)
			}
			if a0 <= 0 || b0 <= 0 || a0%b0 != 0 {
				t.Fatalf("kp%d non-exact rounded quotient %d / %d from %q (answer %q)", kp, a0, b0, p.Question, p.Answer)
			}
			want := a0 / b0
			wantStr := strconv.Itoa(want)
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d prompt %q rejected exact rounded quotient %s (expected %q)", kp, p.Question, wantStr, p.Answer)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
				t.Fatalf("kp%d prompt %q accepted wrong answer %d", kp, p.Question, want+1)
			}
			if kp == 2 && strings.Contains(p.Explanation, "about") {
				t.Fatalf("kp2 explanation falsely hedges exact rounded quotient %d / %d = %d: %q", a0, b0, want, p.Explanation)
			}
			for _, tok := range []string{strconv.Itoa(a0), strconv.Itoa(b0), wantStr} {
				if !strings.Contains(p.Explanation, tok) {
					t.Fatalf("kp%d explanation missing %s: %q", kp, tok, p.Explanation)
				}
			}
		}
	}
}

func TestTier2AuditLatticePromptSelfContainedAndTrueDiagonals(t *testing.T) {
	reg := tier2LiveRegistry(t)
	router := grader.NewRouter()
	t.Cleanup(router.Close)

	re := regexp.MustCompile(`\$(\d+)\\times(\d+)\$`)
	rand.Seed(20260403)
	for kp := 1; kp <= 3; kp++ {
		for i := 0; i < 300; i++ {
			p, err := reg.GenerateContext("arith.mult.lattice", generator.GeneratorContext{KPOrdinal: kp})
			if err != nil {
				t.Fatalf("kp%d generate: %v", kp, err)
			}
			for _, bad := range []string{"t w", "u v", "u w"} {
				if strings.Contains(p.Question, bad) {
					t.Fatalf("kp%d prompt references undefined variable %q: %q", kp, bad, p.Question)
				}
			}
			m := re.FindStringSubmatch(p.Question)
			if m == nil {
				t.Fatalf("kp%d prompt does not state two-digit factors in LaTeX: %q", kp, p.Question)
			}
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			unitsDiag, tensDiag, fullProd := latticeProductFromDiagonals(a, b)
			if fullProd != a*b {
				t.Fatalf("oracle sanity check failed: %d x %d = %d != %d", a, b, a*b, fullProd)
			}
			unitsSwap, tensSwap, _ := latticeProductFromDiagonals(b, a)
			if unitsDiag != unitsSwap || tensDiag != tensSwap {
				t.Fatalf("lattice diagonals not symmetric for %d x %d", a, b)
			}
			var want int
			switch kp {
			case 1:
				want = tensDiag
			case 2:
				want = unitsDiag
			default:
				want = fullProd
			}
			wantStr := strconv.Itoa(want)
			if res := router.Grade(grader.GradingNumeric, p.Answer, wantStr); !res.Correct {
				t.Fatalf("kp%d %d x %d rejected true lattice value %s (expected %q, prompt %q)", kp, a, b, wantStr, p.Answer, p.Question)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want+1)); res.Correct {
				t.Fatalf("kp%d %d x %d accepted wrong answer %d", kp, a, b, want+1)
			}
			if left := solutions.Unresolved(p.Explanation); len(left) > 0 {
				t.Fatalf("kp%d unresolved placeholders %v in %q", kp, left, p.Explanation)
			}
			if strings.Contains(p.Explanation, "Apply the relation for Lattice multiplication") {
				t.Fatalf("kp%d explanation is still generic boilerplate: %q", kp, p.Explanation)
			}
			if kp == 1 {
				tDigit, uDigit, vDigit, wDigit := a/10, a%10, b/10, b%10
				wantEq := fmt.Sprintf("%d + %d + %d = %d", (tDigit*wDigit)%10, (uDigit*wDigit)/10, (uDigit*vDigit)%10, tensDiag)
				if !strings.Contains(p.Explanation, wantEq) {
					t.Fatalf("kp1 rendered explanation missing true tens-diagonal sum %q: %q", wantEq, p.Explanation)
				}
			}
			if kp == 2 {
				uDigit, wDigit := a%10, b%10
				wantCell := fmt.Sprintf("%d x %d = %d", uDigit, wDigit, uDigit*wDigit)
				if !strings.Contains(p.Explanation, wantCell) {
					t.Fatalf("kp2 rendered explanation missing ones cell %q: %q", wantCell, p.Explanation)
				}
			}
		}
	}
}
