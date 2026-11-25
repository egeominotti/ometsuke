import type { ReactNode } from 'react'
import { Button } from './Button'
import { Panel } from './Panel'

/** What a ledger with no entries says, on Events and on the overview. */
export const NO_ENTRIES = 'No entries yet. They appear here as the kernel reports them.'

export interface StatePanelProps {
  state: 'loading' | 'empty' | 'error'
  /** The empty message, or the error's message; while loading, what is being read ("Reading the ledger" when absent). */
  children?: ReactNode
  onRetry?: () => void
}

/** What a live screen draws while it waits, when it has nothing to show and when it failed. */
export function StatePanel({ state, children, onRetry }: StatePanelProps) {
  return (
    <Panel data-state={state} aria-busy={state === 'loading' ? true : undefined} className="flex flex-col items-start gap-[12px] p-[20px]">
      {state === 'loading' && (
        <p role="status" className="m-0 text-ink-muted">
          {children ?? 'Reading the ledger'}
        </p>
      )}
      {state === 'empty' && <p className="m-0">{children}</p>}
      {state === 'error' && (
        <>
          <p role="alert" className="m-0 text-danger">
            {children}
          </p>
          {onRetry !== undefined && (
            <Button variant="outline" onClick={onRetry}>
              Try again
            </Button>
          )}
        </>
      )}
    </Panel>
  )
}
