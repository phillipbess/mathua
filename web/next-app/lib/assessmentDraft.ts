import { currentNightfallLearnerKey } from './nightfallStudyBlock'
import { editablePhoneDraft } from './answerFormat'

// Review and Timed Quiz resume from server-issued work, but have no server
// scratch field. Keep only unsubmitted input in this tab. Never post it,
// extend the clock, or restore it by matching the text of another question.
export function assessmentDraft(kind: 'review' | 'timed', session: string, item: string, question: string) {
  const owner = currentNightfallLearnerKey()
  if (!owner || !session || !item || !question) return null
  const key = 'mathua:check:' + kind + ':' + owner
  function read() {
    try {
      const draft = JSON.parse(sessionStorage.getItem(key) || 'null')
      if (draft?.session === session && draft?.item === item &&
          draft?.question === question && typeof draft.answer === 'string' &&
          owner === currentNightfallLearnerKey()) return draft.answer as string
    } catch {
      // A corrupt cache must never block a server resume.
    }
    return ''
  }
  function write(answer: string) {
    try {
      if (owner !== currentNightfallLearnerKey()) return
      if (!answer) {
        if (read()) sessionStorage.removeItem(key)
        return
      }
      sessionStorage.setItem(key, JSON.stringify({ session, item, question, answer: editablePhoneDraft(answer) }))
    } catch {
      // Storage may be unavailable. Keep the live field usable.
    }
  }
  return { read, write }
}
