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

func setupAudit006CoreHarness(t *testing.T) (*generator.Registry, *grader.Router) {
	t.Helper()
	loader, err := solutions.Load("../../../data/lessons/solutions")
	if err != nil {
		t.Fatalf("load shipped solutions: %v", err)
	}
	reg := generator.NewRegistry()
	Register(reg)
	reg.SetSolutions(loader)
	router := grader.NewRouter()
	t.Cleanup(router.Close)
	return reg, router
}

func parseAuditInt(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		t.Fatalf("parse int %q: %v", s, err)
	}
	return v
}

func parsePmatrix3x3(t *testing.T, text string) [3][3]int {
	t.Helper()
	re := regexp.MustCompile(`\\begin\{pmatrix\}(.*?)\\end\{pmatrix\}`)
	m := re.FindStringSubmatch(text)
	if len(m) != 2 {
		t.Fatalf("no pmatrix found in %q", text)
	}
	rows := strings.Split(m[1], `\\`)
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows in pmatrix, got %d in %q", len(rows), m[1])
	}
	var out [3][3]int
	for r := 0; r < 3; r++ {
		cols := strings.Split(rows[r], "&")
		if len(cols) != 3 {
			t.Fatalf("expected 3 cols in row %d, got %d in %q", r, len(cols), rows[r])
		}
		for c := 0; c < 3; c++ {
			out[r][c] = parseAuditInt(t, cols[c])
		}
	}
	return out
}

func parseBracketMatrix3x3(t *testing.T, text string) [3][3]int {
	t.Helper()
	re := regexp.MustCompile(`\[\[(-?\d+),(-?\d+),(-?\d+)\],\[(-?\d+),(-?\d+),(-?\d+)\],\[(-?\d+),(-?\d+),(-?\d+)\]\]`)
	m := re.FindStringSubmatch(text)
	if len(m) != 10 {
		t.Fatalf("no bracket 3x3 matrix found in %q", text)
	}
	var out [3][3]int
	idx := 1
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			out[r][c] = parseAuditInt(t, m[idx])
			idx++
		}
	}
	return out
}

func exactDet3x3(a [3][3]int) int {
	return a[0][0]*(a[1][1]*a[2][2]-a[1][2]*a[2][1]) -
		a[0][1]*(a[1][0]*a[2][2]-a[1][2]*a[2][0]) +
		a[0][2]*(a[1][0]*a[2][1]-a[1][1]*a[2][0])
}

func exactTraceSq3x3(a [3][3]int) int {
	tr := 0
	for i := 0; i < 3; i++ {
		for k := 0; k < 3; k++ {
			tr += a[i][k] * a[k][i]
		}
	}
	return tr
}

func TestAudit006JordanCanonicalFormAndDeterminantExplanation(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	diagProdRe := regexp.MustCompile(`\(\s*(-?\d+)\s*\)\(\s*(-?\d+)\s*\)\(\s*(-?\d+)\s*\)`)

	// Part A: diff >= 0.3 determinant explanation matches exact det(A) on single and two blocks.
	t.Run("high_diff_det_explanation", func(t *testing.T) {
		sawDetHigh := 0
		sawRepeatedAllThree := 0
		for i := 0; i < 180; i++ {
			p, err := reg.GenerateContext("linalg.decomp.jordan", generator.GeneratorContext{
				Difficulty: 0.7,
				KPOrdinal:  3,
				Seed:       int64(1005 + i),
			})
			if err != nil {
				t.Fatalf("generate high-diff jordan draw %d: %v", i, err)
			}
			mat := parsePmatrix3x3(t, p.Question)
			switch {
			case strings.Contains(p.Question, "Compute the determinant"):
				sawDetHigh++
				want := exactDet3x3(mat)
				res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want))
				if !res.Correct {
					t.Fatalf("draw %d: graded answer %q rejected exact det %d: q=%q", i, p.Answer, want, p.Question)
				}
				m := diagProdRe.FindStringSubmatch(p.Explanation)
				if len(m) != 4 {
					t.Fatalf("draw %d: missing diagonal product in explanation: %q", i, p.Explanation)
				}
				d1, d2, d3 := parseAuditInt(t, m[1]), parseAuditInt(t, m[2]), parseAuditInt(t, m[3])
				if d1*d2*d3 != want {
					t.Fatalf("draw %d: Subgoal 2 product (%d)(%d)(%d)=%d != det(A)=%d\nq=%q\nex=%q",
						i, d1, d2, d3, d1*d2*d3, want, p.Question, p.Explanation)
				}
				if d1 == d2 && d2 == d3 {
					sawRepeatedAllThree++
				}
			case strings.Contains(p.Question, `\operatorname{tr}(A^2)`):
				want := exactTraceSq3x3(mat)
				res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want))
				if !res.Correct {
					t.Fatalf("draw %d: graded answer %q rejected exact tr(A^2)=%d: q=%q", i, p.Answer, want, p.Question)
				}
			default:
				want := mat[0][0] + mat[1][1] + mat[2][2]
				res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want))
				if !res.Correct {
					t.Fatalf("draw %d: graded answer %q rejected exact tr(A)=%d: q=%q", i, p.Answer, want, p.Question)
				}
			}
		}
		if sawDetHigh == 0 || sawRepeatedAllThree == 0 {
			t.Fatalf("expected high-diff determinant and single-block draws, got det=%d singleBlock=%d", sawDetHigh, sawRepeatedAllThree)
		}
	})

	// Part B: diff < 0.3 matrices called Jordan form must satisfy Jordan block structure.
	t.Run("low_diff_jordan_block_structure", func(t *testing.T) {
		sawTraceLow := 0
		sawDetLow := 0
		for i := 0; i < 180; i++ {
			p, err := reg.GenerateContext("linalg.decomp.jordan", generator.GeneratorContext{
				Difficulty: 0.1,
				KPOrdinal:  1,
				Seed:       int64(1000 + i),
			})
			if err != nil {
				t.Fatalf("generate low-diff jordan draw %d: %v", i, err)
			}
			if !strings.Contains(p.Question, "Jordan form") && !strings.Contains(p.Question, "Jordan canonical form") {
				continue
			}
			mat := parseBracketMatrix3x3(t, p.Question)
			for r := 0; r < 3; r++ {
				for c := 0; c < 3; c++ {
					if r == c {
						continue
					}
					if c == r+1 {
						if mat[r][c] != 0 && mat[r][c] != 1 {
							t.Fatalf("draw %d: superdiagonal entry (%d,%d)=%d not in {0,1}: q=%q", i, r, c, mat[r][c], p.Question)
						}
						if mat[r][c] == 1 && mat[r][r] != mat[r+1][r+1] {
							t.Fatalf("draw %d: invalid Jordan matrix connects distinct diagonal entries %d and %d with superdiagonal 1: q=%q",
								i, mat[r][r], mat[r+1][r+1], p.Question)
						}
					} else if mat[r][c] != 0 {
						t.Fatalf("draw %d: non-zero entry (%d,%d)=%d outside diagonal/superdiagonal: q=%q", i, r, c, mat[r][c], p.Question)
					}
				}
			}
			if strings.Contains(p.Question, "trace") {
				sawTraceLow++
				want := mat[0][0] + mat[1][1] + mat[2][2]
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("draw %d: trace answer %q rejected %d: q=%q", i, p.Answer, want, p.Question)
				}
			} else if strings.Contains(p.Question, "determinant") {
				sawDetLow++
				want := exactDet3x3(mat)
				if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
					t.Fatalf("draw %d: det answer %q rejected %d: q=%q", i, p.Answer, want, p.Question)
				}
			}
		}
		if sawTraceLow == 0 || sawDetLow == 0 {
			t.Fatalf("expected both trace and determinant low-diff Jordan draws, got trace=%d det=%d", sawTraceLow, sawDetLow)
		}
	})
}

func TestAudit006PermutationNotationConsistentOneBased(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	sigmaRe := regexp.MustCompile(`\\sigma=\[(\d+) (\d+) (\d+)\]`)
	kp3Re := regexp.MustCompile(`x=\((\d+),(\d+),(\d+)\).*component (\d+) of`)

	for kp := 1; kp <= 3; kp++ {
		kp := kp
		t.Run(fmt.Sprintf("kp%d", kp), func(t *testing.T) {
			for i := 0; i < 120; i++ {
				p, err := reg.GenerateContext("linalg.matrix.permutation", generator.GeneratorContext{
					Difficulty: 0.5,
					KPOrdinal:  kp,
					Seed:       int64(1000 + kp*200 + i),
				})
				if err != nil {
					t.Fatalf("kp%d draw %d: generate: %v", kp, i, err)
				}
				sm := sigmaRe.FindStringSubmatch(p.Question)
				if len(sm) != 4 {
					t.Fatalf("kp%d draw %d: missing sigma in %q", kp, i, p.Question)
				}
				sigma := [3]int{parseAuditInt(t, sm[1]), parseAuditInt(t, sm[2]), parseAuditInt(t, sm[3])}
				seen := [4]bool{}
				for _, v := range sigma {
					if v < 1 || v > 3 || seen[v] {
						t.Fatalf("kp%d draw %d: sigma=%v is not a 1-based permutation of {1,2,3}: q=%q ex=%q", kp, i, sigma, p.Question, p.Explanation)
					}
					seen[v] = true
				}
				wantPermFact := fmt.Sprintf("%d,%d,%d", sigma[0], sigma[1], sigma[2])
				if p.Facts["permutation"] != wantPermFact {
					t.Fatalf("kp%d draw %d: fact permutation=%q want %q", kp, i, p.Facts["permutation"], wantPermFact)
				}

				inv := 0
				for a := 0; a < 3; a++ {
					for b := a + 1; b < 3; b++ {
						if sigma[a] > sigma[b] {
							inv++
						}
					}
				}
				sign := 1
				if inv%2 == 1 {
					sign = -1
				}

				switch kp {
				case 1:
					if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(sign)); !res.Correct {
						t.Fatalf("kp1 draw %d: graded %q rejected sign %d: q=%q", i, p.Answer, sign, p.Question)
					}
				case 2:
					if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(inv)); !res.Correct {
						t.Fatalf("kp2 draw %d: graded %q rejected inv %d: q=%q", i, p.Answer, inv, p.Question)
					}
				case 3:
					xm := kp3Re.FindStringSubmatch(p.Question)
					if len(xm) != 5 {
						t.Fatalf("kp3 draw %d: could not parse vector and component from %q", i, p.Question)
					}
					vec := [3]int{parseAuditInt(t, xm[1]), parseAuditInt(t, xm[2]), parseAuditInt(t, xm[3])}
					comp := parseAuditInt(t, xm[4])
					if comp < 1 || comp > 3 {
						t.Fatalf("kp3 draw %d: component %d out of range", i, comp)
					}
					target := sigma[comp-1]
					want := vec[target-1]
					if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
						t.Fatalf("kp3 draw %d: graded %q rejected x_{sigma(%d)}=x_%d=%d: q=%q", i, p.Answer, comp, target, want, p.Question)
					}
					wantEval := fmt.Sprintf(`x_{\sigma(%d)}=x_{%d}=%d`, comp, target, want)
					if !strings.Contains(p.Explanation, wantEval) {
						t.Fatalf("kp3 draw %d: explanation %q missing consistent evaluation %q", i, p.Explanation, wantEval)
					}
					if p.Facts["row"] != strconv.Itoa(comp) {
						t.Fatalf("kp3 draw %d: fact row=%q want %q", i, p.Facts["row"], strconv.Itoa(comp))
					}
				}
			}
		})
	}
}

func TestAudit006LeontiefExactOutputAndRowSumWording(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	kp1Re := regexp.MustCompile(`first row \[(\d+)%, (\d+)%\]`)
	kp2Re := regexp.MustCompile(`consumes (\d+)% of its own output and must meet final demand (\d+)`)
	kp2ExRe := regexp.MustCompile(`= ([0-9]+(?:\.[0-9]+)?)\.$`)

	t.Run("kp1_row_sum_wording", func(t *testing.T) {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("linalg.apps.leontief", generator.GeneratorContext{
				Difficulty: 0.1,
				KPOrdinal:  1,
				Seed:       int64(1000 + i),
			})
			if err != nil {
				t.Fatalf("kp1 draw %d: generate: %v", i, err)
			}
			if strings.Contains(p.Question, "per unit of total production") {
				t.Fatalf("kp1 draw %d: contradictory wording still present: %q", i, p.Question)
			}
			if !strings.Contains(p.Question, "each of the two sectors produces 1 unit") {
				t.Fatalf("kp1 draw %d: prompt missing clear unit-output per sector wording: %q", i, p.Question)
			}
			m := kp1Re.FindStringSubmatch(p.Question)
			if len(m) != 3 {
				t.Fatalf("kp1 draw %d: could not parse row from %q", i, p.Question)
			}
			a, b := parseAuditInt(t, m[1]), parseAuditInt(t, m[2])
			want := a + b
			if want > 100 {
				t.Fatalf("kp1 draw %d: row sum %d%% exceeds 100%%: q=%q", i, want, p.Question)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
				t.Fatalf("kp1 draw %d: graded %q rejected %d: q=%q", i, p.Answer, want, p.Question)
			}
		}
	})

	t.Run("kp2_exact_output", func(t *testing.T) {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("linalg.apps.leontief", generator.GeneratorContext{
				Difficulty: 0.3,
				KPOrdinal:  2,
				Seed:       int64(1001 + i),
			})
			if err != nil {
				t.Fatalf("kp2 draw %d: generate: %v", i, err)
			}
			m := kp2Re.FindStringSubmatch(p.Question)
			if len(m) != 3 {
				t.Fatalf("kp2 draw %d: could not parse a, d from %q", i, p.Question)
			}
			a, d := parseAuditInt(t, m[1]), parseAuditInt(t, m[2])
			exact := big.NewRat(int64(100*d), int64(100-a))
			em := kp2ExRe.FindStringSubmatch(p.Explanation)
			if len(em) != 2 {
				t.Fatalf("kp2 draw %d: could not parse RHS from explanation %q", i, p.Explanation)
			}
			rhsRat, ok := new(big.Rat).SetString(em[1])
			if !ok {
				t.Fatalf("kp2 draw %d: invalid decimal %q in explanation %q", i, em[1], p.Explanation)
			}
			if rhsRat.Cmp(exact) != 0 {
				t.Fatalf("kp2 draw %d: false exact equality in explanation: %s != exact %s\nq=%q\nex=%q",
					i, em[1], exact.RatString(), p.Question, p.Explanation)
			}
			ansRat, ok := new(big.Rat).SetString(p.Answer)
			if !ok || ansRat.Cmp(exact) != 0 {
				t.Fatalf("kp2 draw %d: answer %q != exact %s", i, p.Answer, exact.RatString())
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, exact.RatString()); !res.Correct {
				t.Fatalf("kp2 draw %d: graded %q rejected exact %s", i, p.Answer, exact.RatString())
			}
		}
	})
}

func TestAudit006DetPropertiesInverseExactReciprocal(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	detRe := regexp.MustCompile(`det A = (\d+)`)
	exRe := regexp.MustCompile(`1/(\d+) = ([0-9]+(?:\.[0-9]+)?)\.$`)

	sawInverse := 0
	for i := 0; i < 180; i++ {
		p, err := reg.GenerateContext("linalg.det.properties", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1008 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		m := detRe.FindStringSubmatch(p.Question)
		if len(m) != 2 {
			t.Fatalf("draw %d: could not parse det A from %q", i, p.Question)
		}
		base := parseAuditInt(t, m[1])
		if strings.Contains(p.Question, "det(A inverse)") {
			sawInverse++
			exact := big.NewRat(1, int64(base))
			em := exRe.FindStringSubmatch(p.Explanation)
			if len(em) != 3 {
				t.Fatalf("draw %d: could not parse reciprocal equality from %q", i, p.Explanation)
			}
			if parseAuditInt(t, em[1]) != base {
				t.Fatalf("draw %d: explanation denominator %s != base %d", i, em[1], base)
			}
			rhsRat, ok := new(big.Rat).SetString(em[2])
			if !ok {
				t.Fatalf("draw %d: invalid decimal %q in explanation %q", i, em[2], p.Explanation)
			}
			if rhsRat.Cmp(exact) != 0 {
				t.Fatalf("draw %d: false exact equality 1/%d = %s (exact %s)\nq=%q\nex=%q",
					i, base, em[2], exact.RatString(), p.Question, p.Explanation)
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, exact.RatString()); !res.Correct {
				t.Fatalf("draw %d: graded %q rejected exact %s", i, p.Answer, exact.RatString())
			}
			if res := router.Grade(grader.GradingNumeric, p.Answer, em[2]); !res.Correct {
				t.Fatalf("draw %d: graded %q rejected decimal %s", i, p.Answer, em[2])
			}
		} else {
			want := base * base
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
				t.Fatalf("draw %d: graded %q rejected %d^2=%d", i, p.Answer, base, want)
			}
		}
	}
	if sawInverse < 30 {
		t.Fatalf("expected at least 30 inverse draws, got %d", sawInverse)
	}
}

func TestAudit006RankNullityRankWithinDimensions(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	re := regexp.MustCompile(`A matrix has (\d+) rows and (\d+) columns with rank (\d+)\.`)

	diffs := []float64{0.1, 0.5, 0.9}
	for di, diff := range diffs {
		for i := 0; i < 120; i++ {
			p, err := reg.GenerateContext("linalg.rank.nullity", generator.GeneratorContext{
				Difficulty: diff,
				KPOrdinal:  di + 1,
				Seed:       int64(1002 + di*200 + i),
			})
			if err != nil {
				t.Fatalf("diff=%.1f draw %d: generate: %v", diff, i, err)
			}
			m := re.FindStringSubmatch(p.Question)
			if len(m) != 4 {
				t.Fatalf("diff=%.1f draw %d: could not parse dimensions from %q", diff, i, p.Question)
			}
			rows, cols, rank := parseAuditInt(t, m[1]), parseAuditInt(t, m[2]), parseAuditInt(t, m[3])
			if rank < 1 || rank > rows || rank >= cols {
				t.Fatalf("diff=%.1f draw %d: impossible matrix dimensions rows=%d cols=%d rank=%d: q=%q",
					diff, i, rows, cols, rank, p.Question)
			}
			want := cols - rank
			if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
				t.Fatalf("diff=%.1f draw %d: graded %q rejected nullity %d: q=%q", diff, i, p.Answer, want, p.Question)
			}
			wantSub := fmt.Sprintf("%d - %d = %d", cols, rank, want)
			if !strings.Contains(p.Explanation, wantSub) {
				t.Fatalf("diff=%.1f draw %d: explanation %q missing %q", diff, i, p.Explanation, wantSub)
			}
		}
	}
}

func TestAudit006EigenspaceCharPolyDegreeMatchesOrder(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	re := regexp.MustCompile(`A 3 by 3 matrix has characteristic polynomial \(t - (\d+)\)\^(\d+) \(t - (\d+)\)\^(\d+)\. What is the algebraic multiplicity of eigenvalue (\d+)\?`)

	for i := 0; i < 120; i++ {
		p, err := reg.GenerateContext("linalg.eigen.eigenspace", generator.GeneratorContext{
			Difficulty: 0.5,
			KPOrdinal:  3,
			Seed:       int64(1002 + i),
		})
		if err != nil {
			t.Fatalf("draw %d: generate: %v", i, err)
		}
		m := re.FindStringSubmatch(p.Question)
		if len(m) != 6 {
			t.Fatalf("draw %d: could not parse characteristic polynomial from %q", i, p.Question)
		}
		a, expA := parseAuditInt(t, m[1]), parseAuditInt(t, m[2])
		b, expB := parseAuditInt(t, m[3]), parseAuditInt(t, m[4])
		target := parseAuditInt(t, m[5])
		if a == b {
			t.Fatalf("draw %d: repeated eigenvalues a=%d b=%d in %q", i, a, b, p.Question)
		}
		if expA < 1 || expB < 1 || expA+expB != 3 {
			t.Fatalf("draw %d: characteristic polynomial degree %d+%d=%d != 3 for 3x3 matrix: q=%q",
				i, expA, expB, expA+expB, p.Question)
		}
		want := expB
		if target == a {
			want = expA
		} else if target != b {
			t.Fatalf("draw %d: target eigenvalue %d not in {%d,%d}", i, target, a, b)
		}
		if res := router.Grade(grader.GradingNumeric, p.Answer, strconv.Itoa(want)); !res.Correct {
			t.Fatalf("draw %d: graded %q rejected algebraic multiplicity %d: q=%q", i, p.Answer, want, p.Question)
		}
	}
}

func formatAuditLinearTerm(c int) string {
	if c < 0 {
		return fmt.Sprintf("-%dt", -c)
	}
	return fmt.Sprintf("+%dt", c)
}

func TestAudit006VectorParametricUniquelySpecifiedPrompt(t *testing.T) {
	reg, router := setupAudit006CoreHarness(t)
	re := regexp.MustCompile(`starting at \$\((-?\d+),(-?\d+)\)\$ at \$t=0\$ with exact direction vector \$\((-?\d+),(-?\d+)\)\$`)

	diffs := []float64{0.1, 0.5, 0.9}
	for di, diff := range diffs {
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext("linalg.vector.parametric", generator.GeneratorContext{
				Difficulty: diff,
				KPOrdinal:  di + 1,
				Seed:       int64(1004 + di*100 + i),
			})
			if err != nil {
				t.Fatalf("diff=%.1f draw %d: generate: %v", diff, i, err)
			}
			if !strings.Contains(p.Question, `parameter $t$`) {
				t.Fatalf("diff=%.1f draw %d: prompt omits parameter t: %q", diff, i, p.Question)
			}
			if !strings.Contains(p.Question, "x=..., y=...") {
				t.Fatalf("diff=%.1f draw %d: prompt omits x=..., y=... format requirement: %q", diff, i, p.Question)
			}
			m := re.FindStringSubmatch(p.Question)
			if len(m) != 5 {
				t.Fatalf("diff=%.1f draw %d: prompt does not specify t=0 starting point and exact direction vector: %q", diff, i, p.Question)
			}
			x0, y0 := parseAuditInt(t, m[1]), parseAuditInt(t, m[2])
			dx, dy := parseAuditInt(t, m[3]), parseAuditInt(t, m[4])

			canonical := fmt.Sprintf("x=%d%s, y=%d%s", x0, formatAuditLinearTerm(dx), y0, formatAuditLinearTerm(dy))
			reordered := fmt.Sprintf("x=%dt%+d, y=%dt%+d", dx, x0, dy, y0)
			if res := router.Grade(grader.GradingTuple, p.Answer, canonical); !res.Correct {
				t.Fatalf("diff=%.1f draw %d: graded %q rejected canonical %q: %s", diff, i, p.Answer, canonical, res.Feedback)
			}
			if res := router.Grade(grader.GradingTuple, p.Answer, reordered); !res.Correct {
				t.Fatalf("diff=%.1f draw %d: graded %q rejected reordered %q: %s", diff, i, p.Answer, reordered, res.Feedback)
			}
			reversed := fmt.Sprintf("y=%d%s, x=%d%s", y0, formatAuditLinearTerm(dy), x0, formatAuditLinearTerm(dx))
			if res := router.Grade(grader.GradingTuple, p.Answer, reversed); res.Correct {
				t.Fatalf("diff=%.1f draw %d: expected positional tupleGrader to reject reversed order %q", diff, i, reversed)
			}
			negated := fmt.Sprintf("x=%d%s, y=%d%s", x0, formatAuditLinearTerm(-dx), y0, formatAuditLinearTerm(-dy))
			if res := router.Grade(grader.GradingTuple, p.Answer, negated); res.Correct {
				t.Fatalf("diff=%.1f draw %d: expected tupleGrader to reject negated direction %q", diff, i, negated)
			}
		}
	}
}
