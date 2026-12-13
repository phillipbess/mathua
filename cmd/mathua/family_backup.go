package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	sqlite3 "github.com/mattn/go-sqlite3"
)

const (
	familyBackupTimeout   = 15 * time.Second
	familyBackupPageBatch = 64
	familyBackupRetryWait = 15 * time.Millisecond
)

var familyBackupRequiredTables = []string{
	"students",
	"concept_progress",
	"sessions",
	"attempts",
	"quiz_completions",
	"review_events",
}

// familyBackup snapshots a local Mathua family SQLite database and its sibling
// .jwt_secret into a brand-new private directory using SQLite's online backup
// API. It never runs migrations or checkpoints on the source, never overwrites
// an existing destination and removes incomplete output on any error.
func familyBackup(sourceDB, newDir string) error {
	srcPath, err := validateLocalPath(sourceDB, "source database")
	if err != nil {
		return err
	}
	destDir, err := validateLocalPath(newDir, "backup directory")
	if err != nil {
		return err
	}

	srcInfo, err := os.Lstat(srcPath)
	if err != nil {
		return fmt.Errorf("inspect source database: %w", err)
	}
	if !srcInfo.Mode().IsRegular() {
		return errors.New("source database must be a regular local file")
	}

	srcSecretPath := filepath.Join(filepath.Dir(srcPath), ".jwt_secret")
	secretBytes, err := readValidatedSecret(srcSecretPath)
	if err != nil {
		return err
	}

	if _, err := os.Lstat(destDir); err == nil {
		return errors.New("backup destination already exists")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect backup destination: %w", err)
	}

	parentDir := filepath.Dir(destDir)
	if _, err := os.Stat(parentDir); err != nil {
		return fmt.Errorf("backup parent directory unavailable: %w", err)
	}
	if err := os.Mkdir(destDir, 0o700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	cleanup := true
	defer func() {
		if cleanup {
			removeIncompleteFamily(destDir)
		}
	}()

	destDBPath := filepath.Join(destDir, "family.db")
	ctx, cancel := context.WithTimeout(context.Background(), familyBackupTimeout)
	defer cancel()

	if err := runOnlineSQLiteBackup(ctx, srcPath, destDBPath); err != nil {
		return err
	}

	destSecretPath := filepath.Join(destDir, ".jwt_secret")
	if err := writePrivateFile(destSecretPath, secretBytes); err != nil {
		return err
	}
	_ = os.Chmod(destDBPath, 0o600)

	cleanup = false
	return nil
}

func validateLocalPath(raw, label string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("%s path is required", label)
	}
	if strings.ContainsRune(raw, 0) {
		return "", fmt.Errorf("%s must be a local file path", label)
	}
	lower := strings.ToLower(strings.TrimSpace(raw))
	if lower == ":memory:" || strings.HasPrefix(lower, "file:") ||
		strings.Contains(raw, "://") || strings.Contains(raw, "?") ||
		strings.HasPrefix(raw, `\\`) || strings.HasPrefix(raw, "//") {
		return "", fmt.Errorf("%s must be a local file path", label)
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", fmt.Errorf("resolve %s path: %w", label, err)
	}
	return filepath.Clean(abs), nil
}

func readValidatedSecret(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, errors.New("sibling .jwt_secret is missing or unreadable")
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("sibling .jwt_secret must be a regular file")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("could not read sibling .jwt_secret")
	}
	trimmed := strings.TrimSpace(string(raw))
	decoded, err := hex.DecodeString(trimmed)
	if err != nil || len(decoded) != 32 {
		return nil, errors.New("sibling .jwt_secret is malformed")
	}
	return raw, nil
}

func writePrivateFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create private file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("write private file: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("sync private file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close private file: %w", err)
	}
	return nil
}

func sqliteFileURI(absPath string, readOnly bool) string {
	slashPath := filepath.ToSlash(absPath)
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	u := &url.URL{
		Scheme: "file",
		Path:   slashPath,
	}
	q := url.Values{}
	if readOnly {
		q.Set("mode", "ro")
	} else {
		q.Set("mode", "rwc")
	}
	q.Set("_busy_timeout", "5000")
	u.RawQuery = q.Encode()
	return u.String()
}

func runOnlineSQLiteBackup(ctx context.Context, srcPath, destPath string) (result error) {
	srcDB, err := sql.Open("sqlite3", sqliteFileURI(srcPath, true))
	if err != nil {
		return fmt.Errorf("open source sqlite: %w", err)
	}
	defer func() { result = errors.Join(result, srcDB.Close()) }()
	srcDB.SetMaxOpenConns(1)

	destDB, err := sql.Open("sqlite3", sqliteFileURI(destPath, false))
	if err != nil {
		return fmt.Errorf("open destination sqlite: %w", err)
	}
	defer func() { result = errors.Join(result, destDB.Close()) }()
	destDB.SetMaxOpenConns(1)

	srcConn, err := srcDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("connect source sqlite: %w", err)
	}
	defer func() { result = errors.Join(result, srcConn.Close()) }()

	destConn, err := destDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("connect destination sqlite: %w", err)
	}
	defer func() { result = errors.Join(result, destConn.Close()) }()

	err = srcConn.Raw(func(srcDriverConn any) error {
		srcSQLite, ok := srcDriverConn.(*sqlite3.SQLiteConn)
		if !ok {
			return errors.New("unexpected source sqlite driver connection")
		}
		return destConn.Raw(func(destDriverConn any) error {
			destSQLite, ok := destDriverConn.(*sqlite3.SQLiteConn)
			if !ok {
				return errors.New("unexpected destination sqlite driver connection")
			}
			bk, err := destSQLite.Backup("main", srcSQLite, "main")
			if err != nil {
				return fmt.Errorf("start sqlite backup: %w", err)
			}
			backupErr := stepSQLiteBackup(ctx, bk)
			finishErr := bk.Finish()
			if backupErr != nil {
				return backupErr
			}
			if finishErr != nil {
				return fmt.Errorf("finish sqlite backup: %w", finishErr)
			}
			return nil
		})
	})
	if err != nil {
		return err
	}

	return verifyBackedUpFamilyDB(ctx, destConn)
}

func stepSQLiteBackup(ctx context.Context, bk *sqlite3.SQLiteBackup) error {
	previous := 0
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("backup timed out: %w", err)
		}
		done, err := bk.Step(familyBackupPageBatch)
		if err != nil {
			return fmt.Errorf("copy sqlite pages: %w", err)
		}
		if done {
			return nil
		}
		// go-sqlite3 returns (false, nil) on BUSY or LOCKED too. Back off
		// when there was no progress so a writer can finish without a spin.
		remaining := bk.Remaining()
		if remaining == 0 || (previous > 0 && remaining >= previous) {
			select {
			case <-ctx.Done():
				return fmt.Errorf("backup timed out waiting for lock: %w", ctx.Err())
			case <-time.After(familyBackupRetryWait):
			}
		}
		previous = remaining
	}
}

func verifyBackedUpFamilyDB(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "PRAGMA integrity_check")
	if err != nil {
		return fmt.Errorf("verify backup integrity: %w", err)
	}
	defer rows.Close()

	var results []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return fmt.Errorf("read integrity result: %w", err)
		}
		results = append(results, line)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate integrity results: %w", err)
	}
	if len(results) != 1 || results[0] != "ok" {
		return errors.New("backup failed sqlite integrity check")
	}

	found := make(map[string]bool, len(familyBackupRequiredTables))
	tRows, err := conn.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		return fmt.Errorf("inspect backup schema: %w", err)
	}
	defer tRows.Close()
	for tRows.Next() {
		var name string
		if err := tRows.Scan(&name); err != nil {
			return fmt.Errorf("read table name: %w", err)
		}
		found[name] = true
	}
	if err := tRows.Err(); err != nil {
		return fmt.Errorf("iterate backup tables: %w", err)
	}
	for _, req := range familyBackupRequiredTables {
		if !found[req] {
			return errors.New("source is not a Mathua family database")
		}
	}
	return nil
}
