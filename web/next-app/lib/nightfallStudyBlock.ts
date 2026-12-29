import { useCallback, useEffect, useRef, useState } from 'react'
import { getGuestId, getToken, getUserInfo } from './auth'

export const FAMILY_PAUSE_CHANGE = 'mathua_family_pause_change'
export const STUDY_BLOCK_OPTIONS = [15, 20, 30, 45, 60, 0] as const
export type StudyBlockMinutes = (typeof STUDY_BLOCK_OPTIONS)[number]

export const STUDY_BLOCK_PREF_KEY = 'mathua_nightfall_block_minutes'
export const STUDY_BLOCK_EVENT = 'nightfall-study-block'
const STUDY_DAY_PREFIX = 'mathua_nightfall_study_day:'
const LAST_DONE_PREFIX = 'mathua_nightfall_last_done:'

const DEFAULT_STUDY_BLOCK_MINUTES: StudyBlockMinutes = 20
// Allow generous thinking and reading time while excluding long unattended gaps.
const IDLE_CUTOFF_MS = 180_000
const MAX_TICK_DELTA_MS = 15_000
const TICK_INTERVAL_MS = 1000
const FLUSH_INTERVAL_MS = 5000
const MAX_EVENTS = 12

export type StudySessionEventKind = 'recovery' | 'lesson_done' | 'review_pass' | 'quiz_done'

export type StudySessionEvent = {
  kind: StudySessionEventKind
  topic: string
  at: number
}

export type DailyStudyState = {
  day: string
  engagedMs: number
  dismissedTargetMinutes: number | null
  completedBlockToday: boolean
  events: StudySessionEvent[]
}

export type AccomplishmentKind = 'lesson_done' | 'review_done' | 'quiz_done'

export type LastAccomplishment = {
  day: string
  kind: AccomplishmentKind
  topic: string
  at: number
  needsLook?: string[]
}

let memoryDailyState: DailyStudyState | null = null
let memoryLastAccomplishment: LastAccomplishment | null = null

export function localDateKey(ms = Date.now()): string {
  const dt = new Date(ms)
  const y = dt.getFullYear()
  const m = String(dt.getMonth() + 1).padStart(2, '0')
  const d = String(dt.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

function yesterdayDateKey(ms = Date.now()): string {
  const dt = new Date(ms)
  dt.setDate(dt.getDate() - 1)
  return localDateKey(dt.getTime())
}

export function currentNightfallLearnerKey(): string {
  try {
    if (getToken()) {
      const sid = getUserInfo()?.student_id?.trim()
      if (sid) return sid
    }
    const gid = getGuestId()?.trim()
    if (gid) return gid
  } catch {
    // Fall back to in-memory isolation when auth storage is unavailable.
  }
  return ''
}

function isValidStudyBlockMinutes(n: number): n is StudyBlockMinutes {
  return (STUDY_BLOCK_OPTIONS as readonly number[]).includes(n)
}

export function getStudyBlockMinutes(): StudyBlockMinutes {
  try {
    if (typeof localStorage !== 'undefined') {
      const raw = localStorage.getItem(STUDY_BLOCK_PREF_KEY)
      if (raw !== null && raw !== '') {
        const parsed = Number(raw)
        if (Number.isInteger(parsed) && isValidStudyBlockMinutes(parsed)) return parsed
      }
    }
  } catch {
    // Fall back to default when storage is unavailable.
  }
  return DEFAULT_STUDY_BLOCK_MINUTES
}

export function setStudyBlockMinutes(minutes: StudyBlockMinutes): void {
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(STUDY_BLOCK_PREF_KEY, String(minutes))
    }
  } catch {
    // Ignore storage errors.
  }
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new Event(STUDY_BLOCK_EVENT))
  }
}

function emptyDailyState(day: string): DailyStudyState {
  return {
    day,
    engagedMs: 0,
    dismissedTargetMinutes: null,
    completedBlockToday: false,
    events: [],
  }
}

function parseDailyStateObject(obj: Partial<DailyStudyState> | null | undefined, today: string): DailyStudyState {
  if (!obj || typeof obj !== 'object' || obj.day !== today) return emptyDailyState(today)
  const engagedMs = typeof obj.engagedMs === 'number' && Number.isFinite(obj.engagedMs) && obj.engagedMs >= 0
    ? Math.floor(obj.engagedMs)
    : 0
  const dismissedTargetMinutes = typeof obj.dismissedTargetMinutes === 'number'
    && Number.isInteger(obj.dismissedTargetMinutes)
    && isValidStudyBlockMinutes(obj.dismissedTargetMinutes)
    ? obj.dismissedTargetMinutes
    : null
  const completedBlockToday = obj.completedBlockToday === true
  const events: StudySessionEvent[] = Array.isArray(obj.events)
    ? obj.events
        .filter((e): e is StudySessionEvent => (
          Boolean(e)
          && typeof e === 'object'
          && (e.kind === 'recovery' || e.kind === 'lesson_done' || e.kind === 'review_pass' || e.kind === 'quiz_done')
          && typeof e.topic === 'string'
          && typeof e.at === 'number'
          && Number.isFinite(e.at)
        ))
        .slice(-MAX_EVENTS)
    : []
  return { day: today, engagedMs, dismissedTargetMinutes, completedBlockToday, events }
}

export function readDailyStudyState(now = Date.now(), learnerKey = currentNightfallLearnerKey()): DailyStudyState {
  const today = localDateKey(now)
  if (!learnerKey) {
    return parseDailyStateObject(memoryDailyState, today)
  }
  try {
    if (typeof localStorage !== 'undefined') {
      const raw = localStorage.getItem(STUDY_DAY_PREFIX + learnerKey)
      if (!raw) return emptyDailyState(today)
      return parseDailyStateObject(JSON.parse(raw) as Partial<DailyStudyState>, today)
    }
  } catch {
    // Corrupt storage falls back to clean daily state.
  }
  return emptyDailyState(today)
}

export function writeDailyStudyState(
  state: DailyStudyState,
  learnerKey = currentNightfallLearnerKey(),
): void {
  if (!learnerKey) {
    memoryDailyState = state
    return
  }
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(STUDY_DAY_PREFIX + learnerKey, JSON.stringify(state))
    }
  } catch {
    // Ignore storage quota failures.
  }
}

export function isStudyBlockTargetReached(
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
): boolean {
  const target = getStudyBlockMinutes()
  if (target <= 0) return false
  const state = readDailyStudyState(now, learnerKey)
  if (state.completedBlockToday) return false
  if (state.dismissedTargetMinutes === target) return false
  return state.engagedMs >= target * 60_000
}

export function recordStudySessionEvent(
  kind: StudySessionEventKind,
  topic: string,
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
): void {
  const cleanTopic = topic.trim()
  const state = readDailyStudyState(now, learnerKey)
  const next: DailyStudyState = {
    ...state,
    events: [...state.events, { kind, topic: cleanTopic, at: now }].slice(-MAX_EVENTS),
  }
  writeDailyStudyState(next, learnerKey)
}

export function dismissStudyBlockPrompt(
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
): void {
  const target = getStudyBlockMinutes()
  const state = readDailyStudyState(now, learnerKey)
  writeDailyStudyState({ ...state, dismissedTargetMinutes: target }, learnerKey)
}

export function markStudyBlockDoneToday(
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
): void {
  const state = readDailyStudyState(now, learnerKey)
  writeDailyStudyState({ ...state, completedBlockToday: true }, learnerKey)
}

export function isStudyBlockCompletedToday(
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
): boolean {
  return readDailyStudyState(now, learnerKey).completedBlockToday
}

export function pickStudyBlockHighlight(events: readonly StudySessionEvent[]): string | null {
  for (let i = events.length - 1; i >= 0; i--) {
    if (events[i].kind === 'recovery' && events[i].topic) {
      return `You got a problem right after a tricky one in ${events[i].topic}.`
    }
  }
  for (let i = events.length - 1; i >= 0; i--) {
    if (events[i].kind === 'lesson_done' && events[i].topic) {
      return `You worked through ${events[i].topic} today.`
    }
  }
  for (let i = events.length - 1; i >= 0; i--) {
    if (events[i].kind === 'review_pass' && events[i].topic) {
      return `You got a question right on ${events[i].topic} today.`
    }
  }
  for (let i = events.length - 1; i >= 0; i--) {
    if (events[i].kind === 'quiz_done') {
      return 'You completed your independent check today.'
    }
  }
  return null
}

function cleanSkillList(skills?: string[]): string[] {
  if (!Array.isArray(skills)) return []
  const seen = new Set<string>()
  const out: string[] = []
  for (const raw of skills) {
    if (typeof raw !== 'string') continue
    const trimmed = raw.trim()
    if (!trimmed || seen.has(trimmed)) continue
    seen.add(trimmed)
    out.push(trimmed)
  }
  return out
}

function formatSkillList(skills: string[]): string {
  if (skills.length <= 1) return skills[0] ?? ''
  if (skills.length === 2) return `${skills[0]} and ${skills[1]}`
  return `${skills.slice(0, -1).join(', ')} and ${skills[skills.length - 1]}`
}

export function recordAccomplishment(
  kind: AccomplishmentKind,
  topic: string,
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
  needsLook?: string[],
): void {
  const cleanedNeeds = kind === 'review_done' ? cleanSkillList(needsLook) : []
  const entry: LastAccomplishment = {
    day: localDateKey(now),
    kind,
    topic: topic.trim(),
    at: now,
  }
  if (cleanedNeeds.length > 0) {
    entry.needsLook = cleanedNeeds
  }
  if (!learnerKey) {
    memoryLastAccomplishment = entry
    return
  }
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(LAST_DONE_PREFIX + learnerKey, JSON.stringify(entry))
    }
  } catch {
    // Ignore storage failures.
  }
}

function readStoredAccomplishment(learnerKey: string): Partial<LastAccomplishment> | null {
  if (!learnerKey) return memoryLastAccomplishment
  try {
    if (typeof localStorage !== 'undefined') {
      const stored = localStorage.getItem(LAST_DONE_PREFIX + learnerKey)
      if (stored) return JSON.parse(stored) as Partial<LastAccomplishment>
    }
  } catch {
    return null
  }
  return null
}

// Use the cleared bookmark for the requested topic even if another lesson
// has since replaced the single Home notice. This never changes progress.
export function justFinishedLesson(topic: string, finishedAt?: string): boolean {
  if (finishedAt) {
    const at = Date.parse(finishedAt)
    if (Number.isFinite(at)) return localDateKey(at) === localDateKey()
  }
  const learner = currentNightfallLearnerKey()
  if (!learner) return false
  const entry = readStoredAccomplishment(learner)
  return entry?.kind === 'lesson_done' && entry.day === localDateKey(Date.now()) && entry.topic === topic.trim()
}

export function readHomeContinuity(
  now = Date.now(),
  learnerKey = currentNightfallLearnerKey(),
): string | null {
  const entry = readStoredAccomplishment(learnerKey)
  if (!entry || typeof entry.day !== 'string' || typeof entry.kind !== 'string') return null
  const today = localDateKey(now)
  const yesterday = yesterdayDateKey(now)
  const prefix = entry.day === yesterday
    ? 'Yesterday'
    : entry.day === today
      ? 'Earlier today'
      : ''
  if (!prefix) return null
  const topic = typeof entry.topic === 'string' ? entry.topic.trim() : ''
  if (entry.kind === 'lesson_done' && topic) {
    return `${prefix} you worked through ${topic}.`
  }
  if (entry.kind === 'review_done') {
    const needsLook = cleanSkillList(entry.needsLook)
    if (needsLook.length > 0) {
      return `${prefix} you finished a quick look back. Needs another look: ${formatSkillList(needsLook)}.`
    }
    return `${prefix} you finished a quick look back.`
  }
  if (entry.kind === 'quiz_done') {
    return `${prefix} you finished an independent check.`
  }
  return null
}

export function pickLessonEncouragement(priorMissesInLesson: number): string | null {
  if (priorMissesInLesson >= 2) return 'You kept trying. That answer is correct.'
  if (priorMissesInLesson === 1) return 'There you go! That answer is correct.'
  return null
}

export function resetStudyBlockMemoryForTests(): void {
  memoryDailyState = null
  memoryLastAccomplishment = null
}

function commitEngagedDelta(deltaMs: number, now: number, learnerKey: string): boolean {
  if (deltaMs > 0) {
    const state = readDailyStudyState(now, learnerKey)
    writeDailyStudyState({ ...state, engagedMs: state.engagedMs + deltaMs }, learnerKey)
  }
  return isStudyBlockTargetReached(now, learnerKey)
}

function shouldFlushNow(
  now: number,
  lastFlushAt: number,
  pendingDelta: number,
  learnerKey: string,
): boolean {
  if (now - lastFlushAt >= FLUSH_INTERVAL_MS) return true
  const target = getStudyBlockMinutes()
  if (target <= 0) return false
  const state = readDailyStudyState(now, learnerKey)
  return !state.completedBlockToday
    && state.dismissedTargetMinutes !== target
    && state.engagedMs + pendingDelta >= target * 60_000
}

function subscribeStudyBlockActivity(handlers: {
  onInteract: () => void
  onVisibility: () => void
  onPageHide: () => void
  onTick: () => void
  onCleanup: () => void
}): () => void {
  const interval = window.setInterval(handlers.onTick, TICK_INTERVAL_MS)
  window.addEventListener('pointerdown', handlers.onInteract, { passive: true })
  window.addEventListener('keydown', handlers.onInteract, { passive: true })
  window.addEventListener('focus', handlers.onInteract)
  document.addEventListener('visibilitychange', handlers.onVisibility)
  window.addEventListener('pagehide', handlers.onPageHide)
  return () => {
    window.clearInterval(interval)
    window.removeEventListener('pointerdown', handlers.onInteract)
    window.removeEventListener('keydown', handlers.onInteract)
    window.removeEventListener('focus', handlers.onInteract)
    document.removeEventListener('visibilitychange', handlers.onVisibility)
    window.removeEventListener('pagehide', handlers.onPageHide)
    handlers.onCleanup()
  }
}

export interface UseStudyBlockTimerOptions {
  active: boolean
  paused?: boolean
}

export interface StudyBlockTimerHandle {
  targetMinutes: StudyBlockMinutes
  targetReached: boolean
  checkTargetReachedNow: () => boolean
  markActivity: () => void
  readHighlight: () => string | null
  dismissForToday: () => void
  markDoneToday: () => void
}

export function useStudyBlockTimer({ active, paused = false }: UseStudyBlockTimerOptions): StudyBlockTimerHandle {
  const [targetMinutes, setTargetMinutes] = useState<StudyBlockMinutes>(() => getStudyBlockMinutes())
  const [targetReached, setTargetReached] = useState<boolean>(() => isStudyBlockTargetReached())
  const learnerKeyRef = useRef<string>(currentNightfallLearnerKey())
  const lastTickRef = useRef<number>(Date.now())
  const lastActivityRef = useRef<number>(Date.now())
  const pendingDeltaRef = useRef<number>(0)
  const lastFlushRef = useRef<number>(Date.now())
  const activeRef = useRef(active)
  const pausedRef = useRef(paused)
  activeRef.current = active
  pausedRef.current = paused

  const flushForLearner = useCallback((now: number, ownerKey: string): boolean => {
    const delta = pendingDeltaRef.current
    pendingDeltaRef.current = 0
    lastFlushRef.current = now
    const reached = commitEngagedDelta(delta, now, ownerKey)
    setTargetReached(reached)
    return reached
  }, [])

  const syncLearnerSwitch = useCallback((now = Date.now()) => {
    const prevKey = learnerKeyRef.current
    const nextKey = currentNightfallLearnerKey()
    if (nextKey === prevKey) return nextKey
    if (pendingDeltaRef.current > 0) {
      commitEngagedDelta(pendingDeltaRef.current, now, prevKey)
      pendingDeltaRef.current = 0
    }
    learnerKeyRef.current = nextKey
    lastTickRef.current = now
    lastActivityRef.current = now
    lastFlushRef.current = now
    setTargetReached(isStudyBlockTargetReached(now, nextKey))
    return nextKey
  }, [])

  const accumulateTick = useCallback((now = Date.now(), forceFlush = false) => {
    const prevKey = learnerKeyRef.current
    if (currentNightfallLearnerKey() !== prevKey) {
      return isStudyBlockTargetReached(now, syncLearnerSwitch(now))
    }
    const prev = lastTickRef.current
    lastTickRef.current = now
    const hidden = typeof document !== 'undefined' && document.hidden
    if (!activeRef.current || pausedRef.current || hidden) {
      return forceFlush ? flushForLearner(now, prevKey) : isStudyBlockTargetReached(now, prevKey)
    }
    const elapsed = now - prev
    if (elapsed > 0 && elapsed <= MAX_TICK_DELTA_MS && now - lastActivityRef.current <= IDLE_CUTOFF_MS) {
      pendingDeltaRef.current += elapsed
    }
    if (forceFlush || shouldFlushNow(now, lastFlushRef.current, pendingDeltaRef.current, prevKey)) {
      return flushForLearner(now, prevKey)
    }
    return isStudyBlockTargetReached(now, prevKey)
  }, [flushForLearner, syncLearnerSwitch])

  const markActivity = useCallback(() => { lastActivityRef.current = Date.now() }, [])
  const checkTargetReachedNow = useCallback(() => accumulateTick(Date.now(), true), [accumulateTick])
  const readHighlight = useCallback(() => pickStudyBlockHighlight(readDailyStudyState(Date.now(), syncLearnerSwitch(Date.now())).events), [syncLearnerSwitch])
  const dismissForToday = useCallback(() => {
    const now = Date.now()
    accumulateTick(now, true)
    dismissStudyBlockPrompt(now, learnerKeyRef.current)
    setTargetReached(false)
  }, [accumulateTick])
  const markDoneToday = useCallback(() => {
    const now = Date.now()
    accumulateTick(now, true)
    markStudyBlockDoneToday(now, learnerKeyRef.current)
    setTargetReached(false)
  }, [accumulateTick])

  useEffect(() => {
    const syncPref = (event?: StorageEvent) => {
      const now = Date.now()
      const key = syncLearnerSwitch(now)
      if (event && event.key !== STUDY_BLOCK_PREF_KEY && event.key !== null) return
      setTargetMinutes(getStudyBlockMinutes())
      setTargetReached(isStudyBlockTargetReached(now, key))
    }
    const onAuthChanged = () => { syncLearnerSwitch(Date.now()) }
    syncPref()
    window.addEventListener(STUDY_BLOCK_EVENT, syncPref as EventListener)
    window.addEventListener('storage', syncPref)
    window.addEventListener('auth-changed', onAuthChanged)
    return () => {
      window.removeEventListener(STUDY_BLOCK_EVENT, syncPref as EventListener)
      window.removeEventListener('storage', syncPref)
      window.removeEventListener('auth-changed', onAuthChanged)
    }
  }, [syncLearnerSwitch])

  useEffect(() => {
    const now = Date.now()
    syncLearnerSwitch(now)
    lastTickRef.current = now
    lastActivityRef.current = now
    if (!active || paused) {
      flushForLearner(now, learnerKeyRef.current)
      return
    }
    return subscribeStudyBlockActivity({
      onInteract: () => { lastActivityRef.current = Date.now() },
      onVisibility: () => {
        const ts = Date.now()
        if (document.hidden) { accumulateTick(ts, true); return }
        syncLearnerSwitch(ts)
        lastTickRef.current = ts
        lastActivityRef.current = ts
        setTargetReached(isStudyBlockTargetReached(ts, learnerKeyRef.current))
      },
      onPageHide: () => { accumulateTick(Date.now(), true) },
      onTick: () => { accumulateTick(Date.now(), false) },
      onCleanup: () => { accumulateTick(Date.now(), true) },
    })
  }, [active, paused, accumulateTick, flushForLearner, syncLearnerSwitch])

  return { targetMinutes, targetReached, checkTargetReachedNow, markActivity, readHighlight, dismissForToday, markDoneToday }
}
