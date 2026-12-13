package storage

import (
	"path/filepath"
	"testing"
	"time"
)

// Put both sides of completion on exactly the same clock tick. A strict
// timestamp comparison would discard the later award, an inclusive one
// would count both awards.
func TestGrade4QuizLedgerBoundary(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	path := filepath.Join(t.TempDir(), "quiz.db")
	open := func() *SQLiteStore {
		s, err := NewSQLiteStore(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { s.Close() })
		return s
	}
	s := open()
	st, err := s.CreateStudent("boundary")
	if err != nil {
		t.Fatal(err)
	}
	award := func(amount int, key string) {
		if err := s.AwardXP(st.ID, amount, "test", key); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want int) {
		t.Helper()
		got, err := XPSinceLastQuiz(s, st.ID)
		if err != nil || got != want {
			t.Fatalf("earned %d, want %d: %v", got, want, err)
		}
	}
	award(50, "gate")
	check(50)
	if err := s.RecordQuizCompletion(st.ID, 50); err != nil {
		t.Fatal(err)
	}
	award(7, "later")
	last, err := s.LastQuizCompletion(st.ID)
	if err != nil || last == nil {
		t.Fatal(err)
	}
	tick, err := time.Parse(time.RFC3339Nano, last.CompletedAt)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE xp_events SET created_at=? WHERE student_id=?", tick.UnixNano(), st.ID); err != nil {
		t.Fatal(err)
	}
	check(7)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open()
	check(7)
	if err := s.RecordQuizCompletion(st.ID, 57); err != nil {
		t.Fatal(err)
	}
	check(0)
	award(2, "last")
	check(2)
}

func TestGrade4LegacyCompletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	t.Setenv("MATHUA_GRADE4", "")
	s, err := NewSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st, err := s.CreateStudent("legacy")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RecordQuizCompletion(st.ID, 0); err != nil {
		t.Fatal(err)
	}
	// Use a known historical date to exercise the legacy timestamp fallback.
	if _, err := s.db.Exec("UPDATE quiz_completions SET completed_at='2024-01-01 00:00:00' WHERE student_id=?", st.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.AwardXP(st.ID, 4, "study", "new"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MATHUA_GRADE4", "1")
	family, err := NewSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer family.Close()
	if got, err := XPSinceLastQuiz(family, st.ID); err != nil || got != 4 {
		t.Fatalf("legacy earned %d, want 4: %v", got, err)
	}
	if err := family.RecordQuizCompletion(st.ID, 4); err != nil {
		t.Fatal(err)
	}
	if got, err := XPSinceLastQuiz(family, st.ID); err != nil || got != 0 {
		t.Fatalf("after completion earned %d, want 0: %v", got, err)
	}
}
