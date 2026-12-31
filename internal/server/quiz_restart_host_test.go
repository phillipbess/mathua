package server

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/generator/fractions"
	"github.com/chuma-beep/mathua/internal/generator/geometry"
	"github.com/chuma-beep/mathua/internal/generator/prealgebra"
	"github.com/chuma-beep/mathua/internal/generator/statistics"
	"github.com/chuma-beep/mathua/internal/lessons"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/planning"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

var (
	cachedLessonsOnce sync.Once
	cachedLessonsVal  *lessons.Loader
	cachedLessonsErr  error

	cachedGrade4GraphOnce sync.Once
	cachedGrade4DAG       *concepts.DAG
	cachedGrade4Planner   *planning.Planner
	cachedGrade4GraphErr  error
)

// cachedRepoLessons loads the immutable repository lesson corpus once per test
// binary instead of re-reading thousands of read-only files on every server
// restart in multi-day classroom tests.
func cachedRepoLessons(t *testing.T) *lessons.Loader {
	t.Helper()
	cachedLessonsOnce.Do(func() {
		cachedLessonsVal, cachedLessonsErr = lessons.Load("../../data/lessons")
	})
	if cachedLessonsErr != nil {
		t.Fatal(cachedLessonsErr)
	}
	return cachedLessonsVal
}

// cachedGrade4Graph loads the immutable Grade 4 concept DAG and course planner
// once per test binary. Callers must ensure MATHUA_GRADE4=1 is active first.
func cachedGrade4Graph(t *testing.T) (*concepts.DAG, *planning.Planner) {
	t.Helper()
	t.Setenv("MATHUA_GRADE4", "1")
	cachedGrade4GraphOnce.Do(func() {
		var d *concepts.DAG
		d, cachedGrade4GraphErr = concepts.LoadDir("../../data/concepts")
		if cachedGrade4GraphErr != nil {
			return
		}
		var p *planning.Planner
		p, cachedGrade4GraphErr = planning.Load("../../data/courses.json", d)
		if cachedGrade4GraphErr != nil {
			return
		}
		cachedGrade4DAG = d
		cachedGrade4Planner = p
	})
	if cachedGrade4GraphErr != nil {
		t.Fatal(cachedGrade4GraphErr)
	}
	return cachedGrade4DAG, cachedGrade4Planner
}

type restartHost struct {
	db  *storage.SQLiteStore
	app *Server
	mux *http.ServeMux
}

func openRestartHost(t *testing.T, file string, full bool) *restartHost {
	return openHostWithLessons(t, file, full, nil)
}

func openHostWithLessons(t *testing.T, file string, full bool, loader *lessons.Loader) *restartHost {
	t.Helper()
	t.Setenv("MATHUA_GRADE4", "1")
	var d *concepts.DAG
	var planner *planning.Planner
	var err error
	reg := generator.NewRegistry()
	if full {
		d, planner = cachedGrade4Graph(t)
		arithmetic.Register(reg)
		fractions.Register(reg)
		geometry.Register(reg)
		prealgebra.Register(reg)
		statistics.Register(reg)
		reg.SetGrade4(true)
	} else {
		d, err = concepts.Build([]concepts.Concept{{ID: productID, Label: "Multiplication", Domain: "arith", GradingType: "numeric", MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60}}})
		reg.Register(productID, &fixedProduct{})
	}
	if err != nil {
		t.Fatal(err)
	}
	db, err := storage.NewSQLiteStore(file)
	if err != nil {
		t.Fatal(err)
	}
	s := New(engine.New(db, d, reg, loader, planner), db, auth.New(db))
	mux := http.NewServeMux()
	s.Register(mux)
	return &restartHost{db, s, mux}
}

type restartIdentity struct{ ID, Token string }

func (h *restartHost) profile(t *testing.T, full bool) restartIdentity {
	t.Helper()
	if full {
		token, id := addFullGraphZeroXPGuest(t, h.app, h.mux)
		if err := h.db.SetDiagnosticCompleted(id); err != nil {
			t.Fatal(err)
		}
		return restartIdentity{id, token}
	}
	tok, id := quizGuest(t, h.mux)
	seedQuizLearned(t, h.db, id, productID, string(mastery.StatusPracticing), 0.5)
	if err := h.db.AwardXP(id, engine.QuizGateXP, "test", "seed"); err != nil {
		t.Fatal(err)
	}
	seedTableFact(t, h.app, id)
	return restartIdentity{id, tok}
}

// Only the test executable can host this service. The browser kills the OS
// process while SQLite is open and starts the same application on its files.
func TestGrade4RestartHost(t *testing.T) {
	dir := os.Getenv("GRADE4_CHILD_DIR")
	if dir == "" || os.Getenv("MATHUA_GRADE4_BROWSER") != "1" {
		t.Skip("only a local child of the browser test")
	}
	if !filepath.IsAbs(dir) || filepath.Base(dir) != "quiz-restart" {
		t.Fatal("unexpected restart directory")
	}
	t.Setenv("JWT_SECRET", "")
	t.Setenv("JWT_SECRET_FILE", "")
	auth.SetSecretFile(filepath.Join(dir, ".jwt_secret"))
	routine := openRestartHost(t, filepath.Join(dir, "routine.db"), false)
	lesson := openRestartHost(t, filepath.Join(dir, "lesson.db"), true)
	defer routine.db.Close()
	defer lesson.db.Close()
	path := filepath.Join(dir, "guests.json")
	guests := map[string]restartIdentity{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		guests["routine"] = routine.profile(t, false)
		guests["alone"] = routine.profile(t, false)
		guests["lesson"] = lesson.profile(t, true)
		data, err = json.Marshal(guests)
		if err == nil {
			err = os.WriteFile(path, data, 0600)
		}
	}
	if err != nil || json.Unmarshal(data, &guests) != nil {
		t.Fatal("cannot open synthetic accounts", err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ready"), []byte(listener.Addr().String()), 0600); err != nil {
		t.Fatal(err)
	}
	if err := http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer "+guests["lesson"].Token {
			lesson.mux.ServeHTTP(w, r)
			return
		}
		routine.mux.ServeHTTP(w, r)
	})); err != nil {
		t.Fatal(err)
	}
}

func setupRestartBrowser(t *testing.T) func() {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "quiz-restart")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GRADE4_CHILD_EXE", exe)
	t.Setenv("GRADE4_CHILD_DIR", dir)
	return func() {
		guests := map[string]restartIdentity{}
		data, err := os.ReadFile(filepath.Join(dir, "guests.json"))
		if err != nil || json.Unmarshal(data, &guests) != nil {
			t.Fatal("missing restart cases", err)
		}
		routine := openRestartHost(t, filepath.Join(dir, "routine.db"), false)
		lesson := openRestartHost(t, filepath.Join(dir, "lesson.db"), true)
		defer routine.db.Close()
		defer lesson.db.Close()
		for name, g := range guests {
			db := routine.db
			if name == "lesson" {
				db = lesson.db
			}
			attempts, err := db.GetRecentAttemptsForConcept(g.ID, productID, 10)
			if err != nil {
				t.Fatal(err)
			}
			xp, _, err := db.GetXP(g.ID)
			if err != nil {
				t.Fatal(err)
			}
			completed, err := db.LastQuizCompletion(g.ID)
			if err != nil {
				t.Fatal(err)
			}
			_, _, pending, err := db.GetServerSession(storage.QuizBookmark, g.ID)
			if err != nil || pending {
				t.Fatalf("%s open quiz after completion %v", name, err)
			}
			switch name {
			case "routine":
				if len(attempts) != 0 || xp != engine.QuizGateXP || completed != nil {
					t.Fatalf("assisted answer scored: %d attempts %d XP %+v", len(attempts), xp, completed)
				}
			case "alone":
				if len(attempts) != 1 || !attempts[0].Correct || attempts[0].Answer != "150" || xp <= engine.QuizGateXP || completed == nil {
					t.Fatalf("duplicate or missing routine response: %d attempts %d XP %+v", len(attempts), xp, completed)
				}
			case "lesson":
				e := quiz.EvidenceForLantern(attempts)
				if len(attempts) != 2 || e[quiz.Calculation].Answer != "81" || e[quiz.Calculation].Correct || !e[quiz.Application].Correct || e[quiz.Reasoning].Question != "" || completed != nil {
					t.Fatalf("restart changed first evidence: %+v", e)
				}
				seen, err := lesson.app.lanternSeen(g.ID)
				if err != nil || len(seen) != 3 || seen[0].Correction != "92" || seen[1].Clue == nil || seen[1].Correction == "" {
					t.Fatalf("assisted evidence: %+v %v", seen, err)
				}
			}
			t.Logf("restart %s, %d product attempts, %d XP, routine completion %t", name, len(attempts), xp, completed != nil)
		}
	}
}
