import type { MouseEvent, ReactNode } from 'react'
import { cx } from '@/components/cx'
import { Sidebar } from './Sidebar'
import { Topbar } from './Topbar'

// The page takes focus from the skip link; it shows the ring of every focus (base.css :focus-visible).
const PAGE = 'dot-grid gap-[16px] p-[24px]'
// ConfirmEnforce:23: the dialog stands alone on a sunken ground.
const DIALOG = 'items-center bg-surface-sunken px-[24px] py-[48px]'

function moveToPage(event: MouseEvent<HTMLAnchorElement>): void {
  event.preventDefault()
  document.getElementById('page')?.focus()
}

/**
 * The frame every screen sits in (Main:17-23): the top bar, the sidebar and the page. The skip link
 * comes first; it is invisible until it has focus.
 */
export function Shell({ variant = 'page', children }: { variant?: 'page' | 'dialog'; children: ReactNode }) {
  return (
    <div className="relative box-border flex min-h-screen flex-col bg-bg font-sans text-body text-ink">
      <a
        href="#page"
        onClick={moveToPage}
        className="sr-only focus:top-[8px] focus:left-[16px] focus:z-10 focus:m-0 focus:size-auto focus:overflow-visible focus:border focus:border-border-strong focus:bg-surface-raised focus:px-[12px] focus:py-[6px] focus:[clip:auto] focus:text-ink focus:no-underline"
      >
        Skip to the page
      </a>
      <Topbar />
      <div className="flex grow flex-wrap">
        <div className="max-w-[232px] flex-[1_0_232px] border-r border-border bg-surface">
          <Sidebar />
        </div>
        <main
          id="page"
          tabIndex={-1}
          className={cx('box-border flex min-w-0 flex-[999_1_560px] flex-col', variant === 'page' ? PAGE : DIALOG)}
        >
          {children}
        </main>
      </div>
    </div>
  )
}
