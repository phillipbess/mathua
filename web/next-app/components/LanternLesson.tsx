'use client'

import Link from 'next/link'
import { useCallback, useEffect, useRef, useState, type FocusEvent } from 'react'
import { getGuestId, getToken, getUserInfo } from '../lib/auth'
import { checkLantern, type LanternPage } from '../lib/api'
import { MathAnswerInput } from './math/MathInput'
import LightArray, { type LightGroupFocus } from './nightfall/LightArray'
import { Observatory } from './nightfall/Observatory'
import { Scratch } from './nightfall/Scratch'
import { ReadAloudButton } from './nightfall/LessonTools'
import styles from './LanternLesson.module.css'

function CountLabel({ label }: { label: string }) {
  return <div className={styles.fieldLabel}>
    <span aria-hidden="true">{label}</span> · <span>One whole number</span>
  </div>
}

function PracticeHeading() {
  return (
    <div className={styles.headerRow}>
      <div className={styles.kicker}>Lantern Observatory</div>
      <p className={styles.practiceTag}>Practice · Unscored</p>
    </div>
  )
}

function Ridge({ lit = false }: { lit?: boolean }) {
  return (
    <div className={styles.scene}>
      <Observatory compact={!lit} lit={lit} className={lit ? styles.ridgeComplete : styles.ridge} />
    </div>
  )
}

const amberColumns = '3 × 6 = 18'
const groupedCounts = '(6 × 20) + (6 × 3)'
const example = [
  { math: '6 × 23', text: 'We need 6 rows of 23 lights. Six rows have two tens each. How many tens will that make?' },
  { math: '6 × 20 = 120', text: 'Split each row into 20 and 3. Six groups of 20 make 12 tens, or 120 blue lights.' },
  { math: '6 × 3 = 18', after: amberColumns, text: 'Count the amber lights by rows or columns. Six rows of 3 and 3 columns of 6 count the same 18 lights.' },
  { math: '6 × 23 = 120 + 18 = 138', before: groupedCounts, text: 'Find the number of lights in each pair of parentheses first. Then add the two counts.' },
]

type WallStep = (typeof example)[number]

function spokenStep(part: WallStep) {
  return [part.before, part.math, part.after, part.text].filter(Boolean).join('. ')
}

function WorkedStep({ part }: { part: WallStep }) {
  return <>
    <div className={styles.math}>
      {part.before && <div>{part.before}</div>}
      <div>{part.math}</div>
      {part.after && <div>{part.after}</div>}
    </div>
    <p>{part.text}</p>
  </>
}

const meanings = [
  ['columns', '3 columns of amber diamonds'],
  ['per_row', '3 amber lights in each row'],
  ['whole_wall', '3 amber lights on the whole wall'],
] as const
const action = ['Split each row', 'Light the last 3 columns', 'Add the groups', 'Try a new wall']

function isWall23Step(step: LanternPage['step']): boolean {
  return step === 'wall23'
    || step === 'wall23-meaning'
    || step === 'wall23-amber'
    || step === 'wall23-total'
    || step === 'wall23-done'
}

type WarmupConfirmation = 'none' | 'shown' | 'dismissed'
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

// Contrast a single width's ones with this array, without attributing a strategy.
function singleGroupCue(step: OpenPracticeStep, page: LanternPage, answer: string): string {
  const groups = step === 'stretch' ? page.rows : step === 'transfer' ? 7 : 6
  const width = step === 'stretch' ? page.width : step === 'transfer' ? 24 : step === 'context' ? 22 : 26
  if (!groups || groups < 2 || !width || width < 11) return ''
  const ones = width % 10
  const tens = groups * (width - ones)
  if (!ones || answer !== String(tens + ones)) return ''
  const unit = step === 'context' ? 'boxes' : 'rows'
  return `${answer} is ${tens} plus ${ones}. How many extra ones are in each of the ${groups} ${unit}? Count all those ones before you add them to ${tens}.`
}

function noticeFor(step: LanternPage['step'], trimmed: string, result: { correct?: boolean, lantern: LanternPage }, missCount = 1): string {
  if (result.correct !== false || result.lantern.step !== step) return ''
  if (step === 'wall23') {
    if (missCount >= 2) {
      if (trimmed === '18') return '18 is only the 6 rows of 3 amber diamonds. Now find the 6 rows of 20 blue circles (120) and add 120 + 18.'
      if (trimmed === '120') return '120 is only the 6 rows of 20 blue circles. Now find the 6 rows of 3 amber diamonds (18) and add 120 + 18.'
      return 'Try two small steps: 6 rows of 20 blue circles make 120, and 6 rows of 3 amber diamonds make 18. Now add 120 and 18.'
    }
    if (trimmed === '18') return '18 counts only the amber diamonds. Count both the blue circles and the amber diamonds for the whole wall.'
    if (trimmed === '120') return '120 counts only the blue circles. Include the amber diamonds too for the whole wall.'
    return 'Not quite. Find the blue circles across all 6 rows and the amber diamonds across all 6 rows, then add both parts.'
  }
  if (step === 'wall23-meaning') {
    if (missCount >= 2) return 'One row has 3 diamonds. Two rows already have 6. What does the 3 describe?'
    return 'Count down one amber column: there are 6 amber diamonds stacked from top to bottom, so 3 cannot be all the amber lights on the whole wall.'
  }
  if (step === 'wall23-amber') {
    if (missCount >= 2) {
      if (trimmed === '138') return '138 includes the 120 blue circles too. Leave out the blue circles and count just the 6 rows of 3 amber diamonds: 3, 6, 9, 12, 15 and one more 3.'
      if (trimmed === '3') return '3 is just one row of amber diamonds. Count all 6 rows of 3 step by step: 3, 6, 9, 12, 15 and one more 3.'
      return 'Count 6 equal groups of 3 step by step: 3, 6, 9, 12, 15 and one more group of 3.'
    }
    if (trimmed === '138') return '138 is the whole wall. Here count only the amber diamonds in all 6 rows.'
    if (trimmed === '3') return '3 is the amber diamonds in one row. Count all 6 rows of 3 amber diamonds.'
    return 'Count only the amber diamonds. There are 6 rows with 3 amber diamonds in each row.'
  }
  if (step === 'wall23-total') {
    if (missCount >= 2) {
      if (trimmed === '18') return '18 is only the amber diamonds. Start at 120 blue lights, add 10 to get 130, then add 8 more.'
      if (trimmed === '123') return '123 adds only 3 instead of 18. Break 18 into 10 and 8: add 120 + 10 = 130 first, then add 8 more.'
      return 'Break 18 into 10 and 8: add 120 + 10 = 130 first, then add 8 more.'
    }
    if (trimmed === '18') return '18 is just the amber lights. Add the 120 blue lights and the 18 amber lights together.'
    if (trimmed === '123') return 'Remember the 3 amber columns hold 18 lights, not 3. Add 120 blue lights and 18 amber lights.'
    return 'Add both groups together: 120 blue lights plus 18 amber lights.'
  }
  if (step === 'amber') {
    if (missCount >= 2) return 'Count 6 equal groups of 4 step by step: 4, 8, 12, 16, 20 and one more 4. Three rows make 12. Six rows make 12 + 12.'
    return 'Count just the diamonds. Each of the 6 rows has 4.'
  }
  if (step === 'total') {
    if (missCount >= 2) return 'Add tens first, then ones: 120 + 20 = 140, then add 4 more.'
    return 'Include both groups. Add 120 and 24.'
  }
  if (isOpenPracticeStep(step)) {
    if (missCount >= 2) {
      return result.lantern.hint_shown
        ? 'Use Scratch work to write the tens product and the ones product separately, then add those two numbers together.'
        : 'Try splitting the width into tens and ones in Scratch work. Multiply each part by the rows and add them, or ask for a hint.'
    }
    const cue = singleGroupCue(step, result.lantern, trimmed)
    if (cue) return cue
    if (result.lantern.hint_shown) return 'Not quite. Check your count and try again.'
    return 'Not quite. Check your count or ask for a hint if you would like one.'
  }
  if (step === 'check-7x4') {
    if (missCount >= 2) return 'Start from 5 × 4 = 20 and add 2 more groups of 4 (8 more).'
    return 'Count 7 equal rows with 4 lights in each row.'
  }
  if (step === 'check-7x20') {
    if (missCount >= 2) return 'Each row has 2 tens, so 7 rows make 14 tens. What number is 14 tens?'
    return 'Count 7 equal rows with 20 lights in each row.'
  }
  if (step === 'check-combine7') {
    if (missCount >= 2) return 'Add the tens first: 140 + 20 = 160, then add the 8 ones.'
    return 'Add 140 lights and 28 lights together.'
  }
  return 'Not quite. Check your count and try again.'
}

function warmupProgressLabel(step: LanternPage['step']): string {
  switch (step) {
    case 'groups':
    case 'fact2':
    case 'fact3':
    case 'fact4':
    case 'fact6':
    case 'tens':
      return 'Warm-up check'
    case 'pair4':
    case 'pair3':
    case 'check4':
    case 'check3':
      return 'Extra warm-up practice'
    default:
      return step.startsWith('retry-') ? 'Extra warm-up practice' : ''
  }
}

function demoSeenKey(owner: string): string {
  const id = owner.replace(/^mathua:lantern:pending:/, '')
  return id ? 'mathua:lantern:demo:' + id : ''
}

function hasSeenDemo(owner: string): boolean {
  const key = demoSeenKey(owner)
  if (!key) return false
  try {
    return localStorage.getItem(key) === '1'
  } catch {
    return false
  }
}

function setSeenDemo(owner: string, seen: boolean) {
  const key = demoSeenKey(owner)
  if (!key) return
  try {
    if (seen) localStorage.setItem(key, '1')
    else localStorage.removeItem(key)
  } catch { /* ignore */ }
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

// Reconstruct teaching text from the same wall and step only. This never
// changes server assistance, scoring, or the value in the answer field.
function wallIdentity(page: LanternPage) {
  return [page.step, page.revision ?? 0, page.rows ?? 0, page.width ?? 0].join('|')
}

function wallCue(owner: string, page: LanternPage, misses?: number, answer = '') {
  if (!owner) return
  const key = owner + ':cue'
  const wall = wallIdentity(page)
  try {
    if (misses !== undefined) {
      if (!misses) sessionStorage.removeItem(key)
      else sessionStorage.setItem(key, JSON.stringify({ wall, misses, answer: ['3', '18', '120', '123', '138'].includes(answer) ? answer : '' }))
      return
    }
    const saved = JSON.parse(sessionStorage.getItem(key) || 'null')
    if (saved?.wall === wall && Number.isSafeInteger(saved.misses) && saved.misses > 0) {
      const count = Math.min(2, saved.misses)
      return { count, text: noticeFor(page.step, saved.answer, { correct: false, lantern: page }, count) }
    }
  } catch { /* Optional tab continuity. */ }
}

export default function LanternLesson({ initial }: { initial: LanternPage }) {
  const [page, setPage] = useState(initial)
  const [owner] = useState(draftOwner)
  const [pending] = useState(() => pendingText(owner, initial))
  const [frame, setFrame] = useState(initial.step === 'amber' && !initial.wall23_done && !initial.assisted && !initial.draft && !pending?.draft && !hasSeenDemo(owner) ? 0 : 4)
  const [value, setValue] = useState(pending?.draft ?? initial.draft ?? '')
  const [method, setMethod] = useState(pending?.method ?? initial.method ?? '')
  const [restored] = useState(() => wallCue(owner, initial))
  const [notice, setNotice] = useState(restored?.text ?? '')
  const [teachingNotice, setTeachingNotice] = useState(restored?.text ?? '')
  const [stepMisses, setStepMisses] = useState(restored?.count ?? 0)
  const [warmupConfirmation, setWarmupConfirmation] = useState<WarmupConfirmation>('none')
  const [busy, setBusy] = useState(false)
  function showNotice(text: string, teaching = false) {
    setNotice(text)
    setTeachingNotice(teaching ? text : '')
  }
  const lastSavedRef = useRef({
    step: initial.step,
    draft: initial.draft ?? '',
    method: initial.method ?? '',
  })
  const demo = frame < 4
  const { step } = page
  const question = step === 'amber' ? 'How many amber lights are in all six rows?' : 'How many lights are there altogether?'
  const scratchItem = wallIdentity(page)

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
    if (warmupConfirmation === 'shown' && draft) setWarmupConfirmation('dismissed')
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
    if (draftOwner() !== owner) { showNotice('Your profile changed. Please reopen the lesson.'); return }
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
      wallCue(owner, page, 0)
      showNotice('')
      lastSavedRef.current = { step, draft: value, method }
    } catch {
      showNotice('We couldn’t load a hint right now. Please try again.')
    } finally { setBusy(false) }
  }

  async function submit(response = value) {
    const trimmed = response.trim()
    if (!trimmed || busy) return
    if (draftOwner() !== owner) { showNotice('Your profile changed. Please reopen the lesson.'); return }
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
        showNotice(result.error || 'Enter one whole number.')
        return
      }
      updatePending(owner)
      setPage(result.lantern)
      const nextMisses = result.correct === false && result.lantern.step === step ? stepMisses + 1 : 0
      wallCue(owner, result.lantern, nextMisses, trimmed)
      setStepMisses(nextMisses)
      if (result.correct === true && result.lantern.step !== step && isNumericInputStep(step) && isNumericInputStep(result.lantern.step) && result.lantern.step !== 'amber' && result.lantern.step !== 'total' && !isOpenPracticeStep(result.lantern.step)) {
        setWarmupConfirmation('shown')
      } else {
        setWarmupConfirmation('none')
      }
      if (result.lantern.step === 'amber' && step !== 'amber') {
        const startAtPractice = Boolean(result.lantern.wall23_done || result.lantern.assisted || result.lantern.draft || hasSeenDemo(owner))
        setFrame(startAtPractice ? 4 : 0)
      }
      const feedback = noticeFor(step, trimmed, result, nextMisses)
      showNotice(feedback, Boolean(feedback))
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
      showNotice('We couldn’t save that answer. Please try again or reopen the lesson.')
    } finally { setBusy(false) }
  }
  if (isWall23Step(step)) {
    const wallHighlight: LightGroupFocus | undefined = step === 'wall23-meaning' || step === 'wall23-amber' ? 'ones' : undefined
    const wallDone = step === 'wall23-done'
    const heading = step === 'wall23' ? 'Count the wall'
      : step === 'wall23-meaning' ? 'What does the 3 count?'
      : step === 'wall23-amber' ? 'Count the amber lights'
      : step === 'wall23-total' ? 'Now find the whole wall'
      : 'The wall is lit'
    const prompt = step === 'wall23'
      ? 'Six rows of lights. Each row has 20 blue circles and 3 amber diamonds. How many lights are on the whole wall?'
      : step === 'wall23-meaning'
        ? 'You entered 123. Look at the amber diamonds at the end of each row.'
        : step === 'wall23-amber'
          ? 'Each of the 6 rows has 3 amber diamonds. How many amber lights are in all 6 rows?'
          : step === 'wall23-total'
            ? 'There are 120 blue lights and 18 amber lights. How many lights are on the whole wall?'
            : page.repaired
              ? 'You worked through the amber columns in guided practice (unscored).'
              : page.assisted
                ? 'You solved this practice wall after a retry (unscored).'
                : 'You solved this practice wall on your own (unscored).'
    const label = step === 'wall23-amber' ? 'Amber lights' : 'Total lights'
    return (
      <section className={styles.card} aria-label="Lantern Observatory">
        <Ridge lit={wallDone} />
        <div className={styles.body}>
          <PracticeHeading />
          <div aria-live="polite">
            <h2>{heading}</h2>
            <LightArray rows={6} width={23} highlight={wallHighlight} showLegend interactive={!wallDone} />
            {step === 'wall23-total' && <div className={styles.math}>120 blue + 18 amber</div>}
            {wallDone && <div className={styles.math}>6 × 23 = 120 + 18 = 138</div>}
            <p>{prompt}</p>
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          <div className={styles.toolsRow}>
            <ReadAloudButton text={step === 'wall23-meaning'
              ? [teachingNotice, prompt, heading, meanings.map(([, text]) => text).join('. ') + '.'].filter(Boolean).join(' ')
              : wallDone
                ? example[3].math + '. ' + prompt
                : [teachingNotice, prompt].filter(Boolean).join(' ')} />
          </div>
          {step === 'wall23-meaning' ? (
            <div className={styles.choices}>
              {meanings.map(([key, text]) => (
                <button key={key} type="button" className={styles.primary} disabled={busy} onClick={() => void submit(key)}>
                  {text}
                </button>
              ))}
            </div>
          ) : step === 'wall23-done' ? (
            page.assessment_href ? <>
              <Link className={styles.primary} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
              <Link className={styles.replay} href={page.next_href || '/learn'}>{page.next_label || 'Back to Learn'}</Link>
            </> : (
              <Link className={styles.primary} href={page.next_href || '/learn'}>{page.next_label || 'Continue learning'}</Link>
            )
          ) : (
            <>
              <form onBlur={handleDraftBlur} onSubmit={e => { e.preventDefault(); void submit() }}>
                <CountLabel label={label} />
                <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={label} placeholder={label} value={value} onChange={edit} onSubmit={() => void submit()} disabled={busy} />
                <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
              </form>
              <div className={styles.scratchSlot}>
                <Scratch scope="practice" item={scratchItem} />
              </div>
            </>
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
          <PracticeHeading />
          <div aria-live="polite">
            <h2>Your turn</h2>
            <p>{copy.prompt}</p>
            {page.hint_shown && <p className={styles.hint}>{copy.hint}</p>}
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          <div className={styles.toolsRow}>
            <ReadAloudButton text={[teachingNotice, copy.prompt, page.hint_shown && copy.hint].filter(Boolean).join(' ')} />
          </div>
          <form onBlur={handleDraftBlur} onSubmit={e => { e.preventDefault(); void submit() }}>
            <CountLabel label={copy.label} />
            <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={copy.label} placeholder={copy.label} value={value} onChange={edit} onSubmit={() => void submit()} disabled={busy} />
            <div className={styles.methodField}>
              <label className={styles.fieldLabel} htmlFor="lantern-method">How did you work it out? (optional)</label>
              <input
                id="lantern-method"
                type="text"
                className={styles.methodInput}
                placeholder="Share your method"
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
          <div className={styles.scratchSlot}>
            <Scratch scope="practice" item={scratchItem} />
          </div>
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
        <Ridge lit />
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
          {step === 'quiz' || step === 'pause' || step === 'return'
            ? <div className={styles.kicker}>Lantern Observatory</div>
            : <PracticeHeading />}
          <div aria-live="polite">
            <Warmup page={page} busy={busy} send={submit} value={value} change={edit} onDraftBlur={handleDraftBlur} feedback={teachingNotice} confirmation={warmupConfirmation} />
            {notice && <p className={styles.notice}>{notice}</p>}
          </div>
          {isNumericInputStep(step) && (
            <div className={styles.scratchSlot}>
              <Scratch scope="practice" item={scratchItem} />
            </div>
          )}
          {step !== 'quiz' && step !== 'pause' && step !== 'return' && page.assessment_href && (
            <Link className={styles.replay} href={page.assessment_href}>{page.assessment_label || 'Check what you know'}</Link>
          )}
        </div>
      </section>
    )
  }
  const worked = demo ? example[frame] : undefined
  const answerLabel = step === 'amber' ? 'Amber lights' : 'Total lights'
  const demoHighlight: LightGroupFocus | undefined = frame === 1 ? 'tens' : frame === 2 ? 'ones' : undefined
  return (
    <section className={styles.card} aria-label="Lantern Observatory">
      <Ridge />
      <div className={styles.body}>
        <PracticeHeading />
        <div aria-live="polite">
          <h2>{demo ? 'Light the path' : 'Let’s try 6 rows of 24'}</h2>
          <LightArray
            rows={6}
            width={demo ? 23 : 24}
            unlit={demo && frame === 0}
            highlight={demo ? demoHighlight : undefined}
            showLegend={!demo || frame > 0}
            interactive={!demo}
          />
          {worked ? <WorkedStep part={worked} /> : <>
            <div className={styles.math}>120 blue + {step === 'total' ? '24' : '?'} amber</div>
            <p>{question}</p>
          </>}
          {notice && <p className={styles.notice}>{notice}</p>}
        </div>
        <div className={styles.toolsRow}>
          <ReadAloudButton text={worked
            ? spokenStep(worked)
            : [
              teachingNotice,
              step === 'amber' ? 'Six rows with 4 amber diamonds per row.' : '120 blue lights and 24 amber lights.',
              question,
            ].filter(Boolean).join(' ')} />
        </div>
        {demo ? <button type="button" className={styles.primary} onClick={() => {
          const nextFrame = frame + 1
          if (nextFrame >= 4) setSeenDemo(owner, true)
          setFrame(nextFrame)
        }}>{action[frame]}</button>
          : <>
            <form onBlur={handleDraftBlur} onSubmit={e => { e.preventDefault(); void submit() }}>
              <CountLabel label={answerLabel} />
              <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={answerLabel} placeholder={answerLabel} value={value} onChange={edit} onSubmit={() => void submit()} disabled={busy} />
              <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
            </form>
            <div className={styles.scratchSlot}>
              <Scratch scope="practice" item={scratchItem} />
            </div>
          </>}
        {frame > 0 && <button type="button" className={styles.replay} onClick={() => { wallCue(owner, page, 0); showNotice(''); setSeenDemo(owner, false); setFrame(0) }}>Replay example</button>}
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

function Warmup({ page, busy, send, value, change, onDraftBlur, feedback, confirmation }: {
  page: LanternPage
  busy: boolean
  send: (response?: string) => Promise<void>
  value: string
  change: (value: string) => void
  onDraftBlur: (e: FocusEvent<HTMLElement>) => void
  feedback: string
  confirmation: WarmupConfirmation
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
      {step === 'return' && (
        <details>
          <summary className={styles.replay}>Look back at the split wall</summary>
          <LightArray rows={6} width={23} interactive={false} showLegend />
          {example.map(part => (
            <div key={part.math}><WorkedStep part={part} /></div>
          ))}
          <ReadAloudButton text={example.map(spokenStep).join(' ')} />
        </details>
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
    <div className={styles.toolsRow}>
      <ReadAloudButton text="Six rows. Each row has 20 lights. You found 12. What does the 12 count? Tens of lights or individual lights?" />
    </div>
    <button type="button" className={styles.primary} disabled={busy} onClick={() => void send('tens')}>Tens of lights</button>
    <button type="button" className={styles.primary} disabled={busy} onClick={() => void send('lights')}>Individual lights</button>
  </>
  const advance = <button type="button" className={styles.primary} disabled={busy} onClick={() => void send('continue')}>Try a fresh question</button>
  if (step === 'bundles' || step === 'explainTen' || step === 'smaller') {
    const n = step === 'smaller' ? 2 : 6
    const bundles = step === 'explainTen'
      ? 'Count the lights in the top left bundle. Each bundle holds 10 lights. Each row has 2 bundles.'
      : 'Each bundle holds 10 lights. Each row has 2 bundles.'
    const bundleCount = `${n} × 2 = ${n * 2} bundles`
    const lights = `${n * 2} tens = ${n * 20} lights`
    return <>
      <h2>Count the bundles</h2>
      <Lights rows={n} width={20} />
      <p>{bundles}</p>
      <div className={styles.math}>{bundleCount}<br />{lights}</div>
      <div className={styles.toolsRow}>
        <ReadAloudButton text={`Count the bundles. ${n} rows. ${bundles} ${bundleCount}. ${lights}.`} />
      </div>
      {advance}
    </>
  }
  if (rows && width && step.startsWith('model-')) return <>
    <h2>Count one row at a time</h2>
    <Lights rows={rows} width={width} />
    <p>There are {rows} equal rows with {width} lights in each row.</p>
    <div className={styles.math}>{rows} × {width} = {rows * width} lights</div>
    <div className={styles.toolsRow}>
      <ReadAloudButton text={`Count one row at a time. There are ${rows} equal rows with ${width} lights in each row. ${rows} × ${width} = ${rows * width} lights.`} />
    </div>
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
  const progressLabel = warmupProgressLabel(step)
  return <>
    {progressLabel && <p className={styles.kicker} data-testid="lantern-warmup-progress">{progressLabel}</p>}
    <h2>{retry || step.startsWith('check') ? 'Your turn' : 'A quick check'}</h2>
    {confirmation !== 'none' && (
      <p className={styles.savedNote} data-testid="lantern-warmup-confirmed" aria-hidden={confirmation === 'dismissed'}>
        Previous answer correct.
      </p>
    )}
    <p>{prompt}</p>
    <div className={styles.toolsRow}>
      <ReadAloudButton text={[feedback, prompt].filter(Boolean).join(' ')} />
    </div>
    <form onBlur={onDraftBlur} onSubmit={e => {e.preventDefault(); void send()}}>
      <CountLabel label={label} />
      <MathAnswerInput nativeNumber showPalette={false} inputMode="numeric" ariaLabel={label} placeholder={label} value={value} onChange={change} onSubmit={() => void send()} disabled={busy} />
      <button type="submit" className={styles.primary} disabled={busy || !value.trim()}>Check answer</button>
    </form>
  </>
}
