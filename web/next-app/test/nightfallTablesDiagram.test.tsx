import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, cleanup } from '@testing-library/react'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import LessonDiagram from '../components/LessonDiagram'
import LearnStepper from '../components/LearnStepper'
import {
  getLessonKPs,
  getLessonPractice,
  getLessonReadiness,
  getProgress,
  getNext,
} from '../lib/api'
import { getUserInfo } from '../lib/auth'

vi.mock('next/image', () => ({
  default: ({ alt, src }: { alt?: string; src?: string }) => <img alt={alt ?? ''} data-src={src} />,
}))

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    getLessonKPs: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonReadiness: vi.fn(),
    getProgress: vi.fn(),
    getNext: vi.fn(),
  }
})

vi.mock('../lib/auth', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/auth')>()
  return { ...mod, getUserInfo: vi.fn() }
})

Element.prototype.scrollIntoView = vi.fn<() => void>()

const LEGACY_SRC = '/diagrams/arithmetic/mult-2-5-10.svg'
const FAMILY_SRC = '/diagrams/arithmetic/mult-2-5-10-nightfall.svg'
const PUBLIC_DIR = join(process.cwd(), 'public')

const legacySvgRaw = readFileSync(join(PUBLIC_DIR, LEGACY_SRC), 'utf8')
const familySvgRaw = readFileSync(join(PUBLIC_DIR, FAMILY_SRC), 'utf8')

interface MockFetchResponse {
  ok: boolean
  status: number
  text: () => Promise<string>
  json?: () => Promise<Record<string, { title: string }>>
}

const fetchMock = vi.fn<(url: string) => Promise<MockFetchResponse>>()
const originalFlag = process.env.MATHUA_GRADE4

function stubDiagramFetch() {
  fetchMock.mockReset()
  fetchMock.mockImplementation(async (url: string) => {
    if (url === '/diagrams/meta.json') {
      return {
        ok: true,
        status: 200,
        text: async () => '{}',
        json: async () => ({
          [LEGACY_SRC]: { title: 'Times tables 2, 5 and 10' },
        }),
      }
    }
    if (url === FAMILY_SRC) {
      return { ok: true, status: 200, text: async () => familySvgRaw }
    }
    if (url === LEGACY_SRC) {
      return { ok: true, status: 200, text: async () => legacySvgRaw }
    }
    return {
      ok: true,
      status: 200,
      text: async () => '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="10"/></svg>',
    }
  })
  vi.stubGlobal('fetch', fetchMock)
}

function setupStepperMocks(conceptId: string, diagram: string) {
  vi.mocked(getLessonKPs).mockResolvedValue({
    concept_id: conceptId,
    diagram,
    kps: [
      {
        label: 'Times tables 2, 5 and 10',
        subgoals: [],
        worked_example: 'Count equal jumps on the number line.',
      },
    ],
  } as never)
  vi.mocked(getLessonPractice).mockResolvedValue({
    concept_id: conceptId,
    questions: [{ question: '5 × 4 = ?' }],
  } as never)
  vi.mocked(getLessonReadiness).mockResolvedValue({
    concept_id: conceptId,
    ready: true,
    weak: [],
    missing: [],
  } as never)
  vi.mocked(getProgress).mockResolvedValue({} as never)
  vi.mocked(getNext).mockResolvedValue({ primary: null, alternatives: [], generatedAt: '' } as never)
  vi.mocked(getUserInfo).mockReturnValue(null)
}

beforeEach(() => {
  vi.clearAllMocks()
  stubDiagramFetch()
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  if (originalFlag === undefined) delete process.env.MATHUA_GRADE4
  else process.env.MATHUA_GRADE4 = originalFlag
})

describe('arith.mult.2_5_10 family skip-counting diagram', () => {
  it('verifies exact counts, full-width linear positions, jump arcs, 320px-legible type, accessibility and sanitization', async () => {
    expect(familySvgRaw).not.toMatch(/<(?:script|style|foreignObject|a|image|use)\b|\bon[a-z]+\s*=/i)

    const alt =
      'Start at 0 on each number line. Ten jumps of 2 land on 2, 4, 6, 8, 10, 12, 14, 16, 18 and 20. Four jumps of 5 land on 5, 10, 15 and 20. Two jumps of 10 land on 10 and 20.'
    const { container } = render(<LessonDiagram src={FAMILY_SRC} alt={alt} maxHeight={480} />)

    await waitFor(() => expect(container.querySelector('.lesson-diagram svg')).toBeTruthy())
    const wrapper = container.querySelector('.lesson-diagram') as HTMLElement
    const svg = container.querySelector('.lesson-diagram svg') as SVGSVGElement

    // Sanitized inline SVG keeps accessible name, title, description and 460-wide viewBox.
    expect(wrapper.getAttribute('role')).toBe('img')
    expect(wrapper.getAttribute('aria-label')).toBe(alt)
    expect(wrapper.style.getPropertyValue('--lesson-diagram-max-height')).toBe('480px')
    expect(svg.getAttribute('viewBox')).toBe('0 0 460 480')
    expect(svg.querySelector('title')?.textContent).toBe('Skip-counting from 0 to 20 in jumps of 2, 5 and 10')
    expect(svg.querySelector('desc')?.textContent).toBe(alt)
    expect(svg.querySelector('script, style, foreignObject, a, image, use')).toBeNull()

    // Every text element scales to at least 12 CSS px at 224px narrow render width (320px viewport).
    const allTexts = [...svg.querySelectorAll('text')]
    expect(allTexts.length).toBeGreaterThan(0)
    for (const t of allTexts) {
      const fs = Number(t.getAttribute('font-size') ?? t.parentElement?.getAttribute('font-size') ?? '0')
      expect(fs).toBeGreaterThanOrEqual(24)
      expect((fs * 224) / 460).toBeGreaterThanOrEqual(11.6)
    }

    const xFor = (n: number) => 30 + n * 20

    const expectedRows = [
      {
        rowId: 'row-2s',
        heading: 'Count by 2',
        jumpsLabel: '10 jumps',
        pointsId: 'points-2s',
        jumpsId: 'jumps-2s',
        labelsId: 'labels-2s',
        values: [0, 2, 4, 6, 8, 10, 12, 14, 16, 18, 20],
        cy: 98,
      },
      {
        rowId: 'row-5s',
        heading: 'Count by 5',
        jumpsLabel: '4 jumps',
        pointsId: 'points-5s',
        jumpsId: 'jumps-5s',
        labelsId: 'labels-5s',
        values: [0, 5, 10, 15, 20],
        cy: 256,
      },
      {
        rowId: 'row-10s',
        heading: 'Count by 10',
        jumpsLabel: '2 jumps',
        pointsId: 'points-10s',
        jumpsId: 'jumps-10s',
        labelsId: 'labels-10s',
        values: [0, 10, 20],
        cy: 422,
      },
    ]

    for (const row of expectedRows) {
      const rowEl = svg.querySelector(`#${row.rowId}`)
      expect(rowEl).toBeTruthy()
      const rowText = rowEl!.textContent ?? ''
      expect(rowText).toContain(row.heading)
      expect(rowText).toContain(row.jumpsLabel)

      // Exact landing dot count and exact mathematical positions on full-width 0..20 scale.
      const circles = [...svg.querySelectorAll(`#${row.pointsId} circle`)]
      expect(circles).toHaveLength(row.values.length)
      expect(circles.map(c => Number(c.getAttribute('cx')))).toEqual(row.values.map(xFor))
      expect(circles.every(c => Number(c.getAttribute('cy')) === row.cy)).toBe(true)

      // Exact jump arc count and exact start/end x endpoints for each jump.
      const paths = [...svg.querySelectorAll(`#${row.jumpsId} path`)]
      expect(paths).toHaveLength(row.values.length - 1)
      paths.forEach((p, idx) => {
        const d = p.getAttribute('d') ?? ''
        const m = d.match(/^M(\d+(?:\.\d+)?),(\d+(?:\.\d+)?)\s+Q(\d+(?:\.\d+)?),(\d+(?:\.\d+)?)\s+(\d+(?:\.\d+)?),(\d+(?:\.\d+)?)$/)
        expect(m).toBeTruthy()
        const startX = Number(m![1])
        const midX = Number(m![3])
        const endX = Number(m![5])
        expect(startX).toBe(xFor(row.values[idx]))
        expect(endX).toBe(xFor(row.values[idx + 1]))
        expect(midX).toBe((startX + endX) / 2)
      })

      // Every landing point has a matching visible 25-unit numeric label at its exact x position.
      const labels = [...svg.querySelectorAll(`#${row.labelsId} text`)]
      const labelFontSize = Number(svg.querySelector(`#${row.labelsId}`)?.getAttribute('font-size') ?? '0')
      expect(labelFontSize).toBeGreaterThanOrEqual(25)
      expect((labelFontSize * 224) / 460).toBeGreaterThanOrEqual(12)
      expect(labels.map(t => t.textContent?.trim())).toEqual(row.values.map(String))
      expect(labels.map(t => Number(t.getAttribute('x')))).toEqual(row.values.map(xFor))
      for (const t of labels) {
        const x = Number(t.getAttribute('x'))
        expect(x).toBeGreaterThanOrEqual(20)
        expect(x).toBeLessThanOrEqual(440)
      }
    }
  })

  it('uses the corrected family diagram in LearnStepper when MATHUA_GRADE4=1 for arith.mult.2_5_10 and preserves native controls', async () => {
    process.env.MATHUA_GRADE4 = '1'
    setupStepperMocks('arith.mult.2_5_10', LEGACY_SRC)

    const { container } = render(<LearnStepper conceptId="arith.mult.2_5_10" />)

    await waitFor(() => expect(container.querySelector('.lesson-diagram svg #points-2s')).toBeTruthy())
    expect(container.querySelector('.lesson-diagram')).toHaveAccessibleName(/^Start at 0 on each number line/)
    expect(container.querySelectorAll('#points-2s circle')).toHaveLength(11)
    expect(container.querySelectorAll('#points-5s circle')).toHaveLength(5)
    expect(container.querySelectorAll('#points-10s circle')).toHaveLength(3)
    expect(
      (container.querySelector('.lesson-diagram') as HTMLElement).style.getPropertyValue('--lesson-diagram-max-height'),
    ).toBe('480px')
    expect(fetchMock).toHaveBeenCalledWith(FAMILY_SRC)
    expect(fetchMock).not.toHaveBeenCalledWith(LEGACY_SRC)
    expect(screen.getByRole('button', { name: 'Next →' })).toBeInTheDocument()
  })

  it('keeps other concepts on their original server diagram even when MATHUA_GRADE4=1', async () => {
    process.env.MATHUA_GRADE4 = '1'
    const otherSrc = '/diagrams/arithmetic/mult-concept.svg'
    setupStepperMocks('arith.mult.concept', otherSrc)

    const { container } = render(<LearnStepper conceptId="arith.mult.concept" />)

    await waitFor(() => expect(container.querySelector('.lesson-diagram svg')).toBeTruthy())
    expect(fetchMock).toHaveBeenCalledWith(otherSrc)
    expect(fetchMock).not.toHaveBeenCalledWith(FAMILY_SRC)
  })

  it('keeps flag-off LearnStepper on the server diagram source for arith.mult.2_5_10', async () => {
    delete process.env.MATHUA_GRADE4
    setupStepperMocks('arith.mult.2_5_10', LEGACY_SRC)

    const { container } = render(<LearnStepper conceptId="arith.mult.2_5_10" />)

    await waitFor(() => expect(container.querySelector('.lesson-diagram svg')).toBeTruthy())
    expect(fetchMock).toHaveBeenCalledWith(LEGACY_SRC)
    expect(fetchMock).not.toHaveBeenCalledWith(FAMILY_SRC)
    expect(
      (container.querySelector('.lesson-diagram') as HTMLElement).style.getPropertyValue('--lesson-diagram-max-height'),
    ).toBe('180px')
  })
})
