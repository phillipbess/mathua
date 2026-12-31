package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

// vsyShiftHouseholdDaysStrict shifts all persisted timestamps in the disposable
// Virtual School Year SQLite database backward by d (including grade4_owner_diag
// event timestamps inside server_sessions while preserving original event IDs),
// clears the in-memory recommendation cache to model overnight expiry and fails
// loudly on any SQL or JSON error so clock drift can never occur silently.
func vsyShiftHouseholdDaysStrict(t *testing.T, h *restartHost, dbPath string, d time.Duration) {
	t.Helper()
	if d <= 0 {
		t.Fatalf("vsyShiftHouseholdDaysStrict requires positive duration, got %v", d)
	}
	rawDB, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("vsy open sqlite for strict shift: %v", err)
	}
	defer rawDB.Close()

	tx, err := rawDB.Begin()
	if err != nil {
		t.Fatalf("vsy begin sqlite strict shift tx: %v", err)
	}
	defer tx.Rollback()

	nanoDelta := d.Nanoseconds()

	parseTS := func(s string) (time.Time, error) {
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05"} {
			if parsed, perr := time.Parse(layout, s); perr == nil {
				return parsed, nil
			}
		}
		return time.Time{}, fmt.Errorf("unrecognized timestamp %q", s)
	}

	shiftTextCol := func(table, col string) {
		rows, qerr := tx.Query(fmt.Sprintf("SELECT rowid, %s FROM %s WHERE %s IS NOT NULL AND %s != ''", col, table, col, col))
		if qerr != nil {
			t.Fatalf("vsy shift query %s.%s: %v", table, col, qerr)
		}
		type upd struct {
			id  int64
			val string
		}
		var updates []upd
		for rows.Next() {
			var id int64
			var s string
			if serr := rows.Scan(&id, &s); serr != nil {
				rows.Close()
				t.Fatalf("vsy shift scan %s.%s: %v", table, col, serr)
			}
			parsed, perr := parseTS(s)
			if perr != nil {
				rows.Close()
				t.Fatalf("vsy shift parse %s.%s row %d: %v", table, col, id, perr)
			}
			updates = append(updates, upd{id: id, val: parsed.Add(-d).UTC().Format(time.RFC3339Nano)})
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			t.Fatalf("vsy shift rows %s.%s: %v", table, col, rerr)
		}
		rows.Close()
		if len(updates) == 0 {
			return
		}
		stmt, perr := tx.Prepare(fmt.Sprintf("UPDATE %s SET %s = ? WHERE rowid = ?", table, col))
		if perr != nil {
			t.Fatalf("vsy shift prepare %s.%s: %v", table, col, perr)
		}
		defer stmt.Close()
		for _, u := range updates {
			if _, eerr := stmt.Exec(u.val, u.id); eerr != nil {
				t.Fatalf("vsy shift update %s.%s row %d: %v", table, col, u.id, eerr)
			}
		}
	}

	txTables := [][2]string{
		{"attempts", "timestamp"},
		{"concept_progress", "last_attempted"},
		{"concept_progress", "last_reviewed"},
		{"concept_progress", "next_review_due"},
		{"concept_progress", "mastered_at"},
		{"concept_progress", "fsrs_last_review"},
		{"sessions", "started_at"},
		{"quiz_completions", "completed_at"},
		{"review_events", "due_before"},
		{"review_events", "due_after"},
	}
	for _, tc := range txTables {
		shiftTextCol(tc[0], tc[1])
	}
	if _, err := tx.Exec("UPDATE xp_events SET created_at = created_at - ?", nanoDelta); err != nil {
		t.Fatalf("vsy shift xp_events.created_at: %v", err)
	}
	if _, err := tx.Exec("UPDATE effort_signals SET created_at = created_at - ?", nanoDelta); err != nil {
		t.Fatalf("vsy shift effort_signals.created_at: %v", err)
	}
	if _, err := tx.Exec("UPDATE review_events SET reviewed_at = reviewed_at - ?, created_at = created_at - ?", nanoDelta, nanoDelta); err != nil {
		t.Fatalf("vsy shift review_events ints: %v", err)
	}
	if _, err := tx.Exec("UPDATE review_runs SET started_at = CASE WHEN started_at > 0 THEN started_at - ? ELSE started_at END, completed_at = CASE WHEN completed_at > 0 THEN completed_at - ? ELSE completed_at END, finalized_at = CASE WHEN finalized_at > 0 THEN finalized_at - ? ELSE finalized_at END", nanoDelta, nanoDelta, nanoDelta); err != nil {
		t.Fatalf("vsy shift review_runs ints: %v", err)
	}

	// Shift owner diagnostic event timestamps inside server_sessions while keeping
	// original EventIDs untouched so attempt/event chronology stays synchronized.
	rows, err := tx.Query("SELECT rowid, value FROM server_sessions WHERE kind = ?", grade4OwnerDiagKey)
	if err != nil {
		t.Fatalf("vsy shift query server_sessions: %v", err)
	}
	type sessUpd struct {
		id      int64
		payload string
	}
	var sessUpdates []sessUpd
	for rows.Next() {
		var id int64
		var raw string
		if serr := rows.Scan(&id, &raw); serr != nil {
			rows.Close()
			t.Fatalf("vsy shift scan server_sessions: %v", serr)
		}
		if strings.TrimSpace(raw) == "" {
			continue
		}
		var logData grade4OwnerDiagLog
		if uerr := json.Unmarshal([]byte(raw), &logData); uerr != nil {
			rows.Close()
			t.Fatalf("vsy shift unmarshal grade4_owner_diag row %d: %v", id, uerr)
		}
		for i := range logData.Events {
			ev := &logData.Events[i]
			if ev.Timestamp != "" {
				parsed, perr := parseTS(ev.Timestamp)
				if perr != nil {
					rows.Close()
					t.Fatalf("vsy shift parse grade4_owner_diag row %d event %d timestamp: %v", id, i, perr)
				}
				ev.Timestamp = parsed.Add(-d).UTC().Format(time.RFC3339)
			}
			if ev.BeforeDue != "" {
				parsed, perr := parseTS(ev.BeforeDue)
				if perr != nil {
					rows.Close()
					t.Fatalf("vsy shift parse grade4_owner_diag row %d event %d before_due: %v", id, i, perr)
				}
				ev.BeforeDue = parsed.Add(-d).UTC().Format(time.RFC3339)
			}
			if ev.AfterDue != "" {
				parsed, perr := parseTS(ev.AfterDue)
				if perr != nil {
					rows.Close()
					t.Fatalf("vsy shift parse grade4_owner_diag row %d event %d after_due: %v", id, i, perr)
				}
				ev.AfterDue = parsed.Add(-d).UTC().Format(time.RFC3339)
			}
		}
		encoded, merr := json.Marshal(logData)
		if merr != nil {
			rows.Close()
			t.Fatalf("vsy shift marshal grade4_owner_diag row %d: %v", id, merr)
		}
		sessUpdates = append(sessUpdates, sessUpd{id: id, payload: string(encoded)})
	}
	if rerr := rows.Err(); rerr != nil {
		rows.Close()
		t.Fatalf("vsy shift rows server_sessions: %v", rerr)
	}
	rows.Close()
	if len(sessUpdates) > 0 {
		stmt, perr := tx.Prepare("UPDATE server_sessions SET value = ? WHERE rowid = ?")
		if perr != nil {
			t.Fatalf("vsy shift prepare server_sessions: %v", perr)
		}
		for _, su := range sessUpdates {
			if _, eerr := stmt.Exec(su.payload, su.id); eerr != nil {
				_ = stmt.Close()
				t.Fatalf("vsy shift update server_sessions row %d: %v", su.id, eerr)
			}
		}
		if cerr := stmt.Close(); cerr != nil {
			t.Fatalf("vsy shift close server_sessions stmt: %v", cerr)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("vsy commit sqlite strict shift tx: %v", err)
	}

	// Expire in-memory /api/next recommendation cache across overnight/break boundary.
	if h != nil && h.app != nil {
		h.app.grade4LessonMu.Lock()
		h.app.grade4LastServedRec = nil
		h.app.grade4LessonMu.Unlock()
	}
}

type vsyLearnerProfile struct {
	Code                       string
	Alias                      string
	Stage                      string // "stage1_control" or "stage2_variation"
	Description                string
	HeldOutBlind               bool
	Weaknesses                 map[string]int  // concept -> scripted miss budget (0 = none; >=4 = persistent; 999 = never resolves)
	WeakTransferConcepts       map[string]int  // concept -> miss budget on word/reasoning/conceptual items only
	FragileRetentionMaxRelapse int             // max delayed-review relapses per concept after >= 10d gap
	BreakRelapseConcepts       map[string]bool // concepts that relapse once on first review after Winter Break (Day > 90)
	CarelessDay2               bool
	CarelessEveryNth           int
	SkipDayFn                  func(day int) bool // nil = 100% attendance
}

type vsyCheckpoint struct {
	Label                     string         `json:"label"`
	Day                       int            `json:"day"`
	CalendarDaysElapsed       int            `json:"calendar_days_elapsed"`
	AttendedDays              int            `json:"attended_days"`
	TotalAttempts             int            `json:"total_attempts"`
	LinkedAttempts            int            `json:"linked_attempts"`
	OutsideWindowAttempts     int            `json:"outside_retained_window_attempts"`
	UnknownProvenanceAttempts int            `json:"unknown_provenance_attempts"`
	EvictedEssential          int            `json:"evicted_essential_events"`
	EvictedLifecycle          int            `json:"evicted_lifecycle_events"`
	MasteredCount             int            `json:"mastered_count"`
	DemonstratedCount         int            `json:"demonstrated_count"`
	DelayedRetainedCount      int            `json:"delayed_retained_count"`
	NeedsCheckCount           int            `json:"needs_check_count"`
	NotReachedCount           int            `json:"not_reached_count"`
	OverdueReviews            int            `json:"overdue_reviews"`
	NextAction                string         `json:"next_action,omitempty"`
	EvidenceStates            map[string]int `json:"evidence_states,omitempty"`
	StrandDemonstrated        map[string]int `json:"strand_demonstrated,omitempty"`
}

type vsyLearnerReport struct {
	Code                            string          `json:"code"`
	Alias                           string          `json:"alias"`
	Stage                           string          `json:"stage"`
	Description                     string          `json:"description"`
	HeldOutBlind                    bool            `json:"held_out_blind,omitempty"`
	ScheduledDays                   int             `json:"scheduled_days"`
	AttendedDays                    int             `json:"attended_days"`
	IdleOrCompleteDays              int             `json:"idle_or_complete_days"`
	ShortDaysUnderBudget            int             `json:"short_days_under_budget"`
	BudgetOvershootDays             int             `json:"budget_overshoot_days"`
	MaxDailyPostPlacementItems      int             `json:"max_daily_post_placement_items"`
	PlacementProbes                 int             `json:"placement_probes"`
	TotalPostPlacementItems         int             `json:"total_post_placement_items"`
	StandardPracticeSubmissions     int             `json:"standard_practice_submissions"`
	QuizSubmissions                 int             `json:"quiz_submissions"`
	ReviewSubmissions               int             `json:"review_submissions"`
	LanternGuidedSteps              int             `json:"lantern_guided_steps"`
	ExpectedDurableAttempts         int             `json:"expected_durable_attempts"`
	UnreconciledAttemptDelta        int             `json:"unreconciled_attempt_delta"`
	GuidedPracticeItems             int             `json:"guided_practice_items"`
	IndependentItems                int             `json:"independent_items"`
	LessonsCompleted                int             `json:"lessons_completed"`
	QuizzesCompleted                int             `json:"quizzes_completed"`
	ReviewsCompleted                int             `json:"reviews_completed"`
	PostWinterBreakReviews          int             `json:"post_winter_break_reviews"`
	ReturnDay30Items                int             `json:"return_day_30_items"`
	ReturnDay30FirstTask            string          `json:"return_day_30_first_task,omitempty"`
	ReturnDay30DueBefore            int             `json:"return_day_30_due_before"`
	WeaknessMissesTriggered         map[string]int  `json:"weakness_misses_triggered,omitempty"`
	TransferMissesTriggered         map[string]int  `json:"transfer_misses_triggered,omitempty"`
	RelapsesTriggered               map[string]int  `json:"relapses_triggered,omitempty"`
	CarelessSlipsTriggered          int             `json:"careless_slips_triggered"`
	UnsupportedCount                int             `json:"unsupported_count"`
	UnsupportedSamples              []string        `json:"unsupported_samples,omitempty"`
	TransportErrors                 int             `json:"transport_errors"`
	Detours                         []string        `json:"detours,omitempty"`
	DuplicateAttemptRefCount        int             `json:"duplicate_attempt_ref_count"`
	FinalTotalAttempts              int             `json:"final_total_attempts"`
	FinalLinkedAttempts             int             `json:"final_linked_attempts"`
	FinalOutsideWindowAttempts      int             `json:"final_outside_retained_window_attempts"`
	FinalUnknownProvenanceAttempts  int             `json:"final_unknown_provenance_attempts"`
	FinalEvictedEssential           int             `json:"final_evicted_essential_events"`
	FinalEvictedLifecycle           int             `json:"final_evicted_lifecycle_events"`
	WeeklySnapshotUniqueAttemptRefs int             `json:"weekly_snapshot_linked_attempt_refs"`
	WeeklySnapshotMissedLinkedRefs  int             `json:"weekly_snapshot_missed_linked_refs"`
	WeeklySnapshotCoverageRatio     float64         `json:"weekly_snapshot_linked_coverage_ratio"`
	FinalStatusCounts               map[string]int  `json:"final_status_counts"`
	FinalJourneyStages              map[string]int  `json:"final_journey_stages"`
	FinalTransferCounts             map[string]int  `json:"final_transfer_counts"`
	FinalDelayedRetentionCounts     map[string]int  `json:"final_delayed_retention_counts"`
	FinalEfficiencyAudit            json.RawMessage `json:"final_efficiency_audit,omitempty"`
	Checkpoints                     []vsyCheckpoint `json:"checkpoints"`
	ExportBytesFinal                int             `json:"export_bytes_final"`
	RuntimeSeconds                  float64         `json:"runtime_seconds"`
	Anomalies                       []string        `json:"anomalies,omitempty"`
}

func vsyWrongAnswer(cid, q, correctAns string, careless bool) (string, bool) {
	if wrong, ok := vcStructuralMisconception(cid, q, correctAns, careless); ok {
		return wrong, true
	}
	ans := strings.TrimSpace(correctAns)
	switch strings.ToLower(ans) {
	case "<":
		return ">", true
	case ">":
		return "<", true
	case "=":
		return "<", true
	case "a":
		return "B", true
	case "b":
		return "A", true
	case "c":
		return "A", true
	case "d":
		return "A", true
	case "yes":
		return "no", true
	case "no":
		return "yes", true
	case "even":
		return "odd", true
	case "odd":
		return "even", true
	}
	if strings.Contains(ans, "/") {
		parts := strings.Split(ans, "/")
		if len(parts) == 2 {
			n, e1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			d, e2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if e1 == nil && e2 == nil && d > 1 {
				if n+1 != d {
					return fmt.Sprintf("%d/%d", n+1, d), true
				}
				return fmt.Sprintf("%d/%d", n, d+1), true
			}
		}
	}
	if n, err := strconv.Atoi(ans); err == nil {
		if cid == "geo.quad.area" && n >= 4 {
			return strconv.Itoa(n + 4), true
		}
		if n > 2 {
			return strconv.Itoa(n - 1), true
		}
		return strconv.Itoa(n + 1), true
	}
	return "", false
}

func vsyIsTransferOrConceptualPrompt(cid, q string) bool {
	low := strings.ToLower(q)
	if strings.Contains(low, "why") || strings.Contains(low, "explain") || strings.Contains(low, "which statement") || strings.Contains(low, "same whole") || strings.Contains(low, "same size") || strings.Contains(low, "how many more") || strings.Contains(low, "how many times") || strings.Contains(low, "altogether") || strings.Contains(low, "remain") || strings.Contains(low, "left") || strings.Contains(low, "budget") || strings.Contains(low, "packs") {
		return true
	}
	if cid == "arith.word.comparison" || cid == "arith.word.multi_step" {
		return true
	}
	return false
}

// vsyCalendarGapAfterDay defines the explicit school calendar:
//   - Mon–Thu: +1 calendar day
//   - Friday (day % 5 == 0): +3 calendar days (weekend)
//   - Fall break after Day 45: +5 extra calendar days (+8 total)
//   - Winter break after Day 90: +14 extra calendar days (+17 total)
//   - Spring break after Day 135: +7 extra calendar days (+10 total)
//   - Summer / post-year absence after Day 180: +30 calendar days before Day 181 return
func vsyCalendarGapAfterDay(day, scheduledDays int) int {
	if day == scheduledDays {
		return 30
	}
	gap := 1
	if day%5 == 0 {
		gap = 3
	}
	switch day {
	case 45:
		gap += 5
	case 90:
		gap += 14
	case 135:
		gap += 7
	}
	return gap
}

func runVSYProfile(t *testing.T, sp vsyLearnerProfile, scheduledDays int, include30DayReturn bool, outDir string) vsyLearnerReport {
	t.Helper()
	started := time.Now()
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "vsy_"+sp.Code+".db")
	h := openVCHost(t, dbPath)
	defer func() {
		if h != nil && h.db != nil {
			h.db.Close()
		}
	}()

	code, ownBody, ownRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/signup",
		`{"username":"vsyowner","email":"vsy-owner@local.test","password":"PreviewPass123!Aa","name":"Parent"}`)
	if code != 200 {
		t.Fatalf("%s owner signup failed (%d): %s", sp.Code, code, ownRaw)
	}
	ownerID, _ := ownBody["student_id"].(string)
	ownerTok, _ := ownBody["token"].(string)
	if err := h.db.SetStudentRole(ownerID, storage.RoleOwner); err != nil {
		t.Fatal(err)
	}
	code, gBody, gRaw := vcHTTP(t, h.mux, "", http.MethodPost, "/api/auth/guest", fmt.Sprintf(`{"name":%q}`, sp.Alias))
	if code != 200 {
		t.Fatalf("%s guest signup failed (%d): %s", sp.Code, code, gRaw)
	}
	st := restartIdentity{
		ID:    gBody["student_id"].(string),
		Token: gBody["token"].(string),
	}

	reviewedSet := map[string]bool{productConcept: true}
	for _, topic := range grade4ReviewedTopicOrder {
		reviewedSet[topic.id] = true
	}

	diagGoals := []string{"arith.mult.double", "arith.sub.zeros", "arith.round.thousands", "frac.ops.compare"}
	diagGoalsJSON, _ := json.Marshal(map[string]any{"concept_ids": diagGoals})

	drainEffects := func() {
		for round := 0; round < 5; round++ {
			if err := h.app.eng.ProcessStudyEffects("", 200); err != nil {
				t.Fatalf("%s ProcessStudyEffects: %v", sp.Code, err)
			}
		}
	}

	report := vsyLearnerReport{
		Code:                        sp.Code,
		Alias:                       sp.Alias,
		Stage:                       sp.Stage,
		Description:                 sp.Description,
		HeldOutBlind:                sp.HeldOutBlind,
		ScheduledDays:               scheduledDays,
		WeaknessMissesTriggered:     map[string]int{},
		TransferMissesTriggered:     map[string]int{},
		RelapsesTriggered:           map[string]int{},
		FinalStatusCounts:           map[string]int{},
		FinalJourneyStages:          map[string]int{},
		FinalTransferCounts:         map[string]int{},
		FinalDelayedRetentionCounts: map[string]int{},
	}

	missCounts := map[string]int{}
	transferMissCounts := map[string]int{}
	relapseCounts := map[string]int{}
	breakRelapseUsed := map[string]bool{}
	lastAttemptCalDay := map[string]int{}
	seenExclude := map[string][]string{}
	detours := map[string]bool{}
	carelessUsed := false
	lastCarelessAt := 0
	lastCarelessCID := ""
	calDay := 0

	// Deduplicated archive across weekly exports to track complete year coverage.
	weeklyLinkedAttemptRefs := map[string]bool{}

	exportAndCapture := func(label string, day int, saveFullPath string) *exportPayloadEnvelope {
		c, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
			fmt.Sprintf(`{"student_id":%q,"action":"export"}`, st.ID))
		if c != 200 {
			report.TransportErrors++
			report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d export HTTP %d", day, c))
			return nil
		}
		if saveFullPath != "" {
			if mkErr := os.MkdirAll(filepath.Dir(saveFullPath), 0o755); mkErr == nil {
				_ = os.WriteFile(saveFullPath, []byte(raw), 0o600)
			}
		}
		var env exportPayloadEnvelope
		if err := json.Unmarshal([]byte(raw), &env); err != nil {
			t.Fatalf("%s day %d unmarshal export: %v", sp.Code, day, err)
		}
		report.ExportBytesFinal = len(raw)
		if env.Diagnostics != nil {
			for _, a := range env.Diagnostics.Attempts {
				if a.AttemptRef != "" && a.Provenance == "recorded" && a.EventID != "" {
					weeklyLinkedAttemptRefs[a.AttemptRef] = true
				}
			}
		}
		cp := vsyCheckpoint{
			Label:               label,
			Day:                 day,
			CalendarDaysElapsed: calDay,
			AttendedDays:        report.AttendedDays,
			StrandDemonstrated:  map[string]int{},
		}
		if env.Diagnostics != nil {
			cp.TotalAttempts = env.Diagnostics.TotalAttempts
			cp.LinkedAttempts = env.Diagnostics.LinkedAttempts
			cp.OutsideWindowAttempts = env.Diagnostics.OutsideRetainedWindowAttempts
			cp.UnknownProvenanceAttempts = env.Diagnostics.UnknownProvenanceAttempts
			cp.EvictedEssential = env.Diagnostics.Meta.EvictedEvents
			cp.EvictedLifecycle = env.Diagnostics.Meta.EvictedLifecycleEvents
			for _, p := range env.Diagnostics.Progress {
				if p.Status == "MASTERED" {
					cp.MasteredCount++
				}
				if p.NextReviewDue != "" {
					if dueTS, derr := time.Parse(time.RFC3339, p.NextReviewDue); derr == nil && !dueTS.After(time.Now().UTC()) {
						cp.OverdueReviews++
					}
				}
			}
		}
		if env.Summary != nil {
			cp.DemonstratedCount = env.Summary.Coverage.Demonstrated
			cp.DelayedRetainedCount = env.Summary.Coverage.DelayedRetained
			cp.NeedsCheckCount = env.Summary.Coverage.NeedsCheck
			cp.NotReachedCount = env.Summary.Coverage.NotReached
			if env.Summary.EfficiencyAudit.EvidenceStateBreakdown != nil {
				cp.EvidenceStates = map[string]int{}
				for k, v := range env.Summary.EfficiencyAudit.EvidenceStateBreakdown {
					cp.EvidenceStates[k] = v
				}
			}
		}
		for _, stSum := range env.Strands {
			cp.StrandDemonstrated[stSum.Strand] = stSum.Demonstrated + stSum.Retained
		}
		if env.Weekly != nil {
			cp.NextAction = env.Weekly.Next
		}
		report.Checkpoints = append(report.Checkpoints, cp)
		return &env
	}

	shouldTriggerWrong := func(day int, source, cid, q, correctAns string) (string, bool) {
		if sp.CarelessDay2 && day == 2 && !carelessUsed {
			if wrong, ok := vsyWrongAnswer(cid, q, correctAns, true); ok {
				carelessUsed = true
				report.CarelessSlipsTriggered++
				return wrong, true
			}
		}
		if sp.CarelessEveryNth > 0 && day >= 2 && report.TotalPostPlacementItems-lastCarelessAt >= sp.CarelessEveryNth && cid != lastCarelessCID {
			if wrong, ok := vsyWrongAnswer(cid, q, correctAns, true); ok {
				lastCarelessCID = cid
				lastCarelessAt = report.TotalPostPlacementItems
				report.CarelessSlipsTriggered++
				return wrong, true
			}
		}
		// Post-Winter-Break relapse (Day > 90) on scripted relapse concept during review.
		if source == "review" && day > 90 && sp.BreakRelapseConcepts[cid] && !breakRelapseUsed[cid] {
			if wrong, ok := vsyWrongAnswer(cid, q, correctAns, false); ok {
				breakRelapseUsed[cid] = true
				relapseCounts[cid]++
				report.RelapsesTriggered[cid]++
				return wrong, true
			}
		}
		// Fragile retention: relapse on delayed review when gap >= 10 calendar days.
		if source == "review" && sp.FragileRetentionMaxRelapse > 0 && relapseCounts[cid] < sp.FragileRetentionMaxRelapse {
			if prevCal, seen := lastAttemptCalDay[cid]; seen && calDay-prevCal >= 10 {
				if wrong, ok := vsyWrongAnswer(cid, q, correctAns, false); ok {
					relapseCounts[cid]++
					report.RelapsesTriggered[cid]++
					return wrong, true
				}
			}
		}
		// Procedural success with weak transfer: miss conceptual/word prompts up to budget.
		if budget := sp.WeakTransferConcepts[cid]; budget > 0 && transferMissCounts[cid] < budget && vsyIsTransferOrConceptualPrompt(cid, q) {
			if wrong, ok := vsyWrongAnswer(cid, q, correctAns, false); ok {
				transferMissCounts[cid]++
				report.TransferMissesTriggered[cid]++
				return wrong, true
			}
		}
		// Core/persistent weakness budget.
		if budget := sp.Weaknesses[cid]; budget > 0 && missCounts[cid] < budget {
			if wrong, ok := vsyWrongAnswer(cid, q, correctAns, false); ok {
				missCounts[cid]++
				report.WeaknessMissesTriggered[cid]++
				return wrong, true
			}
		}
		return "", false
	}

	const dailyItemBudget = 18
	const maxTasksPerDay = 12
	totalLoopDays := scheduledDays
	if include30DayReturn {
		totalLoopDays = scheduledDays + 1
	}

	baselineCaptured := false
	for day := 1; day <= totalLoopDays; day++ {
		isReturnDay := include30DayReturn && day == scheduledDays+1
		if !isReturnDay && sp.SkipDayFn != nil && sp.SkipDayFn(day) {
			gap := vsyCalendarGapAfterDay(day, scheduledDays)
			vsyShiftHouseholdDaysStrict(t, h, dbPath, time.Duration(gap)*24*time.Hour)
			calDay += gap
			continue
		}

		if !isReturnDay {
			report.AttendedDays++
		} else {
			// Measure due reviews before running Day 181 natural return.
			if dc, dBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/reviews/due", ""); dc == 200 {
				if cnt, ok := dBody["count"].(float64); ok {
					report.ReturnDay30DueBefore = int(cnt)
				}
			}
		}

		dayPostItems := 0
		dayHadWork := false
		for taskNum := 1; taskNum <= maxTasksPerDay; taskNum++ {
			if dayPostItems >= dailyItemBudget {
				break
			}
			c, nextBody, nextRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/next", "")
			if c != 200 {
				report.TransportErrors++
				report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d /api/next HTTP %d: %s", day, c, nextRaw))
				break
			}
			primary, _ := nextBody["primary"].(map[string]any)
			family, _ := nextBody["family"].(map[string]any)
			if primary == nil {
				break
			}
			nextID, _ := primary["id"].(string)
			nextKind, _ := primary["kind"].(string)
			nextCID, _ := primary["conceptId"].(string)
			nextReason, _ := primary["reason"].(string)
			famResume, _ := family["resume"].(string)
			famHref, _ := family["href"].(string)
			famWaiting, _ := family["waiting"].(bool)

			if isReturnDay && report.ReturnDay30FirstTask == "" {
				report.ReturnDay30FirstTask = fmt.Sprintf("%s:%s(%s)", nextKind, nextCID, nextReason)
			}
			if nextCID != "" && !reviewedSet[nextCID] {
				detours[fmt.Sprintf("Day %d: %s (%s, %s)", day, nextCID, nextKind, nextReason)] = true
			}

			// 1. Placement diagnostic.
			if nextID == "diagnostic" || famResume == "placement" {
				dayHadWork = true
				c, dStart, dRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/diagnostic", string(diagGoalsJSON))
				if c != 200 {
					report.TransportErrors++
					report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d diagnostic start HTTP %d: %s", day, c, dRaw))
					break
				}
				dsid, _ := dStart["session_id"].(string)
				cid, _ := dStart["concept_id"].(string)
				question, _ := dStart["question"].(string)
				workID, _ := dStart["work_id"].(string)
				for probe := 0; probe < 50 && cid != ""; probe++ {
					ans, ok := vc2x2PureSolve(cid, question)
					if !ok {
						report.UnsupportedCount++
						if len(report.UnsupportedSamples) < 12 {
							report.UnsupportedSamples = append(report.UnsupportedSamples, fmt.Sprintf("day %d diag %s: %s", day, cid, question))
						}
						break
					}
					wantMiss := false
					if sp.Weaknesses[cid] > 0 || (cid == "arith.sub.zeros" && sp.Weaknesses["arith.sub.borrow"] > 0) {
						if wrong, trig := vsyWrongAnswer(cid, question, ans, false); trig {
							ans = wrong
							wantMiss = true
							missCounts[cid]++
							report.WeaknessMissesTriggered[cid]++
						}
					} else if sp.WeakTransferConcepts[cid] > 0 && vsyIsTransferOrConceptualPrompt(cid, question) {
						if wrong, trig := vsyWrongAnswer(cid, question, ans, false); trig {
							ans = wrong
							wantMiss = true
							transferMissCounts[cid]++
							report.TransferMissesTriggered[cid]++
						}
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": dsid, "concept_id": cid, "work_id": workID,
						"answer": ans, "elapsed": 4.0,
					})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/diagnostic/answer", string(payload))
					if c != 200 {
						report.TransportErrors++
						report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d diag answer HTTP %d", day, c))
						break
					}
					report.PlacementProbes++
					lastAttemptCalDay[cid] = calDay
					correct, _ := resp["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s placement grading mismatch on %s (%q): ans=%s resp=%s", sp.Code, cid, question, ans, raw)
					}
					if done, _ := resp["done"].(bool); done {
						break
					}
					cid, _ = resp["concept_id"].(string)
					question, _ = resp["question"].(string)
					workID, _ = resp["work_id"].(string)
				}
				c, _, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/goal/plan", fmt.Sprintf(`{"session_id":%q}`, dsid))
				if c != 200 {
					t.Fatalf("%s goal plan failed (%d): %s", sp.Code, c, raw)
				}
				drainEffects()
				if !baselineCaptured {
					baselineCaptured = true
					exportAndCapture("post_placement", day, "")
				}
				continue
			}

			// 2. Review session.
			if famResume == "review" || (famResume == "" && nextKind == "review") {
				if famWaiting {
					break
				}
				c, rStart, rRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/reviews/session", `{}`)
				if c != 200 {
					report.TransportErrors++
					report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d review start HTTP %d: %s", day, c, rRaw))
					break
				}
				rsid, _ := rStart["session_id"].(string)
				qObj, _ := rStart["question"].(map[string]any)
				if qObj == nil {
					break
				}
				dayHadWork = true
				doneAny := false
				stoppedUnsup := false
				for item := 0; item < 6 && qObj != nil; item++ {
					rcid, _ := qObj["concept_id"].(string)
					rq, _ := qObj["question"].(string)
					attID, _ := qObj["attempt_id"].(string)
					ans, ok := vc2x2PureSolve(rcid, rq)
					if !ok {
						report.UnsupportedCount++
						if len(report.UnsupportedSamples) < 12 {
							report.UnsupportedSamples = append(report.UnsupportedSamples, fmt.Sprintf("day %d review %s: %s", day, rcid, rq))
						}
						stoppedUnsup = true
						break
					}
					wantMiss := false
					if wrong, trig := shouldTriggerWrong(day, "review", rcid, rq, ans); trig {
						ans = wrong
						wantMiss = true
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": rsid, "attempt_id": attID, "answer": ans, "elapsed": 5.0,
					})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/reviews/answer", string(payload))
					if c != 200 {
						report.TransportErrors++
						break
					}
					dayPostItems++
					report.TotalPostPlacementItems++
					report.ReviewSubmissions++
					report.IndependentItems++
					lastAttemptCalDay[rcid] = calDay
					resObj, _ := resp["result"].(map[string]any)
					correct, _ := resObj["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s day %d review grading mismatch on %s (%q): ans=%s resp=%s", sp.Code, day, rcid, rq, ans, raw)
					}
					if done, _ := resp["done"].(bool); done {
						doneAny = true
						break
					}
					qObj, _ = resp["next_question"].(map[string]any)
				}
				drainEffects()
				if doneAny {
					report.ReviewsCompleted++
					if day > 90 && !isReturnDay {
						report.PostWinterBreakReviews++
					}
				}
				if stoppedUnsup {
					break
				}
				continue
			}

			// 3. Mastery check / Quiz session (including Lantern lesson check).
			if famResume == "quiz" || famResume == "lesson" || famResume == "followup" || nextKind == "mastery_check" {
				body := `{}`
				isLanternQuiz := famResume == "lesson" || famResume == "followup" || strings.Contains(famHref, "lesson=lantern") || strings.Contains(famHref, "mode=lantern")
				if isLanternQuiz {
					body = `{"purpose":"lantern"}`
				}
				c, qStart, qRaw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", body)
				if c != 200 {
					if c == 409 || c == 422 {
						break
					}
					report.TransportErrors++
					report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d quiz start HTTP %d: %s", day, c, qRaw))
					break
				}
				dayHadWork = true
				qsid, _ := qStart["session_id"].(string)
				cid, _ := qStart["concept_id"].(string)
				question, _ := qStart["question"].(string)
				workID, _ := qStart["work_id"].(string)
				quizDone := false
				stoppedUnsup := false
				for item := 0; item < 12; item++ {
					if lessonObj, ok := qStart["lesson"].(map[string]any); ok && lessonObj != nil {
						itemID, _ := lessonObj["item_id"].(string)
						prompt, _ := lessonObj["prompt"].(string)
						rowsF, _ := lessonObj["rows"].(float64)
						widthF, _ := lessonObj["width"].(float64)
						ans, choice, counts, solved := vc2x2SolveLanternLessonQuizItem(lessonObj, prompt, int(rowsF), int(widthF))
						if !solved {
							report.UnsupportedCount++
							if len(report.UnsupportedSamples) < 12 {
								report.UnsupportedSamples = append(report.UnsupportedSamples, fmt.Sprintf("day %d lantern-quiz %s: %s", day, itemID, prompt))
							}
							stoppedUnsup = true
							break
						}
						payload, _ := json.Marshal(map[string]any{
							"session_id": qsid, "concept_id": productConcept, "item_id": itemID,
							"question": prompt, "answer": ans, "choice": choice, "counts": counts, "elapsed": 6.0,
						})
						c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
						if c != 200 {
							report.TransportErrors++
							break
						}
						dayPostItems++
						report.TotalPostPlacementItems++
						report.QuizSubmissions++
						report.IndependentItems++
						lastAttemptCalDay[productConcept] = calDay
						correct, _ := resp["correct"].(bool)
						if !correct {
							t.Fatalf("%s day %d lantern quiz mismatch (%s): resp=%s", sp.Code, day, prompt, raw)
						}
						if done, _ := resp["done"].(bool); done {
							quizDone = true
							break
						}
						qStart = resp
						continue
					}
					if cid == "" {
						break
					}
					ans, ok := vc2x2PureSolve(cid, question)
					if !ok {
						report.UnsupportedCount++
						if len(report.UnsupportedSamples) < 12 {
							report.UnsupportedSamples = append(report.UnsupportedSamples, fmt.Sprintf("day %d quiz %s: %s", day, cid, question))
						}
						stoppedUnsup = true
						break
					}
					wantMiss := false
					if wrong, trig := shouldTriggerWrong(day, "quiz", cid, question, ans); trig {
						ans = wrong
						wantMiss = true
					}
					payload, _ := json.Marshal(map[string]any{
						"session_id": qsid, "concept_id": cid, "work_id": workID,
						"answer": ans, "elapsed": 5.0,
					})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
					if c != 200 {
						report.TransportErrors++
						break
					}
					dayPostItems++
					report.TotalPostPlacementItems++
					report.QuizSubmissions++
					report.IndependentItems++
					lastAttemptCalDay[cid] = calDay
					correct, _ := resp["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s day %d quiz grading mismatch on %s (%q): ans=%s resp=%s", sp.Code, day, cid, question, ans, raw)
					}
					if done, _ := resp["done"].(bool); done {
						quizDone = true
						break
					}
					qStart = resp
					cid, _ = resp["concept_id"].(string)
					question, _ = resp["question"].(string)
					workID, _ = resp["work_id"].(string)
				}
				drainEffects()
				if quizDone {
					report.QuizzesCompleted++
				}
				if stoppedUnsup {
					break
				}
				continue
			}

			// 4. Lantern Observatory practice.
			if (nextKind == "learn" || nextKind == "practice") && nextCID == productConcept {
				dayHadWork = true
				lanternDone := false
				lanternAssessmentHref := ""
				stoppedUnsup := false
				for lTurn := 0; lTurn < 12; lTurn++ {
					c, lBody, lRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/"+productConcept+"/practice?lantern=1", "")
					if c != 200 {
						report.TransportErrors++
						report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d lantern fetch HTTP %d: %s", day, c, lRaw))
						break
					}
					lantern, _ := lBody["lantern"].(map[string]any)
					if lantern == nil {
						break
					}
					lStep, _ := lantern["step"].(string)
					rowsF, _ := lantern["rows"].(float64)
					widthF, _ := lantern["width"].(float64)
					revF, _ := lantern["revision"].(float64)
					promptStr, _ := lantern["prompt"].(string)
					if href, _ := lantern["assessment_href"].(string); href != "" {
						lanternAssessmentHref = href
					}
					if lStep == "" || lStep == "done" || lStep == "wall23-done" || lStep == "context-done" || lStep == "transfer-done" || lStep == "stretch-done" || lStep == "pause" {
						lanternDone = true
						break
					}
					ans, ok := vcNativeSolveLanternStep(lStep, promptStr, int(rowsF), int(widthF))
					if !ok {
						report.UnsupportedCount++
						if len(report.UnsupportedSamples) < 12 {
							report.UnsupportedSamples = append(report.UnsupportedSamples, fmt.Sprintf("day %d lantern step %s: %s", day, lStep, promptStr))
						}
						stoppedUnsup = true
						break
					}
					wantMiss := false
					if ans != "continue" && sp.Weaknesses[productConcept] > 0 && day == 1 && missCounts[productConcept] == 0 {
						if lStep == "fact6" || lStep == "total" || lStep == "independent" {
							missCounts[productConcept]++
							report.WeaknessMissesTriggered[productConcept]++
							wantMiss = true
							ans = "12"
							if ans == strconv.Itoa(int(rowsF)*int(widthF)) {
								ans = "10"
							}
						}
					}
					payload, _ := json.Marshal(map[string]any{"step": lStep, "revision": uint64(revF), "answer": ans})
					c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/lantern", string(payload))
					if c != 200 {
						report.TransportErrors++
						report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d lantern submit HTTP %d: %s", day, c, raw))
						break
					}
					dayPostItems++
					report.TotalPostPlacementItems++
					report.LanternGuidedSteps++
					report.GuidedPracticeItems++
					lastAttemptCalDay[productConcept] = calDay
					correct, _ := resp["correct"].(bool)
					if !wantMiss && !correct {
						t.Fatalf("%s day %d lantern practice mismatch (%s): ans=%s resp=%s", sp.Code, day, promptStr, ans, raw)
					}
				}
				if lanternDone {
					report.LessonsCompleted++
					if strings.Contains(lanternAssessmentHref, "lesson=lantern") {
						c, qStart, _ := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/session", `{"purpose":"lantern"}`)
						if c == 200 {
							qsid, _ := qStart["session_id"].(string)
							lQuizDone := false
							for item := 0; item < 12; item++ {
								lessonObj, ok := qStart["lesson"].(map[string]any)
								if !ok || lessonObj == nil {
									break
								}
								itemID, _ := lessonObj["item_id"].(string)
								prompt, _ := lessonObj["prompt"].(string)
								rowsF, _ := lessonObj["rows"].(float64)
								widthF, _ := lessonObj["width"].(float64)
								ans, choice, counts, solved := vc2x2SolveLanternLessonQuizItem(lessonObj, prompt, int(rowsF), int(widthF))
								if !solved {
									report.UnsupportedCount++
									stoppedUnsup = true
									break
								}
								payload, _ := json.Marshal(map[string]any{
									"session_id": qsid, "concept_id": productConcept, "item_id": itemID,
									"question": prompt, "answer": ans, "choice": choice, "counts": counts, "elapsed": 6.0,
								})
								c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/quiz/answer", string(payload))
								if c != 200 {
									report.TransportErrors++
									break
								}
								dayPostItems++
								report.TotalPostPlacementItems++
								report.QuizSubmissions++
								report.IndependentItems++
								lastAttemptCalDay[productConcept] = calDay
								if correct, _ := resp["correct"].(bool); !correct {
									t.Fatalf("%s day %d lantern check mismatch (%s): resp=%s", sp.Code, day, prompt, raw)
								}
								if done, _ := resp["done"].(bool); done {
									lQuizDone = true
									break
								}
								qStart = resp
							}
							if lQuizDone {
								report.QuizzesCompleted++
							}
						}
					}
				}
				drainEffects()
				if stoppedUnsup {
					break
				}
				continue
			}

			// 5. Standard Learn / Practice lesson sitting (2 consecutive correct per KP).
			if (nextKind == "learn" || nextKind == "practice") && nextCID != "" {
				dayHadWork = true
				c, kpBody, _ := vcHTTP(t, h.mux, st.Token, http.MethodGet, "/api/lessons/"+url.PathEscape(nextCID)+"/kp", "")
				totalKPs := 1
				if c == 200 {
					if kps, ok := kpBody["kps"].([]any); ok && len(kps) > 0 {
						totalKPs = len(kps)
					}
				}
				lessonComplete := true
				stoppedUnsup := false
				for kpOrd := 1; kpOrd <= totalKPs; kpOrd++ {
					consec := 0
					exhausted := false
					for qTry := 1; qTry <= 4 && consec < 2; qTry++ {
						qURL := fmt.Sprintf("/api/lessons/%s/practice?count=1&kp_ordinal=%d", url.PathEscape(nextCID), kpOrd)
						for _, ex := range seenExclude[nextCID] {
							qURL += "&exclude=" + url.QueryEscape(ex)
						}
						c, pBody, pRaw := vcHTTP(t, h.mux, st.Token, http.MethodGet, qURL, "")
						if c != 200 {
							report.TransportErrors++
							report.Anomalies = append(report.Anomalies, fmt.Sprintf("day %d practice fetch %s HTTP %d: %s", day, nextCID, c, pRaw))
							lessonComplete = false
							break
						}
						qs, _ := pBody["questions"].([]any)
						if len(qs) == 0 {
							exhausted = true
							break
						}
						qObj, _ := qs[0].(map[string]any)
						question, _ := qObj["question"].(string)
						seenExclude[nextCID] = append(seenExclude[nextCID], question)
						if len(seenExclude[nextCID]) > 20 {
							seenExclude[nextCID] = seenExclude[nextCID][len(seenExclude[nextCID])-20:]
						}
						ans, ok := vc2x2PureSolve(nextCID, question)
						if !ok {
							report.UnsupportedCount++
							if len(report.UnsupportedSamples) < 12 {
								report.UnsupportedSamples = append(report.UnsupportedSamples, fmt.Sprintf("day %d study %s kp=%d: %s", day, nextCID, kpOrd, question))
							}
							lessonComplete = false
							stoppedUnsup = true
							break
						}
						wantMiss := false
						if wrong, trig := shouldTriggerWrong(day, "practice", nextCID, question, ans); trig {
							ans = wrong
							wantMiss = true
						}
						subID := fmt.Sprintf("vsy-%s-d%d-t%d-kp%d-q%d", sp.Code, day, taskNum, kpOrd, qTry)
						payload, _ := json.Marshal(map[string]any{
							"concept_id": nextCID, "answer": ans, "elapsed": 5.0,
							"question": question, "submission_id": subID, "kp_ordinal": kpOrd,
						})
						c, resp, raw := vcHTTP(t, h.mux, st.Token, http.MethodPost, "/api/study/answer", string(payload))
						if c != 200 {
							report.TransportErrors++
							lessonComplete = false
							break
						}
						dayPostItems++
						report.TotalPostPlacementItems++
						report.StandardPracticeSubmissions++
						report.GuidedPracticeItems++
						lastAttemptCalDay[nextCID] = calDay
						correct, _ := resp["correct"].(bool)
						if !wantMiss && !correct {
							t.Fatalf("%s day %d study grading mismatch %s kp=%d (%q): ans=%s resp=%s", sp.Code, day, nextCID, kpOrd, question, ans, raw)
						}
						if correct {
							consec++
						} else {
							consec = 0
						}
					}
					if stoppedUnsup {
						break
					}
					if consec < 2 && !exhausted {
						lessonComplete = false
						break
					}
				}
				drainEffects()
				if lessonComplete {
					report.LessonsCompleted++
				} else if stoppedUnsup {
					break
				}
				continue
			}

			break
		}

		drainEffects()
		if isReturnDay {
			report.ReturnDay30Items = dayPostItems
		} else {
			if !dayHadWork {
				report.IdleOrCompleteDays++
			} else if dayPostItems < dailyItemBudget {
				report.ShortDaysUnderBudget++
			}
			if dayPostItems > dailyItemBudget {
				report.BudgetOvershootDays++
			}
			if dayPostItems > report.MaxDailyPostPlacementItems {
				report.MaxDailyPostPlacementItems = dayPostItems
			}
		}

		// Capture snapshots at weekly boundaries, Day 25, before/after Winter Break (Day 90/91), Day 180 and Day 181 return.
		shouldSnap := false
		snapLabel := ""
		savePath := ""
		switch {
		case isReturnDay:
			shouldSnap = true
			snapLabel = "return_day_30"
			if outDir != "" {
				if sp.HeldOutBlind {
					savePath = filepath.Join(outDir, "blind_heldout", sp.Code+"_return_export.json")
				} else {
					savePath = filepath.Join(outDir, sp.Code+"_return_export.json")
				}
			}
		case day == 25:
			shouldSnap = true
			snapLabel = "day_25"
		case day == 90:
			shouldSnap = true
			snapLabel = "day_90_pre_winter_break"
			if outDir != "" && sp.HeldOutBlind {
				savePath = filepath.Join(outDir, "blind_heldout", sp.Code+"_day90_export.json")
			}
		case day == 91:
			shouldSnap = true
			snapLabel = "day_91_post_winter_break"
		case day == scheduledDays:
			shouldSnap = true
			snapLabel = fmt.Sprintf("day_%d_year_end", scheduledDays)
			if outDir != "" {
				if sp.HeldOutBlind {
					savePath = filepath.Join(outDir, "blind_heldout", sp.Code+"_day180_export.json")
				} else {
					savePath = filepath.Join(outDir, sp.Code+"_day180_export.json")
				}
			}
		case day%5 == 0:
			shouldSnap = true
			snapLabel = fmt.Sprintf("week_%02d", day/5)
		}
		if shouldSnap {
			env := exportAndCapture(snapLabel, day, savePath)
			if isReturnDay && env != nil {
				if env.Diagnostics != nil {
					seenRef := map[string]bool{}
					for _, a := range env.Diagnostics.Attempts {
						if a.AttemptRef != "" {
							if seenRef[a.AttemptRef] {
								report.DuplicateAttemptRefCount++
							}
							seenRef[a.AttemptRef] = true
						}
					}
					report.FinalTotalAttempts = env.Diagnostics.TotalAttempts
					report.FinalLinkedAttempts = env.Diagnostics.LinkedAttempts
					report.FinalOutsideWindowAttempts = env.Diagnostics.OutsideRetainedWindowAttempts
					report.FinalUnknownProvenanceAttempts = env.Diagnostics.UnknownProvenanceAttempts
					report.FinalEvictedEssential = env.Diagnostics.Meta.EvictedEvents
					report.FinalEvictedLifecycle = env.Diagnostics.Meta.EvictedLifecycleEvents
				}
				for _, tp := range env.Topics {
					report.FinalStatusCounts[tp.Status]++
				}
				if env.Summary != nil {
					for _, lj := range env.Summary.LearningJourneys {
						report.FinalJourneyStages[lj.JourneyStage]++
						report.FinalTransferCounts[lj.TransferEvidence]++
						report.FinalDelayedRetentionCounts[lj.DelayedRetention]++
					}
					if rawEA, err := json.Marshal(env.Summary.EfficiencyAudit); err == nil {
						report.FinalEfficiencyAudit = rawEA
					}
				}
			}
		}

		if day < totalLoopDays {
			gap := vsyCalendarGapAfterDay(day, scheduledDays)
			// Reopen SQLite cleanly across Day 2 and Winter Break to verify persistence durability.
			if day == 2 || day == 90 || day == scheduledDays {
				h.db.Close()
				h = nil
				vsyShiftHouseholdDaysStrict(t, nil, dbPath, time.Duration(gap)*24*time.Hour)
				h = openVCHost(t, dbPath)
				drainEffects()
			} else {
				vsyShiftHouseholdDaysStrict(t, h, dbPath, time.Duration(gap)*24*time.Hour)
			}
			calDay += gap
		}
	}

	for d := range detours {
		report.Detours = append(report.Detours, d)
	}
	sort.Strings(report.Detours)
	report.ExpectedDurableAttempts = report.PlacementProbes + report.StandardPracticeSubmissions + report.QuizSubmissions + report.ReviewSubmissions
	report.UnreconciledAttemptDelta = report.ExpectedDurableAttempts - report.FinalTotalAttempts
	report.WeeklySnapshotUniqueAttemptRefs = len(weeklyLinkedAttemptRefs)
	if report.FinalTotalAttempts > 0 {
		report.WeeklySnapshotCoverageRatio = float64(len(weeklyLinkedAttemptRefs)) / float64(report.FinalTotalAttempts)
		if missing := report.FinalTotalAttempts - len(weeklyLinkedAttemptRefs); missing > 0 {
			report.WeeklySnapshotMissedLinkedRefs = missing
		}
	}
	report.RuntimeSeconds = time.Since(started).Seconds()
	return report
}

// TestGrade4VSYClockAndControlValidation runs fast Phase 0 validation controls
// required by VIRTUAL-SCHOOL-YEAR-BRIEF.md before interpreting 180-day runs:
//   - Strict Friday-to-Monday (+3d) and 10-day break calendar shift parity across
//     SQLite attempts, due dates, owner diagnostic event timestamps (preserving
//     original EventIDs) and overnight recommendation cache expiry.
//   - Paired attendance control (identical starting gaps, 100% vs 60% attendance).
//   - Trigger verification for persistent error (arith.sub.zeros weakness) and
//     Day 2 careless slip.
func TestGrade4VSYClockAndControlValidation(t *testing.T) {
	// 1. Strict calendar shift & EventID preservation check (+3d weekend & +10d break).
	workDir := t.TempDir()
	dbPath := filepath.Join(workDir, "vsy_clock.db")
	h := openVCHost(t, dbPath)
	defer h.db.Close()

	_, ownerTok, u := createExplainabilityOwnerAndLearner(t, h, "vsyclockowner", "ClockCheck")
	if c, _, raw := vcHTTP(t, h.mux, u.Token, http.MethodGet, "/api/next", ""); c != 200 {
		t.Fatalf("initial /api/next failed (%d): %s", c, raw)
	}
	if _, cached := h.app.lookupGrade4ServedRec(u.ID); !cached {
		t.Fatalf("expected /api/next to populate recommendation cache")
	}
	sess, err := h.db.CreateSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	rid, err := h.db.RecordAttempt(storage.AttemptEntry{
		SessionID: sess.ID, StudentID: u.ID, ConceptID: "arith.add.four_digit",
		Question: "1200 + 2300 = ?", Answer: "3500", Expected: "3500", Correct: true,
		ElapsedSeconds: 5, Source: "quiz", Timestamp: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	dueBefore := now.Add(48 * time.Hour)
	if err := h.db.UpsertProgress(&storage.ConceptProgress{
		StudentID: u.ID, ConceptID: "arith.add.four_digit", Status: "MASTERED",
		Streak: 3, BestStreak: 3, Attempts: 3, MasteredAt: &now, LastAttempted: &now, NextReviewDue: &dueBefore,
	}); err != nil {
		t.Fatal(err)
	}
	h.app.recordGrade4AttemptDiag(u.ID, "quiz", "arith.add.four_digit", sess.ID, "k-clock", "1200 + 2300 = ?", rid, "PRACTICING", "", "MASTERED", dueBefore.Format(time.RFC3339), true, false, false, false, "none", "none", nil)
	beforeEvs := h.app.loadGrade4DiagEvents(u.ID)
	if len(beforeEvs) == 0 {
		t.Fatalf("expected diagnostic event before shift")
	}
	origEventID := beforeEvs[len(beforeEvs)-1].EventID
	origEventTS, _ := time.Parse(time.RFC3339, beforeEvs[len(beforeEvs)-1].Timestamp)

	// Shift Friday->Monday (+3d) then 10-day break (+10d) = +13d total.
	vsyShiftHouseholdDaysStrict(t, h, dbPath, 3*24*time.Hour)
	if _, stillCached := h.app.lookupGrade4ServedRec(u.ID); stillCached {
		t.Fatalf("overnight strict shift must clear in-memory recommendation cache")
	}
	vsyShiftHouseholdDaysStrict(t, h, dbPath, 10*24*time.Hour)

	afterEvs := h.app.loadGrade4DiagEvents(u.ID)
	if len(afterEvs) == 0 || afterEvs[len(afterEvs)-1].EventID != origEventID {
		t.Fatalf("strict shift must preserve original EventID %q, got %+v", origEventID, afterEvs)
	}
	shiftedEvTS, _ := time.Parse(time.RFC3339, afterEvs[len(afterEvs)-1].Timestamp)
	if delta := origEventTS.Sub(shiftedEvTS); delta < 12*24*time.Hour || delta > 14*24*time.Hour {
		t.Fatalf("expected owner diag event shifted by 13d, got delta=%v", delta)
	}
	progAfter, err := h.db.GetProgress(u.ID, "arith.add.four_digit")
	if err != nil || progAfter == nil || progAfter.NextReviewDue == nil {
		t.Fatalf("expected shifted concept_progress due date")
	}
	if !progAfter.NextReviewDue.Before(now) {
		t.Fatalf("expected due date (+2d shifted -13d -> -11d) to now be overdue, got %v", progAfter.NextReviewDue)
	}
	// Verify export links the shifted attempt cleanly with zero lost events.
	if c, _, raw := vcHTTP(t, h.mux, ownerTok, http.MethodPost, "/api/admin/lantern/controls",
		fmt.Sprintf(`{"student_id":%q,"action":"export"}`, u.ID)); c != 200 {
		t.Fatalf("shifted export failed (%d): %s", c, raw)
	} else {
		var env exportPayloadEnvelope
		if err := json.Unmarshal([]byte(raw), &env); err != nil {
			t.Fatal(err)
		}
		if env.Diagnostics == nil || env.Diagnostics.LinkedAttempts != 1 || env.Diagnostics.TotalAttempts != 1 {
			t.Fatalf("expected 1/1 linked attempt after 13d strict shift, got %+v", env.Diagnostics)
		}
	}

	// 2. Paired attendance control (10 scheduled days: 100% vs 60% attendance)
	// + persistent error trigger check.
	baseCtrl := vsyLearnerProfile{
		Code:         "CTRL_100",
		Alias:        "Control Full",
		Stage:        "phase0_control",
		Description:  "Paired 10-day 100% attendance control with persistent arith.sub.zeros weakness",
		Weaknesses:   map[string]int{"arith.sub.zeros": 4},
		CarelessDay2: true,
	}
	disruptedCtrl := baseCtrl
	disruptedCtrl.Code = "CTRL_60"
	disruptedCtrl.Alias = "Control Disrupted"
	disruptedCtrl.Description = "Paired 10-day 60% attendance variation (skips days 3, 5, 8, 9)"
	disruptedCtrl.SkipDayFn = func(day int) bool { return day == 3 || day == 5 || day == 8 || day == 9 }

	rFull := runVSYProfile(t, baseCtrl, 10, false, "")
	rDisp := runVSYProfile(t, disruptedCtrl, 10, false, "")
	if rFull.AttendedDays != 10 || rDisp.AttendedDays != 6 {
		t.Fatalf("paired attendance mismatch: full=%d disrupted=%d", rFull.AttendedDays, rDisp.AttendedDays)
	}
	if rFull.CarelessSlipsTriggered < 1 {
		t.Fatalf("expected careless slip trigger on Day 2 in phase0 control")
	}
	if rFull.WeaknessMissesTriggered["arith.sub.zeros"] < 1 {
		t.Fatalf("expected arith.sub.zeros weakness trigger in phase0 control, got %v", rFull.WeaknessMissesTriggered)
	}
	if rFull.UnsupportedCount > 0 || rDisp.UnsupportedCount > 0 || rFull.TransportErrors > 0 || rDisp.TransportErrors > 0 {
		t.Fatalf("phase0 paired control encountered unsupported/transport errors: full=(%d,%d) disp=(%d,%d)",
			rFull.UnsupportedCount, rFull.TransportErrors, rDisp.UnsupportedCount, rDisp.TransportErrors)
	}
	t.Logf("Phase0 control PASS: full(days=%d items=%d weak=%v slips=%d) vs disrupted(days=%d items=%d weak=%v)",
		rFull.AttendedDays, rFull.TotalPostPlacementItems, rFull.WeaknessMissesTriggered, rFull.CarelessSlipsTriggered,
		rDisp.AttendedDays, rDisp.TotalPostPlacementItems, rDisp.WeaknessMissesTriggered)
}

func vsyAllProfiles() []vsyLearnerProfile {
	return []vsyLearnerProfile{
		// Stage 1: Existing 4 M25 control profiles across 180 instructional days + 30d return.
		{
			Code:         "VSY1_Advanced",
			Alias:        "VSY Learner 1",
			Stage:        "stage1_control",
			Description:  "Advanced control (fluent across domains, 1 careless slip on Day 2)",
			Weaknesses:   map[string]int{},
			CarelessDay2: true,
		},
		{
			Code:        "VSY2_Typical",
			Alias:       "VSY Learner 2",
			Stage:       "stage1_control",
			Description: "Typical control (initial gaps in arith.mult.double and arith.sub.zeros)",
			Weaknesses:  map[string]int{"arith.mult.double": 1, "arith.sub.zeros": 2},
		},
		{
			Code:        "VSY3_Developing",
			Alias:       "VSY Learner 3",
			Stage:       "stage1_control",
			Description: "Developing control (prerequisite gaps in carry, mult concept/tables/double and borrow)",
			Weaknesses:  map[string]int{"arith.add.carry": 2, "arith.mult.concept": 2, "arith.mult.tables": 1, "arith.mult.double": 1, "arith.sub.borrow": 2},
		},
		{
			Code:             "VSY4_Careless",
			Alias:            "VSY Learner 4",
			Stage:            "stage1_control",
			Description:      "Capable-but-careless control (isolated single-item typo every ~14 items)",
			Weaknesses:       map[string]int{},
			CarelessEveryNth: 14,
		},
		// Stage 2: Four new variations on identical 180-day + 30-day calendar.
		{
			Code:                       "VSY5_FragileRetention",
			Alias:                      "VSY Learner 5",
			Stage:                      "stage2_variation",
			Description:                "Fragile retention (relapses on delayed reviews >= 10d gap up to 2x/concept + persistent frac.ops.compare misconception surviving 5 misses)",
			Weaknesses:                 map[string]int{"frac.ops.compare": 5},
			FragileRetentionMaxRelapse: 2,
		},
		{
			Code:                 "VSY6_WeakTransfer",
			Alias:                "VSY Learner 6",
			Stage:                "stage2_variation",
			Description:          "Procedural fluency with weak transfer (misses conceptual/word/justification prompts up to 4x on fractions and multi-step problems)",
			Weaknesses:           map[string]int{},
			WeakTransferConcepts: map[string]int{"frac.ops.compare": 4, "arith.word.comparison": 4, "arith.word.multi_step": 4},
		},
		{
			Code:        "VSY7_DisruptedAttendance",
			Alias:       "VSY Learner 7",
			Stage:       "stage2_variation",
			Description: "Disrupted attendance (paired with VSY2 gaps, ~65% attendance: skips Wednesdays plus occasional 3-day absences)",
			Weaknesses:  map[string]int{"arith.mult.double": 1, "arith.sub.zeros": 2},
			SkipDayFn: func(day int) bool {
				if day == 1 {
					return false
				}
				// Skip every Wednesday (day % 5 == 3) plus 3-day absence windows around days 31-33, 76-78, 121-123, 156-158.
				if day%5 == 3 {
					return true
				}
				return (day >= 31 && day <= 33) || (day >= 76 && day <= 78) || (day >= 121 && day <= 123) || (day >= 156 && day <= 158)
			},
		},
		{
			Code:                 "VSY8_HeldOutBlind",
			Alias:                "VSY Learner 8",
			Stage:                "stage2_variation",
			Description:          "Fluent mult/div through 12, other skills unspecified (held out for blind reconstruction)",
			HeldOutBlind:         true,
			Weaknesses:           map[string]int{"frac.ops.compare": 6, "geo.quad.area": 999},
			BreakRelapseConcepts: map[string]bool{"arith.sub.zeros": true},
		},
	}
}

// TestGrade4VirtualSchoolYearRun executes the full 180-scheduled-day + 30-day
// natural-return Virtual School Year experiment when GRADE4_VIRTUAL_SCHOOL_YEAR_OUT
// is set (skipped in routine go test runs so normal test latency stays fast).
// Optional GRADE4_VSY_STAGE="stage1" or "stage2" lets stages run sequentially or in parallel.
func TestGrade4VirtualSchoolYearRun(t *testing.T) {
	outDir := os.Getenv("GRADE4_VIRTUAL_SCHOOL_YEAR_OUT")
	if outDir == "" {
		t.Skip("set GRADE4_VIRTUAL_SCHOOL_YEAR_OUT to run the 180-day Virtual School Year experiment")
	}
	stageFilter := os.Getenv("GRADE4_VSY_STAGE")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	profiles := vsyAllProfiles()
	reports := make([]vsyLearnerReport, 0, len(profiles))
	for _, sp := range profiles {
		if stageFilter != "" && !strings.HasPrefix(sp.Stage, stageFilter) && sp.Code != stageFilter {
			continue
		}
		rep := runVSYProfile(t, sp, 180, true, outDir)
		reports = append(reports, rep)
		t.Logf("VSY %s | attended=%d/180 idle=%d items=%d(diag=%d stdPrac=%d quiz=%d rev=%d lanternSteps=%d delta=%d) lessons=%d quizzes=%d reviews=%d(postWin=%d) ret30=%d(due=%d first=%s) linked=%d/%d(out=%d unk=%d evEss=%d evLife=%d wkLinked=%.1f%% miss=%d) unsup=%d err=%d dupRef=%d dur=%.1fs",
			rep.Code, rep.AttendedDays, rep.IdleOrCompleteDays, rep.TotalPostPlacementItems,
			rep.PlacementProbes, rep.StandardPracticeSubmissions, rep.QuizSubmissions, rep.ReviewSubmissions, rep.LanternGuidedSteps, rep.UnreconciledAttemptDelta,
			rep.LessonsCompleted, rep.QuizzesCompleted, rep.ReviewsCompleted, rep.PostWinterBreakReviews,
			rep.ReturnDay30Items, rep.ReturnDay30DueBefore, rep.ReturnDay30FirstTask,
			rep.FinalLinkedAttempts, rep.FinalTotalAttempts, rep.FinalOutsideWindowAttempts, rep.FinalUnknownProvenanceAttempts,
			rep.FinalEvictedEssential, rep.FinalEvictedLifecycle, rep.WeeklySnapshotCoverageRatio*100, rep.WeeklySnapshotMissedLinkedRefs,
			rep.UnsupportedCount, rep.TransportErrors, rep.DuplicateAttemptRefCount, rep.RuntimeSeconds)
		if rep.UnreconciledAttemptDelta != 0 {
			t.Errorf("%s unreconciled durable attempt delta=%d (expected=%d durable=%d lanternSteps=%d)",
				rep.Code, rep.UnreconciledAttemptDelta, rep.ExpectedDurableAttempts, rep.FinalTotalAttempts, rep.LanternGuidedSteps)
		}
		if rep.DuplicateAttemptRefCount > 0 {
			t.Errorf("%s produced %d duplicate attempt refs", rep.Code, rep.DuplicateAttemptRefCount)
		}
		if len(rep.Detours) > 0 {
			t.Errorf("%s detoured outside approved Grade 4 topics: %v", rep.Code, rep.Detours)
		}
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(filepath.Join(outDir, rep.Code+"_report.json"), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
