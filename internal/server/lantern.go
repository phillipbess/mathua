package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/generator/arithmetic"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/storage"
)

// This bookmark holds only the current teaching prompt. All of these
// prompts are practice. Only assessments can add independent quiz evidence.
const lanternBookmark = quiz.LanternBookmark

const (
	maxLanternCountLen = 64

	maxLanternMethodLen = 280
)

func knownProduct(facts map[string]storage.AttemptEntry, a, b int) bool {
	return quiz.LatestTableFact(facts, a, b).Correct
}

func latestSum(rows []storage.AttemptEntry, a, b int) storage.AttemptEntry {
	var latest storage.AttemptEntry
	for _, r := range rows {
		if r.Source != "quiz" || !quiz.NewerAttempt(r, latest) {
			continue
		}
		if !strings.HasPrefix(r.ConceptID, "arith.add.") && r.ConceptID != productConcept {
			continue
		}
		if quiz.ComparableLanternSum(r.Question, a, b, r.ConceptID == "arith.add.triple") {
			latest = r
		}
	}
	return latest
}

func formatQuizEvidence(label string, entry storage.AttemptEntry) string {
	if label != "" {
		return fmt.Sprintf("%s (%s): %s -> %s", label, entry.ConceptID, entry.Question, entry.Answer)
	}
	return fmt.Sprintf("%s: %s -> %s", entry.ConceptID, entry.Question, entry.Answer)
}

type lanternItemRecord struct {
	MethodAt int64  `json:"method_at,omitempty"`
	Done     bool   `json:"done,omitempty"`
	First    string `json:"first,omitempty"`
	Assisted bool   `json:"assisted,omitempty"`
	Hint     bool   `json:"hint,omitempty"`
	Repaired bool   `json:"repaired,omitempty"`
	Method   string `json:"method,omitempty"`
}

// The cursor records the teaching prompt, never a pass for a prerequisite.
type lanternPage struct {
	Scratch         *quiz.LanternScratch         `json:"scratch,omitempty"`
	Previous        []string                     `json:"previous_walls,omitempty"`
	Stretch         *quiz.ProductTask            `json:"stretch_plan,omitempty"`
	Result          string                       `json:"result,omitempty"`
	AssessmentHref  string                       `json:"assessment_href,omitempty"`
	AssessmentLabel string                       `json:"assessment_label,omitempty"`
	Revision        uint64                       `json:"revision,omitempty"`
	CheckedFact6    int64                        `json:"checked_fact6,omitempty"`
	CheckedTens     int64                        `json:"checked_tens,omitempty"`
	Step            string                       `json:"step"`
	First           string                       `json:"first,omitempty"`
	Draft           string                       `json:"draft,omitempty"`
	Method          string                       `json:"method,omitempty"`
	HintShown       bool                         `json:"hint_shown,omitempty"`
	Reason          string                       `json:"reason,omitempty"`
	Evidence        []string                     `json:"evidence,omitempty"`
	NextHref        string                       `json:"next_href,omitempty"`
	NextLabel       string                       `json:"next_label,omitempty"`
	Rows            int                          `json:"rows,omitempty"`
	Width           int                          `json:"width,omitempty"`
	Assisted        bool                         `json:"assisted,omitempty"`
	Repaired        bool                         `json:"repaired,omitempty"`
	ExampleShown    bool                         `json:"example_shown,omitempty"`
	Wall23Done      bool                         `json:"wall23_done,omitempty"`
	Wall23First     string                       `json:"wall23_first,omitempty"`
	Wall23Assisted  bool                         `json:"wall23_assisted,omitempty"`
	Wall23Repaired  bool                         `json:"wall23_repaired,omitempty"`
	Items           map[string]lanternItemRecord `json:"items,omitempty"`
}

type lanternSelection struct {
	step     string
	reason   string
	evidence []string
}

type wallCheck struct {
	step        string
	rows, width int
}

var wallFacts = []wallCheck{{"groups", 3, 4}, {"fact2", 6, 2}, {"fact3", 6, 3}, {"fact4", 6, 4}, {"fact6", 6, 6}}

func lanternItemKey(step string) string {
	switch step {
	case "stretch", "stretch-done":
		return "stretch"
	case "amber", "total":
		return "guided24"
	case "independent", "done":
		return "independent26"
	case "transfer", "transfer-done":
		return "transfer24"
	case "context", "context-done":
		return "context22"
	case "wall23", "wall23-meaning", "wall23-amber", "wall23-total", "wall23-done":
		return "wall23"
	default:
		return ""
	}
}

func isNumericLanternStep(step string) bool {
	switch step {
	case "pair4", "pair3", "tens", "check4", "check3",
		"amber", "total", "independent", "transfer", "context", "stretch",
		"check-7x4", "check-7x20", "check-combine7",
		"wall23", "wall23-amber", "wall23-total":
		return true
	}
	for _, f := range wallFacts {
		if step == f.step || step == "retry-"+f.step {
			return true
		}
	}
	return false
}

func isHintableLanternStep(step string) bool {
	return step == "independent" || step == "transfer" || step == "context" || step == "stretch"
}

func (p *lanternPage) upsertItem(key string, fn func(*lanternItemRecord)) {
	if key == "" {
		return
	}
	if p.Items == nil {
		p.Items = map[string]lanternItemRecord{}
	}
	rec := p.Items[key]
	fn(&rec)
	p.Items[key] = rec
}

func (p *lanternPage) itemDone(key string) bool {
	if p == nil || p.Items == nil {
		return false
	}
	return p.Items[key].Done
}

func (p *lanternPage) resetItemState() {
	p.Scratch = nil
	p.First = ""
	p.Draft = ""
	p.Method = ""
	p.Assisted = false
	p.HintShown = false
	p.Revision = 0
	p.Repaired = false
	p.Reason = ""
	p.Evidence = nil
	p.NextHref = ""
	p.NextLabel = ""
}

func latestProduct(rows []storage.AttemptEntry, a, b int, quizOnly bool) storage.AttemptEntry {
	var latest storage.AttemptEntry
	for _, r := range rows {
		if (quizOnly && r.Source != "quiz") || r.ConceptID != productConcept || !quiz.NewerAttempt(r, latest) {
			continue
		}
		if x, y, ok := quiz.LanternProduct(r.Question); ok && x == min(a, b) && y == max(a, b) {
			latest = r
		}
	}
	return latest
}

// latestNonDiagnosticProduct matches completed Lantern practice, quiz or review
// attempts on a×b without letting an initial placement diagnostic probe lock a
// learner out of Lantern instruction.
func latestNonDiagnosticProduct(rows []storage.AttemptEntry, a, b int) storage.AttemptEntry {
	var latest storage.AttemptEntry
	for _, r := range rows {
		if r.Source == "diagnostic" || r.ConceptID != productConcept || !quiz.NewerAttempt(r, latest) {
			continue
		}
		if x, y, ok := quiz.LanternProduct(r.Question); ok && x == min(a, b) && y == max(a, b) {
			latest = r
		}
	}
	return latest
}

// A single identifiable current local-day starting check that probed the
// target can omit directly demonstrated warm-up components. Unrelated work
// outside multiplication is ignored without refreshing the placement clock.
// Do not merge placement into quiz evidence; any relevant multiplication
// practice, help, quiz attempt, contradiction, unknown/stale/future timing or
// mixed diagnostic session keeps every warm-up protected under regular quiz rules.
func startingWallChecks(rows []storage.AttemptEntry) map[string]bool {
	return startingWallChecksAt(rows, time.Now())
}

func startingWallChecksAt(rows []storage.AttemptEntry, now time.Time) map[string]bool {
	if len(rows) == 0 {
		return nil
	}
	loc := now.Location()
	if loc == nil {
		loc = time.Local
	}
	ny, nm, nd := now.In(loc).Date()
	var diagSession string
	var target bool
	groups := map[[2]int]bool{}
	allGroupsCorrect := true
	done := map[string]bool{}
	for _, r := range rows {
		if r.Source != "diagnostic" {
			if r.ConceptID == "" || strings.HasPrefix(r.ConceptID, "arith.mult.") {
				return nil
			}
			continue
		}
		if r.SessionID == "" {
			return nil
		}
		if diagSession == "" {
			diagSession = r.SessionID
		} else if r.SessionID != diagSession {
			return nil
		}
		if r.Timestamp.IsZero() || r.Timestamp.After(now) {
			return nil
		}
		ry, rm, rd := r.Timestamp.In(loc).Date()
		if ry != ny || rm != nm || rd != nd {
			return nil
		}
		q := r.Question
		switch r.ConceptID {
		case productConcept:
			target = true
			continue
		case "arith.mult.concept":
			if !strings.Contains(q, " groups of ") {
				return nil
			}
			q = strings.Replace(q, " groups of ", " × ", 1)
		case "arith.mult.tables", "arith.mult.2_5_10":
		default:
			continue
		}
		a, b, ok := quiz.LanternFactors(q)
		if !ok || min(a, b) < 2 {
			continue
		}
		if r.ConceptID == "arith.mult.concept" {
			allGroupsCorrect = allGroupsCorrect && r.Correct
			groups[[2]int{a, b}] = true
		}
		for _, f := range wallFacts {
			if f.step != "groups" && (a == f.rows && b == f.width || a == f.width && b == f.rows) {
				// A conflicting answer calls for a check in either order.
				prior, seen := done[f.step]
				done[f.step] = r.Correct && (!seen || prior)
			}
		}
	}
	if !target {
		return nil
	}
	done["groups"] = len(groups) >= 2 && allGroupsCorrect
	return done
}

// Check only the missing components of this worked example. The lesson
// bookmark skips questions already handled in this sitting, including on reload.
func (s *Server) nextWallCheck(rows []storage.AttemptEntry, after string) string {
	return s.nextWallCheckAt(rows, after, time.Now())
}

func (s *Server) nextWallCheckAt(rows []storage.AttemptEntry, after string, now time.Time) string {
	facts := quiz.TableEvidence(rows)
	groups := quiz.LatestGrouping(rows)
	checked := startingWallChecksAt(rows, now)
	for _, f := range wallFacts {
		if after != "" {
			if f.step == after {
				after = ""
			}
			continue
		}
		if checked[f.step] {
			continue
		}
		if f.step == "groups" {
			if !groups.Correct {
				return f.step
			}
			continue
		}
		if !knownProduct(facts, f.rows, f.width) {
			return f.step
		}
	}
	tens := latestProduct(rows, 6, 20, true)
	if tens.Correct {
		return "amber"
	}
	if tens.Question == "" {
		return "tens"
	}
	if s.countedTens(tens.Answer) {
		return "units"
	}
	return "bundles"
}

func selectGuidedAmber(rows []storage.AttemptEntry) lanternSelection {
	facts := quiz.TableEvidence(rows)
	f6x4 := quiz.LatestTableFact(facts, 6, 4)
	p6x20 := latestProduct(rows, 6, 20, true)
	var evidence []string
	if f6x4.Correct {
		evidence = append(evidence, formatQuizEvidence("6×4", f6x4))
	}
	if p6x20.Correct {
		evidence = append(evidence, formatQuizEvidence("6×20", p6x20))
	}
	reason := "Try breaking 6 × 24 into tens and ones with a guide."
	if f6x4.Correct && p6x20.Correct {
		reason = "6 × 4 and 6 × 20 are ready for guided practice on 6 × 24."
	}
	return lanternSelection{
		step:     "amber",
		reason:   reason,
		evidence: evidence,
	}
}

func selectDirectIndependent(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if page.itemDone("independent26") || page.Step == "done" {
		return lanternSelection{}, false
	}
	if latestProduct(rows, 6, 26, false).Question != "" {
		return lanternSelection{}, false
	}
	facts := quiz.TableEvidence(rows)
	p24 := latestProduct(rows, 6, 24, true)
	p20 := latestProduct(rows, 6, 20, true)
	f6 := quiz.LatestTableFact(facts, 6, 6)
	if !p24.Correct || !p20.Correct || !f6.Correct {
		return lanternSelection{}, false
	}
	return lanternSelection{
		step:   "independent",
		reason: "6 × 24, 6 × 20 and 6 × 6 are ready, so try 6 × 26 on your own.",
		evidence: []string{
			formatQuizEvidence("6×24", p24),
			formatQuizEvidence("6×20", p20),
			formatQuizEvidence("6×6", f6),
		},
	}, true
}

func selectIndependentAfterGuided(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if !page.itemDone("guided24") || page.itemDone("independent26") || page.Step == "done" {
		return lanternSelection{}, false
	}
	if latestProduct(rows, 6, 26, false).Question != "" {
		return lanternSelection{}, false
	}
	facts := quiz.TableEvidence(rows)
	f6x6 := quiz.LatestTableFact(facts, 6, 6)
	p6x20 := latestProduct(rows, 6, 20, true)
	if !f6x6.Correct || !p6x20.Correct {
		return lanternSelection{}, false
	}
	return lanternSelection{
		step:   "independent",
		reason: "6 × 6 and 6 × 20 are ready, so try 6 × 26 on your own.",
		evidence: []string{
			formatQuizEvidence("6×6", f6x6),
			formatQuizEvidence("6×20", p6x20),
		},
	}, true
}

func selectTransfer7x24(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if page.itemDone("transfer24") || page.Step == "transfer-done" {
		return lanternSelection{}, false
	}
	if latestProduct(rows, 7, 24, false).Question != "" {
		return lanternSelection{}, false
	}
	facts := quiz.TableEvidence(rows)
	f7x4 := quiz.LatestTableFact(facts, 7, 4)
	p7x20 := latestProduct(rows, 7, 20, true)
	sum := latestSum(rows, 140, 28)
	if !f7x4.Correct || !p7x20.Correct || !sum.Correct {
		return lanternSelection{}, false
	}
	return lanternSelection{
		step:   "transfer",
		reason: "7 × 4, 7 × 20 and combining subtotals are ready for 7 × 24.",
		evidence: []string{
			formatQuizEvidence("7×4", f7x4),
			formatQuizEvidence("7×20", p7x20),
			formatQuizEvidence("Combining", sum),
		},
	}, true
}

func selectSmallerTransferCheck(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if page.itemDone("transfer24") || page.Step == "transfer-done" {
		return lanternSelection{}, false
	}
	if latestProduct(rows, 7, 24, false).Question != "" {
		return lanternSelection{}, false
	}
	facts := quiz.TableEvidence(rows)
	f7x4 := quiz.LatestTableFact(facts, 7, 4)
	p7x20 := latestProduct(rows, 7, 20, true)
	sum := latestSum(rows, 140, 28)
	switch {
	case !f7x4.Correct && p7x20.Correct && sum.Correct:
		return lanternSelection{
			step:     "check-7x4",
			reason:   "7 × 20 and combining subtotals are ready. Check 7 × 4 first before trying 7 × 24.",
			evidence: []string{formatQuizEvidence("7×20", p7x20), formatQuizEvidence("Combining", sum)},
		}, true
	case f7x4.Correct && !p7x20.Correct && sum.Correct:
		return lanternSelection{
			step:     "check-7x20",
			reason:   "7 × 4 and combining subtotals are ready. Check 7 × 20 first before trying 7 × 24.",
			evidence: []string{formatQuizEvidence("7×4", f7x4), formatQuizEvidence("Combining", sum)},
		}, true
	case f7x4.Correct && p7x20.Correct && !sum.Correct:
		return lanternSelection{
			step:     "check-combine7",
			reason:   "7 × 4 and 7 × 20 are ready. Check 140 + 28 first before trying 7 × 24.",
			evidence: []string{formatQuizEvidence("7×4", f7x4), formatQuizEvidence("7×20", p7x20)},
		}, true
	default:
		return lanternSelection{}, false
	}
}

func selectContext6x22(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if page.itemDone("context22") || page.Step == "context-done" {
		return lanternSelection{}, false
	}
	if latestProduct(rows, 6, 22, false).Question != "" {
		return lanternSelection{}, false
	}
	facts := quiz.TableEvidence(rows)
	p6x20 := latestProduct(rows, 6, 20, true)
	f6x2 := quiz.LatestTableFact(facts, 6, 2)
	sum := latestSum(rows, 120, 12)
	if !p6x20.Correct || !f6x2.Correct || !sum.Correct {
		return lanternSelection{}, false
	}
	return lanternSelection{
		step:   "context",
		reason: "6 × 20, 6 × 2 and combining subtotals are ready for this lamp story.",
		evidence: []string{
			formatQuizEvidence("6×20", p6x20),
			formatQuizEvidence("6×2", f6x2),
			formatQuizEvidence("Combining", sum),
		},
	}, true
}

func (s *Server) selectFreshStep(rows []storage.AttemptEntry, page *lanternPage) lanternSelection {
	baseStep := s.nextWallCheck(rows, "")
	if baseStep == "groups" {
		return lanternSelection{step: baseStep}
	}
	if sel, ok := selectDirectIndependent(rows, page); ok {
		return sel
	}
	if baseStep == "amber" && !page.itemDone("guided24") && !page.itemDone("independent26") {
		return selectGuidedAmber(rows)
	}
	if sel, ok := selectTransfer7x24(rows, page); ok {
		return sel
	}
	if sel, ok := selectContext6x22(rows, page); ok {
		return sel
	}
	if sel, ok := selectSmallerTransferCheck(rows, page); ok {
		return sel
	}
	if baseStep == "amber" {
		return selectGuidedAmber(rows)
	}
	return lanternSelection{step: baseStep}
}

func (s *Server) selectNextTransferStep(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if sel, ok := selectDirectIndependent(rows, page); ok {
		return sel, true
	}
	if sel, ok := selectIndependentAfterGuided(rows, page); ok {
		return sel, true
	}
	if sel, ok := selectTransfer7x24(rows, page); ok {
		return sel, true
	}
	if sel, ok := selectContext6x22(rows, page); ok {
		return sel, true
	}
	return lanternSelection{}, false
}

func (s *Server) selectUnlockedFromPause(rows []storage.AttemptEntry, page *lanternPage) (lanternSelection, bool) {
	if sel, ok := selectDirectIndependent(rows, page); ok {
		return sel, true
	}
	if sel, ok := selectIndependentAfterGuided(rows, page); ok {
		return sel, true
	}
	if s.nextWallCheck(rows, "") == "amber" && !page.itemDone("guided24") && !page.itemDone("independent26") {
		return selectGuidedAmber(rows), true
	}
	if sel, ok := selectTransfer7x24(rows, page); ok {
		return sel, true
	}
	if sel, ok := selectContext6x22(rows, page); ok {
		return sel, true
	}
	return lanternSelection{}, false
}

func pauseReasonForCheck(step string) string {
	switch step {
	case "check-7x4":
		return "You checked the fours. We’ll save the next wall for later."
	case "check-7x20":
		return "You checked the tens. We’ll save the next wall for later."
	case "check-combine7":
		return "You checked how to add the parts. We’ll save the next wall for later."
	default:
		return "Let’s come back to this wall after a little more practice."
	}
}

func (s *Server) countedTens(answer string) bool {
	p := arithmetic.MultiplicationProblem(6, 2)
	return s.eng.GradeAnswerForQuestion(productConcept, p.Question, p.Answer, answer).Correct
}

func (s *Server) countedAddedOnes(answer string) bool {
	return s.eng.GradeAnswerForQuestion(productConcept, "120 + 3 = ?", "123", answer).Correct
}

// Derive display dimensions from the same authored prompt used for grading.
func (p lanternPage) display() lanternPage {
	p.Scratch = nil
	p.Stretch = nil
	p.Previous = nil
	if p.Step == "stretch" || p.Step == "stretch-done" {
		p.Reason, p.Evidence = "", nil
	}
	switch p.Step {
	case "wall23", "wall23-meaning", "wall23-amber", "wall23-total", "wall23-done":
		p.Rows = 6
		p.Width = 23
		return p
	case "independent":
		p.Rows = 6
		p.Width = 26
		return p
	case "transfer":
		p.Rows = 7
		p.Width = 24
		return p
	case "context":
		p.Rows = 6
		p.Width = 22
		return p
	case "check-7x4":
		p.Rows = 7
		p.Width = 4
		return p
	case "check-7x20":
		p.Rows = 7
		p.Width = 20
		return p
	}
	for _, f := range wallFacts {
		if p.Step == f.step || p.Step == "model-"+f.step || p.Step == "retry-"+f.step {
			p.Rows = f.rows
			p.Width = f.width
		}
	}
	return p
}

func (s *Server) saveLanternPage(id string, page lanternPage) error {
	saved, err := json.Marshal(page)
	if err != nil {
		return err
	}
	return s.repo.UpsertServerSession(lanternBookmark, id, string(saved), "")
}

func (s *Server) reviewDueReason(id string) (bool, string) {
	rec, err := s.eng.RecommendNext(id, nil)
	if err == nil && rec.Primary != nil && rec.Primary.Kind == "review" {
		return true, "A review is due now, so let’s do that first."
	}
	return false, ""
}

func (s *Server) populateNextAction(id string, page *lanternPage) {
	// Return to the same shelf shown by Learn. Never choose the next concept by
	// matching words in the feedback, which can also bypass a due review.
	page.NextHref, page.NextLabel = "", ""
	if page.Step == "return" {
		if due, reason := s.reviewDueReason(id); due {
			page.Reason = reason
			page.NextHref = "/review"
			page.NextLabel = "Start due review"
		}
	}
}

func (s *Server) lanternPrompt(id string) (lanternPage, []storage.AttemptEntry, error) {
	return s.lanternPromptForMode(id, "")
}

func (s *Server) lanternPromptForMode(id, mode string) (lanternPage, []storage.AttemptEntry, error) {
	var page lanternPage
	if id == "" {
		return page, nil, nil
	}
	if s.quizActive(id) {
		return lanternPage{Step: "quiz"}, nil, nil
	}
	el, err := s.eng.EligibilityFor(id, productConcept)
	if err != nil || !el.Eligible {
		return page, nil, err
	}
	if el.State == "mastered" || el.State == "due_for_review" {
		ret := lanternPage{Step: "return"}
		s.populateNextAction(id, &ret)
		return ret, nil, nil
	}
	rows, err := s.repo.GetAttemptsForStudent(id)
	if err != nil {
		return page, nil, err
	}
	page, err = s.productPageFor(id, rows)
	if err != nil {
		return page, nil, err
	}
	if handled, err := s.selectStretchPage(id, &page, rows); handled || err != nil {
		return page, rows, err
	}
	// Do not show the held-out item or its example again after assessment.
	if latestNonDiagnosticProduct(rows, 26, 6).Question != "" {
		ret := lanternPage{Step: "return"}
		s.populateNextAction(id, &ret)
		return ret, rows, nil
	}
	if page.Step == "wall23-done" && mode == "1" {
		if due, reason := s.reviewDueReason(id); due {
			ret := lanternPage{Step: "return", Reason: reason}
			s.populateNextAction(id, &ret)
			return ret, rows, nil
		}
		page.Wall23Done = true
		if page.Wall23First == "" {
			page.Wall23First = page.First
		}
		if page.Assisted {
			page.Wall23Assisted = true
		}
		if page.Repaired {
			page.Wall23Repaired = true
		}
		page.upsertItem("wall23", func(r *lanternItemRecord) {
			r.Done = true
			if r.First == "" {
				r.First = page.Wall23First
			}
			r.Assisted = r.Assisted || page.Wall23Assisted
			r.Repaired = r.Repaired || page.Wall23Repaired
		})
		page.resetItemState()
		sel := s.selectFreshStep(rows, &page)
		page.Step = sel.step
		page.Reason = sel.reason
		page.Evidence = sel.evidence
		if err := s.saveLanternPage(id, page); err != nil {
			return lanternPage{}, nil, err
		}
		s.populateNextAction(id, &page)
		return page, rows, nil
	}
	if (page.Step == "done" || page.Step == "transfer-done" || page.Step == "context-done") && mode == "1" {
		if due, reason := s.reviewDueReason(id); due {
			ret := lanternPage{Step: "return", Reason: reason}
			s.populateNextAction(id, &ret)
			return ret, rows, nil
		}
		if sel, ok := s.selectNextTransferStep(rows, &page); ok {
			page.resetItemState()
			page.Step = sel.step
			page.Reason = sel.reason
			page.Evidence = sel.evidence
			if err := s.saveLanternPage(id, page); err != nil {
				return lanternPage{}, nil, err
			}
			return page, rows, nil
		}
		if page.Reason == "" {
			page.Reason = "You finished every ready practice wall here for now."
		}
		s.populateNextAction(id, &page)
		return page, rows, nil
	}
	if page.Step == "pause" && mode == "1" {
		if due, reason := s.reviewDueReason(id); due {
			ret := lanternPage{Step: "return", Reason: reason}
			s.populateNextAction(id, &ret)
			return ret, rows, nil
		}
		if sel, ok := s.selectUnlockedFromPause(rows, &page); ok {
			page.resetItemState()
			page.Step = sel.step
			page.Reason = sel.reason
			page.Evidence = sel.evidence
			if err := s.saveLanternPage(id, page); err != nil {
				return lanternPage{}, nil, err
			}
			return page, rows, nil
		}
		if page.Reason == "" {
			page.Reason = "Let’s come back to this wall after a little more practice."
		}
		s.populateNextAction(id, &page)
		return page, rows, nil
	}
	if page.Step == "" {
		if mode == "wall" && latestNonDiagnosticProduct(rows, 23, 6).Question != "" {
			ret := lanternPage{Step: "return"}
			s.populateNextAction(id, &ret)
			return ret, rows, nil
		}
		baseStep := s.nextWallCheck(rows, "")
		if mode == "wall" {
			if baseStep == "amber" && !page.ExampleShown {
				page.Step = "wall23"
				if err := s.saveLanternPage(id, page); err != nil {
					return lanternPage{}, nil, err
				}
			} else if baseStep == "amber" {
				sel := selectGuidedAmber(rows)
				page.Step = sel.step
				page.Reason = sel.reason
				page.Evidence = sel.evidence
			} else {
				page.Step = baseStep
			}
			return page, rows, nil
		}
		sel := s.selectFreshStep(rows, &page)
		if mode == "1" && sel.step == "amber" && !page.ExampleShown {
			page.ExampleShown = true
			if err := s.saveLanternPage(id, page); err != nil {
				return lanternPage{}, nil, err
			}
		}
		page.Step = sel.step
		page.Reason = sel.reason
		page.Evidence = sel.evidence
	}
	s.populateNextAction(id, &page)
	return page, rows, nil
}

func writeInvalidLanternCount(w http.ResponseWriter, page lanternPage) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]any{
		"error":         "Enter one whole number.",
		"invalid_count": true,
		"lantern":       page.display(),
	})
}

func (s *Server) handleLanternGuide(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeError(w, "POST required", 405)
		return
	}
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "student identity required", 401)
		return
	}
	var req struct {
		Step     string  `json:"step"`
		Revision uint64  `json:"revision"`
		Answer   string  `json:"answer"`
		Action   string  `json:"action"`
		Draft    *string `json:"draft"`
		Method   *string `json:"method"`
	}
	if decodeJSON(w, r, &req) != nil {
		writeError(w, "invalid practice response", 400)
		return
	}
	action := strings.TrimSpace(req.Action)
	switch action {
	case "", "answer", "draft", "hint":
	default:
		writeError(w, "invalid practice action", 400)
		return
	}
	if (req.Draft != nil && len(*req.Draft) > maxLanternCountLen) ||
		(req.Method != nil && len([]rune(*req.Method)) > maxLanternMethodLen) {
		writeError(w, "invalid practice response", 400)
		return
	}
	if (action == "" || action == "answer") && strings.TrimSpace(req.Answer) == "" {
		writeError(w, "invalid practice response", 400)
		return
	}
	s.lanternMu.Lock()
	defer s.lanternMu.Unlock()
	page, rows, err := s.lanternPromptForMode(id, "")
	if err != nil {
		writeError(w, "could not read practice", 500)
		return
	}
	if page.Step == "" {
		writeError(w, "lesson unavailable", 409)
		return
	}
	// A late save from before a hint or a miss can name the same step.
	if req.Step != page.Step || ((action == "draft" || page.Step == "stretch") && req.Revision != page.Revision) {
		writeJSON(w, map[string]any{"lantern": s.displayLantern(id, page)})
		return
	}
	if (action == "" || action == "answer") && isNumericLanternStep(page.Step) && !validLanternCount(req.Answer) {
		writeInvalidLanternCount(w, page)
		return
	}
	// A missing field leaves a draft alone. An explicit empty string clears it.
	if req.Method != nil && isHintableLanternStep(page.Step) {
		page.Method = strings.TrimSpace(*req.Method)
		page.upsertItem(lanternItemKey(page.Step), func(rec *lanternItemRecord) {
			if rec.Method != page.Method {
				rec.MethodAt = time.Now().UTC().UnixNano()
			}
			rec.Method = page.Method
		})
	}
	if action == "draft" || action == "hint" {
		if !isNumericLanternStep(page.Step) || (action == "hint" && !isHintableLanternStep(page.Step)) {
			writeError(w, "invalid practice action", 400)
			return
		}
		if req.Draft != nil {
			page.Draft = *req.Draft
		}
		if action == "hint" {
			page.Assisted = true
			page.HintShown = true
			page.Revision++
			page.upsertItem(lanternItemKey(page.Step), func(rec *lanternItemRecord) {
				rec.Assisted = true
				rec.Hint = true
				rec.Method = page.Method
			})
		}
		if err := s.saveLanternPage(id, page); err != nil {
			writeError(w, "could not save practice", 500)
			return
		}
		writeJSON(w, map[string]any{"lantern": s.displayLantern(id, page)})
		return
	}
	// Explanations are navigation only. No model or practice answer enters
	// the native scored submission path.
	correct, ok := s.advanceWall(&page, rows, req.Answer)
	if !ok {
		writeError(w, "invalid practice action", 400)
		return
	}
	if req.Step == page.Step {
		page.Revision++
	} else {
		page.Scratch = nil
	}
	if err := s.saveLanternPage(id, page); err != nil {
		writeError(w, "could not save practice", 500)
		return
	}
	s.populateNextAction(id, &page)
	writeJSON(w, map[string]any{"correct": correct, "lantern": s.displayLantern(id, page)})
}

// A new miss recorded while the guided wall was open needs a fresh check.
// The two IDs remember which quiz misses were already addressed in this
// sitting. They are never taken as independent evidence or used for grades.
func (p *lanternPage) afterGuided(rows []storage.AttemptEntry) {
	p.resetItemState()
	f := quiz.LatestTableFact(quiz.TableEvidence(rows), 6, 6)
	d := latestProduct(rows, 6, 20, true)
	switch {
	case !f.Correct && f.ID != p.CheckedFact6:
		p.Step = "fact6"
		p.Reason = "Check one fact before the next wall."
		p.Evidence = []string{formatQuizEvidence("6×6", f)}
	case !d.Correct && d.ID != p.CheckedTens:
		p.Step = "tens"
		p.Reason = "Check the tens before the next wall."
		p.Evidence = []string{formatQuizEvidence("6×20", d)}
	default:
		p.Step = "independent"
		p.Reason = "The guided wall is complete. Try a different wall on your own."
		if s, ok := selectIndependentAfterGuided(rows, p); ok {
			p.Reason = s.reason
			p.Evidence = s.evidence
		}
	}
}

func (s *Server) advanceWall(page *lanternPage, history []storage.AttemptEntry, answer string) (bool, bool) {
	step := page.Step
	if isNumericLanternStep(step) && !validLanternCount(answer) {
		return false, false
	}
	rows, width := 6, 0
	var next, miss, question, expected string
	var recordFirst, markWall23Repair bool
	switch step {
	case "units":
		if answer != "tens" && answer != "lights" {
			return false, false
		}
		page.Assisted = true
		page.Step = "bundles"
		if answer == "lights" {
			page.Step = "explainTen"
		}
		return answer == "tens", true
	case "bundles", "explainTen", "smaller":
		if answer != "continue" {
			return false, false
		}
		page.Assisted = true
		page.Step = "pause"
		facts := quiz.TableEvidence(history)
		// Never use a previously served product as an unaided repair check.
		// If neither component is known, check one fact instead of guessing.
		for _, candidate := range []struct {
			rows        int
			step, probe string
		}{{4, "check4", "pair4"}, {3, "check3", "pair3"}} {
			if (step == "smaller" && candidate.rows == 4) || latestProduct(history, candidate.rows, 20, false).Question != "" {
				continue
			}
			if knownProduct(facts, candidate.rows, 2) {
				page.Step = candidate.step
				break
			}
			if page.Step == "pause" {
				page.Step = candidate.probe
			}
		}
		return true, true
	case "pair4":
		rows, width, next, miss = 4, 2, "check4", "pause"
	case "pair3":
		rows, width, next, miss = 3, 2, "check3", "pause"
	case "tens":
		width, next, miss = 20, "amber", "bundles"
	case "check4":
		rows, width, next, miss = 4, 20, "amber", "smaller"
	case "check3":
		rows, width, next, miss = 3, 20, "amber", "pause"
	case "amber":
		width, next = 4, "total"
	case "total":
		width, next = 24, "independent"
	case "independent":
		width, next, recordFirst = 26, "done", true
	case "transfer":
		rows, width, next, recordFirst = 7, 24, "transfer-done", true
	case "stretch":
		if page.Stretch == nil || page.Stretch.Rows != page.Rows || page.Stretch.Width != page.Width {
			return false, false
		}
		rows, width, next, recordFirst = page.Rows, page.Width, "stretch-done", true
	case "context":
		rows, width, next, recordFirst = 6, 22, "context-done", true
	case "check-7x4":
		rows, width, next = 7, 4, "pause"
	case "check-7x20":
		rows, width, next = 7, 20, "pause"
	case "check-combine7":
		question, expected, next = "140 + 28 = ?", "168", "pause"
	case "wall23":
		width, next, recordFirst = 23, "wall23-done", true
	case "wall23-meaning":
		if answer != "columns" && answer != "per_row" && answer != "whole_wall" {
			return false, false
		}
		page.Assisted = true
		page.Repaired = true
		if answer == "columns" || answer == "per_row" {
			page.Draft = ""
			page.Step = "wall23-amber"
			return true, true
		}
		return false, true
	case "wall23-amber":
		width, next, markWall23Repair = 3, "wall23-total", true
	case "wall23-total":
		width, next, markWall23Repair = 23, "wall23-done", true
	default:
		for _, f := range wallFacts {
			switch step {
			case f.step:
				rows, width, next, miss = f.rows, f.width, s.nextWallCheck(history, f.step), "model-"+f.step
			case "model-" + f.step:
				if answer != "continue" {
					return false, false
				}
				page.Step = "retry-" + f.step
				return true, true
			case "retry-" + f.step:
				// A six-by-six miss needs a fresh context asking for the
				// entire product before the independent wall.
				if f.step == "fact6" {
					rows, width, next, miss = f.rows, f.width, s.nextWallCheck(history, f.step), "pause"
					break
				}
				// Ask for the missing group size with the visual removed.
				rows, width, next, miss = 1, f.width, s.nextWallCheck(history, f.step), "pause"
			}
		}
		if width == 0 && question == "" {
			return false, false
		}
	}
	if question == "" {
		p := arithmetic.MultiplicationProblem(rows, width)
		question, expected = p.Question, p.Answer
	}
	grade := s.eng.GradeAnswerForQuestion(productConcept, question, expected, answer)
	if grade.Unavailable {
		return false, false
	}
	trimmed := strings.TrimSpace(answer)
	if recordFirst && page.First == "" {
		page.First = trimmed
	}
	if markWall23Repair {
		page.Assisted = true
		page.Repaired = true
	}
	if grade.Correct {
		switch {
		case (step == "fact6" || step == "retry-fact6") && page.itemDone("guided24"):
			page.CheckedFact6 = quiz.LatestTableFact(quiz.TableEvidence(history), 6, 6).ID
			page.afterGuided(history)
		case step == "total" && next == "independent":
			page.upsertItem("guided24", func(rec *lanternItemRecord) {
				rec.Done = true
				rec.Assisted = rec.Assisted || page.Assisted
				if page.Method != "" {
					rec.Method = page.Method
				}
			})
			page.afterGuided(history)
		case next == "wall23-done":
			page.Step = "wall23-done"
			page.Draft = ""
			page.Wall23Done = true
			page.Wall23First = page.First
			page.Wall23Assisted = page.Assisted
			page.Wall23Repaired = page.Repaired
			page.upsertItem("wall23", func(rec *lanternItemRecord) {
				rec.Done = true
				rec.First = page.First
				rec.Assisted = page.Assisted
				rec.Repaired = page.Repaired
			})
		case next == "done" || next == "transfer-done" || next == "context-done" || next == "stretch-done":
			if next == "stretch-done" {
				page.Result = expected
			}
			page.Step = next
			page.Draft = ""
			page.Reason = ""
			page.Evidence = nil
			page.upsertItem(lanternItemKey(step), func(rec *lanternItemRecord) {
				rec.Done = true
				rec.First = page.First
				rec.Assisted = page.Assisted
				rec.Hint = page.HintShown
				if page.Method != "" {
					rec.Method = page.Method
				}
			})
		case step == "check-7x4" || step == "check-7x20" || step == "check-combine7":
			page.Step = "pause"
			page.Draft = ""
			page.Reason = pauseReasonForCheck(step)
		default:
			if step == "fact6" || step == "retry-fact6" {
				page.CheckedFact6 = quiz.LatestTableFact(quiz.TableEvidence(history), 6, 6).ID
			}
			if next == "amber" {
				if step == "tens" || step == "check4" || step == "check3" {
					page.CheckedTens = latestProduct(history, 6, 20, true).ID
				}
				if page.itemDone("guided24") {
					page.afterGuided(history)
					break
				}
				page.resetItemState()
				sel := selectGuidedAmber(history)
				page.Step = sel.step
				page.Reason = sel.reason
				page.Evidence = sel.evidence
			} else {
				page.Step = next
				page.Draft = ""
			}
		}
	} else {
		page.Assisted = true
		page.Draft = trimmed
		if step == "amber" || step == "total" {
			page.upsertItem("guided24", func(rec *lanternItemRecord) {
				rec.Assisted = true
			})
		}
		if isHintableLanternStep(step) {
			page.upsertItem(lanternItemKey(step), func(rec *lanternItemRecord) {
				rec.First = page.First
				rec.Assisted = true
				rec.Hint = page.HintShown
				if page.Method != "" {
					rec.Method = page.Method
				}
			})
		}
		if step == "tens" && s.countedTens(answer) {
			miss = "units"
		}
		if step == "wall23" && s.countedAddedOnes(answer) {
			miss = "wall23-meaning"
			page.Repaired = true
		}
		if miss != "" {
			page.Step = miss
			page.Draft = ""
			if miss == "pause" {
				page.Reason = "Let’s come back to this wall after a little more practice."
				page.NextHref = ""
				page.NextLabel = ""
			}
		}
	}
	return grade.Correct, true
}
