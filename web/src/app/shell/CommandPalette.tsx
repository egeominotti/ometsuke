import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { fleetAdminApi } from '@/api/fleetAdmin'
import { setActiveNode, useActiveNode } from '@/api/nodeScope'
import { cx } from '@/components/cx'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { type ThemeChoice, useTheme } from '../theme/ThemeProvider'
import { NAV } from './nav'

interface PaletteItem {
  id: string
  group: string
  label: string
  hint: string
  keywords: string
  run: () => void
}

const EXTRA_ROUTES: { group: string; label: string; to: string; keywords: string }[] = [
  { group: 'Enforce', label: 'Policy catalog', to: '/policies/load?catalog=1', keywords: 'templates starter packs yaml' },
  { group: 'Enforce', label: 'Load custom policy', to: '/policies/load', keywords: 'watch mode yaml' },
  { group: 'Enforce', label: 'Protection mode', to: '/protection', keywords: 'auto enforce profile' },
  { group: 'Enforce', label: 'Autonomous investigation', to: '/protection/autonomous', keywords: 'egress quarantine delegation' },
  { group: 'Enforce', label: 'Execute response action', to: '/actions/execute', keywords: 'freeze sigstop kill isolate container' },
  { group: 'Watch', label: 'Threat signals', to: '/threats', keywords: 'findings detections mitre' },
  { group: 'Judge', label: 'Graph catalog', to: '/graphs/catalog', keywords: 'cel templates' },
  { group: 'Judge', label: 'Graph editor', to: '/graphs/editor', keywords: 'cel author yaml' },
  { group: 'Judge', label: 'Compare decision graphs', to: '/graphs/compare', keywords: 'replay diff' },
  { group: 'System', label: 'Model providers', to: '/settings/providers', keywords: 'llm judge api key budget' },
  { group: 'System', label: 'Assistant', to: '/assist?section=events', keywords: 'ai help guide' },
]

const THEMES: [ThemeChoice, string][] = [
  ['dark', 'Switch theme to Dark'],
  ['light', 'Switch theme to Light'],
  ['system', 'Switch theme to Follow the system'],
]

/**
 * Keyboard-driven command palette (`Cmd+K` / `Ctrl+K`) for rapid section jumping, remote node
 * scoping and theme toggling. Renders nothing while closed so locked screen pixels stay untouched.
 */
export function CommandPalette() {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [cursor, setCursor] = useState(0)
  const inputRef = useRef<HTMLInputElement>(null)
  const listRef = useRef<HTMLDivElement>(null)
  const lastFocusRef = useRef<HTMLElement | null>(null)
  const navigate = useNavigate()
  const activeNode = useActiveNode()
  const cache = useQueryClient()
  const { choice, setChoice } = useTheme()

  const nodesQ = useQuery({
    queryKey: ['fleet', 'palette-nodes'],
    queryFn: () => fleetAdminApi.nodesPage({ limit: 50 }),
    enabled: open,
    retry: false,
    staleTime: 15_000,
  })

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        setOpen((was) => {
          if (!was) {
            lastFocusRef.current = document.activeElement instanceof HTMLElement ? document.activeElement : null
            setQuery('')
            setCursor(0)
          }
          return !was
        })
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  useEffect(() => {
    if (open) {
      inputRef.current?.focus()
      const onDialogKey = (event: KeyboardEvent) => {
        if (event.key === 'Escape' && !event.isComposing) {
          event.preventDefault()
          event.stopImmediatePropagation()
          setOpen(false)
        } else if (event.key === 'Tab') {
          event.preventDefault()
          inputRef.current?.focus()
        }
      }
      document.addEventListener('keydown', onDialogKey, true)
      return () => document.removeEventListener('keydown', onDialogKey, true)
    } else if (lastFocusRef.current) {
      lastFocusRef.current.focus()
      lastFocusRef.current = null
    }
    return undefined
  }, [open])

  const close = () => setOpen(false)

  const items = useMemo<PaletteItem[]>(() => {
    const list: PaletteItem[] = []
    if (activeNode !== null) {
      list.push({
        id: 'scope-local',
        group: 'Scope',
        label: 'Return to local host',
        hint: `Clear ${printable(activeNode)}`,
        keywords: 'local hub exit remote scope reset',
        run: () => {
          setActiveNode(null)
          void cache.invalidateQueries()
          close()
        },
      })
    }
    for (const group of NAV) {
      for (const item of group.items) {
        list.push({
          id: `nav-${item.id}`,
          group: group.label,
          label: item.label,
          hint: item.to,
          keywords: `${group.label} ${item.label} ${item.to}`,
          run: () => {
            close()
            void navigate(item.to)
          },
        })
      }
    }
    for (const extra of EXTRA_ROUTES) {
      list.push({
        id: `extra-${extra.to}`,
        group: extra.group,
        label: extra.label,
        hint: extra.to,
        keywords: `${extra.group} ${extra.label} ${extra.to} ${extra.keywords}`,
        run: () => {
          close()
          void navigate(extra.to)
        },
      })
    }
    for (const node of nodesQ.data?.nodes ?? []) {
      const label = node.hostname || node.id
      list.push({
        id: `node-${node.id}`,
        group: 'Remote node',
        label: `Scope to ${printable(label)}`,
        hint: `${printable(node.id)} · ${printable(node.status)}`,
        keywords: `node fleet remote scope pq ${node.id} ${node.hostname} ${node.cluster}`,
        run: () => {
          setActiveNode(node.id)
          void cache.invalidateQueries()
          close()
        },
      })
    }
    for (const [value, label] of THEMES) {
      list.push({
        id: `theme-${value}`,
        group: 'Theme',
        label,
        hint: choice === value ? 'active' : '',
        keywords: `theme color dark light system ${value}`,
        run: () => {
          setChoice(value)
          close()
        },
      })
    }
    return list
  }, [activeNode, cache, choice, navigate, nodesQ.data?.nodes, setChoice])

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase()
    if (needle === '') return items.slice(0, 18)
    const parts = needle.split(/\s+/u)
    return items
      .filter((item) => {
        const hay = `${item.group} ${item.label} ${item.hint} ${item.keywords}`.toLowerCase()
        return parts.every((p) => hay.includes(p))
      })
      .slice(0, 24)
  }, [items, query])

  const safeCursor = filtered.length === 0 ? 0 : Math.min(cursor, filtered.length - 1)
  const activeOptionId = filtered[safeCursor] ? `cmd-opt-${filtered[safeCursor].id}` : undefined

  useEffect(() => {
    if (!open || activeOptionId === undefined) return
    const el = listRef.current?.querySelector<HTMLElement>(`[id="${CSS.escape(activeOptionId)}"]`)
    if (el && typeof el.scrollIntoView === 'function') el.scrollIntoView({ block: 'nearest' })
  }, [open, activeOptionId])

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center px-[16px] pt-[12vh]">
      <button
        type="button"
        tabIndex={-1}
        aria-label="Close command palette"
        onClick={close}
        className="fixed inset-0 z-0 cursor-default border-0 bg-bg/70 p-0"
      />
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Quick command palette"
        className="relative z-10 box-border flex w-full max-w-[600px] flex-col border border-border-strong bg-surface shadow-overlay"
      >
        <div className="flex items-center gap-[10px] border-b border-border px-[14px] py-[10px]">
          <input
            ref={inputRef}
            type="search"
            role="combobox"
            aria-expanded="true"
            aria-autocomplete="list"
            aria-controls="cmd-palette-list"
            aria-activedescendant={activeOptionId}
            value={query}
            onChange={(event) => {
              setQuery(event.target.value)
              setCursor(0)
            }}
            onKeyDown={(event) => {
              if (event.key === 'Escape') {
                event.preventDefault()
                close()
              } else if (event.key === 'ArrowDown') {
                event.preventDefault()
                setCursor((c) => (filtered.length === 0 ? 0 : (c + 1) % filtered.length))
              } else if (event.key === 'ArrowUp') {
                event.preventDefault()
                setCursor((c) => (filtered.length === 0 ? 0 : (c - 1 + filtered.length) % filtered.length))
              } else if (event.key === 'Enter' && filtered[safeCursor]) {
                event.preventDefault()
                filtered[safeCursor].run()
              }
            }}
            placeholder="Jump to a section, scope a remote PQ node, or switch theme…"
            aria-label="Search commands and sections"
            className="w-full border-0 bg-transparent font-sans text-[14px] text-ink outline-none placeholder:text-ink-muted"
          />
          <span className="shrink-0 border border-border px-[6px] py-[1px] font-mono text-code-sm text-ink-muted">ESC</span>
        </div>
        <div ref={listRef} id="cmd-palette-list" role="listbox" aria-label="Matching commands" className="max-h-[360px] overflow-y-auto py-[4px]">
          {filtered.length === 0 ? (
            <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">No matching sections or commands.</p>
          ) : (
            filtered.map((item, idx) => {
              const selected = idx === safeCursor
              return (
                <button
                  key={item.id}
                  id={`cmd-opt-${item.id}`}
                  type="button"
                  tabIndex={-1}
                  role="option"
                  aria-selected={selected}
                  onMouseEnter={() => setCursor(idx)}
                  onClick={item.run}
                  className={cx(
                    'flex w-full cursor-pointer items-center justify-between gap-[12px] border-0 px-[14px] py-[8px] text-left [font-family:inherit]',
                    selected ? 'bg-(--figure-selected) text-ink shadow-[inset_2px_0_0_var(--live)]' : 'bg-transparent text-ink',
                  )}
                >
                  <span className="flex min-w-0 items-center gap-[8px]">
                    <Tag tone={item.group === 'Remote node' || item.group === 'Scope' ? 'live' : 'info'}>{item.group}</Tag>
                    <span className="truncate text-[13px] font-medium">{item.label}</span>
                  </span>
                  {item.hint !== '' && <span className="shrink-0 font-mono text-code-sm text-ink-muted">{item.hint}</span>}
                </button>
              )
            })
          )}
        </div>
        <div className="flex items-center justify-between border-t border-border bg-surface-sunken px-[14px] py-[6px] font-mono text-[11px] text-ink-muted">
          <span>↑↓ navigate · Enter open · Esc close</span>
          <span>⌘K / Ctrl+K</span>
        </div>
      </div>
    </div>
  )
}
