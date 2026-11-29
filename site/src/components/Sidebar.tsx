import { Link, useLocation } from 'react-router'
import { ALL_ENDPOINTS, ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, SITE_NAV } from '@/data/content'
import { cx, SectionIcon } from './Primitives'

interface SidebarProps {
  open: boolean
  onClose: () => void
}

const EXPLORERS = [
  { to: '/playground', label: 'Interactive Console (3D)', count: 'Live' },
  { to: '/reference/policies', label: 'TracingPolicy Catalog', count: `${ALL_POLICIES.length}` },
  { to: '/reference/graphs', label: 'CEL Decision Graphs', count: `${ALL_GRAPHS.length}` },
  { to: '/reference/api', label: 'OpenAPI HTTP Reference', count: `${ALL_ENDPOINTS.length}` },
  { to: '/reference/mcp', label: 'MCP Agent Tools', count: `${ALL_MCP_TOOLS.length}` },
]

export function Sidebar({ open, onClose }: SidebarProps) {
  const { pathname: rawPath } = useLocation()
  const pathname = rawPath.replace(/\/+$/, '') || '/'

  const content = (
    <nav aria-label="Documentation navigation" className="flex flex-col gap-[20px] p-[16px]">
      <div>
        <div className="mb-[6px] flex items-center gap-[8px] px-[8px] text-label uppercase tracking-[0.06em] text-ink-muted">
          <SectionIcon kind="enforce" size={14} className="text-ink-muted" />
          <span>Interactive Reference</span>
        </div>
        <ul className="m-0 list-none p-0">
          {EXPLORERS.map((item) => {
            const active = pathname === item.to
            return (
              <li key={item.to}>
                <Link
                  to={item.to}
                  onClick={onClose}
                  className={cx(
                    'flex h-[32px] items-center justify-between border-l-2 px-[10px] text-body',
                    active
                      ? 'border-live bg-surface-raised font-semibold text-ink'
                      : 'border-transparent text-ink-muted hover:bg-accent-soft hover:text-ink',
                  )}
                >
                  <span className="truncate">{item.label}</span>
                  <span className="font-mono text-code-sm tabular text-ink-muted">{item.count}</span>
                </Link>
              </li>
            )
          })}
        </ul>
      </div>

      {SITE_NAV.map((sec) => (
        <div key={sec.id}>
          <div className="mb-[6px] flex items-center gap-[8px] px-[8px] text-label uppercase tracking-[0.06em] text-ink-muted">
            <SectionIcon kind={sec.icon} size={14} className="text-ink-muted" />
            <span>{sec.label}</span>
          </div>
          <ul className="m-0 list-none p-0">
            {sec.items.map((item) => {
              const to = `/docs/${item.slug}`
              const active = pathname === to
              return (
                <li key={item.slug}>
                  <Link
                    to={to}
                    onClick={onClose}
                    className={cx(
                      'flex min-h-[30px] items-center justify-between gap-[6px] border-l-2 px-[10px] py-[4px] text-[13.5px] leading-[18px]',
                      active
                        ? 'border-live bg-surface-raised font-semibold text-ink'
                        : 'border-transparent text-ink-muted hover:bg-accent-soft hover:text-ink',
                    )}
                  >
                    <span className="truncate">{item.title}</span>
                    {item.badge && (
                      <span className="shrink-0 border border-live px-[4px] text-[10px] font-semibold uppercase tracking-[0.06em] text-live">
                        {item.badge}
                      </span>
                    )}
                  </Link>
                </li>
              )
            })}
          </ul>
        </div>
      ))}
    </nav>
  )

  return (
    <>
      <aside className="hidden w-[252px] shrink-0 border-r border-border bg-surface lg:block">
        <div className="sticky top-[48px] max-h-[calc(100vh-48px)] overflow-y-auto">{content}</div>
      </aside>
      {open && (
        <div className="fixed inset-0 top-[48px] z-30 flex lg:hidden">
          <div className="w-[272px] max-w-[85vw] overflow-y-auto border-r border-border bg-surface shadow-overlay">
            {content}
          </div>
          <button
            type="button"
            aria-label="Close navigation"
            onClick={onClose}
            className="flex-1 bg-black/50 border-0"
          />
        </div>
      )}
    </>
  )
}
