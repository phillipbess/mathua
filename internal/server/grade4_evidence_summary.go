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
	ConceptID string `json:"concept_id"`
	EventID   string `json:"event_id,omitempty"`
	ItemRef   string `json:"item_ref,omitempty"`
	Source    string `json:"source,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// Grade4MetricCount pairs a numerator, denominator and supporting export refs.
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

// Grade4ExportSummary is a read-only analytical summary derived solely from an
// existing owner JSON export payload. It never reads database tables, scheduler
// internals or simulator private truth and never creates rankings or dashboards.
type Grade4ExportSummary struct {
	SchemaVersion          string                `json:"schema_version"`
	ExportedAt             string                `json:"exported_at,omitempty"`
	Coverage               Grade4CoverageSummary `json:"coverage"`
	RepeatedMisconceptions Grade4MetricCount     `json:"repeated_misconceptions"`
	Stalls                 Grade4MetricCount     `json:"stalls"`
	RedundantWork          Grade4MetricCount     `json:"redundant_work"`
	DelayedChecks          Grade4MetricCount     `json:"delayed_checks"`
	LegacyUnknownAttempts  int                   `json:"legacy_unknown_attempts"`
}

type exportPayloadEnvelope struct {
	Weekly      *weeklyEvidence         `json:"weekly"`
	Topics      []reviewedTopicSummary  `json:"topics"`
	Diagnostics *familyDiagnosticBundle `json:"diagnostics"`
}

// SummarizeGrade4Export computes a read-only summary purely from the JSON bytes
// of an existing owner export (POST /api/admin/lantern/controls action="export").
func SummarizeGrade4Export(exportJSON []byte) (*Grade4ExportSummary, error) {
	var env exportPayloadEnvelope
	if err := json.Unmarshal(exportJSON, &env); err != nil {
		return nil, fmt.Errorf("parse owner export: %w", err)
	}
	if env.Diagnostics == nil {
		return nil, fmt.Errorf("owner export missing diagnostics bundle")
	}
	diag := env.Diagnostics
	out := &Grade4ExportSummary{
		SchemaVersion:         diag.Meta.SchemaVersion,
		ExportedAt:            diag.Meta.ExportedAt,
		LegacyUnknownAttempts: diag.LegacyUnknownAttempts,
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

	// Ensure chronological order using only exported timestamps.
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
			redundant := false
			detail := ""
			if ev, ok := eventByID[a.EventID]; ok {
				// Authoritative event recorded before-status at write time: remedial
				// practice after demotion (BeforeStatus == PRACTICING) is never redundant
				// even though Mathua preserves historical MasteredAt.
				if ev.BeforeStatus == "MASTERED" {
					redundant = true
					detail = "practice_while_mastered"
				}
			} else if p, ok := progressByConcept[a.ConceptID]; ok && p.Status == "MASTERED" {
				if mt, ok := masteredAt[a.ConceptID]; ok && !ts.IsZero() && ts.After(mt) {
					redundant = true
					detail = "practice_after_mastered_at"
				}
			}
			if redundant {
				out.RedundantWork.Count++
				out.RedundantWork.Records = append(out.RedundantWork.Records, Grade4SummaryRef{
					ConceptID: a.ConceptID,
					EventID:   a.EventID,
					ItemRef:   a.ItemRef,
					Source:    a.Source,
					Timestamp: a.Timestamp,
					Detail:    detail,
				})
			}
		}
		if a.Source == "quiz" || a.Source == "review" {
			indepAttempts++
			if !ts.IsZero() {
				if prev, ok := earliestIndepCorrect[a.ConceptID]; ok && ts.Sub(prev) >= 7*24*time.Hour {
					out.DelayedChecks.Count++
					detail := "delayed_review_pass"
					if !a.Correct {
						detail = "delayed_review_miss"
					}
					out.DelayedChecks.Records = append(out.DelayedChecks.Records, Grade4SummaryRef{
						ConceptID: a.ConceptID,
						EventID:   a.EventID,
						ItemRef:   a.ItemRef,
						Source:    a.Source,
						Timestamp: a.Timestamp,
						Detail:    detail,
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

	// 2. Repeated misconceptions: concepts with >= 2 distinct incorrect items.
	out.RepeatedMisconceptions.Denominator = len(attemptedConcepts)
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
		out.RepeatedMisconceptions.Count++
		// Attach supporting refs sorted by timestamp.
		refs := make([]Grade4SummaryRef, 0, len(byItem))
		for _, a := range byItem {
			refs = append(refs, Grade4SummaryRef{
				ConceptID: a.ConceptID,
				EventID:   a.EventID,
				ItemRef:   a.ItemRef,
				Source:    a.Source,
				Timestamp: a.Timestamp,
				Detail:    "distinct_incorrect_item",
			})
		}
		sort.Slice(refs, func(i, j int) bool { return refs[i].Timestamp < refs[j].Timestamp })
		out.RepeatedMisconceptions.Records = append(out.RepeatedMisconceptions.Records, refs...)
	}

	// 3. Stalls: concepts actively started/recommended as prerequisites or
	// still needing attention without reaching mastery. Scope the denominator
	// over the full union of attempted, started and stalled concepts so
	// Count never exceeds Denominator.
	stallsUniverse := make(map[string]bool, len(attemptedConcepts))
	for cid := range attemptedConcepts {
		stallsUniverse[cid] = true
	}
	stalledSeen := make(map[string]bool)
	for _, ev := range diag.Events {
		if ev.EventType == "task_started" && ev.ConceptID != "" {
			stallsUniverse[ev.ConceptID] = true
		}
		if ev.EventType == "task_started" && ev.RecommendedWhy == "prerequisite" && ev.ConceptID != "" && !stalledSeen[ev.ConceptID] {
			stalledSeen[ev.ConceptID] = true
			out.Stalls.Count++
			out.Stalls.Records = append(out.Stalls.Records, Grade4SummaryRef{
				ConceptID: ev.ConceptID,
				EventID:   ev.EventID,
				ItemRef:   ev.ItemRef,
				Source:    ev.Source,
				Timestamp: ev.Timestamp,
				Detail:    "prerequisite_routing_repair",
			})
		}
	}
	for _, t := range env.Topics {
		if (t.Status == "needs_check" || t.Status == "mixed") && !stalledSeen[t.ConceptID] {
			stallsUniverse[t.ConceptID] = true
			stalledSeen[t.ConceptID] = true
			out.Stalls.Count++
			out.Stalls.Records = append(out.Stalls.Records, Grade4SummaryRef{
				ConceptID: t.ConceptID,
				Timestamp: t.Timestamp,
				Detail:    "unresolved_" + t.Status,
			})
		}
	}
	out.Stalls.Denominator = len(stallsUniverse)

	out.RedundantWork.Denominator = practiceAttempts
	out.DelayedChecks.Denominator = indepAttempts
	return out, nil
}
