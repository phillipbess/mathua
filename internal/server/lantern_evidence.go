package server

import (
	"net/http"
	"sort"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// A projection of the learner's own attempt rows. Read separately from
// the learner flow and never attach this material to a share link.
type lanternDimensionNote struct {
	Dimension   quiz.LanternDimension `json:"dimension"`
	Status      string                `json:"status"`
	Attempts    int                   `json:"attempts"`
	Helped      int                   `json:"helped"`
	Corrections int                   `json:"corrections"`
	Question    string                `json:"question,omitempty"`
	Date        string                `json:"date,omitempty"`
	Timestamp   string                `json:"timestamp,omitempty"`
	First       string                `json:"first,omitempty"`
}

func (s *Server) lanternReportHistory(id string) ([]storage.AttemptEntry, []lanternExposure, error) {
	attempts, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return nil, nil, err
	}
	seen, err := s.lanternSeen(id)
	return attempts, seen, err
}

// A local clock can move backwards. Keep every saved row, but only use
// answers through the report time when choosing quiz and review examples.
func lanternRowsThrough(history []storage.AttemptEntry, now time.Time) (rows []storage.AttemptEntry, future bool) {
	for _, a := range history {
		if a.ConceptID != productConcept {
			continue
		}
		if a.Timestamp.After(now) {
			if a.Source == "quiz" || a.Source == "review" {
				future = true
			}
			continue
		}
		rows = append(rows, a)
	}
	return rows, future
}

func (s *Server) lanternEvidenceNotes(id string) ([]lanternDimensionNote, error) {
	history, seen, err := s.lanternReportHistory(id)
	if err != nil {
		return nil, err
	}
	return lanternNotesAt(history, seen, time.Now().UTC()), nil
}

func lanternNotesAt(history []storage.AttemptEntry, seen []lanternExposure, now time.Time) []lanternDimensionNote {
	attempts, _ := lanternRowsThrough(history, now)
	evidence := quiz.EvidenceForLantern(attempts)
	var notes []lanternDimensionNote
	for _, dim := range []quiz.LanternDimension{quiz.Calculation, quiz.Reasoning, quiz.Application, quiz.Component} {
		note := lanternDimensionNote{Dimension: dim, Status: "unknown"}
		if latest, found := evidence[dim]; found {
			note.Question = parentQuestion(latest.Question)
			note.First = latest.Answer
			if !latest.Timestamp.IsZero() {
				note.Date = latest.Timestamp.UTC().Format(time.DateOnly)
				note.Timestamp = latest.Timestamp.UTC().Format(time.RFC3339)
			}
			note.Status = "missed"
			if latest.Correct {
				note.Status = "demonstrated"
			}
		}
		for _, row := range attempts {
			if row.Source == "quiz" && quiz.LanternSkill(row.Question) == dim {
				note.Attempts++
			}
		}
		for _, ex := range seen {
			if quiz.LanternSkill(ex.Question) != dim {
				continue
			}
			if ex.Clue != nil && ex.HelpedAt <= now.UnixNano() {
				note.Helped++
			} else if ex.Clue == nil && ex.Correction != "" && ex.CorrectedAt <= now.UnixNano() {
				note.Corrections++
			}
		}
		if dim != quiz.Component || note.Attempts+note.Helped > 0 {
			notes = append(notes, note)
		}
	}
	return notes
}

func (s *Server) handleLanternEvidence(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodPost {
		writeError(w, "POST required", 405)
		return
	}
	var req struct {
		StudentID string `json:"student_id"`
	}
	if decodeJSON(w, r, &req) != nil || req.StudentID == "" {
		writeError(w, "Choose a profile.", 400)
		return
	}
	if student, err := s.repo.GetStudent(req.StudentID); err != nil || student == nil {
		writeError(w, "Profile unavailable.", 404)
		return
	}
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	body, err := s.familyRecord(req.StudentID, r.Context().Value(authRoleKey{}) == storage.RoleOwner)
	if err != nil {
		writeError(w, "Could not read progress.", 500)
		return
	}
	writeJSON(w, body)
}

// Callers hold grade4QuizMu.
func (s *Server) familyRecord(id string, owner bool) (map[string]any, error) {
	body, _, _, _, _, err := s.familyRecordWithDiag(id, owner)
	return body, err
}

// Callers hold grade4QuizMu.
func (s *Server) familyRecordWithDiag(id string, owner bool) (map[string]any, []storage.AttemptEntry, []lanternExposure, *scheduler.RecommendationResponse, time.Time, error) {
	history, seen, err := s.lanternReportHistory(id)
	if err != nil {
		return nil, nil, nil, nil, time.Time{}, err
	}
	now := time.Now().UTC()
	notes := lanternNotesAt(history, seen, now)
	decision, err := s.productDecisionFor(id)
	if err != nil {
		return nil, nil, nil, nil, time.Time{}, err
	}
	weekly, rec, err := s.lanternWeeklyWithRec(id, history, seen, now)
	if err != nil {
		return nil, nil, nil, nil, time.Time{}, err
	}
	topics := grade4TopicCoverage(history, now)
	progressMap, _ := s.repo.GetAllProgress(id)
	var snaps map[string]*scheduler.ConceptSnapshot
	if s.eng != nil {
		snaps, _ = s.eng.LearnerSnapshots(id)
		// Match the learner map at the report cutoff, without counting inference as activity.
		if s.grade4 {
			sky := projectGrade4Sky(s.eng.GetDAG(), history, seen, progressMap, now)
			for _, star := range sky.Stars {
				if star.ChartedReason == "placed_inferred" {
					weekly.SkyEstimatedIDs = append(weekly.SkyEstimatedIDs, star.ConceptID)
				}
			}
		}
	}
	strands, courseWeekly, stance := s.buildGrade4Insights(id, history, notes, &weekly, progressMap, snaps, rec, topics, now)
	body := map[string]any{
		"profile_code":  familyProfileCode(id),
		"dimensions":    notes,
		"weekly":        weekly,
		"topics":        topics,
		"strands":       strands,
		"course_weekly": courseWeekly,
		"stance":        stance,
	}
	if decision != nil {
		body["decision"] = decision
	}
	if owner {
		controls, err := s.familyControls(id)
		if err != nil {
			return nil, nil, nil, nil, time.Time{}, err
		}
		body["controls"] = controls
	}
	return body, history, seen, rec, now, nil
}

type diagnosticMeta struct {
	SchemaVersion           string `json:"schema_version"`
	Grade4Enabled           bool   `json:"grade4_enabled"`
	ExportedAt              string `json:"exported_at"`
	ReviewedTopicsCount     int    `json:"reviewed_topics_count"`
	BuildRevision           string `json:"build_revision,omitempty"`
	ContentRevision         string `json:"content_revision,omitempty"`
	RetentionLimit          int    `json:"retention_limit,omitempty"`
	LifecycleRetentionLimit int    `json:"lifecycle_retention_limit,omitempty"`
	RetainedEvents          int    `json:"retained_events"`
	TotalEventsRecorded     int    `json:"total_events_recorded"`
	EvictedEvents           int    `json:"evicted_events"`
	EvictedLifecycleEvents  int    `json:"evicted_lifecycle_events,omitempty"`
	RetainedSince           string `json:"retained_since,omitempty"`
}

type diagnosticRecChoice struct {
	Kind         string  `json:"kind"`
	ConceptID    string  `json:"concept_id,omitempty"`
	ConceptTitle string  `json:"concept_title,omitempty"`
	Reason       string  `json:"reason,omitempty"`
	Priority     float64 `json:"priority,omitempty"`
	Detail       string  `json:"detail,omitempty"`
}

type diagnosticRecommendation struct {
	Primary      *diagnosticRecChoice  `json:"primary,omitempty"`
	Alternatives []diagnosticRecChoice `json:"alternatives,omitempty"`
}

type diagnosticProgressRow struct {
	ConceptID       string   `json:"concept_id"`
	Status          string   `json:"status"`
	Streak          int      `json:"streak"`
	BestStreak      int      `json:"best_streak"`
	Attempts        int      `json:"attempts"`
	WeaknessScore   float64  `json:"weakness_score,omitempty"`
	PlacementSeeded bool     `json:"placement_seeded,omitempty"`
	IsProvisional   bool     `json:"is_provisional,omitempty"`
	MasteredAt      string   `json:"mastered_at,omitempty"`
	LastAttempted   string   `json:"last_attempted,omitempty"`
	LastReviewed    string   `json:"last_reviewed,omitempty"`
	NextReviewDue   string   `json:"next_review_due,omitempty"`
	FSRSStability   *float64 `json:"fsrs_stability,omitempty"`
	FSRSDifficulty  *float64 `json:"fsrs_difficulty,omitempty"`
}

type diagnosticAttemptRow struct {
	ConceptID         string   `json:"concept_id"`
	Source            string   `json:"source"`
	Timestamp         string   `json:"timestamp"`
	Question          string   `json:"question"`
	Answer            string   `json:"answer"`
	Correct           bool     `json:"correct"`
	ElapsedSeconds    float64  `json:"elapsed_seconds"`
	Difficulty        *float64 `json:"difficulty,omitempty"`
	Explanation       string   `json:"explanation,omitempty"`
	ItemRef           string   `json:"item_ref,omitempty"`
	AttemptRef        string   `json:"attempt_ref,omitempty"`
	EventID           string   `json:"event_id,omitempty"`
	Provenance        string   `json:"provenance,omitempty"`
	FirstVerdict      string   `json:"first_verdict,omitempty"`
	FeedbackIncluded  string   `json:"feedback_included,omitempty"`
	HelpStatus        string   `json:"help_status,omitempty"`
	InterventionKind  string   `json:"intervention_kind,omitempty"`
	ObservedDiagnosis string   `json:"observed_diagnosis,omitempty"`
}

type diagnosticExposureRow struct {
	Dimension quiz.LanternDimension `json:"dimension"`
	Helped    bool                  `json:"helped,omitempty"`
	Corrected bool                  `json:"corrected,omitempty"`
	Date      string                `json:"date,omitempty"`
}

type familyDiagnosticBundle struct {
	Meta                          diagnosticMeta            `json:"meta"`
	Recommendation                *diagnosticRecommendation `json:"recommendation,omitempty"`
	Progress                      []diagnosticProgressRow   `json:"progress"`
	Attempts                      []diagnosticAttemptRow    `json:"attempts"`
	Exposures                     []diagnosticExposureRow   `json:"exposures,omitempty"`
	Events                        []grade4DiagEvent         `json:"events,omitempty"`
	TotalAttempts                 int                       `json:"total_attempts"`
	LinkedAttempts                int                       `json:"linked_attempts"`
	OutsideRetainedWindowAttempts int                       `json:"outside_retained_window_attempts,omitempty"`
	UnknownProvenanceAttempts     int                       `json:"unknown_provenance_attempts,omitempty"`
	LegacyUnknownAttempts         int                       `json:"legacy_unknown_attempts,omitempty"`
}

// familyDiagnostics builds a privacy-safe, read-only reconstruction bundle for
// the owner-only JSON export. It reuses the exact same recommendation snapshot
// used for weekly.next so screen and diagnostic export never disagree, filters
// untouched non-Grade-4 graph rows and never includes account IDs, tokens,
// session IDs, answer keys or upcoming unanswered prompts.
func (s *Server) familyDiagnostics(id string, history []storage.AttemptEntry, seen []lanternExposure, rec *scheduler.RecommendationResponse, now time.Time) (*familyDiagnosticBundle, error) {
	progressMap, err := s.repo.GetAllProgress(id)
	if err != nil {
		return nil, err
	}
	bundle := &familyDiagnosticBundle{
		Meta: diagnosticMeta{
			SchemaVersion:           "nightfall.diagnostic.v1",
			Grade4Enabled:           s.grade4,
			ExportedAt:              now.UTC().Format(time.RFC3339),
			ReviewedTopicsCount:     len(grade4ReviewedTopicOrder),
			BuildRevision:           grade4BuildRev,
			ContentRevision:         s.grade4ContentRevision(),
			RetentionLimit:          grade4OwnerDiagMaxEvents,
			LifecycleRetentionLimit: grade4OwnerDiagMaxLifecycle,
		},
		Progress: make([]diagnosticProgressRow, 0, len(progressMap)),
		Attempts: make([]diagnosticAttemptRow, 0, len(history)),
	}
	toChoice := func(r scheduler.Recommendation) diagnosticRecChoice {
		return diagnosticRecChoice{
			Kind:         string(r.Kind),
			ConceptID:    r.ConceptID,
			ConceptTitle: r.ConceptTitle,
			Reason:       string(r.Reason),
			Priority:     r.Priority,
			Detail:       r.Detail,
		}
	}
	if rec != nil && rec.Primary != nil {
		p := toChoice(*rec.Primary)
		dr := &diagnosticRecommendation{Primary: &p}
		for _, alt := range rec.Alternatives {
			dr.Alternatives = append(dr.Alternatives, toChoice(alt))
		}
		bundle.Recommendation = dr
	}
	fmtTime := func(t *time.Time) string {
		if t == nil || t.IsZero() {
			return ""
		}
		return t.UTC().Format(time.RFC3339)
	}
	grade4Scope := map[string]bool{productConcept: true}
	for _, topic := range grade4ReviewedTopicOrder {
		grade4Scope[topic.id] = true
	}
	cids := make([]string, 0, len(progressMap))
	for cid := range progressMap {
		cids = append(cids, cid)
	}
	sort.Strings(cids)
	for _, cid := range cids {
		p := progressMap[cid]
		if p == nil {
			continue
		}
		if s.grade4 && !grade4Scope[cid] && p.Attempts == 0 {
			continue
		}
		bundle.Progress = append(bundle.Progress, diagnosticProgressRow{
			ConceptID:       cid,
			Status:          p.Status,
			Streak:          p.Streak,
			BestStreak:      p.BestStreak,
			Attempts:        p.Attempts,
			WeaknessScore:   p.WeaknessScore,
			PlacementSeeded: p.PlacementSeeded,
			IsProvisional:   p.IsProvisional,
			MasteredAt:      fmtTime(p.MasteredAt),
			LastAttempted:   fmtTime(p.LastAttempted),
			LastReviewed:    fmtTime(p.LastReviewed),
			NextReviewDue:   fmtTime(p.NextReviewDue),
			FSRSStability:   p.FSRSStability,
			FSRSDifficulty:  p.FSRSDifficulty,
		})
	}
	filtered := make([]storage.AttemptEntry, 0, len(history))
	for _, a := range history {
		if a.Timestamp.After(now) {
			continue
		}
		filtered = append(filtered, a)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if !filtered[i].Timestamp.Equal(filtered[j].Timestamp) {
			return filtered[i].Timestamp.Before(filtered[j].Timestamp)
		}
		if filtered[i].ID > 0 && filtered[j].ID > 0 && filtered[i].ID != filtered[j].ID {
			return filtered[i].ID < filtered[j].ID
		}
		return false
	})
	diagLog := s.loadGrade4DiagLog(id)
	diagEvents := diagLog.Events
	if len(diagEvents) > 0 {
		bundle.Events = diagEvents
	}
	bundle.Meta.RetainedEvents = len(diagEvents)
	bundle.Meta.TotalEventsRecorded = diagLog.TotalEventsRecorded
	bundle.Meta.EvictedEvents = diagLog.EvictedEvents
	bundle.Meta.EvictedLifecycleEvents = diagLog.EvictedLifecycleEvents
	var retainedSinceTS time.Time
	for _, ev := range diagEvents {
		if !isEssentialDiagEvent(ev.EventType) || ev.Timestamp == "" {
			continue
		}
		if parsed, err := time.Parse(time.RFC3339, ev.Timestamp); err == nil {
			if retainedSinceTS.IsZero() || parsed.Before(retainedSinceTS) {
				retainedSinceTS = parsed
			}
		}
	}
	if retainedSinceTS.IsZero() {
		for _, ev := range diagEvents {
			if ev.Timestamp == "" {
				continue
			}
			if parsed, err := time.Parse(time.RFC3339, ev.Timestamp); err == nil {
				if retainedSinceTS.IsZero() || parsed.Before(retainedSinceTS) {
					retainedSinceTS = parsed
				}
			}
		}
	}
	if !retainedSinceTS.IsZero() {
		bundle.Meta.RetainedSince = retainedSinceTS.UTC().Format(time.RFC3339)
	}
	// Match recorded attempt_recorded events strictly by unambiguous durable
	// AttemptRef (derived from attempts.id). Never match by nearest timestamp,
	// answer value or FIFO order. Mark unlinked rows "outside_retained_window"
	// only when eviction actually occurred AND durable attempt order (or strict
	// timestamp fallback when IDs are absent) proves the row predates the
	// earliest retained event; all other unlinked rows stay "unknown".
	evByAttemptRef := make(map[string]grade4DiagEvent, len(diagEvents))
	for _, ev := range diagEvents {
		if (ev.EventType == "attempt_recorded" || ev.EventType == "placement_probe") && ev.AttemptRef != "" {
			evByAttemptRef[ev.AttemptRef] = ev
		}
	}
	var minRetainedAttemptID int64
	for _, a := range filtered {
		if a.ID <= 0 {
			continue
		}
		if ev, ok := evByAttemptRef[grade4AttemptRef(id, a.ID)]; ok && ev.ConceptID == a.ConceptID && ev.Source == a.Source {
			if minRetainedAttemptID == 0 || a.ID < minRetainedAttemptID {
				minRetainedAttemptID = a.ID
			}
		}
	}
	var diagDAG *concepts.DAG
	if s.eng != nil {
		diagDAG = s.eng.GetDAG()
	}
	for _, a := range filtered {
		ts := ""
		if !a.Timestamp.IsZero() {
			ts = a.Timestamp.UTC().Format(time.RFC3339)
		}
		itemRef := grade4ItemRef(id, a.ConceptID, a.Question)
		attRef := grade4AttemptRef(id, a.ID)
		obsDiag := ""
		if !a.Correct {
			obsDiag = grade4DiagnoseAttempt(diagDAG, a)
		}
		row := diagnosticAttemptRow{
			ConceptID:         a.ConceptID,
			Source:            a.Source,
			Timestamp:         ts,
			Question:          parentQuestion(a.Question),
			Answer:            a.Answer,
			Correct:           a.Correct,
			ElapsedSeconds:    a.ElapsedSeconds,
			Difficulty:        a.Difficulty,
			Explanation:       a.Explanation,
			ItemRef:           itemRef,
			AttemptRef:        attRef,
			Provenance:        "unknown",
			FirstVerdict:      "unknown",
			FeedbackIncluded:  "unknown",
			HelpStatus:        "unknown",
			ObservedDiagnosis: obsDiag,
		}
		linked := false
		if attRef != "" {
			if ev, ok := evByAttemptRef[attRef]; ok && ev.ConceptID == a.ConceptID && ev.Source == a.Source {
				row.EventID = ev.EventID
				row.Provenance = "recorded"
				row.FirstVerdict = ev.FirstVerdict
				row.FeedbackIncluded = ev.FeedbackIncluded
				row.HelpStatus = ev.HelpStatus
				if ev.InterventionKind != "" {
					row.InterventionKind = ev.InterventionKind
				}
				linked = true
			}
		}
		bundle.TotalAttempts++
		outsideByID := a.ID > 0 && minRetainedAttemptID > 0 && a.ID < minRetainedAttemptID && (retainedSinceTS.IsZero() || a.Timestamp.IsZero() || !a.Timestamp.Truncate(time.Second).After(retainedSinceTS))
		outsideByTS := (a.ID <= 0 || minRetainedAttemptID <= 0) && !retainedSinceTS.IsZero() && !a.Timestamp.IsZero() && a.Timestamp.Before(retainedSinceTS)
		if linked {
			bundle.LinkedAttempts++
		} else if diagLog.EvictedEvents > 0 && (outsideByID || outsideByTS) {
			row.Provenance = "outside_retained_window"
			bundle.OutsideRetainedWindowAttempts++
		} else {
			bundle.UnknownProvenanceAttempts++
			bundle.LegacyUnknownAttempts++
		}
		bundle.Attempts = append(bundle.Attempts, row)
	}
	nowNS := now.UnixNano()
	for _, ex := range seen {
		helped := ex.Clue != nil && ex.HelpedAt > 0 && ex.HelpedAt <= nowNS
		corrected := ex.Clue == nil && ex.Correction != "" && ex.CorrectedAt > 0 && ex.CorrectedAt <= nowNS
		if !helped && !corrected {
			continue
		}
		var ts int64
		if helped {
			ts = ex.HelpedAt
		} else {
			ts = ex.CorrectedAt
		}
		bundle.Exposures = append(bundle.Exposures, diagnosticExposureRow{
			Dimension: quiz.LanternSkill(ex.Question),
			Helped:    helped,
			Corrected: corrected,
			Date:      time.Unix(0, ts).UTC().Format(time.DateOnly),
		})
	}
	return bundle, nil
}
