import type { ReactNode } from 'react'
import { Button } from './Button'
import { Panel } from './Panel'

export interface StatePanelProps {
  state: 'loading' | 'empty' | 'error'
  /** The empty message, or the error's message. Loading says its own words. */
  children?: ReactNode
  onRetry?: () => void
}

/** What a live screen draws while it waits, when it has nothing to show and when it failed. */
export function StatePanel({ state, children, onRetry }: StatePanelProps) {
  return (
    <Panel data-state={state} aria-busy={state === 'loading' ? true : undefined} className="flex flex-col items-start gap-[12px] p-[20px]">
      {state === 'loading' && (
        <p role="status" className="m-0 text-ink-muted">
          Reading the ledger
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
