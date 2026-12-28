'use client'

import { type FormEvent, useEffect, useRef, useState } from 'react'
import { notFound } from 'next/navigation'
import Link from 'next/link'
import { API_BASE, login } from '../../lib/api'
import { authedFetch, getGuestId, getToken, getUserInfo, restoreGuestSession } from '../../lib/auth'
import FamilyShell from '../../components/nightfall/FamilyShell'
import LessonEvidence from '../admin/users/LessonEvidence'
import StudyPreferences from '../../components/nightfall/StudyPreferences'
import styles from './Parent.module.css'

type Visit = { token: string; learner: string }
const PARENT_LOCK_KEY = 'mathua_family_parent_lock'
const PARENT_LOCK_CHANNEL = 'mathua_family_parent_lock'

function broadcastParentLock() {
  const signal = `${Date.now()}:${Math.random().toString(36).slice(2, 10)}`
  try {
    window.localStorage.setItem(PARENT_LOCK_KEY, signal)
  } catch {
    // Ignore storage quota or privacy-mode errors; BroadcastChannel still notifies sibling tabs.
  }
  try {
    if (typeof BroadcastChannel !== 'undefined') {
      const channel = new BroadcastChannel(PARENT_LOCK_CHANNEL)
      channel.postMessage('lock')
      channel.close()
    }
  } catch {
    // Ignore BroadcastChannel errors in restricted environments.
  }
}
type SavedLearner = {
  student_id: string
  profile_code?: string
  name: string
  attempts: number
  recent_topic?: string
  last_active?: string
  has_progress: boolean
  has_pending: boolean
}

function learnerLabel(item: SavedLearner, fallbackIndex?: number): string {
  const base = item.name || (fallbackIndex !== undefined ? `Learner ${fallbackIndex + 1}` : 'Learner')
  return item.profile_code ? `${base} · Profile ${item.profile_code}` : base
}

type BrowserLink = { learner: string | null; registered: boolean }

function readBrowserLink(): BrowserLink | null {
  try {
    const registered = Boolean(getToken())
    const learner = registered ? getUserInfo()?.student_id : getGuestId()
    return { learner: learner ?? null, registered }
  } catch {
    // Unable to read the binding. Never interpret this as a new learner.
    return null
  }
}

const restoreNotice = 'Restore only on a trusted device. Anyone using this browser can see this learner’s progress and answer for them, even after you lock the report.'

function formatLearnerDate(iso?: string): string {
  if (!iso) return ''
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) return ''
  return parsed.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' })
}

// The adult's local sign-in is ephemeral. Do not establish an account
// session in the learner's storage, even while checking the adult's role.
function Parent() {
  const [visit, setVisit] = useState<Visit | null>(null)
  const [learners, setLearners] = useState<SavedLearner[] | null>(null)
  // No learner exit until this browser's binding is known after hydration.
  const [binding, setBinding] = useState<BrowserLink | null>()
  const browserLearner = binding?.learner
  const [recoveryNotice, setRecoveryNotice] = useState('')
  const [recoveryBusy, setRecoveryBusy] = useState(false)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const generation = useRef(0)
  const form = useRef<HTMLFormElement>(null)

  function lock() {
    generation.current++
    form.current?.reset()
    setError('')
    setBusy(false)
    setLearners(null)
    setRecoveryNotice('')
    setRecoveryBusy(false)
    setVisit(null)
    setBinding(readBrowserLink())
  }

  function lockAll() {
    lock()
    broadcastParentLock()
  }

  useEffect(() => {
    setBinding(readBrowserLink())
    const hide = () => { if (document.hidden) lock() }
    const onStorage = (event: StorageEvent) => {
      if (
        event.key === null ||
        event.key === PARENT_LOCK_KEY ||
        event.key === 'mathua_token' ||
        event.key === 'mathua_user' ||
        event.key === 'mathua_guest_id' ||
        event.key === 'mathua_guest_token'
      ) {
        lock()
      }
    }
    let channel: BroadcastChannel | null = null
    try {
      if (typeof BroadcastChannel !== 'undefined') {
        channel = new BroadcastChannel(PARENT_LOCK_CHANNEL)
        channel.onmessage = () => lock()
      }
    } catch {
      channel = null
    }
    window.addEventListener('pagehide', lock)
    window.addEventListener('storage', onStorage)
    window.addEventListener('auth-changed', lock)
    document.addEventListener('visibilitychange', hide)
    return () => {
      generation.current++
      window.removeEventListener('pagehide', lock)
      window.removeEventListener('storage', onStorage)
      window.removeEventListener('auth-changed', lock)
      document.removeEventListener('visibilitychange', hide)
      channel?.close()
    }
  }, [])

  async function loadSavedLearners(token: string, attempt: number): Promise<SavedLearner[]> {
    const res = await authedFetch(API_BASE + '/api/admin/family/learners', {
      headers: { Authorization: 'Bearer ' + token },
      cache: 'no-store', withoutSession: true, timeoutMs: 8000,
    })
    if (!res.ok) throw new Error('Could not list learner profiles')
    const body = (await res.json()) as { learners?: SavedLearner[] }
    const list = Array.isArray(body.learners) ? body.learners : []
    if (attempt === generation.current) setLearners(list)
    return list
  }

  async function open(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    const local = readBrowserLink()
    if (!local) {
      setBinding(null)
      return
    }
    const data = new FormData(event.currentTarget)
    const attempt = ++generation.current
    setError('')
    setRecoveryNotice('')
    setBusy(true)
    try {
      const { token } = await login(String(data.get('username')).trim(), String(data.get('password')))
      if (!token || attempt !== generation.current) return
      const response = await authedFetch(API_BASE + '/api/auth/me', {
        headers: { Authorization: 'Bearer ' + token },
        cache: 'no-store', withoutSession: true, timeoutMs: 8000,
      })
      if (!response.ok || (await response.json()).role !== 'owner') throw new Error('Parent access required')
      if (attempt !== generation.current) return
      let target = local.learner ?? ''
      if (!target) {
        const list = await loadSavedLearners(token, attempt)
        if (attempt !== generation.current) return
        target = list[0]?.student_id ?? ''
      }
      form.current?.reset()
      setBinding(local)
      setVisit({ token, learner: target })
    } catch {
      if (attempt === generation.current) setError('Could not open parent access. Check your sign-in and try again.')
    } finally {
      if (attempt === generation.current) setBusy(false)
    }
  }

  async function showProfiles() {
    if (!visit || recoveryBusy) return
    const attempt = generation.current
    setRecoveryBusy(true)
    setError('')
    try {
      await loadSavedLearners(visit.token, attempt)
    } catch {
      if (attempt === generation.current) setError('Could not load saved learner profiles.')
    } finally {
      if (attempt === generation.current) setRecoveryBusy(false)
    }
  }

  async function restoreLearner(studentId: string) {
    if (!visit || recoveryBusy || !studentId) return
    const attempt = generation.current
    setRecoveryBusy(true)
    setError('')
    setRecoveryNotice('')
    try {
      const res = await authedFetch(API_BASE + '/api/admin/family/recover', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer ' + visit.token,
        },
        body: JSON.stringify({ student_id: studentId }),
        cache: 'no-store', withoutSession: true, timeoutMs: 8000,
      })
      if (!res.ok) throw new Error('Could not restore learner')
      const data = (await res.json()) as { student_id?: string; token?: string }
      if (!data.student_id || !data.token || attempt !== generation.current) return
      restoreGuestSession(data.student_id, data.token)
      setBinding({ learner: data.student_id, registered: false })
      setVisit({ token: visit.token, learner: data.student_id })
      setRecoveryNotice('Learner profile restored on this browser. Select Back to learning to pick up right where they left off.')
    } catch {
      if (attempt === generation.current) setError('Could not restore that learner profile.')
    } finally {
      if (attempt === generation.current) setRecoveryBusy(false)
    }
  }

  const activeSaved = learners?.find(item => item.student_id === visit?.learner)
  // Viewing another report never rebinds the current browser. Name the
  // destination before any link that would start or resume a learner.
  const viewingOther = Boolean(visit?.learner && browserLearner !== visit.learner)
  const unlinked = !browserLearner && !binding?.registered
  const chooseLearner = unlinked || viewingOther
  const bound = learners?.find(item => item.student_id === browserLearner)
  const returnLabel = bound ? `Return to ${learnerLabel(bound)} on this browser`
    : unlinked ? 'Start a new learner profile' : 'Return to the current learner on this browser'

  const report = <section className={styles.parent} aria-labelledby="parent-title">
    <div className={styles.head}>
      <p>Parent access</p>
      {visit && <button type="button" onClick={lockAll}>Lock</button>}
    </div>
    <h1 id="parent-title">Nightfall · Grade 4 Learning Report</h1>
    {visit ? <>
      <p>Only the selected learner’s work is shown. Leaving this screen locks the report.</p>
      {error && <p role="alert">{error}</p>}
      {recoveryNotice && <p role="status" className={styles.recoveryNotice}>{recoveryNotice}</p>}
      {visit.learner ? (
        <>
          {learners === null && (
            <p className={styles.recoveryNotice}>
              This report follows the learner on this browser. If your child worked in another browser, choose Saved learner profiles below to find their work.
            </p>
          )}
          {activeSaved && (
            <p className={styles.recoveryNotice} data-testid="family-selected-profile">
              Selected profile: <strong>{learnerLabel(activeSaved)}</strong>
              {' · '}
              {activeSaved.attempts} saved {activeSaved.attempts === 1 ? 'answer' : 'answers'}
              {activeSaved.recent_topic ? ` · Last topic: ${activeSaved.recent_topic}` : ''}
            </p>
          )}
          {viewingOther && (
            <div id="family-return-choice" tabIndex={-1} className={styles.recoveryCard} data-testid="family-restore-banner">
              <p>
                This browser is not currently linked to{' '}
                {activeSaved
                  ? `${learnerLabel(activeSaved)} (${activeSaved.attempts} saved ${activeSaved.attempts === 1 ? 'answer' : 'answers'})`
                  : 'this saved learner profile'}
                .
              </p>
              {!binding?.registered && <>
                <p>To continue this learner’s saved work, restore their profile first.</p>
                <p id="restore-notice">{restoreNotice}</p>
                <button type="button" aria-describedby="restore-notice" disabled={recoveryBusy} onClick={() => void restoreLearner(visit.learner)}>
                  {recoveryBusy ? 'Restoring…' : 'Restore this learner on this browser'}
                </button>
              </>}
              {!recoveryBusy && <p><Link href="/learn" prefetch={false}>{returnLabel}</Link></p>}
            </div>
          )}
          <div className={styles.report}>
            <LessonEvidence
              key={visit.learner}
              student={visit.learner}
              parentToken={visit.token}
              onLoaded={learners !== null ? () => { void loadSavedLearners(visit.token, generation.current).catch(() => {}) } : undefined}
            />
          </div>
        </>
      ) : (
        <div className={styles.recoveryCard}>
          <p>No saved learner profiles were found on this computer yet.</p>
        </div>
      )}
      <div className={styles.recoverySection}>
        {learners === null ? (
          <button type="button" disabled={recoveryBusy} onClick={() => void showProfiles()}>
            {recoveryBusy ? 'Checking saved profiles…' : 'Saved learner profiles'}
          </button>
        ) : learners.length > 0 ? (
          <div className={styles.recoveryCard} data-testid="family-learner-picker">
            <h2>Saved learner profiles on this computer</h2>
            <p>Each profile stays separate and is never merged. Choose a profile to view its report or restore it on this browser.</p>
            {!binding?.registered && learners.some(item => item.student_id !== browserLearner) && (
              <p id="picker-restore-notice">{restoreNotice}</p>
            )}
            <ul className={styles.learnerList}>
              {learners.map((item, idx) => {
                const isSelected = item.student_id === visit.learner
                const isBound = item.student_id === browserLearner
                const when = formatLearnerDate(item.last_active)
                return (
                  <li key={item.student_id} className={styles.learnerRow}>
                    <div>
                      <strong>{learnerLabel(item, idx)}</strong>
                      {' · '}
                      {item.attempts} saved {item.attempts === 1 ? 'answer' : 'answers'}
                      {item.recent_topic ? ` · ${item.recent_topic}` : ''}
                      {item.has_pending ? ' · unfinished lesson saved' : ''}
                      {when ? ` · ${when}` : ''}
                      {isBound ? ' · active on this browser' : ''}
                      {isSelected ? ' · viewing report' : ''}
                    </div>
                    <div className={styles.learnerActions}>
                      {!isSelected && (
                        <button type="button" disabled={recoveryBusy} onClick={() => { setRecoveryNotice(''); setVisit({ token: visit.token, learner: item.student_id }) }}>
                          View report
                        </button>
                      )}
                      {!isBound && !binding?.registered && (
                        <button type="button" aria-describedby="picker-restore-notice" disabled={recoveryBusy} onClick={() => void restoreLearner(item.student_id)}>
                          Restore on this browser
                        </button>
                      )}
                    </div>
                  </li>
                )
              })}
            </ul>
          </div>
        ) : (
          <div className={styles.recoveryCard}>
            <p>No saved learner profiles were found on this computer yet.</p>
          </div>
        )}
      </div>
      <StudyPreferences />
    </> : <>
      <p>Sign in with the parent account set up on this computer to view or restore a learner’s progress.</p>
      <form onSubmit={open} ref={form} autoComplete="off">
        <label>Parent username<input name="username" required autoComplete="off" autoCapitalize="none" spellCheck={false} /></label>
        <label>Password<input name="password" type="password" required autoComplete="off" /></label>
        {error && <p role="alert">{error}</p>}
        <button type="submit" disabled={busy}>{busy ? 'Checking…' : 'Open parent access'}</button>
      </form>
    </>}
    {viewingOther ? (
      <a href="#family-return-choice">Choose a learner to continue</a>
    ) : unlinked ? (
      <div id="family-return-choice" tabIndex={-1} className={styles.recoveryCard}>
        {binding === null && <p role="alert">Browser storage is unavailable. Allow site storage or try the browser you used before.</p>}
        {binding && <>
          {!visit && <p>This browser has no learner linked. To continue saved work, sign in above and restore the learner’s profile.</p>}
          <Link href="/learn" prefetch={false}>Start a new learner profile</Link>
        </>}
      </div>
    ) : <>
      {!visit && <p>Back to learning returns to the learner linked to this browser. To switch learners, sign in and restore a different profile.</p>}
      <Link href="/learn" prefetch={false}>Back to learning</Link>
    </>}
  </section>
  return <FamilyShell chooseLearner={chooseLearner}>{report}</FamilyShell>
}

export default function ParentPage() {
  if (process.env.MATHUA_GRADE4 !== '1') notFound()
  return <Parent />
}
