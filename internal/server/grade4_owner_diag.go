package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"runtime/debug"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	grade4OwnerDiagKey       = "grade4_owner_diag"
	grade4OwnerDiagMaxEvents = 200
)

var (
	grade4BuildRev = func() string {
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" && len(s.Value) >= 8 {
					return s.Value[:8]
				}
			}
		}
		return "local"
	}()
	grade4ContentRev = func() string {
		h := sha256.New()
		h.Write([]byte("grade4-content-v1:"))
		h.Write([]byte(productConcept))
		for _, t := range grade4ReviewedTopicOrder {
			h.Write([]byte("|"))
			h.Write([]byte(t.id))
		}
		return "g4-" + hex.EncodeToString(h.Sum(nil))[:10]
	}()
)

// grade4DiagEvent records one privacy-safe, owner-only transition event on
// authoritative task start or authoritative attempt write (never on polling).
// Raw learner IDs, raw session IDs, raw answers, answer keys and tokens are
// never stored here.
type grade4DiagEvent struct {
	EventID          string `json:"event_id"`
	EventType        string `json:"event_type"`
	Timestamp        string `json:"timestamp"`
	Source           string `json:"source"`
	Navigation       string `json:"navigation,omitempty"`
	ConceptID        string `json:"concept_id"`
	ItemRef          string `json:"item_ref,omitempty"`
	SessionRef       string `json:"session_ref,omitempty"`
	RecommendedKind  string `json:"recommended_kind,omitempty"`
	RecommendedID    string `json:"recommended_concept_id,omitempty"`
	RecommendedWhy   string `json:"recommended_reason,omitempty"`
	StartedKind      string `json:"started_kind,omitempty"`
	FirstVerdict     string `json:"first_verdict,omitempty"`
	BeforeStatus     string `json:"before_status,omitempty"`
	AfterStatus      string `json:"after_status,omitempty"`
	BeforeDue        string `json:"before_due,omitempty"`
	AfterDue         string `json:"after_due,omitempty"`
	FeedbackRendered string `json:"feedback_rendered,omitempty"`
	HelpRendered     string `json:"help_rendered,omitempty"`
	BuildRevision    string `json:"build_revision"`
	ContentRevision  string `json:"content_revision"`
}

type grade4OwnerDiagLog struct {
	Events []grade4DiagEvent `json:"events"`
}

func grade4OpaqueID(scope, studentID, value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("g4-opaque:" + scope + ":" + studentID + ":" + value))
	return scope + "_" + hex.EncodeToString(sum[:])[:12]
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

func (s *Server) loadGrade4DiagEvents(studentID string) []grade4DiagEvent {
	if !s.grade4 || studentID == "" {
		return nil
	}
	raw, _, found, err := s.repo.GetServerSession(grade4OwnerDiagKey, studentID)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return nil
	}
	var logData grade4OwnerDiagLog
	if err := json.Unmarshal([]byte(raw), &logData); err != nil {
		return nil
	}
	return logData.Events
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
		ev.ContentRevision = grade4ContentRev
	}
	s.grade4LessonMu.Lock()
	defer s.grade4LessonMu.Unlock()
	events := s.loadGrade4DiagEvents(studentID)
	replaced := false
	for i := range events {
		if events[i].EventID == ev.EventID {
			events[i] = ev
			replaced = true
			break
		}
	}
	if !replaced {
		events = append(events, ev)
		if len(events) > grade4OwnerDiagMaxEvents {
			events = events[len(events)-grade4OwnerDiagMaxEvents:]
		}
	}
	raw, err := json.Marshal(grade4OwnerDiagLog{Events: events})
	if err != nil {
		return
	}
	_ = s.repo.UpsertServerSession(grade4OwnerDiagKey, studentID, string(raw), "")
}

// recordGrade4TaskStart captures the selection-time recommendation alongside
// the task actually started, deduped by opaque key so reloads never spam logs.
func (s *Server) recordGrade4TaskStart(studentID, source, startedKind, conceptID, sessionKey, question string, resumed bool) {
	if !s.grade4 || studentID == "" {
		return
	}
	var recKind, recID, recReason string
	if rec, err := s.studyChoice(studentID, nil, s.eng.RecommendNextReadOnly); err == nil && rec.Primary != nil {
		recKind = string(rec.Primary.Kind)
		recID = rec.Primary.ConceptID
		recReason = string(rec.Primary.Reason)
	}
	nav := "unknown"
	switch {
	case resumed:
		nav = "resume"
	case recKind != "" && startedKind == "review" && recKind == string(scheduler.KindReview):
		nav = "recommended"
	case recKind != "" && startedKind == "quiz" && recKind == string(scheduler.KindMasteryCheck):
		nav = "recommended"
	case recID != "" && conceptID != "" && recID == conceptID:
		nav = "recommended"
	case conceptID != "" || startedKind != "":
		nav = "direct"
	}
	itemRef := grade4ItemRef(studentID, conceptID, question)
	dedupeSeed := source + "|" + startedKind + "|" + conceptID + "|" + sessionKey + "|" + itemRef
	s.appendGrade4DiagEvent(studentID, grade4DiagEvent{
		EventID:         grade4OpaqueID("ev", studentID, "start|"+dedupeSeed),
		EventType:       "task_started",
		Source:          source,
		Navigation:      nav,
		ConceptID:       conceptID,
		ItemRef:         itemRef,
		SessionRef:      grade4OpaqueID("sess", studentID, sessionKey),
		RecommendedKind: recKind,
		RecommendedID:   recID,
		RecommendedWhy:  recReason,
		StartedKind:     startedKind,
	})
}

// recordGrade4AttemptDiag records an authoritative attempt write with before
// and after mastery/due snapshots, observable feedback/help flags and deduped
// opaque IDs. Never stores raw answers or infers whether feedback was read.
func (s *Server) recordGrade4AttemptDiag(
	studentID, source, conceptID, sessionKey, attemptKey, question string,
	beforeStatus, beforeDue, afterStatus, afterDue string,
	correct, ungraded, isRetry, feedbackRendered, helpRendered bool,
) {
	if !s.grade4 || studentID == "" || conceptID == "" {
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
	if feedbackRendered {
		fb = "rendered"
	}
	hlp := "none"
	if helpRendered {
		hlp = "rendered"
	}
	itemRef := grade4ItemRef(studentID, conceptID, question)
	dedupeKey := source + "|" + conceptID + "|" + sessionKey + "|" + attemptKey + "|" + itemRef
	s.appendGrade4DiagEvent(studentID, grade4DiagEvent{
		EventID:          grade4OpaqueID("ev", studentID, "attempt|"+dedupeKey),
		EventType:        "attempt_recorded",
		Source:           source,
		ConceptID:        conceptID,
		ItemRef:          itemRef,
		SessionRef:       grade4OpaqueID("sess", studentID, sessionKey),
		FirstVerdict:     verdict,
		BeforeStatus:     beforeStatus,
		AfterStatus:      afterStatus,
		BeforeDue:        beforeDue,
		AfterDue:         afterDue,
		FeedbackRendered: fb,
		HelpRendered:     hlp,
	})
}
