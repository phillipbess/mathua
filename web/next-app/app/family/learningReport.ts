export type DimensionKey = 'component' | 'calculation' | 'reasoning' | 'application'

export type Dimension = {
  dimension: DimensionKey
  status: 'unknown' | 'demonstrated' | 'missed'
  attempts: number
  helped: number
  corrections: number
  date?: string
  timestamp?: string
  question?: string
  first?: string
}

export type Decision = {
  reason: string
  question?: string
  assisted: boolean
  first?: string
}

export type Example = {
  question: string
  first?: string
  correct?: boolean
  assisted?: boolean
  correction?: string
  source: 'quiz' | 'review' | 'practice'
  date?: string
  timestamp?: string
}

export type WeeklyRetention = {
  checks?: number
  in_window?: number
  state: 'waiting' | 'early' | 'retained' | 'needs_check'
  summary: string
  previous?: Example
  latest?: Example
  next_due?: string
}

export type PlacementRetry = {
  corrected: number
  all_misses_corrected: boolean
}

export type Weekly = {
  future_answers?: boolean
  quiz_in_window?: Partial<Record<DimensionKey, boolean>>
  window_start: string
  as_of: string
  independent: number
  correct: number
  helped: number
  corrections: number
  example?: Example
  method?: string
  method_prompt?: string
  guided_items?: number
  retention: WeeklyRetention
  next: string
  next_reason?: string
  resume_concept_id?: string
  resume_title?: string
  lantern_placement?: number
  lantern_placement_timestamp?: string
  sky_estimated_ids?: string[]
  lantern_placement_correct?: number
  lantern_placement_dont_know?: number
  lantern_placement_retry?: PlacementRetry
  due_review_count?: number
  due_review_titles?: string[]
  partial_history?: boolean
  ask: string
  offline: string
}

export type TopicMissExample = {
  question: string
  answer: string
  source: string
  date?: string
  timestamp?: string
  pattern?: string
  rushed?: boolean
}

export type ReviewedTopic = {
  concept_id: string
  title: string
  strand?: string
  status: 'untested' | 'placement' | 'practiced' | 'early_check' | 'mixed' | 'limited' | 'demonstrated' | 'retained' | 'needs_check'
  independent: number
  correct: number
  recent_streak?: number
  same_day_recovery?: boolean
  practice: number
  practice_correct?: number
  placement: number
  placement_correct?: number
  placement_retry?: PlacementRetry
  placement_dont_know?: number
  date?: string
  timestamp?: string
  miss_count?: number
  distinct_miss_count?: number
  unresolved_indep_distinct?: number
  observed_pattern?: string
  observed_pattern_questions?: number
  recent_misses?: TopicMissExample[]
  blocked_by?: string[]
  next_review_due?: string
  recall_state?: 'due' | 'soon' | 'steady'
  placement_seeded?: boolean
  is_provisional?: boolean
  dont_know_count?: number
  rushed_miss_count?: number
  avg_response_sec?: number
}

export type StrandSummary = {
  strand: string
  total: number
  retained: number
  demonstrated: number
  practiced: number
  placement_only?: number
  practice_only?: number
  needs_attention: number
  not_reached: number
}

export type CourseWeekly = {
  window_start: string
  as_of: string
  independent: number
  correct: number
  active_topics: number
  practice_items: number
  placement_items?: number
  placement_questions?: number
  placement_correct?: number
  placement_dont_know?: number
  placement_topics?: number
  confirmed_retained?: string[]
  newly_demonstrated?: string[]
  new_or_unresolved_needs?: string[]
  practiced_needs_check?: string[]
}

export type ParentStance = {
  mode: 'hands_off' | 'home_check'
  headline: string
  reason: string
  focus_concept_id?: string
  focus_title?: string
  ask: string
  offline: string
}

export type OwnerControls = {
  paused_until?: string
  placement_seeded?: boolean
}

export type EvidenceResponse = {
  profile_code?: string
  dimensions?: Dimension[]
  decision?: Decision
  weekly?: Weekly
  topics?: ReviewedTopic[]
  strands?: StrandSummary[]
  course_weekly?: CourseWeekly
  stance?: ParentStance
  controls?: OwnerControls
}

export function sanitizeProfileCode(raw?: string | null): string {
  const trimmed = (raw ?? '').trim().toUpperCase()
  return /^[A-Z0-9]{2,12}$/.test(trimmed) ? trimmed : ''
}

export function learningReportFilename(profileCode?: string | null): string {
  const safe = sanitizeProfileCode(profileCode)
  return safe ? `learning-report-profile-${safe.toLowerCase()}.html` : 'learning-report.html'
}

// A family report is a read-only view of the quiz, review and practice
// evidence. Mathua supplies the outcomes, delays and current assignment.
const solved: Record<DimensionKey, string> = {
  calculation: 'solved a calculation',
  component: 'multiplied by tens',
  reasoning: 'matched each part of a split to its count',
  application: 'solved a story problem',
}
const focus: Record<DimensionKey, string> = {
  calculation: 'the calculation',
  component: 'multiplying by tens',
  reasoning: 'matching each part of a split to its count',
  application: 'solving a story problem',
}

function count(n: number) {
  return Number.isSafeInteger(n) && n >= 0
}

export function completeHistory(items?: Dimension[], weekly?: Weekly | null): weekly is Weekly {
  if (!items?.length || !weekly || !weekly.window_start || !weekly.as_of) return false
  if (!Number.isFinite(Date.parse(weekly.window_start)) || !Number.isFinite(Date.parse(weekly.as_of))) return false
  return [weekly.independent, weekly.correct, weekly.helped, weekly.corrections].every(count)
    && weekly.correct <= weekly.independent
    && !!weekly.retention?.summary && ['waiting', 'early', 'retained', 'needs_check'].includes(weekly.retention.state)
    && items.every(row => Object.hasOwn(solved, row.dimension)
      && [row.attempts, row.helped, row.corrections].every(count)
      && (row.attempts === 0 ? row.status === 'unknown' : ['demonstrated', 'missed'].includes(row.status)))
}

export function localDay(value?: string) {
  if (!value) return ''
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    const day = new Date(value + 'T00:00:00Z')
    if (!Number.isFinite(day.getTime()) || day.toISOString().slice(0, 10) !== value) return ''
    return day.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC' })
  }
  if (/^\d{4}-\d{2}-\d{2}T/.test(value)) {
    const instant = new Date(value)
    if (!Number.isFinite(instant.getTime())) return ''
    return instant.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
  }
  return ''
}

function displayDay(value?: string) {
  return localDay(value)
}

function membership(included?: boolean) {
  if (typeof included !== 'boolean') return ''
  return included ? ' · In the last 7 days' : ' · Earlier than the last 7 days'
}

export function overview(items: Dimension[], weekly: Weekly) {
  const yes = items.find(item => item.status === 'demonstrated' && item.attempts > 0)
  const missed = items.find(item => item.status === 'missed' && item.attempts > 0)
  const guided = items.find(item => !item.attempts && item.helped)
  const untried = items.find(item => !item.attempts)
  const later = weekly.retention
  // A day is for display only. Mathua counts at the saved instant.
  const date = displayDay(yes?.timestamp ?? yes?.date)
  const quizLabel = yes ? 'Quiz' + membership(date ? weekly.quiz_in_window?.[yes.dimension] : undefined) : ''
  const review = later.latest
  const reviewDay = displayDay(review?.timestamp ?? review?.date)
  const reviewLabel = review ? 'Latest calculation review' + (reviewDay ? ' · ' + reviewDay : '') : ''
  const reviewCounted = typeof later.in_window === 'number' && count(later.in_window) ? later.in_window > 0 : undefined
  const reviewOutcome = typeof review?.correct === 'boolean' && !review.assisted
    ? (review.correct ? 'Correct on first try' : 'Missed on first try') + membership(reviewCounted)
    : ''
  const skill = yes
    ? 'The learner ' + solved[yes.dimension] + ' independently on ' + (date || 'the latest quiz for this skill') + '.'
    : later.latest?.correct && !later.latest.assisted
      ? 'The learner solved a fresh calculation independently on review.'
      : 'There is not enough independent evidence yet to identify a strength.'
  let priority: string
  if (!yes && !missed && !guided && !later.latest) {
    priority = 'An independent answer will help identify what to check next.'
  } else if (later.state === 'needs_check') {
    priority = later.summary
  } else if (missed) {
    priority = 'The latest quiz answer for ' + focus[missed.dimension] + ' was incorrect. One answer cannot explain why.'
  } else if (guided) {
    priority = 'A fresh question can check ' + focus[guided.dimension] + ' without a clue.'
  } else if (untried) {
    priority = 'An independent quiz has yet to check ' + focus[untried.dimension] + '.'
  } else if (later.state === 'retained') {
    priority = 'These results alone do not identify a gap. The delayed check covers calculation only.'
  } else {
    priority = later.summary
  }
  return { skill, priority, quizLabel, reviewLabel, reviewOutcome }
}

export type DisplayedSnapshot = {
  items: Dimension[]
  weekly: Weekly
  decision: Decision | null
  topics?: ReviewedTopic[]
  strands?: StrandSummary[]
  courseWeekly?: CourseWeekly | null
  stance?: ParentStance | null
  profileCode?: string
}

// Only allow one already displayed snapshot to leave the application. The
// rolling window clock will move between reads. Any changed fact requires
// reopening the report. The decision's pending question is private.
export function sameSnapshot(displayed: DisplayedSnapshot, fresh: EvidenceResponse) {
  if (!fresh.controls || !completeHistory(fresh.dimensions, fresh.weekly)) return false
  const facts = (w: Weekly) => ({ ...w, window_start: undefined, as_of: undefined })
  const cwFacts = (c?: CourseWeekly | null) => (c ? { ...c, window_start: undefined, as_of: undefined } : null)
  return sanitizeProfileCode(displayed.profileCode) === sanitizeProfileCode(fresh.profile_code)
    && JSON.stringify(displayed.items) === JSON.stringify(fresh.dimensions)
    && JSON.stringify(facts(displayed.weekly)) === JSON.stringify(facts(fresh.weekly))
    && (displayed.decision?.reason ?? '') === (fresh.decision?.reason ?? '')
    && Boolean(displayed.decision?.assisted) === Boolean(fresh.decision?.assisted)
    && JSON.stringify(displayed.topics ?? []) === JSON.stringify(fresh.topics ?? [])
    && JSON.stringify(displayed.strands ?? []) === JSON.stringify(fresh.strands ?? [])
    && JSON.stringify(cwFacts(displayed.courseWeekly ?? null)) === JSON.stringify(cwFacts(fresh.course_weekly))
    && JSON.stringify(displayed.stance ?? null) === JSON.stringify(fresh.stance ?? null)
}

export function utcStamp(raw: string) {
  return new Date(raw).toISOString().slice(0, 16).replace('T', ' ')
}

export function localStamp(raw: string) {
  const dt = new Date(raw)
  if (!Number.isFinite(dt.getTime())) return raw
  return new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
    timeZoneName: 'short',
  }).format(dt)
}

// Create a standalone document with no scripts, external assets, form
// values or copied markup. Only explicitly selected lines become text.
export function readableCopy(panel: HTMLElement, profileCode?: string | null) {
  const safeCode = sanitizeProfileCode(profileCode)
  const title = safeCode ? `Nightfall · Learning report · Profile ${safeCode}` : 'Nightfall · Learning report'
  const output = document.implementation.createHTMLDocument(title)
  const csp = output.createElement('meta')
  csp.httpEquiv = 'Content-Security-Policy'
  csp.content = "default-src 'none'; style-src 'unsafe-inline'"
  const charset = output.createElement('meta')
  charset.setAttribute('charset', 'utf-8')
  const viewport = output.createElement('meta')
  viewport.name = 'viewport'
  viewport.content = 'width=device-width, initial-scale=1'
  output.documentElement.lang = 'en'
  const style = output.createElement('style')
  style.textContent = [
    'body{color:#172843;background:#fffdf8;max-width:43rem;margin:2rem auto;padding:0 5%;font:17px/1.5 system-ui,sans-serif;overflow-wrap:anywhere}',
    'h1,h2{font:normal 2rem/1.12 Georgia,serif;margin:0 0 .35em}h2{font-size:1.5rem}',
    'h3{font-size:1rem;margin:0;color:#11585b}p{margin:.25rem 0}',
    'section{padding:.9rem 0;border-top:1px solid #c2b9a5;break-inside:avoid}',
    '.work{break-before:page}section:first-child{border-top:4px solid #18645f}blockquote{margin:.4rem 0;font-weight:600}',
    '@media print{body{margin:0;padding:0;font-size:11pt;background:white}*{color:#111!important}section{padding:6pt 0}h1,h2,h3{break-after:avoid}}',
  ].join('\n')
  output.head.prepend(charset, csp, viewport, style)
  for (const group of panel.querySelectorAll('[data-report-block]')) {
    const part = output.createElement('section')
    if (group.hasAttribute('data-work-heading')) part.className = 'work'
    for (const line of group.querySelectorAll(':scope > [data-report-text]')) {
      const tag = line.getAttribute('data-report-text') || 'p'
      if (!['h1', 'h2', 'h3', 'p', 'blockquote'].includes(tag) || !line.textContent?.trim()) continue
      const text = output.createElement(tag)
      text.textContent = line.textContent.trim()
      part.append(text)
    }
    if (part.childElementCount) output.body.append(part)
  }
  if (!output.querySelector('h1')) throw new Error('Report unavailable')
  return new Blob(['<!doctype html>\n', output.documentElement.outerHTML], { type: 'text/html;charset=utf-8' })
}
