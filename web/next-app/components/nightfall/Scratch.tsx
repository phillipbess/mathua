'use client'

import { useCallback, useEffect, useId, useRef, useState } from 'react'
import { API_BASE } from '../../lib/api'
import { authedFetch, getAuthHeaders, getGuestId, getToken, getUserInfo } from '../../lib/auth'
import styles from './Scratch.module.css'

type Props = { scope: 'practice' | 'review' | 'lesson'; item: string }
type Note = { text: string; revision: number }

export function Scratch({ scope, item }: Props) {
  return <Sheet key={scope + item} scope={scope} item={item} />
}

// A tab can disappear before keepalive completes. Bridge only that window,
// and defer to the server if another tab has changed the revision.
function pendingScratch(key: string, note: Note): string {
  if (!key) return note.text
  try {
    const draft = JSON.parse(sessionStorage.getItem(key) || 'null')
    if (draft && typeof draft.text === 'string' && draft.text.length <= 1000 &&
      ((draft.revision === note.revision && draft.base === note.text) ||
       (draft.revision + 1 === note.revision && draft.sending === note.text))) return draft.text
    sessionStorage.removeItem(key)
  } catch { /* Server-only resume when browser storage is unavailable. */ }
  return note.text
}

// Keep a changing, unsubmitted calculation on the live server bookmark.
// Neither the answer nor the optional shared explanation reads this sheet.
function Sheet({ scope, item }: Props) {
  const id = useId()
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const [status, setStatus] = useState<'idle' | 'loading' | 'saved' | 'dirty' | 'retry' | 'stale'>('idle')
  const [canUndo, setCanUndo] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const work = useRef({ owner: '', key: '', sending: null as string | null, saved: '', latest: '', revision: -1, busy: false, history: [] as string[] })
  const input = useRef<HTMLTextAreaElement>(null)

  const save = useCallback(async function persist(load = false) {
    const w = work.current
    if (w.busy || (!load && (w.revision < 0 || w.latest === w.saved))) return
    const value = w.latest
    w.busy = true
    try {
      const token = getAuthHeaders().Authorization
      if (token && !w.owner && load) w.owner = token
      if (!token || token !== w.owner) { setStatus('stale'); return }
      if (load) {
        const learner = getToken() ? getUserInfo()?.student_id : getGuestId()
        w.key = learner ? JSON.stringify(['nightfall-scratch', learner, scope, item]) : ''
        setStatus('loading')
      } else {
        w.sending = value
      }
      const response = await authedFetch(API_BASE + '/api/study/scratch', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: token },
        body: JSON.stringify(load ? { scope, item } : { scope, item, text: value, revision: w.revision }),
        cache: 'no-store', keepalive: !load, timeoutMs: 5000,
      })
      if (response.status === 409 || token !== getAuthHeaders().Authorization) { setStatus('stale'); return }
      if (!response.ok) throw new Error('Unavailable')
      const note = await response.json() as Note
      if (typeof note.text !== 'string' || !Number.isSafeInteger(note.revision)) throw new Error('Incomplete draft')
      w.saved = note.text
      w.revision = note.revision
      if (load) {
        w.latest = pendingScratch(w.key, note)
        setText(w.latest)
        setLoaded(true)
      }
      if (w.key && w.latest === w.saved) {
        try {
          const pending = JSON.parse(sessionStorage.getItem(w.key) || 'null')
          if (pending?.text === w.saved && pending.revision <= w.revision) sessionStorage.removeItem(w.key)
        } catch { /* No local copy. */ }
      }
      setStatus(w.latest === w.saved ? 'saved' : 'dirty')
    } catch {
      setStatus('retry')
      return
    } finally {
      w.busy = false
      w.sending = null
    }
    if (w.latest !== w.saved) void persist()
  }, [scope, item])

  useEffect(() => () => { void save() }, [save])

  useEffect(() => {
    if (open && status === 'saved' && work.current.history.length === 0) input.current?.focus({ preventScroll: true })
  }, [open, status])

  useEffect(() => {
    if (status !== 'dirty') return
    const flush = () => { void save() }
    const timer = window.setTimeout(flush, 250)
    window.addEventListener('pagehide', flush)
    return () => {
      window.clearTimeout(timer)
      window.removeEventListener('pagehide', flush)
    }
  }, [text, status, save])

  useEffect(() => {
    function switched() {
      if (work.current.owner && work.current.owner !== getAuthHeaders().Authorization) {
        work.current.history = []
        work.current.latest = ''
        setText('')
        setOpen(false)
        setStatus('stale')
      }
    }
    window.addEventListener('storage', switched)
    window.addEventListener('auth-changed', switched)
    return () => {
      window.removeEventListener('storage', switched)
      window.removeEventListener('auth-changed', switched)
    }
  }, [])

  function update(next: string, undo = false) {
    const w = work.current
    if (!undo) {
      w.history.push(w.latest)
      if (w.history.length > 40) w.history.shift()
    }
    setCanUndo(w.history.length > 0)
    if (w.owner !== getAuthHeaders().Authorization) return
    if (w.key) {
      try {
        if (!w.busy && next === w.saved) sessionStorage.removeItem(w.key)
        else sessionStorage.setItem(w.key, JSON.stringify({
          text: next, base: w.saved, revision: w.revision, sending: w.sending,
        }))
      } catch { /* Server save still runs. */ }
    }
    w.latest = next
    setText(next)
    setStatus(!w.busy && w.latest === w.saved ? 'saved' : 'dirty')
  }

  return <div className={styles.sheet}>
    <button type="button" aria-expanded={open} aria-controls={id} onClick={() => {
      if (!open && work.current.revision < 0 && status !== 'stale') void save(true)
      if (open && status === 'dirty') void save()
      setOpen(!open)
    }}>Scratch work<span aria-hidden="true">{open ? '−' : '+'}</span></button>
    <div hidden={!open} id={id} className={styles.paper}>
      <label htmlFor={id + '-notes'}>My working space</label>
      <p>Scratch work isn’t graded.</p>
      <textarea ref={input} id={id + '-notes'} rows={4} spellCheck={false} maxLength={1000}
        value={text} disabled={!loaded || status === 'loading' || status === 'stale'}
        onChange={e => update(e.target.value)} onBlur={() => { if (status === 'dirty') void save() }} />
      <div className={styles.actions}>
        <button type="button" disabled={!canUndo || status === 'stale'} onClick={() => update(work.current.history.pop() ?? '', true)}>Undo</button>
        <button type="button" disabled={!text || status === 'stale'} onClick={() => update('')}>Clear</button>
        <span role="status">{status === 'stale' ? 'Reopen the current question.' : status === 'retry' ? 'Could not save or load.' : status === 'loading' ? 'Opening…' : status === 'dirty' ? 'Saving…' : status === 'saved' && text ? 'Scratch work saved' : ''}</span>
        {status === 'retry' && <button type="button" onClick={() => void save(work.current.revision < 0)}>Try again</button>}
      </div>
    </div>
  </div>
}
