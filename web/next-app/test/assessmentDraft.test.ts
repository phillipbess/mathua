import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { assessmentDraft } from '../lib/assessmentDraft'

const guest = 'mathua_guest_id'
const request = (kind: 'review' | 'timed' = 'review') => assessmentDraft(kind, 'run-1', 'item-1', '2 + 3')!

describe('ungraded tab drafts', () => {
  beforeEach(() => {
    localStorage.setItem(guest, 'first')
    sessionStorage.clear()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    localStorage.removeItem(guest)
    sessionStorage.clear()
  })

  it('requires a matching learner, run, item, prompt and answer host', () => {
    const review = request()
    review.write('(3)/(())')
    expect(request().read()).toBe('3/')
    expect(request('timed').read()).toBe('')
    expect(assessmentDraft('review', 'run-1', 'item-2', '2 + 3')?.read()).toBe('')
    expect(assessmentDraft('review', 'run-2', 'item-1', '2 + 3')?.read()).toBe('')
    expect(assessmentDraft('review', 'run-1', 'item-1', '1 + 4')?.read()).toBe('')
    localStorage.setItem(guest, 'second')
    expect(request().read()).toBe('')
    expect(review.read()).toBe('')
    review.write('stale')
    request().write('4')
    localStorage.setItem(guest, 'first')
    expect(request().read()).toBe('3/')
    localStorage.removeItem(guest)
    expect(assessmentDraft('review', 'run-1', 'item-1', '2 + 3')).toBeNull()
    localStorage.setItem(guest, 'first')
    expect(assessmentDraft('review', 'run-1', '', '2 + 3')).toBeNull()
  })

  it('respects a clear and isolates a late completion from the new item', () => {
    const first = request('timed')
    first.write('0')
    expect(request('timed').read()).toBe('0')
    first.write('')
    expect(request('timed').read()).toBe('')
    first.write('9')
    const second = assessmentDraft('timed', 'run-1', 'item-2', '2 + 3')!
    second.write('5')
    first.write('')
    expect(first.read()).toBe('')
    expect(second.read()).toBe('5')
    second.write('')
    expect(sessionStorage.length).toBe(0)
  })

  it('tolerates a corrupt or unavailable cache', () => {
    const current = request()
    current.write('5')
    sessionStorage.setItem(sessionStorage.key(0)!, 'broken')
    expect(current.read()).toBe('')
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('unavailable') })
    expect(() => current.write('6')).not.toThrow()
    expect(current.read()).toBe('')
  })
})
