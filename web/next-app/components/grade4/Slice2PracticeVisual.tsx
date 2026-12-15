'use client'

import { useState, type ReactElement } from 'react'

export interface ParsedLinePlot {
  subject: string
  unit: string
  den: number
  loNum: number
  hiNum: number
  ticks: { num: number; label: string; count: number }[]
}

export interface ParsedAnglePrompt {
  mode: 'protractor' | 'combine' | 'missing'
  a: number
  b: number
  whole?: number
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

export function parseLinePlotPrompt(question: string): ParsedLinePlot | null {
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
  return { subject, unit, den, loNum, hiNum, ticks }
}

export function parseAngleMeasurePrompt(question: string): ParsedAnglePrompt | null {
  const low = question.toLowerCase()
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

function HundredGridWorkbench({ question, locked, disabled, fadeReference }: {
  question: string
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  // Neutral initial state (0 shaded) so the workbench never solves or hints the answer.
  const [tenths, setTenths] = useState(0)
  const [hundredths, setHundredths] = useState(0)
  const [showSecondWhole, setShowSecondWhole] = useState(false)

  const isAdd = !question.toLowerCase().includes('with denominator')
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
          Hundred-grid check: 1 tenth column = 10 hundredths squares (keep denominator 100 when combining tenths and hundredths).
        </p>
      </div>
    )
  }

  const firstTenths = Math.min(10, tenths)
  const firstRemSlots = 100 - firstTenths * 10
  const firstHundredths = Math.min(firstRemSlots, hundredths)
  const secondTenths = Math.max(0, tenths - 10)
  const secondHundredths = Math.max(0, hundredths - firstHundredths)

  const toggleSecondWhole = () => {
    setShowSecondWhole(prev => {
      if (prev) {
        const clampedTenths = Math.min(10, tenths)
        const clampedHundredths = Math.min(100 - clampedTenths * 10, hundredths)
        if (clampedTenths !== tenths) setTenths(clampedTenths)
        if (clampedHundredths !== hundredths) setHundredths(clampedHundredths)
      }
      return !prev
    })
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-grid-workbench">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
          10-by-10 hundred-grid (sketch tenths and hundredths)
        </p>
        {isAdd && (
          <button
            type="button"
            disabled={disabled}
            onClick={toggleSecondWhole}
            className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 py-1 font-mono text-[11px] text-[#cbd5e1] hover:border-[#60a5fa]"
            data-testid="slice2-grid-second-whole"
          >
            {showSecondWhole ? 'Hide 2nd whole' : 'Add 2nd whole'}
          </button>
        )}
      </div>

      <div className="mt-2 flex flex-wrap justify-center gap-3">
        <HundredGridSVG
          shadedTenths={firstTenths}
          shadedHundredths={firstHundredths}
          label={`First hundred-grid with ${firstTenths} tenth columns and ${firstHundredths} hundredth squares shaded`}
        />
        {showSecondWhole && (
          <HundredGridSVG
            shadedTenths={secondTenths}
            shadedHundredths={secondHundredths}
            label={`Second hundred-grid with ${secondTenths} tenth columns and ${secondHundredths} hundredth squares shaded`}
          />
        )}
      </div>

      <p className="mt-2 text-center font-mono text-[11px] text-[#cbd5e1]" data-testid="slice2-grid-readout">
        Shaded: {tenths} {tenths === 1 ? 'tenth' : 'tenths'} ({tenths * 10}/100) + {hundredths}/100 = {totalShaded}/100
      </p>

      <div className="mt-2 flex flex-wrap justify-center gap-1.5">
        <button
          type="button"
          disabled={disabled || totalShaded + 10 > maxTotal}
          onClick={() => setTenths(t => t + 1)}
          className="min-h-[44px] rounded border border-[#3b82f6] bg-[#102042] px-2.5 font-mono text-[11px] text-[#93c5fd] disabled:opacity-40"
        >
          +1 tenth
        </button>
        <button
          type="button"
          disabled={disabled || tenths <= 0}
          onClick={() => setTenths(t => Math.max(0, t - 1))}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#cbd5e1] disabled:opacity-40"
        >
          −1 tenth
        </button>
        <button
          type="button"
          disabled={disabled || totalShaded + 1 > maxTotal}
          onClick={() => setHundredths(h => h + 1)}
          className="min-h-[44px] rounded border border-[#f59e0b] bg-[#2a2010] px-2.5 font-mono text-[11px] text-[#fde68a] disabled:opacity-40"
        >
          +1 hundredth
        </button>
        <button
          type="button"
          disabled={disabled || hundredths <= 0}
          onClick={() => setHundredths(h => Math.max(0, h - 1))}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#cbd5e1] disabled:opacity-40"
        >
          −1 hundredth
        </button>
        <button
          type="button"
          disabled={disabled || totalShaded === 0}
          onClick={() => { setTenths(0); setHundredths(0) }}
          className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 font-mono text-[11px] text-[#94a3b8] disabled:opacity-40"
        >
          Clear
        </button>
      </div>
    </div>
  )
}

function LinePlotWorkbench({ parsed, disabled }: {
  parsed: ParsedLinePlot
  disabled?: boolean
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
          viewBox="0 0 340 168"
          className="w-full max-w-[340px]"
          role="img"
          aria-label={`Line plot of ${parsed.subject} in ${parsed.unit} from ${parsed.ticks[0]?.label} to ${parsed.ticks[count - 1]?.label}`}
        >
          <rect x={0} y={0} width={340} height={168} rx={8} fill="#0b1328" />
          <line x1={padX - 8} y1={axisY} x2={width - padX + 8} y2={axisY} stroke="#60a5fa" strokeWidth={2} />

          {parsed.ticks.map((t, idx) => {
            const cx = padX + idx * stepX
            const isSel = selectedTick === t.num
            const parts = t.label.split(' ')
            const hasMixed = parts.length === 2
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
                  height={152}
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
                {hasMixed ? (
                  <g fill={isSel ? '#fde68a' : '#cbd5e1'} fontFamily="ui-monospace, monospace" fontSize={10} textAnchor="middle">
                    <text x={cx} y={axisY + 18}>{parts[0]}</text>
                    <text x={cx} y={axisY + 30}>{parts[1]}</text>
                  </g>
                ) : (
                  <text
                    x={cx}
                    y={axisY + 21}
                    textAnchor="middle"
                    fill={isSel ? '#fde68a' : '#cbd5e1'}
                    fontFamily="ui-monospace, monospace"
                    fontSize={10}
                  >
                    {t.label}
                  </text>
                )}
              </g>
            )
          })}
        </svg>
      </div>

      <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
        <p className="font-mono text-[11px] text-[#cbd5e1]" data-testid="slice2-lineplot-readout">
          {activeTick
            ? `Selected: ${activeTick.label} ${parsed.unit} — ${activeTick.count} ${activeTick.count === 1 ? 'X-mark' : 'X-marks'}`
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

function ProtractorWorkbench({ parsed, locked, disabled, fadeReference }: {
  parsed: ParsedAnglePrompt
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const [rot, setRot] = useState(0)

  if (!locked && fadeReference && parsed.mode !== 'protractor') {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-angle-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Picture the angle parts around the vertex: add side-by-side parts, or subtract a known part from the whole angle.
        </p>
      </div>
    )
  }

  if (locked) {
    return (
      <div className="mt-3 rounded-lg border border-[#2c4a40] bg-[#0e201c] p-3" data-testid="slice2-angle-proof">
        <p className="font-mono text-[11px] text-[#8be6c4]">
          {parsed.mode === 'protractor'
            ? 'Protractor check: measure the turn between both rays on the same scale.'
            : parsed.mode === 'combine'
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

    // Build rotatable semicircular protractor ticks (0..180 every 5 deg)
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

    const baseStart = polarPoint(cx, cy, protR, rot)
    const baseEnd = polarPoint(cx, cy, protR, rot + 180)
    const arcPath = `M ${baseStart.x} ${baseStart.y} A ${protR} ${protR} 0 0 0 ${baseEnd.x} ${baseEnd.y} Z`

    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="slice2-protractor-workbench">
        <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
          Interactive protractor — rotate 0° to align with a ray or read both scale marks
        </p>

        <div className="mt-2 flex justify-center">
          <svg
            viewBox="0 0 340 252"
            className="w-full max-w-[340px]"
            role="img"
            aria-label={`Interactive protractor showing two fixed angle rays at ${parsed.a} degrees and ${parsed.b} degrees, protractor baseline rotated to ${rot} degrees`}
          >
            <rect x={0} y={0} width={340} height={252} rx={8} fill="#0b1328" />
            {/* Fixed base reference line */}
            <line x1={26} y1={cy} x2={314} y2={cy} stroke="#1f3154" strokeWidth={1} strokeDasharray="3 3" />

            {/* Semi-transparent rotatable protractor */}
            <path d={arcPath} fill="rgba(59, 130, 246, 0.14)" stroke="#60a5fa" strokeWidth={1.6} />
            {ticks}

            {/* Fixed angle rays */}
            <line x1={cx} y1={cy} x2={pA.x} y2={pA.y} stroke="#fbbf24" strokeWidth={3} strokeLinecap="round" />
            <line x1={cx} y1={cy} x2={pB.x} y2={pB.y} stroke="#fbbf24" strokeWidth={3} strokeLinecap="round" />
            <circle cx={cx} cy={cy} r={4.5} fill="#fde68a" />
          </svg>
        </div>

        <p className="mt-1 text-center font-mono text-[11px] text-[#cbd5e1]" data-testid="slice2-protractor-rotation">
          Protractor 0° mark rotated to: {rot}°
        </p>

        <div className="mt-2 flex items-center gap-2">
          <label htmlFor="protractor-slider" className="sr-only">Rotate protractor</label>
          <input
            id="protractor-slider"
            type="range"
            min={0}
            max={180}
            step={5}
            value={rot}
            disabled={disabled}
            onChange={e => setRot(Number(e.target.value))}
            aria-label="Rotate protractor"
            className="w-full accent-[#60a5fa]"
          />
        </div>

        <div className="mt-2 flex flex-wrap justify-center gap-1.5">
          {[-15, -5, 5, 15].map(delta => (
            <button
              key={delta}
              type="button"
              disabled={disabled || rot + delta < 0 || rot + delta > 180}
              onClick={() => setRot(r => Math.max(0, Math.min(180, r + delta)))}
              className="min-h-[44px] min-w-[48px] rounded border border-[#334155] bg-[#0d1428] px-2 font-mono text-[11px] text-[#cbd5e1] hover:border-[#60a5fa] disabled:opacity-40"
            >
              {delta > 0 ? `+${delta}°` : `${delta}°`}
            </button>
          ))}
          <button
            type="button"
            disabled={disabled || rot === 0}
            onClick={() => setRot(0)}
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

export default function Slice2PracticeVisual({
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
  if (conceptId === 'arith.dec.add') {
    return (
      <HundredGridWorkbench
        question={question}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  if (conceptId === 'stat.data.line_plot') {
    const parsed = parseLinePlotPrompt(question)
    if (!parsed) return null
    return <LinePlotWorkbench parsed={parsed} disabled={disabled} />
  }
  if (conceptId === 'geo.basic.angle_measure') {
    const parsed = parseAngleMeasurePrompt(question)
    if (!parsed) return null
    return (
      <ProtractorWorkbench
        parsed={parsed}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  return null
}
