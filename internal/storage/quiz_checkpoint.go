package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// A quiz is a bookmark in the existing session store. Attempts, evidence and
// points stay in their native tables. Blank Active closes the current run.
const QuizBookmark = "grade4_quiz"
const QuizExposures = "lantern_quiz_seen"

type QuizCheckpoint struct {
	Active        string
	Exposures     string
	FinishRoutine bool
}

type QuizCheckpointStore interface {
	SaveQuizCheckpoint(studentID string, change QuizCheckpoint) error
}

func (s *SQLiteStore) SaveQuizCheckpoint(id string, c QuizCheckpoint) error {
	return saveQuizCheckpoint(s.db, rebindQuestion, true, id, c)
}

func (s *PostgresStore) SaveQuizCheckpoint(id string, c QuizCheckpoint) error {
	return saveQuizCheckpoint(s.db, rebindDollars, false, id, c)
}

func saveQuizCheckpoint(db *sql.DB, rebind func(string) string, sqlite bool, id string, c QuizCheckpoint) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := applyQuizCheckpoint(tx, rebind, sqlite, id, c); err != nil {
		return err
	}
	return tx.Commit()
}

func applyQuizCheckpoint(tx *sql.Tx, rebind func(string) string, sqlite bool, id string, c QuizCheckpoint) error {
	if id == "" || (c.FinishRoutine && c.Active != "") {
		return errors.New("invalid quiz checkpoint")
	}
	// A clue and the saved practice step must become visible together.
	put := func(kind, value string) error {
		_, err := tx.Exec(rebind(`INSERT INTO server_sessions(kind,key,value,expires_at,updated_at)
    VALUES(?,?,?,'',?) ON CONFLICT(kind,key) DO UPDATE SET value=excluded.value,expires_at='',updated_at=excluded.updated_at`), kind, id, value, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	}
	if c.Exposures != "" {
		if err := put(QuizExposures, c.Exposures); err != nil {
			return err
		}
	}
	if c.Active != "" {
		return put(QuizBookmark, c.Active)
	}
	result, err := tx.Exec(rebind("DELETE FROM server_sessions WHERE kind=? AND key=?"), QuizBookmark, id)
	if err != nil || !c.FinishRoutine {
		return err
	}
	// Closing twice cannot move the XP baseline a second time. The final
	// answer transaction sees the actual balance after any adjustments.
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("quiz completion requires a pending run")
	}
	var total int
	if err := tx.QueryRow(rebind("SELECT COALESCE(xp_total,0) FROM students WHERE id=?"), id).Scan(&total); err != nil {
		return err
	}
	return recordQuizCompletion(tx, rebind, sqlite, id, total)
}

func recordQuizCompletion(db effortExecer, rebind func(string) string, eventBoundary bool, id string, total int) error {
	query := `INSERT INTO quiz_completions (student_id,completed_at,xp_total) VALUES (?,?,?)`
	// Capture the boundary in the same SQLite write as the completion. Zero
	// is an empty ledger. NULL identifies a legacy completion.
	if eventBoundary {
		query = `INSERT INTO quiz_completions (student_id, completed_at, xp_total, xp_event_id)
 VALUES (?1, ?2, ?3, (SELECT COALESCE(MAX(id),0) FROM xp_events WHERE student_id=?1))`
	}
	if _, err := db.Exec(rebind(query), id, time.Now().UTC().Format(time.RFC3339Nano), total); err != nil {
		return fmt.Errorf("record quiz completion: %w", err)
	}
	return nil
}
