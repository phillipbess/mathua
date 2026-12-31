'use client'

import { useState, useEffect, useEffectEvent, useRef } from 'react'
import { useRouter } from 'next/navigation'
import { toast } from 'sonner'
import { useTheme } from '../../hooks/useTheme'
import AppShell from '../../components/app-shell'
import Footer from '../../components/Footer'
import {
  startGoalDiagnostic,
  startGoalDiagnosticName,
  submitGoalAnswer,
  getGoalPlan,
  resumeGoalDiagnostic,
  skipGoalQuestion,
  retryGoalQuestion,
  type GoalDiagStartRes,
  type GoalPlanRes,
  type DiagnosticProgress,
} from '../../lib/api'
import { getErrorMessage, getErrorStatus, getPausedUntil, isFamilyPausedError } from '../../lib/api'
import { startAtQuestion } from '../../lib/focusClearOfTabs'
import { formatForGradingType, formatForQuestion, incompleteAnswerGuidance, type AnswerFormat } from '../../lib/answerFormat'
import { friendlyGraderFeedback } from '../../lib/choices'
import {
  MAX_SKIPS,
  toSubmitError,
  type SubmitError,
} from '../../components/SubmitErrorBlock'
import {
  ensureGuestId,
  ensureGuestToken,
  getGuestId,
  getToken,
  setUserInfo,
  getUserInfo,
} from '../../lib/auth'
import { concepts as conceptsData } from '../../lib/conceptData'
import { scopeSize } from '../../lib/diagnosticScope'
import type { MathFocusHandle } from '@/components/math/MathInput'
import { domainOrder, type DomainInfo } from './domains'
import {
  DiagnosticStep,
  FamilyResultsStep,
  FamilyWelcomeStep,
  ResultsStep,
  WelcomeStep,
} from './steps'
import { StudyBlockPauseBanner } from '../../components/nightfall/StudyBlockEndingCard'
import { useStudyBlockTimer } from '../../lib/nightfallStudyBlock'
import nightfall from './Nightfall.module.css'

const FAMILY_GOAL_CONCEPTS = [
  'arith.mult.double',
  'arith.sub.zeros',
  'arith.round.thousands',
  'frac.ops.compare',
]
const FAMILY_STORAGE_PREFIX = 'mathua_family_placement:'

type Step = 'welcome' | 'diagnostic' | 'results'

// MA parity: the Diagnostic doesn't have to be completed at once. The session
// id is kept in sessionStorage for Back/refresh and in localStorage for a later
// visit, so leaving the site does not throw the run away.
const DIAG_KEY = 'mathua_diag_session_onboard'
const STEP_KEY = 'mathua_onboard_step'
const DIAG_AT_KEY = 'mathua_diag_session_at'
// The server keeps the run for the same seven days (diagnosticRetention in
// internal/server/server.go). Offering a resume the server has already swept
// ends in "the server restarted and forgot this run", so the two must agree.
const RESUME_TTL_MS = 7 * 24 * 60 * 60 * 1000

// The session id used to live only in sessionStorage, which a phone discards
// when the tab or PWA closes. The diagnostic is long enough that leaving for a
// while is normal, so keep a dated copy in localStorage and fall back to the
// per-tab value for older browsers or private mode.
function readStoredSession(): { sid: string; step: string } {
  let sid = ''
  let step = ''
  try {
    const at = Number(localStorage.getItem(DIAG_AT_KEY) || '0')
    if (at && Date.now() - at < RESUME_TTL_MS) {
      sid = localStorage.getItem(DIAG_KEY) || ''
      step = localStorage.getItem(STEP_KEY) || ''
    } else if (at) {
      localStorage.removeItem(DIAG_KEY)
      localStorage.removeItem(STEP_KEY)
      localStorage.removeItem(DIAG_AT_KEY)
    }
  } catch { /* storage unavailable */ }
  if (!sid) {
    try {
      sid = sessionStorage.getItem(DIAG_KEY) || ''
      step = sessionStorage.getItem(STEP_KEY) || ''
    } catch { /* storage unavailable */ }
  }
  return { sid, step }
}

function storeSession(sid: string, step: string): void {
  try {
    sessionStorage.setItem(DIAG_KEY, sid)
    sessionStorage.setItem(STEP_KEY, step)
  } catch { /* storage unavailable */ }
  try {
    localStorage.setItem(DIAG_KEY, sid)
    localStorage.setItem(STEP_KEY, step)
    localStorage.setItem(DIAG_AT_KEY, String(Date.now()))
  } catch { /* storage unavailable */ }
}

function storeStep(step: string): void {
  try { sessionStorage.setItem(STEP_KEY, step) } catch { /* storage unavailable */ }
  try {
    localStorage.setItem(STEP_KEY, step)
    localStorage.setItem(DIAG_AT_KEY, String(Date.now()))
  } catch { /* storage unavailable */ }
}

function clearStoredSession(): void {
  try {
    sessionStorage.removeItem(DIAG_KEY)
    sessionStorage.removeItem(STEP_KEY)
  } catch { /* storage unavailable */ }
  try {
    localStorage.removeItem(DIAG_KEY)
    localStorage.removeItem(STEP_KEY)
    localStorage.removeItem(DIAG_AT_KEY)
  } catch { /* storage unavailable */ }
}

function clearStoredStep(): void {
  try { sessionStorage.removeItem(STEP_KEY) } catch { /* storage unavailable */ }
  try { localStorage.removeItem(STEP_KEY) } catch { /* storage unavailable */ }
}

function setStoredDemo(on: boolean): void {
  try {
    if (on) {
      sessionStorage.setItem(DEMO_KEY, '1')
      localStorage.setItem(DEMO_KEY, '1')
    } else {
      sessionStorage.removeItem(DEMO_KEY)
      localStorage.removeItem(DEMO_KEY)
    }
  } catch { /* storage unavailable */ }
}

function isStoredDemo(): boolean {
  try {
    return localStorage.getItem(DEMO_KEY) === '1' || sessionStorage.getItem(DEMO_KEY) === '1'
  } catch {
    return false
  }
}

const MAX_FAMILY_DRAFT_LEN = 200

interface FamilyDraft {
  question: string
  conceptId: string
  workId?: string
  stepIndex?: number
  answer: string
}

interface RetryOffer {
  question: string
  conceptId: string
  workId: string
  nextWorkId: string
}

function validRetryOffer(raw: unknown): raw is RetryOffer {
  if (!raw || typeof raw !== 'object') return false
  const item = raw as Record<string, unknown>
  return ['question', 'conceptId', 'workId', 'nextWorkId'].every(key =>
    typeof item[key] === 'string' && item[key].length > 0)
}

interface StoredSession {
  retryOffer?: RetryOffer
  sid: string
  step: string
  draft?: FamilyDraft
  lastStepIndex?: number
}

interface FamilyStoredPayload {
  retryOffer?: RetryOffer
  sid: string
  step: string
  at: number
  draft?: FamilyDraft
  lastStepIndex?: number
}

function sanitizeFamilyDraft(raw: unknown): FamilyDraft | undefined {
  if (!raw || typeof raw !== 'object') return undefined
  const obj = raw as Record<string, unknown>
  if (typeof obj.question !== 'string' || !obj.question) return undefined
  if (typeof obj.answer !== 'string') return undefined
  const answer = obj.answer.slice(0, MAX_FAMILY_DRAFT_LEN)
  if (!answer.trim()) return undefined
  const conceptId = typeof obj.conceptId === 'string' ? obj.conceptId : ''
  const workId = typeof obj.workId === 'string' && obj.workId ? obj.workId : undefined
  const stepIndex = typeof obj.stepIndex === 'number' && Number.isFinite(obj.stepIndex) && obj.stepIndex >= 0
    ? Math.floor(obj.stepIndex)
    : undefined
  const out: FamilyDraft = { question: obj.question, conceptId, answer }
  if (workId) out.workId = workId
  if (stepIndex !== undefined) out.stepIndex = stepIndex
  return out
}

function matchesFamilyDraft(
  draft: FamilyDraft | undefined,
  question: string,
  cid: string,
  workId?: string,
): draft is FamilyDraft {
  if (!draft || !question || draft.question !== question) return false
  if (draft.conceptId !== cid) return false
  const savedWorkId = draft.workId || ''
  const nextWorkId = workId || ''
  if ((savedWorkId || nextWorkId) && savedWorkId !== nextWorkId) return false
  return Boolean(draft.answer.trim())
}

function currentFamilyOwnerId(): string {
  try {
    if (getToken()) {
      return getUserInfo()?.student_id?.trim() || ''
    }
    return getGuestId()?.trim() || ''
  } catch {
    return ''
  }
}

function familyStorageKey(ownerId: string): string {
  return ownerId ? `${FAMILY_STORAGE_PREFIX}${ownerId}` : ''
}

function readFamilySession(ownerId: string): StoredSession {
  const key = familyStorageKey(ownerId)
  if (!key) return { sid: '', step: '' }
  for (const store of [localStorage, sessionStorage]) {
    try {
      const raw = store.getItem(key)
      if (!raw) continue
      const parsed = JSON.parse(raw) as Partial<FamilyStoredPayload>
      const at = typeof parsed.at === 'number' ? parsed.at : 0
      if (at && Date.now() - at >= RESUME_TTL_MS) {
        store.removeItem(key)
        continue
      }
      if (typeof parsed.sid === 'string' && parsed.sid) {
        const lastStepIndex = typeof parsed.lastStepIndex === 'number' && Number.isFinite(parsed.lastStepIndex) && parsed.lastStepIndex >= 0
          ? Math.floor(parsed.lastStepIndex)
          : undefined
        return {
          sid: parsed.sid,
          step: typeof parsed.step === 'string' ? parsed.step : '',
          draft: sanitizeFamilyDraft(parsed.draft),
          retryOffer: validRetryOffer(parsed.retryOffer) ? parsed.retryOffer : undefined,
          lastStepIndex,
        }
      }
    } catch { /* storage unavailable */ }
  }
  return { sid: '', step: '' }
}

function storeFamilySession(
  ownerId: string,
  sid: string,
  step: string,
  draft?: FamilyDraft,
  lastStepIndex?: number,
  retryOffer?: RetryOffer,
): void {
  const key = familyStorageKey(ownerId)
  if (!key) return
  const cleanDraft = sanitizeFamilyDraft(draft)
  const payload: FamilyStoredPayload = { sid, step, at: Date.now() }
  if (cleanDraft) payload.draft = cleanDraft
  else if (retryOffer) payload.retryOffer = retryOffer
  if (typeof lastStepIndex === 'number' && Number.isFinite(lastStepIndex) && lastStepIndex >= 0) {
    payload.lastStepIndex = Math.floor(lastStepIndex)
  }
  const raw = JSON.stringify(payload)
  try { sessionStorage.setItem(key, raw) } catch { /* storage unavailable */ }
  try { localStorage.setItem(key, raw) } catch { /* storage unavailable */ }
}

function saveFamilyDraft(ownerId: string, sid: string, draft?: FamilyDraft): void {
  if (!ownerId || !sid) return
  const existing = readFamilySession(ownerId)
  if (existing.sid && existing.sid !== sid) return
  const incomingStep = draft?.stepIndex ?? 0
  const existingStep = Math.max(existing.lastStepIndex ?? 0, existing.draft?.stepIndex ?? 0)
  if (existing.sid === sid && existingStep > incomingStep) return
  const step = existing.sid === sid ? existing.step : 'diagnostic'
  storeFamilySession(ownerId, sid, step, draft, Math.max(existingStep, incomingStep))
}

function clearFamilyDraft(
  ownerId: string,
  sid: string,
  expected?: { question?: string; workId?: string; stepIndex?: number },
): void {
  if (!ownerId || !sid) return
  const existing = readFamilySession(ownerId)
  if (existing.sid !== sid) return
  const nextStepIndex = Math.max(existing.lastStepIndex ?? 0, expected?.stepIndex ?? 0)
  if (expected) {
    if (existing.draft) {
      const expQ = expected.question?.trim() || ''
      const expW = expected.workId?.trim() || ''
      const savedQ = existing.draft.question.trim()
      const savedW = existing.draft.workId?.trim() || ''
      const questionMatches = !expQ || savedQ === expQ
      const workMatches = !expW || !savedW || savedW === expW
      if (!questionMatches || !workMatches) {
        if (nextStepIndex > (existing.lastStepIndex ?? 0)) {
          storeFamilySession(ownerId, sid, existing.step, existing.draft, nextStepIndex)
        }
        return
      }
    } else if (nextStepIndex <= (existing.lastStepIndex ?? 0)) {
      return
    }
  }
  storeFamilySession(ownerId, sid, existing.step, undefined, nextStepIndex > 0 ? nextStepIndex : existing.lastStepIndex)
}

function isStaleFamilySession(ownerId: string, sid: string): boolean {
  if (currentFamilyOwnerId() !== ownerId) return true
  const existing = readFamilySession(ownerId)
  return Boolean(existing.sid && existing.sid !== sid)
}

function clearFamilySession(ownerId: string, expectedSid?: string): void {
  const key = familyStorageKey(ownerId)
  if (!key) return
  if (expectedSid) {
    const existing = readFamilySession(ownerId)
    if (existing.sid && existing.sid !== expectedSid) return
  }
  try { sessionStorage.removeItem(key) } catch { /* storage unavailable */ }
  try { localStorage.removeItem(key) } catch { /* storage unavailable */ }
}

function clearFamilyStep(ownerId: string, expectedSid?: string): void {
  const existing = readFamilySession(ownerId)
  if (!existing.sid) return
  if (expectedSid && existing.sid !== expectedSid) return
  storeFamilySession(ownerId, existing.sid, '', existing.draft, existing.lastStepIndex, existing.retryOffer)
}

// A guest run is saved under the browser's persistent guest id. Signup adopts
// that same row, so the diagnostic and its attempts survive account creation.
// The demo flag still means "not yet an account", not "will be discarded".
const DEMO_KEY = 'mathua_onboard_demo'

export default function OnboardPage() {
  const isFamily = process.env.MATHUA_GRADE4 === '1'
  const { mounted } = useTheme()
  const { push } = useRouter()

  const [step, setStep] = useState<Step>('welcome')
  const [loading, setLoading] = useState(false)
  const [confirming, setConfirming] = useState(false)
  const [familyError, setFamilyError] = useState('')
  const [pausedByParent, setPausedByParent] = useState(false)
  const [resumeApplied, setResumeApplied] = useState(false)
  const studyTimer = useStudyBlockTimer({
    active: isFamily && step === 'diagnostic',
  })
  const familyOwnerRef = useRef('')
  const serverDoneRef = useRef(false)
  const autoStartRef = useRef(false)

  const [domains, setDomains] = useState<DomainInfo[]>([])

  const sessionId = useRef('')
  const pendingProbe = useRef<string | undefined>(undefined)
  const gradedWorkIdRef = useRef<string | undefined>(undefined)
  function probeArgs(): [] | [string] {
    return isFamily && pendingProbe.current ? [pendingProbe.current] : []
  }
  const questionCardRef = useRef<HTMLElement>(null)
  const onboardInputRef = useRef<MathFocusHandle | null>(null)
  const [question, setQuestion] = useState('')
  const conceptId = useRef('')
  // Next question staged from the submit response, revealed by goNext(),
  // never fetched. Cleared on advance, so double-press is a no-op.
  const pendingNext = useRef<{ question: string; conceptId: string; conceptName: string; format: AnswerFormat } | null>(null)
  // A retry must repeat the same operation. Time waiting for the local
  // service to restart is not time spent solving the problem.
  const lastAttempt = useRef<{
    action: 'answer' | 'skip' | 'another'
    dontKnow: boolean
    elapsed?: number
  }>({ action: 'answer', dontKnow: false })
  const questionShownAt = useRef<number | null>(null)
  const hiddenSinceRef = useRef<number | null>(null)
  const hiddenMsRef = useRef<number>(0)

  function resetQuestionTimer() {
    const now = Date.now()
    questionShownAt.current = now
    hiddenMsRef.current = 0
    hiddenSinceRef.current = typeof document !== 'undefined' && document.visibilityState === 'hidden' ? now : null
  }

  function activeElapsedSeconds(): number {
    const now = Date.now()
    const shown = questionShownAt.current ?? now
    const extraHidden = hiddenSinceRef.current != null ? Math.max(0, now - hiddenSinceRef.current) : 0
    const activeMs = Math.max(0, now - shown - hiddenMsRef.current - extraHidden)
    return Math.max(0.5, activeMs / 1000)
  }

  useEffect(() => {
    if (typeof document === 'undefined') return
    const onVisibility = () => {
      if (document.visibilityState === 'hidden') {
        if (hiddenSinceRef.current == null) hiddenSinceRef.current = Date.now()
      } else if (hiddenSinceRef.current != null) {
        hiddenMsRef.current += Math.max(0, Date.now() - hiddenSinceRef.current)
        hiddenSinceRef.current = null
      }
    }
    document.addEventListener('visibilitychange', onVisibility)
    return () => document.removeEventListener('visibilitychange', onVisibility)
  }, [])
  const [conceptName, setConceptName] = useState('')
  const [questionCount, setQuestionCount] = useState(0)
  const [progress, setProgress] = useState<DiagnosticProgress | null>(null)
  const [answerInput, setAnswerInput] = useState('')
  const [lastResult, setLastResult] = useState<{ correct: boolean; feedback: string } | null>(null)
  const [accuracy, setAccuracy] = useState<{ correct: number; total: number }>({ correct: 0, total: 0 })
  const [hasPaused, setHasPaused] = useState(false)
  // A guest has no token until something mints one, and /onboard was one of the
  // entry points that never did: pressing Begin sent an unauthenticated start,
  // the server answered 401, and the catch showed "Something went wrong" for a
  // screen that was working as designed. The 401 is now the signal to offer a
  // named demo run instead of an error.
  const [needsName, setNeedsName] = useState(false)
  const [demoName, setDemoName] = useState('')
  const [demo, setDemo] = useState(false)
  const [submitError, setSubmitError] = useState<SubmitError | null>(null)
  const [validationError, setValidationError] = useState('')
  const [planError, setPlanError] = useState('')
  const [finished, setFinished] = useState(false)
  const [skipCount, setSkipCount] = useState(0)
  const [retryAvailable, setRetryAvailable] = useState(false)
  const [retrying, setRetrying] = useState(false)
  // Concept the visible feedback belongs to, the retry call must name it,
  // since conceptId.current already advanced to the staged next question.
  const [retryConcept, setRetryConcept] = useState('')
  const [answerFormat, setAnswerFormat] = useState<AnswerFormat>(() => formatForGradingType())

  const [plan, setPlan] = useState<GoalPlanRes | null>(null)

  const resumeOnEntry = useEffectEvent((sid: string) => { void resumeDiagnostic(sid) })
  const autoStartOnEntry = useEffectEvent((resumeOnly = false) => { void startDiagnostic({ resumeOnly }) })
  useEffect(() => {
    if (!mounted) return
    if (isFamily) {
      const ownerId = currentFamilyOwnerId()
      familyOwnerRef.current = ownerId
      const stored = readFamilySession(ownerId)
      setHasPaused(Boolean(stored.sid))
      setDemo(false)
      const params = typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null
      const wantsResume = params?.get('resume') === '1'
      if (stored.sid && (stored.step === 'diagnostic' || wantsResume)) {
        resumeOnEntry(stored.sid)
        return
      }
      const wantsAutoStart = params?.get('autostart') === '1'
      if ((wantsAutoStart || wantsResume) && !stored.sid && !autoStartRef.current) {
        autoStartRef.current = true
        autoStartOnEntry(!wantsAutoStart && wantsResume)
      }
      return
    }
    const map = new Map<string, string[]>()
    for (const c of conceptsData) {
      const list = map.get(c.domain) || []
      list.push(c.id)
      map.set(c.domain, list)
    }
    const result: DomainInfo[] = []
    map.forEach((concepts, name) => {
      result.push({ name, count: concepts.length, concepts, selected: false })
    })
    result.sort((a, b) => domainOrder.indexOf(a.name) - domainOrder.indexOf(b.name))
    // The selection is this visit's, not the browser's. Persisting it meant a
    // learner who came back to pick algebra found machine learning still ticked
    // and started a run covering both. A fresh entry starts with nothing chosen;
    // the pause is still offered separately, and only for a run that has not had
    // its scope changed underneath it.
    setDomains(result)
    const stored = readStoredSession()
    const saved = stored.sid
    const activeStep = stored.step
    setHasPaused(!!saved)
    setDemo(isStoredDemo())
    if (activeStep === 'diagnostic' && saved) {
      resumeOnEntry(saved)
    }
  }, [mounted, isFamily])

  useEffect(() => {
    if (!mounted || !isFamily) return
    function syncProfile() {
      const nextOwner = currentFamilyOwnerId()
      if (nextOwner === familyOwnerRef.current) return
      familyOwnerRef.current = nextOwner
      sessionId.current = ''
      serverDoneRef.current = false
      pendingNext.current = null
      const stored = readFamilySession(nextOwner)
      setHasPaused(Boolean(stored.sid))
      setLoading(false)
      setResumeApplied(false)
      setStep('welcome')
      setQuestion('')
      setAnswerInput('')
      setLastResult(null)
      setSubmitError(null)
      setValidationError('')
      setPlanError('')
      setFamilyError('')
      setPausedByParent(false)
      setFinished(false)
      setPlan(null)
    }
    window.addEventListener('auth-changed', syncProfile)
    window.addEventListener('storage', syncProfile)
    return () => {
      window.removeEventListener('auth-changed', syncProfile)
      window.removeEventListener('storage', syncProfile)
    }
  }, [mounted, isFamily])

  // A paused run covers the domains it was started on. Changing the scope makes
  // that run no longer the one being asked for, so it is forgotten rather than
  // offered above the Start button, where Continue used to resume the old
  // subject after the learner had just picked a different one.
  function dropPausedRun() {
    if (!hasPaused) return
    sessionId.current = ''
    clearStoredSession()
    setHasPaused(false)
  }

  function toggleDomain(name: string) {
    dropPausedRun()
    setDomains(prev => prev.map(d => d.name === name ? { ...d, selected: !d.selected } : d))
  }

  // One control for both directions: when every domain is already chosen the
  // same button clears them, because a full grid gives the learner nothing left
  // to add and a second trip through 21 cards to undo it is busywork.
  function selectAll() {
    dropPausedRun()
    setDomains(prev => {
      const allSelected = prev.length > 0 && prev.every(d => d.selected)
      return prev.map(d => ({ ...d, selected: !allSelected }))
    })
  }

  function selectedConceptIds(): string[] {
    const ids: string[] = []
    for (const d of domains) {
      if (d.selected) ids.push(...d.concepts)
    }
    return ids
  }

  // What the assessment can actually reach. Not the number of ticked concepts:
  // the server walks the same closure before it builds anything, and the flat sum
  // both overstates the questions that will be asked and omits the prerequisites
  // that come along for free.
  function scopeCount(): number {
    return scopeSize(selectedConceptIds())
  }

  // Everything both a signed-in start and a demo start must do once the server
  // has handed back a session. Kept in one place because the two paths differ
  // only in which call opened it, and a field added to one but not the other is
  // a bug that would only appear for guests.
  function beginSession(res: GoalDiagStartRes) {
    pendingProbe.current = res.work_id
    gradedWorkIdRef.current = undefined
    sessionId.current = res.session_id
    serverDoneRef.current = false
    if (isFamily) {
      const ownerId = currentFamilyOwnerId()
      familyOwnerRef.current = ownerId
      storeFamilySession(ownerId, res.session_id, 'diagnostic')
      setFamilyError('')
      setPausedByParent(false)
      setResumeApplied(false)
    } else {
      storeSession(res.session_id, 'diagnostic')
    }
    setHasPaused(true)
    setQuestion(res.question || '')
    conceptId.current = res.concept_id || ''
    resetQuestionTimer()
    setConceptName(res.concept_name || '')
    setAnswerFormat(formatForQuestion(res))
    setQuestionCount((res.progress?.answered ?? 0) + 1)
    setProgress(res.progress ?? null)
    setAccuracy({ correct: 0, total: 0 })
    setLastResult(null)
    setAnswerInput('')
    pendingNext.current = null
    setSubmitError(null)
    setValidationError('')
    setPlanError('')
    setFinished(false)
    setSkipCount(0)
    setRetryAvailable(false)
    setRetrying(Boolean(res.work_id?.endsWith('.true')))
    setRetryConcept('')
    setStep('diagnostic')
  }

  async function ensureFamilyAuth(): Promise<boolean> {
    if (getToken()) return true
    try {
      const guestToken = await ensureGuestToken()
      return Boolean(guestToken)
    } catch {
      return false
    }
  }

  // oxlint-disable-next-line anti-slop/no-unknown-parameters -- catch value: unknown is the standard error contract
  function handleFamilyPause(err: unknown, keepResume: boolean): boolean {
    if (!isFamily || !isFamilyPausedError(err)) return false
    const until = getPausedUntil(err)
    setPausedByParent(true)
    setHasPaused(keepResume)
    setResumeApplied(false)
    setSubmitError(null)
    setPlanError('')
    setStep('welcome')
    setFamilyError(
      until
        ? `Lessons are paused by a parent until ${until}. Your work is saved and will be waiting when lessons resume.`
        : 'Lessons are paused by a parent. Your work is saved and will be waiting when lessons resume.',
    )
    return true
  }

  async function startDiagnostic(opts?: { resumeOnly?: boolean }) {
    if (isFamily) {
      if (opts?.resumeOnly && !getToken() && !getGuestId()) {
        return
      }
      setLoading(true)
      setFamilyError('')
      setPausedByParent(false)
      setResumeApplied(false)
      serverDoneRef.current = false
      try {
        const authed = await ensureFamilyAuth()
        if (!authed) {
          setFamilyError('Could not connect to start your check. Check your connection and try again.')
          return
        }
        const ownerId = currentFamilyOwnerId()
        familyOwnerRef.current = ownerId
        const res = opts?.resumeOnly
          ? await startGoalDiagnostic(FAMILY_GOAL_CONCEPTS, { resumeOnly: true })
          : await startGoalDiagnostic(FAMILY_GOAL_CONCEPTS)
        if (res.done) {
          if (res.session_id) {
            sessionId.current = res.session_id
            serverDoneRef.current = true
            storeFamilySession(ownerId, res.session_id, 'diagnostic')
            setHasPaused(true)
            setQuestion('')
            setLastResult(null)
            setSubmitError(null)
            setPlanError('')
            setFinished(true)
            setStep('diagnostic')
            await fetchPlan(res.session_id)
          } else {
            clearFamilySession(ownerId)
            setHasPaused(false)
            setResumeApplied(true)
            setFamilyError('No check session was returned, so no results were created. Head to Learn to see your next task.')
          }
          return
        }
        setDemo(false)
        setNeedsName(false)
        beginSession(res)
      } catch (err) {
        if (handleFamilyPause(err, Boolean(readFamilySession(currentFamilyOwnerId()).sid))) return
        const status = getErrorStatus(err)
        if (opts?.resumeOnly && status === 404) {
          setHasPaused(false)
          setResumeApplied(false)
          setStep('welcome')
          setFamilyError('')
          return
        }
        if (status === 409) {
          clearFamilySession(familyOwnerRef.current || currentFamilyOwnerId())
          setHasPaused(false)
          setResumeApplied(true)
          setStep('welcome')
          setFamilyError('Your starting check is already complete.')
          return
        }
        setFamilyError('Could not start your check right now. Please try again.')
      } finally {
        setLoading(false)
      }
      return
    }
    const ids = selectedConceptIds()
    if (ids.length === 0) return
    setLoading(true)
    try {
      const res = await startGoalDiagnostic(ids)
      if (res.done) {
        toast.error('No diagnostic questions are available for the selected areas. Try selecting more domains.')
        return
      }
      setDemo(false)
      setNeedsName(false)
      setStoredDemo(false)
      beginSession(res)
    } catch (err) {
      if (getErrorStatus(err) === 401) {
        setNeedsName(true)
        return
      }
      toast.error("Something went wrong, but we're working on it.")
    } finally {
      setLoading(false)
    }
  }

  async function startDemo() {
    const ids = selectedConceptIds()
    const name = demoName.trim()
    if (ids.length === 0 || name === '') return
    setLoading(true)
    try {
      const res = await startGoalDiagnosticName(name, ids, ensureGuestId() ?? undefined)
      if (res.done) {
        toast.error('No diagnostic questions are available for the selected areas. Try selecting more domains.')
        return
      }
      setDemo(true)
      setNeedsName(false)
      setStoredDemo(true)
      beginSession(res)
    } catch {
      toast.error("Something went wrong, but we're working on it.")
    } finally {
      setLoading(false)
    }
  }

  async function resumeDiagnostic(savedSid?: string, notice?: string) {
    if (isFamily) {
      const ownerId = currentFamilyOwnerId()
      familyOwnerRef.current = ownerId
      const sid = savedSid || readFamilySession(ownerId).sid
      if (!sid) return
      setLoading(true)
      setFamilyError('')
      try {
        const authed = await ensureFamilyAuth()
        if (isStaleFamilySession(ownerId, sid)) return
        if (!authed) {
          setStep('welcome')
          setHasPaused(true)
          setFamilyError('Could not connect to resume your check. Your place is saved; try again when ready.')
          return
        }
        const data = await resumeGoalDiagnostic(sid)
        if (isStaleFamilySession(ownerId, sid)) return
        pendingProbe.current = data.work_id
        if (data.done) {
          sessionId.current = sid
          serverDoneRef.current = true
          storeFamilySession(ownerId, sid, 'diagnostic')
          setHasPaused(true)
          setQuestion('')
          setLastResult(null)
          setAnswerInput('')
          pendingNext.current = null
          setSubmitError(null)
          setValidationError('')
          setPlanError('')
          setFinished(true)
          setRetrying(false)
          setStep('diagnostic')
          await fetchPlan(sid, ownerId)
          return
        }
        serverDoneRef.current = false
        const nextQuestion = data.question || ''
        const nextConceptId = data.concept_id || ''
        const nextWorkId = data.work_id || ''
        const nextStepIndex = data.progress?.answered ?? 0
        const existing = readFamilySession(ownerId)
        const existingStep = existing.sid === sid
          ? Math.max(existing.lastStepIndex ?? 0, existing.draft?.stepIndex ?? 0)
          : 0
        const isServerRetry = Boolean(nextWorkId && nextWorkId.endsWith('.true'))
        const existingIsNewer = existing.sid === sid && existingStep > nextStepIndex && !isServerRetry
        const restoredDraft = existing.sid === sid && matchesFamilyDraft(existing.draft, nextQuestion, nextConceptId, nextWorkId)
          ? existing.draft
          : undefined
        // The server stages the next probe before the learner chooses Retry or Next.
        // Only restore the offer while that exact probe is still waiting.
        const offer = existing.sid === sid && !notice && !existingIsNewer && !restoredDraft &&
          existing.retryOffer?.nextWorkId === nextWorkId ? existing.retryOffer : undefined
        if (existingIsNewer) {
          storeFamilySession(ownerId, sid, 'diagnostic', existing.draft, existingStep)
        } else {
          storeFamilySession(ownerId, sid, 'diagnostic', restoredDraft, nextStepIndex, offer)
        }
        gradedWorkIdRef.current = undefined
        sessionId.current = sid
        setPausedByParent(false)
        setResumeApplied(false)
        setQuestion(nextQuestion)
        conceptId.current = nextConceptId
        resetQuestionTimer()
        setConceptName(data.concept_name || '')
        setAnswerFormat(formatForQuestion(data))
        if (data.progress) {
          setProgress(data.progress)
          setQuestionCount(data.progress.answered + 1)
        }
        setLastResult(null)
        setAnswerInput(restoredDraft ? restoredDraft.answer : '')
        pendingNext.current = null
        setSubmitError(null)
        setValidationError(notice || '')
        setPlanError('')
        setFinished(false)
        setSkipCount(0)
        setRetryAvailable(false)
        setRetrying(Boolean(nextWorkId && nextWorkId.endsWith('.true')))
        setRetryConcept(offer?.conceptId ?? '')
        if (offer) {
          pendingNext.current = {
            question: nextQuestion, conceptId: nextConceptId,
            conceptName: data.concept_name || '', format: formatForQuestion(data),
          }
          gradedWorkIdRef.current = offer.workId
          setQuestion(offer.question)
          conceptId.current = offer.conceptId
          setConceptName('')
          setQuestionCount(nextStepIndex)
          setLastResult({ correct: false, feedback: 'Not quite.' })
          setRetryAvailable(true)
        }
        setStep('diagnostic')
      } catch (err) {
        if (isStaleFamilySession(ownerId, sid)) return
        if (handleFamilyPause(err, true)) return
        const status = getErrorStatus(err)
        if (status === 404) {
          clearFamilySession(ownerId, sid)
          setPausedByParent(false)
          setHasPaused(false)
          setResumeApplied(true)
          setStep('welcome')
          setFamilyError('')
        } else if (status === 410) {
          clearFamilySession(ownerId, sid)
          setPausedByParent(false)
          setHasPaused(false)
          setResumeApplied(false)
          setStep('welcome')
          setFamilyError('Your earlier check expired. Tap Begin to start a fresh check.')
        } else {
          setPausedByParent(false)
          setStep('welcome')
          setHasPaused(true)
          setResumeApplied(false)
          setFamilyError('Could not resume right now because the service is unavailable. Tap Resume to try again.')
        }
      } finally {
        if (currentFamilyOwnerId() === ownerId) setLoading(false)
      }
      return
    }
    let sid = savedSid || ''
    if (!sid) sid = readStoredSession().sid
    if (!sid) return
    setLoading(true)
    try {
      const data = await resumeGoalDiagnostic(sid)
      if (data.done) {
        clearStoredSession()
        setHasPaused(false)
        setStep('welcome')
        toast.error('That diagnostic already finished, start a fresh one below.')
        setLoading(false)
        return
      }
      storeStep('diagnostic')
      sessionId.current = sid
      setQuestion(data.question || '')
      conceptId.current = data.concept_id || ''
      resetQuestionTimer()
      setConceptName(data.concept_name || '')
      setAnswerFormat(formatForQuestion(data))
      if (data.progress) {
        setProgress(data.progress)
        setQuestionCount(data.progress.answered + 1)
      }
      setLastResult(null)
      setAnswerInput('')
      pendingNext.current = null
      setSubmitError(null)
      setPlanError('')
      setFinished(false)
      setSkipCount(0)
      setRetryAvailable(false)
      setRetryConcept('')
      setStep('diagnostic')
    } catch {
      clearStoredSession()
      setHasPaused(false)
      setStep('welcome')
      toast.error('Could not resume, that session expired. Start a fresh diagnostic.')
    } finally {
      setLoading(false)
    }
  }

  // A response can disappear after the server has advanced the probe.
  // Never submit an old answer or a second skip against the new question.
  async function recoverFamilyProbe(status?: number, conflictNotice?: string) {
    if (status === 409 && sessionId.current) {
      await resumeDiagnostic(
        sessionId.current,
        conflictNotice || 'That question was already answered. Here is your current question.',
      )
      return true
    }
    if (status !== 404) return false
    clearFamilySession(familyOwnerRef.current || currentFamilyOwnerId(), sessionId.current || undefined)
    setHasPaused(false)
    setResumeApplied(true)
    setStep('welcome')
    setFamilyError('')
    setLoading(false)
    return true
  }

  async function submitAnswer(dontKnow = false, originalTime?: number) {
    // One answer per question. The field's Enter listener can call this while the
    // previous submit is in flight or its feedback is showing.
    if (loading || lastResult || finished) return
    if (!dontKnow && !answerInput.trim()) return
    if (!dontKnow) {
      const incomplete = incompleteAnswerGuidance(conceptId.current, question, answerInput, isFamily)
      if (incomplete) {
        setValidationError(incomplete)
        return
      }
    }
    const reqSid = sessionId.current
    const reqOwner = isFamily ? (familyOwnerRef.current || currentFamilyOwnerId()) : ''
    const submittedQuestion = question
    const submittedWorkId = pendingProbe.current
    const submittedStepIndex = progress?.answered ?? 0
    setValidationError('')
    setLoading(true)
    setSubmitError(null)
    try {
      const answer = dontKnow ? '' : answerInput.trim()
      const elapsed = originalTime ?? activeElapsedSeconds()
      lastAttempt.current = { action: 'answer', dontKnow, elapsed }
      const data = await submitGoalAnswer(reqSid, conceptId.current, answer, elapsed, dontKnow, ...probeArgs())
      if (isFamily && (sessionId.current !== reqSid || isStaleFamilySession(reqOwner, reqSid))) return
      pendingProbe.current = data.work_id
      const correct = data.correct || false
      // An admitted unknown is not a wrong answer, so it does not get the wrong answer's words.
      // This step renders the feedback and no separate verdict line, so the label goes here.
      if (data.progress) setProgress(data.progress)
      setRetrying(false)

      if (data.done) {
        if (isFamily && reqSid) {
          clearFamilyDraft(reqOwner, reqSid)
        }
        serverDoneRef.current = true
        setFinished(true)
        // The plan request can take its whole timeout, and leaving the loading
        // flag set makes every control look dead once the last answer is in.
        setLoading(false)
        setTimeout(() => {
          void fetchPlan(reqSid, isFamily ? reqOwner : undefined)
        }, 800)
        return
      }

      // The server promises a question whenever done is false, so an absent one
      // is a broken response. Throwing reaches the error block, which offers a
      // retry, instead of staging '' and leaving Next looking inert.
      if (!data.question) {
        throw new Error('The diagnostic returned no next question. Try again.')
      }

      if (isFamily && reqSid) {
        clearFamilyDraft(reqOwner, reqSid, {
          question: submittedQuestion,
          workId: submittedWorkId,
          stepIndex: data.progress?.answered ?? submittedStepIndex + 1,
        })
      }

      if (dontKnow) {
        // Cleanly advance to the next probe without holding on a dead-end feedback card
        setAccuracy(prev => ({ correct: prev.correct, total: prev.total + 1 }))
        applyQuestion(data.question, data.concept_id || '', data.concept_name || '', formatForQuestion(data))
        setLoading(false)
        return
      }

      const feedback = friendlyGraderFeedback(data.feedback, isFamily) || (correct ? 'Correct!' : 'Not quite.')
      setAccuracy(prev => ({ correct: prev.correct + (correct ? 1 : 0), total: prev.total + 1 }))
      setLastResult({ correct, feedback })
      setRetryAvailable(data.retry_available === true)
      setRetryConcept(conceptId.current)
      gradedWorkIdRef.current = submittedWorkId
      if (isFamily && !correct && data.retry_available && submittedWorkId && data.work_id) {
        const saved = readFamilySession(reqOwner)
        const stepIndex = data.progress?.answered ?? submittedStepIndex + 1
        if (saved.sid === reqSid && !saved.draft && (saved.lastStepIndex ?? 0) <= stepIndex) {
          storeFamilySession(reqOwner, reqSid, saved.step, undefined, stepIndex, {
            question: submittedQuestion, conceptId: conceptId.current,
            workId: submittedWorkId, nextWorkId: data.work_id,
          })
        }
      }

      // Manual advance: stage the prefetched next question, reveal on Next.
      // The staged question stays hidden, so answer timing starts at reveal.
      pendingNext.current = {
        question: data.question || '',
        conceptId: data.concept_id || '',
        conceptName: data.concept_name || '',
        format: formatForQuestion(data),
      }
      setLoading(false)
    } catch (e) {
      if (isFamily && (sessionId.current !== reqSid || isStaleFamilySession(reqOwner, reqSid))) return
      // A 404 means no session under this id any more, which is what happens when
      // the final answer committed but its response was lost: the server deleted
      // the finished session and the retry has nothing to answer. Ask for the
      // plan before calling a completed run a failure.
      if (!isFamily && (e as { status?: number } | null)?.status === 404) {
        try {
          const planRes = await getGoalPlan(reqSid)
          if (!planRes) throw new Error('no plan to recover')
          setPlan(planRes)
          setFinished(true)
          setStep('results')
          try {
            clearStoredSession()
          } catch { /* ignore */ }
          setHasPaused(false)
          setLoading(false)
          return
        } catch {
          // No plan either, so the run really is gone and the error block below
          // offers the restart, which is the only honest option left.
        }
      }
      if (handleFamilyPause(e, true)) {
        setLoading(false)
        return
      }
      if (isFamily && await recoverFamilyProbe(getErrorStatus(e))) return
      setSubmitError(toSubmitError(e, 'Failed to submit answer.'))
      setLoading(false)
    }
  }

  async function fetchPlan(explicitSid?: string, explicitOwner?: string) {
    const sid = explicitSid || sessionId.current
    const ownerId = isFamily ? (explicitOwner || familyOwnerRef.current || currentFamilyOwnerId()) : ''
    if (isFamily && sid && ownerId && isStaleFamilySession(ownerId, sid)) return
    setPlanError('')
    if (isFamily) {
      if (!sid) {
        setPlanError('No active check session is available to finish.')
        setLoading(false)
        return
      }
      if (!serverDoneRef.current) {
        setPlanError('Cannot apply starting check results before the server finishes the check.')
        setLoading(false)
        return
      }
    }
    try {
      const planRes = await getGoalPlan(sid)
      if (isFamily && isStaleFamilySession(ownerId, sid)) return
      setPlan(planRes)
      setStep('results')
      if (isFamily) clearFamilySession(ownerId, sid)
      else clearStoredSession()
      setHasPaused(false)
    } catch (e) {
      if (isFamily && isStaleFamilySession(ownerId, sid)) return
      if (handleFamilyPause(e, true)) return
      const status = getErrorStatus(e)
      if (isFamily && status === 404) {
        clearFamilySession(ownerId, sid)
        setHasPaused(false)
        setResumeApplied(true)
        setStep('welcome')
        setFamilyError('')
      } else if (isFamily && (status === 405 || status === 501)) {
        setPlanError('This server does not support finishing the starting check right now.')
      } else {
        setPlanError(getErrorMessage(e) || 'Could not generate plan.')
      }
    } finally {
      if (!isFamily || currentFamilyOwnerId() === ownerId) setLoading(false)
    }
  }

  function handleAnswerInputChange(next: string) {
    setAnswerInput(next)
    if (validationError) setValidationError('')
    if (!isFamily || loading || !sessionId.current || !question || lastResult || finished) return
    const ownerId = familyOwnerRef.current || currentFamilyOwnerId()
    if (!ownerId) return
    const bounded = next.slice(0, MAX_FAMILY_DRAFT_LEN)
    const stepIndex = progress?.answered ?? 0
    if (bounded.trim()) {
      saveFamilyDraft(ownerId, sessionId.current, {
        question,
        conceptId: conceptId.current,
        workId: pendingProbe.current || undefined,
        stepIndex,
        answer: bounded,
      })
    } else {
      clearFamilyDraft(ownerId, sessionId.current, {
        question,
        workId: pendingProbe.current || undefined,
        stepIndex,
      })
    }
  }

  function applyQuestion(question: string, cid: string, name: string, format: AnswerFormat) {
    setQuestion(question)
    conceptId.current = cid
    resetQuestionTimer()
    setConceptName(name)
    setAnswerFormat(format)
    setQuestionCount(prev => prev + 1)
    setLastResult(null)
    setAnswerInput('')
    setSubmitError(null)
    setValidationError('')
    setRetryAvailable(false)
    setRetrying(false)
    setRetryConcept('')
  }

  async function retryQuestion() {
    if (loading || !retryConcept) return
    if (isFamily) lastAttempt.current = { action: 'another', dontKnow: false }
    const reqSid = sessionId.current
    const reqOwner = isFamily ? (familyOwnerRef.current || currentFamilyOwnerId()) : ''
    const prevQuestion = question
    const prevWorkId = pendingProbe.current
    setValidationError('')
    setLoading(true)
    setSubmitError(null)
    try {
      const data = await retryGoalQuestion(reqSid, retryConcept, ...probeArgs())
      if (isFamily && (sessionId.current !== reqSid || isStaleFamilySession(reqOwner, reqSid))) return
      if (isFamily && reqSid) {
        clearFamilyDraft(reqOwner, reqSid, { question: prevQuestion, workId: prevWorkId })
        const existing = readFamilySession(reqOwner)
        if (existing.sid === reqSid) {
          storeFamilySession(reqOwner, reqSid, existing.step || 'diagnostic', existing.draft, data.progress?.answered ?? 0)
        }
      }
      pendingProbe.current = data.work_id
      gradedWorkIdRef.current = undefined
      setRetryAvailable(false)
      setRetrying(true)
      setRetryConcept('')
      pendingNext.current = null
      setQuestion(data.question || '')
      conceptId.current = data.concept_id || ''
      resetQuestionTimer()
      setConceptName(data.concept_name || '')
      setAnswerFormat(formatForQuestion(data))
      if (data.progress) {
        setProgress(data.progress)
        setQuestionCount(data.progress.answered + 1)
      }
      setLastResult(null)
      setAnswerInput('')
    } catch (e) {
      if (isFamily && (sessionId.current !== reqSid || isStaleFamilySession(reqOwner, reqSid))) return
      if (handleFamilyPause(e, true)) return
      if (isFamily && await recoverFamilyProbe(getErrorStatus(e))) return
      setSubmitError(toSubmitError(e, 'Failed to retry question.'))
    } finally {
      if (!isFamily || currentFamilyOwnerId() === reqOwner) setLoading(false)
    }
  }

  async function skipAnswer() {
    if (skipCount >= MAX_SKIPS || loading) return
    if (isFamily) lastAttempt.current = { action: 'skip', dontKnow: false }
    const reqSid = sessionId.current
    const reqOwner = isFamily ? (familyOwnerRef.current || currentFamilyOwnerId()) : ''
    const skippedQuestion = question
    const skippedWorkId = pendingProbe.current
    const skippedStepIndex = progress?.answered ?? 0
    setValidationError('')
    setLoading(true)
    setSubmitError(null)
    try {
      const data = await skipGoalQuestion(reqSid, ...probeArgs())
      if (isFamily && (sessionId.current !== reqSid || isStaleFamilySession(reqOwner, reqSid))) return
      pendingProbe.current = data.work_id
      setSkipCount(c => c + 1)
      setRetrying(false)
      if (data.done) {
        if (isFamily && reqSid) {
          clearFamilyDraft(reqOwner, reqSid)
        }
        serverDoneRef.current = true
        setFinished(true)
        setLastResult({ correct: false, feedback: 'Skipped, no evidence recorded.' })
        setTimeout(() => {
          void fetchPlan(reqSid, isFamily ? reqOwner : undefined)
        }, 800)
        return
      }
      if (isFamily && reqSid) {
        clearFamilyDraft(reqOwner, reqSid, {
          question: skippedQuestion,
          workId: skippedWorkId,
          stepIndex: data.progress?.answered ?? skippedStepIndex,
        })
      }
      if (data.progress) setProgress(data.progress)
      applyQuestion(data.question || '', data.concept_id || '', data.concept_name || '', formatForQuestion(data))
    } catch (e) {
      if (isFamily && (sessionId.current !== reqSid || isStaleFamilySession(reqOwner, reqSid))) return
      if (handleFamilyPause(e, true)) return
      if (isFamily && await recoverFamilyProbe(getErrorStatus(e))) return
      setSubmitError(toSubmitError(e, 'Failed to skip question.'))
    } finally {
      if (!isFamily || currentFamilyOwnerId() === reqOwner) setLoading(false)
    }
  }

  function restartDiagnostic() {
    serverDoneRef.current = false
    gradedWorkIdRef.current = undefined
    setSubmitError(null)
    setPlanError('')
    setSkipCount(0)
    setRetryAvailable(false)
    setRetrying(false)
    setRetryConcept('')
    setFinished(false)
    // A demo restart must not fall back to the signed-in call: it would 401,
    // and the learner would be asked for their name again after already giving
    // it once for this run.
    if (demo) void startDemo()
    else void startDiagnostic()
  }

  function goNext() {
    const staged = pendingNext.current
    if (!staged) return
    pendingNext.current = null
    const outgoingWorkId = gradedWorkIdRef.current
    gradedWorkIdRef.current = undefined
    if (isFamily && sessionId.current && question && outgoingWorkId) {
      const owner = familyOwnerRef.current || currentFamilyOwnerId()
      const saved = readFamilySession(owner)
      if (saved.sid === sessionId.current && saved.retryOffer?.workId === outgoingWorkId) {
        storeFamilySession(owner, saved.sid, saved.step, saved.draft, saved.lastStepIndex)
      }
      clearFamilyDraft(owner, sessionId.current, {
        question,
        workId: outgoingWorkId,
      })
    }
    applyQuestion(staged.question, staged.conceptId, staged.conceptName, staged.format)
  }

  // Keyboard flow: put focus back at the active prompt or answer box whenever
  // a fresh question is revealed (start, resume, reload or manual Next).
  useEffect(() => {
    if (step === 'diagnostic' && !lastResult && question) {
      if (isFamily && startAtQuestion(questionCardRef.current)) return
      if (onboardInputRef.current) {
        onboardInputRef.current.focus()
        if (!isFamily || !questionCardRef.current || questionCardRef.current.contains(document.activeElement)) {
          return
        }
      }
      if (isFamily && questionCardRef.current && !questionCardRef.current.contains(document.activeElement)) {
        questionCardRef.current.focus({ preventScroll: true })
      }
    }
  }, [step, lastResult, question, isFamily])

  // A step replaces a long welcome screen with a short question screen. On a
  // phone the old scroll offset survives that change and lands on the footer,
  // so reset the viewport whenever the step changes. The focus effect above
  // runs first; this then wins the scroll position.
  useEffect(() => {
    if (mounted) window.scrollTo({ top: 0, left: 0, behavior: 'auto' })
  }, [mounted, step])

  function finishOnboarding() {
    const user = getUserInfo()
    if (user) {
      setUserInfo({ ...user, diagnostic_completed: true })
    }
    push(isFamily ? '/learn' : '/profile')
  }

  if (!mounted) return <div style={{ background: 'var(--bg)', minHeight: '100vh' }} />

  return (
    <AppShell>
      <div className={isFamily ? 'nightfall-study' : 'max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0'}>
        <section className={isFamily ? 'mx-auto max-w-[560px]' : 'pt-8 min-w-0 overflow-hidden'}>
          {(step === 'diagnostic' || (!isFamily && step !== 'welcome')) && (
            <span className={isFamily ? 'flex' : 'flex mb-4'}>
              <button
                type="button"
                onClick={() => {
                  if (isFamily) clearFamilyStep(familyOwnerRef.current || currentFamilyOwnerId(), sessionId.current || undefined)
                  else clearStoredStep()
                  setStep('welcome')
                }}
                className={isFamily ? nightfall.backButton : 'text-mathua-secondary text-sm hover:text-mathua-primary'}
              >
                {isFamily ? "Pause check" : "← Back"}
              </button>
            </span>
          )}

          {step === 'welcome' && (
            isFamily ? (
              <FamilyWelcomeStep
                loading={loading}
                hasPaused={hasPaused}
                pausedByParent={pausedByParent}
                alreadyApplied={resumeApplied}
                errorMessage={familyError}
                onBegin={() => { void startDiagnostic() }}
                onResume={() => { void resumeDiagnostic() }}
              />
            ) : (
              <WelcomeStep
                domains={domains}
                loading={loading}
                hasPaused={hasPaused}
                selectedCount={scopeCount()}
                confirming={confirming}
                onToggle={toggleDomain}
                onSelectAll={selectAll}
                onStart={() => setConfirming(true)}
                onResume={resumeDiagnostic}
                onBegin={() => { setConfirming(false); void startDiagnostic() }}
                onCancel={() => setConfirming(false)}
                needsName={needsName}
                demoName={demoName}
                onDemoName={setDemoName}
                onStartDemo={() => { void startDemo() }}
                onCancelDemo={() => setNeedsName(false)}
              />
            )
          )}

          {step === 'diagnostic' && (
            <>
            {isFamily && studyTimer.targetReached && (
              <StudyBlockPauseBanner
                onPause={() => {
                  clearFamilyStep(familyOwnerRef.current || currentFamilyOwnerId(), sessionId.current || undefined)
                  studyTimer.markDoneToday()
                }}
              />
            )}
            <DiagnosticStep
              question={question}
              conceptName={conceptName}
              progress={progress}
              questionCount={questionCount}
              answerInput={answerInput}
              lastResult={lastResult}
              accuracy={accuracy}
              loading={loading}
              questionCardRef={questionCardRef}
              inputRef={onboardInputRef}
              conceptId={conceptId.current}
              sessionId={sessionId.current}
              onInputChange={handleAnswerInputChange}
              onSubmit={() => { void submitAnswer(false) }}
              onDontKnow={() => { void submitAnswer(true) }}
              onRetrySubmit={() => {
                const { action, dontKnow, elapsed } = lastAttempt.current
                if (action === 'skip') void skipAnswer()
                else if (action === 'another') void retryQuestion()
                else void submitAnswer(dontKnow, isFamily ? elapsed : undefined)
              }}
              onNext={goNext}
              done={finished}
              answerFormat={answerFormat}
              submitError={submitError}
              validationError={validationError}
              planError={planError}
              onSkip={skipAnswer}
              skipsLeft={MAX_SKIPS - skipCount}
              onRestart={restartDiagnostic}
              retryAvailable={retryAvailable}
              retrying={retrying}
              onRetryQuestion={() => { void retryQuestion() }}
              onRetryPlan={() => { setLoading(true); void fetchPlan() }}
              family={isFamily}
            />
            </>
          )}

          {step === 'results' && plan && (
            isFamily ? (
              <FamilyResultsStep onStartPractice={finishOnboarding} />
            ) : (
              <ResultsStep plan={plan} onStartPractice={finishOnboarding} demo={demo} />
            )
          )}
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
