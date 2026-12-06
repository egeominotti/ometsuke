import { useMemo, useState } from 'react'

import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { PolicyBlock } from '@/components/PolicyBlock'
import { Rail } from '@/components/Rail'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { AgentDraftsSection } from './AgentDraftsSection'
import { CatalogInspector } from './CatalogInspector'
import { CatalogPacksBar } from './CatalogPacksBar'
import {
  CATEGORIES,
  HOOK_FAMILIES,
  type HookFamily,
  type PolicyCategory,
  categoryLabel,
  categoryTone,
  parsePolicyMeta,
} from './catalogMeta'

const CRUMB = { label: 'Policies', to: '/policies' }
const ROW_GRID = 'grid grid-cols-[12px_28px_minmax(0,1fr)_52px] items-center gap-x-[12px]'
type StatusFilter = 'all' | 'active' | 'inactive'

/** Curated monitor-first TracingPolicy catalog with starter packs, live kernel status and master-detail inspector. */
export function CatalogPicker() {
  const catalog = usePending(['catalog', 'policies'], (c) => c.catalog.policies())
  const drafts = usePending(['proposals', 'policy-drafts'], (c) => c.proposals.policyDrafts())
  const livePolicies = usePending(['policies', 'list'], (c) => c.policies.list())
  const [category, setCategory] = useState<PolicyCategory>('all')
  const [hookFamily, setHookFamily] = useState<HookFamily>('all')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('all')
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | undefined>(undefined)

  const needle = query.trim().toLowerCase()
  const allPolicies = useMemo(() => (catalog.status === 'ready' ? catalog.data : []), [catalog])
  const metaById = useMemo(() => new Map(allPolicies.map((p) => [p.id, parsePolicyMeta(p.yaml)])), [allPolicies])
  const hardeningCount = allPolicies.filter((p) => p.category === 'kernel-hardening').length

  const standingByName = new Map<string, string>()
  if (livePolicies.status === 'ready') {
    for (const row of livePolicies.data.rows) {
      if (row.standing !== 'not loaded' && row.standing !== 'unproven') {
        standingByName.set(row.name, row.standing)
      }
    }
  }
  const activeNames = new Set(standingByName.keys())
  const idToName = new Map(allPolicies.map((p) => [p.id, p.name]))
  const activeCatalogCount = allPolicies.filter((p) => activeNames.has(p.name)).length

  const filtered = allPolicies.filter((p) => {
    if (category !== 'all' && p.category !== category) return false
    const isActive = activeNames.has(p.name)
    if (statusFilter === 'active' && !isActive) return false
    if (statusFilter === 'inactive' && isActive) return false
    const meta = metaById.get(p.id)
    if (hookFamily !== 'all' && meta?.family !== hookFamily) return false
    if (needle === '') return true
    return (
      p.title.toLowerCase().includes(needle) ||
      p.name.toLowerCase().includes(needle) ||
      p.summary.toLowerCase().includes(needle) ||
      p.category.toLowerCase().includes(needle) ||
      p.yaml.toLowerCase().includes(needle)
    )
  })

  const activePolicy = filtered.find((p) => p.id === selectedId) ?? filtered[0]

  return (
    <div className="flex w-full max-w-[1360px] flex-col gap-[16px]">
      <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Policy catalog" crumb={CRUMB}>
        <AppLink href="/kernel-live">Kernel live</AppLink>
        <AppLink href="/policies/hardening">Kernel hardening</AppLink>
        <AppLink href="/threats/timeline">Incident timeline</AppLink>
        <AppLink href="/policies/load">Custom YAML</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px] text-ink-muted">
        Curated monitor-first TracingPolicies shipped with Ometsuke. Select any template to inspect its kernel hooks, tune binary allowlists, or seal a starter pack in watch mode.
      </p>

      {catalog.status === 'ready' && hardeningCount > 0 && (
        <Panel as="section" aria-label="Kernel hardening workbench" className="flex flex-wrap items-center justify-between gap-[16px] border-l-2 border-l-warning px-[20px] py-[14px]">
          <div className="flex min-w-[260px] flex-1 items-center gap-[14px]">
            <PolicyBlock standing="watching" size={26} strokeWidth={1.2} className="shrink-0" />
            <div className="flex min-w-0 flex-col gap-[2px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <span className="font-semibold text-ink">Dedicated kernel hardening workbench</span>
                <Tag tone="warning">{`${hardeningCount} controls`}</Tag>
                {activeCatalogCount > 0 && <Tag tone="success">{`${activeCatalogCount} catalog active`}</Tag>}
              </div>
              <span className="text-caption text-ink-muted">
                {`CIS/KSPP host sysctl audit, live eBPF capability probes, and ${hardeningCount} monitor-first kernel hardening policies across 4 defense layers.`}
              </span>
            </div>
          </div>
          <ButtonLink variant="outline" href="/policies/hardening" className="shrink-0">
            Open kernel hardening
          </ButtonLink>
        </Panel>
      )}

      {catalog.status === 'ready' && <CatalogPacksBar activeNames={activeNames} idToName={idToName} />}

      {drafts.status === 'ready' && <AgentDraftsSection drafts={drafts.data} />}

      {catalog.status === 'loading' && <StatePanel state="loading">Reading policy catalog</StatePanel>}
      {catalog.status === 'unavailable' && <StatePanel state="empty">{catalog.why.text}</StatePanel>}
      {catalog.status === 'error' && (
        <StatePanel state="error" onRetry={() => catalog.retry()}>
          {catalog.message}
        </StatePanel>
      )}

      {catalog.status === 'ready' && (
        <div className="flex flex-col gap-[16px]">
          <Panel className="flex flex-col gap-[12px] p-[16px]">
            <div className="flex flex-wrap items-center justify-between gap-[12px]">
              <div className="flex min-w-[240px] flex-1 items-center gap-[8px]">
                <label className="flex flex-1 items-center">
                  <span className="sr-only">Filter catalog policies</span>
                  <input
                    type="search"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    placeholder="Search title, syscall, path or port (e.g. io_uring, /etc/shadow, tcp_connect)"
                    aria-label="Filter catalog policies"
                    className="h-[34px] w-full max-w-[460px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
                  />
                </label>
                {(query !== '' || category !== 'all' || hookFamily !== 'all' || statusFilter !== 'all') && (
                  <Button
                    variant="outline"
                    size={28}
                    onClick={() => {
                      setQuery('')
                      setCategory('all')
                      setHookFamily('all')
                      setStatusFilter('all')
                    }}
                  >
                    Reset
                  </Button>
                )}
              </div>

              <div className="flex flex-wrap items-center gap-[12px]">
                <div role="group" aria-label="Filter by kernel loaded status" className="flex items-center gap-[4px]">
                  <span className="mr-[4px] text-label text-ink-muted uppercase">Status</span>
                  {(['all', 'active', 'inactive'] as StatusFilter[]).map((st) => (
                    <button
                      key={st}
                      type="button"
                      aria-pressed={statusFilter === st}
                      onClick={() => setStatusFilter(st)}
                      className={cx(
                        'inline-flex h-[28px] cursor-pointer items-center rounded-[3px] border px-[8px] font-mono text-code-sm transition-colors',
                        statusFilter === st
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {st === 'all' ? 'All' : st === 'active' ? `Active (${activeCatalogCount})` : 'Not loaded'}
                    </button>
                  ))}
                </div>
                <div role="group" aria-label="Filter by kernel hook type" className="flex flex-wrap items-center gap-[4px]">
                  <span className="mr-[4px] text-label text-ink-muted uppercase">Hook</span>
                  {HOOK_FAMILIES.map((hf) => (
                    <button
                      key={hf.id}
                      type="button"
                      aria-pressed={hookFamily === hf.id}
                      onClick={() => setHookFamily(hf.id)}
                      className={cx(
                        'inline-flex h-[28px] cursor-pointer items-center rounded-[3px] border px-[8px] font-mono text-code-sm transition-colors',
                        hookFamily === hf.id
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {hf.label}
                    </button>
                  ))}
                </div>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-[10px] border-t border-border pt-[12px]">
              <div role="group" aria-label="Filter policies by category" className="flex flex-wrap gap-[6px]">
                {CATEGORIES.map((item) => {
                  const count = item.id === 'all' ? allPolicies.length : allPolicies.filter((p) => p.category === item.id).length
                  const active = category === item.id
                  return (
                    <button
                      key={item.id}
                      type="button"
                      aria-pressed={active}
                      onClick={() => setCategory(item.id)}
                      className={cx(
                        'inline-flex h-[30px] cursor-pointer items-center rounded-[3px] border px-[10px] text-[13px] transition-colors',
                        active
                          ? 'border-live bg-surface-raised font-semibold text-ink'
                          : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {`${item.label} (${count})`}
                    </button>
                  )
                })}
              </div>
              <p className="m-0 font-mono text-code-sm text-ink-muted">
                {`Showing ${filtered.length} of ${allPolicies.length} curated monitor-first templates.`}
              </p>
            </div>
          </Panel>

          {filtered.length === 0 ? (
            <StatePanel state="empty">No policy templates match the current filter.</StatePanel>
          ) : (
            <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[minmax(0,1fr)_440px]">
              <Panel as="section" aria-label="Policy template ledger" className="min-w-0">
                <div className={`${ROW_GRID} bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase`}>
                  <div><span className="sr-only">State</span></div>
                  <div><span className="sr-only">Block</span></div>
                  <div>Template &amp; kernel hook</div>
                  <div className="text-right">Action</div>
                </div>
                <div className="max-h-[760px] overflow-y-auto">
                  {filtered.map((policy) => {
                    const selected = activePolicy?.id === policy.id
                    const meta = metaById.get(policy.id) ?? parsePolicyMeta(policy.yaml)
                    const primaryHook = meta.hooks[0] ?? 'kprobe'
                    const standing = standingByName.get(policy.name)
                    return (
                      <div
                        key={policy.id}
                        className={cx(
                          ROW_GRID,
                          'border-t border-border px-[16px] py-[11px] transition-colors',
                          selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                        )}
                      >
                        <Rail tone={selected ? 'live' : standing ? 'success' : categoryTone(policy.category)} strong={selected} />
                        <PolicyBlock standing={standing === 'enforcing' ? 'enforcing' : 'watching'} size={26} strokeWidth={1.2} />
                        <button
                          type="button"
                          onClick={() => setSelectedId(policy.id)}
                          aria-pressed={selected}
                          className="flex min-w-0 cursor-pointer flex-col items-start gap-[4px] border-0 bg-transparent p-0 text-left"
                        >
                          <div className="flex flex-wrap items-center gap-[8px]">
                            <span className="text-[14px] font-semibold leading-[19px] text-ink">{printable(policy.title)}</span>
                            <Tag tone={categoryTone(policy.category)}>{categoryLabel(policy.category)}</Tag>
                            {standing !== undefined && (
                              <Tag tone={standing === 'enforcing' ? 'success' : 'live'} filled={standing === 'enforcing'}>
                                {standing === 'enforcing' ? 'enforcing' : 'active'}
                              </Tag>
                            )}
                            <span className="border border-border bg-surface-sunken px-[6px] py-[1px] font-mono text-code-sm text-ink-muted">
                              {printable(primaryHook)}
                              {meta.hooks.length > 1 ? ` +${meta.hooks.length - 1}` : ''}
                            </span>
                          </div>
                          <span className="line-clamp-1 text-caption text-ink-muted">{printable(policy.summary)}</span>
                        </button>
                        <div className="text-right">
                          <AppLink
                            href={'/policies/load?catalog=' + encodeURIComponent(policy.id)}
                            aria-label={`Load ${printable(policy.title)} in watch mode`}
                            className="font-mono text-code-sm"
                          >
                            Load
                          </AppLink>
                        </div>
                      </div>
                    )
                  })}
                </div>
              </Panel>

              <CatalogInspector key={activePolicy?.id ?? 'none'} policy={activePolicy} liveStanding={activePolicy ? standingByName.get(activePolicy.name) : undefined} />
            </div>
          )}
        </div>
      )}
    </div>
  )
}
