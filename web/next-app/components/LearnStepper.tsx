'use client'

import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import dynamic from 'next/dynamic'
import type { LanternPage } from '../lib/api'
import KatexContent from './KatexContent'
import XPAdjustmentNote from './XPAdjustmentNote'
import XPTaskSummary from './XPTaskSummary'
import LessonDiagram from './LessonDiagram'
import LessonAssets from './LessonAssets'

// The visualization subsystem is fetched only for a step that names one. Without
// this, every lesson would download the dispatcher, the schemas and the frame for
// a figure it does not have.
const LanternLesson = dynamic(() => import('./LanternLesson'))
const VisualFigure = dynamic(() => import('./visual/VisualFigure'), { ssr: false })
import ChoiceOptions from './ChoiceOptions'
import FractionPracticeVisual, { parseComparePrompt, sanitizeCompareBarsDraft, sanitizeStripDraft } from './grade4/FractionPracticeVisual'
import PlaceValuePracticeVisual, { parseRoundThousandsPrompt, sanitizeRoundLineDraft, sanitizeSubZerosDraft } from './grade4/PlaceValuePracticeVisual'
import MultiplicationPracticeVisual, { parseMultTriplePrompt } from './grade4/MultiplicationPracticeVisual'
import DivisionMixedPracticeVisual, { MixedNumberPrediction, parseDivLongPrompt, parseMixedSubPrompt } from './grade4/DivisionMixedPracticeVisual'
import OAPracticeVisual from './grade4/OAPracticeVisual'
import { LessonBoxes, sameScratchBoxes, scratchBoxDraft, type BoxUpdate } from './grade4/lessonBoxes'
import Slice2PracticeVisual, { isSlice2InteractiveSubmission, questionExceedsTwoWholes, sanitizeHundredGridDraft, sanitizeMeasureDraft } from './grade4/Slice2PracticeVisual'
import AdaptiveReteachPanel from './grade4/AdaptiveReteachPanel'
import { stepByStepSubgoal } from '../lib/grade4AdaptiveReteach'
import { parseChoices, problemStem, repeatsVerdict, stemWithoutChoices, substantiveGraderFeedback } from '../lib/choices'
import ConceptReference from './ConceptReference'
import PrerequisitePanel from './PrerequisitePanel'
import { familyPauseActive, getLessonKPs, getLessonPractice, getLessonReadiness, getNext, submitStudyAnswer, getProgress, getErrorStatus, getTopicLockedPrerequisites, isFamilyCooldownError, isFamilyPausedError, getLessonState, saveLessonState, clearLessonState, type EligibilityPrereq, type Grade4LessonState, type Grade4VisualDraft, type KpInfo, type PracticeQuestion, type ReadinessRes, type ConceptProgress } from '../lib/api'
import ReportButton from './ReportButton'
import { getGuestId, getToken, getUserInfo } from '../lib/auth'
import { upcomingLocked, hrefConceptId, type Shelf, type LockedSuccessor } from '../lib/nextUp'
import { backTarget, learnConceptPath, pushReturn, studyConceptPath, withReturnStack, type ReturnEntry } from '../lib/learnReturn'
import { fetchShelf } from '../lib/recommendations'
import { REQUIRED_IN_A_ROW } from '../lib/progression'
import { revealAnswerNotice, startAtQuestion } from '../lib/focusClearOfTabs'
import { familyAnswerHint, formatForGradingType, formatForQuestion, incompleteAnswerGuidance, asksForQuotientAndRemainder, QUOTIENT_REMAINDER_HINT, type AnswerFormat } from '../lib/answerFormat'
import { countsAsMastered } from '../lib/progress'
import { skyCheckGuide } from '../lib/nightfallSky'
import { playCorrectAnswerSound } from '../lib/nightfallSound'
import {
  justFinishedLesson,
  pickLessonEncouragement,
  recordAccomplishment,
  recordStudySessionEvent,
  useStudyBlockTimer,
} from '../lib/nightfallStudyBlock'
import { Observatory } from './nightfall/Observatory'
import StudyBlockEndingCard from './nightfall/StudyBlockEndingCard'
import studyBlockStyles from './nightfall/StudyBlockEndingCard.module.css'
import { cueForSpeech, ReadAloudButton } from './nightfall/LessonTools'
import { Scratch } from './nightfall/Scratch'
import { MathAnswerInput, type MathFocusHandle } from './math/MathInput'
import { conceptDisplayLabel, concepts } from '../lib/conceptData'

function lessonScratchItem(conceptId: string, kpIndex: number, question: string): string {
  // Dual 32-bit FNV-1a hash keeps the key strictly ASCII, unique across the
  // full prompt (avoiding shared-prefix collisions) and well under the
  // server's 144-byte UTF-8 ceiling.
  let h1 = 0x811c9dc5
  let h2 = 0x050c5d1f
  for (let i = 0; i < question.length; i++) {
    const c = question.charCodeAt(i)
    h1 = Math.imul(h1 ^ c, 0x01000193)
    h2 = Math.imul(h2 ^ (c + i), 0x85ebca6b)
  }
  const hex = ((h1 >>> 0).toString(16).padStart(8, '0')) + ((h2 >>> 0).toString(16).padStart(8, '0'))
  return `${conceptId.slice(0, 80)}|${kpIndex}|${hex}`
}

// Append-only learning feed: intro once, then each submit locks its card and
// the next question opens below. Scrollback IS the performance history, 
// there are no gating buttons between questions and no pre-answer hints.
// Post-mistake explanations render inline in the locked card.
interface QEntry {
  key: number
  kind: 'q'
  kpIndex: number
  q: PracticeQuestion
  answer: string
  visualDraft?: Grade4VisualDraft
  // After checking, the learner can try shading again without revising the submitted model.
  cueId?: string
  cueBars?: Grade4VisualDraft | null
  resumedDraft?: boolean
  checking: boolean
  error?: string
  blockedPrerequisiteIds?: string[]
  blockedPrerequisites?: EligibilityPrereq[]
  servedAt: number
  feedback: { correct: boolean; text: string; expected: string; diagnosis?: string; graderFeedback?: string; encouragement?: string; justConfirmed?: boolean; consecutiveMiss?: number; xp: number; xpAdjustment?: number; xpNote?: string; xpSource?: string } | null
}

type Entry =
  | { key: number; kind: 'intro'; kpIndex: number }
  | QEntry
  | { key: number; kind: 'kpdiv'; kpIndex: number; introducing?: boolean; attempted?: boolean; reference?: boolean }
  | { key: number; kind: 'halt'; kpIndex: number }
  | { key: number; kind: 'prereq_gate'; blockedPrerequisiteIds: string[]; blockedPrerequisites?: EligibilityPrereq[] }
  | { key: number; kind: 'cooldown'; nextHref?: string; nextLabel?: string }
  | {
      key: number
      kind: 'study_block_end'
      highlight: string | null
      resumeAction: 'done' | 'advance' | 'continue'
      fromEntry?: QEntry
      nextDiff?: number
      retryFocus?: string
      hadHalt?: boolean
      doneNote?: string
    }
  | { key: number; kind: 'done'; note?: string }

interface Props {
  conceptId: string
  lanternWall?: boolean
  /**
   * The chain of pages the learner came through, most-recent-first (`/learn?concept=X`,
   * `/study?concept=Y`). Carried in the URL so a navigation does not strand it.
   */
  returnStack?: ReturnEntry[]
}

let keySeq = 1
const nextKey = () => keySeq++

// The scheduler's state word for a stored status, used only by the legacy fallback below. An
// unrecognised or missing status becomes '', which `PrerequisitePanel` renders as "Not started".
function prereqStateFromStatus(status: string | undefined): string {
  switch ((status ?? '').toUpperCase()) {
    case 'UNSEEN':
      return 'unlocked'
    case 'LEARNING':
    case 'PRACTICING':
      return 'in_progress'
    case 'MASTERED':
      return 'mastered'
    case 'DECAYING':
      return 'due_for_review'
    default:
      return ''
  }
}

// Shelf re-fetch budget on the done card: past this the failure branch
// (Practice again + Back to Profile) renders instead of a stale spinner.
const SHELF_TIMEOUT_MS = 8000

const FAMILY_LESSON_STATE_PREFIX = 'mathua_g4_lesson_state:'
const FAMILY_LESSON_SEQ_PREFIX = 'mathua_g4_lesson_seq:'

function familyLessonOwner(): string {
  try {
    if (getToken()) return getUserInfo()?.student_id?.trim() || ''
    return getGuestId()?.trim() || ''
  } catch {
    return ''
  }
}

function localLessonKey(conceptId: string): string {
  const owner = familyLessonOwner()
  return owner ? `${FAMILY_LESSON_STATE_PREFIX}${owner}:${conceptId}` : ''
}

function localLessonSeqKey(): string {
  const owner = familyLessonOwner()
  return owner ? `${FAMILY_LESSON_SEQ_PREFIX}${owner}` : ''
}

function readSharedLessonSeq(): number {
  const key = localLessonSeqKey()
  if (!key) return 0
  try {
    const raw = localStorage.getItem(key)
    const parsed = raw ? Number.parseInt(raw, 10) : 0
    return Number.isFinite(parsed) && parsed > 0 ? parsed : 0
  } catch {
    return 0
  }
}

function syncSharedLessonSeq(minValue: number): number {
  const next = Math.max(readSharedLessonSeq(), Number.isFinite(minValue) && minValue > 0 ? Math.floor(minValue) : 0)
  const key = localLessonSeqKey()
  if (key && next > 0) {
    try {
      localStorage.setItem(key, String(next))
    } catch { /* storage unavailable */ }
  }
  return next
}

function nextSharedLessonSeq(localCurrent: number): number {
  const next = Math.max(readSharedLessonSeq(), Number.isFinite(localCurrent) && localCurrent > 0 ? Math.floor(localCurrent) : 0) + 1
  const key = localLessonSeqKey()
  if (key) {
    try {
      localStorage.setItem(key, String(next))
    } catch { /* storage unavailable */ }
  }
  return next
}

function sanitizePendingQuestion(q?: PracticeQuestion | null): PracticeQuestion | undefined {
  if (!q || typeof q.question !== 'string' || !q.question.trim()) return undefined
  return {
    question: q.question,
    answer_hint: q.answer_hint,
    answer_input_mode: q.answer_input_mode,
  }
}

function sanitizeBookmarkVisualDraft(
  conceptId: string,
  pendingQuestion: PracticeQuestion | undefined,
  draft?: Partial<Grade4VisualDraft> | null,
): Grade4VisualDraft | undefined {
  if (!pendingQuestion) return undefined
  if (conceptId === 'arith.dec.add') {
    if (questionExceedsTwoWholes(pendingQuestion.question)) return undefined
    return sanitizeHundredGridDraft(draft)
  }
  if (conceptId === 'frac.basics.equivalent') {
    return sanitizeStripDraft(pendingQuestion.question, draft)
  }
  if (conceptId === 'frac.ops.compare') {
    return sanitizeCompareBarsDraft(pendingQuestion.question, draft)
  }
  if (conceptId === 'arith.sub.zeros') {
    return sanitizeSubZerosDraft(pendingQuestion.question, draft)
  }
  if (conceptId === 'arith.round.thousands') {
    return sanitizeRoundLineDraft(pendingQuestion.question, draft)
  }
  if (conceptId === 'geo.basic.angle_measure') {
    return sanitizeMeasureDraft(pendingQuestion.question, draft)
  }
  return scratchBoxDraft(conceptId, draft?.scratch_boxes)
}

function visualDraftEqual(a?: Grade4VisualDraft, b?: Grade4VisualDraft): boolean {
  if (!a && !b) return true
  if (!a || !b) return false
  return (a.tenths ?? 0) === (b.tenths ?? 0)
    && (a.hundredths ?? 0) === (b.hundredths ?? 0)
    && Boolean(a.show_second_whole) === Boolean(b.show_second_whole)
    && (a.compare_left ?? 0) === (b.compare_left ?? 0)
    && (a.compare_right ?? 0) === (b.compare_right ?? 0)
    && (a.sub_trade_th ?? 0) === (b.sub_trade_th ?? 0)
    && (a.sub_trade_h ?? 0) === (b.sub_trade_h ?? 0)
    && (a.sub_trade_t ?? 0) === (b.sub_trade_t ?? 0)
    && a.round_region === b.round_region
    && a.strip_parts === b.strip_parts
    && a.protractor_rotation === b.protractor_rotation
    && sameScratchBoxes(a.scratch_boxes, b.scratch_boxes)
}

type LocalFeedback = { kpIndex?: number; correct?: boolean; consecutiveMiss?: number; question: string; answer: string; text: string; expected: string; diagnosis: string; model?: Grade4VisualDraft; cueId?: string }

// Only accept a role for the section that served it. The answer response
// identifies the decision after grading, including on an idempotent replay.
const PRACTICE_ROLES: Record<string, readonly string[]> = {
  'arith.place.tens#0': ['place_tens_named', 'place_tens_other'],
  'arith.place.hundreds#0': ['place_hundreds_named', 'place_hundreds_tens', 'place_hundreds_ones'],
  'arith.place.thousands#0': ['place_thousands_named', 'place_thousands_hundreds', 'place_thousands_tens', 'place_thousands_ones'],
  'arith.place.thousands#1': ['place_thousands_ratio_10', 'place_thousands_ratio_100', 'place_thousands_ratio_1000', 'place_thousands_ten_times_val'],
  'arith.place.millions#0': [
    'place_millions_named',
    'place_millions_hundred_thousands',
    'place_millions_ten_thousands',
    'place_millions_thousands',
    'place_millions_hundreds',
    'place_millions_tens',
    'place_millions_ones',
  ],
  'arith.mult.tables#0': ['mult_tables_upper', 'mult_tables_lower'],
  'arith.div.concept#0': ['div_sharing_unit', 'div_sharing_calc'],
  'arith.div.concept#1': ['div_grouping_unit', 'div_grouping_calc'],
  'frac.basics.parts#0': ['frac_parts_numerator', 'frac_parts_denominator'],
  'frac.ops.compare#0': ['frac_compare_contrast'],
  'frac.ops.compare#1': ['compare_reason', 'whole_size', 'whole_unknown'],
  'frac.ops.benchmark#0': ['frac_benchmark_contrast'],
  'geo.basic.angles#1': ['turn_fixed', 'turn_wider', 'turn_closer'],
  'geo.basic.angle_measure#0': ['measure_protractor', 'sketch_protractor'],
  'arith.time.elapsed#1': ['start_time', 'finish_time'],
  'arith.money.change#1': ['two_prices'],
  'geo.quad.perimeter#0': ['perimeter_side'],
  'geo.quad.area#1': ['area_side', 'compare_areas', 'compare_perimeters', 'l_shape'],
  'prealg.measure.convert#2': ['word_add', 'word_sub'],
  'stat.data.line_plot#1': ['range_sum', 'range_diff'],
  'stat.data.line_plot#2': ['two_stack_sum', 'two_stack_diff'],
  'stat.data.line_plot#3': ['build_whole_plot', 'bar_graph', 'survey_question'],
  'arith.order_ops.basic#0': ['precedence'],
  'arith.div.interpret_remainder#1': ['exact_fit', 'extra_group'],
  'arith.word.comparison#0': ['mult_larger', 'add_larger'],
  'arith.word.comparison#1': ['find_mult', 'find_smaller', 'add_diff', 'add_smaller'],
  'arith.word.comparison#2': ['large_mult', 'large_div', 'total_both'],
  'arith.word.multi_step#0': ['mul_sub', 'mul_add', 'add_mul', 'two_mul_add'],
  'arith.word.multi_step#1': ['crates_exact', 'crates_extra', 'sub_div_exact', 'mul_div_exact'],
  'arith.word.multi_step#2': ['amount_left', 'amount_used', 'share_less', 'share_more'],
  'arith.word.multi_step#3': ['each_plus', 'each_minus', 'total_plus', 'total_minus'],
}

function practiceRole(value: unknown, conceptId?: string, kpIndex?: number): string | undefined {
  if (typeof value !== 'string' || !conceptId || kpIndex == null) return undefined
  return PRACTICE_ROLES[`${conceptId}#${kpIndex}`]?.includes(value) ? value : undefined
}

const VALID_RETRY_FOCUSES = new Set([
  'same_numerator',
  'midpoint_tie',
  'interior_zero',
  'quotient_zero',
  'borrow_whole',
  'non_unit_circle_turn',
  'non_unit_circle_turn_reverse',
  'left_of_1',
  'ones_contrast',
  'parity_contrast',
  'inclusive_multiple',
  'multiple_list',
  'square_factors',
  'factor_contrast',
  'regroup',
  'dec_line_tenths',
  'dec_line_tenths_nonzero',
  'dec_line_hundredths',
  'dec_line_hundredths_nonzero',
  'dec_count_hundredths',
  'dec_count_tenths',
  'dec_write_decimal',
  'dec_write_fraction',
  'dec_rename_to_tenths',
  'dec_rename_to_hundredths',
  'frac_word_missing',
  'frac_word_join',
])

const GROUP_B_DECISION_FOCUSES = new Set([
  'dec_line_tenths',
  'dec_line_tenths_nonzero',
  'dec_line_hundredths',
  'dec_line_hundredths_nonzero',
  'dec_count_hundredths',
  'dec_count_tenths',
  'dec_write_decimal',
  'dec_write_fraction',
  'dec_rename_to_tenths',
  'dec_rename_to_hundredths',
  'frac_word_missing',
  'frac_word_join',
])

function isGroupBDecisionFocus(value?: string): boolean {
  return !!value && GROUP_B_DECISION_FOCUSES.has(value)
}

function groupBDecisionFocusForQuestion(conceptId: string, kpIndex: number, question: string): string | undefined {
  if (conceptId === 'arith.dec.intro' && kpIndex === 0) {
    if (/as a decimal\./i.test(question)) return 'dec_write_decimal'
    if (/as a (?:fraction|mixed number)\./i.test(question)) return 'dec_write_fraction'
    return undefined
  }
  if (conceptId === 'arith.dec.intro' && kpIndex === 1) {
    const hundLine = question.match(/A number line from (\d+)\.(\d+) to \d+\.\d+ is split into 10 equal hundredths steps/i)
    if (hundLine) return (Number(hundLine[1]) > 0 || Number(hundLine[2]) > 0) ? 'dec_line_hundredths_nonzero' : 'dec_line_hundredths'
    const tenthLine = question.match(/A number line from (\d+) to \d+ is split into 10 equal tenths/i)
    if (tenthLine) return Number(tenthLine[1]) > 0 ? 'dec_line_tenths_nonzero' : 'dec_line_tenths'
    if (/How many hundredths equal 0\.\d+\?/i.test(question)) return 'dec_count_hundredths'
    if (/How many tenths equal 0\.\d+0\?/i.test(question)) return 'dec_count_tenths'
    return undefined
  }
  if (conceptId === 'arith.dec.add' && kpIndex === 0) {
    if (/with denominator 10\./i.test(question)) return 'dec_rename_to_tenths'
    if (/with denominator 100\./i.test(question)) return 'dec_rename_to_hundredths'
    return undefined
  }
  if (conceptId === 'frac.add.same' && kpIndex === 2) {
    if (/How many more /i.test(question)) return 'frac_word_missing'
    if (/(?:in all\?|combined length|altogether\?)/i.test(question)) return 'frac_word_join'
    return undefined
  }
  return undefined
}

function groupBDecisionMatchesFocus(conceptId: string, kpIndex: number, focus: string, question: string): boolean {
  const detected = groupBDecisionFocusForQuestion(conceptId, kpIndex, question)
  if (!detected) return false
  if (focus === 'dec_line_tenths') return detected === 'dec_line_tenths' || detected === 'dec_line_tenths_nonzero'
  if (focus === 'dec_line_hundredths') return detected === 'dec_line_hundredths' || detected === 'dec_line_hundredths_nonzero'
  return detected === focus
}

function sanitizeRetryFocus(value: unknown, answered: number, correct: number, conceptId?: string, kpIndex?: number): string | undefined {
  if (typeof value !== 'string') return undefined
  const trimmed = value.trim()
  if (answered <= 0 || answered <= correct) return undefined
  if (practiceRole(trimmed, conceptId, kpIndex)) return trimmed
  if (!trimmed || !VALID_RETRY_FOCUSES.has(trimmed)) return undefined
  if (trimmed === 'parity_contrast' && (conceptId !== 'arith.factor.even_odd' || kpIndex == null || kpIndex < 0 || kpIndex > 2)) return undefined
  if (trimmed === 'ones_contrast' && (conceptId !== 'arith.factor.even_odd' || kpIndex !== 0)) return undefined
  if (trimmed === 'inclusive_multiple' && (conceptId !== 'arith.factor.multiple' || kpIndex !== 0)) return undefined
  if (trimmed === 'multiple_list' && (conceptId !== 'arith.factor.multiple' || kpIndex !== 1)) return undefined
  if (trimmed === 'square_factors' && (conceptId !== 'arith.factor.find' || kpIndex !== 0)) return undefined
  if (trimmed === 'factor_contrast' && (conceptId !== 'arith.factor.multiple' || kpIndex !== 1)) return undefined
  if ((trimmed === 'dec_write_decimal' || trimmed === 'dec_write_fraction') && (conceptId !== 'arith.dec.intro' || kpIndex !== 0)) return undefined
  if ((trimmed.startsWith('dec_line_') || trimmed.startsWith('dec_count_')) && (conceptId !== 'arith.dec.intro' || kpIndex !== 1)) return undefined
  if ((trimmed === 'dec_rename_to_tenths' || trimmed === 'dec_rename_to_hundredths') && (conceptId !== 'arith.dec.add' || kpIndex !== 0)) return undefined
  if ((trimmed === 'frac_word_missing' || trimmed === 'frac_word_join') && (conceptId !== 'frac.add.same' || kpIndex !== 2)) return undefined
  if (trimmed === 'regroup' && conceptId === 'arith.add.four_digit' && kpIndex === 2) return undefined
  return trimmed
}

const GRADE4_UPPER_TIERED_CONCEPTS = new Set([
  'arith.mult.two_by_two',
  'arith.compare.whole',
  'frac.basics.equivalent',
  'arith.div.interpret_remainder',
])

function subgoalSentence(value?: string): string {
  const step = value?.trim() ?? ''
  return step && !/[.!?…]$/.test(step) ? step + '.' : step
}

function normalizeSectionMisses(value: unknown, answered: number, correct: number, consecutive: number): number {
  if (consecutive > 0 || typeof value !== 'number' || !Number.isFinite(value) || value <= 0) return 0
  const maxMisses = Math.max(0, answered - correct)
  return Math.min(Math.floor(value), maxMisses)
}

function secondPracticeDecision(conceptId: string, kpIndex: number, streak?: number) {
  if (process.env.MATHUA_GRADE4 !== '1' || streak !== 1) return undefined
  if (kpIndex === 0 && (conceptId === 'arith.place.tens' || conceptId === 'arith.place.hundreds' || conceptId === 'arith.place.thousands' || conceptId === 'arith.place.millions')) {
    return 'place_contrast'
  }
  if (conceptId === 'arith.place.thousands' && kpIndex === 1) {
    return 'place_contrast'
  }
  if (conceptId === 'arith.div.concept' && (kpIndex === 0 || kpIndex === 1)) return 'div_contrast'
  if (kpIndex === 0 && (conceptId === 'arith.add.carry' || conceptId === 'arith.add.triple' || conceptId === 'arith.sub.borrow')) {
    return 'regroup_contrast'
  }
  if (conceptId === 'arith.add.four_digit' && kpIndex === 1) return 'trade_contrast'
  if (conceptId === 'arith.div.remainder' && kpIndex === 0) return 'remainder_contrast'
  if (conceptId === 'geo.basic.angles' && (kpIndex === 1 || kpIndex === 2)) return 'angle_contrast'
  if (conceptId === 'geo.basic.angle_measure' && kpIndex === 0) return 'angle_contrast'
  if (
    (conceptId === 'frac.ops.compare' && kpIndex === 0) ||
    (conceptId === 'arith.dec.compare' && kpIndex >= 0 && kpIndex <= 2) ||
    (conceptId === 'frac.ops.benchmark' && kpIndex === 0) ||
    (conceptId === 'arith.div.interpret_remainder' && kpIndex === 1) ||
    (conceptId === 'arith.order_ops.basic' && kpIndex === 0) ||
    (conceptId === 'arith.factor.even_odd' && kpIndex === 0)
  ) {
    return 'shortcut_contrast'
  }
  return undefined
}

function promptNeedsRegroup(conceptId: string, question: string): boolean {
  if (conceptId === 'arith.add.carry' || conceptId === 'arith.add.triple' || conceptId === 'arith.add.four_digit') {
    if (/round each number|about how much/i.test(question)) return false
    const m = question.match(/([\d,]+)\s*\+\s*([\d,]+)/)
    if (!m) return false
    let a = Number(m[1].replace(/,/g, ''))
    let b = Number(m[2].replace(/,/g, ''))
    if (!Number.isFinite(a) || !Number.isFinite(b) || a <= 0 || b <= 0) return false
    while (a > 0 || b > 0) {
      if ((a % 10) + (b % 10) >= 10) return true
      a = Math.floor(a / 10)
      b = Math.floor(b / 10)
    }
    return false
  }
  if (conceptId === 'arith.sub.borrow') {
    const m = question.match(/([\d,]+)\s*[-−]\s*([\d,]+)/)
    if (!m) return false
    let a = Number(m[1].replace(/,/g, ''))
    let b = Number(m[2].replace(/,/g, ''))
    if (!Number.isFinite(a) || !Number.isFinite(b) || a <= b || b <= 0) return false
    while (a > 0 || b > 0) {
      if ((a % 10) < (b % 10)) return true
      a = Math.floor(a / 10)
      b = Math.floor(b / 10)
    }
    return false
  }
  return false
}

// Keep the submitted diagram separate from the retry. Free-form scratch
// notes belong only to the active draft, never to the correction history.
function correctionModel(conceptId: string, question: string, draft?: Grade4VisualDraft) {
  if (!draft || draft.scratch_boxes) return undefined
  return sanitizeBookmarkVisualDraft(conceptId, { question }, draft)
}

function localFeedback(f: LocalFeedback | undefined, section: number, conceptId: string, legacyId: string): LocalFeedback | undefined {
  if (!f || typeof f.question !== 'string' || typeof f.answer !== 'string' ||
    typeof f.text !== 'string' || typeof f.expected !== 'string' || typeof f.diagnosis !== 'string') return undefined
  // Older bookmarks only kept responses from the current section.
  const kpIndex = f.kpIndex ?? section
  if (!Number.isInteger(kpIndex) || kpIndex < 0 || kpIndex > section) return undefined
  if (f.correct !== undefined && typeof f.correct !== 'boolean') return undefined
  if (f.consecutiveMiss !== undefined && (!Number.isInteger(f.consecutiveMiss) || f.consecutiveMiss < 0)) return undefined
  const { question, answer, text, expected, diagnosis, correct, consecutiveMiss } = f
  const model = correctionModel(conceptId, question, f.model)
  const cueId = conceptId === 'frac.ops.compare' && !correct
    ? (typeof f.cueId === 'string' && /^(?:legacy-)?\d+-\d+$/.test(f.cueId) ? f.cueId : legacyId)
    : undefined
  return { kpIndex, question, answer, text, expected, diagnosis, correct, consecutiveMiss, model, cueId }
}

interface LocalGrade4LessonState extends Grade4LessonState {
  local_dirty?: boolean
  // Display only. Never send a previous answer or explanation as a draft.
  correction?: LocalFeedback
  earlier?: LocalFeedback[]
}

function toServerLessonState(state: Grade4LessonState): Grade4LessonState {
  const pendingQuestion = sanitizePendingQuestion(state.pending_question)
  const draft = pendingQuestion && typeof state.draft === 'string' ? state.draft.slice(0, 200) : ''
  const visualDraft = sanitizeBookmarkVisualDraft(state.concept_id, pendingQuestion, state.visual_draft)
  const clientSeq = typeof state.client_seq === 'number' && state.client_seq > 0 ? Math.floor(state.client_seq) : undefined
  const sectionMisses = normalizeSectionMisses(state.section_misses, state.answered, state.correct, state.consecutive)
  const retryFocus = sanitizeRetryFocus(state.retry_focus, state.answered, state.correct, state.concept_id, state.kp_index)
  return {
    concept_id: state.concept_id,
    kp_index: state.kp_index,
    consecutive: state.consecutive,
    answered: state.answered,
    correct: state.correct,
    section_misses: sectionMisses || undefined,
    retry_focus: retryFocus,
    pending_question: pendingQuestion,
    draft: draft || undefined,
    visual_draft: visualDraft,
    client_seq: clientSeq,
  }
}

function readLocalLessonState(conceptId: string): LocalGrade4LessonState | null {
  const key = localLessonKey(conceptId)
  if (!key) return null
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<LocalGrade4LessonState>
    if (parsed.concept_id !== conceptId) return null
    const kpIndex = typeof parsed.kp_index === 'number' && parsed.kp_index >= 0 ? parsed.kp_index : 0
    const answered = typeof parsed.answered === 'number' && parsed.answered >= 0 ? parsed.answered : 0
    const correct = typeof parsed.correct === 'number' && parsed.correct >= 0 ? Math.min(parsed.correct, answered) : 0
    const consecutive = typeof parsed.consecutive === 'number' && parsed.consecutive >= 0 ? parsed.consecutive : 0
    const sectionMisses = normalizeSectionMisses(parsed.section_misses, answered, correct, consecutive)
    const retryFocus = sanitizeRetryFocus(parsed.retry_focus, answered, correct, conceptId, kpIndex)
    const pendingQuestion = sanitizePendingQuestion(parsed.pending_question)
    const hasDraft = pendingQuestion !== undefined && typeof parsed.draft === 'string'
    const draft = hasDraft ? (parsed.draft as string).slice(0, 200) : undefined
    const visualDraft = sanitizeBookmarkVisualDraft(conceptId, pendingQuestion, parsed.visual_draft)
    const clientSeq = typeof parsed.client_seq === 'number' && parsed.client_seq > 0 ? Math.floor(parsed.client_seq) : undefined
    if (kpIndex === 0 && answered === 0 && !pendingQuestion) return null
    return {
      concept_id: conceptId,
      kp_index: kpIndex,
      consecutive,
      answered,
      correct,
      section_misses: sectionMisses || undefined,
      retry_focus: retryFocus,
      pending_question: pendingQuestion,
      draft,
      visual_draft: visualDraft,
      client_seq: clientSeq,
      local_dirty: parsed.local_dirty === true,
      // Older corrections have no ID. Use their saved revision and slot
      // until the next ordinary draft write carries this ID forward.
      correction: localFeedback(parsed.correction, kpIndex, conceptId, `legacy-${clientSeq ?? 0}-0`),
      earlier: Array.isArray(parsed.earlier)
        ? parsed.earlier.slice(-5).map((item, i) =>
          localFeedback(item, kpIndex, conceptId, `legacy-${clientSeq ?? 0}-${i + 1}`),
        ).filter(item => item !== undefined)
        : undefined,
    }
  } catch {
    return null
  }
}

function writeLocalLessonState(state: Grade4LessonState, localDirty = false, correction?: LocalGrade4LessonState['correction']): void {
  const key = localLessonKey(state.concept_id)
  if (!key) return
  try {
    const pendingQuestion = sanitizePendingQuestion(state.pending_question)
    const visualDraft = sanitizeBookmarkVisualDraft(state.concept_id, pendingQuestion, state.visual_draft)
    const clientSeq = typeof state.client_seq === 'number' && state.client_seq > 0 ? Math.floor(state.client_seq) : undefined
    const sectionMisses = normalizeSectionMisses(state.section_misses, state.answered, state.correct, state.consecutive)
    const retryFocus = sanitizeRetryFocus(state.retry_focus, state.answered, state.correct, state.concept_id, state.kp_index)
    const previous = readLocalLessonState(state.concept_id)
    const sameStep = previous && previous.kp_index === state.kp_index &&
      previous.answered === state.answered && previous.correct === state.correct &&
      (!previous.pending_question || previous.pending_question.question === pendingQuestion?.question)
    const payload: LocalGrade4LessonState = {
      // Only append on a matching question's grade, never on a draft save.
      earlier: correction && previous?.correction && previous.kp_index === correction.kpIndex &&
        previous.answered + 1 === state.answered && previous.pending_question?.question === correction.question
        ? [...(previous.earlier ?? []), previous.correction].slice(-5)
        : sameStep ? previous.earlier : undefined,
      correction: correction ?? (sameStep ? previous.correction : undefined),
      concept_id: state.concept_id,
      kp_index: state.kp_index,
      consecutive: state.consecutive,
      answered: state.answered,
      correct: state.correct,
      section_misses: sectionMisses || undefined,
      retry_focus: retryFocus,
      pending_question: pendingQuestion,
      draft: pendingQuestion && typeof state.draft === 'string' ? state.draft.slice(0, 200) : undefined,
      visual_draft: visualDraft,
      client_seq: clientSeq,
      local_dirty: localDirty || undefined,
    }
    localStorage.setItem(key, JSON.stringify(payload))
  } catch { /* storage unavailable */ }
}

// Keep these display-only marks in this tab, separate from the active
// bookmark. Each miss gets its own key even when a calculation repeats.
// A reset is distinct from never editing the originally submitted bars.
function comparisonNotes(id: string | undefined, question: string, change?: Grade4VisualDraft | null) {
  if (!id) return undefined
  const owner = localLessonKey('frac.ops.compare')
  if (!owner) return undefined
  const key = owner + ':cue-bars'
  try {
    const notes = JSON.parse(sessionStorage.getItem(key) || '[]') as { id: string; question: string; bars: Grade4VisualDraft | null }[]
    if (change !== undefined) {
      const other = notes.filter(note => note.id !== id).slice(-5)
      sessionStorage.setItem(key, JSON.stringify([...other, { id, question, bars: change }]))
    }
    const saved = notes.find(note => note.id === id && note.question === question)
    if (saved?.bars === null) return null
    return sanitizeCompareBarsDraft(question, saved?.bars)
  } catch { return undefined }
}

// Disclosure is a tab preference for the current section, never evidence.
function sectionDisclosure(conceptId: string, section: number, kind: 'example' | 'steps', open?: boolean) {
  const ownerKey = localLessonKey(conceptId)
  if (!ownerKey) return false
  const key = ownerKey + ':' + kind
  try {
    if (open === true) sessionStorage.setItem(key, String(section))
    if (open === false) sessionStorage.removeItem(key)
    return sessionStorage.getItem(key) === String(section)
  } catch { return false }
}

// Preserve only the lesson IDs in this tab, tied to the exact bookmark the
// learner resumed. Neither the draft nor the link can override readiness.
function lessonTrail(conceptId: string, seq?: number, save?: string): string {
  const owner = localLessonKey(conceptId)
  if (!owner || !seq) return ''
  const key = owner + ':return'
  try {
    if (save !== undefined) {
      if (save) sessionStorage.setItem(key, seq + ':' + save)
      else sessionStorage.removeItem(key)
      return save
    }
    const value = sessionStorage.getItem(key) || ''
    const prefix = seq + ':'
    return value.startsWith(prefix) ? value.slice(prefix.length) : ''
  } catch { return '' }
}

function clearLocalLessonState(conceptId: string): void {
  sectionDisclosure(conceptId, 0, 'example', false)
  sectionDisclosure(conceptId, 0, 'steps', false)
  const key = localLessonKey(conceptId)
  if (!key) return
  try {
    localStorage.removeItem(key)
    sessionStorage.removeItem(key + ':return')
    sessionStorage.removeItem(key + ':cue-bars')
  } catch { /* storage unavailable */ }
}

const FAMILY_TABLES_DIAGRAM = {
  src: '/diagrams/arithmetic/mult-2-5-10-nightfall.svg',
  alt: 'Start at 0 on each number line. Ten jumps of 2 land on 2, 4, 6, 8, 10, 12, 14, 16, 18 and 20. Four jumps of 5 land on 5, 10, 15 and 20. Two jumps of 10 land on 10 and 20.',
  maxHeight: 480,
}

function catalogEntries() {
  return concepts.map(c => ({ id: c.id, label: c.label, prerequisites: c.prerequisites ?? [], avgTimeSeconds: c.mastery_threshold?.avg_time_seconds }))
}

// The done guard compares concept ids, never raw href strings: live URLs may
// carry &seed=/&difficulty=/&exclude= while the stepper still won't reset,
// so only a real concept change may render a navigating <Link>. Shared with
// Profile dedupe via lib/nextUp; re-exported under the guard's name for tests.
export { hrefConceptId as headConceptId }

export default function LearnStepper({ conceptId, lanternWall = false, returnStack: urlStack = [] }: Props) {
  const [savedTrail, setSavedTrail] = useState('')
  const urlTrail = urlStack.map(path => {
    const id = hrefConceptId(path)
    return id && path === learnConceptPath(id) && /^[a-z0-9_.]+$/.test(id) ? id : ''
  }).filter(Boolean).join(',')
  const trail = urlStack.length ? urlTrail : savedTrail
  const returnStack = urlStack.length ? urlStack : savedTrail.split(',')
    .filter(id => id !== conceptId && /^[a-z0-9_.]+$/.test(id)).map(learnConceptPath)
  const [entries, setEntries] = useState<Entry[]>([])
  const latestDraftsRef = useRef<Map<number, { answer: string; visualDraft?: Grade4VisualDraft }>>(new Map())
  const frozenAnswersRef = useRef<Map<number, string>>(new Map())
  const [kps, setKps] = useState<KpInfo[]>([])
  // The concept's own diagram. The KP endpoint has always returned it and the client has
  // always dropped it, so the one figure guaranteed to be relevant to the concept being
  // studied was the one figure /learn never showed.
  const [diagram, setDiagram] = useState<string | null>(null)
  const [diagramAlt, setDiagramAlt] = useState<string | null>(null)
  const [diagramMaxHeight, setDiagramMaxHeight] = useState<number | undefined>(undefined)
  const [kpIndex, setKpIndex] = useState(0)
  const [lantern, setLantern] = useState<LanternPage>()
  const [needsQuestion, setNeedsQuestion] = useState(false)
  const [roundFinishedAt, setRoundFinishedAt] = useState<string>()
  const [readiness, setReadiness] = useState<ReadinessRes | null>(null)
  // The server refused this topic because its prerequisites are unmet. The
  // practice endpoint enforces this; the UI renders the explanation so a locked
  // topic never looks like a broken page or an empty question set.
  const [ineligible, setIneligible] = useState<ReadinessRes | null>(null)
  const [bannerDismissed, setBannerDismissed] = useState(false)
  const [buffer, setBuffer] = useState<PracticeQuestion[]>([])
  // Counts for the header, per *concept*. Not per knowledge point: this used to reset on
  // every KP advance, so a learner three questions in with two correct saw "1/2 correct"
  // sitting next to "+3 XP", the XP sums every card in the feed while the count summed only
  // the current section. Two scopes on one line, and the count was the one that looked wrong.
  // Two numbers rather than an array because nothing else needed the answers themselves.
  const [returnStatus, setReturnStatus] = useState<{
    key: string
    ready: boolean
    met: boolean
    minimumMore?: number
  }>()
  const [answeredCount, setAnsweredCount] = useState(0)
  const [correctCount, setCorrectCount] = useState(0)
  const answeredRef = useRef(0)
  const correctRef = useRef(0)
  const consecutiveRef = useRef(0)
  const saveTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const dirtyStateRef = useRef<Grade4LessonState | null>(null)
  const saveSeqRef = useRef(0)
  // Plain-language progress reading, computed server-side by mastery.EvidenceBand from
  // the same evidence the ladder decides on. The client used to compute its own score
  // and its own bands here; see test/masteryAuthority.test.ts.
  const [band, setBand] = useState('')
  const [difficulty, setDifficulty] = useState(0.4)
  const bufferDiffRef = useRef(0.4)
  const sectionHadMissRef = useRef(false)
  const [consecutive, setConsecutive] = useState(0)
  const [misses, setMisses] = useState(0)
  const [sectionMisses, setSectionMisses] = useState(0)
  const sectionMissesRef = useRef(0)
  const activeRetryFocusRef = useRef<string | undefined>(undefined)
  const [revealedIntroKeys, setRevealedIntroKeys] = useState<Record<string, boolean>>({})
  const [closedKpDivs, setClosedKpDivs] = useState<Record<number, boolean>>({})
  const [revealedKpDivs, setRevealedKpDivs] = useState<Record<number, boolean>>({})
  const [revealedWorkedAnswers, setRevealedWorkedAnswers] = useState<Record<number, boolean>>({})
  const [error, setError] = useState('')
  const [pausedNotice, setPausedNotice] = useState('')
  const [livePause, setLivePause] = useState(false)
  const [loading, setLoading] = useState(true)
  const [startingPractice, setStartingPractice] = useState(false)
  // Next head for the done state: re-fetched on entering done (after the
  // scheduler ingests the last answer), so Continue names what will load.
  // No navigation until the click, learner disposes via the alternatives.
  const [nextShelf, setNextShelf] = useState<Shelf | null>(null)
  const [nextLoading, setNextLoading] = useState(false)
  // Distinguishes "the shelf fetch has not answered yet" from "it answered
  // with nothing usable". The fallback link below must not render during the
  // first paint: it points at the picker and looks like a finished answer.
  const [nextSettled, setNextSettled] = useState(false)
  const [shelfProgress, setShelfProgress] = useState<Record<string, ConceptProgress>>({})
  const nextFetchedRef = useRef(false)
  const seenRef = useRef<string[]>([])
  const practiceEpochRef = useRef(0)
  // Incremented only on lesson load/reset and unmount (never on retryFocus
  // refetches inside takeNext) so post-answer cooldown callbacks survive
  // focused retries while still aborting across concept switches or unmounts.
  const lessonSessionEpochRef = useRef(0)
  const [staleLesson, setStaleLesson] = useState(false)
  const detached = useRef(false)
  const owner = useRef('')
  const stillCurrent = useCallback(() => process.env.MATHUA_GRADE4 !== '1' ||
    (!detached.current && (!owner.current || owner.current === familyLessonOwner())), [])

  useEffect(() => {
    if (process.env.MATHUA_GRADE4 !== '1') return
    owner.current = familyLessonOwner()
    function checkTab(event: Event) {
      if (detached.current) return
      const next = familyLessonOwner()
      if (!owner.current) owner.current = next
      if (owner.current === next) {
        if (!(event instanceof StorageEvent) || event.key !== localLessonKey(conceptId)) return
        // Server acknowledgements only clear local_dirty for the same edit.
        if (event.newValue) {
          try {
            const after = JSON.parse(event.newValue)
            if (event.oldValue && after.client_seq === JSON.parse(event.oldValue).client_seq) return
          } catch { /* An unreadable replacement cannot certify this draft. */ }
        }
      }
      detached.current = true
      lessonSessionEpochRef.current += 1
      if (saveTimerRef.current !== null) clearTimeout(saveTimerRef.current)
      dirtyStateRef.current = null
      setStaleLesson(true)
    }
    window.addEventListener('storage', checkTab)
    window.addEventListener('auth-changed', checkTab)
    window.addEventListener('pageshow', checkTab)
    return () => {
      window.removeEventListener('storage', checkTab)
      window.removeEventListener('auth-changed', checkTab)
      window.removeEventListener('pageshow', checkTab)
    }
  }, [conceptId])

  const bottomRef = useRef<HTMLDivElement>(null)
  const questionCardRef = useRef<HTMLDivElement>(null)
  const answerFormRef = useRef<HTMLFormElement>(null)
  const answerFocusRef = useRef<MathFocusHandle | null>(null)
  const choiceFocusRef = useRef<HTMLInputElement | null>(null)
  const practiceStartedRef = useRef(false)
  const lessonRecordedRef = useRef(false)
  const reduceMotion = useRef(false)
  const lastEntry = entries[entries.length - 1]
  const lastEntryKey = lastEntry?.key
  const lastEntryKind = lastEntry?.kind
  // Only the initial bookmarked draft changes where we resume. A keystroke
  // on a newly served question must never retrigger scrolling or focus.
  const resumedDraft = lastEntry?.kind === 'q' && lastEntry.resumedDraft
  const practiceStarted = entries.some(e => e.kind === 'q')
  const practiceBlocked = entries.some(e => e.kind === 'q' && e.blockedPrerequisiteIds !== undefined)
  const conceptGradingType = concepts.find(c => c.id === conceptId)?.grading_type
  // The served question carries the format its answer actually needs. The
  // concept record only names the grading type, which is why a numeric concept
  // whose answer is "5 R 2" used to get a digits-only keypad.
  const [servedFormat, setServedFormat] = useState<AnswerFormat | null>(null)
  const legacyFormat = servedFormat ?? formatForGradingType(conceptGradingType)
  // Where "back" goes, and the label a learner reads. The label is resolved from the concept the
  // return path names, never printed as the raw id a storage key would show.
  const back = backTarget(returnStack)
  const returnTo = returnStack.length > 0 ? hrefConceptId(returnStack[0]) : null
  // A learner reading "← Back to frac.add.diff" is reading a storage key.
  const returnToLabel = returnTo ? conceptDisplayLabel(returnTo) : null
  // The stack to put on any link that leaves this page, so this page is reachable again.
  const currentPath = learnConceptPath(conceptId)
  const prereqStack = pushReturn(returnStack, currentPath)

  useEffect(() => {
    setRevealedIntroKeys({})
    setClosedKpDivs({})
    setRevealedKpDivs({})
  }, [conceptId])

  useEffect(() => () => {
    lessonSessionEpochRef.current += 1
  }, [])

  const lastMissKey = (() => {
    for (let i = entries.length - 1; i >= 0; i -= 1) {
      const item = entries[i]
      if (item.kind === 'q' && item.feedback && !item.feedback.correct) return item.key
    }
    return undefined
  })()
  const prevEntryBeforeLast = entries.length >= 2 ? entries[entries.length - 2] : undefined
  const prevBeforeHalt = entries.length >= 3 ? entries[entries.length - 3] : undefined
  const prevWasMiss =
    process.env.MATHUA_GRADE4 === '1' &&
    (
      (prevEntryBeforeLast?.kind === 'q' && prevEntryBeforeLast.feedback?.correct === false) ||
      (prevEntryBeforeLast?.kind === 'halt' && prevBeforeHalt?.kind === 'q' && prevBeforeHalt.feedback?.correct === false)
    )
  const sectionStartRef = useRef<HTMLDivElement>(null)
  const introducingKey = prevEntryBeforeLast?.kind === 'kpdiv' && prevEntryBeforeLast.introducing
    ? prevEntryBeforeLast.key : undefined
  const lastMissFeedbackRef = useRef<HTMLDivElement>(null)
  const completionRef = useRef<HTMLElement>(null)

  useEffect(() => {
    reduceMotion.current = typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  }, [])

  // Follow new cards after they mount, never answer edits or feedback updates.
  useEffect(() => {
    const options: ScrollIntoViewOptions = { behavior: reduceMotion.current ? 'auto' : 'smooth', block: 'nearest' }
    if (lastEntryKind === 'done' || lastEntryKind === 'cooldown' || lastEntryKind === 'study_block_end') {
      if (lastEntryKind === 'done' && completionRef.current && !completionRef.current.contains(document.activeElement)) {
        completionRef.current.focus({ preventScroll: true })
      }
      bottomRef.current?.scrollIntoView(options)
      return
    }
    if (lastEntryKind === 'prereq_gate') {
      if (prevWasMiss && lastMissFeedbackRef.current) {
        lastMissFeedbackRef.current.scrollIntoView({ behavior: reduceMotion.current ? 'auto' : 'smooth', block: 'start' })
      } else {
        bottomRef.current?.scrollIntoView(options)
      }
      return
    }
    const card = questionCardRef.current
    if (lastEntryKind !== 'q' || !card) return
    // On mobile / narrow screens in family mode, do not yank focus and scroll
    // past a just-missed correction onto the next blank input. Keep the miss
    // verdict, first cue and worked explanation in view first.
    if (prevWasMiss && !resumedDraft && lastMissFeedbackRef.current) {
      // The previous editor was removed. Give the learner a keyboard path
      // from the correction without moving them past it or opening a keypad.
      if (document.activeElement === document.body) {
        lastMissFeedbackRef.current.focus({ preventScroll: true })
      }
      lastMissFeedbackRef.current.scrollIntoView({ behavior: reduceMotion.current ? 'auto' : 'smooth', block: 'start' })
      return
    }
    // A new question card focuses its answer field, but a late effect must not
    // pull focus away from a control the learner already reached inside this
    // card, such as Report. React 19 can run this effect after the first click.
    const active = document.activeElement as HTMLElement | null
    const answerControl =
      active?.tagName === 'MATH-FIELD' ||
      (active?.tagName === 'INPUT' &&
        (active.getAttribute('aria-label') === 'Your answer' ||
          active.getAttribute('placeholder') === 'Your answer'))
    const interactiveInsideCard =
      active !== null &&
      active !== document.body &&
      card.contains(active) &&
      !answerControl &&
      ['BUTTON', 'A', 'INPUT', 'TEXTAREA', 'SELECT'].includes(active.tagName)
    if (interactiveInsideCard) return
    if (process.env.MATHUA_GRADE4 === '1' && startAtQuestion(card, sectionStartRef.current)) return
    if (choiceFocusRef.current) {
      // Keep the touch keyboard from covering the choices on phones.
      if (!window.matchMedia?.('(pointer: coarse)').matches) choiceFocusRef.current.focus({ preventScroll: true })
    } else {
      answerFocusRef.current?.focus()
    }
    const topPadding = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0
    const bottomMargin = parseFloat(getComputedStyle(card).scrollMarginBottom) || 0
    const availableHeight = (window.visualViewport?.height ?? window.innerHeight) - topPadding - bottomMargin
    const target = card.getBoundingClientRect().height <= availableHeight ? card : answerFormRef.current
    target?.scrollIntoView(options)
  }, [lastEntryKey, lastEntryKind, prevWasMiss, introducingKey, resumedDraft])

  const refill = useCallback(async (diff: number, exclude: string[], kpOrdinal: number, epoch: number, focus?: string, count = 3): Promise<PracticeQuestion[]> => {
    const pr = await getLessonPractice(conceptId, count, { seed: Date.now() % 100000, exclude, difficulty: diff, kp_ordinal: kpOrdinal, focus })
    const fresh = pr.questions.filter(q => !exclude.includes(q.question))
    let answerable = fresh.length > 0 ? fresh : pr.questions
    if (fresh.length === 0 && answerable.length > 1 && exclude.length > 0) {
      const lastSeen = exclude[exclude.length - 1]
      const other = answerable.filter(q => q.question !== lastSeen)
      if (other.length > 0) answerable = other
    }
    const first = answerable[0]
    if (first?.answer_hint && practiceEpochRef.current === epoch) {
      setServedFormat({ hint: first.answer_hint, inputMode: first.answer_input_mode === 'numeric' ? 'numeric' : 'text' })
    }
    return answerable
  }, [conceptId])

  const resolveCooldownAlternative = useCallback(async (): Promise<{ nextHref?: string; nextLabel?: string }> => {
    let nextHref: string | undefined
    let nextLabel: string | undefined
    try {
      const nextRes = await getNext()
      if (!stillCurrent()) return {}
      const resume = nextRes.family?.resume
      const suppressed =
        !resume &&
        (!nextRes.primary ||
          nextRes.primary.id === 'graph' ||
          nextRes.primary.id === 'paused' ||
          Boolean(nextRes.family?.waiting))
      const candidate = suppressed
        ? undefined
        : resume
          ? nextRes.family?.href
          : nextRes.primary?.action?.href
      if (
        candidate &&
        /^\/(learn|onboard|goals|review)(\?|$)/.test(candidate) &&
        hrefConceptId(candidate) !== conceptId
      ) {
        nextHref = candidate
        if (resume) {
          if (resume === 'review') {
            nextLabel = 'Start review'
          } else if (resume === 'quiz' || resume === 'lesson' || resume === 'followup') {
            nextLabel = 'Resume check'
          } else if (resume === 'placement') {
            nextHref = '/onboard?resume=1'
            nextLabel = 'Resume placement check'
          } else if (resume === 'practice') {
            nextLabel = 'Continue with The Lantern Observatory'
          } else {
            nextLabel = nextRes.family?.title
              ? `Continue with ${nextRes.family.title}`
              : 'Continue your lesson'
          }
        } else {
          const p = nextRes.primary
          if (p?.kind === 'review') {
            nextLabel = 'Start review'
          } else if (p?.kind === 'mastery_check') {
            nextLabel = 'Start check'
          } else if (candidate === '/onboard') {
            nextLabel = 'Start placement check'
          } else if (p?.conceptId === 'arith.mult.double') {
            nextLabel = 'Continue with The Lantern Observatory'
          } else if (p?.conceptTitle) {
            nextLabel = `Continue with ${p.conceptTitle}`
          } else {
            nextLabel = 'Continue with next topic'
          }
        }
      }
    } catch {
      // Fall back cleanly to Back to Learn if /api/next is unreachable.
    }
    return { nextHref, nextLabel }
  }, [conceptId, stillCurrent])

  const load = useCallback(async (skipResume = false, nextRoundTrail?: string) => {
    practiceEpochRef.current += 1
    lessonSessionEpochRef.current += 1
    practiceStartedRef.current = false
    lessonRecordedRef.current = false
    setRoundFinishedAt(undefined)
    setStartingPractice(false)
    setLoading(true)
    setError('')
    setPausedNotice('')
    setIneligible(null)
    try {
      const [kpRes, readyRes] = await Promise.all([getLessonKPs(conceptId), getLessonReadiness(conceptId)])
      if (!stillCurrent()) return
      setKps(kpRes.kps ?? [])
      setDiagram(kpRes.diagram ?? null)
      setDiagramAlt(kpRes.diagram_alt ?? null)
      setDiagramMaxHeight(kpRes.diagram_max_height)
      setReadiness(readyRes)
      // The server is the authority: if it says the topic's prerequisites are
      // unmet, do not fetch questions it would refuse. Show the path instead.
      if (readyRes.eligible === false) {
        setIneligible(readyRes)
        return
      }
      const isFamilyMode = process.env.MATHUA_GRADE4 === '1'
      if (isFamilyMode && readyRes.cooldown_active === true) {
        const { nextHref, nextLabel } = await resolveCooldownAlternative()
        if (!stillCurrent()) return
        setEntries([{ key: nextKey(), kind: 'cooldown', nextHref, nextLabel }])
        return
      }
      const totalKps = Math.max((kpRes.kps ?? []).length, 1)
      let resumed: Grade4LessonState | null = null
      let resumeTrail = ''
      const alreadyDemonstrated = isFamilyMode
        ? readyRes.independent_mastered === true
        : readyRes.state === 'mastered'
      if (!skipResume && isFamilyMode && conceptId !== 'arith.mult.double' && !alreadyDemonstrated) {
        const localBefore = readLocalLessonState(conceptId)
        const serverRes = await getLessonState(conceptId)
        if (!stillCurrent()) return
        saveSeqRef.current = syncSharedLessonSeq(Math.max(
          saveSeqRef.current,
          localBefore?.client_seq ?? 0,
          serverRes.clientSeq ?? 0,
          serverRes.state?.client_seq ?? 0,
        ))
        let candidate: Grade4LessonState | null = null
        if (serverRes.authoritative) {
          candidate = serverRes.state
          if (!candidate) {
            setRoundFinishedAt(serverRes.roundFinishedAt)
            clearLocalLessonState(conceptId)
          }
        } else {
          candidate = localBefore
        }
        if (
          candidate &&
          candidate.concept_id === conceptId &&
          (candidate.kp_index > 0 || candidate.answered > 0 || Boolean(candidate.pending_question?.question)) &&
          candidate.kp_index < totalKps
        ) {
          // Reconcile the local snapshot against the authoritative server bookmark
          // using this concept's own bookmark revision (candidate.client_seq), not
          // another topic's global high-water mark (serverRes.clientSeq). When the
          // authoritative same-question bookmark is newer, respect both draft and
          // visual_draft together (including absence) without queueing a stale write.
          const localSnap = readLocalLessonState(conceptId)
          let needsCatchUpSync = false
          let routeSeq = candidate.client_seq
          if (
            localSnap &&
            localSnap.kp_index === candidate.kp_index &&
            localSnap.answered === candidate.answered &&
            localSnap.correct === candidate.correct
          ) {
            const serverBookmarkSeq = typeof candidate.client_seq === 'number' && candidate.client_seq > 0
              ? candidate.client_seq
              : 0
            const localBookmarkSeq = typeof localSnap.client_seq === 'number' && localSnap.client_seq > 0
              ? localSnap.client_seq
              : 0
            const localDirtyCanWin = Boolean(localSnap.local_dirty) && (
              !serverRes.authoritative ||
              serverBookmarkSeq === 0 ||
              localBookmarkSeq > serverBookmarkSeq
            )
            if (!candidate.pending_question && localSnap.pending_question) {
              const allowLocalPending =
                !serverRes.authoritative ||
                localDirtyCanWin ||
                (!localSnap.local_dirty && serverBookmarkSeq === 0)
              if (allowLocalPending) {
                routeSeq = localBookmarkSeq
                candidate = {
                  ...candidate,
                  pending_question: localSnap.pending_question,
                  draft: localSnap.draft || undefined,
                  visual_draft: sanitizeBookmarkVisualDraft(conceptId, localSnap.pending_question, localSnap.visual_draft),
                }
                needsCatchUpSync = localDirtyCanWin
              }
            } else if (
              candidate.pending_question &&
              localSnap.pending_question &&
              candidate.pending_question.question === localSnap.pending_question.question
            ) {
              const candVisual = sanitizeBookmarkVisualDraft(conceptId, candidate.pending_question, candidate.visual_draft)
              const localVisual = sanitizeBookmarkVisualDraft(conceptId, localSnap.pending_question, localSnap.visual_draft)
              if (localDirtyCanWin) {
                routeSeq = localBookmarkSeq
                const nextDraft = typeof localSnap.draft === 'string' ? localSnap.draft : ''
                const draftChanged = nextDraft !== (candidate.draft ?? '')
                const visualChanged = !visualDraftEqual(localVisual, candVisual)
                if (draftChanged || visualChanged) {
                  candidate = { ...candidate, draft: nextDraft || undefined, visual_draft: localVisual }
                  needsCatchUpSync = serverRes.authoritative
                }
              } else if (serverRes.authoritative) {
                candidate = {
                  ...candidate,
                  draft: candidate.draft || undefined,
                  visual_draft: candVisual,
                }
              }
            }
          }
          resumed = candidate
          resumeTrail = urlTrail || lessonTrail(conceptId, routeSeq)
          if (needsCatchUpSync) {
            const seq = nextSharedLessonSeq(saveSeqRef.current)
            saveSeqRef.current = seq
            lessonTrail(conceptId, seq, resumeTrail)
            const synced = toServerLessonState({ ...candidate, client_seq: seq })
            writeLocalLessonState({ ...candidate, draft: candidate.draft ?? '', client_seq: seq }, true)
            void saveLessonState(synced).then(ok => {
              if (ok && stillCurrent() && saveSeqRef.current === seq) writeLocalLessonState(synced, false)
            }).catch(() => {})
          } else {
            // Opening an existing draft via another lesson changes the
            // destination even if the learner never touches the input.
            lessonTrail(conceptId, candidate.client_seq, resumeTrail)
            const preserveDirty = !serverRes.authoritative && Boolean(localSnap?.local_dirty)
            const storedSeq = typeof candidate.client_seq === 'number' && candidate.client_seq > 0
              ? candidate.client_seq
              : undefined
            writeLocalLessonState(
              preserveDirty
                ? { ...candidate, draft: candidate.draft ?? '', client_seq: storedSeq }
                : { ...candidate, client_seq: storedSeq },
              preserveDirty,
            )
          }
        }
      }
      // A voluntary next round starts at its first question. Use the normal
      // question and bookmark path, with the original route back to the goal.
      if (isFamilyMode && nextRoundTrail !== undefined && !resumed) {
        resumed = { concept_id: conceptId, kp_index: 0, consecutive: 0, answered: 0, correct: 0 }
        resumeTrail = nextRoundTrail
      }
      setSavedTrail(resumeTrail)
      const startKp = resumed ? resumed.kp_index : 0
      const restoredSectionMisses = resumed
        ? normalizeSectionMisses(resumed.section_misses, resumed.answered, resumed.correct, resumed.consecutive)
        : 0
      const restoredRetryFocus = resumed
        ? sanitizeRetryFocus(resumed.retry_focus, resumed.answered, resumed.correct, conceptId, resumed.kp_index)
        : undefined
      const savedPending = resumed ? sanitizePendingQuestion(resumed.pending_question) : undefined
      const local = resumed ? readLocalLessonState(conceptId) : null
      const restoredFor = (pendingQ?: string): LocalFeedback[] =>
        resumed && local?.correction && local.kp_index === resumed.kp_index &&
        local.answered === resumed.answered && local.correct === resumed.correct &&
        (!local.pending_question || !pendingQ || local.pending_question.question === pendingQ)
          ? [...(local.earlier ?? []), local.correction].filter(prev =>
            !pendingQ || problemStem(prev.question) !== problemStem(pendingQ))
          : []
      const preRestoredQuestions = restoredFor(savedPending?.question).map(prev => prev.question)
      const initialExclude = isFamilyMode
        ? Array.from(new Set([...preRestoredQuestions, ...(savedPending ? [savedPending.question] : [])]))
        : []
      // If Home interrupted the transition after the first success, request
      // the same contrast as live play. Never replace a saved pending prompt.
      const contrast = secondPracticeDecision(conceptId, startKp, resumed?.consecutive)
      const followUp = restoredRetryFocus ?? contrast
      const needsDecision = contrast || isGroupBDecisionFocus(restoredRetryFocus) || practiceRole(restoredRetryFocus, conceptId, resumed?.kp_index)
      const initialFetchCount = !savedPending && needsDecision ? 1 : 3
      const initialDiff =
        isFamilyMode &&
        !savedPending &&
        restoredSectionMisses === 0 &&
        resumed &&
        resumed.answered === resumed.correct &&
        GRADE4_UPPER_TIERED_CONCEPTS.has(conceptId)
          ? (resumed.consecutive === 1 ? 0.7 : startKp > 0 ? 0.55 : 0.4)
          : 0.4
      setDifficulty(initialDiff)
      bufferDiffRef.current = initialDiff
      sectionHadMissRef.current = restoredSectionMisses > 0 || (resumed ? resumed.answered > resumed.correct : false)
      const pr = await getLessonPractice(conceptId, initialFetchCount, {
        seed: Date.now() % 100000,
        // The server can recognize swapped operands and equivalent stories.
        // Exclude the saved problem and visible restored corrections from the
        // buffer, never from the screen.
        exclude: initialExclude.length > 0 ? initialExclude : undefined,
        difficulty: initialDiff,
        kp_ordinal: startKp + 1,
        focus: !savedPending ? followUp : undefined,
        lantern: conceptId === 'arith.mult.double' ? (lanternWall ? 'wall' : true) : undefined,
      })
      if (!stillCurrent()) return
      if (pr.lantern) { setLantern(pr.lantern); return }
      const first = savedPending ?? pr.questions[0]
      if (isFamilyMode && !first) {
        setNeedsQuestion(true)
        return
      }
      setNeedsQuestion(false)
      const restoredList = first ? restoredFor(first.question) : []
      const restoredQuestions = restoredList.map(prev => prev.question)
      seenRef.current = Array.from(new Set([
        ...pr.questions.map(q => q.question),
        ...restoredQuestions,
        ...(savedPending ? [savedPending.question] : []),
      ])).slice(-20)
      if (first?.answer_hint) {
        setServedFormat({ hint: first.answer_hint, inputMode: first.answer_input_mode === 'numeric' ? 'numeric' : 'text' })
      }
      if (resumed && first) {
        practiceStartedRef.current = true
        setKpIndex(resumed.kp_index)
        setConsecutive(resumed.consecutive)
        consecutiveRef.current = resumed.consecutive
        setAnsweredCount(resumed.answered)
        setCorrectCount(resumed.correct)
        answeredRef.current = resumed.answered
        correctRef.current = resumed.correct
        sectionMissesRef.current = restoredSectionMisses
        setSectionMisses(restoredSectionMisses)
        // The live lesson resets this counter after each three-miss pause.
        setMisses(restoredSectionMisses % 3)
        activeRetryFocusRef.current = restoredRetryFocus
        const remainingBuffer = savedPending
          ? pr.questions.filter(q => q.question !== savedPending.question)
          : pr.questions.slice(1)
        setBuffer(remainingBuffer)
        const restoredDraft = savedPending ? (resumed.draft ?? '') : ''
        const restoredVisualDraft = savedPending
          ? sanitizeBookmarkVisualDraft(conceptId, savedPending, resumed.visual_draft)
          : undefined
        if (!savedPending) {
          const seq = nextSharedLessonSeq(saveSeqRef.current)
          saveSeqRef.current = seq
          const synced: Grade4LessonState = {
            concept_id: conceptId,
            kp_index: resumed.kp_index,
            consecutive: resumed.consecutive,
            answered: resumed.answered,
            correct: resumed.correct,
            section_misses: restoredSectionMisses || undefined,
            retry_focus: restoredRetryFocus,
            pending_question: sanitizePendingQuestion(first),
            client_seq: seq,
          }
          lessonTrail(conceptId, seq, resumeTrail)
          writeLocalLessonState(synced)
          void saveLessonState(synced)
        }
        const resumedKey = nextKey()
        latestDraftsRef.current.clear()
        frozenAnswersRef.current.clear()
        latestDraftsRef.current.set(resumedKey, { answer: restoredDraft, visualDraft: restoredVisualDraft })
        const lastCorrection: QEntry[] = restoredList.map((prev, idx) => ({
          key: nextKey(), kind: 'q' as const, kpIndex: prev.kpIndex ?? resumed.kp_index, q: { question: prev.question },
          answer: prev.answer, checking: false, servedAt: Date.now(),
          visualDraft: prev.model,
          cueId: prev.cueId, cueBars: comparisonNotes(prev.cueId, prev.question),
          feedback: {
            correct: prev.correct === true,
            consecutiveMiss: prev.correct === true
              ? 0
              : (typeof prev.consecutiveMiss === 'number'
                ? prev.consecutiveMiss
                : (idx === restoredList.length - 1 ? restoredSectionMisses : 0)),
            xp: 0,
            expected: prev.expected,
            text: prev.text,
            diagnosis: prev.diagnosis,
          },
        }))
        const sectionKey = nextKey()
        if (sectionDisclosure(conceptId, resumed.kp_index, 'example')) setRevealedKpDivs({ [sectionKey]: true })
        // Lesson totals include earlier sections. Only current-section
        // evidence can make steps available on a server-only return.
        const attempted = resumed.consecutive > 0 || restoredSectionMisses > 0
        // The lesson already owns each worked example. Restore references in
        // section order without reconstructing attempts from the lesson totals.
        const earlier: Entry[] = []
        for (let index = 0; index < startKp; index++) {
          if (kpRes.kps?.[index]?.worked_example) {
            earlier.push({ key: nextKey(), kind: 'kpdiv', kpIndex: index, reference: true })
          }
          earlier.push(...lastCorrection.filter(item => item.kpIndex === index))
        }
        setEntries([
          ...earlier,
          { key: sectionKey, kind: 'kpdiv', kpIndex: resumed.kp_index, attempted },
          ...lastCorrection.filter(item => item.kpIndex === resumed.kp_index),
          ...(isFamilyMode && restoredSectionMisses > 0 && restoredSectionMisses % 3 === 0
            ? [{ key: nextKey(), kind: 'halt' as const, kpIndex: resumed.kp_index }]
            : []),
          { key: resumedKey, kind: 'q', kpIndex: resumed.kp_index, q: first, answer: restoredDraft, visualDraft: restoredVisualDraft,
            resumedDraft: isFamilyMode && Boolean(restoredDraft.trim() || restoredVisualDraft), checking: false, servedAt: Date.now(), feedback: null },
        ])
        return
      }
      setBuffer(pr.questions)
      setEntries([{ key: nextKey(), kind: 'intro', kpIndex: 0 }])
    } catch (e) {
      if (process.env.MATHUA_GRADE4 === '1' && isFamilyPausedError(e)) {
        setPausedNotice('Lessons are paused by a parent. Your work is saved and will be waiting when lessons resume.')
      } else if (process.env.MATHUA_GRADE4 === '1' && isFamilyCooldownError(e)) {
        const { nextHref, nextLabel } = await resolveCooldownAlternative()
        if (!stillCurrent()) return
        setEntries([{ key: nextKey(), kind: 'cooldown', nextHref, nextLabel }])
      } else {
        setError(e instanceof Error ? e.message : 'Failed to load lesson')
      }
    } finally {
      setLoading(false)
    }
  }, [conceptId, lanternWall, resolveCooldownAlternative, stillCurrent, urlTrail])

  // Parent controls can change in a separate browser. Never grade on a poll.
  useEffect(() => {
    if (process.env.MATHUA_GRADE4 !== '1' || staleLesson) return
    let active = true
    let checking = false
    const syncPause = async () => {
      if (checking || document.visibilityState === 'hidden' || !stillCurrent()) return
      checking = true
      try {
        const paused = await familyPauseActive()
        if (!active || !stillCurrent() || typeof paused !== 'boolean') return
        setLivePause(paused)
        if (!paused && pausedNotice) void load()
      } catch { /* Keep the last known state. The server still gates each submission. */ }
      finally { checking = false }
    }
    const timer = window.setInterval(syncPause, 2500)
    window.addEventListener('focus', syncPause)
    document.addEventListener('visibilitychange', syncPause)
    return () => {
      active = false
      clearInterval(timer)
      window.removeEventListener('focus', syncPause)
      document.removeEventListener('visibilitychange', syncPause)
    }
  }, [staleLesson, stillCurrent, pausedNotice, load])

  const clearPendingSaveTimer = useCallback(() => {
    if (process.env.MATHUA_GRADE4 === '1' && conceptId !== 'arith.mult.double') {
      saveSeqRef.current = nextSharedLessonSeq(saveSeqRef.current)
    } else {
      saveSeqRef.current += 1
    }
    if (saveTimerRef.current !== null) {
      clearTimeout(saveTimerRef.current)
      saveTimerRef.current = null
    }
    dirtyStateRef.current = null
  }, [conceptId])

  const persistLessonState = useCallback((state: Grade4LessonState, immediate: boolean, correction?: LocalGrade4LessonState['correction']) => {
    if (process.env.MATHUA_GRADE4 !== '1' || conceptId === 'arith.mult.double') return
    if (!stillCurrent()) return
    if (immediate) {
      clearPendingSaveTimer()
      const seq = nextSharedLessonSeq(saveSeqRef.current)
      saveSeqRef.current = seq
      const serverState = toServerLessonState({ ...state, client_seq: seq })
      lessonTrail(conceptId, seq, trail)
      writeLocalLessonState(serverState, false, correction)
      void saveLessonState(serverState)
      return
    }
    const seq = nextSharedLessonSeq(saveSeqRef.current)
    saveSeqRef.current = seq
    const serverState = toServerLessonState({ ...state, client_seq: seq })
    lessonTrail(conceptId, seq, trail)
    writeLocalLessonState({ ...state, draft: typeof state.draft === 'string' ? state.draft.slice(0, 200) : '', client_seq: seq }, true)
    dirtyStateRef.current = serverState
    if (saveTimerRef.current !== null) clearTimeout(saveTimerRef.current)
    saveTimerRef.current = setTimeout(() => {
      saveTimerRef.current = null
      const latest = dirtyStateRef.current
      dirtyStateRef.current = null
      if (latest && stillCurrent()) {
        void saveLessonState(latest).then(ok => {
          if (ok && stillCurrent() && saveSeqRef.current === seq) writeLocalLessonState(latest, false)
        }).catch(() => {})
      }
    }, 250)
  }, [clearPendingSaveTimer, conceptId, stillCurrent, trail])

  useEffect(() => {
    const flushDraft = () => {
      if (dirtyStateRef.current && stillCurrent()) {
        const latest = dirtyStateRef.current
        clearPendingSaveTimer()
        void saveLessonState(latest, { keepalive: true })
      }
    }
    const onVis = () => {
      if (document.visibilityState === 'hidden') flushDraft()
    }
    window.addEventListener('pagehide', flushDraft)
    document.addEventListener('visibilitychange', onVis)
    return () => {
      window.removeEventListener('pagehide', flushDraft)
      document.removeEventListener('visibilitychange', onVis)
      flushDraft()
    }
  }, [clearPendingSaveTimer, stillCurrent])

  useEffect(() => {
    clearPendingSaveTimer()
    latestDraftsRef.current.clear()
    frozenAnswersRef.current.clear()
    setEntries([])
    setKpIndex(0)
    setReturnStatus(undefined)
    setAnsweredCount(0)
    setCorrectCount(0)
    answeredRef.current = 0
    correctRef.current = 0
    consecutiveRef.current = 0
    setDifficulty(0.4)
    bufferDiffRef.current = 0.4
    sectionHadMissRef.current = false
    setConsecutive(0)
    setMisses(0)
    setSectionMisses(0)
    sectionMissesRef.current = 0
    activeRetryFocusRef.current = undefined
    setRevealedWorkedAnswers({})
    setBannerDismissed(false)
    setNextShelf(null)
    setNextLoading(false)
    setNextSettled(false)
    nextFetchedRef.current = false
    load()
  }, [clearPendingSaveTimer, load])

  // Deliberate same-concept restart with fresh variants. Rendered as the
  // secondary action on the done card, never a silent fallback.
  const practiceAgain = useCallback((nextRoundTrail?: string) => {
    if (!stillCurrent()) return
    clearPendingSaveTimer()
    // A completed round has already retired its own bookmark. Never
    // clear it again while starting the next round.
    if (nextRoundTrail === undefined && process.env.MATHUA_GRADE4 === '1' && conceptId !== 'arith.mult.double') {
      clearLocalLessonState(conceptId)
      void clearLessonState(conceptId, saveSeqRef.current)
    }
    latestDraftsRef.current.clear()
    frozenAnswersRef.current.clear()
    setEntries([])
    setKpIndex(0)
    setReturnStatus(undefined)
    setAnsweredCount(0)
    setCorrectCount(0)
    answeredRef.current = 0
    correctRef.current = 0
    consecutiveRef.current = 0
    setDifficulty(0.4)
    bufferDiffRef.current = 0.4
    sectionHadMissRef.current = false
    setConsecutive(0)
    setMisses(0)
    setSectionMisses(0)
    sectionMissesRef.current = 0
    activeRetryFocusRef.current = undefined
    setRevealedWorkedAnswers({})
    setBannerDismissed(false)
    setError('')
    seenRef.current = []
    setNextShelf(null)
    setNextLoading(false)
    nextFetchedRef.current = false
    void load(true, nextRoundTrail)
  }, [clearPendingSaveTimer, conceptId, load, stillCurrent])

  // Re-fetch the ranked head on entering done or when re-entering a mastered concept:
  // navigation waits for the Continue click (deterministic for e2e).
  // A slow network must not strand the card: past the timeout the failure
  // branch (Practice again + Back to Profile) renders instead of a stale
  // spinner, and never a self-link.
  const family = process.env.MATHUA_GRADE4 === '1'
  const mixedLesson = family && (conceptId === 'frac.mixed.add' || conceptId === 'frac.mixed.sub')
  const returnCheck = family && returnTo && answeredCount > 0
    ? JSON.stringify([conceptId, returnTo, answeredCount])
    : ''
  useEffect(() => {
    if (!returnCheck || !returnTo) return
    let active = true
    void getLessonReadiness(returnTo, true).then(result => {
      if (!active || !stillCurrent() || result.concept_id !== returnTo || result.cooldown_active) return
      const step = result.prerequisites?.find(p => p.conceptId === conceptId)
      const minimum = step?.minimumMore
      const canRepeat = result.eligible === false && step?.met === false && step.eligible === true &&
        !step.practiceHold && typeof minimum === 'number' && Number.isSafeInteger(minimum) && minimum > 0
      setReturnStatus({
        key: returnCheck, ready: result.eligible === true, met: step?.met === true,
        minimumMore: canRepeat ? minimum : undefined,
      })
    }).catch(() => { /* The existing back link remains available. */ })
    return () => { active = false }
  }, [conceptId, returnCheck, returnTo, stillCurrent])
  const returnAdvice = returnStatus?.key === returnCheck ? returnStatus : undefined
  const remaining = returnAdvice?.minimumMore
  const endLabel = remaining ? 'Practice round complete' : 'Lesson complete'
  const conceptTitle = conceptDisplayLabel(conceptId)
  const familyTablesDiagram = family && conceptId === 'arith.mult.2_5_10'
  const isMastered = family
    ? readiness?.independent_mastered === true
    : readiness?.state === 'mastered'
  const recentFinish = family && !isMastered && entries.length === 1 && lastEntryKind === 'intro' && justFinishedLesson(conceptTitle, roundFinishedAt)
  const hasDone = entries.some(e => e.kind === 'done')
  const hasBlockEnd = entries.some(e => e.kind === 'study_block_end')
  const hasCooldown = entries.some(e => e.kind === 'cooldown')
  const studyTimer = useStudyBlockTimer({
    active: family && !loading && !ineligible && entries.length > 0 && !hasDone && !hasBlockEnd && !hasCooldown,
  })
  useEffect(() => {
    if (family || (!hasDone && !isMastered) || nextFetchedRef.current) return
    nextFetchedRef.current = true
    setNextLoading(true)
    setNextSettled(false)
    const info = getUserInfo()
    const sid = info?.student_id ?? ''
    const timeout = new Promise<never>((_, reject) => {
      window.setTimeout(() => reject(new Error('shelf-timeout')), SHELF_TIMEOUT_MS)
    })
    Promise.race([
      Promise.all([
        fetchShelf([conceptId]),
        // Progress is still needed here, for "Coming up": the successors this concept will
        // unlock once it is mastered.
        sid ? getProgress(sid).catch(() => ({} as Record<string, ConceptProgress>)) : Promise.resolve({} as Record<string, ConceptProgress>),
      ]),
      timeout,
    ]).then(([next, progress]) => {
      setShelfProgress(progress)
      // The concept just finished is excluded server-side. It is unmastered by definition
      // here, so without that it would head itself and the Continue link would point at the
      // current page, a scroll-to-top dead end. That argument moved to the engine with the
      // rest of the decision.
      setNextShelf(next)
    }).catch(() => {
      nextFetchedRef.current = false
    }).finally(() => {
      setNextLoading(false)
      setNextSettled(true)
    })
  }, [hasDone, isMastered, conceptId, family])

  // Only a real concept change may render a navigating <Link>. A same-concept
  // href (however many query params it carries) would leave the learner on the
  // page they just finished, so every Continue surface shares this guard
  // instead of trusting the server to exclude the current concept.
  const nextHeadId = nextShelf ? hrefConceptId(nextShelf.next.href) : null
  const canContinue = !nextLoading && !!nextShelf && nextHeadId !== null && nextHeadId !== conceptId

  // Take the next question: buffer first, fetching when empty.
  // When a targeted recovery focus is requested (for example after a missed
  // same-numerator comparison), discard the prefetched buffer and fetch one
  // fresh matching prompt so the learner confronts the same reasoning directly.
  async function takeNext(diff: number, focus?: string, previous?: string): Promise<PracticeQuestion | null> {
    if (focus) {
      const epoch = practiceEpochRef.current + 1
      practiceEpochRef.current = epoch
      setBuffer([])
      // Prefetch can put unseen questions after the one just answered. If
      // the bank runs out, the server rotates away from the last exclusion.
      if (family && previous) {
        seenRef.current = [...seenRef.current.filter(q => q !== previous), previous].slice(-20)
      }
      try {
        const fresh = await refill(diff, seenRef.current, kpIndex + 1, epoch, focus, 1)
        if (practiceEpochRef.current !== epoch) return null
        seenRef.current = [...seenRef.current, ...fresh.map(q => q.question)].slice(-20)
        return fresh[0] ?? null
      } catch {
        return null
      }
    }
    const staleTierBuffer =
      family &&
      GRADE4_UPPER_TIERED_CONCEPTS.has(conceptId) &&
      Math.abs(diff - bufferDiffRef.current) >= 0.14
    if (buffer.length > 0 && !staleTierBuffer) {
      const [head, ...rest] = buffer
      setBuffer(rest)
      if (rest.length < 2) {
        const epoch = practiceEpochRef.current
        refill(diff, seenRef.current, kpIndex + 1, epoch).then(fresh => {
          if (practiceEpochRef.current !== epoch) return
          bufferDiffRef.current = diff
          seenRef.current = [...seenRef.current, ...fresh.map(q => q.question)].slice(-20)
          setBuffer(prev => [...prev, ...fresh].slice(0, 6))
        }).catch(() => {})
      }
      return head
    }
    try {
      const epoch = staleTierBuffer ? practiceEpochRef.current + 1 : practiceEpochRef.current
      if (staleTierBuffer) {
        practiceEpochRef.current = epoch
        setBuffer([])
      }
      const fresh = await refill(diff, seenRef.current, kpIndex + 1, epoch)
      if (practiceEpochRef.current !== epoch) return null
      bufferDiffRef.current = diff
      seenRef.current = [...seenRef.current, ...fresh.map(q => q.question)].slice(-20)
      const [head, ...rest] = fresh
      setBuffer(rest)
      return head ?? null
    } catch {
      return null
    }
  }

  function appendAfter(ms: number, fn: () => void) {
    window.setTimeout(fn, ms)
  }

  async function startPracticing() {
    if (practiceStartedRef.current) return
    practiceStartedRef.current = true
    setStartingPractice(true)
    setError('')
    const q = await takeNext(difficulty)
    setStartingPractice(false)
    if (!q) {
      practiceStartedRef.current = false
      setError('Could not load a question. Check your connection and try again.')
      return
    }
    const entry: QEntry = { key: nextKey(), kind: 'q', kpIndex, q, answer: '', checking: false, servedAt: Date.now(), feedback: null }
    persistLessonState({
      concept_id: conceptId,
      kp_index: kpIndex,
      consecutive: consecutiveRef.current,
      answered: answeredRef.current,
      correct: correctRef.current,
      pending_question: sanitizePendingQuestion(q),
    }, true)
    setEntries(prev => [...prev, entry])
  }

  function editBoxes(entry: QEntry, update: BoxUpdate) {
    // Two boxes may change before React renders the preceding edit.
    const latest = latestDraftsRef.current.get(entry.key)
    const draft = latest ? latest.visualDraft : entry.visualDraft
    const boxes = typeof update === 'function' ? update(draft?.scratch_boxes ?? {}) : update
    setEntry(entry.key, { visualDraft: scratchBoxDraft(conceptId, boxes) })
  }

  function setEntry(key: number, patch: Partial<QEntry>) {
    const isExternalInputPatch =
      ('answer' in patch || 'visualDraft' in patch) &&
      !('checking' in patch) &&
      !('feedback' in patch) &&
      !('q' in patch) &&
      !('blockedPrerequisiteIds' in patch) &&
      (patch.error === undefined || patch.error === '')
    if (isExternalInputPatch && frozenAnswersRef.current.has(key)) return
    const prevDraft = latestDraftsRef.current.get(key)
    const target = entries.find(e => e.key === key && e.kind === 'q') as QEntry | undefined
    if (isExternalInputPatch && (target?.checking || target?.feedback)) return
    if (family && conceptId === 'frac.basics.equivalent' && target && patch.answer !== undefined && !('visualDraft' in patch)) {
      // Typing 9/12 draws twelve parts too. Preserve the split when
      // the field is cleared or left as an incomplete fraction.
      const previous = prevDraft ? prevDraft.visualDraft : target.visualDraft
      patch = { ...patch, visualDraft: sanitizeStripDraft(target.q.question, previous, patch.answer) }
    }
    const nextAnswer = patch.answer !== undefined ? patch.answer : (prevDraft?.answer ?? target?.answer ?? '')
    const nextVisualDraft = 'visualDraft' in patch ? patch.visualDraft : (prevDraft ? prevDraft.visualDraft : target?.visualDraft)
    if (patch.answer !== undefined || 'visualDraft' in patch) {
      latestDraftsRef.current.set(key, { answer: nextAnswer, visualDraft: nextVisualDraft })
    }
    const merged = target ? { ...target, ...patch, answer: nextAnswer, visualDraft: nextVisualDraft } : undefined
    if (merged && (patch.answer !== undefined || 'visualDraft' in patch)) {
      if (!merged.feedback && !merged.checking && merged.blockedPrerequisiteIds === undefined) {
        const pendingQuestion = sanitizePendingQuestion(merged.q)
        persistLessonState({
          concept_id: conceptId,
          kp_index: merged.kpIndex,
          consecutive: consecutiveRef.current,
          answered: answeredRef.current,
          correct: correctRef.current,
          section_misses: sectionMissesRef.current || undefined,
          retry_focus: activeRetryFocusRef.current,
          pending_question: pendingQuestion,
          draft: merged.answer.slice(0, 200),
          visual_draft: sanitizeBookmarkVisualDraft(conceptId, pendingQuestion, merged.visualDraft),
        }, false)
      }
    }
    setEntries(prev => prev.map(e => (e.key === key && e.kind === 'q' ? { ...e, ...patch } : e)))
  }

  /**
   * Move to the next knowledge point, or finish the concept.
   *
   * Shared by the 2-in-a-row rule and by question exhaustion, because "this section is
   * over" means the same thing whichever caused it.
   */
  async function advanceSection(from: QEntry, why: 'complete' | 'exhausted') {
    // The Grade 4 server returns a fresh question or an error. A failed
    // refill cannot complete a section. Keep the post-grade bookmark.
    if (family && why === 'exhausted') {
      if (stillCurrent()) setNeedsQuestion(true)
      return
    }
    const total = Math.max(kps.length, 1)
    const note = why === 'exhausted'
      ? 'This topic ran out of new questions, so the section ended here.'
      : undefined
    if (from.kpIndex + 1 >= total) {
      clearPendingSaveTimer()
      if (family && conceptId !== 'arith.mult.double') {
        clearLocalLessonState(conceptId)
        void clearLessonState(conceptId, saveSeqRef.current, 'finished')
      }
      if (family && !lessonRecordedRef.current) {
        lessonRecordedRef.current = true
        recordStudySessionEvent('lesson_done', conceptTitle)
        recordAccomplishment('lesson_done', conceptTitle)
      }
      setEntries(prev => [...prev, { key: nextKey(), kind: 'done', note }])
      return
    }
    const ni = from.kpIndex + 1
    const epoch = practiceEpochRef.current + 1
    practiceEpochRef.current = epoch
    setKpIndex(ni)
    setConsecutive(0)
    consecutiveRef.current = 0
    setMisses(0)
    const nextSectionDiff =
      family && !sectionHadMissRef.current && GRADE4_UPPER_TIERED_CONCEPTS.has(conceptId)
        ? 0.55
        : 0.4
    setSectionMisses(0)
    sectionMissesRef.current = 0
    sectionHadMissRef.current = false
    activeRetryFocusRef.current = undefined
    setDifficulty(nextSectionDiff)
    bufferDiffRef.current = nextSectionDiff
    // The old buffer belongs to the previous worked example. Fetch the new section
    // before announcing it, so a concept with nothing left anywhere goes straight to
    // the completion card instead of showing a heading and then nothing under it.
    setBuffer([])
    let fresh: PracticeQuestion[] = []
    try {
      fresh = await refill(nextSectionDiff, seenRef.current, ni + 1, epoch)
      if (practiceEpochRef.current !== epoch) return
      seenRef.current = [...seenRef.current, ...fresh.map(q => q.question)].slice(-20)
    } catch {}
    if (practiceEpochRef.current !== epoch) return
    const [nq, ...rest] = fresh
    if (family && !nq) {
      if (stillCurrent()) setNeedsQuestion(true)
      return
    }
    setBuffer(rest)
    setEntries(prev => [...prev, { key: nextKey(), kind: 'kpdiv', kpIndex: ni, introducing: true }])
    if (nq) {
      persistLessonState({
        concept_id: conceptId,
        kp_index: ni,
        consecutive: 0,
        answered: answeredRef.current,
        correct: correctRef.current,
        pending_question: sanitizePendingQuestion(nq),
      }, true)
      setEntries(prev => [
        ...prev,
        { key: nextKey(), kind: 'q', kpIndex: ni, q: nq, answer: '', checking: false, servedAt: Date.now(), feedback: null },
      ])
    } else {
      clearPendingSaveTimer()
      setEntries(prev => [
        ...prev,
        {
          key: nextKey(),
          kind: 'done',
          note: note ?? 'This topic ran out of new questions, so there was nothing left to work through.',
        },
      ])
    }
  }

  /**
   * Append the next question in this section, or move on if there isn't one.
   *
   * This is the fix for the dead end. `takeNext` returns null when the buffer is empty and
   * the refill yields nothing, which used to hit `if (!nq) return` at three sites: no card,
   * no message, no way forward, and the last verdict became the end of the page. A learner
   * hit this on `geo.basic.points_lines`, a concept whose generator has exactly four
   * distinct question texts, so it was guaranteed on the fourth answer rather than an edge
   * case.
   *
   * The practice endpoint now falls back to repeats rather than returning an empty 200, so
   * this is the second line of defence rather than the only one, but a client that can be
   * stranded by a 200 with an empty array has no business relying on the server not to.
   */
  async function continueInSection(from: QEntry, diff: number, focus?: string) {
    const followUp = focus ?? secondPracticeDecision(conceptId, from.kpIndex, consecutiveRef.current)
    const nq = await takeNext(diff, followUp, from.q.question)
    if (nq) {
      persistLessonState({
        concept_id: conceptId,
        kp_index: from.kpIndex,
        consecutive: consecutiveRef.current,
        answered: answeredRef.current,
        correct: correctRef.current,
        section_misses: sectionMissesRef.current || undefined,
        retry_focus: activeRetryFocusRef.current,
        pending_question: sanitizePendingQuestion(nq),
      }, true)
      setEntries(prev => [
        ...prev,
        { key: nextKey(), kind: 'q', kpIndex: from.kpIndex, q: nq, answer: '', checking: false, servedAt: Date.now(), feedback: null },
      ])
      return
    }
    await advanceSection(from, 'exhausted')
  }

  async function handleCheck(key: number) {
    const entry = entries.find(e => e.key === key && e.kind === 'q') as QEntry | undefined
    if (!stillCurrent()) return
    const submittedAnswer = (latestDraftsRef.current.get(key)?.answer ?? entry?.answer ?? '').trim()
    if (!entry || !submittedAnswer || entry.checking || entry.feedback || entry.blockedPrerequisiteIds !== undefined || frozenAnswersRef.current.has(key)) return
    const incomplete = incompleteAnswerGuidance(conceptId, entry.q.question, submittedAnswer, family)
    if (incomplete) {
      setEntry(key, { error: incomplete })
      return
    }
    const latestVisualDraft = latestDraftsRef.current.has(key)
      ? latestDraftsRef.current.get(key)?.visualDraft
      : entry.visualDraft
    frozenAnswersRef.current.set(key, submittedAnswer)
    latestDraftsRef.current.set(key, { answer: submittedAnswer, visualDraft: latestVisualDraft })
    clearPendingSaveTimer()
    setEntry(key, { answer: submittedAnswer, checking: true, error: '' })
    const elapsed = Math.max(0.5, (Date.now() - entry.servedAt) / 1000)
    try {
      const res = await submitStudyAnswer(conceptId, submittedAnswer, elapsed, entry.q.question)
      if (!stillCurrent()) return
      if (res.ungraded) {
        frozenAnswersRef.current.delete(key)
        setEntry(key, { error: 'The grader is temporarily unavailable. Your answer is kept. Press Check to retry.' })
        return
      }
      const cueId = family && !res.correct && conceptId === 'frac.ops.compare'
        ? `${entry.servedAt}-${saveSeqRef.current}`
        : undefined
      const nextAnswered = answeredRef.current + 1
      const nextCorrect = correctRef.current + (res.correct ? 1 : 0)
      answeredRef.current = nextAnswered
      correctRef.current = nextCorrect
      setAnsweredCount(nextAnswered)
      if (res.correct) setCorrectCount(nextCorrect)
      if (res.evidence_band) setBand(res.evidence_band)
      const gradedRole = family ? practiceRole(res.practice_focus, conceptId, entry.kpIndex) : undefined
      const pendingRole = family ? practiceRole(activeRetryFocusRef.current, conceptId, entry.kpIndex) : undefined
      const computeRetryFocusForMiss = (): string | undefined => {
        if (pendingRole || gradedRole) return pendingRole ?? gradedRole
        const cmpPair = family && conceptId === 'frac.ops.compare' ? parseComparePrompt(entry.q.question) : null
        const roundItem = family && conceptId === 'arith.round.thousands' ? parseRoundThousandsPrompt(entry.q.question) : null
        const multTripleItem = family && conceptId === 'arith.mult.triple' ? parseMultTriplePrompt(entry.q.question) : null
        const divLongItem = family && conceptId === 'arith.div.long' ? parseDivLongPrompt(entry.q.question) : null
        const mixedSubItem = family && conceptId === 'frac.mixed.sub' ? parseMixedSubPrompt(entry.q.question) : null
        const roundMidpointTie = (() => {
          if (!family || conceptId !== 'arith.round.thousands') return false
          if (roundItem && roundItem.n % 1000 === 500) return true
          const rm = entry.q.question.match(/Round ([\d,]+) to the nearest ([\d,]+)/i)
          if (!rm) return false
          const n = Number(rm[1].replace(/,/g, ''))
          const to = Number(rm[2].replace(/,/g, ''))
          return Number.isFinite(n) && Number.isFinite(to) && to >= 10 && n % to === to / 2
        })()
        const angleCircleFocus = (() => {
          if (!family || conceptId !== 'geo.basic.angles') return undefined
          const fwd = entry.q.question.match(/turns through (\d+)\/(\d+) of a full 360-degree circle/i)
          if (fwd && Number(fwd[1]) > 1) return 'non_unit_circle_turn'
          const rev = entry.q.question.match(/turns through (\d+) one-degree angles/i)
          if (rev) {
            const deg = Number(rev[1])
            if (deg > 0 && 360 % deg !== 0) return 'non_unit_circle_turn_reverse'
          }
          return undefined
        })()
        const extraFacetFocus = (() => {
          if (!family) return undefined
          if (conceptId === 'frac.basics.number_line' && /to the left of 1/i.test(entry.q.question)) {
            return 'left_of_1'
          }
          if (conceptId === 'arith.div.interpret_remainder' && /are needed (?:to hold all|for everyone|to fit every)/i.test(entry.q.question)) {
            const nums = entry.q.question.match(/\d+/g)
            if (nums && nums.length >= 2) {
              const total = Number(nums[0])
              const per = Number(nums[1])
              if (per > 0 && total % per === 0) return 'exact_fit'
            }
          }
          if (conceptId === 'arith.factor.find' && kpIndex === 0) {
            const square = /^List all factors of (\d+)\./i.exec(entry.q.question.trim())
            if (square && Number.isInteger(Math.sqrt(Number(square[1])))) return 'square_factors'
          }
          if (conceptId === 'arith.factor.multiple') {
            const boundary = /^What is the smallest multiple of (\d+) that is greater than or equal to (\d+)\?/i.exec(entry.q.question.trim())
            if (kpIndex === 0 && boundary && Number(boundary[2]) % Number(boundary[1]) === 0) return 'inclusive_multiple'
            if (kpIndex === 1 && /^Which list contains ONLY multiples of /i.test(entry.q.question.trim())) return 'multiple_list'
          }
          if (conceptId === 'arith.factor.even_odd' && kpIndex === 0) return 'ones_contrast'
          if (conceptId === 'arith.factor.multiple' && kpIndex === 1 && /^Which number is a factor of \d+\?/i.test(entry.q.question.trim())) {
            return 'factor_contrast'
          }
          const groupBFocus = groupBDecisionFocusForQuestion(conceptId, entry.kpIndex, entry.q.question)
          if (groupBFocus) {
            return groupBFocus
          }
          if (isGroupBDecisionFocus(activeRetryFocusRef.current)) {
            return activeRetryFocusRef.current
          }
          if (promptNeedsRegroup(conceptId, entry.q.question) || activeRetryFocusRef.current === 'regroup') {
            return 'regroup'
          }
          return undefined
        })()
        return cmpPair && cmpPair.a.num === cmpPair.b.num && cmpPair.a.den !== cmpPair.b.den
          ? 'same_numerator'
          : roundMidpointTie
            ? 'midpoint_tie'
            : multTripleItem && multTripleItem.hasInteriorZero
              ? 'interior_zero'
              : divLongItem && divLongItem.hasQuotientZero
                ? 'quotient_zero'
                : mixedSubItem && mixedSubItem.needsBorrow
                  ? 'borrow_whole'
                  : angleCircleFocus ?? extraFacetFocus
      }
      const pendingRegroupCheck = family && res.correct && activeRetryFocusRef.current === 'regroup' && !promptNeedsRegroup(conceptId, entry.q.question)
      const pendingGroupBCheck = family && res.correct
        && isGroupBDecisionFocus(activeRetryFocusRef.current)
        && !groupBDecisionMatchesFocus(conceptId, entry.kpIndex, activeRetryFocusRef.current!, entry.q.question)
      const serverRecoveryRole = family && res.correct
        ? (practiceRole(res.practice_recovery_focus, conceptId, entry.kpIndex)
          ?? (res.practice_recovery_focus === 'regroup'
            && (conceptId === 'arith.add.carry' || conceptId === 'arith.add.triple' || conceptId === 'arith.sub.borrow' || (conceptId === 'arith.add.four_digit' && (entry.kpIndex === 0 || entry.kpIndex === 3)))
            ? 'regroup'
            : (isGroupBDecisionFocus(res.practice_recovery_focus) && sanitizeRetryFocus(res.practice_recovery_focus, 1, 0, conceptId, entry.kpIndex)
              ? res.practice_recovery_focus
              : undefined)))
        : undefined
      const pendingRoleCheck = res.correct && ((!!pendingRole && pendingRole !== gradedRole) || !!serverRecoveryRole)
      const pendingFocusedCheck = pendingRegroupCheck || pendingGroupBCheck || pendingRoleCheck
      // The first correct retry may have repeated the same answer. Ask for
      // a contrast only during recovery, never a fixed pattern in ordinary play.
      const parityRecovery = conceptId === 'arith.factor.even_odd' && sectionMissesRef.current > 0 && consecutive === 0
      // After 2+ consecutive misses in a section on a tracked facet, require a
      // confirming second unassisted success on that same missed facet instead
      // of letting a simpler unrelated question advance the section. When the
      // recovered facet does not satisfy the section's owed contrast (such as
      // equal-numerator fractions or one side of exact-fit vs extra-group
      // remainders), yield the second success to secondPracticeDecision so the
      // qualifying pair proves both recovery and discrimination.
      const recoveryFacet = pendingRole ?? activeRetryFocusRef.current
      const yieldsConfirmedRecoveryToOwedContrast =
        (conceptId === 'frac.ops.compare' && entry.kpIndex === 0 && recoveryFacet === 'same_numerator') ||
        (conceptId === 'arith.div.interpret_remainder' && entry.kpIndex === 1 && (recoveryFacet === 'exact_fit' || recoveryFacet === 'extra_group'))
      const confirmedFacetRecovery =
        family &&
        res.correct &&
        !pendingFocusedCheck &&
        !parityRecovery &&
        !yieldsConfirmedRecoveryToOwedContrast &&
        sectionMissesRef.current >= 2 &&
        consecutive === 0 &&
        Boolean(recoveryFacet)
      const nextRetryFocus = family
        ? (res.correct
          ? (pendingFocusedCheck
            ? (serverRecoveryRole ?? activeRetryFocusRef.current)
            : confirmedFacetRecovery
              ? recoveryFacet
              : parityRecovery
                ? 'parity_contrast'
                : undefined)
          : computeRetryFocusForMiss())
        : undefined
      const nextSectionMisses = family
        ? (res.correct ? 0 : sectionMissesRef.current + 1)
        : 0
      const rawNextConsec = res.correct ? consecutive + 1 : 0
      const nextConsecVal = pendingFocusedCheck && rawNextConsec >= REQUIRED_IN_A_ROW
        ? REQUIRED_IN_A_ROW - 1
        : rawNextConsec
      consecutiveRef.current = nextConsecVal
      activeRetryFocusRef.current = nextRetryFocus
      if (family && conceptId !== 'arith.mult.double') {
        const willAdvance = res.correct && !pendingFocusedCheck && nextConsecVal >= REQUIRED_IN_A_ROW
        const total = Math.max(kps.length, 1)
        if (willAdvance && entry.kpIndex + 1 >= total) {
          clearPendingSaveTimer()
          clearLocalLessonState(conceptId)
          void clearLessonState(conceptId, saveSeqRef.current, 'finished')
          if (!lessonRecordedRef.current) {
            lessonRecordedRef.current = true
            recordStudySessionEvent('lesson_done', conceptTitle)
            recordAccomplishment('lesson_done', conceptTitle)
          }
        } else {
          // Clear pending_question and draft atomically on grade so refreshing
          // during the 350ms transition never resurrects or double-counts it.
          const savedState: Grade4LessonState = willAdvance
            ? { concept_id: conceptId, kp_index: entry.kpIndex + 1, consecutive: 0, answered: nextAnswered, correct: nextCorrect, section_misses: 0 }
            : {
              concept_id: conceptId,
              kp_index: entry.kpIndex,
              consecutive: nextConsecVal,
              answered: nextAnswered,
              correct: nextCorrect,
              section_misses: nextSectionMisses || undefined,
              retry_focus: nextRetryFocus,
            }
          // The bookmark can advance before the next card arrives. The feedback
          // still belongs to the section just answered and stays local only.
          persistLessonState(savedState, true, {
            kpIndex: entry.kpIndex,
            correct: res.correct,
            consecutiveMiss: res.correct ? 0 : nextSectionMisses,
            question: entry.q.question,
            answer: submittedAnswer.slice(0, 200),
            model: correctionModel(conceptId, entry.q.question, latestVisualDraft),
            cueId,
            text: res.explanation || '',
            expected: res.expected_answer ?? '',
            diagnosis: res.diagnosis?.trim() || (res.correct ? '' : substantiveGraderFeedback(res.feedback)) || '',
          })
        }
      }
      if (res.correct) {
        if (family) studyTimer.markActivity()
        const next = nextConsecVal
        const priorMisses = sectionMissesRef.current
        const nextDiff =
          family &&
          priorMisses === 0 &&
          !sectionHadMissRef.current &&
          !pendingFocusedCheck &&
          next === 1 &&
          GRADE4_UPPER_TIERED_CONCEPTS.has(conceptId)
            ? Math.max(0.7, difficulty + 0.15)
            : Math.min(1.0, difficulty + 0.15)
        const encouragement = family ? (pickLessonEncouragement(priorMisses) ?? undefined) : undefined
        if (family) {
          playCorrectAnswerSound()
          if (priorMisses >= 1) {
            recordStudySessionEvent('recovery', conceptTitle)
          }
          sectionMissesRef.current = 0
          setSectionMisses(0)
        }
        setConsecutive(next)
        setMisses(0)
        setDifficulty(nextDiff)
        setEntry(key, {
          answer: submittedAnswer,
          checking: false,
          feedback: {
            correct: true,
            text: res.explanation ?? '',
            expected: res.expected_answer ?? '',
            diagnosis: res.diagnosis,
            encouragement,
            justConfirmed: family,
            xp: res.xp ?? 0,
            xpAdjustment: res.xp_adjustment ?? 0,
            xpNote: res.xp_note,
            xpSource: res.xp_source,
          },
        })
        // 2-in-a-row, and nothing else. This used to read
        //   `est.decision === 'advance' || next >= REQUIRED_IN_A_ROW`
        // where `est` came from a second, client-side copy of the mastery evidence model.
        // The first operand was dead: `decision === 'advance'` required the last two
        // attempts correct, which is the same fact as `next >= REQUIRED_IN_A_ROW`, so it
        // could never be the deciding half. Proven exhaustively in
        // test/masteryAuthority.test.ts. The model is gone; this rule is the whole gate.
        const advance = !pendingFocusedCheck && next >= REQUIRED_IN_A_ROW
        const total = Math.max(kps.length, 1)
        const submitSession = lessonSessionEpochRef.current
        appendAfter(350, async () => {
          if (lessonSessionEpochRef.current !== submitSession) return
          if (family && res.blocked_prerequisites && res.blocked_prerequisites.length > 0 && !(advance && entry.kpIndex + 1 >= total)) {
            setEntries(prev => [
              ...prev,
              {
                key: nextKey(),
                kind: 'prereq_gate',
                blockedPrerequisiteIds: res.blocked_prerequisites ?? [],
                blockedPrerequisites: res.blocked_prerequisite_details,
              },
            ])
            return
          }
          if (family && studyTimer.checkTargetReachedNow()) {
            if (advance && entry.kpIndex + 1 >= total) {
              if (!lessonRecordedRef.current) {
                lessonRecordedRef.current = true
                recordStudySessionEvent('lesson_done', conceptTitle)
                recordAccomplishment('lesson_done', conceptTitle)
              }
              setEntries(prev => [
                ...prev,
                { key: nextKey(), kind: 'study_block_end', highlight: studyTimer.readHighlight(), resumeAction: 'done' },
              ])
              return
            }
            setEntries(prev => [
              ...prev,
              {
                key: nextKey(),
                kind: 'study_block_end',
                highlight: studyTimer.readHighlight(),
                resumeAction: advance ? 'advance' : 'continue',
                fromEntry: entry,
                nextDiff,
                retryFocus: nextRetryFocus,
              },
            ])
            return
          }
          if (advance) {
            await advanceSection(entry, 'complete')
          } else {
            await continueInSection(entry, nextDiff, nextRetryFocus)
          }
        })
      } else {
        if (family) {
          studyTimer.markActivity()
          sectionMissesRef.current = nextSectionMisses
          sectionHadMissRef.current = true
          setSectionMisses(nextSectionMisses)
        }
        const m = misses + 1
        const nextDiff = Math.max(0.3, difficulty - 0.15)
        setConsecutive(0)
        setMisses(m)
        setDifficulty(nextDiff)
        setEntry(key, {
          answer: submittedAnswer,
          cueId,
          checking: false,
          feedback: {
            correct: false,
            text: res.explanation || '',
            expected: res.expected_answer ?? '',
            diagnosis: res.diagnosis,
            graderFeedback: res.feedback,
            consecutiveMiss: family ? nextSectionMisses : 0,
            xp: 0,
            xpAdjustment: res.xp_adjustment ?? 0,
            xpNote: res.xp_note,
            xpSource: res.xp_source,
          },
        })
        const retryFocus = nextRetryFocus
        const submitSession = lessonSessionEpochRef.current
        appendAfter(350, async () => {
          if (lessonSessionEpochRef.current !== submitSession) return
          if (family && res.blocked_prerequisites && res.blocked_prerequisites.length > 0) {
            setEntries(prev => [
              ...prev,
              {
                key: nextKey(),
                kind: 'prereq_gate',
                blockedPrerequisiteIds: res.blocked_prerequisites ?? [],
                blockedPrerequisites: res.blocked_prerequisite_details,
              },
            ])
            return
          }
          if (family && res.cooldown_active) {
            // Engine cooldown is active for this concept: preserve the saved
            // bookmark with a fresh pending question when available and surface
            // the scheduled alternative from /api/next instead of appending retries.
            const nq = await takeNext(Math.max(0.3, nextDiff - 0.1), retryFocus, entry.q.question)
            if (lessonSessionEpochRef.current !== submitSession) return
            if (nq) {
              persistLessonState({
                concept_id: conceptId,
                kp_index: entry.kpIndex,
                consecutive: 0,
                answered: nextAnswered,
                correct: nextCorrect,
                section_misses: nextSectionMisses || undefined,
                retry_focus: retryFocus,
                pending_question: sanitizePendingQuestion(nq),
              }, true)
            }
            const { nextHref, nextLabel } = await resolveCooldownAlternative()
            if (lessonSessionEpochRef.current !== submitSession) return
            setEntries(prev => [...prev, { key: nextKey(), kind: 'cooldown', nextHref, nextLabel }])
            setMisses(0)
            return
          }
          if (family && studyTimer.checkTargetReachedNow()) {
            setEntries(prev => [
              ...prev,
              {
                key: nextKey(),
                kind: 'study_block_end',
                highlight: studyTimer.readHighlight(),
                resumeAction: 'continue',
                fromEntry: entry,
                nextDiff: m >= 3 ? Math.max(0.3, nextDiff - 0.1) : nextDiff,
                retryFocus,
                hadHalt: m >= 3,
              },
            ])
            if (m >= 3) setMisses(0)
            return
          }
          if (m >= 3) {
            // Safety net only: note + easier question below, prereq links.
            const nq = await takeNext(Math.max(0.3, nextDiff - 0.1), retryFocus, entry.q.question)
            if (nq) {
              persistLessonState({
                concept_id: conceptId,
                kp_index: entry.kpIndex,
                consecutive: 0,
                answered: answeredRef.current,
                correct: correctRef.current,
                section_misses: sectionMissesRef.current || undefined,
                retry_focus: activeRetryFocusRef.current,
                pending_question: sanitizePendingQuestion(nq),
              }, true)
              setEntries(prev => [
                ...prev,
                { key: nextKey(), kind: 'halt', kpIndex: entry.kpIndex },
                { key: nextKey(), kind: 'q', kpIndex: entry.kpIndex, q: nq, answer: '', checking: false, servedAt: Date.now(), feedback: null } as QEntry,
              ])
            } else {
              // The halt note still belongs even with no question to put under it, and the
              // section still has to end somewhere the learner can move on from.
              setEntries(prev => [...prev, { key: nextKey(), kind: 'halt', kpIndex: entry.kpIndex }])
              await advanceSection(entry, 'exhausted')
            }
            setMisses(0)
          } else {
            await continueInSection(entry, nextDiff, retryFocus)
          }
        })
      }
    } catch (e) {
      if (!stillCurrent()) return
      frozenAnswersRef.current.delete(key)
      const blockedPrerequisiteIds = getTopicLockedPrerequisites(e)
      const latestVisualDraft = latestDraftsRef.current.has(key)
        ? latestDraftsRef.current.get(key)?.visualDraft
        : entry.visualDraft
      if (blockedPrerequisiteIds !== null) {
        if (family && conceptId !== 'arith.mult.double') {
          const pendingQuestion = sanitizePendingQuestion(entry.q)
          persistLessonState({
            concept_id: conceptId,
            kp_index: entry.kpIndex,
            consecutive: consecutiveRef.current,
            answered: answeredRef.current,
            correct: correctRef.current,
            section_misses: sectionMissesRef.current || undefined,
            retry_focus: activeRetryFocusRef.current,
            pending_question: pendingQuestion,
            draft: submittedAnswer.slice(0, 200),
            visual_draft: sanitizeBookmarkVisualDraft(conceptId, pendingQuestion, latestVisualDraft),
          }, true)
        }
        setEntry(key, {
          answer: submittedAnswer,
          blockedPrerequisiteIds,
          blockedPrerequisites: family ? (e as { prerequisiteDetails?: EligibilityPrereq[] }).prerequisiteDetails : undefined,
          error: 'This topic now needs prerequisite practice before you can continue. This answer was not graded.',
        })
        return
      }
      if (family && isFamilyPausedError(e)) {
        if (conceptId !== 'arith.mult.double') {
          const pendingQuestion = sanitizePendingQuestion(entry.q)
          persistLessonState({
            concept_id: conceptId,
            kp_index: entry.kpIndex,
            consecutive: consecutiveRef.current,
            answered: answeredRef.current,
            correct: correctRef.current,
            section_misses: sectionMissesRef.current || undefined,
            retry_focus: activeRetryFocusRef.current,
            pending_question: pendingQuestion,
            draft: submittedAnswer.slice(0, 200),
            visual_draft: sanitizeBookmarkVisualDraft(conceptId, pendingQuestion, latestVisualDraft),
          }, true)
        }
        setLivePause(true)
        setEntry(key, { answer: submittedAnswer, error: '' })
        return
      }
      if (family && isFamilyCooldownError(e)) {
        if (conceptId !== 'arith.mult.double') {
          const pendingQuestion = sanitizePendingQuestion(entry.q)
          persistLessonState({
            concept_id: conceptId,
            kp_index: entry.kpIndex,
            consecutive: consecutiveRef.current,
            answered: answeredRef.current,
            correct: correctRef.current,
            section_misses: sectionMissesRef.current || undefined,
            retry_focus: activeRetryFocusRef.current,
            pending_question: pendingQuestion,
            draft: submittedAnswer.slice(0, 200),
            visual_draft: sanitizeBookmarkVisualDraft(conceptId, pendingQuestion, latestVisualDraft),
          }, true)
        }
        const { nextHref, nextLabel } = await resolveCooldownAlternative()
        if (!stillCurrent()) return
        setEntries([{ key: nextKey(), kind: 'cooldown', nextHref, nextLabel }])
        return
      }
      // The server is the only grader. This never decides whether the answer
      // was right, a network fault or an expired server-side record is not a
      // miss, and grading locally would have made it one.
      //
      // Re-serve a rejected question on 409, including an expired server-side
      // record. If that fetch also fails, keep the answer and release Check.
      // A transport failure alone cannot tell us whether the server recorded
      // the answer.
      if (getErrorStatus(e) === 409) {
        try {
          const epoch = practiceEpochRef.current
          const fresh = await refill(difficulty, seenRef.current, kpIndex + 1, epoch, activeRetryFocusRef.current)
          if (practiceEpochRef.current !== epoch) return
          if (fresh.length > 0) {
            seenRef.current = [...seenRef.current, fresh[0].question].slice(-20)
            setEntry(key, {
              q: fresh[0],
              answer: '',
              visualDraft: undefined,
              servedAt: Math.max(Date.now(), entry.servedAt + 1),
              error: 'That question could not be graded. Here is a fresh one. Enter your answer and press Check.',
            })
            setBuffer(prev => [...prev, ...fresh.slice(1)].slice(0, 6))
            if (family && conceptId !== 'arith.mult.double') {
              persistLessonState({
                concept_id: conceptId,
                kp_index: entry.kpIndex,
                consecutive: consecutiveRef.current,
                answered: answeredRef.current,
                correct: correctRef.current,
                section_misses: sectionMissesRef.current || undefined,
                retry_focus: activeRetryFocusRef.current,
                pending_question: sanitizePendingQuestion(fresh[0]),
              }, true)
            }
            return
          }
        } catch {
          // Replacement failures must also release the submit control.
        }
        setEntry(key, { error: 'That question could not be graded and no replacement could be loaded. Press Check to try again or reload the lesson.' })
        return
      }
      const status = getErrorStatus(e)
      const message = status === 401
        ? 'Your session ended. Sign in again to submit your answer.'
        : status === 429
          ? 'Too many requests. Wait a moment and press Check again. Your answer is kept.'
          : status !== undefined
            ? `The server could not grade this answer (HTTP ${status}). Your answer is kept. Press Check to retry.`
            : 'Could not reach the server to grade that answer. Check your connection and press Check to retry. Your answer is kept.'
      setEntry(key, { error: message })
    } finally {
      setEntry(key, { checking: false })
    }
  }

  // Which sections have been attempted, meaning answered rather than served. A 'q' entry
  // exists from the moment the question is put on screen, so keying on the entry alone would
  // reveal the steps at the very moment the learner is about to try the question unaided.
  // Derived from the feed, which is append-only, so no state to keep in sync.
  const answeredSections = useMemo(() => {
    const seen = new Set<number>()
    for (const e of entries) {
      if ((e.kind === 'q' && e.feedback) || (e.kind === 'kpdiv' && e.attempted)) seen.add(e.kpIndex)
    }
    return seen
  }, [entries])

  if (staleLesson) return (
    <section role="status" className="max-w-2xl mx-auto rounded-2xl border border-[#3c5684] bg-[#132343] p-6 text-[#fff9ec]">
      <p className="text-lg font-semibold">The learner or lesson changed in another tab.</p>
      <p className="mt-2 text-[#dbe5ff]">Go back to Learn to see your latest work.</p>
      <a className="inline-flex items-center min-h-[44px] py-2 mt-3 rounded-xl bg-[#ffcd79] px-5 font-semibold text-[#101b35]" href="/learn">Back to Learn</a>
    </section>
  )

  if (loading && entries.length === 0) {
    return <div className="p-6 border border-mathua-border bg-mathua-surface"><p className="font-mono text-xs text-mathua-muted">Loading lesson…</p></div>
  }

  if (lantern && !ineligible) return <>
    {livePause && <p role="status">Lessons are paused by a parent.</p>}
    <div hidden={livePause}><LanternLesson initial={lantern} /></div>
  </>

  // The family home resolves the live recommendation, including a pause,
  // a due review or a saved activity. Do not rank another shelf at an exit.
  const familyHome = family && (
    <Link className="inline-flex items-center min-h-[44px] py-2 mt-3 rounded-xl bg-[#ffcd79] px-5 font-semibold text-[#101b35]" href="/learn" prefetch={false}>
      Back to Learn
    </Link>
  )

  if (family && (livePause || (pausedNotice && entries.length === 0))) {
    const title = conceptDisplayLabel(conceptId)
    return (
      <section className="max-w-2xl mx-auto rounded-2xl border border-[#3c5684] bg-[#132343] p-6 text-[#fff9ec]" role="status">
        <h2 className="text-xl font-semibold">{title}</h2>
        <p className="mt-2 text-base font-medium text-[#ffcf82]">Lessons are paused</p>
        <p role={livePause ? "alert" : undefined} className="mt-2 text-sm text-[#dbe5ff]">{pausedNotice || 'Lessons are paused by a parent. Your place is saved.'}</p>
        {familyHome}
      </section>
    )
  }

  // A locked topic is explained, never started. The server refused the questions;
  // this renders its reason and a path into each prerequisite's own reference page.
  if (ineligible && entries.length === 0) {
    const title = conceptDisplayLabel(conceptId)
    const waiting = ineligible.prerequisites?.some(p => p.practiceHold)
    if (family) return (
      <section className="max-w-2xl mx-auto">
        <h2 className="text-xl">{title}</h2>
        <p className="mt-3">{waiting ? 'This lesson is still locked. Here is what it builds on.' : 'Let’s practice the skills that help with this lesson.'}</p>
        {(ineligible.prerequisites?.length ?? 0) > 0 && (
          <PrerequisitePanel
            topicTitle={title}
            heading={waiting ? 'Earlier skills' : 'What to practice first'}
            intro="Open the prerequisite lesson below, then return here to continue."
            prerequisites={ineligible.prerequisites ?? []}
            returnStack={prereqStack}
            actionTarget="learn"
          />
        )}
        {familyHome}
      </section>
    )
    return (
      <div className="max-w-2xl mx-auto">
        <PrerequisitePanel
          topicTitle={title}
          prerequisites={ineligible.prerequisites ?? []}
          returnStack={prereqStack}
        />
        <div className="mt-4 flex flex-wrap gap-3">
          <Link href="/domains" className="border border-mathua-border px-4 py-2 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue">
            ← Choose another topic
          </Link>
          <Link href="/profile" className="border border-mathua-border px-4 py-2 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue">
            Back to Profile
          </Link>
        </div>
      </div>
    )
  }

  // The server's authoritative prerequisite list, with a fallback to the older `missing`/`weak`
  // buckets for a payload that predates `prerequisites`. Every entry is openable: a prerequisite's
  // mastery never gates access to its reference material (ADR-054). Review routing for a mastered
  // concept happens on the study page's Practise control, not by withholding a link here.
  const prerequisites: EligibilityPrereq[] = (() => {
    if (!readiness) return []
    if (readiness.prerequisites && readiness.prerequisites.length > 0) return readiness.prerequisites
    return [...(readiness.missing ?? []), ...(readiness.weak ?? [])].map(p => ({
      conceptId: p.id,
      title: p.label,
      state: prereqStateFromStatus(p.status),
      met: countsAsMastered({ status: p.status }),
    }))
  })()
  const unmetPrereqs = prerequisites.filter(p => !p.met)
  // `met` is eligibility, not learning: the server marks a prerequisite met when
  // the learner may proceed past it, which includes one that is unlocked but
  // untouched. The panel prints the state per row, so the intro must not claim
  // the learner has "already learned" a row that reads Not started.
  const unstartedPrereqs = prerequisites.filter(p => p.met && (p.state === 'unlocked' || p.state === 'upcoming'))
  const dueReviewPrereqs = prerequisites.filter(p => p.met && p.state === 'due_for_review')
  const prereqIntro = (() => {
    const names = (unmetPrereqs.length > 0 ? unmetPrereqs : dueReviewPrereqs)
      .slice(0, 3).map(p => p.title).join(', ')
    if (unmetPrereqs.length === 0 && unstartedPrereqs.length > 0) {
      const unstarted = unstartedPrereqs.slice(0, 3).map(p => p.title).join(', ')
      return `These prerequisites are not started yet: ${unstarted}. Study them first or continue anyway.`
    }
    if (unmetPrereqs.length === 0 && dueReviewPrereqs.length > 0) {
      return `You have already learned ${names}, a short check is due or continue anyway.`
    }
    if (unmetPrereqs.length === 0) {
      return 'You have already learned what this builds on. You can revisit it any time.'
    }
    return `This builds on ${names}. A quick study helps or continue anyway.`
  })()
  const totalAnswered = answeredCount
  const totalCorrect = correctCount
  const totalAnswerXP = entries.reduce((s, e) => s + (e.kind === 'q' && e.feedback ? e.feedback.xp : 0), 0)
  const totalAdjustment = entries.reduce((s, e) => s + (e.kind === 'q' && e.feedback ? (e.feedback.xpAdjustment ?? 0) : 0), 0)
  const totalXP = totalAnswerXP + totalAdjustment
  // Earlier examples stay available for reference. Only the active section
  // can update the choice that the learner will see when they return.
  function saveDisclosure(index: number, kind: 'steps' | 'example', open: boolean) {
    if (family && index === kpIndex && stillCurrent()) sectionDisclosure(conceptId, index, kind, open)
  }

  // Keyboard and pointer activation both click the summary. The native
  // toggle event is queued and may never run before an immediate reload.
  function rememberDisclosure(index: number, kind: 'steps' | 'example') {
    if (!family || index !== kpIndex) return undefined
    return (event: React.MouseEvent<HTMLElement>) => {
      const details = event.currentTarget.closest('details')
      if (details && !event.defaultPrevented) saveDisclosure(index, kind, !details.open)
    }
  }

  // The story guide covers plans of different lengths. A tip can describe
  // several calculations, so counting tips as solution steps misleads.
  const storyGuide = family && conceptId === 'arith.word.multi_step'
  function renderSteps(index: number) {
    const steps = kps[index]?.subgoals
    if (!steps?.length || !answeredSections.has(index)) return null
    return (
      <details
        id={`lesson-steps-${index}`}
        className={family ? 'mt-4' : 'mt-3'}
        open={family ? sectionDisclosure(conceptId, index, 'steps') : undefined}
        onToggle={family && index === kpIndex ? event => {
          saveDisclosure(index, 'steps', event.currentTarget.open)
        } : undefined}
      >
        <summary
          onClick={rememberDisclosure(index, 'steps')}
          className={family ? 'text-sm font-medium text-[#c5d6f2] cursor-pointer hover:text-[#ffd479] py-1' : 'font-mono text-[11px] text-mathua-muted cursor-pointer hover:text-mathua-blue'}
        >{storyGuide ? 'Planning tips' : `Steps (${steps.length})`}</summary>
        <ol className={family ? 'mt-2 space-y-2' : 'mt-2 space-y-1.5'}>
          {steps.map((s, i) => <li key={i} className={family ? 'text-[14.5px] leading-[1.55] text-[#dce7fa]' : 'font-mono text-xs text-mathua-secondary'}>{storyGuide ? 'Tip' : 'Step'} {i + 1}: <KatexContent className={family ? '[&_p]:inline [&_p]:m-0' : undefined}>{s}</KatexContent></li>)}
        </ol>
      </details>
    )
  }

  // A new lesson uses the introduction. A restored lesson uses the section
  // disclosure even for section one. Both must teach the same example.
  function renderFamilyExample(index: number, open: boolean) {
    const kp = kps[index]
    const prediction = kp?.think_prompt
    const modelPrompt = mixedLesson && prediction
    const exampleFirst = prediction && !kp.diagram_first
    const showShared = index === 0 ? !modelPrompt : /\bthe diagram\b/i.test(kp?.worked_example || '')
    const explanation = (
      <KatexContent className="mt-4 text-[16px] leading-[1.65] text-[#fff9ec] whitespace-pre-wrap">
        {kp?.worked_example || 'Worked example unavailable, start practicing instead.'}
      </KatexContent>
    )
    return (
      <>
        {open && modelPrompt && <MixedNumberPrediction prompt={modelPrompt} />}
        {exampleFirst && explanation}
        {kp?.visual ? (
          <VisualFigure visual={kp.visual} />
        ) : (
          <>
            <LessonAssets assets={kp?.assets} />
            {showShared && diagram && (
              <figure className="mt-4">
                <LessonDiagram
                  src={diagramAlt ? diagram : (familyTablesDiagram ? FAMILY_TABLES_DIAGRAM.src : diagram)}
                  alt={diagramAlt ?? (familyTablesDiagram ? FAMILY_TABLES_DIAGRAM.alt : `Diagram for ${kp?.label || 'this topic'}`)}
                  maxHeight={diagramMaxHeight ?? (familyTablesDiagram ? FAMILY_TABLES_DIAGRAM.maxHeight : undefined)}
                />
              </figure>
            )}
          </>
        )}
        {!exampleFirst && explanation}
        {open && kp?.worked_example && (
          <div className="mt-3">
            <ReadAloudButton text={kp.worked_example} />
          </div>
        )}
      </>
    )
  }

  const lastTaskAdjustment = entries.reduce<QEntry['feedback']>((found, e) => {
    if (e.kind === 'q' && e.feedback && ((e.feedback.xpAdjustment ?? 0) !== 0 || e.feedback.xpNote)) return e.feedback
    return found
  }, null)

  return (
    <div className="max-w-2xl mx-auto">
      <div className={family ? 'py-2 mb-4 flex flex-wrap items-center gap-2 text-[13px] font-medium text-[#c5d6f2] border-b border-[#2b4269]' : 'sticky top-0 z-10 bg-mathua-bg backdrop-blur py-2 mb-4 flex items-center gap-2 font-mono text-[11px] text-mathua-muted border-b border-mathua-border'}>
        {family && back && (
          <Link href={back.href} className="mr-2 text-[#ffd479] hover:underline">
            ← Back to {returnToLabel}
          </Link>
        )}
        {!(entries.length === 1 && hasCooldown) && (
          <span>Section {Math.min(kpIndex + 1, Math.max(kps.length, 1))} of {Math.max(kps.length, 1)}</span>
        )}
        {totalAnswered > 0 && <span>· {totalCorrect}/{totalAnswered} correct</span>}
        {!family && totalXP !== 0 && <span className={totalXP > 0 ? 'text-yellow-400' : 'text-mathua-red'}>· {totalXP > 0 ? '+' : ''}{totalXP} XP</span>}
        {band && (
          <span title="How you're doing on this concept, from your recent answers. Progress only, mastery is decided separately.">
            · {band}
          </span>
        )}
      </div>

      {!family && prerequisites.length > 0 && !bannerDismissed && !practiceBlocked && (
        <PrerequisitePanel
          prerequisites={prerequisites}
          returnStack={prereqStack}
          heading={`Prerequisites (${prerequisites.length})`}
          intro={prereqIntro}
          onDismiss={() => setBannerDismissed(true)}
        />
      )}

      {error && <p className="mb-4 font-mono text-xs text-red-400">{error}</p>}

      {recentFinish && (
        <div className="mb-4 rounded-xl border border-[#3c5684] bg-[#132343] p-4 text-[#fff9ec]">
          {back && returnToLabel ? (
            <p>You finished this round today. If you need more practice before {returnToLabel}, choose Practice again. Watch for the link to go back.</p>
          ) : (
            <p>You finished this round today. You can move on. {skyCheckGuide}</p>
          )}
          {familyHome}
        </div>
      )}
      {isMastered && family && <p className="mb-4">You’ve already learned this. {familyHome}</p>}
      {!family && isMastered && (
        <div className="border border-mathua-green-faint bg-mathua-surface p-5 mb-4">
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
            <div>
              <p className="font-mono text-xs text-green-400">✓ You have mastered this concept</p>
              <p className="mt-1 font-mono text-[11px] text-mathua-secondary">
                You can move on to the next recommended concept or practice this lesson again below.
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-2 shrink-0">
              {canContinue && nextShelf && (
                <Link
                  href={nextShelf.next.href}
                  className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-4 py-2 font-mono text-xs inline-flex items-center min-h-[40px]"
                >
                  Continue to Next Concept ({nextShelf.next.title}) →
                </Link>
              )}
              {nextLoading && (
                <span className="font-mono text-xs text-mathua-muted px-4 py-2 inline-flex items-center min-h-[40px]">
                  Finding next concept…
                </span>
              )}
              {!nextLoading && nextSettled && !canContinue && (
                <Link
                  href="/learn"
                  className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-4 py-2 font-mono text-xs inline-flex items-center min-h-[40px]"
                >
                  Continue to Next Concept →
                </Link>
              )}
              <Link
                href="/profile"
                className="border border-mathua-border px-4 py-2 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue inline-flex items-center min-h-[40px]"
              >
                Profile
              </Link>
            </div>
          </div>
        </div>
      )}

      {/* The reference layer, in the flow.
          This replaces the "Reference" link the done card used to carry to `/study`: the same
          material, reachable without leaving the questions, and impossible to wander off in, 
          there is nothing in it that navigates. Collapsed by default, so it never stands between
          a learner and the first question; the worked example above it is the intended first
          read. It renders no mastery state and awards nothing, which is the point: reading
          explains, and only an answer moves the concept. */}
      {!family && <ConceptReference conceptId={conceptId} />}

      <div className="space-y-4">
        {entries.map(e => {
          if (e.kind === 'intro') {
            const ikp = kps[e.kpIndex]
            const hasThinkPrompt = Boolean(family && ikp?.think_prompt)
            const explanationRevealed = !hasThinkPrompt || Boolean(revealedIntroKeys[e.key])
            const revealId = `think-reveal-${e.key}`
            return (
              <div key={e.key} className={family ? 'rounded-2xl border border-[#324a76] bg-mathua-surface p-4 sm:p-6 shadow-[0_10px_28px_rgba(6,12,28,0.28)]' : 'border border-mathua-border bg-mathua-surface p-6'}>
                <p className={family ? 'text-xs font-semibold uppercase tracking-wider text-[#9ec5ff]' : 'font-mono text-[11px] uppercase tracking-wider text-mathua-muted'}>{ikp?.label || 'Learn'}</p>
                {hasThinkPrompt && ikp?.think_prompt && (
                  <div className="mt-3 rounded-xl border border-[#4a6494] bg-[#111f3b] p-4" data-testid="think-before-reveal">
                    <p className="text-xs font-semibold uppercase tracking-wider text-[#ffd479]">Think first</p>
                    <KatexContent className="mt-2 text-[16px] leading-[1.6] text-[#fff9ec] whitespace-pre-wrap">{ikp.think_prompt}</KatexContent>
                    <div className="mt-3 flex flex-wrap items-center gap-3">
                      <button
                        type="button"
                        aria-expanded={explanationRevealed}
                        aria-controls={revealId}
                        onClick={() => {
                          saveDisclosure(e.kpIndex, 'example', !explanationRevealed)
                          setRevealedIntroKeys(prev => ({ ...prev, [e.key]: !prev[e.key] }))
                        }}
                        className="rounded-xl border border-[#ffd479] bg-[#1a2c4f] text-[#ffd479] hover:bg-[#ffd479]/15 px-4 py-2 text-sm font-semibold min-h-[44px]"
                      >
                        {explanationRevealed ? 'Hide explanation' : 'Show why →'}
                      </button>
                      <ReadAloudButton text={ikp.think_prompt} />
                    </div>
                  </div>
                )}
                {explanationRevealed && (
                  <div id={revealId}>
                    {family ? renderFamilyExample(e.kpIndex, true) : (
                      <>
                        <KatexContent className="mt-3 text-sm text-mathua-primary whitespace-pre-wrap">{ikp?.worked_example || 'Worked example unavailable, start practicing instead.'}</KatexContent>
                        {/* Figures for this knowledge point, plus the concept's own diagram. The
                            worked example is text lifted out of the lesson body, so its figures do
                            not come with it; selecting them per knowledge point is what keeps the
                            shorter surface shorter without discarding instruction. */}
                        {ikp?.visual ? (
                          <VisualFigure visual={ikp.visual} />
                        ) : (
                          <>
                            <LessonAssets assets={ikp?.assets} />
                            {diagram && (
                              <figure className="mt-4">
                                <LessonDiagram
                                  src={diagramAlt ? diagram : (familyTablesDiagram ? FAMILY_TABLES_DIAGRAM.src : diagram)}
                                  alt={diagramAlt ?? (familyTablesDiagram ? FAMILY_TABLES_DIAGRAM.alt : `Diagram for ${ikp?.label || 'this topic'}`)}
                                  maxHeight={diagramMaxHeight ?? (familyTablesDiagram ? FAMILY_TABLES_DIAGRAM.maxHeight : undefined)}
                                />
                              </figure>
                            )}
                          </>
                        )}
                      </>
                    )}
                  </div>
                )}
                {renderSteps(e.kpIndex)}
                {/* Progression, not a waiver: the feed is append-only, so the
                    example stays on screen as scrollback, nothing is skipped.
                    Matches the kpdiv "Next: … (worked example)" label below, and
                    MA has no skip affordance at all: the worked example is the
                    scaffolding for the question that follows (example-problem
                    pair), so the label must not invite bypassing it. */}
                <div className="mt-5 flex flex-wrap items-center gap-3">
                  {!practiceStarted && (
                    <button type="button" onClick={startPracticing} disabled={startingPractice} className={family ? 'rounded-xl bg-[#ffd479] text-[#101b35] hover:bg-[#ffe19c] px-6 py-2.5 text-[15px] font-semibold min-h-[46px] disabled:opacity-50' : 'border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2.5 font-mono text-xs min-h-[44px] disabled:opacity-50'}>
                      {isMastered || recentFinish ? 'Practice again →' : family && hasThinkPrompt && !explanationRevealed ? 'Try it →' : 'Next →'}
                    </button>
                  )}
                  {isMastered && canContinue && nextShelf && (
                    <Link
                      href={nextShelf.next.href}
                      className={family ? 'rounded-xl border border-[#4a6494] bg-[#1a2c4f] text-[#fff9ec] hover:border-[#ffd479] hover:text-[#ffd479] px-5 py-2.5 text-[15px] font-medium min-h-[46px] inline-flex items-center' : 'border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue px-6 py-2.5 font-mono text-xs min-h-[44px] inline-flex items-center'}
                    >
                      Continue to Next Concept →
                    </Link>
                  )}
                </div>
              </div>
            )
          }
          if (e.kind === 'kpdiv') {
            const ikp = kps[e.kpIndex]
            const hasThink = Boolean(family && !e.reference && ikp?.think_prompt)
            const isKpOpen = hasThink ? Boolean(revealedKpDivs[e.key]) : !(closedKpDivs[e.key] ?? e.reference)
            return (
              <div key={e.key} ref={e.key === introducingKey ? sectionStartRef : undefined} tabIndex={family ? -1 : undefined} className={family ? 'border-t border-[#3b578a] pt-5 space-y-3' : 'border-t-2 border-mathua-blue pt-4 space-y-3'}>
                {hasThink && ikp?.think_prompt && (
                  <div
                    data-testid="think-before-reveal"
                    className="rounded-xl border border-[#ffd479]/55 bg-[#12213f] p-4"
                  >
                    <p className="text-xs font-semibold uppercase tracking-wider text-[#ffd479]">Think first — predict before you look</p>
                    <KatexContent className="mt-2 text-[16px] leading-[1.6] text-[#fff9ec] whitespace-pre-wrap">{ikp.think_prompt}</KatexContent>
                    <ReadAloudButton text={ikp.think_prompt} />
                    {!isKpOpen && (
                      <div className="mt-3">
                        <button
                          type="button"
                          onClick={() => {
                          saveDisclosure(e.kpIndex, 'example', true)
                            setRevealedKpDivs(prev => ({ ...prev, [e.key]: true }))
                          }}
                          className="min-h-[44px] rounded-lg border border-[#ffd479]/65 bg-[#1b2f58] px-4 py-2 text-sm font-semibold text-[#fff9ec] hover:bg-[#243d70] cursor-pointer"
                        >
                          Show why →
                        </button>
                      </div>
                    )}
                  </div>
                )}
                <details
                  open={family ? isKpOpen : undefined}
                  onToggle={family ? (ev) => {
                    const isOpen = ev.currentTarget.open
                    if (hasThink) {
                      saveDisclosure(e.kpIndex, 'example', isOpen)
                      setRevealedKpDivs(prev => (Boolean(prev[e.key]) === isOpen ? prev : { ...prev, [e.key]: isOpen }))
                    } else {
                      setClosedKpDivs(prev => (prev[e.key] === !isOpen ? prev : { ...prev, [e.key]: !isOpen }))
                    }
                  } : undefined}
                  className={family ? 'rounded-xl border border-[#324a76] bg-mathua-surface px-4 py-3' : undefined}
                >
                  <summary
                    onClick={hasThink ? rememberDisclosure(e.kpIndex, 'example') : undefined}
                    className={family ? 'text-sm font-semibold text-[#9ec5ff] cursor-pointer py-1' : 'font-mono text-[11px] uppercase tracking-wider text-mathua-blue cursor-pointer'}
                  >{family && (hasDone || e.reference) ? 'Review: ' : 'Next: '}{ikp?.label || `Knowledge point ${e.kpIndex + 1}`} (worked example)</summary>
                  {family ? ((!e.reference || isKpOpen) && renderFamilyExample(e.kpIndex, isKpOpen)) : (
                    <>
                      <KatexContent className="mt-2 text-sm text-mathua-primary whitespace-pre-wrap">{ikp?.worked_example || ''}</KatexContent>
                      <LessonAssets assets={ikp?.assets} />
                    </>
                  )}
                </details>
                {family && renderSteps(e.kpIndex)}
              </div>
            )
          }
          if (e.kind === 'halt') {
            if (family) {
              const guide = `lesson-steps-${e.kpIndex}`
              if (!kps[e.kpIndex]?.subgoals?.length || !answeredSections.has(e.kpIndex)) {
                return <p key={e.key}>Let’s pause. Look back at the worked example before trying again.</p>
              }
              return (
                <p key={e.key}>
                  Let’s pause.{' '}
                  <button
                    type="button"
                    className="min-h-[44px] text-[#9ec5ff] underline cursor-pointer"
                    aria-controls={guide}
                    onClick={() => {
                      const list = document.getElementById(guide) as HTMLDetailsElement | null
                      if (!list) return
                      list.open = true
                      saveDisclosure(e.kpIndex, 'steps', true)
                      list.querySelector('summary')?.focus({ preventScroll: true })
                      list.scrollIntoView?.({ block: 'start' })
                    }}
                  >{storyGuide ? 'Review planning tips' : 'Review the steps'}</button>{' '}
                  and try the next problem.
                </p>
              )
            }
            return (
              <div key={e.key} className="border border-mathua-red-faint bg-mathua-surface p-5">
                <p className="font-mono text-xs text-red-400">Stepping down a level, easier question below.</p>
                <div className="mt-3 flex flex-wrap gap-2">
                  {/* A prerequisite is reference here too: study the material rather than being
                      sent to a tutorial under the name of a check. Practising it is a separate,
                      eligibility-gated step on that concept's own page. */}
                  {prerequisites.slice(0, 2).map(p => (
                    <Link key={p.conceptId} href={withReturnStack(studyConceptPath(p.conceptId), prereqStack)} className="border border-mathua-border px-4 py-2 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue inline-flex items-center">Study {p.title}</Link>
                  ))}
                  <Link href="/profile" className="border border-mathua-border px-4 py-2 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue inline-flex items-center">Other task →</Link>
                </div>
              </div>
            )
          }
          if (e.kind === 'prereq_gate') {
            const detailById = new Map((e.blockedPrerequisites ?? []).map(p => [p.conceptId, p]))
            const gatePrereqs: EligibilityPrereq[] = (e.blockedPrerequisiteIds.length ? e.blockedPrerequisiteIds : prerequisites.flatMap(p => p.met ? [] : [p.conceptId])).map(id => {
              const fromDetail = detailById.get(id)
              if (fromDetail) return fromDetail
              const fromReadiness = prerequisites.find(p => p.conceptId === id)
              const item: EligibilityPrereq = {
                conceptId: id,
                title: fromReadiness?.title ?? concepts.find(c => c.id === id)?.label ?? id,
                state: fromReadiness?.state ?? '',
                met: false,
              }
              if (fromReadiness?.practiceHold) item.practiceHold = fromReadiness.practiceHold
              if (fromReadiness?.eligible !== undefined) {
                item.eligible = fromReadiness.eligible
              }
              return item
            })
            return (
              <div key={e.key} data-testid="prereq-gate-card">
                <PrerequisitePanel
                  heading="Review prerequisites to continue"
                  intro={family
                    ? 'Before the next question, finish the prerequisite lesson below. Your progress here is saved so you can come right back.'
                    : 'Study the prerequisites below, then use their practice action. Return here when you are ready.'}
                  prerequisites={gatePrereqs}
                  returnStack={prereqStack}
                  actionTarget={family ? 'learn' : 'study'}
                />
              </div>
            )
          }
          if (e.kind === 'cooldown') {
            return (
              <section
                key={e.key}
                role="status"
                className="mt-4 rounded-2xl border border-[#ffcd79]/40 bg-[#1a294d]/90 p-5 text-[#fff9ec]"
              >
                <h2 className="text-base font-semibold">{conceptTitle}</h2>
                <p className="mt-2 font-medium">Good place to take a short break</p>
                <p className="mt-2 text-sm text-[#fff9ec]/90">
                  {e.nextHref
                    ? 'Your progress on this lesson is saved. Switch to another topic for now and come back fresh later.'
                    : 'Your progress on this lesson is saved. Take a break for now and come back fresh later.'}
                </p>
                <div className="mt-4 flex flex-wrap gap-3">
                  {e.nextHref && e.nextLabel && (
                    <Link
                      href={e.nextHref}
                      prefetch={false}
                      className="inline-flex items-center min-h-[44px] rounded-xl bg-[#ffcd79] px-5 py-2 font-semibold text-[#101b35]"
                    >
                      {e.nextLabel}
                    </Link>
                  )}
                  <Link
                    href="/learn"
                    prefetch={false}
                    className={
                      e.nextHref
                        ? 'inline-flex items-center min-h-[44px] rounded-xl border border-[#ffcd79]/50 px-5 py-2 font-semibold text-[#fff9ec]'
                        : 'inline-flex items-center min-h-[44px] rounded-xl bg-[#ffcd79] px-5 py-2 font-semibold text-[#101b35]'
                    }
                  >
                    Back to Learn
                  </Link>
                </div>
              </section>
            )
          }
          if (e.kind === 'study_block_end') {
            return (
              <div key={e.key}>
                <StudyBlockEndingCard
                  highlight={e.highlight}
                  onDone={() => studyTimer.markDoneToday()}
                  onKeepGoing={() => {
                    studyTimer.dismissForToday()
                    studyTimer.markActivity()
                    setEntries(prev => prev.filter(item => item.key !== e.key))
                    if (e.resumeAction === 'done') {
                      setEntries(prev => [...prev, { key: nextKey(), kind: 'done', note: e.doneNote }])
                      return
                    }
                    if (e.resumeAction === 'advance' && e.fromEntry) {
                      void advanceSection(e.fromEntry, 'complete')
                      return
                    }
                    if (e.fromEntry) {
                      if (e.hadHalt) {
                        const section = e.fromEntry.kpIndex
                        setEntries(prev => [...prev, { key: nextKey(), kind: 'halt', kpIndex: section }])
                      }
                      void continueInSection(e.fromEntry, e.nextDiff ?? difficulty, e.retryFocus)
                    }
                  }}
                />
              </div>
            )
          }
          if (e.kind === 'done') {
            if (family) return (
              <section key={e.key} ref={completionRef} tabIndex={-1} aria-label={endLabel} className={`${studyBlockStyles.lessonDone} overflow-hidden rounded-2xl border border-[#3c5684] bg-[#132343] text-[#fff9ec] shadow-[0_12px_32px_rgba(6,12,28,0.34)]`}>
                <div className={studyBlockStyles.lessonDoneScene}>
                  <Observatory compact lit className={studyBlockStyles.lessonDoneRidge} />
                </div>
                <div className="p-5">
                  <p className="text-xs font-bold uppercase tracking-[0.14em] text-[#ffcf82]">{endLabel}</p>
                  <p className="mt-1.5 text-[17px] font-medium text-[#fff9ec]">
                    {remaining ? 'Nice work on' : 'Nice work finishing'} {conceptTitle}{totalAnswered > 0 ? ` (${totalCorrect} of ${totalAnswered} right this round)` : ''}!
                  </p>
                  <p className="mt-1.5 text-sm text-[#dbe5ff]">
                    This topic is now charted in your Night Sky.{' '}
                    {back ? 'Fresh answers you get right on your own help your star shine.' : skyCheckGuide}
                  </p>
                  {back && (
                    <p role="status" className="mt-1.5 text-sm text-[#dbe5ff]">
                      {remaining
                        ? `Before ${returnToLabel}, try at least ${remaining} more ${remaining === 1 ? 'problem' : 'problems'} here.`
                        : returnAdvice?.ready
                          ? `You can open ${returnToLabel} now.`
                          : returnAdvice?.met
                            ? 'You’ve done enough here. Go back to see what’s next.'
                            : 'Go back to see if you need another round or can move on.'}
                    </p>
                  )}
                  {e.note && <p role="status" className="mt-1.5 text-sm text-[#dbe5ff]">{e.note}</p>}
                  <div className="flex flex-wrap items-center gap-3">
                    {back && remaining !== undefined && (
                      <button type="button" onClick={() => practiceAgain(trail)} className="mt-4 inline-flex items-center min-h-[44px] rounded-xl bg-[#ffcd79] px-5 py-2 font-semibold text-[#101b35]">
                        Practice again →
                      </button>
                    )}
                    {back && (
                      <Link
                        href={back.href}
                        className={`mt-4 inline-flex items-center min-h-[44px] rounded-xl px-5 py-2 font-semibold ${remaining ? 'border border-[#9de9ff] text-[#9de9ff]' : 'bg-[#ffcd79] text-[#101b35]'}`}
                      >
                        ← Back to {returnToLabel}
                      </Link>
                    )}
                    {familyHome}
                  </div>
                </div>
              </section>
            )
            const upcoming: LockedSuccessor[] = upcomingLocked(catalogEntries(), shelfProgress, conceptId)
            return (
              <div key={e.key} className="border border-mathua-green-faint bg-mathua-surface p-6">
                <p className="font-mono text-xs text-green-400">✓ Complete, {totalCorrect}/{totalAnswered} correct · {band}</p>
                <XPTaskSummary
                  answerXP={totalAnswerXP}
                  adjustment={totalAdjustment}
                  note={lastTaskAdjustment?.xpNote}
                  source={lastTaskAdjustment?.xpSource}
                  className="mt-4"
                />
                {e.note && <p role="status" className="mt-2 font-mono text-[11px] text-mathua-secondary">{e.note}</p>}
                <p className="mt-2 font-mono text-[11px] text-mathua-secondary">Scroll up to review anything. Reviews are scheduled automatically.</p>
                <div className="mt-4 flex flex-wrap gap-2">
                  {back && <Link href={back.href} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-5 py-2 font-mono text-xs inline-flex items-center min-h-[40px]">← Back to {returnToLabel}</Link>}
                  {nextLoading && <span className="font-mono text-xs text-mathua-muted inline-flex items-center min-h-[40px]">Finding what&apos;s next…</span>}
                  {canContinue && nextShelf && (
                    <Link href={nextShelf.next.href} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-5 py-2 font-mono text-xs inline-flex items-center min-h-[40px]">{nextShelf.next.badge}: {nextShelf.next.title} →</Link>
                  )}
                  {!nextLoading && !nextShelf && (
                    <Link href="/profile" className="border border-mathua-border px-5 py-2 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue inline-flex items-center min-h-[40px]">Back to Profile</Link>
                  )}
                  <button type="button" onClick={() => practiceAgain()} className="border border-mathua-border px-5 py-2 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue inline-flex items-center min-h-[40px]">Practice again</button>
                </div>
                {!nextLoading && nextShelf && nextShelf.alternatives.length > 0 && (
                  <details className="mt-3 border border-mathua-border">
                    <summary className="font-mono text-[11px] text-mathua-secondary cursor-pointer px-4 py-2.5">
                      Or pick something else ({nextShelf.alternatives.length})
                    </summary>
                    <div className="px-4 pb-4 grid grid-cols-1 sm:grid-cols-2 gap-2">
                      {nextShelf.alternatives.map((it, i) => (
                        <Link
                          key={`${it.kind}:${it.href}:${i}`}
                          href={it.href}
                          className="border border-mathua-border p-3 hover:border-mathua-blue transition-colors block min-w-0"
                        >
                          <div className="font-mono text-xs text-mathua-primary truncate">{it.title}</div>
                          <div className="mt-1 font-mono text-[11px] text-mathua-blue">{it.cta}</div>
                        </Link>
                      ))}
                    </div>
                  </details>
                )}
                {upcoming.length > 0 && (
                  <div className="mt-3 border border-mathua-border">
                    <p className="font-mono text-[11px] text-mathua-secondary px-4 py-2.5">
                      Coming up, unlocks once this concept is mastered
                    </p>
                    <div className="px-4 pb-4 grid grid-cols-1 sm:grid-cols-2 gap-2">
                      {upcoming.map(u => (
                        <Link
                          key={u.id}
                          href={`/learn?concept=${encodeURIComponent(u.id)}`}
                          className="border border-mathua-border p-3 hover:border-mathua-blue transition-colors block min-w-0"
                        >
                          <div className="font-mono text-xs text-mathua-primary truncate">{u.label}</div>
                          <div className="mt-1 font-mono text-[11px] text-mathua-muted">Needs: {u.missing.join(', ')}</div>
                        </Link>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )
          }
          const qe = e as QEntry
          // A buffered question and a background refill can require different input.
          const format = family
            ? formatForQuestion({ grading_type: conceptGradingType, answer_hint: qe.q.answer_hint, answer_input_mode: qe.q.answer_input_mode })
            : legacyFormat
          const locked = qe.feedback !== null
          const blocked = qe.blockedPrerequisiteIds !== undefined
          const missCue = family && locked && qe.feedback && !qe.feedback.correct
            ? ((qe.feedback.diagnosis ?? '').trim() || substantiveGraderFeedback(qe.feedback.graderFeedback))
            : ''
          const gateWorkedAnswer = Boolean(family && locked && qe.feedback && !qe.feedback.correct && missCue)
          const workedAnswerVisible = !gateWorkedAnswer || Boolean(revealedWorkedAnswers[qe.key])
          const visualLocked = locked && workedAnswerVisible
          const cueOnly = !workedAnswerVisible
          const showProofAfterCue = family && qe.feedback?.correct === false
          const isSlice2Interactive = family && isSlice2InteractiveSubmission(conceptId, qe.q.question)
          // The learner may explore a cue locally. Only the open problem can
          // write an answer or a draft. Keep proofs behind Show worked answer.
          const visualDisabled = blocked || qe.checking
          const fade = !locked && consecutive >= 1
          const visuals = family && (
            <>
              <FractionPracticeVisual
                key={`frac-${qe.key}:${qe.servedAt}`}
                conceptId={conceptId}
                question={qe.q.question}
                value={qe.answer}
                onChange={v => { if (!locked) setEntry(qe.key, { answer: v, error: '' }) }}
                locked={visualLocked}
                disabled={visualDisabled}
                correct={qe.feedback?.correct}
                expectedAnswer={workedAnswerVisible ? qe.feedback?.expected : undefined}
                fadeReference={fade}
                cueOnly={cueOnly}
                visualDraft={cueOnly && qe.cueBars !== undefined ? qe.cueBars ?? undefined : qe.visualDraft}
                onCueShading={cueOnly && conceptId === 'frac.ops.compare' ? vd => {
                  if (!stillCurrent()) return
                  comparisonNotes(qe.cueId, qe.q.question, vd ?? null)
                  setEntry(qe.key, { cueBars: vd ?? null })
                } : undefined}
                onVisualDraftChange={!locked && conceptId === 'frac.ops.compare' ? vd => setEntry(qe.key, { visualDraft: vd }) : undefined}
                onStripEdit={!locked && conceptId === 'frac.basics.equivalent' ? (answer, parts) => setEntry(qe.key, {
                  answer, error: '', visualDraft: parts > 1 ? { strip_parts: parts } : undefined,
                }) : undefined}
              />
              {workedAnswerVisible && (
                <PlaceValuePracticeVisual
                  key={`pv-${qe.key}:${qe.servedAt}`}
                  conceptId={conceptId}
                  question={qe.q.question}
                  locked={locked}
                  disabled={visualDisabled}
                  fadeReference={fade}
                  visualDraft={qe.visualDraft}
                  onVisualDraftChange={locked ? undefined : vd => setEntry(qe.key, { visualDraft: vd })}
                />
              )}
              {workedAnswerVisible && (
                <LessonBoxes.Provider value={[qe.visualDraft?.scratch_boxes ?? {}, update => editBoxes(qe, update)]}>
                  <MultiplicationPracticeVisual
                    conceptId={conceptId}
                    question={qe.q.question}
                    locked={locked}
                    disabled={visualDisabled}
                    fadeReference={fade}
                  />
                  <DivisionMixedPracticeVisual
                    conceptId={conceptId}
                    question={qe.q.question}
                    locked={locked}
                    disabled={visualDisabled}
                    fadeReference={fade}
                  />
                  <OAPracticeVisual
                    conceptId={conceptId}
                    question={qe.q.question}
                    locked={locked}
                    disabled={visualDisabled}
                    fadeReference={fade}
                  />
                </LessonBoxes.Provider>
              )}
              {cueOnly && conceptId === 'prealg.func.rule' && (
                <OAPracticeVisual conceptId={conceptId} question={qe.q.question} locked />
              )}
              <Slice2PracticeVisual
                key={`${qe.key}:${qe.servedAt}:${cueOnly}`}
                conceptId={conceptId}
                question={qe.q.question}
                locked={visualLocked || (locked && isSlice2Interactive)}
                cueOnly={cueOnly}
                disabled={visualDisabled}
                fadeReference={fade}
                value={qe.answer}
                onAnswerChange={locked ? undefined : v => setEntry(qe.key, { answer: v })}
                visualDraft={qe.visualDraft}
                onVisualDraftChange={!locked && (conceptId === 'arith.dec.add' || conceptId === 'geo.basic.angle_measure')
                  ? vd => setEntry(qe.key, { visualDraft: vd }) : undefined}
              />
            </>
          )
          const options = parseChoices(qe.q.question)
          const hasChoices = options !== null
          const isDivRemainder = family && asksForQuotientAndRemainder(conceptId, qe.q.question)
          const familyWholeNumber = family && !hasChoices && !isSlice2Interactive && !isDivRemainder && format.inputMode === 'numeric' && (!conceptId.startsWith('frac.') || conceptId === 'frac.basics.parts') && !conceptId.startsWith('arith.dec.') && conceptId !== 'stat.data.line_plot'
          const practiceHint = hasChoices
            ? 'Tap an option or type its letter.'
            : isSlice2Interactive && conceptId === 'stat.data.line_plot'
              ? 'Tap tick columns to place one X for each measurement, then press Check.'
              : isSlice2Interactive && conceptId === 'geo.basic.angle_measure'
                ? 'Align the yellow ray with the requested degree mark on the protractor, then press Check.'
                : isDivRemainder
                  ? QUOTIENT_REMAINDER_HINT
                  : family
                    ? familyAnswerHint(conceptId, qe.q.question, familyWholeNumber ? 'Enter one whole number.' : format.hint)
                    : format.hint
          const promptStem = stemWithoutChoices(qe.q.question)
          const showPracticeHint = Boolean(practiceHint) && !(family && promptStem.toLowerCase().includes(practiceHint.toLowerCase()))
          return (
            <div key={qe.key} ref={qe.key === lastEntryKey ? questionCardRef : undefined} tabIndex={family && qe.key === lastEntryKey ? -1 : undefined} className={family ? `clear-of-tabs rounded-2xl border bg-mathua-surface p-4 sm:p-6 shadow-[0_10px_28px_rgba(6,12,28,0.28)] ${qe.feedback?.correct ? `border-[#34d399]/65${qe.feedback.justConfirmed ? ' nightfall-correct-shimmer' : ''}` : qe.feedback ? 'border-[#e4aa5a]/65' : 'border-[#324a76]'}` : `clear-of-tabs border bg-mathua-surface p-6 ${qe.feedback?.correct ? 'border-mathua-green-faint' : qe.feedback ? 'border-mathua-red-faint' : 'border-mathua-border'}`}>
              {returnAdvice?.ready && back && !locked && !blocked && qe.key === lastEntryKey && (
                <div role="status" className="mb-3">
                  <Link href={back.href} className="inline-flex min-h-[44px] items-center text-[#9de9ff] underline">
                    You can go back now → {returnToLabel}
                  </Link>
                </div>
              )}
              <KatexContent className={family ? 'text-[16.5px] leading-[1.6] text-[#fff9ec] whitespace-pre-wrap' : 'text-sm text-mathua-primary font-mono whitespace-pre-wrap'}>{promptStem}</KatexContent>
              {family && !locked && !blocked && (
                <div className="mt-2">
                  <ReadAloudButton text={promptStem} />
                </div>
              )}
              {!showProofAfterCue && visuals}
              <ChoiceOptions question={qe.q.question} value={qe.answer} onPick={v => setEntry(qe.key, { answer: v, error: '' })} disabled={locked || blocked || qe.checking} expectedAnswer={family && locked && qe.feedback && workedAnswerVisible ? qe.feedback.expected : undefined} />
              {family && !locked && !blocked && !hasChoices &&
                (conceptId === 'frac.mixed.add' || conceptId === 'frac.mixed.sub' ||
                  (conceptId === 'frac.mixed.convert' && /to a mixed number/i.test(promptStem))) && (
                <p className="mb-2 hidden text-sm text-[#c5d6f2] [@media(pointer:coarse)]:block">
                  For a mixed number, type the whole number first. Then tap <strong>n/d</strong> on the math keyboard.
                </p>
              )}
              {!locked && !blocked && (
                <form ref={qe.key === lastEntryKey ? answerFormRef : undefined} onSubmit={ev => { ev.preventDefault(); handleCheck(qe.key) }} className={family && hasChoices && !isSlice2Interactive ? 'clear-of-tabs mt-3 flex flex-row items-center justify-between gap-3' : 'clear-of-tabs mt-3 flex flex-col sm:flex-row gap-2'}>
                  {!isSlice2Interactive && (
                    family && hasChoices ? (
                      <div className="flex items-center gap-2">
                        <label htmlFor={`learn-answer-${qe.key}`} className="text-[13.5px] font-medium text-[#c5d6f2]">
                          Choice
                        </label>
                        <input
                          id={`learn-answer-${qe.key}`}
                          ref={qe.key === lastEntryKey ? choiceFocusRef : undefined}
                          type="text"
                          inputMode="text"
                          autoComplete="off"
                          autoCapitalize="characters"
                          maxLength={4}
                          aria-label="Your answer"
                          placeholder={`A\u2013${options.at(-1)!.letter}`}
                          disabled={qe.checking}
                          value={qe.answer}
                          onChange={ev => setEntry(qe.key, { answer: ev.target.value, error: '' })}
                          className="w-20 h-12 rounded-xl border border-[#3c5684] bg-[#0e1a33] px-3 text-center text-[15px] font-semibold uppercase text-[#fff9ec] placeholder:text-[#7f97be] focus:border-[#ffd479] focus:outline-none disabled:opacity-50"
                        />
                      </div>
                    ) : (
                      <>
                        <label htmlFor={`learn-answer-${qe.key}`} className="sr-only">Your answer</label>
                        <MathAnswerInput
                          key={`${qe.key}:${qe.servedAt}`}
                          id={`learn-answer-${qe.key}`}
                          focusRef={qe.key === lastEntryKey ? answerFocusRef : undefined}
                          value={qe.answer}
                          onChange={v => setEntry(qe.key, { answer: v, error: '' })}
                          onSubmit={() => handleCheck(qe.key)}
                          gradingType={conceptGradingType}
                          conceptId={conceptId}
                          disabled={qe.checking}
                          status={qe.feedback ? (qe.feedback.correct ? 'correct' : 'incorrect') : 'default'}
                          nativeNumber={familyWholeNumber || isDivRemainder}
                          showPalette={!family}
                          inputMode={isDivRemainder ? 'text' : format.inputMode}
                          placeholder="Your answer"
                          className="sm:flex-1"
                        />
                      </>
                    )
                  )}
                  <button type="submit" disabled={qe.checking || !qe.answer.trim()} className={family ? 'rounded-xl bg-[#ffd479] text-[#101b35] hover:bg-[#ffe19c] px-6 h-12 text-[15px] font-semibold disabled:opacity-45 w-auto self-end sm:self-auto shrink-0' : 'border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 h-12 text-sm font-mono disabled:opacity-50 w-auto self-end sm:self-auto shrink-0'}>Check</button>
                </form>
              )}
              {!locked && qe.error && <p ref={family ? revealAnswerNotice : undefined} role="alert" className={family ? 'mt-2 text-sm text-red-300 font-medium' : 'mt-2 font-mono text-xs text-red-400'}>{qe.error}</p>}
              {!locked && !blocked && showPracticeHint && <p className={family ? 'mt-2.5 text-[13.5px] leading-[1.5] text-[#c5d6f2]' : 'mt-2 font-mono text-[11px] text-mathua-muted'}>{practiceHint}</p>}
              {family && !locked && !blocked && sectionMisses >= 2 && !entries.some(
                item => item.kind === 'q' && item.kpIndex === qe.kpIndex && item.feedback && !item.feedback.correct && (item.feedback.consecutiveMiss ?? 0) >= 2,
              ) && (() => {
                const firstSubgoal = stepByStepSubgoal(conceptId, qe.q.question, subgoalSentence(kps[qe.kpIndex]?.subgoals?.[0]))
                return (
                  <>
                    <div data-testid="second-miss-scaffold" className="mt-3 rounded-lg border border-[#ffd479]/40 bg-[#12203a] p-3 text-[14.5px] leading-[1.55] text-[#eef4ff]">
                      <p className="text-xs font-semibold uppercase tracking-wider text-[#ffd479]">Step-by-step check</p>
                      <p className="mt-1">
                        {firstSubgoal
                          ? `Start with Step 1: ${firstSubgoal} Use Scratch work on this problem to write each step before checking.`
                          : 'Slow down and write one step at a time in Scratch work on this problem before checking.'}
                      </p>
                    </div>
                    <AdaptiveReteachPanel
                      conceptId={conceptId}
                      question={qe.q.question}
                      consecutiveMiss={sectionMisses}
                      subgoal={firstSubgoal}
                      isActiveQuestion
                    />
                  </>
                )
              })()}
              {family && !locked && !blocked && !isSlice2Interactive && (
                <div className="mt-3">
                  <Scratch scope="lesson" item={lessonScratchItem(conceptId, qe.kpIndex, qe.q.question)} />
                </div>
              )}
              {blocked && (
                <div>
                  <p className={family ? 'mt-2 text-sm text-[#dce7fa]' : 'mt-2 font-mono text-xs text-mathua-secondary'}>Your answer: {qe.answer}</p>
                  <PrerequisitePanel
                    heading="Review prerequisites to continue"
                    intro={family
                      ? 'Open the prerequisite lesson below to finish it, then come back here. Your answer is saved.'
                      : 'Study the prerequisites below, then use their practice action. Return here when you are ready.'}
                    prerequisites={(qe.blockedPrerequisiteIds?.length ? qe.blockedPrerequisiteIds : prerequisites.flatMap(p => p.met ? [] : [p.conceptId])).map(id => {
                      const match = qe.blockedPrerequisites?.find(p => p.conceptId === id) ?? prerequisites.find(p => p.conceptId === id)
                      return match ? { ...match, met: false } : {
                        conceptId: id,
                        title: concepts.find(c => c.id === id)?.label ?? id,
                        state: '',
                        met: false,
                      }
                    })}
                    returnStack={prereqStack}
                    actionTarget={family ? 'learn' : 'study'}
                  />
                  <button type="button" onClick={() => practiceAgain()} className={family ? 'mt-3 rounded-xl border border-[#4a6494] bg-[#1a2c4f] px-4 py-2 text-sm font-medium text-[#fff9ec] hover:border-[#ffd479]' : 'mt-3 border border-mathua-border px-4 py-2 font-mono text-xs text-mathua-secondary hover:text-mathua-blue'}>Restart lesson</button>
                </div>
              )}
              {!family && (
                <div className="mt-2 flex justify-end">
                  <ReportButton
                    key={`learn-${qe.key}`}
                    conceptId={conceptId}
                    kind="question"
                    question={qe.q.question}
                    source="practice"
                    answerGiven={qe.answer}
                    gradingType={conceptGradingType}
                    answerHint={format.hint}
                    answerInputMode={format.inputMode}
                  />
                </div>
              )}
              {locked && qe.feedback && (
                <div
                  ref={qe.key === lastMissKey ? lastMissFeedbackRef : undefined}
                  tabIndex={family && !qe.feedback.correct ? -1 : undefined}
                  data-feedback-card={qe.feedback.correct ? 'correct' : 'miss'}
                  className={family ? `mt-4 rounded-xl border p-4 ${qe.feedback.correct ? 'border-[#34d399]/50 bg-[#0f2b2a]/70' : 'border-[#e4aa5a]/55 bg-[#1b2742]'}` : 'mt-3'}
                >
                  <p className={family ? `text-[15px] font-semibold ${qe.feedback.correct ? 'text-[#6ee7b7]' : 'text-[#ffd791]'}` : `font-mono text-xs ${qe.feedback.correct ? 'text-green-400' : 'text-red-400'}`}>
                    {qe.feedback.correct
                      ? (family ? '✓ Correct' : `✓ ${qe.feedback.xp ? `+${qe.feedback.xp} XP` : 'Correct'}`)
                      : family
                        ? 'Let’s look at this one.'
                        : '✗ Not quite.'}{' '}
                    <span className={family ? 'font-normal text-[#d8e3fa]' : 'text-mathua-muted'}>
                      {family ? 'You answered' : 'you answered'} “{qe.answer}”
                      {(() => {
                        if (!family || !options) return ''
                        const picked = options.find(
                          c => c.letter.toUpperCase() === qe.answer.trim().toUpperCase(),
                        )
                        // The buttons render Markdown. This plain-text recap needs the same literal dollar.
                        return picked ? ` (${picked.text.replaceAll('\\$', '$')})` : ''
                      })()}
                    </span>
                  </p>
                  {prevWasMiss && qe.key === lastMissKey && lastEntry?.kind === 'q' &&
                    !lastEntry.feedback && !lastEntry.blockedPrerequisiteIds && !lastEntry.checking &&
                    !isSlice2InteractiveSubmission(conceptId, lastEntry.q.question) && (
                      <button
                        type="button"
                        className="sr-only focus:not-sr-only focus:underline"
                        onClick={() => {
                          if (choiceFocusRef.current) choiceFocusRef.current.focus()
                          else answerFocusRef.current?.focus({ immediate: true })
                        }}
                      >
                        Go to the next answer
                      </button>
                    )}
                  {family && qe.feedback.correct && qe.feedback.encouragement && (
                    <p className="mt-1.5 text-[15px] font-medium text-[#ffe3a8]" data-testid="lesson-encouragement">
                      {qe.feedback.encouragement}
                    </p>
                  )}
                  {!family && (
                    <XPAdjustmentNote
                      adjustment={qe.feedback.xpAdjustment}
                      note={qe.feedback.xpNote}
                      source={qe.feedback.xpSource}
                      className="mt-2"
                    />
                  )}
                  {family && !qe.feedback.correct && (() => {
                    const secondMiss = (qe.feedback.consecutiveMiss ?? 0) >= 2
                    const firstSubgoal = stepByStepSubgoal(conceptId, qe.q.question, subgoalSentence(kps[qe.kpIndex]?.subgoals?.[0]))
                    return (
                      <>
                        {missCue && (
                          <p data-diagnosis className="mt-2.5 text-[15px] leading-[1.55] font-medium text-[#ffe19c]">
                            {missCue}
                          </p>
                        )}
                        {secondMiss && (
                          <>
                            <div data-testid="second-miss-scaffold" className="mt-2.5 rounded-lg border border-[#ffd479]/40 bg-[#12203a] p-3 text-[14.5px] leading-[1.55] text-[#eef4ff]">
                              <p className="text-xs font-semibold uppercase tracking-wider text-[#ffd479]">Step-by-step check</p>
                              <p className="mt-1">
                                {firstSubgoal
                                  ? `Start with Step 1: ${firstSubgoal} Use Scratch work on the next problem to write each step before checking.`
                                  : 'Slow down and write one step at a time in Scratch work on the next problem before checking.'}
                              </p>
                            </div>
                            <AdaptiveReteachPanel
                              conceptId={conceptId}
                              question={qe.q.question}
                              consecutiveMiss={qe.feedback.consecutiveMiss ?? 0}
                              subgoal={firstSubgoal}
                            />
                          </>
                        )}
                        {gateWorkedAnswer && (
                          <div className="mt-2.5 flex flex-wrap items-center gap-2">
                            <button
                              type="button"
                              aria-expanded={workedAnswerVisible}
                              aria-controls={`worked-answer-${qe.key}`}
                              data-testid="show-worked-answer"
                              onClick={() => setRevealedWorkedAnswers(prev => ({ ...prev, [qe.key]: !prev[qe.key] }))}
                              className="inline-flex min-h-11 items-center rounded-lg border border-[#4a6494] bg-[#132343] px-3.5 py-2 text-sm font-medium text-[#ffd479] hover:border-[#ffd479]"
                            >
                              {workedAnswerVisible ? 'Hide worked answer' : 'Show worked answer'}
                            </button>
                            {!workedAnswerVisible && (
                              <ReadAloudButton text={cueForSpeech(conceptId, missCue)} />
                            )}
                          </div>
                        )}
                      </>
                    )
                  })()}
                  {cueOnly && visuals}
                  {workedAnswerVisible && (
                    <div id={gateWorkedAnswer ? `worked-answer-${qe.key}` : undefined}>
                      {showProofAfterCue && visuals}
                      {family ? (
                        <div className="mt-2 inline-flex flex-wrap items-baseline gap-1.5 text-[15.5px] font-semibold text-[#fff9ec]">
                          <span>Answer:</span>
                          {conceptId === 'arith.compare.whole' && /^\d+(?:,\s*\d+){2}$/.test(qe.feedback.expected) ? (
                            <span>{qe.feedback.expected.replace(/,\s*/g, ', ')}</span>
                          ) : /^\s*(?:[<>]=?|=)\s*$/.test(qe.feedback.expected) ? (
                            <span>{qe.feedback.expected.trim()}</span>
                          ) : /^\s*-?\d{4,}\s*$/.test(qe.feedback.expected) ? (
                            <span>{qe.feedback.expected.trim().replace(/\B(?=(\d{3})+(?!\d))/g, ',')}</span>
                          ) : (
                            <KatexContent className="[&_p]:inline [&_p]:m-0">{qe.feedback.expected}</KatexContent>
                          )}
                        </div>
                      ) : (
                        <p className="mt-1.5 font-mono text-xs text-mathua-primary">
                          Answer:{' '}
                          {/^\s*(?:[<>]=?|=)\s*$/.test(qe.feedback.expected) ? (
                            <span>{qe.feedback.expected.trim()}</span>
                          ) : (
                            <KatexContent>{qe.feedback.expected}</KatexContent>
                          )}
                        </p>
                      )}
                      {/* The explanation is the solution for *this* instance, shown
                          on both verdicts: a correct answer still needs the
                          reasoning that made it right. Guarded on a non-empty
                          string so a server that returns nothing leaves no empty
                          section behind. */}
                      {/* The mistake, when it can be named with certainty. It is
                          a description of what happened, never a hint about what
                          to do, and it is empty far more often than not. */}
                      {qe.feedback.diagnosis && !(family && !qe.feedback.correct) && (
                        <p data-diagnosis className={family ? 'mt-2.5 text-[15px] leading-[1.55] font-medium text-[#ffe19c]' : 'mt-2 font-mono text-[11px] text-mathua-muted'}>{qe.feedback.diagnosis}</p>
                      )}
                      {qe.feedback.text && (() => {
                        const rawHow = qe.feedback.text.trim()
                        if (family && qe.feedback.correct && repeatsVerdict(rawHow, true)) return null
                        const displayHow = missCue && rawHow.startsWith(missCue)
                          ? rawHow.slice(missCue.length).trim()
                          : rawHow
                        const spokenFeedback = [cueForSpeech(conceptId, missCue), displayHow].filter(Boolean).join(' ')
                        return (
                          <div className={family ? 'mt-2.5' : 'mt-1.5'}>
                            {displayHow && (
                              <>
                                <p className={family ? 'text-xs font-semibold uppercase tracking-wider text-[#9ec5ff]' : 'font-mono text-[11px] uppercase tracking-wider text-mathua-muted'}>
                                  {qe.feedback.correct ? 'Why' : 'How'}
                                </p>
                                <KatexContent className={family ? 'mt-1 text-[15px] leading-[1.6] text-[#e6eefc] whitespace-pre-wrap' : 'mt-1 text-xs font-mono text-mathua-secondary whitespace-pre-wrap'}>{displayHow}</KatexContent>
                              </>
                            )}
                            {family && spokenFeedback && (
                              <div className="mt-2">
                                <ReadAloudButton text={spokenFeedback} />
                              </div>
                            )}
                          </div>
                        )
                      })()}
                    </div>
                  )}
                </div>
              )}
              {family && qe.key === lastEntryKey && (
                <div className="mt-2 flex justify-end text-[#bbcae7]">
                  <ReportButton
                    key={`learn-${qe.key}`}
                    conceptId={conceptId}
                    kind="question"
                    question={qe.q.question}
                    source="practice"
                    answerGiven={qe.answer}
                    gradingType={conceptGradingType}
                    answerHint={format.hint}
                    answerInputMode={format.inputMode}
                  />
                </div>
              )}
            </div>
          )
        })}
        {family && needsQuestion && (
          <div role="status" className="rounded-xl border border-[#3c5684] bg-[#132343] p-4 text-[#fff9ec]">
            <p>We couldn’t load the next question. You can try again without answering twice.</p>
            <button
              type="button"
              className="mt-3 min-h-11 px-3 font-semibold text-[#ffd479] underline"
              disabled={loading}
              onClick={() => { void load() }}
            >
              Load next question
            </button>
            {familyHome}
          </div>
        )}
        <div ref={bottomRef} aria-hidden="true" />
      </div>
    </div>
  )
}
