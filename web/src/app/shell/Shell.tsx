import type { MouseEvent, ReactNode } from 'react'
import { cx } from '@/components/cx'
import { Sidebar } from './Sidebar'
import { Topbar } from './Topbar'

// The page takes focus from the skip link; it shows the ring of every focus (base.css :focus-visible).
const PAGE = 'dot-grid gap-[16px] p-[24px]'
// ConfirmEnforce:23: the dialog stands alone on a sunken ground.
const DIALOG = 'items-center bg-surface-sunken px-[24px] py-[48px]'

/**
 * The skip link is `sr-only` until it has the keyboard's focus; then every part of `sr-only` is
 * undone (Tailwind's clips with `clip-path`, not `clip`) and it stands on a raised panel with the
 * focus ring of base.css.
 */
const SKIP =
  'sr-only focus-visible:top-[8px] focus-visible:left-[16px] focus-visible:z-10 focus-visible:m-0 focus-visible:size-auto focus-visible:overflow-visible focus-visible:[clip-path:none] focus-visible:[clip:auto] focus-visible:border focus-visible:border-border-strong focus-visible:bg-surface-raised focus-visible:px-[12px] focus-visible:py-[6px] focus-visible:text-ink focus-visible:no-underline'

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
        className={SKIP}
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
