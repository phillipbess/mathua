package server

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/fsrs"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/grader"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

type grade4StrandSummary struct {
	Strand       string `json:"strand"`
	Total        int    `json:"total"`
	Retained     int    `json:"retained"`
	Demonstrated int    `json:"demonstrated"`
	// Practiced is the legacy in-progress total. Its two subsets below
	// count topics without independent evidence, once per topic.
	Practiced      int `json:"practiced"`
	PlacementOnly  int `json:"placement_only"`
	PracticeOnly   int `json:"practice_only"`
	NeedsAttention int `json:"needs_attention"`
	NotReached     int `json:"not_reached"`
}

type grade4CourseWeekly struct {
	WindowStart          string   `json:"window_start"`
	AsOf                 string   `json:"as_of"`
	Independent          int      `json:"independent"`
	Correct              int      `json:"correct"`
	ActiveTopics         int      `json:"active_topics"`
	PracticeItems        int      `json:"practice_items"`
	PlacementItems       int      `json:"placement_items,omitempty"`
	PlacementDontKnow    int      `json:"placement_dont_know,omitempty"`
	PlacementQuestions   int      `json:"placement_questions,omitempty"`
	PlacementCorrect     *int     `json:"placement_correct,omitempty"`
	PlacementTopics      int      `json:"placement_topics,omitempty"`
	ConfirmedRetained    []string `json:"confirmed_retained,omitempty"`
	NewlyDemonstrated    []string `json:"newly_demonstrated,omitempty"`
	NewOrUnresolvedNeeds []string `json:"new_or_unresolved_needs,omitempty"`
	PracticedNeedsCheck  []string `json:"practiced_needs_check,omitempty"`
}

type grade4ParentStance struct {
	Mode           string `json:"mode"` // "hands_off" or "home_check"
	Headline       string `json:"headline"`
	Reason         string `json:"reason"`
	FocusConceptID string `json:"focus_concept_id,omitempty"`
	FocusTitle     string `json:"focus_title,omitempty"`
	Ask            string `json:"ask"`
	Offline        string `json:"offline"`
}

var grade4StrandOrder = []string{
	"Number and place value",
	"Addition and subtraction",
	"Multiplication, division and factors",
	"Fractions and decimals",
	"Geometry",
	"Measurement, data and patterns",
}

// grade4StrandFor maps every approved Grade 4 concept onto one of the six
// parent-readable strands, grounded in the concept's native DAG domain first.
func grade4StrandFor(dag *concepts.DAG, cid string) string {
	domain := ""
	if dag != nil {
		if c := dag.Concept(cid); c != nil {
			domain = strings.ToLower(strings.TrimSpace(c.Domain))
		}
	}
	switch cid {
	case "arith.word.comparison", "arith.ops.fact_families", "arith.ops.doubling_halving", "arith.order_ops.basic":
		return "Multiplication, division and factors"
	case "arith.estimate.sum":
		return "Addition and subtraction"
	case "arith.word.multi_step":
		return "Measurement, data and patterns"
	}
	switch {
	case strings.HasPrefix(cid, "stat.") || strings.HasPrefix(cid, "prealg.") || strings.HasPrefix(cid, "arith.time.") || strings.HasPrefix(cid, "arith.money.") || domain == "statistics" || domain == "prealgebra":
		return "Measurement, data and patterns"
	case strings.HasPrefix(cid, "geo.") || domain == "geometry":
		return "Geometry"
	case strings.HasPrefix(cid, "frac.") || strings.HasPrefix(cid, "arith.dec.") || domain == "fractions":
		return "Fractions and decimals"
	case strings.HasPrefix(cid, "arith.mult.") || strings.HasPrefix(cid, "arith.div.") || strings.HasPrefix(cid, "arith.factor."):
		return "Multiplication, division and factors"
	case strings.HasPrefix(cid, "arith.add.") || strings.HasPrefix(cid, "arith.sub.") || strings.HasPrefix(cid, "arith.ops.") || strings.HasPrefix(cid, "arith.estimate."):
		return "Addition and subtraction"
	default:
		return "Number and place value"
	}
}

var (
	parentLatexFracRe = regexp.MustCompile(`\\frac\{([^{}]+)\}\{([^{}]+)\}`)
	parentLatexWrapRe = regexp.MustCompile(`\\\(|\\\)|\$`)
)

func cleanParentMathText(raw string) string {
	const dollarSentinel = "\x00USD\x00"
	s := strings.ReplaceAll(raw, `\$`, dollarSentinel)
	s = strings.ReplaceAll(s, "{,}", ",")
	s = parentLatexFracRe.ReplaceAllString(s, "$1/$2")
	s = strings.ReplaceAll(s, `\times`, "×")
	s = strings.ReplaceAll(s, `\div`, "÷")
	s = strings.ReplaceAll(s, `\_`, "_")
	s = strings.ReplaceAll(s, `^{\circ}`, "°")
	s = strings.ReplaceAll(s, `^\circ`, "°")
	s = strings.ReplaceAll(s, "**", "")
	s = parentLatexWrapRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, dollarSentinel, "$")
	return strings.Join(strings.Fields(s), " ")
}

func compactParentStem(q string) string {
	cleaned := parentQuestion(q)
	if idx := strings.Index(cleaned, "\n\nA)"); idx > 0 {
		cleaned = strings.TrimSpace(cleaned[:idx])
	} else if idx := strings.Index(cleaned, "\nA)"); idx > 0 {
		cleaned = strings.TrimSpace(cleaned[:idx])
	}
	cleaned = cleanParentMathText(cleaned)
	if len(cleaned) > 180 {
		cleaned = strings.TrimSpace(cleaned[:177]) + "..."
	}
	return cleaned
}

func formatParentMissAnswer(question, answer string) string {
	trimmed := strings.TrimSpace(answer)
	if len(trimmed) == 1 {
		letter := strings.ToUpper(trimmed)
		if letter[0] >= 'A' && letter[0] <= 'F' {
			if opts := generator.ChoiceOptions(question); len(opts) > 0 {
				if opt, ok := opts[letter]; ok {
					if cleaned := cleanParentMathText(opt); cleaned != "" {
						return fmt.Sprintf("%s (%s)", letter, cleaned)
					}
				}
			}
		}
	}
	return answer
}

func grade4DiagnoseAttempt(dag *concepts.DAG, a storage.AttemptEntry) string {
	if a.Correct {
		return ""
	}
	gt := grader.GradingNumeric
	if dag != nil {
		if c := dag.Concept(a.ConceptID); c != nil && c.GradingType != "" {
			gt = grader.GradingType(c.GradingType)
		}
	}
	diag := strings.TrimSpace(engine.Grade4Diagnose(a.ConceptID, a.Question, gt, a.Expected, a.Answer))
	// Guard export hygiene: never surface answer-key wording in parent summaries.
	if strings.Contains(strings.ToLower(diag), "expected") {
		return ""
	}
	return diag
}

// Starting-check uncertainty requires an explicit verdict for this learner,
// topic and attempt. An empty historical answer is not proof of that choice.
type grade4PlacementNote struct {
	concept, probe, verdict string
}

func (s *Server) grade4PlacementNotes(id string) map[string]grade4PlacementNote {
	notes := make(map[string]grade4PlacementNote)
	for _, ev := range s.loadGrade4DiagEvents(id) {
		if ev.EventType == "placement_probe" && ev.AttemptRef != "" {
			notes[ev.AttemptRef] = grade4PlacementNote{concept: ev.ConceptID, probe: ev.PlacementProbeRef, verdict: ev.FirstVerdict}
		}
	}
	return notes
}

func grade4PlacementNoteFor(notes map[string]grade4PlacementNote, id string, a storage.AttemptEntry) grade4PlacementNote {
	n := notes[grade4AttemptRef(id, a.ID)]
	if a.Source != "diagnostic" || n.concept != a.ConceptID {
		return grade4PlacementNote{}
	}
	if a.Correct && n.verdict == "dont_know" {
		n.verdict = ""
	}
	return n
}

// A retry is part of one starting question. Both attempts remain in the
// totals. Neither the correction nor the starting check earns a star.
type placementRetry struct {
	Corrected          int  `json:"corrected"`
	AllMissesCorrected bool `json:"all_misses_corrected"`
}

func (r *placementRetry) resolved() bool {
	return r != nil && r.AllMissesCorrected
}

type grade4PlacementOutcome struct {
	total, missed, unsure, corrected int
}

func (o grade4PlacementOutcome) retry() *placementRetry {
	if o.corrected == 0 {
		return nil
	}
	return &placementRetry{Corrected: o.corrected, AllMissesCorrected: o.corrected == o.missed}
}

// Sky and the parent report must recognize a correction using the same rows.
// The opaque probe ref includes the learner and session. Never join by stem
// alone or guess a pairing for historical attempts without a recorded ref.
func (s *Server) grade4PlacementOutcomes(id string, history []storage.AttemptEntry, now time.Time) (map[string]grade4PlacementOutcome, map[int64]grade4PlacementNote) {
	notes := s.grade4PlacementNotes(id)
	byTopic := make(map[string]grade4PlacementOutcome)
	byAttempt := make(map[int64]grade4PlacementNote)
	probes := make(map[string][]*storage.AttemptEntry)
	for i := range history {
		a := &history[i]
		if a.Source != "diagnostic" || a.Timestamp.After(now) {
			continue
		}
		n := grade4PlacementNoteFor(notes, id, *a)
		byAttempt[a.ID] = n
		o := byTopic[a.ConceptID]
		o.total++
		if !a.Correct {
			o.missed++
		}
		if n.verdict == "dont_know" {
			o.unsure++
		}
		byTopic[a.ConceptID] = o
		if n.probe != "" {
			probes[n.probe] = append(probes[n.probe], a)
		}
	}
	for _, pair := range probes {
		if len(pair) != 2 {
			continue
		}
		a, b := pair[0], pair[1]
		if a.ID > b.ID {
			a, b = b, a
		}
		if a.ID <= 0 || a.ID == b.ID || b.Timestamp.Before(a.Timestamp) ||
			a.ConceptID != b.ConceptID || a.SessionID != b.SessionID ||
			a.Question == "" || a.Question != b.Question || a.Correct || !b.Correct ||
			byAttempt[a.ID].verdict != "incorrect" || byAttempt[b.ID].verdict != "correct" {
			continue
		}
		o := byTopic[a.ConceptID]
		o.corrected++
		byTopic[a.ConceptID] = o
	}
	return byTopic, byAttempt
}

// buildGrade4Insights enriches reviewedTopicSummary rows in place and computes
// course-wide 6-strand coverage, 7-day movement and dynamic parent stance in
// O(len(history) + 74) memory passes using already-fetched storage snapshots.
func (s *Server) buildGrade4Insights(
	id string,
	history []storage.AttemptEntry,
	notes []lanternDimensionNote,
	weekly *weeklyEvidence,
	progressMap map[string]*storage.ConceptProgress,
	snaps map[string]*scheduler.ConceptSnapshot,
	rec *scheduler.RecommendationResponse,
	topics []reviewedTopicSummary,
	now time.Time,
) ([]grade4StrandSummary, *grade4CourseWeekly, *grade4ParentStance) {
	var dag *concepts.DAG
	if s.eng != nil {
		dag = s.eng.GetDAG()
	}

	// Single indexed query for recent effort signals (dont_know counts) when supported.
	dontKnowByConcept := make(map[string]int)
	if es, ok := s.repo.(storage.EffortStore); ok && id != "" {
		if sigs, err := es.EffortSignalsSince(id, now.Add(-30*24*time.Hour), 500); err == nil {
			for _, sig := range sigs {
				if sig.DontKnow && !sig.CreatedAt.After(now) {
					dontKnowByConcept[sig.ConceptID]++
				}
			}
		}
	}

	// Single O(N) pass over history for misses, chronological independent attempts
	// and 7-day activity.
	weekStart := now.Add(-7 * 24 * time.Hour)
	missesByConcept := make(map[string][]storage.AttemptEntry)
	indepByConcept := make(map[string][]storage.AttemptEntry)
	practiceByConcept := make(map[string][]storage.AttemptEntry)
	// Only the Lantern summary has the exposure history to distinguish a
	// fresh check from a helped, repeated or corrected review.
	weekIndep := weekly.Independent
	weekCorrect := weekly.Correct
	weekPractice := 0
	weekPlacement := 0
	weekPlacementCorrect := 0
	lanternPlacement := 0
	weekActiveSet := make(map[string]bool)
	if weekly.Independent > 0 {
		weekActiveSet[productConcept] = true
	}
	weekPlacementSet := make(map[string]bool)
	weekPlacementProbeSet := make(map[string]bool)
	allPlacementHaveProbeID := true
	placements, placementNotes := s.grade4PlacementOutcomes(id, history, now)
	weekUnsure := 0
	priorHistory := make([]storage.AttemptEntry, 0, len(history))

	for i := range history {
		a := history[i]
		if a.Timestamp.After(now) {
			continue
		}
		var note grade4PlacementNote
		if a.Source == "diagnostic" {
			note = placementNotes[a.ID]
			if a.ConceptID == productConcept {
				lanternPlacement++
			}
		}
		if a.Timestamp.Before(weekStart) {
			priorHistory = append(priorHistory, a)
		} else if concepts.IsGrade4Approved(a.ConceptID) {
			switch a.Source {
			case "quiz", "review":
				if a.ConceptID == productConcept {
					break
				}
				weekActiveSet[a.ConceptID] = true
				weekIndep++
				if a.Correct {
					weekCorrect++
				}
			case "practice":
				weekActiveSet[a.ConceptID] = true
				weekPractice++
			case "diagnostic":
				weekPlacementSet[a.ConceptID] = true
				if note.probe != "" {
					weekPlacementProbeSet[note.probe] = true
				} else {
					allPlacementHaveProbeID = false
				}
				if note.verdict == "dont_know" {
					weekUnsure++
				}
				weekPlacement++
				if a.Correct {
					weekPlacementCorrect++
				}
			}
		}
		if a.Source == "quiz" || a.Source == "review" {
			indepByConcept[a.ConceptID] = append(indepByConcept[a.ConceptID], a)
		} else if a.Source == "practice" {
			practiceByConcept[a.ConceptID] = append(practiceByConcept[a.ConceptID], a)
		}
		if !a.Correct && (a.Source == "quiz" || a.Source == "review" || a.Source == "practice") {
			missesByConcept[a.ConceptID] = append(missesByConcept[a.ConceptID], a)
		}
	}

	// Compute 7-day status baseline in O(N) memory (zero DB calls).
	prevByConcept := make(map[string]string, len(grade4ReviewedTopicOrder))
	for _, pt := range grade4TopicCoverage(priorHistory, weekStart) {
		prevByConcept[pt.ConceptID] = pt.Status
	}

	fsrsParams := fsrs.DefaultParameters()
	strandBuckets := make(map[string]*grade4StrandSummary, len(grade4StrandOrder))
	for _, name := range grade4StrandOrder {
		strandBuckets[name] = &grade4StrandSummary{Strand: name}
	}

	var weekPlacementCorrectPtr *int
	if weekPlacement > 0 {
		v := weekPlacementCorrect
		weekPlacementCorrectPtr = &v
	}
	weekPlacementQuestions := 0
	if weekPlacement > 0 && allPlacementHaveProbeID {
		weekPlacementQuestions = len(weekPlacementProbeSet)
	}
	weekly.LanternPlacementDontKnow = placements[productConcept].unsure
	weekly.LanternPlacementRetry = placements[productConcept].retry()
	courseWeekly := &grade4CourseWeekly{
		PlacementDontKnow:  weekUnsure,
		WindowStart:        weekStart.UTC().Format(time.RFC3339Nano),
		AsOf:               now.UTC().Format(time.RFC3339Nano),
		Independent:        weekIndep,
		Correct:            weekCorrect,
		ActiveTopics:       len(weekActiveSet),
		PracticeItems:      weekPractice,
		PlacementItems:     weekPlacement,
		PlacementQuestions: weekPlacementQuestions,
		PlacementCorrect:   weekPlacementCorrectPtr,
		PlacementTopics:    len(weekPlacementSet),
	}

	recordStrand := func(strand, status string) {
		b := strandBuckets[strand]
		if b == nil {
			b = strandBuckets[grade4StrandOrder[0]]
		}
		b.Total++
		switch status {
		case "retained":
			b.Retained++
		case "demonstrated":
			b.Demonstrated++
		case "needs_check", "mixed":
			b.NeedsAttention++
		case "untested":
			b.NotReached++
		default:
			b.Practiced++
			switch status {
			case "placement":
				b.PlacementOnly++
			case "practiced":
				b.PracticeOnly++
			}
		}
	}

	// Count the Lantern product concept inside its native Multiplication strand
	// so the 6-strand map accounts for all 74 approved Grade 4 concepts.
	// Never promote a single partial dimension (for example calculation alone)
	// to whole-topic demonstrated: require all three core dimensions
	// (calculation, reasoning and application) demonstrated for full status.
	lanternStatus := "untested"
	coreDims := map[string]string{
		"calculation": "unknown",
		"reasoning":   "unknown",
		"application": "unknown",
	}
	hasMiss := false
	hasCheck := weekly.Independent > 0 || weekly.Retention.Checks > 0
	hasPractice := weekly.GuidedItems > 0 || weekly.Helped > 0 || weekly.Corrections > 0
	for _, n := range notes {
		dim := string(n.Dimension)
		if _, isCore := coreDims[dim]; isCore {
			coreDims[dim] = n.Status
		}
		if n.Status == "missed" {
			hasMiss = true
		}
		hasCheck = hasCheck || n.Attempts > 0
		hasPractice = hasPractice || n.Helped+n.Corrections > 0
	}
	allCoreDemo := coreDims["calculation"] == "demonstrated" &&
		coreDims["reasoning"] == "demonstrated" &&
		coreDims["application"] == "demonstrated"
	switch {
	case weekly.Retention.State == "needs_check" || hasMiss:
		lanternStatus = "needs_check"
	case weekly.Retention.State == "retained" && allCoreDemo:
		lanternStatus = "retained"
	case allCoreDemo:
		lanternStatus = "demonstrated"
	case hasCheck || weekly.Retention.State != "waiting":
		lanternStatus = "early_check"
	case hasPractice:
		lanternStatus = "practiced"
	case lanternPlacement > 0:
		lanternStatus = "placement"
	}
	recordStrand(grade4StrandFor(dag, productConcept), lanternStatus)

	titleFor := func(cid string) string {
		if dag != nil {
			if c := dag.Concept(cid); c != nil && strings.TrimSpace(c.Label) != "" {
				return c.Label
			}
		}
		return cid
	}

	var remainderDemand string
	for i := range topics {
		t := &topics[i]
		t.PlacementDontKnow = placements[t.ConceptID].unsure
		t.PlacementRetry = placements[t.ConceptID].retry()
		t.Strand = grade4StrandFor(dag, t.ConceptID)
		if t.ConceptID == weekly.nextPracticeID {
			if reason := practicePlacementReason(t); reason != "" {
				weekly.NextReason = reason
			}
		}
		recordStrand(t.Strand, t.Status)
		if dk := dontKnowByConcept[t.ConceptID]; dk > 0 {
			t.DontKnowCount = dk
		}

		if cp := progressMap[t.ConceptID]; cp != nil {
			t.PlacementSeeded = cp.PlacementSeeded
			t.IsProvisional = cp.IsProvisional
			if cp.AvgResponseTime > 0 {
				t.AvgResponseSec = math.Round(cp.AvgResponseTime*10) / 10
			}
			if cp.NextReviewDue != nil && !cp.NextReviewDue.IsZero() {
				t.NextReviewDue = cp.NextReviewDue.UTC().Format(time.RFC3339)
				if t.Status == "demonstrated" || t.Status == "retained" || cp.Status == "MASTERED" {
					switch {
					case !cp.NextReviewDue.After(now):
						t.RecallState = "due"
					case cp.NextReviewDue.Sub(now) <= 3*24*time.Hour:
						t.RecallState = "soon"
					default:
						if cp.FSRSStability != nil && *cp.FSRSStability > 0 && cp.LastReviewed != nil && !cp.LastReviewed.IsZero() {
							elapsedDays := now.Sub(*cp.LastReviewed).Hours() / 24.0
							if fsrsParams.Retrievability(elapsedDays, *cp.FSRSStability) < 0.85 {
								t.RecallState = "soon"
							} else {
								t.RecallState = "steady"
							}
						} else {
							t.RecallState = "steady"
						}
					}
				}
			}
		}

		// Blocking prerequisites from already-fetched snapshots (zero DB queries).
		if dag != nil && snaps != nil && (t.Status == "untested" || t.Status == "needs_check" || t.Status == "mixed" || t.Status == "practiced") {
			if c := dag.Concept(t.ConceptID); c != nil {
				elig := scheduler.EligibilityOf(snaps, now, c)
				if len(elig.Missing) > 0 {
					blocked := make([]string, 0, len(elig.Missing))
					for _, mid := range elig.Missing {
						blocked = append(blocked, titleFor(mid))
					}
					t.BlockedBy = blocked
				}
			}
		}

		// Compute current unresolved independent misses (quiz/review misses after
		// any recovered streak of 2+ consecutive independent successes). Historical
		// misses superseded by recovery, repeats of a single question or old guided
		// practice never qualify as current persistent difficulty.
		if indepRows := indepByConcept[t.ConceptID]; len(indepRows) > 0 && (t.Status == "needs_check" || (t.Status == "mixed" && t.RecentStreak < 2)) {
			sort.SliceStable(indepRows, func(a, b int) bool {
				if !indepRows[a].Timestamp.Equal(indepRows[b].Timestamp) {
					return indepRows[a].Timestamp.Before(indepRows[b].Timestamp)
				}
				return indepRows[a].ID < indepRows[b].ID
			})
			unresolvedKeys := make(map[string]bool)
			consecPass := 0
			for _, row := range indepRows {
				if row.Correct {
					consecPass++
					if consecPass >= 2 {
						clear(unresolvedKeys)
					}
					continue
				}
				consecPass = 0
				if k := grade4TopicItemKey(row.Question); k != "" {
					unresolvedKeys[k] = true
				}
			}
			t.UnresolvedIndepDistinct = len(unresolvedKeys)
		}

		// Compute trailing consecutive guided-practice misses (cleared by any
		// subsequent correct practice, quiz or review attempt) so genuinely
		// stuck multi-question practice loops surface for parent home_check
		// without confusing guided struggles with independent quiz misses.
		if pRows := practiceByConcept[t.ConceptID]; len(pRows) > 0 && t.Status != "demonstrated" && t.Status != "retained" {
			combined := make([]storage.AttemptEntry, 0, len(pRows)+len(indepByConcept[t.ConceptID]))
			combined = append(combined, pRows...)
			combined = append(combined, indepByConcept[t.ConceptID]...)
			sort.SliceStable(combined, func(a, b int) bool {
				if !combined[a].Timestamp.Equal(combined[b].Timestamp) {
					return combined[a].Timestamp.Before(combined[b].Timestamp)
				}
				return combined[a].ID < combined[b].ID
			})
			consecPracticeMiss := 0
			practiceMissKeys := make(map[string]bool)
			for _, row := range combined {
				if row.Correct {
					consecPracticeMiss = 0
					clear(practiceMissKeys)
					if t.ConceptID == "arith.div.interpret_remainder" {
						remainderDemand = ""
					}
					continue
				}
				if row.Source == "practice" {
					consecPracticeMiss++
					if t.ConceptID == "arith.div.interpret_remainder" {
						kind, _, _ := strings.Cut(g4StoryCalcKey(t.ConceptID, row.Question), ":")
						if kind == "" || (remainderDemand != "" && remainderDemand != kind) {
							kind = "mixed"
						}
						remainderDemand = kind
					}
					if k := grade4TopicItemKey(row.Question); k != "" {
						practiceMissKeys[k] = true
					}
				}
			}
			t.UnresolvedPracticeConsec = consecPracticeMiss
			t.UnresolvedPracticeDistinct = len(practiceMissKeys)
		}

		// Enrich misses and deterministic error patterns ONLY on topics with misses.
		if misses := missesByConcept[t.ConceptID]; len(misses) > 0 {
			sort.SliceStable(misses, func(a, b int) bool {
				return misses[a].Timestamp.After(misses[b].Timestamp)
			})
			distinctKeys := make(map[string]bool, len(misses))
			patternCounts := make(map[string]int)
			patternDistinctItems := make(map[string]map[string]bool)
			bestPattern := ""
			bestPatternDistinct := 0
			bestPatternCount := 0
			rushed := 0
			examples := make([]topicMissExample, 0, 3)
			for _, m := range misses {
				itemKey := grade4TopicItemKey(m.Question)
				if itemKey != "" {
					distinctKeys[itemKey] = true
				}
				isRushed := m.ElapsedSeconds > 0 && m.ElapsedSeconds < 4
				if isRushed {
					rushed++
				}
				pat := ""
				if t.Status == "needs_check" || t.Status == "mixed" || (t.UnresolvedPracticeConsec >= 4 && t.UnresolvedPracticeDistinct >= 2) {
					pat = grade4DiagnoseAttempt(dag, m)
					if pat != "" {
						patKey := grade4PromptTemplateKey(pat)
						if patKey == "" {
							patKey = pat
						}
						patternCounts[patKey]++
						if patternDistinctItems[patKey] == nil {
							patternDistinctItems[patKey] = make(map[string]bool)
						}
						if itemKey != "" {
							patternDistinctItems[patKey][itemKey] = true
						}
						dCount := len(patternDistinctItems[patKey])
						if dCount == 0 {
							dCount = 1
						}
						if dCount > bestPatternDistinct || (dCount == bestPatternDistinct && patternCounts[patKey] > bestPatternCount) {
							bestPatternDistinct = dCount
							bestPatternCount = patternCounts[patKey]
							bestPattern = pat
						}
					}
					if len(examples) < 3 {
						ex := topicMissExample{
							Question: compactParentStem(m.Question),
							Answer:   formatParentMissAnswer(m.Question, m.Answer),
							Source:   m.Source,
							Pattern:  pat,
							Rushed:   isRushed,
						}
						if !m.Timestamp.IsZero() {
							ex.Date = m.Timestamp.UTC().Format(time.DateOnly)
							ex.Timestamp = m.Timestamp.UTC().Format(time.RFC3339)
						}
						examples = append(examples, ex)
					}
				}
			}
			t.MissCount = len(misses)
			t.DistinctMissCount = len(distinctKeys)
			t.RushedMissCount = rushed
			if bestPattern != "" {
				t.ObservedPattern = bestPattern
				t.ObservedPatternQuestions = bestPatternDistinct
			}
			if len(examples) > 0 {
				t.RecentMisses = examples
			}
		}

		// Course-wide 7-day movement delta.
		prev := prevByConcept[t.ConceptID]
		if weekActiveSet[t.ConceptID] {
			switch t.Status {
			case "retained":
				if prev != "retained" {
					courseWeekly.ConfirmedRetained = append(courseWeekly.ConfirmedRetained, t.Title)
				}
			case "demonstrated":
				if prev != "demonstrated" && prev != "retained" {
					courseWeekly.NewlyDemonstrated = append(courseWeekly.NewlyDemonstrated, t.Title)
				}
			case "needs_check", "mixed":
				courseWeekly.NewOrUnresolvedNeeds = append(courseWeekly.NewOrUnresolvedNeeds, t.Title)
			case "practiced":
				courseWeekly.PracticedNeedsCheck = append(courseWeekly.PracticedNeedsCheck, t.Title)
			}
		}
	}

	strands := make([]grade4StrandSummary, 0, len(grade4StrandOrder))
	for _, name := range grade4StrandOrder {
		strands = append(strands, *strandBuckets[name])
	}

	stance := buildGrade4ParentStance(topics, *weekly, rec, dag, remainderDemand, lanternStatus)
	if s.grade4 && s.eng != nil && stance.Mode == "home_check" && s.eng.Grade4CooledDownConcepts(id, now.Local())[stance.FocusConceptID] {
		stance.Reason += " This topic is on a break. Follow the next step above while it rests."
	}
	return strands, courseWeekly, stance
}

// Use reserved lesson quantities. The two questions change the goal
// while keeping the group size and the extra camper the same.
func remainderHomeQuestion(demand string) (string, string) {
	const setup = "24 campers ride in vans with 6 seats each. "
	switch demand {
	case "full":
		return setup + "How many vans are completely full? What if one more camper arrives?",
			"Ask whether the extra camper fills another van. Count only vans with every seat taken."
	case "needed":
		return setup + "How many vans does everyone need? What if one more camper arrives?",
			"Have your child show where the extra camper would sit. Does everyone have a seat?"
	default:
		return setup + "One more camper arrives. How many vans are full? How many vans do they need?",
			"Ask your child to explain both answers. Which question counts a van with empty seats?"
	}
}

func practicePlacementReason(t *reviewedTopicSummary) string {
	if t.Placement == 0 || t.PlacementCorrect == nil || t.Practice != 0 || t.Independent != 0 {
		return ""
	}
	var text string
	if t.PlacementDontKnow > 0 && t.PlacementDontKnow <= t.Placement-*t.PlacementCorrect {
		wrong := t.Placement - *t.PlacementCorrect - t.PlacementDontKnow
		text = fmt.Sprintf("On the starting check, this topic had %d right, %d wrong and %d “I don’t know”.", *t.PlacementCorrect, wrong, t.PlacementDontKnow)
	} else {
		text = fmt.Sprintf("On the starting check, your child got %d of %d attempts right for this topic.", *t.PlacementCorrect, t.Placement)
	}
	return text + " They haven’t practiced it in a lesson yet."
}

func buildGrade4ParentStance(
	topics []reviewedTopicSummary,
	weekly weeklyEvidence,
	rec *scheduler.RecommendationResponse,
	dag *concepts.DAG,
	remainderDemand, lanternStatus string,
) *grade4ParentStance {
	// Identify the highest-priority genuinely stuck topic strictly from current
	// unresolved independent misses (>= 2 distinct unresolved quiz/review items
	// with no subsequent 2-in-a-row independent recovery), or secondarily a
	// persistent guided-practice stall (>= 4 consecutive practice misses across
	// >= 2 distinct questions without recovery).
	var stuck *reviewedTopicSummary
	var stuckPractice *reviewedTopicSummary
	var recentPractice *reviewedTopicSummary
	var freshMiss *reviewedTopicSummary
	for i := range topics {
		t := &topics[i]
		if t.Status == "needs_check" || t.Status == "mixed" {
			isStuck := (t.Status == "needs_check" || t.RecentStreak < 2) && t.UnresolvedIndepDistinct >= 2
			if isStuck {
				if stuck == nil || t.UnresolvedIndepDistinct > stuck.UnresolvedIndepDistinct || (t.UnresolvedIndepDistinct == stuck.UnresolvedIndepDistinct && t.Timestamp > stuck.Timestamp) {
					stuck = t
				}
			} else if t.Status == "needs_check" || t.RecentStreak < 2 {
				if freshMiss == nil || t.Timestamp > freshMiss.Timestamp {
					freshMiss = t
				}
			}
		}
		if t.UnresolvedPracticeDistinct >= 2 && (recentPractice == nil || t.Timestamp > recentPractice.Timestamp) {
			recentPractice = t
		}
		if t.UnresolvedPracticeConsec >= 4 && t.UnresolvedPracticeDistinct >= 2 {
			if stuckPractice == nil || t.UnresolvedPracticeConsec > stuckPractice.UnresolvedPracticeConsec || (t.UnresolvedPracticeConsec == stuckPractice.UnresolvedPracticeConsec && t.Timestamp > stuckPractice.Timestamp) {
				stuckPractice = t
			}
		}
	}

	// The question and the parent cue must describe one example. Item-
	// specific diagnoses stay with the actual attempt in supporting work.
	promptForConcept := func(cid, title string) (ask, offline string) {
		if cid == productConcept || cid == "" {
			return weekly.Ask, weekly.Offline
		}
		if spec, ok := grade4LessonSpecFor(cid); ok && len(spec.KPs) > 0 {
			ask = cleanParentMathText(spec.KPs[0].ThinkPrompt)
		}
		if ask == "" {
			ask = fmt.Sprintf("Choose one example of %s. How would you solve it?", strings.ToLower(title))
		}
		return ask, "Let your child talk through the example. Ask which step they would check first and why."
	}

	if stuck != nil {
		ask, offline := promptForConcept(stuck.ConceptID, stuck.Title)
		qCount := max(2, stuck.UnresolvedIndepDistinct)
		reason := fmt.Sprintf("%s has %d unresolved independent misses on different questions.", stuck.Title, qCount)
		if len(stuck.BlockedBy) > 0 {
			reason += fmt.Sprintf(" Building %s first will unblock it.", strings.Join(stuck.BlockedBy, " and "))
		}
		return &grade4ParentStance{
			Mode:           "home_check",
			Headline:       "3-minute home check",
			Reason:         reason,
			FocusConceptID: stuck.ConceptID,
			FocusTitle:     stuck.Title,
			Ask:            ask,
			Offline:        offline,
		}
	}

	if stuckPractice != nil {
		ask, offline := promptForConcept(stuckPractice.ConceptID, stuckPractice.Title)
		if stuckPractice.ConceptID == "arith.div.interpret_remainder" {
			ask, offline = remainderHomeQuestion(remainderDemand)
		}
		reason := fmt.Sprintf("%s has %d consecutive guided-practice misses across %d different questions without recovery yet.", stuckPractice.Title, stuckPractice.UnresolvedPracticeConsec, stuckPractice.UnresolvedPracticeDistinct)
		if len(stuckPractice.BlockedBy) > 0 {
			reason += fmt.Sprintf(" Building %s first will unblock it.", strings.Join(stuckPractice.BlockedBy, " and "))
		}
		return &grade4ParentStance{
			Mode:           "home_check",
			Headline:       "3-minute home check",
			Reason:         reason,
			FocusConceptID: stuckPractice.ConceptID,
			FocusTitle:     stuckPractice.Title,
			Ask:            ask,
			Offline:        offline,
		}
	}

	focusCID := productConcept
	focusTitle := "Two-digit multiplication"
	if freshMiss != nil {
		focusCID = freshMiss.ConceptID
		focusTitle = freshMiss.Title
		ask, offline := promptForConcept(focusCID, focusTitle)
		return &grade4ParentStance{
			Mode:           "hands_off",
			Headline:       "Let Mathua handle it",
			Reason:         fmt.Sprintf("%s does not show a repeated independent pattern yet; one miss cannot confirm a pattern. A later independent check can confirm whether more practice is needed.", focusTitle),
			FocusConceptID: focusCID,
			FocusTitle:     focusTitle,
			Ask:            ask,
			Offline:        offline,
		}
	}

	if weekly.ResumeConceptID != "" {
		focusCID = weekly.ResumeConceptID
		if weekly.ResumeTitle != "" {
			focusTitle = weekly.ResumeTitle
		} else if dag != nil {
			if c := dag.Concept(focusCID); c != nil {
				focusTitle = c.Label
			}
		}
	} else if rec != nil && rec.Primary != nil && rec.Primary.ConceptID != "" {
		focusCID = rec.Primary.ConceptID
		if rec.Primary.ConceptTitle != "" {
			focusTitle = rec.Primary.ConceptTitle
		} else if dag != nil {
			if c := dag.Concept(focusCID); c != nil {
				focusTitle = c.Label
			}
		}
	}
	var placementMissTopics []string
	practiced := 0
	if (lanternStatus == "placement" || lanternStatus == "practiced") && weekly.LanternPlacement > 0 && weekly.LanternPlacementCorrect != nil && *weekly.LanternPlacementCorrect < weekly.LanternPlacement && !weekly.LanternPlacementRetry.resolved() {
		placementMissTopics = append(placementMissTopics, "Two-digit multiplication")
		if lanternStatus == "practiced" {
			practiced++
		}
	}
	for i := range topics {
		t := &topics[i]
		if t.Independent == 0 && t.Placement > 0 && t.PlacementCorrect != nil && *t.PlacementCorrect < t.Placement && !t.PlacementRetry.resolved() {
			placementMissTopics = append(placementMissTopics, t.Title)
			if t.Practice > 0 {
				practiced++
			}
		}
	}
	ask, offline := promptForConcept(focusCID, focusTitle)
	reason := "Let Mathua guide the next step and check back after a few sessions."
	if p := recentPractice; p != nil {
		reason = fmt.Sprintf("%s had misses on %d different practice questions. These were guided practice.", p.Title, p.UnresolvedPracticeDistinct)
		if len(p.BlockedBy) > 0 {
			reason += " Mathua is working on earlier skills first."
		}
		reason += " Follow the next lesson and check back after practice."
	} else if weekly.DueReviewCount > 0 {
		reason = fmt.Sprintf("%d spaced review(s) are currently due in Mathua's queue. No parent step-in needed.", weekly.DueReviewCount)
	} else if len(placementMissTopics) > 0 {
		listed := placementMissTopics
		suffix := ""
		if len(listed) > 3 {
			suffix = fmt.Sprintf(" +%d more", len(listed)-3)
			listed = listed[:3]
		}
		n := len(placementMissTopics)
		reason = fmt.Sprintf("The starting check flagged %d %s to watch (%s%s).", n, map[bool]string{true: "topic", false: "topics"}[n == 1], strings.Join(listed, ", "), suffix)
		switch {
		case practiced == 1 && n == 1:
			reason += " Your child has practiced this topic."
		case practiced == n:
			reason += " Your child has practiced each of them."
		case practiced > 0:
			reason += fmt.Sprintf(" Your child has practiced %d of these %d topics.", practiced, n)
		}
		reason += " Mathua can offer another lesson while you wait for an independent check. Check back after a few sessions."
	}
	return &grade4ParentStance{
		Mode:           "hands_off",
		Headline:       "Let Mathua handle it",
		Reason:         reason,
		FocusConceptID: focusCID,
		FocusTitle:     focusTitle,
		Ask:            ask,
		Offline:        offline,
	}
}
