'use client'

import { useState, useEffect, useRef } from 'react'
import { useResumeFromHome } from '../../components/nightfall/useResumeFromHome'
import Link from 'next/link'
import { toast } from 'sonner'
import KatexContent from '../../components/KatexContent'
import Loading from '../../components/Loading'
import SectionHeader from '../../components/SectionHeader'
import BriefingCard, { REVIEW_BRIEFING } from '../../components/BriefingCard'
import ReportButton from '../../components/ReportButton'
import { getErrorStatus, startReviewSession, submitReviewAnswer } from '../../lib/api'
import { assessmentDraft } from '../../lib/assessmentDraft'
import { formatForGradingType, formatForQuestion, incompleteAnswerGuidance, type AnswerFormat } from '../../lib/answerFormat'
import ChoiceOptions from '../../components/ChoiceOptions'
import Slice2PracticeVisual, { isSlice2InteractiveSubmission } from '../../components/grade4/Slice2PracticeVisual'
import { parseChoices, stemWithoutChoices, substantiveGraderFeedback } from '../../lib/choices'
import SubmitErrorBlock, { toSubmitError, type SubmitError } from '../../components/SubmitErrorBlock'
import XPAdjustmentNote from '../../components/XPAdjustmentNote'
import XPTaskSummary from '../../components/XPTaskSummary'
import { MathAnswerInput, type MathFocusHandle } from '@/components/math/MathInput'
import { focusClearOfTabs } from '../../lib/focusClearOfTabs'
import { ReadAloudButton } from '../../components/nightfall/LessonTools'
import { Observatory } from '../../components/nightfall/Observatory'
import { Scratch } from '../../components/nightfall/Scratch'
import StudyBlockEndingCard, { StudyBlockPauseBanner } from '../../components/nightfall/StudyBlockEndingCard'
import { playCorrectAnswerSound } from '../../lib/nightfallSound'
import { recordAccomplishment, recordStudySessionEvent, useStudyBlockTimer } from '../../lib/nightfallStudyBlock'
import checkStyles from '../../components/nightfall/Check.module.css'

type Phase = 'loading' | 'intro' | 'run' | 'done'

type ReviewOutcomeRecord = { conceptId: string; conceptName: string; correct: boolean }

function groupReviewOutcomes(outcomes: ReviewOutcomeRecord[]) {
  const outcomeMap = new Map<string, { name: string; missed: boolean }>()
  for (const item of outcomes) {
    const key = item.conceptId || item.conceptName
    const prev = outcomeMap.get(key)
    if (!prev) {
      outcomeMap.set(key, { name: item.conceptName, missed: !item.correct })
    } else if (!item.correct) {
      prev.missed = true
    }
  }
  const stayedSharp: string[] = []
  const needsLook: string[] = []
  for (const entry of outcomeMap.values()) {
    if (entry.missed) {
      needsLook.push(entry.name)
    } else {
      stayedSharp.push(entry.name)
    }
  }
  return { stayedSharp, needsLook }
}

// Due-review runner: each run pulls only concepts whose memory is fading
// (POST /api/reviews/session → /api/reviews/answer). Self-contained so the
// review page only mounts it.
export default function ReviewHost({ resume = false }: { resume?: boolean } = {}) {
  const isFamilyBuild = process.env.MATHUA_GRADE4 === '1'
  const [phase, setPhase] = useState<Phase>(isFamilyBuild && resume ? 'loading' : 'intro')
  const [loading, setLoading] = useState(false)

  const reviewSessionId = useRef('')
  const draft = useRef<ReturnType<typeof assessmentDraft>>(null)
  const reviewInputRef = useRef<MathFocusHandle | null>(null)
  const reviewShownAt = useRef<number | null>(null)
  const reviewConceptId = useRef('')
  const reviewGradingType = useRef('')
  const reviewAttemptId = useRef('')
  const autoAdvanceTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const [reviewQuestion, setReviewQuestion] = useState('')
  const [reviewConceptName, setReviewConceptName] = useState('')
  const [reviewConcept, setReviewConcept] = useState('')
  const [familyCheck, setFamilyCheck] = useState(false)
  const [reviewNote, setReviewNote] = useState('')
  const [validationError, setValidationError] = useState('')
  const [held, setHeld] = useState(false)
  const [reviewCount, setReviewCount] = useState(0)
  const [reviewAnswerInput, setReviewAnswerInput] = useState('')
  const [reviewLastResult, setReviewLastResult] = useState<{ correct: boolean; feedback: string; explanation?: string; diagnosis?: string; justConfirmed?: boolean; xp?: number; xpAdjustment?: number; xpNote?: string; xpSource?: string } | null>(null)
  const [reviewBlockEnding, setReviewBlockEnding] = useState<{ open: boolean; highlight: string | null }>({ open: false, highlight: null })
  const [reviewAccuracy, setReviewAccuracy] = useState({ correct: 0, total: 0 })
  const [reviewOutcomes, setReviewOutcomes] = useState<ReviewOutcomeRecord[]>([])
  const reviewOutcomesRef = useRef<ReviewOutcomeRecord[]>([])
  const [reviewXp, setReviewXp] = useState(0)
  const [reviewAnswerXp, setReviewAnswerXp] = useState(0)
  const [reviewAdjustment, setReviewAdjustment] = useState(0)
  const [reviewAdjustmentNote, setReviewAdjustmentNote] = useState('')
  const [reviewAdjustmentSource, setReviewAdjustmentSource] = useState('')
  const [submitError, setSubmitError] = useState<SubmitError | null>(null)
  const [finished, setFinished] = useState(false)
  const [empty, setEmpty] = useState(false)
  const [answerFormat, setAnswerFormat] = useState<AnswerFormat>(() => formatForGradingType())
  // Next question staged from the submit response, revealed by goNext(),
  // never fetched. Cleared on advance, so double-press is a no-op.
  const pendingReviewNext = useRef<{
    question: string
    conceptId: string
    conceptName: string
    attemptId: string
    gradingType: string
    answerHint?: string
    answerInputMode?: string
    familyCheck: boolean
  } | null>(null)

  function clearAutoAdvance() {
    if (autoAdvanceTimer.current) {
      clearTimeout(autoAdvanceTimer.current)
      autoAdvanceTimer.current = null
    }
  }

  useEffect(() => () => {
    clearAutoAdvance()
  }, [])

  useResumeFromHome(isFamilyBuild && resume, () => startReview(true))

  const reviewFamilyActive = familyCheck || isFamilyBuild
  const studyTimer = useStudyBlockTimer({
    active: reviewFamilyActive && phase === 'run' && !held,
  })

  async function startReview(resumeOnly = false) {
    clearAutoAdvance()
    setPhase('loading')
    setLoading(true)
    setFamilyCheck(false)
    setReviewNote('')
    setValidationError('')
    setHeld(false)
    setReviewBlockEnding({ open: false, highlight: null })
    try {
      const res = resumeOnly ? await startReviewSession(true) : await startReviewSession()
      if (!res.question) {
        const emptyNote = typeof res.review_note === 'string' ? res.review_note.trim() : ''
        setReviewNote(emptyNote)
        setEmpty(true)
        setPhase('done')
        return
      }
      reviewSessionId.current = res.session_id
      setReviewQuestion(res.question.question)
      reviewConceptId.current = res.question.concept_id
      setReviewConceptName(res.question.concept_name)
      setReviewConcept(res.question.concept_id)
      setFamilyCheck(Boolean(res.question.family_check))
      reviewAttemptId.current = res.question.attempt_id ?? ''
      reviewShownAt.current = Date.now()
      setAnswerFormat(formatForQuestion(res.question))
      reviewGradingType.current = res.question.grading_type ?? ''
      const restoredOutcomes = Array.isArray(res.review_outcomes)
        ? res.review_outcomes
            .filter(item => item && typeof item.correct === 'boolean')
            .map(item => ({
              conceptId: item.concept_id,
              conceptName: item.concept_name || item.concept_id,
              correct: item.correct,
            }))
        : []
      setReviewCount(restoredOutcomes.length + 1)
      setReviewAccuracy({
        correct: restoredOutcomes.filter(item => item.correct).length,
        total: restoredOutcomes.length,
      })
      reviewOutcomesRef.current = restoredOutcomes
      setReviewOutcomes(restoredOutcomes)
      setReviewXp(0)
      setReviewAnswerXp(0)
      setReviewAdjustment(0)
      setReviewAdjustmentNote('')
      setReviewAdjustmentSource('')
      setReviewLastResult(null)
      draft.current = isFamilyBuild
        ? assessmentDraft('review', res.session_id, reviewAttemptId.current, res.question.question) : null
      setReviewAnswerInput(draft.current?.read() ?? '')
      setEmpty(false)
      pendingReviewNext.current = null
      setSubmitError(null)
      setFinished(false)
      setPhase('run')
    } catch {
      toast.error('Review failed to start, try again.')
      setPhase('intro')
    } finally {
      setLoading(false)
    }
  }

  // The review starts from the intro screen, not on mount, timing and
  // question reveal begin at Start, so the briefing costs nothing.
  useEffect(() => {
    if (phase === 'run' && !reviewLastResult && reviewQuestion) reviewInputRef.current?.focus()
  }, [phase, reviewLastResult, reviewQuestion])

  function handleAnswerChange(val: string) {
    draft.current?.write(val)
    setReviewAnswerInput(val)
    if (validationError) setValidationError('')
  }

  async function submitReviewFn() {
    const answer = reviewAnswerInput.trim()
    if (held || !answer) return
    if (familyCheck && !/^\d+$/.test(answer)) {
      setValidationError('Enter one whole number.')
      return
    }
    const incomplete = incompleteAnswerGuidance(reviewConceptId.current, reviewQuestion, answer, reviewFamilyActive)
    if (incomplete) {
      setValidationError(incomplete)
      return
    }
    setValidationError('')
    setLoading(true)
    setSubmitError(null)
    try {
      const elapsed = Math.max(0.5, (Date.now() - (reviewShownAt.current ?? Date.now())) / 1000)
      const data = await submitReviewAnswer(reviewSessionId.current, answer, elapsed, reviewAttemptId.current)
      // Grader unavailable or missing verdict: never treat as wrong; ask the learner to retry.
      if (!data.result || data.result.ungraded || typeof data.result.correct !== 'boolean') {
        setReviewNote('')
        setSubmitError({ message: 'Grading is temporarily unavailable, please try again.' })
        setLoading(false)
        return
      }
      draft.current?.write('')
      const correct = data.result.correct
      if (reviewFamilyActive) {
        studyTimer.markActivity()
        if (correct) {
          playCorrectAnswerSound()
          recordStudySessionEvent('review_pass', reviewConceptName || reviewConceptId.current)
        }
      }
      const feedback = data.result.feedback || (correct ? 'Correct!' : 'Not quite.')
      const xp = data.result.xp ?? 0
      const xpAdjustment = data.result.xp_adjustment ?? 0
      const nextNote = typeof data.review_note === 'string' ? data.review_note.trim() : ''
      const authoritative = Array.isArray(data.review_outcomes)
        ? data.review_outcomes
            .filter(item => item && typeof item.correct === 'boolean')
            .map(item => ({
              conceptId: item.concept_id,
              conceptName: item.concept_name || item.concept_id,
              correct: item.correct,
            }))
        : []
      let finalOutcomes: ReviewOutcomeRecord[]
      if (authoritative.length > 0) {
        finalOutcomes = authoritative
        reviewOutcomesRef.current = authoritative
        setReviewOutcomes(authoritative)
        setReviewAccuracy({
          correct: authoritative.filter(item => item.correct).length,
          total: authoritative.length,
        })
      } else {
        finalOutcomes = [...reviewOutcomesRef.current, { conceptId: reviewConceptId.current, conceptName: reviewConceptName || reviewConceptId.current, correct }]
        reviewOutcomesRef.current = finalOutcomes
        setReviewAccuracy(prev => ({ correct: prev.correct + (correct ? 1 : 0), total: prev.total + 1 }))
        setReviewOutcomes(finalOutcomes)
      }
      setReviewXp(prev => prev + xp + xpAdjustment)
      setReviewAnswerXp(prev => prev + xp)
      setReviewAdjustment(prev => prev + xpAdjustment)
      if (data.result?.xp_note) setReviewAdjustmentNote(data.result.xp_note)
      if (data.result?.xp_source) setReviewAdjustmentSource(data.result.xp_source)
      setReviewNote(nextNote)
      setReviewLastResult({ correct, feedback, explanation: data.result?.explanation, diagnosis: data.result?.diagnosis, justConfirmed: reviewFamilyActive && correct, xp, xpAdjustment, xpNote: data.result?.xp_note, xpSource: data.result?.xp_source })
      if (data.done) {
        if (reviewFamilyActive) {
          const { needsLook } = groupReviewOutcomes(finalOutcomes)
          recordAccomplishment('review_done', reviewConceptName || '', undefined, undefined, needsLook)
        }
        setFinished(true)
        clearAutoAdvance()
        // A learner must be able to finish reading or listening to the
        // correction. The native answer has already been recorded.
        if (familyCheck || isFamilyBuild) {
          setLoading(false)
          return
        }
        autoAdvanceTimer.current = setTimeout(() => {
          autoAdvanceTimer.current = null
          setPhase('done')
          setLoading(false)
        }, 800)
        return
      }
      // Manual advance: stage the prefetched next question, reveal on Next.
      if (data.next_question) {
        pendingReviewNext.current = {
          question: data.next_question.question,
          conceptId: data.next_question.concept_id,
          conceptName: data.next_question.concept_name,
          attemptId: data.next_question.attempt_id ?? '',
          gradingType: data.next_question.grading_type ?? '',
          answerHint: data.next_question.answer_hint,
          answerInputMode: data.next_question.answer_input_mode,
          familyCheck: Boolean(data.next_question.family_check),
        }
      }
      setLoading(false)
    } catch (e) {
      setReviewNote('')
      // A 409 means the server no longer has this run. A retry cannot help:
      // the answer was not recorded, and the only way forward is a fresh run.
      if (getErrorStatus(e) === 409) {
        setSubmitError({
          headline: 'This review session is no longer active.',
          message: 'The server did not record this answer. Restart the review to continue.',
          status: 409,
        })
        setLoading(false)
        return
      }
      setSubmitError(toSubmitError(e, 'Failed to submit review answer.'))
      setLoading(false)
    }
  }

  function applyReviewQuestion(
    question: string,
    cid: string,
    name: string,
    attemptId: string,
    gradingType: string,
    nextFamilyCheck: boolean,
    answerHint?: string,
    answerInputMode?: string,
  ) {
    setReviewQuestion(question)
    reviewConceptId.current = cid
    reviewShownAt.current = Date.now()
    setReviewConceptName(name)
    setReviewConcept(cid)
    setFamilyCheck(nextFamilyCheck)
    setReviewNote('')
    setValidationError('')
    setHeld(false)
    reviewAttemptId.current = attemptId
    setAnswerFormat(formatForQuestion({ grading_type: gradingType, answer_hint: answerHint, answer_input_mode: answerInputMode }))
    reviewGradingType.current = gradingType
    setReviewCount(prev => prev + 1)
    setReviewLastResult(null)
    draft.current = isFamilyBuild ? assessmentDraft('review', reviewSessionId.current, attemptId, question) : null
    setReviewAnswerInput(draft.current?.read() ?? '')
    setSubmitError(null)
  }

  function restartReview() {
    clearAutoAdvance()
    setReviewNote('')
    setValidationError('')
    setFamilyCheck(false)
    setHeld(false)
    setSubmitError(null)
    setFinished(false)
    setEmpty(false)
    reviewOutcomesRef.current = []
    setReviewOutcomes([])
    setReviewBlockEnding({ open: false, highlight: null })
    void startReview()
  }

  function goNext() {
    const staged = pendingReviewNext.current
    if (!staged) return
    pendingReviewNext.current = null
    applyReviewQuestion(
      staged.question,
      staged.conceptId,
      staged.conceptName,
      staged.attemptId,
      staged.gradingType,
      staged.familyCheck,
      staged.answerHint,
      staged.answerInputMode,
    )
  }

  const familyActive = familyCheck || isFamilyBuild

  if (phase === 'intro') {
    if (isFamilyBuild) {
      return (
        <section className={checkStyles.card} aria-label="Independent review">
          <div className={checkStyles.scene}>
            <Observatory compact className={checkStyles.ridge} />
          </div>
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Lantern Observatory</div>
            <h2 className={checkStyles.title}>Independent check</h2>
            <p className={checkStyles.copy}>
              Try a question from memory. Take your time.
            </p>
            <button
              type="button"
              onClick={() => { void startReview() }}
              disabled={loading}
              className={checkStyles.primaryButton}
            >
              Start review
            </button>
          </div>
        </section>
      )
    }
    return (
      <>
        <SectionHeader label="Review" title="Due for review" />
        <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
          <BriefingCard eyebrow="Before you start" items={REVIEW_BRIEFING} />
          <div className="mt-6 text-center">
            <button
              type="button"
              onClick={() => { void startReview() }}
              disabled={loading}
              className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 font-medium text-sm disabled:opacity-50"
            >
              Start review →
            </button>
          </div>
        </div>
      </>
    )
  }

  if (phase === 'loading') {
    return (
      <div className="py-20 text-center">
        <Loading label="LOADING REVIEW" />
      </div>
    )
  }

  if (phase === 'done') {
    if (empty && (reviewNote || isFamilyBuild)) {
      return (
        <section className={checkStyles.card} aria-label="Review status">
          <div className={checkStyles.scene}>
            <Observatory compact className={checkStyles.ridge} />
          </div>
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Review</div>
            <h2 className={checkStyles.title}>{reviewNote ? 'A good place to pause' : 'All caught up'}</h2>
            <p className={checkStyles.copy}>
              {reviewNote || 'Nothing is due for review right now. Head back to Learn to see your next step.'}
            </p>
            <Link href="/learn" className={checkStyles.primaryButton}>Back to Learn</Link>
          </div>
        </section>
      )
    }
    if (!empty && familyActive) {
      const { stayedSharp, needsLook } = groupReviewOutcomes(reviewOutcomes)
      if (reviewBlockEnding.open) {
        return (
          <StudyBlockEndingCard
            highlight={reviewBlockEnding.highlight}
            needsLook={needsLook}
            onDone={() => studyTimer.markDoneToday()}
            onKeepGoing={() => {
              studyTimer.dismissForToday()
              setReviewBlockEnding({ open: false, highlight: null })
            }}
          />
        )
      }
      return (
        <section className={checkStyles.card} aria-label="Review complete">
          <div className={checkStyles.scene}>
            <Observatory compact={false} lit className={checkStyles.ridgeComplete} />
          </div>
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Review complete</div>
            <h2 className={checkStyles.title}>Check complete</h2>
            {reviewNote ? <p className={checkStyles.noteText}>{reviewNote}</p> : null}
            {(stayedSharp.length > 0 || needsLook.length > 0) && (
              <div className="mt-4 rounded-xl border border-[#d6c9ae] bg-[#f8f3e6] p-3.5 text-left text-[#1d2d44]" data-testid="review-outcome-summary">
                {stayedSharp.length > 0 && (
                  <div className={needsLook.length > 0 ? 'mb-3' : undefined}>
                    <div className="text-xs font-semibold uppercase tracking-wide text-[#1f6f54]">Stayed sharp</div>
                    <ul className="mt-1 space-y-1 text-sm">
                      {stayedSharp.map(name => (
                        <li key={`sharp-${name}`}>• {name}</li>
                      ))}
                    </ul>
                  </div>
                )}
                {needsLook.length > 0 && (
                  <div>
                    <div className="text-xs font-semibold uppercase tracking-wide text-[#9a3412]">Needs another look</div>
                    <ul className="mt-1 space-y-1 text-sm">
                      {needsLook.map(name => (
                        <li key={`look-${name}`}>• {name}</li>
                      ))}
                    </ul>
                  </div>
                )}
                <p className="mt-2.5 text-xs text-[#4b5b6b]">
                  Results from this review session. Learn picks your highest-priority next task, which may be a different skill.
                </p>
              </div>
            )}
            <div className="mt-4">
              <Link href="/learn" className={checkStyles.primaryButton}>Continue learning</Link>
            </div>
          </div>
        </section>
      )
    }
    return (
      <div className="max-w-2xl mx-auto text-center">
        {empty ? (
          reviewNote ? (
            <>
              <SectionHeader label="Review" title="A good place to pause" />
              <p className="text-sm text-mathua-primary mt-4 whitespace-pre-wrap break-words">{reviewNote}</p>
              <div className="mt-6 flex justify-center">
                <Link href="/learn" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Learn</Link>
              </div>
            </>
          ) : (
            <>
              <SectionHeader label="Review" title="All caught up" />
              <p className="font-mono text-sm text-mathua-secondary mt-4">Nothing is due for review right now. New reviews appear here as memories fade.</p>
              <div className="mt-6 flex gap-3 justify-center">
                {/* A review run is a Learn sub-mode that has finished. Sending
                    the learner into the reference library at that point is the
                    exact confusion this app is trying to avoid, so both exits go
                    back to doing. */}
                <Link href="/learn" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center">Answer more questions →</Link>
                <Link href="/profile" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Profile →</Link>
              </div>
            </>
          )
        ) : (
          <>
            <SectionHeader
              label="Review complete"
              title={familyCheck ? 'Check complete' : `${reviewAccuracy.correct}/${reviewAccuracy.total} correct`}
            />
            {reviewNote ? (
              <p className="text-sm text-mathua-primary mt-4 whitespace-pre-wrap break-words">{reviewNote}</p>
            ) : null}
            {!familyCheck ? (
              <>
                <p className="font-mono text-sm text-mathua-secondary mt-4">Reviews record progress like practice{reviewXp !== 0 ? ` · ${reviewXp > 0 ? '+' : ''}${reviewXp} XP this run` : ''}.</p>
                <XPTaskSummary
                  answerXP={reviewAnswerXp}
                  adjustment={reviewAdjustment}
                  note={reviewAdjustmentNote}
                  source={reviewAdjustmentSource}
                  className="mt-4 text-left"
                />
              </>
            ) : null}
            {familyCheck ? (
              <div className="mt-6 flex justify-center">
                <Link
                  href="/learn"
                  className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center"
                >
                  Continue learning
                </Link>
              </div>
            ) : (
              <>
                <div className="mt-6 flex gap-3 justify-center">
                  <button type="button" onClick={restartReview} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm">Review again →</button>
                  <Link href="/profile" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Profile →</Link>
                </div>
                <div className="mt-3 text-center">
                  <Link href="/history" className="font-mono text-xs text-mathua-muted hover:text-mathua-primary">Every question you&apos;ve answered →</Link>
                </div>
              </>
            )}
          </>
        )}
      </div>
    )
  }

  if (held) {
    if (familyActive) {
      return (
        <section className={checkStyles.card} aria-label="Question reported">
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Review question {reviewCount}</div>
            <h2 className={checkStyles.title}>Independent check</h2>
            <p role="status" className={checkStyles.copy}>
              Question reported. This question was not scored.
            </p>
            <Link href="/learn" className={checkStyles.primaryButton}>
              Back to Learn
            </Link>
          </div>
        </section>
      )
    }
    return (
      <>
        <SectionHeader label={`Review question ${reviewCount}`} title="Independent check" />
        <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
          <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 mb-6 text-center">
            <p role="status" className="text-mathua-primary text-base mb-4">
              Question reported. This question was not scored.
            </p>
            <Link
              href="/learn"
              className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center"
            >
              Back to Learn
            </Link>
          </div>
        </div>
      </>
    )
  }

  const reviewHasChoices = parseChoices(reviewQuestion) !== null
  const reviewIsSlice2Interactive = isFamilyBuild && isSlice2InteractiveSubmission(reviewConceptId.current, reviewQuestion)
  const reviewIsDivRemainder = isFamilyBuild && reviewConceptId.current === 'arith.div.long' && /quotient and remainder/i.test(reviewQuestion)
  const activeInputMode = reviewIsDivRemainder ? 'text' : familyCheck ? 'numeric' : answerFormat.inputMode
  const familyWholeNumber = familyCheck || (isFamilyBuild && !reviewHasChoices && !reviewIsSlice2Interactive && !reviewIsDivRemainder && activeInputMode === 'numeric' && (!reviewConceptId.current.startsWith('frac.') || reviewConceptId.current === 'frac.basics.parts') && !reviewConceptId.current.startsWith('arith.dec.') && reviewConceptId.current !== 'stat.data.line_plot')
  const activeHint = reviewHasChoices ? 'Tap an option or type its letter.' : reviewIsSlice2Interactive && reviewConceptId.current === 'stat.data.line_plot' ? 'Tap tick columns to place one X for each measurement, then press Check Answer.' : reviewIsSlice2Interactive && reviewConceptId.current === 'geo.basic.angle_measure' ? 'Align the yellow ray with the requested degree mark on the protractor, then press Check Answer.' : reviewIsDivRemainder ? 'Write the quotient, the letter R and the remainder.' : isFamilyBuild && reviewConceptId.current === 'frac.ops.compare' ? (/<,\s*=\s*or\s*>/i.test(reviewQuestion) ? 'Tap <, = or > or type the symbol.' : 'Tap < or > or type the symbol.') : isFamilyBuild && reviewConceptId.current === 'arith.dec.add' ? 'Write your answer as a fraction.' : isFamilyBuild && reviewConceptId.current === 'stat.data.line_plot' ? (/^Scaled bar graph \(/i.test(reviewQuestion) ? 'Read the scaled bar graph and enter one whole number.' : 'Enter a whole number for mark counts, or a fraction or mixed number for lengths.') : isFamilyBuild && reviewConceptId.current === 'frac.mixed.add' ? 'Write an exact whole as a whole number; otherwise write a mixed number.' : isFamilyBuild && reviewConceptId.current === 'frac.mixed.sub' ? 'Write an exact whole as a whole number. Otherwise use a proper fraction below 1 or a mixed number above 1.' : isFamilyBuild && reviewConceptId.current === 'arith.place.expanded' && /single whole number|standard form using digits/i.test(reviewQuestion) ? 'Enter one whole number.' : familyWholeNumber ? 'Enter one whole number.' : answerFormat.hint

  return (
    <>
      <SectionHeader
        label={`Review question ${reviewCount}`}
        title={familyCheck ? 'Independent check' : reviewConceptName}
      />
      <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
        {!familyActive ? (
          <div className="mb-4 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs font-mono text-mathua-muted justify-center">
            <span className={reviewAccuracy.correct / Math.max(reviewAccuracy.total, 1) >= 0.7 ? 'text-mathua-green' : ''}>{reviewAccuracy.correct}/{reviewAccuracy.total} correct</span>
            {reviewXp !== 0 ? <span className={reviewXp > 0 ? 'text-yellow-400' : 'text-mathua-red'}>{reviewXp > 0 ? '+' : ''}{reviewXp} XP</span> : null}
            {reviewConcept ? (
              <Link href={`/learn?concept=${encodeURIComponent(reviewConcept)}`} className="text-mathua-blue hover:underline">
                Read the lesson →
              </Link>
            ) : null}
          </div>
        ) : null}
        <div className={familyActive
          ? checkStyles.paper
          : `bg-mathua-surface border rounded-none p-4 sm:p-6 mb-6 transition-colors w-full max-w-full min-w-0 overflow-hidden ${reviewLastResult ? (reviewLastResult.correct ? 'border-mathua-green-faint' : 'border-mathua-red-faint') : 'border-mathua-border'}`}
        >
          <div className={familyActive
            ? checkStyles.promptBox
            : 'bg-mathua-code border border-mathua-border rounded-none p-4 sm:p-6 text-center mb-4'}
          >
            <KatexContent
              className={familyActive
                ? checkStyles.promptText
                : 'text-mathua-primary text-lg font-mono font-light whitespace-pre-wrap break-words'}
            >
              {stemWithoutChoices(reviewQuestion)}
            </KatexContent>
          </div>
          {familyActive && !reviewLastResult && reviewQuestion ? (
            <div className={checkStyles.toolsRow}>
              <ReadAloudButton text={stemWithoutChoices(reviewQuestion)} />
            </div>
          ) : null}
          {isFamilyBuild && reviewQuestion && (
            <Slice2PracticeVisual
              conceptId={reviewConceptId.current}
              question={reviewQuestion}
              locked={Boolean(reviewLastResult)}
              disabled={loading || Boolean(reviewLastResult)}
              instrumentOnly={true}
              value={reviewAnswerInput}
              onAnswerChange={handleAnswerChange}
            />
          )}
          <ChoiceOptions question={reviewQuestion} value={reviewAnswerInput} onPick={handleAnswerChange} disabled={loading || Boolean(reviewLastResult)} surface={familyActive ? 'paper' : 'default'} />
          {isFamilyBuild && !reviewLastResult && !reviewHasChoices && reviewConceptId.current === 'frac.ops.compare' && (
            <div className="mb-3 flex justify-center gap-3" role="group" aria-label="Choose comparison symbol" data-testid="review-compare-buttons">
              {(['<', '=', '>'] as const).map(sym => {
                const active = reviewAnswerInput.trim() === sym
                return (
                  <button
                    key={sym}
                    type="button"
                    disabled={loading}
                    aria-pressed={active}
                    onClick={() => handleAnswerChange(sym)}
                    className={`min-h-[44px] min-w-[64px] rounded-xl border-2 px-5 font-mono text-lg font-bold transition-colors ${
                      active
                        ? 'border-[#132343] bg-[#132343] text-[#fff9ec]'
                        : 'border-[#c6b99c] bg-[#fff9ec] text-[#132343] hover:border-[#132343]'
                    }`}
                  >
                    {sym}
                  </button>
                )
              })}
            </div>
          )}
          {!reviewLastResult ? (
            <>
              <div className={familyActive ? checkStyles.fieldSurface : undefined}>
              <form
                onSubmit={e => { e.preventDefault(); void submitReviewFn() }}
                className={familyActive ? checkStyles.answerForm : 'flex flex-col sm:flex-row gap-3 min-w-0'}
              >
                {!reviewIsSlice2Interactive && (
                  <>
                    <label htmlFor="review-answer" className={familyActive ? checkStyles.scratchLabel : 'sr-only'}>
                      {familyActive ? 'Answer' : 'Your answer'}
                    </label>
                    <MathAnswerInput
                      id="review-answer"
                      value={reviewAnswerInput}
                      onChange={handleAnswerChange}
                      onSubmit={() => void submitReviewFn()}
                      gradingType={reviewGradingType.current}
                      conceptId={reviewConceptId.current}
                      disabled={loading}
                      status={validationError ? 'incorrect' : reviewLastResult ? (reviewLastResult.correct ? 'correct' : 'incorrect') : 'default'}
                      nativeNumber={familyWholeNumber || reviewIsDivRemainder}
                      showPalette={!familyActive}
                      inputMode={activeInputMode}
                      placeholder="Your answer..."
                      className={familyActive ? 'w-full' : 'sm:flex-1'}
                      focusRef={reviewInputRef}
                    />
                  </>
                )}
                <button
                  type="submit"
                  disabled={!reviewAnswerInput.trim() || loading}
                  className={familyActive
                    ? checkStyles.primaryButton
                    : 'border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-6 font-medium text-sm disabled:opacity-50 shrink-0 w-auto self-end sm:self-auto'}
                >
                  Check Answer
                </button>
              </form>
              </div>
              {validationError ? (
                <p role="alert" className={familyActive ? `${checkStyles.notice} mt-2` : 'mt-2 font-mono text-xs text-mathua-red'}>{validationError}</p>
              ) : null}
              <div className="mt-2 flex items-center justify-between gap-2">
                <p className={familyActive ? checkStyles.hintText : 'font-mono text-[11px] text-mathua-muted'}>{activeHint}</p>
              </div>
              {familyCheck && reviewAttemptId.current ? (
                <div className="mt-3">
                  <Scratch scope="review" item={reviewAttemptId.current} />
                </div>
              ) : null}
              <div className="mt-2 flex justify-end">
                <ReportButton
                  key={`rev-${reviewCount}-${reviewAttemptId.current || reviewQuestion}`}
                  conceptId={reviewConceptId.current}
                  kind="question"
                  question={reviewQuestion}
                  source="review"
                  sessionId={reviewSessionId.current}
                  attemptId={reviewAttemptId.current}
                  answerGiven={reviewAnswerInput}
                  answerHint={activeHint}
                  answerInputMode={activeInputMode}
                  onHeld={familyCheck ? () => {
                    clearAutoAdvance()
                    setReviewNote('')
                    setValidationError('')
                    setSubmitError(null)
                    setHeld(true)
                  } : undefined}
                />
              </div>
            </>
          ) : (
            <div className={familyActive ? `${checkStyles.feedbackBox} ${reviewLastResult.correct ? `${checkStyles.feedbackCorrect}${reviewLastResult.justConfirmed ? ` ${checkStyles.feedbackShimmer}` : ''}` : checkStyles.feedbackMissed}` : 'animate-fadeIn'}>
              <p className={familyActive ? checkStyles.feedbackHeading : `text-base font-medium mb-2 text-center ${reviewLastResult.correct ? 'text-mathua-green' : 'text-mathua-red'}`}>
                {familyActive
                  ? (reviewLastResult.correct ? 'Correct!' : 'Let’s look at this one')
                  : (reviewLastResult.correct ? '✓ Correct!' : '✗ Not quite')}
              </p>
              {familyActive && reviewLastResult.correct && (
                <p className={checkStyles.encouragement} data-testid="review-encouragement">
                  You remembered that one on your own.
                </p>
              )}
              {/* On a family-mode miss with an actionable diagnosis or form cue,
                  surface the cue before the worked answer in both visual and
                  speech order so the worked answer does not spoil or hide it. */}
              {(() => {
                const diag = (reviewLastResult.diagnosis ?? '').trim()
                const formCue = reviewLastResult.explanation
                  ? substantiveGraderFeedback(reviewLastResult.feedback)
                  : ''
                const reviewMissCue = diag || formCue
                const rawExpl = (reviewLastResult.explanation ?? '').trim()
                const displayExpl = familyActive && !reviewLastResult.correct && reviewMissCue && rawExpl.startsWith(reviewMissCue)
                  ? rawExpl.slice(reviewMissCue.length).trim()
                  : rawExpl
                return (
                  <>
                    {familyActive && !reviewLastResult.correct && reviewMissCue && (
                      <p data-diagnosis className="mb-2 text-sm font-medium text-[#1d2d44]">{reviewMissCue}</p>
                    )}
                    {/* The explanation is the solution for this instance and is the
                        body of the result; `feedback` is the grader's verdict token
                        ("Incorrect"), so fall back to it only when there is no
                        explanation at all (substantive form cues appear above). */}
                    {reviewLastResult.explanation ? (
                      displayExpl ? (
                        <KatexContent className={familyActive ? 'text-[#172843] text-base text-left whitespace-pre-wrap' : 'text-mathua-secondary text-sm text-left whitespace-pre-wrap'}>{displayExpl}</KatexContent>
                      ) : null
                    ) : (
                      <KatexContent className={familyActive ? 'text-[#172843] text-base' : 'text-mathua-secondary text-sm'}>{reviewLastResult.feedback}</KatexContent>
                    )}
                    {/* Names the mistake when it is certain; empty otherwise. */}
                    {reviewLastResult.diagnosis && !(familyActive && !reviewLastResult.correct) && (
                      <p data-diagnosis className={familyActive ? 'mt-2 text-sm text-[#36495e]' : 'mt-2 text-center font-mono text-[11px] text-mathua-muted'}>{reviewLastResult.diagnosis}</p>
                    )}
                    {reviewNote ? (
                      <p className={familyActive ? checkStyles.noteText : 'mt-3 text-sm text-mathua-primary text-left sm:text-center whitespace-pre-wrap break-words'}>{reviewNote}</p>
                    ) : null}
                    {familyActive && (
                      <div className={checkStyles.toolsRow}>
                        <ReadAloudButton text={(!reviewLastResult.correct && reviewMissCue
                          ? [
                              reviewMissCue,
                              displayExpl || (!reviewLastResult.explanation ? reviewLastResult.feedback : ''),
                              reviewNote,
                            ]
                          : [
                              reviewLastResult.explanation || reviewLastResult.feedback,
                              reviewLastResult.diagnosis,
                              reviewNote,
                            ]
                        ).filter(Boolean).join(' ')} />
                      </div>
                    )}
                  </>
                )
              })()}
              {reviewConcept && !familyActive ? (
                <p className="mt-3 text-center">
                  <Link href={`/learn?concept=${encodeURIComponent(reviewConcept)}`} className="font-mono text-[11px] text-mathua-blue hover:underline">
                    Read the lesson →
                  </Link>
                </p>
              ) : null}
              {!familyActive && (
                <XPAdjustmentNote
                  adjustment={reviewLastResult.xpAdjustment}
                  note={reviewLastResult.xpNote}
                  source={reviewLastResult.xpSource}
                  className="mt-3 text-center"
                />
              )}
            </div>
          )}
        </div>

        {submitError ? (
          <div className="mb-6">
            <SubmitErrorBlock
              error={submitError}
              onRetry={() => { void submitReviewFn() }}
              onRestart={restartReview}
              restartLabel="Restart review"
              retrying={loading}
            />
          </div>
        ) : reviewLastResult && (!finished || familyActive) ? (
          <div className={familyActive ? checkStyles.nextWrap : 'mb-6 text-center'}>
            {familyActive && !finished && studyTimer.targetReached && (
              <StudyBlockPauseBanner onPause={() => studyTimer.markDoneToday()} />
            )}
            <button
              type="button"
              ref={focusClearOfTabs}
              onClick={finished ? () => {
                if (familyActive && studyTimer.checkTargetReachedNow()) {
                  setReviewBlockEnding({ open: true, highlight: studyTimer.readHighlight() })
                } else {
                  setReviewBlockEnding({ open: false, highlight: null })
                }
                setPhase('done')
              } : goNext}
              className={familyActive
                ? `clear-of-tabs ${checkStyles.primaryButton}`
                : 'clear-of-tabs border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 font-medium text-sm shrink-0'}
            >
              {finished ? 'Continue' : 'Next →'}
            </button>
          </div>
        ) : reviewLastResult && finished ? (
          <div className="mb-6 text-center text-mathua-muted text-xs font-mono">
            Wrapping up…
          </div>
        ) : null}
      </div>
    </>
  )
}
