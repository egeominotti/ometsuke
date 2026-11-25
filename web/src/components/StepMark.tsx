import { cx } from './cx'

/**
 * A 14px box before a step of a list: filled and green when the step is done, an empty outline
 * when it is not (PolicyDetail:80, FirstRun:44). The step's words say which; the box only shows it.
 */
export function StepMark({ done = false }: { done?: boolean }) {
  return (
    <span
      aria-hidden="true"
      data-done={String(done)}
      className={cx(
        'mt-[3px] box-border size-[14px] shrink-0 border-[1.5px] border-solid',
        done ? 'border-success bg-success' : 'border-ink-muted bg-transparent',
      )}
    />
  )
}
