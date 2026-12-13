package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestGrade4Scratch(t *testing.T) {
	for _, scope := range []string{"practice", "review"} {
		t.Run(scope, func(t *testing.T) {
			h, reboot := durableFixture(t, true)
			a, b := h.profile(t, true), h.profile(t, true)
			var item string
			var q map[string]any
			open := func(p restartIdentity) {
				seedLanternFacts(t, h.app, p.ID)
				seedTens(t, h.app, p.ID, "120")
				code, page, _ := openLanternMode(t, h.mux, p.Token, "wall")
				if code != 200 || page.Step != "wall23" {
					t.Fatal(code, page)
				}
			}
			if scope == "practice" {
				open(a)
				open(b)
				item = "wall23|0|6|23"
			} else {
				seedDelayedHistory(t, h.app, a.ID, 8*24*time.Hour, -time.Hour)
				q = quizPost(t, h.mux, "/api/reviews/session", "{}", a.Token)
				item = lanternString(lanternMapField(q, "question"), "attempt_id")
			}
			before := captureGrade4Storage(t, h.app, a.ID)
			other := captureGrade4Storage(t, h.app, b.ID)
			post := func(who restartIdentity, rev int, text *string, status int) string {
				t.Helper()
				req := map[string]any{"scope": scope, "item": item, "revision": rev}
				if text != nil {
					req["text"] = *text
				}
				body, _ := json.Marshal(req)
				return familyRequest(t, h, who, "POST", "/api/study/scratch", string(body), status)
			}
			words := "My private working\n120 + 18"
			if resp := post(a, 0, &words, 200); !strings.Contains(resp, "private working") {
				t.Fatal(resp)
			}
			h = reboot()
			post(restartIdentity{}, 0, nil, 401)
			blank := ""
			if scope == "practice" {
				if got := post(b, 0, nil, 200); strings.Contains(got, "private working") {
					t.Fatal("leaked", got)
				}
				_, page, _ := openLanternMode(t, h.mux, a.Token, "wall")
				if page.Scratch != nil || page.Draft != "" || page.Method != "" || page.First != "" {
					t.Fatal(page)
				}
			} else {
				post(b, 0, nil, 409)
			}
			if got := post(a, 0, nil, 200); !strings.Contains(got, "private working") || !strings.Contains(got, `"revision":1`) {
				t.Fatal(got)
			}
			// A repeated acknowledgement is harmless. A stale overwrite is refused.
			post(a, 0, &words, 200)
			post(a, 0, &blank, 409)
			over := strings.Repeat("x", 1001)
			post(a, 1, &over, 400)
			post(a, 1, &blank, 200)
			post(a, 2, &words, 200)
			note, err := h.app.familyRecord(a.ID, true)
			if err != nil || strings.Contains(fmt.Sprint(note), "private working") {
				t.Fatal(note, err)
			}
			assertGrade4StorageUnchanged(t, h.app, a.ID, before)
			if scope == "practice" {
				quizPost(t, h.mux, "/api/study/lantern", `{"step":"wall23","answer":"123"}`, a.Token)
				p, _ := h.app.productPage(a.ID)
				if p.Step != "wall23-meaning" || p.Scratch != nil {
					t.Fatal("scratch carried over", p)
				}
				assertGrade4StorageUnchanged(t, h.app, a.ID, before)
			} else {
				quizPost(t, h.mux, "/api/reviews/answer", reviewPostBody(q, "162"), a.Token)
				seen, err := h.app.lanternSeen(a.ID)
				if err != nil || len(seen) == 0 || seen[len(seen)-1].Scratch != nil {
					t.Fatal("scratch survived submitted review")
				}
			}
			post(a, 3, &words, 409)
			assertGrade4StorageUnchanged(t, h.app, b.ID, other)
		})
	}
}
