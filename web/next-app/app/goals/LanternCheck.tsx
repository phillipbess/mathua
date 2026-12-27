'use client'

import { useEffect, useRef, useState } from 'react'
import Link from 'next/link'
import KatexContent from '../../components/KatexContent'
import ReportButton from '../../components/ReportButton'
import { Observatory } from '../../components/nightfall/Observatory'
import { ReadAloudButton, ScratchActions, useScratchUndo } from '../../components/nightfall/LessonTools'
import { recordAccomplishment, recordStudySessionEvent } from '../../lib/nightfallStudyBlock'
import { MathAnswerInput, type MathFocusHandle } from '@/components/math/MathInput'
import {
  getErrorStatus,
  submitQuizAnswer,
  type LanternCheckState,
  type QuizDraft,
  type QuizProductOptions,
} from '../../lib/api'
import {
  MAX_QUIZ_ANSWER_LEN,
  MAX_QUIZ_COUNT_LEN,
  MAX_QUIZ_SCRATCH_LEN,
  clampDraftField,
  formatDraftStatus,
  formatScratchToggleLabel,
  restoreQuizDraft,
  useQuizDraft,
  writeLocalQuizDraft,
} from './useQuizDraft'
import styles from './LanternCheck.module.css'

function NightSky({ lit = false }: { lit?: boolean }) {
  return (
    <div className={styles.scene}>
      <Observatory
        compact={!lit}
        lit={lit}
        className={lit ? styles.ridgeComplete : styles.ridge}
      />
    </div>
  )
}

function PromptText({ text }: { text: string }) {
  if (text.includes('\\(') || text.includes('\\[') || text.includes('$')) {
    return <KatexContent>{text}</KatexContent>
  }
  return <>{text}</>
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

export function LanternCheckExpired({ message }: { message?: string }) {
  return (
    <section className={styles.card} aria-label="Lantern check">
      <NightSky />
      <div className={styles.body}>
        <div className={styles.meta}>
          <span className={styles.kicker}>Lantern Observatory</span>
        </div>
        <h2>This check has already ended</h2>
        <p role="alert">
          {message || 'That check is closed or expired. Head back to Learn to see what is next.'}
        </p>
        <Link className={styles.primary} href="/learn">Back to Learn</Link>
      </div>
    </section>
  )
}

export interface LanternCheckProps {
  sessionId: string
  conceptId: string
  initial: LanternCheckState
  initialDone?: boolean
  initialStatus?: string
  onReopen: () => Promise<void>
  onResumeSession?: (sessionId: string) => Promise<boolean>
  onDone?: (finalState: LanternCheckState, feedback?: string) => void
  onHeld?: () => void
}

// Group products just as in the worked wall, including reversed factors.
// Choice IDs, term order and the saved counts stay exactly as issued.
function displayExpression(terms: [string, string]) {
  return terms.map(term => term.includes('×') ? `(${term})` : term).join(' + ')
}

function buildLessonDraft(
  isSplit: boolean,
  answer: string,
  choice: string,
  counts: [string, string],
  scratch: string,
): QuizDraft {
  if (isSplit) {
    return {
      choice,
      counts: [counts[0], counts[1]],
      scratch,
    }
  }
  return {
    answer,
    scratch,
  }
}

export default function LanternCheck({
  sessionId,
  conceptId,
  initial,
  initialDone = false,
  initialStatus = '',
  onReopen,
  onResumeSession,
  onDone,
  onHeld,
}: LanternCheckProps) {
  const [initialRestored] = useState(() => restoreQuizDraft(sessionId, initial.work_id ?? '', initial.draft))
  const [state, setState] = useState<LanternCheckState>(initial)
  const [done, setDone] = useState<boolean>(initialDone || initial.phase === 'complete')
  const [answer, setAnswer] = useState<string>(initialRestored.draft.answer)
  const [choice, setChoice] = useState<string>(initialRestored.draft.choice)
  const [counts, setCounts] = useState<[string, string]>(initialRestored.draft.counts)
  const [scratch, setScratch] = useState<string>(initialRestored.draft.scratch)
  const [scratchOpen, setScratchOpen] = useState<boolean>(Boolean(initialRestored.draft.scratch))
  const [scratchDirty, setScratchDirty] = useState<boolean>(false)
  const [initialPending, setInitialPending] = useState<boolean>(initialRestored.hasPendingLocal)
  const [busy, setBusy] = useState(false)
  const [status, setStatus] = useState(() => initialStatus.trim())
  const [error, setError] = useState('')
  const [reopenNeeded, setReopenNeeded] = useState(false)
  const [uncertain, setUncertain] = useState(false)
  const [held, setHeld] = useState(false)

  const shownAtRef = useRef<number>(Date.now())
  const requestSeqRef = useRef<number>(0)
  const inFlightRef = useRef<boolean>(false)
  const answerFocusRef = useRef<MathFocusHandle | null>(null)
  const firstCountFocusRef = useRef<MathFocusHandle | null>(null)
  const secondCountFocusRef = useRef<MathFocusHandle | null>(null)

  const isSplit = Boolean(state.options && state.options.length > 0)
  const selectedOption = isSplit ? state.options?.find(o => o.id === choice) : undefined
  const workId = state.work_id ?? ''
  const hasWorkId = Boolean(workId)

  const { saveStatus, queueDraft, cancelPending, resumePending, clearCurrentWork, retiredElsewhere, draftChanged } = useQuizDraft({
    sessionId,
    workId,
    active: !done && !held && state.phase !== 'complete',
    initialPending,
    initialDraft: buildLessonDraft(isSplit, answer, choice, counts, scratch),
  })

  useEffect(() => {
    if (!done && !isSplit) {
      answerFocusRef.current?.focus()
    }
  }, [done, isSplit, state.item_id, state.phase, workId])

  function applyServerState(next: LanternCheckState, nextDone: boolean, feedback?: string) {
    const nextWorkId = next.work_id ?? ''
    const itemChanged = nextWorkId !== workId
      || next.item_id !== state.item_id
      || next.phase !== state.phase
      || next.prompt !== state.prompt
    if (workId && (nextDone || next.phase === 'complete' || nextWorkId !== workId)) {
      clearCurrentWork(sessionId, workId)
    }
    const mergedState: LanternCheckState = next.mixed === undefined && state.mixed !== undefined
      ? { ...next, mixed: state.mixed }
      : next
    setState(mergedState)
    setDone(nextDone || next.phase === 'complete')
    if (itemChanged || nextDone || next.phase === 'complete') {
      const restored = restoreQuizDraft(sessionId, nextWorkId, next.draft)
      setAnswer(restored.draft.answer)
      setChoice(restored.draft.choice)
      setCounts(restored.draft.counts)
      setScratch(restored.draft.scratch)
      setScratchOpen(Boolean(restored.draft.scratch))
      setScratchDirty(false)
      setInitialPending(restored.hasPendingLocal)
      shownAtRef.current = Date.now()
    }
    setStatus(feedback?.trim() || '')
    setError('')
    setReopenNeeded(false)
    setUncertain(false)
    setHeld(false)
  }

  function handleHeld() {
    cancelPending()
    if (workId) {
      clearCurrentWork(sessionId, workId)
    }
    setHeld(true)
    onHeld?.()
    setUncertain(false)
    setReopenNeeded(false)
    setError('')
    setStatus('')
  }

  function editAnswer(raw: string) {
    const nextVal = clampDraftField(raw, MAX_QUIZ_ANSWER_LEN)
    setStatus('')
    setAnswer(nextVal)
    if (hasWorkId) {
      queueDraft(buildLessonDraft(false, nextVal, choice, counts, scratch))
    }
  }

  function handleChoiceChange(optionId: string) {
    if (optionId === choice) return
    const nextCounts: [string, string] = ['', '']
    setChoice(optionId)
    setCounts(nextCounts)
    setStatus('')
    setError('')
    if (hasWorkId) {
      queueDraft(buildLessonDraft(true, '', optionId, nextCounts, scratch))
    }
  }

  function editSplitCount(idx: 0 | 1, raw: string) {
    const clamped = clampDraftField(raw, MAX_QUIZ_COUNT_LEN)
    const nextCounts: [string, string] = idx === 0 ? [clamped, counts[1]] : [counts[0], clamped]
    setStatus('')
    setCounts(nextCounts)
    if (hasWorkId) {
      queueDraft(buildLessonDraft(true, '', choice, nextCounts, scratch))
    }
  }

  function editScratch(raw: string) {
    const clamped = clampDraftField(raw, MAX_QUIZ_SCRATCH_LEN)
    setScratch(clamped)
    setScratchDirty(true)
    if (hasWorkId) {
      queueDraft(buildLessonDraft(isSplit, answer, choice, counts, clamped))
    }
  }

  const scratchUndo = useScratchUndo(scratch, `${sessionId}:${workId || state.item_id || ''}`, editScratch)

  const canSubmit = isSplit
    ? Boolean(selectedOption && counts[0].trim() && counts[1].trim())
    : Boolean(answer.trim())
  const actionsLocked = busy || uncertain

  async function send(clue: boolean) {
    if (inFlightRef.current || busy || done || held || uncertain) return
    if (!clue && !canSubmit) return
    cancelPending()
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
      if (workId) payload.work_id = workId
      if (state.item_id) payload.item_id = state.item_id
      if (isSplit) {
        payload.choice = choice
        payload.counts = [counts[0], counts[1]]
      }
      if (clue && hasWorkId && (scratch !== '' || scratchDirty)) {
        payload.scratch = scratch
      }
      const res = await submitQuizAnswer(sessionId, conceptId, submittedAnswer, elapsed, false, payload)
      if (seq !== requestSeqRef.current) return
      if (res.invalid_count || res.invalid_split) {
        setError(res.error || (res.invalid_split ? 'Choose an expression and enter one whole number for each part.' : 'Enter one whole number.'))
        resumePending()
        return
      }
      if (res.done) {
        recordStudySessionEvent('quiz_done', '')
        recordAccomplishment('quiz_done', '')
        const finalState: LanternCheckState = res.lesson ?? {
          ...state,
          phase: 'complete',
        }
        applyServerState(finalState, true, res.feedback)
        onDone?.(finalState, res.feedback)
        return
      }
      if (res.lesson) {
        applyServerState(res.lesson, false, res.feedback)
        return
      }
      setError('Could not read the next step. Please check your saved progress.')
      if (hasWorkId) setUncertain(true)
      setReopenNeeded(true)
    } catch (e) {
      if (seq !== requestSeqRef.current) return
      const code = getErrorStatus(e)
      if (hasWorkId) {
        writeLocalQuizDraft(sessionId, workId, buildLessonDraft(isSplit, answer, choice, counts, scratch))
        setUncertain(true)
        if (code === 409) {
          setError('This question is no longer current. Check your saved progress to continue.')
        } else {
          setError('Your answer could not be confirmed yet and is still pending. Check your saved progress before trying again.')
        }
        setReopenNeeded(true)
      } else if (code === 409) {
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
    cancelPending()
    inFlightRef.current = true
    setBusy(true)
    setError('')
    try {
      if (hasWorkId && onResumeSession) {
        const ok = await onResumeSession(sessionId)
        if (!ok) {
          setUncertain(true)
          setReopenNeeded(true)
          setError('Could not check your saved progress yet. Your work is still here. Try again when connected.')
        }
      } else {
        await onReopen()
      }
    } finally {
      inFlightRef.current = false
      setBusy(false)
    }
  }

  if (retiredElsewhere) return (
    <section className={styles.card} aria-label="Lantern check">
      <div className={styles.body}>
        <p role="status">{draftChanged ? 'Your draft changed in another tab.' : 'This check moved on in another tab.'}</p>
        {error && <p role="alert">{error}</p>}
        <button type="button" className={styles.primary} disabled={busy} onClick={() => draftChanged ? window.location.reload() : void handleReopenClick()}>
          Check saved progress
        </button>
        <Link className={styles.quiet} href="/learn">Back to Learn</Link>
      </div>
    </section>
  )

  const kickerText = state.mixed ? 'Mixed check' : 'Lantern Observatory'

  if (held) {
    return (
      <section className={styles.card} aria-label="Lantern check">
        <NightSky />
        <div className={styles.body}>
          <div className={styles.meta}>
            <span className={styles.kicker}>{kickerText}</span>
            <span className={styles.badge}>Reported</span>
          </div>
          <div aria-live="polite">
            <p role="status" className={styles.guidance}>
              Question reported. This question was not scored.
            </p>
          </div>
          <Link className={styles.primary} href="/learn">
            Back to Learn
          </Link>
        </div>
      </section>
    )
  }

  if (done || state.phase === 'complete') {
    return (
      <section className={styles.card} aria-label="Lantern check">
        <NightSky lit />
        <div className={styles.body}>
          <div className={styles.meta}>
            <span className={styles.kicker}>{kickerText}</span>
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
  const example = isPractice ? state.example : undefined
  const spokenExample = example
    ? ['Smaller example', example.title, example.split, example.tens, example.ones, example.total].join('. ') + '.'
    : ''
  const choices = isSplit && state.options
    ? state.options.map((option, i) => `Choice ${i + 1}. ${displayExpression(option.terms)}.`).join(' ')
    : ''
  const splitInstructions = 'Choose an expression. Enter one whole number for each part.'
  const spokenPrompt = [
    state.prompt, spokenExample, isPractice && state.guidance, isSplit && splitInstructions, choices,
  ].filter(Boolean).join(' ')
  const progressText = isPractice
    ? 'Unscored practice'
    : state.total > 0
      ? `Independent check · ${state.position} of ${state.total}`
      : 'Independent check'
  const countLabel = state.unit ? `Count (${state.unit})` : 'Answer'
  const statusText = formatDraftStatus(saveStatus)

  return (
    <section className={styles.card} aria-label="Lantern check">
      <NightSky />
      <div className={styles.body}>
        <div className={styles.meta}>
          <span className={styles.kicker}>{kickerText}</span>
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
          {state.prompt && (
            <div className={styles.toolsRow}>
              <ReadAloudButton text={spokenPrompt || state.prompt} unit={state.unit} />
            </div>
          )}
          {example && (
            <div className={styles.example} role="group" aria-label="Smaller example">
              <div className={styles.exampleTitle}>Smaller example</div>
              <strong>{example.title}</strong>
              <div>{example.split}</div>
              <div className={styles.partials}>
                <span>{example.tens}</span>
                <span>{example.ones}</span>
              </div>
              <strong>{example.total}</strong>
            </div>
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
                <legend className={styles.fieldLabel}>{splitInstructions}</legend>
                <div className={styles.choiceGrid}>
                  {state.options.map(opt => {
                    const text = displayExpression(opt.terms)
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
                    const partIdx: 0 | 1 = idx === 0 ? 0 : 1
                    return (
                      <div key={`${selectedOption.id}-${idx}`} className={styles.fieldBlock}>
                        <label className={styles.fieldLabel} htmlFor={inputId}>{labelText}</label>
                        <div className={styles.inputRow}>
                          <div className={styles.inputWrap}>
                            <MathAnswerInput
                              id={inputId}
                              nativeNumber
                              showPalette={false}
                              inputMode="numeric"
                              ariaLabel={labelText}
                              placeholder=""
                              value={counts[partIdx]}
                              onChange={val => editSplitCount(partIdx, val)}
                              onSubmit={() => {
                                if (partIdx === 0 && !counts[1].trim()) {
                                  secondCountFocusRef.current?.focus()
                                } else {
                                  void send(false)
                                }
                              }}
                              focusRef={partIdx === 0 ? firstCountFocusRef : secondCountFocusRef}
                              disabled={busy}
                            />
                          </div>
                        </div>
                      </div>
                    )
                  })}
                </div>
              )}
            </>
          ) : (
            <div className={styles.fieldBlock}>
              <label className={styles.fieldLabel} htmlFor="lantern-check-answer"><span>{countLabel}</span> · <span>One whole number</span></label>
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
                    onChange={editAnswer}
                    onSubmit={() => void send(false)}
                    focusRef={answerFocusRef}
                    disabled={busy}
                  />
                </div>
                {state.unit && <span className={styles.unitTag}>{state.unit}</span>}
              </div>
            </div>
          )}

          <button type="submit" className={styles.primary} disabled={actionsLocked || !canSubmit}>
            Check answer
          </button>

          {hasWorkId && (
            <>
              <div className={styles.utilityRow}>
                <button
                  type="button"
                  className={styles.scratchToggle}
                  aria-expanded={scratchOpen}
                  aria-controls="lantern-check-scratch"
                  onClick={() => setScratchOpen(open => !open)}
                >
                  {formatScratchToggleLabel(scratchOpen, scratch, saveStatus, initialPending)}
                </button>
                <span role="status" aria-live="polite" className={styles.saveStatus}>
                  {statusText}
                </span>
              </div>
              {scratchOpen && (
                <div className={styles.scratchBox}>
                  <label className={styles.fieldLabel} htmlFor="lantern-check-scratch">
                    Scratch work (optional, not graded)
                  </label>
                  <textarea
                    id="lantern-check-scratch"
                    className={styles.scratchInput}
                    maxLength={MAX_QUIZ_SCRATCH_LEN}
                    rows={3}
                    value={scratch}
                    onChange={e => scratchUndo.recordChange(e.target.value)}
                    disabled={busy}
                  />
                  <ScratchActions
                    hasText={Boolean(scratch)}
                    canUndo={scratchUndo.canUndo}
                    disabled={busy}
                    onClear={scratchUndo.clear}
                    onUndo={scratchUndo.undo}
                  />
                </div>
              )}
            </>
          )}

          {!isPractice && (
            <button type="button" className={styles.secondary} disabled={actionsLocked} onClick={() => void send(true)}>
              Need a clue? Switch to unscored practice
            </button>
          )}
        </form>

        {!isPractice && (
          <div className="mt-2 flex justify-end">
            <ReportButton
              key={`lantern-${sessionId}-${state.item_id || state.prompt || state.position}`}
              conceptId={conceptId}
              kind="question"
              question={state.prompt}
              source="quiz"
              sessionId={sessionId}
              attemptId={state.item_id}
              answerGiven={isSplit ? (selectedOption ? `${displayExpression(selectedOption.terms)}: ${counts[0]}, ${counts[1]}` : '') : answer}
              answerHint={isSplit ? 'Choose an expression and enter one whole number for each part.' : 'Enter one whole number.'}
              answerInputMode="numeric"
              onHeld={handleHeld}
            />
          </div>
        )}

        {reopenNeeded && (
          <button type="button" className={styles.secondary} disabled={busy} onClick={() => void handleReopenClick()}>
            {hasWorkId && onResumeSession ? 'Check saved progress' : 'Reopen check'}
          </button>
        )}

        <Link className={styles.quiet} href={state.next_href || '/learn'}>
          {state.next_label || 'Back to Learn'}
        </Link>
      </div>
    </section>
  )
}
