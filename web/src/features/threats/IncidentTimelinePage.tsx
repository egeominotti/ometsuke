import { useQueryClient } from '@tanstack/react-query'
import { useMemo, useState } from 'react'

import type { components } from '@/api/generated/schema'
import { usePending } from '@/api/hooks/usePending'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { Select } from '@/components/Field'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { canCopy, useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import type { Tone } from '@/domain/sentence'
import { daySecond } from '@/domain/time'
import { policyPath } from '../policies/policyWords'

type Story = components['schemas']['IncidentStory']

const CRUMB = { label: 'Threat signals', to: '/threats' }

function sevTone(sev: Story['severity']): Tone {
  if (sev === 'critical') return 'danger'
  if (sev === 'high') return 'warning'
  return 'info'
}

function downloadJson(story: Story) {
  const blob = new Blob([JSON.stringify(story, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `ometsuke-incident-${story.scope.replace(/[^a-zA-Z0-9._-]+/g, '-')}.json`
  a.click()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}

/** Correlated MITRE ATT&CK kill-chain timeline grouped per container or host with Markdown and JSON export. */
export function IncidentTimelinePage() {
  const qc = useQueryClient()
  const activeNode = useActiveNode()
  const timeline = usePending(['incidents', 'timeline'], (c) => c.incidents.timeline())
  const fleetNodes = usePending(['fleet', 'nodes'], (c) => c.fleet.listNodes())
  const [selectedId, setSelectedId] = useState<string | undefined>(undefined)
  const [query, setQuery] = useState('')
  const [sevFilter, setSevFilter] = useState<'all' | 'critical' | 'high' | 'medium'>('all')
  const { said, copy } = useCopy()

  const enrolledNodeIds = useMemo(() => {
    const ids = new Set<string>()
    if (fleetNodes.status === 'ready') {
      for (const node of fleetNodes.data) ids.add(node.id)
    }
    return ids
  }, [fleetNodes])

  const allStories = useMemo(() => (timeline.status === 'ready' ? timeline.data.stories : []), [timeline])
  const stories = useMemo(() => {
    const needle = query.trim().toLowerCase()
    return allStories.filter((s) => {
      if (sevFilter !== 'all' && s.severity !== sevFilter) return false
      if (needle === '') return true
      return (
        s.scope.toLowerCase().includes(needle) ||
        s.node.toLowerCase().includes(needle) ||
        s.techniques.some((t) => t.toLowerCase().includes(needle)) ||
        s.tactics.some((t) => t.toLowerCase().includes(needle)) ||
        s.events.some((ev) => ev.binary.toLowerCase().includes(needle) || ev.summary.toLowerCase().includes(needle))
      )
    })
  }, [allStories, query, sevFilter])
  const active = stories.find((s) => s.id === selectedId) ?? stories[0]
  const remoteNode =
    active !== undefined &&
    active.node !== '' &&
    (enrolledNodeIds.has(active.node) || (activeNode !== null && active.node === activeNode))
      ? active.node
      : null

  return (
    <>
      <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Incident timeline" crumb={CRUMB}>
        <AppLink href="/kernel-live">Kernel live</AppLink>
        <AppLink href="/memory">Memory forensics</AppLink>
        <AppLink href="/forensics">DFIR sweep</AppLink>
        <AppLink href="/policies/load?catalog=1">Policy catalog</AppLink>
        {timeline.status === 'ready' && (
          <Button variant="outline" size={28} onClick={() => void qc.invalidateQueries({ queryKey: ['pending', 'incidents', 'timeline'] })}>
            Refresh
          </Button>
        )}
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px] text-ink-muted">
        Correlates recent kernel observations per container or host into chronological MITRE ATT&amp;CK kill chains for rapid SOC triage and incident reporting.
      </p>

      {timeline.status === 'loading' && <StatePanel state="loading">Correlating MITRE ATT&amp;CK incident timelines</StatePanel>}
      {timeline.status === 'unavailable' && <StatePanel state="empty">{timeline.why.text}</StatePanel>}
      {timeline.status === 'error' && (
        <StatePanel state="error" onRetry={() => timeline.retry()}>
          {timeline.message}
        </StatePanel>
      )}

      {timeline.status === 'ready' && allStories.length === 0 && (
        <StatePanel state="empty">
          {`Scanned ${timeline.data.scanned} ledger entries. No multi-stage security observations were correlated yet.`}
        </StatePanel>
      )}

      {timeline.status === 'ready' && allStories.length > 0 && (
        <>
          <Panel className="flex flex-wrap items-center justify-between gap-[10px] p-[12px]">
            <input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.currentTarget.value)}
              placeholder="Filter scope, node, MITRE technique or binary…"
              aria-label="Filter incident stories"
              className="h-[28px] w-[280px] max-w-full rounded-[2px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink"
            />
            <Select
              aria-label="Filter incident stories by severity"
              value={sevFilter}
              onChange={(e) => setSevFilter(e.currentTarget.value as typeof sevFilter)}
              className="h-[28px] w-auto"
            >
              <option value="all">{`All severities (${String(allStories.length)})`}</option>
              <option value="critical">Critical</option>
              <option value="high">High</option>
              <option value="medium">Medium</option>
            </Select>
          </Panel>
          {stories.length === 0 ? (
            <StatePanel state="empty">No correlated incident stories match the current filter.</StatePanel>
          ) : (
            <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[340px_minmax(0,1fr)]">
          <Panel as="section" aria-label="Correlated incident stories" className="min-w-0">
            <div className="bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase">
              {`Stories (${stories.length}) · ${timeline.data.scanned} entries scanned`}
            </div>
            {stories.map((story) => {
              const selected = active?.id === story.id
              return (
                <button
                  key={story.id}
                  type="button"
                  onClick={() => setSelectedId(story.id)}
                  aria-pressed={selected}
                  className={cx(
                    'flex w-full cursor-pointer flex-col items-start gap-[6px] border-0 border-t border-border p-[14px] text-left transition-colors',
                    selected ? 'bg-surface-raised' : 'bg-surface hover:bg-surface-sunken',
                  )}
                >
                  <div className="flex w-full flex-wrap items-center justify-between gap-[6px]">
                    <span className="font-mono text-code-sm font-semibold text-ink">{printable(story.scope)}</span>
                    <Tag tone={sevTone(story.severity)} filled={story.severity === 'critical'}>
                      {printable(story.severity)}
                    </Tag>
                  </div>
                  <div className="flex flex-wrap gap-[4px]">
                    {story.techniques.slice(0, 5).map((t) => (
                      <span key={t} className="border border-border bg-surface-sunken px-[5px] py-[1px] font-mono text-code-sm text-ink-muted">
                        {printable(t)}
                      </span>
                    ))}
                  </div>
                  <span className="text-caption text-ink-muted">
                    {`${story.tactics.length} tactic(s) · ${story.events.length} correlated event(s) · ${printable(story.node)}`}
                  </span>
                </button>
              )
            })}
          </Panel>

          {active !== undefined && (
            <Panel as="article" ticks aria-label={`Incident story ${printable(active.scope)}`} className="flex min-w-0 flex-col gap-[16px] p-[20px]">
              <div className="flex flex-wrap items-start justify-between gap-[12px] border-b border-border pb-[14px]">
                <div className="flex flex-col gap-[6px]">
                  <div className="flex flex-wrap items-center gap-[8px]">
                    <h2 className="m-0 text-subtitle">{printable(active.scope)}</h2>
                    <Tag tone={sevTone(active.severity)} filled={active.severity === 'critical'}>
                      {printable(active.severity)}
                    </Tag>
                    <Tag tone="info">{printable(active.scope_kind)}</Tag>
                  </div>
                  <span className="font-mono text-code-sm text-ink-muted">
                    {`Host ${printable(active.node)} · ${daySecond(active.first_at)} → ${daySecond(active.last_at)}`}
                  </span>
                </div>
                <div className="flex flex-wrap items-center gap-[8px]">
                  {active.scope_kind === 'container' && active.container_id && (
                    <>
                      <ButtonLink variant="outline" size={28} href={`/tree/${encodeURIComponent(active.container_id)}`}>
                        Process tree
                      </ButtonLink>
                      <ButtonLink
                        variant="outline"
                        size={28}
                        href={`/actions/execute?kind=isolate-container&container=${encodeURIComponent(active.container_id)}${remoteNode ? `&node=${encodeURIComponent(remoteNode)}` : ''}`}
                      >
                        Isolate container
                      </ButtonLink>
                    </>
                  )}
                  {active.scope_kind === 'host' && (
                    <>
                      <ButtonLink variant="outline" size={28} href="/events">
                        Ledger events
                      </ButtonLink>
                      <ButtonLink variant="outline" size={28} href="/forensics">
                        DFIR sweep
                      </ButtonLink>
                    </>
                  )}
                  {remoteNode && (
                    <ButtonLink variant="outline" size={28} href={`/nodes?node=${encodeURIComponent(remoteNode)}`}>
                      Node detail
                    </ButtonLink>
                  )}
                  {canCopy() && (
                    <Button variant="primary" size={28} onClick={() => copy(active.markdown_report)}>
                      {said === '' ? 'Copy Markdown report' : said}
                    </Button>
                  )}
                  <Button variant="outline" size={28} onClick={() => downloadJson(active)}>
                    Export JSON
                  </Button>
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-[8px]">
                <span className="text-label text-ink-muted uppercase">Kill-chain tactics</span>
                {active.tactics.map((tactic) => (
                  <Tag key={tactic} tone="live">
                    {printable(tactic)}
                  </Tag>
                ))}
              </div>

              <div className="flex flex-col">
                {active.events.map((ev, idx) => (
                  <div
                    key={`${ev.entry_id}-${idx}`}
                    className={cx('grid grid-cols-[18px_minmax(0,1fr)] gap-x-[12px] py-[10px]', idx > 0 && 'border-t border-border')}
                  >
                    <Rail tone={sevTone(active.severity)} strong={idx === active.events.length - 1} />
                    <div className="flex min-w-0 flex-col gap-[4px]">
                      <div className="flex flex-wrap items-center gap-[8px]">
                        <span className="font-mono text-code-sm text-ink-muted">{daySecond(ev.at)}</span>
                        <span className="border border-border bg-surface-sunken px-[6px] py-[1px] font-mono text-code-sm font-medium text-ink">
                          {printable(ev.technique_id)}
                        </span>
                        <Tag tone="info">{printable(ev.tactic)}</Tag>
                        <span className="text-[14px] font-semibold text-ink">{printable(ev.technique)}</span>
                      </div>
                      <p className="m-0 text-caption text-ink-muted">{printable(ev.summary)}</p>
                      <div className="flex flex-wrap items-center gap-[10px] font-mono text-code-sm text-ink-muted">
                        <span>{`bin=${printable(ev.binary)}`}</span>
                        {ev.hook !== '' && <span>{`hook=${printable(ev.hook)}`}</span>}
                        {ev.policy !== '' && (
                          <span>
                            policy=<AppLink href={policyPath(ev.policy)}>{printable(ev.policy)}</AppLink>
                          </span>
                        )}
                        {ev.target !== '' && <span>{`target=${printable(ev.target)}`}</span>}
                        <AppLink href={'/events?entry=' + encodeURIComponent(ev.entry_id)}>Inspect entry</AppLink>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </Panel>
          )}
        </div>
          )}
        </>
      )}
    </>
  )
}
