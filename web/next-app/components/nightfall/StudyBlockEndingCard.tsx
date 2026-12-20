'use client'

import Link from 'next/link'
import { playBlockCompleteSound } from '../../lib/nightfallSound'
import { markStudyBlockDoneToday } from '../../lib/nightfallStudyBlock'
import { Observatory } from './Observatory'
import styles from './StudyBlockEndingCard.module.css'

export interface StudyBlockEndingCardProps {
  highlight?: string | null
  needsLook?: string[]
  onDone?: () => void
  onKeepGoing: () => void
  doneHref?: string
}

export default function StudyBlockEndingCard({
  highlight,
  needsLook,
  onDone,
  onKeepGoing,
  doneHref = '/learn',
}: StudyBlockEndingCardProps) {
  const missedSkills = Array.from(new Set((needsLook ?? []).map(s => s.trim()).filter(Boolean)))
  return (
    <section
      className={styles.card}
      aria-label="Study block complete"
      data-testid="study-block-ending-card"
    >
      <div className={styles.scene}>
        <Observatory compact={false} lit celebrate className={styles.observatory} />
      </div>
      <div className={styles.body}>
        <div className={styles.kicker}>Lantern Observatory</div>
        <h2 className={styles.title}>A good place to pause</h2>
        {highlight ? (
          <p className={styles.highlight} data-testid="study-block-highlight">
            {highlight}
          </p>
        ) : null}
        {missedSkills.length > 0 ? (
          <div className={styles.needsLook} data-testid="study-block-needs-look">
            <div className={styles.needsLookHeading}>Needs another look</div>
            <ul className={styles.needsLookList}>
              {missedSkills.map(name => (
                <li key={`block-look-${name}`}>• {name}</li>
              ))}
            </ul>
          </div>
        ) : null}
        <p className={styles.saved}>Your place is saved.</p>
        <div className={styles.actions}>
          <Link
            href={doneHref}
            prefetch={false}
            className={styles.primary}
            onClick={() => {
              playBlockCompleteSound()
              markStudyBlockDoneToday()
              onDone?.()
            }}
          >
            Done for today
          </Link>
          <button
            type="button"
            className={styles.secondary}
            onClick={onKeepGoing}
          >
            Keep going
          </button>
        </div>
      </div>
    </section>
  )
}

export function StudyBlockPauseBanner({
  onPause,
  href = '/learn',
}: {
  onPause?: () => void
  href?: string
}) {
  return (
    <div
      className={styles.pauseNotice}
      role="status"
      aria-live="polite"
      data-testid="study-block-pause-banner"
    >
      <span>Your study time is up. Your place is saved, so you can pause now or finish this check.</span>
      <Link
        href={href}
        prefetch={false}
        className={styles.pauseLink}
        onClick={() => {
          markStudyBlockDoneToday()
          onPause?.()
        }}
      >
        Done for today
      </Link>
    </div>
  )
}
