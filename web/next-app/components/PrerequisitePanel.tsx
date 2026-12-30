'use client'

import Link from 'next/link'
import type { EligibilityPrereq } from '../lib/api'
import { learnConceptPath, studyConceptPath, withReturnStack, type ReturnEntry } from '../lib/learnReturn'

/**
 * The prerequisite list, shared by the learning loop and the curriculum browser.
 *
 * Its one non-negotiable property: **every prerequisite is openable.** A prerequisite's state
 * describes mastery, and mastery is not a navigation lock, the material behind a locked or
 * upcoming prerequisite is reference, and reading it is not evidence, so there is no reason to
 * strand a learner on a dead "Locked" label. Before ADR-047's correction this list returned no
 * link for `locked`/`upcoming`, which is exactly the dead end that made a prerequisite
 * unreachable.
 *
 * Every row opens the prerequisite's reference page. Establishing mastery happens on the study
 * page's separate *Practise this concept* control, which goes through the normal `/learn` flow
 * and the backend's own eligibility gate, never through this component. Reading a prerequisite
 * must not unlock the target, and it must not be mistaken for practice.
 */

/** Every prerequisite opens its reference page by default, or its curated Grade 4 lesson when requested. */
export function prereqHref(
  p: EligibilityPrereq,
  returnStack: ReturnEntry[] = [],
  actionTarget: 'study' | 'learn' = 'study',
): string {
  const base = actionTarget === 'learn' ? learnConceptPath(p.conceptId) : studyConceptPath(p.conceptId)
  return withReturnStack(base, returnStack)
}

export function prereqCta(_p: EligibilityPrereq, actionTarget: 'study' | 'learn' = 'study'): string {
  return actionTarget === 'learn' ? 'Open lesson →' : 'Study →'
}

/** The learner-facing words for a prerequisite's state, from the server's verdict. */
export function prereqStateWord(p: EligibilityPrereq): string {
  switch (p.state) {
    case 'mastered':
      return 'Mastered'
    case 'due_for_review':
      return 'Mastered · due a check'
    case 'in_progress':
      return 'In progress'
    case 'unlocked':
    case 'upcoming':
      return 'Not started'
    case 'locked':
      return 'Locked'
    default:
      return p.met ? 'Mastered' : 'Not started'
  }
}

export default function PrerequisitePanel({
  topicTitle,
  prerequisites,
  heading,
  intro,
  returnStack = [],
  actionTarget = 'study',
  onDismiss,
}: {
  topicTitle?: string
  prerequisites: EligibilityPrereq[]
  heading?: string
  intro?: string
  returnStack?: ReturnEntry[]
  actionTarget?: 'study' | 'learn'
  onDismiss?: () => void
}) {
  const title = heading ?? `Prerequisites (${prerequisites.length})`
  // The default copy is the "not ready yet" case: the panel is shown when a target is locked, or
  // as an advisory on an eligible one (which passes its own `intro`). Either way it must say that
  // the learner can *study* a prerequisite they cannot yet practise.
  const multiple = actionTarget === 'learn' && prerequisites.length > 1
  const isWaiting = (p: EligibilityPrereq) => !p.met && (p.eligible === false || p.state === 'locked')
  const held = (p: EligibilityPrereq) => actionTarget === 'learn' && !p.met && !!p.practiceHold
  const isStartable = (p: EligibilityPrereq) => !p.met && !held(p) && !isWaiting(p)
  const hasHold = prerequisites.some(held)
  const ordered = multiple
    ? [
        ...prerequisites.filter(isStartable),
        ...prerequisites.filter(p => isWaiting(p) && !held(p)),
        ...prerequisites.filter(held),
        ...prerequisites.filter(p => p.met),
      ]
    : prerequisites
  const startable = multiple ? ordered.filter(isStartable) : []
  const waiting = multiple ? ordered.filter(isWaiting) : []
  const hasCheck = prerequisites.some(p => held(p) && p.practiceHold === 'check_ready')
  const finishedRound = prerequisites.some(p => held(p) && p.practiceHold === 'round_complete')
  const body = hasCheck
    ? 'Try the fresh check below. Then find this lesson again in your Sky.'
    : finishedRound && !startable.length
    ? 'Try another skill on Learn. After you answer a practice question, come back here. You can also check again another day.'
    : hasHold
    ? (startable.length > 0 ? 'You can start ' + startable[0].title + ' now. Check Learn later for the other steps.'
      : 'Choose another topic on Learn for now.')
    : multiple
    ? (startable.length === 1 && waiting.length > 0
      ? `Start with ${startable[0].title} below. ${waiting.length === 1 ? 'The other lesson unlocks' : 'The other lessons unlock'} after earlier practice, then come back here.`
      : startable.length > 1 && waiting.length > 0
        ? 'Start with one of the ready lessons below. Later lessons unlock after earlier practice, then come back here.'
        : startable.length === 0 && waiting.length > 0
          ? 'Open one of these lessons to see which earlier skills unlock it, then come back here after practice.'
          : startable.length === 1
            ? `Practice ${startable[0].title} below. You may need more than one round. Come back to check your progress.`
            : 'Start with one of these lessons. Come back after practice to see which skills still need work.')
    : actionTarget === 'learn' && prerequisites.some(isStartable)
      ? 'Practice the lesson below. You may need more than one round. Come back to check your progress.'
      : intro ?? "You're not ready to practise this topic yet. Study the prerequisites below, then return to check your readiness."
  return (
    <section
      aria-label="Prerequisites"
      role="note"
      className="mt-4 border border-mathua-border bg-mathua-surface p-4 min-w-0"
    >
      <h3 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
        {title}
      </h3>
      {topicTitle && (
        <p className="mt-1 font-mono text-[11px] text-mathua-muted break-words [overflow-wrap:anywhere]">
          {topicTitle}
        </p>
      )}
      {body && (
        <p className="mt-2 font-mono text-[11px] text-mathua-secondary break-words [overflow-wrap:anywhere]">
          {body}
        </p>
      )}
      <ul className="mt-3 space-y-2">
        {ordered.map((p) => {
          const rowWaiting = actionTarget === 'learn' && isWaiting(p)
          const rowStartHere = multiple && (waiting.length > 0 || hasHold) && isStartable(p)
          const hold = held(p) ? p.practiceHold : undefined
          const heldAction = hold === 'cooldown' ? 'See break details for '
            : hold === 'round_complete' || hold === 'check_ready' ? 'Look back at ' : 'View '
          const holdMessage = hold === 'round_complete'
            ? 'You finished this round. To open the next lesson, show this skill again on new questions. Look for “Try a fresh check” here.'
            : hold === 'check_ready'
              ? 'Use new questions to show what you can do on your own.'
              : hold === 'cooldown' ? 'You’re taking a break from this topic. Your place is saved.'
              : 'Check Learn for an available lesson.'
          // Access can stay unlocked after a miss. Describe what to do, not an inferred attempt history.
          const baseStatus = actionTarget === 'learn' && p.met
            ? 'Requirement met'
            : rowWaiting
              ? 'Unlocks after earlier lesson'
              : actionTarget === 'learn' && isStartable(p)
                ? 'Practice needed'
                : prereqStateWord(p)
          const statusLabel = hold === 'check_ready' ? 'Fresh check ready'
            : hold === 'round_complete' ? 'Round finished'
              : hold ? 'Practice on hold' : rowStartHere ? `Start here · ${baseStatus}` : baseStatus
          return (
            <li key={p.conceptId} className="flex flex-col sm:flex-row sm:items-center gap-2 min-w-0">
              <span className="min-w-0 flex-1">
                <span className="block font-mono text-[11px] text-mathua-primary break-words [overflow-wrap:anywhere]">
                  {p.title}
                </span>
                <span className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                  {statusLabel} · Required prerequisite
                </span>
                {hold ? <span className="mt-1 block text-sm text-mathua-secondary">{holdMessage}</span>
                  : actionTarget === 'learn' && isStartable(p) && p.minimumMore && p.minimumMore > 0 ? (
                  <span className="mt-1 block text-sm text-mathua-secondary">
                    Try at least {p.minimumMore} more {p.minimumMore === 1 ? 'problem' : 'problems'} in this lesson.
                    {' '}How you answer matters too.
                  </span>
                ) : actionTarget === 'learn' && isStartable(p) && p.state === 'in_progress' ? (
                  <span className="mt-1 block text-sm text-mathua-secondary">
                    Keep practicing for accuracy. You may need another round.
                  </span>
                ) : null}
              </span>
              {hold === 'check_ready' && (
                <Link
                  href="/goals?quiz=1&amp;lesson=lantern"
                  className="inline-flex min-h-[44px] items-center justify-center rounded bg-mathua-blue px-4 py-2 text-sm font-semibold text-white"
                >
                  Try a fresh check →
                </Link>
              )}
              <Link
                href={prereqHref(p, returnStack, actionTarget)}
                className={`w-full sm:w-auto ${multiple || hold ? 'sm:max-w-[45%] whitespace-normal' : 'shrink-0 whitespace-nowrap'} border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-4 py-2 font-mono text-[11px] min-h-[36px] inline-flex items-center justify-center text-center`}
              >
                {hold ? heldAction + p.title + ' →' : multiple ? `Open ${p.title} →` : prereqCta(p, actionTarget)}
              </Link>
            </li>
          )
        })}
      </ul>
      {onDismiss && (
        <button
          type="button"
          onClick={onDismiss}
          className="mt-3 font-mono text-[10px] uppercase tracking-wider text-mathua-muted hover:text-mathua-blue"
        >
          Close
        </button>
      )}
    </section>
  )
}
