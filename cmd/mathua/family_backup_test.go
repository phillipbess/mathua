package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/storage"
)

func setupSyntheticFamilyDB(t *testing.T, dir string) (string, string, *storage.SQLiteStore) {
	t.Helper()
	t.Setenv("MATHUA_GRADE4", "1")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("mkdir source: %v", err)
	}
	dbPath := filepath.Join(dir, "family.db")
	store, err := storage.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("open synthetic store: %v", err)
	}
	secret := auth.GenerateSecretHex() + "\n"
	secretPath := filepath.Join(dir, ".jwt_secret")
	if err := os.WriteFile(secretPath, []byte(secret), 0o600); err != nil {
		store.Close()
		t.Fatalf("write synthetic secret: %v", err)
	}
	return dbPath, secret, store
}

func TestGrade4FamilyBackupLiveWALRestartAndRestore(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "source profile with spaces")
	srcDB, secret, store := setupSyntheticFamilyDB(t, srcDir)
	defer store.Close()

	// Seed two distinct synthetic profiles and explicit non-contiguous rowids.
	raw, err := sql.Open("sqlite3", sqliteFileURI(srcDB, false))
	if err != nil {
		t.Fatalf("open raw writer: %v", err)
	}
	defer raw.Close()

	seedStmts := []string{
		`INSERT INTO students(id, name) VALUES ('child-alpha', 'Alpha'), ('child-beta', 'Beta')`,
		`INSERT INTO sessions(id, student_id) VALUES ('sess-alpha', 'child-alpha'), ('sess-beta', 'child-beta')`,
		`INSERT INTO attempts(id, session_id, student_id, concept_id, answer, expected, correct, elapsed_seconds, question)
		 VALUES (7, 'sess-alpha', 'child-alpha', 'arith.mult.double', '144', '144', 1, 4.2, '6 x 24 = ?')`,
		`INSERT INTO attempts(id, session_id, student_id, concept_id, answer, expected, correct, elapsed_seconds, question)
		 VALUES (42, 'sess-beta', 'child-beta', 'arith.mult.tens', '120', '120', 1, 3.1, '6 x 20 = ?')`,
		`INSERT INTO concept_progress(student_id, concept_id, status, streak)
		 VALUES ('child-alpha', 'arith.mult.double', 'PRACTICING', 2)`,
	}
	for _, stmt := range seedStmts {
		if _, err := raw.Exec(stmt); err != nil {
			t.Fatalf("seed statement failed: %v", err)
		}
	}

	// Verify WAL file exists on disk while open.
	if walInfo, err := os.Stat(srcDB + "-wal"); err != nil || walInfo.Size() == 0 {
		t.Fatalf("expected non-empty live WAL before backup, stat err=%v", err)
	}

	// Hold an uncommitted transaction in parallel; it must NOT appear in the backup.
	tx, err := raw.Begin()
	if err != nil {
		t.Fatalf("begin uncommitted tx: %v", err)
	}
	if _, err := tx.Exec(`INSERT INTO students(id, name) VALUES ('uncommitted-ghost', 'Ghost')`); err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert uncommitted row: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Run online backup while source store and uncommitted transaction remain open.
	backupDir := filepath.Join(root, "backup copy with spaces")
	if err := familyBackup(srcDB, backupDir); err != nil {
		t.Fatalf("familyBackup failed: %v", err)
	}

	// Source WAL must still be present and non-truncated (no checkpoint/truncate on source).
	if walInfo, err := os.Stat(srcDB + "-wal"); err != nil || walInfo.Size() == 0 {
		t.Fatalf("source WAL should remain intact after read-only backup, stat err=%v", err)
	}

	// Backup directory should contain a clean family.db and .jwt_secret with no leftover WAL sidecars.
	if _, err := os.Stat(filepath.Join(backupDir, "family.db-wal")); !os.IsNotExist(err) {
		t.Fatalf("expected clean closed backup without leftover -wal, stat err=%v", err)
	}

	// Sibling .jwt_secret copied intact.
	copiedSecret, err := os.ReadFile(filepath.Join(backupDir, ".jwt_secret"))
	if err != nil {
		t.Fatalf("read copied secret: %v", err)
	}
	if string(copiedSecret) != secret {
		t.Fatal("copied .jwt_secret content mismatch")
	}

	// Verify backup contents by restarting a real SQLiteStore from backupDir/family.db.
	verifySnapshot := func(t *testing.T, dbFile string) {
		t.Helper()
		reopened, err := storage.NewSQLiteStore(dbFile)
		if err != nil {
			t.Fatalf("restart store from %s: %v", dbFile, err)
		}
		defer reopened.Close()

		checkDB, err := sql.Open("sqlite3", sqliteFileURI(dbFile, true))
		if err != nil {
			t.Fatalf("open snapshot read-only: %v", err)
		}
		defer checkDB.Close()

		var ghostCount int
		if err := checkDB.QueryRow(`SELECT COUNT(*) FROM students WHERE id = 'uncommitted-ghost'`).Scan(&ghostCount); err != nil {
			t.Fatalf("query uncommitted row: %v", err)
		}
		if ghostCount != 0 {
			t.Fatalf("uncommitted transaction leaked into backup: count=%d", ghostCount)
		}

		// Exact rowid preservation, real store read and profile separation.
		alphaStudent, err := reopened.GetStudent("child-alpha")
		if err != nil || alphaStudent == nil || alphaStudent.Name != "Alpha" {
			t.Fatalf("reopened GetStudent(child-alpha) failed: student=%v err=%v", alphaStudent, err)
		}
		betaStudent, err := reopened.GetStudent("child-beta")
		if err != nil || betaStudent == nil || betaStudent.Name != "Beta" {
			t.Fatalf("reopened GetStudent(child-beta) failed: student=%v err=%v", betaStudent, err)
		}
		if ghostStudent, err := reopened.GetStudent("uncommitted-ghost"); err != nil || ghostStudent != nil {
			t.Fatalf("unexpected uncommitted student in reopened store: student=%v err=%v", ghostStudent, err)
		}

		var alphaRowID int64
		var alphaAns string
		if err := checkDB.QueryRow(`SELECT rowid, answer FROM attempts WHERE student_id = 'child-alpha'`).Scan(&alphaRowID, &alphaAns); err != nil {
			t.Fatalf("query child-alpha attempt: %v", err)
		}
		if alphaRowID != 7 || alphaAns != "144" {
			t.Fatalf("child-alpha mismatch: rowid=%d answer=%q", alphaRowID, alphaAns)
		}

		var betaRowID int64
		var betaAns string
		if err := checkDB.QueryRow(`SELECT rowid, answer FROM attempts WHERE student_id = 'child-beta'`).Scan(&betaRowID, &betaAns); err != nil {
			t.Fatalf("query child-beta attempt: %v", err)
		}
		if betaRowID != 42 || betaAns != "120" {
			t.Fatalf("child-beta mismatch: rowid=%d answer=%q", betaRowID, betaAns)
		}

		var alphaCount, betaCount int
		if err := checkDB.QueryRow(`SELECT COUNT(*) FROM attempts WHERE student_id = 'child-alpha'`).Scan(&alphaCount); err != nil {
			t.Fatalf("count alpha: %v", err)
		}
		if err := checkDB.QueryRow(`SELECT COUNT(*) FROM attempts WHERE student_id = 'child-beta'`).Scan(&betaCount); err != nil {
			t.Fatalf("count beta: %v", err)
		}
		if alphaCount != 1 || betaCount != 1 {
			t.Fatalf("profile separation broken: alpha=%d beta=%d", alphaCount, betaCount)
		}

		var alphaStatus string
		var alphaStreak int
		if err := checkDB.QueryRow(`SELECT status, streak FROM concept_progress WHERE student_id = 'child-alpha' AND concept_id = 'arith.mult.double'`).Scan(&alphaStatus, &alphaStreak); err != nil {
			t.Fatalf("query child-alpha progress: %v", err)
		}
		if alphaStatus != "PRACTICING" || alphaStreak != 2 {
			t.Fatalf("child-alpha progress mismatch: status=%q streak=%d", alphaStatus, alphaStreak)
		}
		var betaProgress int
		if err := checkDB.QueryRow(`SELECT COUNT(*) FROM concept_progress WHERE student_id = 'child-beta'`).Scan(&betaProgress); err != nil {
			t.Fatalf("count beta progress: %v", err)
		}
		if betaProgress != 0 {
			t.Fatalf("unexpected progress leaked to child-beta: count=%d", betaProgress)
		}
	}

	verifySnapshot(t, filepath.Join(backupDir, "family.db"))

	// Roll back uncommitted tx and close source before exercising restore symmetry.
	_ = tx.Rollback()
	_ = raw.Close()
	_ = store.Close()

	// Restore to a third directory using the exact same familyBackup function.
	restoreDir := filepath.Join(root, "restored profile dir")
	if err := familyBackup(filepath.Join(backupDir, "family.db"), restoreDir); err != nil {
		t.Fatalf("restore via familyBackup failed: %v", err)
	}
	restoredSecret, err := os.ReadFile(filepath.Join(restoreDir, ".jwt_secret"))
	if err != nil {
		t.Fatalf("read restored secret: %v", err)
	}
	if string(restoredSecret) != secret {
		t.Fatal("restored .jwt_secret mismatch")
	}
	verifySnapshot(t, filepath.Join(restoreDir, "family.db"))
}

func TestGrade4FamilyBackupConcurrentWrites(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "concurrent source")
	srcDB, _, store := setupSyntheticFamilyDB(t, srcDir)
	defer store.Close()

	writerDB, err := sql.Open("sqlite3", sqliteFileURI(srcDB, false))
	if err != nil {
		t.Fatalf("open concurrent writer: %v", err)
	}
	defer writerDB.Close()

	if _, err := writerDB.Exec(`INSERT INTO students(id, name) VALUES ('child-w', 'Writer')`); err != nil {
		t.Fatalf("seed student: %v", err)
	}
	if _, err := writerDB.Exec(`INSERT INTO sessions(id, student_id) VALUES ('sess-w', 'child-w')`); err != nil {
		t.Fatalf("seed session: %v", err)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	var writeErr error
	var written int
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			select {
			case <-stop:
				return
			default:
			}
			if _, execErr := writerDB.Exec(
				`INSERT INTO attempts(session_id, student_id, concept_id, answer, expected, correct, elapsed_seconds, question) VALUES ('sess-w', 'child-w', 'arith.mult.tens', '120', '120', 1, 2.0, '6 x 20 = ?')`,
			); execErr != nil {
				writeErr = execErr
				return
			}
			written++
		}
	}()

	backupDir := filepath.Join(root, "concurrent backup")
	err = familyBackup(srcDB, backupDir)
	close(stop)
	wg.Wait()
	if writeErr != nil {
		t.Fatalf("concurrent writer failed: %v", writeErr)
	}
	if err != nil {
		t.Fatalf("backup under concurrent writes failed: %v", err)
	}

	checkDB, err := sql.Open("sqlite3", sqliteFileURI(filepath.Join(backupDir, "family.db"), true))
	if err != nil {
		t.Fatalf("open concurrent backup: %v", err)
	}
	defer checkDB.Close()
	var integrity string
	if err := checkDB.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("expected ok integrity check, got %q err=%v", integrity, err)
	}
	var count int
	if err := checkDB.QueryRow(`SELECT COUNT(*) FROM attempts WHERE student_id = 'child-w'`).Scan(&count); err != nil {
		t.Fatalf("count attempts in concurrent backup: %v", err)
	}
	if count > written {
		t.Fatalf("backup attempt count %d exceeds committed writes %d", count, written)
	}
}

func TestGrade4FamilyBackupMissingOrMalformedSecret(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "missing secret src")
	srcDB, _, store := setupSyntheticFamilyDB(t, srcDir)
	defer store.Close()

	secretPath := filepath.Join(srcDir, ".jwt_secret")
	if err := os.Remove(secretPath); err != nil {
		t.Fatalf("remove secret: %v", err)
	}

	destMissing := filepath.Join(root, "dest missing secret")
	if err := familyBackup(srcDB, destMissing); err == nil {
		t.Fatal("expected error when .jwt_secret is missing")
	}
	if _, err := os.Stat(destMissing); !os.IsNotExist(err) {
		t.Fatalf("incomplete destination should not exist, stat err=%v", err)
	}

	badSecretValue := "super-secret-invalid-payload-do-not-echo"
	if err := os.WriteFile(secretPath, []byte(badSecretValue), 0o600); err != nil {
		t.Fatalf("write bad secret: %v", err)
	}
	destBad := filepath.Join(root, "dest bad secret")
	err := familyBackup(srcDB, destBad)
	if err == nil {
		t.Fatal("expected error when .jwt_secret is malformed")
	}
	if strings.Contains(err.Error(), badSecretValue) {
		t.Fatal("error output leaked secret contents")
	}
	if _, statErr := os.Stat(destBad); !os.IsNotExist(statErr) {
		t.Fatalf("incomplete destination should not exist, stat err=%v", statErr)
	}
}

func TestGrade4FamilyBackupRejectsMalformedAndUnrelatedDB(t *testing.T) {
	root := t.TempDir()

	// 1. Corrupt non-SQLite bytes fail closed with no destination left behind.
	corruptDir := filepath.Join(root, "corrupt src")
	if err := os.MkdirAll(corruptDir, 0o700); err != nil {
		t.Fatal(err)
	}
	corruptDB := filepath.Join(corruptDir, "family.db")
	if err := os.WriteFile(corruptDB, []byte("not a sqlite file at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(corruptDir, ".jwt_secret"), []byte(auth.GenerateSecretHex()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	destCorrupt := filepath.Join(root, "dest corrupt")
	if err := familyBackup(corruptDB, destCorrupt); err == nil {
		t.Fatal("expected error for malformed database")
	}
	if _, err := os.Stat(destCorrupt); !os.IsNotExist(err) {
		t.Fatalf("corrupt backup must fail closed with no output dir, stat err=%v", err)
	}

	// 2. Valid SQLite database with unrelated schema fails closed and cleans up.
	unrelatedDir := filepath.Join(root, "unrelated src")
	if err := os.MkdirAll(unrelatedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	unrelatedDB := filepath.Join(unrelatedDir, "other.db")
	raw, err := sql.Open("sqlite3", sqliteFileURI(unrelatedDB, false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT); INSERT INTO notes(body) VALUES ('hello')`); err != nil {
		raw.Close()
		t.Fatal(err)
	}
	raw.Close()
	if err := os.WriteFile(filepath.Join(unrelatedDir, ".jwt_secret"), []byte(auth.GenerateSecretHex()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	destUnrelated := filepath.Join(root, "dest unrelated")
	if err := familyBackup(unrelatedDB, destUnrelated); err == nil {
		t.Fatal("expected error for unrelated sqlite database")
	}
	if _, err := os.Stat(destUnrelated); !os.IsNotExist(err) {
		t.Fatalf("unrelated db backup must fail closed with no output dir, stat err=%v", err)
	}

	// 3. Empty 0-byte file fails closed with no output dir.
	emptyDir := filepath.Join(root, "empty src")
	if err := os.MkdirAll(emptyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	emptyDB := filepath.Join(emptyDir, "family.db")
	if err := os.WriteFile(emptyDB, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(emptyDir, ".jwt_secret"), []byte(auth.GenerateSecretHex()+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	destEmpty := filepath.Join(root, "dest empty")
	if err := familyBackup(emptyDB, destEmpty); err == nil {
		t.Fatal("expected error for empty database file")
	}
	if _, err := os.Stat(destEmpty); !os.IsNotExist(err) {
		t.Fatalf("empty db backup must fail closed with no output dir, stat err=%v", err)
	}
}

func TestGrade4FamilyBackupRefusesExistingOutputAndInvalidPaths(t *testing.T) {
	root := t.TempDir()
	srcDir := filepath.Join(root, "valid src")
	srcDB, _, store := setupSyntheticFamilyDB(t, srcDir)
	defer store.Close()

	// Existing destination directory must remain untouched.
	existingDir := filepath.Join(root, "existing output")
	if err := os.MkdirAll(existingDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(existingDir, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := familyBackup(srcDB, existingDir); err == nil {
		t.Fatal("expected error for existing destination directory")
	}
	got, err := os.ReadFile(sentinel)
	if err != nil || string(got) != "untouched" {
		t.Fatalf("existing destination was modified: content=%q err=%v", string(got), err)
	}

	// Existing file at destination path must remain untouched.
	existingFile := filepath.Join(root, "existing-file")
	if err := os.WriteFile(existingFile, []byte("keep-file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := familyBackup(srcDB, existingFile); err == nil {
		t.Fatal("expected error for existing destination file")
	}
	gotFile, err := os.ReadFile(existingFile)
	if err != nil || string(gotFile) != "keep-file" {
		t.Fatalf("existing file was modified: content=%q err=%v", string(gotFile), err)
	}

	// Reject memory, URLs, UNC/query DSNs and directories as source.
	for _, badSrc := range []string{
		"",
		":memory:",
		"file:family.db?mode=ro",
		"postgres://example.invalid/mathua",
		"https://example.invalid/family.db",
		`\\server\share\family.db`,
		srcDir,
	} {
		dest := filepath.Join(root, "unused-dest")
		if err := familyBackup(badSrc, dest); err == nil {
			t.Fatalf("expected error for invalid source %q", badSrc)
		}
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatalf("invalid source %q should not create dest", badSrc)
		}
	}
}
