'use client'

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { saveQuizDraft, type QuizDraft } from '../../lib/api'

export const MAX_QUIZ_SCRATCH_LEN = 1000
export const MAX_QUIZ_COUNT_LEN = 64
export const MAX_QUIZ_ANSWER_LEN = 512

export type DraftSaveStatus = '' | 'saving' | 'saved' | 'pending' | 'unsaved'

export interface NormalizedQuizDraft {
  answer: string
  choice: string
  counts: [string, string]
  scratch: string
}

export interface RestoredQuizDraft {
  draft: NormalizedQuizDraft
  hasPendingLocal: boolean
}

function storageKey(sessionId: string, workId: string): string {
  return `mathua:quiz:draft:${sessionId}:${workId}`
}

export function clampDraftField(value: string, maxLen: number): string {
  return value.length > maxLen ? value.slice(0, maxLen) : value
}

export function normalizeServerDraft(
  draft?: QuizDraft,
  fallbackAnswer = '',
): NormalizedQuizDraft {
  return {
    answer: draft?.answer !== undefined ? draft.answer : fallbackAnswer,
    choice: draft?.choice ?? '',
    counts: [draft?.counts?.[0] ?? '', draft?.counts?.[1] ?? ''],
    scratch: draft?.scratch ?? '',
  }
}

export function readLocalQuizDraft(
  sessionId: string,
  workId: string,
): NormalizedQuizDraft | null {
  if (!sessionId || !workId) return null
  try {
    const raw = localStorage.getItem(storageKey(sessionId, workId))
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<QuizDraft> | null
    if (!parsed || typeof parsed !== 'object') return null
    return {
      answer: typeof parsed.answer === 'string' ? parsed.answer : '',
      choice: typeof parsed.choice === 'string' ? parsed.choice : '',
      counts: [
        typeof parsed.counts?.[0] === 'string' ? parsed.counts[0] : '',
        typeof parsed.counts?.[1] === 'string' ? parsed.counts[1] : '',
      ],
      scratch: typeof parsed.scratch === 'string' ? parsed.scratch : '',
    }
  } catch {
    return null
  }
}

export function writeLocalQuizDraft(
  sessionId: string,
  workId: string,
  draft: QuizDraft,
): boolean {
  if (!sessionId || !workId) return false
  try {
    localStorage.setItem(storageKey(sessionId, workId), JSON.stringify(draft))
    return true
  } catch {
    // Storage may be disabled in private browsing; server sync still runs.
    return false
  }
}

export function clearLocalQuizDraft(sessionId: string, workId: string): void {
  if (!sessionId || !workId) return
  try {
    localStorage.removeItem(storageKey(sessionId, workId))
  } catch {
    // Ignore when storage is unavailable.
  }
}

export function restoreQuizDraft(
  sessionId: string,
  workId: string,
  serverDraft?: QuizDraft,
  fallbackAnswer = '',
): RestoredQuizDraft {
  const local = readLocalQuizDraft(sessionId, workId)
  if (local) {
    return { draft: local, hasPendingLocal: true }
  }
  return {
    draft: normalizeServerDraft(serverDraft, fallbackAnswer),
    hasPendingLocal: false,
  }
}

export function formatDraftStatus(status: DraftSaveStatus): string {
  if (status === 'saving') return 'Saving draft...'
  if (status === 'saved') return 'Draft saved'
  if (status === 'pending') return 'Draft saved on this device, waiting to sync.'
  if (status === 'unsaved') return 'Draft not saved yet. Keep this tab open and try again when connected.'
  return ''
}

export function formatScratchToggleLabel(
  open: boolean,
  scratch: string,
  saveStatus: DraftSaveStatus,
  hasPending: boolean,
): string {
  if (open) return 'Hide scratch work'
  if (!scratch) return 'Scratch work'
  if (hasPending || saveStatus === 'saving' || saveStatus === 'pending' || saveStatus === 'unsaved') {
    return 'Scratch work (unsaved)'
  }
  return 'Scratch work (saved)'
}

const ADVANCED = 'mathua:quiz:advanced'

export function useQuizDraft(opts: {
  sessionId: string
  workId: string
  active: boolean
  initialPending: boolean
  initialDraft: QuizDraft
}) {
  const { sessionId, workId, active, initialPending, initialDraft } = opts
  const enabled = Boolean(active && sessionId && workId)
  const currentKey = enabled ? `${sessionId}:${workId}` : ''

  const [saveStatus, setSaveStatus] = useState<DraftSaveStatus>(
    enabled && initialPending ? 'pending' : '',
  )

  const [retired, setRetired] = useState<{ key: string; draft: boolean } | null>(null)
  const activeKeyRef = useRef(currentKey)
  const sessionRef = useRef(sessionId)
  const workRef = useRef(workId)
  const latestDraftRef = useRef<QuizDraft>(initialDraft)
  const editRevRef = useRef(0)
  const dirtyRef = useRef(enabled && initialPending)
  const localSavedRef = useRef(enabled && initialPending)
  const inFlightRef = useRef(false)
  const timerRef = useRef<number | null>(null)

  const cancelTimer = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current)
      timerRef.current = null
    }
  }, [])

  const pendingStatus = useCallback((): DraftSaveStatus => {
    return localSavedRef.current ? 'pending' : 'unsaved'
  }, [])

  const flush = useCallback(() => {
    cancelTimer()
    const key = activeKeyRef.current
    const sid = sessionRef.current
    const wid = workRef.current
    if (!key || !sid || !wid || !dirtyRef.current || inFlightRef.current) return
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      setSaveStatus(pendingStatus())
      return
    }
    inFlightRef.current = true
    const reqRev = editRevRef.current
    const payload = latestDraftRef.current
    setSaveStatus('saving')
    void saveQuizDraft(sid, wid, payload)
      .then(res => {
        if (activeKeyRef.current !== key) return
        inFlightRef.current = false
        if (res.stale) {
          clearLocalQuizDraft(sid, wid)
          dirtyRef.current = false
          localSavedRef.current = false
          setSaveStatus('')
          return
        }
        if (res.saved) {
          if (editRevRef.current === reqRev) {
            clearLocalQuizDraft(sid, wid)
            dirtyRef.current = false
            localSavedRef.current = false
            setSaveStatus('saved')
          } else {
            flush()
          }
          return
        }
        setSaveStatus(pendingStatus())
      })
      .catch(() => {
        if (activeKeyRef.current !== key) return
        inFlightRef.current = false
        setSaveStatus(pendingStatus())
      })
  }, [cancelTimer, pendingStatus])

  // Bind this draft before the question becomes interactive. A passive
  // effect can drop the first edit or store it against the previous work ID.
  useLayoutEffect(() => {
    cancelTimer()
    activeKeyRef.current = currentKey
    sessionRef.current = sessionId
    workRef.current = workId
    inFlightRef.current = false
    latestDraftRef.current = initialDraft
    editRevRef.current = 0
    dirtyRef.current = enabled && initialPending
    localSavedRef.current = enabled && initialPending
    setSaveStatus(enabled && initialPending ? 'pending' : '')
    if (enabled && initialPending) {
      flush()
    }
    // Intentionally keyed on currentKey and initialPending transitions only.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [currentKey, enabled, initialPending])

  useEffect(() => {
    if (!enabled) return
    const handleOnline = () => {
      if (dirtyRef.current) flush()
    }
    const handlePageHide = () => {
      if (dirtyRef.current) flush()
    }
    const handleVisibility = () => {
      if (document.visibilityState === 'hidden' && dirtyRef.current) flush()
    }
    window.addEventListener('online', handleOnline)
    window.addEventListener('pagehide', handlePageHide)
    document.addEventListener('visibilitychange', handleVisibility)
    return () => {
      cancelTimer()
      window.removeEventListener('online', handleOnline)
      window.removeEventListener('pagehide', handlePageHide)
      document.removeEventListener('visibilitychange', handleVisibility)
    }
  }, [enabled, flush, cancelTimer])

  const queueDraft = useCallback(
    (nextDraft: QuizDraft) => {
      if (!activeKeyRef.current || !sessionRef.current || !workRef.current) return
      latestDraftRef.current = nextDraft
      editRevRef.current += 1
      dirtyRef.current = true
      localSavedRef.current = writeLocalQuizDraft(sessionRef.current, workRef.current, nextDraft)
      cancelTimer()
      if (typeof navigator !== 'undefined' && navigator.onLine === false) {
        setSaveStatus(pendingStatus())
        return
      }
      setSaveStatus('saving')
      timerRef.current = window.setTimeout(() => {
        timerRef.current = null
        flush()
      }, 300)
    },
    [cancelTimer, flush, pendingStatus],
  )

  const cancelPending = useCallback(() => {
    cancelTimer()
  }, [cancelTimer])

  const resumePending = useCallback(() => {
    if (!activeKeyRef.current || !dirtyRef.current || inFlightRef.current) return
    cancelTimer()
    if (typeof navigator !== 'undefined' && navigator.onLine === false) {
      setSaveStatus(pendingStatus())
      return
    }
    timerRef.current = window.setTimeout(() => {
      timerRef.current = null
      flush()
    }, 300)
  }, [cancelTimer, flush, pendingStatus])

  useEffect(() => {
    if (process.env.MATHUA_GRADE4 !== '1' || !currentKey) return
    function onAdvance(event: StorageEvent) {
      const draft = event.key === storageKey(sessionId, workId) && event.newValue !== null
      if (!draft && (event.key !== ADVANCED || event.newValue !== currentKey)) return
      cancelTimer()
      activeKeyRef.current = ''
      dirtyRef.current = false
      setRetired({ key: currentKey, draft })
    }
    window.addEventListener('storage', onAdvance)
    return () => window.removeEventListener('storage', onAdvance)
  }, [currentKey, cancelTimer, sessionId, workId])

  const clearCurrentWork = useCallback(
    (sid = sessionRef.current, wid = workRef.current) => {
      cancelTimer()
      clearLocalQuizDraft(sid, wid)
      // Only confirmed work transitions retire another copy, never a draft ack.
      if (process.env.MATHUA_GRADE4 === '1' && sid && wid) {
        try {
          localStorage.setItem(ADVANCED, `${sid}:${wid}`)
          localStorage.removeItem(ADVANCED)
        } catch { /* Server still validates every work ID. */ }
      }
      if (sid === sessionRef.current && wid === workRef.current) {
        dirtyRef.current = false
        localSavedRef.current = false
        setSaveStatus('')
      }
    },
    [cancelTimer],
  )

  return {
    saveStatus,
    queueDraft,
    cancelPending,
    resumePending,
    retiredElsewhere: retired?.key === currentKey,
    draftChanged: retired?.key === currentKey && retired.draft,
    clearCurrentWork,
  }
}
