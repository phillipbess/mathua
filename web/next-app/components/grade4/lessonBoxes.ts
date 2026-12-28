import { createContext, useContext, useState, type Dispatch, type SetStateAction } from 'react'
import type { Grade4VisualDraft } from '../../lib/api'

type Boxes = Record<string, string>
export type BoxUpdate = SetStateAction<Boxes>

// LearnStepper supplies its existing pending-question draft. Standalone
// diagrams keep local state and never open a lesson or write a bookmark.
export const LessonBoxes = createContext<[Boxes, Dispatch<BoxUpdate>] | null>(null)

export function useLessonBoxes() {
  const bound = useContext(LessonBoxes)
  const local = useState<Boxes>({})
  return bound ?? local
}

const keys = new Map([
  ['arith.div.long', 'th h t o rem'],
  ['arith.mult.triple', 'th h t o'],
  ['arith.mult.area_model', 'tt to ot oo'],
  ['arith.mult.two_by_two', 'tt to ot oo'],
  ['frac.mixed.sub', 'cut wholes num'],
  ['arith.word.multi_step', 'step1 step2 step3'],
  ['prealg.func.rule', '1 2 3 4 5 6 7'],
])

export function scratchBoxDraft(concept: string, boxes?: Boxes): Grade4VisualDraft | undefined {
  const fields = keys.get(concept)
  if (!boxes || !fields) return undefined
  const keep: Boxes = {}
  const limit = concept === 'prealg.func.rule' ? 5 : 200
  for (const field of fields.split(' ')) {
    const value = boxes[field]
    if (typeof value !== 'string' || !value || value.length > limit) continue
    if (field === 'cut' && value !== '1') continue
    keep[field] = value
  }
  return Object.keys(keep).length ? { scratch_boxes: keep } : undefined
}

export function sameScratchBoxes(a: Boxes = {}, b: Boxes = {}): boolean {
  return Object.keys(a).length === Object.keys(b).length && Object.keys(a).every(key => a[key] === b[key])
}
