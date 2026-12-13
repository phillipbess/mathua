package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGrade4FamilyRollback(t *testing.T) {
	dir := t.TempDir()
	app := familyHTTP(nextStaticFS(dir), 44319)
	for path, file := range map[string]string{
		"/learn": "learn.html", "/sw.js": "sw.js", "/offline": "offline.html", "/learn.txt": "learn.txt",
	} {
		name := filepath.Join(dir, file)
		if err := os.WriteFile(name, []byte("current package"), 0600); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(1600000000, 0)
		if err := os.Chtimes(name, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("GET", "http://127.0.0.1:44319"+path, nil)
		req.Header.Set("If-Modified-Since", stamp.Add(time.Hour).UTC().Format(http.TimeFormat))
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != 200 || w.Body.String() != "current package" {
			t.Errorf("a browser with newer timestamps missed %s after rollback, status %d", path, w.Code)
		}
	}
}

func TestGrade4LocalService(t *testing.T) {
	if serverAddress(44319, true) != "127.0.0.1:44319" || serverAddress(44319, false) != ":44319" {
		t.Fatal("listener")
	}
	app := familyHTTP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }), 44319)
	for _, tc := range []struct {
		host, path, origin string
		status             int
	}{
		{"localhost:44319", "/", "", 307},
		{"127.0.0.1:44319", "/api/next", "", 200},
		{"127.0.0.1:44319", "/api/quiz/draft", "http://127.0.0.1:44319", 200},
		{"localhost:44319", "/learn", "http://localhost:44319", 200},
		{"localhost:44319", "/sw.js", "", 200},
		{"localhost:44319", "/offline", "", 200},
		{"localhost:44319", "/learn/__next._full.txt", "", 200},
		{"example.invalid", "/learn", "", 403},
		{"127.0.0.1:44319", "/learn", "https://example.invalid", 403},
	} {
		r := httptest.NewRequest("GET", "http://"+tc.host+tc.path, nil)
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatalf("wrong status %s %d", tc.host, w.Code)
		}
		if w.Code == 307 && w.Header().Get("Location") != "/learn" {
			t.Fatal("entry")
		}
		if w.Code == 200 && !strings.Contains(w.Header().Get("Content-Security-Policy"), "connect-src 'self'") {
			t.Fatal("unrestricted connections")
		}
		if strings.HasPrefix(tc.path, "/api/") && w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cacheable")
		}
		if w.Code == 200 && !strings.HasPrefix(tc.path, "/api/") && w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("an updated file can reuse a stale response at %s", tc.path)
		}
	}
}
func TestGrade4LocalDatabase(t *testing.T) {
	home := t.TempDir()
	t.Setenv("AppData", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home)
	db, err := familyDatabase("")
	if err != nil || !strings.HasPrefix(db, home) || !strings.HasSuffix(db, filepath.Join("Mathua", "Nightfall", "family.db")) {
		t.Fatal("default file", db, err)
	}
	if other, err := familyDatabase(filepath.Join(home, "disposable.db")); err != nil || other != filepath.Join(home, "disposable.db") {
		t.Fatal("explicit file", err)
	}
	if _, err := familyDatabase("postgres://example.invalid/demo"); err == nil {
		t.Fatal("external connection")
	}
}
