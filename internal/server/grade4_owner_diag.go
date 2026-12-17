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

	"github.com/chuma-beep/mathua/internal/generator"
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
	grade4LessonContentDigest = func() []byte {
		h := sha256.New()
		h.Write([]byte("grade4-content-v3:"))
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
	grade4ContentRevCache = map[*generator.Registry]string{}
)

// grade4ContentRevision hashes the approved Grade 4 catalog, authored lesson
// specs (including diagrams and alt text) and fixed-seed generator outputs so
// editing either a lesson or a generated question bank changes the revision.
func (s *Server) grade4ContentRevision() string {
	reg := s.eng.GetGeneratorRegistry()
	grade4ContentRevMu.Lock()
	if cached, ok := grade4ContentRevCache[reg]; ok {
		grade4ContentRevMu.Unlock()
		return cached
	}
	grade4ContentRevMu.Unlock()

	h := sha256.New()
	h.Write(grade4LessonContentDigest)
	if reg != nil {
		for idx, t := range grade4ReviewedTopicOrder {
			for kp := 1; kp <= 4; kp++ {
				p, err := reg.GenerateContext(t.id, generator.GeneratorContext{
					Difficulty: 0.6,
					Seed:       int64(700001 + idx*17 + kp),
					KPOrdinal:  kp,
				})
				if err != nil {
					continue
				}
				h.Write([]byte("|gen="))
				h.Write([]byte(t.id))
				h.Write([]byte(":"))
				h.Write([]byte(strconv.Itoa(kp)))
				h.Write([]byte(":"))
				h.Write([]byte(p.Question))
				h.Write([]byte("=>"))
				h.Write([]byte(p.Answer))
			}
		}
	}
	rev := "g4-" + hex.EncodeToString(h.Sum(nil))[:10]
	grade4ContentRevMu.Lock()
	grade4ContentRevCache[reg] = rev
	grade4ContentRevMu.Unlock()
	return rev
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
	BuildRevision         string `json:"build_revision"`
	ContentRevision       string `json:"content_revision"`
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
		ev.ContentRevision = s.grade4ContentRevision()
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
