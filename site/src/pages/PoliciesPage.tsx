import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import { CopyButton, cx, Panel, PolicyBlock, SectionSeal, Tag } from '@/components/Primitives'
import { IsometricPolicyLab } from '@/components/reference/IsometricPolicyLab'
import { ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_POLICIES, REPO_URL, STARTER_PACKS } from '@/data/content'
import { OpenIcon } from '@/generated/icons'

export function PoliciesPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [query, setQuery] = useState('')
  const [category, setCategory] = useState('all')
  const [packId, setPackId] = useState('all')
  const [hookKind, setHookKind] = useState('all')
  const [showWalkthrough, setShowWalkthrough] = useState(false)

  const categories = useMemo(
    () => ['all', ...Array.from(new Set(ALL_POLICIES.map((p) => p.category))).sort()],
    [],
  )

  const activePack = STARTER_PACKS.find((p) => p.id === packId)

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return ALL_POLICIES.filter((p) => {
      if (category !== 'all' && p.category !== category) return false
      if (hookKind !== 'all' && p.hookKind !== hookKind) return false
      if (activePack && !activePack.policyIds.includes(p.id)) return false
      if (!q) return true
      return `${p.id} ${p.name} ${p.title} ${p.description} ${p.category} ${p.hooks.join(' ')}`.toLowerCase().includes(q)
    })
  }, [query, category, hookKind, activePack])

  const selectedId = searchParams.get('id')
  const selected = useMemo(
    () => filtered.find((p) => p.id === selectedId) ?? ALL_POLICIES.find((p) => p.id === selectedId) ?? filtered[0],
    [filtered, selectedId],
  )

  useEffect(() => {
    document.title = 'TracingPolicy Catalog (108) — Ometsuke Docs'
  }, [])

  return (
    <div className="mx-auto max-w-[1280px] space-y-[20px] px-[20px] py-[24px] lg:px-[32px]">
      <Panel ticks className="p-[22px]">
        <div className="flex items-start gap-[14px]">
          <SectionSeal kind="enforce" />
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-[8px]">
              <span className="text-label uppercase tracking-[0.06em] text-ink-muted">Interactive Reference</span>
              <Tag tone="live">{ALL_POLICIES.length} Policies</Tag>
              <Tag tone="success">Monitor-first</Tag>
              <Tag tone="info">{STARTER_PACKS.length} Starter Packs</Tag>
            </div>
            <h1 className="mt-[4px] mb-[6px] font-display text-[28px] font-medium leading-[34px] text-ink">
              Curated TracingPolicy Catalog
            </h1>
            <p className="m-0 max-w-[74ch] text-body text-ink-muted">
              Every policy below is validated live on Linux 6.12 with Cilium Tetragon v1.8.0 and ships in monitor mode.
              Switching any policy to enforce requires an explicit human seal and proof of current kernel attachment.
            </p>
          </div>
          <button
            type="button"
            aria-expanded={showWalkthrough}
            onClick={() => setShowWalkthrough((v) => !v)}
            className="h-[32px] shrink-0 border border-live bg-surface-raised px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:opacity-90 rounded-sm"
          >
            {showWalkthrough ? 'Hide 3D Walkthrough' : '3D Lifecycle Simulator'}
          </button>
        </div>
      </Panel>

      {showWalkthrough && <ScenarioSimulator initialScenario="workload-egress-seal" />}

      {/* Starter packs */}
      <div className="grid grid-cols-1 gap-[10px] md:grid-cols-2 xl:grid-cols-3">
        {STARTER_PACKS.map((pack) => {
          const active = packId === pack.id
          return (
            <button
              key={pack.id}
              type="button"
              onClick={() => setPackId(active ? 'all' : pack.id)}
              className={cx(
                'border p-[14px] text-left transition-colors',
                active
                  ? 'border-live bg-surface-raised corner-ticks'
                  : 'border-border bg-surface hover:border-border-strong',
              )}
            >
              <div className="flex items-center justify-between gap-[8px]">
                <span className="text-subtitle text-ink">{pack.title}</span>
                <Tag tone={active ? 'live' : 'info'}>{pack.policyIds.length} policies</Tag>
              </div>
              <p className="mt-[6px] mb-0 text-caption text-ink-muted">{pack.summary}</p>
            </button>
          )
        })}
      </div>

      {/* Filters */}
      <Panel className="flex flex-wrap items-center gap-[10px] p-[12px]">
        <input
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Filter by policy name, kernel hook (security_file_open, tcp_connect), or description..."
          className="h-[32px] min-w-[240px] flex-1 border border-border-strong bg-surface-sunken px-[10px] text-body text-ink rounded-sm"
        />
        <select
          aria-label="Filter by category"
          value={category}
          onChange={(e) => setCategory(e.target.value)}
          className="h-[32px] border border-border-strong bg-surface-sunken px-[10px] text-body text-ink rounded-sm"
        >
          {categories.map((c) => (
            <option key={c} value={c}>
              {c === 'all' ? 'All categories' : c}
            </option>
          ))}
        </select>
        <select
          aria-label="Filter by hook type"
          value={hookKind}
          onChange={(e) => setHookKind(e.target.value)}
          className="h-[32px] border border-border-strong bg-surface-sunken px-[10px] text-body text-ink rounded-sm"
        >
          <option value="all">All hooks</option>
          <option value="kprobe">kprobe</option>
          <option value="lsmhook">lsmhook</option>
          <option value="tracepoint">tracepoint</option>
        </select>
        {(packId !== 'all' || category !== 'all' || hookKind !== 'all' || query) && (
          <button
            type="button"
            onClick={() => {
              setPackId('all')
              setCategory('all')
              setHookKind('all')
              setQuery('')
            }}
            className="h-[32px] border border-border-strong px-[10px] text-label uppercase text-ink hover:bg-surface-raised rounded-sm"
          >
            Reset ({filtered.length})
          </button>
        )}
      </Panel>

      {/* Split master / detail */}
      <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
        <Panel className="max-h-[680px] overflow-y-auto divide-y divide-border lg:col-span-5">
          <div className="sticky top-0 flex items-center justify-between border-b border-border bg-surface-sunken px-[12px] py-[8px] text-label uppercase tracking-[0.06em] text-ink-muted">
            <span>Showing {filtered.length} of {ALL_POLICIES.length}</span>
            <span>Mode</span>
          </div>
          {filtered.map((p) => {
            const active = selected?.id === p.id
            return (
              <button
                key={p.id}
                type="button"
                onClick={() => setSearchParams({ id: p.id })}
                className={cx(
                  'flex w-full items-start justify-between gap-[10px] border-0 border-l-2 px-[12px] py-[10px] text-left',
                  active
                    ? 'border-l-live bg-surface-raised'
                    : 'border-l-transparent bg-transparent hover:bg-accent-soft',
                )}
              >
                <div className="flex min-w-0 items-start gap-[10px]">
                  <PolicyBlock mode={p.mode} size={18} />
                  <div className="min-w-0">
                    <div className="truncate font-mono text-[13px] font-medium text-ink">{p.name}</div>
                    <div className="truncate text-caption text-ink-muted">{p.title}</div>
                  </div>
                </div>
                <Tag tone="live" className="shrink-0">
                  {p.category}
                </Tag>
              </button>
            )
          })}
        </Panel>

        <Panel ticks className="p-[20px] lg:col-span-7">
          {selected ? (
            <div className="space-y-[16px]">
              <div className="flex flex-wrap items-start justify-between gap-[12px]">
                <div className="flex items-start gap-[12px]">
                  <PolicyBlock mode={selected.mode} size={26} />
                  <div>
                    <div className="flex flex-wrap items-center gap-[6px]">
                      <Tag tone="live">{selected.mode}</Tag>
                      <Tag tone="info">{selected.category}</Tag>
                      <Tag tone="info">{selected.hookKind}</Tag>
                    </div>
                    <h2 className="mt-[6px] mb-[2px] font-mono text-[18px] font-medium text-ink">{selected.name}</h2>
                    <div className="text-subtitle text-ink-muted">{selected.title}</div>
                  </div>
                </div>
                <div className="flex items-center gap-[8px]">
                  <CopyButton text={selected.yaml} label="Copy YAML" />
                  <a
                    href={`${REPO_URL}/blob/main/policies/${selected.id}.yaml`}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex items-center gap-[4px] border border-border-strong px-[10px] py-[3px] text-label uppercase text-ink hover:bg-surface-raised rounded-sm"
                  >
                    <span>Source</span>
                    <OpenIcon size={11} />
                  </a>
                </div>
              </div>

              <p className="m-0 text-body text-ink">{selected.description}</p>

              <IsometricPolicyLab policy={selected} />

              <div className="border border-border bg-surface-sunken p-[12px]">
                <div className="mb-[6px] text-label uppercase tracking-[0.06em] text-ink-muted">Attached kernel hooks</div>
                <div className="flex flex-wrap gap-[6px]">
                  {selected.hooks.map((h) => (
                    <code key={h} className="border border-border bg-surface px-[8px] py-[2px] font-mono text-code-sm text-ink">
                      {h}
                    </code>
                  ))}
                </div>
              </div>

              <div className="border border-border bg-surface-sunken">
                <div className="flex items-center justify-between border-b border-border bg-surface px-[12px] py-[6px]">
                  <span className="font-mono text-code-sm text-ink-muted">policies/{selected.id}.yaml</span>
                  <CopyButton text={selected.yaml} />
                </div>
                <pre
                  tabIndex={0}
                  aria-label={`${selected.name} TracingPolicy YAML`}
                  className="m-0 max-h-[420px] overflow-auto p-[14px] font-mono text-code leading-[20px] text-ink"
                >
                  <code>{selected.yaml}</code>
                </pre>
              </div>
            </div>
          ) : (
            <div className="text-body text-ink-muted">No policies match the current filters.</div>
          )}
        </Panel>
      </div>
    </div>
  )
}
