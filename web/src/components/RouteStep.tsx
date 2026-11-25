import type { ReactNode } from 'react'
import { cx } from './cx'

export interface RouteStepProps {
  /** The step's kind in the label style: "Read from the event", "Judged by jev". */
  kind: string
  /** A question is a diamond on the route; an action is the square it ends in. */
  mark: 'question' | 'action'
  /** The line that runs on to the next step; the last step has none. */
  line?: boolean
  /** The word the line carries on to the next step: "yes" (Graphs:45). */
  onward?: string
  /**
   * Given, even as `false`, the step is one of the graph's grid (Graphs:44-54): padded, its mark
   * 12px whatever it is, and on `surface` inside a 1px `live` ring when true. Without it the step
   * is one of a case's route (DecisionDetail:62-68, :96-102).
   */
  selected?: boolean
  children?: ReactNode
}

const KIND = 'text-label text-ink-muted uppercase'

/** One step of a route: the mark on its line, its kind, then what the caller says about it. */
export function RouteStep({ kind, mark, line = false, onward, selected, children }: RouteStepProps) {
  const framed = selected !== undefined
  const question = mark === 'question'
  return (
    <div
      data-selected={framed ? String(selected) : undefined}
      aria-current={selected === true ? 'step' : undefined}
      className={cx(
        'flex flex-col gap-[10px]',
        framed ? 'py-[12px] pr-[20px] pl-[12px]' : line && 'pr-[20px]',
        selected === true && 'bg-surface',
      )}
      style={selected === true ? { boxShadow: 'inset 0 0 0 1px var(--live)' } : undefined}
    >
      <div aria-hidden="true" className={cx('flex items-center', (framed || line) && '-mr-[20px]')}>
        {framed || question ? (
          <span
            data-mark={mark}
            className={cx('mx-[2px] size-[12px]', question ? 'rotate-45 bg-live' : 'bg-ink')}
          />
        ) : (
          <span data-mark={mark} className="size-[14px] bg-ink" />
        )}
        {(framed || line) && <span className={cx('h-[2px] grow', line ? 'bg-live' : 'bg-transparent')} />}
        {framed && <span className={cx('px-[6px] text-label text-live uppercase')}>{onward}</span>}
      </div>
      <span className={KIND}>{kind}</span>
      {children}
    </div>
  )
}

export interface Hop {
  text: string
  /** A number the step produced, in mono: the judge's probability (Main:72). */
  value?: string
  /** The judge was not sure: the hop's mark takes the `warning` colour and its words end in ", uncertain" (Main:94). */
  uncertain?: boolean
  /** The route ends in an action: a square, in bold. */
  action?: boolean
}

/** The route as one line of words and marks, for the case on the overview (Main:68-74). */
export function RouteLine({ hops }: { hops: Hop[] }) {
  return (
    <div role="list" className="flex flex-wrap items-center gap-[8px] text-[13px] leading-5">
      {hops.map((hop, index) => (
        <HopItem key={`${index}:${hop.text}`} hop={hop} first={index === 0} />
      ))}
    </div>
  )
}

// The words are direct children of the hop, as in the mockup: each run of words is one text node
// (Main:71, :94), and the flex gap falls between the mark, the words and the number.
function HopItem({ hop, first }: { hop: Hop; first: boolean }) {
  const action = hop.action === true
  const uncertain = hop.uncertain === true
  const doubt = uncertain ? ', uncertain' : ''
  return (
    <>
      {!first && <span aria-hidden="true" className="h-px w-[20px] bg-live" />}
      <span role="listitem" className={cx('inline-flex items-center gap-[8px]', action && 'font-semibold')}>
        <span
          aria-hidden="true"
          data-uncertain={String(uncertain)}
          className={cx('size-[8px]', action ? 'bg-ink' : cx('rotate-45', uncertain ? 'bg-warning' : 'bg-live'))}
        />
        {hop.value === undefined ? `${hop.text}${doubt}` : `${hop.text} `}
        {hop.value !== undefined && <span className="font-mono">{hop.value}</span>}
        {hop.value !== undefined && uncertain && doubt}
      </span>
    </>
  )
}
