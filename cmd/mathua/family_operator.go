package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Only the isolated package build sets this via -ldflags. A direct launch of
// that executable must never start the public server or use a default profile.
var nightfallRevision string

func familyRuntime(supervised, noAuth, repair bool, command string) error {
	if nightfallRevision != "" {
		if err := os.Setenv("MATHUA_GRADE4", "1"); err != nil {
			return err
		}
		// A direct invocation must use the same local settings as the
		// supervised launcher, even on a developer's machine.
		for _, key := range []string{
			"JWT_SECRET", "JWT_SECRET_FILE", "MATHUA_DATA_DIR", "TURNSTILE_SECRET", "MATHUA_FRIENDS",
			"MATHUA_XP_ACCOUNTABILITY", "MATHUA_XP_PERFORMANCE", "MATHUA_EDGE_SECRET", "MATHUA_LOADTEST",
			"MATHUA_FIRE_MODE", "MATHUA_FIRE_ACK", "MATHUA_FIRE_COHORT", "MATHUA_FIRE_ALLOWLIST",
			"GOOGLE_CLIENT_ID", "GOOGLE_OAUTH_CLIENT_ID", "GOOGLE_REDIRECT_URL",
		} {
			if err := os.Unsetenv(key); err != nil {
				return err
			}
		}
		if repair || (command != "" && command != "family") {
			return errors.New("use the local family launcher")
		}
		if command == "" {
			db := os.Getenv("DATABASE_URL")
			if !filepath.IsAbs(db) || filepath.Base(db) != "family.db" {
				return errors.New("start the local app with a private family.db profile")
			}
			if _, err := validateLocalPath(db, "profile"); err != nil {
				return err
			}
			if st, err := os.Lstat(db); err != nil && !os.IsNotExist(err) || err == nil && !st.Mode().IsRegular() {
				return errors.New("invalid local profile")
			}
		}
	}
	if os.Getenv("MATHUA_GRADE4") != "1" {
		if supervised {
			return errors.New("a managed local launch requires the family build")
		}
		return nil
	}
	if noAuth {
		return errors.New("family profiles require authentication")
	}
	return nil
}

// The parent owns only this child's input pipe. Closing it uses the same
// graceful HTTP and database drain as Ctrl+C on both Windows and Linux.
func familySupervisor(input io.Reader, quit chan<- os.Signal) {
	_, _ = io.Copy(io.Discard, input)
	select {
	case quit <- os.Interrupt:
	default:
	}
}

func familyCommand(args []string, input io.Reader) error {
	if os.Getenv("MATHUA_GRADE4") != "1" {
		return errors.New("family tools are disabled")
	}
	if len(args) == 2 && args[0] == "setup" {
		if f, ok := input.(*os.File); ok {
			st, err := f.Stat()
			if err != nil || st.Mode()&os.ModeCharDevice != 0 {
				return errors.New("use a private password prompt and pipe the value into setup")
			}
		}
		return setupFamily(args[1], input)
	}
	if len(args) == 3 && (args[0] == "backup" || args[0] == "restore") {
		if !filepath.IsAbs(args[1]) || !filepath.IsAbs(args[2]) {
			return errors.New("use absolute local folders")
		}
		return familyBackup(filepath.Join(args[1], "family.db"), args[2])
	}
	return errors.New("use family setup <new folder> or family backup|restore <source folder> <new folder>")
}

// A local first launch needs neither an email address nor an online signup.
// Never adopt or promote an existing account. An occupied folder is an error.
func setupFamily(destination string, input io.Reader) (result error) {
	if !filepath.IsAbs(destination) {
		return errors.New("use an absolute local setup folder")
	}
	dir, err := validateLocalPath(destination, "setup folder")
	if err != nil {
		return err
	}
	if os.Getenv("JWT_SECRET") != "" || os.Getenv("JWT_SECRET_FILE") != "" {
		return errors.New("use the local signing file for family setup")
	}
	data, err := io.ReadAll(io.LimitReader(input, auth.MaxPasswordBytes+3))
	if err != nil {
		return errors.New("could not read the parent password")
	}
	defer clear(data)
	password := string(bytes.TrimSuffix(bytes.TrimSuffix(data, []byte("\n")), []byte("\r")))
	if strings.ContainsAny(password, "\r\n\x00") {
		return errors.New("enter one password")
	}
	if err := auth.ValidatePassword(password); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return fmt.Errorf("a new private folder is required: %w", err)
	}
	defer func() {
		if result != nil {
			removeIncompleteFamily(dir)
		}
	}()
	db, err := storage.NewSQLiteStore(filepath.Join(dir, "family.db"))
	if err != nil {
		return errors.New("could not create the private database")
	}
	defer func() { result = errors.Join(result, db.Close()) }()
	secret := filepath.Join(dir, ".jwt_secret")
	auth.SetSecretFile(secret)
	user := auth.New(db)
	_, parent, err := user.Signup("Parent", "localparent", password)
	if err != nil {
		return fmt.Errorf("could not create the parent account: %w", err)
	}
	if _, err := readValidatedSecret(secret); err != nil {
		return err
	}
	if _, err := db.SetRoleAudited(adminActorCLI, parent.ID, storage.RoleOwner); err != nil {
		return errors.New("could not set up parent access")
	}
	return nil
}

// Remove only outputs this operation creates in its own new directory.
// Leave any unrelated concurrent file alone.
func removeIncompleteFamily(dir string) {
	for _, name := range []string{"family.db", "family.db-wal", "family.db-shm", "family.db-journal", ".jwt_secret"} {
		_ = os.Remove(filepath.Join(dir, name))
	}
	_ = os.Remove(dir)
}
