package grader

import (
	"strings"
	"testing"
)

// A diagnosis is only worth showing when it is certainly true. Silence is the
// right answer to "what went wrong?" far more often than any guess, a learner
// told the wrong reason for a mistake learns the wrong lesson, which is the
// opposite of what an explanation is for.
func TestDiagnose_Numeric(t *testing.T) {
	cases := map[string]struct {
		gradingType GradingType
		expected    string
		answer      string
		want        string
		why         string
	}{
		"sign flipped": {
			GradingNumeric, "-7", "7",
			"You have the right number with the sign flipped, the answer is -7.",
			"the magnitude is right and only the sign is wrong",
		},
		"sign flipped negative submission": {
			GradingNumeric, "7", "-7",
			"You have the right number with the sign flipped, the answer is 7.",
			"must name the expected value rather than echoing the wrong sign",
		},
		"off by one": {
			GradingNumeric, "12", "13",
			"You are exactly one away, so a count or a boundary is off by one.",
			"an adjacent integer is a distinct, common error",
		},
		"rounded too early": {
			GradingNumeric, "3.14", "3.1",
			"That is the answer rounded to fewer decimal places than it needs, 3.14 keeps them.",
			"the answer is the right value with precision lost",
		},
		"rounded midpoint exact": {
			GradingNumeric, "2.675", "2.68",
			"That is the answer rounded to fewer decimal places than it needs, 2.675 keeps them.",
			"half-up midpoint rounding must not be dropped by binary float error",
		},
		"rounded midpoint half-down": {
			GradingNumeric, "2.675", "2.67",
			"That is the answer rounded to fewer decimal places than it needs, 2.675 keeps them.",
			"exact midpoint tie is still a nearest two-place decimal",
		},
		"rounded with spaced plus sign": {
			GradingNumeric, "3.14", " +3.1 ",
			"That is the answer rounded to fewer decimal places than it needs, 3.14 keeps them.",
			"leading whitespace before plus sign must normalize consistently",
		},
		"rounded negative decimal": {
			GradingNumeric, "-3.16", "-3.2",
			"That is the answer rounded to fewer decimal places than it needs, -3.16 keeps them.",
			"negative decimal rounded to fewer places",
		},
		"rounded leading dot decimal": {
			GradingNumeric, "0.333", ".3",
			"That is the answer rounded to fewer decimal places than it needs, 0.333 keeps them.",
			"leading-dot decimal rounded to one place",
		},
		"rounded small decimal to zero point zero": {
			GradingNumeric, "0.04", "0.0",
			"That is the answer rounded to fewer decimal places than it needs, 0.04 keeps them.",
			"0.04 rounded to one decimal place is 0.0",
		},
		"trailing zero equality is not rounding": {
			GradingNumeric, "3.10", "3.1", "",
			"numerically equal values need no diagnosis",
		},
		"bare integer against decimal is not decimal rounding": {
			GradingNumeric, "1.5", "2", "",
			"a bare integer guess must not trigger the decimal-places message",
		},
		"overlong decimal precision cap": {
			GradingNumeric, "3." + strings.Repeat("1", 105), "3.1", "",
			"precision above the 100-digit cap fails safe without unbounded allocation",
		},
		"unrelated decimal is not rounding": {
			GradingNumeric, "3.14", "99.9", "",
			"fewer decimal places alone does not mean the learner rounded expected",
		},
		"wrong direction decimal is not rounding": {
			GradingNumeric, "3.14", "3.2", "",
			"3.14 does not round to 3.2 at one decimal place",
		},
		"fraction against decimal is not rounding": {
			GradingNumeric, "3.14", "1/2", "",
			"a fraction with a different value must not trigger the decimal rounding diagnosis",
		},
		"scientific notation is not decimal rounding": {
			GradingNumeric, "3.14", "1e1", "",
			"scientific notation is not a truncated decimal of expected",
		},
		"unrelated numbers": {
			GradingNumeric, "42", "17", "",
			"nothing distinguishes these, so say nothing",
		},
		"equal within tolerance": {
			GradingNumeric, "0.5", "1/2", "",
			"the numeric grader calls this correct; there is no mistake to name",
		},
		"blank answer": {
			GradingNumeric, "42", "", "",
			"an empty submission has no mistake to characterise",
		},
		"unparseable answer": {
			GradingNumeric, "42", "banana", "",
			"not a number, so no numeric relationship applies",
		},
		"choice type is not diagnosed numerically": {
			GradingMultipleChoice, "3", "3", "",
			"a multiple-choice type says nothing about the shape of an answer",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := Diagnose(tc.gradingType, tc.expected, tc.answer); got != tc.want {
				t.Errorf("Diagnose = %q, want %q, %s", got, tc.want, tc.why)
			}
		})
	}
}

func TestDiagnose_ComparisonReversed(t *testing.T) {
	cases := map[string]struct {
		expected, answer, want string
	}{
		"reversed":       {">", "<", "The comparison goes the other way round, it should be >, not <."},
		"other way":      {"<", ">", "The comparison goes the other way round, it should be <, not >."},
		"not equal":      {"=", "<", ""},
		"equal matches":  {"=", "=", ""},
		"correct":        {">", ">", ""},
		"nonsense input": {">", "banana", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := Diagnose(GradingComparison, tc.expected, tc.answer); got != tc.want {
				t.Errorf("Diagnose = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDiagnose_NamesTheOneWrongValue(t *testing.T) {
	// Knowing which one is off is the difference between a fixable mistake and
	// a shrug, but only when exactly one is wrong. Two wrong values mean the
	// method, not a slip, and saying "both" names nothing.
	cases := []struct {
		name        string
		gradingType GradingType
		expected    string
		answer      string
		want        string
	}{
		{"second value wrong", GradingTuple, "(2, 7)", "(2, 8)", "Only the 2nd value is wrong; the rest match."},
		{"third value wrong", GradingTuple, "(2, 7, 9)", "(2, 7, 4)", "Only the 3rd value is wrong; the rest match."},
		{
			"eleventh value uses the right suffix", GradingOrdering,
			"1,2,3,4,5,6,7,8,9,10,11", "1,2,3,4,5,6,7,8,9,10,99",
			"Only the 11th value is wrong; the rest match.",
		},
		{"two values wrong says nothing", GradingTuple, "(2, 7, 9)", "(3, 8, 9)", ""},
		{"length mismatch says nothing", GradingTuple, "(2, 7)", "(2, 7, 9)", ""},
		{"bare commas are accepted", GradingTuple, "2,7", "2,8", "Only the 2nd value is wrong; the rest match."},
		{"reversed tuple elements diagnosed", GradingTuple, "(2, 7)", "(7, 2)", "You have the correct values, but they must be entered in the requested order."},
		{"permuted tuple elements diagnosed", GradingTuple, "(1, 2, 3)", "(3, 1, 2)", "You have the correct values, but they must be entered in the requested order."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Diagnose(tc.gradingType, tc.expected, tc.answer); got != tc.want {
				t.Errorf("Diagnose = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOrdinal(t *testing.T) {
	for n, want := range map[int]string{1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th", 21: "21st", 22: "22nd", 23: "23rd", 101: "101st"} {
		if got := ordinal(n); got != want {
			t.Errorf("ordinal(%d) = %q, want %q", n, got, want)
		}
	}
}
