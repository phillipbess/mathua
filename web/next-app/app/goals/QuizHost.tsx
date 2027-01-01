'use client'

import { useState, useEffect, useRef } from 'react'
import { useResumeFromHome } from '../../components/nightfall/useResumeFromHome'
import Link from 'next/link'
import { toast } from 'sonner'
import KatexContent from '../../components/KatexContent'
import Loading from '../../components/Loading'
import SectionHeader from '../../components/SectionHeader'
import BriefingCard, { QUIZ_BRIEFING } from '../../components/BriefingCard'
import ReportButton from '../../components/ReportButton'
import {
  getErrorStatus,
  type LanternCheckState,
  type ProductPractice,
  type QuizDraft,
  type QuizProductOptions,
  startQuizSession,
  submitQuizAnswer,
  skipQuizQuestion,
} from '../../lib/api'
import LanternCheck, { LanternCheckExpired, LanternCheckIntro, LanternCheckUnavailable } from './LanternCheck'
import {
  MAX_QUIZ_ANSWER_LEN,
  MAX_QUIZ_COUNT_LEN,
  MAX_QUIZ_SCRATCH_LEN,
  clampDraftField,
  clearLocalQuizDraft,
  formatDraftStatus,
  formatScratchToggleLabel,
  restoreQuizDraft,
  useQuizDraft,
  writeLocalQuizDraft,
} from './useQuizDraft'
import { familyAnswerHint, formatForGradingType, formatForQuestion, incompleteAnswerGuidance, asksForQuotientAndRemainder, QUOTIENT_REMAINDER_HINT, type AnswerFormat, type QuestionFormatFields } from '../../lib/answerFormat'
import ChoiceOptions from '../../components/ChoiceOptions'
import Slice2PracticeVisual, { isSlice2InteractiveSubmission } from '../../components/grade4/Slice2PracticeVisual'
import { friendlyGraderFeedback, parseChoices, repeatsVerdict, stemWithoutChoices } from '../../lib/choices'
import SubmitErrorBlock, {
  MAX_SKIPS,
  toSubmitError,
  type SubmitError,
} from '../../components/SubmitErrorBlock'
import { concepts as conceptsData } from '../../lib/conceptData'
import { MathAnswerInput, type MathFocusHandle } from '@/components/math/MathInput'
import { focusClearOfTabs, revealAnswerNotice, startAtQuestion } from '../../lib/focusClearOfTabs'
import XPAdjustmentNote from '../../components/XPAdjustmentNote'
import XPTaskSummary from '../../components/XPTaskSummary'
import LightArray from '../../components/nightfall/LightArray'
import { Observatory } from '../../components/nightfall/Observatory'
import { ReadAloudButton, ScratchActions, useScratchUndo } from '../../components/nightfall/LessonTools'
import StudyBlockEndingCard, { StudyBlockPauseBanner } from '../../components/nightfall/StudyBlockEndingCard'
import { playCorrectAnswerSound } from '../../lib/nightfallSound'
import { recordAccomplishment, recordStudySessionEvent, useStudyBlockTimer } from '../../lib/nightfallStudyBlock'
import checkStyles from '../../components/nightfall/Check.module.css'

// 'failed' exists because 'done' used to carry two meanings. Any thrown request
// set phase to 'done', and the done screen reads "No questions available" while
// the accuracy counters are still zero, so a network blip, a 500 or an expired
// token told the learner the corpus had no questions for them. The engine cannot
// actually produce that state for an identified learner: no learned,
// prerequisite-ready concept is a 422 with its own message, not an empty quiz.
// The anonymous demo still falls back to the first five concepts in DAG order.
// A failure is a failure and says so.
type Phase = 'loading' | 'intro' | 'quiz' | 'done' | 'failed'

// A 409 from quiz session creation is the scheduled answer, not a fault: the
// learner has not yet earned the XP gate since their last completed mastery
// check. The server never sends the threshold in the body, so neither does the
// client; it says when the check is available, not what the number is.
function isQuizNotDue(err: unknown): boolean {
  return typeof err === 'object' && err !== null && 'status' in err &&
    (err as { status?: unknown }).status === 409
}

// A 422 means the gate is earned but no learned concept is prerequisite-ready.
// That is also not a request fault, and it is not the schedule saying "not
// yet": there is a different next step, which is to keep learning.
function isNoQuizCandidates(err: unknown): boolean {
  return typeof err === 'object' && err !== null && 'status' in err &&
    (err as { status?: unknown }).status === 422
}

// Routine mastery check behind the XP gate (engine.QuizGateXP): closed-book,
// with the server measuring each question, and on its own grading path. The
// anonymous demo remains ungated because it writes no XP or mastery.
// Self-contained so the goals page only mounts it.
export default function QuizHost({ lesson, resume = false }: { lesson?: 'lantern'; resume?: boolean } = {}) {
  const isFamilyBuild = process.env.MATHUA_GRADE4 === '1'
  const [resumeOnMount] = useState(resume)
  const [phase, setPhase] = useState<Phase>(isFamilyBuild && resume ? 'loading' : 'intro')
  const [loading, setLoading] = useState(false)
  const [lessonState, setLessonState] = useState<{
    sessionId: string
    conceptId: string
    state: LanternCheckState
    done: boolean
    status?: string
    nonce: number
  } | null>(null)
  const startInFlight = useRef(false)
  // Carried separately from the phase so the failed screen can say what went
  // wrong without pretending the quiz is over.
  const [startError, setStartError] = useState('')
  const [startBlocked, setStartBlocked] = useState(false)
  const [startNoCandidates, setStartNoCandidates] = useState(false)
  const [sessionExpired, setSessionExpired] = useState(false)
  const [uncertainSubmit, setUncertainSubmit] = useState(false)
  const [quizWorkId, setQuizWorkId] = useState('')
  const [quizScratch, setQuizScratch] = useState('')
  const [scratchOpen, setScratchOpen] = useState(false)
  const [routineScratchDirty, setRoutineScratchDirty] = useState(false)
  const [routineInitialPending, setRoutineInitialPending] = useState(false)

  const quizSessionId = useRef('')
  const quizAttemptId = useRef('')
  const questionCardRef = useRef<HTMLDivElement>(null)
  const quizInputRef = useRef<MathFocusHandle | null>(null)
  const quizShownAt = useRef<number | null>(null)
  const quizConceptId = useRef('')
  const quizGradingType = useRef('')
  const routineSubmitInFlight = useRef(false)
  const pendingQuizDone = useRef<ReturnType<typeof setTimeout> | null>(null)

  function clearPendingQuizDone() {
    if (pendingQuizDone.current !== null) {
      clearTimeout(pendingQuizDone.current)
      pendingQuizDone.current = null
    }
  }

  useEffect(() => clearPendingQuizDone, [])

  const checkComplete = phase === 'done' || Boolean(lessonState?.done) || lessonState?.state.phase === 'complete'

  useEffect(() => {
    if (!isFamilyBuild || typeof window === 'undefined') return
    try {
      const url = new URL(window.location.href)
      if (phase === 'quiz' && !checkComplete && url.searchParams.get('resume') !== '1') {
        url.searchParams.set('resume', '1')
        window.history.replaceState(null, '', url.pathname + url.search + url.hash)
      } else if (checkComplete && url.searchParams.has('resume')) {
        url.searchParams.delete('resume')
        window.history.replaceState(null, '', url.pathname + url.search + url.hash)
      }
    } catch { /* ignore history restrictions */ }
  }, [isFamilyBuild, phase, checkComplete])

  const [quizQuestion, setQuizQuestion] = useState('')
  const [quizConceptName, setQuizConceptName] = useState('')
  const [quizCount, setQuizCount] = useState(0)
  const [quizAnswerInput, setQuizAnswerInput] = useState('')
  // Verdict only. A test verifies knowledge and does not teach, so the response carries no
  // solution and this holds none: `conceptId` is here so a miss can hand the learner to Learn,
  // which is the one surface allowed to explain.
  //
  // `dontKnow` is what the learner did, not what they scored: an admitted unknown still counts as
  // a miss, but the verdict must not read as "you were close and wrong".
  const [quizLastResult, setQuizLastResult] = useState<{ correct: boolean; feedback: string; conceptId: string; justConfirmed?: boolean; xp?: number; xpAdjustment?: number; xpNote?: string; xpSource?: string; dontKnow?: boolean } | null>(null)
  const [quizBlockEnding, setQuizBlockEnding] = useState<{ open: boolean; highlight: string | null }>({ open: false, highlight: null })
  const [quizAnswerXP, setQuizAnswerXP] = useState(0)
  const [quizAdjustment, setQuizAdjustment] = useState(0)
  const [quizAdjustmentNote, setQuizAdjustmentNote] = useState<string | undefined>()
  const [quizAdjustmentSource, setQuizAdjustmentSource] = useState<string | undefined>()
  const [quizAccuracy, setQuizAccuracy] = useState({ correct: 0, total: 0 })
  const [modeled, setModeled] = useState(false)
  const [family, setFamily] = useState(false)
  const [practice, setPractice] = useState<ProductPractice>()
  const [note, setNote] = useState('')
  const [quizClosedBook, setQuizClosedBook] = useState(false)
  const [quizQuestionsTotal, setQuizQuestionsTotal] = useState(0)
  const [quizRemedial, setQuizRemedial] = useState<string[]>([])
  // The server owns retake eligibility. False is the safe default: a quiz
  // response without the field must not advertise a retake the next start
  // request would refuse.
  const [quizRetakeAvailable, setQuizRetakeAvailable] = useState(false)
  const [quizDoneNext, setQuizDoneNext] = useState<{ href: string; label: string } | null>(null)
  const [submitError, setSubmitError] = useState<SubmitError | null>(null)
  const [finished, setFinished] = useState(false)
  const [held, setHeld] = useState(false)
  const [skipCount, setSkipCount] = useState(0)
  const [answerFormat, setAnswerFormat] = useState<AnswerFormat>(() => formatForGradingType())
  // Next question staged from the submit response, revealed by goNextQuiz(),
  // never fetched. Cleared on advance, so double-press is a no-op.
  const pendingQuizNext = useRef<{
    question: string
    conceptId: string
    conceptName: string
    gradingType: string
    answerHint?: string
    answerInputMode?: string
    workId?: string
    draft?: QuizDraft
    questionsTotal?: number
  } | null>(null)

  const routineDraftActive = phase === 'quiz' && !lessonState && !quizLastResult && !practice?.model && !finished && !held
  const {
    saveStatus: routineSaveStatus,
    queueDraft: queueRoutineDraft,
    cancelPending: cancelRoutineDraft,
    resumePending: resumeRoutineDraft,
    clearCurrentWork: clearRoutineDraft,
    retiredElsewhere, draftChanged,
  } = useQuizDraft({
    sessionId: quizSessionId.current,
    workId: quizWorkId,
    active: routineDraftActive,
    initialPending: routineInitialPending,
    initialDraft: { answer: quizAnswerInput, scratch: quizScratch },
  })

  function applyStartResponse(res: Awaited<ReturnType<typeof startQuizSession>>) {
    setQuizDoneNext(null)
    setQuizBlockEnding({ open: false, highlight: null })
    setHeld(false)
    if (res.lesson) {
      const returnedLesson = res.lesson
      setQuizWorkId('')
      setQuizScratch('')
      setScratchOpen(false)
      setRoutineInitialPending(false)
      setUncertainSubmit(false)
      setLessonState(prev => ({
        sessionId: res.session_id,
        conceptId: res.concept_id || '',
        state: returnedLesson,
        done: !!res.done || returnedLesson.phase === 'complete',
        nonce: (prev?.nonce ?? 0) + 1,
      }))
      setPhase('quiz')
      return
    }
    setLessonState(null)
    if (res.done) {
      setFamily(!!res.grade4)
      setModeled(false)
      setSkipCount(0)
      setQuizAccuracy({ correct: res.correct_count ?? 0, total: res.answered ?? 0 })
      setQuizWorkId('')
      setQuizScratch('')
      setScratchOpen(false)
      setRoutineInitialPending(false)
      setUncertainSubmit(false)
      setPhase('done')
      return
    }
    const nextWorkId = res.work_id ?? ''
    const restored = nextWorkId
      ? restoreQuizDraft(res.session_id, nextWorkId, res.draft, res.practice?.draft ?? '')
      : {
          draft: { answer: res.draft?.answer ?? res.practice?.draft ?? '', choice: '', counts: ['', ''] as [string, string], scratch: res.draft?.scratch ?? '' },
          hasPendingLocal: false,
        }
    quizSessionId.current = res.session_id
    setQuizQuestion(res.question || '')
    quizConceptId.current = res.concept_id || ''
    setQuizConceptName(res.concept_name || '')
    quizShownAt.current = Date.now()
    setAnswerFormat(formatForQuestion(res))
    quizGradingType.current = res.grading_type || ''
    setModeled(false)
    setFamily(!!res.grade4)
    setPractice(res.practice)
    setNote('')
    setQuizCount(res.position ?? 1)
    setQuizAccuracy({ correct: res.correct_count ?? 0, total: res.answered ?? 0 })
    setQuizAnswerXP(0)
    setQuizAdjustment(0)
    setQuizAdjustmentNote(undefined)
    setQuizAdjustmentSource(undefined)
    setQuizLastResult(null)
    setQuizWorkId(nextWorkId)
    setQuizAnswerInput(restored.draft.answer)
    setQuizScratch(restored.draft.scratch)
    setScratchOpen(Boolean(restored.draft.scratch))
    setRoutineScratchDirty(false)
    setRoutineInitialPending(restored.hasPendingLocal)
    setUncertainSubmit(false)
    setHeld(false)
    setQuizClosedBook(!!res.closed_book)
    setQuizQuestionsTotal(res.questions_total ?? 0)
    setQuizRemedial([])
    setQuizRetakeAvailable(false)
    pendingQuizNext.current = null
    setSubmitError(null)
    setSkipCount(0)
    setFinished(false)
    setPhase('quiz')
  }

  useResumeFromHome(isFamilyBuild && resumeOnMount, () => startQuiz(true))

  const studyTimer = useStudyBlockTimer({
    active: (family || isFamilyBuild) && phase === 'quiz' && !held && !(lessonState?.done) && !quizBlockEnding.open,
  })

  async function startQuiz(resumeOnly = false) {
    if (startInFlight.current) return
    clearPendingQuizDone()
    startInFlight.current = true
    setPhase('loading')
    setLoading(true)
    setStartError('')
    setStartBlocked(false)
    setStartNoCandidates(false)
    setSessionExpired(false)
    setUncertainSubmit(false)
    setHeld(false)
    try {
      const res = resumeOnly
        ? await startQuizSession({ resumeOnly: true })
        : lesson === 'lantern'
          ? await startQuizSession({ purpose: 'lantern' })
          : await startQuizSession()
      applyStartResponse(res)
    } catch (e) {
      setLessonState(null)
      if (lesson === 'lantern') {
        if (isQuizNotDue(e) || isNoQuizCandidates(e)) {
          const msg = typeof e === 'object' && e !== null && 'serverMessage' in e && typeof (e as { serverMessage?: unknown }).serverMessage === 'string'
            ? (e as { serverMessage: string }).serverMessage.trim()
            : ''
          setStartBlocked(true)
          setStartError(msg || 'This check is not ready right now. Head back to Learn and come back when you are ready.')
        } else {
          setStartError('We could not open this check right now. Please try again or head back to Learn.')
        }
        setPhase('failed')
        return
      }
      if (resumeOnly && getErrorStatus(e) === 410) {
        const msg = typeof e === 'object' && e !== null && 'serverMessage' in e && typeof (e as { serverMessage?: unknown }).serverMessage === 'string'
          ? (e as { serverMessage: string }).serverMessage.trim()
          : ''
        setSessionExpired(true)
        setStartError(msg || 'This run is already closed or expired. Head back to Learn to see what is next.')
        setPhase('failed')
        return
      }
      if (isQuizNotDue(e)) {
        toast.error('Mastery check not due yet.')
        setStartBlocked(true)
        setStartError('The mastery check is not due yet. Keep learning and this page will offer it when enough XP is earned.')
      } else if (isNoQuizCandidates(e)) {
        toast.error('No mastery check is ready yet.')
        setStartNoCandidates(true)
        setStartError('The mastery check has no concepts ready yet. Keep learning and try again when more topics are ready to assess.')
      } else {
        toast.error('Quiz failed to start, try again.')
        setStartError('The quiz could not start. That is a request problem, not a missing topic. Nothing is wrong with the topics, the request failed.')
      }
      setPhase('failed')
    } finally {
      startInFlight.current = false
      setLoading(false)
    }
  }

  async function resumeSession(originalSessionId: string): Promise<boolean> {
    if (startInFlight.current || !originalSessionId) return false
    startInFlight.current = true
    cancelRoutineDraft()
    setLoading(true)
    setStartError('')
    setSessionExpired(false)
    const priorWorkId = lessonState?.state.work_id || quizWorkId
    try {
      const res = await startQuizSession({ resume_session_id: originalSessionId })
      const returnedWorkId = res.lesson ? (res.lesson.work_id ?? '') : (res.work_id ?? '')
      if (priorWorkId && (res.done || res.lesson?.phase === 'complete' || returnedWorkId !== priorWorkId)) {
        clearLocalQuizDraft(originalSessionId, priorWorkId)
      }
      applyStartResponse(res)
      return true
    } catch (e) {
      if (getErrorStatus(e) === 410) {
        const msg = typeof e === 'object' && e !== null && 'serverMessage' in e && typeof (e as { serverMessage?: unknown }).serverMessage === 'string'
          ? (e as { serverMessage: string }).serverMessage.trim()
          : ''
        if (priorWorkId) clearLocalQuizDraft(originalSessionId, priorWorkId)
        if (quizWorkId) clearRoutineDraft(originalSessionId, quizWorkId)
        setLessonState(null)
        setQuizWorkId('')
        setUncertainSubmit(false)
        setSessionExpired(true)
        setStartError(msg || 'This run is already closed or expired. Head back to Learn to see what is next.')
        setPhase('failed')
        return true
      }
      setUncertainSubmit(true)
      setNote('Could not check your saved progress yet. Your work is still here. Try again when connected.')
      return false
    } finally {
      startInFlight.current = false
      setLoading(false)
    }
  }

  // The quiz starts from the intro screen, not on mount, timing and
  // question reveal begin at Start, so the briefing costs nothing.

  // The server stamps each question and measures elapsed from its own clock.
  // There is no visible countdown: a late answer is graded as slow, not
  // blocked. Keyboard flow: the answer form unmounts while feedback shows, so
  // the cursor is restored here, whenever a fresh question is revealed.
  useEffect(() => {
    if (phase === 'quiz' && !quizLastResult && quizQuestion) {
      if (isFamilyBuild && startAtQuestion(questionCardRef.current)) return
      quizInputRef.current?.focus()
    }
  }, [phase, quizLastResult, quizQuestion, isFamilyBuild])

  const product = family && quizConceptId.current === 'arith.mult.double'

  function handleRoutineAnswerChange(raw: string) {
    const nextVal = quizWorkId ? clampDraftField(raw, product ? MAX_QUIZ_COUNT_LEN : MAX_QUIZ_ANSWER_LEN) : raw
    setQuizAnswerInput(nextVal)
    if (note && note.includes('Write the full fraction')) setNote('')
    if (quizWorkId) {
      queueRoutineDraft({ answer: nextVal, scratch: quizScratch })
    }
  }

  function handleRoutineScratchChange(raw: string) {
    const clamped = clampDraftField(raw, MAX_QUIZ_SCRATCH_LEN)
    setQuizScratch(clamped)
    setRoutineScratchDirty(true)
    if (quizWorkId) {
      queueRoutineDraft({ answer: quizAnswerInput, scratch: clamped })
    }
  }

  const routineScratchUndo = useScratchUndo(
    quizScratch,
    `${quizSessionId.current}:${quizWorkId}`,
    handleRoutineScratchChange,
  )

  const routineActionsLocked = loading || (Boolean(quizWorkId) && uncertainSubmit)

  async function submitQuizAnswerFn(dontKnow = false, clue = false) {
    if (held || routineSubmitInFlight.current || (quizWorkId && uncertainSubmit)) return
    if (!clue && !dontKnow && !quizAnswerInput.trim()) return
    if (!clue && !dontKnow) {
      const incomplete = incompleteAnswerGuidance(quizConceptId.current, quizQuestion, quizAnswerInput, familyActive)
      if (incomplete) {
        setNote(incomplete)
        return
      }
    }
    setNote('')
    routineSubmitInFlight.current = true
    cancelRoutineDraft()
    setLoading(true)
    setSubmitError(null)
    setUncertainSubmit(false)
    const activeWorkId = quizWorkId
    try {
      const answer = dontKnow ? '' : (clue && activeWorkId ? quizAnswerInput : quizAnswerInput.trim())
      const elapsed = Math.max(0.5, (Date.now() - (quizShownAt.current ?? Date.now())) / 1000)
      const args = [quizSessionId.current, quizConceptId.current, answer, elapsed, dontKnow] as const
      let data: Awaited<ReturnType<typeof submitQuizAnswer>>
      if (product || activeWorkId) {
        const opts: QuizProductOptions = { question: quizQuestion, clue }
        if (activeWorkId) opts.work_id = activeWorkId
        if (clue && activeWorkId && (quizScratch !== '' || routineScratchDirty)) {
          opts.scratch = quizScratch
        }
        data = await submitQuizAnswer(...args, opts)
      } else {
        data = await submitQuizAnswer(...args)
      }
      setNote('')
      if (data.invalid_count || data.invalid_split) {
        setNote(data.error || 'Enter one whole number.')
        resumeRoutineDraft()
        setLoading(false)
        return
      }
      if (data.practice || data.replacement) {
        const nextWorkId = data.work_id ?? ''
        if (activeWorkId && activeWorkId !== nextWorkId) {
          clearRoutineDraft(quizSessionId.current, activeWorkId)
        }
        setPractice(data.practice)
        setQuizClosedBook(!data.practice)
        setQuizWorkId(nextWorkId)
        setRoutineScratchDirty(false)
        if (data.solution) {
          const verdict = data.practice_correct ? 'You got it in practice.' : `The practice total was ${data.solution}.`
          setNote(data.replacement ? verdict + ' Try this fresh one on your own.' : verdict)
        }
        if (data.replacement) {
          const restored = nextWorkId
            ? restoreQuizDraft(quizSessionId.current, nextWorkId, data.draft, '')
            : { draft: { answer: data.draft?.answer ?? '', choice: '', counts: ['', ''] as [string, string], scratch: data.draft?.scratch ?? '' }, hasPendingLocal: false }
          setQuizQuestion(data.replacement)
          setQuizAnswerInput(restored.draft.answer)
          setQuizScratch(restored.draft.scratch)
          setScratchOpen(Boolean(restored.draft.scratch))
          setRoutineInitialPending(restored.hasPendingLocal)
          quizShownAt.current = Date.now()
        } else if (nextWorkId) {
          const restored = restoreQuizDraft(quizSessionId.current, nextWorkId, data.draft, data.practice?.draft ?? '')
          setQuizAnswerInput(restored.draft.answer)
          setQuizScratch(restored.draft.scratch)
          setScratchOpen(Boolean(restored.draft.scratch))
          setRoutineInitialPending(restored.hasPendingLocal)
        }
        setLoading(false)
        return
      }
      if (activeWorkId) {
        clearRoutineDraft(quizSessionId.current, activeWorkId)
      }
      setQuizWorkId('')
      const correct = data.correct || false
      const familyNow = family || isFamilyBuild
      if (familyNow) {
        studyTimer.markActivity()
        if (!dontKnow && correct) {
          playCorrectAnswerSound()
        }
      }
      // An admitted unknown is not a wrong answer, so it does not get the wrong answer's words.
      const feedback = dontKnow ? '' : friendlyGraderFeedback(data.feedback, familyNow) || (correct ? 'Correct!' : 'Not quite.')
      setQuizAccuracy(prev => ({ correct: prev.correct + (correct ? 1 : 0), total: prev.total + 1 }))
      setQuizAnswerXP(prev => prev + (data.xp ?? 0))
      setQuizAdjustment(prev => prev + (data.xp_adjustment ?? 0))
      if (data.xp_note) setQuizAdjustmentNote(data.xp_note)
      if (data.xp_source) setQuizAdjustmentSource(data.xp_source)
      setQuizLastResult({ correct, feedback, conceptId: quizConceptId.current, justConfirmed: familyNow && !dontKnow && correct, xp: data.xp, xpAdjustment: data.xp_adjustment, xpNote: data.xp_note, xpSource: data.xp_source, dontKnow })
      if (data.remedial?.length) {
        setQuizRemedial(prev => Array.from(new Set([...prev, ...(data.remedial ?? [])])))
      }

      if (data.done) {
        if (familyNow) {
          recordStudySessionEvent('quiz_done', '')
          recordAccomplishment('quiz_done', '')
        }
        setQuizRetakeAvailable(!!data.retake_available)
        if (data.next_href === '/learn?concept=arith.mult.double') {
          setQuizDoneNext({ href: data.next_href, label: data.next_label?.trim() || 'Keep learning →' })
        } else {
          setQuizDoneNext(null)
        }
        setFinished(true)
        if (familyActive) {
          setLoading(false)
          return
        }
        clearPendingQuizDone()
        pendingQuizDone.current = setTimeout(() => {
          pendingQuizDone.current = null
          setPhase('done')
          setLoading(false)
        }, 800)
        return
      }
      // Manual advance: stage the prefetched next question, reveal on Next.
      // The staged question stays hidden and the countdown starts at reveal,
      // so reading feedback never burns question time.
      pendingQuizNext.current = {
        question: data.question || '',
        conceptId: data.concept_id || '',
        conceptName: data.concept_name || '',
        gradingType: data.grading_type || '',
        answerHint: data.answer_hint,
        answerInputMode: data.answer_input_mode,
        workId: data.work_id,
        draft: data.draft,
        questionsTotal: data.questions_total,
      }
      setLoading(false)
    } catch (e) {
      if (activeWorkId) {
        writeLocalQuizDraft(quizSessionId.current, activeWorkId, { answer: quizAnswerInput, scratch: quizScratch })
        setUncertainSubmit(true)
        const serverMsg = typeof e === 'object' && e !== null && 'serverMessage' in e && typeof (e as { serverMessage?: unknown }).serverMessage === 'string'
          ? (e as { serverMessage: string }).serverMessage.trim()
          : ''
        setNote(
          getErrorStatus(e) === 409
            ? (serverMsg || 'This question is no longer current. Check your saved progress to continue.')
            : 'Your answer could not be confirmed yet and is still pending. Check your saved progress before trying again.',
        )
      } else {
        setSubmitError(toSubmitError(e, 'Failed to submit quiz answer.'))
      }
      setLoading(false)
    } finally {
      routineSubmitInFlight.current = false
    }
  }

  function applyQuizQuestion(
    question: string,
    cid: string,
    name: string,
    gradingType: string,
    format?: QuestionFormatFields,
    nextWorkId = '',
    nextDraft?: QuizDraft,
    nextTotal?: number,
  ) {
    const restored = nextWorkId
      ? restoreQuizDraft(quizSessionId.current, nextWorkId, nextDraft, '')
      : { draft: { answer: nextDraft?.answer ?? '', choice: '', counts: ['', ''] as [string, string], scratch: nextDraft?.scratch ?? '' }, hasPendingLocal: false }
    setQuizQuestion(question)
    quizConceptId.current = cid
    quizShownAt.current = Date.now()
    setQuizConceptName(name)
    setQuizCount(prev => prev + 1)
    if (typeof nextTotal === 'number' && nextTotal > 0) {
      setQuizQuestionsTotal(nextTotal)
    }
    setQuizLastResult(null)
    setQuizWorkId(nextWorkId)
    setQuizAnswerInput(restored.draft.answer)
    setQuizScratch(restored.draft.scratch)
    setScratchOpen(Boolean(restored.draft.scratch))
    setRoutineScratchDirty(false)
    setRoutineInitialPending(restored.hasPendingLocal)
    setUncertainSubmit(false)
    setHeld(false)
    setAnswerFormat(format ? formatForQuestion(format) : formatForGradingType(gradingType))
    quizGradingType.current = gradingType
    setNote('')
    setSubmitError(null)
  }

  async function skipQuiz() {
    if (held || (!practice?.model && skipCount >= MAX_SKIPS) || loading || routineSubmitInFlight.current || (quizWorkId && uncertainSubmit)) return
    routineSubmitInFlight.current = true
    cancelRoutineDraft()
    setLoading(true)
    setNote('')
    setSubmitError(null)
    setUncertainSubmit(false)
    const activeWorkId = quizWorkId
    try {
      const data = activeWorkId
        ? await skipQuizQuestion(quizSessionId.current, { work_id: activeWorkId })
        : await skipQuizQuestion(quizSessionId.current)
      if (activeWorkId) clearRoutineDraft(quizSessionId.current, activeWorkId)
      if (practice?.model) setModeled(true)
      else setSkipCount(c => c + 1)
      if (practice) {
        setPractice(undefined)
        setQuizClosedBook(true)
        setNote('')
      }
      if (data.done) {
        setQuizWorkId('')
        setQuizRetakeAvailable(!!data.retake_available)
        if (data.next_href === '/learn?concept=arith.mult.double') {
          setQuizDoneNext({ href: data.next_href, label: data.next_label?.trim() || 'Keep learning →' })
        } else {
          setQuizDoneNext(null)
        }
        setFinished(true)
        if (!practice?.model) setQuizLastResult({ correct: false, feedback: 'Skipped, no XP awarded.', conceptId: quizConceptId.current, xp: 0 })
        if (familyActive && !practice?.model) {
          setLoading(false)
          return
        }
        clearPendingQuizDone()
        pendingQuizDone.current = setTimeout(() => {
          pendingQuizDone.current = null
          setPhase('done')
          setLoading(false)
        }, 800)
        return
      }
      applyQuizQuestion(
        data.question || '',
        data.concept_id || '',
        data.concept_name || '',
        data.grading_type || '',
        data,
        data.work_id ?? '',
        data.draft,
        data.questions_total,
      )
    } catch (e) {
      if (activeWorkId) {
        setUncertainSubmit(true)
        setNote('Could not confirm that action. Check your saved progress to continue.')
      } else {
        setSubmitError(toSubmitError(e, 'Failed to skip quiz question.'))
      }
    } finally {
      routineSubmitInFlight.current = false
      setLoading(false)
    }
  }

  function restartQuiz() {
    clearPendingQuizDone()
    setQuizDoneNext(null)
    setQuizBlockEnding({ open: false, highlight: null })
    setSubmitError(null)
    setSkipCount(0)
    setFinished(false)
    setHeld(false)
    void startQuiz()
  }

  function handleRoutineHeld() {
    clearPendingQuizDone()
    cancelRoutineDraft()
    if (quizWorkId) {
      clearRoutineDraft(quizSessionId.current, quizWorkId)
    }
    setHeld(true)
    setUncertainSubmit(false)
    setSubmitError(null)
    setNote('')
  }

  function goNextQuiz() {
    const staged = pendingQuizNext.current
    if (!staged) return
    pendingQuizNext.current = null
    applyQuizQuestion(
      staged.question,
      staged.conceptId,
      staged.conceptName,
      staged.gradingType,
      {
        grading_type: staged.gradingType,
        answer_hint: staged.answerHint,
        answer_input_mode: staged.answerInputMode,
      },
      staged.workId ?? '',
      staged.draft,
      staged.questionsTotal,
    )
  }

  const familyActive = family || isFamilyBuild

  if (retiredElsewhere) return (
    <section className={checkStyles.card}>
      <div className={checkStyles.body}>
        <p role="status">{draftChanged ? 'Your draft changed in another tab.' : 'This check moved on in another tab.'}</p>
        {note && <p role="alert">{note}</p>}
        <button type="button" className={checkStyles.primary} disabled={loading}
          onClick={() => draftChanged ? window.location.reload() : void resumeSession(quizSessionId.current)}>Check saved progress</button>
        <Link className={checkStyles.quiet} href="/learn">Back to Learn</Link>
      </div>
    </section>
  )

  if (phase === 'intro') {
    if (lesson === 'lantern') {
      return <LanternCheckIntro loading={loading} onStart={() => { void startQuiz() }} />
    }
    if (isFamilyBuild) {
      return (
        <section className={checkStyles.card} aria-label="Independent check">
          <div className={checkStyles.scene}>
            <Observatory compact className={checkStyles.ridge} />
          </div>
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Lantern Observatory</div>
            <h2 className={checkStyles.title}>Independent check</h2>
            <p className={checkStyles.copy}>
              Try each question on your own at your own pace. Take your time — there is no timer.
            </p>
            <button
              type="button"
              onClick={() => { void startQuiz() }}
              disabled={loading}
              className={checkStyles.primaryButton}
            >
              Start quiz
            </button>
          </div>
        </section>
      )
    }
    return (
      <>
        <SectionHeader label="Quiz" title="Mastery check" />
        <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
          <BriefingCard eyebrow="Before you start" items={QUIZ_BRIEFING} />
          <div className="mt-6 text-center">
            <button
              type="button"
              onClick={() => { void startQuiz() }}
              disabled={loading}
              className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 font-medium text-sm disabled:opacity-50"
            >
              Start quiz →
            </button>
          </div>
        </div>
      </>
    )
  }

  if (phase === 'loading') {
    return (
      <div className="py-20 text-center">
        <Loading label="LOADING QUIZ" />
      </div>
    )
  }

  if (phase === 'failed') {
    if (sessionExpired) {
      if (lesson === 'lantern') {
        return <LanternCheckExpired message={startError} />
      }
      if (familyActive) {
        return (
          <section className={checkStyles.card} aria-label="Independent check">
            <div className={checkStyles.body}>
              <div className={checkStyles.kicker}>Lantern Observatory</div>
              <h2 className={checkStyles.title}>This quiz has already ended</h2>
              <p role="alert" className={checkStyles.copy}>
                {startError || 'That quiz is already closed or expired. Head back to Learn to see what is next.'}
              </p>
              <Link href="/learn" className={checkStyles.primaryButton}>Back to Learn</Link>
            </div>
          </section>
        )
      }
      return (
        <div className="max-w-2xl mx-auto text-center">
          <SectionHeader label="Quiz" title="This quiz has already ended" />
          <p role="alert" className="font-mono text-sm text-mathua-secondary mt-4">
            {startError || 'That quiz is already closed or expired. Head back to Learn to see what is next.'}
          </p>
          <div className="mt-6 flex gap-3 justify-center">
            <Link href="/learn" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Learn</Link>
          </div>
        </div>
      )
    }
    if (lesson === 'lantern') {
      return (
        <LanternCheckUnavailable
          blocked={startBlocked || startNoCandidates}
          message={startError || 'This check could not be opened.'}
          loading={loading}
          onRetry={() => { void startQuiz() }}
        />
      )
    }
    if (familyActive) {
      return (
        <section className={checkStyles.card} aria-label="Independent check">
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Lantern Observatory</div>
            <h2 className={checkStyles.title}>
              {startBlocked || startNoCandidates ? 'Not ready for this check yet' : 'Could not open this check'}
            </h2>
            <p role="alert" className={checkStyles.copy}>
              {startError || 'The check could not start right now.'}
            </p>
            <div className="space-y-2">
              {!startBlocked && !startNoCandidates && (
                <button type="button" onClick={() => { void startQuiz() }} className={checkStyles.primaryButton}>Try again</button>
              )}
              <Link href="/learn" className={startBlocked || startNoCandidates ? checkStyles.primaryButton : checkStyles.secondaryButton}>Back to Learn</Link>
            </div>
          </div>
        </section>
      )
    }
    return (
      <div className="max-w-2xl mx-auto text-center">
        <SectionHeader label="Quiz" title={startBlocked ? 'Mastery check not due yet' : startNoCandidates ? 'No mastery check ready yet' : 'Quiz could not start'} />
        <p role="alert" className="font-mono text-sm text-mathua-secondary mt-4">
          {startError || 'The quiz could not start.'}
        </p>
        <div className="mt-6 flex gap-3 justify-center">
          <button type="button" onClick={() => { void startQuiz() }} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm">Try again →</button>
          <Link href="/learn" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Practice in Learn →</Link>
        </div>
      </div>
    )
  }

  if (phase === 'done' && modeled && quizAccuracy.total === 0) {
    if (familyActive) {
      return (
        <section className={checkStyles.card} aria-label="Practice complete">
          <div className={checkStyles.scene}>
            <Observatory compact className={checkStyles.ridge} />
          </div>
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>Practice</div>
            <h2 className={checkStyles.title}>Let’s keep learning</h2>
            <p className={checkStyles.copy}>You practiced splitting rows of lights. This was unscored.</p>
            <Link className={checkStyles.primaryButton} href="/learn?concept=arith.mult.double">Practice multiplication</Link>
          </div>
        </section>
      )
    }
    return (
      <div className="text-center">
        <SectionHeader label="Practice" title="Let’s keep learning" />
        <p className="mb-6">You practiced splitting rows of lights. This was unscored.</p>
        <Link className="text-mathua-blue underline" href="/learn?concept=arith.mult.double">Practice multiplication</Link>
      </div>
    )
  }

  if (phase === 'done') {
    if (familyActive) {
      if (quizBlockEnding.open && !(quizAccuracy.total === 0 && skipCount === 0)) {
        return (
          <StudyBlockEndingCard
            highlight={quizBlockEnding.highlight}
            onDone={() => studyTimer.markDoneToday()}
            onKeepGoing={() => {
              studyTimer.dismissForToday()
              setQuizBlockEnding({ open: false, highlight: null })
            }}
          />
        )
      }
      return (
        <section className={checkStyles.card} aria-label="Check complete">
          <div className={checkStyles.scene}>
            <Observatory compact={false} lit className={checkStyles.ridgeComplete} />
          </div>
          <div className={checkStyles.body}>
            {quizAccuracy.total === 0 && skipCount === 0 ? (
              <>
                <div className={checkStyles.kicker}>Lantern Observatory</div>
                <h2 className={checkStyles.title}>No questions ready right now</h2>
                <p className={checkStyles.copy}>Head back to Learn to see your next step.</p>
                <Link href="/learn" className={checkStyles.primaryButton}>Back to Learn</Link>
              </>
            ) : (
              <>
                <div className={checkStyles.kicker}>Quiz complete</div>
                <h2 className={checkStyles.title}>Check complete</h2>
                <p className={checkStyles.copy}>Your answers are saved.</p>
                <Link href={quizDoneNext?.href ?? '/learn'} className={checkStyles.primaryButton}>
                  {quizDoneNext?.label ?? 'Keep learning →'}
                </Link>
              </>
            )}
          </div>
        </section>
      )
    }
    return (
      <div className="max-w-2xl mx-auto text-center">
        {quizAccuracy.total === 0 && skipCount === 0 ? (
          <>
            <SectionHeader label="Quiz" title="No questions available" />
            <p className="font-mono text-sm text-mathua-secondary mt-4">There are no quiz questions available right now, try again later.</p>
            <div className="mt-6 flex gap-3 justify-center">
              <button type="button" onClick={() => { void startQuiz() }} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm">Try again →</button>
              <Link href="/profile" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Profile →</Link>
            </div>
          </>
        ) : (
          <>
            <SectionHeader label="Quiz complete" title={`${quizAccuracy.correct}/${quizAccuracy.total} correct`} />
            <p className="font-mono text-sm text-mathua-secondary mt-4">
              {quizRetakeAvailable
                ? 'XP awarded for each correct answer. A retake is available now.'
                : 'XP awarded for each correct answer. Keep learning to earn your next mastery check.'}
            </p>
            <XPTaskSummary
              answerXP={quizAnswerXP}
              adjustment={quizAdjustment}
              note={quizAdjustmentNote}
              source={quizAdjustmentSource}
              className="mt-6 text-left"
            />
            {quizRemedial.length > 0 && (
              <div className="mt-6 border border-mathua-border bg-mathua-surface p-4 text-left">
                <p className="font-mono text-xs uppercase tracking-wider text-mathua-muted mb-2">Focus next in Learn</p>
                <ul className="space-y-1">
                  {quizRemedial.map(id => {
                    const label = conceptsData.find(c => c.id === id)?.label ?? id
                    return (
                      <li key={id}>
                        <Link href={`/learn?concept=${encodeURIComponent(id)}`} className="font-mono text-sm text-mathua-blue hover:underline">
                          {label} →
                        </Link>
                      </li>
                    )
                  })}
                </ul>
              </div>
            )}
            <div className="mt-6 flex gap-3 justify-center">
              {quizRetakeAvailable ? (
                <button type="button" onClick={() => { void startQuiz() }} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm">Retake Quiz →</button>
              ) : (
                <Link href={quizDoneNext?.href ?? '/learn'} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center">{quizDoneNext?.label ?? 'Keep learning →'}</Link>
              )}
              <Link href="/profile" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Profile →</Link>
            </div>
            <div className="mt-3 text-center">
              <Link href="/history" className="font-mono text-xs text-mathua-muted hover:text-mathua-blue">Every question you&apos;ve answered →</Link>
            </div>
          </>
        )}
      </div>
    )
  }

  if (phase === 'quiz' && lessonState) {
    if (familyActive && lessonState.done && quizBlockEnding.open) {
      return (
        <StudyBlockEndingCard
          highlight={quizBlockEnding.highlight}
          onDone={() => studyTimer.markDoneToday()}
          onKeepGoing={() => {
            studyTimer.dismissForToday()
            setQuizBlockEnding({ open: false, highlight: null })
          }}
        />
      )
    }
    return (
      <>
        <LanternCheck
          key={`${lessonState.sessionId}:${lessonState.nonce}`}
          sessionId={lessonState.sessionId}
          conceptId={lessonState.conceptId}
          initial={lessonState.state}
          initialDone={lessonState.done}
          initialStatus={lessonState.status}
          onReopen={startQuiz}
          onResumeSession={resumeSession}
          onHeld={() => setHeld(true)}
          onDone={(finalState, feedback) => {
            setLessonState(prev => (prev ? { ...prev, state: finalState, done: true, status: feedback } : prev))
            if (familyActive && studyTimer.checkTargetReachedNow()) {
              setQuizBlockEnding({ open: true, highlight: studyTimer.readHighlight() })
            }
          }}
        />
        {familyActive && !lessonState.done && !held && studyTimer.targetReached && (
          <StudyBlockPauseBanner onPause={() => studyTimer.markDoneToday()} />
        )}
      </>
    )
  }

  if (phase === 'quiz' && !lessonState && held) {
    if (familyActive) {
      return (
        <section className={checkStyles.card} aria-label="Question reported">
          <div className={checkStyles.body}>
            <div className={checkStyles.kicker}>
              Quiz question {quizCount}{quizQuestionsTotal > 0 ? ` of ${quizQuestionsTotal}` : ''}
            </div>
            <h2 className={checkStyles.title}>{quizConceptName}</h2>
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
        <SectionHeader label={`Quiz question ${quizCount}${quizQuestionsTotal > 0 ? ` of ${quizQuestionsTotal}` : ''}`} title={quizConceptName} />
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

  return (
    <>
      <SectionHeader label={practice ? 'Guided practice' : `Quiz question ${quizCount}${quizQuestionsTotal > 0 ? ` of ${quizQuestionsTotal}` : ''}`} title={product ? (practice ? 'Split each row' : 'Multiplication check') : quizConceptName} />
      <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
        <div className={familyActive ? checkStyles.metaBar : 'mb-4 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs font-mono text-mathua-muted justify-center'}>
          <span className={familyActive ? checkStyles.metaPill : (quizAccuracy.correct / Math.max(quizAccuracy.total, 1) >= 0.7 ? 'text-mathua-green' : '')}>
            {familyActive && !quizAccuracy.total ? 'No answers scored yet' : `${quizAccuracy.correct}/${quizAccuracy.total} correct`}
          </span>
          {!familyActive && quizLastResult && ((quizLastResult.xp ?? 0) + (quizLastResult.xpAdjustment ?? 0)) !== 0 ? (
            <span className={((quizLastResult.xp ?? 0) + (quizLastResult.xpAdjustment ?? 0)) > 0 ? 'text-yellow-400' : 'text-mathua-red'}>
              {((quizLastResult.xp ?? 0) + (quizLastResult.xpAdjustment ?? 0)) > 0 ? '+' : ''}
              {(quizLastResult.xp ?? 0) + (quizLastResult.xpAdjustment ?? 0)} XP
            </span>
          ) : null}
          {quizClosedBook ? <span className={familyActive ? checkStyles.metaPill : 'text-mathua-muted'}>Closed book</span> : null}
        </div>
        <div ref={questionCardRef} tabIndex={isFamilyBuild ? -1 : undefined} className={familyActive ? checkStyles.paper : `bg-mathua-surface border rounded-none p-4 sm:p-6 mb-6 transition-colors w-full max-w-full min-w-0 overflow-hidden ${quizLastResult ? (quizLastResult.correct ? 'border-mathua-green-faint' : 'border-mathua-red-faint') : 'border-mathua-border'}`}>
          {!practice && (
            <div className={familyActive ? checkStyles.promptBox : 'bg-mathua-code border border-mathua-border rounded-none p-4 sm:p-6 text-center mb-4'}>
              <KatexContent className={familyActive ? checkStyles.promptText : 'text-mathua-primary text-lg font-mono font-light whitespace-pre-wrap break-words'}>
                {stemWithoutChoices(quizQuestion)}
              </KatexContent>
            </div>
          )}
          {familyActive && !practice && !quizLastResult && quizQuestion && (
            <div className={checkStyles.toolsRow}>
              <ReadAloudButton text={stemWithoutChoices(quizQuestion)} />
            </div>
          )}
          {familyActive && !practice && quizQuestion && (
            <Slice2PracticeVisual
              conceptId={quizConceptId.current || ''}
              question={quizQuestion}
              locked={Boolean(quizLastResult)}
              disabled={loading || Boolean(quizLastResult)}
              instrumentOnly={true}
              value={quizAnswerInput}
              onAnswerChange={handleRoutineAnswerChange}
            />
          )}
          <ChoiceOptions question={quizQuestion} value={quizAnswerInput} onPick={handleRoutineAnswerChange} disabled={loading || Boolean(quizLastResult)} surface={familyActive ? 'paper' : 'default'} />
          {familyActive && !practice && !quizLastResult && parseChoices(quizQuestion) === null && quizConceptId.current === 'frac.ops.compare' && (
            <div className="mb-3 flex justify-center gap-3" role="group" aria-label="Choose comparison symbol" data-testid="quiz-compare-buttons">
              {(['<', '=', '>'] as const).map(sym => {
                const active = quizAnswerInput.trim() === sym
                return (
                  <button
                    key={sym}
                    type="button"
                    disabled={loading}
                    aria-pressed={active}
                    onClick={() => handleRoutineAnswerChange(sym)}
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
          {note && <p ref={familyActive ? revealAnswerNotice : undefined} role={uncertainSubmit ? 'alert' : 'status'} className={familyActive ? checkStyles.notice : 'mb-3'}>{note}</p>}
          {uncertainSubmit && quizWorkId && (
            <div className="mb-3">
              <button
                type="button"
                disabled={loading}
                onClick={() => { void resumeSession(quizSessionId.current) }}
                className={familyActive
                  ? checkStyles.secondaryButton
                  : 'border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-6 font-medium text-sm disabled:opacity-50'}
              >
                Check saved progress
              </button>
            </div>
          )}
          {practice && <LanternClue {...practice} />}
          {practice?.model ? (
            <button
              type="button"
              disabled={routineActionsLocked}
              onClick={() => void skipQuiz()}
              className={familyActive
                ? `${checkStyles.secondaryButton} min-h-12 w-full`
                : 'min-h-12 w-full sm:w-auto px-4 py-2 border border-mathua-blue text-sm text-center whitespace-normal break-words leading-snug disabled:opacity-50'}
            >
              Continue without scoring
            </button>
          ) : !quizLastResult ? (() => {
            const quizHasChoices = parseChoices(quizQuestion) !== null
            const quizCID = quizConceptId.current || ''
            const quizIsSlice2Interactive = familyActive && isSlice2InteractiveSubmission(quizCID, quizQuestion)
            const quizIsDivRemainder = familyActive && asksForQuotientAndRemainder(quizCID, quizQuestion)
            const familyWholeNumber = familyActive && !product && !quizHasChoices && !quizIsSlice2Interactive && !quizIsDivRemainder && answerFormat.inputMode === 'numeric' && (!quizCID.startsWith('frac.') || quizCID === 'frac.basics.parts') && !quizCID.startsWith('arith.dec.') && quizCID !== 'stat.data.line_plot'
            return (
            <>
              <div className={familyActive ? checkStyles.fieldSurface : undefined}>
              <form
                onSubmit={e => { e.preventDefault(); void submitQuizAnswerFn(false) }}
                className={familyActive ? checkStyles.answerForm : 'flex flex-col sm:flex-row gap-3 min-w-0'}
              >
                {!quizIsSlice2Interactive && (
                  <>
                    <label htmlFor="quiz-answer" className={familyActive ? checkStyles.scratchLabel : 'sr-only'}>
                      {product && practice ? 'Total lights' : familyActive ? 'Answer' : 'Your answer'}
                    </label>
                    <MathAnswerInput
                      id="quiz-answer"
                      value={quizAnswerInput}
                      onChange={handleRoutineAnswerChange}
                      onSubmit={() => void submitQuizAnswerFn(false)}
                      gradingType={quizGradingType.current}
                      conceptId={quizConceptId.current}
                      disabled={loading}
                      status={quizLastResult ? (quizLastResult.correct ? 'correct' : 'incorrect') : 'default'}
                      nativeNumber={product || familyWholeNumber || quizIsDivRemainder}
                      showPalette={!product && !familyActive}
                      inputMode={quizIsDivRemainder ? 'text' : product || familyWholeNumber ? 'numeric' : answerFormat.inputMode}
                      placeholder="Your answer..."
                      className={familyActive ? 'w-full' : 'sm:flex-1'}
                      focusRef={quizInputRef}
                    />
                  </>
                )}
                <button
                  type="submit"
                  disabled={!quizAnswerInput.trim() || routineActionsLocked}
                  className={familyActive
                    ? checkStyles.primaryButton
                    : 'border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-6 font-medium text-sm disabled:opacity-50 shrink-0 w-auto self-end sm:self-auto'}
                >
                  Check Answer
                </button>
              </form>
              {quizWorkId && (
                <div className="mt-2">
                  <div className={familyActive ? checkStyles.utilityRow : 'flex flex-wrap items-center justify-between gap-2'}>
                    <button
                      type="button"
                      aria-expanded={scratchOpen}
                      aria-controls="quiz-routine-scratch"
                      onClick={() => setScratchOpen(open => !open)}
                      className={familyActive
                        ? checkStyles.inlineAction
                        : 'font-mono text-xs text-mathua-secondary hover:text-mathua-blue underline underline-offset-2'}
                    >
                      {formatScratchToggleLabel(scratchOpen, quizScratch, routineSaveStatus, routineInitialPending)}
                    </button>
                    <span role="status" aria-live="polite" className={familyActive ? checkStyles.statusText : 'font-mono text-[11px] text-mathua-muted'}>
                      {formatDraftStatus(routineSaveStatus)}
                    </span>
                  </div>
                  {scratchOpen && (
                    <div className="mt-2">
                      <label htmlFor="quiz-routine-scratch" className={familyActive ? checkStyles.scratchLabel : 'block font-mono text-[11px] text-mathua-muted mb-1'}>
                        Scratch work (optional, not graded)
                      </label>
                      <textarea
                        id="quiz-routine-scratch"
                        maxLength={MAX_QUIZ_SCRATCH_LEN}
                        rows={3}
                        value={quizScratch}
                        onChange={e => routineScratchUndo.recordChange(e.target.value)}
                        disabled={loading}
                        className={familyActive
                          ? undefined
                          : 'w-full border border-mathua-border bg-mathua-code p-2 font-mono text-sm text-mathua-primary'}
                      />
                      <ScratchActions
                        hasText={Boolean(quizScratch)}
                        canUndo={routineScratchUndo.canUndo}
                        disabled={loading}
                        onClear={routineScratchUndo.clear}
                        onUndo={routineScratchUndo.undo}
                      />
                    </div>
                  )}
                </div>
              )}
              </div>
              <div className={familyActive ? checkStyles.utilityRow : 'mt-2 flex items-center justify-between gap-2'}>
                <p className={familyActive ? checkStyles.hintText : 'font-mono text-[11px] text-mathua-muted'}>
                  {product ? (practice ? 'Enter the total number of lights.' : 'Enter a number.') : familyActive && quizHasChoices ? 'Tap an option or type its letter.' : quizIsSlice2Interactive && quizCID === 'stat.data.line_plot' ? 'Tap tick columns to place one X for each measurement, then press Check Answer.' : quizIsSlice2Interactive && quizCID === 'geo.basic.angle_measure' ? 'Align the yellow ray with the requested degree mark on the protractor, then press Check Answer.' : quizIsDivRemainder ? QUOTIENT_REMAINDER_HINT : familyActive ? familyAnswerHint(quizCID, quizQuestion, familyWholeNumber ? 'Enter one whole number.' : answerFormat.hint) : answerFormat.hint}
                </p>
                {!practice && (
                  <button
                    type="button"
                    onClick={() => { void submitQuizAnswerFn(true) }}
                    disabled={routineActionsLocked}
                    className={familyActive
                      ? checkStyles.inlineAction
                      : 'shrink-0 font-mono text-[11px] text-mathua-muted hover:text-mathua-red underline underline-offset-2 disabled:opacity-50'}
                  >
                    I don&apos;t know
                  </button>
                )}
              </div>
              {product && !practice && (
                <button
                  type="button"
                  className={familyActive
                    ? `${checkStyles.secondaryButton} mt-3`
                    : 'mt-3 px-4 min-h-12 py-2 rounded-lg border border-mathua-blue text-mathua-blue disabled:opacity-50'}
                  disabled={routineActionsLocked}
                  onClick={() => void submitQuizAnswerFn(false, true)}
                >
                  Show a clue and switch to practice
                </button>
              )}
              <div className="mt-2 flex justify-end">
                <ReportButton
                  key={`quiz-${quizCount}-${(product && quizWorkId) || quizAttemptId.current || quizQuestion}`}
                  conceptId={quizConceptId.current}
                  kind="question"
                  question={quizQuestion}
                  source="quiz"
                  sessionId={quizSessionId.current}
                  attemptId={product && quizWorkId ? quizWorkId : quizAttemptId.current}
                  answerGiven={quizAnswerInput}
                  gradingType={quizGradingType.current || undefined}
                  answerHint={answerFormat.hint}
                  answerInputMode={answerFormat.inputMode}
                  onHeld={family && !practice ? handleRoutineHeld : undefined}
                />
              </div>
            </>
            )
          })() : (
            <div className={familyActive ? `${checkStyles.feedbackBox} ${quizLastResult.correct ? `${checkStyles.feedbackCorrect}${quizLastResult.justConfirmed ? ` ${checkStyles.feedbackShimmer}` : ''}` : checkStyles.feedbackMissed}` : 'animate-fadeIn'}>
              <p className={familyActive ? checkStyles.feedbackHeading : `text-base font-medium mb-2 ${quizLastResult.correct ? 'text-mathua-green' : 'text-mathua-red'}`}>
                {quizLastResult.dontKnow
                  ? 'No answer'
                  : quizLastResult.correct
                    ? '✓ Correct!'
                    : familyActive
                      ? 'Let’s look at this one'
                      : '✗ Not quite'}
              </p>
              {familyActive && !quizLastResult.dontKnow && quizLastResult.correct && (
                <p className={checkStyles.encouragement} data-testid="quiz-encouragement">
                  You did that on your own.
                </p>
              )}
              {/* Assessment state, and nothing else. This used to render the served worked
                  solution and a one-sentence diagnosis on both verdicts; the diagnosis was
                  answer-revealing on its own ("you are exactly one away"), and the solution
                  handed over the answer mid-test, so the remaining questions measured whether
                  the learner had read it rather than what they knew. Instruction lives in Learn,
                  reached deliberately, one concept at a time. */}
              {(!familyActive || !quizLastResult.correct || !repeatsVerdict(quizLastResult.feedback, true)) && (
                <KatexContent className={familyActive ? 'text-[#172843] text-base' : 'text-mathua-secondary text-sm'}>{quizLastResult.feedback}</KatexContent>
              )}
              {/* No Learn link between questions. The quiz is an assessment too,
                  and the completion screen already lists the missed concepts
                  under "Focus next in Learn". Offering the lesson here would let
                  a learner leave the run and return with the answer. */}
              {!familyActive && (
                <XPAdjustmentNote
                  adjustment={quizLastResult.xpAdjustment}
                  note={quizLastResult.xpNote}
                  source={quizLastResult.xpSource}
                  className="mt-3"
                />
              )}
            </div>
          )}
        </div>

        {submitError ? (
          <div className="mb-6">
            <SubmitErrorBlock
              error={submitError}
              onRetry={() => { void submitQuizAnswerFn(false) }}
              onSkip={skipQuiz}
              skipsLeft={MAX_SKIPS - skipCount}
              onRestart={restartQuiz}
              restartLabel="Restart quiz"
              retrying={loading}
            />
          </div>
        ) : quizLastResult && !finished ? (
          <div className={familyActive ? checkStyles.nextWrap : 'mb-6 text-center'}>
            {familyActive && studyTimer.targetReached && (
              <StudyBlockPauseBanner onPause={() => studyTimer.markDoneToday()} />
            )}
            <button
              type="button"
              ref={focusClearOfTabs}
              onClick={goNextQuiz}
              className={familyActive
                ? `clear-of-tabs ${checkStyles.primaryButton}`
                : 'clear-of-tabs border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 font-medium text-sm shrink-0'}
            >
              Next →
            </button>
          </div>
        ) : quizLastResult && finished ? (
          familyActive ? (
            <div className={checkStyles.nextWrap}>
              <button
                type="button"
                ref={focusClearOfTabs}
                onClick={() => {
                  if (studyTimer.checkTargetReachedNow()) {
                    setQuizBlockEnding({ open: true, highlight: studyTimer.readHighlight() })
                  } else {
                    setQuizBlockEnding({ open: false, highlight: null })
                  }
                  setPhase('done')
                }}
                className={`clear-of-tabs ${checkStyles.primaryButton}`}
              >
                Continue →
              </button>
            </div>
          ) : (
            <div className="mb-6 text-center text-mathua-muted text-xs font-mono">
              Wrapping up…
            </div>
          )
        ) : null}
      </div>
    </>
  )
}


function LanternClue({ rows, columns, model }: ProductPractice) {
  const height = model ? (rows * columns > 36 ? 3 : 2) : rows
  const width = model ? (rows * columns > 36 ? 12 : 6) : columns
  const ones = width === 6 ? 1 : width % 10
  const tens = width - ones
  const promptText = model
    ? (width === 6
      ? '2 × 5 = 10 and 2 × 1 = 2. Together, 10 + 2 = 12 lights.'
      : '3 × 10 = 30 and 3 × 2 = 6. Together, 30 + 6 = 36 lights.')
    : ones
      ? `Find ${height} × ${tens} and ${height} × ${ones}. Add the two groups. How many lights altogether?`
      : `Each row has ${tens / 10} ${tens === 10 ? 'ten' : 'tens'}. Count ${height} rows. How many lights altogether?`
  const spokenSummary = `${height} rows of ${width} lights. ${promptText}`

  return (
    <section aria-label="Lantern practice" className={checkStyles.clueBox}>
      <h3 className={checkStyles.clueTitle}>
        {model ? 'Let’s look at a smaller wall.' : 'Let’s practice together.'}
      </h3>
      <p className={checkStyles.clueSub}>
        {model ? `${height} rows of ${width} lights.` : `${columns} × ${rows} is ${rows} rows of ${columns} lights. This is unscored.`}
      </p>
      <div className={checkStyles.clueArray}>
        <LightArray
          rows={height}
          width={width}
          splitTens={tens}
          showLegend
          interactive={!model}
        />
      </div>
      <p className={checkStyles.clueCopy}>
        Each row has <strong>{tens} blue circles</strong>
        {ones > 0 && <> and <strong>{ones} amber {ones === 1 ? 'diamond' : 'diamonds'}</strong></>}.
      </p>
      <p className={checkStyles.clueCopy}>{promptText}</p>
      <div className="mt-2">
        <ReadAloudButton text={spokenSummary} />
      </div>
    </section>
  )
}
