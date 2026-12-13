'use client'

import { useEffect, useRef, useState } from 'react'
import Link from 'next/link'
import KatexContent from '../../components/KatexContent'
import { MathAnswerInput, type MathFocusHandle } from '@/components/math/MathInput'
import { getErrorStatus, submitQuizAnswer, type LanternCheckState, type QuizProductOptions } from '../../lib/api'
import styles from './LanternCheck.module.css'

function NightSky() {
  return (
    <svg className={styles.ridge} viewBox="0 0 450 88" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
      <defs>
        <linearGradient id="check-dusk" x2="0" y2="1">
          <stop stopColor="#152146" />
          <stop offset=".68" stopColor="#735c93" />
          <stop offset="1" stopColor="#ffb991" />
        </linearGradient>
        <linearGradient id="check-dome">
          <stop stopColor="#607fb5" />
          <stop offset=".7" stopColor="#b7dee7" />
          <stop offset="1" stopColor="#fff4c9" />
        </linearGradient>
      </defs>
      <path fill="url(#check-dusk)" d="M0 0H450V88H0Z" />
      {Array.from({ length: 38 }, (_, i) => (
        <circle key={i} cx={i * 67 % 449} cy={i * i * 19 % 52} r={i % 3 === 0 ? 1 : .55} fill="#fff3d3" />
      ))}
      <path d="M74 12a16 16 0 1 0 15 26A18 18 0 0 1 74 12" fill="#fff4cd" />
      <path d="M0 58 58 46 92 60 162 38 232 68 316 42 396 64 450 48V88H0" fill="#454478" />
      <path d="M0 64 82 82 198 58 250 74 332 54 450 76V88H0" fill="#282e58" />
      <g transform="translate(306 14)">
        <path fill="#18223e" d="M0 36H58V66H0Z" />
        <path fill="url(#check-dome)" d="M0 36a29 29 0 0 1 58 0Z" />
        <path fill="none" stroke="#344a71" strokeWidth="2" d="M16 36Q16 12 29 7M39 36Q39 10 29 7" />
        <path stroke="#111b35" strokeWidth="10" d="M39 22 66 4" />
        <path stroke="#ffcd86" strokeWidth="3.5" d="M61 -2 71 10M-3 37H61" />
        {[8, 23, 38].map(x => <rect key={x} x={x} y="46" width="8" height="10" fill="#ffce84" />)}
      </g>
      <path fill="#111b35" d="M0 70Q104 94 240 80T450 74V88H0Z" />
    </svg>
  )
}

function PromptText({ text }: { text: string }) {
  if (text.includes('\\(') || text.includes('\\[') || text.includes('$')) {
    return <KatexContent>{text}</KatexContent>
  }
  return <>{text}</>
}

function draftCounts(state: LanternCheckState): [string, string] {
  const c = state.draft?.counts
  return [c?.[0] ?? '', c?.[1] ?? '']
}

export function LanternCheckIntro({ loading, onStart }: { loading: boolean; onStart: () => void }) {
  return (
    <section className={styles.card} aria-label="Lantern check">
      <NightSky />
      <div className={styles.body}>
        <div className={styles.meta}>
          <span className={styles.kicker}>Lantern Observatory</span>
          <span className={styles.badge}>Independent check</span>
        </div>
        <h2>Check what you know</h2>
        <ul className={styles.introList}>
          <li>One question at a time, closed book.</li>
          <li>Take your time and answer on your own.</li>
          <li>Your check may be shorter if you have already shown part of this.</li>
          <li>Ask for a clue at any time to switch that question to unscored practice.</li>
        </ul>
        <button type="button" className={styles.primary} disabled={loading} onClick={onStart}>
          Start check
        </button>
        <Link className={styles.quiet} href="/learn">Back to Learn</Link>
      </div>
    </section>
  )
}

export function LanternCheckUnavailable({
  blocked,
  message,
  loading,
  onRetry,
}: {
  blocked: boolean
  message: string
  loading: boolean
  onRetry: () => void
}) {
  return (
    <section className={styles.card} aria-label="Lantern check">
      <NightSky />
      <div className={styles.body}>
        <div className={styles.meta}>
          <span className={styles.kicker}>Lantern Observatory</span>
        </div>
        <h2>{blocked ? 'Not ready for this check yet' : 'Could not open this check'}</h2>
        <p role="alert">{message}</p>
        {blocked ? (
          <Link className={styles.primary} href="/learn">Back to Learn</Link>
        ) : (
          <>
            <button type="button" className={styles.primary} disabled={loading} onClick={onRetry}>
              Try again
            </button>
            <Link className={styles.quiet} href="/learn">Back to Learn</Link>
          </>
        )}
      </div>
    </section>
  )
}

export interface LanternCheckProps {
  sessionId: string
  conceptId: string
  initial: LanternCheckState
  initialDone?: boolean
  onReopen: () => Promise<void>
}

export default function LanternCheck({
  sessionId,
  conceptId,
  initial,
  initialDone = false,
  onReopen,
}: LanternCheckProps) {
  const [state, setState] = useState<LanternCheckState>(initial)
  const [done, setDone] = useState<boolean>(initialDone || initial.phase === 'complete')
  const [answer, setAnswer] = useState<string>(initial.draft?.answer ?? '')
  const [choice, setChoice] = useState<string>(initial.draft?.choice ?? '')
  const [counts, setCounts] = useState<[string, string]>(() => draftCounts(initial))
  const [busy, setBusy] = useState(false)
  const [status, setStatus] = useState('')
  const [error, setError] = useState('')
  const [reopenNeeded, setReopenNeeded] = useState(false)

  const shownAtRef = useRef<number>(Date.now())
  const requestSeqRef = useRef<number>(0)
  const inFlightRef = useRef<boolean>(false)
  const answerFocusRef = useRef<MathFocusHandle | null>(null)
  const firstCountFocusRef = useRef<MathFocusHandle | null>(null)
  const secondCountFocusRef = useRef<MathFocusHandle | null>(null)

  const isSplit = Boolean(state.options && state.options.length > 0)
  const selectedOption = isSplit ? state.options?.find(o => o.id === choice) : undefined

  useEffect(() => {
    if (!done && !isSplit) {
      answerFocusRef.current?.focus()
    }
  }, [done, isSplit, state.item_id, state.phase])

  function applyServerState(next: LanternCheckState, nextDone: boolean, feedback?: string) {
    const itemChanged = next.item_id !== state.item_id
      || next.phase !== state.phase
      || next.prompt !== state.prompt
    setState(next)
    setDone(nextDone || next.phase === 'complete')
    if (itemChanged || nextDone || next.phase === 'complete') {
      setAnswer(next.draft?.answer ?? '')
      setChoice(next.draft?.choice ?? '')
      setCounts(draftCounts(next))
      shownAtRef.current = Date.now()
    }
    setStatus(feedback?.trim() || '')
    setError('')
    setReopenNeeded(false)
  }

  function handleChoiceChange(optionId: string) {
    if (optionId === choice) return
    setChoice(optionId)
    setCounts(['', ''])
    setStatus('')
    setError('')
  }

  const canSubmit = isSplit
    ? Boolean(selectedOption && counts[0].trim() && counts[1].trim())
    : Boolean(answer.trim())

  async function send(clue: boolean) {
    if (inFlightRef.current || busy || done) return
    if (!clue && !canSubmit) return
    const seq = ++requestSeqRef.current
    inFlightRef.current = true
    setBusy(true)
    setError('')
    setReopenNeeded(false)
    try {
      const elapsed = Math.max(0.5, (Date.now() - shownAtRef.current) / 1000)
      const submittedAnswer = isSplit ? '' : (clue ? answer : answer.trim())
      const payload: QuizProductOptions = {
        question: state.prompt ?? '',
        clue,
      }
      if (state.item_id) payload.item_id = state.item_id
      if (isSplit) {
        payload.choice = choice
        payload.counts = [counts[0], counts[1]]
      }
      const res = await submitQuizAnswer(sessionId, conceptId, submittedAnswer, elapsed, false, payload)
      if (seq !== requestSeqRef.current) return
      if (res.invalid_count || res.invalid_split) {
        setError(res.error || (res.invalid_split ? 'Choose an expression and enter one whole number for each part.' : 'Enter one whole number.'))
        return
      }
      if (res.done) {
        const finalState: LanternCheckState = res.lesson ?? {
          ...state,
          phase: 'complete',
        }
        applyServerState(finalState, true, res.feedback)
        return
      }
      if (res.lesson) {
        applyServerState(res.lesson, false, res.feedback)
        return
      }
      setError('Could not read the next step. Please reopen your check.')
      setReopenNeeded(true)
    } catch (e) {
      if (seq !== requestSeqRef.current) return
      if (getErrorStatus(e) === 409) {
        setError('This question is no longer current. Reopen your check to continue.')
        setReopenNeeded(true)
      } else {
        setError('We could not save that response. Your work is still here. Please try again.')
      }
    } finally {
      if (seq === requestSeqRef.current) {
        inFlightRef.current = false
        setBusy(false)
      }
    }
  }

  async function handleReopenClick() {
    if (inFlightRef.current || busy) return
    inFlightRef.current = true
    setBusy(true)
    setError('')
    try {
      await onReopen()
    } finally {
      inFlightRef.current = false
      setBusy(false)
    }
  }

  if (done || state.phase === 'complete') {
    return (
      <section className={styles.card} aria-label="Lantern check">
        <NightSky />
        <div className={styles.body}>
          <div className={styles.meta}>
            <span className={styles.kicker}>Lantern Observatory</span>
            <span className={styles.badge}>Complete</span>
          </div>
          <div aria-live="polite">
            <h2>Check complete</h2>
            {status && <p className={styles.statusNote}>{status}</p>}
            {state.guidance && <p className={styles.guidance}>{state.guidance}</p>}
          </div>
          <Link className={styles.primary} href={state.next_href || '/learn'}>
            {state.next_label || 'Continue learning'}
          </Link>
        </div>
      </section>
    )
  }

  const isPractice = state.phase === 'practice'
  const progressText = isPractice
    ? 'Unscored practice'
    : state.total > 0
      ? `Independent check · ${state.position} of ${state.total}`
      : 'Independent check'
  const countLabel = state.unit ? `Count (${state.unit})` : 'Answer'

  return (
    <section className={styles.card} aria-label="Lantern check">
      <NightSky />
      <div className={styles.body}>
        <div className={styles.meta}>
          <span className={styles.kicker}>Lantern Observatory</span>
          <span className={`${styles.badge} ${isPractice ? styles.practiceBadge : ''}`}>
            {progressText}
          </span>
        </div>
        <div aria-live="polite">
          {status && <p className={styles.statusNote}>{status}</p>}
          {isPractice && (
            <p className={styles.statusNote}>
              This question is now unscored practice.
            </p>
          )}
          {state.prompt && (
            <h2 className={isSplit ? styles.splitPrompt : undefined}>
              <PromptText text={state.prompt} />
            </h2>
          )}
          {isPractice && state.guidance && (
            <p className={styles.guidance}>{state.guidance}</p>
          )}
          {error && <p role="alert" className={styles.notice}>{error}</p>}
        </div>

        <form onSubmit={e => { e.preventDefault(); void send(false) }}>
          {isSplit && state.options ? (
            <>
              <fieldset className={styles.choiceGroup} disabled={busy}>
                <legend className={styles.fieldLabel}>Choose an expression</legend>
                <div className={styles.choiceGrid}>
                  {state.options.map(opt => {
                    const text = `${opt.terms[0]} + ${opt.terms[1]}`
                    const selected = choice === opt.id
                    return (
                      <label
                        key={opt.id}
                        className={`${styles.choiceOption} ${selected ? styles.choiceSelected : ''}`}
                      >
                        <input
                          type="radio"
                          name="lantern-split-choice"
                          value={opt.id}
                          checked={selected}
                          onChange={() => handleChoiceChange(opt.id)}
                          disabled={busy}
                        />
                        <span>{text}</span>
                      </label>
                    )
                  })}
                </div>
              </fieldset>
              {selectedOption && (
                <div className={styles.splitFields}>
                  {selectedOption.terms.map((term, idx) => {
                    const inputId = `lantern-split-count-${idx}`
                    const labelText = state.unit ? `${term} (${state.unit})` : term
                    return (
                      <div key={`${selectedOption.id}-${idx}`} className={styles.fieldBlock}>
                        <label className={styles.fieldLabel} htmlFor={inputId}>{term}</label>
                        <div className={styles.inputRow}>
                          <div className={styles.inputWrap}>
                            <MathAnswerInput
                              id={inputId}
                              nativeNumber
                              showPalette={false}
                              inputMode="numeric"
                              ariaLabel={labelText}
                              placeholder=""
                              value={counts[idx]}
                              onChange={val => {
                                setStatus('')
                                setCounts(prev => idx === 0 ? [val, prev[1]] : [prev[0], val])
                              }}
                              onSubmit={() => {
                                if (idx === 0 && !counts[1].trim()) {
                                  secondCountFocusRef.current?.focus()
                                } else {
                                  void send(false)
                                }
                              }}
                              focusRef={idx === 0 ? firstCountFocusRef : secondCountFocusRef}
                              disabled={busy}
                            />
                          </div>
                          {state.unit && <span className={styles.unitTag}>{state.unit}</span>}
                        </div>
                      </div>
                    )
                  })}
                </div>
              )}
            </>
          ) : (
            <div className={styles.fieldBlock}>
              <label className={styles.fieldLabel} htmlFor="lantern-check-answer">{countLabel}</label>
              <div className={styles.inputRow}>
                <div className={styles.inputWrap}>
                  <MathAnswerInput
                    id="lantern-check-answer"
                    nativeNumber
                    showPalette={false}
                    inputMode="numeric"
                    ariaLabel={countLabel}
                    placeholder=""
                    value={answer}
                    onChange={val => { setStatus(''); setAnswer(val) }}
                    onSubmit={() => void send(false)}
                    focusRef={answerFocusRef}
                    disabled={busy}
                  />
                </div>
                {state.unit && <span className={styles.unitTag}>{state.unit}</span>}
              </div>
            </div>
          )}

          <button type="submit" className={styles.primary} disabled={busy || !canSubmit}>
            Check answer
          </button>

          {!isPractice && (
            <button type="button" className={styles.secondary} disabled={busy} onClick={() => void send(true)}>
              Need a clue? Switch to unscored practice
            </button>
          )}
        </form>

        {reopenNeeded && (
          <button type="button" className={styles.secondary} disabled={busy} onClick={() => void handleReopenClick()}>
            Reopen check
          </button>
        )}

        <Link className={styles.quiet} href={state.next_href || '/learn'}>
          {state.next_label || 'Back to Learn'}
        </Link>
      </div>
    </section>
  )
}
