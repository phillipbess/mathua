package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	grade4OwnerDiagKey = "grade4_owner_diag"
	// Bounded ring window (600 events ~= 2-3 school weeks of starts + attempts)
	// balances multi-week pilot provenance against compact per-answer JSON writes
	// while durable graded attempts remain permanent in the attempts table.
	grade4OwnerDiagMaxEvents = 600
)

var (
	grade4BuildRev = func() string {
		rev := "unknown"
		dirty := false
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" && len(s.Value) >= 8 {
					rev = s.Value[:8]
				}
				if s.Key == "vcs.modified" && s.Value == "true" {
					dirty = true
				}
			}
		}
		if dirty && rev != "unknown" {
			return rev + "-dirty"
		}
		return rev
	}()
	grade4LessonContentDigest = func() []byte {
		h := sha256.New()
		h.Write([]byte("grade4-content-v4:"))
		h.Write([]byte(productConcept))
		for _, t := range grade4ReviewedTopicOrder {
			h.Write([]byte("|"))
			h.Write([]byte(t.id))
			h.Write([]byte(":"))
			h.Write([]byte(t.title))
			if spec, ok := grade4LessonSpecFor(t.id); ok {
				h.Write([]byte("|diag="))
				h.Write([]byte(spec.Diagram))
				h.Write([]byte("|alt="))
				h.Write([]byte(spec.DiagramAlt))
				for _, kp := range spec.KPs {
					h.Write([]byte("|kp="))
					h.Write([]byte(kp.Label))
					h.Write([]byte("|"))
					h.Write([]byte(kp.Section))
					h.Write([]byte("|"))
					h.Write([]byte(kp.ThinkPrompt))
					h.Write([]byte("|"))
					h.Write([]byte(kp.WorkedExample))
					for _, sg := range kp.Subgoals {
						h.Write([]byte("|sg="))
						h.Write([]byte(sg))
					}
				}
			}
		}
		return h.Sum(nil)
	}()
	grade4ContentRevMu    sync.Mutex
	grade4ContentRevCache = map[*concepts.DAG]string{}
)

// grade4ContentRevision computes a deterministic revision strictly from the
// compiled build identity, authored Grade 4 lesson catalog and loaded concept
// definitions. It never draws from a random generator so unchanged builds
// always emit the exact same revision across clean restarts.
func (s *Server) grade4ContentRevision() string {
	var dag *concepts.DAG
	if s.eng != nil {
		dag = s.eng.GetDAG()
	}
	grade4ContentRevMu.Lock()
	if cached, ok := grade4ContentRevCache[dag]; ok {
		grade4ContentRevMu.Unlock()
		return cached
	}
	grade4ContentRevMu.Unlock()

	rev := computeGrade4ContentRevision(grade4BuildRev, grade4LessonContentDigest, dag)
	grade4ContentRevMu.Lock()
	grade4ContentRevCache[dag] = rev
	grade4ContentRevMu.Unlock()
	return rev
}

func computeGrade4ContentRevision(buildRev string, lessonDigest []byte, dag *concepts.DAG) string {
	h := sha256.New()
	h.Write([]byte("build="))
	h.Write([]byte(buildRev))
	h.Write([]byte("|lessons="))
	h.Write(lessonDigest)
	if dag != nil {
		ids := make([]string, 0, len(grade4ReviewedTopicOrder)+1)
		ids = append(ids, productConcept)
		for _, t := range grade4ReviewedTopicOrder {
			ids = append(ids, t.id)
		}
		for _, cid := range ids {
			c := dag.Concept(cid)
			if c == nil {
				continue
			}
			if raw, err := json.Marshal(c); err == nil {
				h.Write([]byte("|concept="))
				h.Write(raw)
			}
		}
	}
	return "g4-" + hex.EncodeToString(h.Sum(nil))[:10]
}

// grade4DiagEvent records one privacy-safe, owner-only server transition event
// on authoritative task lifecycle or attempt writes (never on polling).
// Labels strictly reflect server-observable facts: it never claims browser
// rendering, learner reading or UI click origin, and never stores raw learner
// IDs, raw session IDs, raw DB row IDs, raw answers, answer keys or tokens.
type grade4DiagEvent struct {
	EventID               string `json:"event_id"`
	EventType             string `json:"event_type"`
	Timestamp             string `json:"timestamp"`
	Source                string `json:"source"`
	ConceptID             string `json:"concept_id"`
	ItemRef               string `json:"item_ref,omitempty"`
	AttemptRef            string `json:"attempt_ref,omitempty"`
	SessionRef            string `json:"session_ref,omitempty"`
	RecommendedKind       string `json:"recommended_kind,omitempty"`
	RecommendedID         string `json:"recommended_concept_id,omitempty"`
	RecommendedWhy        string `json:"recommended_reason,omitempty"`
	StartedKind           string `json:"started_kind,omitempty"`
	MatchedRecommendation *bool  `json:"matched_recommendation,omitempty"`
	FirstVerdict          string `json:"first_verdict,omitempty"`
	BeforeStatus          string `json:"before_status,omitempty"`
	AfterStatus           string `json:"after_status,omitempty"`
	BeforeDue             string `json:"before_due,omitempty"`
	AfterDue              string `json:"after_due,omitempty"`
	FeedbackIncluded      string `json:"feedback_included,omitempty"`
	HelpStatus            string `json:"help_status,omitempty"`
	PlacementProbe        int    `json:"placement_probe,omitempty"`
	PlacementBudget       int    `json:"placement_budget,omitempty"`
	PlacementGoals        int    `json:"placement_goals,omitempty"`
	PlacementNextConcept  string `json:"placement_next_concept_id,omitempty"`
	PlacementExitReason   string `json:"placement_exit_reason,omitempty"`
	PlacementFrontier     string `json:"placement_frontier_label,omitempty"`
	BuildRevision         string `json:"build_revision"`
	ContentRevision       string `json:"content_revision"`
}

type grade4OwnerDiagLog struct {
	TotalEventsRecorded int               `json:"total_events_recorded,omitempty"`
	EvictedEvents       int               `json:"evicted_events,omitempty"`
	Events              []grade4DiagEvent `json:"events"`
}

func grade4OpaqueID(scope, studentID, value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("g4-opaque:" + scope + ":" + studentID + ":" + value))
	return scope + "_" + hex.EncodeToString(sum[:])[:12]
}

func grade4AttemptRef(studentID string, rowID int64) string {
	if rowID <= 0 || studentID == "" {
		return ""
	}
	return grade4OpaqueID("att", studentID, strconv.FormatInt(rowID, 10))
}

func grade4ItemRef(studentID, conceptID, question string) string {
	key := grade4TopicItemKey(question)
	if key == "" {
		key = strings.TrimSpace(question)
	}
	if key == "" {
		return ""
	}
	return grade4OpaqueID("item", studentID, conceptID+"|"+key)
}

func grade4ProgressSnapshot(p *storage.ConceptProgress) (status string, due string) {
	if p == nil {
		return "UNSEEN", ""
	}
	status = p.Status
	if status == "" {
		status = "UNSEEN"
	}
	if p.NextReviewDue != nil && !p.NextReviewDue.IsZero() {
		due = p.NextReviewDue.UTC().Format(time.RFC3339)
	}
	return status, due
}

func (s *Server) loadGrade4DiagLog(studentID string) grade4OwnerDiagLog {
	if !s.grade4 || studentID == "" {
		return grade4OwnerDiagLog{}
	}
	raw, _, found, err := s.repo.GetServerSession(grade4OwnerDiagKey, studentID)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return grade4OwnerDiagLog{}
	}
	var logData grade4OwnerDiagLog
	if err := json.Unmarshal([]byte(raw), &logData); err != nil {
		return grade4OwnerDiagLog{}
	}
	if minTotal := len(logData.Events) + logData.EvictedEvents; logData.TotalEventsRecorded < minTotal {
		logData.TotalEventsRecorded = minTotal
	}
	return logData
}

func (s *Server) loadGrade4DiagEvents(studentID string) []grade4DiagEvent {
	return s.loadGrade4DiagLog(studentID).Events
}

func (s *Server) appendGrade4DiagEvent(studentID string, ev grade4DiagEvent) {
	if !s.grade4 || studentID == "" || ev.EventID == "" {
		return
	}
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	if ev.BuildRevision == "" {
		ev.BuildRevision = grade4BuildRev
	}
	if ev.ContentRevision == "" {
		ev.ContentRevision = s.grade4ContentRevision()
	}
	s.grade4LessonMu.Lock()
	defer s.grade4LessonMu.Unlock()
	logData := s.loadGrade4DiagLog(studentID)
	replaced := false
	for i := range logData.Events {
		if logData.Events[i].EventID == ev.EventID {
			logData.Events[i] = ev
			replaced = true
			break
		}
	}
	if !replaced {
		logData.Events = append(logData.Events, ev)
		logData.TotalEventsRecorded++
		if len(logData.Events) > grade4OwnerDiagMaxEvents {
			trimmed := len(logData.Events) - grade4OwnerDiagMaxEvents
			logData.EvictedEvents += trimmed
			logData.Events = logData.Events[trimmed:]
		}
	}
	raw, err := json.Marshal(logData)
	if err != nil {
		return
	}
	_ = s.repo.UpsertServerSession(grade4OwnerDiagKey, studentID, string(raw), "")
}

// recordGrade4TaskLifecycle records a server-observable task start, resume or
// practice batch serve event. Resumes keep their own event type and ID so they
// never overwrite the original start event or run a fresh recommendation lookup.
func (s *Server) recordGrade4TaskLifecycle(studentID, eventType, source, startedKind, conceptID, sessionKey, question string, resumed bool) {
	if !s.grade4 || studentID == "" {
		return
	}
	itemRef := grade4ItemRef(studentID, conceptID, question)
	ev := grade4DiagEvent{
		EventID:     grade4OpaqueID("ev", studentID, eventType+"|"+source+"|"+startedKind+"|"+conceptID+"|"+sessionKey+"|"+itemRef),
		EventType:   eventType,
		Source:      source,
		ConceptID:   conceptID,
		ItemRef:     itemRef,
		SessionRef:  grade4OpaqueID("sess", studentID, sessionKey),
		StartedKind: startedKind,
	}
	if !resumed {
		if rec, err := s.studyChoice(studentID, nil, s.eng.RecommendNextReadOnly); err == nil && rec.Primary != nil {
			ev.RecommendedKind = string(rec.Primary.Kind)
			ev.RecommendedID = rec.Primary.ConceptID
			ev.RecommendedWhy = string(rec.Primary.Reason)
			matched := (startedKind == "review" && rec.Primary.Kind == scheduler.KindReview) ||
				(startedKind == "quiz" && rec.Primary.Kind == scheduler.KindMasteryCheck) ||
				(startedKind == "practice" && (rec.Primary.Kind == scheduler.KindLearn || rec.Primary.Kind == scheduler.KindPractice) && rec.Primary.ConceptID != "" && conceptID != "" && rec.Primary.ConceptID == conceptID)
			ev.MatchedRecommendation = &matched
		}
	}
	s.appendGrade4DiagEvent(studentID, ev)
}

// recordGrade4AttemptDiag records an authoritative attempt write linked by the
// exact durable attempts.id (as an opaque AttemptRef), with server-observable
// feedback_included and help_status labels.
func (s *Server) recordGrade4AttemptDiag(
	studentID, source, conceptID, sessionKey, attemptKey, question string,
	attemptRowID int64,
	beforeStatus, beforeDue, afterStatus, afterDue string,
	correct, ungraded, isRetry, feedbackIncluded bool,
	helpStatus string,
) {
	if !s.grade4 || studentID == "" || conceptID == "" || attemptRowID <= 0 {
		return
	}
	verdict := "incorrect"
	switch {
	case ungraded:
		verdict = "ungraded"
	case isRetry:
		verdict = "retry"
	case correct:
		verdict = "correct"
	}
	fb := "none"
	if feedbackIncluded {
		fb = "included"
	}
	if helpStatus == "" {
		helpStatus = "none"
	}
	itemRef := grade4ItemRef(studentID, conceptID, question)
	attRef := grade4AttemptRef(studentID, attemptRowID)
	dedupeKey := source + "|" + conceptID + "|" + sessionKey + "|" + attemptKey + "|" + attRef
	s.appendGrade4DiagEvent(studentID, grade4DiagEvent{
		EventID:          grade4OpaqueID("ev", studentID, "attempt|"+dedupeKey),
		EventType:        "attempt_recorded",
		Source:           source,
		ConceptID:        conceptID,
		ItemRef:          itemRef,
		AttemptRef:       attRef,
		SessionRef:       grade4OpaqueID("sess", studentID, sessionKey),
		FirstVerdict:     verdict,
		BeforeStatus:     beforeStatus,
		AfterStatus:      afterStatus,
		BeforeDue:        beforeDue,
		AfterDue:         afterDue,
		FeedbackIncluded: fb,
		HelpStatus:       helpStatus,
	})
}

// recordGrade4PlacementStart records the opening probe of a Grade 4 placement
// session so owner exports can trace the placement frontier path without raw
// learner answers, IDs or answer keys.
func (s *Server) recordGrade4PlacementStart(studentID, sessionID, conceptID, question string, goalCount, budget int) {
	if !s.grade4 || studentID == "" || sessionID == "" || conceptID == "" {
		return
	}
	itemRef := grade4ItemRef(studentID, conceptID, question)
	s.appendGrade4DiagEvent(studentID, grade4DiagEvent{
		EventID:         grade4OpaqueID("ev", studentID, "placement_start|"+sessionID+"|"+conceptID),
		EventType:       "placement_started",
		Source:          "diagnostic",
		ConceptID:       conceptID,
		ItemRef:         itemRef,
		SessionRef:      grade4OpaqueID("sess", studentID, sessionID),
		StartedKind:     "diagnostic",
		PlacementProbe:  1,
		PlacementBudget: budget,
		PlacementGoals:  goalCount,
	})
}

// recordGrade4PlacementProbe records one graded placement step linked by exact
// AttemptRef, capturing the next selected frontier concept or exit reason.
func (s *Server) recordGrade4PlacementProbe(
	studentID, sessionID, probeKey, conceptID, question string,
	attemptRowID int64,
	dontKnow, correct bool,
	probeNum, budget int,
	nextConceptID, exitReason, frontierLabel string,
) {
	if !s.grade4 || studentID == "" || sessionID == "" || conceptID == "" {
		return
	}
	verdict := "incorrect"
	if dontKnow {
		verdict = "dont_know"
	} else if correct {
		verdict = "correct"
	}
	itemRef := grade4ItemRef(studentID, conceptID, question)
	attRef := grade4AttemptRef(studentID, attemptRowID)
	dedupeKey := sessionID + "|" + probeKey + "|" + attRef
	s.appendGrade4DiagEvent(studentID, grade4DiagEvent{
		EventID:              grade4OpaqueID("ev", studentID, "placement_probe|"+dedupeKey),
		EventType:            "placement_probe",
		Source:               "diagnostic",
		ConceptID:            conceptID,
		ItemRef:              itemRef,
		AttemptRef:           attRef,
		SessionRef:           grade4OpaqueID("sess", studentID, sessionID),
		FirstVerdict:         verdict,
		FeedbackIncluded:     "none",
		HelpStatus:           "none",
		PlacementProbe:       probeNum,
		PlacementBudget:      budget,
		PlacementNextConcept: nextConceptID,
		PlacementExitReason:  exitReason,
		PlacementFrontier:    frontierLabel,
	})
}
