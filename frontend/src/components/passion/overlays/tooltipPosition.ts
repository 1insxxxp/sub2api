import type { Placement } from '../types'

type Rect = Pick<DOMRect, 'left' | 'top' | 'right' | 'bottom' | 'width' | 'height'>
type Viewport = { left: number; top: number; width: number; height: number }
const placements: Placement[] = ['top', 'top-start', 'top-end', 'bottom', 'bottom-start', 'bottom-end', 'left', 'left-start', 'right', 'right-start']

export function tooltipPosition(anchor: Rect, size: { width: number; height: number }, viewport: Viewport, placement: Placement, rtl = false) {
  const margin = 8
  const gap = 6
  const lowX = viewport.left + margin
  const lowY = viewport.top + margin
  const highX = viewport.left + viewport.width - margin
  const highY = viewport.top + viewport.height - margin
  const [requested, align] = (placements.includes(placement) ? placement : 'top').split('-')
  const spaces = { top: anchor.top - lowY - gap, bottom: highY - anchor.bottom - gap,
    left: anchor.left - lowX - gap, right: highX - anchor.right - gap }
  const opposites = { top: 'bottom', bottom: 'top', left: 'right', right: 'left' } as const
  let side = requested as keyof typeof opposites
  const extent = (direction: typeof side) => direction === 'top' || direction === 'bottom' ? size.height : size.width
  if (spaces[side] < extent(side)) {
    const opposite = opposites[side]
    const alternatives = (Object.keys(spaces) as Array<typeof side>)
      .filter(direction => spaces[direction] >= extent(direction))
      .sort((a, b) => spaces[b] - spaces[a])
    if (spaces[opposite] >= extent(opposite)) side = opposite
    else if (alternatives[0]) side = alternatives[0]
    else if (spaces[opposite] > spaces[side]) side = opposite
  }
  let left = anchor.left + (anchor.width - size.width) / 2
  let top = anchor.top + (anchor.height - size.height) / 2
  if (side === 'top' || side === 'bottom') {
    top = side === 'top' ? anchor.top - gap - size.height : anchor.bottom + gap
    if (align) left = (align === 'start') !== rtl ? anchor.left : anchor.right - size.width
  } else {
    left = side === 'left' ? anchor.left - gap - size.width : anchor.right + gap
    if (align === 'start') top = anchor.top
  }
  return {
    left: Math.max(lowX, Math.min(left, highX - size.width)),
    top: Math.max(lowY, Math.min(top, highY - size.height)),
    placement: `${side}${align ? `-${align}` : ''}`,
  }
}
