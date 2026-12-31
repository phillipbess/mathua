package engine

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/fire"
	"github.com/chuma-beep/mathua/internal/storage"
)

const (
	studyEffectPropagateWeakness = "propagate_weakness"
	studyEffectImplicitCredit    = "implicit_credit"
	studyEffectProvisional       = "provisional_fallback"
	studyEffectRemedial          = "remedial"
	studyEffectRemoveRemedial    = "remove_remedial"
)

type studyEffectPayload struct {
	ConceptID         string   `json:"concept_id,omitempty"`
	AttemptID         string   `json:"attempt_id,omitempty"`
	ConceptIDs        []string `json:"concept_ids,omitempty"`
	SkillDemand       []string `json:"skill_demand,omitempty"`
	HasSkillDemand    bool     `json:"has_skill_demand,omitempty"`
	ImplicatedPrereqs []string `json:"implicated_prereqs,omitempty"`
	ScopedRecovery    bool     `json:"scoped_recovery,omitempty"`
	Correct           bool     `json:"correct"`
	Assisted          bool     `json:"assisted,omitempty"`
	Source            string   `json:"source,omitempty"`
}

func studyEffectJSON(p studyEffectPayload) string {
	b, err := json.Marshal(p)
	if err != nil {
		log.Printf("warning: encode study effect payload: %v", err)
		return "{}"
	}
	return string(b)
}

// studyEffectsFor lists the post-commit work in the order the outbox should
// apply it. The rows are written in the same transaction as the answer, so a
// crash after commit leaves durable work instead of a log line.
func (e *Engine) studyEffectsFor(source, conceptID, attemptID string, correct, halted bool, remedial []string) []storage.StudyEffectInput {
	return e.studyEffectsForDemand(source, conceptID, attemptID, correct, false, halted, remedial, nil, false, nil, false)
}

func (e *Engine) studyEffectsForDemand(source, conceptID, attemptID string, correct, assisted, halted bool, remedial []string, skillDemand []string, hasSkillDemand bool, implicatedPrereqs []string, scopedRecovery bool) []storage.StudyEffectInput {
	effects := []storage.StudyEffectInput{
		{Effect: studyEffectPropagateWeakness},
	}
	if e.fireMode.CollectsLedger() {
		effects = append(effects, storage.StudyEffectInput{
			Effect: studyEffectImplicitCredit,
			PayloadJSON: studyEffectJSON(studyEffectPayload{
				ConceptID:      conceptID,
				AttemptID:      attemptID,
				SkillDemand:    skillDemand,
				HasSkillDemand: hasSkillDemand,
				Correct:        correct,
				Assisted:       assisted,
				Source:         source,
			}),
		})
	}
	if correct {
		effects = append(effects, storage.StudyEffectInput{
			Effect:      studyEffectRemoveRemedial,
			PayloadJSON: studyEffectJSON(studyEffectPayload{ConceptID: conceptID}),
		})
		return effects
	}
	// In Grade 4 mode, wait for two consecutive misses (halted) before triggering
	// provisional prerequisite demotion so one isolated typo never locks out a learner.
	if !e.grade4 || halted {
		effects = append(effects, storage.StudyEffectInput{
			Effect: studyEffectProvisional,
			PayloadJSON: studyEffectJSON(studyEffectPayload{
				ConceptID:         conceptID,
				ImplicatedPrereqs: implicatedPrereqs,
				ScopedRecovery:    scopedRecovery,
			}),
		})
	}
	if halted && len(remedial) > 0 {
		effects = append(effects, storage.StudyEffectInput{
			Effect:      studyEffectRemedial,
			PayloadJSON: studyEffectJSON(studyEffectPayload{ConceptIDs: remedial, ScopedRecovery: scopedRecovery}),
		})
	}
	return effects
}

// ProcessStudyEffects claims pending effects and applies them. It is safe to
// call after every answer and from the background worker. A failure is left
// pending with a retry time rather than failing the answer that produced it.
func (e *Engine) ProcessStudyEffects(studentID string, limit int) error {
	store, ok := e.repo.(storage.StudyEffectStore)
	if !ok {
		return nil
	}
	if limit <= 0 {
		limit = 50
	}
	now := time.Now().UTC()
	effects, err := store.ClaimStudyEffects(studentID, now, limit)
	if err != nil {
		return fmt.Errorf("claim study effects: %w", err)
	}
	for _, effect := range effects {
		if err := e.applyStudyEffect(effect); err != nil {
			log.Printf("warning: study effect %d %s for %s/%s failed: %v", effect.ID, effect.Effect, effect.StudentID, effect.SubmissionID, err)
			retryAt := now.Add(studyEffectBackoff(effect.Attempts))
			if ferr := store.FailStudyEffect(effect.ID, err.Error(), retryAt); ferr != nil {
				log.Printf("warning: fail study effect %d: %v", effect.ID, ferr)
			}
			continue
		}
		if err := store.CompleteStudyEffect(effect.ID); err != nil {
			log.Printf("warning: complete study effect %d: %v", effect.ID, err)
		}
	}
	return nil
}

// PruneStudyEffects removes completed outbox rows older than the cutoff.
// Pending and failed rows stay, so retry state remains inspectable.
func (e *Engine) PruneStudyEffects(olderThan time.Time, limit int) (int64, error) {
	store, ok := e.repo.(storage.StudyEffectStore)
	if !ok {
		return 0, nil
	}
	return store.PruneStudyEffects(olderThan, limit)
}

func studyEffectBackoff(attempts int) time.Duration {
	if attempts < 1 {
		attempts = 1
	}
	if attempts > 6 {
		attempts = 6
	}
	return time.Duration(1<<attempts) * time.Second
}

// Pre-upgrade Grade 4 queues were written without a per-question reason.
// Only revisit a prerequisite when the original submission is still the
// latest answer and the actual pair supports it. Never regrade a saved row.
func (e *Engine) grade4LegacyRecovery(effect storage.StudyAnswerEffect, p *studyEffectPayload) error {
	if effect.Effect != studyEffectProvisional && effect.Effect != studyEffectRemedial {
		return nil
	}
	cid := p.ConceptID
	if effect.Effect == studyEffectRemedial && len(p.ConceptIDs) > 0 {
		// The old payload ends with the lesson the child was attempting.
		cid = p.ConceptIDs[len(p.ConceptIDs)-1]
	}
	if !concepts.IsGrade4Approved(cid) {
		return nil
	}
	p.ScopedRecovery, p.ImplicatedPrereqs, p.ConceptIDs = true, nil, nil
	store, ok := e.repo.(storage.StudySubmissionStore)
	if !ok {
		return nil
	}
	rows, err := e.repo.GetRecentAttemptsForConcept(effect.StudentID, cid, 1)
	if err != nil || len(rows) == 0 || rows[0].Correct {
		return err
	}
	cur := rows[0]
	for _, op := range []string{"study", "routine_quiz", "timed_quiz", "lesson_quiz"} {
		sub, err := store.GetStudySubmission(effect.StudentID, op, effect.SubmissionID)
		if err != nil {
			return err
		}
		if sub == nil || sub.AttemptID != cur.ID {
			continue
		}
		_, allowed, _ := e.grade4Recovery(cur, gradedAttempt{}, 2, cur.ID)
		p.ImplicatedPrereqs = allowed
		if targets := e.filterGrade4RemedialTargets(effect.StudentID, allowed); len(targets) > 0 {
			p.ConceptIDs = append(targets, cid)
		}
		break
	}
	return nil
}

func (e *Engine) applyStudyEffect(effect storage.StudyAnswerEffect) error {
	var p studyEffectPayload
	if effect.PayloadJSON != "" {
		if err := json.Unmarshal([]byte(effect.PayloadJSON), &p); err != nil {
			return fmt.Errorf("decode %s payload: %w", effect.Effect, err)
		}
	}
	if e.grade4 && !p.ScopedRecovery {
		if err := e.grade4LegacyRecovery(effect, &p); err != nil {
			return err
		}
	}
	switch effect.Effect {
	case studyEffectPropagateWeakness:
		return e.propagateWeakness(effect.StudentID)
	case studyEffectImplicitCredit:
		if effect.Attempts > 0 {
			e.fireStats.Retries.Add(1)
		}
		if e.fireMode == fire.Off {
			// An effect queued before the mode changed must be drained, not
			// retried forever. Off means no ledger write and no projection.
			return nil
		}
		source := p.Source
		if source == "" {
			// Effects queued before source was recorded drained from the
			// practice path they were written for.
			source = "practice"
		}
		return e.allocateImplicitCreditErr(gradedAttempt{
			studentID:      effect.StudentID,
			conceptID:      p.ConceptID,
			attemptID:      p.AttemptID,
			correct:        p.Correct,
			assisted:       p.Assisted,
			source:         source,
			skillDemand:    p.SkillDemand,
			hasSkillDemand: p.HasSkillDemand,
		})
	case studyEffectProvisional:
		_, err := e.checkProvisionalFallbackForSkills(effect.StudentID, p.ConceptID, p.ImplicatedPrereqs, p.ScopedRecovery)
		return err
	case studyEffectRemedial:
		if len(p.ConceptIDs) == 0 {
			return nil
		}
		return e.repo.EnqueueRemedial(effect.StudentID, p.ConceptIDs...)
	case studyEffectRemoveRemedial:
		e.removeRemedialFromMemory(effect.StudentID, p.ConceptID)
		return e.repo.RemoveRemedial(effect.StudentID, p.ConceptID)
	default:
		return fmt.Errorf("unknown study effect %q", effect.Effect)
	}
}
