import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router'
import { cx, Tag } from '@/components/Primitives'
import { Wordmark } from '@/generated/Wordmark'
import { useTheme } from '@/theme/ThemeContext'
import { publicAssetUrl } from './publicAssets'

const NAV_ITEMS = [
  { to: '/#scenarios', label: 'Scenarios' },
  { to: '/#edge-iot', label: 'Edge & IoT' },
  { to: '/#live-demo', label: 'Live Dashboard' },
  { to: '/#how-it-works', label: 'How It Works' },
  { to: '/#compliance', label: 'Compliance' },
  { to: '/#pilot', label: 'Plans' },
] as const

export function PublicTopbar() {
  const { theme, toggle } = useTheme()
  const { pathname, hash } = useLocation()
  const [menuOpen, setMenuOpen] = useState(false)
  const onAccess = pathname.replace(/\/+$/, '') === '/access'

  useEffect(() => {
    setMenuOpen(false)
  }, [pathname, hash])

  return (
    <header className="sticky top-0 z-40 w-full border-b border-border bg-surface">
      <div className="flex h-[56px] w-full items-center justify-between px-[20px] md:px-[40px] xl:px-[64px]">
        <div className="flex min-w-0 items-center gap-[12px]">
          <button
            type="button"
            aria-expanded={menuOpen}
            aria-label="Toggle navigation menu"
            onClick={() => setMenuOpen((v) => !v)}
            className="inline-flex h-[32px] items-center border border-border-strong bg-surface px-[10px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm lg:hidden"
          >
            {menuOpen ? 'Close' : 'Menu'}
          </button>

          <Link to="/" className="flex shrink-0 items-center gap-[10px] text-ink hover:text-ink" aria-label="Ometsuke home">
            <img src={publicAssetUrl('ometsuke-mark.svg')} alt="" width={24} height={24} className="block shrink-0" />
            <span className="inline-flex text-ink">
              <Wordmark height={15} />
            </span>
          </Link>
          <span className="hidden border-l border-border pl-[14px] font-mono text-[11px] uppercase tracking-[0.06em] text-ink-muted xl:inline">
            ometsuke.dev
          </span>
        </div>

        <div className="flex items-center gap-[8px]">
          <nav aria-label="Primary navigation" className="mr-[8px] hidden items-center gap-[4px] lg:flex">
            {NAV_ITEMS.map((item) => (
              <Link
                key={item.to}
                to={item.to}
                className="px-[10px] py-[6px] text-body-strong text-ink-muted transition-colors hover:bg-accent-soft hover:text-ink"
              >
                {item.label}
              </Link>
            ))}
            <Link
              to="/access"
              className={cx(
                'inline-flex items-center gap-[6px] px-[10px] py-[6px] text-body-strong transition-colors',
                onAccess
                  ? 'border-b-2 border-live bg-surface-raised text-ink'
                  : 'text-ink-muted hover:bg-accent-soft hover:text-ink',
              )}
            >
              <span>Dossier</span>
              <Tag tone="warning">Private</Tag>
            </Link>
          </nav>

          <button
            type="button"
            onClick={toggle}
            aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} theme`}
            className="inline-flex h-[32px] shrink-0 items-center whitespace-nowrap border border-border-strong bg-surface px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
          >
            {theme === 'dark' ? 'Light' : 'Dark'}
          </button>

          <Link
            to="/#pilot"
            className="hidden h-[32px] shrink-0 items-center whitespace-nowrap bg-accent px-[14px] text-label uppercase tracking-[0.06em] text-on-accent hover:opacity-90 rounded-sm sm:inline-flex"
          >
            Book a Pilot
          </Link>
        </div>
      </div>

      {menuOpen && (
        <nav
          aria-label="Mobile navigation"
          className="border-t border-border bg-surface-sunken px-[20px] py-[12px] md:px-[40px] lg:hidden"
        >
          <div className="grid grid-cols-2 gap-[8px] sm:grid-cols-3">
            {NAV_ITEMS.map((item) => (
              <Link
                key={item.to}
                to={item.to}
                onClick={() => setMenuOpen(false)}
                className="border border-border bg-surface px-[12px] py-[9px] text-body-strong text-ink hover:border-border-strong hover:bg-surface-raised rounded-sm"
              >
                {item.label}
              </Link>
            ))}
            <Link
              to="/access"
              onClick={() => setMenuOpen(false)}
              className="flex items-center justify-between border border-warning bg-warning-soft px-[12px] py-[9px] text-body-strong text-warning hover:bg-surface-raised rounded-sm"
            >
              <span>Dossier</span>
              <span className="font-mono text-[10px] uppercase">Private</span>
            </Link>
          </div>
        </nav>
      )}
    </header>
  )
}
