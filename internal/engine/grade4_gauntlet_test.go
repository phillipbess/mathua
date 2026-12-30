package engine_test

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
)

var (
	gauntletChoiceRe        = regexp.MustCompile(`\n\nA\)\s+`)
	gauntletGenderRe        = regexp.MustCompile(`\b(?:he|she|his|her|him|himself|herself)\b`)
	gauntletLatexFrac       = regexp.MustCompile(`\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	gauntletMixedFrac       = regexp.MustCompile(`(\d+)\s+\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	gauntletDecNumRe        = regexp.MustCompile(`\b(\d+\.\d+)\b`)
	gauntletInt4Re          = regexp.MustCompile(`\b(\d,\d{3}|\d{4})\b`)
	gauntletEvalRe          = regexp.MustCompile(`(?:Evaluate:|find|What is)\s+(\d+\s*[+\-x]\s*\d+(?:\s*[+\-x]\s*\d+)?)`)
	gauntletClockChoiceRe   = regexp.MustCompile(`^(\d{1,2}):(\d{2})\s+(a\.m\.|p\.m\.)$`)
	gauntletPlaceTensQRe    = regexp.MustCompile(`In the number (\d+), what is the value of the digit (\d+)\?`)
	gauntletCompareWholeQRe = regexp.MustCompile(`Compare (.+?) and (.+?)\. Choose the symbol`)
	gauntletEstimateQRe     = regexp.MustCompile(`nearest (ten|hundred) first, then (?:add|subtract) to estimate (\d+)\s*([+\-])\s*(\d+)`)
	gauntletMissingLeftRe   = regexp.MustCompile(`___\s*\+\s*(\d+)\s*=\s*(\d+)`)
	gauntletMissingRightRe  = regexp.MustCompile(`(\d+)\s*\+\s*___\s*=\s*(\d+)`)
	gauntletMakeTenKP1Re    = regexp.MustCompile(`add to (\d+) to reach the next ten`)
	gauntletMakeTenKP2Re    = regexp.MustCompile(`To add (\d+)\s*\+\s*(\d+) by making the next ten.*?leftover part`)
	gauntletMakeTenKP3Re    = regexp.MustCompile(`find (\d+)\s*\+\s*(\d+)\.`)
	gauntletSubDoubleKP1Re  = regexp.MustCompile(`What is (\d+)\s*-\s*(\d+)\?`)
	gauntletOrderOpsQRe     = regexp.MustCompile(`Evaluate:\s+(\d+)\s*([+\-x])\s*(\d+)\s*([+\-x])\s*(\d+)`)
	gauntletTimeKP1QRe      = regexp.MustCompile(`starts at (\d{1,2}):(\d{2})\s+(a\.m\.|p\.m\.) and ends at (\d{1,2}):(\d{2})\s+(a\.m\.|p\.m\.)`)
	gauntletMoneyKP1QRe     = regexp.MustCompile(`costs \\\$(\d+)\.(\d{2}) and is paid for with a \\\$(\d+)\.00 bill`)
	gauntletBinArithQRe     = regexp.MustCompile(`^(?:What is |Compute |Calculate |Find )?(\d[\d,]*)\s*([+\-x×÷/]|\\times|\\div)\s*(\d[\d,]*)\??`)
	gauntletRoundQRe        = regexp.MustCompile(`Round (\d[\d,]*) to the nearest (100,000|100000|10,000|10000|1,000|1000|100|10|thousand|hundred|ten)\b`)
	gauntletLetterRe        = regexp.MustCompile(`[A-Za-z]`)
	gauntletAllIntsRe       = regexp.MustCompile(`\b(\d+)\b`)
	gauntletUnpairedRe      = regexp.MustCompile(`\bunpaired\b`)
	gauntletPairWordRe      = regexp.MustCompile(`\b(?:pair|pairs|partner)\b`)
	gauntletBillRe          = regexp.MustCompile(`\\?\$(\d+)\.00 bill`)
	gauntletEvenOddOpRe     = regexp.MustCompile(`(?:is the sum |, is )(\d+)\s*([+x])\s*(\d+)\s+even or odd\?`)
)

type gauntletMCItem struct {
	Stem    string
	Options map[string]string
	Answer  string
}

// gauntletNormPair canonicalizes an unordered integer pair (a, b) so reversed
// operands ("14x5" vs "5x14") always collide in cross-section overlap checks.
func gauntletNormPair(a, b int) string {
	if a > b {
		a, b = b, a
	}
	return strconv.Itoa(a) + "x" + strconv.Itoa(b)
}

// gauntletCheckNoOverlap fails if any pair in next appears in prior (regardless of order).
func gauntletCheckNoOverlap(prior, next [][2]int) error {
	seen := make(map[string]bool, len(prior))
	for _, p := range prior {
		seen[gauntletNormPair(p[0], p[1])] = true
	}
	for _, p := range next {
		k := gauntletNormPair(p[0], p[1])
		if seen[k] {
			return fmt.Errorf("cross-section memorizer leak: pair %d x %d (%s) repeated across sections", p[0], p[1], k)
		}
	}
	return nil
}

// gauntletCheckGenderNeutral rejects gendered learner pronouns in questions or explanations.
func gauntletCheckGenderNeutral(question, explanation string) error {
	lowAll := strings.ToLower(question + " " + explanation)
	if m := gauntletGenderRe.FindString(lowAll); m != "" {
		return fmt.Errorf("gendered pronoun %q leaked", m)
	}
	return nil
}

// gauntletCheckMCIntegrity verifies every MC item has distinct non-empty option
// texts and that p.Answer matches EXACTLY ONE option (never zero, never duplicate).
func gauntletCheckMCIntegrity(opts map[string]string, answer string) (rightLetter string, wrongLetters []string, err error) {
	if len(opts) < 2 {
		return "", nil, fmt.Errorf("malformed MC options (count=%d)", len(opts))
	}
	seenText := make(map[string]string, len(opts))
	keys := make([]string, 0, len(opts))
	for k := range opts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	matches := 0
	trimAns := strings.TrimSpace(answer)
	for _, letter := range keys {
		text := strings.TrimSpace(opts[letter])
		if text == "" {
			return "", nil, fmt.Errorf("empty MC option %s", letter)
		}
		norm := strings.ToLower(text)
		if prev, dup := seenText[norm]; dup {
			return "", nil, fmt.Errorf("duplicate MC option text %q in %s and %s", text, prev, letter)
		}
		seenText[norm] = letter
		if strings.EqualFold(text, trimAns) || strings.EqualFold(letter, trimAns) {
			matches++
			rightLetter = letter
		} else {
			wrongLetters = append(wrongLetters, letter)
		}
	}
	if matches != 1 {
		return "", nil, fmt.Errorf("expected exactly 1 matching MC option for answer %q, found %d in %v", answer, matches, opts)
	}
	return rightLetter, wrongLetters, nil
}

// gauntletCheckPrefixBalance fails when a 4-option MC item exposes a lone
// binary prefix (e.g. 1 "Yes," vs 2+ "No,") or a 1-vs-3 leading-word split
// where the lone leading word is the correct answer (e.g. 1 "Multiply" vs 3 "Add").
func gauntletCheckPrefixBalance(opts map[string]string, correctAnswer string) error {
	if len(opts) != 4 {
		return nil
	}
	pairs := [][2]string{
		{"Even,", "Odd,"},
		{"Yes,", "No,"},
		{"Prime,", "Composite,"},
	}
	for _, pair := range pairs {
		c0, c1 := 0, 0
		for _, text := range opts {
			if strings.HasPrefix(text, pair[0]) {
				c0++
			} else if strings.HasPrefix(text, pair[1]) {
				c1++
			}
		}
		if c0+c1 >= 3 && (c0 == 1 || c1 == 1) {
			return fmt.Errorf("pattern-hunter binary prefix imbalance (%s=%d, %s=%d): %v", pair[0], c0, pair[1], c1, opts)
		}
	}
	firstWords := map[string]int{}
	leadWord := func(s string) string {
		fields := strings.Fields(strings.ToLower(strings.TrimSpace(s)))
		if len(fields) == 0 {
			return ""
		}
		return strings.TrimRight(fields[0], ",:")
	}
	for _, text := range opts {
		if w := leadWord(text); w != "" {
			firstWords[w]++
		}
	}
	// Count short options too. Two distinct first words alone do not
	// establish that three distractors have the same opening.
	ansWord := leadWord(correctAnswer)
	if firstWords[ansWord] == 1 {
		for _, count := range firstWords {
			if count == 3 {
				return fmt.Errorf("pattern-hunter 1-vs-3 leading-word giveaway (correct %q=1): %v", ansWord, opts)
			}
		}
	}
	return nil
}

// gauntletCheckLetterBalance fails if an MC generator biases one choice letter
// far above uniform chance across repeated draws (unshuffled answer key).
func gauntletCheckLetterBalance(counts map[string]int, total, optionCount int) error {
	if total < 20 {
		return nil
	}
	limit := 0.60
	if optionCount == 2 {
		limit = 0.80
	}
	for letter, c := range counts {
		if float64(c)/float64(total) > limit {
			return fmt.Errorf("pattern-hunter letter bias: %q held %d/%d answers", letter, c, total)
		}
	}
	return nil
}

func gauntletParseNumericOrCurrency(s string) (float64, bool) {
	t := strings.TrimSpace(s)
	t = strings.TrimPrefix(t, `\$`)
	t = strings.TrimPrefix(t, "$")
	t = strings.ReplaceAll(t, ",", "")
	if t == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func gauntletParseClockMinutes(s string) (mins int, validClock bool, looksClock bool) {
	m := gauntletClockChoiceRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0, false, false
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	if mi >= 60 || h < 1 || h > 12 {
		return 0, false, true
	}
	return h*60 + mi, true, true
}

// gauntletCheckPoolShortcuts detects shuffle-invariant Pattern Hunter shortcuts
// across a deduplicated MC section pool:
//  1. Numeric/currency rank lock (100% same sorted rank across >=4 numeric items
//     or >=3 items in a single-item vs two-item money subgroup).
//  2. Currency modal-cents -> modal-dollars -> lower-median rule (>=80% across
//     >=4 currency items or 100% across >=3 single-item currency questions).
//  3. Clock-time valid-rank lock after discarding impossible >=60 minutes
//     (100% same valid rank across >=3 forward or >=3 backward items) and
//     impossible-clock ±40 shortcut (>=80% across >=3 clock items).
//  4. Longest-prose lock (100% of >=2 prose items have strictly longest answer)
//     and parity-vocabulary cue lock (100% of >=3 prose items uniquely picked by
//     "unpaired" / standalone "pair" / "pairs" / "partner").
func gauntletCheckPoolShortcuts(poolName string, items []gauntletMCItem) error {
	if len(items) < 2 {
		return nil
	}
	numRanks := map[int]int{}
	numTotal := 0
	moneyOneRanks := map[int]int{}
	moneyOneTotal := 0
	moneyTwoRanks := map[int]int{}
	moneyTwoTotal := 0
	moneyModalHits := 0
	moneyModalTotal := 0
	moneyOneModalHits := 0
	moneyTwoSubtotalHits := 0
	fwdTimeRanks := map[int]int{}
	fwdTimeTotal := 0
	bwdTimeRanks := map[int]int{}
	bwdTimeTotal := 0
	clockImp40Hits := 0
	clockTotal := 0
	proseLongest := 0
	proseVocabHits := 0
	proseVocabTotal := 0
	proseTotal := 0
	inputParityHits := 0
	inputParityTotal := 0

	for _, it := range items {
		if len(it.Options) != 4 {
			continue
		}
		// 1. Check numeric or currency options.
		vals := make([]float64, 0, 4)
		ansVal := 0.0
		allNum := true
		isCurrency := false
		for _, txt := range it.Options {
			if strings.Contains(txt, "$") {
				isCurrency = true
			}
			v, ok := gauntletParseNumericOrCurrency(txt)
			if !ok {
				allNum = false
				break
			}
			vals = append(vals, v)
			if strings.EqualFold(strings.TrimSpace(txt), strings.TrimSpace(it.Answer)) {
				ansVal = v
			}
		}
		if allNum && len(vals) == 4 {
			sort.Float64s(vals)
			rank := -1
			for idx, v := range vals {
				if math.Abs(v-ansVal) < 1e-9 {
					rank = idx
					break
				}
			}
			if rank >= 0 {
				numRanks[rank]++
				numTotal++
				if isCurrency {
					centsCounts := map[int]int{}
					dolCounts := map[int]int{}
					centsVals := make([]int, 0, 4)
					ansCents := int(math.Round(ansVal * 100))
					for _, v := range vals {
						cv := int(math.Round(v * 100))
						centsVals = append(centsVals, cv)
						centsCounts[cv%100]++
						dolCounts[cv/100]++
					}
					maxC := 0
					for _, c := range centsCounts {
						if c > maxC {
							maxC = c
						}
					}
					var rem []int
					for _, cv := range centsVals {
						if centsCounts[cv%100] == maxC {
							rem = append(rem, cv)
						}
					}
					maxD := 0
					for _, cv := range rem {
						if dolCounts[cv/100] > maxD {
							maxD = dolCounts[cv/100]
						}
					}
					var rem2 []int
					for _, cv := range rem {
						if dolCounts[cv/100] == maxD {
							rem2 = append(rem2, cv)
						}
					}
					sort.Ints(rem2)
					picked := rem2[(len(rem2)-1)/2]
					moneyModalTotal++
					if picked == ansCents {
						moneyModalHits++
					}
					lowStem := strings.ToLower(it.Stem)
					if strings.Contains(lowStem, " and a ") || strings.Contains(lowStem, " and ") {
						moneyTwoRanks[rank]++
						moneyTwoTotal++
						if bm := gauntletBillRe.FindStringSubmatch(it.Stem); bm != nil {
							billDol, _ := strconv.Atoi(bm[1])
							maxCents := int(math.Round(vals[len(vals)-1] * 100))
							if billDol*100-maxCents == ansCents {
								moneyTwoSubtotalHits++
							}
						}
					} else {
						moneyOneRanks[rank]++
						moneyOneTotal++
						if picked == ansCents {
							moneyOneModalHits++
						}
					}
				}
			}
			continue
		}

		// 2. Check clock-time options (valid-time rank AND impossible-clock ±40 rule).
		validMins := make([]int, 0, 4)
		ansMin := -1
		ansCode := -1
		allClock := true
		var invCodes, allCodes []int
		for _, txt := range it.Options {
			m, valid, looks := gauntletParseClockMinutes(txt)
			if !looks {
				allClock = false
				break
			}
			cm := gauntletClockChoiceRe.FindStringSubmatch(strings.TrimSpace(txt))
			h, _ := strconv.Atoi(cm[1])
			mi, _ := strconv.Atoi(cm[2])
			code := h*100 + mi
			allCodes = append(allCodes, code)
			if strings.EqualFold(strings.TrimSpace(txt), strings.TrimSpace(it.Answer)) {
				ansCode = code
			}
			if valid {
				validMins = append(validMins, m)
				if strings.EqualFold(strings.TrimSpace(txt), strings.TrimSpace(it.Answer)) {
					ansMin = m
				}
			} else {
				invCodes = append(invCodes, code)
			}
		}
		if allClock && ansMin >= 0 && len(validMins) >= 3 {
			clockTotal++
			if len(invCodes) == 1 {
				inv := invCodes[0]
				var matches40 []int
				for _, c := range allCodes {
					if c != inv && (c-inv == 40 || inv-c == 40) {
						matches40 = append(matches40, c)
					}
				}
				if len(matches40) == 1 && matches40[0] == ansCode {
					clockImp40Hits++
				}
			}
			sort.Ints(validMins)
			rank := -1
			for idx, m := range validMins {
				if m == ansMin {
					rank = idx
					break
				}
			}
			if rank >= 0 {
				lowStem := strings.ToLower(it.Stem)
				if strings.Contains(lowStem, "did the") || strings.Contains(lowStem, "start?") {
					bwdTimeRanks[rank]++
					bwdTimeTotal++
				} else {
					fwdTimeRanks[rank]++
					fwdTimeTotal++
				}
			}
			continue
		}

		// 3. Check English prose options (contain letters and average >=4 words per choice).
		wordSum := 0
		hasLetters := true
		ansLen := len(strings.TrimSpace(it.Answer))
		maxOtherLen := 0
		var unpairedMatches, pairWordMatches []string
		for _, txt := range it.Options {
			tr := strings.TrimSpace(txt)
			if !gauntletLetterRe.MatchString(tr) {
				hasLetters = false
			}
			wordSum += len(strings.Fields(tr))
			if !strings.EqualFold(tr, strings.TrimSpace(it.Answer)) && len(tr) > maxOtherLen {
				maxOtherLen = len(tr)
			}
			lowTr := strings.ToLower(tr)
			if gauntletUnpairedRe.MatchString(lowTr) {
				unpairedMatches = append(unpairedMatches, tr)
			}
			if gauntletPairWordRe.MatchString(lowTr) {
				pairWordMatches = append(pairWordMatches, tr)
			}
		}
		if hasLetters && wordSum >= 16 {
			proseTotal++
			if ansLen > maxOtherLen {
				proseLongest++
			}
			if len(unpairedMatches) > 0 || len(pairWordMatches) > 0 {
				proseVocabTotal++
				var picked string
				if len(unpairedMatches) == 1 {
					picked = unpairedMatches[0]
				} else if len(unpairedMatches) == 0 && len(pairWordMatches) == 1 {
					picked = pairWordMatches[0]
				}
				if picked != "" && strings.EqualFold(picked, strings.TrimSpace(it.Answer)) {
					proseVocabHits++
				}
			}
		}
		// Check whether an input-only parity classifier (ignoring + vs x and result
		// label) uniquely matches the key via "both ... are odd", "both ... are even"
		// or "is even and one is odd".
		if pm := gauntletEvenOddOpRe.FindStringSubmatch(it.Stem); pm != nil {
			a, _ := strconv.Atoi(pm[1])
			b, _ := strconv.Atoi(pm[3])
			var catMatch func(string) bool
			switch {
			case a%2 != 0 && b%2 != 0:
				catMatch = func(s string) bool { return strings.Contains(s, "both ") && strings.Contains(s, " are odd") }
			case a%2 == 0 && b%2 == 0:
				catMatch = func(s string) bool { return strings.Contains(s, "both ") && strings.Contains(s, " are even") }
			default:
				catMatch = func(s string) bool { return strings.Contains(s, "is even and one is odd") }
			}
			var matched []string
			for _, txt := range it.Options {
				if catMatch(strings.ToLower(txt)) {
					matched = append(matched, strings.TrimSpace(txt))
				}
			}
			inputParityTotal++
			if len(matched) == 1 && strings.EqualFold(matched[0], strings.TrimSpace(it.Answer)) {
				inputParityHits++
			}
		}
	}

	if numTotal >= 4 {
		for rank, c := range numRanks {
			if c == numTotal {
				return fmt.Errorf("%s pattern-hunter numeric rank shortcut: rank %d won %d/%d items", poolName, rank, c, numTotal)
			}
		}
	}
	if moneyOneTotal >= 3 {
		for rank, c := range moneyOneRanks {
			if c == moneyOneTotal {
				return fmt.Errorf("%s pattern-hunter single-item money rank shortcut: rank %d won %d/%d items", poolName, rank, c, moneyOneTotal)
			}
		}
		if moneyOneModalHits == moneyOneTotal {
			return fmt.Errorf("%s pattern-hunter single-item currency modal-dollar/cents shortcut won %d/%d items", poolName, moneyOneModalHits, moneyOneTotal)
		}
	}
	if moneyModalTotal >= 4 && float64(moneyModalHits)/float64(moneyModalTotal) >= 0.80 {
		return fmt.Errorf("%s pattern-hunter currency modal-cents/dollars shortcut won %d/%d items", poolName, moneyModalHits, moneyModalTotal)
	}
	if moneyTwoTotal >= 3 {
		for rank, c := range moneyTwoRanks {
			if c == moneyTwoTotal {
				return fmt.Errorf("%s pattern-hunter two-item money rank shortcut: rank %d won %d/%d items", poolName, rank, c, moneyTwoTotal)
			}
		}
		if moneyTwoSubtotalHits == moneyTwoTotal {
			return fmt.Errorf("%s pattern-hunter two-item money bill-minus-largest subtotal leak won %d/%d items", poolName, moneyTwoSubtotalHits, moneyTwoTotal)
		}
	}
	if clockTotal >= 3 && float64(clockImp40Hits)/float64(clockTotal) >= 0.80 {
		return fmt.Errorf("%s pattern-hunter impossible-clock ±40 shortcut won %d/%d items", poolName, clockImp40Hits, clockTotal)
	}
	if fwdTimeTotal >= 3 {
		for rank, c := range fwdTimeRanks {
			if c == fwdTimeTotal {
				return fmt.Errorf("%s pattern-hunter forward-time valid-rank shortcut: rank %d won %d/%d items", poolName, rank, c, fwdTimeTotal)
			}
		}
	}
	if bwdTimeTotal >= 3 {
		for rank, c := range bwdTimeRanks {
			if c == bwdTimeTotal {
				return fmt.Errorf("%s pattern-hunter backward-time valid-rank shortcut: rank %d won %d/%d items", poolName, rank, c, bwdTimeTotal)
			}
		}
	}
	if proseTotal >= 2 && proseLongest == proseTotal {
		return fmt.Errorf("%s pattern-hunter longest-prose shortcut: strictly longest won %d/%d items", poolName, proseLongest, proseTotal)
	}
	if proseVocabTotal >= 3 && proseVocabHits == proseVocabTotal {
		return fmt.Errorf("%s pattern-hunter unique parity-vocabulary cue shortcut won %d/%d items", poolName, proseVocabHits, proseVocabTotal)
	}
	if inputParityTotal >= 3 && inputParityHits == inputParityTotal {
		return fmt.Errorf("%s input-only parity classifier bypassed operation prediction on %d/%d items", poolName, inputParityHits, inputParityTotal)
	}
	return nil
}

// gauntletCheckCopier verifies that submitting an unchanged source expression
// earns zero credit on transformation concepts.
func gauntletCheckCopier(grade func(expected, submitted string) grader.Result, expected, copied string) error {
	if copied == "" || copied == expected {
		return nil
	}
	res := grade(expected, copied)
	if res.Correct {
		return fmt.Errorf("copier bypass succeeded: submitted unchanged %q for expected %q", copied, expected)
	}
	return nil
}

// gauntletCheckConfusedMC verifies that a wrong MC submission never triggers
// generic numeric "off by one" diagnosis or "generated instance" boilerplate.
func gauntletCheckConfusedMC(res grader.Result, explanation string) error {
	if res.Correct {
		return fmt.Errorf("confused-learner wrong MC answer was graded correct")
	}
	lowDiag := strings.ToLower(res.Diagnosis)
	if strings.Contains(lowDiag, "off by one") || strings.Contains(lowDiag, "exactly one away") {
		return fmt.Errorf("confused-learner MC miss fired numeric off-by-one diagnosis: %q", res.Diagnosis)
	}
	lowExp := strings.ToLower(explanation)
	if strings.Contains(lowExp, "generated instance") || strings.Contains(lowExp, "fraction or a sine") {
		return fmt.Errorf("boilerplate leaked into explanation: %q", explanation)
	}
	return nil
}

func gauntletParsePlainInt(s string) (int, bool) {
	n, err := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(s), ",", ""))
	return n, err == nil
}

func gauntletEvalSimpleSum(expr string) (int, bool) {
	parts := strings.Split(expr, "+")
	total := 0
	for _, p := range parts {
		n, ok := gauntletParsePlainInt(p)
		if !ok {
			return 0, false
		}
		total += n
	}
	return total, len(parts) >= 1
}

// gauntletParseWordsInt independently parses English number words up to 999,999
// (e.g. "forty-two thousand, three hundred eight" -> 42308).
func gauntletParseWordsInt(raw string) (int, bool) {
	wordVals := map[string]int{
		"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
		"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15,
		"sixteen": 16, "seventeen": 17, "eighteen": 18, "nineteen": 19,
		"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
	}
	cleaned := strings.NewReplacer(",", " ", "-", " ").Replace(strings.ToLower(strings.TrimSpace(raw)))
	tokens := strings.Fields(cleaned)
	if len(tokens) == 0 {
		return 0, false
	}
	total, current := 0, 0
	for _, tok := range tokens {
		switch tok {
		case "hundred":
			if current == 0 {
				return 0, false
			}
			current *= 100
		case "thousand":
			if current == 0 {
				return 0, false
			}
			total += current * 1000
			current = 0
		default:
			v, ok := wordVals[tok]
			if !ok {
				return 0, false
			}
			current += v
		}
	}
	return total + current, true
}

// gauntletSolveIndependent independently computes the expected mathematical
// answer directly from the visible question string without reading p.Answer or
// p.Facts. Returns (answer, true) when the question format is independently
// solvable, or ("", false) when not covered by the independent solver.
func gauntletSolveIndependent(conceptID, question string) (string, bool) {
	if conceptID == "arith.compare.whole" {
		if m := gauntletCompareWholeQRe.FindStringSubmatch(question); m != nil {
			lv, okL := gauntletEvalSimpleSum(m[1])
			rv, okR := gauntletEvalSimpleSum(m[2])
			if okL && okR {
				if lv < rv {
					return "less than (<)", true
				}
				if lv > rv {
					return "greater than (>)", true
				}
				return "equal to (=)", true
			}
		}
	}
	if conceptID == "arith.factor.even_odd" {
		if m := regexp.MustCompile(`^Is (\d+) even or odd\?`).FindStringSubmatch(question); m != nil {
			n, _ := strconv.Atoi(m[1])
			if n%2 == 0 {
				return "Even", true
			}
			return "Odd", true
		}
		if m := gauntletEvenOddOpRe.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			res := a + b
			if m[2] == "x" {
				res = a * b
			}
			if res%2 == 0 {
				return "Even", true
			}
			return "Odd", true
		}
	}
	if conceptID == "arith.factor.prime" || conceptID == "arith.factor.composite" {
		if m := regexp.MustCompile(`^Is (\d+) (?:prime or composite|composite or prime)\?`).FindStringSubmatch(question); m != nil {
			n, _ := strconv.Atoi(m[1])
			isP := n >= 2
			for d := 2; d*d <= n; d++ {
				if n%d == 0 {
					isP = false
					break
				}
			}
			if isP {
				return "Prime", true
			}
			return "Composite", true
		}
	}
	if conceptID == "arith.factor.divisibility" {
		if m := regexp.MustCompile(`^Is (\d+) divisible by (\d+)\?`).FindStringSubmatch(question); m != nil {
			n, _ := strconv.Atoi(m[1])
			d, _ := strconv.Atoi(m[2])
			if d > 0 && n%d == 0 {
				return "Yes", true
			}
			return "No", true
		}
	}
	if gauntletChoiceRe.MatchString(question) {
		return "", false
	}
	switch conceptID {
	case "arith.place.tens":
		if m := gauntletPlaceTensQRe.FindStringSubmatch(question); m != nil {
			n, _ := strconv.Atoi(m[1])
			d, _ := strconv.Atoi(m[2])
			if n/10 == d {
				return strconv.Itoa(d * 10), true
			}
			if n%10 == d {
				return strconv.Itoa(d), true
			}
		}
	case "arith.place.expanded":
		if strings.Contains(question, "nonzero place values") {
			if m := gauntletInt4Re.FindStringSubmatch(question); m != nil {
				n, ok := gauntletParsePlainInt(m[1])
				if ok {
					var parts []string
					for _, unit := range []int{1000, 100, 10, 1} {
						if dig := (n / unit) % 10; dig > 0 {
							parts = append(parts, strconv.Itoa(dig*unit))
						}
					}
					return strings.Join(parts, ","), true
				}
			}
		}
		if strings.Contains(question, "single whole number") {
			if i := strings.Index(question, "Write "); i >= 0 {
				if j := strings.Index(question, " as a single"); j > i+6 {
					if total, ok := gauntletEvalSimpleSum(question[i+6 : j]); ok {
						return strconv.Itoa(total), true
					}
				}
			}
		}
		if strings.HasPrefix(question, "Write this number in standard form using digits: ") {
			body := strings.TrimPrefix(question, "Write this number in standard form using digits: ")
			if end := strings.Index(body, "."); end > 0 {
				if val, ok := gauntletParseWordsInt(body[:end]); ok {
					return strconv.Itoa(val), true
				}
			}
		}
	case "arith.add.four_digit":
		if m := regexp.MustCompile(`^What is (\d[\d,]*)\s*([+\-])\s*(\d[\d,]*)\?`).FindStringSubmatch(question); m != nil {
			a, okA := gauntletParsePlainInt(m[1])
			b, okB := gauntletParsePlainInt(m[3])
			if okA && okB {
				if m[2] == "+" {
					return strconv.Itoa(a + b), true
				}
				return strconv.Itoa(a - b), true
			}
		}
	case "arith.sub.zeros":
		if m := regexp.MustCompile(`^What is (\d[\d,]*)\s*(?:minus|-|−)\s*(\d[\d,]*)\?`).FindStringSubmatch(question); m != nil {
			a, okA := gauntletParsePlainInt(m[1])
			b, okB := gauntletParsePlainInt(m[2])
			if okA && okB {
				return strconv.Itoa(a - b), true
			}
		}
	case "arith.place.thousands":
		if m := regexp.MustCompile(`Compare the two (\d)s in (\d[\d,]*)\.`).FindStringSubmatch(question); m != nil {
			d := m[1][0]
			raw := strings.ReplaceAll(m[2], ",", "")
			first := strings.IndexByte(raw, d)
			last := strings.LastIndexByte(raw, d)
			if first >= 0 && last > first {
				ratio := 1
				for i := 0; i < last-first; i++ {
					ratio *= 10
				}
				return strconv.Itoa(ratio), true
			}
		}
		if m := regexp.MustCompile(`Compare the digit (\d) in (\d[\d,]*) and in (\d[\d,]*)\.`).FindStringSubmatch(question); m != nil {
			d := m[1][0]
			r1 := strings.ReplaceAll(m[2], ",", "")
			r2 := strings.ReplaceAll(m[3], ",", "")
			i1 := strings.IndexByte(r1, d)
			i2 := strings.IndexByte(r2, d)
			if i1 >= 0 && i2 >= 0 {
				p1 := len(r1) - 1 - i1
				p2 := len(r2) - 1 - i2
				if p1 > p2 {
					ratio := 1
					for i := 0; i < p1-p2; i++ {
						ratio *= 10
					}
					return strconv.Itoa(ratio), true
				}
			}
		}
		if m := regexp.MustCompile(`has value (\d[\d,]*)\. What is the value of a digit \d that is 10 times as great\?`).FindStringSubmatch(question); m != nil {
			if cur, ok := gauntletParsePlainInt(m[1]); ok {
				return strconv.Itoa(cur * 10), true
			}
		}
		if m := regexp.MustCompile(`In (\d[\d,]*), what is the value of a digit (\d) that is 10 times as great as the (\d) shown here\?`).FindStringSubmatch(question); m != nil {
			digits := strings.ReplaceAll(m[1], ",", "")
			d := m[3][0]
			if idx := strings.IndexByte(digits, d); idx >= 0 {
				place := 1
				for i := 0; i < len(digits)-1-idx; i++ {
					place *= 10
				}
				return strconv.Itoa(int(d-'0') * place * 10), true
			}
		}
	case "prealg.measure.convert":
		if strings.HasPrefix(question, "Complete this conversion table for ") {
			if m := regexp.MustCompile(`(\d+)\s+[A-Za-z]+\s*=\s*(\d+)\s+[A-Za-z]+\s*\|.*\|\s*(\d+)\s+[A-Za-z]+\s*=\s*\?`).FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				tBig, _ := strconv.Atoi(m[3])
				if a > 0 && b%a == 0 {
					return strconv.Itoa(tBig * (b / a)), true
				}
			}
			if m := regexp.MustCompile(`(\d+)\s+[A-Za-z]+\s*=\s*(\d+)\s+[A-Za-z]+\s*\|.*\|\s*\?\s+[A-Za-z]+\s*=\s*(\d+)`).FindStringSubmatch(question); m != nil {
				a, _ := strconv.Atoi(m[1])
				b, _ := strconv.Atoi(m[2])
				tSmall, _ := strconv.Atoi(m[3])
				if a > 0 && b%a == 0 && tSmall%(b/a) == 0 {
					return strconv.Itoa(tSmall / (b / a)), true
				}
			}
		}
	case "arith.compare.whole":
		if strings.Contains(question, "Order these numbers from least to greatest:") {
			idx := strings.Index(question, ":")
			end := strings.Index(question, ". Enter")
			if idx >= 0 && end > idx {
				raw := strings.Split(question[idx+1:end], ";")
				var nums []int
				for _, r := range raw {
					n, ok := gauntletParsePlainInt(r)
					if !ok {
						return "", false
					}
					nums = append(nums, n)
				}
				sort.Ints(nums)
				out := make([]string, len(nums))
				for i, n := range nums {
					out[i] = strconv.Itoa(n)
				}
				return strings.Join(out, ","), true
			}
		}
	case "arith.estimate.sum":
		if m := gauntletEstimateQRe.FindStringSubmatch(question); m != nil {
			unit := 10
			if m[1] == "hundred" {
				unit = 100
			}
			a, _ := strconv.Atoi(m[2])
			b, _ := strconv.Atoi(m[4])
			roundHalfUp := func(v int) int {
				return ((v + unit/2) / unit) * unit
			}
			ra, rb := roundHalfUp(a), roundHalfUp(b)
			if m[3] == "+" {
				return strconv.Itoa(ra + rb), true
			}
			return strconv.Itoa(ra - rb), true
		}
	case "arith.add.missing_addend":
		if m := gauntletMissingLeftRe.FindStringSubmatch(question); m != nil {
			known, _ := strconv.Atoi(m[1])
			total, _ := strconv.Atoi(m[2])
			return strconv.Itoa(total - known), true
		}
		if m := gauntletMissingRightRe.FindStringSubmatch(question); m != nil {
			known, _ := strconv.Atoi(m[1])
			total, _ := strconv.Atoi(m[2])
			return strconv.Itoa(total - known), true
		}
		allInts := gauntletAllIntsRe.FindAllString(question, -1)
		if len(allInts) == 2 {
			x, _ := strconv.Atoi(allInts[0])
			y, _ := strconv.Atoi(allInts[1])
			if x < y {
				x, y = y, x
			}
			return strconv.Itoa(x - y), true
		}
	case "arith.ops.making_ten":
		if m := gauntletMakeTenKP1Re.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			return strconv.Itoa(10 - (a % 10)), true
		}
		if m := gauntletMakeTenKP2Re.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			return strconv.Itoa(b - (10 - a%10)), true
		}
		if m := gauntletMakeTenKP3Re.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			return strconv.Itoa(a + b), true
		}
	case "arith.sub.double":
		if m := gauntletSubDoubleKP1Re.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			return strconv.Itoa(a - b), true
		}
		// KP 2 stories have exactly two integers (minuend and subtrahend).
		allInts := regexp.MustCompile(`\b(\d+)\b`).FindAllString(question, -1)
		if len(allInts) == 2 {
			x, _ := strconv.Atoi(allInts[0])
			y, _ := strconv.Atoi(allInts[1])
			if x < y {
				x, y = y, x
			}
			return strconv.Itoa(x - y), true
		}
	case "arith.order_ops.basic":
		if m := gauntletOrderOpsQRe.FindStringSubmatch(question); m != nil {
			a, _ := strconv.Atoi(m[1])
			op1 := m[2]
			b, _ := strconv.Atoi(m[3])
			op2 := m[4]
			c, _ := strconv.Atoi(m[5])
			switch {
			case op1 == "x" && op2 == "+":
				return strconv.Itoa(a*b + c), true
			case op1 == "x" && op2 == "-":
				return strconv.Itoa(a*b - c), true
			case op1 == "+" && op2 == "x":
				return strconv.Itoa(a + b*c), true
			case op1 == "-" && op2 == "x":
				return strconv.Itoa(a - b*c), true
			}
		}
	case "arith.time.elapsed":
		if m := gauntletTimeKP1QRe.FindStringSubmatch(question); m != nil {
			sH, _ := strconv.Atoi(m[1])
			sM, _ := strconv.Atoi(m[2])
			eH, _ := strconv.Atoi(m[4])
			eM, _ := strconv.Atoi(m[5])
			if m[3] == m[6] {
				return strconv.Itoa((eH*60 + eM) - (sH*60 + sM)), true
			}
		}
	case "arith.money.change":
		if m := gauntletMoneyKP1QRe.FindStringSubmatch(question); m != nil {
			pDol, _ := strconv.Atoi(m[1])
			pCen, _ := strconv.Atoi(m[2])
			bill, _ := strconv.Atoi(m[3])
			return strconv.Itoa(bill*100 - (pDol*100 + pCen)), true
		}
	case "arith.round.hundreds", "arith.round.thousands":
		if m := gauntletRoundQRe.FindStringSubmatch(question); m != nil {
			n, ok := gauntletParsePlainInt(m[1])
			if ok {
				unit := 100
				switch m[2] {
				case "100,000", "100000":
					unit = 100000
				case "10,000", "10000":
					unit = 10000
				case "1,000", "1000", "thousand":
					unit = 1000
				case "10", "ten":
					unit = 10
				}
				return strconv.Itoa(((n + unit/2) / unit) * unit), true
			}
		}
	case "arith.div.long":
		if m := regexp.MustCompile(`(?i)Divide\s+(\d[\d,]*)\s+by\s+(\d[\d,]*)\.`).FindStringSubmatch(question); m != nil {
			a, okA := gauntletParsePlainInt(m[1])
			b, okB := gauntletParsePlainInt(m[2])
			if okA && okB && b > 0 && a%b != 0 {
				return fmt.Sprintf("%d R %d", a/b, a%b), true
			}
		}
		if m := gauntletBinArithQRe.FindStringSubmatch(strings.TrimSpace(question)); m != nil {
			a, okA := gauntletParsePlainInt(m[1])
			b, okB := gauntletParsePlainInt(m[3])
			if okA && okB && b > 0 && a%b == 0 {
				return strconv.Itoa(a / b), true
			}
		}
		if nums := regexp.MustCompile(`\d+(?:,\d{3})*`).FindAllString(question, -1); len(nums) == 2 {
			a, okA := gauntletParsePlainInt(nums[0])
			b, okB := gauntletParsePlainInt(nums[1])
			if okA && okB {
				if b > a {
					a, b = b, a
				}
				if b > 0 && a%b == 0 {
					return strconv.Itoa(a / b), true
				}
			}
		}
	case "frac.mixed.add", "frac.mixed.sub":
		if m := regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*([+\-])\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`).FindStringSubmatch(question); m != nil {
			w1, _ := strconv.Atoi(m[1])
			n1, _ := strconv.Atoi(m[2])
			d1, _ := strconv.Atoi(m[3])
			op := m[4]
			w2, _ := strconv.Atoi(m[5])
			n2, _ := strconv.Atoi(m[6])
			d2, _ := strconv.Atoi(m[7])
			if d1 > 0 && d1 == d2 {
				tot := (w1*d1 + n1) + (w2*d1 + n2)
				if op == "-" {
					tot = (w1*d1 + n1) - (w2*d1 + n2)
				}
				if tot > 0 {
					w, r := tot/d1, tot%d1
					if r == 0 {
						return strconv.Itoa(w), true
					}
					if w == 0 {
						return fmt.Sprintf("%d/%d", r, d1), true
					}
					return fmt.Sprintf("%d %d/%d", w, r, d1), true
				}
			}
		}
	case "arith.mult.triple":
		if m := gauntletBinArithQRe.FindStringSubmatch(strings.TrimSpace(question)); m != nil {
			a, okA := gauntletParsePlainInt(m[1])
			b, okB := gauntletParsePlainInt(m[3])
			if okA && okB {
				return strconv.Itoa(a * b), true
			}
		}
		// KP 3 word problems contain exactly two positive integers (with optional thousands commas).
		if nums := regexp.MustCompile(`\d+(?:,\d{3})*`).FindAllString(question, -1); len(nums) == 2 {
			a, okA := gauntletParsePlainInt(nums[0])
			b, okB := gauntletParsePlainInt(nums[1])
			if okA && okB {
				return strconv.Itoa(a * b), true
			}
		}
	case "arith.add.single", "arith.add.double", "arith.add.carry", "arith.add.triple",
		"arith.mult.tables", "arith.mult.2_5_10", "arith.sub.borrow",
		"arith.div.basic":
		if m := gauntletBinArithQRe.FindStringSubmatch(strings.TrimSpace(question)); m != nil {
			a, okA := gauntletParsePlainInt(m[1])
			b, okB := gauntletParsePlainInt(m[3])
			if okA && okB {
				switch m[2] {
				case "+":
					return strconv.Itoa(a + b), true
				case "-":
					return strconv.Itoa(a - b), true
				case "x", "×", `\times`:
					return strconv.Itoa(a * b), true
				case "÷", "/", `\div`:
					if b != 0 && a%b == 0 {
						return strconv.Itoa(a / b), true
					}
				}
			}
		}
	}
	return "", false
}

// gauntletCheckIndependentMath independently computes the answer from p.Question
// (ignoring p.Answer and p.Facts) and verifies that the production grader
// accepts the independently computed truth against p.Answer and rejects a wrong
// perturbation. A false key in p.Answer fails immediately.
func gauntletCheckIndependentMath(eng *engine.Engine, conceptID string, p generator.Problem) (checked bool, err error) {
	indepAns, ok := gauntletSolveIndependent(conceptID, p.Question)
	if !ok {
		return false, nil
	}
	res := eng.GradeAnswerForQuestion(conceptID, p.Question, p.Answer, indepAns)
	if !res.Correct {
		return true, fmt.Errorf("independent math mismatch: prompt=%q independent=%q key=%q grader=%+v", p.Question, indepAns, p.Answer, res)
	}
	if n, errN := strconv.Atoi(indepAns); errN == nil {
		wrong := strconv.Itoa(n + 7)
		if wRes := eng.GradeAnswerForQuestion(conceptID, p.Question, p.Answer, wrong); wRes.Correct {
			return true, fmt.Errorf("grader accepted wrong perturbation %q for prompt=%q key=%q", wrong, p.Question, p.Answer)
		}
	} else if parts := strings.Split(indepAns, " R "); len(parts) == 2 {
		qVal, errQ := strconv.Atoi(parts[0])
		rVal, errR := strconv.Atoi(parts[1])
		if errQ == nil && errR == nil {
			for _, wrong := range []string{
				strconv.Itoa(qVal),
				fmt.Sprintf("%d R %d", qVal+1, rVal),
				fmt.Sprintf("%d R %d", qVal, rVal+1),
			} {
				if wRes := eng.GradeAnswerForQuestion(conceptID, p.Question, p.Answer, wrong); wRes.Correct {
					return true, fmt.Errorf("grader accepted wrong remainder perturbation %q for prompt=%q key=%q", wrong, p.Question, p.Answer)
				}
			}
		}
	}
	return true, nil
}

func gauntletExtractCopierInput(conceptID, question string) string {
	switch conceptID {
	case "frac.basics.equivalent":
		if m := gauntletLatexFrac.FindStringSubmatch(question); m != nil {
			return m[1] + "/" + m[2]
		}
	case "frac.mixed.convert":
		if m := gauntletMixedFrac.FindStringSubmatch(question); m != nil {
			return m[1] + " " + m[2] + "/" + m[3]
		}
		if m := gauntletLatexFrac.FindStringSubmatch(question); m != nil {
			return m[1] + "/" + m[2]
		}
	case "arith.dec.intro":
		if strings.Contains(question, "as a decimal") {
			if m := gauntletMixedFrac.FindStringSubmatch(question); m != nil {
				return m[1] + " " + m[2] + "/" + m[3]
			}
			if m := gauntletLatexFrac.FindStringSubmatch(question); m != nil {
				return m[1] + "/" + m[2]
			}
		}
		if strings.Contains(question, "as a fraction") || strings.Contains(question, "as a mixed number") {
			if m := gauntletDecNumRe.FindStringSubmatch(question); m != nil {
				return m[1]
			}
		}
	case "arith.place.expanded":
		if strings.Contains(question, "nonzero place values") {
			if m := gauntletInt4Re.FindStringSubmatch(question); m != nil {
				return strings.ReplaceAll(m[1], ",", "")
			}
		}
		if strings.Contains(question, "single whole number") {
			if i := strings.Index(question, "Write "); i >= 0 {
				if j := strings.Index(question, " as a single"); j > i+6 {
					return strings.ReplaceAll(question[i+6:j], ",", "")
				}
			}
		}
	case "arith.estimate.sum":
		if m := regexp.MustCompile(`estimate (\d+\s*[+\-]\s*\d+)`).FindStringSubmatch(question); m != nil {
			return m[1]
		}
	case "arith.order_ops.basic", "arith.sub.double", "arith.ops.making_ten":
		if m := gauntletEvalRe.FindStringSubmatch(question); m != nil {
			return strings.ReplaceAll(m[1], "x", "*")
		}
	case "arith.mult.triple", "arith.mult.area_model", "arith.mult.two_by_two":
		if m := regexp.MustCompile(`(\d[\d,]*)\s*(?:x|×)\s*(\d[\d,]*)`).FindStringSubmatch(question); m != nil {
			a := strings.ReplaceAll(m[1], ",", "")
			b := strings.ReplaceAll(m[2], ",", "")
			return a + " * " + b
		}
	case "arith.div.long":
		if m := regexp.MustCompile(`(?i)Divide\s+(\d[\d,]*)\s+by\s+(\d[\d,]*)\.`).FindStringSubmatch(question); m != nil {
			return strings.ReplaceAll(m[1], ",", "") + " / " + strings.ReplaceAll(m[2], ",", "")
		}
		if m := regexp.MustCompile(`(\d[\d,]*)\s*(?:÷|/)\s*(\d[\d,]*)`).FindStringSubmatch(question); m != nil {
			return strings.ReplaceAll(m[1], ",", "") + " / " + strings.ReplaceAll(m[2], ",", "")
		}
	case "arith.div.partial_quotients":
		if m := regexp.MustCompile(`Start with (\d+)\. Take out \d+ groups of \d+ \((\d+)\)`).FindStringSubmatch(question); m != nil {
			return m[1] + " - " + m[2]
		}
	case "frac.mixed.add", "frac.mixed.sub":
		if m := regexp.MustCompile(`(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*([+\-])\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}`).FindStringSubmatch(question); m != nil {
			return fmt.Sprintf("%s %s/%s %s %s %s/%s", m[1], m[2], m[3], m[4], m[5], m[6], m[7])
		}
	}
	return ""
}

// TestGrade4GauntletMutationSelfTest proves every Nightfall Gauntlet gate
// passes on valid controls AND fails on genuinely injected defects:
//  1. Changed mathematical answer key (independent math check)
//  2. Duplicate MC choice & duplicate correct option
//  3. Gendered pronoun wording
//  4. Three original e1dbebf4 rank and prose-length shortcut pools
//  5. Copier bypass (fraction & unevaluated arithmetic expression)
//  6. Pattern Hunter prefix imbalance, 1-vs-3 leading word & letter bias
//  7. Reversed-pair cross-section overlap & MC off-by-one misfire
func TestGrade4GauntletMutationSelfTest(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// Mutation 1: Changed numeric answer key (control passes, false key fails).
	pOrder, err := reg.GenerateContext("arith.order_ops.basic", generator.GeneratorContext{Seed: 9101, KPOrdinal: 1})
	if err != nil {
		t.Fatal(err)
	}
	if checked, err := gauntletCheckIndependentMath(eng, "arith.order_ops.basic", pOrder); !checked || err != nil {
		t.Fatalf("mutation 1 control failed: checked=%v err=%v", checked, err)
	}
	badOrder := pOrder
	origVal, _ := strconv.Atoi(pOrder.Answer)
	badOrder.Answer = strconv.Itoa(origVal + 1)
	if checked, err := gauntletCheckIndependentMath(eng, "arith.order_ops.basic", badOrder); !checked || err == nil {
		t.Fatalf("mutation 1 (false numeric key) escaped independent math check: checked=%v", checked)
	}

	pMoney, err := reg.GenerateContext("arith.money.change", generator.GeneratorContext{Seed: 9102, KPOrdinal: 1})
	if err != nil {
		t.Fatal(err)
	}
	if checked, err := gauntletCheckIndependentMath(eng, "arith.money.change", pMoney); !checked || err != nil {
		t.Fatalf("mutation 1b control failed: checked=%v err=%v", checked, err)
	}
	badMoney := pMoney
	mVal, _ := strconv.Atoi(pMoney.Answer)
	badMoney.Answer = strconv.Itoa(mVal + 100)
	if checked, err := gauntletCheckIndependentMath(eng, "arith.money.change", badMoney); !checked || err == nil {
		t.Fatalf("mutation 1b (off-by-100 money key) escaped independent math check")
	}

	// Mutation 2: Duplicate MC choice text & duplicate correct option (control passes, mutations fail).
	cleanOpts := map[string]string{"A": "52", "B": "25", "C": "7", "D": "50"}
	if _, _, err := gauntletCheckMCIntegrity(cleanOpts, "52"); err != nil {
		t.Fatalf("mutation 2 control failed: %v", err)
	}
	dupDistractor := map[string]string{"A": "52", "B": "25", "C": "25", "D": "50"}
	if _, _, err := gauntletCheckMCIntegrity(dupDistractor, "52"); err == nil {
		t.Fatalf("mutation 2a (duplicate distractor) escaped gauntlet")
	}
	dupCorrect := map[string]string{"A": "52", "B": "52", "C": "7", "D": "50"}
	if _, _, err := gauntletCheckMCIntegrity(dupCorrect, "52"); err == nil {
		t.Fatalf("mutation 2b (duplicate correct option) escaped gauntlet")
	}
	unmappedAns := map[string]string{"A": "53", "B": "25", "C": "7", "D": "50"}
	if _, _, err := gauntletCheckMCIntegrity(unmappedAns, "52"); err == nil {
		t.Fatalf("mutation 2c (missing matching option) escaped gauntlet")
	}

	// Mutation 3: Gendered wording (neutral control passes, gendered text fails).
	if err := gauntletCheckGenderNeutral("A trail walk starts at 9:50 a.m.", "Bridge 10 minutes to 10:00 a.m."); err != nil {
		t.Fatalf("mutation 3 control failed: %v", err)
	}
	if err := gauntletCheckGenderNeutral("She buys a notebook for $2.35.", "Count up to $5.00."); err == nil {
		t.Fatalf("mutation 3a (gendered pronoun in question) escaped gauntlet")
	}
	if err := gauntletCheckGenderNeutral("A notebook costs $2.35.", "Count up to find his change."); err == nil {
		t.Fatalf("mutation 3b (gendered pronoun in explanation) escaped gauntlet")
	}

	// Mutation 4: Exact three original e1dbebf4 KP 2 shortcut pools MUST fail.
	origTensPool := []gauntletMCItem{
		{
			Stem:    "How does the value of the digit 6 in 63 compare with the value of the digit 6 in 36?",
			Options: map[string]string{"A": "In 63 the 6 is worth 60, while in 36 the 6 is worth 6", "B": "Both 6s have the same value of 6", "C": "In 63 the 6 is worth 6, while in 36 it is worth 60", "D": "In 63 the 6 is worth 63 and in 36 it is worth 36"},
			Answer:  "In 63 the 6 is worth 60, while in 36 the 6 is worth 6",
		},
		{Stem: "Which number has 5 tens and 2 ones?", Options: map[string]string{"A": "52", "B": "25", "C": "502", "D": "7"}, Answer: "52"},
		{Stem: "What number equals 3 tens and 14 ones?", Options: map[string]string{"A": "44", "B": "314", "C": "17", "D": "34"}, Answer: "44"},
		{Stem: "What number equals 4 tens and 18 ones?", Options: map[string]string{"A": "58", "B": "418", "C": "22", "D": "48"}, Answer: "58"},
		{
			Stem:    "What does the 0 in 60 tell you?",
			Options: map[string]string{"A": "There are 6 tens and 0 single ones, holding the ones place so the 6 stays worth 60", "B": "The number has 0 tens and 6 ones", "C": "You can erase the 0 without changing the value of 60", "D": "There are 60 tens in the number"},
			Answer:  "There are 6 tens and 0 single ones, holding the ones place so the 6 stays worth 60",
		},
		{Stem: "Which number is made from 8 tens and 1 one?", Options: map[string]string{"A": "81", "B": "18", "C": "801", "D": "9"}, Answer: "81"},
	}
	if err := gauntletCheckPoolShortcuts("orig-place.tens", origTensPool); err == nil {
		t.Fatalf("mutation 4a (original e1dbebf4 place.tens rank/length shortcut) escaped gauntlet")
	}

	origTimePool := []gauntletMCItem{
		{Stem: "A ferry leaves at 1:35 p.m. and the ride lasts 45 minutes. What time does the ferry arrive?", Options: map[string]string{"A": "2:20 p.m.", "B": "1:80 p.m.", "C": "2:10 p.m.", "D": "2:30 p.m."}, Answer: "2:20 p.m."},
		{Stem: "Music practice starts at 4:40 p.m. and lasts 35 minutes. What time does practice end?", Options: map[string]string{"A": "5:15 p.m.", "B": "4:75 p.m.", "C": "5:05 p.m.", "D": "5:25 p.m."}, Answer: "5:15 p.m."},
		{Stem: "A trail walk starts at 9:50 a.m. and lasts 25 minutes. What time does the walk finish?", Options: map[string]string{"A": "10:15 a.m.", "B": "9:75 a.m.", "C": "10:05 a.m.", "D": "10:25 a.m."}, Answer: "10:15 a.m."},
		{Stem: "A puzzle club ends at 4:15 p.m. after lasting 35 minutes. What time did the club start?", Options: map[string]string{"A": "3:40 p.m.", "B": "3:80 p.m.", "C": "4:50 p.m.", "D": "3:50 p.m."}, Answer: "3:40 p.m."},
		{Stem: "A painting class finishes at 7:10 p.m. after lasting 40 minutes. What time did the class start?", Options: map[string]string{"A": "6:30 p.m.", "B": "6:70 p.m.", "C": "7:50 p.m.", "D": "6:40 p.m."}, Answer: "6:30 p.m."},
		{Stem: "A boat race ends at 10:20 a.m. after lasting 45 minutes. What time did the race start?", Options: map[string]string{"A": "9:35 a.m.", "B": "9:75 a.m.", "C": "11:05 a.m.", "D": "9:45 a.m."}, Answer: "9:35 a.m."},
	}
	if err := gauntletCheckPoolShortcuts("orig-time.elapsed", origTimePool); err == nil {
		t.Fatalf("mutation 4b (original e1dbebf4 time.elapsed valid-rank shortcut) escaped gauntlet")
	}

	origMoneyPool := []gauntletMCItem{
		{Stem: `A notebook costs \$2.35 and a pen costs \$1.40. Paid with a \$5.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$1.25`, "B": `\$2.25`, "C": `\$1.35`, "D": `\$3.75`}, Answer: `\$1.25`},
		{Stem: `A compass costs \$6.45. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$3.55`, "B": `\$2.55`, "C": `\$3.65`, "D": `\$3.45`}, Answer: `\$3.55`},
		{Stem: `A lantern bulb costs \$3.80 and a battery costs \$2.50. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$3.70`, "B": `\$4.70`, "C": `\$6.30`, "D": `\$6.20`}, Answer: `\$3.70`},
		{Stem: `A sketchbook costs \$7.28. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$2.72`, "B": `\$1.72`, "C": `\$2.82`, "D": `\$2.62`}, Answer: `\$2.72`},
		{Stem: `A map costs \$4.60 and a pouch costs \$3.15. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$2.25`, "B": `\$3.25`, "C": `\$7.75`, "D": `\$5.40`}, Answer: `\$2.25`},
		{Stem: `A brass whistle costs \$14.35. Paid with a \$20.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$5.65`, "B": `\$4.65`, "C": `\$5.75`, "D": `\$5.55`}, Answer: `\$5.65`},
	}
	if err := gauntletCheckPoolShortcuts("orig-money.change", origMoneyPool); err == nil {
		t.Fatalf("mutation 4c (original e1dbebf4 money.change rank shortcut) escaped gauntlet")
	}

	// Mutation 4d-4f: Exact three 961a2ea6 choice-only shortcut pools MUST fail.
	revTimePool := []gauntletMCItem{
		{Stem: "A ferry leaves at 1:35 p.m. and the ride lasts 45 minutes. What time does the ferry arrive?", Options: map[string]string{"A": "2:20 p.m.", "B": "1:80 p.m.", "C": "2:30 p.m.", "D": "2:45 p.m."}, Answer: "2:20 p.m."},
		{Stem: "Music practice starts at 4:40 p.m. and lasts 35 minutes. What time does practice end?", Options: map[string]string{"A": "5:15 p.m.", "B": "4:75 p.m.", "C": "5:05 p.m.", "D": "5:25 p.m."}, Answer: "5:15 p.m."},
		{Stem: "A trail walk starts at 9:50 a.m. and lasts 25 minutes. What time does the walk finish?", Options: map[string]string{"A": "10:15 a.m.", "B": "9:75 a.m.", "C": "9:25 a.m.", "D": "10:05 a.m."}, Answer: "10:15 a.m."},
		{Stem: "A puzzle club ends at 4:15 p.m. after lasting 35 minutes. What time did the club start?", Options: map[string]string{"A": "3:40 p.m.", "B": "3:80 p.m.", "C": "4:50 p.m.", "D": "3:50 p.m."}, Answer: "3:40 p.m."},
		{Stem: "A painting class finishes at 7:10 p.m. after lasting 40 minutes. What time did the class start?", Options: map[string]string{"A": "6:30 p.m.", "B": "6:70 p.m.", "C": "6:20 p.m.", "D": "6:40 p.m."}, Answer: "6:30 p.m."},
		{Stem: "A boat race ends at 10:20 a.m. after lasting 45 minutes. What time did the race start?", Options: map[string]string{"A": "9:35 a.m.", "B": "9:75 a.m.", "C": "8:35 a.m.", "D": "9:25 a.m."}, Answer: "9:35 a.m."},
	}
	if err := gauntletCheckPoolShortcuts("961a2ea6-time.elapsed", revTimePool); err == nil {
		t.Fatalf("mutation 4d (961a2ea6 impossible-clock ±40 shortcut) escaped gauntlet")
	}

	revMoneyPool := []gauntletMCItem{
		{Stem: `A notebook costs \$2.35 and a pen costs \$1.40. Paid with a \$5.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$1.25`, "B": `\$0.25`, "C": `\$2.25`, "D": `\$3.75`}, Answer: `\$1.25`},
		{Stem: `A compass costs \$6.45. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$3.55`, "B": `\$0.55`, "C": `\$2.55`, "D": `\$3.45`}, Answer: `\$3.55`},
		{Stem: `A lantern bulb costs \$3.80 and a battery costs \$2.50. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$3.70`, "B": `\$2.70`, "C": `\$3.60`, "D": `\$6.30`}, Answer: `\$3.70`},
		{Stem: `A sketchbook costs \$7.28. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$2.72`, "B": `\$2.62`, "C": `\$2.82`, "D": `\$3.72`}, Answer: `\$2.72`},
		{Stem: `A map costs \$4.60 and a pouch costs \$3.15. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$2.25`, "B": `\$3.25`, "C": `\$5.40`, "D": `\$7.75`}, Answer: `\$2.25`},
		{Stem: `A brass whistle costs \$14.35. Paid with a \$20.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$5.65`, "B": `\$4.65`, "C": `\$5.55`, "D": `\$6.65`}, Answer: `\$5.65`},
	}
	if err := gauntletCheckPoolShortcuts("961a2ea6-money.change", revMoneyPool); err == nil {
		t.Fatalf("mutation 4e (961a2ea6 currency modal-cents/dollars shortcut) escaped gauntlet")
	}

	revEvenOddPool := []gauntletMCItem{
		{Stem: "Without adding all the digits, is the sum 13 + 25 even or odd?", Options: map[string]string{"A": "Even, because the two leftovers pair up", "B": "Even, because every sum of two two-digit numbers is always even", "C": "Odd, because adding two odd numbers always stays odd", "D": "Odd, because both ones digits are odd"}, Answer: "Even, because the two leftovers pair up"},
		{Stem: "Without adding all the digits, is the sum 14 + 26 even or odd?", Options: map[string]string{"A": "Even, because both split into pairs with 0 left over", "B": "Even, because every sum of two two-digit numbers is always even", "C": "Odd, because two even numbers combine into an odd number", "D": "Odd, because adding two even numbers creates one leftover single"}, Answer: "Even, because both split into pairs with 0 left over"},
		{Stem: "Without adding all the digits, is the sum 14 + 25 even or odd?", Options: map[string]string{"A": "Odd, because one leftover has no partner", "B": "Odd, because every sum of two two-digit numbers is odd", "C": "Even, because an even number always turns any sum even", "D": "Even, because pairing the two addends always leaves 0 left over"}, Answer: "Odd, because one leftover has no partner"},
	}
	if err := gauntletCheckPoolShortcuts("961a2ea6-even_odd", revEvenOddPool); err == nil {
		t.Fatalf("mutation 4f (961a2ea6 unique parity-vocabulary cue shortcut) escaped gauntlet")
	}

	// Mutation 4g: Exact 2f87e95e two-item money subtotal-as-largest pool MUST fail.
	subLeakMoneyPool := []gauntletMCItem{
		{Stem: `A notebook costs \$2.35 and a pen costs \$1.40. Paid with a \$5.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$1.25`, "B": `\$0.25`, "C": `\$2.65`, "D": `\$3.75`}, Answer: `\$1.25`},
		{Stem: `A lantern bulb costs \$3.80 and a battery costs \$2.50. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$3.70`, "B": `\$4.30`, "C": `\$4.70`, "D": `\$6.30`}, Answer: `\$3.70`},
		{Stem: `A map costs \$4.60 and a pouch costs \$3.15. Paid with a \$10.00 bill, how much change should be returned?`, Options: map[string]string{"A": `\$2.25`, "B": `\$0.25`, "C": `\$1.25`, "D": `\$7.75`}, Answer: `\$2.25`},
	}
	if err := gauntletCheckPoolShortcuts("2f87e95e-money-subtotal", subLeakMoneyPool); err == nil {
		t.Fatalf("mutation 4g (2f87e95e two-item money bill-minus-largest subtotal leak) escaped gauntlet")
	}

	// Mutation 4h: Exact 7d912baa even_odd input-only parity classifier pool MUST fail.
	inputOnlyParityPool := []gauntletMCItem{
		{
			Stem: "Without adding all the digits, is the sum 13 + 15 even or odd?",
			Options: map[string]string{
				"A": "Even, because both addends are odd and their two leftovers form a pair",
				"B": "Even, because both addends are even and already split cleanly into pairs",
				"C": "Odd, because one addend is even and one is odd, leaving 1 with no partner",
				"D": "Odd, because adding two even addends or two odd addends always leaves 1 unpaired",
			},
			Answer: "Even, because both addends are odd and their two leftovers form a pair",
		},
		{
			Stem: "Without adding all the digits, is the sum 14 + 16 even or odd?",
			Options: map[string]string{
				"A": "Even, because both addends are odd and their two leftovers form a pair",
				"B": "Even, because both addends are even and already split cleanly into pairs",
				"C": "Odd, because one addend is even and one is odd, leaving 1 with no partner",
				"D": "Odd, because adding two even addends or two odd addends always leaves 1 unpaired",
			},
			Answer: "Even, because both addends are even and already split cleanly into pairs",
		},
		{
			Stem: "Without adding all the digits, is the sum 14 + 15 even or odd?",
			Options: map[string]string{
				"A": "Even, because both addends are odd and their two leftovers form a pair",
				"B": "Even, because both addends are even and already split cleanly into pairs",
				"C": "Odd, because one addend is even and one is odd, leaving 1 with no partner",
				"D": "Odd, because adding two even addends or two odd addends always leaves 1 unpaired",
			},
			Answer: "Odd, because one addend is even and one is odd, leaving 1 with no partner",
		},
	}
	if err := gauntletCheckPoolShortcuts("7d912baa-even_odd-input-only", inputOnlyParityPool); err == nil {
		t.Fatalf("mutation 4h (7d912baa input-only parity classifier bypass) escaped gauntlet")
	}

	// Mutation 8: Distribution & starting-difficulty collapse (reproduces f64a938c
	// frac.sub.same 88% zeros, frac.basics.equivalent 2-question collapse and
	// arith.div.remainder 64% remainder-1 spikes).
	healthyAns := make([]string, 200)
	for i := range healthyAns {
		healthyAns[i] = fmt.Sprintf("%d/8", (i%7)+1)
	}
	if err := gauntletCheckDistribution("control", healthyAns, 40, 15, 22, 25, 30); err != nil {
		t.Fatalf("mutation 8 control failed: %v", err)
	}
	zeroSpike := make([]string, 200)
	for i := range zeroSpike {
		if i < 176 {
			zeroSpike[i] = "0"
		} else {
			zeroSpike[i] = "1/4"
		}
	}
	if err := gauntletCheckDistribution("f64a938c-frac.sub.same", zeroSpike, 40, 15, 22, 25, 30); err == nil {
		t.Fatalf("mutation 8a (88%% zero spike) escaped distribution gate")
	}
	collapsedPool := make([]string, 200)
	for i := range collapsedPool {
		if i%2 == 0 {
			collapsedPool[i] = "2/4"
		} else {
			collapsedPool[i] = "2/6"
		}
	}
	if err := gauntletCheckDistribution("f64a938c-frac.basics.equivalent", collapsedPool, 2, 15, 22, 25, 30); err == nil {
		t.Fatalf("mutation 8b (2-question collapse at d=0) escaped distribution gate")
	}
	oneSpike := make([]string, 200)
	for i := range oneSpike {
		if i < 128 {
			oneSpike[i] = "1"
		} else {
			oneSpike[i] = strconv.Itoa(2 + i%3)
		}
	}
	if err := gauntletCheckDistribution("f64a938c-arith.div.remainder", oneSpike, 48, 15, 22, 35, 45); err == nil {
		t.Fatalf("mutation 8c (64%% remainder-1 spike) escaped distribution gate")
	}

	// Mutation 5: Copier bypass (accepting unchanged 8/7 or unevaluated 5 + 3 * 4).
	brokenGrader := func(expected, submitted string) grader.Result {
		return grader.Result{Correct: true, Score: 1}
	}
	if err := gauntletCheckCopier(brokenGrader, "1 1/7", "8/7"); err == nil {
		t.Fatalf("mutation 5a (fraction copier bypass) escaped gauntlet")
	}
	extracted := gauntletExtractCopierInput("arith.order_ops.basic", "Evaluate: 5 + 3 x 4 (enter a number)")
	if extracted != "5 + 3 * 4" {
		t.Fatalf("mutation 5b copier extractor drifted: got %q", extracted)
	}
	if err := gauntletCheckCopier(brokenGrader, "17", extracted); err == nil {
		t.Fatalf("mutation 5b (unevaluated expression copier) escaped gauntlet")
	}

	// Mutation 6: Pattern Hunter prefix imbalance, 1-vs-3 leading word & letter bias.
	imbalanced := map[string]string{
		"A": "Even, because both factors are even",
		"B": "Odd, because one factor is odd",
		"C": "Odd, because all products are odd",
		"D": "Odd, because multiplying makes odd",
	}
	if err := gauntletCheckPrefixBalance(imbalanced, "Even, because both factors are even"); err == nil {
		t.Fatalf("mutation 6a (prefix imbalance) escaped gauntlet")
	}
	if err := gauntletCheckPrefixBalance(map[string]string{
		"A": "Yes, because opposite sides are parallel",
		"B": "No, only right angles are parallel",
		"C": "No, only one pair is parallel",
		"D": "Only if tilted at 45 degrees",
	}, "Yes, because opposite sides are parallel"); err == nil {
		t.Fatalf("mutation 6b (1-Yes/2-No/1-Other leak) escaped gauntlet")
	}
	if err := gauntletCheckPrefixBalance(map[string]string{
		"A": "Multiply 6 x 4 = 24, then add 9",
		"B": "Add 4 + 9 = 13, then multiply by 6",
		"C": "Add 6 + 9 = 15, then multiply by 4",
		"D": "Add 6 + 4 + 9 to get 19",
	}, "Multiply 6 x 4 = 24, then add 9"); err == nil {
		t.Fatalf("mutation 6c (1-vs-3 leading-word split) escaped gauntlet")
	}
	if err := gauntletCheckLetterBalance(map[string]int{"A": 40}, 40, 4); err == nil {
		t.Fatalf("mutation 6d (letter bias) escaped gauntlet")
	}

	// Mutation 7: Reversed-pair cross-section overlap & MC off-by-one misfire.
	if err := gauntletCheckNoOverlap([][2]int{{14, 5}, {16, 25}}, [][2]int{{5, 14}, {22, 5}}); err == nil {
		t.Fatalf("mutation 7a (reversed-pair overlap) escaped gauntlet")
	}
	if err := gauntletCheckConfusedMC(grader.Result{
		Correct:   false,
		Diagnosis: "You are exactly one away, so a count or a boundary is off by one.",
	}, "Check factors."); err == nil {
		t.Fatalf("mutation 7b (MC off-by-one misfire) escaped gauntlet")
	}
}

// TestGrade4NightfallGauntlet exercises the automated Nightfall Gauntlet across
// all 62 Grade 4 reviewed topics and all 109 lesson sections:
//   - Per-section checks: independent math verification (where directly parsed
//     from prompt), grader plumbing, zero boilerplate/gendered pronouns, Copier
//     bypass, MC unique-option integrity, prefix balance, letter balance,
//     pool-level rank/time/prose-length shortcuts and Confused Learner MC misses.
//   - Per-topic cross-section checks: Memorizer operand/number disjointness.
func TestGrade4NightfallGauntlet(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// Exact 1-to-1 section map matching internal/server/grade4_lessons.go (66 topics, 120 sections).
	targets := []struct {
		id              string
		kps             []int
		requireIndepKPs map[int]bool
	}{
		// Batch 1 & 2 core routes
		{"arith.add.single", []int{1}, nil},
		{"arith.add.double", []int{1}, nil},
		{"arith.add.carry", []int{1}, nil},
		{"arith.add.triple", []int{1}, nil},
		{"arith.add.four_digit", []int{1, 2, 3, 4}, map[int]bool{4: true}},
		{"arith.mult.concept", []int{1}, nil},
		{"arith.mult.2_5_10", []int{1}, nil},
		{"arith.mult.tables", []int{1}, nil},
		{"arith.sub.borrow", []int{1}, nil},
		{"arith.sub.zeros", []int{1, 2, 3}, map[int]bool{3: true}},
		{"arith.div.concept", []int{1, 2}, nil},
		{"arith.div.basic", []int{1}, nil},
		{"arith.div.remainder", []int{1}, nil},
		{"arith.div.interpret_remainder", []int{1, 2}, nil},
		{"arith.div.partial_quotients", []int{1, 2, 3}, nil},
		{"arith.div.long", []int{1, 2, 3, 4}, map[int]bool{1: true, 2: true, 3: true, 4: true}},
		{"arith.place.hundreds", []int{1}, nil},
		{"arith.place.thousands", []int{1, 2}, map[int]bool{2: true}},
		{"arith.place.millions", []int{1, 2, 3}, nil},
		{"arith.round.hundreds", []int{1}, map[int]bool{1: true}},
		{"arith.round.thousands", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"arith.ops.near_doubles", []int{1, 2}, nil},
		{"arith.ops.compensation", []int{1, 2, 3}, nil},
		// Batch 3 fractions & decimals
		{"frac.basics.concept", []int{1}, nil},
		{"frac.basics.parts", []int{1}, nil},
		{"frac.basics.number_line", []int{1}, nil},
		{"frac.basics.equivalent", []int{1}, nil},
		{"frac.ops.benchmark", []int{1}, nil},
		{"frac.ops.compare", []int{1, 2}, nil},
		{"frac.add.same", []int{1, 2, 3}, nil},
		{"frac.sub.same", []int{1, 2}, nil},
		{"frac.mixed.convert", []int{1, 2}, nil},
		{"frac.mixed.add", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"frac.mixed.sub", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"frac.mult.whole", []int{1, 2, 3}, nil},
		{"arith.dec.intro", []int{1, 2}, nil},
		{"arith.dec.compare", []int{1, 2, 3}, nil},
		// Batch 4 geometry
		{"geo.basic.points_lines", []int{1, 2}, nil},
		{"geo.basic.angles", []int{1, 2, 3}, nil},
		{"geo.basic.angle_measure", []int{1, 2, 3}, nil},
		{"geo.quad.types", []int{1, 2}, nil},
		{"geo.triangle.types", []int{1}, nil},
		{"geo.quad.perimeter", []int{1}, nil},
		{"geo.quad.area", []int{1, 2}, nil},
		{"geo.transform.symmetry", []int{1, 2}, nil},
		// Batch 5 Clockwork Gardens
		{"arith.factor.even_odd", []int{1, 2, 3}, map[int]bool{1: true, 2: true, 3: true}},
		{"arith.factor.find", []int{1, 2}, nil},
		{"arith.factor.multiple", []int{1, 2}, nil},
		{"arith.factor.prime", []int{1, 2}, map[int]bool{1: true}},
		{"arith.factor.composite", []int{1, 2}, map[int]bool{1: true}},
		{"arith.factor.divisibility", []int{1, 2, 3}, map[int]bool{1: true, 3: true}},
		{"arith.mult.triple", []int{1, 2, 3}, map[int]bool{1: true, 2: true, 3: true}},
		{"arith.mult.area_model", []int{1, 2}, nil},
		{"arith.mult.two_by_two", []int{1, 2, 3}, nil},
		{"arith.ops.doubling_halving", []int{1, 2, 3}, nil},
		{"arith.ops.fact_families", []int{1, 2}, nil},
		// Batch 6 Counting House & Surveyor's Trail Finale (100% independent math on all 17 directly solvable Batch 6 KPs)
		{"arith.place.tens", []int{1, 2}, map[int]bool{1: true}},
		{"arith.place.expanded", []int{1, 2, 3}, map[int]bool{1: true, 2: true, 3: true}},
		{"arith.compare.whole", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"arith.estimate.sum", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"arith.add.missing_addend", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"arith.ops.making_ten", []int{1, 2, 3}, map[int]bool{1: true, 2: true, 3: true}},
		{"arith.sub.double", []int{1, 2}, map[int]bool{1: true, 2: true}},
		{"arith.order_ops.basic", []int{1, 2}, map[int]bool{1: true}},
		{"arith.time.elapsed", []int{1, 2}, map[int]bool{1: true}},
		{"arith.money.change", []int{1, 2}, map[int]bool{1: true}},
		// Stage 3 Atlas Slice 1: Operations & Algebraic Thinking (4.OA.1-3, 4.OA.5)
		{"arith.word.comparison", []int{1, 2, 3}, nil},
		{"arith.word.multi_step", []int{1, 2, 3, 4}, nil},
		{"prealg.func.rule", []int{1, 2, 3}, nil},
		// Stage 3 Atlas Slice 2: Tenths+Hundredths, Measurement Conversions & Fractional Line Plots (4.NF.5, 4.MD.1-2, 4.MD.4)
		{"arith.dec.add", []int{1, 2, 3}, nil},
		{"prealg.measure.convert", []int{1, 2, 3, 4}, map[int]bool{4: true}},
		{"stat.data.line_plot", []int{1, 2, 3, 4}, nil},
	}

	const seedsPerKP = 96
	totalSections := 0
	for _, tc := range targets {
		totalSections += len(tc.kps)
		t.Run(tc.id, func(t *testing.T) {
			for _, kp := range tc.kps {
				mcLetterCounts := map[string]int{}
				mcTotal := 0
				mcOptCount := 4
				mcByStem := map[string]gauntletMCItem{}
				indepChecked := 0

				for i := 0; i < seedsPerKP; i++ {
					p, err := reg.GenerateContext(tc.id, generator.GeneratorContext{
						Seed:      int64(90000 + kp*100 + i),
						KPOrdinal: kp,
					})
					if err != nil {
						t.Fatalf("KP %d generate: %v", kp, err)
					}
					if strings.TrimSpace(p.Question) == "" || strings.TrimSpace(p.Answer) == "" {
						t.Fatalf("KP %d empty question/answer: %+v", kp, p)
					}
					lowAll := strings.ToLower(p.Question + " " + p.Explanation)
					if strings.Contains(lowAll, "generated instance") || strings.Contains(lowAll, "fraction or a sine") {
						t.Fatalf("KP %d boilerplate leaked: q=%q exp=%q", kp, p.Question, p.Explanation)
					}
					if err := gauntletCheckGenderNeutral(p.Question, p.Explanation); err != nil {
						t.Fatalf("KP %d %v: q=%q exp=%q", kp, err, p.Question, p.Explanation)
					}

					// Independent math verification directly from p.Question (never reading p.Answer or p.Facts).
					checked, err := gauntletCheckIndependentMath(eng, tc.id, p)
					if err != nil {
						t.Fatalf("KP %d %v", kp, err)
					}
					if checked {
						indepChecked++
					}

					// Grader plumbing check: registered answer key passes through engine grader.
					if plumbingRes := eng.GradeAnswerForQuestion(tc.id, p.Question, p.Answer, p.Answer); !plumbingRes.Correct {
						t.Fatalf("KP %d grader plumbing rejected key: q=%q ans=%q res=%+v", kp, p.Question, p.Answer, plumbingRes)
					}

					// Gate C (Copier): unchanged source expression must fail on transformation concepts.
					if copied := gauntletExtractCopierInput(tc.id, p.Question); copied != "" {
						err := gauntletCheckCopier(func(exp, sub string) grader.Result {
							return eng.GradeAnswerForQuestion(tc.id, p.Question, exp, sub)
						}, p.Answer, copied)
						if err != nil {
							t.Fatalf("KP %d %v (q=%q)", kp, err, p.Question)
						}
					}

					// Gate C (Pattern Hunter) + Gate D (Confused Learner) on MC items.
					if gauntletChoiceRe.MatchString(p.Question) {
						opts := generator.ChoiceOptions(p.Question)
						rightLetter, wrongLetters, err := gauntletCheckMCIntegrity(opts, p.Answer)
						if err != nil {
							t.Fatalf("KP %d %v (q=%q)", kp, err, p.Question)
						}
						if err := gauntletCheckPrefixBalance(opts, p.Answer); err != nil {
							t.Fatalf("KP %d %v (q=%q)", kp, err, p.Question)
						}
						mcLetterCounts[rightLetter]++
						mcTotal++
						mcOptCount = len(opts)
						stem := strings.SplitN(p.Question, "\n\nA)", 2)[0]
						if _, exists := mcByStem[stem]; !exists {
							mcByStem[stem] = gauntletMCItem{Stem: stem, Options: opts, Answer: p.Answer}
						}
						for _, wl := range wrongLetters {
							wrongRes := eng.GradeAnswerForQuestion(tc.id, p.Question, p.Answer, wl)
							if err := gauntletCheckConfusedMC(wrongRes, p.Explanation); err != nil {
								t.Fatalf("KP %d %v (q=%q wrong=%s)", kp, err, p.Question, wl)
							}
						}
					}
				}

				if tc.requireIndepKPs[kp] && indepChecked < seedsPerKP {
					t.Fatalf("KP %d required independent math verification on all %d seeds, checked only %d", kp, seedsPerKP, indepChecked)
				}
				if err := gauntletCheckLetterBalance(mcLetterCounts, mcTotal, mcOptCount); err != nil {
					t.Fatalf("KP %d %v", kp, err)
				}
				if len(mcByStem) >= 2 {
					pool := make([]gauntletMCItem, 0, len(mcByStem))
					for _, it := range mcByStem {
						pool = append(pool, it)
					}
					if err := gauntletCheckPoolShortcuts(fmt.Sprintf("%s KP %d", tc.id, kp), pool); err != nil {
						t.Fatalf("%v", err)
					}
				}
			}
		})
	}
	if len(targets) != 72 || totalSections != 154 {
		t.Fatalf("expected 72 topics and 154 sections, got %d topics and %d sections", len(targets), totalSections)
	}

	// Per-topic cross-section Memorizer checks: operand/number disjointness across KPs.
	var dhKP2Pairs, dhKP3Pairs [][2]int
	for i := 0; i < 40; i++ {
		p2, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(95000 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		b2, _ := strconv.Atoi(p2.Facts["b"])
		dhKP2Pairs = append(dhKP2Pairs, [2]int{a2, b2})

		p3, err := reg.GenerateContext("arith.ops.doubling_halving", generator.GeneratorContext{Seed: int64(95100 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		a3, _ := strconv.Atoi(p3.Facts["a"])
		b3, _ := strconv.Atoi(p3.Facts["b"])
		dhKP3Pairs = append(dhKP3Pairs, [2]int{a3, b3})
	}
	dhWorkedAndA := [][2]int{{12, 25}, {16, 25}, {14, 5}, {18, 15}, {24, 25}, {28, 5}, {16, 35}}
	if err := gauntletCheckNoOverlap(dhWorkedAndA, dhKP2Pairs); err != nil {
		t.Fatalf("doubling_halving KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap(dhWorkedAndA, dhKP3Pairs); err != nil {
		t.Fatalf("doubling_halving KP 1/3: %v", err)
	}
	if err := gauntletCheckNoOverlap(dhKP2Pairs, dhKP3Pairs); err != nil {
		t.Fatalf("doubling_halving KP 2/3: %v", err)
	}

	var mtKP1, mtKP2, mtKP3 [][2]int
	for i := 0; i < 40; i++ {
		p1, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(96000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		a1, _ := strconv.Atoi(p1.Facts["a"])
		mtKP1 = append(mtKP1, [2]int{a1, 0})
		p2, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(96100 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		a2, _ := strconv.Atoi(p2.Facts["a"])
		mtKP2 = append(mtKP2, [2]int{a2, 0})
		p3, err := reg.GenerateContext("arith.ops.making_ten", generator.GeneratorContext{Seed: int64(96200 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		a3, _ := strconv.Atoi(p3.Facts["a"])
		mtKP3 = append(mtKP3, [2]int{a3, 0})
	}
	if err := gauntletCheckNoOverlap(mtKP1, mtKP2); err != nil {
		t.Fatalf("making_ten KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap(mtKP1, mtKP3); err != nil {
		t.Fatalf("making_ten KP 1/3: %v", err)
	}
	if err := gauntletCheckNoOverlap(mtKP2, mtKP3); err != nil {
		t.Fatalf("making_ten KP 2/3: %v", err)
	}

	var ffKP1, ptKP1, peKP1, peKP2 [][2]int
	for i := 0; i < 60; i++ {
		pf, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{Seed: int64(97000 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		nf, _ := strconv.Atoi(pf.Facts["n"])
		ffKP1 = append(ffKP1, [2]int{nf, 0})

		pt, err := reg.GenerateContext("arith.place.tens", generator.GeneratorContext{Seed: int64(97100 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		nt, _ := strconv.Atoi(pt.Facts["n"])
		ptKP1 = append(ptKP1, [2]int{nt, 0})

		pe1, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: int64(97200 + i), KPOrdinal: 1})
		if err != nil {
			t.Fatal(err)
		}
		n1, _ := strconv.Atoi(pe1.Facts["n"])
		peKP1 = append(peKP1, [2]int{n1, 0})

		pe2, err := reg.GenerateContext("arith.place.expanded", generator.GeneratorContext{Seed: int64(97300 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		n2, _ := strconv.Atoi(pe2.Facts["n"])
		peKP2 = append(peKP2, [2]int{n2, 0})
	}
	if err := gauntletCheckNoOverlap([][2]int{{18, 0}, {20, 0}, {24, 0}, {36, 0}, {42, 0}, {45, 0}}, ffKP1); err != nil {
		t.Fatalf("factor.find KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap([][2]int{{29, 0}, {33, 0}, {36, 0}, {44, 0}, {47, 0}, {52, 0}, {58, 0}, {60, 0}, {63, 0}, {74, 0}, {92, 0}}, ptKP1); err != nil {
		t.Fatalf("place.tens KP 1/2: %v", err)
	}
	if err := gauntletCheckNoOverlap(peKP1, peKP2); err != nil {
		t.Fatalf("place.expanded KP 1/2: %v", err)
	}

	// Information-theoretic shared option-set invariance: hiding operands/prices
	// leaves one identical option set across all distinct answer keys.
	assertSharedOptionSet := func(conceptID string, kp, wantKeys int, filter func(string) bool) {
		t.Helper()
		optSets := map[string]bool{}
		answers := map[string]bool{}
		for i := 0; i < 60; i++ {
			p, err := reg.GenerateContext(conceptID, generator.GeneratorContext{Seed: int64(98000 + kp*100 + i), KPOrdinal: kp})
			if err != nil {
				t.Fatal(err)
			}
			if filter != nil && !filter(p.Question) {
				continue
			}
			opts := generator.ChoiceOptions(p.Question)
			vals := make([]string, 0, len(opts))
			for _, v := range opts {
				vals = append(vals, strings.TrimSpace(v))
			}
			sort.Strings(vals)
			optSets[strings.Join(vals, " || ")] = true
			answers[strings.TrimSpace(p.Answer)] = true
		}
		if len(optSets) != 1 || len(answers) != wantKeys {
			t.Fatalf("%s KP %d expected 1 shared option set across %d distinct keys, got %d option sets and %d keys", conceptID, kp, wantKeys, len(optSets), len(answers))
		}
	}
	assertSharedOptionSet("arith.factor.even_odd", 2, 2, nil)
	assertSharedOptionSet("arith.factor.even_odd", 3, 2, nil)
	// arith.money.change KP 2 now uses a parameterized single- and two-item
	// generator with rank-balanced dollar distractors (>150 distinct stems).
	{
		twoItemKeys := map[string]bool{}
		for i := 0; i < 80; i++ {
			p, err := reg.GenerateContext("arith.money.change", generator.GeneratorContext{Seed: int64(98300 + i), KPOrdinal: 2})
			if err != nil {
				t.Fatalf("arith.money.change kp2: %v", err)
			}
			if strings.Contains(strings.ToLower(p.Question), " and a ") {
				twoItemKeys[strings.TrimSpace(p.Answer)] = true
			}
		}
		if len(twoItemKeys) < 10 {
			t.Fatalf("arith.money.change KP 2 two-item pool expected >= 10 distinct answers, got %d", len(twoItemKeys))
		}
	}

	// Explicit operation-contrast check: identical odd+odd vs odd*odd operand
	// parities must require opposite predictions (Even vs Odd).
	sawSumOddOddEven, sawProdOddOddOdd := false, false
	for i := 0; i < 60; i++ {
		p2, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(98500 + i), KPOrdinal: 2})
		if err != nil {
			t.Fatal(err)
		}
		if m := gauntletEvenOddOpRe.FindStringSubmatch(p2.Question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			if a%2 != 0 && b%2 != 0 && p2.Answer == "Even" {
				sawSumOddOddEven = true
			}
		}
		p3, err := reg.GenerateContext("arith.factor.even_odd", generator.GeneratorContext{Seed: int64(98600 + i), KPOrdinal: 3})
		if err != nil {
			t.Fatal(err)
		}
		if m := gauntletEvenOddOpRe.FindStringSubmatch(p3.Question); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[3])
			if a%2 != 0 && b%2 != 0 && p3.Answer == "Odd" {
				sawProdOddOddOdd = true
			}
		}
	}
	if !sawSumOddOddEven || !sawProdOddOddOdd {
		t.Fatalf("even_odd must require opposite predictions for odd+odd (%v) vs odd*odd (%v)", sawSumOddOddEven, sawProdOddOddOdd)
	}
	_ = engine.Engine{} // keep explicit package check
}

// gauntletCheckDistribution rejects degenerate answer distributions (e.g., 88%
// zeros on fraction subtraction, 64% remainder-1 spikes or 2-question pools at
// starting difficulty d=0).
func gauntletCheckDistribution(name string, answers []string, uniqueQuestions, minUniqueQ int, maxZeroPct, maxOnePct, maxTopPct float64) error {
	if len(answers) == 0 {
		return fmt.Errorf("%s empty sample", name)
	}
	if uniqueQuestions < minUniqueQ {
		return fmt.Errorf("%s collapsed question variety: got %d unique questions (want >= %d)", name, uniqueQuestions, minUniqueQ)
	}
	counts := map[string]int{}
	topAns, topCnt := "", 0
	for _, a := range answers {
		k := strings.TrimSpace(a)
		counts[k]++
		if counts[k] > topCnt {
			topAns, topCnt = k, counts[k]
		}
	}
	n := float64(len(answers))
	zeroPct := float64(counts["0"]) * 100.0 / n
	onePct := float64(counts["1"]) * 100.0 / n
	topPct := float64(topCnt) * 100.0 / n
	if zeroPct > maxZeroPct {
		return fmt.Errorf("%s trivial zero spike: %.1f%% zeros (limit %.1f%%)", name, zeroPct, maxZeroPct)
	}
	if onePct > maxOnePct {
		return fmt.Errorf("%s trivial one spike: %.1f%% ones (limit %.1f%%)", name, onePct, maxOnePct)
	}
	if topPct > maxTopPct {
		return fmt.Errorf("%s skewed answer distribution: %q held %.1f%% (limit %.1f%%)", name, topAns, topPct, maxTopPct)
	}
	return nil
}

// TestGrade4DistributionIntegrity sweeps all repaired Grade 4 generators across
// Difficulty = 0.0, 0.3, 0.6 and 1.0 to enforce genuine variety, realistic
// difficulty scaling and zero trivial-answer spikes.
func TestGrade4DistributionIntegrity(t *testing.T) {
	_, reg := newGrade4TestEngine(t, true)
	t.Run("freshBenchmarkPool", func(t *testing.T) {
		// A fresh draw can miss rare stems in a narrow 400-item sample.
		// Also check the whole intended fraction pool and the actual math.
		pool := map[string]bool{}
		for _, d := range []int{3, 4, 5, 6, 8, 10, 12} {
			for n := 1; n < d; n++ {
				pool[fmt.Sprintf("%d/%d", n, d)] = false
			}
		}
		for _, example := range []string{"3/8", "4/8", "5/8", "3/5"} {
			delete(pool, example)
		}
		stems := map[string]bool{}
		var answers []string
		for i := 0; i < 2400; i++ {
			p, err := reg.GenerateContext("frac.ops.benchmark", generator.GeneratorContext{KPOrdinal: 1, Difficulty: 0.3})
			if err != nil {
				t.Fatal(err)
			}
			f := gauntletLatexFrac.FindStringSubmatch(p.Question)
			if len(f) != 3 {
				t.Fatalf("missing fraction in %q", p.Question)
			}
			key := f[1] + "/" + f[2]
			if _, ok := pool[key]; !ok {
				t.Fatalf("unexpected benchmark %s in %q", key, p.Question)
			}
			pool[key] = true
			n, _ := strconv.Atoi(f[1])
			d, _ := strconv.Atoi(f[2])
			want := "Equal to 1/2 (=)"
			if 2*n < d {
				want = "Less than 1/2 (<)"
			} else if 2*n > d {
				want = "Greater than 1/2 (>)"
			}
			if p.Answer != want {
				t.Fatalf("%q: got %q, want %q", p.Question, p.Answer, want)
			}
			stems[generator.QuestionStem(p.Question)] = true
			answers = append(answers, p.Answer)
		}
		for f, seen := range pool {
			if !seen {
				t.Errorf("missing benchmark fraction %s", f)
			}
		}
		if err := gauntletCheckDistribution("fresh benchmark", answers, len(stems), 100, 1, 42, 42); err != nil {
			t.Fatal(err)
		}
		t.Logf("fresh benchmark: %d fractions, %d stems in %d draws", len(pool), len(stems), len(answers))
	})
	// Honor the existing fixed seeds only for the non-parallel comparison
	// below. The fresh sample above and production use normal generation.
	t.Setenv("GODEBUG", os.Getenv("GODEBUG")+",randseednop=0")
	specs := []struct {
		id         string
		kp         int
		minUniqueQ int
		maxZeroPct float64
		maxOnePct  float64
		maxTopPct  float64
	}{
		{"frac.sub.same", 1, 20, 20, 15, 25},
		{"frac.sub.same", 2, 30, 5, 10, 25},
		{"frac.add.same", 1, 20, 5, 25, 30},
		{"frac.add.same", 2, 30, 5, 10, 25},
		{"frac.add.same", 3, 30, 5, 20, 25},
		{"frac.mult.whole", 1, 25, 5, 10, 25},
		{"frac.mult.whole", 2, 30, 5, 10, 20},
		{"frac.mult.whole", 3, 30, 5, 10, 20},
		{"frac.basics.equivalent", 1, 20, 5, 5, 25},
		{"frac.mixed.convert", 1, 30, 5, 5, 20},
		{"frac.mixed.convert", 2, 30, 5, 5, 20},
		{"frac.ops.benchmark", 1, 100, 1, 42, 42},
		{"arith.mult.tables", 1, 18, 5, 5, 25},
		{"arith.div.basic", 1, 18, 5, 5, 30},
		{"arith.mult.2_5_10", 1, 18, 5, 5, 25},
		{"arith.div.remainder", 1, 35, 5, 35, 35},
		{"arith.ops.making_ten", 2, 10, 5, 25, 32},
		{"arith.ops.making_ten", 3, 10, 5, 5, 32},
		{"arith.mult.triple", 1, 150, 1, 1, 5},
		{"arith.mult.triple", 2, 150, 1, 1, 5},
		{"arith.mult.triple", 3, 150, 1, 1, 5},
		{"arith.div.long", 1, 120, 1, 1, 8},
		{"arith.div.long", 2, 140, 1, 1, 8},
		{"arith.div.long", 3, 140, 1, 1, 8},
		{"arith.div.long", 4, 140, 1, 1, 8},
		{"frac.mixed.add", 1, 80, 1, 1, 12},
		{"frac.mixed.add", 2, 80, 1, 1, 12},
		{"frac.mixed.sub", 1, 80, 1, 1, 12},
		{"frac.mixed.sub", 2, 80, 1, 1, 12},
		{"arith.word.comparison", 1, 100, 1, 1, 15},
		{"arith.word.comparison", 2, 100, 1, 1, 20},
		{"arith.word.comparison", 3, 120, 1, 1, 12},
		{"arith.word.multi_step", 1, 120, 1, 1, 10},
		{"arith.word.multi_step", 2, 100, 1, 1, 25},
		{"arith.word.multi_step", 3, 120, 1, 1, 15},
		{"prealg.func.rule", 1, 120, 1, 1, 12},
		{"prealg.func.rule", 2, 60, 1, 1, 20},
		{"prealg.func.rule", 3, 120, 12, 12, 22},
	}
	diffs := []float64{0.0, 0.3, 0.6, 1.0}
	const N = 400
	for _, sp := range specs {
		t.Run(fmt.Sprintf("%s/kp%d", sp.id, sp.kp), func(t *testing.T) {
			for _, d := range diffs {
				ans := make([]string, 0, N)
				qSet := map[string]bool{}
				for i := 0; i < N; i++ {
					ctx := generator.GeneratorContext{
						Seed:       int64(810000 + sp.kp*10000 + int(d*100)*1000 + i),
						KPOrdinal:  sp.kp,
						Difficulty: d,
					}
					p, err := reg.GenerateContext(sp.id, ctx)
					if i == 0 && err == nil {
						q, err := reg.GenerateContext(sp.id, ctx)
						if err != nil || q.Question != p.Question || q.Answer != p.Answer {
							t.Fatalf("d=%.1f seed %d did not replay: %q vs %q (%v)", d, ctx.Seed, p.Question, q.Question, err)
						}
					}
					if err != nil {
						t.Fatalf("d=%.1f generate: %v", d, err)
					}
					ans = append(ans, p.Answer)
					qSet[generator.QuestionStem(p.Question)] = true
				}
				if err := gauntletCheckDistribution(
					fmt.Sprintf("%s kp=%d d=%.1f", sp.id, sp.kp, d),
					ans, len(qSet), sp.minUniqueQ, sp.maxZeroPct, sp.maxOnePct, sp.maxTopPct,
				); err != nil {
					t.Fatalf("%v", err)
				}
			}
		})
	}
}

// TestGrade4MCShortcutIntegrity audits EVERY multiple-choice section across all
// approved Grade 4 concepts against blind question-ignoring shortcuts (longest
// option, shortest option, highest shared-word overlap and smallest/largest
// numeric option) so answer-choice giveaways cannot regress anywhere in the
// course.
func TestGrade4MCShortcutIntegrity(t *testing.T) {
	t.Run("prefix_control_counts_all_four_options", func(t *testing.T) {
		// Two short labels and two longer ones with distinct leading
		// words do not constitute a one-versus-three shortcut.
		lines := map[string]string{
			"A": "Intersecting, not perpendicular", "B": "Not enough information",
			"C": "Parallel", "D": "Perpendicular",
		}
		for _, answer := range lines {
			if err := gauntletCheckPrefixBalance(lines, answer); err != nil {
				t.Errorf("four different openings for %q: %v", answer, err)
			}
		}
		// A genuine odd one out can have a short label too.
		mutant := map[string]string{"A": "Multiply", "B": "Add five", "C": "Add six", "D": "Add seven"}
		if gauntletCheckPrefixBalance(mutant, "Multiply") == nil {
			t.Error("one Multiply against three Add choices escaped")
		}
	})
	eng, reg := newGrade4TestEngine(t, true)
	dag := eng.GetDAG()
	tokenize := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, f := range strings.Fields(strings.ToLower(s)) {
			w := strings.Trim(f, ".,?!:;()[]\"'$\\")
			if len(w) > 0 {
				out[w] = true
			}
		}
		return out
	}
	parsePureNum := func(s string) (float64, bool) {
		clean := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, ",", ""), `\$`, ""))
		clean = strings.TrimPrefix(clean, "$")
		v, err := strconv.ParseFloat(clean, 64)
		return v, err == nil
	}

	numBucketRe := regexp.MustCompile(`\d+`)
	exprOptRe := regexp.MustCompile(`^[\d\s+\-x×÷*/()]+$`)
	structSig := func(s string) string {
		// Replace each integer with its digit-width bucket (D1, D2, D3...) so
		// structural shape cues (e.g. expression forms or reversed digit-width
		// comparisons) are visible independent of specific numbers.
		return numBucketRe.ReplaceAllStringFunc(strings.ToLower(strings.TrimSpace(s)), func(tok string) string {
			return fmt.Sprintf("D%d", len(tok))
		})
	}
	stripDigits := func(s string) string {
		return numBucketRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "#")
	}
	const draws = 400
	letters := [4]string{"A", "B", "C", "D"}
	var failures []string
	for _, c := range dag.Order() {
		if !concepts.IsGrade4Approved(c.ID) {
			continue
		}
		for kp := 0; kp <= 4; kp++ {
			mcCount := 0
			longHit, shortHit, overlapHit := 0, 0, 0
			numMC, minNumHit, maxNumHit := 0, 0, 0
			posIntCount, posIntHit := 0, 0
			pairGridCount, pairMinMinHit, pairMaxMaxHit := 0, 0, 0
			type sigStat struct {
				total int
				hits  map[string]int
			}
			sigFamilies := map[string]*sigStat{}
			stems := map[string]bool{}
			// Keep drawing past 400 (up to 1600) for mixed-mode sections whose 4-option
			// MC, numeric MC or pair-grid sub-sample is non-empty yet under 120, so the
			// strict 42%/45%/55% shortcut thresholds have high statistical power without
			// small-n binomial false alarms on unbiased 25% generators.
			for i := 0; i < draws || (i < 1600 && ((mcCount > 0 && mcCount < 120) || (numMC > 0 && numMC < 120) || (pairGridCount > 0 && pairGridCount < 120))); i++ {
				p, err := reg.GenerateContext(c.ID, generator.GeneratorContext{
					Seed:       int64(920000 + kp*5000 + i),
					KPOrdinal:  kp,
					Difficulty: 0.5,
					Grade4:     true,
				})
				if err != nil {
					continue
				}
				optMap := generator.ChoiceOptions(p.Question)
				if len(optMap) != 4 {
					continue
				}
				var texts [4]string
				okAll := true
				for idx, ltr := range letters {
					txt, ok := optMap[ltr]
					if !ok {
						okAll = false
						break
					}
					texts[idx] = strings.TrimSpace(txt)
				}
				if !okAll {
					continue
				}
				mcCount++
				stems[generator.QuestionStem(p.Question)] = true
				correctIdx := -1
				want := strings.TrimSpace(p.Answer)
				for idx, ltr := range letters {
					if strings.EqualFold(texts[idx], want) || strings.EqualFold(ltr, want) {
						correctIdx = idx
						break
					}
				}
				if correctIdx < 0 {
					t.Errorf("%s KP %d: answer %q did not match any MC choice in %q", c.ID, kp, p.Answer, p.Question)
					continue
				}
				// Longest / shortest (skip if all 4 tie).
				bestL, bestS := 0, 0
				minLen, maxLen := len(texts[0]), len(texts[0])
				for idx := 1; idx < 4; idx++ {
					l := len(texts[idx])
					if l > maxLen {
						maxLen = l
						bestL = idx
					}
					if l < minLen {
						minLen = l
						bestS = idx
					}
				}
				if maxLen > minLen {
					if bestL == correctIdx {
						longHit++
					}
					if bestS == correctIdx {
						shortHit++
					}
				}
				// Shared-word overlap with the other 3 options.
				toks := make([]map[string]bool, 4)
				for idx := 0; idx < 4; idx++ {
					toks[idx] = tokenize(texts[idx])
				}
				bestOv, maxOv, minOv := 0, -1, 1<<30
				for idx := 0; idx < 4; idx++ {
					score := 0
					for w := range toks[idx] {
						for j := 0; j < 4; j++ {
							if j != idx && toks[j][w] {
								score++
							}
						}
					}
					if score > maxOv {
						maxOv = score
						bestOv = idx
					}
					if score < minOv {
						minOv = score
					}
				}
				if maxOv > minOv && bestOv == correctIdx {
					overlapHit++
				}
				// Positional word-intersection check: if exactly ONE option has
				// every word repeated at the same word index in another option
				// (like Right scalene vs Right equilateral / Acute isosceles / Obtuse scalene),
				// track how often that unique intersection is the key.
				words := make([][]string, 4)
				minWords := 1 << 30
				for idx := 0; idx < 4; idx++ {
					words[idx] = strings.Fields(strings.ToLower(texts[idx]))
					if len(words[idx]) < minWords {
						minWords = len(words[idx])
					}
				}
				if minWords >= 2 {
					allRepeated := make([]int, 0, 4)
					for idx := 0; idx < 4; idx++ {
						if len(words[idx]) != len(words[0]) {
							allRepeated = nil
							break
						}
						okRep := true
						for pos, w := range words[idx] {
							foundOther := false
							for j := 0; j < 4; j++ {
								if j != idx && pos < len(words[j]) && words[j][pos] == w {
									foundOther = true
									break
								}
							}
							if !foundOther {
								okRep = false
								break
							}
						}
						if okRep {
							allRepeated = append(allRepeated, idx)
						}
					}
					if len(allRepeated) == 1 {
						posIntCount++
						if allRepeated[0] == correctIdx {
							posIntHit++
						}
					}
				}
				// Structural-shape unique-key detector: for pure arithmetic expression
				// choice sets or identical-prose templates differing only in digit widths,
				// flag any structural signature that appears UNIQUELY on the key (count == 1
				// among the 4 options) and wins > 80% of a template family blind to the stem.
				sigs := make([]string, 4)
				sigCounts := map[string]int{}
				allExpr := true
				baseTemplate := stripDigits(texts[0])
				sameProseTemplate := true
				for idx := 0; idx < 4; idx++ {
					sigs[idx] = structSig(texts[idx])
					sigCounts[sigs[idx]]++
					if !exprOptRe.MatchString(strings.TrimSpace(texts[idx])) {
						allExpr = false
					}
					if stripDigits(texts[idx]) != baseTemplate {
						sameProseTemplate = false
					}
				}
				if len(sigCounts) >= 2 && (allExpr || sameProseTemplate) && numBucketRe.MatchString(texts[correctIdx]) {
					sortedSigs := append([]string(nil), sigs...)
					sort.Strings(sortedSigs)
					famKey := strings.Join(sortedSigs, " || ")
					st := sigFamilies[famKey]
					if st == nil {
						st = &sigStat{hits: map[string]int{}}
						sigFamilies[famKey] = st
					}
					st.total++
					if sigCounts[sigs[correctIdx]] == 1 {
						st.hits[sigs[correctIdx]]++
					}
				}
				// 2-number pair grid (min, min) / (max, max) corner-bias detector (catches
				// deterministic {a, a+1} x {b, b+1} factor-pair shortcuts).
				var p1, p2 [4]int
				allTwoNums := true
				for idx := 0; idx < 4; idx++ {
					ns := numBucketRe.FindAllString(texts[idx], -1)
					if len(ns) != 2 {
						allTwoNums = false
						break
					}
					v1, e1 := strconv.Atoi(ns[0])
					v2, e2 := strconv.Atoi(ns[1])
					if e1 != nil || e2 != nil {
						allTwoNums = false
						break
					}
					p1[idx], p2[idx] = v1, v2
				}
				if allTwoNums {
					min1, max1, min2, max2 := p1[0], p1[0], p2[0], p2[0]
					for idx := 1; idx < 4; idx++ {
						if p1[idx] < min1 {
							min1 = p1[idx]
						}
						if p1[idx] > max1 {
							max1 = p1[idx]
						}
						if p2[idx] < min2 {
							min2 = p2[idx]
						}
						if p2[idx] > max2 {
							max2 = p2[idx]
						}
					}
					if min1 < max1 && min2 < max2 {
						mmIdx, xxIdx := -1, -1
						mmCnt, xxCnt := 0, 0
						for idx := 0; idx < 4; idx++ {
							if p1[idx] == min1 && p2[idx] == min2 {
								mmIdx = idx
								mmCnt++
							}
							if p1[idx] == max1 && p2[idx] == max2 {
								xxIdx = idx
								xxCnt++
							}
						}
						if mmCnt == 1 && xxCnt == 1 {
							pairGridCount++
							if mmIdx == correctIdx {
								pairMinMinHit++
							}
							if xxIdx == correctIdx {
								pairMaxMaxHit++
							}
						}
					}
				}
				// Pure-number min/max check.
				vals := make([]float64, 4)
				allNum := true
				for idx := 0; idx < 4; idx++ {
					v, ok := parsePureNum(texts[idx])
					if !ok {
						allNum = false
						break
					}
					vals[idx] = v
				}
				if allNum {
					numMC++
					minI, maxI := 0, 0
					for idx := 1; idx < 4; idx++ {
						if vals[idx] < vals[minI] {
							minI = idx
						}
						if vals[idx] > vals[maxI] {
							maxI = idx
						}
					}
					if minI == correctIdx {
						minNumHit++
					}
					if maxI == correctIdx {
						maxNumHit++
					}
				}
			}
			if mcCount < 40 {
				continue
			}
			longPct := float64(longHit) * 100 / float64(mcCount)
			shortPct := float64(shortHit) * 100 / float64(mcCount)
			ovPct := float64(overlapHit) * 100 / float64(mcCount)
			if longPct > 42 || shortPct > 42 || ovPct > 42 {
				failures = append(failures, fmt.Sprintf("%s kp=%d (mc=%d stems=%d): long=%.1f%% short=%.1f%% overlap=%.1f%%",
					c.ID, kp, mcCount, len(stems), longPct, shortPct, ovPct))
			}
			if numMC >= 20 {
				minPct := float64(minNumHit) * 100 / float64(numMC)
				maxPct := float64(maxNumHit) * 100 / float64(numMC)
				if minPct > 45 || maxPct > 45 {
					failures = append(failures, fmt.Sprintf("%s kp=%d (numMC=%d stems=%d): minNum=%.1f%% maxNum=%.1f%%",
						c.ID, kp, numMC, len(stems), minPct, maxPct))
				}
			}
			if posIntCount >= 15 {
				posPct := float64(posIntHit) * 100 / float64(posIntCount)
				if posPct > 55 {
					failures = append(failures, fmt.Sprintf("%s kp=%d (posInt=%d): uniquePosIntersection=%.1f%%",
						c.ID, kp, posIntCount, posPct))
				}
			}
			if pairGridCount >= 20 {
				mmPct := float64(pairMinMinHit) * 100 / float64(pairGridCount)
				xxPct := float64(pairMaxMaxHit) * 100 / float64(pairGridCount)
				if mmPct > 55 || xxPct > 55 {
					failures = append(failures, fmt.Sprintf("%s kp=%d (pairGrid=%d): minMin=%.1f%% maxMax=%.1f%%",
						c.ID, kp, pairGridCount, mmPct, xxPct))
				}
			}
			for famKey, st := range sigFamilies {
				// Require >= 25 draws and > 80% concentration so a fair 50/50 split
				// never flakes by chance (P >= 21/25 < 0.0005), while any deterministic
				// 100% structural key fails reliably.
				if st.total < 25 {
					continue
				}
				bestSig, bestCnt := "", 0
				for sig, cnt := range st.hits {
					if cnt > bestCnt {
						bestSig, bestCnt = sig, cnt
					}
				}
				sigPct := float64(bestCnt) * 100 / float64(st.total)
				if sigPct > 80 {
					failures = append(failures, fmt.Sprintf("%s kp=%d (sigFam=%d): uniqueStructuralKey=%.1f%% (%q in %q)",
						c.ID, kp, st.total, sigPct, bestSig, famKey))
				}
			}
		}
	}
	if len(failures) > 0 {
		t.Fatalf("course-wide MC shortcut leaks detected:\n%s", strings.Join(failures, "\n"))
	}
}

// TestGrade4Step3ExcellenceRecovery verifies targeted, non-leaking diagnoses
// for the final 5 Grade 4 topics (bringing misconception recovery to 73/73)
// plus MATHUA_GRADE4=0 flag-off parity through the real engine grading path.
func TestGrade4Step3ExcellenceRecovery(t *testing.T) {
	engOn, _ := newGrade4TestEngine(t, true)
	engOff, _ := newGrade4TestEngine(t, false)
	cases := []struct {
		name      string
		conceptID string
		question  string
		expected  string
		answer    string
		wantSub   string
		forbidSub string
	}{
		{
			name:      "benchmark exact half counted as less",
			conceptID: "frac.ops.benchmark",
			question:  "How many of these fractions are less than 1/2? 1/3, 3/6, 5/8",
			expected:  "1",
			answer:    "2",
			wantSub:   "3/6",
			forbidSub: "the answer is 1",
		},
		{
			name:      "benchmark complement counted",
			conceptID: "frac.ops.benchmark",
			question:  "How many of these fractions are less than 1/2? 1/3, 5/8, 3/5",
			expected:  "1",
			answer:    "2",
			wantSub:   "less than 1/2 or greater than 1/2",
			forbidSub: "the answer is 1",
		},
		{
			name:      "points_lines ray chosen by letter",
			conceptID: "geo.basic.points_lines",
			question:  "A bridge plank starts at post A and ends at post B.\n\nA) Ray\n\nB) Line segment\n\nC) Line\n\nD) Point",
			expected:  "Line segment",
			answer:    "A",
			wantSub:   "1 endpoint",
			forbidSub: "line segment",
		},
		{
			name:      "angles 91 degree confused as right",
			conceptID: "geo.basic.angles",
			question:  "A sailboat turns 91 degrees.\n\nA) Right angle\n\nB) Obtuse angle\n\nC) Acute angle\n\nD) Straight angle",
			expected:  "Obtuse angle",
			answer:    "A",
			wantSub:   "exact 90-degree",
			forbidSub: "obtuse",
		},
		{
			name:      "angles ray length misconception",
			conceptID: "geo.basic.angles",
			question:  "A spotlight opens to 40 degrees and stretches twice as far.\n\nA) Stays at 40 degrees\n\nB) Grows to 80 degrees\n\nC) Drops to 20 degrees\n\nD) Turns to 60 degrees",
			expected:  "Stays at 40 degrees",
			answer:    "B",
			wantSub:   "Did the opening change",
			forbidSub: "40 degrees",
		},
		{
			name:      "triangle scalene confused as isosceles",
			conceptID: "geo.triangle.types",
			question:  "A triangle has side lengths 5 cm, 8 cm and 11 cm.\n\nA) Isosceles triangle\n\nB) Scalene triangle\n\nC) Equilateral triangle\n\nD) Right triangle",
			expected:  "Scalene triangle",
			answer:    "A",
			wantSub:   "two equal sides",
			forbidSub: "scalene",
		},
		{
			name:      "quad rectangle confused as square",
			conceptID: "geo.quad.types",
			question:  "A figure has 4 right angles with sides 8 m and 5 m.\n\nA) Square\n\nB) Rectangle\n\nC) Rhombus\n\nD) Trapezoid",
			expected:  "Rectangle",
			answer:    "A",
			wantSub:   "4 equal sides and 4 right",
			forbidSub: "rectangle",
		},
		{
			name:      "points_lines endpoint comparison non-leak",
			conceptID: "geo.basic.points_lines",
			question:  "Compare ray CD and line segment CD. How do their endpoints differ?\n\nA) A ray has 1 endpoint and a segment has 2 endpoints\n\nB) A ray has 2 endpoints and a segment has 0 endpoints\n\nC) A ray has 1 endpoint and a segment has 0 endpoints\n\nD) A ray has 2 endpoints and a segment has 2 endpoints",
			expected:  "A ray has 1 endpoint and a segment has 2 endpoints",
			answer:    "B",
			wantSub:   "stopping dot",
			forbidSub: "2 endpoints",
		},
		{
			name:      "angles both open to plural distractor",
			conceptID: "geo.basic.angles",
			question:  "Angle A and Angle B both open to 40 degrees, but Angle B's rays are three times as long.\n\nA) Both open to 40 degrees\n\nB) Both open to 80 degrees\n\nC) Angle A opens to 20 degrees\n\nD) Angle B opens to 60 degrees",
			expected:  "Both open to 40 degrees",
			answer:    "B",
			wantSub:   "Did the opening change",
			forbidSub: "40 degrees",
		},
		{
			name:      "triangle combined diagnoses wrong angle half",
			conceptID: "geo.triangle.types",
			question:  "A triangle has three equal 8 cm sides and three 60-degree angles.\n\nA) Acute equilateral triangle\n\nB) Right equilateral triangle\n\nC) Acute scalene triangle\n\nD) Right scalene triangle",
			expected:  "Acute equilateral triangle",
			answer:    "B",
			wantSub:   "exact 90-degree corner",
			forbidSub: "acute",
		},
		{
			name:      "quad hierarchy why-square-is-rectangle non-leak",
			conceptID: "geo.quad.types",
			question:  "Why does every square also count as a rectangle?\n\nA) All four corners are 90 degrees\n\nB) All four sides of a rectangle are equal\n\nC) A rectangle has only one parallel pair\n\nD) A square has slanted acute corners",
			expected:  "All four corners are 90 degrees",
			answer:    "B",
			wantSub:   "counterexample sketch",
			forbidSub: "90-degree",
		},
		{
			name:      "quad non-square rhombus does not trigger square leak",
			conceptID: "geo.quad.types",
			question:  "A quadrilateral has 4 equal sides and at least one 90-degree angle. What must it be?\n\nA) Square\n\nB) Non-square rhombus\n\nC) Non-square rectangle\n\nD) Trapezoid",
			expected:  "Square",
			answer:    "B",
			wantSub:   "rule out that non-square option",
			forbidSub: "a square requires",
		},
		{
			name:      "quad trapezoid right-angle question non-leak",
			conceptID: "geo.quad.types",
			question:  "Can a trapezoid have a right angle?\n\nA) Yes, one leg can meet both bases at 90 degrees\n\nB) No, trapezoids can never contain a right angle\n\nC) Yes, every trapezoid has four right angles\n\nD) No, any right angle turns it into a square",
			expected:  "Yes, one leg can meet both bases at 90 degrees",
			answer:    "B",
			wantSub:   "what corner angles are possible",
			forbidSub: "square corner",
		},
		{
			name:      "triangle side-only 15-15-15 right choice does not mention angle measures",
			conceptID: "geo.triangle.types",
			question:  "A triangle has side lengths 15 ft, 15 ft and 15 ft. What is its most specific name by its side lengths?\n\nA) Equilateral triangle\n\nB) Isosceles triangle\n\nC) Right triangle\n\nD) Scalene triangle",
			expected:  "Equilateral triangle",
			answer:    "C",
			wantSub:   "asks about side lengths",
			forbidSub: "angle measures given",
		},
		{
			name:      "triangle angle-only equilateral choice cues angles not sides",
			conceptID: "geo.triangle.types",
			question:  "A triangle has angles measuring 70 degrees, 60 degrees and 50 degrees. How is it classified by its angles?\n\nA) Acute triangle\n\nB) Right triangle\n\nC) Obtuse triangle\n\nD) Equilateral triangle",
			expected:  "Acute triangle",
			answer:    "D",
			wantSub:   "asks about angles",
			forbidSub: "acute",
		},
		{
			name:      "points_lines dock rails never cross perpendicular conditional cue",
			conceptID: "geo.basic.points_lines",
			question:  "Two straight dock rails stay the exact same distance apart and never cross, even if extended forever. What kind of lines are they?\n\nA) Parallel lines\n\nB) Perpendicular lines\n\nC) Slanted crossing lines\n\nD) Opposite rays",
			expected:  "Parallel lines",
			answer:    "B",
			wantSub:   "first check whether these lines ever meet",
			forbidSub: "where these lines cross",
		},
		{
			name:      "points_lines rectangular tile plain edge pair receives targeted cue",
			conceptID: "geo.basic.points_lines",
			question:  "Which pair of edges on a rectangular tile is perpendicular?\n\nA) Top edge and right edge\n\nB) Top edge and bottom edge\n\nC) Left edge and right edge\n\nD) Two opposite parallel edges",
			expected:  "Top edge and right edge",
			answer:    "B",
			wantSub:   "trace both edges",
			forbidSub: "top edge and right edge",
		},
		{
			name:      "points_lines wooden plank plain edge pair receives targeted cue",
			conceptID: "geo.basic.points_lines",
			question:  "Which pair of edges on a rectangular wooden plank is parallel?\n\nA) Top edge and bottom edge\n\nB) Top edge and left edge\n\nC) Bottom edge and right edge\n\nD) Bottom edge and left edge",
			expected:  "Top edge and bottom edge",
			answer:    "B",
			wantSub:   "trace both edges",
			forbidSub: "top edge and bottom edge",
		},
		{
			name:      "quad one-parallel-pair stem rectangle choice cues parallel pairs without eliminating distractors",
			conceptID: "geo.quad.types",
			question:  "A four-sided figure has exactly one pair of parallel sides. What is it called?\n\nA) Trapezoid\n\nB) Parallelogram\n\nC) Rectangle\n\nD) Rhombus",
			expected:  "Trapezoid",
			answer:    "C",
			wantSub:   "requires two parallel pairs or only one",
			forbidSub: "parallelograms",
		},
		{
			name:      "quad always-fits stem without side lengths avoids missing-side cue",
			conceptID: "geo.quad.types",
			question:  "A quadrilateral has two pairs of parallel sides and four 90-degree angles. Which name ALWAYS fits it?\n\nA) Rectangle\n\nB) Rhombus\n\nC) Square\n\nD) Trapezoid",
			expected:  "Rectangle",
			answer:    "B",
			wantSub:   "counterexample sketch",
			forbidSub: "check the side lengths",
		},
		{
			name:      "points_lines slanted crossing opposite rays mentions slanted option",
			conceptID: "geo.basic.points_lines",
			question:  "Two straight lines cross like an X, making angles of 55 degrees and 125 degrees. How are they classified?\n\nA) Intersecting, not perpendicular\n\nB) Perpendicular right-angle lines\n\nC) Parallel non-crossing lines\n\nD) Opposite non-touching rays",
			expected:  "Intersecting, not perpendicular",
			answer:    "D",
			wantSub:   "cross at a slanted angle",
			forbidSub: "intersecting",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := engOn.GradeAnswerForQuestion(tc.conceptID, tc.question, tc.expected, tc.answer)
			if res.Correct {
				t.Fatalf("expected wrong answer to be marked incorrect for %s", tc.conceptID)
			}
			got := res.Diagnosis
			if got == "" {
				t.Fatalf("expected targeted diagnosis for %s, got empty", tc.conceptID)
			}
			low := strings.ToLower(got)
			if !strings.Contains(low, strings.ToLower(tc.wantSub)) {
				t.Fatalf("diagnosis %q missing expected cue %q", got, tc.wantSub)
			}
			if tc.forbidSub != "" && strings.Contains(low, strings.ToLower(tc.forbidSub)) {
				t.Fatalf("diagnosis %q leaked forbidden answer text %q", got, tc.forbidSub)
			}
			resOff := engOff.GradeAnswerForQuestion(tc.conceptID, tc.question, tc.expected, tc.answer)
			if strings.Contains(strings.ToLower(resOff.Diagnosis), strings.ToLower(tc.wantSub)) {
				t.Fatalf("flag-off leaked Grade 4 diagnosis %q for %s", resOff.Diagnosis, tc.conceptID)
			}
		})
	}
	resBlank := engOn.GradeAnswerForQuestion("geo.basic.angles", "Q?\n\nA) Right angle\n\nB) Obtuse angle", "B", "")
	if resBlank.Diagnosis != "" {
		t.Fatalf("expected empty diagnosis on blank submission, got %q", resBlank.Diagnosis)
	}
}
