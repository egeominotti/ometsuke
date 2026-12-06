import { useNavigate } from 'react-router'
import type { LiveStatus } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { containerKeysFor } from '@/api/hooks/useContainerFreshness'
import { liveDensityKey } from '@/api/hooks/useDensity'
import { useContainers } from '@/api/hooks/useContainers'
import { type LedgerFilters, useLedger } from '@/api/hooks/useLedger'
import { useStaleOn } from '@/api/hooks/useStaleOn'
import { LiveMark, Mark } from '@/components/Mark'
import { Panel } from '@/components/Panel'
import { NO_ENTRIES, StatePanel } from '@/components/StatePanel'
import { SeverityTag } from '@/components/Tag'
import { InlineRetry } from '@/components/TextButton'
import { commandLine, printable, shortContainerId } from '@/domain/ids'
import { severityLook } from '@/domain/severity'
import { clock } from '@/domain/time'
import { SectionHead } from './SectionHead'

type S = components['schemas']

const ALL: LedgerFilters = {}
const LATEST = 6

// Every class is written whole so Tailwind finds it (Main:137-144).
const GRID = 'grid grid-cols-[116px_16px_92px_minmax(0,1fr)_64px_130px_180px] gap-x-[12px] gap-y-0'
const SMALL_MONO = 'font-mono text-code-sm'
const TRUNCATE = 'overflow-hidden text-ellipsis whitespace-nowrap'

/** The marker's words, as the Events header has them, in the overview's sentence case (Main:131). */
function liveWords(live: LiveStatus): string {
  if (live.state === 'connecting') return 'Connecting'
  if (live.state === 'reconnecting') return 'Reconnecting'
  return 'Live'
}

/** The container column: its name, else the short ID; "host" outside any container (reference section 4). */
function containerWords(id: string, containers: S['Container'][]): string {
  if (id === '') return 'host'
  const name = containers.find((c) => c.id === id)?.name ?? ''
  return printable(name === '' ? shortContainerId(id) : name)
}

function Row({ entry, containers, onOpen }: { entry: S['Entry']; containers: S['Container'][]; onOpen: (id: string) => void }) {
  return (
    <div
      role="row"
      tabIndex={0}
      onClick={() => onOpen(entry.id)}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          onOpen(entry.id)
        }
      }}
      className={`${GRID} min-h-[32px] cursor-pointer items-center px-[16px] hover:bg-surface-sunken`}
    >
      <div role="cell" className={`${SMALL_MONO} text-ink-muted`}>
        {printable(clock(entry.at))}
      </div>
      <div
        role="cell"
        aria-hidden="true"
        className="flex items-center justify-center self-stretch [background:linear-gradient(var(--border),var(--border))_center/1px_100%_no-repeat]"
      >
        <Mark tone={severityLook(entry.severity).tone} shape="square" size={7} />
      </div>
      <div role="cell">
        <SeverityTag severity={entry.severity} />
      </div>
      <div role="cell" className={`font-mono text-code ${TRUNCATE}`}>
        {printable(commandLine(entry.process))}
      </div>
      <div role="cell" className={SMALL_MONO}>
        {String(entry.process.pid)}
      </div>
      <div role="cell" className={TRUNCATE}>
        {containerWords(entry.process.container_id, containers)}
      </div>
      <div role="cell" className={`${SMALL_MONO} text-ink-muted ${TRUNCATE}`}>
        {printable(entry.policy)}
      </div>
    </div>
  )
}

/** Latest entries (Main:128-149): the six newest rows of the ledger, live, with a link to all of them. */
export function LatestEntries({ realtime = false, windowSeconds }: { realtime?: boolean; windowSeconds?: number }) {
  const navigate = useNavigate()
  const containers = useContainers()
  const listed = containers.status === 'ready' ? containers.data : undefined
  // A live entry of a container not listed yet reads the containers again, so its name comes.
  const learn = useStaleOn((entry) => {
    const keys = containerKeysFor(entry, listed)
    if (realtime) keys.push(liveDensityKey(windowSeconds))
    return keys
  })
  const ledger = useLedger(ALL, { limit: LATEST, onEntry: learn })
  // Without names the column falls back to the short ID; it waits for them, not for ever.
  const named = listed ?? []
  const busy = ledger.status === 'loading' || containers.status === 'loading'
  return (
    <section aria-label="Latest from policies" aria-busy={busy ? true : undefined} className="flex min-w-0 flex-col gap-[12px]">
      <SectionHead title="Latest entries" to="/events" link="Open the ledger">
        <LiveMark tone={ledger.live.state === 'reconnecting' ? 'warning' : 'live'}>{liveWords(ledger.live)}</LiveMark>
      </SectionHead>
      {ledger.status === 'loading' && <StatePanel state="loading" />}
      {ledger.status === 'error' && (
        <StatePanel state="error" onRetry={() => ledger.retry()}>
          {ledger.message}
        </StatePanel>
      )}
      {ledger.status === 'ready' && ledger.rows.length === 0 && <StatePanel state="empty">{NO_ENTRIES}</StatePanel>}
      {ledger.status === 'ready' && ledger.rows.length > 0 && (
        <Panel scroll label="Table of the latest entries">
          <div role="table" aria-label="Latest entries" className="min-w-[820px] tabular-nums">
            {ledger.rows.map((entry) => (
              <Row key={entry.id} entry={entry} containers={named} onOpen={(id) => void navigate(`/events?entry=${encodeURIComponent(id)}`)} />
            ))}
          </div>
          {ledger.message !== undefined && (
            <div role="alert" className="flex flex-wrap items-center gap-[10px] border-t border-border px-[16px] py-[8px] text-caption text-danger">
              <span>{ledger.message}</span>
              <InlineRetry onRetry={() => ledger.retry()} />
            </div>
          )}
        </Panel>
      )}
    </section>
  )
}
