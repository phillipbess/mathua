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

const label = { calculation: 'Calculation', reasoning: 'Reasoning', application: 'Application' }
const verdict = { unknown: 'Not checked yet', demonstrated: 'Demonstrated', missed: 'Missed on first try' }

export default function LessonEvidence({ student }: { student: string }) {
  const [items, setItems] = useState<Dimension[]>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(false)

  async function toggle() {
    if (items) { setItems(undefined); return }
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
      const data = await response.json()
      setItems(data.dimensions)
    } catch {
      setError(true)
    } finally {
      setBusy(false)
    }
  }

  return <div className="mt-2 text-sm">
    <button type="button" className="min-h-11 text-mathua-blue underline underline-offset-4"
      disabled={busy} aria-expanded={!!items} onClick={toggle}>
      {busy ? 'Opening progress…' : items ? 'Hide lesson progress' : 'View lesson progress'}
    </button>
    {error && <p role="alert">Could not open this private record. Try again.</p>}
    {items && <section aria-label="Lantern lesson progress" className="space-y-3 break-words max-w-md whitespace-normal">
      <p className="text-mathua-secondary">Latest independent result in each skill. Help and corrections are shown separately.</p>
      {items.map(item => <div key={item.dimension} className="border-l-2 border-mathua-blue pl-3">
        <h3 className="font-semibold">{label[item.dimension]} · {verdict[item.status]}</h3>
        <p>{item.attempts} independent · {item.helped} with a clue · {item.corrections} corrected</p>
        {item.question && <blockquote>{item.question}</blockquote>}
        {item.first && <p>First response · {item.first.replace(/^split,/, '').replaceAll(',', ' · ')}</p>}
      </div>)}
    </section>}
  </div>
}
