import { useState } from 'react'

import { usePending } from '@/api/hooks/usePending'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { canCopy, useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'

const CRUMB = { label: 'Decision graphs', to: '/graphs' }

/** Master-detail curated decision graph catalog showing MITRE mappings, required TracingPolicies and YAML preview. */
export function CatalogGraphsPage() {
  const activeNode = useActiveNode()
  const catalog = usePending(['catalog', 'graphs'], (c) => c.catalog.graphs())
  const livePolicies = usePending(['policies', 'list', activeNode ?? 'local'], (c) => c.policies.list())
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | undefined>(undefined)
  const { said, copy } = useCopy()

  const activeNames = new Set<string>()
  if (livePolicies.status === 'ready') {
    for (const row of livePolicies.data.rows) {
      if (row.standing !== 'not loaded' && row.standing !== 'unproven') {
        activeNames.add(row.name)
      }
    }
  }

  const needle = query.trim().toLowerCase()
  const allGraphs = catalog.status === 'ready' ? catalog.data : []
  const filtered = allGraphs.filter((g) => {
    if (needle === '') return true
    return (
      g.title.toLowerCase().includes(needle) ||
      g.name.toLowerCase().includes(needle) ||
      g.summary.toLowerCase().includes(needle) ||
      g.mitre_techniques.some((m) => m.toLowerCase().includes(needle)) ||
      g.required_policies.some((r) => r.toLowerCase().includes(needle))
    )
  })
  const active = filtered.find((g) => g.id === selectedId) ?? filtered[0]

  return (
    <>
      <PageHeader seal={<SectionSeal icon="decision" size={32} />} title="Graph catalog" crumb={CRUMB}>
        <AppLink href="/graphs/editor">Graph editor</AppLink>
        <AppLink href="/graphs/compare">Compare replay</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px] text-ink-muted">
        Curated decision graph definitions compiled against CEL. Each graph pairs with one or more watch-mode TracingPolicies from the catalog and maps directly to MITRE ATT&amp;CK techniques.
      </p>
      {activeNode !== null && (
        <p className="m-0 text-caption text-ink-muted">
          {`Decision graphs evaluate on the local hub. Required TracingPolicy status below reflects node ${printable(activeNode)}.`}
        </p>
      )}

      {catalog.status === 'loading' && <StatePanel state="loading">Reading graph catalog</StatePanel>}
      {catalog.status === 'unavailable' && <StatePanel state="empty">{catalog.why.text}</StatePanel>}
      {catalog.status === 'error' && (
        <StatePanel state="error" onRetry={() => catalog.retry()}>
          {catalog.message}
        </StatePanel>
      )}

      {catalog.status === 'ready' && (
        <div className="flex flex-col gap-[16px]">
          <Panel className="flex flex-wrap items-center justify-between gap-[12px] p-[14px]">
            <span className="font-mono text-code-sm text-ink-muted">
              {`Showing ${filtered.length} of ${allGraphs.length} curated CEL decision graphs.`}
            </span>
            <label className="flex items-center">
              <span className="sr-only">Filter decision graphs</span>
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Search graph, MITRE ID (e.g. T1611) or policy"
                aria-label="Filter decision graphs"
                className="h-[34px] w-[320px] max-w-full rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
              />
            </label>
          </Panel>

          {filtered.length === 0 ? (
            <StatePanel state="empty">No decision graphs match the current filter.</StatePanel>
          ) : (
            <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[minmax(0,1fr)_460px]">
              <Panel as="section" aria-label="Decision graph ledger" className="min-w-0">
                <div className="grid grid-cols-[12px_minmax(0,1fr)_auto] items-center gap-x-[12px] bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase">
                  <div>
                    <span className="sr-only">Selected</span>
                  </div>
                  <div>Decision graph &amp; MITRE ATT&amp;CK</div>
                  <div className="text-right">Rev</div>
                </div>
                {filtered.map((graph) => {
                  const selected = active?.id === graph.id
                  return (
                    <div
                      key={graph.id}
                      className={cx(
                        'grid grid-cols-[12px_minmax(0,1fr)_auto] items-center gap-x-[12px] border-t border-border px-[16px] py-[12px] transition-colors',
                        selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                      )}
                    >
                      <Rail tone="live" strong={selected} />
                      <button
                        type="button"
                        onClick={() => setSelectedId(graph.id)}
                        aria-pressed={selected}
                        className="flex min-w-0 cursor-pointer flex-col items-start gap-[4px] border-0 bg-transparent p-0 text-left"
                      >
                        <div className="flex flex-wrap items-center gap-[8px]">
                          <h2 className="m-0 text-[14px] font-semibold leading-[19px] text-ink">{printable(graph.title)}</h2>
                          {graph.mitre_techniques.map((tech) => (
                            <span key={tech} className="border border-border bg-surface-sunken px-[6px] py-[1px] font-mono text-code-sm text-ink-muted">
                              {printable(tech)}
                            </span>
                          ))}
                        </div>
                        <span className="line-clamp-1 text-caption text-ink-muted">{printable(graph.summary)}</span>
                      </button>
                      <Tag tone="live">{`rev ${String(graph.revision)}`}</Tag>
                    </div>
                  )
                })}
              </Panel>

              {active !== undefined && (
                <Panel as="aside" ticks aria-label={`Inspecting ${printable(active.title)}`} className="flex min-w-0 flex-col gap-[14px] p-[20px] lg:sticky lg:top-[20px]">
                  <div className="flex flex-col gap-[6px]">
                    <div className="flex flex-wrap items-center gap-[8px]">
                      <h3 className="m-0 text-subtitle">{printable(active.title)}</h3>
                      <Tag tone="live">{`rev ${String(active.revision)}`}</Tag>
                    </div>
                    <span className="font-mono text-code-sm text-ink-muted">{printable(active.name)}</span>
                  </div>
                  <p className="m-0 text-[14px] leading-[21px] text-ink-muted">{printable(active.summary)}</p>

                  <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
                    <span className="text-label text-ink-muted uppercase">Required TracingPolicies</span>
                    <div className="flex flex-col gap-[6px]">
                      {active.required_policies.map((pid) => {
                        const polName = `ometsuke-${pid}`
                        const loaded = activeNames.has(polName)
                        return (
                          <div key={pid} className="flex items-center justify-between gap-[8px] border border-border bg-surface-sunken px-[10px] py-[6px]">
                            <div className="flex items-center gap-[8px]">
                              <span className="font-mono text-code-sm text-ink">{printable(polName)}</span>
                              <Tag tone={loaded ? 'success' : 'warning'}>{loaded ? 'active' : 'not loaded'}</Tag>
                            </div>
                            <AppLink
                              href={loaded ? '/policies/' + encodeURIComponent(polName) : '/policies/load?catalog=' + encodeURIComponent(pid)}
                              className="font-mono text-code-sm"
                            >
                              {loaded ? 'Inspect' : 'Load'}
                            </AppLink>
                          </div>
                        )
                      })}
                    </div>
                  </div>

                  <div className="flex flex-col gap-[8px]">
                    <div className="flex items-center justify-between gap-[8px]">
                      <span className="text-label text-ink-muted uppercase">Graph YAML</span>
                      {canCopy() && (
                        <Button variant="outline" size={28} onClick={() => copy(active.yaml)}>
                          {said === '' ? 'Copy YAML' : said}
                        </Button>
                      )}
                    </div>
                    <Panel scroll label="Decision graph YAML preview" className="max-h-[280px] overflow-y-auto bg-surface-sunken p-[12px]">
                      <pre className="m-0 font-mono text-code-sm leading-[18px] text-ink">{active.yaml}</pre>
                    </Panel>
                  </div>

                  <div className="flex flex-wrap items-center gap-[10px] border-t border-border pt-[14px]">
                    <ButtonLink variant="primary" href={'/graphs/editor?graph=' + encodeURIComponent(active.name)}>
                      Open in graph editor
                    </ButtonLink>
                    <ButtonLink variant="outline" href={'/graphs/compare?graph=' + encodeURIComponent(active.name)}>
                      Compare replay
                    </ButtonLink>
                  </div>
                </Panel>
              )}
            </div>
          )}
        </div>
      )}
    </>
  )
}
