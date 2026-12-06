import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useSearchParams } from 'react-router'

import { enterpriseApi } from '@/api/enterprise'
import { useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonDownload } from '@/components/Button'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { ForensicsBaselinePanel } from './ForensicsBaselinePanel'
import { ForensicsIOCHunter, type IOCQueryInput } from './ForensicsIOCHunter'
import { ForensicsRadarSVG } from './ForensicsRadarSVG'
import { downloadHostForensics, KernelTaintPanel, PersistenceTable, SUIDTable } from './ForensicsTables'
import { ForensicsWatchlistPanel } from './ForensicsWatchlistPanel'
import { downloadSarifReport, downloadStixBundle } from './forensicsExport'

type ForensicsTab = 'overview' | 'ioc' | 'baseline' | 'watchlist' | 'persistence' | 'suid' | 'taint'

function parseTab(raw: string | null): ForensicsTab {
  if (raw === 'ioc' || raw === 'baseline' || raw === 'watchlist' || raw === 'persistence' || raw === 'suid' || raw === 'taint') return raw
  return 'overview'
}

export function ForensicsPage() {
  const client = useClient()
  const activeNode = useActiveNode()
  const [params, setParams] = useSearchParams()
  const tab = parseTab(params.get('tab'))
  const [query, setQuery] = useState('')
  const [iocParams, setIocParams] = useState<IOCQueryInput>({ ips: '', ports: '', hashes: '', patterns: '', builtin: true })
  const [iocRunSeq, setIocRunSeq] = useState(0)

  const setTab = (next: ForensicsTab) => {
    setParams(
      (current) => {
        const copy = new URLSearchParams(current)
        if (next === 'overview') copy.delete('tab')
        else copy.set('tab', next)
        return copy
      },
      { replace: true },
    )
  }

  const sweepQuery = useQuery({
    queryKey: ['forensics', 'sweep', activeNode ?? 'local'],
    queryFn: () => client.forensics.sweep(),
  })

  const iocQuery = useQuery({
    queryKey: ['forensics', 'ioc', activeNode ?? 'local', iocParams, iocRunSeq],
    queryFn: () =>
      client.forensics.iocScan({
        ...(iocParams.ips.trim() !== '' && { ips: iocParams.ips.trim() }),
        ...(iocParams.ports.trim() !== '' && { ports: iocParams.ports.trim() }),
        ...(iocParams.hashes.trim() !== '' && { hashes: iocParams.hashes.trim() }),
        ...(iocParams.patterns.trim() !== '' && { patterns: iocParams.patterns.trim() }),
        builtin: iocParams.builtin,
      }),
  })

  const sweep = sweepQuery.data
  const needle = query.trim().toLowerCase()
  const suspPersist = (sweep?.persistence ?? []).filter((p) => p.suspicious).length
  const suspSUID = (sweep?.suid_binaries ?? []).filter((s) => s.suspicious).length

  return (
    <>
      <PageHeader seal={<SectionSeal icon="record" size={32} />} title="DFIR sweep" crumb={{ label: 'Record', to: '/audit' }}>
        <AppLink href="/memory">Memory forensics</AppLink>
        <AppLink href="/kernel-live">Kernel live</AppLink>
        <AppLink href="/protection/egress/live">Firewall live</AppLink>
        <AppLink href="/threats/timeline">Incident timeline</AppLink>
      </PageHeader>

      {sweepQuery.isLoading && <StatePanel state="loading">Running read-only Linux DFIR sweep across kernel, persistence and SUID surfaces</StatePanel>}
      {sweepQuery.isError && (
        <StatePanel state="error" onRetry={() => void sweepQuery.refetch()}>
          {sweepQuery.error instanceof Error ? sweepQuery.error.message : 'Could not run host DFIR sweep.'}
        </StatePanel>
      )}

      {sweep !== undefined && (
        <>
          <Panel className="flex flex-wrap items-center justify-between gap-[12px] px-[18px] py-[14px]">
            <div className="flex min-w-[260px] flex-1 flex-col gap-[4px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone={sweep.risk_score > 0 ? 'danger' : 'success'} filled={sweep.critical_findings > 0}>
                  {sweep.risk_score > 0 ? `risk ${String(sweep.risk_score)}/100` : 'host clean'}
                </Tag>
                <span className="font-mono text-code-sm font-semibold text-ink">
                  {`${printable(sweep.hostname || 'host')} · Linux ${printable(sweep.kernel_release || 'replay')}`}
                </span>
                {sweep.critical_findings > 0 && (
                  <Tag tone="danger" filled>
                    {`${String(sweep.critical_findings)} critical`}
                  </Tag>
                )}
                {sweep.high_findings > 0 && <Tag tone="danger">{`${String(sweep.high_findings)} high`}</Tag>}
                {!sweep.live && <Tag tone="warning">replay / non-linux host</Tag>}
              </div>
              <p className="m-0 text-caption text-ink-muted">
                {`${String(sweep.persistence.length)} persistence artifact(s) (${String(suspPersist)} flagged), ${String(sweep.suid_binaries.length)} SUID/SGID binaries (${String(suspSUID)} flagged), ${String(sweep.loaded_modules_count)} loaded modules, ${String(sweep.active_policies_count)} active Tetragon policies · captured ${daySecond(sweep.captured_at)}.`}
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-[8px]">
              <Button variant="outline" size={28} onClick={() => downloadHostForensics(sweep, 'json')}>
                JSON
              </Button>
              <Button variant="outline" size={28} onClick={() => downloadHostForensics(sweep, 'md')}>
                IR (.md)
              </Button>
              <Button variant="outline" size={28} onClick={() => downloadStixBundle(sweep, iocQuery.data)}>
                STIX 2.1
              </Button>
              <Button variant="outline" size={28} onClick={() => downloadSarifReport(sweep, iocQuery.data)}>
                SARIF
              </Button>
              <ButtonDownload variant="outline" size={28} href={enterpriseApi.bundleUrl({ node: activeNode })}>
                Bundle (.tar.gz)
              </ButtonDownload>
              <Button variant="primary" size={28} onClick={() => { void sweepQuery.refetch(); void iocQuery.refetch() }}>
                Run sweep now
              </Button>
            </div>
          </Panel>

          <ForensicsRadarSVG sweep={sweep} onSelectPillar={(p) => setTab(p)} />

          <Panel className="flex flex-wrap items-center justify-between gap-[12px] p-[14px]">
            <div role="group" aria-label="DFIR sweep views" className="flex flex-wrap gap-[6px]">
              {(
                [
                  ['overview', `Full sweep (${String(sweep.total_findings)} findings)`],
                  ['ioc', `IOC hunter (${String(iocQuery.data?.total_matches ?? 0)})`],
                  ['baseline', 'Baseline diff & chain'],
                  ['watchlist', 'Watchlist, FIM & DNS'],
                  ['persistence', `Persistence (${String(sweep.persistence.length)})`],
                  ['suid', `SUID / Priv-Esc (${String(sweep.suid_binaries.length)})`],
                  ['taint', `Kernel taint & rootkit`],
                ] as [ForensicsTab, string][]
              ).map(([id, label]) => (
                <button
                  key={id}
                  type="button"
                  aria-pressed={tab === id}
                  onClick={() => setTab(id)}
                  className={cx(
                    'inline-flex h-[30px] cursor-pointer items-center rounded-[3px] border px-[10px] text-[13px] transition-colors',
                    tab === id
                      ? 'border-live bg-surface-raised font-semibold text-ink'
                      : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                  )}
                >
                  {label}
                </button>
              ))}
            </div>

            {(tab === 'overview' || tab === 'persistence' || tab === 'suid') && (
              <label className="flex items-center">
                <span className="sr-only">Filter DFIR persistence and SUID artifacts</span>
                <input
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Filter path, cron, systemd, SUID or MITRE"
                  aria-label="Filter DFIR persistence and SUID artifacts"
                  className="h-[32px] w-[270px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
                />
              </label>
            )}
          </Panel>

          {tab === 'taint' && <KernelTaintPanel sweep={sweep} />}
          {tab === 'ioc' && (
            <ForensicsIOCHunter
              initial={iocParams}
              result={iocQuery.data}
              error={iocQuery.isError ? (iocQuery.error instanceof Error ? iocQuery.error.message : 'IOC hunt failed.') : undefined}
              isFetching={iocQuery.isFetching}
              onRunHunt={(next) => {
                setIocParams(next)
                setIocRunSeq((n) => n + 1)
              }}
            />
          )}
          {tab === 'baseline' && <ForensicsBaselinePanel />}
          {tab === 'watchlist' && <ForensicsWatchlistPanel />}
          {tab === 'persistence' && <PersistenceTable items={sweep.persistence} needle={needle} />}
          {tab === 'suid' && <SUIDTable items={sweep.suid_binaries} needle={needle} />}
          {tab === 'overview' && (
            <div className="flex flex-col gap-[16px]">
              <KernelTaintPanel sweep={sweep} />
              <PersistenceTable items={sweep.persistence} needle={needle} />
              <SUIDTable items={sweep.suid_binaries} needle={needle} />
            </div>
          )}
        </>
      )}
    </>
  )
}
