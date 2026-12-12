package linalg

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

var (
	rePivotKP3       = regexp.MustCompile(`permutation of (\d+) rows`)
	reMachEpsBits    = regexp.MustCompile(`(\d+) significand bits`)
	reCondErrKP3     = regexp.MustCompile(`condition number \$10\^\{(\d+)\}\$`)
	reGrowthKP1      = regexp.MustCompile(`order-(\d+) matrix`)
	reResBoundKP3    = regexp.MustCompile(`for a (\d+) by (\d+) system`)
	reQuadRankKP2    = regexp.MustCompile(`quadratic form of rank (\d+)`)
	reBilRankKP3     = regexp.MustCompile(`on a (\d+)-dimensional space has rank (\d+)`)
	reTensorKP3      = regexp.MustCompile(`on a (\d+)-dimensional space and a (\d+)-dimensional space`)
	reGaussSeidelKP2 = regexp.MustCompile(`on a (\d+) by (\d+) system`)
	reSORKP1         = regexp.MustCompile(`denominator (\d+)`)
	reKrylovKP3      = regexp.MustCompile(`Krylov method of order (\d+)`)
)

func newLiveStabEnv(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load solution schemas: %v", err)
	}
	reg := generator.NewRegistry()
	reg.SetSolutions(loader)
	Register(reg)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func mustGenStab(t *testing.T, reg *generator.Registry, id string, ctx generator.GeneratorContext) generator.Problem {
	t.Helper()
	p, err := reg.GenerateContext(id, ctx)
	if err != nil {
		t.Fatalf("GenerateContext(%q): %v", id, err)
	}
	return p
}

func mustParseStabInts(t *testing.T, re *regexp.Regexp, text string, want int) []int {
	t.Helper()
	m := re.FindStringSubmatch(text)
	if len(m) != want+1 {
		t.Fatalf("prompt did not match %s: %q", re.String(), text)
	}
	out := make([]int, want)
	for i := 0; i < want; i++ {
		v, err := strconv.Atoi(m[i+1])
		if err != nil {
			t.Fatalf("parse int %q from %q: %v", m[i+1], text, err)
		}
		out[i] = v
	}
	return out
}

func assertStabGrade(t *testing.T, router *grader.Router, label, expected, learner string, wantCorrect bool) {
	t.Helper()
	res := router.Grade(grader.GradingNumeric, expected, learner)
	if res.Correct != wantCorrect {
		t.Fatalf("%s: Grade(expected=%q, learner=%q) = %v, want %v (feedback=%q)",
			label, expected, learner, res.Correct, wantCorrect, res.Feedback)
	}
}

func bigFactorial(n int) *big.Int {
	out := big.NewInt(1)
	for i := 2; i <= n; i++ {
		out.Mul(out, big.NewInt(int64(i)))
	}
	return out
}

func TestStabPivotingKP3FactorialNeverOverflows(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.stab.pivoting", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		n := mustParseStabInts(t, rePivotKP3, p.Question, 1)[0]
		if n < 2 || n > 12 {
			t.Fatalf("KP3 row count %d out of safe range [2, 12]: %q", n, p.Question)
		}
		want := bigFactorial(n).String()
		if p.Answer != want {
			t.Fatalf("KP3 n=%d: answer=%q, want exact %q", n, p.Answer, want)
		}
		assertStabGrade(t, router, p.Question, p.Answer, want, true)
		wrong := new(big.Int).Add(bigFactorial(n), big.NewInt(1)).String()
		assertStabGrade(t, router, p.Question, p.Answer, wrong, false)
	}
}

func TestStabMachineEpsilonKP1AndKP3GradeSignedExponents(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p1 := mustGenStab(t, reg, "linalg.stab.machine_epsilon", generator.GeneratorContext{
			Difficulty: 0.1,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		b1 := mustParseStabInts(t, reMachEpsBits, p1.Question, 1)[0]
		want1 := -(b1 - 1)
		assertStabGrade(t, router, p1.Question, p1.Answer, strconv.Itoa(want1), true)
		assertStabGrade(t, router, p1.Question, p1.Answer, strconv.Itoa(b1-1), false)

		p3 := mustGenStab(t, reg, "linalg.stab.machine_epsilon", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		b3 := mustParseStabInts(t, reMachEpsBits, p3.Question, 1)[0]
		want3 := -b3
		assertStabGrade(t, router, p3.Question, p3.Answer, strconv.Itoa(want3), true)
		assertStabGrade(t, router, p3.Question, p3.Answer, strconv.Itoa(b3), false)
		if strings.Contains(p3.Explanation, "exponent rises by one") {
			t.Fatalf("KP3 explanation still says exponent rises: %q", p3.Explanation)
		}
		if !strings.Contains(p3.Explanation, fmt.Sprintf("decreases by one from %d to %d", -(b3-1), -b3)) {
			t.Fatalf("KP3 explanation missing signed decrease: %q", p3.Explanation)
		}
	}
}

func TestStabConditionErrorKP3UsesPowerOfTenConditionNumber(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.stab.condition_error", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		d := mustParseStabInts(t, reCondErrKP3, p.Question, 1)[0]
		if d < 1 || d > 12 {
			t.Fatalf("KP3 exponent %d out of [1, 12]: %q", d, p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(d), true)
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(d+1), false)
		if !strings.Contains(p.Explanation, fmt.Sprintf("= %d", d)) {
			t.Fatalf("KP3 explanation missing exact log10 equality: %q", p.Explanation)
		}
	}
}

func TestStabGrowthKP1SpecifiesPartialPivoting(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.stab.growth", generator.GeneratorContext{
			Difficulty: 0.1,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		if strings.Contains(p.Question, "without pivoting") {
			t.Fatalf("KP1 still states without pivoting for 2^(n-1) bound: %q", p.Question)
		}
		if !strings.Contains(p.Question, "with partial pivoting") {
			t.Fatalf("KP1 missing partial pivoting qualifier: %q", p.Question)
		}
		n := mustParseStabInts(t, reGrowthKP1, p.Question, 1)[0]
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(n-1), true)
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(n), false)
	}
}

func TestStabResidualBoundKP3GradesOneMatrixNorm(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.stab.residual_bound", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		dims := mustParseStabInts(t, reResBoundKP3, p.Question, 2)
		if dims[0] != dims[1] || dims[0] < 2 {
			t.Fatalf("KP3 invalid system dimensions %v: %q", dims, p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, "1", true)
		assertStabGrade(t, router, p.Question, p.Answer, "2", false)
		if !strings.Contains(p.Explanation, "vector norm") {
			t.Fatalf("KP3 explanation does not distinguish vector norm: %q", p.Explanation)
		}
	}
}

func TestMLQuadraticRankKP2PreservesRankFactorOne(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.ml.quadratic_rank", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		r := mustParseStabInts(t, reQuadRankKP2, p.Question, 1)[0]
		if r < 1 {
			t.Fatalf("KP2 invalid rank %d: %q", r, p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, "1", true)
		assertStabGrade(t, router, p.Question, p.Answer, "2", false)
		if strings.Contains(p.Explanation, "factor of two") {
			t.Fatalf("KP2 explanation still claims factor of two: %q", p.Explanation)
		}
	}
}

func TestMLBilinearRankKP3EnforcesNonDegenerateAndZeroChange(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.ml.bilinear_rank", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		dims := mustParseStabInts(t, reBilRankKP3, p.Question, 2)
		if dims[0] != dims[1] {
			t.Fatalf("KP3 non-degenerate form has rank %d != dim %d: %q", dims[1], dims[0], p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, "0", true)
		assertStabGrade(t, router, p.Question, p.Answer, "1", false)
		if strings.Contains(p.Explanation, "enter 1 for unchanged") {
			t.Fatalf("KP3 explanation still encodes unchanged as 1: %q", p.Explanation)
		}
	}
}

func TestMLTensorSpaceKP3FixesUniversalPropertyQuantifier(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.ml.tensor_space", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if strings.Contains(p.Question, "How many bilinear maps") {
			t.Fatalf("KP3 still reverses universal property quantifier: %q", p.Question)
		}
		dims := mustParseStabInts(t, reTensorKP3, p.Question, 2)
		if dims[0] < 2 || dims[1] < 2 {
			t.Fatalf("KP3 invalid space dimensions %v: %q", dims, p.Question)
		}
		if !strings.Contains(p.Question, "corresponds to how many linear maps") {
			t.Fatalf("KP3 prompt does not ask for linear maps per bilinear map: %q", p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, "1", true)
		assertStabGrade(t, router, p.Question, p.Answer, "2", false)
	}
}

func TestItrGaussSeidelKP2GradesOneTriangularSolve(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.itr.gauss_seidel", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		dims := mustParseStabInts(t, reGaussSeidelKP2, p.Question, 2)
		if dims[0] != dims[1] || dims[0] < 2 {
			t.Fatalf("KP2 invalid system size %v: %q", dims, p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, "1", true)
		assertStabGrade(t, router, p.Question, p.Answer, "2", false)
		if strings.Contains(p.Explanation, "backward substitution") {
			t.Fatalf("KP2 explanation still claims backward substitution: %q", p.Explanation)
		}
	}
}

func TestItrSORKP1GradesDenominatorAsUnitNumerator(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.itr.sor", generator.GeneratorContext{
			Difficulty: 0.1,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		denom := mustParseStabInts(t, reSORKP1, p.Question, 1)[0]
		if denom < 2 {
			t.Fatalf("KP1 invalid denominator %d: %q", denom, p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(denom), true)
		assertStabGrade(t, router, p.Question, p.Answer, "1", false)
		wantFrac := fmt.Sprintf("1 = %d/%d", denom, denom)
		if !strings.Contains(p.Explanation, wantFrac) {
			t.Fatalf("KP1 explanation missing %q: %q", wantFrac, p.Explanation)
		}
	}
}

func TestItrKrylovKP3GradesOrderMinusOneProducts(t *testing.T) {
	reg, router := newLiveStabEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenStab(t, reg, "linalg.itr.krylov", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		k := mustParseStabInts(t, reKrylovKP3, p.Question, 1)[0]
		if k < 2 {
			t.Fatalf("KP3 invalid Krylov order %d: %q", k, p.Question)
		}
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(k-1), true)
		assertStabGrade(t, router, p.Question, p.Answer, strconv.Itoa(k), false)
		if strings.Contains(p.Explanation, "One product per basis vector") {
			t.Fatalf("KP3 explanation still asserts one product per basis vector: %q", p.Explanation)
		}
	}
}
