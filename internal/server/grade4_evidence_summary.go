package server

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Grade4SummaryRef points back to an existing record inside the owner export
// without duplicating prompt text, answers or private simulator state.
type Grade4SummaryRef struct {
	ConceptID  string `json:"concept_id"`
	EventID    string `json:"event_id,omitempty"`
	AttemptRef string `json:"attempt_ref,omitempty"`
	ItemRef    string `json:"item_ref,omitempty"`
	Source     string `json:"source,omitempty"`
	Timestamp  string `json:"timestamp,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Grade4MetricCount pairs an observable numerator, denominator and supporting export refs.
type Grade4MetricCount struct {
	Count       int                `json:"count"`
	Denominator int                `json:"denominator"`
	Records     []Grade4SummaryRef `json:"records,omitempty"`
}

// Grade4CoverageSummary breaks down the reviewed Grade 4 course without
// conflating placement, practice, same-day recovery and delayed retention.
type Grade4CoverageSummary struct {
	Denominator        int `json:"denominator"`
	NotReached         int `json:"not_reached"`
	Insufficient       int `json:"insufficient"`
	PracticedOrSameDay int `json:"practiced_or_same_day"`
	Demonstrated       int `json:"demonstrated"`
	DelayedRetained    int `json:"delayed_retained"`
	NeedsCheck         int `json:"needs_check"`
}

// Grade4DiagnosticCoverage keeps historical attempt linkage counts separate
// from retained event detail so ring eviction is never conflated with missing
// or legacy records.
type Grade4DiagnosticCoverage struct {
	TotalAttempts                 int    `json:"total_attempts"`
	LinkedAttempts                int    `json:"linked_attempts"`
	OutsideRetainedWindowAttempts int    `json:"outside_retained_window_attempts"`
	UnknownProvenanceAttempts     int    `json:"unknown_provenance_attempts"`
	RetentionLimit                int    `json:"retention_limit,omitempty"`
	LifecycleRetentionLimit       int    `json:"lifecycle_retention_limit,omitempty"`
	RetainedEvents                int    `json:"retained_events"`
	TotalEventsRecorded           int    `json:"total_events_recorded"`
	EvictedEvents                 int    `json:"evicted_events"`
	EvictedLifecycleEvents        int    `json:"evicted_lifecycle_events,omitempty"`
	RetainedSince                 string `json:"retained_since,omitempty"`
}

// Grade4RoutingDecision captures one recorded task-selection event grounded in
// the served recommendation and resulting origin without guessing click targets.
type Grade4RoutingDecision struct {
	EventID        string `json:"event_id"`
	Timestamp      string `json:"timestamp,omitempty"`
	ConceptID      string `json:"concept_id"`
	StartedKind    string `json:"started_kind,omitempty"`
	Origin         string `json:"selection_origin,omitempty"`
	RecommendedID  string `json:"recommended_concept_id,omitempty"`
	RecommendedWhy string `json:"recommended_reason,omitempty"`
	RelevantPrereq string `json:"relevant_prereq,omitempty"`
	BeforeStatus   string `json:"before_status,omitempty"`
	Matched        *bool  `json:"matched_recommendation,omitempty"`
}

// Grade4RoutingSummary aggregates attributable task-selection decisions.
type Grade4RoutingSummary struct {
	TotalDecisions     int                     `json:"total_decisions"`
	FollowedCount      int                     `json:"followed_count"`
	BypassedCount      int                     `json:"bypassed_count"`
	ResumedCount       int                     `json:"resumed_count"`
	UnknownOriginCount int                     `json:"unknown_origin_count"`
	ByOrigin           map[string]int          `json:"by_origin,omitempty"`
	Decisions          []Grade4RoutingDecision `json:"decisions,omitempty"`
}

// Grade4RecoverySequence reconstructs the observable learning sequence after a
// miss strictly from export records. Outcome labels describe observed sequences
// only and never assert that a specific explanation caused learning.
type Grade4RecoverySequence struct {
	ConceptID           string             `json:"concept_id"`
	InitialMissSource   string             `json:"initial_miss_source"`
	InitialMissAt       string             `json:"initial_miss_at,omitempty"`
	InitialMissRef      string             `json:"initial_miss_ref,omitempty"`
	ObservedError       string             `json:"observed_error,omitempty"`
	InterventionKind    string             `json:"intervention_kind,omitempty"`
	GuidedRetries       int                `json:"guided_retries"`
	GuidedRetryCorrect  int                `json:"guided_retry_correct"`
	RelapseCount        int                `json:"relapse_count,omitempty"`
	RepeatedItemPasses  int                `json:"repeated_item_passes,omitempty"`
	UnverifiedPasses    int                `json:"unverified_passes,omitempty"`
	ImmediateRecovery   bool               `json:"immediate_recovery"`
	IndependentRecovery bool               `json:"independent_recovery"`
	DelayedRecovery     bool               `json:"delayed_recovery"`
	ContinuedDifficulty bool               `json:"continued_difficulty"`
	SequenceOutcome     string             `json:"sequence_outcome"`
	Records             []Grade4SummaryRef `json:"records,omitempty"`
}

// Grade4LearningJourney traces one concept from placement/first gap through
// supported practice, fresh independent checks, prompt-surface variation
// and delayed retention, keeping no_opportunity, unknown and unverified
// distinct from learner difficulty.
type Grade4LearningJourney struct {
	ConceptID                 string             `json:"concept_id"`
	Status                    string             `json:"status"`
	PlacementOrigin           string             `json:"placement_origin"` // tested_gap, tested_known, seeded_known, not_tested
	GapObserved               bool               `json:"gap_observed"`
	GapSource                 string             `json:"gap_source,omitempty"`
	GapAt                     string             `json:"gap_at,omitempty"`
	GapDiagnosis              string             `json:"gap_diagnosis,omitempty"`
	SupportedSuccess          bool               `json:"supported_success"`
	SupportedCount            int                `json:"supported_count"`
	IndependentFreshSuccess   bool               `json:"independent_fresh_success"`
	FreshIndependentCount     int                `json:"fresh_independent_count"`
	TransferEvidence          string             `json:"transfer_evidence"` // prompt_variation_unverified, cross_surface_same_template, same_template_only, no_opportunity, unverified
	DelayedRetention          string             `json:"delayed_retention"` // retained, lapsed, no_opportunity, unverified
	JourneyStage              string             `json:"journey_stage"`     // delayed_retention, delayed_lapse, independent_fresh, supported_only, unresolved_gap, unverified_evidence, no_gap_demonstrated, no_opportunity
	TimeToSupportAttempts     int                `json:"time_to_support_attempts,omitempty"`
	TimeToAdvancementAttempts int                `json:"time_to_advancement_attempts,omitempty"`
	EvidenceRefs              []Grade4SummaryRef `json:"evidence_refs,omitempty"`
}

// Grade4EfficiencyDistribution summarizes observable attempt counts to a
// milestone without conflating no_opportunity or unresolved topics with zero.
type Grade4EfficiencyDistribution struct {
	ReachedCount        int                `json:"reached_count"`
	Denominator         int                `json:"denominator"`
	MedianAttempts      int                `json:"median_attempts,omitempty"`
	MaxAttempts         int                `json:"max_attempts,omitempty"`
	NoOpportunityCount  int                `json:"no_opportunity_count,omitempty"`
	UnresolvedCount     int                `json:"unresolved_count,omitempty"`
	HighEffortThreshold int                `json:"high_effort_threshold,omitempty"`
	HighEffortCount     int                `json:"high_effort_count,omitempty"`
	Records             []Grade4SummaryRef `json:"records,omitempty"`
}

// Grade4EfficiencyAudit surfaces observable instructional and learner
// efficiency signals strictly from existing owner export records.
type Grade4EfficiencyAudit struct {
	RepeatedUnsuccessfulExplanations    Grade4MetricCount            `json:"repeated_unsuccessful_explanations"`
	TimeToSupport                       Grade4EfficiencyDistribution `json:"time_to_support"`
	TimeToAdvancement                   Grade4EfficiencyDistribution `json:"time_to_advancement"`
	PossibleRedundancy                  Grade4MetricCount            `json:"possible_redundancy"`
	OverloadSignals                     Grade4MetricCount            `json:"overload_signals"`
	MissedIndependentCheckOpportunities Grade4MetricCount            `json:"missed_independent_check_opportunities"`
	EvidenceStateBreakdown              map[string]int               `json:"evidence_state_breakdown"`
}

// Grade4PracticeBurden measures practice volume against existing mastery,
// placement-seeded knowledge and repeated stems.
type Grade4PracticeBurden struct {
	TotalPractice            int                `json:"total_practice"`
	PracticeWhileMastered    int                `json:"practice_while_mastered"`
	PracticeOnPlacementKnown int                `json:"practice_on_placement_known"`
	RepeatedStemPractice     int                `json:"repeated_stem_practice"`
	Records                  []Grade4SummaryRef `json:"records,omitempty"`
}

// Grade4MisconceptionGroup summarizes recurring deterministic diagnosis patterns
// strictly partitioned by independent (quiz/review), guided (practice) and placement (diagnostic) source.
type Grade4MisconceptionGroup struct {
	ConceptID     string             `json:"concept_id"`
	SourceGroup   string             `json:"source_group"` // "independent", "guided" or "placement"
	Pattern       string             `json:"pattern"`
	Count         int                `json:"count"`
	DistinctItems int                `json:"distinct_items"`
	Records       []Grade4SummaryRef `json:"records,omitempty"`
}

// Grade4ExportSummary is a read-only summary of strictly observable counts
// derived solely from an existing owner JSON export payload. It never reads
// database tables, scheduler internals or simulator private truth and never
// infers causes or creates rankings or dashboards.
type Grade4ExportSummary struct {
	SchemaVersion             string                     `json:"schema_version"`
	ExportedAt                string                     `json:"exported_at,omitempty"`
	Coverage                  Grade4CoverageSummary      `json:"coverage"`
	Strands                   []grade4StrandSummary      `json:"strands,omitempty"`
	WeeklyDelta               *grade4CourseWeekly        `json:"weekly_delta,omitempty"`
	DiagnosticCoverage        Grade4DiagnosticCoverage   `json:"diagnostic_coverage"`
	RoutingHistory            Grade4RoutingSummary       `json:"routing_history"`
	RecoveryHistory           []Grade4RecoverySequence   `json:"recovery_history,omitempty"`
	LearningJourneys          []Grade4LearningJourney    `json:"learning_journeys,omitempty"`
	EfficiencyAudit           Grade4EfficiencyAudit      `json:"efficiency_audit"`
	PracticeBurden            Grade4PracticeBurden       `json:"practice_burden"`
	InstructionalFriction     Grade4MetricCount          `json:"instructional_friction"`
	MultipleErrorTopics       Grade4MetricCount          `json:"multiple_error_topics"`
	RecurringMisconceptions   []Grade4MisconceptionGroup `json:"recurring_misconceptions,omitempty"`
	UnresolvedOrPrereqSignals Grade4MetricCount          `json:"unresolved_or_prereq_signals"`
	PracticeWhileMastered     Grade4MetricCount          `json:"practice_while_mastered"`
	DelayedIndependentChecks  Grade4MetricCount          `json:"delayed_independent_checks"`
	LegacyUnknownAttempts     int                        `json:"legacy_unknown_attempts"`
}

type exportPayloadEnvelope struct {
	Weekly       *weeklyEvidence         `json:"weekly"`
	Topics       []reviewedTopicSummary  `json:"topics"`
	Strands      []grade4StrandSummary   `json:"strands,omitempty"`
	CourseWeekly *grade4CourseWeekly     `json:"course_weekly,omitempty"`
	Stance       *grade4ParentStance     `json:"stance,omitempty"`
	Diagnostics  *familyDiagnosticBundle `json:"diagnostics"`
	Summary      *Grade4ExportSummary    `json:"summary,omitempty"`
}

// SummarizeGrade4Export computes strictly observable read-only signal counts
// purely from the JSON bytes of an existing owner export.
func SummarizeGrade4Export(exportJSON []byte) (*Grade4ExportSummary, error) {
	var env exportPayloadEnvelope
	if err := json.Unmarshal(exportJSON, &env); err != nil {
		return nil, fmt.Errorf("parse owner export: %w", err)
	}
	if env.Diagnostics == nil {
		return nil, fmt.Errorf("owner export missing diagnostics bundle")
	}
	out := summarizeGrade4ExportData(env.Topics, env.Diagnostics, env.Strands, env.CourseWeekly, nil, nil, time.Time{})
	if out != nil && len(out.RecurringMisconceptions) == 0 && env.Summary != nil && len(env.Summary.RecurringMisconceptions) > 0 {
		out.RecurringMisconceptions = env.Summary.RecurringMisconceptions
	}
	return out, nil
}

func summarizeGrade4ExportData(
	topics []reviewedTopicSummary,
	diag *familyDiagnosticBundle,
	strands []grade4StrandSummary,
	courseWeekly *grade4CourseWeekly,
	history []storage.AttemptEntry,
	dag *concepts.DAG,
	cutoff time.Time,
) *Grade4ExportSummary {
	if diag == nil {
		return nil
	}
	totalAttempts := diag.TotalAttempts
	linkedAttempts := diag.LinkedAttempts
	outsideAttempts := diag.OutsideRetainedWindowAttempts
	unknownAttempts := diag.UnknownProvenanceAttempts
	if totalAttempts == 0 && len(diag.Attempts) > 0 {
		// Backward compatibility for legacy owner export JSONs written before
		// total_attempts/linked_attempts existed: derive exact counts from attempt rows.
		totalAttempts = len(diag.Attempts)
		linkedAttempts = 0
		outsideAttempts = 0
		unknownAttempts = 0
		for _, a := range diag.Attempts {
			switch a.Provenance {
			case "recorded":
				linkedAttempts++
			case "outside_retained_window":
				outsideAttempts++
			default:
				unknownAttempts++
			}
		}
	} else if unknownAttempts == 0 && diag.LegacyUnknownAttempts > 0 {
		unknownAttempts = diag.LegacyUnknownAttempts
	}
	retainedEvents := diag.Meta.RetainedEvents
	if retainedEvents == 0 && len(diag.Events) > 0 {
		retainedEvents = len(diag.Events)
	}
	totalRecorded := diag.Meta.TotalEventsRecorded
	if totalRecorded < retainedEvents+diag.Meta.EvictedEvents+diag.Meta.EvictedLifecycleEvents {
		totalRecorded = retainedEvents + diag.Meta.EvictedEvents + diag.Meta.EvictedLifecycleEvents
	}
	out := &Grade4ExportSummary{
		SchemaVersion:         diag.Meta.SchemaVersion,
		ExportedAt:            diag.Meta.ExportedAt,
		Strands:               strands,
		WeeklyDelta:           courseWeekly,
		LegacyUnknownAttempts: unknownAttempts,
		DiagnosticCoverage: Grade4DiagnosticCoverage{
			TotalAttempts:                 totalAttempts,
			LinkedAttempts:                linkedAttempts,
			OutsideRetainedWindowAttempts: outsideAttempts,
			UnknownProvenanceAttempts:     unknownAttempts,
			RetentionLimit:                diag.Meta.RetentionLimit,
			LifecycleRetentionLimit:       diag.Meta.LifecycleRetentionLimit,
			RetainedEvents:                retainedEvents,
			TotalEventsRecorded:           totalRecorded,
			EvictedEvents:                 diag.Meta.EvictedEvents,
			EvictedLifecycleEvents:        diag.Meta.EvictedLifecycleEvents,
			RetainedSince:                 diag.Meta.RetainedSince,
		},
		Coverage: Grade4CoverageSummary{
			Denominator: len(topics),
		},
	}

	// 1. Coverage breakdown across reviewed topics from the export itself.
	for _, t := range topics {
		switch t.Status {
		case "untested":
			out.Coverage.NotReached++
		case "placement", "early_check", "limited":
			out.Coverage.Insufficient++
		case "practiced":
			out.Coverage.PracticedOrSameDay++
		case "retained":
			out.Coverage.DelayedRetained++
		case "demonstrated":
			if t.SameDayRecovery {
				out.Coverage.PracticedOrSameDay++
			} else {
				out.Coverage.Demonstrated++
			}
		case "needs_check", "mixed":
			out.Coverage.NeedsCheck++
		}
	}

	// Index progress timestamps and recorded attempt events from the export only.
	masteredAt := make(map[string]time.Time, len(diag.Progress))
	progressByConcept := make(map[string]diagnosticProgressRow, len(diag.Progress))
	for _, p := range diag.Progress {
		progressByConcept[p.ConceptID] = p
		if p.MasteredAt != "" {
			if ts, err := time.Parse(time.RFC3339, p.MasteredAt); err == nil {
				masteredAt[p.ConceptID] = ts
			}
		}
	}
	eventByID := make(map[string]grade4DiagEvent, len(diag.Events))
	for _, ev := range diag.Events {
		eventByID[ev.EventID] = ev
	}

	// Track per-concept distinct incorrect items, independent anchor timestamps,
	// practice attempts and delayed independent checks.
	attemptedConcepts := make(map[string]bool)
	distinctMissItems := make(map[string]map[string]diagnosticAttemptRow)
	practiceAttempts := 0
	indepAttempts := 0
	earliestIndepCorrect := make(map[string]time.Time)
	seenDelayedItems := make(map[string]map[string]bool)

	attempts := append([]diagnosticAttemptRow(nil), diag.Attempts...)
	sort.SliceStable(attempts, func(i, j int) bool {
		return attempts[i].Timestamp < attempts[j].Timestamp
	})

	for _, a := range attempts {
		attemptedConcepts[a.ConceptID] = true
		ts, _ := time.Parse(time.RFC3339, a.Timestamp)
		itemKey := a.ItemRef
		if itemKey == "" {
			itemKey = a.Question
		}
		if !a.Correct && (a.Source == "practice" || a.Source == "quiz" || a.Source == "review") {
			if distinctMissItems[a.ConceptID] == nil {
				distinctMissItems[a.ConceptID] = make(map[string]diagnosticAttemptRow)
			}
			if _, exists := distinctMissItems[a.ConceptID][itemKey]; !exists {
				distinctMissItems[a.ConceptID][itemKey] = a
			}
		}
		if a.Source == "practice" {
			practiceAttempts++
			whileMastered := false
			detail := ""
			if ev, ok := eventByID[a.EventID]; ok {
				// Authoritative event recorded before-status at write time: remedial
				// practice after demotion (BeforeStatus == PRACTICING) is never flagged.
				if ev.BeforeStatus == "MASTERED" {
					whileMastered = true
					detail = "practice_before_status_mastered"
				}
			} else if p, ok := progressByConcept[a.ConceptID]; ok && p.Status == "MASTERED" {
				if mt, ok := masteredAt[a.ConceptID]; ok && !ts.IsZero() && ts.After(mt) {
					whileMastered = true
					detail = "legacy_practice_after_mastered_at"
				}
			}
			if whileMastered {
				out.PracticeWhileMastered.Count++
				out.PracticeWhileMastered.Records = append(out.PracticeWhileMastered.Records, Grade4SummaryRef{
					ConceptID:  a.ConceptID,
					EventID:    a.EventID,
					AttemptRef: a.AttemptRef,
					ItemRef:    a.ItemRef,
					Source:     a.Source,
					Timestamp:  a.Timestamp,
					Detail:     detail,
				})
			}
		}
		if a.Source == "quiz" || a.Source == "review" {
			indepAttempts++
			if !ts.IsZero() {
				if prev, ok := earliestIndepCorrect[a.ConceptID]; ok && ts.Sub(prev) >= 7*24*time.Hour {
					isFreshDelayed := a.ItemRef != "" && !seenDelayedItems[a.ConceptID][a.ItemRef]
					if !a.Correct {
						out.DelayedIndependentChecks.Count++
						out.DelayedIndependentChecks.Records = append(out.DelayedIndependentChecks.Records, Grade4SummaryRef{
							ConceptID:  a.ConceptID,
							EventID:    a.EventID,
							AttemptRef: a.AttemptRef,
							ItemRef:    a.ItemRef,
							Source:     a.Source,
							Timestamp:  a.Timestamp,
							Detail:     "delayed_independent_miss",
						})
					} else if isFreshDelayed {
						out.DelayedIndependentChecks.Count++
						out.DelayedIndependentChecks.Records = append(out.DelayedIndependentChecks.Records, Grade4SummaryRef{
							ConceptID:  a.ConceptID,
							EventID:    a.EventID,
							AttemptRef: a.AttemptRef,
							ItemRef:    a.ItemRef,
							Source:     a.Source,
							Timestamp:  a.Timestamp,
							Detail:     "delayed_independent_pass",
						})
					} else {
						out.DelayedIndependentChecks.Records = append(out.DelayedIndependentChecks.Records, Grade4SummaryRef{
							ConceptID:  a.ConceptID,
							EventID:    a.EventID,
							AttemptRef: a.AttemptRef,
							ItemRef:    a.ItemRef,
							Source:     a.Source,
							Timestamp:  a.Timestamp,
							Detail:     "delayed_independent_repeat_unverified",
						})
					}
				}
				if a.Correct && a.ItemRef != "" && !seenDelayedItems[a.ConceptID][a.ItemRef] {
					if prev, ok := earliestIndepCorrect[a.ConceptID]; !ok || ts.Before(prev) {
						earliestIndepCorrect[a.ConceptID] = ts
					}
				}
			}
		}
		if a.ItemRef != "" {
			if seenDelayedItems[a.ConceptID] == nil {
				seenDelayedItems[a.ConceptID] = make(map[string]bool)
			}
			seenDelayedItems[a.ConceptID][a.ItemRef] = true
		}
	}

	// 2. Multiple-error topics: strictly observable count of concepts with >= 2
	// distinct incorrect items (does not assert a single underlying misconception).
	out.MultipleErrorTopics.Denominator = len(attemptedConcepts)
	cids := make([]string, 0, len(distinctMissItems))
	for cid := range distinctMissItems {
		cids = append(cids, cid)
	}
	sort.Strings(cids)
	for _, cid := range cids {
		byItem := distinctMissItems[cid]
		if len(byItem) < 2 {
			continue
		}
		out.MultipleErrorTopics.Count++
		refs := make([]Grade4SummaryRef, 0, len(byItem))
		for _, a := range byItem {
			refs = append(refs, Grade4SummaryRef{
				ConceptID:  a.ConceptID,
				EventID:    a.EventID,
				AttemptRef: a.AttemptRef,
				ItemRef:    a.ItemRef,
				Source:     a.Source,
				Timestamp:  a.Timestamp,
				Detail:     "distinct_incorrect_item",
			})
		}
		sort.Slice(refs, func(i, j int) bool { return refs[i].Timestamp < refs[j].Timestamp })
		out.MultipleErrorTopics.Records = append(out.MultipleErrorTopics.Records, refs...)
	}

	// 3. Unresolved or prerequisite-recommended signals: observable review
	// signals without claiming a learner stalled or clicked a recommendation.
	signalUniverse := make(map[string]bool, len(attemptedConcepts))
	for cid := range attemptedConcepts {
		signalUniverse[cid] = true
	}
	signalSeen := make(map[string]bool)
	for _, ev := range diag.Events {
		if (ev.EventType == "task_started" || ev.EventType == "practice_batch_served") && ev.ConceptID != "" {
			signalUniverse[ev.ConceptID] = true
		}
		if (ev.EventType == "task_started" || ev.EventType == "practice_batch_served") &&
			ev.RecommendedWhy == "prerequisite" && ev.MatchedRecommendation != nil && *ev.MatchedRecommendation &&
			ev.ConceptID != "" && !signalSeen[ev.ConceptID] {
			signalSeen[ev.ConceptID] = true
			out.UnresolvedOrPrereqSignals.Count++
			out.UnresolvedOrPrereqSignals.Records = append(out.UnresolvedOrPrereqSignals.Records, Grade4SummaryRef{
				ConceptID: ev.ConceptID,
				EventID:   ev.EventID,
				ItemRef:   ev.ItemRef,
				Source:    ev.Source,
				Timestamp: ev.Timestamp,
				Detail:    "prerequisite_recommended_at_request",
			})
		}
	}
	for _, t := range topics {
		if (t.Status == "needs_check" || t.Status == "mixed") && !signalSeen[t.ConceptID] {
			signalUniverse[t.ConceptID] = true
			signalSeen[t.ConceptID] = true
			out.UnresolvedOrPrereqSignals.Count++
			out.UnresolvedOrPrereqSignals.Records = append(out.UnresolvedOrPrereqSignals.Records, Grade4SummaryRef{
				ConceptID: t.ConceptID,
				Timestamp: t.Timestamp,
				Detail:    "unresolved_" + t.Status,
			})
		}
	}
	out.UnresolvedOrPrereqSignals.Denominator = len(signalUniverse)

	// 4. Deterministic recurring misconceptions partitioned strictly by
	// independent (quiz/review), guided (practice) and placement (diagnostic).
	// Derived directly from exact per-attempt ObservedDiagnosis (falling back
	// to raw history only for legacy exports that predate ObservedDiagnosis) so
	// live export and offline SummarizeGrade4Export always agree.
	{
		type mKey struct {
			cid   string
			group string
			pat   string
		}
		type mAgg struct {
			display string
			items   map[string]bool
			refs    []Grade4SummaryRef
			count   int
		}
		aggs := make(map[mKey]*mAgg)
		usedExportDiag := false
		for _, a := range attempts {
			if a.Correct || a.ObservedDiagnosis == "" {
				continue
			}
			usedExportDiag = true
			group := ""
			switch a.Source {
			case "quiz", "review":
				group = "independent"
			case "practice":
				group = "guided"
			case "diagnostic":
				group = "placement"
			default:
				continue
			}
			normPat := grade4PromptTemplateKey(a.ObservedDiagnosis)
			if normPat == "" {
				normPat = a.ObservedDiagnosis
			}
			k := mKey{cid: a.ConceptID, group: group, pat: normPat}
			agg := aggs[k]
			if agg == nil {
				agg = &mAgg{display: a.ObservedDiagnosis, items: make(map[string]bool)}
				aggs[k] = agg
			}
			agg.count++
			if a.ItemRef != "" {
				agg.items[a.ItemRef] = true
			} else if ik := grade4TopicItemKey(a.Question); ik != "" {
				agg.items[ik] = true
			}
			if len(agg.refs) < 5 {
				agg.refs = append(agg.refs, Grade4SummaryRef{
					ConceptID:  a.ConceptID,
					EventID:    a.EventID,
					AttemptRef: a.AttemptRef,
					ItemRef:    a.ItemRef,
					Source:     a.Source,
					Timestamp:  a.Timestamp,
					Detail:     group + "_diagnosis",
				})
			}
		}
		if !usedExportDiag && len(history) > 0 {
			exportedCutoff := cutoff
			hasCutoff := !cutoff.IsZero()
			wholeSecondCutoff := false
			if !hasCutoff && diag.Meta.ExportedAt != "" {
				if parsed, err := time.Parse(time.RFC3339, diag.Meta.ExportedAt); err == nil {
					exportedCutoff, hasCutoff, wholeSecondCutoff = parsed, true, true
				}
			}
			for _, a := range history {
				if a.Correct {
					continue
				}
				if hasCutoff {
					if wholeSecondCutoff && a.Timestamp.Truncate(time.Second).After(exportedCutoff) {
						continue
					}
					if !wholeSecondCutoff && a.Timestamp.After(exportedCutoff) {
						continue
					}
				}
				group := ""
				switch a.Source {
				case "quiz", "review":
					group = "independent"
				case "practice":
					group = "guided"
				case "diagnostic":
					group = "placement"
				default:
					continue
				}
				pat := grade4DiagnoseAttempt(dag, a)
				if pat == "" {
					continue
				}
				normPat := grade4PromptTemplateKey(pat)
				if normPat == "" {
					normPat = pat
				}
				k := mKey{cid: a.ConceptID, group: group, pat: normPat}
				agg := aggs[k]
				if agg == nil {
					agg = &mAgg{display: pat, items: make(map[string]bool)}
					aggs[k] = agg
				}
				agg.count++
				if ik := grade4TopicItemKey(a.Question); ik != "" {
					agg.items[ik] = true
				}
				if len(agg.refs) < 5 {
					ts := ""
					if !a.Timestamp.IsZero() {
						ts = a.Timestamp.UTC().Format(time.RFC3339)
					}
					agg.refs = append(agg.refs, Grade4SummaryRef{
						ConceptID: a.ConceptID,
						Source:    a.Source,
						Timestamp: ts,
						Detail:    group + "_diagnosis",
					})
				}
			}
		}
		if len(aggs) > 0 {
			groups := make([]Grade4MisconceptionGroup, 0, len(aggs))
			for k, agg := range aggs {
				groups = append(groups, Grade4MisconceptionGroup{
					ConceptID:     k.cid,
					SourceGroup:   k.group,
					Pattern:       agg.display,
					Count:         agg.count,
					DistinctItems: len(agg.items),
					Records:       agg.refs,
				})
			}
			sort.Slice(groups, func(i, j int) bool {
				if groups[i].Count != groups[j].Count {
					return groups[i].Count > groups[j].Count
				}
				if groups[i].ConceptID != groups[j].ConceptID {
					return groups[i].ConceptID < groups[j].ConceptID
				}
				if groups[i].SourceGroup != groups[j].SourceGroup {
					return groups[i].SourceGroup < groups[j].SourceGroup
				}
				return groups[i].Pattern < groups[j].Pattern
			})
			out.RecurringMisconceptions = groups
		}
	}

	out.PracticeWhileMastered.Denominator = practiceAttempts
	out.DelayedIndependentChecks.Denominator = indepAttempts

	// 5. Phase 2 Routing History: aggregate attributable selection decisions from
	// retained lifecycle events without fabricating unrecorded origins.
	routingByOrigin := make(map[string]int)
	for _, ev := range diag.Events {
		if ev.EventType != "task_started" && ev.EventType != "task_resumed" && ev.EventType != "practice_batch_served" && ev.EventType != "placement_started" {
			continue
		}
		origin := ev.SelectionOrigin
		if origin == "" {
			switch {
			case ev.EventType == "task_resumed":
				origin = "resumed"
			case ev.EventType == "placement_started":
				origin = "placement_driven"
			case ev.MatchedRecommendation != nil && *ev.MatchedRecommendation:
				origin = "recommended"
			case ev.MatchedRecommendation != nil && !*ev.MatchedRecommendation:
				origin = "learner_selected"
			default:
				origin = "unknown"
			}
		}
		out.RoutingHistory.TotalDecisions++
		routingByOrigin[origin]++
		switch {
		case origin == "resumed":
			out.RoutingHistory.ResumedCount++
		case origin == "unknown":
			out.RoutingHistory.UnknownOriginCount++
		case ev.MatchedRecommendation != nil:
			if *ev.MatchedRecommendation {
				out.RoutingHistory.FollowedCount++
			} else {
				out.RoutingHistory.BypassedCount++
			}
		}
		out.RoutingHistory.Decisions = append(out.RoutingHistory.Decisions, Grade4RoutingDecision{
			EventID:        ev.EventID,
			Timestamp:      ev.Timestamp,
			ConceptID:      ev.ConceptID,
			StartedKind:    ev.StartedKind,
			Origin:         origin,
			RecommendedID:  ev.RecommendedID,
			RecommendedWhy: ev.RecommendedWhy,
			RelevantPrereq: ev.RelevantPrereq,
			BeforeStatus:   ev.BeforeStatus,
			Matched:        ev.MatchedRecommendation,
		})
	}
	if len(routingByOrigin) > 0 {
		out.RoutingHistory.ByOrigin = routingByOrigin
	}

	// 6. Phase 3 & 4 Recovery Sequences, P1 Learning Journeys, Practice Burden,
	// Instructional Friction and Learner Efficiency Audit.
	// Reconstructed purely from chronological attempts + linked events using
	// exact per-attempt ObservedDiagnosis and ItemRef freshness without private
	// simulator state or causal claims.
	attemptsByConcept := make(map[string][]diagnosticAttemptRow)
	seenPracticeStem := make(map[string]bool)
	hadPriorMiss := make(map[string]bool)
	dayTotalAttempts := make(map[string]int)
	dayConceptConsecMiss := make(map[string]int)
	dayOverloadFlagged := make(map[string]Grade4SummaryRef)
	out.PracticeBurden.TotalPractice = practiceAttempts
	out.PracticeBurden.PracticeWhileMastered = out.PracticeWhileMastered.Count
	redundancyRefs := make([]Grade4SummaryRef, 0)
	redundancySeen := make(map[string]bool)
	for _, r := range out.PracticeWhileMastered.Records {
		k := r.AttemptRef + "|" + r.Timestamp
		if !redundancySeen[k] {
			redundancySeen[k] = true
			if len(redundancyRefs) < 25 {
				redundancyRefs = append(redundancyRefs, r)
			}
		}
	}
	redundancyCount := out.PracticeWhileMastered.Count
	for _, a := range attempts {
		attemptsByConcept[a.ConceptID] = append(attemptsByConcept[a.ConceptID], a)
		if !a.Correct {
			hadPriorMiss[a.ConceptID] = true
		}
		dayKey := ""
		if len(a.Timestamp) >= 10 {
			dayKey = a.Timestamp[:10]
		}
		if dayKey != "" {
			dayTotalAttempts[dayKey]++
			dcKey := dayKey + "|" + a.ConceptID
			if !a.Correct {
				dayConceptConsecMiss[dcKey]++
				if dayConceptConsecMiss[dcKey] >= 4 {
					if _, exists := dayOverloadFlagged[dayKey]; !exists {
						dayOverloadFlagged[dayKey] = Grade4SummaryRef{
							ConceptID:  a.ConceptID,
							EventID:    a.EventID,
							AttemptRef: a.AttemptRef,
							ItemRef:    a.ItemRef,
							Source:     a.Source,
							Timestamp:  a.Timestamp,
							Detail:     "four_plus_consecutive_misses_in_day",
						}
					}
				}
			} else {
				dayConceptConsecMiss[dcKey] = 0
			}
			if dayTotalAttempts[dayKey] > 35 {
				if _, exists := dayOverloadFlagged[dayKey]; !exists {
					dayOverloadFlagged[dayKey] = Grade4SummaryRef{
						ConceptID:  a.ConceptID,
						EventID:    a.EventID,
						AttemptRef: a.AttemptRef,
						ItemRef:    a.ItemRef,
						Source:     a.Source,
						Timestamp:  a.Timestamp,
						Detail:     "high_daily_attempt_volume_over_35",
					}
				}
			}
		}
		if a.Source == "practice" {
			attRedKey := a.AttemptRef + "|" + a.Timestamp
			countedRedundant := redundancySeen[attRedKey]
			if ev, ok := eventByID[a.EventID]; ok && ev.BeforeStatus == "MASTERED" {
				countedRedundant = true
			}
			if p, ok := progressByConcept[a.ConceptID]; ok && p.PlacementSeeded && !hadPriorMiss[a.ConceptID] {
				out.PracticeBurden.PracticeOnPlacementKnown++
				ref := Grade4SummaryRef{
					ConceptID:  a.ConceptID,
					EventID:    a.EventID,
					AttemptRef: a.AttemptRef,
					ItemRef:    a.ItemRef,
					Source:     a.Source,
					Timestamp:  a.Timestamp,
					Detail:     "practice_on_placement_seeded_without_miss",
				}
				if len(out.PracticeBurden.Records) < 25 {
					out.PracticeBurden.Records = append(out.PracticeBurden.Records, ref)
				}
				if !countedRedundant {
					countedRedundant = true
					redundancySeen[attRedKey] = true
					redundancyCount++
					if len(redundancyRefs) < 25 {
						redundancyRefs = append(redundancyRefs, ref)
					}
				}
			}
			stemKey := a.ConceptID + "|" + a.ItemRef
			if a.ItemRef != "" {
				if seenPracticeStem[stemKey] {
					out.PracticeBurden.RepeatedStemPractice++
					if !countedRedundant {
						redundancySeen[attRedKey] = true
						redundancyCount++
						if len(redundancyRefs) < 25 {
							redundancyRefs = append(redundancyRefs, Grade4SummaryRef{
								ConceptID:  a.ConceptID,
								EventID:    a.EventID,
								AttemptRef: a.AttemptRef,
								ItemRef:    a.ItemRef,
								Source:     a.Source,
								Timestamp:  a.Timestamp,
								Detail:     "repeated_practice_item",
							})
						}
					}
				} else {
					seenPracticeStem[stemKey] = true
				}
			}
		}
	}

	// Collect all concepts that have either attempts or progress snapshots.
	allConceptSet := make(map[string]bool, len(attemptsByConcept)+len(progressByConcept))
	for cid := range attemptsByConcept {
		allConceptSet[cid] = true
	}
	for cid, p := range progressByConcept {
		if p.PlacementSeeded || p.Attempts > 0 || p.Status != "UNSEEN" {
			allConceptSet[cid] = true
		}
	}
	seqCIDs := make([]string, 0, len(allConceptSet))
	for cid := range allConceptSet {
		seqCIDs = append(seqCIDs, cid)
	}
	sort.Strings(seqCIDs)

	frictionDenominator := 0
	deliveredInterventionTopics := 0
	practicedConcepts := 0
	supportAttemptCounts := make([]int, 0)
	supportGapDenom := 0
	supportNoOpp := 0
	supportUnresolved := 0
	advancementAttemptCounts := make([]int, 0)
	advancementDenom := 0
	advancementNoOpp := 0
	advancementUnresolved := 0
	const highEffortThreshold = 10
	evidenceStates := map[string]int{
		"verified_progress":     0,
		"unresolved_difficulty": 0,
		"no_opportunity":        0,
		"unverified":            0,
		"unknown":               0,
	}

	for _, cid := range seqCIDs {
		rows := attemptsByConcept[cid]
		prog, hasProg := progressByConcept[cid]
		status := "UNSEEN"
		if hasProg && prog.Status != "" {
			status = prog.Status
		}

		// Determine placement origin strictly from recorded diagnostic attempts and progress snapshot.
		placementOrigin := "not_tested"
		hasDiagPass := false
		hasDiagMiss := false
		for _, a := range rows {
			if a.Source == "diagnostic" {
				if a.Correct {
					hasDiagPass = true
				} else {
					hasDiagMiss = true
				}
			}
		}
		switch {
		case hasDiagMiss:
			placementOrigin = "tested_gap"
		case hasDiagPass:
			placementOrigin = "tested_known"
		case hasProg && prog.PlacementSeeded:
			placementOrigin = "seeded_known"
		}

		// Track practice-without-independent-check opportunity signal.
		// Always cite the latest CORRECT guided practice attempt so a later miss
		// is never mislabeled as guided_success_without_independent_check.
		guidedCorrectTotal := 0
		indepTotal := 0
		hasPractice := false
		var lastGuidedCorrectRef Grade4SummaryRef
		for _, a := range rows {
			if a.Source == "practice" {
				hasPractice = true
				if a.Correct {
					guidedCorrectTotal++
					lastGuidedCorrectRef = Grade4SummaryRef{
						ConceptID:  cid,
						EventID:    a.EventID,
						AttemptRef: a.AttemptRef,
						ItemRef:    a.ItemRef,
						Source:     a.Source,
						Timestamp:  a.Timestamp,
						Detail:     "guided_success_without_independent_check",
					}
				}
			} else if a.Source == "quiz" || a.Source == "review" {
				indepTotal++
			}
		}
		if hasPractice {
			practicedConcepts++
			if guidedCorrectTotal >= 4 && indepTotal == 0 && lastGuidedCorrectRef.ConceptID != "" {
				out.EfficiencyAudit.MissedIndependentCheckOpportunities.Count++
				if len(out.EfficiencyAudit.MissedIndependentCheckOpportunities.Records) < 25 {
					out.EfficiencyAudit.MissedIndependentCheckOpportunities.Records = append(
						out.EfficiencyAudit.MissedIndependentCheckOpportunities.Records,
						lastGuidedCorrectRef,
					)
				}
			}
		}

		// Find first miss across all observed sources (diagnostic, practice, quiz, review).
		firstMissIdx := -1
		for idx, a := range rows {
			if !a.Correct && (a.Source == "quiz" || a.Source == "review" || a.Source == "practice" || a.Source == "diagnostic") {
				firstMissIdx = idx
				break
			}
		}

		// Evaluate concept-wide independent freshness, prompt variation and delayed
		// retention. Track ALL previously seen ItemRefs across every prior attempt
		// (guided, diagnostic, quiz, review) AND any pre-miss independent passes so
		// a first-ever miss on a delayed review >= 7 days later is recorded as a
		// failed delayed check (delayed_retention: "lapsed") rather than no_opportunity.
		priorSeenItems := make(map[string]bool)
		var preMissFirstFreshPass time.Time
		var preMissFirstFreshRef Grade4SummaryRef
		if firstMissIdx >= 0 {
			for i := 0; i < firstMissIdx; i++ {
				pre := rows[i]
				isPreFresh := pre.ItemRef != "" && !priorSeenItems[pre.ItemRef]
				if pre.ItemRef != "" {
					priorSeenItems[pre.ItemRef] = true
				}
				if (pre.Source == "quiz" || pre.Source == "review") && pre.Correct && isPreFresh && preMissFirstFreshPass.IsZero() {
					if pts, err := time.Parse(time.RFC3339, pre.Timestamp); err == nil {
						preMissFirstFreshPass = pts
						preMissFirstFreshRef = Grade4SummaryRef{
							ConceptID:  cid,
							EventID:    pre.EventID,
							AttemptRef: pre.AttemptRef,
							ItemRef:    pre.ItemRef,
							Source:     pre.Source,
							Timestamp:  pre.Timestamp,
							Detail:     "prior_fresh_independent_pass",
						}
					}
				}
			}
			if rows[firstMissIdx].ItemRef != "" {
				priorSeenItems[rows[firstMissIdx].ItemRef] = true
			}
		}

		if firstMissIdx < 0 {
			// No gap observed on this concept; still record LearningJourney accurately.
			// Prioritize fresh independent pass refs over earlier practice refs so
			// independent_fresh_success journeys always include supporting quiz/review refs.
			freshIndep := 0
			unverifiedIndep := 0
			freshTemplates := make(map[string]bool)
			freshSurfaces := make(map[string]bool)
			var firstFreshTS time.Time
			firstFreshAttemptIdx := 0
			var firstFreshRef Grade4SummaryRef
			delayedRetained := false
			delayedUnverified := false
			freshRefs := make([]Grade4SummaryRef, 0, 3)
			unverifiedRefs := make([]Grade4SummaryRef, 0, 2)
			practiceOrDiagRefs := make([]Grade4SummaryRef, 0, 4)
			for idx, a := range rows {
				if a.Source == "practice" || a.Source == "diagnostic" {
					if a.ItemRef != "" {
						priorSeenItems[a.ItemRef] = true
					}
					if len(practiceOrDiagRefs) < 4 {
						detail := "guided_practice_pass"
						if a.Source == "diagnostic" {
							detail = "placement_pass"
						}
						practiceOrDiagRefs = append(practiceOrDiagRefs, Grade4SummaryRef{
							ConceptID:  cid,
							EventID:    a.EventID,
							AttemptRef: a.AttemptRef,
							ItemRef:    a.ItemRef,
							Source:     a.Source,
							Timestamp:  a.Timestamp,
							Detail:     detail,
						})
					}
					continue
				}
				if a.Source != "quiz" && a.Source != "review" {
					continue
				}
				lts, _ := time.Parse(time.RFC3339, a.Timestamp)
				isFresh := a.ItemRef != "" && !priorSeenItems[a.ItemRef]
				if a.ItemRef != "" {
					priorSeenItems[a.ItemRef] = true
				}
				if a.Correct {
					if isFresh {
						freshIndep++
						freshSurfaces[a.Source] = true
						if tk := grade4PromptTemplateKey(a.Question); tk != "" {
							freshTemplates[tk] = true
						}
						ref := Grade4SummaryRef{
							ConceptID:  cid,
							EventID:    a.EventID,
							AttemptRef: a.AttemptRef,
							ItemRef:    a.ItemRef,
							Source:     a.Source,
							Timestamp:  a.Timestamp,
							Detail:     "fresh_independent_pass",
						}
						if firstFreshAttemptIdx == 0 {
							firstFreshAttemptIdx = idx + 1
							firstFreshRef = ref
						}
						isDelayed := false
						if firstFreshTS.IsZero() {
							firstFreshTS = lts
						} else if !lts.IsZero() && lts.Sub(firstFreshTS) >= 7*24*time.Hour {
							delayedRetained = true
							isDelayed = true
							ref.Detail = "delayed_fresh_independent_pass"
						}
						if len(freshRefs) < 3 {
							freshRefs = append(freshRefs, ref)
						} else if isDelayed {
							freshRefs[len(freshRefs)-1] = ref
						}
					} else {
						unverifiedIndep++
						if !firstFreshTS.IsZero() && !lts.IsZero() && lts.Sub(firstFreshTS) >= 7*24*time.Hour {
							delayedUnverified = true
						}
						if len(unverifiedRefs) < 2 {
							unverifiedRefs = append(unverifiedRefs, Grade4SummaryRef{
								ConceptID:  cid,
								EventID:    a.EventID,
								AttemptRef: a.AttemptRef,
								ItemRef:    a.ItemRef,
								Source:     a.Source,
								Timestamp:  a.Timestamp,
								Detail:     "unverified_independent_pass",
							})
						}
					}
				}
			}
			journeyRefs := make([]Grade4SummaryRef, 0, 4)
			if len(freshRefs) > 0 {
				if len(practiceOrDiagRefs) > 0 {
					journeyRefs = append(journeyRefs, practiceOrDiagRefs[0])
				}
				for _, r := range freshRefs {
					if len(journeyRefs) < 4 {
						journeyRefs = append(journeyRefs, r)
					}
				}
				for _, r := range unverifiedRefs {
					if len(journeyRefs) < 4 {
						journeyRefs = append(journeyRefs, r)
					}
				}
			} else if len(unverifiedRefs) > 0 {
				for _, r := range unverifiedRefs {
					if len(journeyRefs) < 4 {
						journeyRefs = append(journeyRefs, r)
					}
				}
				for _, r := range practiceOrDiagRefs {
					if len(journeyRefs) < 4 {
						journeyRefs = append(journeyRefs, r)
					}
				}
			} else {
				journeyRefs = append(journeyRefs, practiceOrDiagRefs...)
			}
			transfer := classifyGrade4Transfer(freshIndep, len(freshTemplates), len(freshSurfaces), unverifiedIndep)
			delayed := "no_opportunity"
			if delayedRetained {
				delayed = "retained"
			} else if delayedUnverified {
				delayed = "unverified"
			}
			stage := "no_opportunity"
			switch {
			case delayed == "retained":
				stage = "delayed_retention"
				evidenceStates["verified_progress"]++
			case freshIndep > 0:
				stage = "no_gap_demonstrated"
				evidenceStates["verified_progress"]++
			case unverifiedIndep > 0:
				stage = "unverified_evidence"
				evidenceStates["unverified"]++
			default:
				if guidedCorrectTotal > 0 {
					stage = "supported_only"
				}
				evidenceStates["no_opportunity"]++
			}
			if len(rows) > 0 {
				advancementDenom++
				if firstFreshAttemptIdx > 0 {
					advancementAttemptCounts = append(advancementAttemptCounts, firstFreshAttemptIdx)
					if firstFreshAttemptIdx >= highEffortThreshold {
						out.EfficiencyAudit.TimeToAdvancement.HighEffortCount++
						if len(out.EfficiencyAudit.TimeToAdvancement.Records) < 15 {
							firstFreshRef.Detail = fmt.Sprintf("high_effort_advancement_%d_attempts", firstFreshAttemptIdx)
							out.EfficiencyAudit.TimeToAdvancement.Records = append(out.EfficiencyAudit.TimeToAdvancement.Records, firstFreshRef)
						}
					}
				} else {
					advancementNoOpp++
				}
			}
			out.LearningJourneys = append(out.LearningJourneys, Grade4LearningJourney{
				ConceptID:                 cid,
				Status:                    status,
				PlacementOrigin:           placementOrigin,
				GapObserved:               false,
				SupportedSuccess:          guidedCorrectTotal > 0,
				SupportedCount:            guidedCorrectTotal,
				IndependentFreshSuccess:   freshIndep > 0,
				FreshIndependentCount:     freshIndep,
				TransferEvidence:          transfer,
				DelayedRetention:          delayed,
				JourneyStage:              stage,
				TimeToAdvancementAttempts: firstFreshAttemptIdx,
				EvidenceRefs:              journeyRefs,
			})
			continue
		}

		// Concept has at least one observed miss: build BOTH exact RecoverySequence and LearningJourney.
		frictionDenominator++
		supportGapDenom++
		advancementDenom++
		m := rows[firstMissIdx]
		missTS, _ := time.Parse(time.RFC3339, m.Timestamp)
		intervention := grade4ResolvedIntervention(m, eventByID)
		observedErr := m.ObservedDiagnosis
		if observedErr == "" {
			observedErr = "unknown"
		}

		initRecords := make([]Grade4SummaryRef, 0, 8)
		delayedLapsed := false
		if !preMissFirstFreshPass.IsZero() && !missTS.IsZero() && (m.Source == "quiz" || m.Source == "review") && missTS.Sub(preMissFirstFreshPass) >= 7*24*time.Hour {
			delayedLapsed = true
			initRecords = append(initRecords, preMissFirstFreshRef)
		}
		initRecords = append(initRecords, Grade4SummaryRef{
			ConceptID:  cid,
			EventID:    m.EventID,
			AttemptRef: m.AttemptRef,
			ItemRef:    m.ItemRef,
			Source:     m.Source,
			Timestamp:  m.Timestamp,
			Detail:     "initial_miss",
		})
		seq := Grade4RecoverySequence{
			ConceptID:         cid,
			InitialMissSource: m.Source,
			InitialMissAt:     m.Timestamp,
			InitialMissRef:    m.AttemptRef,
			ObservedError:     observedErr,
			InterventionKind:  intervention,
			Records:           initRecords,
		}

		// Track both full chronology AND current post-latest-miss episode so:
		// 1) repeating an already-seen prompt NEVER counts as fresh recovery;
		// 2) a new independent miss resets the recovery episode while preserving
		//    relapse count and earlier records;
		// 3) passing two fresh unseen items >= 7d apart AFTER the latest miss
		//    clears continued difficulty and earns followed_by_delayed_recovery.
		latestMissTS := missTS
		var episodeFirstFreshPass time.Time
		episodeFreshPasses := 0
		episodeImmediatePass := false
		episodeDelayedPass := false
		episodeFreshTemplates := make(map[string]bool)
		episodeFreshSurfaces := make(map[string]bool)
		episodeRepeatedPasses := 0
		episodeUnverifiedPasses := 0
		delayedUnverified := false
		hadAnyIndepPass := !preMissFirstFreshPass.IsZero()
		postMissCount := 0
		scaffoldCount := 0
		if m.HelpStatus == "scaffold_included" || m.HelpStatus == "clue_requested" {
			scaffoldCount++
		}
		deliveredInterventionSeen := isDeliveredInstructionalIntervention(m, eventByID)
		missesAfterDeliveredIntervention := 0
		var firstDeliveredInterventionRef Grade4SummaryRef
		if deliveredInterventionSeen {
			firstDeliveredInterventionRef = Grade4SummaryRef{
				ConceptID:  cid,
				EventID:    m.EventID,
				AttemptRef: m.AttemptRef,
				ItemRef:    m.ItemRef,
				Source:     m.Source,
				Timestamp:  m.Timestamp,
				Detail:     "delivered_" + intervention,
			}
		}

		timeToSupport := 0
		timeToAdvancement := 0
		postGapAttempts := 0
		for _, later := range rows[firstMissIdx+1:] {
			postGapAttempts++
			lts, _ := time.Parse(time.RFC3339, later.Timestamp)
			if later.HelpStatus == "scaffold_included" || later.HelpStatus == "clue_requested" {
				scaffoldCount++
			}
			if !later.Correct && deliveredInterventionSeen {
				missesAfterDeliveredIntervention++
			}
			if !later.Correct && !deliveredInterventionSeen && isDeliveredInstructionalIntervention(later, eventByID) {
				deliveredInterventionSeen = true
				firstDeliveredInterventionRef = Grade4SummaryRef{
					ConceptID:  cid,
					EventID:    later.EventID,
					AttemptRef: later.AttemptRef,
					ItemRef:    later.ItemRef,
					Source:     later.Source,
					Timestamp:  later.Timestamp,
					Detail:     "delivered_" + grade4ResolvedIntervention(later, eventByID),
				}
			}

			if later.Source == "practice" {
				if later.ItemRef != "" {
					priorSeenItems[later.ItemRef] = true
				}
				seq.GuidedRetries++
				if later.Correct {
					seq.GuidedRetryCorrect++
					if timeToSupport == 0 {
						timeToSupport = postGapAttempts
					}
				} else {
					postMissCount++
				}
				continue
			}
			if later.Source == "diagnostic" {
				if later.ItemRef != "" {
					priorSeenItems[later.ItemRef] = true
				}
				continue
			}
			if later.Source != "quiz" && later.Source != "review" {
				continue
			}

			if !later.Correct {
				if later.ItemRef != "" {
					priorSeenItems[later.ItemRef] = true
				}
				postMissCount++
				if hadAnyIndepPass || episodeFreshPasses > 0 {
					seq.RelapseCount++
					if !episodeFirstFreshPass.IsZero() && !lts.IsZero() && lts.Sub(episodeFirstFreshPass) >= 7*24*time.Hour {
						delayedLapsed = true
					}
				}
				// Re-evaluate recovery episode starting from this new independent miss.
				latestMissTS = lts
				episodeFirstFreshPass = time.Time{}
				episodeFreshPasses = 0
				episodeImmediatePass = false
				episodeDelayedPass = false
				episodeFreshTemplates = make(map[string]bool)
				episodeFreshSurfaces = make(map[string]bool)
				episodeRepeatedPasses = 0
				episodeUnverifiedPasses = 0
				delayedUnverified = false
				if len(seq.Records) < 8 {
					seq.Records = append(seq.Records, Grade4SummaryRef{
						ConceptID:  cid,
						EventID:    later.EventID,
						AttemptRef: later.AttemptRef,
						ItemRef:    later.ItemRef,
						Source:     later.Source,
						Timestamp:  later.Timestamp,
						Detail:     "subsequent_independent_miss",
					})
				}
				continue
			}

			// Independent pass after miss: strictly verify ItemRef is non-empty AND unseen!
			isUnknownItem := later.ItemRef == ""
			isFresh := !isUnknownItem && !priorSeenItems[later.ItemRef]
			if !isUnknownItem {
				priorSeenItems[later.ItemRef] = true
			}
			if isFresh {
				hadAnyIndepPass = true
				episodeFreshPasses++
				episodeFreshSurfaces[later.Source] = true
				if tk := grade4PromptTemplateKey(later.Question); tk != "" {
					episodeFreshTemplates[tk] = true
				}
				if timeToAdvancement == 0 {
					timeToAdvancement = postGapAttempts
				}
				if !latestMissTS.IsZero() && !lts.IsZero() && lts.Sub(latestMissTS) < 24*time.Hour {
					episodeImmediatePass = true
				}
				if episodeFirstFreshPass.IsZero() {
					episodeFirstFreshPass = lts
				} else if !lts.IsZero() && lts.Sub(episodeFirstFreshPass) >= 7*24*time.Hour {
					episodeDelayedPass = true
					delayedLapsed = false
				}
				freshPassRef := Grade4SummaryRef{
					ConceptID:  cid,
					EventID:    later.EventID,
					AttemptRef: later.AttemptRef,
					ItemRef:    later.ItemRef,
					Source:     later.Source,
					Timestamp:  later.Timestamp,
					Detail:     "fresh_independent_pass",
				}
				if len(seq.Records) < 8 {
					seq.Records = append(seq.Records, freshPassRef)
				} else {
					// Preserve latest fresh independent pass inside the capped ref slice
					// so independent_fresh_success journeys always cite supporting evidence.
					seq.Records[len(seq.Records)-1] = freshPassRef
				}
			} else if isUnknownItem {
				seq.UnverifiedPasses++
				episodeUnverifiedPasses++
				if !episodeFirstFreshPass.IsZero() && !lts.IsZero() && lts.Sub(episodeFirstFreshPass) >= 7*24*time.Hour {
					delayedUnverified = true
				}
				if len(seq.Records) < 8 {
					seq.Records = append(seq.Records, Grade4SummaryRef{
						ConceptID:  cid,
						EventID:    later.EventID,
						AttemptRef: later.AttemptRef,
						ItemRef:    later.ItemRef,
						Source:     later.Source,
						Timestamp:  later.Timestamp,
						Detail:     "unverified_unknown_item_pass",
					})
				}
			} else {
				seq.RepeatedItemPasses++
				episodeRepeatedPasses++
				if !episodeFirstFreshPass.IsZero() && !lts.IsZero() && lts.Sub(episodeFirstFreshPass) >= 7*24*time.Hour {
					delayedUnverified = true
				}
				if len(seq.Records) < 8 {
					seq.Records = append(seq.Records, Grade4SummaryRef{
						ConceptID:  cid,
						EventID:    later.EventID,
						AttemptRef: later.AttemptRef,
						ItemRef:    later.ItemRef,
						Source:     later.Source,
						Timestamp:  later.Timestamp,
						Detail:     "repeated_item_independent_pass",
					})
				}
			}
		}

		seq.IndependentRecovery = episodeFreshPasses >= 1
		seq.ImmediateRecovery = episodeImmediatePass
		seq.DelayedRecovery = episodeDelayedPass
		seq.ContinuedDifficulty = postMissCount > 0 && !seq.IndependentRecovery
		switch {
		case seq.DelayedRecovery:
			seq.SequenceOutcome = "followed_by_delayed_recovery"
		case seq.IndependentRecovery:
			if seq.ImmediateRecovery {
				seq.SequenceOutcome = "followed_by_immediate_recovery"
			} else {
				seq.SequenceOutcome = "followed_by_independent_recovery"
			}
		case seq.ContinuedDifficulty:
			seq.SequenceOutcome = "followed_by_continued_difficulty"
		case episodeUnverifiedPasses > 0 || episodeRepeatedPasses > 0:
			seq.SequenceOutcome = "unverified_followup"
		default:
			seq.SequenceOutcome = "insufficient_followup"
		}
		out.RecoveryHistory = append(out.RecoveryHistory, seq)

		if seq.ContinuedDifficulty || (postMissCount >= 2 && scaffoldCount >= 2) {
			out.InstructionalFriction.Count++
			out.InstructionalFriction.Records = append(out.InstructionalFriction.Records, Grade4SummaryRef{
				ConceptID:  cid,
				EventID:    m.EventID,
				AttemptRef: m.AttemptRef,
				Timestamp:  m.Timestamp,
				Detail:     seq.SequenceOutcome,
			})
		}

		if deliveredInterventionSeen {
			deliveredInterventionTopics++
			if missesAfterDeliveredIntervention >= 2 {
				out.EfficiencyAudit.RepeatedUnsuccessfulExplanations.Count++
				if len(out.EfficiencyAudit.RepeatedUnsuccessfulExplanations.Records) < 25 {
					out.EfficiencyAudit.RepeatedUnsuccessfulExplanations.Records = append(
						out.EfficiencyAudit.RepeatedUnsuccessfulExplanations.Records,
						firstDeliveredInterventionRef,
					)
				}
			}
		}

		// Efficiency distributions: TimeToSupport and TimeToAdvancement.
		if timeToSupport > 0 {
			supportAttemptCounts = append(supportAttemptCounts, timeToSupport)
		} else if postMissCount > 0 {
			supportUnresolved++
		} else {
			supportNoOpp++
		}
		if timeToAdvancement > 0 && seq.IndependentRecovery {
			advancementAttemptCounts = append(advancementAttemptCounts, timeToAdvancement)
			if timeToAdvancement >= highEffortThreshold {
				out.EfficiencyAudit.TimeToAdvancement.HighEffortCount++
				if len(out.EfficiencyAudit.TimeToAdvancement.Records) < 15 {
					out.EfficiencyAudit.TimeToAdvancement.Records = append(out.EfficiencyAudit.TimeToAdvancement.Records, Grade4SummaryRef{
						ConceptID:  cid,
						AttemptRef: m.AttemptRef,
						Timestamp:  m.Timestamp,
						Detail:     fmt.Sprintf("high_effort_advancement_%d_attempts", timeToAdvancement),
					})
				}
			}
		} else if seq.ContinuedDifficulty {
			advancementUnresolved++
		} else {
			advancementNoOpp++
		}

		// LearningJourney stage and evidence breakdown.
		transfer := classifyGrade4Transfer(episodeFreshPasses, len(episodeFreshTemplates), len(episodeFreshSurfaces), episodeUnverifiedPasses+episodeRepeatedPasses)
		delayed := "no_opportunity"
		switch {
		case seq.DelayedRecovery:
			delayed = "retained"
		case delayedLapsed:
			delayed = "lapsed"
		case delayedUnverified:
			delayed = "unverified"
		}
		stage := "unresolved_gap"
		switch {
		case delayed == "retained":
			stage = "delayed_retention"
			evidenceStates["verified_progress"]++
		case seq.IndependentRecovery:
			stage = "independent_fresh"
			evidenceStates["verified_progress"]++
		case seq.ContinuedDifficulty:
			stage = "unresolved_gap"
			evidenceStates["unresolved_difficulty"]++
		case delayed == "lapsed":
			stage = "delayed_lapse"
			evidenceStates["unresolved_difficulty"]++
		case seq.SequenceOutcome == "unverified_followup":
			stage = "unverified_evidence"
			evidenceStates["unverified"]++
		case seq.GuidedRetryCorrect > 0:
			stage = "supported_only"
			evidenceStates["no_opportunity"]++
		default:
			if m.Provenance == "unknown" {
				evidenceStates["unknown"]++
			} else {
				evidenceStates["no_opportunity"]++
			}
			stage = "no_opportunity"
		}

		journeyAdvAttempts := 0
		if seq.IndependentRecovery {
			journeyAdvAttempts = timeToAdvancement
		}

		out.LearningJourneys = append(out.LearningJourneys, Grade4LearningJourney{
			ConceptID:                 cid,
			Status:                    status,
			PlacementOrigin:           placementOrigin,
			GapObserved:               true,
			GapSource:                 m.Source,
			GapAt:                     m.Timestamp,
			GapDiagnosis:              observedErr,
			SupportedSuccess:          seq.GuidedRetryCorrect > 0,
			SupportedCount:            seq.GuidedRetryCorrect,
			IndependentFreshSuccess:   seq.IndependentRecovery,
			FreshIndependentCount:     episodeFreshPasses,
			TransferEvidence:          transfer,
			DelayedRetention:          delayed,
			JourneyStage:              stage,
			TimeToSupportAttempts:     timeToSupport,
			TimeToAdvancementAttempts: journeyAdvAttempts,
			EvidenceRefs:              seq.Records,
		})
	}
	out.InstructionalFriction.Denominator = frictionDenominator

	// Finalize P1 Efficiency Audit metrics with exact denominators.
	out.EfficiencyAudit.RepeatedUnsuccessfulExplanations.Denominator = deliveredInterventionTopics
	out.EfficiencyAudit.PossibleRedundancy = Grade4MetricCount{
		Count:       redundancyCount,
		Denominator: practiceAttempts,
		Records:     redundancyRefs,
	}
	out.EfficiencyAudit.MissedIndependentCheckOpportunities.Denominator = practicedConcepts
	out.EfficiencyAudit.OverloadSignals.Denominator = len(dayTotalAttempts)
	overloadDays := make([]string, 0, len(dayOverloadFlagged))
	for d := range dayOverloadFlagged {
		overloadDays = append(overloadDays, d)
	}
	sort.Strings(overloadDays)
	out.EfficiencyAudit.OverloadSignals.Count = len(overloadDays)
	for _, d := range overloadDays {
		if len(out.EfficiencyAudit.OverloadSignals.Records) < 25 {
			out.EfficiencyAudit.OverloadSignals.Records = append(out.EfficiencyAudit.OverloadSignals.Records, dayOverloadFlagged[d])
		}
	}
	out.EfficiencyAudit.TimeToSupport = finalizeEfficiencyDistribution(supportAttemptCounts, supportGapDenom, supportNoOpp, supportUnresolved, 0, 0, nil)
	out.EfficiencyAudit.TimeToAdvancement = finalizeEfficiencyDistribution(
		advancementAttemptCounts,
		advancementDenom,
		advancementNoOpp,
		advancementUnresolved,
		highEffortThreshold,
		out.EfficiencyAudit.TimeToAdvancement.HighEffortCount,
		out.EfficiencyAudit.TimeToAdvancement.Records,
	)
	out.EfficiencyAudit.EvidenceStateBreakdown = evidenceStates

	return out
}

func grade4ResolvedIntervention(m diagnosticAttemptRow, eventByID map[string]grade4DiagEvent) string {
	intervention := m.InterventionKind
	if intervention == "" || (intervention == "none" && m.Provenance != "recorded") {
		if ev, ok := eventByID[m.EventID]; ok && ev.InterventionKind != "" {
			intervention = ev.InterventionKind
		} else if m.FeedbackIncluded == "included" {
			intervention = "coaching_feedback"
		} else if m.Provenance == "recorded" {
			intervention = "none"
		} else {
			intervention = "unknown"
		}
	}
	return intervention
}

func isDeliveredInstructionalIntervention(m diagnosticAttemptRow, eventByID map[string]grade4DiagEvent) bool {
	if m.FeedbackIncluded != "included" && m.HelpStatus != "scaffold_included" && m.HelpStatus != "clue_requested" {
		return false
	}
	kind := grade4ResolvedIntervention(m, eventByID)
	return kind == "misconception_diagnosis" || kind == "worked_explanation" || kind == "coaching_feedback" || kind == "clue_scaffold"
}

// grade4PromptTemplateKey normalizes numbers (including thousands commas and
// decimals) and strips cosmetic punctuation so formatting differences such as
// "8,841 x 2" vs "404 x 6" or trailing periods never fabricate prompt variation.
func grade4PromptTemplateKey(question string) string {
	trimmed := strings.TrimSpace(strings.ToLower(question))
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
	var b strings.Builder
	inNum := false
	lastSpace := false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if unicode.IsDigit(r) {
			if !inNum {
				b.WriteByte('#')
				inNum = true
				lastSpace = false
			}
			continue
		}
		// Keep thousands commas and decimal points inside a single numeric token.
		if inNum && (r == ',' || r == '.') && i+1 < len(runes) && unicode.IsDigit(runes[i+1]) {
			continue
		}
		inNum = false
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		// Ignore cosmetic punctuation so trailing "?" vs "?." never splits a template.
		if r == '.' || r == '?' || r == '!' || r == ',' || r == ':' || r == ';' {
			continue
		}
		lastSpace = false
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// classifyGrade4Transfer reports observable prompt-surface variation strictly
// without claiming mathematical transfer from wording or punctuation alone.
func classifyGrade4Transfer(freshCount, distinctTemplates, distinctSurfaces, unverifiedCount int) string {
	if freshCount >= 2 {
		if distinctTemplates >= 2 {
			return "prompt_variation_unverified"
		}
		if distinctSurfaces >= 2 {
			return "cross_surface_same_template"
		}
		return "same_template_only"
	}
	if unverifiedCount > 0 && (freshCount == 0 || freshCount+unverifiedCount >= 2) {
		return "unverified"
	}
	return "no_opportunity"
}

func finalizeEfficiencyDistribution(counts []int, denom, noOpp, unresolved, highThresh, highCount int, recs []Grade4SummaryRef) Grade4EfficiencyDistribution {
	dist := Grade4EfficiencyDistribution{
		ReachedCount:        len(counts),
		Denominator:         denom,
		NoOpportunityCount:  noOpp,
		UnresolvedCount:     unresolved,
		HighEffortThreshold: highThresh,
		HighEffortCount:     highCount,
		Records:             recs,
	}
	if len(counts) == 0 {
		return dist
	}
	sorted := make([]int, len(counts))
	copy(sorted, counts)
	sort.Ints(sorted)
	dist.MedianAttempts = sorted[len(sorted)/2]
	dist.MaxAttempts = sorted[len(sorted)-1]
	return dist
}
