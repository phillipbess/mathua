'use client'

import { useEffect, useState } from 'react'
import styles from './LightArray.module.css'

export type LightGroupFocus = 'all' | 'tens' | 'ones'

export interface LightArrayProps {
  rows: number
  width: number
  /** Override the blue/tens portion width (defaults to largest multiple of 10 below width, or width if <= 10). */
  splitTens?: number
  /** Render all lights in neutral unlit state with no split labels. */
  unlit?: boolean
  /** Parent-controlled emphasis when not using interactive selection (e.g. demo frame). */
  highlight?: LightGroupFocus
  /** Offer accessible buttons (click, tap or focus) to link quantities to groups without revealing products. */
  interactive?: boolean
  /** Render countable shape and color legend text below the array. */
  showLegend?: boolean
  className?: string
}

interface ColumnGroup {
  key: string
  kind: 'tens' | 'ones'
  cols: number
  offsetX: number
}

const CELL_STEP = 10
const GROUP_GAP = 10
const PAD_X = 8
const PAD_Y = 9
const LABEL_SPACE = 16

function buildGroups(width: number, tens: number, ones: number): ColumnGroup[] {
  const groups: ColumnGroup[] = []
  let cursor = PAD_X
  let remainingTens = tens
  let idx = 0
  while (remainingTens > 0) {
    const cols = remainingTens >= 10 ? 10 : remainingTens
    groups.push({
      key: `tens-${idx}`,
      kind: 'tens',
      cols,
      offsetX: cursor,
    })
    cursor += cols * CELL_STEP + GROUP_GAP
    remainingTens -= cols
    idx += 1
  }
  if (ones > 0) {
    groups.push({
      key: 'ones',
      kind: 'ones',
      cols: ones,
      offsetX: cursor,
    })
  }
  if (groups.length === 0 && width > 0) {
    groups.push({
      key: 'tens-0',
      kind: 'tens',
      cols: width,
      offsetX: PAD_X,
    })
  }
  return groups
}

export default function LightArray({
  rows,
  width,
  splitTens,
  unlit = false,
  highlight,
  interactive = false,
  showLegend = false,
  className,
}: LightArrayProps) {
  const safeRows = Math.max(1, rows)
  const safeWidth = Math.max(1, width)
  const defaultTens = safeWidth > 10 ? safeWidth - (safeWidth % 10) : safeWidth
  const tens = splitTens !== undefined ? Math.max(0, Math.min(safeWidth, splitTens)) : defaultTens
  const ones = Math.max(0, safeWidth - tens)

  const [selected, setSelected] = useState<LightGroupFocus | null>(null)

  useEffect(() => {
    setSelected(null)
  }, [safeRows, safeWidth, tens, ones, unlit, highlight])

  const activeFocus: LightGroupFocus = selected ?? highlight ?? 'all'
  const groups = buildGroups(safeWidth, tens, ones)

  const lastGroup = groups[groups.length - 1]
  const totalWidth = lastGroup
    ? lastGroup.offsetX + (lastGroup.cols - 1) * CELL_STEP + PAD_X + 6
    : 264
  const gridHeight = (safeRows - 1) * CELL_STEP
  const totalHeight = PAD_Y + gridHeight + (unlit ? 10 : LABEL_SPACE + 6)

  const ariaLabel = unlit
    ? `${safeRows} rows of ${safeWidth} unlit lights`
    : ones > 0
      ? `${safeRows} rows of ${safeWidth} lights. Each row has ${tens} blue circles and ${ones} amber ${ones === 1 ? 'diamond' : 'diamonds'}.`
      : `${safeRows} rows of ${safeWidth} lights. Each row has ${tens} blue circles.`

  const showControls = interactive && !unlit && tens > 0 && ones > 0

  function groupOpacity(kind: 'tens' | 'ones'): number {
    if (unlit || activeFocus === 'all') return 1
    return activeFocus === kind ? 1 : 0.28
  }

  function isGroupSelected(kind: 'tens' | 'ones'): boolean {
    if (unlit || !selected) return false
    return selected === kind || selected === 'all'
  }

  const selectionDescription = selected === 'tens'
    ? `Highlighted: ${safeRows} rows of ${tens} blue circles (${safeRows} × ${tens})`
    : selected === 'ones'
      ? `Highlighted: ${safeRows} rows of ${ones} amber ${ones === 1 ? 'diamond' : 'diamonds'} (${safeRows} × ${ones})`
      : selected === 'all'
        ? `Highlighted: whole wall, ${safeRows} rows of ${safeWidth} lights (${safeRows} × ${safeWidth})`
        : ''

  return (
    <div className={className ? `${styles.wrap} ${className}` : styles.wrap}>
      <svg
        className={styles.wall}
        viewBox={`0 0 ${totalWidth} ${totalHeight}`}
        role="img"
        aria-label={ariaLabel}
      >
        {groups.map(group => {
          const isAmber = group.kind === 'ones' && !unlit
          const dimmed = groupOpacity(group.kind)
          const boxWidth = (group.cols - 1) * CELL_STEP + 11
          const boxHeight = gridHeight + 11
          const highlightedOutline = isGroupSelected(group.kind)
          return (
            <g
              key={group.key}
              transform={`translate(${group.offsetX}, ${PAD_Y})`}
              opacity={dimmed}
              className={showControls ? `${styles.group} ${styles.groupInteractive}` : styles.group}
              onClick={showControls ? () => setSelected(group.kind) : undefined}
            >
              {highlightedOutline && (
                <rect
                  x={-5.5}
                  y={-5.5}
                  width={boxWidth}
                  height={boxHeight}
                  rx={5}
                  fill="none"
                  stroke={isAmber ? '#ffcd79' : '#9de9ff'}
                  strokeWidth={1.2}
                />
              )}
              {Array.from({ length: safeRows * group.cols }, (_, i) => {
                const x = Math.floor(i / safeRows) * CELL_STEP
                const y = (i % safeRows) * CELL_STEP
                if (isAmber) {
                  return <path key={i} fill="#ffca70" d={`M${x} ${y - 4}l4 4 -4 4 -4 -4Z`} />
                }
                return (
                  <circle
                    key={i}
                    cx={x}
                    cy={y}
                    r={3.45}
                    fill={unlit ? '#687ba5' : '#9de9ff'}
                  />
                )
              })}
              {!unlit && (
                <text
                  x={((group.cols - 1) * CELL_STEP) / 2}
                  y={gridHeight + LABEL_SPACE}
                  fontSize="11"
                  fill={isAmber ? '#ffca70' : '#9de9ff'}
                  textAnchor="middle"
                >
                  {group.cols}
                </text>
              )}
            </g>
          )
        })}
      </svg>

      {showLegend && !unlit && (
        <div className={styles.legend}>
          {tens > 0 && (
            <span className={styles.legendItem}>
              <svg className={styles.swatch} viewBox="0 0 12 12" aria-hidden="true">
                <circle cx="6" cy="6" r="4.2" fill="#2b82a8" />
              </svg>
              <span>{tens} blue circles per row</span>
            </span>
          )}
          {ones > 0 && (
            <span className={styles.legendItem}>
              <svg className={styles.swatch} viewBox="0 0 12 12" aria-hidden="true">
                <path fill="#b86b00" d="M6 1.2L10.8 6L6 10.8L1.2 6Z" />
              </svg>
              <span>{ones} amber {ones === 1 ? 'diamond' : 'diamonds'} per row</span>
            </span>
          )}
        </div>
      )}

      {showControls && (
        <>
          <div className={styles.controls} role="group" aria-label="Highlight groups on the light wall">
            <button
              type="button"
              className={`${styles.chip} ${selected === 'tens' ? styles.chipActive : ''}`}
              aria-pressed={selected === 'tens'}
              onClick={() => setSelected('tens')}
              onFocus={() => setSelected('tens')}
            >
              Blue: {safeRows} × {tens}
            </button>
            <button
              type="button"
              className={`${styles.chip} ${selected === 'ones' ? styles.chipActive : ''}`}
              aria-pressed={selected === 'ones'}
              onClick={() => setSelected('ones')}
              onFocus={() => setSelected('ones')}
            >
              Amber: {safeRows} × {ones}
            </button>
            <button
              type="button"
              className={`${styles.chip} ${selected === 'all' ? styles.chipActive : ''}`}
              aria-pressed={selected === 'all'}
              onClick={() => setSelected('all')}
              onFocus={() => setSelected('all')}
            >
              Whole wall: {safeRows} × {safeWidth}
            </button>
          </div>
          {selectionDescription && (
            <p className={styles.selectionNote} aria-live="polite">
              {selectionDescription}
            </p>
          )}
        </>
      )}
    </div>
  )
}
