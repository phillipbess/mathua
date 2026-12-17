package server

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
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
	RetainedEvents                int    `json:"retained_events"`
	TotalEventsRecorded           int    `json:"total_events_recorded"`
	EvictedEvents                 int    `json:"evicted_events"`
	RetainedSince                 string `json:"retained_since,omitempty"`
}

// Grade4ExportSummary is a read-only summary of strictly observable counts
// derived solely from an existing owner JSON export payload. It never reads
// database tables, scheduler internals or simulator private truth and never
// infers causes or creates rankings or dashboards.
type Grade4ExportSummary struct {
	SchemaVersion             string                   `json:"schema_version"`
	ExportedAt                string                   `json:"exported_at,omitempty"`
	Coverage                  Grade4CoverageSummary    `json:"coverage"`
	DiagnosticCoverage        Grade4DiagnosticCoverage `json:"diagnostic_coverage"`
	MultipleErrorTopics       Grade4MetricCount        `json:"multiple_error_topics"`
	UnresolvedOrPrereqSignals Grade4MetricCount        `json:"unresolved_or_prereq_signals"`
	PracticeWhileMastered     Grade4MetricCount        `json:"practice_while_mastered"`
	DelayedIndependentChecks  Grade4MetricCount        `json:"delayed_independent_checks"`
	LegacyUnknownAttempts     int                      `json:"legacy_unknown_attempts"`
}

type exportPayloadEnvelope struct {
	Weekly      *weeklyEvidence         `json:"weekly"`
	Topics      []reviewedTopicSummary  `json:"topics"`
	Diagnostics *familyDiagnosticBundle `json:"diagnostics"`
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
	diag := env.Diagnostics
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
	if totalRecorded < retainedEvents+diag.Meta.EvictedEvents {
		totalRecorded = retainedEvents + diag.Meta.EvictedEvents
	}
	out := &Grade4ExportSummary{
		SchemaVersion:         diag.Meta.SchemaVersion,
		ExportedAt:            diag.Meta.ExportedAt,
		LegacyUnknownAttempts: unknownAttempts,
		DiagnosticCoverage: Grade4DiagnosticCoverage{
			TotalAttempts:                 totalAttempts,
			LinkedAttempts:                linkedAttempts,
			OutsideRetainedWindowAttempts: outsideAttempts,
			UnknownProvenanceAttempts:     unknownAttempts,
			RetentionLimit:                diag.Meta.RetentionLimit,
			RetainedEvents:                retainedEvents,
			TotalEventsRecorded:           totalRecorded,
			EvictedEvents:                 diag.Meta.EvictedEvents,
			RetainedSince:                 diag.Meta.RetainedSince,
		},
		Coverage: Grade4CoverageSummary{
			Denominator: len(env.Topics),
		},
	}

	// 1. Coverage breakdown across reviewed topics from the export itself.
	for _, t := range env.Topics {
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
					out.DelayedIndependentChecks.Count++
					detail := "delayed_independent_pass"
					if !a.Correct {
						detail = "delayed_independent_miss"
					}
					out.DelayedIndependentChecks.Records = append(out.DelayedIndependentChecks.Records, Grade4SummaryRef{
						ConceptID:  a.ConceptID,
						EventID:    a.EventID,
						AttemptRef: a.AttemptRef,
						ItemRef:    a.ItemRef,
						Source:     a.Source,
						Timestamp:  a.Timestamp,
						Detail:     detail,
					})
				}
				if a.Correct {
					if prev, ok := earliestIndepCorrect[a.ConceptID]; !ok || ts.Before(prev) {
						earliestIndepCorrect[a.ConceptID] = ts
					}
				}
			}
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
	for _, t := range env.Topics {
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

	out.PracticeWhileMastered.Denominator = practiceAttempts
	out.DelayedIndependentChecks.Denominator = indepAttempts
	return out, nil
}
