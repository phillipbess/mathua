package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4LessonPrivacyAndClue(t *testing.T) {
	for _, withDraft := range []bool{false, true} {
		t.Run(fmt.Sprint(withDraft), func(t *testing.T) {
			s, mux, tok, id := lessonFixture(t)
			peer, peerID := addFullGraphZeroXPGuest(t, s, mux)
			parent, parentID := quizGuest(t, mux)
			if err := s.repo.SetStudentRole(parentID, storage.RoleOwner); err != nil {
				t.Fatal(err)
			}
			read := func(token, who string, want int) []lanternDimensionNote {
				t.Helper()
				code, body := postJSONRaw(t, mux, "/api/admin/lantern/evidence", `{"student_id":`+quoteJSON(who)+`}`, token)
				if code != want {
					t.Fatalf("evidence: %d want %d %s", code, want, body)
				}
				if code != 200 {
					return nil
				}
				var res struct{ Dimensions []lanternDimensionNote }
				if err := json.Unmarshal([]byte(body), &res); err != nil || len(res.Dimensions) != 3 {
					t.Fatalf("bad record %s %v", body, err)
				}
				return res.Dimensions
			}
			read("", id, 401)
			read(peer, id, 403)
			read(tok, id, 403)
			before := captureGrade4Storage(t, s, id)
			res := openLessonCheck(t, mux, tok)
			for _, a := range []string{"4*23", "92.00000000001", "9 2", "1+91", "-1", strings.Repeat("1", 65)} {
				code, body := postJSONRaw(t, mux, "/api/quiz/answer", lessonRequest(t, res, a, ""), tok)
				if code != 400 || !strings.Contains(body, "invalid_count") {
					t.Fatalf("bad count %q %d %s", a, code, body)
				}
			}
			if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", lessonRequest(t, res, "92", ""), peer); code != 403 {
				t.Fatalf("profile leak %d", code)
			}
			if code, _ := postJSONRaw(t, mux, "/api/quiz/skip", `{"session_id":`+quoteJSON(lanternString(res, "session_id"))+`}`, tok); code == 200 {
				t.Fatal("skip changed lesson")
			}
			draft := ""
			if withDraft {
				draft = "9"
			}
			help := strings.Replace(lessonRequest(t, res, "clue", ""), `"answer":""`, `"answer":"`+draft+`"`, 1)
			helped := quizPost(t, mux, "/api/quiz/answer", help, tok)
			for _, r := range []map[string]any{helped, openLessonCheck(t, mux, tok)} {
				item := lanternMapField(r, "lesson")
				if item["phase"] != "practice" || lanternString(lanternMapField(item, "draft"), "answer") != draft || item["guidance"] == nil {
					t.Fatalf("lost help %v", item)
				}
			}
			result := answerLesson(t, mux, tok, helped, "92")
			if lanternInt(lanternMapField(result, "lesson"), "position") != 2 {
				t.Fatalf("failed to advance from clue %v", result)
			}
			assertGrade4StorageUnchanged(t, s, id, before)
			notes := read(parent, id, 200)
			if notes[0].Status != "unknown" || notes[0].First != "" || notes[0].Helped != 1 || notes[0].Attempts != 0 {
				t.Fatalf("assisted work became credit %+v", notes[0])
			}
			choice, counts := fiveRowsChoice(t, result)
			for _, req := range []string{
				lessonRequest(t, result, "130", ""),
				lessonRequest(t, result, "", "unknown", counts...),
				lessonRequest(t, result, "", choice, "100"),
				lessonRequest(t, result, "", choice, "5*20", "30"),
				lessonRequest(t, result, "", choice, "100", "30", "130"),
			} {
				code, body := postJSONRaw(t, mux, "/api/quiz/answer", req, tok)
				if code != 400 || !strings.Contains(body, "invalid_split") {
					t.Fatalf("invalid reasoning %d %s", code, body)
				}
			}
			assertGrade4StorageUnchanged(t, s, id, before)
			story := quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, result, "", choice, counts...), tok)
			wrong := answerLesson(t, mux, tok, story, "122")
			afterMiss := captureGrade4Storage(t, s, id)
			answerLesson(t, mux, tok, wrong, "154")
			assertGrade4StorageUnchanged(t, s, id, afterMiss)
			notes = read(parent, id, 200)
			if notes[1].Status != "demonstrated" || notes[1].Attempts != 1 || notes[2].Status != "missed" || notes[2].First != "122" || notes[2].Corrections != 1 {
				t.Fatalf("evidence %+v", notes)
			}
			for _, n := range read(parent, peerID, 200) {
				if n.Status != "unknown" || n.Attempts+n.Helped != 0 {
					t.Fatal("records crossed profiles")
				}
			}
			if err := s.repo.SetStudentRole(parentID, storage.RoleStudent); err != nil {
				t.Fatal(err)
			}
			read(parent, id, 403)
		})
	}

	t.Run("story_miss_coaching_only_after_verdict", func(t *testing.T) {
		for _, tc := range []struct {
			label   string
			miss    string
			wantSub string
			forbid  string
		}{
			{"ones_added_once", "142", "Each tray has 20 and 2 more. How many trays have those extra 2?", "154"},
			{"tens_only", "140", "140 counts 20 muffins on each of the 7 trays", "154"},
			{"unrelated_miss", "122", "There are 7 equal trays. Count the muffins in groups of 20 first", "154"},
		} {
			t.Run(tc.label, func(t *testing.T) {
				s, mux, tok, id := lessonFixture(t)
				parent, parentID := quizGuest(t, mux)
				if err := s.repo.SetStudentRole(parentID, storage.RoleOwner); err != nil {
					t.Fatal(err)
				}
				q := openLessonCheck(t, mux, tok)
				q = answerLesson(t, mux, tok, q, "92")
				choice, counts := fiveRowsChoice(t, q)
				story := quizPost(t, mux, "/api/quiz/answer", lessonRequest(t, q, "", choice, counts...), tok)
				if lanternMapField(story, "lesson")["guidance"] != nil {
					t.Fatalf("live story item leaked guidance before verdict: %v", story)
				}
				wrong := answerLesson(t, mux, tok, story, tc.miss)
				guide := lanternString(lanternMapField(wrong, "lesson"), "guidance")
				if !strings.Contains(guide, tc.wantSub) || strings.Contains(guide, tc.forbid) {
					t.Fatalf("%s: got guidance %q, want %q without %q", tc.label, guide, tc.wantSub, tc.forbid)
				}
				afterMiss := captureGrade4Storage(t, s, id)
				if !lanternBool(answerLesson(t, mux, tok, wrong, "154"), "done") {
					t.Fatal("story correction did not close")
				}
				assertGrade4StorageUnchanged(t, s, id, afterMiss)
				code, body := postJSONRaw(t, mux, "/api/admin/lantern/evidence", `{"student_id":`+quoteJSON(id)+`}`, parent)
				if code != 200 {
					t.Fatalf("evidence %d %s", code, body)
				}
				var res struct{ Dimensions []lanternDimensionNote }
				if err := json.Unmarshal([]byte(body), &res); err != nil || len(res.Dimensions) != 3 {
					t.Fatalf("bad evidence %s %v", body, err)
				}
				if res.Dimensions[2].Status != "missed" || res.Dimensions[2].First != tc.miss || res.Dimensions[2].Corrections != 1 {
					t.Fatalf("saved first miss altered: %+v", res.Dimensions[2])
				}
			})
		}

		booksForm := quiz.LanternForm{Dimension: quiz.Application, Rows: 7, Width: 23}
		if got := guideLanternFormWithMiss(booksForm, "143"); !strings.Contains(got, "Each shelf has 20 and 3 more. How many shelves have those extra 3?") || strings.Contains(got, "161") {
			t.Fatalf("books ones-once guidance unexpected: %q", got)
		}
		if got := guideLanternFormWithMiss(booksForm, "140"); !strings.Contains(got, "140 counts 20 books on each of the 7 shelves") || strings.Contains(got, "161") {
			t.Fatalf("books tens-only guidance unexpected: %q", got)
		}
	})
}

func TestGrade4LessonExposureAndReplay(t *testing.T) {
	s, mux, tok, id := lessonFixture(t)
	// A miss leaves calculation open but the same pair is no longer fresh.
	// An independent 92 would now skip the dimension entirely.
	seedProductFact(t, s, id, 23, 4, "91")
	res := openLessonCheck(t, mux, tok)
	if prompt := lanternMapField(res, "lesson")["prompt"]; prompt != "3 × 24 = ?" {
		t.Fatalf("exposure in reversed order %v", prompt)
	}
	payload := lessonRequest(t, res, "72", "")
	codes := make(chan int, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			code, _ := postJSONRaw(t, mux, "/api/quiz/answer", payload, tok)
			codes <- code
		}()
	}
	close(start)
	a, b := <-codes, <-codes
	if !(a == 200 && b == 409 || a == 409 && b == 200) {
		t.Fatalf("duplicate answer codes %d %d", a, b)
	}
	after := captureGrade4Storage(t, s, id)
	if len(after.attempts) != 2 || after.progress.Attempts != 1 || after.progress.Streak != 1 {
		t.Fatalf("unexpected results %+v", after)
	}
	if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", payload, tok); code != 409 {
		t.Fatalf("stale response %d", code)
	}
	assertGrade4StorageUnchanged(t, s, id, after)
}

type rejectedCheckStore struct {
	*storage.SQLiteStore
	reject     bool
	rejectNext bool
}

func (st *rejectedCheckStore) SaveQuizCheckpoint(id string, c storage.QuizCheckpoint) error {
	if st.rejectNext && c.Exposures != "" {
		return errors.New("simulated failed handoff to question two")
	}
	return st.SQLiteStore.SaveQuizCheckpoint(id, c)
}

func (st *rejectedCheckStore) CommitStudySubmission(in storage.StudySubmissionCommit) (storage.StudySubmissionOutcome, error) {
	if st.reject {
		return storage.StudySubmissionOutcome{}, errors.New("simulated failed write")
	}
	return st.SQLiteStore.CommitStudySubmission(in)
}

func TestGrade4LessonFailedCommit(t *testing.T) {
	t.Setenv("MATHUA_GRADE4", "1")
	db, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := &rejectedCheckStore{SQLiteStore: db, reject: true}
	dag, err := concepts.LoadDir("../../data/concepts")
	if err != nil {
		t.Fatal(err)
	}
	reg := generator.NewRegistry()
	arithmetic.Register(reg)
	s := New(engine.New(repo, dag, reg, nil, nil), repo, auth.New(repo))
	mux := http.NewServeMux()
	s.Register(mux)
	tok, id := addFullGraphZeroXPGuest(t, s, mux)
	if err := repo.SetDiagnosticCompleted(id); err != nil {
		t.Fatal(err)
	}
	res := openLessonCheck(t, mux, tok)
	before := captureGrade4Storage(t, s, id)
	req := lessonRequest(t, res, "92", "")
	if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", req, tok); code != 503 {
		t.Fatalf("failed commit %d", code)
	}
	assertGrade4StorageUnchanged(t, s, id, before)
	again := openLessonCheck(t, mux, tok)
	if lanternMapField(again, "lesson")["item_id"] != lanternMapField(res, "lesson")["item_id"] {
		t.Fatal("advanced on failed commit")
	}
	repo.reject = false
	repo.rejectNext = true
	if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", req, tok); code != 500 {
		t.Fatalf("failed next question %d", code)
	}
	after := captureGrade4Storage(t, s, id)
	if len(after.attempts) != 1 || after.progress.Attempts != 1 {
		t.Fatal("lost or duplicated retry")
	}
	if code, _ := postJSONRaw(t, mux, "/api/quiz/answer", req, tok); code != 503 {
		t.Fatalf("accepted stale item %d", code)
	}
	if code, _ := postJSONRaw(t, mux, "/api/quiz/session", lessonPurpose, tok); code != 503 {
		t.Fatalf("served stale item %d", code)
	}
	repo.rejectNext = false
	next := openLessonCheck(t, mux, tok)
	q := lanternMapField(next, "lesson")
	if q["position"] != float64(2) || q["item_id"] == lanternMapField(res, "lesson")["item_id"] || q["options"] == nil {
		t.Fatalf("wrong successor: %v", q)
	}
	assertGrade4StorageUnchanged(t, s, id, after)
}

func TestGrade4NoCalculationOnlyMastery(t *testing.T) {
	s, _, _, id := lessonFixture(t)
	for i := 0; i < 18; i++ {
		p := arithmetic.MultiplicationProblem(32+i, 4)
		result, err := s.eng.SubmitQuizAnswer(id, productID, p.Answer, p.Answer, 5, p.Question, nil)
		if err != nil {
			t.Fatal(err)
		}
		if result.NewStatus == mastery.StatusMastered {
			t.Fatal("calculation alone granted mastery")
		}
	}
	progress, err := s.repo.GetProgress(id, productID)
	if err != nil || progress.Status != string(mastery.StatusPracticing) {
		t.Fatalf("expected practicing %+v %v", progress, err)
	}
	if e := quiz.EvidenceForLantern(captureGrade4Storage(t, s, id).attempts); e.Complete() {
		t.Fatal("invented coverage")
	}
}
