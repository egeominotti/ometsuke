import type { ReactNode } from 'react'
import type { Why } from '../domain/sentence'
import { NotAvailable, type Screen } from './NotAvailable'
import type { SectionIcon } from './SectionSeal'
import { StatePanel } from './StatePanel'
import { InlineRetry } from './TextButton'

/** What a page of a pending area has read: the shape of `Loadable`, which components do not import. */
export type PageState<T> =
  | { status: 'loading' }
  | { status: 'ready'; data: T; failure?: { message: string; retry(): void } }
  | { status: 'unavailable'; why: Why }
  | { status: 'error'; message: string; retry(): void }

export interface PageStatesProps<T> {
  view: PageState<T>
  /** The not-configured screen: the area, its section's icon and the page's title. */
  area: Screen
  seal: SectionIcon
  title: string
  /** The page's header while it reads or failed: no action that needs the data. */
  header: ReactNode
  /** What is being read, said while it is: `Reading the health`. */
  reading: string
  /** The page with its data: its own header, then its content. */
  children: (data: T) => ReactNode
}

/**
 * Every page of a pending area draws the same three states before its data: the area's
 * not-configured screen in the server's words, the header over "Reading …", and the header over the failure with a retry.
 */
export function PageStates<T>({ view, area, seal, title, header, reading, children }: PageStatesProps<T>) {
  if (view.status === 'unavailable') return <NotAvailable area={area} why={view.why} seal={seal} title={title} />
  if (view.status === 'ready') {
    return (
      <>
        {view.failure !== undefined && (
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-[10px] border border-danger bg-surface-raised px-[14px] py-[8px] text-caption"
          >
            <span className="text-danger">{view.failure.message}</span>
            <InlineRetry onRetry={() => view.failure?.retry()} />
          </div>
        )}
        {children(view.data)}
      </>
    )
  }
  return (
    <>
      {header}
      {view.status === 'loading' ? (
        <StatePanel state="loading">{reading}</StatePanel>
      ) : (
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      )}
    </>
  )
}
