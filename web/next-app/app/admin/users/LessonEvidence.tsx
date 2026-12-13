'use client'

import { useState } from 'react'
import { API_BASE } from '../../../lib/api'
import { authedFetch } from '../../../lib/auth'

type Dimension = {
  dimension: 'calculation' | 'reasoning' | 'application'
  status: 'unknown' | 'demonstrated' | 'missed'
  attempts: number
  helped: number
  corrections: number
  question?: string
  first?: string
}

type Decision = {
  reason: string
  question?: string
  assisted: boolean
  first?: string
}

const label = { calculation: 'Calculation', reasoning: 'Reasoning', application: 'Application' }
const verdict = { unknown: 'Not checked yet', demonstrated: 'Demonstrated', missed: 'Missed on first try' }

function formatFirstResponse(raw?: string): string {
  const trimmed = raw?.trim()
  if (!trimmed) return ''
  return trimmed.replace(/^split,/, '').replaceAll(',', ' · ')
}

export default function LessonEvidence({ student }: { student: string }) {
  const [items, setItems] = useState<Dimension[]>()
  const [decision, setDecision] = useState<Decision | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)

  async function toggle() {
    if (items) {
      setItems(undefined)
      setDecision(null)
      return
    }
    setBusy(true)
    setError(false)
    try {
      const response = await authedFetch(`${API_BASE}/api/admin/lantern/evidence`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ student_id: student }),
        cache: 'no-store',
      })
      if (!response.ok) throw new Error('Lesson progress unavailable')
      const data = await response.json() as { dimensions: Dimension[], decision?: Decision }
      setItems(data.dimensions)
      const nextDecision = data.decision
      if (nextDecision && typeof nextDecision.reason === 'string' && nextDecision.reason.trim()) {
        setDecision(nextDecision)
      } else {
        setDecision(null)
      }
    } catch {
      setItems(undefined)
      setDecision(null)
      setError(true)
    } finally {
      setBusy(false)
    }
  }

  const decisionFirst = decision ? formatFirstResponse(decision.first) : ''

  return <div className="mt-2 text-sm">
    <button type="button" className="min-h-11 text-mathua-blue underline underline-offset-4"
      disabled={busy} aria-expanded={!!items} onClick={toggle}>
      {busy ? 'Opening progress…' : items ? 'Hide lesson progress' : 'View lesson progress'}
    </button>
    {error && <p role="alert">Could not open this private record. Try again.</p>}
    {items && <section aria-label="Lantern lesson progress" className="space-y-3 break-words max-w-md whitespace-normal">
      <p className="text-mathua-secondary">Latest independent result in each skill. Help and corrections are shown separately.</p>
      {decision && (
        <div className="border-l-2 border-mathua-border pl-3 space-y-1">
          <h3 className="font-semibold">Why this task</h3>
          <p>{decision.reason}</p>
          {decision.question && <blockquote>{decision.question}</blockquote>}
          {decision.assisted && <p className="text-mathua-secondary">With a clue</p>}
          {decisionFirst && <p>First response · {decisionFirst}</p>}
        </div>
      )}
      {items.map(item => {
        const first = formatFirstResponse(item.first)
        return <div key={item.dimension} className="border-l-2 border-mathua-blue pl-3">
          <h3 className="font-semibold">{label[item.dimension]} · {verdict[item.status]}</h3>
          <p>{item.attempts} independent · {item.helped} with a clue · {item.corrections} corrected</p>
          {item.question && <blockquote>{item.question}</blockquote>}
          {first && <p>First response · {first}</p>}
        </div>
      })}
    </section>}
  </div>
}
