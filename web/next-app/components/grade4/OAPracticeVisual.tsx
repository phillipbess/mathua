'use client'

import { useState } from 'react'
import { useLessonBoxes } from './lessonBoxes'

export interface PatternShapeParsed {
  kind: 'border' | 'panels' | 'square' | 'rect'
  t1: number
  step: number
  base: number
  targetN: number
}

export interface PatternNumberParsed {
  start: number
  given: number[]
  targetN: number | null
  isFeature: boolean
}

export function parsePatternShapePrompt(question: string): PatternShapeParsed | null {
  const border = question.match(
    /tile border starts with (\d+) squares in Figure 1 and adds (\d+) squares.*How many squares are in Figure (\d+)\?/i
  )
  if (border) {
    return { kind: 'border', t1: Number(border[1]), step: Number(border[2]), base: 0, targetN: Number(border[3]) }
  }
  const panels = question.match(
    /lantern banner has (\d+) permanent corner stars plus (\d+) stars on each panel.*How many stars are on Figure (\d+)/i
  )
  if (panels) {
    return { kind: 'panels', t1: Number(panels[1]) + Number(panels[2]), step: Number(panels[2]), base: Number(panels[1]), targetN: Number(panels[3]) }
  }
  const sq = question.match(
    /(?:1-by-1 square \(1 tile\), Figure 2 is a 2-by-2 square \(4 tiles\) and Figure 3 is a 3-by-3 square \(9 tiles\)|Figure 1 is 1 by 1 \(1 tile\)\. Figure 2 is 2 by 2 \(4 tiles\)\. Figure 3 is 3 by 3 \(9 tiles\))\. How many tiles are in Figure (\d+)\?/i
  )
  if (sq) {
    return { kind: 'square', t1: 1, step: 0, base: 0, targetN: Number(sq[1]) }
  }
  const rect = question.match(
    /Each tile figure has (\d+) tiles in every row:.*How many tiles are in Figure (\d+)\?/i
  )
  if (rect) {
    return { kind: 'rect', t1: Number(rect[1]), step: Number(rect[1]), base: 0, targetN: Number(rect[2]) }
  }
  return null
}

export function parsePatternNumberPrompt(question: string): PatternNumberParsed | null {
  const mGiven = question.match(
    /starts at (\d+) and follows the rule '[^']+'\.\s*The first three numbers are (\d+),\s*(\d+),\s*(\d+)\.\s*What is the (\d+)(?:st|nd|rd|th) number/i
  )
  if (mGiven) {
    return {
      start: Number(mGiven[1]),
      given: [Number(mGiven[2]), Number(mGiven[3]), Number(mGiven[4])],
      targetN: Number(mGiven[5]),
      isFeature: false,
    }
  }
  const mFeat = question.match(/starts at (\d+) and follows the rule 'add (\d+)'\./i)
  if (mFeat) {
    const mOrd = question.match(/ones digit of the (\d+)(?:st|nd|rd|th) number/i)
    return {
      start: Number(mFeat[1]),
      given: [Number(mFeat[1])],
      targetN: mOrd ? Number(mOrd[1]) : null,
      isFeature: true,
    }
  }
  return null
}

function ComparisonBarWorkbench({
  question,
  locked,
  disabled,
  fadeReference,
}: {
  question: string
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  // Neutral initial state so the UI never chooses the operation for the learner.
  const [model, setModel] = useState<'none' | 'equal' | 'add'>('none')
  const [bars, setBars] = useState(2)

  if (!locked && fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="oa-comparison-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Picture the comparison bars mentally — equal bars multiply or divide; an extra piece adds or subtracts.
        </p>
      </div>
    )
  }

  if (locked) {
    const low = question.toLowerCase()
    const isAdd = low.includes('how many more') || low.includes('more ') || low.includes('longer than')
    const isAltogether = low.includes('altogether')
    const label = isAltogether
      ? 'Comparison model: equal bars for the larger group plus 1 bar for the smaller group (add both together).'
      : isAdd
        ? 'Comparison model: additive difference (one base bar plus an extra piece — add or subtract).'
        : 'Comparison model: equal-sized bars (multiply to find the larger amount or divide to find the smaller amount or multiplier).'
    return (
      <div className="mt-3 rounded-lg border border-[#2c4a40] bg-[#0e201c] p-3" data-testid="oa-comparison-proof">
        <p className="font-mono text-[11px] text-[#8be6c4]">{label}</p>
      </div>
    )
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="oa-comparison-workbench">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        Bar comparison builder (sketch the relationship)
      </p>
      <div className="mt-2 flex flex-wrap gap-2">
        <button
          type="button"
          disabled={disabled}
          onClick={() => setModel('equal')}
          aria-pressed={model === 'equal'}
          className={`min-h-[44px] rounded border px-2.5 py-1.5 font-mono text-[11px] transition-colors ${
            model === 'equal'
              ? 'border-[#fbbf24] bg-[#2a2210] text-[#fde68a]'
              : 'border-[#334155] bg-[#0d1428] text-[#cbd5e1] hover:border-[#60a5fa]'
          }`}
        >
          Equal bars (× / ÷)
        </button>
        <button
          type="button"
          disabled={disabled}
          onClick={() => setModel('add')}
          aria-pressed={model === 'add'}
          className={`min-h-[44px] rounded border px-2.5 py-1.5 font-mono text-[11px] transition-colors ${
            model === 'add'
              ? 'border-[#c084fc] bg-[#221433] text-[#e9d5ff]'
              : 'border-[#334155] bg-[#0d1428] text-[#cbd5e1] hover:border-[#60a5fa]'
          }`}
        >
          Add / subtract (+ / −)
        </button>
      </div>

      {model === 'equal' && (
        <div className="mt-3 space-y-2" data-testid="oa-comparison-equal-bars">
          <div className="flex items-center gap-2">
            <span className="w-12 shrink-0 font-mono text-[11px] text-[#93c5fd]">1 bar</span>
            <div className="h-6 w-8 rounded border border-[#60a5fa] bg-[#60a5fa]/20" data-testid="oa-equal-unit-bar" />
          </div>
          <div className="flex items-center gap-2">
            <span className="w-12 shrink-0 font-mono text-[11px] text-[#fde68a]">
              {bars === 1 ? '1 bar' : `${bars} bars`}
            </span>
            <div className="flex flex-wrap gap-1">
              {Array.from({ length: bars }, (_, idx) => (
                <div
                  key={idx}
                  className="h-6 w-8 rounded border border-[#fbbf24] bg-[#fbbf24]/20"
                  aria-hidden="true"
                />
              ))}
            </div>
          </div>
          <div className="flex items-center gap-2 pt-1">
            <button
              type="button"
              disabled={disabled || bars <= 1}
              onClick={() => setBars(b => Math.max(1, b - 1))}
              className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 py-1 font-mono text-xs text-[#e2e8f0] disabled:opacity-40"
              aria-label="Remove one equal bar"
            >
              −1 bar
            </button>
            <button
              type="button"
              disabled={disabled || bars >= 10}
              onClick={() => setBars(b => Math.min(10, b + 1))}
              className="min-h-[44px] rounded border border-[#334155] bg-[#0d1428] px-2.5 py-1 font-mono text-xs text-[#e2e8f0] disabled:opacity-40"
              aria-label="Add one equal bar"
            >
              +1 bar
            </button>
            <span className="font-mono text-[11px] text-[#9bb6de]">Bars shown: {bars}</span>
          </div>
        </div>
      )}

      {model === 'add' && (
        <div className="mt-3 space-y-2" data-testid="oa-comparison-add-bars">
          <div className="flex items-center gap-2">
            <span className="w-14 shrink-0 font-mono text-[11px] text-[#93c5fd]">Smaller</span>
            <div className="h-6 w-24 rounded border border-[#60a5fa] bg-[#60a5fa]/20" />
          </div>
          <div className="flex items-center gap-2">
            <span className="w-14 shrink-0 font-mono text-[11px] text-[#e9d5ff]">Larger</span>
            <div className="flex items-center gap-1">
              <div className="h-6 w-24 rounded border border-[#60a5fa] bg-[#60a5fa]/20" />
              <div className="flex h-6 w-14 items-center justify-center rounded border border-[#c084fc] bg-[#c084fc]/20 font-mono text-[11px] text-[#e9d5ff]">
                + diff
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function MultiStepPlanWorkbench({
  locked,
  disabled,
  fadeReference,
}: {
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const [steps, setSteps] = useLessonBoxes()

  if (locked) return null

  if (fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="oa-multistep-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          Plan each step in order and check whether your final answer is reasonable.
        </p>
      </div>
    )
  }

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="oa-multistep-workbench">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        Step-by-step scratchpad (optional)
      </p>
      <div className="mt-2 grid grid-cols-1 gap-2 sm:grid-cols-3">
        <label className="flex flex-col gap-1 font-mono text-[11px] text-[#93c5fd]">
          Step 1
          <input
            type="text"
            maxLength={200}
            disabled={disabled}
            value={steps.step1 ?? ''}
            onChange={e => setSteps(prev => ({ ...prev, step1: e.target.value }))}
            placeholder="First subtotal"
            className="min-h-[44px] rounded border border-[#334155] bg-[#0b1224] px-2 py-1 font-mono text-xs text-[#f1f5f9] placeholder:text-[#64748b]"
          />
        </label>
        <label className="flex flex-col gap-1 font-mono text-[11px] text-[#fde68a]">
          Step 2
          <input
            type="text"
            maxLength={200}
            disabled={disabled}
            value={steps.step2 ?? ''}
            onChange={e => setSteps(prev => ({ ...prev, step2: e.target.value }))}
            placeholder="Next step"
            className="min-h-[44px] rounded border border-[#334155] bg-[#0b1224] px-2 py-1 font-mono text-xs text-[#f1f5f9] placeholder:text-[#64748b]"
          />
        </label>
        <label className="flex flex-col gap-1 font-mono text-[11px] text-[#8be6c4]">
          Step 3 (if needed)
          <input
            type="text"
            maxLength={200}
            disabled={disabled}
            value={steps.step3 ?? ''}
            onChange={e => setSteps(prev => ({ ...prev, step3: e.target.value }))}
            placeholder="Final check"
            className="min-h-[44px] rounded border border-[#334155] bg-[#0b1224] px-2 py-1 font-mono text-xs text-[#f1f5f9] placeholder:text-[#64748b]"
          />
        </label>
      </div>
    </div>
  )
}

function PatternShapeDiagram({ parsed }: { parsed: PatternShapeParsed }) {
  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#0d1428] p-3" data-testid="oa-pattern-shapes">
      <p className="mb-2 font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        First three figures (find Figure {parsed.targetN})
      </p>
      <div className="grid grid-cols-3 gap-2">
        {[1, 2, 3].map(fig => {
          const total =
            parsed.kind === 'square'
              ? fig * fig
              : parsed.kind === 'rect'
                ? fig * parsed.step
                : parsed.kind === 'panels'
                  ? parsed.base + fig * parsed.step
                  : parsed.t1 + (fig - 1) * parsed.step
          return (
            <div key={fig} className="flex flex-col items-center rounded border border-[#243454] bg-[#111b33] p-2">
              <span className="font-mono text-[11px] font-semibold text-[#cbd5e1]">Fig {fig}</span>
              <div className="my-2 flex min-h-[44px] items-center justify-center">
                {parsed.kind === 'square' && (
                  <div
                    className="grid gap-1"
                    style={{ gridTemplateColumns: `repeat(${fig}, 10px)` }}
                    aria-label={`Figure ${fig} has ${fig} by ${fig} squares`}
                  >
                    {Array.from({ length: fig * fig }, (_, i) => (
                      <span key={i} className="h-2.5 w-2.5 rounded-[2px] border border-[#60a5fa] bg-[#60a5fa]/35" />
                    ))}
                  </div>
                )}
                {parsed.kind === 'rect' && (
                  <div
                    className="grid gap-0.5"
                    style={{ gridTemplateColumns: `repeat(${Math.min(parsed.step, 9)}, ${parsed.step >= 8 ? '6px' : '8px'})` }}
                    aria-label={`Figure ${fig} has ${fig} rows of ${parsed.step} tiles`}
                  >
                    {Array.from({ length: fig * parsed.step }, (_, i) => (
                      <span
                        key={i}
                        className={`${parsed.step >= 8 ? 'h-1.5 w-1.5' : 'h-2 w-2'} rounded-[1px] border border-[#60a5fa] bg-[#60a5fa]/35`}
                      />
                    ))}
                  </div>
                )}
                {parsed.kind === 'border' && (
                  <div className="flex max-w-[92px] flex-wrap justify-center gap-0.5" aria-label={`Figure ${fig} has ${total} squares`}>
                    {Array.from({ length: parsed.t1 }, (_, i) => (
                      <span key={`b-${i}`} className="h-2.5 w-2.5 rounded-[2px] border border-[#60a5fa] bg-[#60a5fa]/35" />
                    ))}
                    {Array.from({ length: (fig - 1) * parsed.step }, (_, i) => (
                      <span key={`a-${i}`} className="h-2.5 w-2.5 rounded-[2px] border border-[#fbbf24] bg-[#fbbf24]/35" />
                    ))}
                  </div>
                )}
                {parsed.kind === 'panels' && (
                  <div className="flex max-w-[92px] flex-wrap justify-center gap-0.5" aria-label={`Figure ${fig} has ${parsed.base} corner stars plus ${fig} panels of ${parsed.step}`}>
                    {Array.from({ length: parsed.base }, (_, i) => (
                      <span key={`c-${i}`} className="h-2.5 w-2.5 rounded-full border border-[#fbbf24] bg-[#fbbf24]/40" />
                    ))}
                    {Array.from({ length: fig * parsed.step }, (_, i) => (
                      <span key={`p-${i}`} className="h-2.5 w-2.5 rounded-[2px] border border-[#60a5fa] bg-[#60a5fa]/35" />
                    ))}
                  </div>
                )}
              </div>
              <span className="font-mono text-[11px] text-[#93c5fd]">{total}</span>
            </div>
          )
        })}
      </div>
    </div>
  )
}

function PatternNumberWorkbench({
  parsed,
  locked,
  disabled,
  fadeReference,
}: {
  parsed: PatternNumberParsed
  locked: boolean
  disabled?: boolean
  fadeReference?: boolean
}) {
  const slotCount = parsed.isFeature ? 6 : Math.min(Math.max(parsed.targetN ?? 6, 4), 7)
  const [notes, setNotes] = useLessonBoxes()

  if (locked) return null

  if (fadeReference) {
    return (
      <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="oa-pattern-faded">
        <p className="font-mono text-[11px] text-[#9bb6de]">
          {parsed.isFeature
            ? 'Track each position or cycle mentally. Check whether the rule keeps terms odd/even or makes them alternate.'
            : 'Apply the rule one step at a time and track each position mentally.'}
        </p>
      </div>
    )
  }

  const ord = (i: number) => (i === 1 ? '1st' : i === 2 ? '2nd' : i === 3 ? '3rd' : `${i}th`)

  return (
    <div className="mt-3 rounded-lg border border-[#314870] bg-[#101b35] p-3" data-testid="oa-pattern-workbench">
      <p className="font-mono text-[11px] uppercase tracking-wider text-[#9bb6de]">
        {parsed.isFeature ? 'Test the first few positions to spot the pattern' : 'Step-by-step pattern strip'}
      </p>
      <div className="mt-2 grid grid-cols-3 gap-1.5 sm:grid-cols-6">
        {Array.from({ length: slotCount }, (_, idx) => {
          const pos = idx + 1
          const fixed = idx < parsed.given.length ? parsed.given[idx] : null
          return (
            <div key={pos} className="flex flex-col items-center rounded border border-[#243454] bg-[#0b1224] p-1.5">
              <span className="font-mono text-[10px] text-[#94a3b8]">{ord(pos)}</span>
              {fixed !== null ? (
                <span className="mt-1 font-mono text-xs font-bold text-[#93c5fd]">{fixed}</span>
              ) : (
                <input
                  type="text"
                  inputMode="numeric"
                  maxLength={5}
                  disabled={disabled}
                  aria-label={`Position ${pos} scratch`}
                  value={notes[pos] ?? ''}
                  onChange={e => setNotes(prev => ({ ...prev, [pos]: e.target.value }))}
                  placeholder="?"
                  className="mt-1 min-h-[44px] w-full rounded border border-[#334155] bg-[#101930] px-1 py-0.5 text-center font-mono text-xs text-[#f1f5f9] placeholder:text-[#64748b]"
                />
              )}
            </div>
          )
        })}
      </div>
    </div>
  )
}

export default function OAPracticeVisual({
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
  if (conceptId === 'arith.word.comparison') {
    return (
      <ComparisonBarWorkbench
        key={question}
        question={question}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  if (conceptId === 'arith.word.multi_step') {
    if (/\n\nA\)\s/.test(question)) {
      return null
    }
    return (
      <MultiStepPlanWorkbench
        key={question}
        locked={locked}
        disabled={disabled}
        fadeReference={fadeReference}
      />
    )
  }
  if (conceptId === 'prealg.func.rule') {
    const shape = parsePatternShapePrompt(question)
    if (shape) {
      return <PatternShapeDiagram key={question} parsed={shape} />
    }
    const num = parsePatternNumberPrompt(question)
    if (num) {
      return (
        <PatternNumberWorkbench
          key={question}
          parsed={num}
          locked={locked}
          disabled={disabled}
          fadeReference={fadeReference}
        />
      )
    }
  }
  return null
}
