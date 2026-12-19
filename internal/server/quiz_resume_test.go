package server

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

func durableFixture(t *testing.T, full bool) (*restartHost, func() *restartHost) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "saved.db")
	current := openRestartHost(t, file, full)
	t.Cleanup(func() { current.db.Close() })
	return current, func() *restartHost {
		current.db.Close()
		current = openRestartHost(t, file, full)
		return current
	}
}

func draftJSON(t *testing.T, session map[string]any, d quiz.LanternDraft) string {
	t.Helper()
	step := session
	if session["lesson"] != nil {
		step = lanternMapField(session, "lesson")
	}
	data, err := json.Marshal(map[string]any{"session_id": session["session_id"], "work_id": step["work_id"], "draft": d})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGrade4ResumeProfilesAndDrafts(t *testing.T) {
	h, reboot := durableFixture(t, true)
	a, b := h.profile(t, true), h.profile(t, true)
	before := captureGrade4Storage(t, h.app, a.ID)
	first := openLessonCheck(t, h.mux, a.Token)
	other := openLessonCheck(t, h.mux, b.Token)
	q := lanternMapField(first, "lesson")
	work := q["work_id"].(string)
	if work == "" || work == lanternMapField(other, "lesson")["work_id"] {
		t.Fatal("work identity reused")
	}
	original := h.app.quizSessions[first["session_id"].(string)].QuestionStarted
	draft := draftJSON(t, first, quiz.LanternDraft{Answer: "0.", Scratch: "  4 rows\nthen add "})
	for _, tc := range []struct {
		token, request string
		want           int
	}{
		{"", draft, 401}, {b.Token, draft, 409}, {a.Token, draftJSON(t, first, quiz.LanternDraft{Scratch: strings.Repeat("a", 1001)}), 400},
		{a.Token, draftJSON(t, first, quiz.LanternDraft{Choice: "never-served"}), 400}, {a.Token, draft, 200},
	} {
		if status, _ := postJSONRaw(t, h.mux, "/api/quiz/draft", tc.request, tc.token); status != tc.want {
			t.Errorf("draft %d want %d", status, tc.want)
		}
	}
	h = reboot()
	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
	if !h.app.quizActive(a.ID) {
		t.Fatal("not advertised after restart")
	}
	seen := h.app.quizSessions[first["session_id"].(string)]
	if seen == nil || !seen.QuestionStarted.Equal(original) {
		t.Fatal("server clock reset")
	}
	studentB := openLessonCheck(t, h.mux, b.Token)
	if !reflect.DeepEqual(studentB, other) {
		t.Fatal("peer state changed")
	}
	restored := openLessonCheck(t, h.mux, a.Token)
	current := lanternMapField(restored, "lesson")
	saved := lanternMapField(current, "draft")
	if current["work_id"] != work || saved["answer"] != "0." || saved["scratch"] != "  4 rows\nthen add " || current["guidance"] != nil {
		t.Fatal("draft or phase lost")
	}
	clue := strings.TrimSuffix(lessonRequest(t, restored, "clue", ""), "}") + `,"work_id":` + quoteJSON(work) + `,"scratch":"last edit"}`
	helped := quizPost(t, h.mux, "/api/quiz/answer", clue, a.Token)
	h = reboot()
	if again := openLessonCheck(t, h.mux, a.Token); !reflect.DeepEqual(again, helped) {
		t.Fatal("help not preserved")
	}
	now := lanternMapField(helped, "lesson")
	if now["work_id"] == work || lanternMapField(now, "draft")["scratch"] != "last edit" {
		t.Fatal("bad work transition")
	}
	for path, body := range map[string]string{"/api/quiz/draft": draft, "/api/quiz/answer": clue} {
		if status, _ := postJSONRaw(t, h.mux, path, body, a.Token); status != 409 {
			t.Fatalf("stale post %s %d", path, status)
		}
	}
	split := answerLesson(t, h.mux, a.Token, helped, "92")
	choice, counts := fiveRowsChoice(t, split)
	partial := draftJSON(t, split, quiz.LanternDraft{Choice: choice, Counts: []string{counts[0], ""}, Scratch: "all rows"})
	quizPost(t, h.mux, "/api/quiz/draft", partial, a.Token)
	h = reboot()
	again := openLessonCheck(t, h.mux, a.Token)
	item := lanternMapField(again, "lesson")
	if !reflect.DeepEqual(item["options"], lanternMapField(split, "lesson")["options"]) || lanternMapField(item, "draft")["choice"] != choice {
		t.Fatal("choice order lost")
	}
	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
	if err := h.db.ResetProgress(a.ID); err != nil {
		t.Fatal(err)
	}
	h = reboot()
	for _, kind := range []string{storage.QuizExposures, storage.QuizBookmark} {
		if _, _, ok, err := h.db.GetServerSession(kind, a.ID); err != nil || ok {
			t.Fatalf("stale data %s %v", kind, err)
		}
	}
	if !reflect.DeepEqual(openLessonCheck(t, h.mux, b.Token), other) {
		t.Fatal("reset leaked across profiles")
	}
}

func TestGrade4ResumeRoutineExactlyOnce(t *testing.T) {
	h, reboot := durableFixture(t, false)
	profile := h.profile(t, false)
	id, tok := profile.ID, profile.Token
	session := quizPost(t, h.mux, "/api/quiz/session", "{}", tok)
	sid, work := session["session_id"].(string), session["work_id"].(string)
	d := draftJSON(t, session, quiz.LanternDraft{Answer: "15", Scratch: "my method"})
	quizPost(t, h.mux, "/api/quiz/draft", d, tok)
	before := captureGrade4Storage(t, h.app, id)
	h = reboot()
	raw := fmt.Sprintf(`{"session_id":%q,"work_id":%q,"concept_id":"arith.mult.double","question":%s,"answer":"150","elapsed":7}`, sid, work, quoteJSON(session["question"].(string)))
	code, _ := postJSONRaw(t, h.mux, "/api/quiz/answer", strings.Replace(raw, work, "stale", 1), tok)
	if code != 409 {
		t.Fatalf("stale %d", code)
	}
	assertGrade4StorageUnchanged(t, h.app, id, before)
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			code, _ := postJSONRaw(t, h.mux, "/api/quiz/answer", raw, tok)
			codes <- code
		}()
	}
	close(start)
	wg.Wait()
	close(codes)
	accepted := 0
	for code := range codes {
		if code == 200 {
			accepted++
		}
	}
	if accepted != 1 {
		t.Fatalf("accepted %d", accepted)
	}
	h = reboot()
	after := captureGrade4Storage(t, h.app, id)
	if after.progress.Attempts != before.progress.Attempts+1 || after.xp <= before.xp || len(after.attempts) != len(before.attempts)+1 {
		t.Fatalf("lost or doubled result %v", after)
	}
	posted, err := h.db.GetStudySubmission(id, "routine_quiz", work)
	if err != nil || posted == nil || posted.AttemptID == 0 {
		t.Fatalf("missing identity: %v %v", posted, err)
	}
	if err := h.db.AwardXP(id, 3, "test", "after"); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{"/api/quiz/session": fmt.Sprintf(`{"resume_session_id":%q}`, sid), "/api/quiz/answer": raw, "/api/quiz/draft": d} {
		code, _ := postJSONRaw(t, h.mux, path, body, tok)
		if code == 200 || path == "/api/quiz/session" && code != 410 {
			t.Fatalf("expired %s %d", path, code)
		}
	}
	if earned, err := storage.XPSinceLastQuiz(h.db, id); err != nil || earned != 3 {
		t.Fatalf("gate changed twice %d %v", earned, err)
	}
}

func TestGrade4ResumeMissAfterInterruptedCommit(t *testing.T) {
	h, reboot := durableFixture(t, true)
	g := h.profile(t, true)
	start := openLessonCheck(t, h.mux, g.Token)
	id := start["session_id"].(string)
	sess := h.app.quizSessions[id]
	p := sess.LastProblem
	// Simulate losing the server immediately after committing a grade.
	if _, err := h.app.eng.SubmitLanternCheck(g.ID, sess.Lantern.ItemID, p.Question, p.Answer, "81", 7); err != nil {
		t.Fatal(err)
	}
	postGrade := captureGrade4Storage(t, h.app, g.ID)
	for i := 0; i < 2; i++ {
		h = reboot()
		check := openLessonCheck(t, h.mux, g.Token)
		q := lanternMapField(check, "lesson")
		if q["phase"] != "practice" || q["position"] != float64(1) || check["session_id"] != id {
			t.Fatalf("lost correction %v", q)
		}
		assertGrade4StorageUnchanged(t, h.app, g.ID, postGrade)
		if i == 1 {
			answerLesson(t, h.mux, g.Token, check, "92")
		}
	}
	h = reboot()
	split := openLessonCheck(t, h.mux, g.Token)
	if lanternMapField(split, "lesson")["position"] != float64(2) {
		t.Fatal("wrong next item")
	}
	assertGrade4StorageUnchanged(t, h.app, g.ID, postGrade)
}

func TestGrade4ResumeCorrectAfterInterruptedCommit(t *testing.T) {
	h, reboot := durableFixture(t, true)
	g := h.profile(t, true)
	before := captureGrade4Storage(t, h.app, g.ID)
	start := openLessonCheck(t, h.mux, g.Token)
	id := start["session_id"].(string)
	sess := h.app.quizSessions[id]
	p := sess.LastProblem
	// Simulate losing the server immediately after committing a correct check.
	if _, err := h.app.eng.SubmitLanternCheck(g.ID, sess.Lantern.ItemID, p.Question, p.Answer, p.Answer, 7); err != nil {
		t.Fatal(err)
	}
	postGrade := captureGrade4Storage(t, h.app, g.ID)
	if before.progress != nil || len(before.attempts) != 0 || before.xp != 0 {
		t.Fatalf("unexpected pre-commit state: progress=%v attempts=%d xp=%d", before.progress, len(before.attempts), before.xp)
	}
	if postGrade.progress == nil || postGrade.progress.Attempts != 1 || len(postGrade.attempts) != 1 || postGrade.xp != 1 {
		t.Fatalf("unexpected initial commit state: progress=%+v attempts=%d xp=%d", postGrade.progress, len(postGrade.attempts), postGrade.xp)
	}
	h = reboot()
	grade4Home(t, h, g)
	assertGrade4StorageUnchanged(t, h.app, g.ID, postGrade)
	h = reboot()
	next := openLessonCheck(t, h.mux, g.Token)
	q := lanternMapField(next, "lesson")
	if next["session_id"] != id || q["position"] != float64(2) {
		t.Fatalf("expected resumed session %s at position 2, got session=%v lesson=%v", id, next["session_id"], q)
	}
	assertGrade4StorageUnchanged(t, h.app, g.ID, postGrade)
}

func TestGrade4ResumeDamagedAndLegacyBookmarks(t *testing.T) {
	h, reboot := durableFixture(t, false)
	profile := h.profile(t, false)
	id, tok := profile.ID, profile.Token
	// Previous builds had a practice bookmark and no durable quiz.
	if err := h.db.UpsertServerSession(lanternBookmark, id, `{"Step":"total"}`, ""); err != nil {
		t.Fatal(err)
	}
	original := quizPost(t, h.mux, "/api/quiz/session", "{}", tok)
	raw, _, ok, err := h.db.GetServerSession(storage.QuizBookmark, id)
	if err != nil || !ok {
		t.Fatal("missing quiz")
	}
	before := captureGrade4Storage(t, h.app, id)
	for _, bad := range []struct{ value, expires string }{
		{"{", ""}, {strings.Replace(raw, original["work_id"].(string), "damaged", 1), ""}, {raw, time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)},
	} {
		if err := h.db.UpsertServerSession(storage.QuizBookmark, id, bad.value, bad.expires); err != nil {
			t.Fatal(err)
		}
		h = reboot()
		if status, _ := postJSONRaw(t, h.mux, "/api/quiz/session", "{}", tok); status != 410 {
			t.Fatalf("invalid bookmark %d", status)
		}
		if saved, _, found, err := h.db.GetServerSession(storage.QuizBookmark+"-recovery", id); err != nil || !found || saved != bad.value {
			t.Fatal("recovery copy missing")
		}
		if _, _, found, err := h.db.GetServerSession(storage.QuizBookmark, id); err != nil || found {
			t.Fatal("learner trapped behind invalid save")
		}
		assertGrade4StorageUnchanged(t, h.app, id, before)
	}
	if value, _, _, err := h.db.GetServerSession(lanternBookmark, id); err != nil || value != `{"Step":"total"}` {
		t.Fatal("older save changed")
	}
	if xp, _, err := h.db.GetXP(id); err != nil || xp != engine.QuizGateXP {
		t.Fatal("phantom XP")
	}
}

func TestGrade4ResumeFinalCommitRollback(t *testing.T) {
	h, _ := durableFixture(t, false)
	g := h.profile(t, false)
	res := quizPost(t, h.mux, "/api/quiz/session", "{}", g.Token)
	sess := h.app.quizSessions[res["session_id"].(string)]
	before := captureGrade4Storage(t, h.app, g.ID)
	// An invalidation immediately before commit forces the very last
	// transactional operation to fail, after the attempt and XP inserts.
	if err := h.db.DeleteServerSession(storage.QuizBookmark, g.ID); err != nil {
		t.Fatal(err)
	}
	p := sess.LastProblem
	_, err := h.app.eng.SubmitRoutineQuizItem(g.ID, sess.ID, sess.WorkID, productID, p.Question, p.Answer, "150", p.Difficulty, 9, false, true)
	if err == nil {
		t.Fatal("accepted a run without its bookmark")
	}
	assertGrade4StorageUnchanged(t, h.app, g.ID, before)
	if c, err := h.db.LastQuizCompletion(g.ID); err != nil || c != nil {
		t.Fatal("phantom quiz completion")
	}
	if r, err := h.db.GetStudySubmission(g.ID, "routine_quiz", sess.WorkID); err != nil || r != nil {
		t.Fatal("stranded receipt")
	}
}
