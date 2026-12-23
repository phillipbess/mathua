package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestGrade4CompareEqualityReasoningAndWholeSizes verifies Stage 1 (NC.4.NF.2):
//   - KP 1 includes genuine equivalent pairs (=) alongside < and > (including 3/6 = 5/10),
//     grades = accurately and diagnoses missed = comparisons.
//   - KP 2 serves uncued justification (strict 2-vs-2 symbol split separating correct symbol
//     from supported reasoning) and whole-size reasoning (unknown wholes vs known different wholes).
//   - Delayed Review and Quiz both draw KP 1 and KP 2 items for frac.ops.compare.
//   - Flag-off (MATHUA_GRADE4=0) remains untouched (no = ties, original prompt).
func TestGrade4CompareEqualityReasoningAndWholeSizes(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	reg := generator.NewRegistry()
	fractions.Register(reg)
	reg.SetGrade4(true)

	// 1. KP 1: <, =, > including 3/6 = 5/10 and denominator 100 pairs at diff >= 0.5.
	eqCount, ltCount, gtCount := 0, 0, 0
	saw36vs510 := false
	sawDen100KP1 := map[string]int{}
	for i := 0; i < 2000; i++ {
		p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{
			Difficulty: 0.6,
			Seed:       int64(91000 + i),
			KPOrdinal:  1,
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p.Question, "(enter <, = or >)") {
			t.Fatalf("expected updated Grade 4 prompt hint, got %q", p.Question)
		}
		if p.Facts["a_den"] == "100" || p.Facts["b_den"] == "100" {
			sawDen100KP1[p.Answer]++
		}
		switch p.Answer {
		case "=":
			eqCount++
			if (p.Facts["a_num"] == "3" && p.Facts["a_den"] == "6" && p.Facts["b_num"] == "5" && p.Facts["b_den"] == "10") ||
				(p.Facts["a_num"] == "5" && p.Facts["a_den"] == "10" && p.Facts["b_num"] == "3" && p.Facts["b_den"] == "6") {
				saw36vs510 = true
			}
		case "<":
			ltCount++
		case ">":
			gtCount++
		default:
			t.Fatalf("unexpected KP 1 answer %q", p.Answer)
		}
	}
	if eqCount < 30 || ltCount < 150 || gtCount < 150 {
		t.Fatalf("unbalanced KP 1 distribution: < %d, = %d, > %d", ltCount, eqCount, gtCount)
	}
	if !saw36vs510 {
		t.Fatalf("expected uncued 3/6 = 5/10 pair in high-diff KP 1 pool")
	}
	if sawDen100KP1["="] == 0 || sawDen100KP1["<"] == 0 || sawDen100KP1[">"] == 0 {
		t.Fatalf("expected NC.4.NF.2 denominator 100 across <, = and > in KP 1, got %v", sawDen100KP1)
	}

	// 2. KP 2: uncued justification (strict 2-vs-2 symbol split) + unknown vs known wholes.
	reasonCount, wholeCount := 0, 0
	sawReason36 := false
	wholeOutcomes := map[string]int{}
	for i := 0; i < 400; i++ {
		p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{
			Difficulty: 0.6,
			Seed:       int64(92000 + i),
			KPOrdinal:  2,
		})
		if err != nil {
			t.Fatal(err)
		}
		opts := generator.ChoiceOptions(p.Question)
		if len(opts) != 4 {
			t.Fatalf("expected 4 MC options in KP 2, got %d:\n%s", len(opts), p.Question)
		}
		for _, sep := range []string{"\n\nA) ", "\n\nB) ", "\n\nC) ", "\n\nD) "} {
			if !strings.Contains(p.Question, sep) {
				t.Fatalf("KP 2 MC prompt missing double-newline separator %q:\n%s", sep, p.Question)
			}
		}
		switch p.Facts["kind"] {
		case "compare_reason":
			reasonCount++
			if p.Facts["a_num"] == "3" && p.Facts["a_den"] == "6" && p.Facts["b_num"] == "5" && p.Facts["b_den"] == "10" {
				sawReason36 = true
			}
			// Verify strict 2-vs-2 symbol split so choosing by symbol alone cannot solve it.
			symCounts := map[string]int{}
			for _, o := range opts {
				switch {
				case strings.Contains(o, " = "):
					symCounts["="]++
				case strings.Contains(o, " < "):
					symCounts["<"]++
				case strings.Contains(o, " > "):
					symCounts[">"]++
				}
			}
			if len(symCounts) != 2 {
				t.Fatalf("expected 2-vs-2 symbol split in compare_reason, got %v:\n%s", symCounts, p.Question)
			}
			for sym, cnt := range symCounts {
				if cnt != 2 {
					t.Fatalf("expected exact count 2 for symbol %s, got %v:\n%s", sym, symCounts, p.Question)
				}
			}
		case "whole_size":
			wholeCount++
			wholeOutcomes[p.Facts["outcome"]]++
		default:
			t.Fatalf("unexpected KP 2 kind %q", p.Facts["kind"])
		}
	}
	if reasonCount < 120 || wholeCount < 120 {
		t.Fatalf("unbalanced KP 2 mix: reason=%d whole=%d", reasonCount, wholeCount)
	}
	if !sawReason36 {
		t.Fatalf("expected uncued 3/6 = 5/10 reasoning prompt in KP 2")
	}
	// Regression for teacher Return #1 + adversarial lexical audit:
	// 1) Neither the teacher cue nor ANY single word/punctuation token may uniquely
	//    select the key across the bank (or be inverted into 0/28 keys).
	// 2) vc2x2PureSolve must solve all 28/28 compare_reason items accurately (including den 100).
	teacherCueRe := regexp.MustCompile(`(?i)multiplying|both take|(?:equal|under|over)[^,\n]*/`)
	wordRe := regexp.MustCompile(`[a-z]+`)
	seenReasonStems := map[string]bool{}
	seenDen100Reason := 0
	cueUniqueKeyWins := 0
	cueKeyHits := 0
	keyTokHits := map[string]int{}
	distTokHits := map[string]int{}
	for i := 0; i < 1200 && len(seenReasonStems) < 28; i++ {
		p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{
			Difficulty: 0.6,
			Seed:       int64(94000 + i),
			KPOrdinal:  2,
		})
		if err != nil || p.Facts["kind"] != "compare_reason" {
			continue
		}
		key := p.Facts["a_num"] + "/" + p.Facts["a_den"] + "|" + p.Facts["b_num"] + "/" + p.Facts["b_den"]
		if seenReasonStems[key] {
			continue
		}
		seenReasonStems[key] = true
		if p.Facts["a_den"] == "100" || p.Facts["b_den"] == "100" {
			seenDen100Reason++
		}
		solved, ok := vc2x2PureSolve("frac.ops.compare", p.Question)
		if !ok || solved != p.Answer {
			t.Fatalf("vc2x2PureSolve mismatch on compare_reason %s: got %q (ok=%v) want %q", key, solved, ok, p.Answer)
		}
		opts := generator.ChoiceOptions(p.Question)
		var matched []string
		for _, o := range opts {
			if strings.Contains(o, ",") {
				t.Fatalf("compare_reason option must not use key-only comma cue: %q", o)
			}
			isKey := o == p.Answer
			if teacherCueRe.MatchString(o) {
				matched = append(matched, o)
				if isKey {
					cueKeyHits++
				}
			}
			uniqWords := map[string]bool{}
			for _, w := range wordRe.FindAllString(strings.ToLower(o), -1) {
				if len(w) >= 3 {
					uniqWords[w] = true
				}
			}
			for w := range uniqWords {
				if isKey {
					keyTokHits[w]++
				} else {
					distTokHits[w]++
				}
			}
		}
		if len(matched) == 1 && matched[0] == p.Answer {
			cueUniqueKeyWins++
		}
	}
	if len(seenReasonStems) != 28 {
		t.Fatalf("expected all 28 compare_reason pairs, saw %d", len(seenReasonStems))
	}
	if seenDen100Reason != 4 {
		t.Fatalf("expected 4 denominator-100 compare_reason pairs, saw %d", seenDen100Reason)
	}
	if cueUniqueKeyWins > 7 {
		t.Fatalf("teacher wording shortcut uniquely selected key on %d/28 reason sets (want <= 7)", cueUniqueKeyWins)
	}
	if cueKeyHits < 6 {
		t.Fatalf("vocabulary should be shared rather than inverted: teacher cue hit only %d/28 keys", cueKeyHits)
	}
	for w, kh := range keyTokHits {
		if kh >= 3 && distTokHits[w] == 0 {
			t.Fatalf("key-only lexical cue %q appears in %d/28 keys and 0/84 distractors", w, kh)
		}
	}
	for _, want := range []string{"unknown", "a", "b", "equal"} {
		if wholeOutcomes[want] < 15 {
			t.Fatalf("under-represented whole_size outcome %q: %v", want, wholeOutcomes)
		}
	}

	// 3. Grading + diagnosis through engine (symbol =, KP 2 reasoning, KP 2 unknown whole).
	h, _ := durableFixture(t, true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	qEq := `Compare: \(\frac{3}{6} \_\_ \frac{5}{10}\) (enter <, = or >)`
	if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", qEq, "=", "="); !res.Correct {
		t.Fatalf("expected = to pass on 3/6 vs 5/10, got %+v", res)
	}
	for _, wrongSym := range []string{"<", ">"} {
		if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", qEq, "=", wrongSym); res.Correct || !strings.Contains(res.Diagnosis, "double each numerator") || strings.Contains(strings.ToLower(res.Diagnosis), "both equal") || strings.Contains(res.Diagnosis, "(=)") {
			t.Fatalf("expected non-leaking equality diagnosis on 3/6 vs 5/10 (%s), got %+v", wrongSym, res)
		}
	}
	// Teacher Return on 24e33bc6: hundredths pairs on the same side of 1/2 must
	// give the decisive hundredths conversion, never suggest comparing to 1/2.
	qEq100 := `Compare: \(\frac{3}{10} \_\_ \frac{30}{100}\) (enter <, = or >)`
	if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", qEq100, "=", "<"); res.Correct || !strings.Contains(res.Diagnosis, "30/100") || strings.Contains(res.Diagnosis, "1/2") {
		t.Fatalf("expected hundredths equality diagnosis without 1/2 on 3/10 vs 30/100, got %+v", res)
	}
	qLt100 := `Compare: \(\frac{4}{10} \_\_ \frac{45}{100}\) (enter <, = or >)`
	for _, wrong := range []string{"=", ">"} {
		res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", qLt100, "<", wrong)
		if res.Correct || !strings.Contains(res.Diagnosis, "40/100") || strings.Contains(res.Diagnosis, "1/2") {
			t.Fatalf("expected hundredths conversion diagnosis without 1/2 on 4/10 vs 45/100 (ans=%s), got %+v", wrong, res)
		}
	}
	// Reject flawed reasoning carrying the right symbol (=).
	qReason := "On the same whole, which statement gives a valid reason comparing \\(\\frac{3}{6}\\) and \\(\\frac{5}{10}\\)?\n\n" +
		"A) 3/6 = 5/10 because both fractions equal 1/2 of the same whole\n\n" +
		"B) 3/6 = 5/10 because each fraction lies under 1/2 of the whole\n\n" +
		"C) 3/6 > 5/10 because sixths are bigger pieces than tenths\n\n" +
		"D) 3/6 > 5/10 because 3/6 is over 1/2 while 5/10 is below half"
	if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", qReason, "3/6 = 5/10 because both fractions equal 1/2 of the same whole", "B"); res.Correct {
		t.Fatalf("must reject flawed reasoning even when symbol = matches: %+v", res)
	}
	if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", qReason, "3/6 = 5/10 because both fractions equal 1/2 of the same whole", "A"); !res.Correct {
		t.Fatalf("must accept valid reasoning choice A: %+v", res)
	}
	// Every unknown-whole KP 2 item must diagnose unknown whole sizes and pure-solve cleanly.
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{
			Difficulty: 0.6,
			Seed:       int64(92500 + i),
			KPOrdinal:  2,
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] == "whole_size" && p.Facts["outcome"] == "unknown" {
			solved, ok := vc2x2PureSolve("frac.ops.compare", p.Question)
			if !ok || !strings.EqualFold(solved, strings.TrimSpace(p.Answer)) {
				t.Fatalf("unknown-whole pure solve failed: got %q (ok=%v) want %q\n%s", solved, ok, p.Answer, p.Question)
			}
			wrong := "Maya has the larger amount"
			if strings.EqualFold(wrong, p.Answer) {
				wrong = "Both amounts are equal"
			}
			if res := h.app.eng.GradeAnswerForQuestion("frac.ops.compare", p.Question, p.Answer, wrong); res.Correct || !strings.Contains(strings.ToLower(res.Diagnosis), "size of both wholes") || strings.Contains(strings.ToLower(res.Diagnosis), "cannot tell") {
				t.Fatalf("expected non-leaking unknown-whole diagnosis on %q, got %+v", p.Question, res)
			}
		}
	}

	// 4. Flag-off parity: no = ties and original prompt string.
	regOff := generator.NewRegistry()
	fractions.Register(regOff)
	for i := 0; i < 60; i++ {
		p, err := regOff.GenerateContext("frac.ops.compare", generator.GeneratorContext{Difficulty: 0.6, Seed: int64(93000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Answer == "=" || !strings.Contains(p.Question, "(enter > or <)") {
			t.Fatalf("flag-off frac.ops.compare drifted: q=%q ans=%q", p.Question, p.Answer)
		}
	}
}

// TestGrade4AreaAndWholeNumberDataNCAlignment verifies Stage 2 (NC.4.MD.3 & NC.4.MD.4):
//   - geo.quad.area KP 2 serves missing side, rectilinear L-shape area (with bounding-box
//     diagnosis) and fixed-perimeter/fixed-area contrasts.
//   - stat.data.line_plot KP 4 serves numerical-vs-categorical survey questions (50/50 split,
//     no "How many" cue), interactive whole-number observation line plots (by 1) and scaled
//     bar graph interpretation.
func TestGrade4AreaAndWholeNumberDataNCAlignment(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	reg := h.app.eng.GetGeneratorRegistry()
	geometry.Register(reg)
	statistics.Register(reg)
	reg.SetGrade4(true)

	// 1. geo.quad.area KP 2.
	areaShapes := map[string]int{}
	for i := 0; i < 240; i++ {
		p, err := reg.GenerateContext("geo.quad.area", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(94000 + i),
			KPOrdinal:  2,
		})
		if err != nil {
			t.Fatal(err)
		}
		areaShapes[p.Facts["shape"]]++
		ans, ok := vc2x2PureSolve("geo.quad.area", p.Question)
		if !ok || ans != p.Answer {
			t.Fatalf("geo.quad.area pure solve mismatch: got %q (ok=%v) want %q\n%s", ans, ok, p.Answer, p.Question)
		}
	}
	for _, shape := range []string{"rectangle", "l_shape", "fixed_perimeter", "fixed_area"} {
		if areaShapes[shape] < 20 {
			t.Fatalf("geo.quad.area KP 2 under-represented %q: %v", shape, areaShapes)
		}
	}
	// Bounding-box misconception diagnosis on L-shape (top 3, left 7, bottom 8, right 3 => area 36, outer box 56).
	qL := "An L-shaped patio has a top width of 3 feet, a left height of 7 feet, a bottom width of 8 feet and a right height of 3 feet (all corners are right angles). What is its total area, in square feet?"
	if res := h.app.eng.GradeAnswerForQuestion("geo.quad.area", qL, "36", "56"); res.Correct || !strings.Contains(res.Diagnosis, "empty corner") {
		t.Fatalf("expected bounding-box diagnosis for L-shape outer box, got %+v", res)
	}

	// 2. stat.data.line_plot KP 4.
	kp4Kinds := map[string]int{}
	for i := 0; i < 300; i++ {
		p, err := reg.GenerateContext("stat.data.line_plot", generator.GeneratorContext{
			Difficulty: 0.5,
			Seed:       int64(95000 + i),
			KPOrdinal:  4,
		})
		if err != nil {
			t.Fatal(err)
		}
		kp4Kinds[p.Facts["kind"]]++
		ans, ok := vc2x2PureSolve("stat.data.line_plot", p.Question)
		if !ok || !strings.EqualFold(ans, strings.TrimSpace(p.Answer)) {
			t.Fatalf("stat.data.line_plot KP 4 pure solve mismatch: got %q (ok=%v) want %q\n%s", ans, ok, p.Answer, p.Question)
		}
		if p.Facts["kind"] == "build_whole_plot" {
			if res := h.app.eng.GradeAnswerForQuestion("stat.data.line_plot", p.Question, p.Answer, ans); !res.Correct {
				t.Fatalf("whole-number line plot build failed grading: %+v\n%s", res, p.Question)
			}
		}
		if p.Facts["kind"] == "survey_numerical" || p.Facts["kind"] == "survey_categorical" {
			if strings.Contains(strings.ToLower(p.Question), "how many") {
				t.Fatalf("survey item must not use 'How many' cue:\n%s", p.Question)
			}
			for _, sep := range []string{"\n\nA) ", "\n\nB) ", "\n\nC) ", "\n\nD) "} {
				if !strings.Contains(p.Question, sep) {
					t.Fatalf("survey MC prompt missing double-newline separator %q:\n%s", sep, p.Question)
				}
			}
		}
	}
	for _, want := range []string{"survey_numerical", "survey_categorical", "build_whole_plot", "bar_more", "bar_fewer", "bar_two_sum", "bar_total"} {
		if kp4Kinds[want] < 10 {
			t.Fatalf("stat.data.line_plot KP 4 under-represented %q: %v", want, kp4Kinds)
		}
	}
	// Wrong answer on scaled bar graph must reference bar graph scale, never X-marks.
	qBar := "Scaled bar graph (books read by fourth graders, scale by 2): Mon: 6 | Tue: 10 | Wed: 4 | Thu: 12. How many more books are in Thu than in Wed?"
	if res := h.app.eng.GradeAnswerForQuestion("stat.data.line_plot", qBar, "8", "4"); res.Correct || strings.Contains(res.Feedback, "X-marks") || !strings.Contains(strings.ToLower(res.Feedback), "bar graph") {
		t.Fatalf("scaled bar graph wrong-answer feedback must mention bar graph scale, not X-marks: %+v", res)
	}
}

// TestGrade4NaturalRoutingEquivalenceToCompare verifies Stage 3:
// A learner with an unmastered frac.basics.equivalent prerequisite (actual prerequisite of
// frac.ops.compare in data/concepts/fractions.json:75-82) gets 403 TOPIC_LOCKED naming
// frac.basics.equivalent on direct access, receives an actionable non-dead-end next step on
// /api/next, masters frac.basics.equivalent through real study/practice submission and
// then cleanly unlocks and serves frac.ops.compare.
func TestGrade4NaturalRoutingEquivalenceToCompare(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	fractions.Register(h.app.eng.GetGeneratorRegistry())
	h.app.eng.GetGeneratorRegistry().SetGrade4(true)
	u := h.profile(t, true)

	// Master prerequisites leading up to frac.basics.equivalent, leaving frac.basics.equivalent
	// explicitly practicing (gap) so frac.ops.compare is genuinely blocked by its real prerequisite.
	for _, pre := range []string{"frac.basics.concept", "frac.basics.parts"} {
		if err := h.db.UpsertProgress(&storage.ConceptProgress{
			StudentID: u.ID, ConceptID: pre, Status: string(mastery.StatusMastered),
			Streak: 10, Attempts: 10, SM2EFactor: 2.5,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "frac.basics.equivalent", Status: string(mastery.StatusPracticing),
		Streak: 0, Attempts: 2, SM2EFactor: 2.1,
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Direct practice on frac.ops.compare is blocked with 403 TOPIC_LOCKED naming frac.basics.equivalent.
	reqLock := httptest.NewRequest(http.MethodGet, "/api/lessons/frac.ops.compare/practice?count=1&kp_ordinal=1", nil)
	reqLock.Header.Set("Authorization", "Bearer "+u.Token)
	wLock := httptest.NewRecorder()
	h.mux.ServeHTTP(wLock, reqLock)
	if wLock.Code != http.StatusForbidden {
		t.Fatalf("expected 403 TOPIC_LOCKED for frac.ops.compare, got %d: %s", wLock.Code, wLock.Body.String())
	}
	if !strings.Contains(wLock.Body.String(), "frac.basics.equivalent") {
		t.Fatalf("expected TOPIC_LOCKED payload to name frac.basics.equivalent, got %s", wLock.Body.String())
	}

	// 2. Native /api/next returns an actionable next step (never dead-ended).
	reqHome := httptest.NewRequest(http.MethodGet, "/api/next", nil)
	reqHome.Header.Set("Authorization", "Bearer "+u.Token)
	wHome := httptest.NewRecorder()
	h.mux.ServeHTTP(wHome, reqHome)
	if wHome.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/next, got %d: %s", wHome.Code, wHome.Body.String())
	}
	var home map[string]any
	if err := json.Unmarshal(wHome.Body.Bytes(), &home); err != nil {
		t.Fatal(err)
	}
	if len(home) == 0 {
		t.Fatalf("expected actionable recommendation on /api/next, got %v", home)
	}

	// 3. Learner resolves frac.basics.equivalent through real practice endpoints until mastered.
	for step := 0; step < 12; step++ {
		p, err := h.db.GetProgress(u.ID, "frac.basics.equivalent")
		if err == nil && p != nil && p.Status == string(mastery.StatusMastered) {
			break
		}
		qURL := "/api/lessons/frac.basics.equivalent/practice?count=1&kp_ordinal=1"
		reqP := httptest.NewRequest(http.MethodGet, qURL, nil)
		reqP.Header.Set("Authorization", "Bearer "+u.Token)
		wP := httptest.NewRecorder()
		h.mux.ServeHTTP(wP, reqP)
		if wP.Code != http.StatusOK {
			t.Fatalf("step %d practice fetch frac.basics.equivalent failed (%d): %s", step, wP.Code, wP.Body.String())
		}
		var body struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(wP.Body.Bytes(), &body); err != nil || len(body.Questions) == 0 {
			t.Fatalf("step %d invalid practice payload: %s", step, wP.Body.String())
		}
		qText := body.Questions[0].Question
		ans, ok := vc2x2PureSolve("frac.basics.equivalent", qText)
		if !ok {
			t.Fatalf("step %d pure solve failed for %q", step, qText)
		}
		payload, _ := json.Marshal(map[string]any{
			"concept_id":    "frac.basics.equivalent",
			"question":      qText,
			"answer":        ans,
			"elapsed":       6.0,
			"submission_id": "stage3-equiv-" + string(rune('a'+step)),
		})
		reqA := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(payload)))
		reqA.Header.Set("Authorization", "Bearer "+u.Token)
		reqA.Header.Set("Content-Type", "application/json")
		wA := httptest.NewRecorder()
		h.mux.ServeHTTP(wA, reqA)
		if wA.Code != http.StatusOK {
			t.Fatalf("step %d study answer failed (%d): %s", step, wA.Code, wA.Body.String())
		}
	}

	// 4. Returning to frac.ops.compare now succeeds on both KP 1 and KP 2.
	for _, kp := range []string{"1", "2"} {
		uQ := url.Values{"count": {"1"}, "kp_ordinal": {kp}}
		reqUnlock := httptest.NewRequest(http.MethodGet, "/api/lessons/frac.ops.compare/practice?"+uQ.Encode(), nil)
		reqUnlock.Header.Set("Authorization", "Bearer "+u.Token)
		wUnlock := httptest.NewRecorder()
		h.mux.ServeHTTP(wUnlock, reqUnlock)
		if wUnlock.Code != http.StatusOK {
			t.Fatalf("expected frac.ops.compare KP %s unlocked after clearing frac.basics.equivalent, got %d: %s", kp, wUnlock.Code, wUnlock.Body.String())
		}
	}
}

// TestGrade4RushWarningDoesNotCarryOntoCorrectAnswer verifies Stage 4:
// Two fast wrong answers still trigger the legacy -3 XP rush penalty and warning note,
// yet a subsequent normal-paced correct answer in the same Grade 4 task does NOT carry
// the stale rush warning onto the correct feedback card.
func TestGrade4RushWarningDoesNotCarryOntoCorrectAnswer(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	h, _ := durableFixture(t, true)
	u := h.profile(t, true)

	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "arith.add.single", Status: string(mastery.StatusPracticing),
		Streak: 0, Attempts: 0, SM2EFactor: 2.5,
	}); err != nil {
		t.Fatal(err)
	}
	subIdx := 0
	serveAndSubmit := func(wrong bool, elapsed float64) map[string]any {
		subIdx++
		reqQ := httptest.NewRequest(http.MethodGet, "/api/lessons/arith.add.single/practice?count=1&kp_ordinal=1", nil)
		reqQ.Header.Set("Authorization", "Bearer "+u.Token)
		wQ := httptest.NewRecorder()
		h.mux.ServeHTTP(wQ, reqQ)
		if wQ.Code != http.StatusOK {
			t.Fatalf("practice fetch %d failed (%d): %s", subIdx, wQ.Code, wQ.Body.String())
		}
		var qBody struct {
			Questions []struct {
				Question string `json:"question"`
			} `json:"questions"`
		}
		if err := json.Unmarshal(wQ.Body.Bytes(), &qBody); err != nil || len(qBody.Questions) == 0 {
			t.Fatalf("invalid practice payload: %s", wQ.Body.String())
		}
		qText := qBody.Questions[0].Question
		ans := "999"
		if !wrong {
			solved, ok := vc2x2PureSolve("arith.add.single", qText)
			if !ok {
				t.Fatalf("pure solve failed for %q", qText)
			}
			ans = solved
		}
		payload, _ := json.Marshal(map[string]any{
			"concept_id":    "arith.add.single",
			"question":      qText,
			"answer":        ans,
			"elapsed":       elapsed,
			"submission_id": "stage4-rush-" + string(rune('0'+subIdx)),
		})
		req := httptest.NewRequest(http.MethodPost, "/api/study/answer", strings.NewReader(string(payload)))
		req.Header.Set("Authorization", "Bearer "+u.Token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("study answer %d failed (%d): %s", subIdx, w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Two fast wrong answers (< RushSeconds=2s, >= MinAnswerSeconds) trigger legacy rush rule (-3 XP + note).
	_ = serveAndSubmit(true, 1.2)
	second := serveAndSubmit(true, 1.2)
	if second["correct"] != false {
		t.Fatalf("expected 2nd answer wrong: %+v", second)
	}
	if note, _ := second["xp_note"].(string); !strings.Contains(strings.ToLower(note), "rush") {
		t.Fatalf("expected rush note on 2nd fast miss, got %+v", second)
	}

	// Subsequent normal-paced CORRECT answer must NOT carry the stale rush note.
	third := serveAndSubmit(false, 8.0)
	if third["correct"] != true {
		t.Fatalf("expected 3rd answer correct: %+v", third)
	}
	if note, _ := third["xp_note"].(string); note != "" {
		t.Fatalf("stale rush warning carried onto normal-paced correct feedback: %q (%+v)", note, third)
	}
}
