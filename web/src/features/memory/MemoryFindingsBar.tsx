import { enterpriseApi } from '@/api/enterprise'
import { Button, ButtonDownload, ButtonLink } from '@/components/Button'
import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { type MemoryFinding, type ProcessMemoryReport, severityTone } from './memoryModel'

export type RegionTab = 'all' | 'anomalies' | 'exec' | 'fds' | 'ns' | 'events'

/** Renders detected memory anomalies; findings without a backing VMA start render as static blocks. */
export function MemoryFindingsPanel({
  findings,
  anomalyScore,
  onSelectRegion,
}: {
  findings: MemoryFinding[]
  anomalyScore: number
  onSelectRegion: (start: string) => void
}) {
  if (findings.length === 0) return null
  return (
    <Panel as="section" aria-label="Memory forensics findings" className="flex flex-col gap-[8px] p-[14px]">
      <div className="flex items-center justify-between gap-[8px]">
        <span className="text-label text-danger uppercase">
          {`Detected memory anomalies (${String(findings.length)}) · Risk score ${String(anomalyScore)}/100`}
        </span>
        <span className="font-mono text-code-sm text-ink-muted">MITRE ATT&amp;CK mapped</span>
      </div>
      <div className="grid grid-cols-1 gap-[8px] md:grid-cols-2">
        {findings.map((f, idx) => {
          const st = severityTone(f.severity)
          const body = (
            <>
              <div className="flex flex-wrap items-center gap-[6px]">
                <Tag tone={st.tone} filled={st.filled}>
                  {printable(f.severity)}
                </Tag>
                <Tag tone="live">{printable(f.mitre)}</Tag>
                <span className="font-mono text-code-sm font-semibold text-ink">{printable(f.title)}</span>
              </div>
              <span className="text-caption text-ink-muted">{printable(f.detail)}</span>
            </>
          )
          const key = `${f.code}-${f.region_start}-${String(idx)}`
          if (f.region_start === '') {
            return (
              <div key={key} className="flex flex-col items-start gap-[4px] border border-border bg-surface-sunken p-[10px] text-left">
                {body}
              </div>
            )
          }
          return (
            <button
              key={key}
              type="button"
              onClick={() => onSelectRegion(f.region_start)}
              className="flex cursor-pointer flex-col items-start gap-[4px] border border-border bg-surface-sunken p-[10px] text-left transition-colors hover:border-border-strong"
            >
              {body}
            </button>
          )
        })}
      </div>
    </Panel>
  )
}

/** Compact containment & evidence quick bar kept visible across FDs, Namespaces, and eBPF tabs. */
export function MemoryQuickActionsBar({ report, activeNode }: { report: ProcessMemoryReport; activeNode: string | null }) {
  const copySha = useCopy()
  const nodeQs = activeNode ? `&node=${encodeURIComponent(activeNode)}` : ''
  return (
    <Panel className="flex flex-wrap items-center justify-between gap-[8px] px-[14px] py-[10px]">
      <span className="font-mono text-code-sm text-ink-muted">
        {`PID ${String(report.pid)} (${printable(report.name)}) containment & evidence`}
      </span>
      <div className="flex flex-wrap items-center gap-[6px]">
        {report.pid >= 2 && (
          <>
            <ButtonLink variant="outline" size={28} href={`/actions/execute?kind=freeze-process&pid=${String(report.pid)}${nodeQs}`}>
              Freeze (SIGSTOP)
            </ButtonLink>
            <ButtonLink variant="outline" size={28} href={`/actions/execute?kind=kill-process&pid=${String(report.pid)}${nodeQs}`}>
              Kill (SIGKILL)
            </ButtonLink>
          </>
        )}
        <ButtonDownload variant="outline" size={28} href={enterpriseApi.bundleUrl({ pid: report.pid, node: activeNode })}>
          Evidence (.tar.gz)
        </ButtonDownload>
        {report.exe_sha256 && (
          <Button variant="outline" size={28} onClick={() => copySha.copy(report.exe_sha256)}>
            {copySha.said || 'Copy SHA-256'}
          </Button>
        )}
      </div>
    </Panel>
  )
}

/** Tab selector and VMA filter bar for the Memory Forensics process view. */
export function MemoryRegionTabBar({
  report,
  anomalyRegionCount,
  execRegionCount,
  regionTab,
  onSelectTab,
  regionQuery,
  onQueryChange,
}: {
  report: ProcessMemoryReport
  anomalyRegionCount: number
  execRegionCount: number
  regionTab: RegionTab
  onSelectTab: (tab: RegionTab) => void
  regionQuery: string
  onQueryChange: (q: string) => void
}) {
  return (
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
            onClick={() => onSelectTab(id)}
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
        <div className="flex items-center gap-[6px]">
          {regionQuery !== '' && (
            <Button variant="outline" size={28} onClick={() => onQueryChange('')}>
              Clear
            </Button>
          )}
          <label className="flex items-center">
            <span className="sr-only">Filter virtual memory regions</span>
            <input
              type="search"
              value={regionQuery}
              onChange={(e) => onQueryChange(e.target.value)}
              placeholder="Filter 0xaddr, rwxp, .so or memfd"
              aria-label="Filter virtual memory regions"
              className="h-[30px] w-[230px] rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
            />
          </label>
        </div>
      )}
    </Panel>
  )
}
