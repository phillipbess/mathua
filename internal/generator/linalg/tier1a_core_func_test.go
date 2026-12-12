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
	reUpperTri3x3     = regexp.MustCompile(`\[\[(-?\d+),(-?\d+),(-?\d+)\],\[(-?\d+),(-?\d+),(-?\d+)\],\[(-?\d+),(-?\d+),(-?\d+)\]\]`)
	reVandermondeNode = regexp.MustCompile(`nodes (-?\d+), (-?\d+) and (-?\d+)`)
	reInvariantKP1    = regexp.MustCompile(`on a (\d+)-dimensional space preserves a subspace of dimension (\d+)`)
	reInvariantKP2    = regexp.MustCompile(`dimension (\d+)`)
	reInvariantKP3    = regexp.MustCompile(`A (\d+)-dimensional invariant subspace sits in a (\d+)-dimensional space`)
	reQuotientKP2     = regexp.MustCompile(`quotient of a (\d+)-dimensional space has dimension (\d+)`)
	reExactKP1        = regexp.MustCompile(`middle dimension (\d+) and end dimensions (\d+) and (\d+)`)
	reExactKP3        = regexp.MustCompile(`dimensions (\d+), (\d+) and (\d+)`)
	reMinimalKP3      = regexp.MustCompile(`order (\d+) has minimal polynomial (?:of )?degree (\d+)`)
	reRieszKP3        = regexp.MustCompile(`On a (\d+)-dimensional space`)
)

func newLiveLinalgEnv(t *testing.T) (*generator.Registry, *grader.Router) {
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

func mustGenerateLive(t *testing.T, reg *generator.Registry, id string, ctx generator.GeneratorContext) generator.Problem {
	t.Helper()
	p, err := reg.GenerateContext(id, ctx)
	if err != nil {
		t.Fatalf("GenerateContext(%q): %v", id, err)
	}
	return p
}

func mustExtractInts(t *testing.T, re *regexp.Regexp, text string, want int) []int {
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

func assertNumericGrade(t *testing.T, router *grader.Router, label, expected, learner string, wantCorrect bool) {
	t.Helper()
	res := router.Grade(grader.GradingNumeric, expected, learner)
	if res.Correct != wantCorrect {
		t.Fatalf("%s: Grade(expected=%q, learner=%q) = %v, want %v (feedback=%q)",
			label, expected, learner, res.Correct, wantCorrect, res.Feedback)
	}
}

func exactRank3x3(entries []int) int {
	mat := make([][]*big.Rat, 3)
	for r := 0; r < 3; r++ {
		mat[r] = make([]*big.Rat, 3)
		for c := 0; c < 3; c++ {
			mat[r][c] = big.NewRat(int64(entries[r*3+c]), 1)
		}
	}
	rank := 0
	for col := 0; col < 3 && rank < 3; col++ {
		pivot := -1
		for r := rank; r < 3; r++ {
			if mat[r][col].Sign() != 0 {
				pivot = r
				break
			}
		}
		if pivot == -1 {
			continue
		}
		mat[rank], mat[pivot] = mat[pivot], mat[rank]
		pivVal := new(big.Rat).Set(mat[rank][col])
		for r := rank + 1; r < 3; r++ {
			if mat[r][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Quo(mat[r][col], pivVal)
			for c := col; c < 3; c++ {
				prod := new(big.Rat).Mul(factor, mat[rank][c])
				mat[r][c].Sub(mat[r][c], prod)
			}
		}
		rank++
	}
	return rank
}

func TestMatrixRankUpperTriangularModeMatchesExactRank(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	mode2Count := 0
	rank1Count := 0
	for seed := int64(2000); mode2Count < 120 && seed < 4000; seed++ {
		diff := []float64{0.1, 0.5, 0.9}[seed%3]
		p := mustGenerateLive(t, reg, "linalg.matrix.rank", generator.GeneratorContext{
			Difficulty: diff,
			KPOrdinal:  1,
			Seed:       seed,
		})
		if !strings.Contains(p.Question, "upper triangular") {
			continue
		}
		mode2Count++
		entries := mustExtractInts(t, reUpperTri3x3, p.Question, 9)
		trueRank := exactRank3x3(entries)
		if trueRank == 1 {
			rank1Count++
		}
		assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(trueRank), true)
		assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(trueRank+1), false)
		if strings.Contains(p.Explanation, "for an upper triangular matrix, rank equals the count of nonzero diagonal pivots") {
			t.Fatalf("explanation still asserts false upper-triangular pivot rule: %q", p.Explanation)
		}
		if !strings.Contains(p.Explanation, "row echelon form") {
			t.Fatalf("explanation does not cite row echelon form: %q", p.Explanation)
		}
	}
	if mode2Count != 120 || rank1Count < 20 {
		t.Fatalf("insufficient mode-2 coverage: mode2=%d rank1=%d", mode2Count, rank1Count)
	}
}

func TestVandermondeKP2EntryUsesSecondNodeSquare(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	rejectedWrong := 0
	for i := 0; i < 120; i++ {
		p := mustGenerateLive(t, reg, "linalg.matrix.vandermonde", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		nodes := mustExtractInts(t, reVandermondeNode, p.Question, 3)
		ySq := nodes[1] * nodes[1]
		zSq := nodes[2] * nodes[2]
		assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(ySq), true)
		if zSq != ySq {
			assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(zSq), false)
			rejectedWrong++
		}
		if !strings.Contains(p.Explanation, fmt.Sprintf("y^2=%d", ySq)) {
			t.Fatalf("explanation missing y^2=%d: %q", ySq, p.Explanation)
		}
		if strings.Contains(p.Explanation, "z^2=") {
			t.Fatalf("explanation still cites z^2: %q", p.Explanation)
		}
	}
	if rejectedWrong < 80 {
		t.Fatalf("expected at least 80 draws with z^2 != y^2, got %d", rejectedWrong)
	}
}

func TestFuncInvariantAllKPsHaveValidDimensionsAndSpan(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	for i := 0; i < 120; i++ {
		p1 := mustGenerateLive(t, reg, "linalg.func.invariant", generator.GeneratorContext{
			Difficulty: 0.1,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		d1 := mustExtractInts(t, reInvariantKP1, p1.Question, 2)
		ambient1, sub1 := d1[0], d1[1]
		if sub1 < 1 || sub1 > ambient1 {
			t.Fatalf("KP1 impossible subspace dim %d in ambient dim %d: %q", sub1, ambient1, p1.Question)
		}
		assertNumericGrade(t, router, p1.Question, p1.Answer, strconv.Itoa(sub1), true)
		if ambient1 != sub1 {
			assertNumericGrade(t, router, p1.Question, p1.Answer, strconv.Itoa(ambient1), false)
		}

		p2 := mustGenerateLive(t, reg, "linalg.func.invariant", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		d2 := mustExtractInts(t, reInvariantKP2, p2.Question, 1)
		dim2 := d2[0]
		if dim2 < 1 {
			t.Fatalf("KP2 non-positive dimension %d: %q", dim2, p2.Question)
		}
		assertNumericGrade(t, router, p2.Question, p2.Answer, strconv.Itoa(dim2), true)
		if dim2 != 1 {
			assertNumericGrade(t, router, p2.Question, p2.Answer, "1", false)
		}
		if strings.Contains(p2.Explanation, "line count is one") {
			t.Fatalf("KP2 explanation still asserts false line-count claim: %q", p2.Explanation)
		}

		p3 := mustGenerateLive(t, reg, "linalg.func.invariant", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		d3 := mustExtractInts(t, reInvariantKP3, p3.Question, 2)
		sub3, ambient3 := d3[0], d3[1]
		if sub3 < 1 || sub3 > ambient3 {
			t.Fatalf("KP3 impossible subspace dim %d in ambient dim %d: %q", sub3, ambient3, p3.Question)
		}
		comp := ambient3 - sub3
		assertNumericGrade(t, router, p3.Question, p3.Answer, strconv.Itoa(comp), true)
		assertNumericGrade(t, router, p3.Question, p3.Answer, strconv.Itoa(comp+1), false)
	}
}

func TestFuncQuotientKP2GradesSubspaceDimension(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	rejectedWrong := 0
	for i := 0; i < 120; i++ {
		p := mustGenerateLive(t, reg, "linalg.func.quotient", generator.GeneratorContext{
			Difficulty: 0.3,
			KPOrdinal:  2,
			Seed:       int64(1000 + i),
		})
		dims := mustExtractInts(t, reQuotientKP2, p.Question, 2)
		ambient, quot := dims[0], dims[1]
		if quot < 1 || quot >= ambient {
			t.Fatalf("KP2 invalid quotient dim %d in ambient %d: %q", quot, ambient, p.Question)
		}
		subDim := ambient - quot
		assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(subDim), true)
		if quot != subDim {
			assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(quot), false)
			rejectedWrong++
		}
		wantEq := fmt.Sprintf("%d - %d = %d", ambient, quot, subDim)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("KP2 explanation missing %q: %q", wantEq, p.Explanation)
		}
	}
	if rejectedWrong < 90 {
		t.Fatalf("expected at least 90 draws with quot != subDim, got %d", rejectedWrong)
	}
}

func TestFuncExactKP1AndKP3AreMathematicallyConsistent(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	for i := 0; i < 120; i++ {
		p1 := mustGenerateLive(t, reg, "linalg.func.exact", generator.GeneratorContext{
			Difficulty: 0.1,
			KPOrdinal:  1,
			Seed:       int64(1000 + i),
		})
		d1 := mustExtractInts(t, reExactKP1, p1.Question, 3)
		mid, left, right := d1[0], d1[1], d1[2]
		if mid != left+right {
			t.Fatalf("KP1 impossible short exact sequence: mid=%d != %d+%d in %q", mid, left, right, p1.Question)
		}
		assertNumericGrade(t, router, p1.Question, p1.Answer, "0", true)
		assertNumericGrade(t, router, p1.Question, p1.Answer, "1", false)

		p3 := mustGenerateLive(t, reg, "linalg.func.exact", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		d3 := mustExtractInts(t, reExactKP3, p3.Question, 3)
		if d3[1] != d3[0]+d3[2] {
			t.Fatalf("KP3 impossible short exact sequence dims %v: %q", d3, p3.Question)
		}
		assertNumericGrade(t, router, p3.Question, p3.Answer, "2", true)
		assertNumericGrade(t, router, p3.Question, p3.Answer, "3", false)
		if strings.Contains(p3.Explanation, "Two inclusions and one quotient map") {
			t.Fatalf("KP3 explanation still asserts 3 maps: %q", p3.Explanation)
		}
	}
}

func TestFuncMinimalPolynomialKP3EnforcesDegreeAndGradesQuotient(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenerateLive(t, reg, "linalg.func.minimal_polynomial", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		dims := mustExtractInts(t, reMinimalKP3, p.Question, 2)
		order, minDeg := dims[0], dims[1]
		if minDeg < 1 || minDeg > order {
			t.Fatalf("KP3 impossible minimal polynomial degree %d for order %d: %q", minDeg, order, p.Question)
		}
		quotDeg := order - minDeg
		assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(quotDeg), true)
		assertNumericGrade(t, router, p.Question, p.Answer, strconv.Itoa(quotDeg+1), false)
		wantEq := fmt.Sprintf("%d - %d = %d", order, minDeg, quotDeg)
		if !strings.Contains(p.Explanation, wantEq) {
			t.Fatalf("KP3 explanation missing %q: %q", wantEq, p.Explanation)
		}
	}
}

func TestFuncRieszKP3AsksForUniqueRepresentingVector(t *testing.T) {
	reg, router := newLiveLinalgEnv(t)
	for i := 0; i < 120; i++ {
		p := mustGenerateLive(t, reg, "linalg.func.riesz", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1000 + i),
		})
		if strings.Contains(p.Question, "How many inner products") {
			t.Fatalf("KP3 still asks for inner products instead of representing vectors: %q", p.Question)
		}
		dims := mustExtractInts(t, reRieszKP3, p.Question, 1)
		if dims[0] < 2 {
			t.Fatalf("KP3 invalid dimension %d: %q", dims[0], p.Question)
		}
		if !strings.Contains(p.Question, "fixed inner product") || !strings.Contains(p.Question, "representing vectors") {
			t.Fatalf("KP3 prompt missing fixed inner product or representing vectors: %q", p.Question)
		}
		assertNumericGrade(t, router, p.Question, p.Answer, "1", true)
		assertNumericGrade(t, router, p.Question, p.Answer, "2", false)
		if !strings.Contains(p.Explanation, "unique representing vector") {
			t.Fatalf("KP3 explanation missing unique representing vector: %q", p.Explanation)
		}
	}
}
