'use client'

import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import type { Grade4VisualDraft } from '../../lib/api'

const useStripHandoff = process.env.MATHUA_GRADE4 === '1' ? useLayoutEffect : useEffect

export interface FractionPracticeVisualProps {
  conceptId: string
  question: string
  value: string
  onChange: (next: string) => void
  locked: boolean
  disabled?: boolean
  correct?: boolean
  expectedAnswer?: string
  /** On equivalent fractions, fade the top reference bar after the first correct item so the second item requires multiplication without visual alignment. */
  fadeReference?: boolean
  /** On Starting Check, show only the neutral reference model named in the stem without interactive answer-building bars or target cues. */
  referenceOnly?: boolean
  /** While the solution is hidden, keep only reference diagrams and ungraded shading. */
  cueOnly?: boolean
  visualDraft?: Grade4VisualDraft
  onCueShading?: (draft: Grade4VisualDraft | undefined) => void
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
  onStripEdit?: (answer: string, parts: number) => void
}

interface SimpleFrac {
  num: number
  den: number
}

function parseSimpleFrac(raw: string): SimpleFrac | null {
  const m = raw.trim().match(/^(\d+)\s*\/\s*(\d+)$/)
  if (!m) return null
  const num = Number(m[1])
  const den = Number(m[2])
  if (!Number.isFinite(num) || !Number.isFinite(den) || den <= 0) return null
  return { num, den }
}

export function parseNumberLinePrompt(question: string): { den: number; steps: number; dir: 'right' | 'left'; targetNum: number } | null {
  const m = question.match(/split into (\d+) equal jumps\. A point sits (\d+) jumps? to the (right of 0|left of 1)/i)
  if (!m) return null
  const den = Number(m[1])
  const steps = Number(m[2])
  if (!Number.isFinite(den) || den < 2 || den > 24 || !Number.isFinite(steps) || steps < 1 || steps >= den) return null
  const dir = m[3].toLowerCase().startsWith('left') ? 'left' : 'right'
  const targetNum = dir === 'left' ? den - steps : steps
  return { den, steps, dir, targetNum }
}

export function parseEquivalentPrompt(question: string): SimpleFrac | null {
  const m = question.match(/\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}/)
  if (!m) return null
  const num = Number(m[1])
  const den = Number(m[2])
  if (!Number.isFinite(num) || !Number.isFinite(den) || den <= 0 || num <= 0) return null
  return { num, den }
}

function equivalentModel(question: string): 'line' | 'equation' | 'strip' {
  if (/on a number line from 0 to 1/i.test(question)) return 'line'
  if (/^\s*Write a fraction equal to/i.test(question) || /that completes/i.test(question)) return 'equation'
  return 'strip'
}

export function sanitizeStripDraft(
  question: string,
  draft?: Partial<Grade4VisualDraft> | null,
  answer = '',
): Grade4VisualDraft | undefined {
  if (equivalentModel(question) !== 'strip' || !parseEquivalentPrompt(question)) return undefined
  const f = parseSimpleFrac(answer)
  const parts = f && f.num <= f.den && f.den <= 24 ? f.den : draft?.strip_parts
  if (typeof parts !== 'number' || !Number.isInteger(parts) || parts < 2 || parts > 24) return undefined
  return { strip_parts: parts }
}

export function parseComparePrompt(question: string): { a: SimpleFrac; b: SimpleFrac } | null {
  if (/\nA\)\s/.test(question)) return null
  const matches = [...question.matchAll(/\\(?:d|t)?frac\{(\d+)\}\{(\d+)\}/g)]
  if (matches.length < 2) return null
  const a = { num: Number(matches[0][1]), den: Number(matches[0][2]) }
  const b = { num: Number(matches[1][1]), den: Number(matches[1][2]) }
  if (a.den <= 0 || b.den <= 0 || a.num < 0 || b.num < 0) return null
  return { a, b }
}

export function sanitizeCompareBarsDraft(
  question: string,
  draft?: Partial<Grade4VisualDraft> | null,
): Grade4VisualDraft | undefined {
  if (!draft || typeof draft !== 'object') return undefined
  const pair = parseComparePrompt(question)
  if (!pair) return undefined
  const { a, b } = pair
  const maxWholes = Math.max(1, Math.ceil(a.num / a.den), Math.ceil(b.num / b.den))
  if (a.den > 12 || b.den > 12 || maxWholes > 2) return undefined
  const maxLeft = maxWholes * a.den
  const maxRight = maxWholes * b.den
  const rawLeft = typeof draft.compare_left === 'number' && Number.isFinite(draft.compare_left) ? Math.floor(draft.compare_left) : 0
  const rawRight = typeof draft.compare_right === 'number' && Number.isFinite(draft.compare_right) ? Math.floor(draft.compare_right) : 0
  const compare_left = Math.max(0, Math.min(maxLeft, rawLeft))
  const compare_right = Math.max(0, Math.min(maxRight, rawRight))
  if (compare_left === 0 && compare_right === 0) return undefined
  return { compare_left, compare_right }
}

function NumberLinePractice({
  den,
  steps,
  dir,
  targetNum,
  value,
  onChange,
  locked,
  disabled,
  correct,
}: {
  den: number
  steps: number
  dir: 'right' | 'left'
  targetNum: number
  value: string
  onChange: (next: string) => void
  locked: boolean
  disabled?: boolean
  correct?: boolean
}) {
  const parsed = parseSimpleFrac(value)
  const inUnitRange = parsed !== null && parsed.num >= 0 && parsed.num <= parsed.den
  const overOne = parsed !== null && parsed.num > parsed.den
  const placedRatio = inUnitRange ? parsed.num / parsed.den : null
  const exactTick = parsed && parsed.den === den && parsed.num >= 1 && parsed.num <= den - 1 ? parsed.num : null

  const W = 340
  const H = locked ? 104 : 84
  const LEFT = 26
  const RIGHT = 314
  const LINE_Y = locked ? 58 : 44
  const span = RIGHT - LEFT
  const xForRatio = (ratio: number) => LEFT + Math.min(1, Math.max(0, ratio)) * span

  const hopArcs: Array<{ x1: number; x2: number }> = []
  if (locked) {
    if (dir === 'right') {
      for (let i = 0; i < steps; i++) {
        hopArcs.push({ x1: xForRatio(i / den), x2: xForRatio((i + 1) / den) })
      }
    } else {
      for (let i = 0; i < steps; i++) {
        hopArcs.push({ x1: xForRatio((den - i) / den), x2: xForRatio((den - i - 1) / den) })
      }
    }
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-number-line-visual">
      <p className="font-mono text-[11px] text-[#cfe4ff]">
        {locked
          ? `Number line check (${den} equal jumps from 0 to 1)`
          : 'Tap a tick mark on the line or choose a numbered button below, or type your fraction.'}
      </p>
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mt-2 block h-auto w-full max-w-[340px]"
        role="img"
        aria-label={locked
          ? `Number line from 0 to 1 in ${den} equal jumps showing target point at ${targetNum}/${den}`
          : `Number line from 0 to 1 split into ${den} equal unlabeled jumps`}
      >
        <line x1={LEFT} y1={LINE_Y} x2={RIGHT} y2={LINE_Y} stroke="#8fb3e8" strokeWidth="2.5" strokeLinecap="round" />

        {hopArcs.map((arc, i) => {
          const midX = (arc.x1 + arc.x2) / 2
          const peakY = LINE_Y - 22
          return (
            <path
              key={i}
              d={`M ${arc.x1} ${LINE_Y - 5} Q ${midX} ${peakY} ${arc.x2} ${LINE_Y - 5}`}
              fill="none"
              stroke="#ffd479"
              strokeWidth="1.75"
              strokeDasharray="3 2"
            />
          )
        })}

        {Array.from({ length: den + 1 }, (_, k) => {
          const cx = xForRatio(k / den)
          const isEnd = k === 0 || k === den
          const isSelected = exactTick === k
          const isTarget = locked && k === targetNum
          const clickable = !locked && !disabled && !isEnd
          const hitW = Math.max(22, Math.min(40, span / den))
          return (
            <g key={k}>
              {clickable && (
                <rect
                  x={cx - hitW / 2}
                  y={LINE_Y - 24}
                  width={hitW}
                  height={48}
                  fill="transparent"
                  className="cursor-pointer"
                  data-testid={`nl-svg-tick-${k}`}
                  onClick={() => onChange(`${k}/${den}`)}
                />
              )}
              <line
                x1={cx}
                y1={LINE_Y - (isEnd ? 11 : 7)}
                x2={cx}
                y2={LINE_Y + (isEnd ? 11 : 7)}
                stroke={isTarget ? '#7ee7c4' : isSelected ? '#ffd479' : '#8fb3e8'}
                strokeWidth={isEnd || isTarget || isSelected ? 2.5 : 1.5}
                className={clickable ? 'pointer-events-none' : undefined}
              />
              {isEnd && (
                <text x={cx} y={LINE_Y + 26} textAnchor="middle" fontSize="13" fontWeight="700" fill="#fff9ec">
                  {k === 0 ? '0' : '1'}
                </text>
              )}
              {isTarget && (
                <text x={cx} y={LINE_Y + 28} textAnchor="middle" fontSize="12" fontWeight="700" fill="#7ee7c4">
                  {`${targetNum}/${den}`}
                </text>
              )}
            </g>
          )
        })}

        {placedRatio !== null && (
          <circle
            cx={xForRatio(placedRatio)}
            cy={LINE_Y}
            r="6.5"
            fill={locked ? (correct ? '#7ee7c4' : '#ff8a80') : '#ffd479'}
            stroke="#101b35"
            strokeWidth="2"
          />
        )}

        {locked && !correct && (
          <circle
            cx={xForRatio(targetNum / den)}
            cy={LINE_Y}
            r="6.5"
            fill="#7ee7c4"
            stroke="#101b35"
            strokeWidth="2"
          />
        )}
      </svg>

      {overOne && parsed && (
        <p className="mt-1.5 font-mono text-[11px] text-[#ffb3ad]" data-testid="nl-over-one-note">
          {`Your answer ${parsed.num}/${parsed.den} is greater than 1 whole, past the right end of this 0 to 1 line.`}
        </p>
      )}

      {!locked && (
        <div className="mt-2 flex flex-wrap gap-1.5" role="group" aria-label="Number line tick marks">
          {Array.from({ length: den - 1 }, (_, idx) => {
            const k = idx + 1
            const selected = exactTick === k
            return (
              <button
                key={k}
                type="button"
                disabled={disabled}
                aria-label={`tick ${k} of ${den}`}
                aria-pressed={selected}
                onClick={() => onChange(`${k}/${den}`)}
                className={`min-h-[44px] min-w-[44px] rounded border px-2 font-mono text-xs transition-colors ${
                  selected
                    ? 'border-[#ffd479] bg-[#ffd479] text-[#132343] font-bold'
                    : 'border-[#3a5482] bg-[#172744] text-[#dceaff] hover:border-[#9de9ff]'
                }`}
              >
                {k}
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}

function EquivalentStripPractice({
  base,
  initialParts,
  onStripEdit,
  value,
  onChange,
  locked,
  disabled,
  expectedAnswer,
  fadeReference,
}: {
  base: SimpleFrac
  initialParts: number
  onStripEdit?: FractionPracticeVisualProps['onStripEdit']
  value: string
  onChange: (next: string) => void
  locked: boolean
  disabled?: boolean
  expectedAnswer?: string
  fadeReference?: boolean
}) {
  const [parts, setParts] = useState(initialParts)
  const [shaded, setShaded] = useState(0)
  const stripRef = useRef({ parts, shaded })
  const partsSliderId = useId()
  const shadedSliderId = useId()

  // Keep interactive strip in sync with typed input without clamping out-of-range
  // values or leaving stale shading after the learner clears the field.
  // The first arrow key after leaving the editor must start from the
  // fraction the learner just typed, even if no frame has painted yet.
  useStripHandoff(() => {
    const parsed = parseSimpleFrac(value)
    if (!parsed) {
      if (stripRef.current.shaded !== 0) {
        stripRef.current = { parts: stripRef.current.parts, shaded: 0 }
        setShaded(0)
      }
      return
    }
    if (parsed.den >= 1 && parsed.den <= 24 && parsed.num >= 0 && parsed.num <= parsed.den) {
      if (stripRef.current.parts !== parsed.den || stripRef.current.shaded !== parsed.num) {
        stripRef.current = { parts: parsed.den, shaded: parsed.num }
        setParts(parsed.den)
        setShaded(parsed.num)
      }
      return
    }
    if (stripRef.current.shaded !== 0) {
      stripRef.current = { parts: stripRef.current.parts, shaded: 0 }
      setShaded(0)
    }
  }, [value])

  const updateStrip = (nextParts: number, nextShaded: number) => {
    if (locked || disabled) return
    const clampedParts = Math.min(24, Math.max(1, nextParts))
    const clampedShaded = Math.min(clampedParts, Math.max(0, nextShaded))
    if (stripRef.current.parts === clampedParts && stripRef.current.shaded === clampedShaded) return
    stripRef.current = { parts: clampedParts, shaded: clampedShaded }
    setParts(clampedParts)
    setShaded(clampedShaded)
    const next = clampedShaded > 0 ? `${clampedShaded}/${clampedParts}` : ''
    if (onStripEdit) onStripEdit(next, clampedParts)
    else onChange(next)
  }

  const parsedValue = parseSimpleFrac(value)
  const userOutOfBounds = parsedValue !== null && (parsedValue.num > parsedValue.den || parsedValue.den > 24)
  const showUserBar = !userOutOfBounds && (!locked || parsedValue !== null)
  const userBarFrac = parsedValue && !userOutOfBounds ? parsedValue : { num: shaded, den: parts }
  const showTopBar = locked || !fadeReference
  const expectedFrac = locked && expectedAnswer ? parseSimpleFrac(expectedAnswer) : null
  const showTargetBar = Boolean(
    locked && expectedFrac && (!showUserBar || expectedFrac.num !== userBarFrac.num || expectedFrac.den !== userBarFrac.den),
  )
  const W = 340
  const LEFT = 14
  const BAR_W = 312
  const BAR_H = 26
  const refEdgeX = LEFT + (base.num / base.den) * BAR_W

  const renderBar = (frac: SimpleFrac, y: number, fill: string, label: string, interactive: boolean) => {
    const segW = BAR_W / frac.den
    return (
      <g>
        <text x={LEFT} y={y - 6} fontSize="13" fontWeight="600" fill="#dceaff">
          {label}
        </text>
        {Array.from({ length: frac.den }, (_, idx) => {
          const isShaded = idx < frac.num
          return (
            <rect
              key={idx}
              x={LEFT + idx * segW}
              y={y}
              width={Math.max(1, segW - 1)}
              height={BAR_H}
              rx={frac.den <= 12 ? 2 : 1}
              fill={isShaded ? fill : '#1b2e52'}
              stroke="#0d172e"
              strokeWidth="1"
              className={interactive && !locked && !disabled ? 'cursor-pointer' : undefined}
              onClick={interactive && !locked && !disabled ? () => updateStrip(frac.den, idx + 1) : undefined}
            />
          )
        })}
      </g>
    )
  }

  const rows: Array<{ key: string; frac: SimpleFrac; fill: string; label: string; interactive: boolean }> = []
  if (showTopBar) {
    rows.push({ key: 'ref', frac: base, fill: '#9de9ff', label: `Reference bar: ${base.num}/${base.den}`, interactive: false })
  }
  if (showUserBar) {
    rows.push({ key: 'user', frac: userBarFrac, fill: '#ffd479', label: `Your strip: ${userBarFrac.num}/${userBarFrac.den}`, interactive: true })
  }
  if (showTargetBar && expectedFrac) {
    rows.push({ key: 'target', frac: expectedFrac, fill: '#7ee7c4', label: `Target: ${expectedFrac.num}/${expectedFrac.den}`, interactive: false })
  }
  const svgH = Math.max(56, rows.length * 46 + 10)

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-equivalent-strip">
      <p className="font-mono text-[11px] text-[#cfe4ff]">
        {locked
          ? 'Aligned equal-whole fraction strips'
          : showTopBar
            ? 'Split the bottom strip into equal parts and shade to build your equivalent fraction, or type it below.'
            : 'Use multiplication to build your strip below (the top reference bar appears after you check).'}
      </p>

      {userOutOfBounds && parsedValue && (
        <p className="mt-1.5 font-mono text-[11px] text-[#ffb3ad]" data-testid="eq-out-of-bounds-note">
          {parsedValue.num > parsedValue.den
            ? `Your answer ${parsedValue.num}/${parsedValue.den} is greater than 1 whole, so it does not fit on a 1-whole strip.`
            : `This strip shows up to 24 equal parts, so ${parsedValue.num}/${parsedValue.den} is hidden here.`}
        </p>
      )}

      {rows.length > 0 && (
        <svg
          viewBox={`0 0 ${W} ${svgH}`}
          className="mt-2 block h-auto w-full max-w-[340px]"
          role="img"
          aria-label={locked
            ? `Fraction bars for ${base.num}/${base.den}`
            : `Interactive fraction strip with ${parts} equal parts and ${shaded} shaded`}
        >
          {rows.map((row, idx) => (
            <g key={row.key}>{renderBar(row.frac, 18 + idx * 46, row.fill, row.label, row.interactive)}</g>
          ))}
          {locked && (
            <line
              x1={refEdgeX}
              y1={14}
              x2={refEdgeX}
              y2={svgH - 4}
              stroke="#ffffff"
              strokeWidth="1.5"
              strokeDasharray="4 3"
              opacity="0.85"
            />
          )}
        </svg>
      )}

      {!locked && (
        <div className="mt-3 space-y-2.5">
          <div className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-2">
            <label htmlFor={partsSliderId} className="font-mono text-xs text-[#dceaff]">
              Equal parts (denominator): <span className="inline-block min-w-[2ch] font-bold text-[#ffd479] tabular-nums">{parts}</span>
            </label>
            <div className="flex items-center gap-1.5">
              <button
                type="button"
                disabled={disabled || parts <= 1}
                aria-label="Fewer equal parts"
                onClick={() => updateStrip(stripRef.current.parts - 1, stripRef.current.shaded)}
                className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] font-mono text-sm text-[#dceaff] disabled:opacity-40"
              >
                -
              </button>
              <button
                type="button"
                disabled={disabled || parts >= 24}
                aria-label="More equal parts"
                onClick={() => updateStrip(stripRef.current.parts + 1, stripRef.current.shaded)}
                className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] font-mono text-sm text-[#dceaff] disabled:opacity-40"
              >
                +
              </button>
            </div>
            <input
              id={partsSliderId}
              type="range"
              min={1}
              max={24}
              value={parts}
              disabled={disabled}
              onChange={ev => updateStrip(Number(ev.target.value), stripRef.current.shaded)}
              className="col-span-2 w-full accent-[#ffd479]"
            />
          </div>

          <div className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-2">
            <label htmlFor={shadedSliderId} className="font-mono text-xs text-[#dceaff]">
              Shaded parts (numerator): <span className="inline-block min-w-[2ch] font-bold text-[#ffd479] tabular-nums">{shaded}</span>
            </label>
            <div className="flex items-center gap-1.5">
              <button
                type="button"
                disabled={disabled || shaded <= 0}
                aria-label="Fewer shaded parts"
                onClick={() => updateStrip(stripRef.current.parts, stripRef.current.shaded - 1)}
                className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] font-mono text-sm text-[#dceaff] disabled:opacity-40"
              >
                -
              </button>
              <button
                type="button"
                disabled={disabled || shaded >= parts}
                aria-label="More shaded parts"
                onClick={() => updateStrip(stripRef.current.parts, stripRef.current.shaded + 1)}
                className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] font-mono text-sm text-[#dceaff] disabled:opacity-40"
              >
                +
              </button>
            </div>
            <input
              id={shadedSliderId}
              type="range"
              min={0}
              max={parts}
              value={shaded}
              disabled={disabled}
              onChange={ev => updateStrip(stripRef.current.parts, Number(ev.target.value))}
              className="col-span-2 w-full accent-[#ffd479]"
            />
          </div>
        </div>
      )}
    </div>
  )
}

function CompareFractionVisual({
  a,
  b,
  value,
  onChange,
  locked,
  disabled,
  cueOnly,
  fadeReference,
  visualDraft,
  onVisualDraftChange,
}: {
  a: SimpleFrac
  b: SimpleFrac
  value: string
  onChange: (next: string) => void
  locked: boolean
  disabled?: boolean
  cueOnly?: boolean
  fadeReference?: boolean
  visualDraft?: Grade4VisualDraft
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
}) {
  // Scale both bars cleanly across shared whole units so improper fractions (> 1 whole) render to exact scale.
  const maxWholes = Math.max(1, Math.ceil(a.num / a.den), Math.ceil(b.num / b.den))
  const maxPiecesA = maxWholes * a.den
  const maxPiecesB = maxWholes * b.den
  const initA = Math.max(0, Math.min(maxPiecesA, typeof visualDraft?.compare_left === 'number' && Number.isFinite(visualDraft.compare_left) ? Math.floor(visualDraft.compare_left) : 0))
  const initB = Math.max(0, Math.min(maxPiecesB, typeof visualDraft?.compare_right === 'number' && Number.isFinite(visualDraft.compare_right) ? Math.floor(visualDraft.compare_right) : 0))
  const [shadedA, setShadedA] = useState(initA)
  const [shadedB, setShadedB] = useState(initB)
  const shadedRef = useRef({ a: initA, b: initB })

  const updateShaded = (nextA: number, nextB: number) => {
    const clampedA = Math.max(0, Math.min(maxPiecesA, nextA))
    const clampedB = Math.max(0, Math.min(maxPiecesB, nextB))
    shadedRef.current = { a: clampedA, b: clampedB }
    setShadedA(clampedA)
    setShadedB(clampedB)
    onVisualDraftChange?.(clampedA === 0 && clampedB === 0 ? undefined : { compare_left: clampedA, compare_right: clampedB })
  }

  const W = 340
  const LEFT = 14
  const TOTAL_W = 312
  const WHOLE_W = TOTAL_W / maxWholes
  const BAR_H = 24
  const H = 122

  if (!locked) {
    const trimmed = value.trim()
    const canShowWorkbench = !fadeReference && a.den <= 12 && b.den <= 12 && maxWholes <= 2
    if (cueOnly && !canShowWorkbench) return null
    const renderInteractiveRow = (
      frac: SimpleFrac,
      shadedCount: number,
      setCount: (n: number) => void,
      maxPieces: number,
      y: number,
      fill: string,
      rowId: 'a' | 'b',
    ) => {
      const segW = WHOLE_W / frac.den
      return (
        <g>
          <text x={LEFT} y={y - 6} fontSize="11" fontWeight="700" fill={fill}>
            {`${rowId === 'a' ? 'First' : 'Second'} bar (${frac.num}/${frac.den}): ${shadedCount}/${frac.den} shaded`}
          </text>
          {Array.from({ length: maxPieces }, (_, idx) => {
            const isShaded = idx < shadedCount
            const nextCount = idx + 1 === shadedCount ? idx : idx + 1
            return (
              <rect
                key={idx}
                x={LEFT + idx * segW}
                y={y}
                width={Math.max(1, segW - 1)}
                height={BAR_H}
                rx={maxPieces <= 16 ? 2 : 1}
                fill={isShaded ? fill : '#1b2e52'}
                stroke="#0d172e"
                strokeWidth="1"
                data-testid={`cmp-bar-${rowId}-seg-${idx + 1}`}
                className={!disabled ? 'cursor-pointer' : undefined}
                onClick={!disabled ? () => setCount(nextCount) : undefined}
              />
            )
          })}
        </g>
      )
    }

    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-compare-controls">
        {canShowWorkbench && (
          <div className="mb-3" data-testid="fraction-compare-workbench">
            <p className="font-mono text-[11px] text-[#cfe4ff]">
              {cueOnly
                ? 'Shade each bar to match its fraction. Your checked answer stays the same.'
                : 'Shade both equal-whole bars to compare their lengths or missing pieces, then choose <, = or >.'}
            </p>
            <svg
              viewBox={`0 0 ${W} ${H}`}
              className="mt-2 block h-auto w-full max-w-[340px]"
              role="img"
              aria-label={
                shadedA === 0 && shadedB === 0
                  ? `Equal-whole bars cut into ${a.den} and ${b.den} equal parts, 0 shaded on both bars`
                  : `Equal-whole bars: first bar ${shadedA} of ${maxPiecesA} parts shaded, second bar ${shadedB} of ${maxPiecesB} parts shaded`
              }
            >
              {renderInteractiveRow(a, shadedA, n => updateShaded(n, shadedRef.current.b), maxPiecesA, 22, '#9de9ff', 'a')}
              {renderInteractiveRow(b, shadedB, n => updateShaded(shadedRef.current.a, n), maxPiecesB, 68, '#7ee7c4', 'b')}
              {Array.from({ length: maxWholes + 1 }, (_, wIdx) => {
                const x = LEFT + wIdx * WHOLE_W
                return (
                  <g key={wIdx}>
                    {wIdx > 0 && wIdx < maxWholes && (
                      <line x1={x} y1={18} x2={x} y2={96} stroke="#ffd479" strokeWidth="1.5" strokeDasharray="3 2" />
                    )}
                    <text x={x} y={114} textAnchor={wIdx === 0 ? 'start' : wIdx === maxWholes ? 'end' : 'middle'} fontSize="11" fontWeight="600" fill="#ffd479">
                      {wIdx === 1 ? '1 whole' : String(wIdx)}
                    </text>
                  </g>
                )
              })}
            </svg>
            <div className="mt-2 flex flex-wrap gap-3 font-mono text-[11px] text-[#dceaff]">
              <div className="flex items-center gap-1.5">
                <span>First bar:</span>
                <button
                  type="button"
                  disabled={disabled || shadedA <= 0}
                  aria-label="Fewer shaded parts on first bar"
                  onClick={() => updateShaded(shadedRef.current.a - 1, shadedRef.current.b)}
                  className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] text-xs disabled:opacity-40"
                >
                  -
                </button>
                <button
                  type="button"
                  disabled={disabled || shadedA >= maxPiecesA}
                  aria-label="More shaded parts on first bar"
                  onClick={() => updateShaded(shadedRef.current.a + 1, shadedRef.current.b)}
                  className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] text-xs disabled:opacity-40"
                >
                  +
                </button>
              </div>
              <div className="flex items-center gap-1.5">
                <span>Second bar:</span>
                <button
                  type="button"
                  disabled={disabled || shadedB <= 0}
                  aria-label="Fewer shaded parts on second bar"
                  onClick={() => updateShaded(shadedRef.current.a, shadedRef.current.b - 1)}
                  className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] text-xs disabled:opacity-40"
                >
                  -
                </button>
                <button
                  type="button"
                  disabled={disabled || shadedB >= maxPiecesB}
                  aria-label="More shaded parts on second bar"
                  onClick={() => updateShaded(shadedRef.current.a, shadedRef.current.b + 1)}
                  className="min-h-[44px] min-w-[44px] rounded border border-[#3a5482] bg-[#172744] text-xs disabled:opacity-40"
                >
                  +
                </button>
              </div>
              {(shadedA > 0 || shadedB > 0) && (
                <button
                  type="button"
                  disabled={disabled}
                  onClick={() => updateShaded(0, 0)}
                  className="min-h-[44px] rounded border border-[#3a5482] bg-transparent px-2.5 font-mono text-[11px] text-[#9bb6de] hover:text-[#fff9ec]"
                >
                  Reset
                </button>
              )}
            </div>
          </div>
        )}
        {!cueOnly && (
          <div className="flex flex-wrap items-center gap-2" role="group" aria-label="Choose comparison symbol">
            {([
              { sym: '<', label: `${a.num}/${a.den} is less than ${b.num}/${b.den}` },
              { sym: '=', label: `${a.num}/${a.den} equals ${b.num}/${b.den}` },
              { sym: '>', label: `${a.num}/${a.den} is greater than ${b.num}/${b.den}` },
            ] as const).map(opt => {
              const active = trimmed === opt.sym
              return (
                <button
                  key={opt.sym}
                  type="button"
                  disabled={disabled}
                  aria-pressed={active}
                  aria-label={opt.label}
                  onClick={() => onChange(opt.sym)}
                  className={`min-h-[44px] min-w-[64px] rounded border px-4 font-mono text-lg font-bold transition-colors ${
                    active
                      ? 'border-[#ffd479] bg-[#ffd479] text-[#132343]'
                      : 'border-[#3a5482] bg-[#172744] text-[#fff9ec] hover:border-[#9de9ff]'
                  }`}
                >
                  {opt.sym}
                </button>
              )
            })}
          </div>
        )}
        {!canShowWorkbench && (
          <p className="mt-2 font-mono text-[11px] text-[#9bb6de]">
            Compare without bars first — equal-whole bars appear after you check.
          </p>
        )}
      </div>
    )
  }

  const renderScaledRow = (frac: SimpleFrac, y: number, fill: string) => {
    const totalPieces = maxWholes * frac.den
    if (frac.den > 16) {
      const filledW = Math.max(0, Math.min(TOTAL_W, (frac.num / frac.den) * WHOLE_W))
      const ticks = frac.den % 10 === 0 ? maxWholes * 10 : maxWholes * 4
      const tickStep = TOTAL_W / ticks
      return (
        <g data-testid={`fraction-proportional-bar-${frac.den}`}>
          <text x={LEFT} y={y - 6} fontSize="11" fontWeight="700" fill={fill}>
            {`${frac.num}/${frac.den}`}
          </text>
          <rect
            x={LEFT}
            y={y}
            width={TOTAL_W}
            height={BAR_H}
            rx={2}
            fill="#1b2e52"
            stroke="#0d172e"
            strokeWidth="1"
          />
          {filledW > 0 && (
            <rect
              x={LEFT}
              y={y}
              width={filledW}
              height={BAR_H}
              rx={2}
              fill={fill}
              stroke="#0d172e"
              strokeWidth="1"
            />
          )}
          {Array.from({ length: ticks - 1 }, (_, idx) => {
            const tx = LEFT + (idx + 1) * tickStep
            return (
              <line
                key={idx}
                x1={tx}
                y1={y}
                x2={tx}
                y2={y + BAR_H}
                stroke="#0d172e"
                strokeWidth="1"
                strokeOpacity="0.65"
              />
            )
          })}
        </g>
      )
    }
    const segW = WHOLE_W / frac.den
    return (
      <g>
        <text x={LEFT} y={y - 6} fontSize="11" fontWeight="700" fill={fill}>
          {`${frac.num}/${frac.den}`}
        </text>
        {Array.from({ length: totalPieces }, (_, idx) => (
          <rect
            key={idx}
            x={LEFT + idx * segW}
            y={y}
            width={Math.max(1, segW - 1)}
            height={BAR_H}
            rx={totalPieces <= 16 ? 2 : 1}
            fill={idx < frac.num ? fill : '#1b2e52'}
            stroke="#0d172e"
            strokeWidth="1"
          />
        ))}
      </g>
    )
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-compare-bars">
      <p className="font-mono text-[11px] text-[#cfe4ff]">
        {maxWholes === 1
          ? 'Both fractions drawn on the same 1 whole'
          : `Both fractions drawn on the same ${maxWholes}-whole scale`}
      </p>
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mt-2 block h-auto w-full max-w-[340px]"
        role="img"
        aria-label={`Aligned fraction bars comparing ${a.num}/${a.den} and ${b.num}/${b.den} on ${maxWholes} whole units`}
      >
        {renderScaledRow(a, 22, '#9de9ff')}
        {renderScaledRow(b, 68, '#7ee7c4')}
        {Array.from({ length: maxWholes + 1 }, (_, wIdx) => {
          const x = LEFT + wIdx * WHOLE_W
          return (
            <g key={wIdx}>
              {wIdx > 0 && wIdx < maxWholes && (
                <line x1={x} y1={18} x2={x} y2={96} stroke="#ffd479" strokeWidth="1.5" strokeDasharray="3 2" />
              )}
              <text x={x} y={114} textAnchor={wIdx === 0 ? 'start' : wIdx === maxWholes ? 'end' : 'middle'} fontSize="11" fontWeight="600" fill="#ffd479">
                {wIdx === 1 ? '1 whole' : String(wIdx)}
              </text>
            </g>
          )
        })}
      </svg>
    </div>
  )
}

export default function FractionPracticeVisual({
  conceptId,
  question,
  value,
  onChange,
  locked,
  disabled,
  correct,
  expectedAnswer,
  fadeReference,
  referenceOnly,
  cueOnly,
  visualDraft,
  onStripEdit,
  onCueShading,
  onVisualDraftChange,
}: FractionPracticeVisualProps) {
  const staticReference = referenceOnly || cueOnly
  if (conceptId === 'frac.basics.number_line') {
    const parsed = parseNumberLinePrompt(question)
    if (!parsed) return null
    if (staticReference) {
      const W = 340
      const H = 80
      const LEFT = 26
      const RIGHT = 314
      const LINE_Y = 40
      const span = RIGHT - LEFT
      return (
        <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-number-line-reference">
          <p className="font-mono text-[11px] text-[#cfe4ff]">
            {`Reference number line from 0 to 1 split into ${parsed.den} equal jumps`}
          </p>
          <svg
            viewBox={`0 0 ${W} ${H}`}
            className="mt-2 block h-auto w-full max-w-[340px]"
            role="img"
            aria-label={`Number line from 0 to 1 split into ${parsed.den} equal unlabeled jumps`}
          >
            <line x1={LEFT} y1={LINE_Y} x2={RIGHT} y2={LINE_Y} stroke="#8fb3e8" strokeWidth="2.5" strokeLinecap="round" />
            {Array.from({ length: parsed.den + 1 }, (_, k) => {
              const cx = LEFT + (k / parsed.den) * span
              const isEnd = k === 0 || k === parsed.den
              return (
                <g key={k}>
                  <line x1={cx} y1={LINE_Y - (isEnd ? 11 : 7)} x2={cx} y2={LINE_Y + (isEnd ? 11 : 7)} stroke="#8fb3e8" strokeWidth={isEnd ? 2.4 : 1.5} />
                  {isEnd && (
                    <text x={cx} y={LINE_Y + 26} textAnchor="middle" fontSize="13" fontWeight="700" fill="#fff9ec">
                      {k === 0 ? '0' : '1'}
                    </text>
                  )}
                </g>
              )
            })}
          </svg>
        </div>
      )
    }
    if (fadeReference && !locked) {
      return (
        <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-number-line-faded">
          <p className="font-mono text-[11px] text-[#cfe4ff]">
            Try locating and typing the fraction without the number line first. The line appears after you check.
          </p>
        </div>
      )
    }
    return (
      <NumberLinePractice
        den={parsed.den}
        steps={parsed.steps}
        dir={parsed.dir}
        targetNum={parsed.targetNum}
        value={value}
        onChange={onChange}
        locked={locked}
        disabled={disabled}
        correct={correct}
      />
    )
  }
  if (conceptId === 'frac.basics.equivalent') {
    const base = parseEquivalentPrompt(question)
    if (!base) return null
    const model = equivalentModel(question)
    if (model === 'line') {
      if (fadeReference && !locked) {
        return (
          <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-equivalent-number-line-faded">
            <p className="font-mono text-[11px] text-[#cfe4ff]">
              Use multiplication to find the equivalent fraction on the number line (the reference line appears after you check).
            </p>
          </div>
        )
      }
      const W = 340
      const H = 84
      const LEFT = 26
      const RIGHT = 314
      const LINE_Y = 44
      const span = RIGHT - LEFT
      const pointX = LEFT + (base.num / base.den) * span
      return (
        <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-equivalent-number-line">
          <p className="font-mono text-[11px] text-[#cfe4ff]">
            {`Reference number line from 0 to 1 showing ${base.num}/${base.den}`}
          </p>
          <svg
            viewBox={`0 0 ${W} ${H}`}
            className="mt-2 block h-auto w-full max-w-[340px]"
            role="img"
            aria-label={`Number line from 0 to 1 split into ${base.den} equal jumps with ${base.num}/${base.den} marked`}
          >
            <line x1={LEFT} y1={LINE_Y} x2={RIGHT} y2={LINE_Y} stroke="#8fb3e8" strokeWidth="2.5" strokeLinecap="round" />
            {Array.from({ length: base.den + 1 }, (_, k) => {
              const cx = LEFT + (k / base.den) * span
              const isEnd = k === 0 || k === base.den
              return (
                <g key={k}>
                  <line x1={cx} y1={LINE_Y - (isEnd ? 11 : 7)} x2={cx} y2={LINE_Y + (isEnd ? 11 : 7)} stroke="#8fb3e8" strokeWidth={isEnd ? 2.4 : 1.5} />
                  {isEnd && (
                    <text x={cx} y={LINE_Y + 26} textAnchor="middle" fontSize="13" fontWeight="700" fill="#fff9ec">
                      {k === 0 ? '0' : '1'}
                    </text>
                  )}
                </g>
              )
            })}
            <circle cx={pointX} cy={LINE_Y} r="6.5" fill="#ffd479" stroke="#101b35" strokeWidth="2" />
            <text x={pointX} y={LINE_Y - 14} textAnchor="middle" fontSize="13.5" fontWeight="700" fill="#ffd479">
              {`${base.num}/${base.den}`}
            </text>
          </svg>
        </div>
      )
    }
    if (model === 'equation') {
      return null
    }
    if (staticReference) {
      const W = 340
      const LEFT = 14
      const BAR_W = 312
      const BAR_H = 26
      const segW = BAR_W / base.den
      return (
        <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="fraction-equivalent-reference-strip">
          <p className="font-mono text-[11px] text-[#cfe4ff]">
            {`Reference strip showing ${base.num}/${base.den} shaded`}
          </p>
          <svg
            viewBox={`0 0 ${W} 56`}
            className="mt-2 block h-auto w-full max-w-[340px]"
            role="img"
            aria-label={`Reference fraction strip split into ${base.den} equal parts with ${base.num} shaded`}
          >
            <text x={LEFT} y={14} fontSize="13" fontWeight="600" fill="#dceaff">
              {`Shaded strip: ${base.num}/${base.den}`}
            </text>
            {Array.from({ length: base.den }, (_, idx) => (
              <rect
                key={idx}
                x={LEFT + idx * segW}
                y={20}
                width={Math.max(1, segW - 1)}
                height={BAR_H}
                rx={base.den <= 12 ? 2 : 1}
                fill={idx < base.num ? '#9de9ff' : '#1b2e52'}
                stroke="#0d172e"
                strokeWidth="1"
              />
            ))}
          </svg>
        </div>
      )
    }
    return (
      <EquivalentStripPractice
        base={base}
        initialParts={sanitizeStripDraft(question, visualDraft, value)?.strip_parts ?? 1}
        onStripEdit={onStripEdit}
        value={value}
        onChange={onChange}
        locked={locked}
        disabled={disabled}
        expectedAnswer={expectedAnswer}
        fadeReference={fadeReference}
      />
    )
  }
  if (conceptId === 'frac.ops.compare' && !referenceOnly) {
    const pair = parseComparePrompt(question)
    if (!pair) return null
    return (
      <CompareFractionVisual
        a={pair.a}
        b={pair.b}
        value={value}
        onChange={onChange}
        locked={locked}
        disabled={disabled}
        cueOnly={cueOnly}
        fadeReference={fadeReference}
        visualDraft={visualDraft}
        onVisualDraftChange={cueOnly ? onCueShading : onVisualDraftChange}
      />
    )
  }
  return null
}
