'use client'

import { type FormEvent, useEffect, useRef, useState } from 'react'
import { notFound } from 'next/navigation'
import Link from 'next/link'
import { API_BASE, login } from '../../lib/api'
import { authedFetch, getGuestId, getToken, getUserInfo } from '../../lib/auth'
import AppShell from '../../components/app-shell'
import LessonEvidence from '../admin/users/LessonEvidence'
import StudyPreferences from '../../components/nightfall/StudyPreferences'
import styles from './Parent.module.css'

type Visit = { token: string; learner: string }

function currentLearner() {
  return getToken() ? getUserInfo()?.student_id : getGuestId()
}

// The adult's local sign-in is ephemeral. Do not establish an account
// session in the learner's storage, even while checking the adult's role.
function Parent() {
  const [visit, setVisit] = useState<Visit | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const generation = useRef(0)
  const form = useRef<HTMLFormElement>(null)

  function lock() {
    generation.current++
    form.current?.reset()
    setError('')
    setBusy(false)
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

  async function open(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    const learner = currentLearner()
    if (!learner) {
      setError('Open Nightfall home first so there is a learner on this computer.')
      return
    }
    const data = new FormData(event.currentTarget)
    const attempt = ++generation.current
    setError('')
    setBusy(true)
    try {
      const { token } = await login(String(data.get('username')).trim(), String(data.get('password')))
      if (!token || attempt !== generation.current) return
      const response = await authedFetch(API_BASE + '/api/auth/me', {
        headers: { Authorization: 'Bearer ' + token },
        cache: 'no-store', withoutSession: true, timeoutMs: 8000,
      })
      if (!response.ok || (await response.json()).role !== 'owner') throw new Error('Parent access required')
      if (attempt !== generation.current || currentLearner() !== learner) return
      form.current?.reset()
      setVisit({ token, learner })
    } catch {
      if (attempt === generation.current) setError('Could not open parent access. Check your sign-in and try again.')
    } finally {
      if (attempt === generation.current) setBusy(false)
    }
  }

  return <section className={styles.parent} aria-labelledby="parent-title">
    <div className={styles.head}>
      <p>Parent access</p>
      {visit && <button type="button" onClick={lock}>Lock</button>}
    </div>
    <h1 id="parent-title">Nightfall · Grade 4 Learning Report</h1>
    {visit ? <>
      <p>Only the current learner’s work is shown. Leaving this screen locks the report.</p>
      <div className={styles.report}>
        <LessonEvidence student={visit.learner} parentToken={visit.token} />
      </div>
      <StudyPreferences />
    </> : <>
      <p>Sign in with the parent account set up on this computer to view this learner’s progress.</p>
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
