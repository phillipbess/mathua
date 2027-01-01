package diagnostic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/chuma-beep/mathua/internal/generator"
)

var (
	g4DiagFracRe = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
	g4DiagDecRe  = regexp.MustCompile(`\b(\d+)\.(\d+)\b`)
)

// g4DiagnosticDirectContradiction reports whether a Grade 4 diagnostic probe
// directly contradicts the dominant misconception shortcut for the concept
// (bigger-numerator rule on frac.ops.compare; longer-decimal rule on
// arith.dec.compare). Equal numerators leave bigger-numerator undefined.
func g4DiagnosticDirectContradiction(conceptID string, p generator.Problem) bool {
	switch conceptID {
	case "frac.ops.compare":
		n1, d1, n2, d2, ok := g4DiagParseFrac(p)
		if !ok || n1 == n2 {
			return false
		}
		lhs := n1 * d2
		rhs := n2 * d1
		if lhs == rhs {
			return true
		}
		return (n1 > n2 && lhs < rhs) || (n1 < n2 && lhs > rhs)
	case "arith.dec.compare":
		stem := generator.QuestionStem(p.Question)
		if nl := strings.IndexByte(stem, '\n'); nl >= 0 {
			stem = stem[:nl]
		}
		m := g4DiagDecRe.FindAllStringSubmatch(stem, 2)
		if len(m) < 2 {
			return false
		}
		toH := func(wStr, fStr string) (int, int, bool) {
			w, errW := strconv.Atoi(wStr)
			if errW != nil || len(fStr) == 0 || len(fStr) > 2 {
				return 0, 0, false
			}
			f, errF := strconv.Atoi(fStr)
			if errF != nil {
				return 0, 0, false
			}
			if len(fStr) == 1 {
				f *= 10
			}
			return len(fStr), w*100 + f, true
		}
		aLen, aH, okA := toH(m[0][1], m[0][2])
		bLen, bH, okB := toH(m[1][1], m[1][2])
		if !okA || !okB || aLen == bLen {
			return false
		}
		if aH == bH {
			return true
		}
		return (aLen < bLen && aH > bH) || (aLen > bLen && aH < bH)
	default:
		return false
	}
}

func g4DiagParseFrac(p generator.Problem) (int, int, int, int, bool) {
	if p.Facts != nil && p.Facts["a_num"] != "" && p.Facts["a_den"] != "" && p.Facts["b_num"] != "" && p.Facts["b_den"] != "" {
		n1, e1 := strconv.Atoi(p.Facts["a_num"])
		d1, e2 := strconv.Atoi(p.Facts["a_den"])
		n2, e3 := strconv.Atoi(p.Facts["b_num"])
		d2, e4 := strconv.Atoi(p.Facts["b_den"])
		if e1 == nil && e2 == nil && e3 == nil && e4 == nil && d1 > 0 && d2 > 0 {
			return n1, d1, n2, d2, true
		}
	}
	m := g4DiagFracRe.FindAllStringSubmatch(generator.QuestionStem(p.Question), 2)
	if len(m) < 2 {
		return 0, 0, 0, 0, false
	}
	n1, e1 := strconv.Atoi(m[0][1])
	d1, e2 := strconv.Atoi(m[0][2])
	n2, e3 := strconv.Atoi(m[1][1])
	d2, e4 := strconv.Atoi(m[1][2])
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || d1 <= 0 || d2 <= 0 {
		return 0, 0, 0, 0, false
	}
	return n1, d1, n2, d2, true
}

func g4DiagnosticNeedsShortcutContrast(s *Session, cid string) bool {
	if cid != "frac.ops.compare" && cid != "arith.dec.compare" {
		return false
	}
	if s.upperChallenges[cid] {
		return true
	}
	if s.probeCounts[cid] < 2 {
		return false
	}
	for _, att := range s.Attempts {
		if att.ConceptID == cid && att.ContrastMet {
			return false
		}
	}
	return true
}
