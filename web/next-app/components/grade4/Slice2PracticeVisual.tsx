'use client'

import { useRef, useState, type ReactElement } from 'react'
import GeoShapeVisual from './GeoShapeVisual'
import type { Grade4VisualDraft } from '../../lib/api'

export function questionExceedsTwoWholes(question: string): boolean {
  const fracMatches: string[] = question.match(/\b(\d+)\/(100|10)\b/g) ?? []
  return fracMatches.some(tok => {
    const [nStr, dStr] = tok.split('/')
    const n = Number(nStr)
    const d = Number(dStr)
    return (d === 10 && n > 20) || (d === 100 && n > 200)
  })
}

export function sanitizeHundredGridDraft(draft?: Partial<Grade4VisualDraft> | null): Grade4VisualDraft | undefined {
  if (!draft || typeof draft !== 'object') return undefined
  const showSecond = draft.show_second_whole === true
  const maxTenths = showSecond ? 20 : 10
  const maxTotal = showSecond ? 200 : 100
  const rawTenths = typeof draft.tenths === 'number' && Number.isFinite(draft.tenths) ? Math.floor(draft.tenths) : 0
  const tenths = Math.max(0, Math.min(maxTenths, rawTenths))
  const rawHundredths = typeof draft.hundredths === 'number' && Number.isFinite(draft.hundredths) ? Math.floor(draft.hundredths) : 0
  const hundredths = Math.max(0, Math.min(maxTotal - tenths * 10, rawHundredths))
  if (!showSecond && tenths === 0 && hundredths === 0) return undefined
  return { tenths, hundredths, show_second_whole: showSecond }
}

export interface ParsedLinePlot {
  mode: 'read' | 'build'
  subject: string
  unit: string
  den: number
  loNum: number
  hiNum: number
  ticks: { num: number; label: string; count: number }[]
}

export interface ParsedAnglePrompt {
  mode: 'protractor' | 'sketch' | 'combine' | 'missing'
  a: number
  b: number
  whole?: number
  target?: number
}

function parseFracToNum(raw: string, den: number): number | null {
  const s = raw.trim()
  const mixed = s.match(/^(\d+)\s+(\d+)\/(\d+)$/)
  if (mixed) {
    const w = Number(mixed[1])
    const n = Number(mixed[2])
    const d = Number(mixed[3])
    if (d > 0 && den % d === 0) return (w * d + n) * (den / d)
    return null
  }
  const frac = s.match(/^(\d+)\/(\d+)$/)
  if (frac) {
    const n = Number(frac[1])
    const d = Number(frac[2])
    if (d > 0 && den % d === 0) return n * (den / d)
    return null
  }
  if (/^\d+$/.test(s)) return Number(s) * den
  return null
}

function formatTickNum(n: number, den: number): string {
  if (n % den === 0) return String(n / den)
  if (n < den) return `${n}/${den}`
  return `${Math.floor(n / den)} ${n % den}/${den}`
}

export interface ParsedDecimalNumberLine {
  scale: 'tenths' | 'hundredths'
  loLabel: string
  hiLabel: string
  steps: number
  targetLabel: string
}

export function parseDecimalNumberLinePrompt(question: string): ParsedDecimalNumberLine | null {
  const mTen = question.match(
    /A number line from (\d+) to (\d+) is split into 10 equal tenths\.\s*Which decimal sits at tick (\d+) past (\d+)\?/i,
  )
  if (mTen) {
    const loW = Number(mTen[1])
    const hiW = Number(mTen[2])
    const steps = Number(mTen[3])
    const pastW = Number(mTen[4])
    if (
      !Number.isFinite(steps) ||
      steps < 1 ||
      steps > 9 ||
      pastW !== loW ||
      hiW !== loW + 1
    ) {
      return null
    }
    return {
      scale: 'tenths',
      loLabel: `${loW}`,
      hiLabel: `${hiW}`,
      steps,
      targetLabel: `${loW}.${steps}`,
    }
  }
  const m = question.match(
    /A number line from (\d+)\.(\d) to (\d+)\.(\d) is split into 10 equal hundredths steps\.\s*Which decimal sits (\d+) steps? past (\d+)\.(\d)\?/i,
  )
  if (!m) return null
  const loW = Number(m[1])
  const loT = Number(m[2])
  const hiW = Number(m[3])
  const hiT = Number(m[4])
  const steps = Number(m[5])
  const pastW = Number(m[6])
  const pastT = Number(m[7])
  if (
    !Number.isFinite(steps) ||
    steps < 1 ||
    steps > 9 ||
    pastW !== loW ||
    pastT !== loT ||
    hiW * 10 + hiT !== loW * 10 + loT + 1
  ) {
    return null
  }
  return {
    scale: 'hundredths',
    loLabel: `${loW}.${loT}`,
    hiLabel: `${hiW}.${hiT}`,
    steps,
    targetLabel: `${loW}.${loT}${steps}`,
  }
}

export interface ParsedScaledBarGraph {
  title: string
  step: number
  bars: { label: string; value: number }[]
}

export function parseScaledBarGraphPrompt(question: string): ParsedScaledBarGraph | null {
  const m = question.match(/^Scaled bar graph \((.+?), scale by (\d+)\):\s*([^.]+)\./i)
  if (!m) return null
  const title = m[1].trim()
  const step = Number(m[2])
  if (!Number.isFinite(step) || step <= 0) return null
  const bars: { label: string; value: number }[] = []
  for (const part of m[3].split('|')) {
    const kv = part.split(':')
    if (kv.length !== 2) continue
    const label = kv[0].trim()
    const value = Number(kv[1].trim())
    if (!label || !Number.isFinite(value) || value < 0) continue
    bars.push({ label, value })
  }
  if (bars.length < 2) return null
  return { title, step, bars }
}

export function parseLinePlotPrompt(question: string): ParsedLinePlot | null {
  const buildM = question.match(
    /^Make a line plot \((.+?) in ([a-z]+), scale (\d+) to (\d+) by (?:1\/(\d+)|1)\)(?:\s+for these \d+ (?:measurements|survey observations):|\.\s*(?:Measurements|Survey observations)\s*\(\d+\):)/i,
  )
  if (buildM) {
    const subject = buildM[1].trim()
    const unit = buildM[2].trim()
    const loWhole = Number(buildM[3])
    const hiWhole = Number(buildM[4])
    const den = buildM[5] ? Number(buildM[5]) : 1
    if (!den || hiWhole <= loWhole) return null
    const loNum = loWhole * den
    const hiNum = hiWhole * den
    const ticks: { num: number; label: string; count: number }[] = []
    for (let n = loNum; n <= hiNum; n++) {
      ticks.push({ num: n, label: formatTickNum(n, den), count: 0 })
    }
    if (ticks.length > 9) return null
    return { mode: 'build', subject, unit, den, loNum, hiNum, ticks }
  }

  const m = question.match(
    /^Line plot \((.+?) in ([a-z]+), scale (\d+) to (\d+) by 1\/(\d+)\):\s*([^.]+)\./i,
  )
  if (!m) return null
  const subject = m[1].trim()
  const unit = m[2].trim()
  const loWhole = Number(m[3])
  const hiWhole = Number(m[4])
  const den = Number(m[5])
  if (!den || hiWhole <= loWhole) return null
  const loNum = loWhole * den
  const hiNum = hiWhole * den
  const countMap = new Map<number, number>()
  for (const part of m[6].split('|')) {
    const kv = part.split(':')
    if (kv.length !== 2) continue
    const val = parseFracToNum(kv[0], den)
    if (val === null) continue
    const count = (kv[1].match(/X/g) || []).length
    countMap.set(val, count)
  }
  const ticks: { num: number; label: string; count: number }[] = []
  for (let n = loNum; n <= hiNum; n++) {
    ticks.push({ num: n, label: formatTickNum(n, den), count: countMap.get(n) ?? 0 })
  }
  if (ticks.length > 9) return null
  return { mode: 'read', subject, unit, den, loNum, hiNum, ticks }
}

export function parseAngleMeasurePrompt(question: string): ParsedAnglePrompt | null {
  const tag = question.match(/\[protractor:(\d+),(\d+)\]/i)
  if (tag) {
    const first = Number(tag[1])
    const second = Number(tag[2])
    return {
      mode: 'protractor',
      a: Math.min(first, second),
      b: Math.max(first, second),
    }
  }
  const low = question.toLowerCase()
  const sketch = low.match(/sketch an angle of (\d+) degrees/)
  if (sketch) {
    return {
      mode: 'sketch',
      a: 0,
      b: 0,
      target: Number(sketch[1]),
    }
  }
  const prot = low.match(/points to (\d+) degrees and the other ray points to (\d+) degrees/)
  if (prot) {
    const first = Number(prot[1])
    const second = Number(prot[2])
    return {
      mode: 'protractor',
      a: Math.min(first, second),
      b: Math.max(first, second),
    }
  }
  if (low.includes('sit side by side')) {
    const nums = (low.match(/(\d+)\s*degrees?/g) || []).map(s => Number(s.replace(/\D+/g, '')))
    if (nums.length >= 2) {
      return { mode: 'combine', a: nums[0], b: nums[1] }
    }
  }
  if (low.includes('90-degree right angle')) {
    const m = low.match(/one part measures (\d+) degrees/)
    if (m) return { mode: 'missing', a: Number(m[1]), b: 0, whole: 90 }
  }
  if (low.includes('180-degree straight angle')) {
    const m = low.match(/one part measures (\d+) degrees/)
    if (m) return { mode: 'missing', a: Number(m[1]), b: 0, whole: 180 }
  }
  if (low.includes('combined angle measures') || low.includes('larger angle measuring')) {
    const nums = (low.match(/(\d+)\s*degrees?/g) || []).map(s => Number(s.replace(/\D+/g, '')))
    if (nums.length >= 2) {
      return { mode: 'missing', a: nums[1], b: 0, whole: nums[0] }
    }
  }
  return null
}

// True when the interactive visual itself captures the learner's response
// (making a line plot or sketching an angle on the protractor), so the text
// box is hidden and the learner must use the instrument before pressing Check.
export function isSlice2InteractiveSubmission(conceptId: string, question: string): boolean {
  if (conceptId === 'stat.data.line_plot') {
    return /^Make a line plot \(/i.test(question)
  }
  if (conceptId === 'geo.basic.angle_measure') {
    return /sketch an angle of \d+ degrees/i.test(question)
  }
  return false
}

function HundredGridSVG({ shadedTenths, shadedHundredths, label }: {
  shadedTenths: number
  shadedHundredths: number
  label: string
}) {
  const totalCells = Math.min(100, shadedTenths * 10 + shadedHundredths)
  const tenthsCells = Math.min(100, shadedTenths * 10)
  const cells: ReactElement[] = []
  for (let col = 0; col < 10; col++) {
    for (let row = 0; row < 10; row++) {
      const idx = col * 10 + row
      let fill = '#0f1a33'
      if (idx < tenthsCells) {
        fill = 'rgba(59, 130, 246, 0.55)'
      } else if (idx < totalCells) {
        fill = 'rgba(245, 158, 11, 0.65)'
      }
      cells.push(
        <rect
          key={idx}
          x={col * 14}
          y={row * 14}
          width={14}
          height={14}
          fill={fill}
          stroke="#274066"
          strokeWidth={0.8}
        />,
      )
    }
  }
  return (
    <div className="flex flex-col items-center">
      <svg
        viewBox="0 0 144 144"
        className="w-[144px] h-[144px]"
        role="img"
        aria-label={label}
      >
        <g transform="translate(2,2)">
          {cells}
          <rect x={0} y={0} width={140} height={140} fill="none" stroke="#60a5fa" strokeWidth={1.5} />
        </g>
      </svg>
    </div>
  )
}

function HundredGridWorkbench({ question, locked, disabled, fadeReference, visualDraft, onVisualDraftChange }: {
  question: string
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
  visualDraft?: Grade4VisualDraft
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
}) {
  // Neutral initial state (0 shaded) unless restoring a tentative bookmark draft;
  // computed numerals are deferred until feedback (locked) so the grid never
  // prints converted fractions or sums before Check.
  const [grid, setGrid] = useState<{ tenths: number; hundredths: number; showSecondWhole: boolean }>(() => {
    const init = sanitizeHundredGridDraft(visualDraft)
    return {
      tenths: init?.tenths ?? 0,
      hundredths: init?.hundredths ?? 0,
      showSecondWhole: init?.show_second_whole ?? false,
    }
  })
  const gridRef = useRef(grid)
  gridRef.current = grid

  // Guard against older saved bookmarks exceeding the 2-whole (200/100) grid capacity
  // (e.g. legacy 29/10 -> 290/100 or 590/100 -> 59/10): let them grade/resume without
  // rendering an impossible 2-grid workbench.
  if (questionExceedsTwoWholes(question)) {
    return null
  }

  const { tenths, hundredths, showSecondWhole } = grid
  const maxTotal = showSecondWhole ? 200 : 100
  const totalShaded = tenths * 10 + hundredths

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-grid-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Picture the 10-by-10 hundred-grid mentally: each tenth column equals 10 hundredths squares.
        </p>
      </div>
    )
  }

  if (locked) {
    return (
      <div className="mt-3 rounded-lg border border-[#2c4a40] bg-[#0e201c] p-3" data-testid="slice2-grid-proof">
        <p className="font-mono text-[11px] text-[#8be6c4]">
          {totalShaded > 0
            ? `Hundred-grid check: your sketch shaded ${tenths} ${tenths === 1 ? 'tenth' : 'tenths'} (${tenths * 10}/100) + ${hundredths}/100 = ${totalShaded}/100.`
            : 'Hundred-grid check: 1 tenth column = 10 hundredths squares (keep denominator 100 when combining tenths and hundredths).'}
        </p>
      </div>
    )
  }

  const firstTenths = Math.min(10, tenths)
  const firstRemSlots = 100 - firstTenths * 10
  const firstHundredths = Math.min(firstRemSlots, hundredths)
  const secondTenths = Math.max(0, tenths - 10)
  const secondHundredths = Math.max(0, hundredths - firstHundredths)

  const commitGrid = (
    updater: (cur: { tenths: number; hundredths: number; showSecondWhole: boolean }) => {
      tenths: number
      hundredths: number
      showSecondWhole: boolean
    },
  ) => {
    const cur = gridRef.current
    const next = updater(cur)
    if (
      next.tenths === cur.tenths &&
      next.hundredths === cur.hundredths &&
      next.showSecondWhole === cur.showSecondWhole
    ) {
      return
    }
    gridRef.current = next
    setGrid(next)
    onVisualDraftChange?.(
      sanitizeHundredGridDraft({
        tenths: next.tenths,
        hundredths: next.hundredths,
        show_second_whole: next.showSecondWhole,
      }),
    )
  }

  const toggleSecondWhole = () => {
    commitGrid(cur => {
      if (cur.showSecondWhole) {
        const clampedTenths = Math.min(10, cur.tenths)
        const clampedHundredths = Math.min(100 - clampedTenths * 10, cur.hundredths)
        return { tenths: clampedTenths, hundredths: clampedHundredths, showSecondWhole: false }
      }
      return { ...cur, showSecondWhole: true }
    })
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-grid-workbench">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
          10-by-10 hundred-grid (sketch tenths and hundredths)
        </p>
        <button
          type="button"
          disabled={disabled}
          onClick={toggleSecondWhole}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 py-1 font-mono text-[11px] text-[#cbd5e1] hover:border-[#60a5fa]"
          data-testid="slice2-grid-second-whole"
        >
          {showSecondWhole ? 'Hide 2nd whole' : 'Add 2nd whole'}
        </button>
      </div>

      <div className="mt-2 flex flex-wrap justify-center gap-3">
        <HundredGridSVG
          shadedTenths={firstTenths}
          shadedHundredths={firstHundredths}
          label="First 10-by-10 hundred-grid sketch"
        />
        {showSecondWhole && (
          <HundredGridSVG
            shadedTenths={secondTenths}
            shadedHundredths={secondHundredths}
            label="Second 10-by-10 hundred-grid sketch"
          />
        )}
      </div>

      <p className="mt-2 text-center font-mono text-[11px] text-[#9bb6de]" data-testid="slice2-grid-caption">
        Shade blue tenth columns or amber hundredth squares, then count your shaded total.
      </p>

      <div className="mt-2 flex flex-wrap justify-center gap-1.5">
        <button
          type="button"
          disabled={disabled || totalShaded + 10 > maxTotal}
          onClick={() => commitGrid(cur => {
            const max = cur.showSecondWhole ? 200 : 100
            return cur.tenths * 10 + cur.hundredths + 10 <= max ? { ...cur, tenths: cur.tenths + 1 } : cur
          })}
          className="min-h-[44px] rounded border border-[#3b82f6] bg-[#102042] px-2.5 font-mono text-[11px] text-[#93c5fd] disabled:opacity-40"
        >
          +1 tenth
        </button>
        <button
          type="button"
          disabled={disabled || tenths <= 0}
          onClick={() => commitGrid(cur => ({ ...cur, tenths: Math.max(0, cur.tenths - 1) }))}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#cbd5e1] disabled:opacity-40"
        >
          −1 tenth
        </button>
        <button
          type="button"
          disabled={disabled || totalShaded + 1 > maxTotal}
          onClick={() => commitGrid(cur => {
            const max = cur.showSecondWhole ? 200 : 100
            return cur.tenths * 10 + cur.hundredths + 1 <= max ? { ...cur, hundredths: cur.hundredths + 1 } : cur
          })}
          className="min-h-[44px] rounded border border-[#f59e0b] bg-[#2a2010] px-2.5 font-mono text-[11px] text-[#fde68a] disabled:opacity-40"
        >
          +1 hundredth
        </button>
        <button
          type="button"
          disabled={disabled || hundredths <= 0}
          onClick={() => commitGrid(cur => ({ ...cur, hundredths: Math.max(0, cur.hundredths - 1) }))}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#cbd5e1] disabled:opacity-40"
        >
          −1 hundredth
        </button>
        <button
          type="button"
          disabled={disabled || totalShaded === 0}
          onClick={() => commitGrid(cur => ({ ...cur, tenths: 0, hundredths: 0 }))}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#94a3b8] disabled:opacity-40"
        >
          Clear
        </button>
      </div>
    </div>
  )
}

function serializePlotCounts(ticks: { num: number; label: string }[], counts: Record<number, number>): string {
  const parts: string[] = []
  for (const t of ticks) {
    const c = counts[t.num] ?? 0
    if (c > 0) parts.push(`${t.label}:${c}`)
  }
  return parts.join(', ')
}

function hydratePlotCounts(value: string | undefined, den: number): Record<number, number> {
  const out: Record<number, number> = {}
  if (!value) return out
  for (const part of value.split(',')) {
    const kv = part.split(':')
    if (kv.length !== 2) continue
    const num = parseFracToNum(kv[0], den)
    const cnt = Number(kv[1].trim())
    if (num !== null && Number.isInteger(cnt) && cnt > 0) {
      out[num] = Math.min(4, cnt)
    }
  }
  return out
}

// Keep the whole part beside its fraction, even with nine ticks on a phone.
// The enclosing tick already exposes its full value and units to assistive tech.
function PlotTickLabel({ label, cx, axisY, selected }: {
  label: string
  cx: number
  axisY: number
  selected: boolean
}) {
  const [first, second] = label.split(' ')
  const [numerator, denominator] = (second ?? first).split('/')
  const fractionX = second ? cx + 6 : cx
  const color = selected ? '#fde68a' : '#cbd5e1'
  return (
    <g aria-hidden="true" fill={color} fontFamily="ui-monospace, monospace" fontSize={15} textAnchor="middle">
      {(!denominator || second) && <text x={second ? cx - 9 : cx} y={axisY + 31}>{first}</text>}
      {denominator && (
        <>
          <text x={fractionX} y={axisY + 21}>{numerator}</text>
          <line x1={fractionX - 6} x2={fractionX + 6} y1={axisY + 24} y2={axisY + 24} stroke={color} strokeWidth={1.4} />
          <text x={fractionX} y={axisY + 39}>{denominator}</text>
        </>
      )}
    </g>
  )
}

function LinePlotBuilder({ parsed, value, onAnswerChange, locked, disabled }: {
  parsed: ParsedLinePlot
  value?: string
  onAnswerChange?: (val: string) => void
  locked: boolean
  disabled?: boolean
}) {
  const [counts, setCounts] = useState<Record<number, number>>(() => hydratePlotCounts(value, parsed.den))
  const [selectedTick, setSelectedTick] = useState<number | null>(null)
  const [choosingRemoval, setChoosingRemoval] = useState(false)
  const count = parsed.ticks.length
  const padX = 24
  const width = 340
  const stepX = count > 1 ? (width - padX * 2) / (count - 1) : 0
  const axisY = 128
  const interactive = !locked && !disabled

  const updateCounts = (next: Record<number, number>) => {
    setCounts(next)
    onAnswerChange?.(serializePlotCounts(parsed.ticks, next))
  }

  const removeAt = (tick: number) => {
    if (!interactive || !counts[tick]) return
    const next = { ...counts, [tick]: counts[tick] - 1 }
    if (next[tick] === 0) delete next[tick]
    setChoosingRemoval(false)
    setSelectedTick(tick)
    updateCounts(next)
  }

  const editColumn = (tick: number) => {
    if (!interactive) return
    if (choosingRemoval) return removeAt(tick)
    setSelectedTick(tick)
    const cur = counts[tick] ?? 0
    if (cur >= 4) return
    updateCounts({ ...counts, [tick]: cur + 1 })
  }

  const clearPlot = () => {
    if (!interactive) return
    setChoosingRemoval(false)
    setSelectedTick(null)
    updateCounts({})
  }

  const totalPlaced = Object.values(counts).reduce((acc, c) => acc + c, 0)
  const activeTick = selectedTick !== null ? parsed.ticks.find(t => t.num === selectedTick) ?? null : null
  const activeCount = selectedTick !== null ? (counts[selectedTick] ?? 0) : 0

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-lineplot-builder">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {parsed.subject} ({parsed.unit}) — {locked ? 'your plotted marks' : choosingRemoval ? 'tap a mark to remove it' : 'tap a tick column to place an X'}
      </p>

      <div className="mt-2 flex justify-center">
        <svg
          viewBox="0 0 340 180"
          className="w-full max-w-[340px]"
          role="img"
          aria-label={locked
            ? `Your line plot for ${parsed.subject} in ${parsed.unit}. ${parsed.ticks.filter(t => counts[t.num]).map(t => `${t.label}: ${counts[t.num]} ${counts[t.num] === 1 ? 'mark' : 'marks'}`).join(', ') || 'No marks'}`
            : `Interactive line plot builder for ${parsed.subject} in ${parsed.unit}`}
        >
          <rect x={0} y={0} width={340} height={180} rx={8} fill="#0b1328" />
          <line x1={padX - 8} y1={axisY} x2={width - padX + 8} y2={axisY} stroke="#60a5fa" strokeWidth={2} />

          {parsed.ticks.map((t, idx) => {
            const cx = padX + idx * stepX
            const isSel = selectedTick === t.num
            const marks = counts[t.num] ?? 0
            return (
              <g
                key={t.num}
                role={locked ? undefined : 'button'}
                tabIndex={locked ? undefined : interactive ? 0 : -1}
                aria-label={locked ? undefined : `${choosingRemoval ? 'Remove' : 'Add'} X at ${t.label} ${parsed.unit}`}
                aria-disabled={locked ? undefined : !interactive || (choosingRemoval && !marks)}
                onClick={() => editColumn(t.num)}
                onKeyDown={e => {
                  if (interactive && (e.key === 'Enter' || e.key === ' ')) {
                    e.preventDefault()
                    editColumn(t.num)
                  }
                }}
                style={{ cursor: interactive ? 'pointer' : 'default' }}
                data-testid={`lineplot-build-col-${t.num}`}
              >
                <rect
                  x={cx - stepX / 2 + 1}
                  y={10}
                  width={Math.max(24, stepX - 2)}
                  height={164}
                  rx={4}
                  fill={isSel ? 'rgba(96, 165, 250, 0.16)' : 'transparent'}
                  stroke={isSel ? '#60a5fa' : 'transparent'}
                  strokeWidth={1}
                />
                <line x1={cx} y1={axisY - 5} x2={cx} y2={axisY + 5} stroke="#93c5fd" strokeWidth={1.6} />
                {Array.from({ length: marks }, (_, k) => (
                  <text
                    key={k}
                    x={cx}
                    y={axisY - 14 - k * 24}
                    textAnchor="middle"
                    fill={isSel ? '#fde68a' : '#fbbf24'}
                    fontSize={18}
                    fontWeight={800}
                    fontFamily="system-ui, sans-serif"
                  >
                    X
                  </text>
                ))}
                <PlotTickLabel label={t.label} cx={cx} axisY={axisY} selected={isSel} />
              </g>
            )
          })}
        </svg>
      </div>

      {interactive && (
        <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
          <p className="font-mono text-[11px] text-[#cbd5e1]" data-testid="slice2-lineplot-build-status" aria-live="polite">
            {choosingRemoval
              ? 'Choose a column to remove one X.'
              : activeTick
              ? `Column ${activeTick.label}: ${activeCount} ${activeCount === 1 ? 'X' : 'Xs'} (${totalPlaced} total placed)`
              : `Placed ${totalPlaced} ${totalPlaced === 1 ? 'X' : 'Xs'} — tap any tick column to add an X.`}
          </p>
          <div className="flex flex-wrap gap-1.5">
            <button
              type="button"
              disabled={totalPlaced === 0}
              onClick={() => {
                // A restored plot has marks but no selected column. Never
                // guess which mark to undo or add a mark to select it.
                if (selectedTick !== null && activeCount > 0) removeAt(selectedTick)
                else setChoosingRemoval(!choosingRemoval)
              }}
              className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#cbd5e1] disabled:opacity-40"
            >
              {choosingRemoval ? 'Cancel removal' : 'Remove 1 X'}
            </button>
            <button
              type="button"
              disabled={totalPlaced === 0}
              onClick={clearPlot}
              className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#94a3b8] disabled:opacity-40"
            >
              Clear plot
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

function LinePlotWorkbench({ parsed, disabled, hideCountReadout }: {
  parsed: ParsedLinePlot
  disabled?: boolean
  hideCountReadout?: boolean
}) {
  const [selectedTick, setSelectedTick] = useState<number | null>(null)
  const count = parsed.ticks.length
  const padX = 24
  const width = 340
  const stepX = count > 1 ? (width - padX * 2) / (count - 1) : 0
  const axisY = 128

  const activeTick = selectedTick !== null ? parsed.ticks.find(t => t.num === selectedTick) ?? null : null

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-lineplot-workbench">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {parsed.subject} ({parsed.unit}) — tap a column to inspect its X-marks
      </p>

      <div className="mt-2 flex justify-center">
        <svg
          viewBox="0 0 340 180"
          className="w-full max-w-[340px]"
          role="img"
          aria-label={`Line plot of ${parsed.subject} in ${parsed.unit} from ${parsed.ticks[0]?.label} to ${parsed.ticks[count - 1]?.label}`}
        >
          <rect x={0} y={0} width={340} height={180} rx={8} fill="#0b1328" />
          <line x1={padX - 8} y1={axisY} x2={width - padX + 8} y2={axisY} stroke="#60a5fa" strokeWidth={2} />

          {parsed.ticks.map((t, idx) => {
            const cx = padX + idx * stepX
            const isSel = selectedTick === t.num
            return (
              <g
                key={t.num}
                role="button"
                tabIndex={disabled ? -1 : 0}
                aria-label={`Inspect ${t.label} ${parsed.unit}`}
                onClick={() => !disabled && setSelectedTick(prev => (prev === t.num ? null : t.num))}
                onKeyDown={e => {
                  if (!disabled && (e.key === 'Enter' || e.key === ' ')) {
                    e.preventDefault()
                    setSelectedTick(prev => (prev === t.num ? null : t.num))
                  }
                }}
                style={{ cursor: disabled ? 'default' : 'pointer' }}
                data-testid={`lineplot-col-${t.num}`}
              >
                <rect
                  x={cx - stepX / 2 + 1}
                  y={10}
                  width={Math.max(24, stepX - 2)}
                  height={164}
                  rx={4}
                  fill={isSel ? 'rgba(96, 165, 250, 0.16)' : 'transparent'}
                  stroke={isSel ? '#60a5fa' : 'transparent'}
                  strokeWidth={1}
                />
                <line x1={cx} y1={axisY - 5} x2={cx} y2={axisY + 5} stroke="#93c5fd" strokeWidth={1.6} />
                {Array.from({ length: t.count }, (_, k) => (
                  <text
                    key={k}
                    x={cx}
                    y={axisY - 14 - k * 24}
                    textAnchor="middle"
                    fill={isSel ? '#fde68a' : '#fbbf24'}
                    fontSize={18}
                    fontWeight={800}
                    fontFamily="system-ui, sans-serif"
                  >
                    X
                  </text>
                ))}
                <PlotTickLabel label={t.label} cx={cx} axisY={axisY} selected={isSel} />
              </g>
            )
          })}
        </svg>
      </div>

      <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
        <p className="font-mono text-[11px] text-[#cbd5e1]" data-testid="slice2-lineplot-readout">
          {activeTick
            ? hideCountReadout
              ? `Selected: ${activeTick.label} ${parsed.unit}`
              : `Selected: ${activeTick.label} ${parsed.unit} — ${activeTick.count} ${activeTick.count === 1 ? 'X-mark' : 'X-marks'}`
            : 'Tap any tick column above to inspect one stack at a time.'}
        </p>
        {activeTick && (
          <button
            type="button"
            disabled={disabled}
            onClick={() => setSelectedTick(null)}
            className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#94a3b8]"
          >
            Clear selection
          </button>
        )}
      </div>
    </div>
  )
}

function polarPoint(cx: number, cy: number, r: number, degCCW: number): { x: number; y: number } {
  const rad = (degCCW * Math.PI) / 180
  return {
    x: cx + r * Math.cos(rad),
    y: cy - r * Math.sin(rad),
  }
}

function buildProtractorTicks(cx: number, cy: number, protR: number, rot: number): ReactElement[] {
  const ticks: ReactElement[] = []
  for (let d = 0; d <= 180; d += 5) {
    const worldDeg = d + rot
    const isMajor = d % 10 === 0
    const innerR = isMajor ? protR - 12 : protR - 6
    const p1 = polarPoint(cx, cy, innerR, worldDeg)
    const p2 = polarPoint(cx, cy, protR, worldDeg)
    ticks.push(
      <line
        key={`t-${d}`}
        x1={p1.x}
        y1={p1.y}
        x2={p2.x}
        y2={p2.y}
        stroke={isMajor ? '#93c5fd' : '#476594'}
        strokeWidth={isMajor ? 1.4 : 0.9}
      />,
    )
    if (d % 20 === 0) {
      const labelDeg = d === 0 ? worldDeg + 8 : d === 180 ? worldDeg - 8 : worldDeg
      const lp = polarPoint(cx, cy, protR - 22, labelDeg)
      ticks.push(
        <text
          key={`l-${d}`}
          x={lp.x}
          y={lp.y + 3.5}
          textAnchor="middle"
          fill="#cbd5e1"
          fontFamily="ui-monospace, monospace"
          fontSize={9.5}
          fontWeight={600}
        >
          {d}
        </text>,
      )
    }
  }
  return ticks
}

function ProtractorSketchWorkbench({ target, value, onAnswerChange, locked, disabled }: {
  target: number
  value?: string
  onAnswerChange?: (val: string) => void
  locked: boolean
  disabled?: boolean
}) {
  // Start movable ray on the opposite side of 90 deg so the learner cannot count
  // clicks from 0 deg and must visually read the protractor tick marks.
  const initialStart = target >= 90 ? 20 : 140
  const parsedVal = value && /^\d+$/.test(value.trim()) ? Number(value.trim()) : null
  const [rayDeg, setRayDeg] = useState<number>(parsedVal ?? initialStart)
  const rayDegRef = useRef<number>(rayDeg)
  rayDegRef.current = rayDeg
  const [moved, setMoved] = useState<boolean>(parsedVal !== null)
  const [announceLive, setAnnounceLive] = useState<boolean>(false)

  const cx = 170
  const cy = 156
  const protR = 104
  const rayR = 118
  const baseStart = polarPoint(cx, cy, protR, 0)
  const baseEnd = polarPoint(cx, cy, protR, 180)
  const arcPath = `M ${baseStart.x} ${baseStart.y} A ${protR} ${protR} 0 0 0 ${baseEnd.x} ${baseEnd.y} Z`
  const pFixed = polarPoint(cx, cy, rayR, 0)
  const pMove = polarPoint(cx, cy, rayR, rayDeg)
  const ticks = buildProtractorTicks(cx, cy, protR, 0)

  const setAngle = (next: number, viaButton: boolean) => {
    const clamped = Math.max(5, Math.min(175, Math.round(next / 5) * 5))
    rayDegRef.current = clamped
    setRayDeg(clamped)
    setMoved(true)
    setAnnounceLive(viaButton)
    onAnswerChange?.(String(clamped))
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-protractor-sketch">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {locked ? 'Your sketch' : 'Sketch on the protractor — align the yellow ray with the requested degree mark'}
      </p>

      <div className="mt-2 flex justify-center">
        <svg
          viewBox="0 0 340 192"
          className="w-full max-w-[340px]"
          role="img"
          aria-label={locked
            ? `Your sketch with the yellow ray at ${rayDeg} degrees`
            : 'Interactive protractor for sketching an angle with one fixed ray at 0 degrees and one movable yellow ray'}
        >
          <rect x={0} y={0} width={340} height={192} rx={8} fill="#0b1328" />
          <path d={arcPath} fill="rgba(59, 130, 246, 0.14)" stroke="#60a5fa" strokeWidth={1.6} />
          {ticks}
          {/* Fixed 0-degree ray */}
          <line x1={cx} y1={cy} x2={pFixed.x} y2={pFixed.y} stroke="#38bdf8" strokeWidth={3} strokeLinecap="round" />
          {/* Movable ray */}
          <line x1={cx} y1={cy} x2={pMove.x} y2={pMove.y} stroke="#fbbf24" strokeWidth={3.2} strokeLinecap="round" />
          <circle cx={cx} cy={cy} r={4.5} fill="#fde68a" />
        </svg>
      </div>

      {locked ? (
        <p className="mt-2 text-center font-mono text-[11px] text-[#8be6c4]" data-testid="slice2-sketch-proof">
          Sketched ray position: {rayDeg}°
        </p>
      ) : (
        <>
          <p className="mt-1 text-center font-mono text-[11px] text-[#9bb6de]" data-testid="slice2-sketch-caption">
            {moved
              ? 'Read the protractor tick directly under the yellow ray, then press Check.'
              : 'Move the yellow ray along the protractor scale to sketch the angle.'}
          </p>

          <div className="mt-2 flex items-center gap-2">
            <label htmlFor="protractor-sketch-slider" className="sr-only">Move yellow ray on protractor</label>
            <input
              id="protractor-sketch-slider"
              type="range"
              min={5}
              max={175}
              step={5}
              value={rayDeg}
              aria-valuetext={`${rayDeg} degrees`}
              disabled={disabled}
              onChange={e => setAngle(Number(e.target.value), false)}
              aria-label="Move yellow ray on protractor"
              className="w-full accent-[#fbbf24]"
            />
          </div>

          <p className="sr-only" role="status" aria-live="polite" aria-atomic="true" data-testid="slice2-sketch-live">
            {announceLive ? `${rayDeg} degrees` : ''}
          </p>

          <div className="mt-2 flex flex-wrap justify-center gap-1.5">
            {[-15, -5, 5, 15].map(delta => (
              <button
                key={delta}
                type="button"
                disabled={disabled || rayDeg + delta < 5 || rayDeg + delta > 175}
                onClick={() => setAngle(rayDegRef.current + delta, true)}
                className="min-h-[44px] min-w-[48px] rounded border border-[#334155] bg-[#0d1428] px-2 font-mono text-[11px] text-[#cbd5e1] hover:border-[#fbbf24] disabled:opacity-40"
              >
                {delta > 0 ? `+${delta}°` : `${delta}°`}
              </button>
            ))}
          </div>
        </>
      )}
    </div>
  )
}

function protractorScaleMark(rayWorld: number, rot: number): number | null {
  const rel = ((rayWorld - rot) % 360 + 360) % 360
  return rel <= 180 ? rel : null
}

function formatRayScaleMark(label: string, mark: number | null): string {
  if (mark === null) return `${label} off scale`
  if (mark === 0) return `${label} at 0° mark (aligned)`
  return `${label} at ${mark}° mark`
}

function describeProtractorScale(rot: number, rayA: number, rayB: number): string {
  const markA = protractorScaleMark(rayA, rot)
  const markB = protractorScaleMark(rayB, rot)
  return `Protractor at ${rot}°, ${formatRayScaleMark('first ray', markA)}, ${formatRayScaleMark('second ray', markB)}`
}

export function sanitizeMeasureDraft(question: string, draft?: Partial<Grade4VisualDraft> | null): Grade4VisualDraft | undefined {
  const rotation = draft?.protractor_rotation
  if (!Number.isInteger(rotation) || !rotation || rotation < 0 || rotation > 180 || rotation % 5 !== 0) return undefined
  if (parseAngleMeasurePrompt(question)?.mode !== 'protractor') return undefined
  return { protractor_rotation: rotation }
}

function ProtractorWorkbench({ parsed, locked, disabled, fadeReference, instrumentOnly, cueOnly, rotation, onVisualDraftChange }: {
  parsed: ParsedAnglePrompt
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
  instrumentOnly?: boolean
  cueOnly?: boolean
  rotation?: number
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
}) {
  const [rot, setRot] = useState(rotation ?? 0)
  const rotationRef = useRef(rot)
  const [announceLive, setAnnounceLive] = useState(false)

  function rotate(next: number, announce: boolean) {
    if (disabled || locked) return
    const angle = Math.max(0, Math.min(180, next))
    rotationRef.current = angle
    setRot(angle)
    setAnnounceLive(announce)
    onVisualDraftChange?.(angle ? { protractor_rotation: angle } : undefined)
  }

  if (instrumentOnly && (locked || parsed.mode !== 'protractor')) {
    return null
  }

  if (!locked && fadeReference && parsed.mode !== 'protractor') {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-angle-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Picture the angle parts around the vertex: add side-by-side parts, or subtract a known part from the whole angle.
        </p>
      </div>
    )
  }

  if (locked && parsed.mode !== 'protractor') {
    return (
      <div className="mt-3 rounded-lg border border-[#2c4a40] bg-[#0e201c] p-3" data-testid="slice2-angle-proof">
        <p className="font-mono text-[11px] text-[#8be6c4]">
          {parsed.mode === 'combine'
            ? 'Angle check: non-overlapping adjacent parts add together.'
            : 'Angle check: subtract the known part from the whole angle.'}
        </p>
      </div>
    )
  }

  const cx = 170
  const cy = parsed.mode === 'protractor' ? 140 : 170

  if (parsed.mode === 'protractor') {
    const rayR = 118
    const pA = polarPoint(cx, cy, rayR, parsed.a)
    const pB = polarPoint(cx, cy, rayR, parsed.b)
    const protR = 104
    const displayRot = locked ? 0 : rot
    const ticks = buildProtractorTicks(cx, cy, protR, displayRot)

    const baseStart = polarPoint(cx, cy, protR, displayRot)
    const baseEnd = polarPoint(cx, cy, protR, displayRot + 180)
    const arcPath = `M ${baseStart.x} ${baseStart.y} A ${protR} ${protR} 0 0 0 ${baseEnd.x} ${baseEnd.y} Z`
    const scaleReading = describeProtractorScale(displayRot, parsed.a, parsed.b)

    const diagram = (
      <div className="mt-2 flex justify-center">
        <svg
          viewBox="0 0 340 252"
          className="w-full max-w-[340px]"
          role="img"
          aria-label={locked ? scaleReading : 'Interactive protractor showing two unlabeled angle rays to measure'}
        >
          <rect x={0} y={0} width={340} height={252} rx={8} fill="#0b1328" />
          <line x1={26} y1={cy} x2={314} y2={cy} stroke="#1f3154" strokeWidth={1} strokeDasharray="3 3" />
          <path d={arcPath} fill="rgba(59, 130, 246, 0.14)" stroke="#60a5fa" strokeWidth={1.6} />
          {ticks}
          <line x1={cx} y1={cy} x2={pA.x} y2={pA.y} stroke="#fbbf24" strokeWidth={3} strokeLinecap="round" />
          <line x1={cx} y1={cy} x2={pB.x} y2={pB.y} stroke="#fbbf24" strokeWidth={3} strokeLinecap="round" />
          <circle cx={cx} cy={cy} r={4.5} fill="#fde68a" />
        </svg>
      </div>
    )
    if (locked) {
      return (
        <div className="mt-3 rounded-lg border border-[#2c4a40] bg-[#0e201c] p-3" data-testid="slice2-angle-proof">
          <p className="text-sm text-[#8be6c4]">Check both marks with the protractor back at 0°.</p>
          {diagram}
        </div>
      )
    }

    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-protractor-workbench"
        role="group" aria-label={cueOnly ? 'Check your earlier measurement' : 'Measure this angle'}>
        <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
          {cueOnly ? 'Look again at your checked angle' : 'Interactive protractor — align 0° with a ray or read both scale marks'}
        </p>

        {diagram}

        <p className="mt-1 text-center font-mono text-[11px] text-[#9bb6de]" data-testid="slice2-protractor-caption">
          Rotate the protractor to line up 0° with the first ray on the right (so both rays sit inside the scale), then read the other ray on the scale.
        </p>

        <div className="mt-2 flex items-center gap-2">
          <input
            id={cueOnly ? undefined : 'protractor-slider'}
            type="range"
            min={0}
            max={180}
            step={5}
            value={rot}
            aria-valuetext={scaleReading}
            disabled={disabled}
            onChange={e => rotate(Number(e.target.value), false)}
            aria-label={cueOnly ? 'Rotate protractor for the checked angle' : 'Rotate protractor'}
            className="w-full accent-[#60a5fa]"
          />
        </div>

        <p className="sr-only" role="status" aria-live="polite" aria-atomic="true" data-testid="slice2-protractor-live">
          {announceLive ? scaleReading : ''}
        </p>

        <div className="mt-2 flex flex-wrap justify-center gap-1.5">
          {[-15, -5, 5, 15].map(delta => (
            <button
              key={delta}
              type="button"
              disabled={disabled || rot + delta < 0 || rot + delta > 180}
              onClick={() => rotate(rotationRef.current + delta, true)}
              className="min-h-[44px] min-w-[48px] rounded border border-[#334155] bg-[#0d1428] px-2 font-mono text-[11px] text-[#cbd5e1] hover:border-[#60a5fa] disabled:opacity-40"
            >
              {delta > 0 ? `+${delta}°` : `${delta}°`}
            </button>
          ))}
          <button
            type="button"
            disabled={disabled || rot === 0}
            onClick={() => rotate(0, true)}
            className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#94a3b8] disabled:opacity-40"
          >
            Reset 0°
          </button>
        </div>
      </div>
    )
  }

  // True-scale proportional wedge sketch for KP 2 (combine) and KP 3 (missing part)
  const rayLen = 110
  const totalDeg = parsed.mode === 'combine' ? Math.min(180, parsed.a + parsed.b) : (parsed.whole ?? 90)
  const midDeg = parsed.a
  const p0 = polarPoint(cx, cy, rayLen, 0)
  const pMid = polarPoint(cx, cy, rayLen, midDeg)
  const pEnd = polarPoint(cx, cy, rayLen, totalDeg)
  const lbl1 = polarPoint(cx, cy, 62, midDeg / 2)
  const lbl2 = polarPoint(cx, cy, 62, midDeg + (totalDeg - midDeg) / 2)

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-angle-wedge">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {parsed.mode === 'combine'
          ? 'Adjacent angle sketch (two non-overlapping parts)'
          : `Split angle sketch (whole angle = ${totalDeg}°)`}
      </p>
      <div className="mt-2 flex justify-center">
        <svg
          viewBox="0 0 340 190"
          className="w-full max-w-[340px]"
          role="img"
          aria-label={
            parsed.mode === 'combine'
              ? `Two adjacent non-overlapping angles of ${parsed.a} degrees and ${parsed.b} degrees`
              : `A ${totalDeg}-degree angle split into a ${parsed.a}-degree part and an unknown part`
          }
        >
          <rect x={0} y={0} width={340} height={190} rx={8} fill="#0b1328" />
          {totalDeg === 90 && (
            <path d={`M ${cx + 16} ${cy} L ${cx + 16} ${cy - 16} L ${cx} ${cy - 16}`} fill="none" stroke="#8be6c4" strokeWidth={1.6} />
          )}
          <line x1={cx} y1={cy} x2={p0.x} y2={p0.y} stroke="#60a5fa" strokeWidth={2.5} strokeLinecap="round" />
          <line x1={cx} y1={cy} x2={pMid.x} y2={pMid.y} stroke="#fbbf24" strokeWidth={2.5} strokeLinecap="round" />
          <line x1={cx} y1={cy} x2={pEnd.x} y2={pEnd.y} stroke="#60a5fa" strokeWidth={2.5} strokeLinecap="round" />
          <circle cx={cx} cy={cy} r={4} fill="#e2ecff" />
          <text x={lbl1.x} y={lbl1.y + 4} textAnchor="middle" fill="#fde68a" fontFamily="ui-monospace, monospace" fontSize={12} fontWeight={700}>
            {parsed.a}°
          </text>
          <text x={lbl2.x} y={lbl2.y + 4} textAnchor="middle" fill="#93c5fd" fontFamily="ui-monospace, monospace" fontSize={12} fontWeight={700}>
            {parsed.mode === 'combine' ? `${parsed.b}°` : '?'}
          </text>
        </svg>
      </div>
    </div>
  )
}

function DecimalNumberLineVisual({ parsed, locked }: { parsed: ParsedDecimalNumberLine; locked: boolean }) {
  const W = 340
  const H = locked ? 112 : 90
  const LEFT = 32
  const RIGHT = 308
  const LINE_Y = locked ? 68 : 48
  const span = RIGHT - LEFT
  const xAt = (k: number) => LEFT + (k / 10) * span
  const targetX = xAt(parsed.steps)
  const scaleDesc = parsed.scale === 'tenths' ? '10 equal tenths' : '10 equal hundredths steps'
  const posDesc = parsed.scale === 'tenths'
    ? `at tick ${parsed.steps} past ${parsed.loLabel}`
    : `at ${parsed.steps} ${parsed.steps === 1 ? 'step' : 'steps'} past ${parsed.loLabel}`

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-decimal-number-line">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {locked
          ? `Decimal number line (${parsed.loLabel} to ${parsed.hiLabel}, ${scaleDesc})`
          : `Number line from ${parsed.loLabel} to ${parsed.hiLabel} (${scaleDesc})`}
      </p>
      <div className="mt-2 flex justify-center">
        <svg
          viewBox={`0 0 ${W} ${H}`}
          className="block h-auto w-full max-w-[340px]"
          role="img"
          aria-label={locked
            ? `Number line from ${parsed.loLabel} to ${parsed.hiLabel} split into ${scaleDesc} showing ${parsed.targetLabel} ${posDesc}`
            : `Number line from ${parsed.loLabel} to ${parsed.hiLabel} split into ${scaleDesc} with an unlabeled point marked ${posDesc}`}
        >
          <rect x={0} y={0} width={W} height={H} rx={8} fill="#0b1328" />
          <line x1={LEFT} y1={LINE_Y} x2={RIGHT} y2={LINE_Y} stroke="#8fb3e8" strokeWidth="2.5" strokeLinecap="round" />

          {locked && Array.from({ length: parsed.steps }, (_, i) => {
            const x1 = xAt(i)
            const x2 = xAt(i + 1)
            const midX = (x1 + x2) / 2
            return (
              <path
                key={i}
                d={`M ${x1} ${LINE_Y - 5} Q ${midX} ${LINE_Y - 22} ${x2} ${LINE_Y - 5}`}
                fill="none"
                stroke="#ffd479"
                strokeWidth="1.6"
                strokeDasharray="3 2"
              />
            )
          })}

          {Array.from({ length: 11 }, (_, k) => {
            const cx = xAt(k)
            const isEnd = k === 0 || k === 10
            const isMid = k === 5
            const isTarget = k === parsed.steps
            const halfH = isEnd ? 12 : isMid ? 9 : 6.5
            return (
              <g key={k}>
                <line
                  x1={cx}
                  y1={LINE_Y - halfH}
                  x2={cx}
                  y2={LINE_Y + halfH}
                  stroke={isTarget ? (locked ? '#7ee7c4' : '#ffd479') : '#8fb3e8'}
                  strokeWidth={isEnd || isTarget ? 2.4 : isMid ? 2 : 1.5}
                />
                {isEnd && (
                  <text x={cx} y={LINE_Y + 26} textAnchor="middle" fontSize="13" fontWeight="700" fill="#fff9ec" fontFamily="ui-monospace, monospace">
                    {k === 0 ? parsed.loLabel : parsed.hiLabel}
                  </text>
                )}
              </g>
            )
          })}

          <circle
            cx={targetX}
            cy={LINE_Y}
            r="6.5"
            fill={locked ? '#7ee7c4' : '#ffd479'}
            stroke="#0b1328"
            strokeWidth="2"
          />
          {!locked ? (
            <text x={targetX} y={LINE_Y - 14} textAnchor="middle" fontSize="13" fontWeight="700" fill="#ffd479" fontFamily="ui-monospace, monospace">
              ?
            </text>
          ) : (
            <text x={targetX} y={LINE_Y - 30} textAnchor="middle" fontSize="12.5" fontWeight="700" fill="#7ee7c4" fontFamily="ui-monospace, monospace">
              {parsed.targetLabel}
            </text>
          )}
        </svg>
      </div>
    </div>
  )
}

function gcdInt(a: number, b: number): number {
  let x = Math.abs(a)
  let y = Math.abs(b)
  while (y !== 0) {
    const t = x % y
    x = y
    y = t
  }
  return x || 1
}

function describeBarIntervals(value: number, step: number): string {
  const whole = Math.floor(value / step)
  const rem = value % step
  if (rem === 0) {
    return `${whole} ${whole === 1 ? 'grid interval' : 'grid intervals'}`
  }
  if (rem * 2 === step) {
    return whole === 0 ? 'half a grid interval' : `${whole} and a half grid intervals`
  }
  const g = gcdInt(rem, step)
  const rn = rem / g
  const rd = step / g
  return whole === 0 ? `${rn}/${rd} of a grid interval` : `${whole} and ${rn}/${rd} grid intervals`
}

function ScaledBarGraphVisual({ parsed, locked }: { parsed: ParsedScaledBarGraph; locked: boolean }) {
  const maxVal = Math.max(...parsed.bars.map(b => b.value), parsed.step * 2)
  const topTick = Math.ceil(maxVal / parsed.step) * parsed.step
  const width = 340
  const height = 196
  const left = 44
  const right = 324
  const top = 18
  const bottom = 158
  const plotW = right - left
  const plotH = bottom - top
  const gridTicks: number[] = []
  for (let v = 0; v <= topTick; v += parsed.step) {
    gridTicks.push(v)
  }
  const slotW = plotW / parsed.bars.length
  const barW = Math.min(44, slotW * 0.56)

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-scaled-bar-graph">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {`${parsed.title} (scale by ${parsed.step})`}
      </p>
      <div className="mt-2 flex justify-center">
        <svg
          viewBox={`0 0 ${width} ${height}`}
          className="w-full max-w-[340px]"
          role="img"
          aria-label={locked
            ? `Scaled bar graph of ${parsed.title} with scale by ${parsed.step}: ${parsed.bars.map(b => `${b.label} ${b.value}`).join(', ')}`
            : `Scaled bar graph of ${parsed.title} with scale by ${parsed.step} per grid interval: ${parsed.bars.map(b => `${b.label} reaches ${describeBarIntervals(b.value, parsed.step)}`).join(', ')}`}
        >
          <rect x={0} y={0} width={width} height={height} rx={8} fill="#0b1328" />
          {gridTicks.map(v => {
            const y = bottom - (v / topTick) * plotH
            return (
              <g key={v}>
                <line x1={left} y1={y} x2={right} y2={y} stroke={v === 0 ? '#60a5fa' : '#243a63'} strokeWidth={v === 0 ? 1.8 : 1} />
                <text x={left - 8} y={y + 4} textAnchor="end" fill="#cbd5e1" fontSize="10.5" fontFamily="ui-monospace, monospace">
                  {v}
                </text>
              </g>
            )
          })}
          <line x1={left} y1={top} x2={left} y2={bottom} stroke="#60a5fa" strokeWidth={1.8} />
          {parsed.bars.map((bar, idx) => {
            const cx = left + slotW * idx + slotW / 2
            const bh = (bar.value / topTick) * plotH
            const y = bottom - bh
            return (
              <g key={bar.label}>
                <rect x={cx - barW / 2} y={y} width={barW} height={bh} rx={3} fill="rgba(96, 165, 250, 0.58)" stroke="#9de9ff" strokeWidth={1.5} />
                <text x={cx} y={bottom + 18} textAnchor="middle" fill="#fff9ec" fontSize="11" fontWeight="600" fontFamily="ui-monospace, monospace">
                  {bar.label}
                </text>
              </g>
            )
          })}
        </svg>
      </div>
    </div>
  )
}

export default function Slice2PracticeVisual({
  conceptId,
  question,
  locked,
  disabled,
  fadeReference,
  instrumentOnly,
  cueOnly,
  value,
  onAnswerChange,
  visualDraft,
  onVisualDraftChange,
}: {
  conceptId: string
  question: string
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
  instrumentOnly?: boolean
  cueOnly?: boolean
  value?: string
  onAnswerChange?: (val: string) => void
  visualDraft?: Grade4VisualDraft
  onVisualDraftChange?: (draft: Grade4VisualDraft | undefined) => void
}) {
  if (conceptId === 'arith.dec.add') {
    if (instrumentOnly) return null
    return (
      <HundredGridWorkbench
        key={question}
        question={question}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
        visualDraft={visualDraft}
        onVisualDraftChange={onVisualDraftChange}
      />
    )
  }
  if (conceptId === 'arith.dec.intro') {
    const decLine = parseDecimalNumberLinePrompt(question)
    if (!decLine) return null
    return <DecimalNumberLineVisual key={question} parsed={decLine} locked={locked} />
  }
  if (conceptId === 'stat.data.line_plot') {
    const barParsed = parseScaledBarGraphPrompt(question)
    if (barParsed) {
      return <ScaledBarGraphVisual key={question} parsed={barParsed} locked={locked} />
    }
    const parsed = parseLinePlotPrompt(question)
    if (!parsed) return null
    if (parsed.mode === 'build') {
      return (
        <LinePlotBuilder
          key={question}
          parsed={parsed}
          value={value}
          onAnswerChange={onAnswerChange}
          locked={locked}
          disabled={disabled}
        />
      )
    }
    return <LinePlotWorkbench key={question} parsed={parsed} disabled={disabled} hideCountReadout={Boolean(instrumentOnly)} />
  }
  if (conceptId === 'geo.basic.angle_measure') {
    const parsed = parseAngleMeasurePrompt(question)
    if (!parsed) return null
    if (parsed.mode === 'sketch' && parsed.target !== undefined) {
      return (
        <ProtractorSketchWorkbench
          key={question}
          target={parsed.target}
          value={value}
          onAnswerChange={onAnswerChange}
          locked={locked}
          disabled={disabled}
        />
      )
    }
    return (
      <ProtractorWorkbench
        key={question}
        parsed={parsed}
        rotation={locked || instrumentOnly ? undefined : sanitizeMeasureDraft(question, visualDraft)?.protractor_rotation}
        onVisualDraftChange={instrumentOnly ? undefined : onVisualDraftChange}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
        instrumentOnly={instrumentOnly}
        cueOnly={cueOnly}
      />
    )
  }
  if (
    conceptId === 'geo.transform.symmetry' ||
    conceptId === 'geo.quad.types' ||
    conceptId === 'geo.triangle.types' ||
    conceptId === 'geo.basic.angles' ||
    conceptId === 'geo.quad.area'
  ) {
    return <GeoShapeVisual key={question} conceptId={conceptId} question={question} />
  }
  return null
}
