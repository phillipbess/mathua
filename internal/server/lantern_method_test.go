package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/storage"
)

func TestGrade4Transfer7x24AlternativeMethod(t *testing.T) {
	const altMethod = "7 × 25 − 7 = 168"

	h, reboot := durableFixture(t, true)
	a, other, owner := h.profile(t, true), h.profile(t, true), h.profile(t, true)
	if err := h.db.SetStudentRole(owner.ID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}

	seedGroupsFact(t, h.app, a.ID)
	seedTableProduct(t, h.app, a.ID, 4, 7)
	seedProductFact(t, h.app, a.ID, 20, 7, "140")
	seedCombineSum(t, h.app, a.ID, 140, 28)

	before := captureGrade4Storage(t, h.app, a.ID)
	otherBefore := captureGrade4Storage(t, h.app, other.ID)

	readEvidence := func(studentID string) (string, map[string]any) {
		t.Helper()
		raw := familyRequest(t, h, owner, "POST", notePath, fmt.Sprintf(`{"student_id":%q}`, studentID), http.StatusOK)
		var doc map[string]any
		if err := json.Unmarshal([]byte(raw), &doc); err != nil {
			t.Fatalf("invalid evidence json: %v body=%s", err, raw)
		}
		return raw, doc
	}
	weeklyMethod := func(doc map[string]any) string {
		weekly, _ := doc["weekly"].(map[string]any)
		method, _ := weekly["method"].(string)
		return method
	}

	_, baselineEvidence := readEvidence(a.ID)
	if got := weeklyMethod(baselineEvidence); got != "" {
		t.Fatalf("expected empty baseline weekly method, got %q", got)
	}

	code, page, qCount := openLanternRaw(t, h.mux, a.Token, "1")
	if code != http.StatusOK || qCount != 0 {
		t.Fatalf("open 7x24 transfer got code=%d qCount=%d", code, qCount)
	}
	if lanternString(page, "step") != "transfer" || lanternInt(page, "rows") != 7 || lanternInt(page, "width") != 24 {
		t.Fatalf("expected transfer 7x24, got %v", page)
	}

	status, draftResp := postLanternRaw(t, h.mux, a.Token, map[string]any{
		"step":   "transfer",
		"action": "draft",
		"draft":  "16",
		"method": altMethod,
	})
	if status != http.StatusOK {
		t.Fatalf("save 7x24 draft got status=%d body=%v", status, draftResp)
	}
	draftPage := lanternMapField(draftResp, "lantern")
	if lanternString(draftPage, "step") != "transfer" || lanternString(draftPage, "draft") != "16" || lanternString(draftPage, "method") != altMethod {
		t.Fatalf("unexpected draft page: %v", draftPage)
	}

	// Unsubmitted draft method must stay absent from private weekly evidence.
	rawBeforeSubmit, evidenceBeforeSubmit := readEvidence(a.ID)
	if got := weeklyMethod(evidenceBeforeSubmit); got != "" || strings.Contains(rawBeforeSubmit, altMethod) {
		t.Fatalf("unsubmitted draft method leaked into weekly evidence: %s", rawBeforeSubmit)
	}
	if !reflect.DeepEqual(evidenceBeforeSubmit["dimensions"], baselineEvidence["dimensions"]) {
		t.Fatalf("dimensions changed after draft: before=%v after=%v", baselineEvidence["dimensions"], evidenceBeforeSubmit["dimensions"])
	}

	// Reopening after restart restores both the partial count and the alternative method.
	h = reboot()
	code, reopened, qCount := openLanternRaw(t, h.mux, a.Token, "1")
	if code != http.StatusOK || qCount != 0 {
		t.Fatalf("reopen 7x24 got code=%d qCount=%d", code, qCount)
	}
	if lanternString(reopened, "step") != "transfer" || lanternInt(reopened, "rows") != 7 || lanternInt(reopened, "width") != 24 || lanternString(reopened, "draft") != "16" || lanternString(reopened, "method") != altMethod {
		t.Fatalf("reopened 7x24 draft mismatch: %v", reopened)
	}
	rawAfterReopen, evidenceAfterReopen := readEvidence(a.ID)
	if got := weeklyMethod(evidenceAfterReopen); got != "" || strings.Contains(rawAfterReopen, altMethod) {
		t.Fatalf("unsubmitted draft method leaked after reopen: %s", rawAfterReopen)
	}

	// An invalid count leaves the saved method intact and still unsubmitted.
	status, invalidResp := postLanternRaw(t, h.mux, a.Token, map[string]any{
		"step":   "transfer",
		"answer": "7*24",
		"method": altMethod,
	})
	if status != http.StatusBadRequest || !lanternBool(invalidResp, "invalid_count") {
		t.Fatalf("invalid count got status=%d body=%v", status, invalidResp)
	}
	invalidPage := lanternMapField(invalidResp, "lantern")
	if lanternString(invalidPage, "step") != "transfer" || lanternString(invalidPage, "draft") != "16" || lanternString(invalidPage, "method") != altMethod {
		t.Fatalf("invalid count altered saved draft: %v", invalidPage)
	}
	rawAfterInvalid, evidenceAfterInvalid := readEvidence(a.ID)
	if got := weeklyMethod(evidenceAfterInvalid); got != "" || strings.Contains(rawAfterInvalid, altMethod) {
		t.Fatalf("method leaked into weekly evidence after invalid count: %s", rawAfterInvalid)
	}

	// Submitting 168 completes the unscored transfer and surfaces the exact method in weekly evidence.
	status, doneResp := postLanternRaw(t, h.mux, a.Token, map[string]any{
		"step":   "transfer",
		"answer": "168",
		"method": altMethod,
	})
	if status != http.StatusOK || !lanternBool(doneResp, "correct") {
		t.Fatalf("submit 168 got status=%d body=%v", status, doneResp)
	}
	donePage := lanternMapField(doneResp, "lantern")
	if lanternString(donePage, "step") != "transfer-done" || lanternString(donePage, "first") != "168" || lanternBool(donePage, "assisted") || lanternString(donePage, "method") != altMethod {
		t.Fatalf("transfer-done mismatch: %v", donePage)
	}

	h = reboot()
	_, evidenceAfterSubmit := readEvidence(a.ID)
	if got := weeklyMethod(evidenceAfterSubmit); got != altMethod {
		t.Fatalf("submitted weekly method got %q want %q", got, altMethod)
	}
	if !reflect.DeepEqual(evidenceAfterSubmit["dimensions"], baselineEvidence["dimensions"]) {
		t.Fatalf("earlier evidence dimensions changed: before=%v after=%v", baselineEvidence["dimensions"], evidenceAfterSubmit["dimensions"])
	}

	_, otherEvidence := readEvidence(other.ID)
	if got := weeklyMethod(otherEvidence); got != "" {
		t.Fatalf("method crossed to another profile: %q", got)
	}

	assertGrade4StorageUnchanged(t, h.app, a.ID, before)
	assertGrade4StorageUnchanged(t, h.app, other.ID, otherBefore)
}
