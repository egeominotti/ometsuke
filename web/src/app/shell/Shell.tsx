import { useQueryClient } from '@tanstack/react-query'
import type { MouseEvent, ReactNode } from 'react'
import { useLocation } from 'react-router'
import { isHubWideRoute, setActiveNode, useActiveNode } from '@/api/nodeScope'
import { Button } from '@/components/Button'
import { cx } from '@/components/cx'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { CommandPalette } from './CommandPalette'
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

function RemoteScopeBanner() {
  const activeNode = useActiveNode()
  const { pathname } = useLocation()
  const cache = useQueryClient()
  if (activeNode === null) return null
  const hubWide = isHubWideRoute(pathname)
  return (
    <div
      role="status"
      aria-label="Remote node scope"
      className="flex flex-wrap items-center justify-between gap-[10px] border border-live bg-surface-raised px-[14px] py-[8px] text-caption"
    >
      <div className="flex flex-wrap items-center gap-[8px]">
        <Tag tone="live" filled>
          Remote node scope
        </Tag>
        <span className="font-mono text-code-sm text-ink">{printable(activeNode)}</span>
        <span className="text-ink-muted">
          {hubWide
            ? 'This screen is hub-wide. Open Events, Kernel live, Firewall live, Memory, DFIR sweep, Hardening or Policies to inspect this node over its PQ reverse tunnel.'
            : 'Live reads on this screen are proxied to the remote node over its Post-Quantum reverse tunnel.'}
        </span>
      </div>
      <Button
        variant="outline"
        size={28}
        onClick={() => {
          setActiveNode(null)
          void cache.invalidateQueries()
        }}
      >
        Return to local host
      </Button>
    </div>
  )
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
        <div className="max-w-[232px] flex-[1_0_232px] border-r border-border bg-surface max-[791px]:max-w-none max-[791px]:border-r-0 max-[791px]:border-b">
          <Sidebar />
        </div>
        <main
          id="page"
          tabIndex={-1}
          className={cx('box-border flex min-w-0 flex-[999_1_560px] flex-col', variant === 'page' ? PAGE : DIALOG)}
        >
          {variant === 'page' && <RemoteScopeBanner />}
          {children}
        </main>
      </div>
      <CommandPalette />
    </div>
  )
}
