'use client'

import { useLessonBoxes } from './lessonBoxes'

export interface DivLongParsed {
  a: number
  b: number
  q: number
  r: number
  isFourDigit: boolean
  hasQuotientZero: boolean
}

export interface MixedSubParsed {
  w1: number
  n1: number
  w2: number
  n2: number
  den: number
  needsBorrow: boolean
}

function formatComma(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

export function parseDivLongPrompt(question: string): DivLongParsed | null {
  // Match direct 3- and 4-digit numeric division (exact or remainder) only — never word problems.
  const m =
    question.match(/^\s*What is\s+([\d,]+)\s*(?:÷|\\div|\/)\s*(\d+)\?/i) ??
    question.match(/^\s*Divide\s+([\d,]+)\s+by\s+(\d+)\.\s*Write the quotient and remainder/i)
  if (!m) return null
  const a = Number(m[1].replace(/,/g, ''))
  const b = Number(m[2])
  if (!Number.isFinite(a) || !Number.isFinite(b) || a < 100 || b < 2 || b > 9) return null
  const q = Math.floor(a / b)
  const r = a % b
  if (/^\s*What is/i.test(question) && r !== 0) return null
  const qs = String(q)
  const hasQuotientZero = q >= 100 && qs[qs.length - 1] !== '0' && qs.slice(1, -1).includes('0')
  return { a, b, q, r, isFourDigit: a >= 1000, hasQuotientZero }
}

export function parseMixedSubPrompt(question: string): MixedSubParsed | null {
  const m = question.match(/(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}\s*[-−]\s*(\d+)\s*\\frac\{(\d+)\}\{(\d+)\}/)
  if (!m) return null
  const w1 = Number(m[1])
  const n1 = Number(m[2])
  const d1 = Number(m[3])
  const w2 = Number(m[4])
  const n2 = Number(m[5])
  const d2 = Number(m[6])
  if (!Number.isFinite(w1) || !Number.isFinite(w2) || d1 !== d2 || d1 < 3 || n1 <= 0 || n2 <= 0) return null
  return { w1, n1, w2, n2, den: d1, needsBorrow: n1 < n2 }
}

// A prediction needs the bars for *its own* operands. Use the published
// prompt, never the pending practice question, submitted work or answer key.
export function MixedNumberPrediction({ prompt }: { prompt: string }) {
  const match = prompt.match(/\b(\d+)\s+(\d+)\/(\d+)\s*([+−-])\s*(\d+)\s+(\d+)\/(\d+)\b/)
  if (!match) return null
  const [, wholeA, topA, denA, sign, wholeB, topB, denB] = match
  const a = Number(wholeA)
  const b = Number(wholeB)
  const left = Number(topA)
  const right = Number(topB)
  const den = Number(denA)
  if (denA !== denB || den < 2 || den > 12 || left >= den || right >= den || a > 99 || b > 99) return null

  const adding = sign === '+'
  const borrow = !adding && left < right
  const start = left + (borrow ? den : 0)
  const total = adding ? start + right : start - right
  const whole = (adding ? a + b : a - b) + Math.floor(total / den) - Number(borrow)
  if (whole < 0) return null
  const remainder = total % den
  const result = remainder === 0 ? String(whole) : `${whole > 0 ? `${whole} ` : ''}${remainder}/${den}`
  const problem = `${a} ${left}/${den} ${adding ? '+' : '−'} ${b} ${right}/${den}`
  const change = borrow
    ? `Trade 1 whole for ${den}/${den}. Now you have ${start}/${den}.`
    : total >= den ? `A full bar of ${den}/${den} makes 1 more whole.` : 'No trade needed.'
  const pieces = `${start}/${den} ${adding ? '+' : '−'} ${right}/${den} = ${total}/${den}`
  const bars = Math.max(start, total) > den ? 2 : 1
  return (
    <div role="img" aria-label={`${problem} = ${result}. ${change} ${pieces}.`}
      className="mt-4 rounded-xl border border-[#35547d] bg-[#101b35] p-3 text-[15px] text-[#fff9ec]">
      <p className="font-semibold tabular-nums">{problem}</p>
      <p className="mt-1 text-[#cfe4ff]">{change}</p>
      {Array.from({ length: bars }, (_, row) => (
        <div key={row} className="mt-2 flex gap-0.5" aria-hidden="true">
          {Array.from({ length: den }, (_, i) => {
            const index = row * den + i
            const part = index < Math.min(start, total) ? 'kept'
              : index >= Math.max(start, total) ? 'empty' : adding ? 'added' : 'removed'
            const color = { kept: 'bg-[#82c3ff]', empty: 'border border-[#607999]', added: 'bg-[#ffd479]', removed: 'bg-[#82c3ff]' }[part]
            return (
              <span key={i} data-part={part} className={`flex h-8 flex-1 items-center justify-center rounded-sm text-lg font-bold text-[#101b35] ${color}`}>
                {part === 'added' ? '+' : part === 'removed' ? '×' : null}
              </span>
            )
          })}
        </div>
      ))}
      <p className="mt-2 tabular-nums">{pieces}</p>
      <p className="font-semibold text-[#72edbd]">Together with the wholes: {result}</p>
    </div>
  )
}

function DivLongScratchpad({
  a,
  b,
  q,
  r,
  isFourDigit,
  locked,
  disabled,
  fadeReference,
}: {
  a: number
  b: number
  q: number
  r: number
  isFourDigit: boolean
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const [scratch, setScratch] = useLessonBoxes()

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="div-long-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Take out place-value chunks mentally or on paper — the chunking proof appears after you check.
        </p>
      </div>
    )
  }

  if (locked) {
    const th = Math.floor(q / 1000) * 1000
    const h = Math.floor((q % 1000) / 100) * 100
    const t = Math.floor((q % 100) / 10) * 10
    const o = q % 10
    const cols =
      q >= 1000
        ? [
            { key: 'th', label: 'Thousands', val: th },
            { key: 'h', label: 'Hundreds', val: h },
            { key: 't', label: 'Tens', val: t },
            { key: 'o', label: 'Ones', val: o },
          ]
        : q >= 100
          ? [
              { key: 'h', label: 'Hundreds', val: h },
              { key: 't', label: 'Tens', val: t },
              { key: 'o', label: 'Ones', val: o },
            ]
          : [
              { key: 't', label: 'Tens', val: t },
              { key: 'o', label: 'Ones', val: o },
            ]
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="div-long-proof">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Chunking proof ({formatComma(a)} ÷ {b})
        </p>
        <div className={`mt-2 grid gap-2 ${cols.length === 4 ? 'grid-cols-2 sm:grid-cols-4' : cols.length === 3 ? 'grid-cols-3' : 'grid-cols-2'}`}>
          {cols.map(col => {
            const isZero = col.val === 0
            return (
              <div
                key={col.key}
                className={`min-w-0 rounded border p-2 text-center font-mono ${
                  isZero ? 'border-dashed border-[#475569] bg-[#0f172a]' : 'border-[#3b82f6]/50 bg-[#142347]'
                }`}
              >
                <div className="text-[10px] text-[#9bb6de]">{col.label}</div>
                <div className={`text-sm font-bold mt-0.5 ${isZero ? 'text-[#94a3b8]' : 'text-[#34d399]'}`}>
                  {formatComma(col.val)}
                </div>
                <div className="text-[10px] text-[#cbd5e1] mt-0.5">
                  {formatComma(col.val)} × {b} = {formatComma(col.val * b)}
                </div>
              </div>
            )
          })}
        </div>
        <p className="mt-2 font-mono text-xs text-[#34d399]">
          {r > 0
            ? `Quotient: ${cols.map(c => formatComma(c.val)).join(' + ')} = ${formatComma(q)}, remainder ${r} (${formatComma(q)} R ${r} · check: ${formatComma(q)} × ${b} + ${r} = ${formatComma(a)})`
            : `Quotient: ${cols.map(c => formatComma(c.val)).join(' + ')} = ${formatComma(q)}`}
        </p>
      </div>
    )
  }

  // Neutral pre-Check place-value scratch boxes: NEVER pre-split chunks or hint zero columns!
  const boxes = isFourDigit
    ? [
        { key: 'th', label: 'Thousands' },
        { key: 'h', label: 'Hundreds' },
        { key: 't', label: 'Tens' },
        { key: 'o', label: 'Ones' },
      ]
    : [
        { key: 'h', label: 'Hundreds' },
        { key: 't', label: 'Tens' },
        { key: 'o', label: 'Ones' },
      ]
  const allBoxes = r > 0 ? [...boxes, { key: 'rem', label: 'Remainder' }] : boxes

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="div-long-workbench">
      <div className="flex items-center justify-between gap-2">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Place-value chunk scratchpad ({formatComma(a)} ÷ {b})
        </p>
        <button
          type="button"
          disabled={disabled}
          onClick={() => setScratch({})}
          className="font-mono text-[11px] text-[#9bb6de] hover:text-white underline disabled:opacity-50 min-h-[44px] inline-flex items-center px-2"
        >
          Clear scratch
        </button>
      </div>
      <div className={`mt-2 grid gap-2 ${allBoxes.length >= 4 ? 'grid-cols-2 sm:grid-cols-4' : 'grid-cols-3'}`}>
        {allBoxes.map(box => (
          <label
            key={box.key}
            className="min-w-0 rounded border border-[#314870] bg-[#142347] p-2 text-center font-mono flex flex-col gap-1"
          >
            <span className="text-xs font-bold text-[#f1f5f9]">{box.label}</span>
            <input
              type="text"
              maxLength={200}
              inputMode="numeric"
              disabled={disabled}
              aria-label={box.key === 'rem' ? 'Remainder scratch box' : `${box.label} quotient chunk`}
              value={scratch[box.key] ?? ''}
              onChange={e => setScratch(prev => ({ ...prev, [box.key]: e.target.value }))}
              placeholder="?"
              className="w-full min-w-0 min-h-[44px] rounded border border-[#314870] bg-[#0d1221] px-2 text-center text-xs font-mono text-[#f1f5f9] placeholder:text-[#64748b]"
            />
          </label>
        ))}
      </div>
      <p className="mt-2 font-mono text-[11px] text-[#9bb6de]">
        {r > 0
          ? 'Optional scratch boxes — type the quotient and remainder in the answer box.'
          : 'Optional scratch boxes — type the final quotient in the answer box.'}
      </p>
    </div>
  )
}

function MixedSubBench({
  w1,
  n1,
  w2,
  n2,
  den,
  needsBorrow,
  locked,
  disabled,
  fadeReference,
}: {
  w1: number
  n1: number
  w2: number
  n2: number
  den: number
  needsBorrow: boolean
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const [scratch, setScratch] = useLessonBoxes()
  const cutWhole = scratch.cut === '1'
  const scratchWholes = scratch.wholes ?? ''
  const scratchNum = scratch.num ?? ''

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mixed-sub-faded">
        <p className="font-mono text-sm text-[#9bb6de]">
          Decide mentally whether to trade 1 whole into equal parts — the fraction proof appears after you check.
        </p>
      </div>
    )
  }

  if (locked) {
    const resW = needsBorrow ? w1 - 1 - w2 : w1 - w2
    const resN = needsBorrow ? n1 + den - n2 : n1 - n2
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mixed-sub-proof">
        <p className="font-mono text-sm text-[#cfe4ff]">
          Subtraction proof ({w1} {n1}/{den} − {w2} {n2}/{den})
        </p>
        {needsBorrow ? (
          <div className="mt-2 space-y-1 font-mono text-sm">
            <p className="text-[#fbbf24]">
              Trade 1 whole = {den}/{den}: {w1} {n1}/{den} = {w1 - 1} {n1 + den}/{den}
            </p>
            <p className="text-[#cbd5e1]">
              Wholes: {w1 - 1} − {w2} = {resW} · Fractions: {n1 + den}/{den} − {n2}/{den} = {resN}/{den}
            </p>
            <p className="text-[#34d399] font-bold">
              Result: {resW > 0 ? `${resW} ${resN}/${den}` : `${resN}/${den}`}
            </p>
          </div>
        ) : (
          <div className="mt-2 space-y-1 font-mono text-sm">
            <p className="text-[#cbd5e1]">
              {n1}/{den} ≥ {n2}/{den}, so no trade needed.
            </p>
            <p className="text-[#cbd5e1]">
              Wholes: {w1} − {w2} = {resW} · Fractions: {n1}/{den} − {n2}/{den} = {resN}/{den}
            </p>
            <p className="text-[#34d399] font-bold">
              Result: {resN === 0 ? String(resW) : `${resW} ${resN}/${den}`}
            </p>
          </div>
        )}
      </div>
    )
  }

  // Decision-neutral pre-Check bench rendered identically on KP 1 (no borrow) and KP 2 (borrow).
  // Cutting 1 whole visually slices one bar into `den` pieces so the learner sees 1 = den/den,
  // while the learner computes and types the rewritten count in optional blank scratch boxes.
  const intactCount = cutWhole ? w1 - 1 : w1
  const pieceCols = Math.min(den, 12)

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mixed-sub-workbench">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="font-mono text-sm text-[#cfe4ff]">
          Starting amount: {w1} {n1}/{den}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            disabled={disabled || cutWhole}
            onClick={() => setScratch(prev => ({ ...prev, cut: '1' }))}
            className="rounded border border-[#fbbf24]/70 bg-[#142347] px-3 py-1.5 font-mono text-sm text-[#fbbf24] hover:bg-[#fbbf24]/10 disabled:opacity-40 min-h-[44px]"
          >
            Cut 1 whole into {den} equal pieces
          </button>
          <button
            type="button"
            disabled={disabled || (!cutWhole && !scratchWholes && !scratchNum)}
            onClick={() => setScratch({})}
            className="shrink-0 whitespace-nowrap font-mono text-sm text-[#9bb6de] hover:text-white underline disabled:opacity-40 min-h-[44px] inline-flex items-center px-2"
          >
            Reset
          </button>
        </div>
      </div>

      {/* Visual bars: all bars share the exact same 1-whole width (1:1 unit scale) */}
      <div className="mt-2.5 space-y-2">
        <div className="space-y-1" aria-label="Whole bars">
          <p className="font-mono text-sm text-[#9bb6de]">
            Intact wholes ({intactCount} {intactCount === 1 ? 'whole' : 'wholes'} — same 1-whole width as below):
          </p>
          <div className="space-y-1">
            {Array.from({ length: intactCount }).map((_, idx) => (
              <div
                key={idx}
                data-testid="mixed-sub-whole-bar"
                className="h-6 w-full rounded-sm border border-[#60a5fa] bg-[#60a5fa]/30 flex items-center justify-center font-mono text-sm font-bold text-[#f1f5f9]"
              >
                1 whole
              </div>
            ))}
          </div>
        </div>
        {cutWhole && (
          <div data-testid="mixed-sub-sliced-whole" className="space-y-1">
            <p className="font-mono text-sm text-[#fbbf24]">
              1 cut whole ({den} equal pieces = {den}/{den}):
            </p>
            <div
              data-testid="mixed-sub-cut-bar"
              className="grid w-full gap-0.5"
              style={{ gridTemplateColumns: `repeat(${pieceCols}, minmax(0, 1fr))` }}
            >
              {Array.from({ length: den }).map((_, i) => (
                <div
                  key={i}
                  className="h-6 rounded-sm border border-[#fbbf24] bg-[#fbbf24]/35"
                />
              ))}
            </div>
          </div>
        )}
        <div className="space-y-1">
          <p className="font-mono text-sm text-[#9bb6de]">
            Starting fraction bar ({n1}/{den} of 1 whole shaded):
          </p>
          <div
            data-testid="mixed-sub-frac-bar"
            className="grid w-full gap-0.5"
            style={{ gridTemplateColumns: `repeat(${pieceCols}, minmax(0, 1fr))` }}
          >
            {Array.from({ length: den }).map((_, i) => (
              <div
                key={i}
                className={`h-6 rounded-sm border ${
                  i < n1
                    ? 'border-[#60a5fa] bg-[#60a5fa]/45'
                    : 'border-[#334155] bg-[#0f172a]'
                }`}
              />
            ))}
          </div>
        </div>
      </div>

      {/* Optional blank scratchpad where learner computes rewritten mixed form themselves */}
      <div className="mt-3 flex flex-wrap items-center gap-2 font-mono text-sm text-[#9bb6de]">
        <span>Optional scratch rewrite:</span>
        <input
          type="text"
          maxLength={200}
          inputMode="numeric"
          disabled={disabled}
          aria-label="Scratch wholes after trade"
          value={scratchWholes}
          onChange={e => setScratch(prev => ({ ...prev, wholes: e.target.value }))}
          placeholder="?"
          className="w-12 min-h-[44px] rounded border border-[#314870] bg-[#0d1221] px-2 text-center text-base text-[#f1f5f9] placeholder:text-[#64748b]"
        />
        <span>wholes and</span>
        <input
          type="text"
          maxLength={200}
          inputMode="numeric"
          disabled={disabled}
          aria-label="Scratch fraction numerator after trade"
          value={scratchNum}
          onChange={e => setScratch(prev => ({ ...prev, num: e.target.value }))}
          placeholder="?"
          className="w-12 min-h-[44px] rounded border border-[#314870] bg-[#0d1221] px-2 text-center text-base text-[#f1f5f9] placeholder:text-[#64748b]"
        />
        <span>/{den}</span>
      </div>

      <p className="mt-2 font-mono text-sm text-[#9bb6de]">
        Cut 1 whole only if you need more pieces.
      </p>
      <p
        data-testid="working-expression"
        aria-hidden="true"
        className="mt-3 text-center text-lg font-semibold text-[#fff9ec] sm:hidden"
      >
        {w1} {n1}/{den} − {w2} {n2}/{den} = ?
      </p>
    </div>
  )
}

export default function DivisionMixedPracticeVisual({
  conceptId,
  question,
  locked,
  disabled,
  fadeReference,
}: {
  conceptId: string
  question: string
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  if (conceptId === 'arith.div.long') {
    const parsed = parseDivLongPrompt(question)
    if (!parsed) return null
    return (
      <DivLongScratchpad
        key={question}
        a={parsed.a}
        b={parsed.b}
        q={parsed.q}
        r={parsed.r}
        isFourDigit={parsed.isFourDigit}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  if (conceptId === 'frac.mixed.sub') {
    const parsed = parseMixedSubPrompt(question)
    if (!parsed) return null
    return (
      <MixedSubBench
        key={question}
        w1={parsed.w1}
        n1={parsed.n1}
        w2={parsed.w2}
        n2={parsed.n2}
        den={parsed.den}
        needsBorrow={parsed.needsBorrow}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  return null
}
