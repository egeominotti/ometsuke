import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { ALL_GRAPHS, ALL_MCP_TOOLS, ALL_POLICIES, UNIFIED_SEARCH, type SearchRecord } from '@/data/content'
import { SearchIcon } from '@/generated/icons'
import { cx, Tag, type TagTone } from './Primitives'

const FOCUSABLE_SELECTOR =
  'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

interface SearchModalProps {
  open: boolean
  onClose: () => void
}

const KIND_TONE: Record<SearchRecord['kind'], { label: string; tone: TagTone }> = {
  doc: { label: 'Guide', tone: 'live' },
  heading: { label: 'Section', tone: 'info' },
  policy: { label: 'Policy', tone: 'warning' },
  graph: { label: 'Graph', tone: 'live' },
  api: { label: 'HTTP API', tone: 'success' },
  mcp: { label: 'MCP Tool', tone: 'success' },
}

export function SearchModal({ open, onClose }: SearchModalProps) {
  const [query, setQuery] = useState('')
  const [selected, setSelected] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
  const dialogRef = useRef<HTMLDivElement>(null)
  const previousFocusRef = useRef<HTMLElement | null>(null)
  const wasOpenRef = useRef(false)
  const navigate = useNavigate()

  useEffect(() => {
    if (open) {
      wasOpenRef.current = true
      previousFocusRef.current = document.activeElement instanceof HTMLElement ? document.activeElement : null
      setQuery('')
      setSelected(0)
      const timer = window.setTimeout(() => inputRef.current?.focus(), 10)
      return () => window.clearTimeout(timer)
    }
    if (wasOpenRef.current) {
      wasOpenRef.current = false
      const trigger = previousFocusRef.current
      previousFocusRef.current = null
      if (trigger && trigger.isConnected) {
        trigger.focus()
      }
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault()
        onClose()
        return
      }
      if (e.key !== 'Tab') return
      const dialog = dialogRef.current
      if (!dialog) return
      const focusables = Array.from(dialog.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR))
      if (focusables.length === 0) {
        e.preventDefault()
        return
      }
      const first = focusables[0]
      const last = focusables[focusables.length - 1]
      const active = document.activeElement
      if (e.shiftKey) {
        if (active === first || !dialog.contains(active)) {
          e.preventDefault()
          last.focus()
        }
      } else if (active === last || !dialog.contains(active)) {
        e.preventDefault()
        first.focus()
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => document.removeEventListener('keydown', onKeyDown)
  }, [open, onClose])

  const results = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) {
      return UNIFIED_SEARCH.filter((r) => r.kind === 'doc').slice(0, 12)
    }
    const terms = q.split(/\s+/).filter(Boolean)
    const scored: { item: SearchRecord; score: number }[] = []
    for (const item of UNIFIED_SEARCH) {
      if (!terms.every((t) => item.keywords.includes(t))) continue
      let score = 1
      const titleLow = item.title.toLowerCase()
      if (titleLow === q) score += 20
      else if (titleLow.startsWith(q)) score += 10
      else if (titleLow.includes(q)) score += 6
      if (item.kind === 'doc' || item.kind === 'mcp' || item.kind === 'policy') score += 2
      scored.push({ item, score })
    }
    scored.sort((a, b) => b.score - a.score)
    return scored.slice(0, 24).map((s) => s.item)
  }, [query])

  useEffect(() => {
    setSelected(0)
  }, [query])

  if (!open) return null

  const go = (item: SearchRecord) => {
    onClose()
    void navigate(item.route)
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Search Ometsuke documentation"
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/65 px-[16px] pt-[72px]"
      onClick={onClose}
    >
      <div
        ref={dialogRef}
        className="w-full max-w-[680px] border border-border-strong bg-surface shadow-overlay corner-ticks"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-[10px] border-b border-border bg-surface-sunken px-[14px] py-[10px]">
          <SearchIcon size={16} className="text-ink-muted" />
          <input
            ref={inputRef}
            type="text"
            aria-label="Search documentation, policies, graphs, and API"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Escape') onClose()
              else if (e.key === 'ArrowDown') {
                e.preventDefault()
                setSelected((s) => Math.min(results.length - 1, s + 1))
              } else if (e.key === 'ArrowUp') {
                e.preventDefault()
                setSelected((s) => Math.max(0, s - 1))
              } else if (e.key === 'Enter' && results[selected]) {
                e.preventDefault()
                go(results[selected])
              }
            }}
            placeholder={`Search guides, ${ALL_POLICIES.length} policies, ${ALL_GRAPHS.length} graphs, HTTP endpoints, ${ALL_MCP_TOOLS.length} MCP tools...`}
            className="w-full border-0 bg-transparent text-body text-ink outline-none placeholder:text-ink-muted"
          />
          <button
            type="button"
            onClick={onClose}
            className="border border-border-strong px-[6px] py-[2px] font-mono text-[11px] text-ink-muted hover:text-ink rounded-sm"
          >
            ESC
          </button>
        </div>

        <div className="max-h-[420px] overflow-y-auto divide-y divide-border">
          {results.length === 0 ? (
            <div className="p-[20px] text-body text-ink-muted">
              No matching guide, policy, graph, endpoint or MCP tool for &ldquo;{query}&rdquo;.
            </div>
          ) : (
            results.map((item, idx) => {
              const badge = KIND_TONE[item.kind]
              return (
                <button
                  key={item.id}
                  type="button"
                  onMouseEnter={() => setSelected(idx)}
                  onClick={() => go(item)}
                  className={cx(
                    'flex w-full items-start justify-between gap-[12px] border-0 px-[14px] py-[10px] text-left',
                    idx === selected ? 'bg-surface-raised' : 'bg-transparent hover:bg-accent-soft',
                  )}
                >
                  <div className="min-w-0">
                    <div className="truncate font-mono text-[13px] font-medium text-ink">{item.title}</div>
                    <div className="truncate text-caption text-ink-muted">{item.subtitle}</div>
                  </div>
                  <Tag tone={badge.tone} className="shrink-0">
                    {badge.label}
                  </Tag>
                </button>
              )
            })
          )}
        </div>

        <div className="flex items-center justify-between border-t border-border bg-surface-sunken px-[14px] py-[6px] text-caption text-ink-muted">
          <span>Offline index · {UNIFIED_SEARCH.length} entries across docs, policies, graphs, API & MCP</span>
          <span className="font-mono text-code-sm">↑↓ navigate · ↵ open</span>
        </div>
      </div>
    </div>
  )
}
