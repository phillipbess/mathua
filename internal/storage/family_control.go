package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// FamilyControlStore uses the existing settings, placement and audit tables.
// Deleting an untouched diagnostic seed makes the concept unseen again.
// Never overwrite a real attempt, review, in-flight check or practice bookmark.
type FamilyControlStore interface {
	SetFamilyControl(actor, student, concept, action, date string) error
}

var ErrFamilyConflict = errors.New("the learner record has changed")

func (s *SQLiteStore) SetFamilyControl(actor, student, concept, action, date string) error {
	return setFamilyControl(s.db, rebindQuestion, actor, student, concept, action, date)
}

func (s *PostgresStore) SetFamilyControl(actor, student, concept, action, date string) error {
	return setFamilyControl(s.db, rebindDollars, actor, student, concept, action, date)
}

func setFamilyControl(db *sql.DB, bind func(string) string, actor, student, concept, action, date string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var before, after string
	var change sql.Result
	switch action {
	case ActionFamilyPause, ActionFamilyResume:
		var raw string
		if err := tx.QueryRow(bind("SELECT settings FROM students WHERE id=?"), student).Scan(&raw); err != nil {
			return err
		}
		settings := map[string]json.RawMessage{}
		if raw != "" {
			if err := json.Unmarshal([]byte(raw), &settings); err != nil {
				return err
			}
			if settings == nil {
				return ErrFamilyConflict
			}
		}
		// Audit only a validated date. Settings can contain personal information.
		snapshot := func() string {
			var v string
			if json.Unmarshal(settings["pause_until"], &v) == nil {
				if _, err := time.Parse(time.DateOnly, v); err == nil {
					return `{"pause_until":"` + v + `"}`
				}
			}
			return "{}"
		}
		before = snapshot()
		if action == ActionFamilyPause {
			end, err := time.Parse(time.DateOnly, date)
			if err != nil || !end.After(time.Now().UTC()) {
				return ErrFamilyConflict
			}
			settings["pause_until"], _ = json.Marshal(date)
		} else {
			delete(settings, "pause_until")
		}
		after = snapshot()
		updated, err := json.Marshal(settings)
		if err != nil {
			return err
		}
		change, err = tx.Exec(bind("UPDATE students SET settings=? WHERE id=? AND settings=?"), string(updated), student, raw)
		if err != nil {
			return err
		}
	case ActionFamilyPlacement:
		before = `{"placement_seeded":true}`
		after = `{"placement_seeded":false}`
		change, err = tx.Exec(bind(`DELETE FROM concept_progress WHERE student_id=? AND concept_id=?
            AND placement_seeded=1 AND attempts=0 AND streak=0 AND best_streak=0
            AND last_attempted IS NULL AND mastered_at IS NULL AND last_reviewed IS NULL
            AND NOT EXISTS (SELECT 1 FROM attempts WHERE student_id=? AND concept_id=?)
            AND NOT EXISTS (SELECT 1 FROM active_sessions WHERE student_id=? AND concept_id=? AND answered=0)
            AND NOT EXISTS (SELECT 1 FROM server_sessions WHERE key=? AND kind IN (?,?,?,?))`),
			student, concept, student, concept, student, concept, student, QuizBookmark, QuizBookmark+"-recovery", QuizExposures, "study_lantern")
		if err != nil {
			return err
		}
	default:
		return ErrFamilyConflict
	}
	n, err := change.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrFamilyConflict
	}
	_, err = tx.Exec(bind(`INSERT INTO admin_audit(actor_id, action, entity_type, entity_id, before_json, after_json, created_at)
        VALUES(?,?,?,?,?,?,?)`), actor, action, "lesson_progress", student, before, after, formatReportTime(time.Now().UTC()))
	if err != nil {
		return err
	}
	return tx.Commit()
}
