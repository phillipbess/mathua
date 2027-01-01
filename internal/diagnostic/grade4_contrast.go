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

func g4DiagDecClass(p generator.Problem) string {
	stem := generator.QuestionStem(p.Question)
	if nl := strings.IndexByte(stem, '\n'); nl >= 0 {
		stem = stem[:nl]
	}
	m := g4DiagDecRe.FindAllStringSubmatch(stem, 2)
	if len(m) < 2 {
		return ""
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
	if !okA || !okB {
		return ""
	}
	if aLen == bLen {
		return "same_len"
	}
	if aH == bH {
		return "trailing_eq"
	}
	if (aLen < bLen && aH > bH) || (aLen > bLen && aH < bH) {
		return "shorter_larger"
	}
	return "longer_larger"
}

// g4DiagnosticContrastTag classifies a Grade 4 diagnostic probe for shortcut
// contrast tracking across probes, restarts and retries.
func g4DiagnosticContrastTag(conceptID string, p generator.Problem) string {
	switch conceptID {
	case "frac.ops.compare":
		if g4DiagnosticDirectContradiction(conceptID, p) {
			return "direct_contra"
		}
		return ""
	case "arith.dec.compare":
		return g4DiagDecClass(p)
	default:
		return ""
	}
}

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
		c := g4DiagDecClass(p)
		return c == "shorter_larger" || c == "trailing_eq"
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

// g4DiagnosticRequiredContrast returns the contrast predicate needed for the
// next Grade 4 diagnostic probe, or nil when no constraint applies.
func g4DiagnosticRequiredContrast(s *Session, cid string) func(generator.Problem) bool {
	switch cid {
	case "frac.ops.compare":
		if s.upperChallenges[cid] {
			return func(p generator.Problem) bool { return g4DiagnosticDirectContradiction(cid, p) }
		}
		if s.probeCounts[cid] < 2 {
			return nil
		}
		for _, att := range s.Attempts {
			if att.ConceptID == cid && att.ContrastMet {
				return nil
			}
		}
		return func(p generator.Problem) bool { return g4DiagnosticDirectContradiction(cid, p) }
	case "arith.dec.compare":
		if s.upperChallenges[cid] && s.probeCounts[cid] < 2 {
			return func(p generator.Problem) bool { return g4DiagnosticDirectContradiction(cid, p) }
		}
		if s.probeCounts[cid] < 2 {
			return nil
		}
		var sawShorter, sawLonger bool
		for _, att := range s.Attempts {
			if att.ConceptID != cid {
				continue
			}
			switch att.ContrastTag {
			case "trailing_eq":
				return nil
			case "shorter_larger":
				sawShorter = true
			case "longer_larger":
				sawLonger = true
			}
		}
		if sawShorter && sawLonger {
			return nil
		}
		if sawShorter {
			return func(p generator.Problem) bool {
				c := g4DiagDecClass(p)
				return c == "longer_larger" || c == "trailing_eq"
			}
		}
		return func(p generator.Problem) bool {
			c := g4DiagDecClass(p)
			return c == "shorter_larger" || c == "trailing_eq"
		}
	default:
		return nil
	}
}
