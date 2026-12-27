package server

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/quiz"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

type grade4SkyStar struct {
	ConceptID      string `json:"concept_id"`
	Title          string `json:"title"`
	Strand         string `json:"strand"`
	Constellation  string `json:"constellation_id"`
	IsCore         bool   `json:"is_core"`
	Tier           string `json:"tier"` // "unlit" | "charted" | "starlit" | "golden"
	ChartedReason  string `json:"charted_reason,omitempty"`
	FirstLitAt     string `json:"first_lit_at,omitempty"`
	LessonSaved    bool   `json:"lesson_saved,omitempty"`
	CooldownActive bool   `json:"cooldown_active,omitempty"`
	Unlocked       bool   `json:"unlocked"`
}

type grade4SkyConstellation struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Strand          string `json:"strand"`
	CoreTotal       int    `json:"core_total"`
	CoreLit         int    `json:"core_lit"`
	CoreGolden      int    `json:"core_golden"`
	TotalStars      int    `json:"total_stars"`
	LitStars        int    `json:"lit_stars"`
	GoldenStars     int    `json:"golden_stars"`
	Completed       bool   `json:"completed"`
	GoldenCompleted bool   `json:"golden_completed"`
}

type grade4SkyAchievement struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Earned      bool   `json:"earned"`
	EarnedAt    string `json:"earned_at,omitempty"`
}

type grade4ObservatoryState struct {
	LitLanterns    int  `json:"lit_lanterns"`
	TelescopeGleam bool `json:"telescope_gleam"`
	Lighthouse     bool `json:"lighthouse"`
	Fireflies      bool `json:"fireflies"`
	Aurora         bool `json:"aurora"`
}

type grade4SkyResponse struct {
	TotalStars     int                      `json:"total_stars"`
	LitStars       int                      `json:"lit_stars"`
	GoldenStars    int                      `json:"golden_stars"`
	ChartedStars   int                      `json:"charted_stars"`
	Stars          []grade4SkyStar          `json:"stars"`
	Constellations []grade4SkyConstellation `json:"constellations"`
	Achievements   []grade4SkyAchievement   `json:"achievements"`
	Observatory    grade4ObservatoryState   `json:"observatory"`
}

type grade4ConstellationMeta struct {
	id     string
	name   string
	strand string
}

var grade4ConstellationOrder = []grade4ConstellationMeta{
	{id: "compass", name: "The Compass", strand: "Number and place value"},
	{id: "bridge", name: "The Bridge", strand: "Addition and subtraction"},
	{id: "lantern_array", name: "The Lantern Array", strand: "Multiplication, division and factors"},
	{id: "prism", name: "The Prism", strand: "Fractions and decimals"},
	{id: "sextant", name: "The Sextant", strand: "Geometry"},
	{id: "spyglass", name: "The Spyglass", strand: "Measurement, data and patterns"},
}

func constellationMetaForStrand(strand string) grade4ConstellationMeta {
	for _, meta := range grade4ConstellationOrder {
		if meta.strand == strand {
			return meta
		}
	}
	return grade4ConstellationOrder[0]
}

func skyNormalizeStem(q string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(q)), " "))
}

func isActiveProgressStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case string(mastery.StatusLearning), string(mastery.StatusPracticing), string(mastery.StatusMastered), "DECAYING":
		return true
	default:
		return false
	}
}

func isMasteredProgressStatus(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), string(mastery.StatusMastered))
}

func (s *Server) handleGrade4Sky(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if !s.grade4 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	id, _ := r.Context().Value(authStudentKey{}).(string)
	if id == "" {
		writeError(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	sky, err := s.buildGrade4Sky(id, time.Now())
	if err != nil {
		writeError(w, "Could not load night sky.", http.StatusInternalServerError)
		return
	}
	writeJSON(w, sky)
}

func (s *Server) buildGrade4Sky(studentID string, now time.Time) (*grade4SkyResponse, error) {
	history, seen, err := s.lanternReportHistory(studentID)
	if err != nil {
		return nil, err
	}
	progressMap, err := s.repo.GetAllProgress(studentID)
	if err != nil {
		return nil, err
	}
	var dag *concepts.DAG
	if s.eng != nil {
		dag = s.eng.GetDAG()
	}
	sky := projectGrade4Sky(dag, history, seen, progressMap, now)
	// This refines only the label on a placement-only star. Independent
	// evidence, lesson access and charted counts come from the same projection.
	notes := s.grade4PlacementNotes(studentID)
	unsure, total := make(map[string]int), make(map[string]int)
	for _, a := range history {
		if a.Source != "diagnostic" || a.Timestamp.After(now) {
			continue
		}
		total[a.ConceptID]++
		if grade4PlacementNoteFor(notes, studentID, a).unsure {
			unsure[a.ConceptID]++
		}
	}
	for i := range sky.Stars {
		star := &sky.Stars[i]
		if star.ChartedReason != "placed_missed" && star.ChartedReason != "placed_mixed" {
			continue
		}
		if n := unsure[star.ConceptID]; n > 0 {
			star.ChartedReason = "placed_partly_unsure"
			if n == total[star.ConceptID] {
				star.ChartedReason = "placed_unsure"
			}
		}
	}
	// Use Learn's scheduler decision for reachability. Placement and drafts
	// can open a lesson without contributing any independent evidence.
	if dag != nil {
		snapshots, err := s.eng.LearnerSnapshots(studentID)
		if err != nil {
			return nil, err
		}
		store, _ := s.loadGrade4LessonStore(studentID)
		cooledDown := s.eng.Grade4CooledDownConcepts(studentID, now)
		for i := range sky.Stars {
			star := &sky.Stars[i]
			if c := dag.Concept(star.ConceptID); c != nil {
				star.Unlocked = scheduler.EligibilityOf(snapshots, now, c).Eligible
			}
			if cooledDown != nil {
				star.CooldownActive = cooledDown[star.ConceptID]
			}
			if store != nil && star.Unlocked && star.Tier == "unlit" {
				star.LessonSaved = isActiveGrade4Bookmark(store.Concepts[star.ConceptID])
			}
		}
	}
	return sky, nil
}

// grade4HasIndependentMastery reports whether the learner has earned
// independent (starlit or golden) evidence for conceptID, reusing the exact
// same attempt grouping, clock-rollback guard and evidence evaluation as Night
// Sky and the parent learning report.
func (s *Server) grade4HasIndependentMastery(studentID, conceptID string) bool {
	if !s.grade4 || studentID == "" || conceptID == "" {
		return false
	}
	history, seen, err := s.lanternReportHistory(studentID)
	if err != nil {
		return false
	}
	byConcept, _ := groupSkyAttempts(history, time.Now())
	rows := byConcept[conceptID]
	var prog *storage.ConceptProgress
	if p, err := s.repo.GetProgress(studentID, conceptID); err == nil {
		prog = p
	}
	var tier string
	if conceptID == productConcept {
		tier, _, _ = evaluatePermanentLanternStar(rows, seen, prog)
	} else {
		tier, _, _ = evaluatePermanentStar(conceptID, rows, prog)
	}
	return tier == "starlit" || tier == "golden"
}

func evaluatePermanentStar(conceptID string, rows []storage.AttemptEntry, prog *storage.ConceptProgress) (tier string, firstLit time.Time, goldenAt time.Time) {
	hasActivity := len(rows) > 0
	seen := make(map[string]bool)

	// Evaluate chronological prefixes using the exact parent evidence rules
	// (qualification, stem freshness across practice/quiz/review, unbroken
	// streak, binary-item 3-fresh floor and 7-day window). Once genuinely
	// earned, starlit and golden are permanent and never dimmed by later slips.
	for i, a := range rows {
		key := grade4TopicItemKey(a.Question)
		fresh := key != "" && !seen[key]
		isIndepPass := (a.Source == "quiz" || a.Source == "review") && a.Correct
		qualifies := !isIndepPass || engine.Grade4IndependentEvidenceQualifies(conceptID, a.Question)
		if key != "" && qualifies {
			seen[key] = true
		}
		if !isIndepPass || !qualifies {
			continue
		}
		ev := grade4EvaluateTopicAttempts(conceptID, rows[:i+1])
		if firstLit.IsZero() && (ev.Status == "demonstrated" || ev.Status == "retained") {
			firstLit = a.Timestamp
		}
		if goldenAt.IsZero() && !firstLit.IsZero() && a.Source == "review" && fresh && ev.Status == "retained" {
			goldenAt = a.Timestamp
		}
		if !goldenAt.IsZero() {
			break
		}
	}

	if !goldenAt.IsZero() {
		return "golden", firstLit, goldenAt
	}
	if !firstLit.IsZero() {
		return "starlit", firstLit, time.Time{}
	}
	if hasActivity || (prog != nil && (prog.Attempts > 0 || isActiveProgressStatus(prog.Status))) {
		return "charted", time.Time{}, time.Time{}
	}
	return "unlit", time.Time{}, time.Time{}
}

func evaluatePermanentLanternStar(rows []storage.AttemptEntry, seen []lanternExposure, prog *storage.ConceptProgress) (tier string, firstLit time.Time, goldenAt time.Time) {
	corePassed := map[quiz.LanternDimension]bool{}
	hasActivity := len(seen) > 0

	for i, a := range rows {
		hasActivity = true
		if (a.Source != "quiz" && a.Source != "review") || !a.Correct {
			continue
		}
		dim := quiz.LanternSkill(a.Question)
		if dim == quiz.Calculation || dim == quiz.Reasoning || dim == quiz.Application {
			corePassed[dim] = true
		}
		if firstLit.IsZero() && corePassed[quiz.Calculation] && corePassed[quiz.Reasoning] && corePassed[quiz.Application] {
			firstLit = a.Timestamp
		}
		if goldenAt.IsZero() && !firstLit.IsZero() && a.Source == "review" {
			asOf := a.Timestamp
			if asOf.IsZero() {
				asOf = time.Now().UTC()
			}
			if summarizeLantern(rows[:i+1], seen, asOf).Retention.State == "retained" {
				goldenAt = a.Timestamp
			}
		}
		if !goldenAt.IsZero() {
			break
		}
	}

	if !goldenAt.IsZero() {
		return "golden", firstLit, goldenAt
	}
	if !firstLit.IsZero() {
		return "starlit", firstLit, time.Time{}
	}
	if hasActivity || (prog != nil && (prog.Attempts > 0 || isActiveProgressStatus(prog.Status))) {
		return "charted", time.Time{}, time.Time{}
	}
	return "unlit", time.Time{}, time.Time{}
}

func grade4SkyChartedReason(rows []storage.AttemptEntry, hasLanternExposure bool, prog *storage.ConceptProgress) string {
	hasPracticeOrCheck := hasLanternExposure
	hasDiag := false
	hasDiagMiss, hasDiagPass := false, false
	for _, a := range rows {
		switch a.Source {
		case "practice", "quiz", "review":
			hasPracticeOrCheck = true
		case "diagnostic":
			hasDiag = true
			if a.Correct {
				hasDiagPass = true
			} else {
				hasDiagMiss = true
			}
		}
	}
	if hasPracticeOrCheck {
		return "practiced"
	}
	if hasDiag {
		if hasDiagMiss && hasDiagPass {
			return "placed_mixed"
		}
		if hasDiagMiss {
			return "placed_missed"
		}
		return "placed_clear"
	}
	if prog != nil {
		if prog.Attempts > 0 {
			return "practiced"
		}
		if prog.PlacementSeeded {
			return "placed_inferred"
		}
	}
	return ""
}

func detectFreshComeback(rows []storage.AttemptEntry) (bool, time.Time) {
	seenStems := make(map[string]bool)
	hadMiss := false
	for _, a := range rows {
		stem := skyNormalizeStem(a.Question)
		isIndep := a.Source == "quiz" || a.Source == "review"
		if hadMiss && isIndep && a.Correct && stem != "" && !seenStems[stem] {
			return true, a.Timestamp
		}
		if !a.Correct && (a.Source == "practice" || isIndep) {
			hadMiss = true
		}
		if stem != "" {
			seenStems[stem] = true
		}
	}
	return false, time.Time{}
}

func isSkyConceptUnlocked(dag *concepts.DAG, cid string, progressMap map[string]*storage.ConceptProgress, hasRows bool) bool {
	if hasRows {
		return true
	}
	if p := progressMap[cid]; p != nil && (p.Attempts > 0 || isActiveProgressStatus(p.Status)) {
		return true
	}
	if dag == nil {
		return true
	}
	c := dag.Concept(cid)
	if c == nil || len(c.Prerequisites) == 0 {
		return true
	}
	for _, pre := range c.Prerequisites {
		p := progressMap[pre]
		if p == nil || !isMasteredProgressStatus(p.Status) {
			return false
		}
	}
	return true
}

type skyRollup struct {
	stars           []grade4SkyStar
	buckets         map[string]*grade4SkyConstellation
	bucketLastLitAt map[string]time.Time
	totalLit        int
	totalGolden     int
	totalCharted    int
	coreFracTotal   int
	coreFracLit     int
	firstLightAt    time.Time
	comebackAt      time.Time
	starKeeperAt    time.Time
	fracNavAt       time.Time
}

func groupSkyAttempts(history []storage.AttemptEntry, now time.Time) (map[string][]storage.AttemptEntry, map[string]time.Time) {
	ordered := make([]storage.AttemptEntry, 0, len(history))
	for _, a := range history {
		if !a.Timestamp.IsZero() && a.Timestamp.After(now) {
			continue
		}
		ordered = append(ordered, a)
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if !ordered[i].Timestamp.Equal(ordered[j].Timestamp) {
			return ordered[i].Timestamp.Before(ordered[j].Timestamp)
		}
		return ordered[i].ID > 0 && ordered[j].ID > 0 && ordered[i].ID < ordered[j].ID
	})
	byConcept := make(map[string][]storage.AttemptEntry, len(grade4ReviewedTopicOrder)+1)
	activeDays := make(map[string]time.Time)
	for _, a := range ordered {
		byConcept[a.ConceptID] = append(byConcept[a.ConceptID], a)
		if !a.Timestamp.IsZero() {
			localDay := a.Timestamp.In(now.Location()).Format(time.DateOnly)
			if prev, exists := activeDays[localDay]; !exists || a.Timestamp.Before(prev) {
				activeDays[localDay] = a.Timestamp
			}
		}
	}
	return byConcept, activeDays
}

func rollUpSkyStars(
	dag *concepts.DAG,
	byConcept map[string][]storage.AttemptEntry,
	seen []lanternExposure,
	progressMap map[string]*storage.ConceptProgress,
	now time.Time,
) *skyRollup {
	r := &skyRollup{
		stars:           make([]grade4SkyStar, 0, len(grade4ReviewedTopicOrder)+1),
		buckets:         make(map[string]*grade4SkyConstellation, len(grade4ConstellationOrder)),
		bucketLastLitAt: make(map[string]time.Time, len(grade4ConstellationOrder)),
	}
	for _, meta := range grade4ConstellationOrder {
		r.buckets[meta.id] = &grade4SkyConstellation{ID: meta.id, Name: meta.name, Strand: meta.strand}
	}
	addStar := func(cid, title string) {
		strand := grade4StrandFor(dag, cid)
		meta := constellationMetaForStrand(strand)
		rows := byConcept[cid]
		var tier string
		var litAt, goldAt time.Time
		if cid == productConcept {
			tier, litAt, goldAt = evaluatePermanentLanternStar(rows, seen, progressMap[cid])
		} else {
			tier, litAt, goldAt = evaluatePermanentStar(cid, rows, progressMap[cid])
		}
		isCore := concepts.IsGrade4Core(cid)
		chartedReason := ""
		if tier == "charted" {
			chartedReason = grade4SkyChartedReason(rows, cid == productConcept && len(seen) > 0, progressMap[cid])
		}
		star := grade4SkyStar{
			ConceptID: cid, Title: title, Strand: strand, Constellation: meta.id,
			IsCore: isCore, Tier: tier, ChartedReason: chartedReason, Unlocked: isSkyConceptUnlocked(dag, cid, progressMap, len(rows) > 0),
		}
		if !litAt.IsZero() {
			star.FirstLitAt = litAt.In(now.Location()).Format(time.DateOnly)
			if r.firstLightAt.IsZero() || litAt.Before(r.firstLightAt) {
				r.firstLightAt = litAt
			}
			if isCore && litAt.After(r.bucketLastLitAt[meta.id]) {
				r.bucketLastLitAt[meta.id] = litAt
			}
		}
		if !goldAt.IsZero() && (r.starKeeperAt.IsZero() || goldAt.Before(r.starKeeperAt)) {
			r.starKeeperAt = goldAt
		}
		if ok, at := detectFreshComeback(rows); ok && (r.comebackAt.IsZero() || at.Before(r.comebackAt)) {
			r.comebackAt = at
		}
		b := r.buckets[meta.id]
		b.TotalStars++
		if isCore {
			b.CoreTotal++
		}
		switch tier {
		case "golden":
			r.totalLit++
			r.totalGolden++
			b.LitStars++
			b.GoldenStars++
			if isCore {
				b.CoreLit++
				b.CoreGolden++
			}
		case "starlit":
			r.totalLit++
			b.LitStars++
			if isCore {
				b.CoreLit++
			}
		case "charted":
			r.totalCharted++
		}
		if isCore && strings.HasPrefix(cid, "frac.") {
			r.coreFracTotal++
			if tier == "starlit" || tier == "golden" {
				r.coreFracLit++
				if !litAt.IsZero() && litAt.After(r.fracNavAt) {
					r.fracNavAt = litAt
				}
			}
		}
		r.stars = append(r.stars, star)
	}
	lanternTitle := "Two-digit multiplication"
	if dag != nil {
		if c := dag.Concept(productConcept); c != nil && strings.TrimSpace(c.Label) != "" {
			lanternTitle = c.Label
		}
	}
	addStar(productConcept, lanternTitle)
	for _, topic := range grade4ReviewedTopicOrder {
		addStar(topic.id, topic.title)
	}
	return r
}

func buildSkyAchievements(r *skyRollup, activeDays map[string]time.Time, constellationAt time.Time, anyComplete bool, now time.Time) []grade4SkyAchievement {
	steadyEarned := len(activeDays) >= 3
	var steadyAt time.Time
	if steadyEarned {
		dayTimes := make([]time.Time, 0, len(activeDays))
		for _, ts := range activeDays {
			dayTimes = append(dayTimes, ts)
		}
		sort.Slice(dayTimes, func(i, j int) bool { return dayTimes[i].Before(dayTimes[j]) })
		steadyAt = dayTimes[2]
	}
	fmtDay := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.In(now.Location()).Format(time.DateOnly)
	}
	fracEarned := r.coreFracTotal > 0 && r.coreFracLit == r.coreFracTotal
	return []grade4SkyAchievement{
		{ID: "first_light", Title: "First Light", Description: "Solve a skill on your own to light your first star.", Earned: r.totalLit >= 1, EarnedAt: fmtDay(r.firstLightAt)},
		{ID: "the_comeback", Title: "The Comeback", Description: "Work through a tricky skill and solve a fresh problem on your own.", Earned: !r.comebackAt.IsZero(), EarnedAt: fmtDay(r.comebackAt)},
		{ID: "star_keeper", Title: "Star Keeper", Description: "Keep a skill sharp on a review a week or more later.", Earned: r.totalGolden >= 1, EarnedAt: fmtDay(r.starKeeperAt)},
		{ID: "fraction_navigator", Title: "Fraction Navigator", Description: "Light every core fourth-grade fraction star.", Earned: fracEarned, EarnedAt: fmtDay(r.fracNavAt)},
		{ID: "constellation_keeper", Title: "Constellation Keeper", Description: "Complete a constellation of core fourth-grade skills.", Earned: anyComplete, EarnedAt: fmtDay(constellationAt)},
		{ID: "steady_lantern", Title: "Steady Lantern", Description: "Show up to explore math on three different days.", Earned: steadyEarned, EarnedAt: fmtDay(steadyAt)},
	}
}

func projectGrade4Sky(
	dag *concepts.DAG,
	history []storage.AttemptEntry,
	seen []lanternExposure,
	progressMap map[string]*storage.ConceptProgress,
	now time.Time,
) *grade4SkyResponse {
	byConcept, activeDays := groupSkyAttempts(history, now)
	r := rollUpSkyStars(dag, byConcept, seen, progressMap, now)

	constellations := make([]grade4SkyConstellation, 0, len(grade4ConstellationOrder))
	anyComplete := false
	var firstConstellationAt time.Time
	for _, meta := range grade4ConstellationOrder {
		b := r.buckets[meta.id]
		b.Completed = b.CoreTotal > 0 && b.CoreLit == b.CoreTotal
		b.GoldenCompleted = b.CoreTotal > 0 && b.CoreGolden == b.CoreTotal
		if b.Completed {
			anyComplete = true
			if at := r.bucketLastLitAt[meta.id]; !at.IsZero() && (firstConstellationAt.IsZero() || at.Before(firstConstellationAt)) {
				firstConstellationAt = at
			}
		}
		constellations = append(constellations, *b)
	}

	litLanterns := 0
	if r.totalLit > 0 {
		litLanterns = min(8, 1+(r.totalLit-1)/2)
	}
	return &grade4SkyResponse{
		TotalStars:     len(r.stars),
		LitStars:       r.totalLit,
		GoldenStars:    r.totalGolden,
		ChartedStars:   r.totalCharted,
		Stars:          r.stars,
		Constellations: constellations,
		Achievements:   buildSkyAchievements(r, activeDays, firstConstellationAt, anyComplete, now),
		Observatory: grade4ObservatoryState{
			LitLanterns:    litLanterns,
			TelescopeGleam: r.totalLit >= 5,
			Lighthouse:     r.totalGolden >= 1,
			Fireflies:      !r.comebackAt.IsZero(),
			Aurora:         anyComplete,
		},
	}
}
