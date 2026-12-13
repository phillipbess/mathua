'use client'

import Link from 'next/link'
import { useCallback, useEffect, useRef, useState, type FocusEvent } from 'react'
import { getGuestId, getToken, getUserInfo } from '../lib/auth'
import { checkLantern, type LanternPage } from '../lib/api'
import { MathAnswerInput } from './math/MathInput'
import styles from './LanternLesson.module.css'

function Ridge() {
  return (
    <svg className={styles.ridge} viewBox="0 0 450 108" aria-hidden="true">
      <defs>
        <linearGradient id="dusk" x2="0" y2="1"><stop stopColor="#152146"/><stop offset=".68" stopColor="#735c93"/><stop offset="1" stopColor="#ffb991"/></linearGradient>
        <linearGradient id="dome"><stop stopColor="#607fb5"/><stop offset=".7" stopColor="#b7dee7"/><stop offset="1" stopColor="#fff4c9"/></linearGradient>
      </defs>
      <path fill="url(#dusk)" d="M0 0H450V108H0Z"/>
      {Array.from({length: 46}, (_, i) => <circle key={i} cx={i * 67 % 449} cy={i*i*19%64} r={i%3 === 0 ? 1 : .55} fill="#fff3d3"/>)}
      <path d="M76 14a18 18 0 1 0 17 29A20 20 0 0 1 76 14" fill="#fff4cd"/>
      <path d="M0 72 52 57 82 72 154 48 229 83 312 50 395 78 450 58V108H0" fill="#454478"/>
      <path d="M0 75 80 99 198 70 248 88 330 66 450 91V108H0" fill="#282e58"/>
      <g transform="translate(300 23)">
        <path fill="#18223e" d="M0 40H66V72H0Z"/>
        <path fill="url(#dome)" d="M0 40a33 33 0 0 1 66 0Z"/>
        <path fill="none" stroke="#344a71" strokeWidth="2" d="M18 40Q18 12 33 7M44 40Q44 10 33 7"/>
        <path stroke="#111b35" strokeWidth="12" d="M44 24 75 2"/>
        <path stroke="#ffcd86" strokeWidth="4" d="M69 -5 80 10M-3 41H69"/>
        {[9,26,43].map(x => <rect key={x} x={x} y="50" width="9" height="12" fill="#ffce84"/>)}
      </g>
      <path fill="#111b35" d="M0 82Q100 110 238 94T450 87V108H0Z"/>
    </svg>
  )
}

const example = [
  'We need 6 rows of 23 lights. How can we count them without counting one by one?',
  'Split each row into 20 and 3. Six groups of 20 make 12 tens, or 120 blue lights.',
  'The last 3 columns have 6 lights each. That makes 18 amber lights.',
  'Add the two groups to count the whole wall.',
]
const action = ['Split each row', 'Light the last 3 columns', 'Add the groups', 'Try a new wall']

function Wall({ width, focus }: { width: number, focus: number }) {
  const amber = width - 20
  return (
    <svg className={styles.wall} viewBox="0 0 264 80" role="img" aria-label={focus === 0 ? '6 rows of 23 unlit lights' : `6 rows of ${width} lights. Each row has 20 blue circles and ${amber} amber diamonds.`}>
      {[0, 1, 2].map(group => (
        <g key={group} transform={`translate(${group * 108 + 5}, 9)`} opacity={focus === 1 && group === 2 || focus === 2 && group !== 2 ? .32 : 1}>
          {Array.from({ length: 6 * (group === 2 ? amber : 10) }, (_, i) => {
            const x = Math.floor(i / 6) * 10
            const y = (i % 6) * 10
            return group === 2 && focus !== 0
              ? <path key={i} fill="#ffca70" d={`M${x} ${y-4}l4 4 -4 4 -4 -4Z`} />
              : <circle key={i} cx={x} cy={y} r="3.45" fill={focus === 0 ? '#687ba5' : '#9de9ff'} />
          })}
          {!!focus && <text x={group === 2 ? (amber - 1)*5 : 45} y="67" fontSize="11" fill={group === 2 ? '#ffca70' : '#9de9ff'} textAnchor="middle">{group === 2 ? amber : 10}</text>}
        </g>
      ))}
    </svg>
  )
}

function WallLegend({ amber = 3 }: { amber?: number }) {
  return (
    <div className={styles.legend}>
      <span className={styles.legendItem}>
        <svg className={styles.swatch} viewBox="0 0 12 12" aria-hidden="true">
          <circle cx="6" cy="6" r="4.2" fill="#9de9ff" />
        </svg>
        <span>20 blue circles per row</span>
      </span>
      <span className={styles.legendItem}>
        <svg className={styles.swatch} viewBox="0 0 12 12" aria-hidden="true">
          <path fill="#ffca70" d="M6 1.2L10.8 6L6 10.8L1.2 6Z" />
        </svg>
        <span>{amber} amber diamonds per row</span>
      </span>
    </div>
  )
}

function isWall23Step(step: LanternPage['step']): boolean {
  return step === 'wall23'
    || step === 'wall23-meaning'
    || step === 'wall23-amber'
    || step === 'wall23-total'
    || step === 'wall23-done'
}

type OpenPracticeStep = 'independent' | 'transfer' | 'context' | 'stretch'
type CompletionStep = 'done' | 'transfer-done' | 'context-done' | 'stretch-done'

function isOpenPracticeStep(step: LanternPage['step']): step is OpenPracticeStep {
  return step === 'independent' || step === 'transfer' || step === 'context' || step === 'stretch'
}

function isCompletionStep(step: LanternPage['step']): step is CompletionStep {
  return step === 'done' || step === 'transfer-done' || step === 'context-done' || step === 'stretch-done'
}

function isNumericInputStep(step: LanternPage['step']): boolean {
  return step === 'amber'
    || step === 'total'
    || step === 'wall23'
    || step === 'wall23-amber'
    || step === 'wall23-total'
    || isOpenPracticeStep(step)
    || step === 'check-7x4'
    || step === 'check-7x20'
    || step === 'check-combine7'
    || step === 'groups'
    || step.startsWith('fact')
    || step.startsWith('retry-')
    || step.startsWith('pair')
    || step === 'tens'
    || step === 'check4'
    || step === 'check3'
}

interface OpenPracticeCopy {
  prompt: string
  label: string
  hint: string
}

interface CompletionCopy {
  heading: string
  body: string
}

function openPracticeCopy(step: OpenPracticeStep, rows?: number, width?: number): OpenPracticeCopy {
  if (step === 'stretch') {
    const r = rows && rows > 0 ? rows : 0
    const w = width && width > 0 ? width : 0
    const ones = w % 10
    const tens = w - ones
    return {
      prompt: r && w
        ? `${r} rows of ${w} lights. How many lights altogether?`
        : 'How many lights altogether?',
      label: 'Total lights',
      hint: r && w && tens > 0 && ones > 0
        ? `You can split ${w} into ${tens} and ${ones}, count each part across all ${r} rows and add the two parts.`
        : r && w
          ? `You can split ${w} into tens and ones, count each part across all ${r} rows and add the two parts.`
          : 'You can split the width into tens and ones, count each part across every row and add the two parts.',
    }
  }
  if (step === 'transfer') {
    return {
      prompt: '7 rows of 24 lights. How many lights altogether?',
      label: 'Total lights',
      hint: 'You can break 24 into 20 and 4, count each part for all 7 rows and add the two parts.',
    }
  }
  if (step === 'context') {
    return {
      prompt: 'Each of 6 boxes holds 22 lamps. How many lamps are there altogether?',
      label: 'Total lamps',
      hint: 'You can find the lamps in 6 groups of 20 and 6 groups of 2, then combine both parts.',
    }
  }
  return {
    prompt: '6 rows of 26 lights. How many lights altogether?',
    label: 'Total lights',
    hint: 'You can break 26 into 20 and 6, count each part for all 6 rows and add the two parts.',
  }
}

function completionCopy(step: CompletionStep, result?: string): CompletionCopy {
  if (step === 'stretch-done') {
    const total = result?.trim()
    return {
      heading: 'The path is lit',
      body: total
        ? (/lights/i.test(total)
          ? `${total}. You finished this practice wall (unscored).`
          : `${total} lights. You finished this practice wall (unscored).`)
        : 'You finished this practice wall (unscored).',
    }
  }
  if (step === 'transfer-done') {
    return {
      heading: 'The path is lit',
      body: '7 × 24 = 168 lights. You finished this practice wall (unscored).',
    }
  }
  if (step === 'context-done') {
    return {
      heading: 'All lamps counted',
      body: '132 lamps. You solved this practice problem (unscored).',
    }
  }
  return {
    heading: 'The path is lit',
    body: '6 × 26 = 156 lights. You finished this practice wall (unscored).',
  }
}

function noticeFor(step: LanternPage['step'], trimmed: string, result: { correct?: boolean, lantern: LanternPage }): string {
  if (result.correct !== false || result.lantern.step !== step) return ''
  if (step === 'wall23') {
    if (trimmed === '18') return '18 counts only the amber diamonds. Count both the blue circles and the amber diamonds for the whole wall.'
    if (trimmed === '120') return '120 counts only the blue circles. Include the amber diamonds too for the whole wall.'
    return 'Not quite. Find the blue circles across all 6 rows and the amber diamonds across all 6 rows, then add both parts.'
  }
  if (step === 'wall23-meaning') {
    return 'Count down one amber column: there are 6 amber diamonds stacked from top to bottom, so 3 cannot be all the amber lights on the whole wall.'
  }
  if (step === 'wall23-amber') {
    if (trimmed === '138') return '138 is the whole wall. Here count only the amber diamonds in all 6 rows.'
    if (trimmed === '3') return '3 is the amber diamonds in one row. Count all 6 rows of 3 amber diamonds.'
    return 'Count only the amber diamonds. There are 6 rows with 3 amber diamonds in each row.'
  }
  if (step === 'wall23-total') {
    if (trimmed === '18') return '18 is just the amber lights. Add the 120 blue lights and the 18 amber lights together.'
    if (trimmed === '123') return 'Remember the 3 amber columns hold 18 lights, not 3. Add 120 blue lights and 18 amber lights.'
    return 'Add both groups together: 120 blue lights plus 18 amber lights.'
  }
  if (step === 'amber') return 'Count just the diamonds. Each of the 6 rows has 4.'
  if (step === 'total') return 'Include both groups. Add 120 and 24.'
  if (isOpenPracticeStep(step)) {
    if (result.lantern.hint_shown) return 'Not quite. Check your count and try again.'
    return 'Not quite. Check your count or ask for a hint if you would like one.'
  }
  if (step === 'check-7x4') return 'Count 7 equal rows with 4 lights in each row.'
  if (step === 'check-7x20') return 'Count 7 equal rows with 20 lights in each row.'
  if (step === 'check-combine7') return 'Add 140 lights and 28 lights together.'
  return 'Not quite. Check your count and try again.'
}

// Keep only unsent text for this profile and prompt. The server owns every
// submitted response, assistance decision and transition.
function draftOwner() {
  try {
    const id = getToken() ? getUserInfo()?.student_id : getGuestId()
    return id ? 'mathua:lantern:pending:' + id : ''
  } catch { return '' }
}

function pendingText(key: string, page: LanternPage) {
  if (!key) return
  try {
    const saved = JSON.parse(localStorage.getItem(key) || 'null')
    if (saved?.step === page.step && saved.revision === (page.revision ?? 0)
      && (page.step !== 'stretch' || (saved.rows === page.rows && saved.width === page.width))
      && typeof saved.draft === 'string' && typeof saved.method === 'string') return saved as { draft: string, method: string }
  } catch { /* The server bookmark still works in private browsing. */ }
}

function updatePending(key: string, text?: string) {
  if (!key) return
  try {
    if (text === undefined) localStorage.removeItem(key)
    else localStorage.setItem(key, text)
  } catch { /* Save to the server when storage is disabled. */ }
}

export default function LanternLesson({ initial }: { initial: LanternPage }) {
  const [page, setPage] = useState(initial)
  const [owner] = useState(draftOwner)
  const [pending] = useState(() => pendingText(owner, initial))
  const [frame, setFrame] = useState(initial.step === 'amber' && !initial.wall23_done && !initial.assisted && !initial.draft && !pending?.draft ? 0 : 4)
  const [value, setValue] = useState(pending?.draft ?? initial.draft ?? '')
  const [method, setMethod] = useState(pending?.method ?? initial.method ?? '')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const lastSavedRef = useRef({
    step: initial.step,
    draft: initial.draft ?? '',
    method: initial.method ?? '',
  })
  const demo = frame < 4
  const { step } = page
  const question = step === 'amber' ? 'How many amber lights are in all six rows?' : 'How many lights are there altogether?'

  const revision = page.revision ?? 0
  const stretchRows = page.rows
  const stretchWidth = page.width
  const saveDraft = useCallback(() => {
    if (!isNumericInputStep(step) || busy || draftOwner() !== owner) return
    const last = lastSavedRef.current
    if (last.step === step && last.draft === value && last.method === method) return
    if (!value && !method && !last.draft && !last.method) return
    const pageKey: LanternPage = step === 'stretch'
      ? { step, revision, rows: stretchRows, width: stretchWidth }
      : { step, revision }
    const sent = { step, draft: value, method }
    lastSavedRef.current = sent
    const draftOpts: { action: 'draft', draft: string, method?: string, revision?: number } = {
      action: 'draft',
      draft: value,
    }
    if (isOpenPracticeStep(step)) draftOpts.method = method
    if (revision || (step === 'stretch' && page.revision !== undefined)) draftOpts.revision = revision
    void checkLantern(step, '', draftOpts)
      .then(({ lantern }) => {
        if (lastSavedRef.current === sent && lantern.step === step && (lantern.revision ?? 0) === revision) {
          const pending = pendingText(owner, pageKey)
          if (pending?.draft === value && pending.method === method) updatePending(owner)
        }
      })
      .catch(() => { if (lastSavedRef.current === sent) lastSavedRef.current = last })
  }, [busy, owner, step, value, method, revision, page.revision, stretchRows, stretchWidth])

  useEffect(() => {
    if (busy) return
    const flush = () => { if (document.visibilityState === 'hidden') saveDraft() }
    const timer = window.setTimeout(saveDraft, 450)
    window.addEventListener('pagehide', saveDraft)
    document.addEventListener('visibilitychange', flush)
    return () => {
      window.clearTimeout(timer)
      window.removeEventListener('pagehide', saveDraft)
      document.removeEventListener('visibilitychange', flush)
    }
  }, [busy, saveDraft])

  function edit(draft: string, note = method) {
    setValue(draft)
    setMethod(note)
    const entry: { step: LanternPage['step'], revision: number, draft: string, method: string, rows?: number, width?: number } = {
      step,
      revision,
      draft,
      method: note,
    }
    if (step === 'stretch') {
      entry.rows = page.rows
      entry.width = page.width
    }
    updatePending(owner, JSON.stringify(entry))
  }

  function handleDraftBlur(e: FocusEvent<HTMLElement>) {
    if (e.relatedTarget instanceof Node && e.currentTarget.contains(e.relatedTarget)) return
    saveDraft()
  }

  async function requestHint() {
    if (!isOpenPracticeStep(step) || busy) return
    if (draftOwner() !== owner) { setNotice('Your profile changed. Please reopen the lesson.'); return }
    setBusy(true)
    try {
      const hintOpts: { action: 'hint', draft: string, method: string, revision?: number } = {
        action: 'hint',
        draft: value,
        method,
      }
      if (step === 'stretch' && page.revision !== undefined) {
        hintOpts.revision = page.revision
      }
      const result = await checkLantern(step, '', hintOpts)
      updatePending(owner)
      setPage(result.lantern)
      setNotice('')
      lastSavedRef.current = { step, draft: value, method }
    } catch {
      setNotice('We couldn’t load a hint right now. Please try again.')
    } finally { setBusy(false) }
  }

  async function submit(response = value) {
    const trimmed = response.trim()
    if (!trimmed || busy) return
    if (draftOwner() !== owner) { setNotice('Your profile changed. Please reopen the lesson.'); return }
    setBusy(true)
    try {
      let result: Awaited<ReturnType<typeof checkLantern>>
      if (isOpenPracticeStep(step)) {
        const submitOpts: { method: string, revision?: number } = { method }
        if (step === 'stretch' && page.revision !== undefined) {
          submitOpts.revision = page.revision
        }
        result = await checkLantern(step, trimmed, submitOpts)
      } else {
        result = await checkLantern(step, trimmed)
      }
      if (result.invalid_count) {
        if (result.lantern) {
          setPage(result.lantern)
          lastSavedRef.current = {
            step: result.lantern.step,
            draft: result.lantern.draft ?? '',
            method: result.lantern.method ?? '',
          }
        }
        setNotice(result.error || 'Enter one whole number.')
        return
      }
      updatePending(owner)
      setPage(result.lantern)
      if (result.lantern.step === 'amber' && step !== 'amber') {
        setFrame(result.lantern.wall23_done || result.lantern.assisted || result.lantern.draft ? 4 : 0)
      }
      setNotice(noticeFor(step, trimmed, result))
      if (result.lantern.step !== step) {
        const nextDraft = result.lantern.draft ?? ''
        const nextMethod = result.lantern.method ?? ''
        setValue(nextDraft)
        setMethod(nextMethod)
        lastSavedRef.current = { step: result.lantern.step, draft: nextDraft, method: nextMethod }
      } else {
        const nextMethod = result.lantern.method ?? method
        setValue('')
        setMethod(nextMethod)
        lastSavedRef.current = { step, draft: '', method: nextMethod }
      }
    } catch {
      setNotice('We couldn’t save that answer. Please try again or reopen the lesson.')
    } finally { setBusy(false) }
  }
  if (isWall23Step(step)) {
    const focus = step === 'wall23-meaning' || step === 'wall23-amber' ? 2 : 3
    const heading = step === 'wall23' ? 'Count the wall'
      : step === 'wall23-meaning' ? 'What does the 3 count?'
      : step === 'wall23-amber' ? 'Count the amber lights'
      : step === 'wall23-total' ? 'Now find the whole wall'
      : 'The wall is lit'
    const prompt = step === 'wall23'
      ? 'Six rows of lights. Each row has 20 blue circles and 3 amber diamonds. How many lights are on the whole wall?'
      : step === 'wall23-meaning'
        ? 'You entered 123. Look at the 3 amber diamonds at the end of each row. What does the 3 count?'
        : step === 'wall23-amber'
          ? 'Each of the 6 rows has 3 amber diamonds. How many amber lights are in all 6 rows?'
          : step === 'wall23-total'
            ? 'There are 120 blue lights and 18 amber lights. How many lights are on the whole wall?'
            : page.repaired
              ? '6 × 23 = 120 + 18 = 138 lights. You worked through the amber columns in guided practice (unscored).'
              : page.assisted
                ? '6 × 23 = 120 + 18 = 138 lights. You solved this practice wall after a retry (unscored).'
                : '6 × 23 = 138 lights. You solved this practice wall on your own (unscored).'
    const label = step === 'wall23-amber' ? 'Amber lights' : 'Total lights'
    return (
      <section className={styles.card} aria-label="Lantern Observatory">
        <Ridge />
        <div className={styles.body}>
          <div className={styles.kicker}>Lantern Observatory</div>
          <div aria-live="polite">
            <h2>{heading}</h2>
            <Wall width={23} focus={focus} />
            <WallLegend amber={3} />
            {step === 'wall23-total' && <div className={styles.math}>120 blue + 18 amber</div>}
            {step === 'wall23-done' && <div className={styles.math}>6 × 23 = 120 + 18 = 138</div>}
            <p>{prompt}</p>
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          {step === 'wall23-meaning' ? (
            <div className={styles.choices}>
              <button type="button" className={styles.primary} disabled={busy} onClick={() => void submit('columns')}>
                3 columns of amber diamonds
              </button>
              <button type="button" className={styles.primary} disabled={busy} onClick={() => void submit('per_row')}>
                3 amber lights in each row
              </button>
              <button type="button" className={styles.primary} disabled={busy} onClick={() => void submit('whole_wall')}>
                3 amber lights on the whole wall
              </button>
            </div>
          ) : step === 'wall23-done' ? (
            page.assessment_href ? <>
              <Link className={styles.primary} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
              <Link className={styles.replay} href={page.next_href || '/learn'}>{page.next_label || 'Back to Learn'}</Link>
            </> : (
              <Link className={styles.primary} href={page.next_href || '/learn'}>{page.next_label || 'Continue learning'}</Link>
            )
          ) : (
            <form onBlur={handleDraftBlur} onSubmit={e => { e.preventDefault(); void submit() }}>
              <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={label} placeholder={label} value={value} onChange={edit} onSubmit={() => void submit()} disabled={busy} />
              <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
            </form>
          )}
          {step !== 'wall23-done' && page.assessment_href && (
            <Link className={styles.replay} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
          )}
        </div>
      </section>
    )
  }
  if (isOpenPracticeStep(step)) {
    const copy = openPracticeCopy(step, page.rows, page.width)
    return (
      <section className={styles.card} aria-label="Lantern Observatory">
        <Ridge />
        <div className={styles.body}>
          <div className={styles.kicker}>Lantern Observatory</div>
          {step === 'stretch' && (
            <p className={styles.savedNote} style={{ margin: '4px 0 0', fontSize: 13, fontWeight: 600 }}>
              Practice · Unscored
            </p>
          )}
          <div aria-live="polite">
            <h2>Your turn</h2>
            <p>{copy.prompt}</p>
            {page.hint_shown && <p className={styles.hint}>{copy.hint}</p>}
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          <form onBlur={handleDraftBlur} onSubmit={e => { e.preventDefault(); void submit() }}>
            <div className={styles.fieldLabel} aria-hidden="true">{copy.label}</div>
            <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={copy.label} placeholder={copy.label} value={value} onChange={edit} onSubmit={() => void submit()} disabled={busy} />
            <div className={styles.methodField}>
              <label className={styles.fieldLabel} htmlFor="lantern-method">How did you work it out? (optional)</label>
              <input
                id="lantern-method"
                type="text"
                className={styles.methodInput}
                placeholder="Optional — share your method"
                maxLength={280}
                value={method}
                onChange={e => edit(value, e.target.value)}
                disabled={busy}
              />
            </div>
            <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
            {!page.hint_shown && (
              <button type="button" className={styles.secondary} disabled={busy} onClick={() => void requestHint()}>
                Need a hint?
              </button>
            )}
          </form>
          {page.assessment_href && (
            <Link className={styles.replay} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
          )}
        </div>
      </section>
    )
  }
  if (isCompletionStep(step)) {
    const copy = completionCopy(step, page.result)
    return (
      <section className={styles.card} aria-label="Lantern Observatory">
        <Ridge />
        <div className={styles.body}>
          <div className={styles.kicker}>Lantern Observatory</div>
          <div aria-live="polite">
            <h2>{copy.heading}</h2>
            <p>{copy.body}</p>
            {page.method?.trim() && <p className={styles.savedNote}>Your method was saved.</p>}
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          {page.assessment_href ? <>
            <Link className={styles.primary} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
            <Link className={styles.replay} href={page.next_href || '/learn'}>{page.next_label || 'Back to Learn'}</Link>
          </> : (
            <Link className={styles.primary} href={page.next_href || '/learn'}>{page.next_label || 'Continue learning'}</Link>
          )}
        </div>
      </section>
    )
  }
  if (step !== 'amber' && step !== 'total') {
    return (
      <section className={styles.card} aria-label="Lantern Observatory">
        <Ridge />
        <div className={styles.body}>
          <div className={styles.kicker}>Lantern Observatory</div>
          <div aria-live="polite">
            <Warmup page={page} busy={busy} send={submit} value={value} change={edit} onDraftBlur={handleDraftBlur} />
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          {step !== 'quiz' && step !== 'pause' && step !== 'return' && page.assessment_href && (
            <Link className={styles.replay} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
          )}
        </div>
      </section>
    )
  }
  return (
    <section className={styles.card} aria-label="Lantern Observatory">
      <Ridge />
      <div className={styles.body}>
        <div className={styles.kicker}>Lantern Observatory</div>
        <div aria-live="polite">
          <h2>{demo ? 'Light the path' : 'Let’s try 6 rows of 24'}</h2>
          <Wall width={demo ? 23 : 24} focus={frame} />
          {frame > 0 && <WallLegend amber={demo ? 3 : 4} />}
          {demo ? <>
            <div className={styles.math}>{['6 × 23', '6 × 20 = 120', '6 × 3 = 18', '6 × 23 = 120 + 18 = 138'][frame]}</div>
            <p>{example[frame]}</p>
          </> : <>
            <div className={styles.math}>120 blue + {step === 'total' ? '24' : '?'} amber</div>
            <p>{question}</p>
          </>}
          {notice && <p className={styles.notice}>{notice}</p>}
        </div>
        {demo ? <button type="button" className={styles.primary} onClick={() => setFrame(frame + 1)}>{action[frame]}</button>
          : <form onBlur={handleDraftBlur} onSubmit={e => { e.preventDefault(); void submit() }}>
            <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={step === 'amber' ? 'Amber lights' : 'Total lights'} placeholder={step === 'amber' ? 'Amber lights' : 'Total lights'} value={value} onChange={edit} onSubmit={() => void submit()} disabled={busy} />
            <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
          </form>}
        {frame > 0 && <button type="button" className={styles.replay} onClick={() => {setNotice(''); setFrame(0)}}>Replay example</button>}
        {page.assessment_href && (
          <Link className={styles.replay} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
        )}
      </div>
    </section>
  )
}


function Lights({ rows, width }: { rows: number, width: number }) {
  const tens = width === 20
  const label = tens ? `${rows} rows of 2 bundles. Each bundle holds 10 lights.` : `${rows} rows of ${width} lights`
  return (
    <svg className={styles.wall} viewBox={`0 0 244 ${rows * 18 + 6}`} role="img" aria-label={label}>
      {Array.from({ length: rows }, (_, row) => (
        <g key={row} transform={`translate(0 ${row * 18 + 3})`}>
          {tens && [2, 126].map(x => (
            <rect key={x} x={x} y="1" width="116" height="16" rx="6" fill="#283753" stroke="#dcae69" />
          ))}
          {Array.from({ length: width }, (_, i) => (
            <circle key={i} cx={tens ? 10.5 + 11 * i + (i >= 10 ? 14 : 0) : 122 + (i - (width - 1) / 2) * 18}
              cy="9" r={tens ? 3.5 : 5} fill={tens && row === 0 && i < 10 ? '#ffcf74' : '#9de9ff'} />
          ))}
        </g>
      ))}
    </svg>
  )
}

function Warmup({ page, busy, send, value, change, onDraftBlur }: {
  page: LanternPage
  busy: boolean
  send: (response?: string) => Promise<void>
  value: string
  change: (value: string) => void
  onDraftBlur: (e: FocusEvent<HTMLElement>) => void
}) {
  const { step, rows, width } = page
  if (step === 'quiz' || step === 'pause' || step === 'return') {
    const href = page.next_href || (step === 'quiz' ? '/goals?quiz=1' : '/learn')
    const linkLabel = page.next_label || (step === 'quiz' ? 'Resume quiz' : 'Back to Learn')
    return <>
      <h2>{step === 'quiz' ? 'Your quiz is waiting' : step === 'pause' ? 'Let’s take a break' : 'Ready for your next task'}</h2>
      {step === 'pause' && (
        page.reason?.trim()
          ? <p>{page.reason}</p>
          : <p>We’ll leave this wall here. Let’s review equal groups before trying it again.</p>
      )}
      {step === 'return' && page.reason?.trim() && <p className={styles.reason}>{page.reason}</p>}
      {step === 'pause' && page.assessment_href ? <>
        <Link className={styles.primary} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
        <Link className={styles.replay} href={href}>{linkLabel}</Link>
      </> : <>
        <Link className={styles.primary} href={href}>{linkLabel}</Link>
        {step === 'return' && page.assessment_href && page.assessment_href !== href && (
          <Link className={styles.replay} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
        )}
      </>}
    </>
  }
  if (step === 'units') return <>
    <h2>What does the 12 count?</h2>
    <p>Six rows. Each row has 20 lights. You found 12.</p>
    <button type="button" className={styles.primary} disabled={busy} onClick={() => void send('tens')}>Tens of lights</button>
    <button type="button" className={styles.primary} disabled={busy} onClick={() => void send('lights')}>Individual lights</button>
  </>
  const advance = <button type="button" className={styles.primary} disabled={busy} onClick={() => void send('continue')}>Try a fresh question</button>
  if (step === 'bundles' || step === 'explainTen' || step === 'smaller') {
    const n = step === 'smaller' ? 2 : 6
    return <>
      <h2>Count the bundles</h2>
      <Lights rows={n} width={20} />
      <p>{step === 'explainTen' ? 'Count the lights in the top left bundle. Each bundle holds 10 lights. ' : 'Each bundle holds 10 lights. '}Each row has 2 bundles.</p>
      <div className={styles.math}>{n} × 2 = {n * 2} bundles<br />{n * 2} tens = {n * 20} lights</div>
      {advance}
    </>
  }
  if (rows && width && step.startsWith('model-')) return <>
    <h2>Count one row at a time</h2>
    <Lights rows={rows} width={width} />
    <p>There are {rows} equal rows with {width} lights in each row.</p>
    <div className={styles.math}>{rows} × {width} = {rows * width} lights</div>
    {advance}
  </>
  const retry = step.startsWith('retry-')
  const freshSix = step === 'retry-fact6'
  const count = step === 'check4' || step === 'pair4' ? 'Four' : step === 'check3' || step === 'pair3' ? 'Three' : 'Six'
  const prompt = freshSix ? 'Six baskets hold 6 apples each. How many apples are there altogether?' : step === 'check-7x4'
    ? '7 rows each have 4 lights. How many lights altogether?'
    : step === 'check-7x20'
      ? '7 rows each have 20 lights. How many lights altogether?'
      : step === 'check-combine7'
        ? 'You have 140 lights and 28 lights. How many lights altogether?'
        : rows && width
          ? retry ? `${rows * width} lights are arranged in ${rows} equal rows. How many lights are in each row?`
            : `${rows} rows each have ${width} lights. How many lights altogether?`
          : `${count} rows each have ${step.startsWith('pair') ? 2 : 20} lights. How many lights altogether?`
  const label = freshSix ? 'Total apples' : step === 'check-combine7' ? 'Total lights' : retry ? 'Lights per row' : 'Lights'
  return <>
    <h2>{retry || step.startsWith('check') ? 'Your turn' : 'A quick check'}</h2>
    <p>{prompt}</p>
    <form onBlur={onDraftBlur} onSubmit={e => {e.preventDefault(); void send()}}>
      {freshSix && <div className={styles.fieldLabel} aria-hidden="true">{label}</div>}
      <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={label} placeholder={label} value={value} onChange={change} onSubmit={() => void send()} disabled={busy} />
      <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
    </form>
  </>
}
