'use client'

import { type FormEvent, useEffect, useRef, useState } from 'react'
import { notFound } from 'next/navigation'
import Link from 'next/link'
import { API_BASE, login } from '../../lib/api'
import { authedFetch, getGuestId, getToken, getUserInfo, restoreGuestSession } from '../../lib/auth'
import AppShell from '../../components/app-shell'
import LessonEvidence from '../admin/users/LessonEvidence'
import StudyPreferences from '../../components/nightfall/StudyPreferences'
import styles from './Parent.module.css'

type Visit = { token: string; learner: string }
type SavedLearner = {
  student_id: string
  name: string
  attempts: number
  last_active?: string
  has_progress: boolean
  has_pending: boolean
}

function currentLearner() {
  return getToken() ? getUserInfo()?.student_id : getGuestId()
}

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
  const [browserLearner, setBrowserLearner] = useState<string | null>(null)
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
  }

  useEffect(() => {
    const hide = () => { if (document.hidden) lock() }
    window.addEventListener('pagehide', lock)
    window.addEventListener('storage', lock)
    window.addEventListener('auth-changed', lock)
    document.addEventListener('visibilitychange', hide)
    return () => {
      generation.current++
      window.removeEventListener('pagehide', lock)
      window.removeEventListener('storage', lock)
      window.removeEventListener('auth-changed', lock)
      document.removeEventListener('visibilitychange', hide)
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
    const localLearner = currentLearner() ?? null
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
      let target = localLearner ?? ''
      if (!target) {
        const list = await loadSavedLearners(token, attempt)
        if (attempt !== generation.current) return
        target = list[0]?.student_id ?? ''
      }
      form.current?.reset()
      setBrowserLearner(localLearner)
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
      setBrowserLearner(data.student_id)
      setVisit({ token: visit.token, learner: data.student_id })
      setRecoveryNotice('Learner profile restored on this browser. Select Back to learning to pick up right where they left off.')
    } catch {
      if (attempt === generation.current) setError('Could not restore that learner profile.')
    } finally {
      if (attempt === generation.current) setRecoveryBusy(false)
    }
  }

  const activeSaved = learners?.find(item => item.student_id === visit?.learner)
  const needsRestore = Boolean(visit?.learner && browserLearner !== visit.learner && !getToken())

  return <section className={styles.parent} aria-labelledby="parent-title">
    <div className={styles.head}>
      <p>Parent access</p>
      {visit && <button type="button" onClick={lock}>Lock</button>}
    </div>
    <h1 id="parent-title">Nightfall · Grade 4 Learning Report</h1>
    {visit ? <>
      <p>Only the selected learner’s work is shown. Leaving this screen locks the report.</p>
      {error && <p role="alert">{error}</p>}
      {recoveryNotice && <p role="status" className={styles.recoveryNotice}>{recoveryNotice}</p>}
      {visit.learner ? (
        <>
          {needsRestore && (
            <div className={styles.recoveryCard} data-testid="family-restore-banner">
              <p>This browser is not currently linked to this saved learner profile{activeSaved ? ` (${activeSaved.attempts} saved ${activeSaved.attempts === 1 ? 'answer' : 'answers'})` : ''}.</p>
              <button type="button" disabled={recoveryBusy} onClick={() => void restoreLearner(visit.learner)}>
                {recoveryBusy ? 'Restoring…' : 'Restore this learner on this browser'}
              </button>
            </div>
          )}
          <div className={styles.report}>
            <LessonEvidence key={visit.learner} student={visit.learner} parentToken={visit.token} />
          </div>
        </>
      ) : (
        <div className={styles.recoveryCard}>
          <p>No saved learner profiles were found on this computer yet. Select Back to learning to start a new profile.</p>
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
            <ul className={styles.learnerList}>
              {learners.map((item, idx) => {
                const isSelected = item.student_id === visit.learner
                const isBound = item.student_id === browserLearner
                const when = formatLearnerDate(item.last_active)
                return (
                  <li key={item.student_id} className={styles.learnerRow}>
                    <div>
                      <strong>{item.name || `Learner ${idx + 1}`}</strong>
                      {' · '}
                      {item.attempts} saved {item.attempts === 1 ? 'answer' : 'answers'}
                      {item.has_pending ? ' · unfinished lesson saved' : ''}
                      {when ? ` · ${when}` : ''}
                      {isBound ? ' · active on this browser' : ''}
                    </div>
                    <div className={styles.learnerActions}>
                      {!isSelected && (
                        <button type="button" disabled={recoveryBusy} onClick={() => { setRecoveryNotice(''); setVisit({ token: visit.token, learner: item.student_id }) }}>
                          View report
                        </button>
                      )}
                      {!isBound && !getToken() && (
                        <button type="button" disabled={recoveryBusy} onClick={() => void restoreLearner(item.student_id)}>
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
    <Link href="/learn" prefetch={false}>Back to learning</Link>
  </section>
}

export default function ParentPage() {
  if (process.env.MATHUA_GRADE4 !== '1') notFound()
  return <AppShell><Parent /></AppShell>
}
