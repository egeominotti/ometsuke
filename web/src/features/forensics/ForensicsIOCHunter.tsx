import { useState } from 'react'
import type { components } from '@/api/generated/schema'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

type IOCScanResult = components['schemas']['ForensicsIOCScanResult']

export interface IOCQueryInput {
  ips: string
  ports: string
  hashes: string
  patterns: string
  builtin: boolean
}

export interface ForensicsIOCHunterProps {
  initial: IOCQueryInput
  result: IOCScanResult | undefined
  error?: string
  isFetching: boolean
  onRunHunt: (q: IOCQueryInput) => void
}

function sevTone(sev: string): { tone: 'danger' | 'warning' | 'live' | 'info'; filled: boolean } {
  if (sev === 'critical') return { tone: 'danger', filled: true }
  if (sev === 'high') return { tone: 'danger', filled: false }
  if (sev === 'medium') return { tone: 'warning', filled: false }
  return { tone: 'live', filled: false }
}

/** Multi-pillar IOC threat-hunting workbench sweeping ledger, memory, network and persistence. */
export function ForensicsIOCHunter({ initial, result, error, isFetching, onRunHunt }: ForensicsIOCHunterProps) {
  const [ips, setIps] = useState(initial.ips)
  const [ports, setPorts] = useState(initial.ports)
  const [hashes, setHashes] = useState(initial.hashes)
  const [patterns, setPatterns] = useState(initial.patterns)
  const [builtin, setBuiltin] = useState(initial.builtin)

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    onRunHunt({ ips, ports, hashes, patterns, builtin })
  }

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel as="section" aria-label="Custom IOC threat hunt parameters" className="p-[16px]">
        <form onSubmit={submit} className="flex flex-col gap-[12px]">
          <div className="flex flex-wrap items-center justify-between gap-[8px]">
            <span className="text-label text-ink-muted uppercase">Multi-pillar IOC &amp; threat-intel hunter</span>
            <span className="font-mono text-code-sm text-ink-muted">
              Sweeps live ledger, running process SHA-256 &amp; memory, network flows and persistence
            </span>
          </div>
          <div className="grid grid-cols-1 gap-[10px] md:grid-cols-2 lg:grid-cols-4">
            <label className="flex flex-col gap-[4px]">
              <span className="text-label text-ink-muted uppercase">IPs (comma-separated)</span>
              <input
                type="text"
                value={ips}
                onChange={(e) => setIps(e.target.value)}
                placeholder="169.254.169.254, 198.51.100.77"
                className="h-[32px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
              />
            </label>
            <label className="flex flex-col gap-[4px]">
              <span className="text-label text-ink-muted uppercase">Ports</span>
              <input
                type="text"
                value={ports}
                onChange={(e) => setPorts(e.target.value)}
                placeholder="4444, 3333, 9050"
                className="h-[32px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
              />
            </label>
            <label className="flex flex-col gap-[4px]">
              <span className="text-label text-ink-muted uppercase">Executable SHA-256 prefixes</span>
              <input
                type="text"
                value={hashes}
                onChange={(e) => setHashes(e.target.value)}
                placeholder="min 12 hex chars"
                className="h-[32px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
              />
            </label>
            <label className="flex flex-col gap-[4px]">
              <span className="text-label text-ink-muted uppercase">Path / command patterns</span>
              <input
                type="text"
                value={patterns}
                onChange={(e) => setPatterns(e.target.value)}
                placeholder="/tmp/, memfd, curl, xmrig"
                className="h-[32px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
              />
            </label>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-[10px]">
            <label className="flex cursor-pointer items-center gap-[8px] text-caption text-ink">
              <input type="checkbox" checked={builtin} onChange={(e) => setBuiltin(e.target.checked)} />
              <span>Include built-in threat-intel rules (IMDS, Stratum/C2, Tor, memfd, ld.so.preload, /etc/shadow, docker.sock, /tmp)</span>
            </label>
            <Button variant="primary" size={28} type="submit" disabled={isFetching}>
              {isFetching ? 'Hunting…' : 'Run IOC hunt'}
            </Button>
          </div>
        </form>
      </Panel>

      {error && (
        <Panel className="border-danger p-[14px]">
          <p role="alert" className="m-0 text-caption text-danger">
            {error}
          </p>
        </Panel>
      )}
      {result !== undefined && (
        <Panel as="section" scroll label="IOC hunt matches">
          <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface-sunken px-[14px] py-[8px] font-mono text-code-sm text-ink-muted">
            <span>
              {`Evaluated ${String(result.rules_evaluated)} rule(s) across ${String(result.ledger_scanned)} ledger, ${String(result.processes_scanned)} proc, ${String(result.flows_scanned)} flow, ${String(result.persistence_scanned)} disk records · ${daySecond(result.scanned_at)}`}
            </span>
            <Tag tone={result.total_matches > 0 ? 'danger' : 'success'} filled={result.critical_matches > 0}>
              {`${String(result.total_matches)} match(es)`}
            </Tag>
          </div>
          <div role="table" aria-label="IOC hunt matches" className="min-w-[780px]">
            <div
              role="row"
              className="grid grid-cols-[90px_96px_110px_220px_minmax(0,1fr)] gap-x-[10px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
            >
              <div role="columnheader">Severity</div>
              <div role="columnheader">Pillar</div>
              <div role="columnheader">MITRE</div>
              <div role="columnheader">Subject</div>
              <div role="columnheader">Rule &amp; matched evidence</div>
            </div>
            {result.matches.length === 0 ? (
              <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">
                No IOC hits across ledger, live memory, network flows or persistence artifacts.
              </p>
            ) : (
              result.matches.map((m, idx) => {
                const st = sevTone(m.severity)
                return (
                  <div
                    key={`${m.rule_id}-${m.source}-${m.subject}-${String(idx)}`}
                    role="row"
                    className="grid grid-cols-[90px_96px_110px_220px_minmax(0,1fr)] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] font-mono text-code-sm"
                  >
                    <div role="cell">
                      <Tag tone={st.tone} filled={st.filled}>
                        {printable(m.severity)}
                      </Tag>
                    </div>
                    <div role="cell">
                      <Tag tone="live">{printable(m.source)}</Tag>
                    </div>
                    <div role="cell">
                      <Tag tone="info">{printable(m.mitre)}</Tag>
                    </div>
                    <div role="cell" className="truncate font-semibold text-ink">
                      {printable(m.subject)}
                    </div>
                    <div role="cell" className="flex min-w-0 flex-col">
                      <span className="truncate font-semibold text-ink">{`${printable(m.rule_id)} · ${printable(m.title)}`}</span>
                      <span className="truncate text-caption text-ink-muted">{`${printable(m.indicator)} → ${printable(m.evidence)}`}</span>
                    </div>
                  </div>
                )
              })
            )}
          </div>
        </Panel>
      )}
    </div>
  )
}
