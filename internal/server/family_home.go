package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

const grade4LessonBookmark = "grade4_lesson_progress"

var (
	grade4GridFracRe       = regexp.MustCompile(`\b(\d+)/(100|10)\b`)
	grade4CompareLatexRe   = regexp.MustCompile(`\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}`)
	grade4SubZerosDirectRe = regexp.MustCompile(`(?i)What is ([\d,]+) minus ([\d,]+)\?`)
	grade4SubZerosMissRe   = regexp.MustCompile(`(?i)^([\d,]+) minus a number equals ([\d,]+)\.`)
	grade4SubZerosWordRe   = regexp.MustCompile(`(?i)goal of ([\d,]+) dollars and has raised ([\d,]+) dollars`)
	grade4RoundLineRe      = regexp.MustCompile(`(?i)^Round [1-9]\d?,?\d{3} to the nearest 1,?000\.`)
)

type grade4PendingQuestion struct {
	Question        string `json:"question"`
	AnswerHint      string `json:"answer_hint,omitempty"`
	AnswerInputMode string `json:"answer_input_mode,omitempty"`
	GradingType     string `json:"grading_type,omitempty"`
	KPOrdinal       int    `json:"kp_ordinal,omitempty"`
}

type grade4VisualDraft struct {
	ScratchBoxes       map[string]string `json:"scratch_boxes,omitempty"`
	Tenths             int               `json:"tenths,omitempty"`
	Hundredths         int               `json:"hundredths,omitempty"`
	ShowSecondWhole    bool              `json:"show_second_whole,omitempty"`
	CompareLeft        int               `json:"compare_left,omitempty"`
	CompareRight       int               `json:"compare_right,omitempty"`
	SubTradeTh         int               `json:"sub_trade_th,omitempty"`
	SubTradeH          int               `json:"sub_trade_h,omitempty"`
	SubTradeT          int               `json:"sub_trade_t,omitempty"`
	ProtractorRotation int               `json:"protractor_rotation,omitempty"`
	RoundRegion        string            `json:"round_region,omitempty"`
	StripParts         int               `json:"strip_parts,omitempty"`
}

type grade4LessonBookmarkState struct {
	ConceptID       string                 `json:"concept_id"`
	KPIndex         int                    `json:"kp_index"`
	Consecutive     int                    `json:"consecutive"`
	Answered        int                    `json:"answered"`
	Correct         int                    `json:"correct"`
	SectionMisses   int                    `json:"section_misses,omitempty"`
	RetryFocus      string                 `json:"retry_focus,omitempty"`
	PendingQuestion *grade4PendingQuestion `json:"pending_question,omitempty"`
	Draft           string                 `json:"draft,omitempty"`
	VisualDraft     *grade4VisualDraft     `json:"visual_draft,omitempty"`
	ClientSeq       int64                  `json:"client_seq,omitempty"`
	Cleared         bool                   `json:"cleared,omitempty"`
	// Only for the return notice. A completed round is never scored evidence.
	RoundFinished bool   `json:"round_finished,omitempty"`
	UpdatedAt     string `json:"updated_at,omitempty"`
}

func sanitizeGrade4RetryFocus(focus string) string {
	if trimmed := strings.TrimSpace(focus); trimmed != "" {
		if _, ok := g4Decisions[trimmed]; ok {
			return trimmed
		}
	}
	switch strings.TrimSpace(focus) {
	case "same_numerator",
		"midpoint_tie",
		"interior_zero",
		"quotient_zero",
		"borrow_whole",
		"non_unit_circle_turn",
		"non_unit_circle_turn_reverse",
		"left_of_1",
		"ones_contrast",
		"parity_contrast",
		"inclusive_multiple",
		"multiple_list",
		"square_factors",
		"factor_contrast",
		"regroup",
		"dec_line_tenths",
		"dec_line_tenths_nonzero",
		"dec_line_hundredths",
		"dec_line_hundredths_nonzero",
		"dec_count_hundredths",
		"dec_count_tenths",
		"dec_write_decimal",
		"dec_write_fraction",
		"dec_rename_to_tenths",
		"dec_rename_to_hundredths",
		"frac_word_missing",
		"frac_word_join":
		return strings.TrimSpace(focus)
	default:
		return ""
	}
}

func grade4QuestionExceedsTwoWholes(question string) bool {
	for _, m := range grade4GridFracRe.FindAllStringSubmatch(question, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return true
			}
			continue
		}
		if (m[2] == "10" && n > 20) || (m[2] == "100" && n > 200) {
			return true
		}
	}
	return false
}

func grade4CompareBarCaps(question string) (maxLeft, maxRight int, ok bool) {
	if strings.Contains(question, "\nA) ") {
		return 0, 0, false
	}
	matches := grade4CompareLatexRe.FindAllStringSubmatch(question, 2)
	if len(matches) < 2 {
		return 0, 0, false
	}
	aNum, err1 := strconv.Atoi(matches[0][1])
	aDen, err2 := strconv.Atoi(matches[0][2])
	bNum, err3 := strconv.Atoi(matches[1][1])
	bDen, err4 := strconv.Atoi(matches[1][2])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return 0, 0, false
	}
	if aDen <= 0 || bDen <= 0 || aDen > 12 || bDen > 12 || aNum < 0 || bNum < 0 {
		return 0, 0, false
	}
	wholesA := 1
	if aNum > 0 {
		wholesA = (aNum + aDen - 1) / aDen
	}
	wholesB := 1
	if bNum > 0 {
		wholesB = (bNum + bDen - 1) / bDen
	}
	maxWholes := 1
	if wholesA > maxWholes {
		maxWholes = wholesA
	}
	if wholesB > maxWholes {
		maxWholes = wholesB
	}
	if maxWholes > 2 {
		return 0, 0, false
	}
	return maxWholes * aDen, maxWholes * bDen, true
}

func grade4ParseSubZerosMinuend(question string) (int, bool) {
	var m []string
	for _, re := range []*regexp.Regexp{grade4SubZerosDirectRe, grade4SubZerosMissRe, grade4SubZerosWordRe} {
		if hit := re.FindStringSubmatch(question); hit != nil {
			m = hit
			break
		}
	}
	if m == nil {
		return 0, false
	}
	a, err1 := strconv.Atoi(strings.ReplaceAll(m[1], ",", ""))
	b, err2 := strconv.Atoi(strings.ReplaceAll(m[2], ",", ""))
	if err1 != nil || err2 != nil || b <= 0 || b >= a {
		return 0, false
	}
	acrossZeros := false
	if a >= 1000 && a < 10000 {
		acrossZeros = (a%1000)/100 == 0 && (a%100)/10 == 0
	} else if a >= 100 && a < 1000 {
		acrossZeros = a%100 == 0
	}
	if !acrossZeros {
		return 0, false
	}
	return a, true
}

// These fields belong only to an unfinished question. Never interpret a
// partial calculation as an answer, a hint request or a scored attempt.
func lessonScratchBoxes(conceptID string, boxes map[string]string) *grade4VisualDraft {
	var fields string
	switch conceptID {
	case "arith.div.long":
		fields = "th h t o rem"
	case "arith.mult.triple":
		fields = "th h t o"
	case "arith.mult.area_model", "arith.mult.two_by_two":
		fields = "tt to ot oo"
	case "frac.mixed.sub":
		fields = "cut wholes num"
	case "arith.word.multi_step":
		fields = "step1 step2 step3"
	case "prealg.func.rule":
		fields = "1 2 3 4 5 6 7"
	default:
		return nil
	}
	limit := 200
	if conceptID == "prealg.func.rule" {
		limit = 5
	}
	keep := make(map[string]string)
	for _, field := range strings.Fields(fields) {
		value := boxes[field]
		if value == "" || utf8.RuneCountInString(value) > limit || (field == "cut" && value != "1") {
			continue
		}
		keep[field] = value
	}
	if len(keep) == 0 {
		return nil
	}
	return &grade4VisualDraft{ScratchBoxes: keep}
}

func sanitizeGrade4VisualDraft(conceptID string, pending *grade4PendingQuestion, vd *grade4VisualDraft) *grade4VisualDraft {
	if vd == nil || pending == nil {
		return nil
	}
	switch conceptID {
	case "frac.basics.equivalent":
		// Splitting a strip is useful work even before a piece is shaded.
		// Never derive an answer or correct the child's chosen partition.
		q := strings.ToLower(strings.TrimSpace(pending.Question))
		if vd.StripParts < 2 || vd.StripParts > 24 || strings.Contains(q, "on a number line from 0 to 1") ||
			strings.HasPrefix(q, "write a fraction equal to") || strings.Contains(q, "that completes") {
			return nil
		}
		m := grade4CompareLatexRe.FindStringSubmatch(pending.Question)
		if len(m) != 3 || strings.Trim(m[1], "0") == "" || strings.Trim(m[2], "0") == "" {
			return nil
		}
		return &grade4VisualDraft{StripParts: vd.StripParts}
	case "arith.round.thousands":
		if grade4RoundLineRe.MatchString(pending.Question) {
			switch vd.RoundRegion {
			case "below", "at", "above":
				// Keep the learner's mark, even when it disagrees with the answer.
				return &grade4VisualDraft{RoundRegion: vd.RoundRegion}
			}
		}
		return nil
	case "geo.basic.angle_measure":
		r := vd.ProtractorRotation
		if r <= 0 || r > 180 || r%5 != 0 || !g4MeasureRays.MatchString(pending.Question) {
			return nil
		}
		return &grade4VisualDraft{ProtractorRotation: r}
	case "arith.dec.add":
		if grade4QuestionExceedsTwoWholes(pending.Question) {
			return nil
		}
		show2 := vd.ShowSecondWhole
		maxTotal := 100
		maxTenths := 10
		if show2 {
			maxTotal = 200
			maxTenths = 20
		}
		t := vd.Tenths
		if t < 0 {
			t = 0
		} else if t > maxTenths {
			t = maxTenths
		}
		h := vd.Hundredths
		if h < 0 {
			h = 0
		}
		if t*10+h > maxTotal {
			h = maxTotal - t*10
		}
		if !show2 && t == 0 && h == 0 {
			return nil
		}
		return &grade4VisualDraft{
			Tenths:          t,
			Hundredths:      h,
			ShowSecondWhole: show2,
		}
	case "frac.ops.compare":
		maxLeft, maxRight, ok := grade4CompareBarCaps(pending.Question)
		if !ok {
			return nil
		}
		left := vd.CompareLeft
		if left < 0 {
			left = 0
		} else if left > maxLeft {
			left = maxLeft
		}
		right := vd.CompareRight
		if right < 0 {
			right = 0
		} else if right > maxRight {
			right = maxRight
		}
		if left == 0 && right == 0 {
			return nil
		}
		return &grade4VisualDraft{
			CompareLeft:  left,
			CompareRight: right,
		}
	case "arith.sub.zeros":
		a, ok := grade4ParseSubZerosMinuend(pending.Question)
		if !ok {
			return nil
		}
		initTh := a / 1000
		initH := (a % 1000) / 100
		initT := (a % 100) / 10
		tradeTh := vd.SubTradeTh
		if a < 1000 || tradeTh < 0 {
			tradeTh = 0
		} else if tradeTh > initTh {
			tradeTh = initTh
		}
		maxH := initH + 10*tradeTh
		tradeH := vd.SubTradeH
		if tradeH < 0 {
			tradeH = 0
		} else if tradeH > maxH {
			tradeH = maxH
		}
		maxT := initT + 10*tradeH
		tradeT := vd.SubTradeT
		if tradeT < 0 {
			tradeT = 0
		} else if tradeT > maxT {
			tradeT = maxT
		}
		if tradeTh == 0 && tradeH == 0 && tradeT == 0 {
			return nil
		}
		return &grade4VisualDraft{
			SubTradeTh: tradeTh,
			SubTradeH:  tradeH,
			SubTradeT:  tradeT,
		}
	default:
		return lessonScratchBoxes(conceptID, vd.ScratchBoxes)
	}
}

type grade4LessonStore struct {
	ActiveConcept string                                `json:"active_concept,omitempty"`
	MaxSeq        int64                                 `json:"max_seq,omitempty"`
	Concepts      map[string]*grade4LessonBookmarkState `json:"concepts,omitempty"`
}

func isActiveGrade4Bookmark(st *grade4LessonBookmarkState) bool {
	if st == nil || st.Cleared || st.ConceptID == "" || st.ConceptID == productConcept {
		return false
	}
	hasPending := st.PendingQuestion != nil && strings.TrimSpace(st.PendingQuestion.Question) != ""
	return st.KPIndex > 0 || st.Answered > 0 || hasPending
}

func (s *Server) loadGrade4LessonStore(id string) (*grade4LessonStore, error) {
	raw, _, found, err := s.repo.GetServerSession(grade4LessonBookmark, id)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return &grade4LessonStore{Concepts: map[string]*grade4LessonBookmarkState{}}, err
	}
	var store grade4LessonStore
	if err := json.Unmarshal([]byte(raw), &store); err == nil && (len(store.Concepts) > 0 || store.ActiveConcept != "" || store.MaxSeq > 0) {
		if store.Concepts == nil {
			store.Concepts = map[string]*grade4LessonBookmarkState{}
		}
		return &store, nil
	}
	// Backwards-compatible migration from legacy single-bookmark JSON row.
	var legacy grade4LessonBookmarkState
	if err := json.Unmarshal([]byte(raw), &legacy); err != nil || legacy.ConceptID == "" {
		return &grade4LessonStore{Concepts: map[string]*grade4LessonBookmarkState{}}, nil
	}
	out := &grade4LessonStore{
		MaxSeq:   legacy.ClientSeq,
		Concepts: map[string]*grade4LessonBookmarkState{legacy.ConceptID: &legacy},
	}
	if isActiveGrade4Bookmark(&legacy) {
		out.ActiveConcept = legacy.ConceptID
	}
	return out, nil
}

func (s *Server) saveGrade4LessonStore(id string, store *grade4LessonStore) error {
	if store == nil || (store.ActiveConcept == "" && store.MaxSeq == 0 && len(store.Concepts) == 0) {
		return s.repo.DeleteServerSession(grade4LessonBookmark, id)
	}
	// Keep the per-learner JSON row bounded even across long multi-month sessions.
	for len(store.Concepts) > 24 {
		victim := ""
		var victimSeq int64 = -1
		var victimUpdated string
		for cid, rec := range store.Concepts {
			if cid == store.ActiveConcept {
				continue
			}
			seq := int64(0)
			upd := ""
			if rec != nil {
				seq = rec.ClientSeq
				upd = rec.UpdatedAt
			}
			if victim == "" || seq < victimSeq || (seq == victimSeq && upd < victimUpdated) {
				victim, victimSeq, victimUpdated = cid, seq, upd
			}
		}
		if victim == "" {
			break
		}
		delete(store.Concepts, victim)
	}
	raw, err := json.Marshal(store)
	if err != nil {
		return err
	}
	return s.repo.UpsertServerSession(grade4LessonBookmark, id, string(raw), "")
}

func (s *Server) loadGrade4LessonState(id string) (*grade4LessonBookmarkState, error) {
	return s.loadGrade4LessonForHome(id, "", false)
}

// With an assignment due, an inactive bookmark may only resume the
// scheduled topic. The separate quiet-queue case has no competing task.
func (s *Server) loadGrade4LessonForHome(id, scheduled string, required bool) (*grade4LessonBookmarkState, error) {
	store, err := s.loadGrade4LessonStore(id)
	if err != nil || store == nil {
		return nil, err
	}
	cid := store.ActiveConcept
	if cid == "" || required {
		cid = scheduled
	}
	st := store.Concepts[cid]
	if !isActiveGrade4Bookmark(st) {
		return nil, nil
	}
	return st, nil
}

// When the scheduler returns a quiet queue, keep the active lesson first.
// Finishing it can leave another lesson open without an active pointer.
// Match Sky without changing the pointer, clearing drafts or adding credit.
func (s *Server) quietGrade4Bookmarks(id string) ([]*grade4LessonBookmarkState, error) {
	s.grade4LessonMu.Lock()
	store, err := s.loadGrade4LessonStore(id)
	s.grade4LessonMu.Unlock()
	if err != nil || store == nil {
		return nil, err
	}
	var saved []*grade4LessonBookmarkState
	for cid, st := range store.Concepts {
		if isActiveGrade4Bookmark(st) && st.ConceptID == cid {
			saved = append(saved, st)
		}
	}
	sort.Slice(saved, func(i, j int) bool {
		a, b := saved[i], saved[j]
		if (a.ConceptID == store.ActiveConcept) != (b.ConceptID == store.ActiveConcept) {
			return a.ConceptID == store.ActiveConcept
		}
		if a.ClientSeq != b.ClientSeq {
			return a.ClientSeq > b.ClientSeq
		}
		if a.UpdatedAt != b.UpdatedAt {
			return a.UpdatedAt > b.UpdatedAt
		}
		return a.ConceptID < b.ConceptID
	})
	return saved, nil
}

// A later save in another lesson owns Home, but it cannot invalidate an
// edit to this lesson's still-open question. Reconcile only the draft fields
// or the automatic next card after a grade. Never change saved progress.
func grade4SameLessonEdit(prev *grade4LessonBookmarkState, req *grade4LessonBookmarkState) bool {
	if !isActiveGrade4Bookmark(prev) || prev.ClientSeq <= 0 || req.ClientSeq <= prev.ClientSeq ||
		req.PendingQuestion == nil || prev.KPIndex != req.KPIndex ||
		prev.Answered != req.Answered || prev.Correct != req.Correct || prev.Consecutive != req.Consecutive ||
		prev.SectionMisses != req.SectionMisses || prev.RetryFocus != req.RetryFocus {
		return false
	}
	if prev.PendingQuestion == nil {
		return prev.Answered > 0 && req.Draft == "" && req.VisualDraft == nil
	}
	if prev.PendingQuestion.Question != req.PendingQuestion.Question {
		return false
	}
	// Clients may omit metadata when saving only the answer or visual work.
	req.PendingQuestion = prev.PendingQuestion
	return true
}

func (s *Server) handleGrade4LessonState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.grade4LessonMu.Lock()
	defer s.grade4LessonMu.Unlock()
	switch r.Method {
	case http.MethodGet:
		store, err := s.loadGrade4LessonStore(id)
		if err != nil {
			writeError(w, "Could not load saved lesson position.", http.StatusInternalServerError)
			return
		}
		wantConcept := strings.TrimSpace(r.URL.Query().Get("concept"))
		var rec *grade4LessonBookmarkState
		if wantConcept != "" {
			rec = store.Concepts[wantConcept]
		} else if store.ActiveConcept != "" {
			rec = store.Concepts[store.ActiveConcept]
		}
		seqHint := store.MaxSeq
		if rec != nil && rec.ClientSeq > seqHint {
			seqHint = rec.ClientSeq
		}
		if !isActiveGrade4Bookmark(rec) {
			resp := map[string]any{"active": false}
			if rec != nil && rec.Cleared && rec.RoundFinished && rec.ConceptID == wantConcept {
				resp["round_finished_at"] = rec.UpdatedAt
			}
			if seqHint > 0 {
				resp["client_seq"] = seqHint
			}
			writeJSON(w, resp)
			return
		}
		resp := map[string]any{"active": true, "state": rec}
		if seqHint > 0 {
			resp["client_seq"] = seqHint
		}
		writeJSON(w, resp)
	case http.MethodPost:
		var req grade4LessonBookmarkState
		if decodeJSON(w, r, &req) != nil {
			writeError(w, "Invalid lesson state.", http.StatusBadRequest)
			return
		}
		req.ConceptID = strings.TrimSpace(req.ConceptID)
		if req.ConceptID == "" || req.ConceptID == productConcept || s.eng.GetDAG().Concept(req.ConceptID) == nil {
			writeError(w, "Unknown lesson.", http.StatusBadRequest)
			return
		}
		if req.KPIndex < 0 {
			req.KPIndex = 0
		}
		if req.Consecutive < 0 {
			req.Consecutive = 0
		}
		if req.Answered < 0 {
			req.Answered = 0
		}
		if req.Correct < 0 {
			req.Correct = 0
		}
		if req.Correct > req.Answered {
			req.Correct = req.Answered
		}
		maxMisses := req.Answered - req.Correct
		if req.SectionMisses < 0 || req.Consecutive > 0 {
			req.SectionMisses = 0
		} else if req.SectionMisses > maxMisses {
			req.SectionMisses = maxMisses
		}
		req.RetryFocus = sanitizeGrade4RetryFocus(req.RetryFocus)
		if _, scoped := g4Decisions[req.RetryFocus]; scoped && !g4DecisionApplies(req.RetryFocus, req.ConceptID, req.KPIndex+1) {
			req.RetryFocus = ""
		}
		if maxMisses == 0 ||
			(req.RetryFocus == "parity_contrast" && (req.ConceptID != "arith.factor.even_odd" || req.KPIndex > 2 || req.Consecutive != 1)) ||
			(req.RetryFocus == "ones_contrast" && (req.ConceptID != "arith.factor.even_odd" || req.KPIndex != 0)) ||
			(req.RetryFocus == "inclusive_multiple" && (req.ConceptID != "arith.factor.multiple" || req.KPIndex != 0)) ||
			(req.RetryFocus == "multiple_list" && (req.ConceptID != "arith.factor.multiple" || req.KPIndex != 1)) ||
			(req.RetryFocus == "square_factors" && (req.ConceptID != "arith.factor.find" || req.KPIndex != 0)) ||
			(req.RetryFocus == "factor_contrast" && (req.ConceptID != "arith.factor.multiple" || req.KPIndex != 1)) ||
			((req.RetryFocus == "dec_write_decimal" || req.RetryFocus == "dec_write_fraction") && (req.ConceptID != "arith.dec.intro" || req.KPIndex != 0)) ||
			((strings.HasPrefix(req.RetryFocus, "dec_line_") || strings.HasPrefix(req.RetryFocus, "dec_count_")) && (req.ConceptID != "arith.dec.intro" || req.KPIndex != 1)) ||
			((req.RetryFocus == "dec_rename_to_tenths" || req.RetryFocus == "dec_rename_to_hundredths") && (req.ConceptID != "arith.dec.add" || req.KPIndex != 0)) ||
			((req.RetryFocus == "frac_word_missing" || req.RetryFocus == "frac_word_join") && (req.ConceptID != "frac.add.same" || req.KPIndex != 2)) ||
			(req.RetryFocus == "regroup" && req.ConceptID == "arith.add.four_digit" && req.KPIndex == 2) {
			req.RetryFocus = ""
		}
		if req.ClientSeq < 0 {
			req.ClientSeq = 0
		}
		if req.PendingQuestion != nil {
			req.PendingQuestion.Question = strings.TrimSpace(req.PendingQuestion.Question)
			if req.PendingQuestion.Question == "" {
				req.PendingQuestion = nil
			} else if len(req.PendingQuestion.Question) > 4000 {
				req.PendingQuestion.Question = req.PendingQuestion.Question[:4000]
			}
		}
		if len(req.Draft) > 200 {
			req.Draft = req.Draft[:200]
		}
		if req.PendingQuestion == nil {
			req.Draft = ""
			req.VisualDraft = nil
		} else {
			req.VisualDraft = sanitizeGrade4VisualDraft(req.ConceptID, req.PendingQuestion, req.VisualDraft)
		}
		if req.KPIndex == 0 && req.Answered == 0 && req.PendingQuestion == nil {
			writeJSON(w, map[string]any{"saved": false})
			return
		}
		store, err := s.loadGrade4LessonStore(id)
		if err != nil {
			writeError(w, "Could not load saved lesson position.", http.StatusInternalServerError)
			return
		}
		prev := store.Concepts[req.ConceptID]
		samePosition := grade4SameLessonEdit(prev, &req)
		// A next question arriving after another tab's edit is still part
		// of the earlier grade, even when its write has the highest sequence.
		continuation := samePosition && prev.PendingQuestion == nil
		delayed := req.ClientSeq > 0 && req.ClientSeq <= store.MaxSeq &&
			(store.ActiveConcept != req.ConceptID || (prev != nil && prev.ClientSeq < store.MaxSeq))
		if delayed && !samePosition {
			resp := map[string]any{"saved": false, "stale": true}
			if store.ActiveConcept != "" && store.Concepts[store.ActiveConcept] != nil {
				resp["state"] = store.Concepts[store.ActiveConcept]
			}
			writeJSON(w, resp)
			return
		}
		if prev != nil {
			if prev.Cleared {
				if req.ClientSeq > 0 && prev.ClientSeq > 0 && req.ClientSeq <= prev.ClientSeq {
					writeJSON(w, map[string]any{"saved": false, "stale": true})
					return
				}
			} else {
				posRegressed := req.KPIndex < prev.KPIndex ||
					(req.KPIndex == prev.KPIndex && req.Answered < prev.Answered) ||
					(req.KPIndex == prev.KPIndex && req.Answered == prev.Answered && req.Correct < prev.Correct)
				seqRegressed := req.ClientSeq > 0 && prev.ClientSeq > 0 && req.ClientSeq < prev.ClientSeq
				if posRegressed || seqRegressed {
					writeJSON(w, map[string]any{"saved": false, "stale": true, "state": prev})
					return
				}
			}
			if req.ClientSeq == 0 && prev.ClientSeq > 0 {
				req.ClientSeq = prev.ClientSeq
			}
		}
		req.Cleared = false
		req.RoundFinished = false
		req.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		savedRec := req
		store.Concepts[req.ConceptID] = &savedRec
		if req.ClientSeq > store.MaxSeq {
			store.MaxSeq = req.ClientSeq
		}
		if !delayed && !continuation && (req.ClientSeq > 0 || store.MaxSeq == 0 || store.ActiveConcept == "" || store.ActiveConcept == req.ConceptID) {
			store.ActiveConcept = req.ConceptID
		}
		if err := s.saveGrade4LessonStore(id, store); err != nil {
			writeError(w, "Could not save lesson state.", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"saved": true, "state": req})
	case http.MethodDelete:
		wantConcept := strings.TrimSpace(r.URL.Query().Get("concept"))
		var reqSeq int64
		if rawSeq := strings.TrimSpace(r.URL.Query().Get("client_seq")); rawSeq != "" {
			if parsed, perr := strconv.ParseInt(rawSeq, 10, 64); perr == nil && parsed > 0 {
				reqSeq = parsed
			}
		}
		store, err := s.loadGrade4LessonStore(id)
		if err != nil {
			writeError(w, "Could not load saved lesson position.", http.StatusInternalServerError)
			return
		}
		tombConcept := wantConcept
		if tombConcept == "" {
			tombConcept = store.ActiveConcept
		}
		if tombConcept == "" {
			if reqSeq == 0 && store.MaxSeq == 0 && len(store.Concepts) == 0 {
				_ = s.repo.DeleteServerSession(grade4LessonBookmark, id)
			}
			writeJSON(w, map[string]any{"cleared": true})
			return
		}
		prev := store.Concepts[tombConcept]
		if wantConcept != "" && prev == nil {
			if reqSeq == 0 {
				if store.ActiveConcept != "" && store.ActiveConcept != wantConcept {
					writeJSON(w, map[string]any{"cleared": false})
					return
				}
			} else if wantConcept == productConcept || s.eng.GetDAG().Concept(wantConcept) == nil {
				writeJSON(w, map[string]any{"cleared": false})
				return
			}
		}
		if reqSeq > 0 && prev != nil && reqSeq < prev.ClientSeq {
			writeJSON(w, map[string]any{"cleared": false, "stale": true})
			return
		}
		tombSeq := reqSeq
		if prev != nil && prev.ClientSeq > tombSeq {
			tombSeq = prev.ClientSeq
		}
		if tombSeq > 0 {
			finished := wantConcept != "" && reqSeq > 0 && r.URL.Query().Get("round") == "finished"
			// An acknowledgment retried tomorrow must retain the original day.
			if prev != nil && prev.Cleared && prev.ClientSeq == tombSeq && finished {
				writeJSON(w, map[string]any{"cleared": true})
				return
			}
			store.Concepts[tombConcept] = &grade4LessonBookmarkState{
				ConceptID:     tombConcept,
				ClientSeq:     tombSeq,
				Cleared:       true,
				RoundFinished: finished,
				UpdatedAt:     time.Now().UTC().Format(time.RFC3339),
			}
			if tombSeq > store.MaxSeq {
				store.MaxSeq = tombSeq
			}
		} else {
			delete(store.Concepts, tombConcept)
		}
		if store.ActiveConcept == tombConcept {
			store.ActiveConcept = ""
		}
		if err := s.saveGrade4LessonStore(id, store); err != nil {
			writeError(w, "Could not save the end of the lesson.", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"cleared": true})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// Require the same authenticated learner on every placement operation.
// Keep duplicate Begin clicks and a late answer from racing /goal/plan.
func (s *Server) familyPlacement(next http.HandlerFunc) http.HandlerFunc {
	return s.authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		s.grade4PlacementMu.Lock()
		defer s.grade4PlacementMu.Unlock()
		next(w, r)
	})
}

func (s *Server) familyPlacementID(id string) (string, error) {
	local, ok := s.repo.(interface{ LatestDiagnosticID(string) (string, error) })
	if !ok {
		return "", nil
	}
	return local.LatestDiagnosticID(id)
}

// A saved activity is a continuation, not an alternate recommendation.
// Keep the native head intact and never include IDs, grades, solutions,
// typed answers or a private method on the arrival screen.
type familyHome struct {
	Resume        string `json:"resume,omitempty"`
	Href          string `json:"href,omitempty"`
	Title         string `json:"title,omitempty"`
	Lit           bool   `json:"lit,omitempty"`
	Waiting       bool   `json:"waiting,omitempty"`
	Guided        bool   `json:"guided,omitempty"`
	FollowupSkill string `json:"followup_skill,omitempty"`
	FollowupPrior string `json:"followup_prior,omitempty"`
}

func latestVerifiedLanternPrior(rows []storage.AttemptEntry, nextDim quiz.LanternDimension) quiz.LanternDimension {
	ev := quiz.EvidenceForLantern(rows)
	var bestDim quiz.LanternDimension
	var bestRow storage.AttemptEntry
	for _, d := range []quiz.LanternDimension{quiz.Calculation, quiz.Reasoning, quiz.Application} {
		if d == nextDim {
			continue
		}
		row := ev[d]
		if !row.Correct {
			continue
		}
		if bestDim == "" || quiz.NewerAttempt(row, bestRow) {
			bestDim = d
			bestRow = row
		}
	}
	return bestDim
}

func (s *Server) writeFamilyHome(w http.ResponseWriter, id string, rec scheduler.RecommendationResponse) {
	w.Header().Set("Cache-Control", "private, no-store")
	view, err := s.homeFor(id, rec.Primary)
	if err != nil {
		writeError(w, "We could not reopen your work. Please try again.", 503)
		return
	}
	writeJSON(w, struct {
		scheduler.RecommendationResponse
		Family familyHome `json:"family"`
	}{rec, view})
}

func (s *Server) homeFor(id string, head *scheduler.Recommendation) (familyHome, error) {
	s.grade4QuizMu.Lock()
	defer s.grade4QuizMu.Unlock()
	view, _, _, err := s.homeForLocked(id, head, true)
	return view, err
}

// homeForLocked resolves the immediate Home resume action using the same rules
// for both live Learn (/api/next) and read-only parent reporting. Callers hold
// grade4QuizMu. Pass clearIneligible=false from report callers so inspecting
// progress never mutates saved bookmarks or quiz sessions.
func (s *Server) homeForLocked(id string, head *scheduler.Recommendation, clearIneligible bool) (familyHome, string, string, error) {
	var view familyHome
	p, err := s.productPage(id)
	if err != nil {
		return view, "", "", err
	}
	view.Lit = p.Wall23Done || p.Step == "wall23-done" || p.Step == "done" || p.Step == "transfer-done" || p.Step == "context-done" || p.Step == "stretch-done"
	if clearIneligible {
		active, err := s.loadFamilyQuiz(id)
		if errors.Is(err, errQuizBookmark) {
			// The normal quiz opener owns recovery of a damaged bookmark.
			view.Resume, view.Href = "quiz", "/goals?quiz=1&resume=1"
			return view, "", "", nil
		}
		if err != nil {
			return view, "", "", err
		}
		if active != nil {
			view.Resume, view.Href = "quiz", "/goals?quiz=1&resume=1"
			if check := active.Lantern; check != nil {
				view.Guided = check.Guided
				if !check.Mixed {
					view.Resume, view.Href = "lesson", lanternCheckHref+"&resume=1"
				}
			} else {
				view.Guided = productPractice(active) != nil
			}
			return view, "", "", nil
		}
	} else if s.grade4 && id != "" {
		s.mu.Lock()
		live := s.liveQuizSessionLocked(id)
		s.mu.Unlock()
		if live != nil {
			view.Resume, view.Href = "quiz", "/goals?quiz=1&resume=1"
			if check := live.Lantern; check != nil {
				view.Guided = check.Guided
				if !check.Mixed {
					view.Resume, view.Href = "lesson", lanternCheckHref+"&resume=1"
				}
			} else {
				view.Guided = productPractice(live) != nil
			}
			return view, "", "", nil
		}
		if _, _, found, err := s.repo.GetServerSession(storage.QuizBookmark, id); err != nil {
			return view, "", "", err
		} else if found {
			view.Resume, view.Href = "quiz", "/goals?quiz=1&resume=1"
			return view, "", "", nil
		}
	}
	seen, err := s.lanternSeen(id)
	if err != nil {
		return view, "", "", err
	}
	pending, err := s.pendingFamilyReview(id, seen)
	if err != nil {
		return view, "", "", err
	}
	if pending != nil {
		view.Resume, view.Href = "review", "/review?resume=1"
		return view, "", "", nil
	}
	if pendingG4, err := s.pendingGrade4ReviewState(id, clearIneligible); err != nil {
		return view, "", "", err
	} else if pendingG4 != nil {
		view.Resume, view.Href = "review", "/review?resume=1"
		return view, "", "", nil
	}
	if sid, err := s.familyPlacementID(id); err != nil {
		return view, "", "", err
	} else if sid != "" {
		view.Resume, view.Href = "placement", "/onboard"
		return view, "", "", nil
	}
	if dim, err := s.pendingLessonCheck(id, head, seen); err != nil {
		return view, "", "", err
	} else if dim != "" {
		view.Resume, view.Href = "followup", lanternCheckHref
		view.FollowupSkill = string(dim)
		if rows, rerr := s.repo.GetAttemptsForStudent(id); rerr == nil {
			if prior := latestVerifiedLanternPrior(rows, dim); prior != "" {
				view.FollowupPrior = string(prior)
			}
		}
		return view, productConcept, "Two-digit multiplication", nil
	}
	if head == nil || head.ID == "diagnostic" || head.ID == "paused" {
		return view, "", "", nil
	}
	if head.Kind == scheduler.KindReview && head.ConceptID == productConcept {
		next, err := quiz.ReviewProduct(s.repo, id)
		view.Waiting = next == nil
		return view, "", "", err
	}
	quiet := head.ID == "graph" && s.grade4 && head.Badge != "A good place to pause"
	if !quiet && head.Kind != scheduler.KindPractice && head.Kind != scheduler.KindLearn {
		return view, "", "", nil
	}
	resumeConceptID := ""
	resumeTitle := ""
	switch p.Step {
	case "", "return", "quiz", "pause", "done", "wall23-done", "context-done", "transfer-done", "stretch-done":
	default:
		// Continue a live, eligible wall even when the next new lesson
		// has changed. Never displace a due review, quiz or prerequisite.
		if head.ConceptID == productConcept {
			view.Resume, view.Href = "practice", head.Action.Href
			resumeConceptID, resumeTitle = productConcept, "Two-digit multiplication"
		} else if head.Kind == scheduler.KindLearn || head.Reason != scheduler.ReasonPrerequisite {
			// A new lesson may itself be a prerequisite for a later
			// topic. Eligibility tells us whether this wall is locked.
			el, err := s.eng.EligibilityFor(id, productConcept)
			if err != nil {
				return view, "", "", err
			}
			if el.Eligible && !s.grade4HasIndependentMastery(id, productConcept) && el.State != "due_for_review" && !s.eng.IsGrade4ConceptCooledDown(id, productConcept) {
				view.Resume, view.Href = "practice", productLearnHref
				resumeConceptID, resumeTitle = productConcept, "Two-digit multiplication"
			}
		}
	}
	if view.Resume == "" {
		var candidates []*grade4LessonBookmarkState
		if quiet {
			candidates, err = s.quietGrade4Bookmarks(id)
		} else {
			s.grade4LessonMu.Lock()
			var st *grade4LessonBookmarkState
			st, err = s.loadGrade4LessonForHome(id, head.ConceptID, head.Kind == scheduler.KindPractice && head.Reason == scheduler.ReasonPrerequisite)
			s.grade4LessonMu.Unlock()
			if st != nil && (st.ConceptID == head.ConceptID || st.KPIndex > 0 || st.Answered > 0 || strings.TrimSpace(st.Draft) != "" || st.VisualDraft != nil) {
				candidates = append(candidates, st)
			}
		}
		if err != nil {
			return view, "", "", err
		}
		for _, st := range candidates {
			el, err := s.eng.EligibilityFor(id, st.ConceptID)
			if err != nil {
				return view, "", "", err
			}
			indMastered := s.grade4HasIndependentMastery(id, st.ConceptID)
			if el.Eligible && !indMastered && el.State != "due_for_review" {
				// Respect engine cooldown: let Next up offer the scheduled
				// alternative instead of trapping the learner on a cooled
				// bookmark, while keeping the saved bookmark intact in storage.
				if !s.eng.IsGrade4ConceptCooledDown(id, st.ConceptID) {
					view.Resume = "study"
					view.Href = "/learn?concept=" + st.ConceptID
					resumeConceptID = st.ConceptID
					if c := s.eng.GetDAG().Concept(st.ConceptID); c != nil {
						view.Title = c.Label
						resumeTitle = c.Label
					}
					if resumeTitle == "" {
						resumeTitle = st.ConceptID
					}
					break
				}
			} else if clearIneligible && !quiet {
				s.grade4LessonMu.Lock()
				store, storeErr := s.loadGrade4LessonStore(id)
				if storeErr == nil && store != nil {
					cur := store.Concepts[st.ConceptID]
					if cur != nil && !cur.Cleared {
						if cur.ClientSeq > 0 {
							store.Concepts[st.ConceptID] = &grade4LessonBookmarkState{
								ConceptID: st.ConceptID,
								ClientSeq: cur.ClientSeq,
								Cleared:   true,
								UpdatedAt: time.Now().UTC().Format(time.RFC3339),
							}
							if cur.ClientSeq > store.MaxSeq {
								store.MaxSeq = cur.ClientSeq
							}
						} else {
							delete(store.Concepts, st.ConceptID)
						}
						if store.ActiveConcept == st.ConceptID {
							store.ActiveConcept = ""
						}
						_ = s.saveGrade4LessonStore(id, store)
					}
				}
				s.grade4LessonMu.Unlock()
			}
		}
	}
	return view, resumeConceptID, resumeTitle, nil
}
