import { useQueryClient } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useLocation } from 'react-router'
import { Button } from '@/components/Button'
import { ErrorBoundary } from '@/components/ErrorBoundary'
import { StatePanel } from '@/components/StatePanel'

export const PAGE_FAILED = 'This page failed to draw. The rest of the console still works.'
export const CONSOLE_FAILED = 'The console failed to draw.'

/**
 * Around the page of every route: a page that fails to draw says so where it stood, and the top bar
 * and the sidebar keep working. A new path forgets the failure, so another page starts clean, and a
 * page that did not fail is not mounted anew (the tree keeps its chooser and its focus); "Try
 * again" forgets the answers no page holds any more (the failed page's), so they are read anew.
 */
export function PageBoundary({ children }: { children: ReactNode }) {
  const { pathname } = useLocation()
  const queries = useQueryClient()
  return (
    <ErrorBoundary
      resetKey={pathname}
      onRetry={() => queries.removeQueries({ type: 'inactive' })}
      fallback={(retry) => (
        <StatePanel state="error" onRetry={retry}>
          {PAGE_FAILED}
        </StatePanel>
      )}
    >
      {children}
    </ErrorBoundary>
  )
}

function reload(): void {
  window.location.reload()
}

/** Around the whole console, providers included: the last stand, which can only start it again. */
export function RootBoundary({ children }: { children: ReactNode }) {
  return (
    <ErrorBoundary
      fallback={() => (
        <div className="box-border flex min-h-screen flex-col items-start gap-[12px] bg-bg p-[24px] font-sans text-body text-ink">
          <p role="alert" className="m-0 text-danger">
            {CONSOLE_FAILED}
          </p>
          <Button variant="outline" onClick={reload}>
            Reload the console
          </Button>
        </div>
      )}
    >
      {children}
    </ErrorBoundary>
  )
}
