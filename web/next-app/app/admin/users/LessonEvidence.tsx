'use client'

import { useEffect, useId, useRef, useState } from 'react'
import { API_BASE } from '../../../lib/api'
import { authedFetch } from '../../../lib/auth'

type DimensionKey = 'component' | 'calculation' | 'reasoning' | 'application'

type Dimension = {
  dimension: DimensionKey
  status: 'unknown' | 'demonstrated' | 'missed'
  attempts: number
  helped: number
  corrections: number
  question?: string
  first?: string
}

type Decision = {
  reason: string
  question?: string
  assisted: boolean
  first?: string
}

type Example = {
  question: string
  first?: string
  correct?: boolean
  assisted?: boolean
  correction?: string
  source: 'quiz' | 'review' | 'practice'
  date?: string
}

type WeeklyRetention = {
  state: 'waiting' | 'early' | 'retained' | 'needs_check'
  summary: string
  latest?: Example
  next_due?: string
}

type Weekly = {
  independent: number
  correct: number
  helped: number
  corrections: number
  example?: Example
  method?: string
  retention: WeeklyRetention
  next: string
  ask: string
  offline: string
}

type OwnerControls = {
  paused_until?: string
  placement_seeded?: boolean
}

type EvidenceResponse = {
  dimensions?: Dimension[]
  decision?: Decision
  weekly?: Weekly
  controls?: OwnerControls
}

type ControlAction = 'pause' | 'resume' | 'clear_placement' | 'export'

type ControlBody = {
  student_id: string
  action: ControlAction
  until?: string
}

type ControlsActionResponse = {
  controls?: OwnerControls
  weekly?: Weekly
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

const retentionLabel: Record<WeeklyRetention['state'], string> = {
  waiting: 'Waiting for delayed check',
  early: 'Early check only',
  retained: 'Retained on delayed check',
  needs_check: 'Needs follow-up check',
}

const UTC_DATE_RE = /^\d{4}-\d{2}-\d{2}$/

function utcDateOffset(days: number): string {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

function isFutureUtcDate(value: string): boolean {
  if (!UTC_DATE_RE.test(value)) return false
  const parsed = new Date(`${value}T00:00:00.000Z`)
  if (Number.isNaN(parsed.getTime()) || parsed.toISOString().slice(0, 10) !== value) {
    return false
  }
  return value > utcDateOffset(0)
}

function formatFirstResponse(raw?: string): string {
  const trimmed = raw?.trim()
  if (!trimmed) return ''
  return trimmed.replace(/^split,/, '').replaceAll(',', ' · ')
}

function formatExampleSource(example: Example): string {
  if (example.source === 'practice') return 'Practice (unscored)'
  if (example.source === 'review') {
    return example.assisted ? 'Delayed review · with a clue' : 'Delayed review · independent'
  }
  return example.assisted ? 'Quiz · with a clue' : 'Quiz · independent'
}

function formatRecentHeading(example: Example): string {
  if (example.source === 'quiz') return 'Recent quiz example'
  if (example.source === 'practice') return 'Recent practice example'
  return 'Recent delayed check'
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

function ExampleRecord({ heading, example }: { heading: string; example: Example }) {
  const question = example.question.trim()
  if (!question) return null
  const first = formatFirstResponse(example.first)
  const retry = formatFirstResponse(example.correction)
  const date = example.date?.trim()
  const sourceText = formatExampleSource(example)
  const metaText = date ? `${sourceText} · ${date}` : sourceText
  const isPractice = example.source === 'practice'

  let outcomeLine = ''
  if (isPractice) {
    if (first) outcomeLine = `Practice response · ${first} (unscored)`
  } else if (example.assisted) {
    if (first) outcomeLine = `First response (with a clue) · ${first}`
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
    <div className="space-y-1 min-w-0 break-words">
      <p className="font-medium">{heading}</p>
      <p className="text-mathua-secondary">{metaText}</p>
      <blockquote className="break-words">{question}</blockquote>
      {outcomeLine && <p>{outcomeLine}</p>}
      {retry && (
        <p>{isPractice ? `Practice retry · ${retry} (unscored)` : `Retry after first try · ${retry}`}</p>
      )}
    </div>
  )
}

export default function LessonEvidence({ student, parentToken }: { student: string; parentToken?: string }) {
  const pauseInputId = useId()
  const [items, setItems] = useState<Dimension[]>()
  const [decision, setDecision] = useState<Decision | null>(null)
  const [weekly, setWeekly] = useState<Weekly | null>(null)
  const [controls, setControls] = useState<OwnerControls | null>(null)
  const [initialPaused, setInitialPaused] = useState(false)
  const [pauseChanged, setPauseChanged] = useState(false)
  const [pauseUntil, setPauseUntil] = useState(() => utcDateOffset(7))
  const [confirmClear, setConfirmClear] = useState(false)
  const [controlBusy, setControlBusy] = useState(false)
  const [controlNotice, setControlNotice] = useState('')
  const [controlError, setControlError] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)

  const requestSeqRef = useRef(0)
  const activeStudentRef = useRef(student)

  useEffect(() => {
    activeStudentRef.current = student
    requestSeqRef.current += 1
    setItems(undefined)
    setDecision(null)
    setWeekly(null)
    setControls(null)
    setInitialPaused(false)
    setPauseChanged(false)
    setConfirmClear(false)
    setControlBusy(false)
    setControlNotice('')
    setControlError('')
    setPauseUntil(utcDateOffset(7))
    setBusy(false)
    setError(false)
  }, [student])

  useEffect(() => () => {
    requestSeqRef.current += 1
  }, [])

  async function toggle() {
    if (items) {
      requestSeqRef.current += 1
      setItems(undefined)
      setDecision(null)
      setWeekly(null)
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
      })
      if (!response.ok) throw new Error('Lesson progress unavailable')
      const data = await response.json() as EvidenceResponse
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return
      setItems(Array.isArray(data.dimensions) ? data.dimensions : [])
      const nextDecision = data.decision
      if (nextDecision && typeof nextDecision.reason === 'string' && nextDecision.reason.trim()) {
        setDecision(nextDecision)
      } else {
        setDecision(null)
      }
      setWeekly(parseWeekly(data.weekly))
      const parsedControls = parseControls(data.controls)
      setControls(parsedControls)
      setInitialPaused(Boolean(parsedControls?.paused_until))
      setPauseChanged(false)
      if (parsedControls?.paused_until && isFutureUtcDate(parsedControls.paused_until)) {
        setPauseUntil(parsedControls.paused_until)
      } else {
        setPauseUntil(utcDateOffset(7))
      }
    } catch {
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return
      setItems(undefined)
      setDecision(null)
      setWeekly(null)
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

  async function runControl(action: ControlAction) {
    if (controlBusy || !items || !controls) return
    const targetStudent = student
    const body: ControlBody = {
      student_id: targetStudent,
      action,
    }
    if (action === 'pause') {
      const trimmed = pauseUntil.trim()
      if (!isFutureUtcDate(trimmed)) {
        setControlNotice('')
        setControlError('Choose a future UTC date (YYYY-MM-DD).')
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
      })
      if (!response.ok) throw new Error('Control action failed')
      const payload = await response.json() as ControlsActionResponse
      if (seq !== requestSeqRef.current || activeStudentRef.current !== targetStudent) return

      if (action === 'export') {
        const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' })
        const url = URL.createObjectURL(blob)
        try {
          const link = document.createElement('a')
          link.href = url
          link.download = 'math-progress.json'
          document.body.appendChild(link)
          link.click()
          link.remove()
        } finally {
          URL.revokeObjectURL(url)
        }
        setControlNotice('Private learning record downloaded as math-progress.json.')
        return
      }

      const updated = parseControls(payload.controls) ?? {}
      setControls(updated)
      setConfirmClear(false)
      const refreshedWeekly = parseWeekly(payload.weekly)
      if (refreshedWeekly) {
        setWeekly(refreshedWeekly)
        setInitialPaused(Boolean(updated.paused_until))
        setPauseChanged(false)
      } else if (action === 'pause' || action === 'resume') {
        setPauseChanged(true)
      }
      if (action === 'pause') {
        if (updated.paused_until) setPauseUntil(updated.paused_until)
        setControlNotice(
          updated.paused_until
            ? `Lessons, quizzes and reviews paused until ${updated.paused_until} (UTC). Saved work stays intact.`
            : 'Lessons, quizzes and reviews paused. Saved work stays intact.',
        )
      } else if (action === 'resume') {
        setControlNotice('Lessons, quizzes and reviews resumed. Saved work stays intact.')
      } else if (action === 'clear_placement') {
        setControlNotice('Untested placement cleared. Earned evidence was kept.')
      }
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

  const decisionFirst = decision ? formatFirstResponse(decision.first) : ''
  const weeklyMethod = weekly?.method?.trim() ?? ''
  const weeklyNextDue = weekly?.retention.next_due?.trim() ?? ''
  const rawWeeklyNext = weekly?.next?.trim() ?? ''
  let weeklyNext = rawWeeklyNext
  if (pauseChanged) {
    if (controls?.paused_until) {
      weeklyNext = `Lessons, quizzes and reviews are paused until ${controls.paused_until} (UTC). Saved work stays intact.`
    } else if (initialPaused) {
      weeklyNext = 'Lessons, quizzes and reviews have resumed. Saved work stays intact; reopen lesson progress to refresh the next step.'
    }
  }
  const weeklyAsk = weekly?.ask?.trim() ?? ''
  const weeklyOffline = weekly?.offline?.trim() ?? ''
  const duplicateRecentExample = Boolean(weekly && sameExample(weekly.example, weekly.retention.latest))
  const showRecentExample = Boolean(weekly?.example && !duplicateRecentExample)
  const hasDelayedCheck = Boolean(weekly?.retention.latest && weekly.retention.latest.question.trim())
  const minPauseDate = utcDateOffset(1)
  const weeklyPracticeOnly = Boolean(
    weekly
    && weekly.independent === 0
    && (weekly.helped > 0 || weekly.corrections > 0 || weekly.example?.source === 'practice' || Boolean(weeklyMethod)),
  )

  return <div className="mt-2 text-sm min-w-0">
    <button type="button" className="min-h-11 text-mathua-blue underline underline-offset-4"
      disabled={busy} aria-expanded={!!items} onClick={toggle}>
      {busy ? 'Opening progress…' : items ? 'Hide lesson progress' : 'View lesson progress'}
    </button>
    {error && <p role="alert">Could not open this private record. Try again.</p>}
    {items && <section aria-label="Lantern lesson progress" className="space-y-3 break-words w-full max-w-md min-w-0 whitespace-normal">
      <p className="text-mathua-secondary">Latest independent result in each skill. Help and corrections are shown separately.</p>
      {weekly && (
        <div className="border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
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
          {showRecentExample && weekly.example && (
            <ExampleRecord heading={formatRecentHeading(weekly.example)} example={weekly.example} />
          )}
          {weeklyMethod && (
            <p><span className="font-medium">Shared method (practice):</span> {weeklyMethod}</p>
          )}
          <div className="space-y-1 min-w-0 break-words">
            <p className="font-medium">Retention · {retentionLabel[weekly.retention.state] ?? weekly.retention.state}</p>
            <p>{weekly.retention.summary}</p>
            {weekly.retention.latest && <ExampleRecord heading="Latest delayed check" example={weekly.retention.latest} />}
            {weeklyNextDue && <p className="text-mathua-secondary">Next due · {weeklyNextDue}</p>}
          </div>
          {weeklyNext && <p><span className="font-medium">Next:</span> {weeklyNext}</p>}
          {weeklyAsk && <p><span className="font-medium">Ask:</span> {weeklyAsk}</p>}
          {weeklyOffline && <p><span className="font-medium">Offline idea:</span> {weeklyOffline}</p>}
        </div>
      )}
      {decision && (
        <div className="border-l-2 border-mathua-border pl-3 space-y-1 min-w-0 break-words">
          <h3 className="font-semibold">Why this task</h3>
          <p>{decision.reason}</p>
          {decision.question && <blockquote>{decision.question}</blockquote>}
          {decision.assisted && <p className="text-mathua-secondary">With a clue</p>}
          {decisionFirst && <p>First response · {decisionFirst}</p>}
        </div>
      )}
      {hasDelayedCheck && items.length > 0 && (
        <div className="space-y-1 min-w-0 break-words">
          <h3 className="font-semibold">Earlier quiz evidence</h3>
          <p className="text-mathua-secondary">Prior independent quiz results remain visible below alongside the newer delayed check above.</p>
        </div>
      )}
      {!hasDelayedCheck && items.some(item => item.attempts > 0) && (
        <h3 className="font-semibold">{weekly?.independent === 0 ? 'Earlier assessment results' : 'Latest assessment results'}</h3>
      )}
      {items.map(item => {
        const first = formatFirstResponse(item.first)
        const practiceOnly = item.status === 'unknown' && item.attempts === 0 && (item.helped > 0 || item.corrections > 0)
        const statusText = item.status === 'unknown' && item.attempts === 0 && item.helped > 0
          ? 'Still needs an independent answer'
          : verdict[item.status]
        return <div key={item.dimension} className="border-l-2 border-mathua-blue pl-3 min-w-0 break-words">
          <h3 className="font-semibold">{label[item.dimension] ?? item.dimension} · {statusText}</h3>
          <p>{item.attempts} independent · {item.helped} with a clue · {item.corrections} corrected</p>
          {practiceOnly && <p className="text-mathua-secondary">Practice or helped work only; not an independent pass yet.</p>}
          {item.question && <blockquote>{item.question}</blockquote>}
          {first && <p>First response · {first}</p>}
        </div>
      })}
      {controlNotice && <p role="status" aria-live="polite" className="text-mathua-green">{controlNotice}</p>}
      {controlError && <p role="alert" className="text-mathua-red">{controlError}</p>}
      {controls && (
        <div className="border-l-2 border-mathua-border pl-3 space-y-2 min-w-0 break-words">
          <h3 className="font-semibold">Owner controls</h3>
          <p className="text-mathua-secondary">
            Pausing holds all lessons, quizzes and reviews until the UTC date you choose. Saved work stays intact.
          </p>
          {controls.paused_until && (
            <p className="text-mathua-secondary">Lessons, quizzes and reviews paused until · {controls.paused_until} (UTC)</p>
          )}
          <div className="space-y-2">
            <label htmlFor={pauseInputId} className="block text-mathua-secondary">
              Pause until (UTC date)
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
