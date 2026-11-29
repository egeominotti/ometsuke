import { Link, useLocation } from 'react-router'
import { ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, API_VERSION, assetUrl, REPO_URL } from '@/data/content'
import { OpenIcon, SearchIcon } from '@/generated/icons'
import { Wordmark } from '@/generated/Wordmark'
import { useTheme } from '@/theme/ThemeContext'
import { cx } from './Primitives'

interface TopbarProps {
  onOpenSearch: () => void
  onToggleMenu: () => void
  menuOpen: boolean
}

const TOP_LINKS = [
  { to: '/playground', match: '/playground', label: 'Live Console' },
  { to: '/docs/installation', match: '/docs', label: 'Guides' },
  { to: '/reference/policies', match: '/reference/policies', label: 'Policies' },
  { to: '/reference/graphs', match: '/reference/graphs', label: 'Graphs' },
  { to: '/reference/api', match: '/reference/api', label: 'HTTP API' },
  { to: '/reference/mcp', match: '/reference/mcp', label: 'MCP' },
]

export function Topbar({ onOpenSearch, onToggleMenu, menuOpen }: TopbarProps) {
  const { theme, toggle } = useTheme()
  const { pathname: rawPath } = useLocation()
  const pathname = rawPath.replace(/\/+$/, '') || '/'

  return (
    <header className="sticky top-0 z-40 flex h-[48px] items-center justify-between border-b border-border bg-surface px-[16px]">
      <div className="flex min-w-0 items-center gap-[16px]">
        <button
          type="button"
          onClick={onToggleMenu}
          aria-expanded={menuOpen}
          aria-label="Toggle navigation"
          className="inline-flex h-[28px] items-center border border-border-strong px-[8px] text-label uppercase text-ink hover:bg-surface-raised rounded-sm lg:hidden"
        >
          {menuOpen ? 'Close' : 'Menu'}
        </button>

        <Link to="/" className="flex shrink-0 items-center gap-[10px] text-ink hover:text-ink" aria-label="Ometsuke documentation home">
          <img src={assetUrl('ometsuke-mark.svg')} alt="" width={24} height={24} className="block shrink-0" />
          <span className="inline-flex text-ink">
            <Wordmark height={15} />
          </span>
        </Link>

        <div className="hidden h-[48px] items-stretch border-l border-border xl:flex">
          <GaugeCell label="Version" value={`v${API_VERSION}`} />
          <GaugeCell label="Policies" value={`${ALL_POLICIES.length} watch`} tone="live" />
          <GaugeCell label="Graphs" value={`${ALL_GRAPHS.length} CEL`} />
          <GaugeCell label="MCP tools" value={`${ALL_MCP_TOOLS.length} read/prop`} tone="success" />
        </div>
      </div>

      <div className="flex items-center gap-[8px]">
        <nav aria-label="Primary sections" className="mr-[6px] hidden items-center gap-[2px] md:flex">
          {TOP_LINKS.map((item) => {
            const active = pathname === item.to || pathname.startsWith(`${item.match}/`) || pathname === item.match
            return (
              <Link
                key={item.to}
                to={item.to}
                className={cx(
                  'px-[10px] py-[5px] text-body-strong transition-colors',
                  active
                    ? 'bg-surface-raised text-ink border-b-2 border-live'
                    : 'text-ink-muted hover:bg-accent-soft hover:text-ink',
                )}
              >
                {item.label}
              </Link>
            )
          })}
        </nav>

        <button
          type="button"
          onClick={onOpenSearch}
          className="inline-flex h-[28px] items-center gap-[8px] border border-border-strong bg-surface-sunken px-[10px] text-caption text-ink-muted hover:text-ink rounded-sm"
        >
          <SearchIcon size={14} className="text-ink-muted" />
          <span className="hidden sm:inline">Search docs</span>
          <kbd className="border border-border bg-surface px-[4px] font-mono text-[10px] text-ink-muted">⌘K</kbd>
        </button>

        <button
          type="button"
          onClick={toggle}
          aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} theme`}
          className="inline-flex h-[28px] items-center border border-border-strong bg-transparent px-[10px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
        >
          {theme === 'dark' ? 'Light' : 'Dark'}
        </button>

        <a
          href={REPO_URL}
          target="_blank"
          rel="noopener noreferrer"
          className="hidden h-[28px] items-center gap-[5px] border border-border-strong px-[10px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm sm:inline-flex"
        >
          <span>GitHub</span>
          <OpenIcon size={12} />
        </a>
      </div>
    </header>
  )
}

function GaugeCell({ label, value, tone }: { label: string; value: string; tone?: 'live' | 'success' }) {
  return (
    <div className="flex flex-col justify-center border-r border-border px-[12px]">
      <span className="text-[10px] font-semibold uppercase tracking-[0.07em] text-ink-muted leading-[12px]">{label}</span>
      <span
        className={cx(
          'font-mono text-code-sm tabular leading-[16px]',
          tone === 'live' ? 'text-live' : tone === 'success' ? 'text-success' : 'text-ink',
        )}
      >
        {value}
      </span>
    </div>
  )
}
