'use client'

import { useRef, useState } from 'react'
import type { Grade4VisualDraft } from '../../lib/api'

export interface PlaceValuePracticeVisualProps {
  conceptId: string
  question: string
  locked: boolean
  disabled?: boolean
  /** Fade pre-Check interactive scaffold on confirming streak items (consecutive >= 1) so transfer is unaided. */
  fadeReference?: boolean
  visualDraft?: Grade4VisualDraft
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
}

export interface SubZerosParsed {
  a: number
  b: number
  kind: 'direct' | 'missing' | 'word'
}

export interface RoundThousandsParsed {
  n: number
  lo: number
  hi: number
  mid: number
}

function formatComma(n: number): string {
  return n.toLocaleString('en-US')
}

function isAcrossZeros(a: number): boolean {
  if (a >= 1000 && a < 10000) {
    return Math.floor((a % 1000) / 100) === 0 && Math.floor((a % 100) / 10) === 0
  }
  return a >= 100 && a < 1000 && a % 100 === 0
}

export function parseSubZerosPrompt(question: string): SubZerosParsed | null {
  const direct = question.match(/What is ([\d,]+) minus ([\d,]+)\?/i)
  if (direct) {
    const a = Number(direct[1].replace(/,/g, ''))
    const b = Number(direct[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && isAcrossZeros(a) && b > 0 && b < a) {
      return { a, b, kind: 'direct' }
    }
  }
  const missing = question.match(/^([\d,]+) minus a number equals ([\d,]+)\./i)
  if (missing) {
    const a = Number(missing[1].replace(/,/g, ''))
    const b = Number(missing[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && isAcrossZeros(a) && b > 0 && b < a) {
      return { a, b, kind: 'missing' }
    }
  }
  const word = question.match(/goal of ([\d,]+) dollars and has raised ([\d,]+) dollars/i)
  if (word) {
    const a = Number(word[1].replace(/,/g, ''))
    const b = Number(word[2].replace(/,/g, ''))
    if (Number.isFinite(a) && Number.isFinite(b) && isAcrossZeros(a) && b > 0 && b < a) {
      return { a, b, kind: 'word' }
    }
  }
  return null
}

export function parseRoundThousandsPrompt(question: string): RoundThousandsParsed | null {
  const m = question.match(/Round ([\d,]+) to the nearest 1,?000\./i)
  if (!m) return null
  const n = Number(m[1].replace(/,/g, ''))
  if (!Number.isFinite(n) || n < 1000 || n >= 100000) return null
  const lo = Math.floor(n / 1000) * 1000
  return { n, lo, hi: lo + 1000, mid: lo + 500 }
}

export function sanitizeSubZerosDraft(
  question: string,
  draft?: Partial<Grade4VisualDraft> | null,
): Grade4VisualDraft | undefined {
  if (!draft || typeof draft !== 'object') return undefined
  const parsed = parseSubZerosPrompt(question)
  if (!parsed) return undefined
  const a = parsed.a
  const isFourDigit = a >= 1000
  const initTh = Math.floor(a / 1000)
  const initH = Math.floor((a % 1000) / 100)
  const initT = Math.floor((a % 100) / 10)
  const rawTh = typeof draft.sub_trade_th === 'number' && Number.isFinite(draft.sub_trade_th) ? Math.floor(draft.sub_trade_th) : 0
  const sub_trade_th = isFourDigit ? Math.max(0, Math.min(initTh, rawTh)) : 0
  const maxH = initH + 10 * sub_trade_th
  const rawH = typeof draft.sub_trade_h === 'number' && Number.isFinite(draft.sub_trade_h) ? Math.floor(draft.sub_trade_h) : 0
  const sub_trade_h = Math.max(0, Math.min(maxH, rawH))
  const maxT = initT + 10 * sub_trade_h
  const rawT = typeof draft.sub_trade_t === 'number' && Number.isFinite(draft.sub_trade_t) ? Math.floor(draft.sub_trade_t) : 0
  const sub_trade_t = Math.max(0, Math.min(maxT, rawT))
  if (sub_trade_th === 0 && sub_trade_h === 0 && sub_trade_t === 0) return undefined
  return { sub_trade_th, sub_trade_h, sub_trade_t }
}

function SubZerosTradingBench({
  a,
  b,
  kind,
  locked,
  disabled,
  fadeReference,
  visualDraft,
  onVisualDraftChange,
}: {
  a: number
  b: number
  kind: 'direct' | 'missing' | 'word'
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
  visualDraft?: Grade4VisualDraft
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
}) {
  const isFourDigit = a >= 1000
  const initTh = Math.floor(a / 1000)
  const initH = Math.floor((a % 1000) / 100)
  const initT = Math.floor((a % 100) / 10)
  const initO = a % 10

  const initTrades = (() => {
    const rawTh = typeof visualDraft?.sub_trade_th === 'number' && Number.isFinite(visualDraft.sub_trade_th) ? Math.floor(visualDraft.sub_trade_th) : 0
    const tradeTh = isFourDigit ? Math.max(0, Math.min(initTh, rawTh)) : 0
    const rawH = typeof visualDraft?.sub_trade_h === 'number' && Number.isFinite(visualDraft.sub_trade_h) ? Math.floor(visualDraft.sub_trade_h) : 0
    const tradeH = Math.max(0, Math.min(initH + 10 * tradeTh, rawH))
    const rawT = typeof visualDraft?.sub_trade_t === 'number' && Number.isFinite(visualDraft.sub_trade_t) ? Math.floor(visualDraft.sub_trade_t) : 0
    const tradeT = Math.max(0, Math.min(initT + 10 * tradeH, rawT))
    return { th: tradeTh, h: tradeH, t: tradeT }
  })()
  const [trades, setTrades] = useState<{ th: number; h: number; t: number }>(initTrades)
  const tradesRef = useRef(initTrades)

  const th = initTh - trades.th
  const h = initH + 10 * trades.th - trades.h
  const t = initT + 10 * trades.h - trades.t
  const o = initO + 10 * trades.t

  const updateTrades = (nextTh: number, nextH: number, nextT: number) => {
    const cTh = isFourDigit ? Math.max(0, Math.min(initTh, nextTh)) : 0
    const cH = Math.max(0, Math.min(initH + 10 * cTh, nextH))
    const cT = Math.max(0, Math.min(initT + 10 * cH, nextT))
    tradesRef.current = { th: cTh, h: cH, t: cT }
    setTrades({ th: cTh, h: cH, t: cT })
    onVisualDraftChange?.(
      cTh === 0 && cH === 0 && cT === 0
        ? undefined
        : { sub_trade_th: cTh, sub_trade_h: cH, sub_trade_t: cT },
    )
  }

  const reset = () => {
    updateTrades(0, 0, 0)
  }

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="sub-zeros-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Trade across zeros mentally or on paper — the regrouped column check appears after you check.
        </p>
      </div>
    )
  }

  if (locked) {
    const diff = a - b
    // Compute exact column regrouping via right-to-left borrow propagation so
    // regrouped - sub === res holds unconditionally for every valid (a, b).
    const bO = b % 10
    const bT = Math.floor((b % 100) / 10)
    const bH = Math.floor((b % 1000) / 100)
    const bTh = Math.floor(b / 1000)

    let rO = initO
    let rT = initT
    let rH = initH
    let rTh = initTh

    if (rO < bO) {
      rO += 10
      rT -= 1
    }
    if (rT < bT) {
      rT += 10
      rH -= 1
    }
    if (isFourDigit && rH < bH) {
      rH += 10
      rTh -= 1
    }
    const cols = isFourDigit
      ? [
          { label: 'Th', orig: initTh, regrouped: rTh, sub: bTh, res: rTh - bTh },
          { label: 'H', orig: initH, regrouped: rH, sub: bH, res: rH - bH },
          { label: 'T', orig: initT, regrouped: rT, sub: bT, res: rT - bT },
          { label: 'O', orig: initO, regrouped: rO, sub: bO, res: rO - bO },
        ]
      : [
          { label: 'H', orig: initH, regrouped: rH, sub: bH, res: rH - bH },
          { label: 'T', orig: initT, regrouped: rT, sub: bT, res: rT - bT },
          { label: 'O', orig: initO, regrouped: rO, sub: bO, res: rO - bO },
        ]

    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="sub-zeros-proof">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Regrouped column check ({formatComma(a)} − {formatComma(b)})
        </p>
        <div className={`mt-2 grid gap-2 text-center font-mono ${isFourDigit ? 'grid-cols-4' : 'grid-cols-3'}`}>
          {cols.map(col => (
            <div key={col.label} className="rounded border border-[#2b4068] bg-[#152445] p-2">
              <div className="text-[10px] uppercase text-[#9bb6de]">{col.label}</div>
              <div className="text-xs font-bold text-[#ffd479]">{col.regrouped}</div>
              <div className="text-sm font-medium text-[#b5c9eb] line-through decoration-[#ffd479]/80 decoration-2">{col.orig}</div>
              <div className="mt-0.5 border-b border-[#3a5482] pb-0.5 text-xs text-[#cfe4ff]">− {col.sub}</div>
              <div className="mt-0.5 text-sm font-bold text-[#7ee7c4]">{col.res}</div>
            </div>
          ))}
        </div>
        <p className="mt-2 font-mono text-[11px] text-[#7ee7c4]">
          Check by adding back: {formatComma(diff)} + {formatComma(b)} = {formatComma(a)}
        </p>
      </div>
    )
  }

  const totalSum = th * 1000 + h * 100 + t * 10 + o
  const sumParts: string[] = []
  if (isFourDigit) sumParts.push(formatComma(th * 1000))
  sumParts.push(formatComma(h * 100))
  sumParts.push(formatComma(t * 10))
  sumParts.push(String(o))
  const cols = isFourDigit
    ? [
        { label: 'Thousands', short: 'Th', count: th, unit: '1,000' },
        { label: 'Hundreds', short: 'H', count: h, unit: '100' },
        { label: 'Tens', short: 'T', count: t, unit: '10' },
        { label: 'Ones', short: 'O', count: o, unit: '1' },
      ]
    : [
        { label: 'Hundreds', short: 'H', count: h, unit: '100' },
        { label: 'Tens', short: 'T', count: t, unit: '10' },
        { label: 'Ones', short: 'O', count: o, unit: '1' },
      ]
  const dirty = th !== initTh || h !== initH || t !== initT || o !== initO

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="sub-zeros-workbench">
      <p className="font-mono text-[11px] text-[#cfe4ff]">
        {kind === 'direct'
          ? `Unbundle ${formatComma(a)} by trading across zeros, then subtract ${formatComma(b)} and enter your answer below.`
          : `Use the trading bench to unbundle ${formatComma(a)} across zeros, then enter your answer below.`}
      </p>
      <div className={`mt-2 grid gap-2 text-center font-mono ${isFourDigit ? 'grid-cols-4' : 'grid-cols-3'}`}>
        {cols.map(col => (
          <div key={col.short} className="rounded border border-[#2b4068] bg-[#152445] p-2">
            <div className="text-[10px] uppercase text-[#9bb6de]">{col.short}</div>
            <div className="mt-0.5 text-lg font-bold text-[#ffd479]" data-testid={`sub-col-${col.short.toLowerCase()}`}>
              {col.count}
            </div>
            <div className="text-[10px] text-[#8aa4cf]">× {col.unit}</div>
          </div>
        ))}
      </div>
      <p className="mt-2 font-mono text-[11px] text-[#9de9ff]" data-testid="sub-zeros-conservation">
        Value stays equal: {sumParts.join(' + ')} = {formatComma(totalSum)}
      </p>
      <div className="mt-2.5 flex flex-wrap gap-1.5">
        {isFourDigit && (
          <button
            type="button"
            disabled={disabled || th <= 0}
            onClick={() => updateTrades(tradesRef.current.th + 1, tradesRef.current.h, tradesRef.current.t)}
            className="min-h-[44px] rounded border border-[#3a5482] bg-[#172744] px-2.5 font-mono text-[11px] text-[#dceaff] hover:border-[#9de9ff] disabled:opacity-40"
          >
            Trade 1 Th → 10 H
          </button>
        )}
        <button
          type="button"
          disabled={disabled || h <= 0}
          onClick={() => updateTrades(tradesRef.current.th, tradesRef.current.h + 1, tradesRef.current.t)}
          className="min-h-[44px] rounded border border-[#3a5482] bg-[#172744] px-2.5 font-mono text-[11px] text-[#dceaff] hover:border-[#9de9ff] disabled:opacity-40"
        >
          Trade 1 H → 10 T
        </button>
        <button
          type="button"
          disabled={disabled || t <= 0}
          onClick={() => updateTrades(tradesRef.current.th, tradesRef.current.h, tradesRef.current.t + 1)}
          className="min-h-[44px] rounded border border-[#3a5482] bg-[#172744] px-2.5 font-mono text-[11px] text-[#dceaff] hover:border-[#9de9ff] disabled:opacity-40"
        >
          Trade 1 T → 10 O
        </button>
        {dirty && (
          <button
            type="button"
            disabled={disabled}
            onClick={reset}
            className="min-h-[44px] rounded border border-[#3a5482] bg-transparent px-2.5 font-mono text-[11px] text-[#9bb6de] hover:text-[#fff9ec]"
          >
            Reset
          </button>
        )}
      </div>
    </div>
  )
}

type MidpointSide = NonNullable<Grade4VisualDraft['round_region']>

export function sanitizeRoundLineDraft(
  question: string,
  draft?: Partial<Grade4VisualDraft> | null,
): Grade4VisualDraft | undefined {
  const side = draft?.round_region
  if (side !== 'below' && side !== 'at' && side !== 'above') return undefined
  return parseRoundThousandsPrompt(question) ? { round_region: side } : undefined
}

function RoundThousandsNumberLine({
  n,
  lo,
  hi,
  mid,
  locked,
  disabled,
  fadeReference,
  visualDraft,
  onVisualDraftChange,
}: {
  n: number
  lo: number
  hi: number
  mid: number
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
  visualDraft?: Grade4VisualDraft
  onVisualDraftChange?: PlaceValuePracticeVisualProps['onVisualDraftChange']
}) {
  const [localSide, setLocalSide] = useState<MidpointSide>()
  // Study keeps this ungraded mark on the pending item. Standalone visuals
  // and other surfaces still own only their temporary selection.
  const selectedSide = visualDraft?.round_region ?? localSide
  function selectSide(side: MidpointSide) {
    const next = selectedSide === side ? undefined : side
    if (onVisualDraftChange) onVisualDraftChange(next ? { round_region: next } : undefined)
    else setLocalSide(next)
  }
  const W = 340
  const H = 96
  const LEFT = 28
  const RIGHT = 312
  const SPAN = RIGHT - LEFT
  const LINE_Y = 48
  const xForRatio = (r: number) => LEFT + Math.min(1, Math.max(0, r)) * SPAN

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="round-thousands-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Compare with the midpoint mentally — the rounding number line appears after you check.
        </p>
      </div>
    )
  }

  const side = n < mid ? 'below' : n > mid ? 'above' : 'at'
  const distance = Math.abs(n - mid)
  // At this scale the dot covers about 23 units on either side of its center.
  const nearMidpoint = distance <= 25
  const revise = selectedSide && selectedSide !== side
  const trueRatio = (n - lo) / 1000
  const trueX = xForRatio(trueRatio)
  const midX = xForRatio(0.5)
  const roundsUp = n >= mid
  const roundedVal = roundsUp ? hi : lo
  const relationCaption =
    n < mid
      ? `${formatComma(n)} < ${formatComma(mid)} (below midpoint → ${formatComma(lo)})`
      : n === mid
        ? `${formatComma(n)} = ${formatComma(mid)} (at midpoint → ${formatComma(hi)})`
        : `${formatComma(n)} > ${formatComma(mid)} (above midpoint → ${formatComma(hi)})`
  const dotLabelAnchor = trueRatio < 0.14 ? 'start' : trueRatio > 0.86 ? 'end' : 'middle'

  return (
    <div
      className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3"
      data-testid={locked ? 'round-thousands-proof' : 'round-thousands-workbench'}
    >
      <p className="font-mono text-[11px] text-[#cfe4ff]">
        {locked
          ? relationCaption
          : `Compare ${formatComma(n)} with the midpoint ${formatComma(mid)}. Choose below, at or above the midpoint. Type the rounded number in the answer box. Only the typed number is scored.`}
      </p>
      {locked && (revise || nearMidpoint) && (
        <p className="mt-2 text-sm text-[#fff9ec]">
          {revise && `You picked "${selectedSide}" on the line. `}
          {distance === 0
            ? `${formatComma(n)} is exactly at the midpoint.`
            : `${formatComma(n)} is ${distance} ${side} the midpoint of ${formatComma(mid)}.`}
        </p>
      )}
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mt-2 block h-auto w-full max-w-[340px]"
        role="img"
        aria-label={locked
          ? `Number line from ${formatComma(lo)} to ${formatComma(hi)} showing ${formatComma(n)} rounding to ${formatComma(roundedVal)}`
          : `Number line from ${formatComma(lo)} to ${formatComma(hi)} with midpoint ${formatComma(mid)}`}
      >
        {!locked && selectedSide === 'below' && (
          <rect x={LEFT} y={LINE_Y - 10} width={midX - LEFT} height={20} rx="4" fill="#ffd479" fillOpacity="0.16" />
        )}
        {!locked && selectedSide === 'above' && (
          <rect x={midX} y={LINE_Y - 10} width={RIGHT - midX} height={20} rx="4" fill="#ffd479" fillOpacity="0.16" />
        )}
        {!locked && selectedSide === 'at' && (
          <circle cx={midX} cy={LINE_Y} r="10" fill="#ffd479" fillOpacity="0.22" stroke="#ffd479" strokeWidth="1.5" />
        )}

        <line x1={LEFT} y1={LINE_Y} x2={RIGHT} y2={LINE_Y} stroke="#8fb3e8" strokeWidth="2.5" strokeLinecap="round" />

        {Array.from({ length: 11 }, (_, k) => {
          const cx = xForRatio(k / 10)
          const isEnd = k === 0 || k === 10
          const isMid = k === 5
          const isTargetEnd = locked && ((k === 0 && !roundsUp) || (k === 10 && roundsUp))
          return (
            <g key={k}>
              <line
                x1={cx}
                y1={LINE_Y - (isEnd ? 12 : isMid ? 11 : 5)}
                x2={cx}
                y2={LINE_Y + (isEnd ? 12 : isMid ? 11 : 5)}
                stroke={isTargetEnd ? '#7ee7c4' : isMid ? '#ffd479' : '#8fb3e8'}
                strokeWidth={isEnd || isMid || isTargetEnd ? 2.5 : 1.25}
              />
              {isEnd && (
                <text
                  x={cx}
                  y={LINE_Y + 30}
                  textAnchor={k === 0 ? 'start' : 'end'}
                  fontSize="12"
                  fontWeight="700"
                  fill={isTargetEnd ? '#7ee7c4' : '#fff9ec'}
                >
                  {formatComma(k === 0 ? lo : hi)}
                </text>
              )}
              {isMid && (
                <text x={cx} y={LINE_Y + 30} textAnchor="middle" fontSize="11" fontWeight="600" fill="#ffd479">
                  {formatComma(mid)}
                </text>
              )}
            </g>
          )
        })}

        {locked && (
          <g>
            <circle
              cx={trueX}
              cy={LINE_Y}
              r="6.5"
              fill="#9de9ff"
              stroke="#101b35"
              strokeWidth="2"
              data-testid="round-exact-dot"
              data-exact-ratio={trueRatio.toFixed(4)}
              data-exact-x={trueX.toFixed(2)}
            />
            <text
              x={trueX}
              y={LINE_Y - 16}
              textAnchor={dotLabelAnchor}
              fontSize="11"
              fontWeight="700"
              fill="#9de9ff"
            >
              {formatComma(n)}
            </text>
          </g>
        )}
      </svg>

      {!locked && (
        <div className="mt-2 flex flex-wrap items-center gap-2 font-mono text-[11px]">
          {([
            ['below', `Below ${formatComma(mid)}`],
            ['at', `At ${formatComma(mid)}`],
            ['above', `Above ${formatComma(mid)}`],
          ] as [MidpointSide, string][]).map(([side, label]) => {
            const active = selectedSide === side
            return (
              <button
                key={side}
                type="button"
                disabled={disabled}
                aria-pressed={active}
                data-testid={`round-region-${side}`}
                onClick={() => selectSide(side)}
                className={`min-h-[44px] rounded border px-2.5 text-[11px] transition-colors disabled:opacity-40 ${
                  active
                    ? 'border-[#ffd479] bg-[#2a3b61] text-[#fff9ec]'
                    : 'border-[#3a5482] bg-[#172744] text-[#dceaff] hover:border-[#9de9ff]'
                }`}
              >
                {label}
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}

export default function PlaceValuePracticeVisual({
  conceptId,
  question,
  locked,
  disabled,
  fadeReference,
  visualDraft,
  onVisualDraftChange,
}: PlaceValuePracticeVisualProps) {
  if (conceptId === 'arith.sub.zeros') {
    const parsed = parseSubZerosPrompt(question)
    if (!parsed) return null
    return (
      <SubZerosTradingBench
        a={parsed.a}
        b={parsed.b}
        kind={parsed.kind}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
        visualDraft={visualDraft}
        onVisualDraftChange={onVisualDraftChange}
      />
    )
  }
  if (conceptId === 'arith.round.thousands') {
    const parsed = parseRoundThousandsPrompt(question)
    if (!parsed) return null
    return (
      <RoundThousandsNumberLine
        key={question}
        n={parsed.n}
        lo={parsed.lo}
        hi={parsed.hi}
        mid={parsed.mid}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
        visualDraft={sanitizeRoundLineDraft(question, visualDraft)}
        onVisualDraftChange={onVisualDraftChange}
      />
    )
  }
  return null
}
