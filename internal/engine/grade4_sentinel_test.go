package engine_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
)

type sentinelDefectCatalog struct {
	SchemaVersion int                  `json:"schema_version"`
	Defects       []sentinelDefectItem `json:"defects"`
}

type sentinelDefectItem struct {
	ID                   string                  `json:"id"`
	Family               string                  `json:"family"`
	Severity             string                  `json:"severity"`
	Concept              string                  `json:"concept"`
	Tenet                int                     `json:"tenet"`
	Title                string                  `json:"title"`
	ReplayLevel          string                  `json:"replay_level"`
	TargetField          string                  `json:"target_field"`
	Question             string                  `json:"question"`
	Expected             string                  `json:"expected"`
	Submitted            string                  `json:"submitted"`
	ExpectCorrect        bool                    `json:"expect_correct"`
	ExpectEmptyDiagnosis bool                    `json:"expect_empty_diagnosis"`
	ForbiddenSubstrings  []string                `json:"forbidden_substrings"`
	RequiredSubstrings   []string                `json:"required_substrings"`
	ValidEquivalents     []string                `json:"valid_equivalents"`
	Siblings             []sentinelDefectSibling `json:"siblings"`
}

type sentinelDefectSibling struct {
	Label                string   `json:"label"`
	Concept              string   `json:"concept"`
	Question             string   `json:"question"`
	Expected             string   `json:"expected"`
	Submitted            string   `json:"submitted"`
	ExpectCorrect        bool     `json:"expect_correct"`
	ExpectEmptyDiagnosis bool     `json:"expect_empty_diagnosis"`
	ForbiddenSubstrings  []string `json:"forbidden_substrings"`
	RequiredSubstrings   []string `json:"required_substrings"`
}

type sentinelCase struct {
	ID                   string
	ConceptID            string
	Question             string
	Expected             string
	Submitted            string
	Field                string
	ExpectCorrect        bool
	ExpectEmptyDiagnosis bool
	Required             []string
	Forbidden            []string
}

type sentinelFlightArtifact struct {
	SchemaVersion        int            `json:"schema_version"`
	CaptureID            string         `json:"capture_id"`
	CapturedAtUTC        string         `json:"captured_at_utc"`
	Environment          map[string]any `json:"environment"`
	DefectID             string         `json:"defect_id"`
	ConceptID            string         `json:"concept_id"`
	Question             string         `json:"question"`
	Expected             string         `json:"expected"`
	Submitted            string         `json:"submitted"`
	TargetField          string         `json:"target_field"`
	ExpectCorrect        bool           `json:"expect_correct"`
	ExpectEmptyDiagnosis bool           `json:"expect_empty_diagnosis,omitempty"`
	ActualCorrect        bool           `json:"actual_correct"`
	ActualDiagnosis      string         `json:"actual_diagnosis"`
	ActualFeedback       string         `json:"actual_feedback"`
	RequiredSubstrings   []string       `json:"required_substrings,omitempty"`
	ForbiddenSubstrings  []string       `json:"forbidden_substrings,omitempty"`
	FailureReason        string         `json:"failure_reason"`
	ReplayCommand        string         `json:"replay_command"`
}

var sentinelCaptureSeq atomic.Uint64

func sentinelBannedIntentPhrase(diag string) string {
	low := strings.ToLower(diag)
	for _, banned := range []string{
		"you added", "you multiplied", "you changed", "you forgot",
		"you sketched", "you traded", "you are converting",
		"you took out", "you found", "you skipped",
		"added instead of", "subtracted instead of", "divided instead of", "multiplied instead of",
	} {
		if strings.Contains(low, banned) {
			return banned
		}
	}
	return ""
}

func recordGrade4FlightFailure(t *testing.T, dir string, art sentinelFlightArtifact) string {
	t.Helper()
	if strings.TrimSpace(dir) == "" {
		dir = strings.TrimSpace(os.Getenv("NIGHTFALL_FLIGHT_RECORDER_DIR"))
	}
	if dir == "" {
		return ""
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Logf("flight recorder mkdir failed: %v", err)
		return ""
	}
	safeID := strings.NewReplacer("/", "_", "\\", "_", " ", "_", ":", "_").Replace(art.DefectID)
	if safeID == "" {
		safeID = "capture"
	}
	now := time.Now().UTC()
	tzName, _ := time.Now().Zone()
	art.SchemaVersion = 1
	art.CapturedAtUTC = now.Format(time.RFC3339Nano)
	art.Environment = map[string]any{
		"goos":          runtime.GOOS,
		"goarch":        runtime.GOARCH,
		"mathua_grade4": os.Getenv("MATHUA_GRADE4"),
		"timezone":      tzName,
	}
	pid := os.Getpid()
	for attempt := 0; attempt < 64; attempt++ {
		seq := sentinelCaptureSeq.Add(1)
		art.CaptureID = fmt.Sprintf("%s-%s-p%d-%d", safeID, now.Format("20060102T150405.000000000Z"), pid, seq)
		fileName := art.CaptureID + ".json"
		outPath := filepath.Join(dir, fileName)
		// Store a portable basename reference in ReplayCommand to avoid embedding local user paths.
		art.ReplayCommand = fmt.Sprintf("NIGHTFALL_REPLAY_FIXTURE=%s go test -v -count=1 -run '^TestGrade4SentinelFlightReplay$' ./internal/engine", fileName)
		raw, err := json.MarshalIndent(art, "", "  ")
		if err != nil {
			t.Logf("flight recorder marshal failed: %v", err)
			return ""
		}
		f, err := os.OpenFile(outPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			t.Logf("flight recorder open failed: %v", err)
			return ""
		}
		_, writeErr := f.Write(append(raw, '\n'))
		closeErr := f.Close()
		if writeErr != nil || closeErr != nil {
			t.Logf("flight recorder write failed: write=%v close=%v", writeErr, closeErr)
			return ""
		}
		return outPath
	}
	t.Logf("flight recorder exhausted unique capture IDs for %s", safeID)
	return ""
}

func checkSentinelCase(t *testing.T, eng *engine.Engine, tc sentinelCase) {
	t.Helper()
	field := tc.Field
	if field == "" {
		field = "diagnosis"
	}
	res := eng.GradeAnswerForQuestion(tc.ConceptID, tc.Question, tc.Expected, tc.Submitted)
	var actualText string
	switch field {
	case "diagnosis":
		actualText = res.Diagnosis
	case "feedback":
		actualText = res.Feedback
	case "both":
		actualText = strings.TrimSpace(res.Feedback + " " + res.Diagnosis)
	default:
		t.Fatalf("%s (%s): unsupported sentinel target_field %q", tc.ID, tc.ConceptID, field)
	}
	var failReason string
	switch {
	case res.Correct != tc.ExpectCorrect:
		failReason = fmt.Sprintf("correct=%v want %v", res.Correct, tc.ExpectCorrect)
	case tc.ExpectEmptyDiagnosis && strings.TrimSpace(res.Diagnosis) != "":
		failReason = fmt.Sprintf("expected empty diagnosis, got %q", res.Diagnosis)
	case !tc.ExpectCorrect && actualText != "" && sentinelBannedIntentPhrase(actualText) != "":
		failReason = fmt.Sprintf("diagnosis asserted inferred intent (%q): %q", sentinelBannedIntentPhrase(actualText), actualText)
	}
	if failReason == "" {
		for _, r := range tc.Required {
			if !strings.Contains(actualText, r) {
				failReason = fmt.Sprintf("%s %q missing required substring %q", field, actualText, r)
				break
			}
		}
	}
	if failReason == "" {
		low := strings.ToLower(actualText)
		for _, f := range tc.Forbidden {
			if strings.Contains(low, strings.ToLower(f)) {
				failReason = fmt.Sprintf("%s %q matched forbidden substring %q", field, actualText, f)
				break
			}
		}
	}
	if failReason != "" {
		saved := recordGrade4FlightFailure(t, "", sentinelFlightArtifact{
			DefectID:             tc.ID,
			ConceptID:            tc.ConceptID,
			Question:             tc.Question,
			Expected:             tc.Expected,
			Submitted:            tc.Submitted,
			TargetField:          field,
			ExpectCorrect:        tc.ExpectCorrect,
			ExpectEmptyDiagnosis: tc.ExpectEmptyDiagnosis,
			ActualCorrect:        res.Correct,
			ActualDiagnosis:      res.Diagnosis,
			ActualFeedback:       res.Feedback,
			RequiredSubstrings:   tc.Required,
			ForbiddenSubstrings:  tc.Forbidden,
			FailureReason:        failReason,
		})
		if saved != "" {
			t.Fatalf("%s (%s): %s [flight capture: %s]", tc.ID, tc.ConceptID, failReason, filepath.Base(saved))
		}
		t.Fatalf("%s (%s): %s", tc.ID, tc.ConceptID, failReason)
	}
}

// TestGrade4SentinelFirstProof replays the exact 2a279c71 HOLD inputs
// (Round 462 to nearest 100 -> 499 and 303 x 2 -> 66) alongside correct-answer
// and near-miss controls. Designed to fail on 2a279c71 and pass on repaired builds.
func TestGrade4SentinelFirstProof(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	// Keep the comparison open on either side of the midpoint.
	for _, tc := range []struct{ number, expected, submitted string }{
		{"462", "500", "400"},
		{"438", "400", "500"},
	} {
		t.Run("round_"+tc.number+"_"+tc.submitted, func(t *testing.T) {
			checkSentinelCase(t, eng, sentinelCase{
				ID: "FIRST-PROOF-ROUND-BOUND-" + tc.number, ConceptID: "arith.round.hundreds",
				Question: "Round " + tc.number + " to the nearest 100.",
				Expected: tc.expected, Submitted: tc.submitted,
				Required:  []string{"past the midpoint 450", "400 and 500", "?"},
				Forbidden: []string{"round up", "round down", "is past", "is before", "off by one"},
			})
		})
	}
	t.Run("round_462_499", func(t *testing.T) {
		qRound := "Round 462 to the nearest 100."
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-ROUND-499", ConceptID: "arith.round.hundreds", Question: qRound,
			Expected: "500", Submitted: "499", Required: []string{"400 and 500", "midpoint 450"},
			Forbidden: []string{"off by one", "count or a boundary"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-ROUND-501", ConceptID: "arith.round.hundreds", Question: qRound,
			Expected: "500", Submitted: "501", Required: []string{"400 and 500", "midpoint 450"},
			Forbidden: []string{"off by one", "count or a boundary"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-ROUND-500-OK", ConceptID: "arith.round.hundreds", Question: qRound,
			Expected: "500", Submitted: "500", ExpectCorrect: true, ExpectEmptyDiagnosis: true,
		})
	})
	t.Run("triple_303_66", func(t *testing.T) {
		qTriple := "What is 303 x 2?"
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-TRIPLE-303", ConceptID: "arith.mult.triple", Question: qTriple,
			Expected: "606", Submitted: "66",
			Required:  []string{"the left 3 means 3 hundreds (300)", "the 0 holds the tens place", "the right 3 means 3 ones"},
			Forbidden: []string{"still stands for"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-TRIPLE-303-OK", ConceptID: "arith.mult.triple", Question: qTriple,
			Expected: "606", Submitted: "606", ExpectCorrect: true, ExpectEmptyDiagnosis: true,
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-TRIPLE-304", ConceptID: "arith.mult.triple", Question: "What is 304 x 2?",
			Expected: "608", Submitted: "68",
			Required:  []string{"the left 3 means 3 hundreds (300)", "the 0 holds the tens place", "the right 4 means 4 ones"},
			Forbidden: []string{"still stands for"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-TRIPLE-304-OK", ConceptID: "arith.mult.triple", Question: "What is 304 x 2?",
			Expected: "608", Submitted: "608", ExpectCorrect: true, ExpectEmptyDiagnosis: true,
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-DOUBLE-22", ConceptID: "arith.mult.double", Question: "What is 22 x 2?",
			Expected: "44", Submitted: "8",
			Required:  []string{"The left 2 in 22 means 2 tens (20)", "The right 2 means 2 ones"},
			Forbidden: []string{"not 2"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "FIRST-PROOF-DOUBLE-22-OK", ConceptID: "arith.mult.double", Question: "What is 22 x 2?",
			Expected: "44", Submitted: "44", ExpectCorrect: true, ExpectEmptyDiagnosis: true,
		})
	})
}

// TestGrade4SentinelDefectLibraryReplay executes all item-level historical
// defects, sibling counterexamples and valid equivalents from the Permanent
// Defect Library (NIGHTFALL_SENTINEL_CATALOG).
func TestGrade4SentinelDefectLibraryReplay(t *testing.T) {
	catPath := strings.TrimSpace(os.Getenv("NIGHTFALL_SENTINEL_CATALOG"))
	if catPath == "" {
		if os.Getenv("NIGHTFALL_SENTINEL_REQUIRED") == "1" {
			t.Fatal("NIGHTFALL_SENTINEL_REQUIRED=1 but NIGHTFALL_SENTINEL_CATALOG is empty")
		}
		t.Skip("NIGHTFALL_SENTINEL_CATALOG not set; skipping external defect library replay")
	}
	raw, err := os.ReadFile(catPath)
	if err != nil {
		t.Fatalf("read defect catalog %q: %v", catPath, err)
	}
	var cat sentinelDefectCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		t.Fatalf("parse defect catalog %q: %v", catPath, err)
	}
	eng, _ := newGrade4TestEngine(t, true)
	replayedItems := 0
	for _, d := range cat.Defects {
		if d.ReplayLevel != "item" {
			continue
		}
		replayedItems++
		field := d.TargetField
		if field == "" {
			field = "diagnosis"
		}
		checkSentinelCase(t, eng, sentinelCase{
			ID: d.ID, ConceptID: d.Concept, Question: d.Question,
			Expected: d.Expected, Submitted: d.Submitted, Field: field,
			ExpectCorrect: d.ExpectCorrect, ExpectEmptyDiagnosis: d.ExpectEmptyDiagnosis,
			Required: d.RequiredSubstrings, Forbidden: d.ForbiddenSubstrings,
		})
		for idx, eq := range d.ValidEquivalents {
			checkSentinelCase(t, eng, sentinelCase{
				ID: fmt.Sprintf("%s/equiv_%d", d.ID, idx+1), ConceptID: d.Concept, Question: d.Question,
				Expected: d.Expected, Submitted: eq, Field: "diagnosis",
				ExpectCorrect: true, ExpectEmptyDiagnosis: true,
			})
		}
		for _, s := range d.Siblings {
			scid := s.Concept
			if scid == "" {
				scid = d.Concept
			}
			checkSentinelCase(t, eng, sentinelCase{
				ID: d.ID + "/" + s.Label, ConceptID: scid, Question: s.Question,
				Expected: s.Expected, Submitted: s.Submitted, Field: field,
				ExpectCorrect: s.ExpectCorrect, ExpectEmptyDiagnosis: s.ExpectEmptyDiagnosis,
				Required: s.RequiredSubstrings, Forbidden: s.ForbiddenSubstrings,
			})
		}
	}
	if replayedItems == 0 {
		t.Fatalf("defect catalog %q had zero item-level defects", catPath)
	}
}

// TestGrade4SentinelFlightReplay replays a captured Flight Recorder JSON
// fixture (NIGHTFALL_REPLAY_FIXTURE) and self-verifies non-overwriting capture
// and round-trip replay inside t.TempDir().
func TestGrade4SentinelFlightReplay(t *testing.T) {
	eng, _ := newGrade4TestEngine(t, true)
	if fixture := strings.TrimSpace(os.Getenv("NIGHTFALL_REPLAY_FIXTURE")); fixture != "" {
		if !filepath.IsAbs(fixture) && filepath.Dir(fixture) == "." {
			if recDir := strings.TrimSpace(os.Getenv("NIGHTFALL_FLIGHT_RECORDER_DIR")); recDir != "" {
				cand := filepath.Join(recDir, fixture)
				if _, statErr := os.Stat(cand); statErr == nil {
					fixture = cand
				}
			}
		}
		raw, err := os.ReadFile(fixture)
		if err != nil {
			t.Fatalf("read flight fixture %q: %v", fixture, err)
		}
		var art sentinelFlightArtifact
		if err := json.Unmarshal(raw, &art); err != nil {
			t.Fatalf("parse flight fixture %q: %v", fixture, err)
		}
		checkSentinelCase(t, eng, sentinelCase{
			ID: art.DefectID, ConceptID: art.ConceptID, Question: art.Question,
			Expected: art.Expected, Submitted: art.Submitted, Field: art.TargetField,
			ExpectCorrect: art.ExpectCorrect, ExpectEmptyDiagnosis: art.ExpectEmptyDiagnosis,
			Required: art.RequiredSubstrings, Forbidden: art.ForbiddenSubstrings,
		})
		return
	}

	// Self-test capture uniqueness, portable replay command and ExpectEmptyDiagnosis round-trip.
	tmpDir := t.TempDir()
	sample := sentinelFlightArtifact{
		DefectID:             "SELF-TEST-SILENT-SLIP",
		ConceptID:            "arith.mult.tables",
		Question:             "What is 5 x 6?",
		Expected:             "30",
		Submitted:            "24",
		TargetField:          "diagnosis",
		ExpectCorrect:        false,
		ExpectEmptyDiagnosis: true,
		ForbiddenSubstrings:  []string{"off by one", "1 away"},
		FailureReason:        "self-test synthetic capture",
	}
	p1 := recordGrade4FlightFailure(t, tmpDir, sample)
	p2 := recordGrade4FlightFailure(t, tmpDir, sample)
	if p1 == "" || p2 == "" || p1 == p2 {
		t.Fatalf("flight recorder must preserve distinct non-overwriting captures: p1=%q p2=%q", p1, p2)
	}
	raw, err := os.ReadFile(p1)
	if err != nil {
		t.Fatalf("read self-test capture: %v", err)
	}
	var loaded sentinelFlightArtifact
	if err := json.Unmarshal(raw, &loaded); err != nil {
		t.Fatalf("unmarshal self-test capture: %v", err)
	}
	wantFixtureArg := "NIGHTFALL_REPLAY_FIXTURE=" + filepath.Base(p1) + " "
	if !strings.Contains(loaded.ReplayCommand, wantFixtureArg) || !strings.Contains(loaded.ReplayCommand, "TestGrade4SentinelFlightReplay") || strings.Contains(loaded.ReplayCommand, tmpDir) || strings.Contains(loaded.ReplayCommand, "\\") {
		t.Fatalf("replay command must be portable without raw local paths: %q", loaded.ReplayCommand)
	}
	if !loaded.ExpectEmptyDiagnosis {
		t.Fatalf("expected ExpectEmptyDiagnosis=true to round-trip in capture: %+v", loaded)
	}
	checkSentinelCase(t, eng, sentinelCase{
		ID: loaded.DefectID, ConceptID: loaded.ConceptID, Question: loaded.Question,
		Expected: loaded.Expected, Submitted: loaded.Submitted, Field: loaded.TargetField,
		ExpectCorrect: loaded.ExpectCorrect, ExpectEmptyDiagnosis: loaded.ExpectEmptyDiagnosis,
		Required: loaded.RequiredSubstrings, Forbidden: loaded.ForbiddenSubstrings,
	})
}

var sentinelChoiceOptRe = regexp.MustCompile(`(?m)^([A-D])\)\s+(.+)$`)

// TestGrade4SentinelNegatedStemMisrouting verifies that generated stems with
// explicit negation ("neither a rectangle nor a rhombus", "NOT a factor")
// never misroute wrong picks to the negated concept's coaching or drop the
// negation framing.
func TestGrade4SentinelNegatedStemMisrouting(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	symChecked := 0
	for i := 0; i < 250; i++ {
		p, err := reg.GenerateContext("geo.transform.symmetry", generator.GeneratorContext{KPOrdinal: 1, Seed: int64(98000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		lowQ := strings.ToLower(p.Question)
		if !strings.Contains(lowQ, "neither a rectangle nor a rhombus") {
			continue
		}
		symChecked++
		for _, m := range sentinelChoiceOptRe.FindAllStringSubmatch(p.Question, -1) {
			letter, text := m[1], strings.TrimSpace(m[2])
			if strings.EqualFold(text, strings.TrimSpace(p.Answer)) {
				continue
			}
			res := eng.GradeAnswerForQuestion("geo.transform.symmetry", p.Question, p.Answer, letter)
			if res.Correct {
				t.Fatalf("negated symmetry prompt accepted wrong pick %s (%q): %q", letter, text, p.Question)
			}
			lowD := strings.ToLower(res.Diagnosis)
			if strings.TrimSpace(res.Diagnosis) == "" || strings.Contains(lowD, "rectangle") || strings.Contains(lowD, "rhombus") {
				t.Fatalf("negated symmetry prompt misrouted %s (%q): diag=%q q=%q", letter, text, res.Diagnosis, p.Question)
			}
		}
	}
	if symChecked < 10 {
		t.Fatalf("expected >= 10 negated parallelogram symmetry stems, checked %d", symChecked)
	}

	facChecked := 0
	for i := 0; i < 200; i++ {
		p, err := reg.GenerateContext("arith.factor.find", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(98500 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p.Question, "NOT a factor") {
			continue
		}
		facChecked++
		for _, m := range sentinelChoiceOptRe.FindAllStringSubmatch(p.Question, -1) {
			letter, text := m[1], strings.TrimSpace(m[2])
			if strings.EqualFold(text, strings.TrimSpace(p.Answer)) {
				continue
			}
			res := eng.GradeAnswerForQuestion("arith.factor.find", p.Question, p.Answer, letter)
			if res.Correct {
				t.Fatalf("negated factor prompt accepted wrong pick %s (%q): %q", letter, text, p.Question)
			}
			if !strings.Contains(strings.ToLower(res.Diagnosis), "not a factor") {
				t.Fatalf("negated factor prompt dropped NOT framing for %s (%q): diag=%q q=%q", letter, text, res.Diagnosis, p.Question)
			}
		}
	}
	if facChecked < 10 {
		t.Fatalf("expected >= 10 negated factor.find stems, checked %d", facChecked)
	}
}

// TestGrade4SentinelNoUnobservedAttribution sweeps unscaffolded Grade 4
// generated prompts with plausible wrong answers and fails if any diagnosis
// attributes unobserved learner actions ("you took out", "you found", etc.).
func TestGrade4SentinelNoUnobservedAttribution(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	probes := []struct {
		concept string
		kp      int
		wrongs  []string
	}{
		{"arith.div.partial_quotients", 1, []string{"2", "3", "9", "10"}},
		{"arith.div.partial_quotients", 0, []string{"2", "5", "11"}},
		{"arith.place.thousands", 1, []string{"4", "100", "40"}},
		{"arith.place.thousands", 2, []string{"5", "100", "50"}},
		{"arith.round.thousands", 2, []string{"1000", "4000", "5001"}},
		{"frac.sub.same", 1, []string{"-1/8", "1/0", "9/8", "2"}},
		{"frac.mult.whole", 1, []string{"2", "8", "1/16"}},
		{"arith.factor.find", 1, []string{"1, 2", "1, 2, 7", "2, 3"}},
		{"arith.factor.multiple", 1, []string{"1", "10", "99"}},
		{"prealg.func.rule", 2, []string{"5", "10", "17"}},
	}
	checked := 0
	for pIdx, pr := range probes {
		for i := 0; i < 30; i++ {
			p, err := reg.GenerateContext(pr.concept, generator.GeneratorContext{KPOrdinal: pr.kp, Seed: int64(99000 + pIdx*100 + i)})
			if err != nil {
				t.Fatal(err)
			}
			lowQ := strings.ToLower(p.Question)
			if strings.Contains(lowQ, "first step") || strings.Contains(lowQ, "takes out") {
				continue
			}
			for _, w := range pr.wrongs {
				res := eng.GradeAnswerForQuestion(pr.concept, p.Question, p.Answer, w)
				if res.Correct {
					continue
				}
				checked++
				if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
					t.Fatalf("unobserved attribution %q on %s (KP %d) ans=%q: diag=%q q=%q", bad, pr.concept, pr.kp, w, res.Diagnosis, p.Question)
				}
			}
		}
	}
	if checked < 300 {
		t.Fatalf("expected >= 300 unobserved-attribution probes, ran %d", checked)
	}
}

var (
	sentinelEqZeroRe   = regexp.MustCompile(`=\s*0\b`)
	sentinelRoundQRe   = regexp.MustCompile(`(?i)round\s+([\d,]+)\s+to\s+the\s+nearest\s+([\d,]+)`)
	sentinelFracPairRe = regexp.MustCompile(`\\frac\{(\d+)\}\{(\d+)\}`)
)

func sentinelFormatCommaInt(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		b.WriteByte(',')
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// TestGrade4SentinelNoFirstCueAnswerReveal verifies across generated equal
// fraction differences and rounding midpoint ties (plus adjacent controls) that
// first-cue Diagnosis leaves the final step to the learner while preserving
// both rounding bounds and full worked explanations.
func TestGrade4SentinelNoFirstCueAnswerReveal(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)

	// 1. Equal fraction differences vs unequal controls on frac.sub.same KP 1.
	eqChecked, uneqChecked := 0, 0
	for i := 0; i < 400 && (eqChecked < 12 || uneqChecked < 12); i++ {
		p, err := reg.GenerateContext("frac.sub.same", generator.GeneratorContext{KPOrdinal: 1, Seed: int64(99400 + i)})
		if err != nil {
			t.Fatal(err)
		}
		ms := sentinelFracPairRe.FindAllStringSubmatch(p.Question, -1)
		if len(ms) != 2 {
			continue
		}
		a, _ := strconv.Atoi(ms[0][1])
		d, _ := strconv.Atoi(ms[0][2])
		b, _ := strconv.Atoi(ms[1][1])
		sumAns := fmt.Sprintf("%d/%d", a+b, d)
		res := eng.GradeAnswerForQuestion("frac.sub.same", p.Question, p.Answer, sumAns)
		if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
			t.Fatalf("frac.sub.same sum trap %q should fail with diagnosis: q=%q res=%+v", sumAns, p.Question, res)
		}
		if a == b {
			eqChecked++
			if !strings.Contains(p.Explanation, "= 0") {
				t.Fatalf("frac.sub.same worked explanation must keep full calculation: %q", p.Explanation)
			}
			if sentinelEqZeroRe.MatchString(res.Diagnosis) || strings.Contains(strings.ToLower(res.Diagnosis), "equals 0") {
				t.Fatalf("frac.sub.same equal-difference first cue revealed 0: diag=%q q=%q", res.Diagnosis, p.Question)
			}
		} else {
			uneqChecked++
			wantEq := fmt.Sprintf("= %d/%d", a-b, d)
			if strings.Contains(res.Diagnosis, wantEq) {
				t.Fatalf("frac.sub.same unequal-difference first cue revealed %q: diag=%q q=%q", wantEq, res.Diagnosis, p.Question)
			}
		}
	}
	if eqChecked < 12 || uneqChecked < 12 {
		t.Fatalf("insufficient frac.sub.same samples: eq=%d uneq=%d", eqChecked, uneqChecked)
	}

	// 2. Rounding midpoint ties and adjacent non-tie controls across nearest 10..100,000.
	tieChecked, adjUpChecked, adjDownChecked := 0, 0, 0
	checkRoundCue := func(concept, q, ans, expl string) {
		m := sentinelRoundQRe.FindStringSubmatch(q)
		if m == nil {
			return
		}
		n, errN := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
		to, errT := strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
		if errN != nil || errT != nil || to < 10 || n < to {
			return
		}
		lo := (n / to) * to
		hi := lo + to
		rem := n % to
		loS, hiS := sentinelFormatCommaInt(lo), sentinelFormatCommaInt(hi)
		var wrong int
		var forbid []string
		switch {
		case rem == to/2:
			tieChecked++
			wrong = lo
			forbid = []string{"round up to " + hiS, "round up to " + ans, "rounds up to " + hiS, "rounds to " + hiS}
			if expl != "" && !strings.Contains(expl, hiS) && !strings.Contains(expl, ans) {
				t.Fatalf("%s worked explanation missing keyed result %s: %q", concept, hiS, expl)
			}
		case rem > to/2:
			adjUpChecked++
			wrong = lo
			forbid = []string{"round up to " + hiS, "round up to " + ans, "rounds up to " + hiS}
		default:
			adjDownChecked++
			wrong = hi
			forbid = []string{"round down to " + loS, "round down to " + ans, "rounds down to " + loS}
		}
		res := eng.GradeAnswerForQuestion(concept, q, ans, strconv.Itoa(wrong))
		if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
			t.Fatalf("%s wrong bound %d should fail with diagnosis: q=%q res=%+v", concept, wrong, q, res)
		}
		lowD := strings.ToLower(res.Diagnosis)
		if !strings.Contains(lowD, "midpoint") || !strings.Contains(res.Diagnosis, loS) || !strings.Contains(res.Diagnosis, hiS) {
			t.Fatalf("%s diagnosis should keep midpoint and both bounds (%s, %s): diag=%q q=%q", concept, loS, hiS, res.Diagnosis, q)
		}
		for _, f := range forbid {
			if strings.Contains(lowD, strings.ToLower(f)) {
				t.Fatalf("%s first cue revealed keyed result (%q): diag=%q q=%q", concept, f, res.Diagnosis, q)
			}
		}
	}

	// Deterministic tie probes plus generated sweeps across round.hundreds and round.thousands.
	checkRoundCue("arith.round.hundreds", "Round 450 to the nearest 100.", "500", "450 is right at the midpoint, so it rounds up to 500.")
	checkRoundCue("arith.round.thousands", "Round 24,500 to the nearest 1,000.", "25000", "24,500 is right at the midpoint, so it rounds up to 25,000.")
	for i := 0; i < 300; i++ {
		pH, err := reg.GenerateContext("arith.round.hundreds", generator.GeneratorContext{KPOrdinal: 1, Seed: int64(99800 + i)})
		if err != nil {
			t.Fatal(err)
		}
		checkRoundCue("arith.round.hundreds", pH.Question, pH.Answer, pH.Explanation)
		pT, err := reg.GenerateContext("arith.round.thousands", generator.GeneratorContext{KPOrdinal: 1 + (i % 2), Seed: int64(100200 + i)})
		if err != nil {
			t.Fatal(err)
		}
		checkRoundCue("arith.round.thousands", pT.Question, pT.Answer, pT.Explanation)
	}
	if tieChecked < 10 || adjUpChecked < 10 || adjDownChecked < 10 {
		t.Fatalf("insufficient rounding samples: tie=%d adjUp=%d adjDown=%d", tieChecked, adjUpChecked, adjDownChecked)
	}

	// 3. Group A first-cue integrity: exact-half comparison and multi-place rounding.
	t.Run("frac_compare_exact_half_and_controls", func(t *testing.T) {
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-HALF-LEFT", ConceptID: "frac.ops.compare",
			Question: `Compare \(\frac{1}{2}\) and \(\frac{2}{3}\).`,
			Expected: "<", Submitted: ">",
			Required:  []string{"already half", "2/3"},
			Forbidden: []string{"compare both fractions to 1/2", "<", "2/3 is greater"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-HALF-RIGHT", ConceptID: "frac.ops.compare",
			Question: `Compare \(\frac{2}{3}\) and \(\frac{1}{2}\).`,
			Expected: ">", Submitted: "<",
			Required:  []string{"already half", "2/3"},
			Forbidden: []string{"compare both fractions to 1/2", ">", "2/3 is greater"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-HALF-EQUIV", ConceptID: "frac.ops.compare",
			Question: `Compare \(\frac{3}{6}\) and \(\frac{2}{3}\).`,
			Expected: "<", Submitted: ">",
			Required:  []string{"3/6 is already equal to half", "2/3"},
			Forbidden: []string{"compare both fractions to 1/2", "<"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-BOTH-HALF", ConceptID: "frac.ops.compare",
			Question: `Compare \(\frac{1}{2}\) and \(\frac{2}{4}\).`,
			Expected: "=", Submitted: "<",
			Required:  []string{"double each numerator in 1/2 and 2/4"},
			Forbidden: []string{"already half", "both equal"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-NEITHER-HALF", ConceptID: "frac.ops.compare",
			Question: `Compare \(\frac{1}{3}\) and \(\frac{3}{4}\).`,
			Expected: "<", Submitted: ">",
			Required:  []string{"Compare both fractions to 1/2"},
			Forbidden: []string{"already half", "<"},
		})
	})

	t.Run("round_any_place_multi_place_and_controls", func(t *testing.T) {
		q314 := "Round 314,649 to the nearest 100,000."
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-ROUND-TWO-PLACES", ConceptID: "arith.round.thousands",
			Question: q314, Expected: "300000", Submitted: "315000",
			Required:  []string{"315,000 rounds to the nearest 1,000 instead of the nearest 100,000", "300,000 and 400,000", "midpoint 350,000"},
			Forbidden: []string{"nearest 10,000", "rounds down to 300,000", "round down to 300,000"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-ROUND-ONE-PLACE", ConceptID: "arith.round.thousands",
			Question: q314, Expected: "300000", Submitted: "310000",
			Required:  []string{"310,000 rounds to the nearest 10,000 instead of the nearest 100,000", "300,000 and 400,000", "midpoint 350,000"},
			Forbidden: []string{"nearest 1,000", "round down to 300,000"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-ROUND-UNRELATED", ConceptID: "arith.round.thousands",
			Question: q314, Expected: "300000", Submitted: "312000",
			Required:  []string{"300,000 and 400,000", "midpoint 350,000"},
			Forbidden: []string{"instead of the nearest", "round down to 300,000"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-ROUND-AMBIGUOUS", ConceptID: "arith.round.thousands",
			Question: "Round 310,200 to the nearest 100,000.", Expected: "300000", Submitted: "310000",
			Required:  []string{"nearest 100,000", "300,000 and 400,000", "midpoint 350,000"},
			Forbidden: []string{"instead of the nearest", "round down to 300,000"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-ROUND-EXACT-MULT", ConceptID: "arith.round.thousands",
			Question: "Round 300,000 to the nearest 100,000.", Expected: "300000", Submitted: "400000",
			Required:  []string{"already an exact multiple of 100,000"},
			Forbidden: []string{"instead of the nearest"},
		})
		checkSentinelCase(t, eng, sentinelCase{
			ID: "G4-GA-ROUND-TIE", ConceptID: "arith.round.thousands",
			Question: "Round 350,000 to the nearest 100,000.", Expected: "400000", Submitted: "300000",
			Required:  []string{"midpoint 350,000", "300,000 and 400,000"},
			Forbidden: []string{"round up to 400,000", "rounds up to 400,000"},
		})
	})
}

// TestGrade4SentinelNoBlanketOperationBans verifies across generated
// arith.mult.concept and arith.div.concept prompts that first cues contrast
// wrong single-step computations against equal-group models without banning
// valid repeated addition or repeated subtraction.
func TestGrade4SentinelNoBlanketOperationBans(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	bannedPhrases := []string{"not addition", "not subtraction", "instead of addition", "instead of subtraction", "never add", "never subtract"}

	// Control: 2 groups of 2 where sum and product coincide must accept 4 cleanly.
	if ok22 := eng.GradeAnswerForQuestion("arith.mult.concept", "2 groups of 2 = ?", "4", "4"); !ok22.Correct || ok22.Diagnosis != "" {
		t.Fatalf("2 groups of 2 = 4 must accept cleanly: %+v", ok22)
	}

	multChecked := 0
	for i := 0; i < 120 && multChecked < 25; i++ {
		p, err := reg.GenerateContext("arith.mult.concept", generator.GeneratorContext{Difficulty: 0.7, Seed: int64(101000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		a, _ := strconv.Atoi(p.Facts["groups"])
		b, _ := strconv.Atoi(p.Facts["per_group"])
		if a == 2 && b == 2 {
			continue
		}
		multChecked++
		for _, wrong := range []int{a + b, (a - 1) * b} {
			res := eng.GradeAnswerForQuestion("arith.mult.concept", p.Question, p.Answer, strconv.Itoa(wrong))
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("mult.concept wrong=%d must fail with diagnosis: q=%q res=%+v", wrong, p.Question, res)
			}
			lowD := strings.ToLower(res.Diagnosis)
			for _, bp := range bannedPhrases {
				if strings.Contains(lowD, bp) {
					t.Fatalf("mult.concept first cue issued blanket operation ban %q: diag=%q q=%q", bp, res.Diagnosis, p.Question)
				}
			}
			if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
				t.Fatalf("mult.concept first cue asserted inferred intent %q: diag=%q", bad, res.Diagnosis)
			}
		}
	}
	if multChecked < 25 {
		t.Fatalf("expected >= 25 mult.concept samples, checked %d", multChecked)
	}

	groupChecked, shareChecked := 0, 0
	for i := 0; i < 300 && (groupChecked < 12 || shareChecked < 12); i++ {
		kp := 1 + (i % 2)
		p, err := reg.GenerateContext("arith.div.concept", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(101400 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] != "numeric" {
			continue
		}
		total, _ := strconv.Atoi(p.Facts["total"])
		var d int
		var wantUnit string
		if p.Facts["meaning"] == "grouping" {
			if groupChecked >= 12 {
				continue
			}
			groupChecked++
			d, _ = strconv.Atoi(p.Facts["per_group"])
			wantUnit = "rows"
		} else {
			if shareChecked >= 12 {
				continue
			}
			shareChecked++
			d, _ = strconv.Atoi(p.Facts["groups"])
			wantUnit = "lights"
		}

		for _, probe := range []struct {
			label string
			wrong int
		}{
			{"sub", total - d},
			{"add", total + d},
		} {
			res := eng.GradeAnswerForQuestion("arith.div.concept", p.Question, p.Answer, strconv.Itoa(probe.wrong))
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("div.concept (%s) must fail with diagnosis: q=%q res=%+v", probe.label, p.Question, res)
			}
			lowD := strings.ToLower(res.Diagnosis)
			for _, bp := range bannedPhrases {
				if strings.Contains(lowD, bp) {
					t.Fatalf("div.concept (%s) issued blanket operation ban %q: diag=%q q=%q", probe.label, bp, res.Diagnosis, p.Question)
				}
			}
			if !strings.Contains(lowD, wantUnit) {
				t.Fatalf("div.concept (%s) cue missing matching unit %q: diag=%q q=%q", probe.label, wantUnit, res.Diagnosis, p.Question)
			}
			if probe.label == "add" && strings.Contains(lowD, "remain after") {
				t.Fatalf("div.concept (add) falsely described one group removed: diag=%q q=%q", res.Diagnosis, p.Question)
			}
			if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
				t.Fatalf("div.concept (%s) asserted inferred intent %q: diag=%q", probe.label, bad, res.Diagnosis)
			}
		}
	}
	if groupChecked < 12 || shareChecked < 12 {
		t.Fatalf("insufficient div.concept numeric samples: group=%d share=%d", groupChecked, shareChecked)
	}
}

// TestGrade4ComparisonSymbolIntegritySentinel locks exact comparison-symbol
// grading in Grade 4 across frac.ops.compare, arith.dec.compare,
// arith.compare.whole and frac.ops.benchmark, rejecting mixed symbols ("><",
// "<>") and suffixes (">7", "=2") while preserving MathLive normalization,
// genuine wrong-symbol misses, MC/context items and flag-off behavior.
func TestGrade4ComparisonSymbolIntegritySentinel(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, _ := newGrade4TestEngine(t, false)

	// 1. Exact repros and all three comparison outcomes (<, =, >).
	qGT1 := `Compare: \(\frac{7}{10} \_\_ \frac{1}{6}\) (enter <, = or >)`
	qGT2 := `Compare: \(\frac{90}{100} \_\_ \frac{8}{10}\) (enter <, = or >)`
	qLT := `Compare: \(\frac{1}{6} \_\_ \frac{7}{10}\) (enter <, = or >)`
	qEQ := `Compare: \(\frac{3}{6} \_\_ \frac{5}{10}\) (enter <, = or >)`

	for _, okCase := range []struct {
		q, exp, sub string
	}{
		{qGT1, ">", ">"},
		{qGT1, ">", `\gt`},
		{qGT1, ">", " > "},
		{qGT1, ">", `$>$`},
		{qGT2, ">", ">"},
		{qLT, "<", "<"},
		{qLT, "<", `\lt`},
		{qLT, "<", `\(<\)`},
		{qEQ, "=", "="},
		{qEQ, "=", " = "},
	} {
		if res := eng.GradeAnswerForQuestion("frac.ops.compare", okCase.q, okCase.exp, okCase.sub); !res.Correct {
			t.Fatalf("valid comparison %q for %s should pass: %+v", okCase.sub, okCase.exp, res)
		}
	}

	for _, badCase := range []struct {
		q, exp, sub string
	}{
		{qGT1, ">", "><"},
		{qGT1, ">", ">7"},
		{qGT1, ">", ">="},
		{qGT1, ">", "> >"},
		{qGT1, ">", `\gt 7`},
		{qGT1, ">", `\gt\lt`},
		{qGT2, ">", ">7"},
		{qGT2, ">", "><"},
		{qLT, "<", "<>"},
		{qLT, "<", "<2"},
		{qLT, "<", "<="},
		{qEQ, "=", "=2"},
		{qEQ, "=", "=="},
		{qEQ, "=", "=<"},
		{qEQ, "=", "=>"},
	} {
		res := eng.GradeAnswerForQuestion("frac.ops.compare", badCase.q, badCase.exp, badCase.sub)
		if res.Correct {
			t.Fatalf("false credit on %q for expected %s (q=%q): %+v", badCase.sub, badCase.exp, badCase.q, res)
		}
		if !strings.Contains(res.Diagnosis, "single comparison symbol") {
			t.Fatalf("expected neutral single-symbol diagnosis on %q, got %+v", badCase.sub, res)
		}
	}

	// Genuine wrong single symbols still fail with mathematical diagnosis (not invalid-symbol error).
	for _, miss := range []struct{ q, exp, sub string }{
		{qGT1, ">", "<"},
		{qLT, "<", ">"},
		{qEQ, "=", "<"},
	} {
		res := eng.GradeAnswerForQuestion("frac.ops.compare", miss.q, miss.exp, miss.sub)
		if res.Correct || strings.TrimSpace(res.Diagnosis) == "" || strings.Contains(res.Diagnosis, "single comparison symbol") {
			t.Fatalf("genuine wrong symbol %q (exp %s) unexpected result: %+v", miss.sub, miss.exp, res)
		}
	}

	// 2. Generated sibling contrast across real frac.ops.compare KP1 draws (<, =, >).
	seenSym := map[string]int{}
	for i := 0; i < 120 && (seenSym["<"] < 4 || seenSym[">"] < 4 || seenSym["="] < 2); i++ {
		p, err := reg.GenerateContext("frac.ops.compare", generator.GeneratorContext{KPOrdinal: 1, Difficulty: 0.6, Seed: int64(82000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		seenSym[p.Answer]++
		if res := eng.GradeAnswerForQuestion("frac.ops.compare", p.Question, p.Answer, p.Answer); !res.Correct {
			t.Fatalf("generated key %q failed: %+v", p.Answer, res)
		}
		for _, junk := range []string{p.Answer + "<", p.Answer + ">", p.Answer + "7"} {
			if res := eng.GradeAnswerForQuestion("frac.ops.compare", p.Question, p.Answer, junk); res.Correct {
				t.Fatalf("generated sibling false credit for %q on expected %q: %+v", junk, p.Answer, res)
			}
		}
		wrong := "<"
		if p.Answer == "<" {
			wrong = ">"
		}
		if res := eng.GradeAnswerForQuestion("frac.ops.compare", p.Question, p.Answer, wrong); res.Correct {
			t.Fatalf("generated wrong symbol %q passed for expected %q", wrong, p.Answer)
		}
	}
	if seenSym["<"] < 4 || seenSym[">"] < 4 || seenSym["="] < 2 {
		t.Fatalf("insufficient generated comparison symbols: %v", seenSym)
	}

	// 3. Other Grade 4 comparison concepts (MC shortcuts + standalone) and MC/context exceptions.
	qDecMC := "Compare 0.45 and 0.4.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)"
	for _, valid := range []string{"A", "greater than (>)", ">", `\gt`} {
		if res := eng.GradeAnswerForQuestion("arith.dec.compare", qDecMC, "greater than (>)", valid); !res.Correct {
			t.Fatalf("arith.dec.compare valid form %q failed: %+v", valid, res)
		}
	}
	for _, bad := range []string{"><", ">7", "B"} {
		if res := eng.GradeAnswerForQuestion("arith.dec.compare", qDecMC, "greater than (>)", bad); res.Correct {
			t.Fatalf("arith.dec.compare invalid form %q should fail: %+v", bad, res)
		}
	}
	if res := eng.GradeAnswerForQuestion("arith.dec.compare", "Compare 0.45 ___ 0.4 (enter <, = or >)", ">", ">7"); res.Correct {
		t.Fatalf("standalone arith.dec.compare false credit on >7: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("arith.compare.whole", "Compare 1,024 ___ 985 (enter <, = or >)", ">", "><"); res.Correct {
		t.Fatalf("standalone arith.compare.whole false credit on ><: %+v", res)
	}
	qBench := "Compare 5/8 to 1/2.\n\nA) Greater than 1/2 (>)\n\nB) Less than 1/2 (<)\n\nC) Equal to 1/2 (=)"
	if res := eng.GradeAnswerForQuestion("frac.ops.benchmark", qBench, "Greater than 1/2 (>)", `\gt`); !res.Correct {
		t.Fatalf("frac.ops.benchmark valid \\gt failed: %+v", res)
	}
	if res := eng.GradeAnswerForQuestion("frac.ops.benchmark", qBench, "Greater than 1/2 (>)", "><"); res.Correct {
		t.Fatalf("frac.ops.benchmark false credit on ><: %+v", res)
	}
	// KP2 MC context item remains unaffected.
	qKP2 := "Mateo cut 5/8 of a ribbon roll and Chloe cut 3/8 of a different ribbon roll. The roll lengths are not given. Who cut the longer piece?\n\nA) Mateo has the larger amount\n\nB) Chloe has the larger amount\n\nC) Both amounts are equal\n\nD) Cannot tell without knowing both whole sizes"
	if res := eng.GradeAnswerForQuestion("frac.ops.compare", qKP2, "Cannot tell without knowing both whole sizes", "D"); !res.Correct {
		t.Fatalf("frac.ops.compare KP2 MC letter D failed: %+v", res)
	}

	checkComparisonReasons(t, eng, reg)

	// 4. Flag-off (MATHUA_GRADE4=0) preserves upstream comparison grader behavior unchanged.
	if res := engOff.GradeAnswerForQuestion("frac.ops.compare", qGT1, ">", ">"); !res.Correct {
		t.Fatalf("flag-off exact > failed: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("frac.ops.compare", qGT1, ">", "<"); res.Correct {
		t.Fatalf("flag-off wrong < passed: %+v", res)
	}
}

// Validate the explanation actually selected. A true sign can have a false
// reason. Rotate each real item to probe every letter without depending on
// the order of a random shuffle or borrowing the generator's cue mapping.
func checkComparisonReasons(t *testing.T, eng *engine.Engine, reg *generator.Registry) {
	t.Helper()
	const topic = "frac.ops.compare"
	seen := map[string]bool{}
	anchors := map[string]string{
		"3 + 2 is less than 8 + 3":                    "adding",
		"3/8 is over 1/2 and 2/3 is under 1/2":        "half",
		"each eighth beats each third":                "pieces",
		"adding 1 on top and 2 below always works":    "1/4",
		"each fraction sits one piece from half":      "which side",
		"both are one piece above half":               "same size",
		"one hundredth is the same size as one tenth": "pieces",
		"both denominators are multiples of 10":       "size",
	}
	for seed := 0; seed < 1800 && len(seen) < 28; seed++ {
		p, err := reg.GenerateContext(topic, generator.GeneratorContext{KPOrdinal: 2, Difficulty: 0.6, Seed: int64(53000 + seed)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] != "compare_reason" || seen[p.Answer] {
			continue
		}
		seen[p.Answer] = true
		lines := strings.Split(p.Question, "\n\n")
		if len(lines) != 5 {
			t.Fatalf("expected four comparison options in %q", p.Question)
		}
		var options [4]string
		for i, line := range lines[1:] {
			_, options[i], _ = strings.Cut(line, ") ")
		}
		var cues [4]string
		for shift := range options {
			var prompt strings.Builder
			prompt.WriteString(lines[0])
			for i := range options {
				fmt.Fprintf(&prompt, "\n\n%c) %s", 'A'+i, options[(i+shift)%4])
			}
			q := prompt.String()
			for i := range options {
				j := (i + shift) % 4
				text := options[j]
				r := eng.GradeAnswerForQuestion(topic, q, p.Answer, string('a'+rune(i)))
				if r.Correct != (text == p.Answer) {
					t.Fatalf("grade disagrees with selected comparison %q on %s", text, q)
				}
				if r.Correct {
					if r.Diagnosis != "" {
						t.Fatalf("unexpected correction on a valid reason %q", text)
					}
					continue
				}
				cue := strings.ToLower(r.Diagnosis)
				if cue == "" || strings.ContainsAny(cue, "<>=") || strings.Contains(cue, "your sign") ||
					strings.Contains(cue, "you chose") || strings.Contains(cue, "only at denominators") || strings.Contains(cue, "does the reason explain the sign") {
					t.Fatalf("missing, generic or revealing comparison cue %q for %q", cue, text)
				}
				if shift > 0 && cue != cues[j] {
					t.Fatalf("comparison cue changed with option order for %q", text)
				}
				cues[j] = cue
				_, reason, _ := strings.Cut(text, " because ")
				if want, ok := anchors[reason]; ok {
					if !strings.Contains(cue, want) {
						t.Fatalf("wrong repair for %q: %q", reason, cue)
					}
					delete(anchors, reason)
				}
			}
		}
	}
	if len(seen) != 28 || len(anchors) != 0 {
		t.Fatalf("missing comparison contrasts: %d pairs, unseen reasons %v", len(seen), anchors)
	}
}

// TestGrade4SentinelNoBareSolutionFirstCue is a reusable section-level guard
// ensuring covered Grade 4 sections never fall through to an empty Diagnosis
// (bare verdict straight into the worked solution) on plausible or nearby
// misses, while preserving exact-answer acceptance, more specific cues, zero
// inferred intent and flag-off behavior. Extend sectionEntries as Groups B, C
// and D close their known cases.
func TestGrade4SentinelNoBareSolutionFirstCue(t *testing.T) {
	eng, reg := newGrade4TestEngine(t, true)
	engOff, _ := newGrade4TestEngine(t, false)

	type cueProbe struct {
		label     string
		submitted string
		required  []string
		forbidden []string
	}
	type sectionEntry struct {
		group     string
		conceptID string
		section   string
		question  string
		expected  string
		probes    []cueProbe
	}

	sectionEntries := []sectionEntry{
		{group: "C", conceptID: "arith.word.multi_step", section: "KP2_one_left",
			question: "Two boats bring 12 fish and 70 fish. Crew members pack 9 fish into each crate. How many crates are needed to pack ALL of the fish? (enter a number)", expected: "10", probes: []cueProbe{
				{"one_fish", "9", []string{"81 fish", "9 crates", "1 fish", "?"}, []string{"are 1 fish", "10 crates"}},
			}},
		{group: "D", conceptID: "arith.money.change", section: "KP1_cent_count",
			question: "An item costs $2.99 and is paid for with a $5.00 bill. What is the change in total cents? (enter a whole number of cents)", expected: "201", probes: []cueProbe{
				{"single_cent", "1", []string{"1 cent", "$3.00"}, []string{"1 cents", "201"}},
			}},
		{group: "D", conceptID: "geo.basic.angle_measure", section: "KP1_degree_count",
			question: "Use the protractor to sketch an angle of 130 degrees.", expected: "130", probes: []cueProbe{
				{"one_degree", "131", []string{"131 degrees", "1 degree away", "130", "?"}, []string{"1 degrees away", "adjust", "move the ray"}},
				{"five_degrees", "125", []string{"125 degrees", "5 degrees away", "130", "?"}, []string{"adjust", "move the ray"}},
			}},
		{group: "D", conceptID: "stat.data.line_plot", section: "KP1_checked_plot",
			question: "Make a line plot (shell lengths in inches, scale 0 to 2 by 1/4) for these 5 measurements: 1/2, 1/4, 1 1/4, 1/4, 1 1/4. Place one X above the matching tick for each measurement.", expected: "1/4:2, 2/4:1, 1 1/4:2", probes: []cueProbe{
				{"short", "1/4:1, 2/4:1, 1 1/4:2", []string{"4 X-marks", "5 measurements", "missing", "?"}, []string{"Place one X", "add an X", "1/4:2"}},
				{"extra", "1/4:3, 2/4:1, 1 1/4:2", []string{"6 X-marks", "5 measurements", "extra", "?"}, []string{"Place one X", "add an X", "1/4:2"}},
			}},
		{group: "C", conceptID: "arith.factor.find", section: "KP2_all_factors_choice",
			question: "Which list shows ALL factors of 20?\n\nA) 20, 40, 60, 80\n\nB) 1, 2, 4, 5, 10, 20\n\nC) 2, 4, 5, 10\n\nD) 1, 2, 4, 5, 10", expected: "1, 2, 4, 5, 10, 20", probes: []cueProbe{
				{"multiples", "A", []string{"40", "divide 20 evenly"}, []string{"1, 2, 4", "answer is"}},
				{"missing_pair", "C", []string{"factor pairs", "20"}, []string{"1, 2, 4", "answer is"}},
				{"missing_partner", "D", []string{"factor pairs", "20"}, []string{"1, 2, 4", "answer is"}},
			}},
		{group: "C", conceptID: "arith.word.multi_step", section: "KP4_incoming",
			question: "A book club starts with 64 books and brings in 6 new shelves of 8 books each. Let m be the total number of books now. Which equation finds m?\n\nA) (64 - 6) x 8 = m\n\nB) (64 - 8) x 6 = m\n\nC) 64 + 6 x 8 = m\n\nD) 64 - 6 x 8 = m", expected: "64 + 6 x 8 = m", probes: []cueProbe{
				{"opposite", "D", []string{"more or fewer", "addition or subtraction"}, []string{"use addition", "use subtraction", "instead of", "64 +", "choose C"}},
				{"repeated", "A", []string{"each group", "once"}, []string{"multiply the equal groups first", "64 +", "choose C"}},
			}},
		{group: "C", conceptID: "arith.word.multi_step", section: "KP4_outgoing",
			question: "A school library packs 7 bins with 12 storybooks in each, then ships out 6 storybooks. Let n be the number of storybooks left. Which equation finds n?\n\nA) (7 + 6) x 12 = n\n\nB) (7 + 12) x 6 = n\n\nC) 7 x 12 - 6 = n\n\nD) 7 x 12 + 6 = n", expected: "7 x 12 - 6 = n", probes: []cueProbe{
				{"opposite", "D", []string{"more or fewer", "addition or subtraction"}, []string{"use addition", "use subtraction", "instead of", "12 -", "choose C"}},
				{"repeated", "B", []string{"each group", "once"}, []string{"multiply the equal groups first", "12 -", "choose C"}},
			}},
		{group: "A", conceptID: "arith.mult.double", section: "Review_combining_parts",
			question: "What is 27 × 6? (enter a number)", expected: "162", probes: []cueProbe{
				{"missed_ten", "152", []string{"120", "42", "tens"}, []string{"162", "trade when adding"}},
				{"extra_ten", "172", []string{"120", "42", "tens"}, []string{"162", "trade when adding"}},
				{"only_one_part", "120", []string{"ones part"}, []string{"162"}},
			}},
		{group: "A", conceptID: "arith.mult.double", section: "Review_whole_tens",
			question: "What is 40 × 4? (enter a number)", expected: "160", probes: []cueProbe{
				{"tens_as_units", "170", []string{"tens"}, []string{"160"}},
			}},
		{group: "A", conceptID: "arith.round.hundreds", section: "KP1_wrong_upper",
			question: "Round 311 to the nearest 100.", expected: "300", probes: []cueProbe{
				{"high", "400", []string{"300", "400", "350", "closer"}, []string{"lower multiple", "round down", "is below"}},
			}},
		{group: "A", conceptID: "arith.round.thousands", section: "KP1_wrong_lower",
			question: "Round 48,882 to the nearest 1,000.", expected: "49000", probes: []cueProbe{
				{"low", "48000", []string{"48,000", "49,000", "48,500", "closer"}, []string{"higher multiple", "round up", "is past"}},
			}},
		{group: "C", conceptID: "arith.word.multi_step", section: "KP2_capacity",
			question: "Two boats bring 23 fish and 27 fish. Crew members pack 9 fish into each crate. How many crates are needed to pack ALL of the fish? (enter a number)", expected: "6", probes: []cueProbe{
				{"quotient_equals_remainder", "5", []string{"45", "fish", "?"}, []string{"1 more crate is needed", "6 crates", "you divided"}},
			}},
		{group: "C", conceptID: "arith.word.multi_step", section: "KP2_exact",
			question: "Two boats bring 11 fish and 24 fish. Crew members pack 5 fish into each crate. How many crates are needed to pack ALL of the fish? (enter a number)", expected: "7", probes: []cueProbe{
				{"one_too_many", "8", []string{"35", "5", "?"}, []string{"no extra", "7 crates"}},
			}},
		{group: "C", conceptID: "arith.word.comparison", section: "KP3_whose_amount",
			question: "Shelf A holds 40 maps. Shelf B holds 5 times as many maps as Shelf A. How many maps does Shelf B hold? (enter a number)", expected: "200", probes: []cueProbe{
				{"both_shelves", "240", []string{"both", "?"}, []string{"200", "you added"}},
			}},
		{group: "C", conceptID: "prealg.func.rule", section: "KP3_parity",
			question: "A number pattern starts at 28 and follows the rule 'add 6'. Which statement is true about the numbers in this pattern?\n\nA) Every number is odd\n\nB) Every number is even\n\nC) The numbers alternate odd, even, odd, even\n\nD) The numbers alternate even, odd, even, odd", expected: "Every number is even", probes: []cueProbe{
				{"wrong_start", "A", []string{"odd", "even", "first"}, []string{"ones digit", "ones-digit", "every number is even"}},
				{"wrong_change", "D", []string{"odd", "even", "first"}, []string{"ones digit", "ones-digit", "every number is even"}},
			}},
		{group: "C", conceptID: "prealg.func.rule", section: "KP3_far_ones",
			question: "A number pattern starts at 17 and follows the rule 'add 15'. What is the ones digit of the 48th number in the pattern? (enter a number)", expected: "2", probes: []cueProbe{
				{"unrelated_digit", "4", []string{"repeat", "position"}, []string{"keep adding", "48 times", "digit is 2"}},
			}},
		{
			group: "A", conceptID: "arith.estimate.sum", section: "KP1_180_plus_716",
			question: "Round each number to the nearest hundred first, then add to estimate 180 + 716. (enter a number)",
			expected: "900",
			probes: []cueProbe{
				{"near_non_hundred_901", "901", []string{"00", "last two digits", "add"}, []string{"900", "200 + 700"}},
				{"exact_896", "896", []string{"exact result"}, []string{"900"}},
				{"unrelated_hundred_800", "800", []string{"tens digit against 5"}, []string{"900"}},
			},
		},
		{
			group: "A", conceptID: "arith.estimate.sum", section: "KP1_745_plus_293",
			question: "Round each number to the nearest hundred first, then add to estimate 745 + 293. (enter a number)",
			expected: "1000",
			probes: []cueProbe{
				{"near_non_hundred_1001", "1001", []string{"00", "last two digits", "add"}, []string{"1000", "1,000"}},
				{"exact_1038", "1038", []string{"exact result"}, []string{"1000"}},
				{"wrong_op_400", "400", []string{"subtracts the rounded hundreds"}, []string{"1000"}},
				{"unrelated_hundred_1100", "1100", []string{"tens digit against 5"}, []string{"1000"}},
			},
		},
		{
			group: "A", conceptID: "arith.estimate.sum", section: "KP1_348_plus_427",
			question: "Round each number to the nearest hundred first, then add to estimate 348 + 427. (enter a number)",
			expected: "700",
			probes: []cueProbe{
				{"unseen_non_hundred_701", "701", []string{"00", "last two digits", "add"}, []string{"700"}},
				{"round_exact_800", "800", []string{"exact answer afterward"}, []string{"700"}},
				{"exact_775", "775", []string{"exact result"}, []string{"700"}},
			},
		},
		{
			group: "A", conceptID: "arith.estimate.sum", section: "KP2_672_minus_644",
			question: "Round each number to the nearest hundred first, then subtract to estimate 672 - 644. (enter a number)",
			expected: "100",
			probes: []cueProbe{
				{"near_non_hundred_101", "101", []string{"00", "last two digits", "subtract"}, []string{"100"}},
				{"exact_28", "28", []string{"exact result"}, []string{"100"}},
				{"wrong_op_1300", "1300", []string{"adds the rounded hundreds"}, []string{"100"}},
				{"unrelated_hundred_200", "200", []string{"tens digit against 5"}, []string{"100"}},
			},
		},
		{
			group: "A", conceptID: "arith.estimate.sum", section: "KP2_559_minus_301",
			question: "Round each number to the nearest hundred first, then subtract to estimate 559 - 301. (enter a number)",
			expected: "300",
			probes: []cueProbe{
				{"near_non_hundred_301", "301", []string{"00", "last two digits", "subtract"}, []string{"300"}},
				{"exact_258", "258", []string{"exact result"}, []string{"= 300", "600 - 300"}},
				{"wrong_op_900", "900", []string{"adds the rounded hundreds"}, []string{"= 300"}},
				{"unrelated_hundred_200", "200", []string{"tens digit against 5"}, []string{"300"}},
			},
		},
		{
			group: "A", conceptID: "arith.estimate.sum", section: "KP2_487_minus_235",
			question: "Round each number to the nearest hundred first, then subtract to estimate 487 - 235. (enter a number)",
			expected: "300",
			probes: []cueProbe{
				{"unseen_non_hundred_301", "301", []string{"00", "last two digits", "subtract"}, []string{"300"}},
				{"exact_252", "252", []string{"exact result"}, []string{"300"}},
				{"wrong_op_700", "700", []string{"adds the rounded hundreds"}, []string{"300"}},
			},
		},
		{
			group: "A", conceptID: "frac.ops.compare", section: "KP1_half_and_nonhalf",
			question: `Compare: \(\frac{1}{2} \_\_ \frac{5}{8}\) (enter <, = or >)`,
			expected: "<",
			probes: []cueProbe{
				{"wrong_sign_gt", ">", []string{"already half", "5/8"}, []string{"<", "compare both fractions to 1/2"}},
				{"wrong_sign_eq", "=", []string{"already half", "5/8"}, []string{"<"}},
			},
		},
		{
			group: "A", conceptID: "arith.round.hundreds", section: "KP1_462",
			question: "Round 462 to the nearest 100.",
			expected: "500",
			probes: []cueProbe{
				{"unseen_near_499", "499", []string{"400 and 500", "midpoint 450"}, []string{"off by one"}},
				{"unseen_wrong_bound_400", "400", []string{"midpoint 450", "400 and 500"}, []string{"round up to 500"}},
			},
		},
		{
			group: "A", conceptID: "arith.round.thousands", section: "KP2_314649",
			question: "Round 314,649 to the nearest 100,000.",
			expected: "300000",
			probes: []cueProbe{
				{"two_places_away_315000", "315000", []string{"1,000", "100,000", "midpoint 350,000"}, []string{"round down to 300,000"}},
				{"unseen_slip_312000", "312000", []string{"300,000 and 400,000", "midpoint 350,000"}, []string{"instead of the nearest"}},
			},
		},
		// Group B: whole-number/zero fractions, named-digit vs named-place, zero-value disclosure,
		// decimal comparison first teaching move, decimal intro counts, subtraction and 4-digit/KP4 addition.
		{
			group: "B", conceptID: "arith.dec.compare", section: "KP1_tenths_vs_hundredths",
			question: "Compare 0.4 and 0.38. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)",
			expected: "greater than (>)",
			probes: []cueProbe{
				{"wrong_choice_B", "B", []string{"Line up the decimal points", "Which place is different first"}, []string{"greater", "less", "equal", ">", "<", "="}},
				{"wrong_choice_C", "C", []string{"Line up the decimal points", "Which place is different first"}, []string{"greater", "less", "equal", ">", "<", "="}},
			},
		},
		{
			group: "B", conceptID: "arith.dec.compare", section: "KP2_trailing_zero_equal",
			question: "Compare 0.5 and 0.50. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)",
			expected: "equal to (=)",
			probes: []cueProbe{
				{"wrong_choice_A", "A", []string{"zero at the end", "zero hundredths"}, []string{"greater", "less", "equal", ">", "<", "="}},
				{"wrong_choice_B", "B", []string{"zero at the end", "zero hundredths"}, []string{"greater", "less", "equal", ">", "<", "="}},
			},
		},
		{
			group: "B", conceptID: "arith.dec.compare", section: "KP2_leading_fractional_zero",
			question: "Compare 0.07 and 0.7. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)",
			expected: "less than (<)",
			probes: []cueProbe{
				{"wrong_choice_A", "A", []string{"just after the point", "zero tenths"}, []string{"greater", "less", "equal", ">", "<", "="}},
				{"wrong_choice_C", "C", []string{"just after the point", "zero tenths"}, []string{"greater", "less", "equal", ">", "<", "="}},
			},
		},
		{
			group: "B", conceptID: "arith.dec.compare", section: "KP3_different_whole_parts",
			question: "Compare 2.9 and 3.01. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)",
			expected: "less than (<)",
			probes: []cueProbe{
				{"wrong_choice_A", "A", []string{"Compare the ones place first", "2 ones versus 3 ones"}, []string{"greater", "less", "equal", ">", "<", "="}},
				{"wrong_choice_C", "C", []string{"Compare the ones place first", "2 ones versus 3 ones"}, []string{"greater", "less", "equal", ">", "<", "="}},
			},
		},
		{
			group: "B", conceptID: "arith.dec.intro", section: "KP2_hundredths_for_0_2",
			question: "How many hundredths equal 0.2? (enter a number)",
			expected: "20",
			probes: []cueProbe{
				{"slip_21_hundredths", "21", []string{"each tenth holds 10 hundredths", "2 tenths"}, []string{"20"}},
				{"ten_times_low_2", "2", []string{"2 tenths", "Multiply 2 by 10"}, []string{"20"}},
				{"ten_times_high_200", "200", []string{"not 100", "Multiply the tenths digit by 10"}, []string{"20"}},
			},
		},
		{
			group: "B", conceptID: "arith.dec.intro", section: "KP2_tenths_for_0_60",
			question: "How many tenths equal 0.60? (enter a number)",
			expected: "6",
			probes: []cueProbe{
				{"slip_7_tenths", "7", []string{"10 hundredths make 1 tenth", "60 hundredths"}, []string{"= 6", "is 6"}},
				{"ten_times_high_60", "60", []string{"60 hundredths", "Divide 60 by 10"}, []string{"= 6"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.single", section: "KP1_4_minus_3",
			question: "4 - 3 = ?",
			expected: "1",
			probes: []cueProbe{
				{"above_start_11", "11", []string{"leave more than 4", "count back 3"}, []string{"= 1"}},
				{"sum_trap_7", "7", []string{"adds 4 and 3", "take away 3"}, []string{"= 1"}},
				{"near_2", "2", []string{"Start at 4 and count back 3"}, []string{"= 1"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.double", section: "KP1_38_minus_18",
			question: "What is 38 - 18? (enter a number)",
			expected: "20",
			probes: []cueProbe{
				{"cross_ten_19", "19", []string{"8 in the ones place", "subtract 8 from 8"}, []string{"tens digit matches", "20"}},
				{"tens_slip_30", "30", []string{"ones digit matches", "tens column"}, []string{"20"}},
				{"above_start_45", "45", []string{"leave more than 38"}, []string{"20"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.double", section: "KP1_78_minus_30_contrast",
			question: "What is 78 - 30? (enter a number)",
			expected: "48",
			probes: []cueProbe{
				{"same_ten_49", "49", []string{"tens digit matches", "ones subtraction"}, []string{"48"}},
				{"unrelated_21", "21", []string{"Subtract the ones", "no trade"}, []string{"48"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.borrow", section: "KP1_35_minus_15_notrade",
			question: `\(35 - 15 = ?\)`,
			expected: "20",
			probes: []cueProbe{
				{"notrade_tens_30", "30", []string{"no trade needed", "3 tens minus 1 ten"}, []string{"1 tens", "20"}},
				{"equal_ones_19", "19", []string{"5 in the ones place", "no trade"}, []string{"20"}},
				{"unneeded_trade_10", "10", []string{"already cover 5 ones", "no trade"}, []string{"20"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.borrow", section: "KP1_41_minus_11_singular_grammar",
			question: `\(41 - 11 = ?\)`,
			expected: "30",
			probes: []cueProbe{
				{"singular_one_and_ten_40", "40", []string{"1 one already covers 1 one", "4 tens minus 1 ten"}, []string{"1 one already cover ", "1 tens", "30"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.borrow", section: "KP1_25_minus_18_single_digit_answer",
			question: `\(25 - 18 = ?\)`,
			expected: "7",
			probes: []cueProbe{
				{"single_digit_no_false_tens_match_3", "3", []string{"trade 1 ten for 10 ones"}, []string{"tens digit matches", "7"}},
			},
		},
		{
			group: "B", conceptID: "arith.sub.borrow", section: "KP1_52_minus_17_trade",
			question: `\(52 - 17 = ?\)`,
			expected: "35",
			probes: []cueProbe{
				{"unreduced_45", "45", []string{"reducing 5 tens by 1"}, []string{"35"}},
				{"other_trade_24", "24", []string{"trade 1 ten for 10 ones"}, []string{"35"}},
				{"above_start_60", "60", []string{"leave more than 52"}, []string{"35"}},
			},
		},
		{
			group: "B", conceptID: "arith.add.four_digit", section: "KP4_65070_plus_46650",
			question: "What is 65,070 + 46,650? (enter a number)",
			expected: "111720",
			probes: []cueProbe{
				{"zero_ones_111721", "111721", []string{"ones column", "both addends end in 0"}, []string{"111,720", "111720"}},
				{"extra_leading_digit", "1111720", []string{"highest place value", "different number of digits"}, []string{"0 + 0 = 0"}},
			},
		},
		{
			group: "B", conceptID: "arith.add.four_digit", section: "KP4_20000_plus_30000_notrade",
			question: "What is 20,000 + 30,000? (enter a number)",
			expected: "50000",
			probes: []cueProbe{
				{"legit_notrade_50100", "50100", []string{"hundreds place", "did not trade"}, []string{"50,000", "50000"}},
				{"zero_ones_50001", "50001", []string{"ones column", "both addends end in 0"}, []string{"50,000", "50000"}},
			},
		},
		{
			group: "B", conceptID: "frac.add.same", section: "KP1_exact_whole_3_8_plus_5_8",
			question: `\(\frac{3}{8} + \frac{5}{8} =\) ?`,
			expected: "1",
			probes: []cueProbe{
				{"wrong_int_2", "2", []string{"parts of size 1/8", "full wholes"}, []string{"Include the denominator", "as a fraction"}},
				{"raw_num_8", "8", []string{"8 counts parts of size 1/8", "group every 8 parts"}, []string{"= 1"}},
				{"unary_neg", "-1", []string{"positive amount"}, []string{"Include the denominator"}},
			},
		},
		{
			group: "B", conceptID: "frac.add.same", section: "KP1_true_frac_3_8_plus_2_8",
			question: `\(\frac{3}{8} + \frac{2}{8} =\) ?`,
			expected: "5/8",
			probes: []cueProbe{
				{"missing_den_5", "5", []string{"Include the denominator"}, []string{"5/8"}},
			},
		},
		{
			group: "B", conceptID: "frac.sub.same", section: "KP1_exact_zero_4_5_minus_4_5",
			question: `\(\frac{4}{5} - \frac{4}{5} =\) ?`,
			expected: "0",
			probes: []cueProbe{
				{"wrong_int_1", "1", []string{"4/5", "How many parts remain"}, []string{"Include the denominator", "= 0", "is 0"}},
			},
		},
		{
			group: "B", conceptID: "frac.sub.same", section: "KP1_exact_zero_5_10_minus_5_10",
			question: `\(\frac{5}{10} - \frac{5}{10} =\) ?`,
			expected: "0",
			probes: []cueProbe{
				{"wrong_int_1", "1", []string{"5/10", "How many parts remain"}, []string{"Include the denominator", "= 0", "is 0"}},
			},
		},
		{
			group: "B", conceptID: "frac.mult.whole", section: "KP2_exact_whole_5_10_times_4",
			question: `\(\frac{5}{10} \times 4 =\) ?`,
			expected: "2",
			probes: []cueProbe{
				{"wrong_int_3", "3", []string{"4 equal groups", "full wholes (10/10 each)"}, []string{"Include denominator", "= 2"}},
				{"raw_num_20_preserved", "20", []string{"Keep the denominator 10 under your numerator"}, []string{"= 2"}},
				{"unary_neg", "-2", []string{"positive amount"}, []string{"Include denominator"}},
			},
		},
		{
			group: "B", conceptID: "frac.mult.whole", section: "KP2_exact_whole_9_times_2_6",
			question: `\(9 \times \frac{2}{6} =\) ?`,
			expected: "3",
			probes: []cueProbe{
				{"wrong_int_4", "4", []string{"9 equal groups", "full wholes (6/6 each)"}, []string{"Include denominator", "= 3"}},
			},
		},
		{
			group: "B", conceptID: "frac.mult.whole", section: "KP3_ribbon_4_times_3_12",
			question: `You cut 4 matching ribbon strips that are each \(\frac{3}{12}\) yard long. What is the total length in yards?`,
			expected: "1",
			probes: []cueProbe{
				{"wrong_int_2", "2", []string{"4 equal groups", "full wholes (12/12 each)"}, []string{"Include denominator", "= 1"}},
			},
		},
		{
			group: "B", conceptID: "frac.mult.whole", section: "KP2_true_frac_4_times_2_5",
			question: `\(4 \times \frac{2}{5} =\) ?`,
			expected: "8/5",
			probes: []cueProbe{
				{"wrong_int_3", "3", []string{"Include denominator 5"}, []string{"8/5"}},
				{"raw_num_8", "8", []string{"Keep the denominator 5 under your numerator"}, []string{"8/5"}},
			},
		},
		{
			group: "B", conceptID: "arith.place.hundreds", section: "KP1_named_digit_381",
			question: "In the number 381, what is the value of the digit 3?",
			expected: "300",
			probes: []cueProbe{
				{"alt_80_named_digit", "80", []string{"which place the digit 3 sits in within 381"}, []string{"asked place", "300"}},
				{"digit_itself_3", "3", []string{"3 is the digit itself"}, []string{"300"}},
				{"place_unit_100", "100", []string{"100 is the place unit"}, []string{"300"}},
			},
		},
		{
			group: "B", conceptID: "arith.place.hundreds", section: "KP1_named_digit_zero_508",
			question: "In the number 508, what is the value of the digit 0?",
			expected: "0",
			probes: []cueProbe{
				{"zero_digit_no_value_leak", "10", []string{"which place the digit 0 sits in within 508"}, []string{"always has value 0", "has value 0", "equals 0"}},
			},
		},
		{
			group: "B", conceptID: "arith.place.millions", section: "KP1_named_place_zero_tens",
			question: "In the number 4,627,604, what is the value of the digit in the tens place? (enter a number)",
			expected: "0",
			probes: []cueProbe{
				{"zero_tens_no_leak", "1", []string{"Locate the tens place in 4,627,604"}, []string{"value 0", "value is 0", "digit 0", "is 0", "equals 0", "zero", "always has"}},
			},
		},
		{
			group: "B", conceptID: "arith.place.millions", section: "KP1_named_place_zero_ones",
			question: "In the number 5,763,370, what is the value of the digit in the ones place? (enter a number)",
			expected: "0",
			probes: []cueProbe{
				{"zero_ones_no_leak", "1", []string{"Locate the ones place in 5,763,370"}, []string{"value 0", "value is 0", "digit 0", "is 0", "equals 0", "zero", "always has"}},
			},
		},
		{
			group: "B", conceptID: "arith.place.thousands", section: "KP2_ratio_no_lookup_table",
			question: "Compare the digit 7 in 8,792 and in 3,978. How many times as great is the value of the 7 in 8,792 as in 3,978? (enter a number)",
			expected: "10",
			probes: []cueProbe{
				{"ratio_100_no_table", "100", []string{"what each 7 is worth", "place-value steps", "fit in the larger"}, []string{"1 step is 10", "2 steps is 100", "3 steps is 1,000"}},
			},
		},
		{
			group: "B", conceptID: "arith.place.thousands", section: "KP2_ten_times_explicit_kept",
			question: "In 6,519, what is the value of a digit 5 that is 10 times as great as the 5 shown here? (enter a number)",
			expected: "5000",
			probes: []cueProbe{
				{"ten_times_explicit", "50", []string{"multiply by 10"}, []string{"5,000", "5000"}},
			},
		},
	}

	for _, entry := range sectionEntries {
		t.Run(entry.group+"_"+entry.conceptID+"_"+entry.section, func(t *testing.T) {
			checkSentinelCase(t, eng, sentinelCase{
				ID: entry.section + "_OK", ConceptID: entry.conceptID,
				Question: entry.question, Expected: entry.expected, Submitted: entry.expected,
				ExpectCorrect: true, ExpectEmptyDiagnosis: true,
			})
			for _, p := range entry.probes {
				res := eng.GradeAnswerForQuestion(entry.conceptID, entry.question, entry.expected, p.submitted)
				if res.Correct {
					t.Fatalf("%s/%s: miss %q scored correct", entry.section, p.label, p.submitted)
				}
				if strings.TrimSpace(res.Diagnosis) == "" {
					t.Fatalf("%s/%s: miss %q fell through to bare verdict/solution (empty Diagnosis)", entry.section, p.label, p.submitted)
				}
				checkSentinelCase(t, eng, sentinelCase{
					ID: entry.section + "_" + p.label, ConceptID: entry.conceptID,
					Question: entry.question, Expected: entry.expected, Submitted: p.submitted,
					Required: p.required, Forbidden: p.forbidden,
				})
			}
		})
	}

	t.Run("D_tilted_lines", func(t *testing.T) {
		for i := 0; i < 500; i++ {
			p, err := reg.GenerateContext("geo.basic.points_lines", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(41100 + i)})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(p.Question, "tilt slightly toward each other") {
				continue
			}
			if !strings.Contains(p.Answer, "extending both lines") || !strings.Contains(p.Explanation, "toward each other") || !strings.Contains(p.Explanation, "can be parallel") {
				t.Fatalf("distinguish two lines tilting toward each other from parallel tilted lines: %q", p.Explanation)
			}
			return
		}
		t.Fatal("no tilted-segment case generated")
	})
	t.Run("D_angle_options", func(t *testing.T) {
		// Select the actual shuffled option, not a hand-built answer string.
		// Tapping a letter and submitting its text must give the same hint.
		const id = "geo.basic.angles"
		counts := map[string]int{}
		for i := 0; i < 180; i++ {
			p, err := reg.GenerateContext(id, generator.GeneratorContext{KPOrdinal: 2, Seed: int64(38700 + i)})
			if err != nil {
				t.Fatal(err)
			}
			kind, word := "arms", "direction"
			stem := generator.QuestionStem(p.Question)
			switch {
			case strings.Contains(stem, "degrees wider"):
				kind, word = "wider", "wider"
			case strings.Contains(stem, "degrees closer"):
				kind, word = "closer", "closer"
			case !strings.Contains(stem, "without"):
				t.Fatal(stem)
			}
			if counts[kind] >= 6 {
				continue
			}
			options := generator.ChoiceOptions(p.Question)
			if len(options) != 4 {
				t.Fatalf("expected four choices for %q", stem)
			}
			for letter, chosen := range options {
				card := eng.GradeAnswerForQuestion(id, p.Question, p.Answer, letter)
				text := eng.GradeAnswerForQuestion(id, p.Question, p.Answer, chosen)
				ok := chosen == p.Answer
				cue := strings.ToLower(card.Diagnosis)
				if card.Correct != ok || text.Correct != ok || card.Diagnosis != text.Diagnosis || (ok && cue != "") {
					t.Fatalf("inconsistent option %s %q on %s: %q vs %q", letter, chosen, stem, card.Diagnosis, text.Diagnosis)
				}
				if !ok && (!strings.Contains(cue, word) || !strings.Contains(cue, "opening") || strings.Contains(cue, p.Answer) || strings.Contains(cue, "same degree measure") || strings.Contains(cue, "never changes the amount of turn")) {
					t.Fatalf("check %s cue on %q with %q: %q", kind, stem, chosen, cue)
				}
			}
			counts[kind]++
			if counts["arms"] == 6 && counts["wider"] == 6 && counts["closer"] == 6 {
				break
			}
		}
		if counts["arms"] != 6 || counts["wider"] != 6 || counts["closer"] != 6 {
			t.Fatalf("incomplete angle-change coverage %v", counts)
		}
	})
	// A first hint asks the child to test the diagram. The reason in the
	// correct choice still belongs in the worked solution, not in that hint.
	for _, ex := range []struct {
		id, concept, stem, move string
		kp                      int
		avoid                   []string
	}{
		{"two_right", "geo.triangle.types", "two right (90-degree)", "meet", 1, []string{"parallel", "never", "cannot meet", "can't meet", "do not meet", "obtuse"}},
		{"two_obtuse", "geo.triangle.types", "two obtuse angles", "meet", 1, []string{"outward", "apart", "never", "cannot meet", "can't meet", "do not meet", "parallel"}},
		{"one_right", "geo.triangle.types", "what must be true about its other two angles", "square corner", 1, []string{"acute", "less than", "parallel", "never meet"}},
		{"equilateral", "geo.triangle.types", "Can an equilateral", "equal", 1, []string{"acute", "impossible"}},
		{"tilted", "geo.basic.points_lines", "Are the lines parallel?", "gap", 2, []string{"square corner", "will meet", "makes them cross"}},
		{"crossing", "geo.basic.points_lines", "Are they perpendicular?", "square corner", 2, []string{"parallel", "must form", "not perpendicular"}},
	} {
		t.Run("D_reason_"+ex.id, func(t *testing.T) {
			for i := 0; i < 500; i++ {
				p, err := reg.GenerateContext(ex.concept, generator.GeneratorContext{KPOrdinal: ex.kp, Seed: int64(61400 + i)})
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(generator.QuestionStem(p.Question), ex.stem) {
					continue
				}
				options := generator.ChoiceOptions(p.Question)
				if len(options) != 4 || p.Explanation == "" {
					t.Fatalf("incomplete item: %+v", p)
				}
				right := 0
				for letter, choice := range options {
					res := eng.GradeAnswerForQuestion(ex.concept, p.Question, p.Answer, letter)
					typed := eng.GradeAnswerForQuestion(ex.concept, p.Question, p.Answer, choice)
					if res.Correct != (choice == p.Answer) || res.Correct != typed.Correct || res.Diagnosis != typed.Diagnosis {
						t.Fatalf("choice mismatch %s %q: %+v / %+v", letter, choice, res, typed)
					}
					if res.Correct {
						right++
						if res.Diagnosis != "" {
							t.Errorf("hint on a correct answer: %q", res.Diagnosis)
						}
						continue
					}
					cue := strings.ToLower(res.Diagnosis)
					for _, word := range ex.avoid {
						if strings.Contains(cue, word) {
							t.Errorf("%s hint gives or confuses the reasoning (%s): %q", letter, word, cue)
							break
						}
					}
					if !strings.Contains(cue, ex.move) || strings.Contains(cue, "180") || (ex.id != "equilateral" && !strings.Contains(cue, "?")) {
						t.Errorf("%s missing a usable geometry question: %q", letter, cue)
					}
				}
				if right != 1 {
					t.Fatalf("%d correct choices", right)
				}
				return
			}
			t.Fatalf("no generated example of %q", ex.stem)
		})
	}
	t.Run("D_money_count_up", func(t *testing.T) {
		const id = "arith.money.change"
		// The same cents on several choices force a whole-dollar check.
		// Naming the exact difference would identify the keyed choice.
		for _, ex := range []struct{ stem, answer, high, low string }{
			{"A compass costs \\$6.35.", "3.65", "4.65", "2.65"},
			{"A pen costs \\$2.15 and a book costs \\$3.85.", "4.00", "5.00", "3.00"},
		} {
			q := fmt.Sprintf("%s Paid with a \\$10.00 bill, how much change should be returned?\n\nA) \\$%s\nB) \\$%s\nC) \\$%s\nD) \\$1.55", ex.stem, ex.high, ex.answer, ex.low)
			key := "\\$" + ex.answer
			hi := eng.GradeAnswerForQuestion(id, q, key, "A")
			lo := eng.GradeAnswerForQuestion(id, q, key, "C")
			ok := eng.GradeAnswerForQuestion(id, q, key, "B")
			cue := strings.ToLower(hi.Diagnosis)
			if !ok.Correct || hi.Correct || lo.Correct || hi.Diagnosis != lo.Diagnosis || !strings.Contains(cue, "price") || !strings.Contains(cue, "whole dollars") || !strings.Contains(cue, "?") || strings.Contains(cue, ex.answer) || strings.Contains(cue, "$1") {
				t.Errorf("%s compare both change hints: %q / %q", ex.stem, hi.Diagnosis, lo.Diagnosis)
			}
		}
		const q = "An item costs \\$3.65 and is paid for with a \\$5.00 bill. What is the change in total cents? (enter a whole number of cents)"
		for _, sub := range []string{"35", "235"} {
			res := eng.GradeAnswerForQuestion(id, q, "135", sub)
			cue := strings.ToLower(res.Diagnosis)
			if res.Correct || !strings.Contains(cue, "whole dollars") || !strings.Contains(cue, "?") || strings.Contains(cue, "$1.00") || strings.Contains(cue, "100 cents") || strings.Contains(cue, "135") {
				t.Errorf("whole-dollar count from %s: %q", sub, cue)
			}
		}
	})
	t.Run("D_plot_units", func(t *testing.T) {
		// Equal stack heights need not mean equal total lengths. Only stack
		// totals require repeating the measurement for every mark.
		const id = "stat.data.line_plot"
		const plot = "Line plot (ribbon strips in feet, scale 0 to 1 by 1/8): 1/8: XX | 2/8: XX | 3/8: XX | 5/8: XX | 1: XX. "
		for _, ex := range []struct {
			question, key, low, high, move string
			stack                          bool
		}{
			{"What is the difference between the total length of all strips at 1/8 foot and the total length of all strips at 5/8 foot?", "1", "0", "1 1/2", "subtract", true},
			{"What is the combined total length of all strips at 5/8 foot and all strips at 1/8 foot?", "1 1/2", "3/4", "4", "add the two totals", true},
			{"What is the total length of all strips that measure 5/8 foot?", "1 1/4", "5/8", "2", "add", true},
			{"What is the total length of all strips that measure 1 foot?", "2", "1", "3", "add", true},
			{"What is the difference between the longest and shortest strips, in feet?", "7/8", "0", "1", "plotted length", false},
			{"How many strips measure 1/8 foot?", "2", "1", "8", "count", false},
		} {
			q := plot + ex.question
			if !eng.GradeAnswerForQuestion(id, q, ex.key, ex.key).Correct {
				t.Fatalf("correct plot answer rejected: %q", q)
			}
			for _, sub := range []string{ex.low, ex.high} {
				miss := eng.GradeAnswerForQuestion(id, q, ex.key, sub)
				hint := strings.ToLower(miss.Diagnosis)
				repeat := strings.Contains(hint, "once for each x") || strings.Contains(hint, "once for every x")
				weights := repeat && strings.Contains(hint, "length") && strings.Contains(hint, "tick")
				// At a unit tick the number of marks is also the length in those units.
				if strings.Contains(ex.question, "measure 1 foot") && (strings.Contains(hint, "fractional") || strings.Contains(hint, "not just the count")) {
					t.Errorf("whole tick described incorrectly for %q answered %s: %q", ex.question, sub, hint)
				}
				if miss.Correct || weights != ex.stack || !strings.Contains(hint, ex.move) || strings.Contains(hint, "adding its x-marks") || strings.Contains(hint, "plotted x-mark") {
					t.Errorf("check count versus length for %q answered %s: %q", ex.question, sub, hint)
				}
			}
		}
	})
	t.Run("D_cash_bridge", func(t *testing.T) {
		// When the bill is the next dollar the bridge IS the final answer.
		// A worked bridge remains useful if there are whole dollars to add.
		const id = "arith.money.change"
		for _, ex := range []struct {
			price, bill, correct, submitted int
			want                            string
		}{
			{1932, 20, 68, 78, "how many cents"}, {1984, 20, 16, 6, "how many cents"},
			{411, 5, 89, 79, "how many cents"}, {105, 2, 95, 105, "price"},
			{220, 5, 280, 290, "20 + 80"}, {762, 10, 238, 228, "62 + 38"},
		} {
			q := fmt.Sprintf("An item costs \\$%d.%02d and is paid for with a \\$%d.00 bill. What is the change in total cents? (enter a whole number of cents)", ex.price/100, ex.price%100, ex.bill)
			expected := strconv.Itoa(ex.correct)
			ok := eng.GradeAnswerForQuestion(id, q, expected, expected)
			miss := eng.GradeAnswerForQuestion(id, q, expected, strconv.Itoa(ex.submitted))
			if ex.bill*100-ex.price != ex.correct || !ok.Correct || miss.Correct || !strings.Contains(strings.ToLower(miss.Diagnosis), ex.want) || strings.Contains(miss.Diagnosis, expected+" cents") || strings.Contains(miss.Diagnosis, "+ "+expected+" =") {
				t.Errorf("check bridge %q, %d: %q", q, ex.submitted, miss.Diagnosis)
			}
		}
	})
	// A useful next move is not evidence of a particular misconception.
	// These unrelated slips must stay out of the parent's diagnosis history.
	for _, tc := range []struct {
		id, q, expected, submitted, want, avoid string
	}{
		{"arith.add.carry", "$45 + 78 = ?$", "123", "133", "5 + 8", "123"},
		{"arith.add.carry", "$24 + 35 = ?$", "59", "49", "4 + 5", "59"},
		{"arith.mult.tables", "What is 5 × 6? (enter a number)", "30", "24", "jump", "30"},
		{"arith.mult.2_5_10", `\(10 \times 12 = ?\)`, "120", "90", "12 jumps of 10", "120"},
		{"arith.mult.two_by_two", "A workshop packs 25 crates with 15 lanterns in each crate. Round each factor to the nearest ten to estimate the total number of lanterns. (enter a number)", "600", "580", "halfway", "closer"},
		{"arith.div.interpret_remainder", "You have 33 campers. Each van holds 7 campers. How many vans are needed to hold all of them?", "5", "3", "if so", "try one fewer"},
		{"arith.word.multi_step", "Two boats bring 11 fish and 14 fish. Crew members pack 4 fish into each crate. How many crates are needed to pack ALL of the fish? (enter a number)", "7", "5", "if so", "try one fewer"},
	} {
		t.Run("strategy_"+tc.id, func(t *testing.T) {
			r := eng.GradeAnswerForQuestion(tc.id, tc.q, tc.expected, tc.submitted)
			cue := strings.ToLower(r.Feedback)
			if r.Correct || r.Diagnosis != "" || !strings.Contains(cue, tc.want) || strings.Contains(cue, tc.avoid) {
				t.Fatalf("%s %s: unexpected diagnosis %q or feedback %q", tc.q, tc.submitted, r.Diagnosis, r.Feedback)
			}
			if off := engOff.GradeAnswerForQuestion(tc.id, tc.q, tc.expected, tc.submitted); strings.Contains(strings.ToLower(off.Feedback), tc.want) {
				t.Fatalf("Grade 4 feedback active with flag off: %q", off.Feedback)
			}
		})
	}
	// Probe all 25 numeric sections where actual submissions returned a bare verdict.
	// Require gradeable draws per section, even if another form shares a concept.
	for _, pool := range []struct {
		concept  string
		sections []int
	}{
		{"arith.div.basic", []int{1}}, {"arith.div.interpret_remainder", []int{1, 2}},
		{"arith.div.long", []int{1, 2, 3}}, {"arith.div.partial_quotients", []int{1, 3}},
		{"arith.mult.2_5_10", []int{1}}, {"arith.mult.tables", []int{1}},
		{"arith.mult.area_model", []int{1, 2}}, {"arith.mult.triple", []int{1, 2, 3}},
		{"arith.mult.two_by_two", []int{1, 2, 3}}, {"arith.order_ops.basic", []int{1}},
		{"arith.word.comparison", []int{1, 2, 3}}, {"arith.word.multi_step", []int{1, 2, 3}},
	} {
		for _, kp := range pool.sections {
			t.Run(fmt.Sprintf("C_generated_%s_KP%d", pool.concept, kp), func(t *testing.T) {
				probes := 0
				for i := 0; i < 80 && probes < 12; i++ {
					p, err := reg.GenerateContext(pool.concept, generator.GeneratorContext{KPOrdinal: kp, Seed: int64(96800 + kp*100 + i)})
					if err != nil {
						t.Fatal(err)
					}
					key, err := strconv.Atoi(strings.ReplaceAll(p.Answer, ",", ""))
					if err != nil {
						continue
					}
					if ok := eng.GradeAnswerForQuestion(pool.concept, p.Question, p.Answer, p.Answer); !ok.Correct || ok.Diagnosis != "" {
						t.Fatalf("key failed on %q with %q", p.Question, p.Answer)
					}
					for _, n := range []int{key + 1, key + 10} {
						result := eng.GradeAnswerForQuestion(pool.concept, p.Question, p.Answer, strconv.Itoa(n))
						cue := strings.TrimSpace(result.Diagnosis)
						if cue == "" {
							cue = strings.TrimSpace(result.Feedback)
						}
						if result.Correct || cue == "" || strings.HasPrefix(cue, "Incorrect") || strings.Contains(cue, "parse") {
							t.Fatalf("first move missing on %q with %d (key %q)", p.Question, n, p.Answer)
						}
					}
					probes++
				}
				if probes != 12 {
					t.Fatalf("needed 12 numeric prompts, got %d", probes)
				}
			})
		}
	}
	// Accepted whole/fraction equivalents and unary signs must stay green alongside the repaired cues.
	for _, eq := range []struct{ cid, q, exp, sub string }{
		{"frac.add.same", `\(\frac{3}{8} + \frac{5}{8} =\) ?`, "1", "8/8"},
		{"frac.add.same", `\(\frac{3}{8} + \frac{5}{8} =\) ?`, "1", "+1"},
		{"frac.sub.same", `\(\frac{4}{5} - \frac{4}{5} =\) ?`, "0", "0"},
		{"frac.sub.same", `\(\frac{4}{5} - \frac{4}{5} =\) ?`, "0", "0/5"},
		{"frac.mult.whole", `\(\frac{5}{10} \times 4 =\) ?`, "2", "20/10"},
		{"frac.mult.whole", `\(4 \times \frac{5}{10} =\) ?`, "2", "+2"},
		{"arith.dec.compare", "Compare 0.4 and 0.38. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)", "greater than (>)", ">"},
	} {
		if res := eng.GradeAnswerForQuestion(eq.cid, eq.q, eq.exp, eq.sub); !res.Correct || res.Diagnosis != "" {
			t.Fatalf("accepted equivalent %s %q -> %q failed: %+v", eq.cid, eq.q, eq.sub, res)
		}
	}

	// Live generated sweep on arith.estimate.sum KP 1 (add) and KP 2 (subtract)
	// verifying unseen non-hundred misses never drop to a bare solution.
	for _, kp := range []int{1, 2} {
		wantOp := "add"
		if kp == 2 {
			wantOp = "subtract"
		}
		for i := 0; i < 12; i++ {
			p, err := reg.GenerateContext("arith.estimate.sum", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(88000 + kp*100 + i)})
			if err != nil {
				t.Fatal(err)
			}
			exp, err := strconv.Atoi(p.Answer)
			if err != nil {
				t.Fatalf("non-integer estimate answer %q", p.Answer)
			}
			a, errA := strconv.Atoi(p.Facts["a"])
			b, errB := strconv.Atoi(p.Facts["b"])
			if errA != nil || errB != nil {
				t.Fatalf("missing a/b facts on %q: %+v", p.Question, p.Facts)
			}
			exact := a + b
			if kp == 2 {
				exact = a - b
			}
			if okRes := eng.GradeAnswerForQuestion("arith.estimate.sum", p.Question, p.Answer, p.Answer); !okRes.Correct || okRes.Diagnosis != "" {
				t.Fatalf("generated KP%d correct %q failed: %+v", kp, p.Answer, okRes)
			}
			missVal := exp + 1
			if missVal == exact {
				missVal = exp + 2
			}
			nearMiss := strconv.Itoa(missVal)
			res := eng.GradeAnswerForQuestion("arith.estimate.sum", p.Question, p.Answer, nearMiss)
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("generated KP%d miss %s on %q fell through to bare solution: %+v", kp, nearMiss, p.Question, res)
			}
			if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
				t.Fatalf("generated KP%d miss %s inferred intent %q: %q", kp, nearMiss, bad, res.Diagnosis)
			}
			low := strings.ToLower(res.Diagnosis)
			if !strings.Contains(low, "00") || !strings.Contains(low, "last two digits") || !strings.Contains(low, wantOp) {
				t.Fatalf("generated KP%d miss %s cue incomplete: %q", kp, nearMiss, res.Diagnosis)
			}
			if strings.Contains(res.Diagnosis, p.Answer) {
				t.Fatalf("generated KP%d miss %s leaked estimate %s: %q", kp, nearMiss, p.Answer, res.Diagnosis)
			}
		}
	}

	// Bounded Group B generated sweeps across active sections and KP 0 default
	// pools with explicit eligible input counts so skips can never pass.
	eligibleB := 0

	// B-1. arith.dec.compare across KP 0, 1, 2, 3: every miss surfaces the
	// generator's exact first teaching move (matching Explanation prefix so UI
	// renders and speaks it once) without leaking the comparison sign or word.
	decTrail, decDiffOnes, decZeroTenths, decPlace := 0, 0, 0, 0
	for _, kp := range []int{0, 1, 2, 3} {
		draws := 24
		if kp == 2 || kp == 3 {
			draws = 80
		}
		for i := 0; i < draws; i++ {
			if kp == 2 && i >= 24 && decTrail >= 4 && decZeroTenths >= 4 {
				break
			}
			if kp == 3 && i >= 24 && decDiffOnes >= 4 && decPlace >= 4 {
				break
			}
			p, err := reg.GenerateContext("arith.dec.compare", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(91000 + kp*100 + i)})
			if err != nil {
				t.Fatal(err)
			}
			if okRes := eng.GradeAnswerForQuestion("arith.dec.compare", p.Question, p.Answer, p.Answer); !okRes.Correct || okRes.Diagnosis != "" {
				t.Fatalf("dec.compare KP%d correct %q failed: %+v", kp, p.Answer, okRes)
			}
			wrongPick := "A"
			if strings.HasPrefix(p.Answer, "greater") {
				wrongPick = "B"
			}
			res := eng.GradeAnswerForQuestion("arith.dec.compare", p.Question, p.Answer, wrongPick)
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("dec.compare KP%d bare verdict on %q: %+v", kp, p.Question, res)
			}
			if !strings.HasPrefix(p.Explanation, res.Diagnosis) {
				t.Fatalf("dec.compare KP%d diagnosis must match generator first-move prefix for single-render dedup: diag=%q expl=%q", kp, res.Diagnosis, p.Explanation)
			}
			if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
				t.Fatalf("dec.compare KP%d inferred intent %q: %q", kp, bad, res.Diagnosis)
			}
			lowD := strings.ToLower(res.Diagnosis)
			for _, forbid := range []string{">", "<", "=", "greater", "less", "equal"} {
				if strings.Contains(lowD, forbid) {
					t.Fatalf("dec.compare KP%d leaked %q in first cue: %q", kp, forbid, res.Diagnosis)
				}
			}
			switch {
			case strings.Contains(lowD, "zero at the end"):
				decTrail++
			case strings.Contains(lowD, "ones place first"):
				decDiffOnes++
			case strings.Contains(lowD, "zero tenths"):
				decZeroTenths++
			case strings.Contains(lowD, "line up the decimal points"):
				decPlace++
			}
			eligibleB++
		}
	}
	if decTrail < 4 || decDiffOnes < 4 || decZeroTenths < 4 || decPlace < 4 {
		t.Fatalf("dec.compare sweep missed required facets: trail=%d diffOnes=%d zeroTenths=%d place=%d", decTrail, decDiffOnes, decZeroTenths, decPlace)
	}

	// B-2. arith.dec.intro KP 2 ("How many hundredths/tenths"): separate nonzero minima per sub-form.
	decIntroHund, decIntroTenth := 0, 0
	for i := 0; i < 240 && (decIntroHund < 6 || decIntroTenth < 6); i++ {
		p, err := reg.GenerateContext("arith.dec.intro", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(92000 + i)})
		if err != nil {
			t.Fatal(err)
		}
		isHund := strings.Contains(p.Question, "How many hundredths equal 0.")
		isTenth := strings.Contains(p.Question, "How many tenths equal 0.")
		if !isHund && !isTenth {
			continue
		}
		if isHund && decIntroHund >= 6 {
			continue
		}
		if isTenth && decIntroTenth >= 6 {
			continue
		}
		exp, err := strconv.Atoi(strings.TrimSpace(p.Answer))
		if err != nil {
			continue
		}
		if isHund {
			decIntroHund++
		} else {
			decIntroTenth++
		}
		eligibleB++
		res := eng.GradeAnswerForQuestion("arith.dec.intro", p.Question, p.Answer, strconv.Itoa(exp+1))
		if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
			t.Fatalf("dec.intro KP2 bare verdict on %q ans=%d: %+v", p.Question, exp+1, res)
		}
		if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
			t.Fatalf("dec.intro KP2 inferred intent %q: %q", bad, res.Diagnosis)
		}
	}
	if decIntroHund < 6 || decIntroTenth < 6 {
		t.Fatalf("insufficient dec.intro KP2 draws: hundredths=%d tenths=%d", decIntroHund, decIntroTenth)
	}

	// B-3. arith.sub.single, arith.sub.double, arith.sub.borrow across KP 0..2:
	// above-start, decade-crossing and no-trade/trade slips never return bare verdicts.
	subSingleCount, subDoubleCount, subBorrowTrade, subBorrowNoTrade := 0, 0, 0, 0
	for _, kp := range []int{0, 1} {
		for i := 0; i < 10; i++ {
			p, err := reg.GenerateContext("arith.sub.single", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(92500 + kp*50 + i)})
			if err != nil {
				t.Fatal(err)
			}
			exp, err := strconv.Atoi(strings.TrimSpace(p.Answer))
			if err != nil {
				t.Fatal(err)
			}
			a, _ := strconv.Atoi(p.Facts["a"])
			subSingleCount++
			eligibleB++
			res := eng.GradeAnswerForQuestion("arith.sub.single", p.Question, p.Answer, strconv.Itoa(a+7))
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("sub.single KP%d bare verdict on %q ans=%d: %+v", kp, p.Question, a+7, res)
			}
			if exp+3 != a && exp+3 != a+7 {
				res2 := eng.GradeAnswerForQuestion("arith.sub.single", p.Question, p.Answer, strconv.Itoa(exp+3))
				if res2.Correct || strings.TrimSpace(res2.Diagnosis) == "" {
					t.Fatalf("sub.single KP%d bare verdict on %q ans=%d: %+v", kp, p.Question, exp+3, res2)
				}
			}
		}
	}
	for _, kp := range []int{0, 1, 2} {
		for i := 0; i < 10; i++ {
			p, err := reg.GenerateContext("arith.sub.double", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(92800 + kp*50 + i)})
			if err != nil {
				t.Fatal(err)
			}
			exp, err := strconv.Atoi(strings.TrimSpace(p.Answer))
			if err != nil {
				t.Fatal(err)
			}
			subDoubleCount++
			for _, miss := range []int{exp - 1, exp + 10, exp + 13} {
				if miss < 0 || miss == exp {
					continue
				}
				eligibleB++
				res := eng.GradeAnswerForQuestion("arith.sub.double", p.Question, p.Answer, strconv.Itoa(miss))
				if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
					t.Fatalf("sub.double KP%d bare verdict on %q ans=%d: %+v", kp, p.Question, miss, res)
				}
				if miss/10 != exp/10 && strings.Contains(res.Diagnosis, "tens digit matches") {
					t.Fatalf("sub.double KP%d falsely claimed tens digit matches on %q ans=%d: %q", kp, p.Question, miss, res.Diagnosis)
				}
			}
		}
	}
	for i := 0; i < 300 && (subBorrowTrade < 10 || subBorrowNoTrade < 6); i++ {
		kp := i % 2
		p, err := reg.GenerateContext("arith.sub.borrow", generator.GeneratorContext{KPOrdinal: kp, Difficulty: 0.5, Seed: int64(93200 + i)})
		if err != nil {
			t.Fatal(err)
		}
		a, errA := strconv.Atoi(p.Facts["a"])
		b, errB := strconv.Atoi(p.Facts["b"])
		exp, errE := strconv.Atoi(strings.TrimSpace(p.Answer))
		if errA != nil || errB != nil || errE != nil {
			continue
		}
		if a%10 < b%10 {
			subBorrowTrade++
		} else {
			subBorrowNoTrade++
		}
		for _, miss := range []int{exp + 10, exp + 4} {
			eligibleB++
			res := eng.GradeAnswerForQuestion("arith.sub.borrow", p.Question, p.Answer, strconv.Itoa(miss))
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("sub.borrow KP%d bare verdict on %q ans=%d: %+v", kp, p.Question, miss, res)
			}
		}
	}
	if subSingleCount < 16 || subDoubleCount < 24 || subBorrowTrade < 10 || subBorrowNoTrade < 6 {
		t.Fatalf("insufficient subtraction coverage: single=%d double=%d borrowTrade=%d borrowNoTrade=%d",
			subSingleCount, subDoubleCount, subBorrowTrade, subBorrowNoTrade)
	}

	// B-4. arith.add.four_digit KP 4: both addends ending in 0 + extra leading digit.
	zeroOnesAdd4 := 0
	for i := 0; i < 4000 && zeroOnesAdd4 < 6; i++ {
		p, err := reg.GenerateContext("arith.add.four_digit", generator.GeneratorContext{KPOrdinal: 4, Seed: int64(93600 + i)})
		if err != nil {
			t.Fatal(err)
		}
		a, errA := strconv.Atoi(p.Facts["a"])
		b, errB := strconv.Atoi(p.Facts["b"])
		exp, errE := strconv.Atoi(strings.TrimSpace(p.Answer))
		if errA != nil || errB != nil || errE != nil {
			continue
		}
		if a%10 != 0 || b%10 != 0 {
			continue
		}
		zeroOnesAdd4++
		eligibleB += 2
		res := eng.GradeAnswerForQuestion("arith.add.four_digit", p.Question, p.Answer, strconv.Itoa(exp+1))
		if res.Correct || strings.TrimSpace(res.Diagnosis) == "" || !strings.Contains(res.Diagnosis, "both addends end in 0") {
			t.Fatalf("add.four_digit KP4 zero-ones miss failed on %q ans=%d: %+v", p.Question, exp+1, res)
		}
		resLead := eng.GradeAnswerForQuestion("arith.add.four_digit", p.Question, p.Answer, "1"+p.Answer)
		if resLead.Correct || strings.TrimSpace(resLead.Diagnosis) == "" || strings.Contains(resLead.Diagnosis, "0 + 0 = 0") {
			t.Fatalf("add.four_digit KP4 extra-leading-digit failed on %q: %+v", p.Question, resLead)
		}
	}
	if zeroOnesAdd4 < 6 {
		t.Fatalf("insufficient arith.add.four_digit KP4 both-end-in-zero samples: %d", zeroOnesAdd4)
	}

	// B-5. Whole/zero vs true-fraction integer cues across frac.add.same, frac.sub.same and frac.mult.whole
	// with independent per-pool bounds and nonzero minima so no pool can be skipped.
	for specIdx, spec := range []struct {
		cid      string
		kp       int
		minWhole int
		minTrue  int
	}{
		{"frac.add.same", 1, 4, 8},
		{"frac.sub.same", 1, 4, 8},
		{"frac.mult.whole", 2, 4, 8},
		{"frac.mult.whole", 3, 4, 8},
		{"frac.mult.whole", 0, 4, 8},
	} {
		poolWhole, poolTrue := 0, 0
		for i := 0; i < 400 && (poolWhole < spec.minWhole || poolTrue < spec.minTrue); i++ {
			p, err := reg.GenerateContext(spec.cid, generator.GeneratorContext{KPOrdinal: spec.kp, Seed: int64(94000 + specIdx*1000 + i)})
			if err != nil {
				t.Fatal(err)
			}
			expInt, isInt := strconv.Atoi(strings.TrimSpace(p.Answer))
			if isInt == nil {
				if strings.Contains(p.Question, "replaces the question mark") {
					continue
				}
				if poolWhole >= spec.minWhole {
					continue
				}
				poolWhole++
				eligibleB++
				wrongInt := expInt + 1
				outNum, hasOutNum := 0, false
				if wStr, ok := p.Facts["out_num"]; ok {
					if v, errN := strconv.Atoi(wStr); errN == nil && v > 0 {
						outNum, hasOutNum = v, true
					}
				} else if wStr, ok := p.Facts["raw_num"]; ok {
					if v, errN := strconv.Atoi(wStr); errN == nil && v > 0 {
						outNum, hasOutNum = v, true
					}
				}
				if hasOutNum && wrongInt == outNum {
					wrongInt++
				}
				res := eng.GradeAnswerForQuestion(spec.cid, p.Question, p.Answer, strconv.Itoa(wrongInt))
				if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
					t.Fatalf("%s KP%d whole-result wrong int %d bare verdict on %q: %+v", spec.cid, spec.kp, wrongInt, p.Question, res)
				}
				lowD := strings.ToLower(res.Diagnosis)
				if strings.Contains(lowD, "include denominator") || strings.Contains(lowD, "include the denominator") {
					t.Fatalf("%s KP%d whole-result wrong int %d demanded denominator on %q: %q", spec.cid, spec.kp, wrongInt, p.Question, res.Diagnosis)
				}
				// Retain supplied-numerator control (like 20 for 20/10) whenever raw numerator != whole answer.
				if hasOutNum && outNum != expInt {
					eligibleB++
					resNum := eng.GradeAnswerForQuestion(spec.cid, p.Question, p.Answer, strconv.Itoa(outNum))
					if resNum.Correct || strings.TrimSpace(resNum.Diagnosis) == "" || !strings.Contains(strings.ToLower(resNum.Diagnosis), "denominator") {
						t.Fatalf("%s KP%d whole-result raw numerator %d lost denominator/parts cue on %q: %+v", spec.cid, spec.kp, outNum, p.Question, resNum)
					}
				}
			} else if strings.Contains(p.Answer, "/") {
				if poolTrue >= spec.minTrue {
					continue
				}
				poolTrue++
				eligibleB++
				res := eng.GradeAnswerForQuestion(spec.cid, p.Question, p.Answer, "3")
				if res.Correct || strings.TrimSpace(res.Diagnosis) == "" || !strings.Contains(strings.ToLower(res.Diagnosis), "denominator") {
					t.Fatalf("%s KP%d true-fraction integer miss lost denominator cue on %q: %+v", spec.cid, spec.kp, p.Question, res)
				}
			}
		}
		if poolWhole < spec.minWhole || poolTrue < spec.minTrue {
			t.Fatalf("%s KP%d insufficient per-pool fraction samples: whole=%d (min %d) true=%d (min %d)",
				spec.cid, spec.kp, poolWhole, spec.minWhole, poolTrue, spec.minTrue)
		}
	}

	// B-6. Place value: named-digit vs named-place direction AND zero-value
	// first-cue non-disclosure across hundreds, thousands and millions (KP 0 & 1).
	namedDigitCount, namedPlaceNonZero, namedPlaceZero := 0, 0, 0
	for _, cid := range []string{"arith.place.hundreds", "arith.place.thousands"} {
		for _, kp := range []int{0, 1} {
			for i := 0; i < 16; i++ {
				p, err := reg.GenerateContext(cid, generator.GeneratorContext{KPOrdinal: kp, Seed: int64(94500 + kp*100 + i)})
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(p.Question, "what is the value of the digit ") {
					continue
				}
				namedDigitCount++
				eligibleB++
				res := eng.GradeAnswerForQuestion(cid, p.Question, p.Answer, "77")
				if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
					t.Fatalf("%s KP%d named-digit bare verdict on %q: %+v", cid, kp, p.Question, res)
				}
				if strings.Contains(strings.ToLower(res.Diagnosis), "asked place") {
					t.Fatalf("%s KP%d named-digit prompt received named-place advice on %q: %q", cid, kp, p.Question, res.Diagnosis)
				}
			}
		}
	}
	for i := 0; i < 800 && (namedPlaceZero < 6 || namedPlaceNonZero < 12); i++ {
		kp := i % 2
		p, err := reg.GenerateContext("arith.place.millions", generator.GeneratorContext{KPOrdinal: kp, Seed: int64(94800 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(p.Question, "what is the value of the digit in the ") {
			continue
		}
		if strings.TrimSpace(p.Answer) == "0" {
			namedPlaceZero++
			eligibleB++
			if !strings.Contains(p.Explanation, "0") {
				t.Fatalf("place.millions zero worked explanation must retain zero rule: %q", p.Explanation)
			}
			res := eng.GradeAnswerForQuestion("arith.place.millions", p.Question, p.Answer, "1")
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("place.millions zero bare verdict on %q: %+v", p.Question, res)
			}
			lowD := strings.ToLower(res.Diagnosis)
			if strings.Contains(lowD, "always has") || strings.Contains(lowD, "value 0") || strings.Contains(lowD, "is 0") || strings.Contains(lowD, "digit 0") {
				t.Fatalf("place.millions named-place zero first cue disclosed answer on %q: %q", p.Question, res.Diagnosis)
			}
		} else if namedPlaceNonZero < 12 {
			namedPlaceNonZero++
			eligibleB++
			res := eng.GradeAnswerForQuestion("arith.place.millions", p.Question, p.Answer, "77")
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" || !strings.Contains(res.Diagnosis, "Locate the ") {
				t.Fatalf("place.millions named-place nonzero cue mismatch on %q: %+v", p.Question, res)
			}
		}
	}
	if namedDigitCount < 24 || namedPlaceNonZero < 12 || namedPlaceZero < 6 {
		t.Fatalf("insufficient place-value samples: digit=%d placeNonZero=%d placeZero=%d", namedDigitCount, namedPlaceNonZero, namedPlaceZero)
	}

	// B-7. B-R1 arith.dec.intro non-dictating first cues (number lines + KP 1 conversions),
	// plus arith.add.four_digit KP 3 estimation and frac.basics.concept equal-pieces controls.
	for _, tc := range []struct {
		name      string
		cid       string
		q         string
		exp       string
		wrong     string
		validAlt  string
		mustHave  []string
		mustAvoid []string
	}{
		{
			name:      "tenths_nonzero_zero_input",
			cid:       "arith.dec.intro",
			q:         "A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 9 past 2?",
			exp:       "2.9",
			wrong:     "0",
			validAlt:  "2.90",
			mustHave:  []string{"starts at 2, not 0", "0.1", "Start at 2"},
			mustAvoid: []string{"Keep 2 before the decimal point", "put 9 in the tenths place", "2.9"},
		},
		{
			name:      "tenths_nonzero_raw_tick",
			cid:       "arith.dec.intro",
			q:         "A number line from 3 to 4 is split into 10 equal tenths. Which decimal sits at tick 1 past 3?",
			exp:       "3.1",
			wrong:     "1",
			validAlt:  "3.10",
			mustHave:  []string{"1 whole unit", "from 3 to 4", "0.1"},
			mustAvoid: []string{"decimal point after 3", "3.1"},
		},
		{
			name:      "tenths_zero_first_jump_0",
			cid:       "arith.dec.intro",
			q:         "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 1 past 0?",
			exp:       "0.1",
			wrong:     "0",
			validAlt:  ".1",
			mustHave:  []string{"1 tenth", "decimal place"},
			mustAvoid: []string{"0.1"},
		},
		{
			name:      "tenths_zero_first_jump_1",
			cid:       "arith.dec.intro",
			q:         "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 1 past 0?",
			exp:       "0.1",
			wrong:     "1",
			validAlt:  "0.10",
			mustHave:  []string{"1 whole unit, not 1 tenth", "decimal place"},
			mustAvoid: []string{"0.1"},
		},
		{
			name:      "tenths_zero_first_jump_0_4",
			cid:       "arith.dec.intro",
			q:         "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 1 past 0?",
			exp:       "0.1",
			wrong:     "0.4",
			validAlt:  "0.1",
			mustHave:  []string{"1 tenth", "decimal place"},
			mustAvoid: []string{"0.1"},
		},
		{
			name:      "tenths_zero_first_jump_0_01_opposite_unit",
			cid:       "arith.dec.intro",
			q:         "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 1 past 0?",
			exp:       "0.1",
			wrong:     "0.01",
			validAlt:  "0.1",
			mustHave:  []string{"0.01 has 1 hundredth, not 1 tenth", "tenths place"},
			mustAvoid: []string{"0.1"},
		},
		{
			name:      "hundredths_zero_first_step_0",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.0?",
			exp:       "0.01",
			wrong:     "0",
			validAlt:  ".01",
			mustHave:  []string{"1 hundredth", "decimal place"},
			mustAvoid: []string{"0.01"},
		},
		{
			name:      "hundredths_zero_first_step_1",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.0?",
			exp:       "0.01",
			wrong:     "1",
			validAlt:  "0.010",
			mustHave:  []string{"1 whole unit, not 1 hundredth", "decimal place"},
			mustAvoid: []string{"0.01"},
		},
		{
			name:      "hundredths_zero_first_step_0_08",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.0?",
			exp:       "0.01",
			wrong:     "0.08",
			validAlt:  "0.01",
			mustHave:  []string{"1 hundredth", "decimal place"},
			mustAvoid: []string{"0.01"},
		},
		{
			name:      "hundredths_zero_first_step_0_1_opposite_unit",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.0?",
			exp:       "0.01",
			wrong:     "0.1",
			validAlt:  "0.01",
			mustHave:  []string{"0.1 has 1 tenth (10 hundredths), not 1 hundredth", "tenths place"},
			mustAvoid: []string{"0.01"},
		},
		{
			name:      "hundredths_nonzero_first_step_0_5_keeps_jump_size",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. Which decimal sits 1 step past 0.5?",
			exp:       "0.51",
			wrong:     "0.6",
			validAlt:  "0.510",
			mustHave:  []string{"From 0.5 to 0.6 is 1 tenth", "0.01", "Start at 0.5"},
			mustAvoid: []string{"0.51"},
		},
		{
			name:      "hundredths_zero_multistep_keeps_jump_size",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 7 steps past 0.0?",
			exp:       "0.07",
			wrong:     "0.02",
			validAlt:  "0.07",
			mustHave:  []string{"0.01", "Start at 0.0"},
			mustAvoid: []string{"0.07"},
		},
		{
			name:      "kp1_mixed_matching_denominator_3_47",
			cid:       "arith.dec.intro",
			q:         "Write 3.47 as a mixed number.",
			exp:       "3 47/100",
			wrong:     "3 48/100",
			validAlt:  "3 47/100",
			mustHave:  []string{"denominator 100 match", "How many hundredths"},
			mustAvoid: []string{"47"},
		},
		{
			name:      "kp1_simple_matching_denominator_0_47",
			cid:       "arith.dec.intro",
			q:         "Write 0.47 as a fraction.",
			exp:       "47/100",
			wrong:     "48/100",
			validAlt:  "47/100",
			mustHave:  []string{"denominator 100 matches", "How many hundredths"},
			mustAvoid: []string{"47"},
		},
		{
			name:      "kp1_mixed_placeholder_zero_3_07_preserved",
			cid:       "arith.dec.intro",
			q:         "Write 3.07 as a mixed number.",
			exp:       "3 7/100",
			wrong:     "3 70/100",
			validAlt:  "3 7/100",
			mustHave:  []string{"3.07 has 0 tenths and 7 hundredths, not 70 hundredths"},
			mustAvoid: []string{"3 7/100"},
		},
		{
			name:      "tenths_zero_start_control",
			cid:       "arith.dec.intro",
			q:         "A number line from 0 to 1 is split into 10 equal tenths. Which decimal sits at tick 8 past 0?",
			exp:       "0.8",
			wrong:     "0.0",
			validAlt:  ".8",
			mustHave:  []string{"0.1", "Start at 0"},
			mustAvoid: []string{"0.8"},
		},
		{
			name:      "hundredths_tenths_jump_0_4",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.4 to 0.5 is split into 10 equal hundredths steps. Which decimal sits 8 steps past 0.4?",
			exp:       "0.48",
			wrong:     "1.2",
			validAlt:  "0.480",
			mustHave:  []string{"From 0.4 to 1.2 is 8 tenths", "0.01", "Start at 0.4"},
			mustAvoid: []string{"Keep 4 in the tenths place", "put 8 in the hundredths place", "1.2 counts 8 tenths", "0.48"},
		},
		{
			name:      "hundredths_tenths_jump_1_7",
			cid:       "arith.dec.intro",
			q:         "A number line from 1.7 to 1.8 is split into 10 equal hundredths steps. Which decimal sits 3 steps past 1.7?",
			exp:       "1.73",
			wrong:     "2",
			validAlt:  "1.730",
			mustHave:  []string{"From 1.7 to 2 is 3 tenths", "0.01", "Start at 1.7"},
			mustAvoid: []string{"Keep 7 in the tenths place", "put 3 in the hundredths place", "2 counts 3 tenths", "1.73"},
		},
		{
			name:      "hundredths_swapped_1_73",
			cid:       "arith.dec.intro",
			q:         "A number line from 1.7 to 1.8 is split into 10 equal hundredths steps. Which decimal sits 3 steps past 1.7?",
			exp:       "1.73",
			wrong:     "1.37",
			validAlt:  "1.73",
			mustHave:  []string{"1.37 has 3 tenths and 7 hundredths", "Which digit counts tenths"},
			mustAvoid: []string{"not 7 tenths", "1.73"},
		},
		{
			name:      "hundredths_swapped_2_68",
			cid:       "arith.dec.intro",
			q:         "A number line from 2.6 to 2.7 is split into 10 equal hundredths steps. Which decimal sits 8 steps past 2.6?",
			exp:       "2.68",
			wrong:     "2.86",
			validAlt:  "2.68",
			mustHave:  []string{"2.86 has 8 tenths and 6 hundredths", "Which digit counts tenths"},
			mustAvoid: []string{"not 6 tenths", "2.68"},
		},
		{
			name:      "hundredths_below_offset_0_5",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.5 to 0.6 is split into 10 equal hundredths steps. Which decimal sits 9 steps past 0.5?",
			exp:       "0.59",
			wrong:     "0.09",
			validAlt:  "0.59",
			mustHave:  []string{"0.09 sits below 0.5", "from 0.5 to 0.6", "0.01"},
			mustAvoid: []string{"0.59"},
		},
		{
			name:      "hundredths_missing_zero_0_07",
			cid:       "arith.dec.intro",
			q:         "A number line from 0.0 to 0.1 is split into 10 equal hundredths steps. Which decimal sits 7 steps past 0.0?",
			exp:       "0.07",
			wrong:     "0.7",
			validAlt:  ".07",
			mustHave:  []string{"0.7 has 7 tenths (70 hundredths), not 7 hundredths", "tenths place"},
			mustAvoid: []string{"Put a 0 in the tenths place", "0.07"},
		},
		{
			name:      "kp1_swapped_97_100",
			cid:       "arith.dec.intro",
			q:         `Write \(\frac{97}{100}\) as a decimal.`,
			exp:       "0.97",
			wrong:     "0.79",
			validAlt:  ".97",
			mustHave:  []string{"0.79 has 7 tenths and 9 hundredths", "Which digit counts tenths"},
			mustAvoid: []string{"not 9 tenths", "0.97"},
		},
		{
			name:      "kp1_unrelated_neighbor_97_100",
			cid:       "arith.dec.intro",
			q:         `Write \(\frac{97}{100}\) as a decimal.`,
			exp:       "0.97",
			wrong:     "0.42",
			validAlt:  "0.970",
			mustHave:  []string{"tenths", "hundredths"},
			mustAvoid: []string{"0.97"},
		},
		{
			name:      "kp1_negative_decimal_sign_flip",
			cid:       "arith.dec.intro",
			q:         `Write \(\frac{97}{100}\) as a decimal.`,
			exp:       "0.97",
			wrong:     "-0.97",
			validAlt:  "0.97",
			mustHave:  []string{"opposite sign"},
			mustAvoid: []string{"0.97"},
		},
		{
			name:      "kp1_negative_fraction_sign_flip",
			cid:       "arith.dec.intro",
			q:         "Write 0.97 as a fraction.",
			exp:       "97/100",
			wrong:     "-97/100",
			validAlt:  "97/100",
			mustHave:  []string{"opposite sign"},
			mustAvoid: []string{"97/100"},
		},
		{
			name:      "four_digit_est_last_two_digits",
			cid:       "arith.add.four_digit",
			q:         "Round each number to the nearest hundred. About how much is 4875 + 2348 altogether? (enter a number)",
			exp:       "7200",
			wrong:     "7100",
			validAlt:  "7,200",
			mustHave:  []string{"last two digits", "4,875", "2,348"},
			mustAvoid: []string{"4,900", "2,300", "7,200"},
		},
		{
			name:      "equal_pieces_smallest_vs_largest",
			cid:       "frac.basics.concept",
			q:         "A plank is cut into 6 pieces of different sizes. You paint 3 of them. Does counting the pieces prove that 3/6 of the plank is painted?\n\nA) no\n\nB) yes",
			exp:       "no",
			wrong:     "B",
			validAlt:  "A",
			mustHave:  []string{"different sizes", "smallest pieces"},
			mustAvoid: []string{"Answer: no"},
		},
	} {
		eligibleB++
		res := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.wrong)
		if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
			t.Fatalf("B-7 %s: expected wrong with diagnosis, got %+v", tc.name, res)
		}
		for _, want := range tc.mustHave {
			if !strings.Contains(res.Diagnosis, want) {
				t.Fatalf("B-7 %s: diagnosis %q missing %q", tc.name, res.Diagnosis, want)
			}
		}
		for _, bad := range tc.mustAvoid {
			if strings.Contains(res.Diagnosis, bad) {
				t.Fatalf("B-7 %s: diagnosis %q leaked forbidden %q", tc.name, res.Diagnosis, bad)
			}
		}
		if bad := sentinelBannedIntentPhrase(res.Diagnosis); bad != "" {
			t.Fatalf("B-7 %s: inferred intent %q in %q", tc.name, bad, res.Diagnosis)
		}
		if okRes := eng.GradeAnswerForQuestion(tc.cid, tc.q, tc.exp, tc.validAlt); !okRes.Correct {
			t.Fatalf("B-7 %s: valid alternative %q rejected: %+v", tc.name, tc.validAlt, okRes)
		}
	}

	// Deterministic varied boundary cases + generated B-R1 sweep across arith.dec.intro KP 2
	// covering all four line cells (zero/nonzero tenths and zero/nonzero hundredths) while
	// verifying no old digit-dictation template or exact target answer appears in first cues
	// and worked explanations retain the answer.
	checkDecLine := func(label, kind, q, exp string, w, tv, hv int) {
		var wrongInputs []string
		if kind == "number_line_tenths" {
			wrongInputs = []string{"0", strconv.Itoa(tv), "0.0"}
		} else {
			wrongInputs = []string{
				"0",
				strconv.Itoa(hv),
				fmt.Sprintf("%.1f", float64(w)+float64(tv+hv)/10.0),
			}
			if tv != hv {
				wrongInputs = append(wrongInputs, fmt.Sprintf("%d.%d%d", w, hv, tv))
			}
		}
		for _, wi := range wrongInputs {
			eligibleB++
			res := eng.GradeAnswerForQuestion("arith.dec.intro", q, exp, wi)
			if res.Correct || strings.TrimSpace(res.Diagnosis) == "" {
				t.Fatalf("B-7 %s %s (%q) wrong=%q failed: %+v", label, kind, q, wi, res)
			}
			lowD := strings.ToLower(res.Diagnosis)
			for _, forbid := range []string{"in the tenths place and put", "before the decimal point and put", "decimal point after ", "put a 0 in the tenths place"} {
				if strings.Contains(lowD, forbid) {
					t.Fatalf("B-7 %s %s (%q) wrong=%q dictated digits (%q): %q", label, kind, q, wi, forbid, res.Diagnosis)
				}
			}
			if !strings.Contains(wi, exp) && strings.Contains(res.Diagnosis, exp) {
				t.Fatalf("B-7 %s %s (%q) wrong=%q leaked target answer %q in first cue: %q", label, kind, q, wi, exp, res.Diagnosis)
			}
		}
	}

	// Deterministic varied coverage across all four line cells (4 zT, 6 nzT, 4 zH, 6 nzH).
	for _, dt := range []struct{ w, tv int }{
		{0, 1}, {0, 3}, {0, 6}, {0, 9},
		{1, 1}, {1, 4}, {2, 5}, {2, 9}, {3, 2}, {4, 8},
	} {
		q := fmt.Sprintf("A number line from %d to %d is split into 10 equal tenths. Which decimal sits at tick %d past %d?", dt.w, dt.w+1, dt.tv, dt.w)
		exp := fmt.Sprintf("%d.%d", dt.w, dt.tv)
		checkDecLine("deterministic", "number_line_tenths", q, exp, dt.w, dt.tv, 0)
	}
	for _, dh := range []struct{ w, tv, hv int }{
		{0, 0, 1}, {0, 0, 4}, {0, 0, 7}, {0, 0, 9},
		{0, 2, 1}, {0, 5, 9}, {0, 8, 3}, {1, 0, 4}, {1, 7, 3}, {2, 6, 8},
	} {
		stepWord := "steps"
		if dh.hv == 1 {
			stepWord = "step"
		}
		q := fmt.Sprintf("A number line from %d.%d to %d.%d is split into 10 equal hundredths steps. Which decimal sits %d %s past %d.%d?", dh.w, dh.tv, dh.w, dh.tv+1, dh.hv, stepWord, dh.w, dh.tv)
		exp := fmt.Sprintf("%d.%d%d", dh.w, dh.tv, dh.hv)
		checkDecLine("deterministic", "number_line_hundredths", q, exp, dh.w, dh.tv, dh.hv)
	}

	// Genuine generated draws: confirm unfocused KP 2 emits both line families, then
	// draw through existing focused branches so all four cells execute reliably without
	// flaking while still detecting any missing family in the generator.
	unfocusedT, unfocusedH := 0, 0
	for i := 0; i < 120 && (unfocusedT < 2 || unfocusedH < 2); i++ {
		p, err := reg.GenerateContext("arith.dec.intro", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(95100 + i)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] == "number_line_tenths" {
			unfocusedT++
		} else if p.Facts["kind"] == "number_line_hundredths" {
			unfocusedH++
		}
	}
	if unfocusedT < 2 || unfocusedH < 2 {
		t.Fatalf("B-7 unfocused dec.intro KP2 missing line family: tenths=%d hundredths=%d", unfocusedT, unfocusedH)
	}

	decLineZeroT, decLineNonZeroT, decLineZeroH, decLineNonZeroH := 0, 0, 0, 0
	for i := 0; i < 160 && (decLineZeroT < 4 || decLineNonZeroT < 6); i++ {
		p, err := reg.GenerateContext("arith.dec.intro", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(95200 + i), RetryFocus: "dec_line_tenths"})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] != "number_line_tenths" {
			continue
		}
		w, _ := strconv.Atoi(p.Facts["whole"])
		tv, _ := strconv.Atoi(p.Facts["tenths"])
		if !strings.Contains(p.Explanation, p.Answer) {
			t.Fatalf("B-7 dec.intro KP2 worked explanation lost answer %q: %q", p.Answer, p.Explanation)
		}
		if w == 0 {
			if decLineZeroT >= 4 {
				continue
			}
			decLineZeroT++
		} else {
			if decLineNonZeroT >= 6 {
				continue
			}
			decLineNonZeroT++
		}
		checkDecLine("generated", "number_line_tenths", p.Question, p.Answer, w, tv, 0)
	}
	for i := 0; i < 400 && (decLineZeroH < 4 || decLineNonZeroH < 6); i++ {
		p, err := reg.GenerateContext("arith.dec.intro", generator.GeneratorContext{KPOrdinal: 2, Seed: int64(95500 + i), RetryFocus: "dec_line_hundredths"})
		if err != nil {
			t.Fatal(err)
		}
		if p.Facts["kind"] != "number_line_hundredths" {
			continue
		}
		w, _ := strconv.Atoi(p.Facts["whole"])
		tv, _ := strconv.Atoi(p.Facts["tenths"])
		hv, _ := strconv.Atoi(p.Facts["hundredths"])
		if !strings.Contains(p.Explanation, p.Answer) {
			t.Fatalf("B-7 dec.intro KP2 worked explanation lost answer %q: %q", p.Answer, p.Explanation)
		}
		if w == 0 && tv == 0 {
			if decLineZeroH >= 4 {
				continue
			}
			decLineZeroH++
		} else {
			if decLineNonZeroH >= 6 {
				continue
			}
			decLineNonZeroH++
		}
		checkDecLine("generated", "number_line_hundredths", p.Question, p.Answer, w, tv, hv)
	}
	if decLineZeroT < 4 || decLineNonZeroT < 6 || decLineZeroH < 4 || decLineNonZeroH < 6 {
		t.Fatalf("B-7 insufficient dec.intro line samples: zT=%d nzT=%d zH=%d nzH=%d", decLineZeroT, decLineNonZeroT, decLineZeroH, decLineNonZeroH)
	}
	if eligibleB < 240 {
		t.Fatalf("expected >= 240 executed Group B generated probes, ran %d", eligibleB)
	}

	// Flag-off controls preserve standard grading without Grade 4 cues.
	if res := engOff.GradeAnswerForQuestion("arith.dec.intro", "A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 9 past 2?", "2.9", "2.9"); !res.Correct {
		t.Fatalf("flag-off correct dec.intro line failed: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("arith.dec.intro", "A number line from 2 to 3 is split into 10 equal tenths. Which decimal sits at tick 9 past 2?", "2.9", "0"); res.Correct || strings.Contains(res.Diagnosis, "starts at 2, not 0") {
		t.Fatalf("flag-off leaked Grade 4 dec.intro cue: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("arith.estimate.sum", "Round each number to the nearest hundred first, then add to estimate 180 + 716. (enter a number)", "900", "900"); !res.Correct {
		t.Fatalf("flag-off correct estimate failed: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("arith.estimate.sum", "Round each number to the nearest hundred first, then add to estimate 180 + 716. (enter a number)", "900", "901"); res.Correct || strings.Contains(res.Diagnosis, "last two digits") {
		t.Fatalf("flag-off leaked Grade 4 estimate cue: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("arith.dec.compare", "Compare 0.4 and 0.38. Choose >, < or =.\n\nA) greater than (>)\n\nB) less than (<)\n\nC) equal to (=)", "greater than (>)", "B"); res.Correct || strings.Contains(res.Diagnosis, "Line up the decimal points") {
		t.Fatalf("flag-off leaked Grade 4 dec.compare cue: %+v", res)
	}
	if res := engOff.GradeAnswerForQuestion("arith.place.millions", "In the number 5,763,370, what is the value of the digit in the ones place? (enter a number)", "0", "1"); res.Correct || strings.Contains(res.Diagnosis, "Locate the ones place") {
		t.Fatalf("flag-off leaked Grade 4 place.millions cue: %+v", res)
	}
}
