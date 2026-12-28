'use client'

import { useCallback, useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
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

// During the first read there is no revision to write against. Keep the
// new line in the same session draft without replacing a pending save.
type Draft = { key: string; revision: number; saved: string; busy: boolean; sending: string | null }

function rememberScratch(w: Draft, text: string) {
  if (!w.key) return
  try {
    if (w.revision < 0) {
      const draft = JSON.parse(sessionStorage.getItem(w.key) || '{}')
      sessionStorage.setItem(w.key, JSON.stringify({ ...draft, opening: text }))
    } else if (!w.busy && text === w.saved) sessionStorage.removeItem(w.key)
    else sessionStorage.setItem(w.key, JSON.stringify({
      text, base: w.saved, revision: w.revision, sending: w.sending,
    }))
  } catch { /* The server save still runs once the revision is known. */ }
}

// Keep a changing, unsubmitted calculation on the live server bookmark.
// Neither the answer nor the optional shared explanation reads this sheet.
function Sheet({ scope, item }: Props) {
  const id = useId()
  const [open, setOpen] = useState(false)
  const [text, setText] = useState('')
  const [status, setStatus] = useState<'idle' | 'loading' | 'saved' | 'dirty' | 'retry' | 'stale'>('idle')
  const [canUndo, setCanUndo] = useState(false)
  const work = useRef({ mounted: true, owner: '', key: '', sending: null as string | null, saved: '', latest: '', revision: -1, busy: false, history: [] as string[] })
  const input = useRef<HTMLTextAreaElement>(null)

  const save = useCallback(async function persist(load = false) {
    const w = work.current
    if (w.busy || (!load && (w.revision < 0 || w.latest === w.saved || w.latest.length > 1000))) return
    const value = w.latest
    w.busy = true
    try {
      const token = getAuthHeaders().Authorization
      if (token && !w.owner && load) w.owner = token
      if (!token || token !== w.owner) { setStatus('stale'); return }
      if (load) {
        const learner = getToken() ? getUserInfo()?.student_id : getGuestId()
        w.key = learner ? JSON.stringify(['nightfall-scratch', learner, scope, item]) : ''
        if (w.key && !w.latest) {
          try {
            const line = JSON.parse(sessionStorage.getItem(w.key) || 'null')?.opening
            if (typeof line === 'string' && line.length <= 1000) {
              w.latest = line
              setText(line)
            }
          } catch { /* Opening with server data only. */ }
        }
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
      if (load && !w.mounted) return
      if (token !== getAuthHeaders().Authorization) { setStatus('stale'); return }
      w.saved = note.text
      w.revision = note.revision
      if (load) {
        const existing = pendingScratch(w.key, note)
        const line = w.latest
        if (line && existing) {
          // Never overwrite an unseen note. Undo returns to the prior work.
          w.history = [existing]
          setCanUndo(true)
        }
        w.latest = existing && line ? existing + '\n' + line : existing || line
        setText(w.latest)
        if (line && w.latest.length <= 1000) rememberScratch(w, w.latest)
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

  useLayoutEffect(() => {
    const w = work.current
    w.mounted = true
    return () => { w.mounted = false; void save() }
  }, [save])

  // Put the caret in the sheet as it opens. A later response must not
  // steal focus from the answer field or a different learner.
  useLayoutEffect(() => {
    if (open) input.current?.focus({ preventScroll: true })
  }, [open])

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
    if (!w.owner || w.owner !== getAuthHeaders().Authorization) return
    if (!undo) {
      w.history.push(w.latest)
      if (w.history.length > 40) w.history.shift()
    }
    setCanUndo(w.history.length > 0)
    rememberScratch(w, next)
    w.latest = next
    setText(next)
    if (w.revision < 0) return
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
        value={text} disabled={status === 'stale'}
        onChange={e => update(e.target.value)} onBlur={() => { if (status === 'dirty') void save() }} />
      <div className={styles.actions}>
        <button type="button" disabled={!canUndo || status === 'stale'} onClick={() => update(work.current.history.pop() ?? '', true)}>Undo</button>
        <button type="button" disabled={!text || status === 'stale'} onClick={() => update('')}>Clear</button>
        <span role="status">{text.length > 1000 ? 'Too long to save. Keep 1,000 characters or fewer.' : status === 'stale' ? 'Reopen the current question.' : status === 'retry' ? 'Could not save or load.' : status === 'loading' ? 'Opening…' : status === 'dirty' ? 'Saving…' : status === 'saved' && text ? 'Scratch work saved' : ''}</span>
        {status === 'retry' && <button type="button" onClick={() => void save(work.current.revision < 0)}>Try again</button>}
      </div>
    </div>
  </div>
}
