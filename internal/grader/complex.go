package grader

import (
	"regexp"
	"strings"
)

var (
	iToIRe       = regexp.MustCompile(`(\d)i\b`)
	standaloneI  = regexp.MustCompile(`\bi\b`)
	polarRe      = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*\*?\s*\(\s*cos(?:\s*\(\s*(-?\d+(?:\.\d+)?)\s*°\s*\)|\s+(-?\d+(?:\.\d+)?)\s*°?)\s*\+\s*[iI]\s*\*?\s*sin(?:\s*\(\s*(-?\d+(?:\.\d+)?)\s*°\s*\)|\s+(-?\d+(?:\.\d+)?)\s*°?)\s*\)`)
	bareDegreeRe = regexp.MustCompile(`^([+-]?\d+(?:\.\d+)?)\s*°$`)
)

type complexGrader struct{}

func (g *complexGrader) grade(expected, answer string) Result {
	expTrim := strings.TrimSpace(expected)
	ansTrim := strings.TrimSpace(answer)
	if expTrim == "" || ansTrim == "" {
		return emptyResult()
	}

	hasPlusMinus := strings.HasPrefix(expTrim, "±")
	if hasPlusMinus {
		expTrim = strings.TrimSpace(strings.TrimPrefix(expTrim, "±"))
		if strings.HasPrefix(ansTrim, "±") {
			ansTrim = strings.TrimSpace(strings.TrimPrefix(ansTrim, "±"))
		}
		if expTrim == "" || ansTrim == "" {
			return emptyResult()
		}
	}

	e := preprocessComplex(expTrim)
	a := preprocessComplex(ansTrim)

	result := gradeSymPy(e, a)
	if result.Correct || result.Unavailable {
		return result
	}

	if hasPlusMinus {
		negE := negateComplexExpr(e)
		result2 := gradeSymPy(negE, a)
		if result2.Correct || result2.Unavailable {
			return result2
		}
	}

	return result
}

func preprocessComplex(s string) string {
	s = strings.TrimSpace(s)

	// Convert degree polar form before stripping bare degree signs so unitless
	// parenthesized calls like 5(cos(1) + i*sin(1)) stay in radians.
	s = polarRe.ReplaceAllStringFunc(s, func(match string) string {
		parts := polarRe.FindStringSubmatch(match)
		if len(parts) == 6 {
			cosAngle := parts[2]
			if cosAngle == "" {
				cosAngle = parts[3]
			}
			sinAngle := parts[4]
			if sinAngle == "" {
				sinAngle = parts[5]
			}
			return "(" + parts[1] + "*cos((" + cosAngle + ")*pi/180) + I*" + parts[1] + "*sin((" + sinAngle + ")*pi/180))"
		}
		return match
	})

	s = bareDegreeRe.ReplaceAllString(s, "$1")

	// Convert 3i -> 3*I and standalone i -> I
	s = iToIRe.ReplaceAllString(s, "$1*I")
	s = standaloneI.ReplaceAllString(s, "I")

	// Normalize +I to +1*I for SymPy (though SymPy handles I fine)
	s = strings.ReplaceAll(s, "+I", "+1*I")
	s = strings.ReplaceAll(s, "-I", "-1*I")

	return s
}

func negateComplexExpr(s string) string {
	return "-(" + s + ")"
}
