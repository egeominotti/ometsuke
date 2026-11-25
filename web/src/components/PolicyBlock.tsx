import { cx } from './cx'
import { PolicyIcon } from './icons/generated'

export type Standing = 'enforcing' | 'watching' | 'partial' | 'not loaded' | 'unproven'

interface Look {
  /** The colour of the outline and of the stroke of the faces. */
  text: string
  stroke: string
  dashed: boolean
  /** The fill of each face, when it has one: the enforcing block fills all three, a partial one its top. */
  top?: string
  left?: string
  right?: string
}

// Every class is written whole so Tailwind finds it (Main:169-174, Policies:84-90). The enforcing
// block's top and right are figure colours, not tokens (reference section 3); its left face is `success`.
const LOOK: Partial<Record<string, Look>> & Record<Standing, Look> = {
  enforcing: {
    text: 'text-success',
    stroke: 'stroke-none',
    dashed: false,
    top: 'fill-(--figure-block-top)',
    left: 'fill-success',
    right: 'fill-(--figure-block-side)',
  },
  watching: { text: 'text-live', stroke: 'stroke-live', dashed: false },
  partial: { text: 'text-warning', stroke: 'stroke-warning', dashed: false, top: 'fill-warning' },
  'not loaded': { text: 'text-danger', stroke: 'stroke-danger', dashed: true },
  unproven: { text: 'text-warning', stroke: 'stroke-warning', dashed: true },
}

/** A standing a newer server sends and this interface does not know: an outline in the quiet grey. */
const UNKNOWN: Look = { text: 'text-ink-muted', stroke: 'stroke-ink-muted', dashed: false }

export interface PolicyBlockProps {
  /** A standing this interface does not know is drawn in a neutral look (reference section 4). */
  standing: Standing | (string & {})
  size: 18 | 26 | 40 | 44
  /** `faces` is the block of the list and the switch; `outline` is the generated icon with round joins. */
  drawing?: 'faces' | 'outline'
  strokeWidth?: 1 | 1.2
  className?: string
}

/**
 * A policy as a block: solid and green when it enforces, an outline when it only watches, dashed
 * when it is not in the kernel. A picture beside the standing's word, never instead of it, so it
 * is hidden from assistive technology.
 */
export function PolicyBlock({ standing, size, drawing = 'faces', strokeWidth = 1.2, className }: PolicyBlockProps) {
  // An own property only: a standing named like a property of every object (`constructor`) is unknown.
  const look = (Object.hasOwn(LOOK, standing) ? LOOK[standing] : undefined) ?? UNKNOWN
  const dash = look.dashed ? '2 2' : undefined
  if (drawing === 'outline') {
    return (
      <PolicyIcon
        size={size}
        data-standing={standing}
        className={cx(look.text, className)}
        strokeWidth={strokeWidth}
        strokeLinejoin="round"
        strokeDasharray={dash}
      />
    )
  }
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      aria-hidden="true"
      data-standing={standing}
      className={cx(look.stroke, className)}
      strokeWidth={strokeWidth}
      strokeLinejoin="round"
      strokeDasharray={dash}
    >
      <path d="M12 3l8 4.5-8 4.5-8-4.5z" fill="none" className={look.top} />
      <path d="M4 7.5l8 4.5v9l-8-4.5z" fill="none" className={look.left} />
      <path d="M20 7.5l-8 4.5v9l8-4.5z" fill="none" className={look.right} />
    </svg>
  )
}
