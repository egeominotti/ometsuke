import { useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router'

import { isPermanentError } from '@/api/enterprise'
import { messageOf } from '@/api/hooks/loadable'
import { setActiveNode, useActiveNode } from '@/api/nodeScope'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { MemoryAddressSpaceSVG } from './MemoryAddressSpaceSVG'
import { downloadProcessForensics, MemoryNamespacesPanel, MemoryOpenFDsTable } from './MemoryArtifactsTables'
import { MemoryFindingsPanel, MemoryQuickActionsBar, MemoryRegionTabBar, type RegionTab } from './MemoryFindingsBar'
import { formatMemKB } from './memoryModel'
import { MemoryProcessList } from './MemoryProcessList'
import { MemoryRegionInspector } from './MemoryRegionInspector'
import { MemoryEventsTable, MemoryRegionsTable } from './MemoryRegionsTable'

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
  const [searchParams] = useSearchParams()
  const routePid = params.pid ? Number.parseInt(params.pid, 10) : undefined
  const urlNode = searchParams.get('node')?.trim() || null
  const prevActiveNodeRef = useRef<string | null>(activeNode)
  const appliedUrlNodeRef = useRef<string | null>(null)

  const [paused, setPaused] = useState(false)
  const [procQuery, setProcQuery] = useState('')
  const [onlyFlagged, setOnlyFlagged] = useState(false)
  const [regionTab, setRegionTab] = useState<RegionTab>('all')
  const [regionQuery, setRegionQuery] = useState('')
  const [selectedStart, setSelectedStart] = useState<string | undefined>(undefined)

  useEffect(() => {
    if (urlNode !== null && urlNode !== appliedUrlNodeRef.current) {
      appliedUrlNodeRef.current = urlNode
      if (urlNode !== activeNode) {
        prevActiveNodeRef.current = urlNode
        setActiveNode(urlNode)
        return
      }
    }
    if (urlNode === null) appliedUrlNodeRef.current = null

    if (activeNode !== prevActiveNodeRef.current) {
      prevActiveNodeRef.current = activeNode
      setSelectedStart(undefined)
      if (routePid !== undefined || urlNode !== null) {
        void navigate('/memory', { replace: true })
      }
    }
  }, [activeNode, navigate, routePid, urlNode])

  const scopeReady = urlNode === null || activeNode === urlNode

  const overviewQuery = useQuery({
    enabled: scopeReady,
    queryKey: ['memory', 'overview', activeNode ?? 'local'],
    queryFn: () => client.memory.overview(),
    retry: (count, err) => !isPermanentError(err) && count < 1,
    refetchInterval: (q) => (paused || isPermanentError(q.state.error) ? false : 3000),
  })

  const overview = overviewQuery.data
  const activePid =
    routePid !== undefined && Number.isFinite(routePid) && routePid > 0
      ? routePid
      : overview?.processes[0]?.pid

  const processQuery = useQuery({
    enabled: scopeReady && activePid !== undefined,
    queryKey: ['memory', 'process', activeNode ?? 'local', activePid],
    queryFn: () => client.memory.process(activePid!),
    retry: (count, err) => !isPermanentError(err) && count < 1,
    refetchInterval: (q) => (paused || isPermanentError(q.state.error) ? false : 3000),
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
          {printable(messageOf(overviewQuery.error))}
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
                    {printable(messageOf(processQuery.error))}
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

                  <MemoryFindingsPanel
                    findings={report.findings}
                    anomalyScore={report.anomaly_score}
                    onSelectRegion={(start) => {
                      setRegionTab('all')
                      setSelectedStart(start)
                    }}
                  />

                  <MemoryRegionTabBar
                    report={report}
                    anomalyRegionCount={anomalyRegionCount}
                    execRegionCount={execRegionCount}
                    regionTab={regionTab}
                    onSelectTab={setRegionTab}
                    regionQuery={regionQuery}
                    onQueryChange={setRegionQuery}
                  />

                  {regionTab === 'events' || regionTab === 'fds' || regionTab === 'ns' ? (
                    <div className="flex flex-col gap-[12px]">
                      <MemoryQuickActionsBar report={report} activeNode={activeNode} />
                      {regionTab === 'events' ? (
                        <MemoryEventsTable events={report.memory_events} />
                      ) : regionTab === 'fds' ? (
                        <MemoryOpenFDsTable report={report} />
                      ) : (
                        <MemoryNamespacesPanel report={report} />
                      )}
                    </div>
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
