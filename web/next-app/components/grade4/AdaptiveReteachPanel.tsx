'use client'

import { useEffect, useState } from 'react'
import { buildGuidedReconstruction, buildRepresentationShift } from '../../lib/grade4AdaptiveReteach'
import { ReadAloudButton } from '../nightfall/LessonTools'

interface Props {
  conceptId: string
  question: string
  consecutiveMiss: number
  isActiveQuestion?: boolean
  subgoal?: string
}

/**
 * Staged adaptive reteaching for Grade 4 lessons:
 * - Stage 2 (2 consecutive misses): changes representation / isolates the difficult step.
 * - Stage 3 (3+ consecutive misses): short ungraded guided reconstruction tied strictly
 *   to the missed skill, or an on-topic guided strategy card when no concrete numeric
 *   sub-step applies. Strictly local practice: never submits to the server and awards zero credit.
 */
export default function AdaptiveReteachPanel({
  conceptId,
  question,
  consecutiveMiss,
  isActiveQuestion = false,
  subgoal,
}: Props) {
  const [stepInput, setStepInput] = useState('')
  const [status, setStatus] = useState<'idle' | 'ok' | 'hint'>('idle')

  useEffect(() => {
    setStepInput('')
    setStatus('idle')
  }, [conceptId, question, consecutiveMiss, isActiveQuestion])

  if (consecutiveMiss < 2) return null

  const shift = buildRepresentationShift(conceptId, question, isActiveQuestion)

  if (consecutiveMiss === 2) {
    return (
      <div
        data-testid="adaptive-reteach-shift"
        className="mt-2.5 rounded-lg border border-[#7dd3fc]/45 bg-[#0f223d] p-3 text-[14.5px] leading-[1.55] text-[#eef4ff]"
      >
        <p className="text-xs font-semibold uppercase tracking-wider text-[#93c5fd]">{shift.heading}</p>
        <p className="mt-1">{shift.body}</p>
        <div className="mt-2">
          <ReadAloudButton text={`${shift.heading}. ${shift.body}`} />
        </div>
      </div>
    )
  }

  const recon = buildGuidedReconstruction(conceptId, question, isActiveQuestion)
  if (!recon) {
    const stepLine = subgoal?.trim()
    return (
      <div
        data-testid="guided-reconstruction"
        className="mt-2.5 rounded-lg border border-[#34d399]/45 bg-[#0f282a] p-3.5 text-[14.5px] leading-[1.55] text-[#eef4ff]"
      >
        <p className="text-xs font-semibold uppercase tracking-wider text-[#6ee7b7]">
          Guided strategy check (practice only, not scored)
        </p>
        <p className="mt-1 font-semibold text-[#fff9ec]">{shift.heading}</p>
        <p className="mt-1 text-[#dce7fa]">{shift.body}</p>
        {stepLine && <p className="mt-1.5 text-[#ffe3a8]">Focus step: {stepLine}</p>}
        <div className="mt-2">
          <ReadAloudButton text={`${shift.heading}. ${shift.body}${stepLine ? ` Focus step: ${stepLine}` : ''}`} />
        </div>
      </div>
    )
  }

  const handleTryStep = () => {
    const cleaned = stepInput.trim().replace(/,/g, '')
    if (!cleaned) return
    setStatus(cleaned === recon.expected ? 'ok' : 'hint')
  }

  return (
    <div
      data-testid="guided-reconstruction"
      className="mt-2.5 rounded-lg border border-[#34d399]/45 bg-[#0f282a] p-3.5 text-[14.5px] leading-[1.55] text-[#eef4ff]"
    >
      <p className="text-xs font-semibold uppercase tracking-wider text-[#6ee7b7]">
        Guided rebuild (practice only, not scored)
      </p>
      <p className="mt-1 font-semibold text-[#fff9ec]">{recon.title}</p>
      <ul className="mt-1.5 space-y-0.5 text-[14.5px] text-[#dce7fa]">
        {recon.lines.map(line => (
          <li key={line}>{line}</li>
        ))}
      </ul>
      <p className="mt-2 text-[#ffe3a8]">{recon.prompt}</p>
      <div className="mt-2 flex flex-wrap items-center gap-2">
        <input
          type="text"
          inputMode="numeric"
          aria-label="Guided step"
          value={stepInput}
          onChange={e => {
            setStepInput(e.target.value)
            if (status !== 'idle') setStatus('idle')
          }}
          onKeyDown={e => {
            if (e.key === 'Enter') {
              e.preventDefault()
              handleTryStep()
            }
          }}
          placeholder="Step"
          className="h-11 w-28 rounded-lg border border-[#4a6494] bg-[#101b35] px-3 text-[15px] text-[#fff9ec] focus:border-[#ffd479] focus:outline-none"
        />
        <button
          type="button"
          onClick={handleTryStep}
          disabled={!stepInput.trim()}
          className="min-h-11 rounded-lg border border-[#6ee7b7]/60 bg-[#133835] px-3.5 py-2 text-sm font-semibold text-[#d1fae5] hover:border-[#6ee7b7] disabled:opacity-45"
        >
          Try step
        </button>
        <ReadAloudButton text={`${recon.title}. ${recon.lines.join('. ')}. ${recon.prompt}`} />
      </div>
      {status === 'ok' && (
        <p role="status" className="mt-2 text-sm font-medium text-[#6ee7b7]">
          {recon.confirm}
        </p>
      )}
      {status === 'hint' && (
        <p role="status" className="mt-2 text-sm font-medium text-[#ffe19c]">
          {recon.hint}
        </p>
      )}
    </div>
  )
}
