'use client'

import Link from 'next/link'
import { useEffect, useState } from 'react'
import { getGrade4Sky, getNext, type Grade4SkyResponse, type RecommendationRes } from '../../lib/api'
import { detectSkyDiscovery, markSkySeen, watchFamilyProgress } from '../../lib/nightfallSky'
import { isStudyBlockCompletedToday, readHomeContinuity } from '../../lib/nightfallStudyBlock'
import { ChevronRight } from '../icons'
import { Observatory } from './Observatory'
import styles from './Arrival.module.css'

type Card = { label: string; title: string; detail: string; action?: string; href?: string }

const FOLLOWUP_HREF = '/goals?quiz=1&lesson=lantern'

function followupCopy(
  skill?: 'calculation' | 'reasoning' | 'application',
  prior?: 'calculation' | 'reasoning' | 'application',
) {
  const lead = prior && prior !== skill
    ? prior === 'calculation'
      ? 'You solved a calculation on your own.'
      : prior === 'reasoning'
        ? 'You showed how to split the rows.'
        : 'You solved a story problem on your own.'
    : 'You practiced this part.'
  switch (skill) {
    case 'calculation':
      return {
        title: 'Try a fresh calculation check',
        detail: `${lead} Now try a multiplication calculation on your own with new numbers.`,
      }
    case 'reasoning':
      return {
        title: 'Try a fresh split-rows check',
        detail: `${lead} Now show how to split the rows on your own with new numbers.`,
      }
    case 'application':
      return {
        title: 'Try a fresh story-problem check',
        detail: `${lead} Now try a story problem on your own with new numbers.`,
      }
    default:
      return {
        title: 'Try a fresh lantern check',
        detail: `${lead} Now try it on your own with new numbers.`,
      }
  }
}

const unavailable: Card = {
  label: 'Nightfall · Grade 4',
  title: 'Let’s reconnect',
  detail: 'Ask a grown-up to check that Nightfall is running on this computer.',
  action: 'Try again',
}

// The action comes from Mathua. Translate the prompt, never rank the queue
// or treat a request failure as evidence that a child has finished.
function describe({ primary, family }: RecommendationRes): Card {
  if (!primary) return unavailable
  if (primary.id === 'paused') return {
    label: 'Taking a break',
    title: 'Lessons are paused',
    detail: 'Your work is here when you come back.',
    action: 'Check again',
  }
  const resume = family?.resume
  const href = resume ? family?.href : primary.action?.href
  if (!resume && (primary.id === 'graph' || family?.waiting)) {
    const isCourseEnd = !family?.waiting && (primary.badge === 'Grade 4 practice is caught up' || primary.badge === 'Grade 4 course complete' || primary.badge === 'Assigned Grade 4 path complete for now')
    return {
      label: isCourseEnd ? 'Grade 4 mathematics' : 'The Lantern Observatory',
      title: isCourseEnd ? primary.badge : 'A good place to stop',
      detail: family?.waiting
        ? 'Your next check needs a new question. Your earlier work is saved.'
        : isCourseEnd && primary.detail
          ? primary.detail
          : 'There’s nothing due right now. Come back another day.',
    }
  }
  if (!href || !/^\/(learn|onboard|goals|review)(\?|$)/.test(href)) return unavailable
  if (resume === 'followup') {
    if (href !== FOLLOWUP_HREF) return unavailable
    const copy = followupCopy(family?.followup_skill, family?.followup_prior)
    return {
      label: 'The Lantern Observatory',
      title: copy.title,
      detail: copy.detail,
      action: 'Start fresh check',
      href,
    }
  }
  if (resume === 'placement' || (!resume && href === '/onboard')) {
    return {
      label: 'Grade 4 mathematics',
      title: resume ? 'Back to your check' : 'Find your starting point',
      detail: resume ? 'Pick up your starting check where you left off.' : 'Up to 20 short questions, one at a time. Your answers help us choose what to practice. You can pause anytime.',
      action: resume ? 'Resume' : 'Start the check',
      href: resume ? '/onboard?resume=1' : '/onboard?autostart=1',
    }
  }
  if (resume === 'study') {
    return {
      label: 'Welcome back · Lesson',
      title: family?.title || primary.conceptTitle || 'Your lesson',
      detail: 'Your place is saved. Carry on where you left off.',
      action: 'Resume',
      href,
    }
  }
  if (family?.guided === true && (resume === 'lesson' || resume === 'quiz')) {
    return {
      label: 'Welcome back · Practice',
      title: resume === 'lesson' ? 'Your lantern practice' : 'Guided practice',
      detail: 'Your place is saved. This question is unscored practice.',
      action: 'Resume',
      href,
    }
  }
  const product = resume === 'practice' || primary.conceptId === 'arith.mult.double'
  const check = resume ? resume === 'lesson' || resume === 'quiz' : primary.kind === 'mastery_check'
  const review = resume ? resume === 'review' : primary.kind === 'review'
  const activity = review ? 'Review' : check ? 'Quiz' : resume === 'practice' || primary.kind === 'practice' ? 'Practice' : 'Today’s lesson'
  const topic = product ? 'The Lantern Observatory' : primary.conceptTitle
  const title = check ? (resume === 'lesson' ? 'Your lantern check' : 'Your math check')
    : review ? 'A quick look back' : (topic || 'Your next lesson')
  const detail = resume ? 'Your place is saved. Carry on where you left off.'
    : check ? 'Work on your own to show what you know. Take your time.'
    : review ? 'Try a fresh question about something you learned earlier.'
    : product ? 'Find out how many lights shine on the wall without counting them one by one.'
    : 'Look at an example, then try one on your own. Open Sky to browse lessons.'
  return {
    label: resume ? 'Welcome back · ' + activity : activity, title, detail, href,
    action: resume ? 'Resume' : check ? 'Open the quiz' : review ? 'Open review' : 'Start today’s lesson',
  }
}

type Props = { ready: boolean; offline: boolean; reconnect: () => void }

export default function FamilyEntry({ ready, offline, reconnect }: Props) {
  const [next, setNext] = useState<RecommendationRes | null>(null)
  const [sky, setSky] = useState<Grade4SkyResponse | null>(null)
  const [discovery, setDiscovery] = useState<string | null>(null)
  const [failed, setFailed] = useState(false)
  const [attempt, setAttempt] = useState(0)
  const [continuity, setContinuity] = useState<string | null>(null)
  const [doneToday, setDoneToday] = useState(false)
  useEffect(() => {
    if (!ready) return
    let live = true
    let revision = 0
    const refresh = () => {
      const request = ++revision
      getNext().then(result => {
        if (!live || request !== revision) return
        setNext(result)
        setFailed(false)
      }).catch(() => { if (live && request === revision) setFailed(true) })
      loadSky()
    }
    const loadSky = () => {
      const request = revision
      void getGrade4Sky().then(skyRes => {
        if (!live || request !== revision) return
        if (!skyRes) {
          setSky(null)
          setDiscovery(null)
          return
        }
        setSky(skyRes)
        const note = detectSkyDiscovery(skyRes)
        if (note) {
          setDiscovery(note)
          markSkySeen(skyRes)
        } else {
          setDiscovery(null)
        }
      }).catch(() => {})
    }
    const syncLocal = () => {
      setContinuity(readHomeContinuity())
      setDoneToday(isStudyBlockCompletedToday())
    }
    const onAuthChanged = () => {
      syncLocal()
      setSky(null)
      setDiscovery(null)
      setNext(null)
      refresh()
    }
    syncLocal()
    const stop = watchFamilyProgress(refresh, onAuthChanged, syncLocal)
    refresh()
    return () => {
      live = false
      stop()
    }
  }, [ready, attempt])
  const baseCard = offline || failed ? unavailable : next ? describe(next) : null
  const card = baseCard && doneToday && !offline && !failed && next?.primary?.id !== 'paused' && baseCard.href
    ? {
        ...baseCard,
        detail: 'You wrapped up your study time for today. Come back anytime if you want to keep going.',
      }
    : baseCard
  const retry = () => {
    if (offline) return reconnect()
    setFailed(false)
    setNext(null)
    setAttempt(a => a + 1)
  }
  const lit = next?.family?.lit === true || (sky?.lit_stars ?? 0) > 0
  // Saved progress and pending work take priority over Sky decorations.
  const homeNote = continuity || (next?.family?.resume ? null : discovery)
  return <section className={styles.arrival} aria-label="Next up" aria-busy={!card}>
    <div className={styles.landscape}>
      <Observatory lit={lit} evolution={sky?.observatory} />
    </div>
    <div className={styles.copy} aria-live="polite">
      {card ? <>
        <div className={styles.overline}>{card.label}</div>
        <h1>{card.title}</h1>
        <p>{card.detail}</p>
        {homeNote && !offline && !failed && next?.primary?.id !== 'paused' && (
          <p className={styles.continuity} data-testid="home-continuity">{homeNote}</p>
        )}
        {card.href ? (
          <Link className={styles.action} href={card.href} prefetch={false}>
            {card.action}
            <ChevronRight size={22} isAnimated={false} />
          </Link>
        ) : card.action ? (
          <button className={styles.action} type="button" onClick={retry}>{card.action}</button>
        ) : null}
      </> : <p role="status">Finding your next task…</p>}
    </div>
  </section>
}
