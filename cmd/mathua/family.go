package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func serverAddress(port int, family bool) string {
	if family {
		return fmt.Sprintf("127.0.0.1:%d", port)
	}
	return fmt.Sprintf(":%d", port)
}

// Keep the family build on a separate local SQLite file. A test runner
// or portable launcher can supply an explicit disposable file.
func familyDatabase(dsn string) (string, error) {
	if dsn != "" {
		if strings.Contains(dsn, "://") || strings.HasPrefix(dsn, `\\`) || strings.HasPrefix(dsn, "//") {
			return "", fmt.Errorf("the family build needs a local SQLite file")
		}
		return dsn, nil
	}
	home, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Mathua", "Nightfall")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "family.db"), nil
}

func familyHTTP(next http.Handler, port int) http.Handler {
	addr := serverAddress(port, true)
	local := fmt.Sprintf("localhost:%d", port)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr && r.Host != local {
			http.Error(w, "Open Nightfall on this computer.", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			http.Error(w, "Use the local app.", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; worker-src 'self' blob:; base-uri 'self'; form-action 'self'; frame-ancestors 'none'; object-src 'none'")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		} else if !strings.HasPrefix(r.URL.Path, "/_next/static/") {
			// These URLs survive a rollback. An older file date does not
			// identify the bytes in the running package. Let the versioned
			// worker own offline copies and always serve the active files.
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				r.Header.Del("If-Modified-Since")
			}
		}
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/learn", http.StatusTemporaryRedirect)
			return
		}
		next.ServeHTTP(w, r)
	})
}
