'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import {
  getGrade4Sky,
  type Grade4SkyAchievement,
  type Grade4SkyConstellation,
  type Grade4SkyResponse,
  type Grade4SkyStar,
  type Grade4SkyStarTier,
} from '../../lib/api'
import { markSkySeen, skyCheckGuide, skyTierDetail, skyTierTitle, watchFamilyProgress } from '../../lib/nightfallSky'
import { Observatory } from './Observatory'
import styles from './NightSkyMap.module.css'

function dotClassForStar(star: Grade4SkyStar): string {
  switch (star.tier) {
    case 'golden':
      return styles.dotGolden
    case 'starlit':
      return styles.dotStarlit
    case 'charted':
      return star.charted_reason === 'placed_missed' ? styles.dotChartedQueued : styles.dotCharted
    default:
      return styles.dotUnlit
  }
}

function starFillForTier(tier: Grade4SkyStarTier): string {
  switch (tier) {
    case 'golden':
      return '#ffd87a'
    case 'starlit':
      return '#f4f9ff'
    case 'charted':
      return '#738db8'
    default:
      return '#33486e'
  }
}

interface StarPoint {
  x: number
  y: number
}

function starCoords(index: number, total: number): StarPoint {
  if (total <= 1) return { x: 140, y: 46 }
  const x = 22 + (236 * index) / (total - 1)
  const wave = [28, 60, 34, 66, 26, 54]
  const y = wave[index % wave.length]
  return { x, y }
}

function AchievementEmblem({ id }: { id: string }) {
  switch (id) {
    case 'first_light':
      return (
        <svg aria-hidden="true" viewBox="0 0 24 24" width="24" height="24" fill="currentColor">
          <path d="M12 2l2.1 6.4L20.5 12l-6.4 3.6L12 22l-2.1-6.4L3.5 12l6.4-3.6L12 2z" />
        </svg>
      )
    case 'the_comeback':
      return (
        <svg aria-hidden="true" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M4 17l5-5 4 3 7-8" />
          <path d="M15 7h5v5" />
        </svg>
      )
    case 'star_keeper':
      return (
        <svg aria-hidden="true" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="1.8">
          <circle cx="12" cy="12" r="8" />
          <path d="M12 6l1.4 4.2L17.5 12l-4.1 1.8L12 18l-1.4-4.2L6.5 12l4.1-1.8L12 6z" fill="currentColor" stroke="none" />
        </svg>
      )
    case 'fraction_navigator':
      return (
        <svg aria-hidden="true" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="1.9">
          <polygon points="12,3 21,19 3,19" />
          <line x1="12" y1="3" x2="12" y2="19" />
        </svg>
      )
    case 'constellation_keeper':
      return (
        <svg aria-hidden="true" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="1.7">
          <path d="M4 16l5-6 6 2 5-7" />
          <circle cx="4" cy="16" r="2" fill="currentColor" />
          <circle cx="9" cy="10" r="2" fill="currentColor" />
          <circle cx="15" cy="12" r="2" fill="currentColor" />
          <circle cx="20" cy="5" r="2" fill="currentColor" />
        </svg>
      )
    default:
      return (
        <svg aria-hidden="true" viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" strokeWidth="1.8">
          <path d="M9 5h6l1 10H8L9 5z" />
          <path d="M7 5h10M12 2v3M9 19h6" />
        </svg>
      )
  }
}

function ConstellationCard({
  constellation,
  stars,
  selectedId,
  onSelect,
}: {
  constellation: Grade4SkyConstellation
  stars: Grade4SkyStar[]
  selectedId: string
  onSelect: (star: Grade4SkyStar) => void
}) {
  const coreStars = stars.filter(s => s.is_core)
  const chartStars = coreStars.length > 0 ? coreStars : stars
  const points = chartStars.map((_, idx) => starCoords(idx, chartStars.length))
  const pathData = points.map((pt, idx) => `${idx === 0 ? 'M' : 'L'}${pt.x.toFixed(1)} ${pt.y.toFixed(1)}`).join(' ')
  const lineColor = constellation.golden_completed
    ? '#ffd87a'
    : constellation.completed
      ? '#dceeff'
      : '#3b5480'

  return (
    <article
      className={`${styles.constellationCard} ${constellation.completed ? styles.constellationComplete : ''}`}
      id={`sky-strand-${constellation.id}`}
      tabIndex={-1}
      data-testid={`constellation-${constellation.id}`}
    >
      <div className={styles.constellationHeader}>
        <h3 className={styles.constellationName}>{constellation.name}</h3>
        <span className={styles.constellationCount}>
          {constellation.core_lit} of {constellation.core_total} core lit
        </span>
      </div>
      <p className={styles.constellationStrand}>{constellation.strand}</p>
      <svg aria-hidden="true" viewBox="0 0 280 92" className={styles.starChart}>
        {points.length > 1 && (
          <path
            d={pathData}
            fill="none"
            stroke={lineColor}
            strokeWidth={constellation.completed ? 2 : 1.1}
            strokeDasharray={constellation.completed ? undefined : '3 5'}
            opacity={constellation.completed ? 0.95 : 0.6}
          />
        )}
        {chartStars.map((star, idx) => {
          const pt = points[idx]
          const isLit = star.tier === 'starlit' || star.tier === 'golden'
          return (
            <g key={star.concept_id}>
              {star.tier === 'golden' && <circle cx={pt.x} cy={pt.y} r="8" fill="#ffd87a" opacity="0.28" />}
              {star.tier === 'starlit' && <circle cx={pt.x} cy={pt.y} r="6.5" fill="#e6f2ff" opacity="0.24" />}
              <circle
                cx={pt.x}
                cy={pt.y}
                r={isLit ? 4 : 2.7}
                fill={starFillForTier(star.tier)}
              />
            </g>
          )
        })}
      </svg>
      <div className={styles.starList}>
        {stars.map(star => {
          const active = star.concept_id === selectedId
          const coreId = star.is_core ? `sky-core-${star.concept_id}` : undefined
          const availability = active && !star.unlocked
            ? `sky-ahead-${star.concept_id}`
            : active && star.cooldown_active ? `sky-cooldown-${star.concept_id}` : undefined
          return (
            <div key={star.concept_id} className={styles.starItem}>
              <button
                type="button"
                aria-pressed={active}
                aria-label={star.title}
                aria-describedby={[coreId, availability].filter(Boolean).join(' ') || undefined}
                onClick={event => {
                  const item = event.currentTarget.parentElement
                  onSelect(star)
                  // Keep the action or availability message in view after the row wraps.
                  requestAnimationFrame(() => item?.scrollIntoView?.({ block: 'nearest' }))
                }}
                className={`${styles.starButton} ${active ? styles.starButtonSelected : ''}`}
              >
                <span className={`${styles.dot} ${dotClassForStar(star)}`} aria-hidden="true" />
                <span>{star.title}</span>
                {coreId && <span id={coreId} className="shrink-0 font-semibold text-[#ffd479]">Core</span>}
              </button>
              {active && !star.unlocked && (
                <span className={styles.detailBadge} id={`sky-ahead-${star.concept_id}`}>
                  This lesson is not open yet.
                </span>
              )}
              {active && !star.unlocked && (
                <Link
                  href={`/learn?concept=${encodeURIComponent(star.concept_id)}`}
                  prefetch={false}
                  className={styles.starVisitInline}
                >
                  See what to practice first
                </Link>
              )}
              {active && star.unlocked && star.cooldown_active && (
                <span className={styles.detailBadge} id={`sky-cooldown-${star.concept_id}`}>
                  Taking a short break. Come back fresh later.
                </span>
              )}
              {active && star.unlocked && !star.cooldown_active && (
                <Link
                  href={`/learn?concept=${encodeURIComponent(star.concept_id)}`}
                  prefetch={false}
                  className={styles.starVisitInline}
                  data-testid={`sky-open-${star.concept_id}`}
                >
                  {star.lesson_saved ? 'Resume' : 'Open'} {star.title} →
                </Link>
              )}
              {active && (
                <a
                  className={styles.starProgress}
                  href={`/sky?concept=${encodeURIComponent(star.concept_id)}#sky-progress`}
                  aria-label={`See progress for ${star.title}`}
                  onClick={event => {
                    if (event.button || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
                    event.preventDefault()
                    history.replaceState(null, '', event.currentTarget.href)
                    revealProgress()
                  }}
                >
                  See progress
                </a>
              )}
            </div>
          )
        })}
      </div>
    </article>
  )
}

function AchievementCard({ item }: { item: Grade4SkyAchievement }) {
  return (
    <article
      className={`${styles.achievementCard} ${item.earned ? styles.achievementEarned : ''}`}
      data-testid={`achievement-${item.id}`}
      data-earned={String(item.earned)}
    >
      <div className={styles.achievementIcon}>
        <AchievementEmblem id={item.id} />
      </div>
      <div className="min-w-0">
        <h3 className={styles.achievementTitle}>{item.title}</h3>
        <p className={styles.achievementDesc}>{item.description}</p>
        {item.earned && (
          <p className={styles.achievementDate}>
            {item.earned_at ? `Earned ${item.earned_at}` : 'Earned'}
          </p>
        )}
      </div>
    </article>
  )
}

function SkyHero({ sky }: { sky: Grade4SkyResponse }) {
  const summaryBits = [`${sky.lit_stars} of ${sky.total_stars} stars lit`]
  if (sky.golden_stars > 0) summaryBits.push(`${sky.golden_stars} golden`)
  if (sky.charted_stars > 0) summaryBits.push(`${sky.charted_stars} charted`)
  return (
    <div className={styles.hero}>
      <div className={styles.heroScene}>
        <Observatory
          compact={false}
          lit={sky.lit_stars > 0}
          still
          evolution={sky.observatory}
          className={styles.heroSvg}
        />
      </div>
      <div className={styles.heroBody}>
        <div className={styles.kicker}>Lantern Observatory</div>
        <h1 className={styles.title}>Your Night Sky</h1>
        <p className={styles.summary}>{summaryBits.join(' · ')}</p>
        <div className={styles.legend} aria-label="Star legend">
          <span className={styles.legendItem}><span className={`${styles.dot} ${styles.dotGolden}`} />Golden · Earned retention</span>
          <span className={styles.legendItem}><span className={`${styles.dot} ${styles.dotStarlit}`} />Starlit · Solved on your own</span>
          <span className={styles.legendItem}><span className={`${styles.dot} ${styles.dotCharted}`} />Charted · Placed or practiced</span>
          <span className={styles.legendItem}><span className={`${styles.dot} ${styles.dotUnlit}`} />Uncharted</span>
        </div>
        {sky.lit_stars === 0 && (
          <p className={styles.summary} data-testid="sky-how-stars-light">
            Lessons chart a star. {skyCheckGuide}
          </p>
        )}
      </div>
    </div>
  )
}

function StarDetailCard({ star, showCheckGuide }: { star: Grade4SkyStar; showCheckGuide: boolean }) {
  const resting = star.unlocked && Boolean(star.cooldown_active)
  return (
    <div className={styles.detailCard} id="sky-progress" tabIndex={-1} aria-live="polite" data-testid="star-detail-card">
      <div className={styles.detailHead}>
        <h2 className={styles.detailTitle}>{star.title}</h2>
        <span className={styles.detailBadge}>
          {resting ? 'Taking a short break' : star.lesson_saved ? 'Lesson started' : skyTierTitle(star.tier, star.charted_reason, star.unlocked)}
        </span>
      </div>
      <p className={styles.detailMeta}>
        {star.strand} · {resting
          ? 'Your place is saved. Take a break on this topic for now and come back fresh later.'
          : star.lesson_saved
            ? (star.unlocked ? 'Your place is saved. Continue where you left off.' : 'Your place is saved until this lesson opens again.')
            : skyTierDetail(star.tier, star.charted_reason, star.unlocked)}
        {showCheckGuide && star.tier === 'charted' && star.unlocked && !resting && !star.lesson_saved ? ` ${skyCheckGuide}` : ''}
        {star.first_lit_at ? ` First lit ${star.first_lit_at}.` : ''}
      </p>
      {star.unlocked && !resting && (
        <Link
          href={`/learn?concept=${encodeURIComponent(star.concept_id)}`}
          prefetch={false}
          className={styles.detailAction}
        >
          Visit this lesson
        </Link>
      )}
    </div>
  )
}

function revealProgress() {
  const card = document.getElementById('sky-progress')
  card?.focus({ preventScroll: true })
  card?.scrollIntoView?.({ block: 'start' })
}

export default function NightSkyMap() {
  const [sky, setSky] = useState<Grade4SkyResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [selected, setSelected] = useState<Grade4SkyStar | null>(null)

  useEffect(() => {
    let live = true
    let revision = 0
    let initial = true
    async function load() {
      const request = ++revision
      const data = await getGrade4Sky()
      if (!live || request !== revision) return
      setSky(data)
      setLoading(false)
      if (!data) return
      markSkySeen(data)
      const requested = initial ? new URLSearchParams(location.search).get('concept') : null
      const fallback = data.stars.find(s => s.concept_id === requested)
        ?? data.stars.find(s => s.tier === 'golden' || s.tier === 'starlit')
        ?? data.stars[0]
        ?? null
      setSelected(prev => data.stars.find(s => s.concept_id === prev?.concept_id) ?? fallback)
      initial = false
    }
    const stop = watchFamilyProgress(() => { void load() }, () => {
      setSelected(null)
      setSky(null)
      setLoading(true)
      void load()
    })
    void load()
    return () => {
      live = false
      stop()
    }
  }, [])

  useEffect(() => {
    if (!loading && location.hash === '#sky-progress') revealProgress()
  }, [loading])

  if (loading || !sky) {
    return (
      <section className={styles.page} aria-label="Your night sky">
        <Link href="/learn" prefetch={false} className={styles.backLink}>← Back to Learn</Link>
        <div className={styles.statusCard} role={loading ? 'status' : undefined}>
          {loading ? 'Charting your night sky…' : 'Could not open your night sky right now. Head back to Learn and try again in a moment.'}
        </div>
      </section>
    )
  }

  const starsByConstellation = new Map<string, Grade4SkyStar[]>()
  for (const star of sky.stars) {
    const list = starsByConstellation.get(star.constellation_id)
    if (list) list.push(star)
    else starsByConstellation.set(star.constellation_id, [star])
  }

  return (
    <section className={styles.page} aria-label="Your night sky" data-testid="night-sky-page">
      <Link href="/learn" prefetch={false} className={styles.backLink}>← Back to Learn</Link>
      <SkyHero sky={sky} />
      {selected && <StarDetailCard star={selected} showCheckGuide={sky.lit_stars > 0} />}
      <h2 className={styles.sectionTitle}>Constellations</h2>
      <nav aria-label="Jump to a subject" className="flex flex-wrap gap-1">
        {sky.constellations.map(c => (
          <a key={c.id} className={styles.starProgress} href={`#sky-strand-${c.id}`}>
            {c.strand}
          </a>
        ))}
      </nav>
      <div className={styles.grid}>
        {sky.constellations.map(c => (
          <ConstellationCard
            key={c.id}
            constellation={c}
            stars={starsByConstellation.get(c.id) ?? []}
            selectedId={selected?.concept_id ?? ''}
            onSelect={setSelected}
          />
        ))}
      </div>
      <h2 className={styles.sectionTitle}>Milestones</h2>
      <div className={styles.achievementsGrid}>
        {sky.achievements.map(item => (
          <AchievementCard key={item.id} item={item} />
        ))}
      </div>
    </section>
  )
}
