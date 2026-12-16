'use client'

import type { ReactElement } from 'react'

type GeoFigure =
  | { kind: 'regular'; sides: number }
  | { kind: 'rectangle'; showRightAngles?: boolean }
  | { kind: 'square'; rotated?: boolean; showMarks?: boolean }
  | { kind: 'rhombus'; showMarks?: boolean }
  | { kind: 'parallelogram'; showMarks?: boolean }
  | { kind: 'isosceles_trapezoid' }
  | { kind: 'trapezoid'; showParallel?: boolean }
  | { kind: 'isosceles_triangle' }
  | { kind: 'scalene_triangle' }
  | { kind: 'kite' }
  | { kind: 'letter'; ch: string }

function parseSymmetryFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const low = stem.toLowerCase()

  // Block capital letter A..Z
  const letterMatch = stem.match(/\bletter\s+([A-Z])\b/)
  if (letterMatch) {
    return { kind: 'letter', ch: letterMatch[1] }
  }

  // Regular polygons
  if (low.includes('equilateral triangle')) return { kind: 'regular', sides: 3 }
  if (low.includes('regular pentagon')) return { kind: 'regular', sides: 5 }
  if (low.includes('regular hexagon')) return { kind: 'regular', sides: 6 }
  if (low.includes('regular heptagon')) return { kind: 'regular', sides: 7 }
  if (low.includes('regular octagon')) return { kind: 'regular', sides: 8 }
  if (low.includes('regular nonagon')) return { kind: 'regular', sides: 9 }
  if (low.includes('regular decagon')) return { kind: 'regular', sides: 10 }
  if (low.includes('regular hendecagon')) return { kind: 'regular', sides: 11 }
  if (low.includes('regular dodecagon')) return { kind: 'regular', sides: 12 }

  // Quadrilaterals & triangles (order matters: check parallelogram/neither before rectangle/rhombus)
  if (low.includes('parallelogram')) return { kind: 'parallelogram' }
  if (low.includes('isosceles trapezoid')) return { kind: 'isosceles_trapezoid' }
  if (low.includes('trapezoid')) return { kind: 'trapezoid' }
  if (low.includes('kite')) return { kind: 'kite' }
  if (low.includes('scalene triangle')) return { kind: 'scalene_triangle' }
  if (low.includes('isosceles triangle') || low.includes('exactly two equal sides')) {
    return { kind: 'isosceles_triangle' }
  }
  if (low.includes('rhombus')) return { kind: 'rhombus' }
  if (low.includes('rectangle')) return { kind: 'rectangle' }
  if (low.includes('square') && !low.includes('non-square')) return { kind: 'square' }
  return null
}

function parseQuadFigure(question: string): GeoFigure | null {
  const stem = question.split(/\n/)[0] || question
  const low = stem.toLowerCase()
  // Abstract family/hierarchy questions do not depict a single specific figure.
  if (
    low.startsWith('which statement') ||
    low.startsWith('which property') ||
    low.startsWith('which quadrilateral always') ||
    low.startsWith('is every ') ||
    low.startsWith('why does ')
  ) {
    return null
  }
  if (low.includes('hung from one corner') || low.includes('45 degrees')) {
    return { kind: 'square', rotated: true, showMarks: true }
  }
  if (low.includes('exactly one pair of parallel')) {
    return { kind: 'trapezoid', showParallel: true }
  }
  if ((low.includes('four equal') || low.includes('4 equal')) && (low.includes('four right') || low.includes('4 right') || low.includes('90-degree'))) {
    return { kind: 'square', showMarks: true }
  }
  if ((low.includes('four equal') || low.includes('4 equal')) && (low.includes('no right') || low.includes('slanted') || low.includes('60') || low.includes('70'))) {
    return { kind: 'rhombus', showMarks: true }
  }
  if ((low.includes('four right') || low.includes('4 right') || low.includes('90-degree')) && !low.includes('equal sides')) {
    return { kind: 'rectangle', showRightAngles: true }
  }
  if (low.includes('two pairs of parallel') && (low.includes('no right') || low.includes('not equal') || low.includes('slanted') || low.includes('different'))) {
    return { kind: 'parallelogram', showMarks: true }
  }
  return null
}

function regularPolygonPoints(n: number, cx: number, cy: number, r: number): string {
  const pts: string[] = []
  // Start at top vertex for odd n (and flat top for even n >= 4) so symmetry reads naturally.
  const startAngle = n % 2 === 1 ? -Math.PI / 2 : -Math.PI / 2 + Math.PI / n
  for (let i = 0; i < n; i++) {
    const a = startAngle + (2 * Math.PI * i) / n
    const x = cx + r * Math.cos(a)
    const y = cy + r * Math.sin(a)
    pts.push(`${x.toFixed(1)},${y.toFixed(1)}`)
  }
  return pts.join(' ')
}

// Clean, geometrically accurate vector block letters on a 100x110 canvas centered at (140, 90)
// so symmetry properties never depend on system font metrics.
function renderBlockLetter(ch: string): ReactElement {
  const stroke = '#ffd479'
  const sw = 12
  const common = { fill: 'none', stroke, strokeWidth: sw, strokeLinecap: 'square' as const, strokeLinejoin: 'miter' as const }
  const round = { fill: 'none', stroke, strokeWidth: sw, strokeLinecap: 'round' as const, strokeLinejoin: 'round' as const }
  let body: ReactElement
  switch (ch) {
    case 'A':
      body = <g {...round}><path d="M 102 142 L 140 38 L 178 142" /><line x1="115" y1="108" x2="165" y2="108" /></g>
      break
    case 'B':
      body = <g {...round}><path d="M 106 38 L 106 142" /><path d="M 106 38 L 146 38 C 174 38 174 90 146 90 L 106 90" /><path d="M 106 90 L 146 90 C 174 90 174 142 146 142 L 106 142" /></g>
      break
    case 'C':
      body = <path {...round} d="M 174 56 C 156 32 104 34 104 90 C 104 146 156 148 174 124" />
      break
    case 'D':
      body = <path {...round} d="M 106 38 L 106 142 L 138 142 C 180 142 180 38 138 38 Z" />
      break
    case 'E':
      body = <g {...common}><path d="M 172 38 L 108 38 L 108 142 L 172 142" /><line x1="108" y1="90" x2="164" y2="90" /></g>
      break
    case 'F':
      body = <g {...common}><path d="M 172 38 L 110 38 L 110 142" /><line x1="110" y1="86" x2="160" y2="86" /></g>
      break
    case 'G':
      body = <path {...round} d="M 174 56 C 156 32 104 34 104 90 C 104 146 156 148 174 124 L 174 92 L 144 92" />
      break
    case 'H':
      body = <g {...common}><line x1="104" y1="38" x2="104" y2="142" /><line x1="176" y1="38" x2="176" y2="142" /><line x1="104" y1="90" x2="176" y2="90" /></g>
      break
    case 'I':
      body = <g {...common}><line x1="108" y1="38" x2="172" y2="38" /><line x1="140" y1="38" x2="140" y2="142" /><line x1="108" y1="142" x2="172" y2="142" /></g>
      break
    case 'J':
      body = <path {...round} d="M 164 38 L 164 114 C 164 144 120 146 108 122" />
      break
    case 'L':
      body = <path {...common} d="M 110 38 L 110 142 L 174 142" />
      break
    case 'M':
      body = <path {...round} d="M 98 142 L 98 38 L 140 96 L 182 38 L 182 142" />
      break
    case 'N':
      body = <path {...round} d="M 104 142 L 104 38 L 176 142 L 176 38" />
      break
    case 'O':
      body = <ellipse cx="140" cy="90" rx="34" ry="52" fill="none" stroke={stroke} strokeWidth={sw} />
      break
    case 'P':
      body = <g {...round}><line x1="108" y1="38" x2="108" y2="142" /><path d="M 108 38 L 148 38 C 176 38 176 92 148 92 L 108 92" /></g>
      break
    case 'R':
      body = <g {...round}><line x1="108" y1="38" x2="108" y2="142" /><path d="M 108 38 L 148 38 C 174 38 174 90 148 90 L 108 90" /><line x1="142" y1="90" x2="176" y2="142" /></g>
      break
    case 'S':
      body = <path {...round} d="M 170 52 C 158 34 110 34 108 62 C 106 88 174 92 172 118 C 170 146 122 146 108 128" />
      break
    case 'T':
      body = <g {...common}><line x1="98" y1="38" x2="182" y2="38" /><line x1="140" y1="38" x2="140" y2="142" /></g>
      break
    case 'U':
      body = <path {...round} d="M 104 38 L 104 104 C 104 144 176 144 176 104 L 176 38" />
      break
    case 'V':
      body = <path {...round} d="M 100 38 L 140 142 L 180 38" />
      break
    case 'W':
      body = <path {...round} d="M 92 38 L 114 142 L 140 78 L 166 142 L 188 38" />
      break
    case 'X':
      body = <g {...round}><line x1="104" y1="38" x2="176" y2="142" /><line x1="176" y1="38" x2="104" y2="142" /></g>
      break
    case 'Y':
      body = <g {...round}><path d="M 100 38 L 140 90 L 180 38" /><line x1="140" y1="90" x2="140" y2="142" /></g>
      break
    case 'Z':
      body = <path {...round} d="M 102 38 L 178 38 L 102 142 L 178 142" />
      break
    default:
      body = <text x="140" y="114" textAnchor="middle" fill={stroke} fontSize="88" fontWeight="700" fontFamily="system-ui, sans-serif">{ch}</text>
  }
  return body
}

export default function GeoShapeVisual({
  conceptId,
  question,
}: {
  conceptId: string
  question: string
}) {
  const figure = conceptId === 'geo.transform.symmetry'
    ? parseSymmetryFigure(question)
    : conceptId === 'geo.quad.types'
      ? parseQuadFigure(question)
      : null
  if (!figure) return null

  const fill = 'rgba(96, 165, 250, 0.18)'
  const stroke = '#9de9ff'
  const mark = '#ffd479'

  let shapeEl: ReactElement
  let ariaLabel = 'Geometry figure for this question'

  switch (figure.kind) {
    case 'regular':
      shapeEl = (
        <polygon
          points={regularPolygonPoints(figure.sides, 140, 90, 62)}
          fill={fill}
          stroke={stroke}
          strokeWidth={3}
          strokeLinejoin="round"
        />
      )
      ariaLabel = `Regular polygon with ${figure.sides} equal sides`
      break
    case 'rectangle':
      shapeEl = (
        <g>
          <rect x="58" y="46" width="164" height="88" fill={fill} stroke={stroke} strokeWidth={3} />
          {figure.showRightAngles && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 58 60 L 72 60 L 72 46" />
              <path d="M 208 46 L 208 60 L 222 60" />
              <path d="M 58 120 L 72 120 L 72 134" />
              <path d="M 208 134 L 208 120 L 222 120" />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Four-sided figure with longer horizontal sides and shorter vertical sides'
      break
    case 'square':
      shapeEl = figure.rotated ? (
        <g transform="rotate(45 140 90)">
          <rect x="94" y="44" width="92" height="92" fill={fill} stroke={stroke} strokeWidth={3} />
          {figure.showMarks && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 94 58 L 108 58 L 108 44" />
              <path d="M 172 44 L 172 58 L 186 58" />
              <path d="M 94 122 L 108 122 L 108 136" />
              <path d="M 172 136 L 172 122 L 186 122" />
              <line x1="140" y1="38" x2="140" y2="50" />
              <line x1="140" y1="130" x2="140" y2="142" />
              <line x1="88" y1="90" x2="100" y2="90" />
              <line x1="180" y1="90" x2="192" y2="90" />
            </g>
          )}
        </g>
      ) : (
        <g>
          <rect x="86" y="36" width="108" height="108" fill={fill} stroke={stroke} strokeWidth={3} />
          {figure.showMarks && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 86 50 L 100 50 L 100 36" />
              <path d="M 180 36 L 180 50 L 194 50" />
              <path d="M 86 130 L 100 130 L 100 144" />
              <path d="M 180 144 L 180 130 L 194 130" />
              <line x1="140" y1="30" x2="140" y2="42" />
              <line x1="140" y1="138" x2="140" y2="150" />
              <line x1="80" y1="90" x2="92" y2="90" />
              <line x1="188" y1="90" x2="200" y2="90" />
            </g>
          )}
        </g>
      )
      ariaLabel = figure.rotated ? 'Tilted four-sided figure with equal sides and right-angle marks' : 'Four-sided figure with equal sides and right corners'
      break
    case 'rhombus':
      shapeEl = (
        <g>
          <polygon points="140,30 218,90 140,150 62,90" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
          {figure.showMarks && (
            <g stroke={mark} strokeWidth={2}>
              <line x1="97" y1="54" x2="105" y2="66" />
              <line x1="183" y1="54" x2="175" y2="66" />
              <line x1="97" y1="126" x2="105" y2="114" />
              <line x1="183" y1="126" x2="175" y2="114" />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Slanted four-sided figure with four equal sides'
      break
    case 'parallelogram':
      shapeEl = (
        <g>
          <polygon points="84,46 226,46 196,134 54,134" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
          {figure.showMarks && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              {/* Single arrows on horizontal parallel pair */}
              <path d="M 150 40 L 158 46 L 150 52" />
              <path d="M 120 128 L 128 134 L 120 140" />
              {/* Double arrows on slanted parallel pair */}
              <path d="M 65 86 L 71 80 L 75 88" />
              <path d="M 62 95 L 68 89 L 72 97" />
              <path d="M 207 86 L 213 80 L 217 88" />
              <path d="M 204 95 L 210 89 L 214 97" />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Slanted four-sided figure with two pairs of parallel opposite sides of different lengths'
      break
    case 'isosceles_trapezoid':
      shapeEl = (
        <polygon points="94,44 186,44 222,136 58,136" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Four-sided figure with two parallel horizontal bases and two equal slanted legs'
      break
    case 'trapezoid':
      shapeEl = (
        <g>
          <polygon points="86,44 176,44 224,136 62,136" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
          {figure.showParallel && (
            <g fill="none" stroke={mark} strokeWidth={2}>
              <path d="M 126 38 L 134 44 L 126 50" />
              <path d="M 138 130 L 146 136 L 138 142" />
            </g>
          )}
        </g>
      )
      ariaLabel = 'Four-sided figure with one pair of parallel horizontal sides'
      break
    case 'isosceles_triangle':
      shapeEl = (
        <polygon points="140,24 188,150 92,150" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Triangle with two equal slanted sides and a narrower base'
      break
    case 'scalene_triangle':
      shapeEl = (
        <polygon points="104,34 222,140 58,140" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Triangle with three unequal sides'
      break
    case 'kite':
      shapeEl = (
        <polygon points="140,24 196,74 140,156 84,74" fill={fill} stroke={stroke} strokeWidth={3} strokeLinejoin="round" />
      )
      ariaLabel = 'Four-sided figure with two short upper sides and two long lower sides'
      break
    case 'letter':
      shapeEl = renderBlockLetter(figure.ch)
      ariaLabel = `Block capital letter ${figure.ch}`
      break
  }

  return (
    <div
      className="mt-3 flex flex-col items-center rounded-lg border border-[#314870] bg-[#101b35] p-3"
      data-testid="geo-shape-visual"
    >
      <svg
        viewBox="0 0 280 180"
        className="w-full max-w-[280px] h-auto"
        role="img"
        aria-label={ariaLabel}
      >
        {shapeEl}
      </svg>
    </div>
  )
}
