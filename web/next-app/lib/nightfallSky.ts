import type { Grade4SkyChartedReason, Grade4SkyResponse, Grade4SkyStarTier } from './api'
import { currentNightfallLearnerKey, FAMILY_PAUSE_CHANGE } from './nightfallStudyBlock'

// Both Home and Sky are views of the same progress. Revisit without polling.
// A storage change can precede the server write so also refresh on return.
export function watchFamilyProgress(refresh: () => void, onAuthChanged: () => void, syncLocal?: () => void): () => void {
  let timer: ReturnType<typeof setTimeout> | undefined
  const revisit = () => {
    if (document.visibilityState === 'hidden') return
    syncLocal?.()
    clearTimeout(timer)
    timer = setTimeout(refresh, 300)
  }
  const onStorage = (event: StorageEvent) => {
    if (event.key === FAMILY_PAUSE_CHANGE || event.key === 'mathua_g4_lesson_closed') {
      refresh()
      return
    }
    if (event.key === null || ['mathua_guest_id', 'mathua_user', 'mathua_guest_token', 'mathua_token'].includes(event.key)) {
      onAuthChanged()
      return
    }
    syncLocal?.()
    if (event.key.startsWith('mathua_nightfall_last_done:') || (event.key.startsWith('mathua_g4_lesson_state:') && !event.newValue)) {
      clearTimeout(timer)
      refresh()
    } else if (event.key.startsWith('mathua_g4_lesson_state:')) {
      revisit()
    }
  }
  const onShow = (event: PageTransitionEvent) => { if (event.persisted) revisit() }
  window.addEventListener('auth-changed', onAuthChanged)
  window.addEventListener('storage', onStorage)
  window.addEventListener('focus', revisit)
  window.addEventListener('pageshow', onShow)
  document.addEventListener('visibilitychange', revisit)
  return () => {
    clearTimeout(timer)
    window.removeEventListener('auth-changed', onAuthChanged)
    window.removeEventListener('storage', onStorage)
    window.removeEventListener('focus', revisit)
    window.removeEventListener('pageshow', onShow)
    document.removeEventListener('visibilitychange', revisit)
  }
}

const SKY_SEEN_PREFIX = 'mathua_nightfall_sky_seen:'

export interface SkySeenSnapshot {
  litStars: number
  completedIds: string[]
  lighthouse: boolean
  fireflies: boolean
  aurora: boolean
  telescopeGleam: boolean
}

let memorySkySeen: SkySeenSnapshot | null = null

export function skyTierTitle(tier: Grade4SkyStarTier, chartedReason?: Grade4SkyChartedReason, unlocked = true): string {
  switch (tier) {
    case 'golden':
      return 'Golden star · Earned retention'
    case 'starlit':
      return 'Starlit · Solved on your own'
    case 'charted':
      if (chartedReason === 'placed_unsure' || chartedReason === 'placed_partly_unsure') {
        return unlocked ? 'Charted · Ready to practice' : 'Charted · Practice ahead'
      }
      if (!unlocked && (chartedReason === 'placed_missed' || chartedReason === 'placed_mixed')) return 'Charted · Practice ahead'
      if (chartedReason === 'placed_corrected') return 'Charted · Corrected on retry'
      if (chartedReason === 'placed_mixed') return 'Charted · Keep practicing'
      if (chartedReason === 'placed_missed') return 'Charted · Ready to practice'
      if (chartedReason === 'placed_clear') return 'Charted · Seen in starting check'
      if (chartedReason === 'placed_inferred') return 'Charted · Estimated from check'
      if (chartedReason === 'practiced') return 'Charted · Practiced'
      return 'Charted · Placed or practiced'
    default:
      return 'Uncharted · Ahead'
  }
}

export const skyCheckGuide = "Follow the next step on Learn. It shows quizzes and reviews when they're ready. Get fresh questions right on your own to light a star."

export function skyTierDetail(tier: Grade4SkyStarTier, chartedReason?: Grade4SkyChartedReason, unlocked = true): string {
  switch (tier) {
    case 'golden':
      return 'Earned on a later review. Earned stars stay lit forever, even if a skill comes back for a quick refresh.'
    case 'starlit':
      return 'You demonstrated this skill independently. A later review can turn it gold.'
    case 'charted':
      if (chartedReason === 'placed_unsure' || chartedReason === 'placed_partly_unsure') {
        const message = chartedReason === 'placed_unsure'
          ? "You chose “I don't know” for this skill in your starting check."
          : "You chose “I don't know” for part of this skill in your starting check."
        return message + (unlocked ? ' Practice this lesson when you are ready.' : ' You can practice when the lesson opens.')
      }
      if (!unlocked && (chartedReason === 'placed_missed' || chartedReason === 'placed_mixed')) {
        return chartedReason === 'placed_missed'
          ? 'Missed in your starting check. You can practice this skill when the lesson opens.'
          : 'You got some answers right in your starting check. You can practice more when the lesson opens.'
      }
      if (chartedReason === 'placed_corrected') {
        return 'You corrected an answer on your second try in the starting check.'
      }
      if (chartedReason === 'placed_mixed') {
        return 'You got some answers right and missed others in your starting check.'
      }
      if (chartedReason === 'placed_missed') {
        return 'Missed in your starting check.'
      }
      if (chartedReason === 'placed_clear') {
        return 'Answered correctly in your starting check.'
      }
      if (chartedReason === 'placed_inferred') {
        return 'We used your starting check to estimate where to start this lesson.'
      }
      if (chartedReason === 'practiced') {
        return 'Practiced so far.'
      }
      return 'Placed or practiced so far.'
    default:
      return 'Waiting ahead in your Grade 4 sky.'
  }
}

function toSnapshot(sky: Grade4SkyResponse): SkySeenSnapshot {
  return {
    litStars: sky.lit_stars,
    completedIds: sky.constellations.filter(c => c.completed).map(c => c.id),
    lighthouse: sky.observatory.lighthouse,
    fireflies: sky.observatory.fireflies,
    aurora: sky.observatory.aurora,
    telescopeGleam: sky.observatory.telescope_gleam,
  }
}

function readSkySeen(learnerKey: string): SkySeenSnapshot | null {
  if (!learnerKey) return memorySkySeen
  try {
    if (typeof localStorage !== 'undefined') {
      const raw = localStorage.getItem(SKY_SEEN_PREFIX + learnerKey)
      if (!raw) return null
      const parsed = JSON.parse(raw) as Partial<SkySeenSnapshot>
      if (typeof parsed.litStars !== 'number') return null
      return {
        litStars: parsed.litStars,
        completedIds: Array.isArray(parsed.completedIds)
          ? parsed.completedIds.filter((id): id is string => typeof id === 'string')
          : [],
        lighthouse: parsed.lighthouse === true,
        fireflies: parsed.fireflies === true,
        aurora: parsed.aurora === true,
        telescopeGleam: parsed.telescopeGleam === true,
      }
    }
  } catch {
    return null
  }
  return null
}

export function markSkySeen(sky: Grade4SkyResponse, learnerKey = currentNightfallLearnerKey()): void {
  const snap = toSnapshot(sky)
  if (!learnerKey) {
    memorySkySeen = snap
    return
  }
  try {
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem(SKY_SEEN_PREFIX + learnerKey, JSON.stringify(snap))
    }
  } catch {
    // Ignore storage quota failures.
  }
}

// Compares the current sky against the learner's last-seen snapshot and returns
// at most one calm, truthful discovery sentence without interrupting lessons.
export function detectSkyDiscovery(
  sky: Grade4SkyResponse,
  learnerKey = currentNightfallLearnerKey(),
): string | null {
  const prev = readSkySeen(learnerKey)
  if (!prev) {
    markSkySeen(sky, learnerKey)
    return null
  }
  const prevSet = new Set(prev.completedIds)
  for (const c of sky.constellations) {
    if (c.completed && !prevSet.has(c.id)) {
      return `You completed ${c.name} constellation.`
    }
  }
  if (sky.observatory.aurora && !prev.aurora) {
    return 'An aurora appeared above the observatory.'
  }
  if (sky.observatory.fireflies && !prev.fireflies) {
    return 'Fireflies appeared by the harbor.'
  }
  if (sky.observatory.lighthouse && !prev.lighthouse) {
    return 'The harbor lighthouse began shining.'
  }
  if (sky.observatory.telescope_gleam && !prev.telescopeGleam) {
    return 'The observatory telescope caught starlight.'
  }
  if (sky.lit_stars > prev.litStars) {
    return sky.lit_stars - prev.litStars === 1
      ? 'A new star lit in your night sky.'
      : `${sky.lit_stars - prev.litStars} new stars lit in your night sky.`
  }
  return null
}

export function resetSkySeenForTests(): void {
  memorySkySeen = null
}
