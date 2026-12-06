import { enterpriseApi } from '@/api/enterprise'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonDownload, ButtonLink } from '@/components/Button'
import { DefinitionList } from '@/components/DefinitionList'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import {
  flagMeta,
  formatMemKB,
  type MemoryRegion,
  type ProcessMemoryReport,
  regionKindTone,
  seccompMeta,
  severityTone,
} from './memoryModel'

export interface MemoryRegionInspectorProps {
  report: ProcessMemoryReport
  region: MemoryRegion | undefined
}

/** Sticky corner-ticked forensics dossier for a selected VMA region and process security posture. */
export function MemoryRegionInspector({ report, region }: MemoryRegionInspectorProps) {
  const activeNode = useActiveNode()
  const copySha = useCopy()
  const sec = seccompMeta(report.totals.seccomp_mode)
  const wAndX = region ? region.writable && region.executable : false
  const nodeQs = activeNode ? `&node=${encodeURIComponent(activeNode)}` : ''

  const regionRows = region
    ? [
        { label: 'Virtual range', value: `0x${printable(region.start)} – 0x${printable(region.end)}`, mono: true },
        { label: 'Segment size', value: formatMemKB(region.size_kb), mono: true },
        { label: 'Permissions', value: `${printable(region.perms)} (${region.private ? 'private CoW' : 'shared'})`, mono: true },
        { label: 'Classification', value: printable(region.kind), mono: true },
        { label: 'File offset', value: `0x${printable(region.offset)} · inode ${String(region.inode)}`, mono: true },
        { label: 'Backing path', value: printable(region.pathname || '[anonymous unbacked memory]'), mono: true },
      ]
    : []

  const postureRows = [
    { label: 'PID / PPID', value: `${String(report.pid)} / ${String(report.ppid)} (${String(report.totals.threads)} threads)`, mono: true },
    { label: 'Exe SHA-256', value: report.exe_sha256 ? `${report.exe_sha256.slice(0, 24)}…` : 'unavailable', mono: true },
    { label: 'RSS / PSS', value: `${formatMemKB(report.totals.rss_kb)} / ${formatMemKB(report.totals.pss_kb)}`, mono: true },
    { label: 'Private / Anon', value: `${formatMemKB(report.totals.private_dirty_kb)} dirty · ${formatMemKB(report.totals.anon_kb)} anon`, mono: true },
    { label: 'Locked / Swap', value: `${formatMemKB(report.totals.locked_kb)} locked · ${formatMemKB(report.totals.swap_kb)} swap`, mono: true },
    { label: 'Capabilities', value: `CapEff ${printable(report.totals.cap_eff || '0000000000000000')}`, mono: true },
  ]

  return (
    <Panel
      as="aside"
      ticks
      aria-label={region ? `Inspecting VMA 0x${printable(region.start)}` : `Inspecting PID ${String(report.pid)}`}
      className="flex min-w-0 flex-col gap-[14px] p-[18px] lg:sticky lg:top-[20px]"
    >
      {region ? (
        <>
          <div className="flex flex-col gap-[6px]">
            <div className="flex flex-wrap items-center gap-[6px]">
              <h2 className="m-0 font-mono text-subtitle">{`0x${printable(region.start)}`}</h2>
              <Tag tone={regionKindTone(region.kind)}>{printable(region.kind)}</Tag>
              {region.flags.map((fl) => {
                const fm = flagMeta(fl)
                return (
                  <Tag key={fl} tone={fm.tone} filled={fm.filled}>
                    {fm.label}
                  </Tag>
                )
              })}
            </div>
            {/* Explicit R W X P permission matrix */}
            <div className="flex items-center gap-[6px] pt-[2px]">
              {[
                { bit: 'R', on: region.readable, bad: false },
                { bit: 'W', on: region.writable, bad: wAndX },
                { bit: 'X', on: region.executable, bad: wAndX || region.flags.length > 0 },
                { bit: region.private ? 'P' : 'S', on: true, bad: false },
              ].map((b) => (
                <span
                  key={b.bit}
                  className={
                    b.on
                      ? b.bad
                        ? 'border border-danger bg-danger px-[7px] py-[1px] font-mono text-code-sm font-semibold text-(color:--figure-on-filled)'
                        : 'border border-live bg-surface-raised px-[7px] py-[1px] font-mono text-code-sm font-semibold text-live'
                      : 'border border-border bg-surface-sunken px-[7px] py-[1px] font-mono text-code-sm text-ink-muted'
                  }
                >
                  {b.bit}
                </span>
              ))}
              {wAndX && <span className="font-mono text-code-sm font-semibold text-danger">W^X violated</span>}
            </div>
          </div>

          <DefinitionList labelWidth={112} rows={regionRows} />
        </>
      ) : (
        <p className="m-0 text-caption text-ink-muted">
          Select any VMA segment from the address map or table to inspect its exact permissions, backing file and W^X posture.
        </p>
      )}

      <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
        <div className="flex flex-wrap items-center gap-[6px]">
          <span className="text-label text-ink-muted uppercase">Process hardening</span>
          <Tag tone={sec.tone}>{sec.label}</Tag>
          <Tag tone={report.totals.no_new_privs ? 'success' : 'warning'}>
            {report.totals.no_new_privs ? 'NoNewPrivs' : 'priv-esc open'}
          </Tag>
          {report.exe_deleted && (
            <Tag tone="danger" filled>
              exe deleted
            </Tag>
          )}
        </div>
        <DefinitionList labelWidth={112} rows={postureRows} />
        <div className="flex flex-wrap items-center gap-[6px] pt-[4px]">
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
      </div>

      {report.memory_events.length > 0 && (
        <div className="flex flex-col gap-[6px] border-t border-border pt-[12px]">
          <span className="text-label text-ink-muted uppercase">Correlated eBPF memory hooks</span>
          {report.memory_events.slice(0, 4).map((ev) => {
            const st = severityTone(ev.severity)
            return (
              <div key={ev.id} className="flex flex-col gap-[2px] border border-border bg-surface-sunken px-[10px] py-[6px]">
                <div className="flex items-center justify-between gap-[6px]">
                  <span className="truncate font-mono text-code-sm font-semibold text-ink">{printable(ev.hook)}</span>
                  <Tag tone={st.tone} filled={st.filled}>
                    {printable(ev.severity)}
                  </Tag>
                </div>
                <span className="truncate font-mono text-code-sm text-ink-muted">
                  {`${daySecond(ev.at)} · ${printable(ev.policy || ev.detail)}`}
                </span>
              </div>
            )
          })}
        </div>
      )}

      <div className="flex flex-wrap items-center gap-[12px] border-t border-border pt-[12px]">
        <AppLink href="/forensics" className="text-caption font-semibold">
          Host DFIR sweep
        </AppLink>
        <AppLink href="/kernel-live" className="text-caption">
          Kernel live
        </AppLink>
        {report.container_id !== '' && (
          <AppLink href={`/tree/${encodeURIComponent(report.container_id)}`} className="text-caption">
            Container tree
          </AppLink>
        )}
        <AppLink href="/policies/hardening" className="text-caption">
          Kernel hardening
        </AppLink>
      </div>
    </Panel>
  )
}
