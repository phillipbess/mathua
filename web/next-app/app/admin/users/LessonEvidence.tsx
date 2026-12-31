'use client'

import { useEffect, useId, useRef, useState } from 'react'
import { API_BASE } from '../../../lib/api'
import { authedFetch } from '../../../lib/auth'
import { FAMILY_PAUSE_CHANGE } from '../../../lib/nightfallStudyBlock'

import {
  completeHistory, learningReportFilename, localDay, localStamp, overview, readableCopy, sameSnapshot, sanitizeProfileCode,
  type CourseWeekly, type Decision, type Dimension, type DimensionKey, type EvidenceResponse,
  type Example, type OwnerControls, type ParentStance, type PlacementRetry, type ReviewedTopic, type StrandSummary,
  type Weekly, type WeeklyRetention,
} from '../../family/learningReport'

type ControlAction = 'pause' | 'resume' | 'clear_placement' | 'export'

type ControlBody = {
  student_id: string
  action: ControlAction
  until?: string
}

const label: Record<DimensionKey, string> = {
  component: 'Multiplying by tens',
  calculation: 'Calculation',
  reasoning: 'Reasoning',
  application: 'Application',
}

const verdict = {
  unknown: 'Not checked yet',
  demonstrated: 'Demonstrated',
  missed: 'Missed on first try',
} as const

const topicStatusLabel: Record<ReviewedTopic['status'], string> = {
  untested: 'Not checked yet',
  placement: 'Starting check only (provisional)',
  practiced: 'Practiced · needs an independent check',
  early_check: 'Early check · 1 correct so far',
  mixed: 'Mixed results · needs consistent checks',
  limited: 'Limited evidence · needs fresh problems',
  demonstrated: 'Demonstrated independently',
  retained: 'Retained across a week or more',
  needs_check: 'Needs a fresh check',
}

const retentionLabel: Record<WeeklyRetention['state'], string> = {
  waiting: 'Waiting for delayed check',
  early: 'Early check only',
  retained: 'Retained on delayed check',
  needs_check: 'Needs follow-up check',
}

const DATE_ONLY_RE = /^\d{4}-\d{2}-\d{2}$/

function localDateOffset(days: number): string {
  const d = new Date()
  d.setDate(d.getDate() + days)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function isFutureLocalDate(value: string): boolean {
  if (!DATE_ONLY_RE.test(value)) return false
  const [y, m, d] = value.split('-').map(Number)
  const parsed = new Date(y, m - 1, d)
  if (Number.isNaN(parsed.getTime()) || parsed.getFullYear() !== y || parsed.getMonth() !== m - 1 || parsed.getDate() !== d) {
    return false
  }
  return value > localDateOffset(0)
}

// Each topic occupies one bucket. Legacy summaries only have the combined
// in-progress count. Keep the remaining topics together.
function progressParts(rows: StrandSummary[]): string[] {
  let placement = 0
  let practice = 0
  let other = 0
  for (const row of rows) {
    const { placement_only: placed = 0, practice_only: tried = 0 } = row
    other += row.practiced
    if (!Number.isInteger(placed) || !Number.isInteger(tried) || placed < 0 || tried < 0 || placed + tried > row.practiced) continue
    placement += placed
    practice += tried
    other -= placed + tried
  }
  const parts: string[] = []
  if (placement) parts.push(`${placement} starting check only`)
  if (practice) parts.push(`${practice} practiced`)
  if (other) parts.push(`${other} in progress`)
  return parts
}

function formatPlacementOutcome(total: number, correct?: number, unsure = 0, retry?: PlacementRetry): string {
  if (typeof correct === 'number' && Number.isFinite(correct)) {
    const hasUnsure = unsure > 0 && unsure <= total - correct
    if (retry && retry.corrected > 0 && retry.corrected <= Math.min(correct, total - correct - unsure)) {
      if (hasUnsure) {
        const wrong = total - correct - unsure
        return `${correct} right (${retry.corrected} corrected on retry), ${wrong} wrong, ${unsure} “I don't know” on starting check`
      }
      return `${correct} of ${total} starting-check attempts right, ${retry.corrected} corrected on retry`
    }
    if (hasUnsure) {
      const wrong = total - correct - unsure
      return `${correct} right, ${wrong} wrong, ${unsure} “I don't know” on starting check`
    }
    if (correct <= 0) return `missed ${total} of ${total} on starting check`
    if (correct >= total) return `got ${total} of ${total} right on starting check`
    return `${correct} of ${total} right on starting check`
  }
  return `${total} starting-check ${total === 1 ? 'question' : 'questions'}`
}

function formatPracticeOutcome(total: number, correct?: number): string {
  if (typeof correct === 'number' && Number.isFinite(correct)) {
    return `${correct} of ${total} right in practice`
  }
  return `${total} practice`
}

function formatFirstResponse(raw: string | undefined, family: boolean): string {
  const trimmed = raw?.trim()
  if (!trimmed) return ''
  const response = trimmed.replace(/^split,/, '').replaceAll(',', ' · ')
  return family && trimmed.startsWith('split,')
    ? response + ' (Factors and groups may appear in a different order.)'
    : response
}

function formatExampleSource(example: Example, family: boolean): string {
  if (example.source === 'practice') {
    return example.assisted ? 'Practice · requested a clue (unscored)' : 'Practice (unscored)'
  }
  if (example.source === 'review') {
    const source = family ? 'Review' : 'Delayed review'
    return source + (example.assisted ? ' · requested a clue' : ' · independent')
  }
  return example.assisted ? 'Quiz · requested a clue' : 'Quiz · independent'
}

function formatRecentHeading(example: Example, family: boolean): string {
  if (example.source === 'quiz') return 'Recent quiz example'
  if (example.source === 'practice') return 'Recent practice example'
  return family ? 'Recent review example' : 'Recent delayed check'
}

function sameExample(a?: Example, b?: Example): boolean {
  if (!a || !b) return false
  const aDate = a.date?.trim() ?? ''
  const bDate = b.date?.trim() ?? ''
  if (aDate && bDate && aDate !== bDate) return false
  const aRetry = a.correction?.trim() ?? ''
  const bRetry = b.correction?.trim() ?? ''
  if (aRetry && aRetry !== bRetry) return false
  return a.question.trim() === b.question.trim()
    && (a.first?.trim() ?? '') === (b.first?.trim() ?? '')
    && a.source === b.source
}

function parseWeekly(raw: Weekly | undefined): Weekly | null {
  if (!raw || typeof raw !== 'object') return null
  if (!raw.retention || typeof raw.retention.summary !== 'string') return null
  return raw
}

function parseControls(raw: OwnerControls | undefined): OwnerControls | null {
  if (!raw || typeof raw !== 'object') return null
  const next: OwnerControls = {
    placement_seeded: Boolean(raw.placement_seeded),
  }
  if (typeof raw.paused_until === 'string' && raw.paused_until.trim()) {
    next.paused_until = raw.paused_until.trim()
  }
  return next
}

function ExampleRecord({ heading, example, family }: { heading: string; example: Example; family: boolean }) {
  const question = example.question.trim()
  if (!question) return null
  const first = formatFirstResponse(example.first, family)
  const retry = formatFirstResponse(example.correction, family)
  const rawDate = (family ? example.timestamp?.trim() : '') || example.date?.trim()
  const date = family && rawDate ? (localDay(rawDate) || rawDate) : rawDate
  const sourceText = formatExampleSource(example, family)
  const metaText = date ? `${sourceText} · ${date}` : sourceText
  const isPractice = example.source === 'practice'
  const isAutoCorrection = !isPractice && !example.assisted && example.correct === false && Boolean(retry)

  let outcomeLine = ''
  if (isPractice) {
    if (first) {
      outcomeLine = example.assisted
        ? `Practice response (requested a clue) · ${first} (unscored)`
        : `Practice response · ${first} (unscored)`
    }
  } else if (example.assisted) {
    if (first) outcomeLine = `First response (requested a clue) · ${first}`
  } else {
    const statusText = typeof example.correct === 'boolean'
      ? (example.correct ? 'Correct on first try' : 'Missed on first try')
      : ''
    if (first && statusText) {
      outcomeLine = `First response · ${first} · ${statusText}`
    } else if (first) {
      outcomeLine = `First response · ${first}`
    } else if (statusText) {
      outcomeLine = `Outcome · ${statusText}`
    }
  }

  return (
    <div data-report-block="" className="space-y-1 min-w-0 break-words">
      <p data-report-text="h3" className="font-medium">{heading}</p>
      <p data-report-text="" className="text-mathua-secondary">{metaText}</p>
      <blockquote data-report-text="blockquote" className="break-words">{question}</blockquote>
      {outcomeLine && <p data-report-text="">{outcomeLine}</p>}
      {retry && (
        <p data-report-text="">
          {isPractice
            ? (example.assisted ? `Answer after requested clue · ${retry} (unscored)` : `Practice retry · ${retry} (unscored)`)
            : `Retry after first try · ${retry}`}
        </p>
      )}
      {isAutoCorrection && (
        <p data-report-text="" className="text-mathua-secondary">Automatic correction after a miss. No clue was requested.</p>
      )}
    </div>
  )
}

export default function LessonEvidence({
  student,
  parentToken,
  onLoaded,
}: {
  student: string
  parentToken?: string
  onLoaded?: () => void
}) {
  const pauseInputId = useId()
  const workId = useId()
  const panel = useRef<HTMLDivElement>(null)
  const [expanded, setExpanded] = useState(false)
  const family = Boolean(parentToken)
  const [items, setItems] = useState<Dimension[]>()
  const [profileCode, setProfileCode] = useState('')
  const [decision, setDecision] = useState<Decision | null>(null)
  const [weekly, setWeekly] = useState<Weekly | null>(null)
  const [topics, setTopics] = useState<ReviewedTopic[]>([])
  const [strands, setStrands] = useState<StrandSummary[]>([])
  const [courseWeekly, setCourseWeekly] = useState<CourseWeekly | null>(null)
  const [stance, setStance] = useState<ParentStance | null>(null)
  const [controls, setControls] = useState<OwnerControls | null>(null)
  const [initialPaused, setInitialPaused] = useState(false)
  const [pauseChanged, setPauseChanged] = useState(false)
  const [pauseUntil, setPauseUntil] = useState(() => localDateOffset(7))
  const [confirmClear, setConfirmClear] = useState(false)
  const [controlBusy, setControlBusy] = useState(false)
  const [controlNotice, setControlNotice] = useState('')
  const [controlError, setControlError] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)

  function applySnapshot(data: EvidenceResponse) {
    setProfileCode(sanitizeProfileCode(data.profile_code))
    setItems(Array.isArray(data.dimensions) ? data.dimensions : [])
    const nextDecision = data.decision
    if (nextDecision && typeof nextDecision.reason === 'string' && nextDecision.reason.trim()) {
      setDecision(nextDecision)
    } else {
      setDecision(null)
    }
    setWeekly(parseWeekly(data.weekly))
    setTopics(Array.isArray(data.topics) ? data.topics : [])
    setStrands(Array.isArray(data.strands) ? data.strands : [])
    setCourseWeekly(data.course_weekly ?? null)
    setStance(data.stance ?? null)
  }

  const requestSeqRef = useRef(0)
  const activeStudentRef = useRef(student)

  useEffect(() => {
    activeStudentRef.current = student
    requestSeqRef.current += 1
    setItems(undefined)
    setProfileCode('')
    setExpanded(false)
    setDecision(null)
    setWeekly(null)
    setTopics([])
    setStrands([])
    setCourseWeekly(null)
    setStance(null)
    setControls(null)
    setInitialPaused(false)
    setPauseChanged(false)
    setConfirmClear(false)
    setControlBusy(false)
    setControlNotice('')
    setControlError('')
    setPauseUntil(localDateOffset(7))
    setBusy(false)
    setError(false)
  }, [student, parentToken])

  useEffect(() => () => {
    requestSeqRef.current += 1
  }, [])

  async function toggle(refresh = false) {
    setExpanded(false)
    if (items && !refresh) {
      requestSeqRef.current += 1
      setItems(undefined)
      setProfileCode('')
      setDecision(null)
      setWeekly(null)
      setTopics([])
      setStrands([])
      setCourseWeekly(null)
      setStance(null)
      setControls(null)
      setInitialPaused(false)
      setPauseChanged(false)
      setConfirmClear(false)
      setControlBusy(false)
      setControlNotice('')
      setControlError('')
      setError(false)
      return
    }
    if (refresh) setItems(undefined)
    const seq = ++requestSeqRef.current
    const targetStudent = student
    setBusy(true)
    setError(false)
    setControls(null)
    setInitialPaused(false)
    setPauseChanged(false)
    setConfirmClear(false)
    setControlNotice('')
    setControlError('')
    try {
      const response = await authedFetch(`${API_BASE}/api/admin/lantern/evidence`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(parentToken ? { Authorization: 'Bearer ' + parentToken } : {}),
        },
        body: JSON.stringify({ student_id: targetStudent }),
        cache: 'no-store',
        ...(parentToken ? { withoutSession: true } : {}),
      })
      if (!response.ok) throw new Error('Lesson progress unavailable')
      const data = await response.json() as EvidenceResponse
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return
      applySnapshot(data)
      const parsedControls = parseControls(data.controls)
      setControls(parsedControls)
      setInitialPaused(Boolean(parsedControls?.paused_until))
      setPauseChanged(false)
      if (parsedControls?.paused_until && isFutureLocalDate(parsedControls.paused_until)) {
        setPauseUntil(parsedControls.paused_until)
      } else {
        setPauseUntil(localDateOffset(7))
      }
      onLoaded?.()
    } catch {
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return
      setItems(undefined)
      setProfileCode('')
      setDecision(null)
      setWeekly(null)
      setTopics([])
      setStrands([])
      setCourseWeekly(null)
      setStance(null)
      setControls(null)
      setInitialPaused(false)
      setPauseChanged(false)
      setConfirmClear(false)
      setControlNotice('')
      setControlError('')
      setError(true)
    } finally {
      if (seq === requestSeqRef.current && activeStudentRef.current === targetStudent) {
        setBusy(false)
      }
    }
  }

  async function runControl(action: ControlAction, format: 'json' | 'html' | 'print' = 'json') {
    if (controlBusy || !items || !controls) return
    const targetStudent = student
    const body: ControlBody = {
      student_id: targetStudent,
      action,
    }
    if (action === 'pause') {
      const trimmed = pauseUntil.trim()
      if (!isFutureLocalDate(trimmed)) {
        setControlNotice('')
        setControlError('Choose a future date (YYYY-MM-DD).')
        return
      }
      body.until = trimmed
    }

    const seq = ++requestSeqRef.current
    setControlBusy(true)
    setControlNotice('')
    setControlError('')
    try {
      const response = await authedFetch(`${API_BASE}/api/admin/lantern/controls`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(parentToken ? { Authorization: 'Bearer ' + parentToken } : {}),
        },
        body: JSON.stringify(body),
        cache: 'no-store',
        ...(parentToken ? { withoutSession: true } : {}),
      })
      if (!response.ok) throw new Error('Control action failed')
      const payload = await response.json() as EvidenceResponse
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return

      if (action === 'export') {
        const readable = format !== 'json'
        if (readable && (!parentToken || !panel.current || !weekly || !sameSnapshot({
          items,
          weekly,
          decision,
          topics,
          strands,
          courseWeekly,
          stance,
          profileCode,
        }, payload))) {
          setControlError('The report has changed. Close and reopen it before saving.')
          return
        }
        if (format === 'print') {
          window.print()
          return
        }
        const exportCode = profileCode || sanitizeProfileCode(payload.profile_code)
        const filename = readable ? learningReportFilename(exportCode) : 'math-progress.json'
        const blob = readable ? readableCopy(panel.current!, exportCode) : new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' })
        const url = URL.createObjectURL(blob)
        try {
          const link = document.createElement('a')
          link.href = url
          link.download = filename
          document.body.appendChild(link)
          link.click()
          link.remove()
        } finally {
          URL.revokeObjectURL(url)
        }
        setControlNotice(readable
          ? `Learning report saved as ${filename}. Keep it private.`
          : 'Private learning record downloaded as math-progress.json.')
        return
      }

      if (family && (action === 'pause' || action === 'resume')) {
        // A signal only. Other windows fetch their own authoritative recommendation.
        try { localStorage.setItem(FAMILY_PAUSE_CHANGE, String(Date.now())) } catch { /* Home also offers a manual check. */ }
      }
      const updated = parseControls(payload.controls) ?? {}
      setControls(updated)
      setConfirmClear(false)
      const refreshedWeekly = parseWeekly(payload.weekly)
      if (refreshedWeekly) {
        if (Array.isArray(payload.dimensions)) applySnapshot(payload)
        else {
          setWeekly(refreshedWeekly)
          setStance(null)
          setDecision(null)
        }
        setInitialPaused(Boolean(updated.paused_until))
        setPauseChanged(false)
      } else if (action === 'pause' || action === 'resume') {
        setPauseChanged(true)
      }
      if (action === 'pause') {
        if (updated.paused_until) setPauseUntil(updated.paused_until)
        setControlNotice(
          updated.paused_until
            ? `Lessons, quizzes and reviews paused until ${localDay(updated.paused_until) || updated.paused_until}. Saved work stays intact.`
            : 'Lessons, quizzes and reviews paused. Saved work stays intact.',
        )
      } else if (action === 'resume') {
        setControlNotice('Lessons, quizzes and reviews resumed. Saved work stays intact.')
      } else if (action === 'clear_placement') {
        setControlNotice('Untested placement cleared. Earned evidence was kept.')
      }
      onLoaded?.()
    } catch {
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return
      setControls(null)
      setInitialPaused(false)
      setPauseChanged(false)
      setConfirmClear(false)
      setControlNotice('')
      setControlError('Could not complete that control action. Reopen the record and try again.')
    } finally {
      if (seq === requestSeqRef.current && activeStudentRef.current === targetStudent) {
        setControlBusy(false)
      }
    }
  }

  const ready = family && completeHistory(items, weekly)
  const summary = ready && items && weekly ? overview(items, weekly) : null
  const decisionQuestion = decision?.question?.trim() ?? ''
  const weeklyMethod = weekly?.method?.trim() ?? ''
  const weeklyNextDue = weekly?.retention.next_due?.trim() ?? ''
  const rawWeeklyNext = weekly?.next?.trim() ?? ''
  let weeklyNext = rawWeeklyNext
  if (pauseChanged) {
    if (controls?.paused_until) {
      weeklyNext = `Lessons, quizzes and reviews are paused until ${localDay(controls.paused_until) || controls.paused_until}. Saved work stays intact.`
    } else if (initialPaused) {
      weeklyNext = 'Lessons, quizzes and reviews have resumed. Saved work stays intact; reopen lesson progress to refresh the next step.'
    }
  }
  // A partial topic prompt must never borrow the other lesson's instructions.
  const weeklyAsk = (stance ? stance.ask : weekly?.ask)?.trim() ?? ''
  const weeklyOffline = (stance ? stance.offline : weekly?.offline)?.trim() ?? ''
  const duplicateRecentExample = Boolean(weekly && sameExample(weekly.example, weekly.retention.latest))
  const showRecentExample = Boolean(weekly?.example && !duplicateRecentExample)
  const hasDelayedCheck = Boolean(weekly?.retention.latest && weekly.retention.latest.question.trim())
  const minPauseDate = localDateOffset(1)
  const weeklyPracticeOnly = Boolean(
    weekly
    && weekly.independent === 0
    && (weekly.helped > 0 || weekly.corrections > 0 || weekly.example?.source === 'practice' || Boolean(weeklyMethod)),
  )

  const reviewedTopicsWithChecks = topics.filter(t => t.independent > 0).length
  const courseRetained = topics.filter(t => t.status === 'retained')
  const courseDemonstrated = topics.filter(t => t.status === 'demonstrated')
  const courseEarly = topics.filter(t => t.status === 'early_check')
  const courseGaps = topics.filter(t => t.status === 'needs_check' || t.status === 'mixed')
  const coursePlacementMisses = topics.filter(
    t => t.status === 'placement' && typeof t.placement_correct === 'number' && Number.isFinite(t.placement_correct) && t.placement > 0 && t.placement_correct < t.placement && !t.placement_retry?.all_misses_corrected,
  )
  const coursePracticed = topics.filter(t => t.status === 'practiced')
  const courseLimited = topics.filter(t => t.status === 'limited')
  const coursePlacementPassed = topics.filter(
    t => t.status === 'placement' && typeof t.placement_correct === 'number' && Number.isFinite(t.placement_correct) && t.placement > 0 && t.placement_correct >= t.placement,
  )
  const coursePlacementOther = topics.filter(
    t => t.status === 'placement' && (t.placement_retry?.all_misses_corrected
      || !(typeof t.placement_correct === 'number' && Number.isFinite(t.placement_correct) && t.placement > 0)),
  )
  const courseUncertain = [...coursePracticed, ...courseLimited, ...coursePlacementPassed, ...coursePlacementOther]
  const lanternHasStrength = Boolean(
    items?.some(item => item.status === 'demonstrated' && item.attempts > 0)
    || (weekly?.retention.latest?.correct && !weekly.retention.latest.assisted),
  )
  const lanternHasGap = Boolean(
    items?.some(item => item.status === 'missed' && item.attempts > 0)
    || weekly?.retention.state === 'needs_check',
  )
  const lanternUntouched = Boolean(
    weekly
    && weekly.independent === 0
    && !weeklyPracticeOnly && !weekly.guided_items
    && items?.every(item => item.attempts === 0 && item.helped === 0 && item.corrections === 0),
  )
  const hasLanternIndependentCheck = Boolean(
    (weekly?.independent ?? 0) > 0
    || items?.some(item => item.attempts > 0)
    || Boolean(weekly?.retention.latest)
    || Boolean(weekly?.retention.previous)
    || (weekly?.retention.checks ?? 0) > 0,
  )
  const courseTopicsWithIndependentChecks = reviewedTopicsWithChecks + (hasLanternIndependentCheck ? 1 : 0)
  const calculationItem = items?.find(item => item.dimension === 'calculation')
  const hasCalculationIndependentCheck = Boolean(
    (calculationItem?.attempts ?? 0) > 0
    || Boolean(weekly?.retention.latest)
    || Boolean(weekly?.retention.previous)
    || (weekly?.retention.checks ?? 0) > 0,
  )
  const hasCalculationIndependentPass = Boolean(
    (calculationItem?.status === 'demonstrated' && calculationItem.attempts > 0)
    || (weekly?.retention.latest?.correct === true && !weekly.retention.latest.assisted),
  )
  const retentionStatusText = weekly
    ? (weekly.retention.state === 'waiting'
        ? (hasCalculationIndependentPass
            ? retentionLabel.waiting
            : hasCalculationIndependentCheck
              ? 'No independent pass yet'
              : 'Not checked independently yet')
        : (retentionLabel[weekly.retention.state] ?? weekly.retention.state))
    : ''
  const hasOtherTopicActivity = topics.some(t => t.status !== 'untested')
  const skyEstimates = new Set(weekly?.sky_estimated_ids ?? [])
  const lanternPlacement = weekly?.lantern_placement ?? 0
  const lanternPlacementCorrect = weekly?.lantern_placement_correct
  const clearedPlacement = coursePlacementPassed.map(t => `${t.title} (${t.placement_correct}/${t.placement})`)
  const lanternClearedPlacement = lanternUntouched && !lanternHasGap && !hasLanternIndependentCheck
    && !weekly?.guided_items && lanternPlacement > 0 && lanternPlacementCorrect === lanternPlacement
  if (lanternClearedPlacement) clearedPlacement.push(`Two-digit multiplication (${lanternPlacementCorrect}/${lanternPlacement})`)
  const showStrandMap = strands.length > 0 && (hasOtherTopicActivity || !lanternUntouched || lanternPlacement > 0)
  const formatStrandLine = (s: StrandSummary) => {
    const parts: string[] = []
    if (s.retained > 0) parts.push(`${s.retained} retained`)
    if (s.demonstrated > 0) parts.push(`${s.demonstrated} demonstrated`)
    if (s.needs_attention > 0) parts.push(`${s.needs_attention} needs attention`)
    parts.push(...progressParts([s]))
    if (s.not_reached > 0) parts.push(`${s.not_reached} not checked yet`)
    return parts.length > 0 ? `${s.strand}: ${parts.join(' · ')}` : `${s.strand}: 0 topics`
  }
  const gapsWithDetails = courseGaps.filter(t => Boolean(t.observed_pattern || (t.blocked_by && t.blocked_by.length > 0)))
  const gapsWithExamples = courseGaps.filter(t => (t.recent_misses?.length ?? 0) > 0)
  const formatDisplayDate = (raw?: string) => (raw ? (localDay(raw) || raw) : '')
  const latestDatedDay = (list: ReviewedTopic[]) => {
    let best = ''
    let bestMs = -Infinity
    for (const t of list) {
      const raw = t.timestamp ?? t.date
      if (!raw) continue
      const ms = Date.parse(raw)
      if (Number.isFinite(ms) && ms > bestMs) {
        bestMs = ms
        best = raw
      } else if (!best) {
        best = raw
      }
    }
    return formatDisplayDate(best)
  }
  const formatTopicSummary = (list: ReviewedTopic[]) => list.map(t => {
    const parts: string[] = []
    if (t.independent > 0) {
      parts.push(`${t.correct}/${t.independent}`)
      if (t.status === 'mixed' && (t.recent_streak ?? 0) >= 2) {
        parts.push(`latest ${t.recent_streak} correct`)
      }
    } else if (t.practice > 0) {
      if (t.placement > 0 && typeof t.placement_correct === 'number' && t.placement_correct < t.placement) {
        parts.push(formatPlacementOutcome(t.placement, t.placement_correct, t.placement_dont_know, t.placement_retry))
      }
      parts.push(formatPracticeOutcome(t.practice, t.practice_correct))
    } else if (t.placement > 0) {
      parts.push(formatPlacementOutcome(t.placement, t.placement_correct, t.placement_dont_know, t.placement_retry))
    }
    return parts.length > 0 ? `${t.title} (${parts.join('; ')})` : t.title
  }).join(', ')
  const formatTopicWithStatus = (list: ReviewedTopic[]) => list.map(t => {
    const parts: string[] = []
    if (t.independent > 0) {
      parts.push(`${t.correct}/${t.independent}${t.status === 'mixed' && (t.recent_streak ?? 0) >= 2 ? `, latest ${t.recent_streak} correct` : ''}`)
    } else if (t.practice > 0) {
      if (t.placement > 0 && typeof t.placement_correct === 'number' && t.placement_correct < t.placement) {
        parts.push(formatPlacementOutcome(t.placement, t.placement_correct, t.placement_dont_know, t.placement_retry))
      }
      parts.push(formatPracticeOutcome(t.practice, t.practice_correct))
    } else if (t.placement > 0) {
      parts.push(formatPlacementOutcome(t.placement, t.placement_correct, t.placement_dont_know, t.placement_retry))
    }
    const detail = parts.length > 0 ? ` (${parts.join('; ')})` : ''
    return `${t.title} — ${topicStatusLabel[t.status].toLowerCase()}${detail}`
  }).join('; ')
  const courseSameDayRecovery = topics.filter(t => t.same_day_recovery && (t.recent_streak ?? 0) >= 2 && t.status !== 'needs_check' && t.status !== 'mixed' && t.status !== 'early_check')
  const latestStrengthDay = latestDatedDay([...courseRetained, ...courseDemonstrated])
  const latestGapDay = latestDatedDay(courseGaps)
  const courseNotReachedCount = topics.filter(t => t.status === 'untested').length
  const overviewParts: string[] = []
  if (showStrandMap) {
    const totalRetained = strands.reduce((sum, s) => sum + s.retained, 0)
    const totalDemonstrated = strands.reduce((sum, s) => sum + s.demonstrated, 0)
    const totalNeedsAttention = strands.reduce((sum, s) => sum + s.needs_attention, 0)
    const totalNotReached = strands.reduce((sum, s) => sum + s.not_reached, 0)
    if (totalRetained > 0) overviewParts.push(`${totalRetained} retained`)
    if (totalDemonstrated > 0) overviewParts.push(`${totalDemonstrated} demonstrated`)
    if (totalNeedsAttention > 0) overviewParts.push(`${totalNeedsAttention} needing attention`)
    overviewParts.push(...progressParts(strands))
    if (totalNotReached > 0) overviewParts.push(`${totalNotReached} not checked yet`)
  } else {
    if (courseRetained.length > 0) overviewParts.push(`${courseRetained.length} retained`)
    if (courseDemonstrated.length > 0) overviewParts.push(`${courseDemonstrated.length} demonstrated`)
    const fallbackAttention = courseGaps.length + (lanternHasGap ? 1 : 0)
    if (fallbackAttention > 0) overviewParts.push(`${fallbackAttention} needing attention`)
    if (courseEarly.length + courseUncertain.length > 0) {
      overviewParts.push(`${courseEarly.length + courseUncertain.length} in progress or uncertain`)
    }
    if (hasOtherTopicActivity && courseNotReachedCount > 0) {
      overviewParts.push(`${courseNotReachedCount} not checked yet`)
    }
  }
  return <div className="mt-2 text-sm min-w-0">
    <button type="button" className="report-no-print min-h-11 text-mathua-blue underline underline-offset-4"
      disabled={busy} aria-expanded={!!items} onClick={() => void toggle()}>
      {busy ? 'Opening progress…' : family
        ? (items ? 'Close learning report' : 'Open learning report')
        : (items ? 'Hide lesson progress' : 'View lesson progress')}
    </button>
    {family && items && <button type="button"
      className="report-no-print ml-3 min-h-11 text-mathua-blue underline underline-offset-4"
      disabled={busy || controlBusy} onClick={() => void toggle(true)}>Refresh report</button>}
    {error && <p role="alert">Could not open this private record. Try again.</p>}
    {items && <section aria-label={family ? 'Grade 4 learning progress' : 'Lantern lesson progress'} className="space-y-3 break-words w-full max-w-md min-w-0 whitespace-normal">
      <div ref={panel} data-report-panel={family && ready ? 'grade4-course' : undefined}>
        {family && !ready && (
          <p role="alert">The learning history is incomplete. Reopen the report to check for missing results.</p>
        )}
        {family && summary && weekly && (
          <>
            <div role="region" aria-label="Learning summary" data-learning-summary="">
              <div data-report-block="" data-scope="">
                <p data-report-text="">Nightfall · Grade 4 Learning Report</p>
                <h2 data-report-text="h1">Grade 4 Mathematics Course</h2>
                {profileCode && <p data-report-text="" data-profile-code={profileCode}>Profile {profileCode}</p>}
                <p data-report-text="">74 topics in the course · {localStamp(weekly.window_start)} to {localStamp(weekly.as_of)}</p>
                <p data-report-text="" data-generated="">Generated {localStamp(weekly.as_of)}</p>
              </div>
              <div data-report-block="" data-counts="">
                <h3 data-report-text="h2">Course overview</h3>
                {weekly.future_answers && <p data-report-text="">Some answers are dated after this report. They are saved and left out of these results. Check the device clock.</p>}
                {weekly.partial_history && <p data-report-text="">Partial record: some earlier attempt details are unavailable in this history. Counts reflect recorded items only.</p>}
                {overviewParts.length > 0 && <p data-report-text="">{overviewParts.join(' · ')}</p>}
                {courseTopicsWithIndependentChecks === 0 && !weekly.partial_history && (
                  <p data-report-text="">No independent checks on record across the Grade 4 course yet.</p>
                )}
                {skyEstimates.size > 0 && (
                  <p data-report-text="">Night Sky also charts {skyEstimates.size} {skyEstimates.size === 1 ? 'topic' : 'topics'} estimated from the starting check. {skyEstimates.size === 1 ? 'It stays' : 'They stay'} under Not checked yet until there is direct work.</p>
                )}
                {(weeklyNextDue || topics.some(t => t.recall_state === 'soon' || t.recall_state === 'due')) && (
                  <p data-report-text="">Mathua schedules reviews. Your child can choose Open review when it appears on Home. No parent setup is needed.</p>
                )}
                {(courseGaps.length > 0 || lanternHasGap) && (() => {
                  const attentionCount = courseGaps.length + (lanternHasGap ? 1 : 0)
                  const attentionParts: string[] = []
                  if (lanternHasGap) attentionParts.push('Two-digit multiplication (needs a fresh check)')
                  if (courseGaps.length > 0) attentionParts.push(formatTopicWithStatus(courseGaps))
                  return (
                    <p data-report-text="" data-testid="course-overview-attention" className="font-semibold">
                      Needs attention now ({attentionCount}): {attentionParts.join('; ')}.
                    </p>
                  )
                })()}
                {courseTopicsWithIndependentChecks > 0 && (
                  <p data-report-text="">{courseTopicsWithIndependentChecks} Grade 4 {courseTopicsWithIndependentChecks === 1 ? 'topic has' : 'topics have'} independent checks on record.</p>
                )}
              </div>
              <div data-report-block="" data-next="">
                <h3 data-report-text="h3">Next from Mathua</h3>
                <p data-report-text="">{weeklyNext || 'The next assignment is unavailable. Reopen the report to check again.'}</p>
                {!controls?.paused_until && !pauseChanged && (weekly.next_reason || decision?.reason) && (
                  <p data-report-text="">{weekly.next_reason || decision?.reason}</p>
                )}
                {!controls?.paused_until && !pauseChanged && (weekly.due_review_count ?? 0) > 0 && (
                  <p data-report-text="">
                    Due for review right now: {weekly.due_review_count} {weekly.due_review_count === 1 ? 'skill' : 'skills'}
                    {weekly.due_review_titles && weekly.due_review_titles.length > 0
                      ? ` (${weekly.due_review_titles.join(', ')}${(weekly.due_review_count ?? 0) > weekly.due_review_titles.length ? ` +${(weekly.due_review_count ?? 0) - weekly.due_review_titles.length} more` : ''})`
                      : ''}. Mathua chooses the highest-priority task next, which may be a different skill.
                  </p>
                )}
              </div>
              {!controls?.paused_until && !pauseChanged && stance && (
                <div data-report-block="" data-testid="parent-stance">
                  <h3 data-report-text="h3">Parent stance · {stance.headline}</h3>
                  <p data-report-text="">{stance.reason}</p>
                </div>
              )}
              {!pauseChanged && weeklyAsk && (Boolean(stance) || !(lanternUntouched && hasOtherTopicActivity)) && <div data-report-block="">
                <h3 data-report-text="h3">Ask at home{stance?.focus_title ? ` · ${stance.focus_title}` : ''} (optional)</h3>
                <p data-report-text="">{weeklyAsk}</p>
                {weeklyOffline && <p data-report-text="">{weeklyOffline}</p>}
              </div>}
              {showStrandMap && (
                <div data-report-block="" data-testid="course-strand-map">
                  <h3 data-report-text="h3">By math strand</h3>
                  {strands.map(s => (
                    <p key={s.strand} data-report-text="">{formatStrandLine(s)}</p>
                  ))}
                </div>
              )}
              {(() => {
                const gapsBlock = (
                  <div key="gaps" data-report-block="">
                    <h3 data-report-text="h3">What to check next</h3>
                    {courseGaps.length > 0 && (
                      <>
                        <p data-report-text="">Needs attention: {formatTopicWithStatus(courseGaps)}.</p>
                        {latestGapDay && <p data-report-text="">Latest check among listed topics needing attention · {latestGapDay}.</p>}
                        {gapsWithDetails.slice(0, 3).map(t => {
                          const bits: string[] = []
                          if (t.observed_pattern) {
                            const patternQuestions = t.observed_pattern_questions ?? 1
                            bits.push(patternQuestions >= 2
                              ? `observed across ${patternQuestions} questions — ${t.observed_pattern}`
                              : `coaching note for 1 missed question (one question cannot confirm a pattern) — ${t.observed_pattern}`)
                          }
                          if (t.blocked_by && t.blocked_by.length > 0) {
                            bits.push(`builds on ${t.blocked_by.join(', ')}`)
                          }
                          return <p key={t.concept_id} data-report-text="">{t.title}: {bits.join(' · ')}</p>
                        })}
                      </>
                    )}
                    {coursePlacementMisses.length > 0 && (
                      <p data-report-text="">Starting check items to revisit: {formatTopicSummary(coursePlacementMisses)}.</p>
                    )}
                    {coursePracticed.length > 0 && (
                      <p data-report-text="" data-testid="course-practiced-pending">Practiced, awaiting an independent check: {formatTopicSummary(coursePracticed)}.</p>
                    )}
                    {courseEarly.length > 0 && (
                      <p data-report-text="">Early checks (1 correct so far — not yet demonstrated): {formatTopicSummary(courseEarly)}.</p>
                    )}
                    {courseLimited.length > 0 && (
                      <p data-report-text="">Limited independent evidence: {formatTopicSummary(courseLimited)}.</p>
                    )}
                    {clearedPlacement.length > 0 && (
                      <p data-report-text="" data-testid="course-placement-passed">
                        Cleared on starting check (provisional, not yet checked independently): {clearedPlacement.join(', ')}.
                      </p>
                    )}
                    {coursePlacementOther.length > 0 && (
                      <p data-report-text="" data-testid="course-placement-other">
                        Starting check only (provisional, not yet checked independently): {formatTopicSummary(coursePlacementOther)}.
                      </p>
                    )}
                    {lanternHasGap ? (
                      <>
                        <p data-report-text="">{summary.priority}</p>
                        {!lanternHasStrength && summary.reviewLabel && <p data-report-text="" className="font-semibold">{summary.reviewLabel}</p>}
                        {!lanternHasStrength && summary.reviewOutcome && <p data-report-text="">{summary.reviewOutcome}</p>}
                      </>
                    ) : lanternClearedPlacement ? null : lanternUntouched && (hasOtherTopicActivity || lanternPlacement > 0) ? (
                      <p data-report-text="">
                        {lanternPlacement > 0
                          ? `Two-digit multiplication has starting-check results only (${formatPlacementOutcome(lanternPlacement, lanternPlacementCorrect, weekly?.lantern_placement_dont_know, weekly?.lantern_placement_retry)}); not checked independently yet.`
                          : 'Two-digit multiplication has not been checked independently yet.'}
                      </p>
                    ) : !lanternHasStrength && courseGaps.length === 0 && coursePlacementMisses.length === 0 && courseEarly.length === 0 && courseUncertain.length === 0 ? (
                      <p data-report-text="">{summary.priority}</p>
                    ) : null}
                    {weeklyNextDue && <p data-report-text="">Next scheduled review · {formatDisplayDate(weeklyNextDue)}</p>}
                  </div>
                )
                const strengthsBlock = (
                  <div key="strengths" data-report-block="">
                    <h3 data-report-text="h3">Strengths across the course</h3>
                    {courseRetained.length > 0 && (
                      <p data-report-text="">Retained across a week or more: {formatTopicSummary(courseRetained)}.</p>
                    )}
                    {courseDemonstrated.length > 0 && (
                      <p data-report-text="">Demonstrated independently: {formatTopicSummary(courseDemonstrated)}.</p>
                    )}
                    {latestStrengthDay && (
                      <p data-report-text="">Latest check among listed retained or demonstrated topics · {latestStrengthDay}.</p>
                    )}
                    {courseSameDayRecovery.length > 0 && (
                      <p data-report-text="">Same-day recovery (delayed check still needed): {formatTopicSummary(courseSameDayRecovery)}.</p>
                    )}
                    {lanternHasStrength && (
                      <>
                        {summary.quizLabel && <p data-report-text="" className="font-semibold">Two-digit multiplication · {summary.quizLabel}</p>}
                        <p data-report-text="">Two-digit multiplication: {summary.skill}</p>
                        {summary.reviewLabel && <p data-report-text="" className="font-semibold">{summary.reviewLabel}</p>}
                        {summary.reviewOutcome && <p data-report-text="">{summary.reviewOutcome}</p>}
                      </>
                    )}
                    {courseRetained.length === 0 && courseDemonstrated.length === 0 && !lanternHasStrength && (
                      <p data-report-text="">There is not enough independent evidence across the Grade 4 course yet to mark a strength.</p>
                    )}
                  </div>
                )
                return courseGaps.length > 0 || lanternHasGap
                  ? [gapsBlock, strengthsBlock]
                  : [strengthsBlock, gapsBlock]
              })()}
              {courseWeekly && hasOtherTopicActivity && (
                <div data-report-block="" data-testid="course-weekly-movement">
                  <h3 data-report-text="h3">Course activity · Last 7 days</h3>
                  <p data-report-text="">
                    {(() => {
                      const bits: string[] = []
                      if ((courseWeekly.placement_items ?? 0) > 0) {
                        const pTotal = courseWeekly.placement_items ?? 0
                        const pQuestions = courseWeekly.placement_questions ?? 0
                        const pCorrect = courseWeekly.placement_correct
                        const pTopics = courseWeekly.placement_topics ?? 0
                        const hasRetries = pQuestions > 0 && pQuestions < pTotal
                        const score = hasRetries
                          ? (typeof pCorrect === 'number'
                              ? `${pCorrect} of ${pTotal} starting-check attempts right (${pQuestions} ${pQuestions === 1 ? 'question' : 'questions'})`
                              : `${pTotal} starting-check attempts (${pQuestions} ${pQuestions === 1 ? 'question' : 'questions'})`)
                          : (typeof pCorrect === 'number'
                              ? `${pCorrect} of ${pTotal} starting-check questions right`
                              : `${pTotal} starting-check ${pTotal === 1 ? 'question' : 'questions'}`)
                        bits.push(pTopics > 0
                          ? `${score} across ${pTopics} ${pTopics === 1 ? 'topic' : 'topics'}`
                          : score)
                        if (courseWeekly.placement_dont_know) {
                          bits.push(`${courseWeekly.placement_dont_know} “I don't know” ${courseWeekly.placement_dont_know === 1 ? 'response' : 'responses'} on the starting check`)
                        }
                      }
                      if (courseWeekly.independent > 0) {
                        bits.push(`${courseWeekly.active_topics} active ${courseWeekly.active_topics === 1 ? 'topic' : 'topics'} · ${courseWeekly.correct} of ${courseWeekly.independent} independent ${courseWeekly.independent === 1 ? 'check' : 'checks'} correct${courseWeekly.practice_items > 0 ? ` · ${courseWeekly.practice_items} practice ${courseWeekly.practice_items === 1 ? 'item' : 'items'}` : ''}`)
                      } else if (courseWeekly.practice_items > 0) {
                        bits.push(`${courseWeekly.practice_items} practice ${courseWeekly.practice_items === 1 ? 'item' : 'items'} across ${courseWeekly.active_topics} ${courseWeekly.active_topics === 1 ? 'topic' : 'topics'} · no independent checks in this period yet`)
                      } else if (bits.length > 0) {
                        bits.push('no independent checks in this period yet')
                      }
                      if ((weekly.guided_items ?? 0) > 0) {
                        const g = weekly.guided_items ?? 0
                        bits.push(`${g} Two-digit multiplication practice ${g === 1 ? 'wall' : 'walls'} (overall)`)
                      }
                      return bits.length > 0 ? `${bits.join(' · ')}.` : 'No course activity in the last 7 days.'
                    })()}
                  </p>
                  {courseWeekly.confirmed_retained && courseWeekly.confirmed_retained.length > 0 && (
                    <p data-report-text="">Confirmed retained this week: {courseWeekly.confirmed_retained.join(', ')}.</p>
                  )}
                  {courseWeekly.newly_demonstrated && courseWeekly.newly_demonstrated.length > 0 && (
                    <p data-report-text="">Newly demonstrated this week: {courseWeekly.newly_demonstrated.join(', ')}.</p>
                  )}
                  {courseWeekly.new_or_unresolved_needs && courseWeekly.new_or_unresolved_needs.length > 0 && (
                    <p data-report-text="">Active gaps this week: {courseWeekly.new_or_unresolved_needs.join(', ')}.</p>
                  )}
                  {courseWeekly.practiced_needs_check && courseWeekly.practiced_needs_check.length > 0 && (
                    <p data-report-text="">Practiced (needs independent check): {courseWeekly.practiced_needs_check.join(', ')}.</p>
                  )}
                </div>
              )}
              {!(courseWeekly && lanternUntouched && hasOtherTopicActivity) && (
                <div data-report-block="">
                  <h3 data-report-text="h3">Two-digit multiplication · Last 7 days</h3>
                  <p data-report-text="">{weekly.independent
                    ? weekly.correct + ' of ' + weekly.independent + ' correct independently'
                    : 'No independent checks in Two-digit multiplication during this period.'}</p>
                  {!(courseWeekly && hasOtherTopicActivity) && (weekly.guided_items ?? 0) > 0 && (
                    <p data-report-text="">
                      {weekly.guided_items} Two-digit multiplication practice {weekly.guided_items === 1 ? 'wall' : 'walls'} completed (overall).
                    </p>
                  )}
                  {(weekly.independent > 0 || weeklyPracticeOnly) && <p data-report-text="">
                    {weekly.helped} with a clue · {weekly.corrections} corrected
                  </p>}
                  {!lanternUntouched && weekly.retention.summary && weekly.retention.summary !== summary.priority && (
                    <p data-report-text="">{weekly.retention.summary}</p>
                  )}
                </div>
              )}
            </div>
            <div className="report-no-print" data-report-actions="">
              <button type="button" aria-expanded={expanded} aria-controls={workId} onClick={() => setExpanded(!expanded)}>
                {expanded ? 'Hide supporting work' : 'Show supporting work'}
              </button>
              {controls && <>
                <button type="button" disabled={controlBusy} onClick={() => { void runControl('export', 'html') }}>Download report</button>
                <button type="button" disabled={controlBusy} onClick={() => { void runControl('export', 'print') }}>Print or save PDF</button>
              </>}
            </div>
          </>
        )}
        {(!family || ready) && <div id={workId} data-work={family ? '' : undefined} hidden={family && !expanded} className="space-y-3">
          {!family && <p className="text-mathua-secondary">Latest independent result in each skill. Help and corrections are shown separately.</p>}
          {weekly && (
            <div className="border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
              {!family && <>
                <h3 className="font-semibold">This week</h3>
                {weekly.independent > 0 ? (
                  <p>{weekly.correct} of {weekly.independent} independent correct · {weekly.helped} with a clue · {weekly.corrections} corrected</p>
                ) : weeklyPracticeOnly ? (
                  <p>{weekly.helped} with a clue · {weekly.corrections} corrected</p>
                ) : null}
                {weeklyPracticeOnly ? (
                  <p className="text-mathua-secondary">Only practice or guided work this week.</p>
                ) : weekly.independent === 0 ? (
                  <p className="text-mathua-secondary">No independent checks this week.</p>
                ) : null}
              </>}
              {family && <div data-report-block="" data-work-heading="">
                <h2 data-report-text="h2">Supporting work</h2>
                <p data-report-text="">Weekly results count independent first answers on quizzes and eligible reviews. Clues and corrections are separate. The history below can include earlier work.</p>
              </div>}
              {showRecentExample && weekly.example && (
                <ExampleRecord family={family} heading={formatRecentHeading(weekly.example, family)} example={weekly.example} />
              )}
              <div data-report-block="" className="space-y-1 min-w-0 break-words">
                <p data-report-text="h3" className="font-medium">{family ? 'Two-digit multiplication retention' : 'Retention'} · {retentionStatusText}</p>
                {!family && <p>{weekly.retention.summary}</p>}
                {family && weekly.retention.previous && weekly.retention.latest && (weekly.retention.checks ?? 0) > 2 && (
                  <p data-report-text="">Most recent 2 of {weekly.retention.checks} reviews across this lesson</p>
                )}
                {weekly.retention.previous && <ExampleRecord family={family} heading={family ? 'Previous review' : 'Previous delayed check'} example={weekly.retention.previous} />}
                {weekly.retention.latest && <ExampleRecord family={family} heading={family ? 'Latest review' : 'Latest delayed check'} example={weekly.retention.latest} />}
                {!family && weeklyNextDue && <p className="text-mathua-secondary">Next due · {weeklyNextDue}</p>}
              </div>
              {weeklyMethod && (
                <div className="report-no-print border-t border-mathua-border pt-2 space-y-1" data-testid="shared-practice-method">
                  <p><span className="font-medium">Shared method (practice{weekly.method_prompt ? ` · ${weekly.method_prompt}` : ''}):</span> {weeklyMethod}</p>
                  {family && <p className="text-mathua-secondary text-xs">Shown on screen only; omitted from downloaded and printed copies for privacy.</p>}
                </div>
              )}
              {!family && weeklyNext && <p><span className="font-medium">Next:</span> {weeklyNext}</p>}
              {!family && weeklyAsk && <p><span className="font-medium">Ask:</span> {weeklyAsk}</p>}
              {!family && weeklyOffline && <p><span className="font-medium">Offline idea:</span> {weeklyOffline}</p>}
            </div>
          )}
          {decision && (!family || (decisionQuestion && !controls?.paused_until && !pauseChanged)) && (
            <div className="report-no-print border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
              {!family && <>
                <h3 className="font-semibold">Why this task</h3>
                <p>{decision.reason}</p>
              </>}
              {decision.assisted && (
                <p className="text-mathua-secondary">
                  {decisionQuestion ? 'Requested a clue on the previous item (unscored practice).' : 'Requested a clue (unscored practice).'}
                </p>
              )}
              {decisionQuestion && (
                <div className="space-y-1 min-w-0 break-words">
                  <p className="font-medium">Next question</p>
                  <blockquote>{decisionQuestion}</blockquote>
                </div>
              )}
            </div>
          )}
          {family && gapsWithExamples.length > 0 && (
            <div data-report-block="" data-testid="topic-miss-examples" className="border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
              <h2 data-report-text="h2">Recent missed examples across Grade 4 topics</h2>
              {gapsWithExamples.slice(0, 4).map(t => (
                <div key={t.concept_id} data-report-block="" className="space-y-1">
                  <h3 data-report-text="h3" className="font-semibold">{t.title}</h3>
                  {(t.recent_misses ?? []).map((m, idx) => (
                    <div key={`${t.concept_id}-${idx}`} data-report-block="" className="space-y-0.5 pl-2">
                      <blockquote data-report-text="blockquote">{m.question}</blockquote>
                      <p data-report-text="">
                        Response · {m.answer || '(blank)'} · {m.source === 'review' ? 'Review' : m.source === 'practice' ? 'Practice' : 'Quiz'}
                        {(m.timestamp || m.date) ? ` · ${formatDisplayDate(m.timestamp ?? m.date)}` : ''}
                        {m.rushed ? ' · Fast reply (< 4s)' : ''}
                      </p>
                      {m.pattern && <p data-report-text="">Coaching note · {m.pattern}</p>}
                    </div>
                  ))}
                </div>
              ))}
            </div>
          )}
          {family && topics.some(t => t.status !== 'untested') && (() => {
            const areaFor = (t: ReviewedTopic): string => {
              if (t.strand) return t.strand
              const cid = t.concept_id
              if (cid === 'arith.word.comparison' || cid === 'arith.ops.fact_families' || cid === 'arith.ops.doubling_halving' || cid === 'arith.order_ops.basic') {
                return 'Multiplication, division and factors'
              }
              if (cid === 'arith.word.multi_step') return 'Measurement, data and patterns'
              if (cid.startsWith('geo.')) return 'Geometry'
              if (cid.startsWith('frac.') || cid.startsWith('arith.dec.')) return 'Fractions and decimals'
              if (cid.startsWith('arith.place.') || cid.startsWith('arith.round.') || cid.startsWith('arith.compare.')) return 'Number and place value'
              if (cid.startsWith('arith.mult.') || cid.startsWith('arith.div.') || cid.startsWith('arith.factor.')) return 'Multiplication, division and factors'
              if (cid.startsWith('arith.add.') || cid.startsWith('arith.sub.') || cid.startsWith('arith.estimate.') || cid.startsWith('arith.ops.')) return 'Addition and subtraction'
              return 'Measurement, data and patterns'
            }
            const areaOrder = [
              'Number and place value',
              'Addition and subtraction',
              'Multiplication, division and factors',
              'Fractions and decimals',
              'Geometry',
              'Measurement, data and patterns',
            ]
            const activeTopics = topics.filter(t => t.status !== 'untested')
            const untestedTopics = topics.filter(t => t.status === 'untested')
            const renderTopicLine = (t: ReviewedTopic) => {
              const details: string[] = []
              if (t.status === 'untested' && skyEstimates.has(t.concept_id)) details.push('Night Sky estimate from starting check')
              // Supporting work accounts for each source, even after the
              // topic progresses from placement to practice or a fresh check.
              if (t.placement > 0) {
                details.push(formatPlacementOutcome(t.placement, t.placement_correct, t.placement_dont_know, t.placement_retry))
              }
              if (t.independent > 0) {
                details.push(`${t.correct} of ${t.independent} independent`)
                if (t.practice > 0) details.push(`${t.practice} practice`)
                if (t.status === 'mixed' && (t.recent_streak ?? 0) >= 2) {
                  details.push(`latest ${t.recent_streak} correct`)
                }
                if (t.same_day_recovery) {
                  details.push('same-day recovery · delayed check still needed')
                }
              } else if (t.practice > 0) {
                details.push(formatPracticeOutcome(t.practice, t.practice_correct))
              }
              if (t.recall_state === 'due') {
                details.push('review due now')
              } else if (t.recall_state === 'soon' && t.next_review_due) {
                details.push(`review soon · ${formatDisplayDate(t.next_review_due)}`)
              }
              if (t.blocked_by && t.blocked_by.length > 0 && t.status !== 'untested') {
                details.push(`builds on ${t.blocked_by.join(', ')}`)
              }
              if ((t.dont_know_count ?? 0) > 0) {
                details.push(`${t.dont_know_count} skipped ("I don't know")`)
              }
              // A review date and a past result can appear in the same row.
              const dateLabel = t.recall_state === 'soon' && t.next_review_due
                ? (t.independent > 0 ? 'Last independent check ' : 'Last activity ')
                : ''
              return (
                <p key={t.concept_id} data-report-text="">
                  {t.title} · {topicStatusLabel[t.status]}
                  {details.length > 0 ? ` (${details.join(' · ')})` : ''}
                  {(t.timestamp || t.date) ? ` · ${dateLabel}${formatDisplayDate(t.timestamp ?? t.date)}` : ''}
                </p>
              )
            }
            const lanternCoreDimDemo = (dim: string) =>
              Boolean(items?.some(item => item.dimension === dim && item.status === 'demonstrated' && item.attempts > 0))
            const lanternAllCoreDemo =
              lanternCoreDimDemo('calculation')
              && lanternCoreDimDemo('reasoning')
              && lanternCoreDimDemo('application')
            const lanternHasActivity = Boolean(
              items?.some(item => item.attempts + item.helped + item.corrections > 0)
              || weeklyPracticeOnly || Boolean(weekly?.guided_items)
              || (weekly && weekly.retention.state !== 'waiting'),
            )
            const lanternActive = lanternHasGap || lanternAllCoreDemo || lanternHasActivity || lanternPlacement > 0
            const lanternProgress = lanternHasGap
              ? 'Two-digit multiplication · Needs a fresh check (details below)'
              : weekly?.retention.state === 'retained' && lanternAllCoreDemo
                ? 'Two-digit multiplication · Retained across a week or more (details below)'
                : lanternAllCoreDemo
                  ? 'Two-digit multiplication · Demonstrated independently (details below)'
                  : lanternHasActivity
                    ? hasLanternIndependentCheck
                      ? 'Two-digit multiplication · In progress (details below)'
                      : `Two-digit multiplication · ${topicStatusLabel.practiced}`
                    : ''
            const lanternLabel = lanternProgress || `Two-digit multiplication · ${topicStatusLabel.placement}`
            const lanternTopicLine = lanternPlacement > 0
              ? [
                  `${lanternLabel} (${formatPlacementOutcome(lanternPlacement, lanternPlacementCorrect, weekly?.lantern_placement_dont_know, weekly?.lantern_placement_retry)})`,
                  formatDisplayDate(weekly?.lantern_placement_timestamp),
                ].filter(Boolean).join(' · ')
              : lanternProgress || (skyEstimates.has('arith.mult.double')
                ? 'Two-digit multiplication · Not checked yet (Night Sky estimate from starting check)'
                : 'Two-digit multiplication · Not checked yet')
            return (
              <div data-report-block="" className="border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
                <h2 data-report-text="h2">Grade 4 course topics</h2>
                <p data-report-text="">Starting-check results are provisional, and practice is guided. A topic counts as demonstrated after fresh independent answers on different problems, and retained after a fresh independent check at least a week later with no misses in between.</p>
                <p data-report-text="">Course total: {topics.length + 1} Grade 4 topics.</p>
                {areaOrder.map(area => {
                  const group = activeTopics.filter(t => areaFor(t) === area)
                  const includeLanternHere = area === 'Multiplication, division and factors' && lanternActive
                  if (group.length === 0 && !includeLanternHere) return null
                  return (
                    <div key={area} data-report-block="" className="space-y-1 pt-1">
                      <h3 data-report-text="h3" className="font-semibold text-xs uppercase tracking-wide text-mathua-secondary">{area}</h3>
                      {includeLanternHere && <p data-report-text="">{lanternTopicLine}</p>}
                      {group.map(renderTopicLine)}
                    </div>
                  )
                })}
                {(untestedTopics.length > 0 || !lanternActive) && (
                  <details data-report-block="" className="pt-1">
                    <summary data-report-text="h3" className="cursor-pointer text-xs text-mathua-secondary">
                      Not checked yet ({untestedTopics.length + (lanternActive ? 0 : 1)} {untestedTopics.length + (lanternActive ? 0 : 1) === 1 ? 'topic' : 'topics'})
                    </summary>
                    <div data-report-block="" className="mt-1 space-y-1 pl-2">
                      {!lanternActive && <p data-report-text="">{lanternTopicLine}</p>}
                      {untestedTopics.map(renderTopicLine)}
                    </div>
                  </details>
                )}
              </div>
            )
          })()}
          {(!family || !(lanternUntouched && hasOtherTopicActivity)) && <>
          {family && <div data-report-block="">
            <h2 data-report-text="h2">Two-digit multiplication · Quiz evidence</h2>
            <p data-report-text="">Each skill shows the latest independent quiz answer and the counts for all quizzes in this lesson. Review results appear separately.</p>
          </div>}
          {!family && hasDelayedCheck && items.length > 0 && (
            <div className="space-y-1 min-w-0 break-words">
              <h3 className="font-semibold">Earlier quiz evidence</h3>
              <p className="text-mathua-secondary">Prior independent quiz results remain visible below alongside the newer delayed check above.</p>
            </div>
          )}
          {!family && !hasDelayedCheck && items.some(item => item.attempts > 0) && (
            <h3 className="font-semibold">{weekly?.independent === 0 ? 'Earlier assessment results' : 'Latest assessment results'}</h3>
          )}
          {items.map(item => {
            const first = formatFirstResponse(item.first, family)
            const practiceOnly = item.status === 'unknown' && item.attempts === 0 && (item.helped > 0 || item.corrections > 0)
            const statusText = item.status === 'unknown' && item.attempts === 0 && item.helped > 0
              ? 'Still needs an independent answer'
              : family && item.status === 'demonstrated'
                ? (item.attempts === 1 ? 'Early check · 1 correct so far' : 'Latest independent check correct')
                : verdict[item.status]
            return <div key={item.dimension} data-report-block="" className="border-l-2 border-mathua-blue pl-3 min-w-0 break-words">
              <h3 data-report-text="h3" className="font-semibold">{label[item.dimension] ?? item.dimension} · {statusText}</h3>
              <p data-report-text="">{item.attempts} independent · {item.helped} with a clue · {item.corrections} corrected</p>
              {practiceOnly && <p data-report-text="" className="text-mathua-secondary">{family ? 'An independent answer is still needed.' : 'Practice or helped work only; not an independent pass yet.'}</p>}
              {family && (item.timestamp || item.date) && <p data-report-text="">Quiz · {formatDisplayDate(item.timestamp ?? item.date)}</p>}
              {item.question && <blockquote data-report-text="blockquote">{item.question}</blockquote>}
              {first && item.question && <p data-report-text="">First response · {first}</p>}
            </div>
          })}
          </>}
        </div>}
      </div>
      {controlNotice && <p role="status" aria-live="polite" className="report-no-print text-mathua-green">{controlNotice}</p>}
      {controlError && <p role="alert" className="report-no-print text-mathua-red">{controlError}</p>}
      {controls && (
        <div className="report-no-print border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
          <h3 className="font-semibold">Owner controls</h3>
          <p className="text-mathua-secondary">
            Pausing holds all lessons, quizzes and reviews until the date you choose. Saved work stays intact.
          </p>
          {controls.paused_until && (
            <p className="text-mathua-secondary">Lessons, quizzes and reviews paused until · {formatDisplayDate(controls.paused_until)}</p>
          )}
          <div className="space-y-2">
            <label htmlFor={pauseInputId} className="block text-mathua-secondary">
              Pause until
            </label>
            <div className="flex flex-wrap items-center gap-2">
              <input
                id={pauseInputId}
                type="date"
                min={minPauseDate}
                value={pauseUntil}
                onChange={e => {
                  setPauseUntil(e.target.value)
                  setControlError('')
                }}
                disabled={controlBusy}
                className="min-h-11 border border-mathua-border bg-mathua-code px-2 text-mathua-primary disabled:opacity-50"
              />
              <button
                type="button"
                disabled={controlBusy}
                onClick={() => { void runControl('pause') }}
                className="min-h-11 border border-mathua-blue px-3 text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
              >
                Pause lessons
              </button>
              {controls.paused_until && (
                <button
                  type="button"
                  disabled={controlBusy}
                  onClick={() => { void runControl('resume') }}
                  className="min-h-11 border border-mathua-border px-3 text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                >
                  Resume lessons
                </button>
              )}
            </div>
          </div>
          {controls.placement_seeded && (
            <div className="space-y-2">
              <p className="text-mathua-secondary">
                Clear placement removes only an untested placement for this lesson. It cannot grant mastery or erase earned evidence.
              </p>
              {!confirmClear ? (
                <button
                  type="button"
                  disabled={controlBusy}
                  onClick={() => {
                    setConfirmClear(true)
                    setControlError('')
                    setControlNotice('')
                  }}
                  className="min-h-11 border border-mathua-border px-3 text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                >
                  Clear placement
                </button>
              ) : (
                <div className="space-y-2 border border-mathua-border p-2">
                  <p>Remove the untested placement for this lesson? Earned evidence and mastery stay untouched.</p>
                  <div className="flex flex-wrap gap-2">
                    <button
                      type="button"
                      disabled={controlBusy}
                      onClick={() => { void runControl('clear_placement') }}
                      className="min-h-11 border border-mathua-blue px-3 text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                    >
                      Confirm clear placement
                    </button>
                    <button
                      type="button"
                      disabled={controlBusy}
                      onClick={() => setConfirmClear(false)}
                      className="min-h-11 border border-mathua-border px-3 text-mathua-secondary disabled:opacity-50"
                    >
                      Cancel
                    </button>
                  </div>
                </div>
              )}
            </div>
          )}
          <div>
            {family && <p>Private JSON record · Includes submitted methods and account controls. Keep this file private.</p>}
            <button
              type="button"
              disabled={controlBusy}
              onClick={() => { void runControl('export') }}
              className="min-h-11 border border-mathua-border px-3 text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
            >
              Export record
            </button>
          </div>
        </div>
      )}
    </section>}
  </div>
}
