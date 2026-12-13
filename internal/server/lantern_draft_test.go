package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestGrade4TransferDraftEdges(t *testing.T) {
	setupIndependent := func(t *testing.T) (*Server, *http.ServeMux, string, string) {
		t.Helper()
		s, mux, token, id := fullGraphEligibleFixture(t)
		seedLanternFacts(t, s, id)
		seedTens(t, s, id, "120")
		openLanternRaw(t, mux, token, "1")
		postLanternRaw(t, mux, token, map[string]any{"step": "amber", "answer": "24"})
		postLanternRaw(t, mux, token, map[string]any{"step": "total", "answer": "144"})
		return s, mux, token, id
	}

	t.Run("clear_saved_method_via_draft_action", func(t *testing.T) {
		s, mux, token, id := setupIndependent(t)
		before := captureGrade4Storage(t, s, id)

		status, _ := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "six twenties plus six sixes",
		})
		if status != http.StatusOK {
			t.Fatalf("seed draft got %d want 200", status)
		}

		status, cleared := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "",
		})
		if status != http.StatusOK {
			t.Fatalf("clear draft got %d body=%v", status, cleared)
		}
		got := lanternMapField(cleared, "lantern")
		if lanternString(got, "method") != "" || lanternString(lanternMapField(lanternMapField(got, "items"), "independent26"), "method") != "" {
			t.Fatalf("draft clear kept method: %v", got)
		}
		_, reopened, _ := openLanternRaw(t, mux, token, "1")
		if lanternString(reopened, "method") != "" || lanternString(reopened, "draft") != "15" {
			t.Fatalf("reopen after draft clear mismatch: %v", reopened)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("clear_saved_method_on_answer_submit", func(t *testing.T) {
		s, mux, token, id := setupIndependent(t)
		before := captureGrade4Storage(t, s, id)

		postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "six twenties plus six sixes",
		})

		status, resp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": "156",
			"method": "",
		})
		if status != http.StatusOK || !lanternBool(resp, "correct") {
			t.Fatalf("submit 156 with cleared method got status=%d body=%v", status, resp)
		}
		done := lanternMapField(resp, "lantern")
		if lanternString(done, "method") != "" {
			t.Errorf("submit with empty method resurrected page.method=%q", lanternString(done, "method"))
		}
		indItem := lanternMapField(lanternMapField(done, "items"), "independent26")
		if lanternString(indItem, "method") != "" {
			t.Errorf("submit with empty method resurrected items.independent26.method=%q", lanternString(indItem, "method"))
		}
		saved, found := readLanternBookmarkRaw(t, s, id)
		if !found || lanternString(saved, "method") != "" {
			t.Errorf("bookmark kept cleared method: found=%v saved=%v", found, saved)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("clear_saved_draft_and_method_on_hint", func(t *testing.T) {
		s, mux, token, id := setupIndependent(t)
		before := captureGrade4Storage(t, s, id)

		postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "six twenties plus six sixes",
		})

		status, resp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "hint",
			"draft":  "",
			"method": "",
		})
		if status != http.StatusOK {
			t.Fatalf("hint with cleared fields got status=%d body=%v", status, resp)
		}
		got := lanternMapField(resp, "lantern")
		if lanternString(got, "draft") != "" {
			t.Errorf("hint with empty draft kept stale draft=%q", lanternString(got, "draft"))
		}
		if lanternString(got, "method") != "" {
			t.Errorf("hint with empty method kept stale method=%q", lanternString(got, "method"))
		}
		indItem := lanternMapField(lanternMapField(got, "items"), "independent26")
		if lanternString(indItem, "method") != "" {
			t.Errorf("hint with empty method kept stale items.independent26.method=%q", lanternString(indItem, "method"))
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("invalid_entry_keeps_prior_state_and_handles_overlength_count", func(t *testing.T) {
		s, mux, token, id := setupIndependent(t)
		before := captureGrade4Storage(t, s, id)

		postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "saved method",
		})

		status, body := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": "6*26",
			"method": "unsaved edit",
		})
		if status != http.StatusBadRequest || !lanternBool(body, "invalid_count") {
			t.Fatalf("malformed 6*26 got status=%d body=%v want 400 invalid_count=true", status, body)
		}
		saved, found := readLanternBookmarkRaw(t, s, id)
		if !found || lanternString(saved, "draft") != "15" || lanternString(saved, "method") != "saved method" || lanternString(saved, "first") != "" || lanternBool(saved, "assisted") {
			t.Fatalf("invalid_count mutated prior state: found=%v saved=%v", found, saved)
		}

		// A 65-digit count is rejected by validLanternCount and should return the same structured invalid_count payload.
		overlong := strings.Repeat("3", 65)
		statusLong, bodyLong := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": overlong,
		})
		if statusLong != http.StatusBadRequest || !lanternBool(bodyLong, "invalid_count") {
			t.Errorf("65-digit count got status=%d body=%v want 400 invalid_count=true", statusLong, bodyLong)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("late_draft_after_advancing_to_done_is_ignored", func(t *testing.T) {
		s, mux, token, id := setupIndependent(t)
		before := captureGrade4Storage(t, s, id)

		status, doneResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"answer": "156",
			"method": "final method",
		})
		if status != http.StatusOK || !lanternBool(doneResp, "correct") || lanternString(lanternMapField(doneResp, "lantern"), "step") != "done" {
			t.Fatalf("advance to done failed: status=%d body=%v", status, doneResp)
		}

		// Late draft from before advancing arrives after step is already done.
		statusLate, lateResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "stale pre-submit method",
		})
		if statusLate != http.StatusOK {
			t.Fatalf("late draft after done got status=%d body=%v", statusLate, lateResp)
		}
		got := lanternMapField(lateResp, "lantern")
		if lanternString(got, "step") != "done" || lanternString(got, "draft") != "" || lanternString(got, "method") != "final method" || lanternString(got, "first") != "156" {
			t.Fatalf("late draft after done mutated response: %v", got)
		}
		saved, found := readLanternBookmarkRaw(t, s, id)
		if !found || lanternString(saved, "step") != "done" || lanternString(saved, "draft") != "" || lanternString(saved, "method") != "final method" {
			t.Fatalf("late draft after done mutated bookmark: found=%v saved=%v", found, saved)
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})

	t.Run("late_draft_after_same_step_hint_or_miss_overwrites_without_revision", func(t *testing.T) {
		s, mux, token, id := setupIndependent(t)
		before := captureGrade4Storage(t, s, id)

		// Learner requests hint with newer draft and method (step stays "independent").
		status, hintResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "hint",
			"draft":  "150",
			"method": "newer method",
		})
		if status != http.StatusOK || !lanternBool(lanternMapField(hintResp, "lantern"), "hint_shown") {
			t.Fatalf("hint failed: status=%d body=%v", status, hintResp)
		}

		// An older in-flight draft from before the hint arrives for the same step.
		_, lateResp := postLanternRaw(t, mux, token, map[string]any{
			"step":   "independent",
			"action": "draft",
			"draft":  "15",
			"method": "older method",
		})
		got := lanternMapField(lateResp, "lantern")
		if lanternString(got, "draft") != "150" || lanternString(got, "method") != "newer method" {
			t.Errorf("same-step late draft overwrote newer state: got draft=%q method=%q (no client/server revision guard)", lanternString(got, "draft"), lanternString(got, "method"))
		}
		assertGrade4StorageUnchanged(t, s, id, before)
	})
}
