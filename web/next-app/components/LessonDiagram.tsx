'use client'

import { useState, useEffect, useRef } from 'react'
import Image from 'next/image'
import DOMPurify from 'isomorphic-dompurify'

interface LessonDiagramProps {
  src: string
  alt: string
  maxHeight?: number
}

// SVG allowlist: shapes, text and containers only. Scripts, event-handler
// attributes, foreignObject and external references never survive, 
// vendored third-party SVGs go through this before touching the DOM.
const SVG_PROFILE: Parameters<typeof DOMPurify.sanitize>[1] = {
  USE_PROFILES: { svg: true },
  FORBID_TAGS: ['foreignObject', 'script', 'style', 'a', 'image', 'use'],
  FORBID_ATTR: ['on*'],
}

function sanitizeSvg(raw: string, alt: string): string {
  const clean = DOMPurify.sanitize(raw, SVG_PROFILE)
  // Ensure a screen-reader name: keep an existing <title>, otherwise
  // inject one from the alt text so the inline graphic is never anonymous.
  if (/<title[\s>]/i.test(clean)) return clean
  const escaped = alt.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  return clean.replace(/<svg([^>]*)>/i, `<svg$1 role="img"><title>${escaped}</title>`)
}

interface DiagramMeta {
  title?: string
  description?: string
  source?: string
}

// Per-asset metadata (data/diagrams/meta.json, published copy under
// public/diagrams/): titles upgrade the alt text, source records the
// CC BY-NC attribution for vendored Algebrica assets. Module-cached,
// one fetch per session at most.
let metaCache: Promise<Record<string, DiagramMeta>> | null = null
function loadMeta(): Promise<Record<string, DiagramMeta>> {
  if (!metaCache) {
    metaCache = fetch('/diagrams/meta.json')
      .then((res) => (res.ok ? res.json() : {}))
      .catch(() => ({}))
  }
  return metaCache
}

// Check rendered text size after the disclosure opens. SVG viewBox scaling
// can make a 16px source label too small on a phone. Keep a fitted overview
// and let the reader inspect the same drawing without widening the page.
function FamilyDiagram({ children }: { children: React.ReactNode }) {
  const pane = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  const [expanded, setExpanded] = useState(false)

  useEffect(() => {
    const box = pane.current
    if (!box || expanded) return
    const measure = () => {
      const svg = box.querySelector('svg')
      if (!svg || !svg.getClientRects().length) return
      let smallest = Infinity
      for (const label of svg.querySelectorAll<SVGTextContentElement>('text, tspan')) {
        const matrix = label.getScreenCTM?.()
        if (!matrix || !label.textContent?.trim()) continue
        const px = parseFloat(getComputedStyle(label).fontSize) * Math.hypot(matrix.c, matrix.d)
        if (px > 0) smallest = Math.min(smallest, px)
      }
      setWidth(smallest < 13.5 ? Math.ceil(svg.getBoundingClientRect().width * 16 / smallest) : 0)
    }
    measure()
    if (typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(measure)
    observer.observe(box)
    return () => observer.disconnect()
  }, [expanded])

  return (
    <div className="min-w-0">
      {width > 0 && (
        <div className="mb-1 flex flex-wrap items-center gap-2">
          <button
            type="button"
            className="min-h-[44px] text-sm font-semibold text-[#bfdbfe] underline underline-offset-4"
            aria-expanded={expanded}
            onClick={() => setExpanded(open => !open)}
          >
            {expanded ? 'Fit diagram' : 'Enlarge diagram'}
          </button>
          {expanded && <span className="text-sm text-[#cbd5e1]">Scroll sideways to see the rest.</span>}
        </div>
      )}
      <div
        ref={pane}
        className="overflow-x-auto"
        role={expanded ? 'region' : undefined}
        tabIndex={expanded ? 0 : undefined}
        aria-label={expanded ? 'Enlarged diagram, scroll sideways' : undefined}
      >
        <div className={expanded ? 'enlarged-diagram' : undefined} style={expanded ? { width } : undefined}>
          {children}
        </div>
      </div>
    </div>
  )
}

// Lesson diagram with the recolor policy applied: SVGs inline sanitized
// (themeable, crisp, accessible); PNGs keep the next/image path. A fetch
// failure falls back to the plain image so a missing asset never blanks.
export default function LessonDiagram({ src, alt, maxHeight = 180 }: LessonDiagramProps) {
  const isSvg = src.toLowerCase().split('?')[0].endsWith('.svg')
  const [label, setLabel] = useState(alt)
  const [inline, setInline] = useState<string | null>(null)

  useEffect(() => {
    setLabel(alt)
    setInline(null)
    let cancelled = false
    // Metadata first so the sanitized <title> and labels use the real
    // title when the asset has one; falls back to the alt prop silently.
    loadMeta()
      .catch(() => ({} as Record<string, DiagramMeta>))
      .then((meta) => {
        if (cancelled) return
        const title = meta[src]?.title
        const name = title || alt
        if (title) setLabel(title)
        if (!isSvg) return
        return fetch(src)
          .then((res) => {
            if (!res.ok) throw new Error(`diagram fetch failed: ${res.status}`)
            return res.text()
          })
          .then((raw) => {
            if (!cancelled) setInline(sanitizeSvg(raw, name))
          })
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [src, isSvg, alt])

  if (inline === null) {
    // PNG path, or SVG still loading / failed to fetch: plain image so a
    // missing or unloadable asset never blanks the diagram slot.
    return (
      <Image
        src={src}
        alt={label}
        width={220}
        height={180}
        className="max-w-full h-auto"
        style={{ maxHeight: `${maxHeight}px` }}
        unoptimized
      />
    )
  }
  const drawing = (
    <div
      className="lesson-diagram"
      role="img"
      aria-label={label}
      // The height bound goes to the SVG, not to this box. Bounding the box and hiding the
      // overflow clipped the figure instead of scaling it: the arithmetic diagrams are
      // 360x200 and 123 of the 127 mapped SVGs are taller than the 180px default, so the
      // bottom of nearly every diagram was cut off at any width that did not force a scale.
      style={{ '--lesson-diagram-max-height': `${maxHeight}px` } as React.CSSProperties}
      dangerouslySetInnerHTML={{ __html: inline }} // aislop-ignore-line security/dangerously-set-innerhtml -- inline is DOMPurify-sanitized upstream SVG set via sanitizeSvg(); raw fetch output never reaches the DOM
    />
  )
  return process.env.MATHUA_GRADE4 === '1'
    ? <FamilyDiagram key={src}>{drawing}</FamilyDiagram>
    : drawing
}
