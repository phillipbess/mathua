import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import { skyTierDetail, detectSkyDiscovery, markSkySeen, resetSkySeenForTests } from '../lib/nightfallSky'
import { markStudyBlockDoneToday, resetStudyBlockMemoryForTests } from '../lib/nightfallStudyBlock'
import ChoiceOptions from '../components/ChoiceOptions'
import FamilyEntry from '../components/nightfall/FamilyEntry'
import NightSkyMap from '../components/nightfall/NightSkyMap'
import SkyPage from '../app/sky/page'

vi.mock('next/navigation', () => ({
  usePathname: () => '/sky',
  notFound: () => { throw new Error('NEXT_NOT_FOUND') },
}))

vi.mock('../lib/api', async importOriginal => {
  const actual = await importOriginal<typeof import('../lib/api')>()
  return {
    ...actual,
    getNext: vi.fn(),
    getGrade4Sky: vi.fn(),
  }
})

vi.mock('../lib/auth', async importOriginal => {
  const actual = await importOriginal<typeof import('../lib/auth')>()
  return {
    ...actual,
    getToken: vi.fn(() => null),
    getUserInfo: vi.fn(() => null),
    getGuestId: vi.fn(() => 'sky-learner-1'),
  }
})

const sampleSky: api.Grade4SkyResponse = {
  total_stars: 74,
  lit_stars: 14,
  golden_stars: 4,
  charted_stars: 3,
  stars: [
    {
      concept_id: 'frac.ops.compare',
      title: 'Comparing fractions',
      strand: 'Fractions and decimals',
      constellation_id: 'prism',
      is_core: true,
      tier: 'golden',
      first_lit_at: '2026-12-03',
      unlocked: true,
    },
    {
      concept_id: 'arith.add.four_digit',
      title: 'Four-digit addition',
      strand: 'Addition and subtraction',
      constellation_id: 'bridge',
      is_core: true,
      tier: 'starlit',
      first_lit_at: '2026-12-10',
      unlocked: true,
    },
    {
      concept_id: 'arith.round.thousands',
      title: 'Rounding to the nearest thousand',
      strand: 'Number and place value',
      constellation_id: 'compass',
      is_core: true,
      tier: 'charted',
      unlocked: true,
    },
    {
      concept_id: 'geo.basic.angles',
      title: 'Angle size and turns',
      strand: 'Geometry',
      constellation_id: 'sextant',
      is_core: true,
      tier: 'unlit',
      unlocked: false,
    },
  ],
  constellations: [
    { id: 'compass', name: 'The Compass', strand: 'Number and place value', core_total: 5, core_lit: 0, core_golden: 0, total_stars: 8, lit_stars: 0, golden_stars: 0, completed: false, golden_completed: false },
    { id: 'bridge', name: 'The Bridge', strand: 'Addition and subtraction', core_total: 3, core_lit: 3, core_golden: 1, total_stars: 14, lit_stars: 3, golden_stars: 1, completed: true, golden_completed: false },
    { id: 'lantern_array', name: 'The Lantern Array', strand: 'Multiplication, division and factors', core_total: 16, core_lit: 4, core_golden: 1, total_stars: 23, lit_stars: 4, golden_stars: 1, completed: false, golden_completed: false },
    { id: 'prism', name: 'The Prism', strand: 'Fractions and decimals', core_total: 12, core_lit: 7, core_golden: 2, total_stars: 15, lit_stars: 7, golden_stars: 2, completed: false, golden_completed: false },
    { id: 'sextant', name: 'The Sextant', strand: 'Geometry', core_total: 8, core_lit: 0, core_golden: 0, total_stars: 8, lit_stars: 0, golden_stars: 0, completed: false, golden_completed: false },
    { id: 'spyglass', name: 'The Spyglass', strand: 'Measurement, data and patterns', core_total: 4, core_lit: 0, core_golden: 0, total_stars: 6, lit_stars: 0, golden_stars: 0, completed: false, golden_completed: false },
  ],
  achievements: [
    { id: 'first_light', title: 'First Light', description: 'Solve a skill on your own to light your first star.', earned: true, earned_at: '2026-12-03' },
    { id: 'the_comeback', title: 'The Comeback', description: 'Work through a tricky skill and solve a fresh problem on your own.', earned: true, earned_at: '2026-12-09' },
    { id: 'star_keeper', title: 'Star Keeper', description: 'Keep a skill sharp on a review a week or more later.', earned: true, earned_at: '2026-12-12' },
    { id: 'fraction_navigator', title: 'Fraction Navigator', description: 'Light every core fourth-grade fraction star.', earned: false },
    { id: 'constellation_keeper', title: 'Constellation Keeper', description: 'Complete a constellation of core fourth-grade skills.', earned: true },
    { id: 'steady_lantern', title: 'Steady Lantern', description: 'Show up to explore math on three different days.', earned: true, earned_at: '2026-12-05' },
  ],
  observatory: {
    lit_lanterns: 7,
    telescope_gleam: true,
    lighthouse: true,
    fireflies: true,
    aurora: true,
  },
}

describe('Living Night Sky, evolving Observatory, Home acknowledgment and choice clarity', () => {
  const originalGrade4 = process.env.MATHUA_GRADE4

  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    resetSkySeenForTests()
    resetStudyBlockMemoryForTests()
    process.env.MATHUA_GRADE4 = '1'
    vi.mocked(auth.getGuestId).mockReturnValue('sky-learner-1')
  })

  afterEach(() => {
    cleanup()
    if (originalGrade4 === undefined) delete process.env.MATHUA_GRADE4
    else process.env.MATHUA_GRADE4 = originalGrade4
  })

  it('renders 6 constellations, 4 honest star tiers, evolving Observatory layers and illustrated achievements', async () => {
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce(sampleSky)

    render(<NightSkyMap />)
    const page = await screen.findByTestId('night-sky-page')
    expect(page).toHaveTextContent('14 of 74 stars lit · 4 golden · 3 charted')
    expect(page).toHaveTextContent('Golden · Earned retention')
    expect(page.querySelector('[data-observatory-aurora="true"]')).not.toBeNull()
    expect(page.querySelector('[data-observatory-lighthouse="true"]')).not.toBeNull()
    expect(page.querySelector('[data-observatory-fireflies="true"]')).not.toBeNull()
    expect(page.querySelector('[data-observatory-telescope="true"]')).not.toBeNull()

    const jump = screen.getByRole('link', { name: 'Geometry' })
    expect(jump).toHaveAttribute('href', '#sky-strand-sextant')
    expect(screen.getByTestId('constellation-sextant')).toHaveAttribute('id', 'sky-strand-sextant')
    expect(screen.getByTestId('constellation-sextant')).toHaveAttribute('tabindex', '-1')
    expect(screen.getByTestId('constellation-bridge')).toHaveTextContent('The Bridge')
    expect(screen.getByTestId('constellation-prism')).toHaveTextContent('The Prism')
    expect(screen.getByTestId('achievement-the_comeback')).toHaveAttribute('data-earned', 'true')
    expect(screen.getByTestId('achievement-fraction_navigator')).toHaveAttribute('data-earned', 'false')

    // First lit star is selected by default with honest tier + first lit date + lesson link.
    const detail = screen.getByTestId('star-detail-card')
    expect(detail).toHaveTextContent('Comparing fractions')
    expect(detail).toHaveTextContent('Golden star · Earned retention')
    expect(detail).toHaveTextContent('Earned stars stay lit forever')
    expect(detail).toHaveTextContent('First lit 2026-12-03.')
    expect(screen.getByRole('link', { name: 'Visit this lesson' })).toHaveAttribute(
      'href',
      '/learn?concept=frac.ops.compare',
    )

    // Selecting a locked unlit star omits the lesson link and explains its tier honestly.
    const ahead = screen.getByRole('button', { name: 'Angle size and turns' })
    fireEvent.click(ahead)
    expect(ahead).toHaveAccessibleDescription('Core This lesson is not open yet.')
    expect(ahead.nextElementSibling).toHaveTextContent('This lesson is not open yet.')
    expect(ahead.nextElementSibling).toBeVisible()
    expect(screen.getByRole('link', { name: 'See what to practice first' })).toHaveAttribute(
      'href', '/learn?concept=geo.basic.angles',
    )
    expect(screen.getByTestId('star-detail-card')).toHaveTextContent('Uncharted · Ahead')
    expect(screen.queryByRole('link', { name: 'Visit this lesson' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Comparing fractions' }))
    expect(ahead).toHaveAccessibleDescription('Core')
    expect(screen.queryByText('This lesson is not open yet.')).toBeNull()
  })

  it('keeps a starting-check miss separate from lesson availability', async () => {
    const stars = sampleSky.stars.map(star => star.tier === 'unlit'
      ? { ...star, tier: 'charted' as const, charted_reason: 'placed_missed' as const, unlocked: false } : star)
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({ ...sampleSky, stars })
    render(<NightSkyMap />)
    fireEvent.click(await screen.findByRole('button', { name: 'Angle size and turns' }))
    const detail = screen.getByTestId('star-detail-card')
    expect(detail).toHaveTextContent('when the lesson opens')
    expect(detail).not.toHaveTextContent('Ready to practice')
  })

  it('shows an ungraded saved lesson without claiming practice or credit', async () => {
    const stars = sampleSky.stars.map(star => star.tier === 'unlit' ? { ...star, unlocked: true, lesson_saved: true } : star)
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({ ...sampleSky, stars })
    render(<NightSkyMap />)
    fireEvent.click(await screen.findByRole('button', { name: 'Angle size and turns' }))
    expect(screen.getByTestId('star-detail-card')).toHaveTextContent('Your place is saved')
    expect(screen.getByRole('link', { name: 'Resume Angle size and turns →' })).toBeVisible()
    expect(screen.queryByText(/Waiting ahead/)).toBeNull()
  })

  it('tracks quiet discoveries per learner and shows calm same-day Done acknowledgment on Home', async () => {
    const baseSky: api.Grade4SkyResponse = {
      ...sampleSky,
      lit_stars: 1,
      golden_stars: 0,
      constellations: sampleSky.constellations.map(c => ({ ...c, completed: false })),
      observatory: { lit_lanterns: 1, telescope_gleam: false, lighthouse: false, fireflies: false, aurora: false },
    }
    markSkySeen(baseSky, 'sky-learner-1')
    expect(detectSkyDiscovery({ ...baseSky, observatory: { ...baseSky.observatory, fireflies: true } }, 'sky-learner-1')).toBe(
      'Fireflies appeared by the harbor.',
    )
    // Another learner never inherits learner 1's discovery baseline.
    expect(detectSkyDiscovery(sampleSky, 'sky-learner-2')).toBeNull()

    // 1. Same-day Done for today with a pending Resume preserves calm finish copy and
    // keeps Resume priority over Sky decorations (fireflies must not displace pending work).
    markStudyBlockDoneToday(Date.now(), 'sky-learner-1')
    const basePrimary = {
      id: 'arith.add.four_digit',
      conceptId: 'arith.add.four_digit',
      conceptTitle: 'Four-digit addition',
      kind: 'learn',
      reason: 'new',
      priority: 100,
      action: { type: 'learn', href: '/learn?concept=arith.add.four_digit' },
      badge: 'New',
      detail: 'Next scheduled lesson',
      cta: 'Start',
    }
    vi.mocked(api.getNext).mockResolvedValueOnce({
      primary: basePrimary,
      family: { resume: 'study', href: '/learn?concept=arith.add.four_digit', title: 'Four-digit addition' },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({
      ...baseSky,
      observatory: { ...baseSky.observatory, fireflies: true },
    })

    const withResume = render(<FamilyEntry ready offline={false} reconnect={() => {}} />)
    expect(await screen.findByText('You wrapped up your study time for today. Come back anytime if you want to keep going.')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Resume' })).toHaveAttribute('href', '/learn?concept=arith.add.four_digit')
    expect(screen.queryByTestId('home-continuity')).toBeNull()
    expect(screen.queryByText(/Fireflies appeared/i)).toBeNull()
    withResume.unmount()

    // 2. On a neutral Home (no pending Resume), the quiet Sky discovery note appears alongside Done.
    markSkySeen(baseSky, 'sky-learner-1')
    vi.mocked(api.getNext).mockResolvedValueOnce({
      primary: basePrimary,
      family: { lit: true },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({
      ...baseSky,
      observatory: { ...baseSky.observatory, fireflies: true },
    })

    const neutralHome = render(<FamilyEntry ready offline={false} reconnect={() => {}} />)
    expect(await screen.findByText('You wrapped up your study time for today. Come back anytime if you want to keep going.')).toBeInTheDocument()
    expect(await screen.findByTestId('home-continuity')).toHaveTextContent('Fireflies appeared by the harbor.')
    expect(screen.getByRole('link', { name: 'Start today’s lesson' })).toHaveAttribute('href', '/learn?concept=arith.add.four_digit')
    neutralHome.unmount()

    // 3. Separate learner isolation on neutral Home: learner 2 does not inherit learner 1's discovery or Done state.
    vi.mocked(auth.getGuestId).mockReturnValue('sky-learner-2')
    vi.mocked(api.getNext).mockResolvedValueOnce({
      primary: basePrimary,
      family: { lit: true },
      alternatives: [],
      generatedAt: new Date().toISOString(),
    } as never)
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce({
      ...baseSky,
      observatory: { ...baseSky.observatory, fireflies: true },
    })
    const otherLearner = render(<FamilyEntry ready offline={false} reconnect={() => {}} />)
    expect(await screen.findByText('Look at an example, then try one on your own. Open Sky to browse lessons.')).toBeInTheDocument()
    expect(screen.queryByTestId('home-continuity')).toBeNull()
    expect(screen.queryByText(/Fireflies appeared/i)).toBeNull()
    otherLearner.unmount()
  })

  it('reveals the correct option clearly using real option text without mis-highlighting Option A', () => {
    const { rerender } = render(
      <ChoiceOptions
        question={'Which fraction equals 1/2?\n\nA) 2/3\n\nB) 3/6\n\nC) 1/4\n\nD) 2/5'}
        value="A"
        onPick={() => {}}
        disabled
        expectedAnswer="3/6"
      />,
    )
    const buttons = screen.getAllByRole('button')
    expect(buttons[0]).toHaveAttribute('data-choice-state', 'chosen')
    expect(buttons[1]).toHaveAttribute('data-choice-state', 'correct')
    expect(buttons[2]).not.toHaveAttribute('data-choice-state')

    // Real option text starting with "A " must highlight Option C, never Option A.
    rerender(
      <ChoiceOptions
        question={'Which angle is 90 degrees?\n\nA) An acute angle\n\nB) An obtuse angle\n\nC) A right angle\n\nD) A straight angle'}
        value="B"
        onPick={() => {}}
        disabled
        expectedAnswer="A right angle"
      />,
    )
    const angleButtons = screen.getAllByRole('button')
    expect(angleButtons[0]).not.toHaveAttribute('data-choice-state')
    expect(angleButtons[1]).toHaveAttribute('data-choice-state', 'chosen')
    expect(angleButtons[2]).toHaveAttribute('data-choice-state', 'correct')
  })

  it('distinguishes missed placement, direct clear, inferred placement and practiced charted stars honestly', async () => {
    const skyWithReasons: api.Grade4SkyResponse = {
      ...sampleSky,
      stars: [
        {
          concept_id: 'arith.sub.zeros',
          title: 'Subtracting across zeros',
          strand: 'Addition and subtraction',
          constellation_id: 'bridge',
          is_core: true,
          tier: 'charted',
          charted_reason: 'placed_missed',
          unlocked: true,
        },
        {
          concept_id: 'arith.round.thousands',
          title: 'Rounding to the nearest thousand',
          strand: 'Number and place value',
          constellation_id: 'compass',
          is_core: true,
          tier: 'charted',
          charted_reason: 'placed_clear',
          unlocked: true,
        },
        {
          concept_id: 'arith.add.carry',
          title: 'Addition with carrying',
          strand: 'Addition and subtraction',
          constellation_id: 'bridge',
          is_core: true,
          tier: 'charted',
          charted_reason: 'placed_inferred',
          unlocked: true,
        },
        {
          concept_id: 'arith.sub.borrow',
          title: 'Subtraction with regrouping',
          strand: 'Addition and subtraction',
          constellation_id: 'bridge',
          is_core: true,
          tier: 'charted',
          charted_reason: 'practiced',
          unlocked: true,
        },
      ],
    }
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce(skyWithReasons)

    render(<NightSkyMap />)
    const detail = await screen.findByTestId('star-detail-card')
    expect(detail).toHaveTextContent('Subtracting across zeros')
    expect(detail).toHaveTextContent('Charted · Ready to practice')
    expect(detail).toHaveTextContent('Missed in your starting check.')
    expect(detail).not.toHaveTextContent(/queued for learning/i)

    fireEvent.click(screen.getByRole('button', { name: 'Rounding to the nearest thousand' }))
    expect(screen.getByTestId('star-detail-card')).toHaveTextContent('Charted · Seen in starting check')
    expect(screen.getByTestId('star-detail-card')).toHaveTextContent('Answered correctly in your starting check.')

    fireEvent.click(screen.getByRole('button', { name: 'Addition with carrying' }))
    const inferredDetail = screen.getByTestId('star-detail-card')
    expect(inferredDetail).toHaveTextContent('Charted · Estimated from check')
    expect(inferredDetail).toHaveTextContent('We used your starting check to estimate where to start this lesson.')
    expect(inferredDetail).not.toHaveTextContent(/Answered/i)

    fireEvent.click(screen.getByRole('button', { name: 'Subtraction with regrouping' }))
    expect(screen.getByTestId('star-detail-card')).toHaveTextContent('Charted · Practiced')
    expect(screen.getByTestId('star-detail-card')).toHaveTextContent(/Follow the next step on Learn.+quizzes and reviews/i)
  })

  it('explains how stars light up when 0 stars are lit and uses the updated multi-digit rounding title', async () => {
    const zeroLitSky = {
      ...sampleSky,
      lit_stars: 0,
      golden_stars: 0,
      charted_stars: 3,
      observatory: { ...sampleSky.observatory, stage: 'lantern' as const, aurora: false, lighthouse: false, fireflies: false, lit_lanterns: 0, telescope_gleam: false },
    }
    vi.mocked(api.getGrade4Sky).mockResolvedValueOnce(zeroLitSky)
    const { conceptDisplayLabel } = await import('../lib/conceptData')
    expect(conceptDisplayLabel('arith.round.thousands')).toBe('Rounding multi-digit numbers')

    render(<NightSkyMap />)
    expect(await screen.findByTestId('sky-how-stars-light')).toHaveTextContent(
      /Follow the next step on Learn.+quizzes and reviews/i,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Rounding to the nearest thousand' }))
    expect(screen.getAllByText(/Learn.+quizzes and reviews/i)).toHaveLength(1)
  })

  it('recognizes corrections without promising a date or independent credit for a retry', () => {
    for (const open of [true, false]) {
      const detail = skyTierDetail('charted', 'placed_corrected', open)
      expect(detail).toContain('corrected')
      expect(detail).toContain('second try')
      expect(detail).not.toMatch(/missed others|mistyped|mastered|tomorrow|earned/i)
    }
  })

  it('gates /sky behind MATHUA_GRADE4=1', () => {
    process.env.MATHUA_GRADE4 = '0'
    expect(() => render(<SkyPage />)).toThrow('NEXT_NOT_FOUND')
  })
})

it('acknowledges both successes and misses without claiming independent credit', () => {
  expect(skyTierDetail('charted', 'placed_mixed')).toContain('some answers right and missed others')
})

it('separates uncertainty from a wrong answer even when the lesson is locked', () => {
  for (const unlocked of [false, true]) {
    const detail = skyTierDetail('charted', 'placed_unsure', unlocked)
    expect(detail).toContain("I don't know")
    expect(detail).not.toMatch(/missed|answered correctly/i)
    expect(skyTierDetail('charted', 'placed_partly_unsure', unlocked)).toContain("I don't know")
    expect(skyTierDetail('charted', 'placed_missed', unlocked)).toContain('Missed')
  }
})
