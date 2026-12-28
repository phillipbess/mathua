'use client'

import { useLessonBoxes } from './lessonBoxes'

export interface MultiplicationPracticeVisualProps {
  conceptId: string
  question: string
  locked: boolean
  disabled?: boolean
  /** Fade pre-Check interactive scaffold on confirming streak items (consecutive >= 1) so transfer is unaided. */
  fadeReference?: boolean
}

export interface MultTripleParsed {
  a: number
  b: number
  isFourDigit: boolean
  hasInteriorZero: boolean
}

export interface MultAreaParsed {
  a: number
  b: number
  askBox?: 'tt' | 'ot' | 'to' | 'oo'
}

function formatComma(n: number): string {
  return n.toLocaleString('en-US')
}

export function parseMultTriplePrompt(question: string): MultTripleParsed | null {
  const m = question.match(/^\s*What is ([\d,]+)\s*(?:×|x|\*)\s*(\d+)\?/i)
  if (!m) return null
  const a = Number(m[1].replace(/,/g, ''))
  const b = Number(m[2])
  if (!Number.isFinite(a) || !Number.isFinite(b) || a < 100 || a >= 10000 || b < 2 || b > 9) {
    return null
  }
  const s = String(a)
  const hasInteriorZero = s.slice(1, -1).includes('0')
  return { a, b, isFourDigit: a >= 1000, hasInteriorZero }
}

export function parseMultAreaPrompt(conceptId: string, question: string): MultAreaParsed | null {
  if (conceptId === 'arith.mult.two_by_two') {
    // Only render on direct 2x2 prompts (never word problems or rounding estimation).
    const m = question.match(/^\s*(?:Compute|What is)\s+(\d+)\s*(?:×|x|\*)\s*(\d+)[.?]/i)
    if (!m) return null
    const a = Number(m[1])
    const b = Number(m[2])
    if (a < 11 || a >= 100 || b < 11 || b >= 100 || a % 10 === 0 || b % 10 === 0) return null
    return { a, b }
  }
  if (conceptId === 'arith.mult.area_model') {
    const m = question.match(/(?:multiply|splits)\s+(\d+)\s*(?:×|x|\*)\s*(\d+)/i)
    if (!m) return null
    const a = Number(m[1])
    const b = Number(m[2])
    if (a < 11 || a >= 100 || b < 11 || b >= 100 || a % 10 === 0 || b % 10 === 0) return null
    let askBox: 'tt' | 'ot' | 'to' | 'oo' | undefined
    if (/tens part of \d+ by the tens part/i.test(question)) askBox = 'tt'
    else if (/ones part of \d+ by the tens part/i.test(question)) askBox = 'ot'
    else if (/tens part of \d+ by the ones part/i.test(question)) askBox = 'to'
    else if (/ones part of \d+ by the ones part/i.test(question)) askBox = 'oo'
    return { a, b, askBox }
  }
  return null
}

function MultTripleStrip({
  a,
  b,
  isFourDigit,
  locked,
  disabled,
  fadeReference,
}: {
  a: number
  b: number
  isFourDigit: boolean
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const th = Math.floor(a / 1000)
  const h = Math.floor((a % 1000) / 100)
  const t = Math.floor((a % 100) / 10)
  const o = a % 10

  const places = isFourDigit
    ? [
        { key: 'th', label: 'Thousands', digit: th, value: th * 1000 },
        { key: 'h', label: 'Hundreds', digit: h, value: h * 100 },
        { key: 't', label: 'Tens', digit: t, value: t * 10 },
        { key: 'o', label: 'Ones', digit: o, value: o },
      ]
    : [
        { key: 'h', label: 'Hundreds', digit: h, value: h * 100 },
        { key: 't', label: 'Tens', digit: t, value: t * 10 },
        { key: 'o', label: 'Ones', digit: o, value: o },
      ]

  const [scratch, setScratch] = useLessonBoxes()

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mult-triple-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Split by place value mentally or on paper — the partial-product strip appears after you check.
        </p>
      </div>
    )
  }

  if (locked) {
    const total = a * b
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mult-triple-proof">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Partial-product proof ({formatComma(a)} × {b})
        </p>
        <div className={`mt-2 grid gap-2 ${isFourDigit ? 'grid-cols-2 sm:grid-cols-4' : 'grid-cols-3'}`}>
          {places.map(pl => {
            const prod = pl.value * b
            const isZero = pl.digit === 0
            return (
              <div
                key={pl.key}
                className={`min-w-0 rounded border p-2 text-center font-mono ${
                  isZero
                    ? 'border-dashed border-[#475569] bg-[#0f172a]'
                    : 'border-[#3b82f6]/50 bg-[#142347]'
                }`}
              >
                <div className="text-[10px] text-[#9bb6de]">{pl.label}</div>
                <div className="text-[11px] text-[#cbd5e1] mt-0.5">
                  {formatComma(pl.value)} × {b}
                </div>
                <div className={`text-sm font-bold mt-0.5 ${isZero ? 'text-[#94a3b8]' : 'text-[#34d399]'}`}>
                  {formatComma(prod)}
                </div>
              </div>
            )
          })}
        </div>
        <p className="mt-2 font-mono text-xs text-[#34d399]">
          Total: {places.map(pl => formatComma(pl.value * b)).join(' + ')} = {formatComma(total)}
        </p>
      </div>
    )
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mult-triple-workbench">
      <div className="flex items-center justify-between gap-2">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Place-value scratchpad ({formatComma(a)} × {b})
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
      <div className={`mt-2 grid gap-2 ${isFourDigit ? 'grid-cols-2 sm:grid-cols-4' : 'grid-cols-3'}`}>
        {places.map(pl => {
          const isZero = pl.digit === 0
          return (
            <label
              key={pl.key}
              className={`min-w-0 rounded border p-2 text-center font-mono flex flex-col gap-1 ${
                isZero
                  ? 'border-dashed border-[#64748b] bg-[#0f172a]'
                  : 'border-[#314870] bg-[#142347]'
              }`}
            >
              <span className="text-xs font-bold text-[#f1f5f9]">
                {pl.label} × {b}
              </span>
              <input
                type="text"
                maxLength={200}
                inputMode="numeric"
                disabled={disabled}
                aria-label={`${pl.label} scratch product`}
                value={scratch[pl.key] ?? ''}
                onChange={e => setScratch(prev => ({ ...prev, [pl.key]: e.target.value }))}
                placeholder="?"
                className="w-full min-w-0 min-h-[44px] rounded border border-[#314870] bg-[#0d1221] px-2 text-center text-xs font-mono text-[#f1f5f9] placeholder:text-[#64748b]"
              />
            </label>
          )
        })}
      </div>
      <p className="mt-2 font-mono text-[11px] text-[#9bb6de]">
        Optional scratch boxes — type the final answer in the answer box.
      </p>
    </div>
  )
}

function MultAreaGrid({
  a,
  b,
  askBox,
  locked,
  disabled,
  fadeReference,
}: {
  a: number
  b: number
  askBox?: 'tt' | 'ot' | 'to' | 'oo'
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const aT = Math.floor(a / 10) * 10
  const aO = a % 10
  const bT = Math.floor(b / 10) * 10
  const bO = b % 10

  const [scratch, setScratch] = useLessonBoxes()

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mult-area-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Picture all four partial-product boxes — the completed area grid appears after you check.
        </p>
      </div>
    )
  }

  const cells: Array<{ key: 'tt' | 'ot' | 'to' | 'oo'; role: string; expr: string; prod: number }> = [
    { key: 'tt', role: 'Tens × Tens', expr: `${aT} × ${bT}`, prod: aT * bT },
    { key: 'ot', role: 'Ones × Tens', expr: `${aO} × ${bT}`, prod: aO * bT },
    { key: 'to', role: 'Tens × Ones', expr: `${aT} × ${bO}`, prod: aT * bO },
    { key: 'oo', role: 'Ones × Ones', expr: `${aO} × ${bO}`, prod: aO * bO },
  ]

  if (locked) {
    const topRow = aT * bT + aO * bT
    const botRow = aT * bO + aO * bO
    const total = a * b
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mult-area-proof">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Area model proof ({a} × {b} = ({aT} + {aO}) × ({bT} + {bO}))
        </p>
        <div className="mt-2 grid grid-cols-2 gap-2">
          {cells.map(cell => {
            const focused = askBox === cell.key
            return (
              <div
                key={cell.key}
                className={`min-w-0 rounded border p-2 text-center font-mono ${
                  focused
                    ? 'border-[#34d399] bg-[#11332c]'
                    : 'border-[#314870] bg-[#142347]'
                }`}
              >
                <div className="text-[10px] text-[#9bb6de]">{cell.role}</div>
                <div className="text-[11px] text-[#cbd5e1] mt-0.5">{cell.expr}</div>
                <div className="text-sm font-bold text-[#34d399] mt-0.5">{formatComma(cell.prod)}</div>
              </div>
            )
          })}
        </div>
        {!askBox && (
          <p className="mt-2 font-mono text-xs text-[#34d399]">
            All four boxes: {formatComma(topRow)} + {formatComma(botRow)} = {formatComma(total)}
          </p>
        )}
      </div>
    )
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="mult-area-workbench">
      <div className="flex items-center justify-between gap-2">
        <p className="font-mono text-[11px] text-[#cfe4ff]">
          Four-box scratchpad ({a} × {b})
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
      <div className="mt-2 grid grid-cols-2 gap-2">
        {cells.map(cell => (
          <label
            key={cell.key}
            className="min-w-0 rounded border border-[#314870] bg-[#142347] p-2 text-center font-mono flex flex-col gap-1"
          >
            <span className="text-[11px] text-[#9bb6de]">{cell.role}</span>
            <input
              type="text"
              maxLength={200}
              inputMode="numeric"
              disabled={disabled}
              aria-label={`Scratch box ${cell.role}`}
              value={scratch[cell.key] ?? ''}
              onChange={e => setScratch(prev => ({ ...prev, [cell.key]: e.target.value }))}
              placeholder="?"
              className="w-full min-w-0 min-h-[44px] rounded border border-[#314870] bg-[#0d1221] px-2 text-center text-xs font-mono text-[#f1f5f9] placeholder:text-[#64748b]"
            />
          </label>
        ))}
      </div>
      <p className="mt-2 font-mono text-[11px] text-[#9bb6de]">
        {askBox
          ? 'Optional scratch boxes — type the asked box number in the answer box.'
          : 'Optional scratch boxes — type the final total in the answer box.'}
      </p>
    </div>
  )
}

export default function MultiplicationPracticeVisual({
  conceptId,
  question,
  locked,
  disabled,
  fadeReference,
}: MultiplicationPracticeVisualProps) {
  if (conceptId === 'arith.mult.triple') {
    const parsed = parseMultTriplePrompt(question)
    if (!parsed) return null
    return (
      <MultTripleStrip
        key={question}
        a={parsed.a}
        b={parsed.b}
        isFourDigit={parsed.isFourDigit}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  const area = parseMultAreaPrompt(conceptId, question)
  if (area) {
    return (
      <MultAreaGrid
        key={question}
        a={area.a}
        b={area.b}
        askBox={area.askBox}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  return null
}
