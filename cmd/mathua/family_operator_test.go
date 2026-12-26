package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4FamilyRestartGuestSentinel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "family.db")
	db, err := storage.NewSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	guest, err := db.CreateStudent("Guest")
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	db, err = storage.NewSQLiteStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := auth.New(db)
	for _, family := range []bool{true, true, false} {
		if _, err := startupUsernames(svc, family); err != nil {
			t.Fatal(err)
		}
		st, err := db.GetStudent(guest.ID)
		if err != nil || st == nil || (st.Username == "") != family {
			t.Fatalf("family=%t: unexpected guest username state after restart, err=%v", family, err)
		}
	}
}

func TestGrade4FamilyCommand(t *testing.T) {
	const sample = "Only-Synthetic-4!"
	t.Setenv("JWT_SECRET", "")
	t.Setenv("JWT_SECRET_FILE", "")
	// Use a separate process for initial setup. The production auth secret
	// is deliberately loaded once per process.
	if dest := os.Getenv("NIGHTFALL_TEMP_SETUP_TEST"); dest != "" {
		if filepath.Base(dest) != "isolated sample" || filepath.Base(filepath.Dir(dest)) != "first" {
			t.Fatal("unexpected temporary profile")
		}
		if err := familyCommand([]string{"setup", dest}, os.Stdin); err != nil {
			t.Fatal(err)
		}
		return
	}
	base := t.TempDir()
	parent := filepath.Join(base, "first")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "isolated sample")
	t.Setenv("MATHUA_GRADE4", "")
	run := func(args ...string) error { return familyCommand(args, strings.NewReader(sample)) }
	if run("setup", dir) == nil || familyRuntime(true, false, false, "") == nil {
		t.Fatal("operator available without family flag")
	}
	t.Setenv("MATHUA_GRADE4", "1")
	for _, secret := range []string{"short", "no digits in this", "too many\nlines9!", strings.Repeat("too-much9!", 9)} {
		if err := familyCommand([]string{"setup", dir}, strings.NewReader(secret)); err == nil {
			t.Fatal("invalid password accepted")
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("wrote output for invalid input")
		}
	}
	if run("setup", dir, sample) == nil || run("setup", "relative") == nil || run("restore", dir, "relative") == nil {
		t.Fatal("unexpected command accepted")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestGrade4FamilyCommand$")
	cmd.Env = append(os.Environ(), "NIGHTFALL_TEMP_SETUP_TEST="+dir)
	cmd.Stdin = strings.NewReader(sample + "\r\n")
	out, err := cmd.CombinedOutput()
	if bytes.Contains(out, []byte(sample)) {
		t.Fatal("printed password")
	}
	if err != nil {
		t.Fatalf("setup %v: %s", err, out)
	}
	if run("setup", dir) == nil {
		t.Fatal("replaced existing parent")
	}
	saved := filepath.Join(base, "saved copy")
	restored := filepath.Join(base, "restored copy")
	if err := run("backup", dir, saved); err != nil {
		t.Fatal(err)
	}
	if err := run("restore", saved, restored); err != nil {
		t.Fatal(err)
	}
	if run("restore", saved, dir) == nil || run("backup", dir, saved) == nil {
		t.Fatal("overwritten profile")
	}
	key, err := readValidatedSecret(filepath.Join(dir, ".jwt_secret"))
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{dir, restored} {
		if data, err := readValidatedSecret(filepath.Join(source, ".jwt_secret")); err != nil || !bytes.Equal(key, data) {
			t.Fatal("signing file changed")
		}
		repo, err := storage.NewSQLiteStore(filepath.Join(source, "family.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer repo.Close()
		if n, err := repo.CountOwners(); err != nil || n != 1 {
			t.Fatal("owner count", n, err)
		}
		user := auth.New(repo)
		_, st, err := user.Login("localparent", sample)
		if err != nil || st == nil || st.Email != "" {
			t.Fatal("missing local account", err)
		}
		if role, err := repo.GetStudentRole(st.ID); err != nil || role != storage.RoleOwner {
			t.Fatal("missing local owner", err)
		}
		if token, account, err := user.Login("localparent", "wrong"); err != nil || token != "" || account != nil {
			t.Fatal("incorrect password accepted")
		}
		if rows, err := repo.GetAttemptsForStudent(st.ID); err != nil || len(rows) != 0 {
			t.Fatal("incorrect initial evidence")
		}
		if err := repo.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGrade4FamilyManaged(t *testing.T) {
	for _, key := range []string{"DATABASE_URL", "MATHUA_GRADE4", "JWT_SECRET", "JWT_SECRET_FILE", "MATHUA_DATA_DIR", "TURNSTILE_SECRET", "MATHUA_FRIENDS", "MATHUA_XP_ACCOUNTABILITY", "MATHUA_XP_PERFORMANCE"} {
		t.Setenv(key, "")
	}
	if err := familyRuntime(false, true, false, ""); err != nil {
		t.Fatal("legacy behavior", err)
	}
	old := nightfallRevision
	t.Cleanup(func() { nightfallRevision = old })
	nightfallRevision = "offline-test"
	if familyRuntime(false, false, false, "") == nil || familyRuntime(false, false, false, "admin") == nil {
		t.Fatal("unguarded package entry")
	}
	t.Setenv("DATABASE_URL", filepath.Join(t.TempDir(), "family.db"))
	if familyRuntime(true, false, true, "") == nil {
		t.Fatal("the packaged launcher allowed regrading")
	}
	t.Setenv("MATHUA_XP_ACCOUNTABILITY", "1")
	hostOptions := []string{"MATHUA_EDGE_SECRET", "MATHUA_LOADTEST", "MATHUA_FIRE_MODE", "MATHUA_FIRE_ACK", "MATHUA_FIRE_COHORT", "MATHUA_FIRE_ALLOWLIST", "GOOGLE_CLIENT_ID", "GOOGLE_OAUTH_CLIENT_ID", "GOOGLE_REDIRECT_URL"}
	for _, key := range hostOptions {
		t.Setenv(key, "unrelated host setting")
	}
	t.Setenv("JWT_SECRET", "unrelated host setting")
	if err := familyRuntime(true, false, false, ""); err != nil || os.Getenv("MATHUA_GRADE4") != "1" || os.Getenv("JWT_SECRET") != "" || os.Getenv("MATHUA_XP_ACCOUNTABILITY") != "" {
		t.Fatal("managed launch", err)
	}
	for _, key := range hostOptions {
		if os.Getenv(key) != "" {
			t.Errorf("packaged runtime inherited %s", key)
		}
	}
	if familyRuntime(false, true, false, "") == nil {
		t.Fatal("auth disabled")
	}
	rd, wr := io.Pipe()
	quit := make(chan os.Signal, 1)
	go familySupervisor(rd, quit)
	if _, err := wr.Write([]byte("keep open")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-quit:
		t.Fatal("early stop")
	default:
	}
	if err := wr.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-quit:
	case <-time.After(2 * time.Second):
		t.Fatal("child retained on closed pipe")
	}
	_ = rd.Close()
}
