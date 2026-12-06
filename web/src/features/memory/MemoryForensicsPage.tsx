import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useNavigate, useParams } from 'react-router'

import { ProblemError } from '@/api/client'
import { useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { MemoryAddressSpaceSVG } from './MemoryAddressSpaceSVG'
import { downloadProcessForensics, MemoryNamespacesPanel, MemoryOpenFDsTable } from './MemoryArtifactsTables'
import { formatMemKB, severityTone } from './memoryModel'
import { MemoryProcessList } from './MemoryProcessList'
import { MemoryRegionInspector } from './MemoryRegionInspector'
import { MemoryEventsTable, MemoryRegionsTable } from './MemoryRegionsTable'

type RegionTab = 'all' | 'anomalies' | 'exec' | 'fds' | 'ns' | 'events'

/**
 * Per-process Linux Memory Forensics & Virtual Address Space (VMA) Analyzer.
 * Inspects /proc/<pid>/{maps,smaps_rollup,status} metadata alongside Tetragon memory hooks
 * without ever reading raw process memory contents (/proc/<pid>/mem).
 */
export function MemoryForensicsPage() {
  const client = useClient()
  const activeNode = useActiveNode()
  const navigate = useNavigate()
  const params = useParams()
  const routePid = params.pid ? Number.parseInt(params.pid, 10) : undefined

  const [paused, setPaused] = useState(false)
  const [procQuery, setProcQuery] = useState('')
  const [onlyFlagged, setOnlyFlagged] = useState(false)
  const [regionTab, setRegionTab] = useState<RegionTab>('all')
  const [regionQuery, setRegionQuery] = useState('')
  const [selectedStart, setSelectedStart] = useState<string | undefined>(undefined)

  const overviewQuery = useQuery({
    queryKey: ['memory', 'overview', activeNode ?? 'local'],
    queryFn: () => client.memory.overview(),
    refetchInterval: paused ? false : 3000,
  })

  const overview = overviewQuery.data
  const activePid =
    routePid !== undefined && Number.isFinite(routePid) && routePid > 0
      ? routePid
      : overview?.processes[0]?.pid

  const processQuery = useQuery({
    enabled: activePid !== undefined,
    queryKey: ['memory', 'process', activeNode ?? 'local', activePid],
    queryFn: () => client.memory.process(activePid!),
    retry: (count, err) => !(err instanceof ProblemError && err.problem.status === 404) && count < 1,
    refetchInterval: (q) => (paused || (q.state.error instanceof ProblemError && q.state.error.problem.status === 404) ? false : 3000),
  })

  const report = processQuery.data
  const rNeedle = regionQuery.trim().toLowerCase()
  const filteredRegions = (report?.regions ?? []).filter((r) => {
    if (regionTab === 'anomalies' && r.flags.length === 0) return false
    if (regionTab === 'exec' && !r.executable) return false
    if (rNeedle === '') return true
    return (
      r.start.toLowerCase().includes(rNeedle) ||
      r.perms.toLowerCase().includes(rNeedle) ||
      r.pathname.toLowerCase().includes(rNeedle) ||
      r.kind.toLowerCase().includes(rNeedle) ||
      r.flags.some((fl) => fl.toLowerCase().includes(rNeedle))
    )
  })
  const selectedRegion = (report?.regions ?? []).find((r) => r.start === selectedStart) ?? filteredRegions[0]
  const anomalyRegionCount = (report?.regions ?? []).filter((r) => r.flags.length > 0).length
  const execRegionCount = (report?.regions ?? []).filter((r) => r.executable).length

  const selectPid = (pid: number) => {
    setSelectedStart(undefined)
    void navigate(`/memory/${String(pid)}`)
  }

  return (
    <>
      <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Memory forensics" crumb={{ label: 'Watch', to: '/' }}>
        <AppLink href="/forensics">DFIR sweep</AppLink>
        <AppLink href="/kernel-live">Kernel live</AppLink>
        <AppLink href="/protection/egress/live">Firewall live</AppLink>
        <AppLink href="/policies/hardening">Kernel hardening</AppLink>
      </PageHeader>

      {overviewQuery.isLoading && <StatePanel state="loading">Scanning Ring 3 process memory maps and VMA anomalies</StatePanel>}
      {overviewQuery.isError && (
        <StatePanel state="error" onRetry={() => void overviewQuery.refetch()}>
          {overviewQuery.error instanceof Error ? overviewQuery.error.message : 'Could not scan host process memory.'}
        </StatePanel>
      )}

      {overview !== undefined && (
        <>
          <Panel className="flex flex-wrap items-center justify-between gap-[12px] px-[18px] py-[14px]">
            <div className="flex min-w-[260px] flex-1 flex-col gap-[4px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone={paused ? 'warning' : 'live'} filled={!paused}>
                  {paused ? 'paused' : 'live · 3s'}
                </Tag>
                <span className="font-mono text-code-sm font-semibold text-ink">
                  {`${printable(overview.hostname || 'host')} · VMA & fileless memory analyzer`}
                </span>
                {overview.total_memfd_exec > 0 && <Tag tone="danger" filled>{`${String(overview.total_memfd_exec)} memfd exec`}</Tag>}
                {overview.total_rwx_regions > 0 && <Tag tone="danger">{`${String(overview.total_rwx_regions)} RWX page(s)`}</Tag>}
                {overview.total_anon_exec > 0 && <Tag tone="warning">{`${String(overview.total_anon_exec)} anon-exec`}</Tag>}
                {overview.total_deleted_exec > 0 && <Tag tone="warning">{`${String(overview.total_deleted_exec)} deleted-exec`}</Tag>}
                {!overview.live && <Tag tone="warning">ledger synthesis</Tag>}
              </div>
              <p className="m-0 text-caption text-ink-muted">
                {`${String(overview.scanned_processes)} Ring 3 process(es) (${String(overview.maps_access_count)} with full VMA maps), ${formatMemKB(overview.total_rss_kb)} aggregate RSS, ${String(overview.flagged_processes)} flagged · updated ${daySecond(overview.captured_at)}.`}
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-[8px]">
              {report !== undefined && (
                <>
                  <Button variant="outline" size={28} onClick={() => downloadProcessForensics(report, 'json')}>
                    Export JSON
                  </Button>
                  <Button variant="outline" size={28} onClick={() => downloadProcessForensics(report, 'md')}>
                    Export IR (.md)
                  </Button>
                </>
              )}
              <Button variant="outline" size={28} onClick={() => { void overviewQuery.refetch(); void processQuery.refetch() }}>
                Rescan now
              </Button>
              <Button variant={paused ? 'primary' : 'outline'} size={28} onClick={() => setPaused((v) => !v)}>
                {paused ? 'Resume live' : 'Pause scan'}
              </Button>
            </div>
          </Panel>

          {overview.live && overview.maps_access_count < overview.scanned_processes && (
            <Panel className="border-l-2 border-l-warning bg-surface-sunken px-[16px] py-[10px] text-caption text-ink-muted">
              {`Read-only VMA maps were accessible for ${String(overview.maps_access_count)} of ${String(overview.scanned_processes)} processes. Grant AmbientCapabilities=CAP_SYS_PTRACE to ometsuke.service to inspect cross-UID /proc/<pid>/maps safely without running as root.`}
            </Panel>
          )}

          <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[310px_minmax(0,1fr)]">
            <MemoryProcessList
              processes={overview.processes}
              selectedPid={activePid}
              onSelectPid={selectPid}
              query={procQuery}
              onQueryChange={setProcQuery}
              onlyFlagged={onlyFlagged}
              onToggleFlagged={() => setOnlyFlagged((v) => !v)}
            />

            <div className="flex min-w-0 flex-col gap-[16px]">
              {processQuery.isLoading && <StatePanel state="loading">Reading process VMA address space</StatePanel>}
              {processQuery.isError && (
                <div className="flex flex-col items-start gap-[10px]">
                  <StatePanel state="error" onRetry={() => void processQuery.refetch()}>
                    {processQuery.error instanceof Error ? processQuery.error.message : 'Process exited or could not be read.'}
                  </StatePanel>
                  {routePid !== undefined && (
                    <Button variant="outline" size={28} onClick={() => void navigate('/memory')}>
                      Return to live process list
                    </Button>
                  )}
                </div>
              )}

              {report !== undefined && (
                <>
                  <MemoryAddressSpaceSVG
                    report={report}
                    selectedStart={selectedRegion?.start}
                    onSelectRegion={(start) => {
                      setRegionTab('all')
                      setSelectedStart(start)
                    }}
                  />

                  {report.findings.length > 0 && (
                    <Panel as="section" aria-label="Memory forensics findings" className="flex flex-col gap-[8px] p-[14px]">
                      <div className="flex items-center justify-between gap-[8px]">
                        <span className="text-label text-danger uppercase">
                          {`Detected memory anomalies (${String(report.findings.length)}) · Risk score ${String(report.anomaly_score)}/100`}
                        </span>
                        <span className="font-mono text-code-sm text-ink-muted">MITRE ATT&amp;CK mapped</span>
                      </div>
                      <div className="grid grid-cols-1 gap-[8px] md:grid-cols-2">
                        {report.findings.map((f, idx) => {
                          const st = severityTone(f.severity)
                          return (
                            <button
                              key={`${f.code}-${f.region_start}-${String(idx)}`}
                              type="button"
                              onClick={() => {
                                if (f.region_start !== '') {
                                  setRegionTab('all')
                                  setSelectedStart(f.region_start)
                                }
                              }}
                              className="flex cursor-pointer flex-col items-start gap-[4px] border border-border bg-surface-sunken p-[10px] text-left transition-colors hover:border-border-strong"
                            >
                              <div className="flex flex-wrap items-center gap-[6px]">
                                <Tag tone={st.tone} filled={st.filled}>
                                  {printable(f.severity)}
                                </Tag>
                                <Tag tone="live">{printable(f.mitre)}</Tag>
                                <span className="font-mono text-code-sm font-semibold text-ink">{printable(f.title)}</span>
                              </div>
                              <span className="text-caption text-ink-muted">{printable(f.detail)}</span>
                            </button>
                          )
                        })}
                      </div>
                    </Panel>
                  )}

                  <Panel className="flex flex-wrap items-center justify-between gap-[10px] p-[12px]">
                    <div role="group" aria-label="VMA filter tabs" className="flex flex-wrap gap-[6px]">
                      {(
                        [
                          ['all', `All VMAs (${String(report.regions.length)})`],
                          ['anomalies', `Anomalies / RWX (${String(anomalyRegionCount)})`],
                          ['exec', `Executable (${String(execRegionCount)})`],
                          ['fds', `Open FDs (${String(report.open_fds.length)})`],
                          ['ns', `Namespaces (${String(report.namespaces.length)})`],
                          ['events', `eBPF hooks (${String(report.memory_events.length)})`],
                        ] as [RegionTab, string][]
                      ).map(([id, label]) => (
                        <button
                          key={id}
                          type="button"
                          aria-pressed={regionTab === id}
                          onClick={() => setRegionTab(id)}
                          className={cx(
                            'inline-flex h-[30px] cursor-pointer items-center rounded-[3px] border px-[10px] text-[13px] transition-colors',
                            regionTab === id
                              ? 'border-live bg-surface-raised font-semibold text-ink'
                              : 'border-border bg-surface text-ink-muted hover:border-border-strong hover:text-ink',
                          )}
                        >
                          {label}
                        </button>
                      ))}
                    </div>
                    {(regionTab === 'all' || regionTab === 'anomalies' || regionTab === 'exec') && (
                      <label className="flex items-center">
                        <span className="sr-only">Filter virtual memory regions</span>
                        <input
                          type="search"
                          value={regionQuery}
                          onChange={(e) => setRegionQuery(e.target.value)}
                          placeholder="Filter 0xaddr, rwxp, .so or memfd"
                          aria-label="Filter virtual memory regions"
                          className="h-[30px] w-[230px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
                        />
                      </label>
                    )}
                  </Panel>

                  {regionTab === 'events' ? (
                    <MemoryEventsTable events={report.memory_events} />
                  ) : regionTab === 'fds' ? (
                    <MemoryOpenFDsTable report={report} />
                  ) : regionTab === 'ns' ? (
                    <MemoryNamespacesPanel report={report} />
                  ) : (
                    <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[minmax(0,1fr)_360px]">
                      <MemoryRegionsTable
                        regions={filteredRegions}
                        mapsReadable={report.maps_readable}
                        selectedStart={selectedRegion?.start}
                        onSelectRegion={(start) => setSelectedStart(start)}
                      />
                      <MemoryRegionInspector report={report} region={selectedRegion} />
                    </div>
                  )}
                </>
              )}
            </div>
          </div>
        </>
      )}
    </>
  )
}
