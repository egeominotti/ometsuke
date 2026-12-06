import { useQueryClient } from '@tanstack/react-query'
import { AssistLink } from '@/features/assistant/AssistLink'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router'
import type { LiveStatus } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { useContainers } from '@/api/hooks/useContainers'
import { useDensity } from '@/api/hooks/useDensity'
import { type Ledger as LedgerState, type LedgerFilters, useLedger } from '@/api/hooks/useLedger'
import { setActiveNode, useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { IncompleteMark } from '@/components/IncompleteMark'
import { PauseIcon, ResumeIcon } from '@/components/icons/generated'
import { LiveMark } from '@/components/Mark'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { NO_ENTRIES, StatePanel } from '@/components/StatePanel'
import { InlineRetry } from '@/components/TextButton'
import { windowWords } from '@/domain/density'
import { findContainer, printable, shortContainerId } from '@/domain/ids'
import { type ContainerFilter, type FilterName, Filters } from './Filters'
import { footerWords } from './footerWords'
import { Ledger } from './Ledger'
import { SelectedEntry } from './SelectedEntry'

type S = components['schemas']

const LEDGER = 'min-w-0 flex-[3_1_560px]'

/** The words of the stream's marker (Events:28). */
function liveWords(live: LiveStatus, held: boolean, waiting: number): string {
  if (held) return `held, ${String(waiting)} waiting`
  if (live.state === 'connecting') return 'connecting'
  if (live.state === 'reconnecting') return 'reconnecting'
  return `live, ${String(live.perMinute)} a minute`
}

/** "16 of 6,180 entries in the last 15 minutes." once the window is known, else "16 entries." (footerWords). */
function Footer({ ledger, container }: { ledger: LedgerState; container?: ContainerFilter }) {
  const density = useDensity()
  const client = useClient()
  const words = footerWords({
    shown: ledger.rows.length,
    window: density.status === 'ready' ? { total: density.data.total, span: windowWords(density.data, client.now()) } : undefined,
    container: container === undefined ? undefined : container.name === '' ? container.id : container.name,
  })
  return (
    <div
      aria-busy={density.status === 'loading' ? true : undefined}
      className="flex flex-wrap items-center gap-x-[16px] gap-y-[6px] border-t border-border px-[16px] py-[8px] text-caption text-ink-muted"
    >
      <span>{words}</span>
      <span className="inline-flex items-center gap-[6px]">
        <IncompleteMark label="the entry arrived with something missing" size={14} decorative />
        the entry arrived with something missing
      </span>
      {ledger.message !== undefined && (
        <>
          <span role="alert" className="text-danger">
            {ledger.message}
          </span>
          <InlineRetry onRetry={() => ledger.retry()} />
        </>
      )}
    </div>
  )
}

/** The policy names seen so far, in the order they were first seen; a filter never shrinks the list. */
function useSeenPolicies(rows: S['Entry'][]): string[] {
  const [seen, setSeen] = useState<{ list: string[]; set: Set<string> }>(() => ({ list: [], set: new Set() }))
  const added = useMemo(() => {
    let next: string[] | undefined
    let local: Set<string> | undefined
    for (const entry of rows) {
      const p = entry.policy
      if (p === '' || seen.set.has(p) || local?.has(p)) continue
      local ??= new Set()
      next ??= []
      local.add(p)
      next.push(p)
    }
    return next
  }, [rows, seen.set])
  if (added !== undefined) {
    const list = [...seen.list, ...added]
    const set = new Set(seen.set)
    for (const p of added) set.add(p)
    setSeen({ list, set })
    return list
  }
  return seen.list
}

/** The container an address filters on, by name and short ID once the API lists it, else as the address wrote it. */
function useContainerFilter(address: string | undefined): ContainerFilter | undefined {
  const containers = useContainers()
  if (address === undefined) return undefined
  const known = containers.status === 'ready' ? findContainer(containers.data, address) : undefined
  if (known === undefined) return { name: '', id: printable(address) }
  return { name: printable(known.name), id: shortContainerId(known.id) }
}

/** Events (Events:25-125): the ledger, its filters and live stream, and the selected entry. */
export function EventsPage() {
  const [params, setParams] = useSearchParams()
  const cache = useQueryClient()
  const entry = params.get('entry') ?? undefined
  const kind = params.get('kind') ?? undefined
  const policy = params.get('policy') ?? undefined
  const container = params.get('container') ?? undefined
  const activeNode = useActiveNode()
  const node = params.get('node') ?? activeNode ?? undefined
  const asked = params.get('severity')
  const severity = asked === 'medium' || asked === 'high' || asked === 'critical' ? asked : undefined
  const hasActiveFilters = Boolean(kind || policy || severity || container || node)

  const filters = useMemo<LedgerFilters>(
    // The kind goes to the API as the address wrote it; an unknown one is the API's to refuse.
    () => ({ kind: kind === undefined ? undefined : [kind as S['Kind']], minSeverity: severity, container, policy, node }),
    [kind, severity, container, policy, node],
  )
  const ledger = useLedger(filters)
  const policies = useSeenPolicies(ledger.rows)
  const shownContainer = useContainerFilter(container)

  const write = useCallback(
    (name: FilterName | 'entry', value: string | undefined) => {
      if (name === 'node' && value === undefined && activeNode !== null) {
        setActiveNode(null)
        void cache.invalidateQueries()
      }
      setParams(
        (current) => {
          const next = new URLSearchParams(current)
          if (value === undefined) next.delete(name)
          else next.set(name, value)
          return next
        },
        { replace: name === 'entry' },
      )
    },
    [activeNode, cache, setParams],
  )
  const clearAllFilters = useCallback(() => {
    if (activeNode !== null) {
      setActiveNode(null)
      void cache.invalidateQueries()
    }
    setParams((current) => {
      const next = new URLSearchParams(current)
      for (const key of ['kind', 'policy', 'severity', 'container', 'node']) next.delete(key)
      return next
    })
  }, [activeNode, cache, setParams])
  const select = useCallback((id: string) => write('entry', id), [write])

  // Whenever the address names no entry (the first visit, the sidebar's link, going back to a bare
  // address), the newest row is chosen. Once chosen it stays, while newer rows arrive above it.
  const newest = ledger.rows[0]?.id
  useEffect(() => {
    if (entry === undefined && newest !== undefined) select(newest)
  }, [entry, newest, select])

  return (
    <>
      <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Events">
        <AssistLink section="events" entry={entry} />
        <LiveMark mono tone={!ledger.held && ledger.live.state === 'reconnecting' ? 'warning' : 'live'}>
          {liveWords(ledger.live, ledger.held, ledger.waiting)}
        </LiveMark>
        <Button
          variant="outline"
          icon={ledger.held ? <ResumeIcon size={16} /> : <PauseIcon size={16} />}
          onClick={() => (ledger.held ? ledger.resume() : ledger.hold())}
        >
          {ledger.held ? 'Resume live updates' : 'Pause live updates'}
        </Button>
      </PageHeader>
      <Filters kind={kind} policy={policy} severity={severity} container={shownContainer} node={node} policies={policies} onChange={write} />
      <div className="flex flex-wrap items-start gap-[16px]">
        {ledger.status === 'ready' && ledger.rows.length > 0 ? (
          <Panel as="section" aria-label="Ledger" className={LEDGER}>
            <Ledger
              entries={ledger.rows}
              selected={entry}
              onSelect={select}
              hasOlder={ledger.hasOlder}
              // A stable callback, so the ledger's end-reached effect runs when the ledger changes, not on
              // every render. useLedger's methods are closures that do not use `this`.
              // eslint-disable-next-line @typescript-eslint/unbound-method
              loadOlder={ledger.loadOlder}
              footer={<Footer ledger={ledger} container={shownContainer} />}
            />
          </Panel>
        ) : (
          <section aria-label="Ledger" className={LEDGER}>
            {ledger.status === 'loading' && <StatePanel state="loading" />}
            {ledger.status === 'error' && (
              <StatePanel state="error" onRetry={() => ledger.retry()}>
                {ledger.message}
              </StatePanel>
            )}
            {ledger.status === 'ready' &&
              (hasActiveFilters ? (
                <StatePanel state="empty">
                  <span className="flex flex-col items-start gap-[10px]">
                    <span>No entries match the active filters.</span>
                    <Button variant="outline" size={28} onClick={clearAllFilters}>
                      Clear filters
                    </Button>
                  </span>
                </StatePanel>
              ) : (
                <StatePanel state="empty">{NO_ENTRIES}</StatePanel>
              ))}
          </section>
        )}
        <SelectedEntry id={ledger.status === 'ready' && ledger.rows.length === 0 ? undefined : entry} ledger={ledger} />
      </div>
    </>
  )
}
