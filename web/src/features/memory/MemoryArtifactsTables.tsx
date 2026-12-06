import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { formatMemKB, type ProcessMemoryReport } from './memoryModel'

/** Open file descriptors table (/proc/<pid>/fd) highlighting sockets, memfds, deleted files and sensitive paths. */
export function MemoryOpenFDsTable({ report }: { report: ProcessMemoryReport }) {
  const fds = report.open_fds
  return (
    <Panel as="section" scroll label="Process open file descriptors">
      <div role="table" aria-label="Process open file descriptors" className="min-w-[640px]">
        <div
          role="row"
          className="grid grid-cols-[64px_96px_minmax(0,1fr)_120px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">FD</div>
          <div role="columnheader">Kind</div>
          <div role="columnheader">Target path / inode</div>
          <div role="columnheader">Status</div>
        </div>
        {fds.length === 0 ? (
          <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">
            No open file descriptors available (requires live Linux /proc/&lt;pid&gt;/fd access).
          </p>
        ) : (
          fds.map((fd) => (
            <div
              key={`${String(fd.fd)}-${fd.target}`}
              role="row"
              className="grid grid-cols-[64px_96px_minmax(0,1fr)_120px] items-center gap-x-[10px] border-t border-border px-[14px] py-[8px] font-mono text-code-sm"
            >
              <div role="cell" className="font-semibold text-ink-muted">
                {String(fd.fd)}
              </div>
              <div role="cell">
                <Tag
                  tone={
                    fd.kind === 'memfd' || fd.kind === 'sensitive'
                      ? 'danger'
                      : fd.kind === 'deleted' || fd.kind === 'pty'
                        ? 'warning'
                        : fd.kind === 'socket'
                          ? 'live'
                          : 'info'
                  }
                  filled={fd.kind === 'memfd' || fd.kind === 'sensitive'}
                >
                  {printable(fd.kind)}
                </Tag>
              </div>
              <div role="cell" className="flex min-w-0 flex-col">
                <span className="truncate font-semibold text-ink">{printable(fd.target)}</span>
                {fd.reason !== '' && <span className="truncate text-caption text-warning">{printable(fd.reason)}</span>}
              </div>
              <div role="cell">
                <Tag tone={fd.suspicious ? 'danger' : 'success'} filled={fd.suspicious}>
                  {fd.suspicious ? 'suspicious' : 'normal'}
                </Tag>
              </div>
            </div>
          ))
        )}
      </div>
    </Panel>
  )
}

/** Linux namespace isolation comparison against host PID 1 (/proc/<pid>/ns). */
export function MemoryNamespacesPanel({ report }: { report: ProcessMemoryReport }) {
  const nss = report.namespaces
  const isContainer = report.container_id !== ''
  return (
    <Panel as="section" scroll label="Process Linux namespaces isolation">
      <div role="table" aria-label="Process Linux namespaces isolation" className="min-w-[580px]">
        <div
          role="row"
          className="grid grid-cols-[110px_minmax(0,1fr)_160px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">Namespace</div>
          <div role="columnheader">Kernel inode</div>
          <div role="columnheader">Host PID 1 isolation</div>
        </div>
        {nss.length === 0 ? (
          <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">
            Namespace links unavailable (requires live Linux /proc/&lt;pid&gt;/ns access).
          </p>
        ) : (
          nss.map((ns) => {
            const risky = isContainer && ns.host_shared && (ns.name === 'pid' || ns.name === 'net' || ns.name === 'mnt')
            return (
              <div
                key={ns.name}
                role="row"
                className="grid grid-cols-[110px_minmax(0,1fr)_160px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] font-mono text-code-sm"
              >
                <div role="cell" className="font-semibold text-ink uppercase">
                  {printable(ns.name)}
                </div>
                <div role="cell" className="truncate text-ink-muted">
                  {printable(ns.inode)}
                </div>
                <div role="cell">
                  <Tag tone={risky ? 'danger' : ns.host_shared ? 'warning' : 'success'} filled={risky}>
                    {risky ? 'host breakout risk' : ns.host_shared ? 'shared with host' : 'isolated'}
                  </Tag>
                </div>
              </div>
            )
          })
        )}
      </div>
    </Panel>
  )
}

/** Triggers a read-only browser download of the process DFIR dossier in JSON or Markdown format. */
export function downloadProcessForensics(report: ProcessMemoryReport, format: 'json' | 'md') {
  let content: string
  let mime: string
  let ext: string
  if (format === 'json') {
    content = JSON.stringify(report, null, 2)
    mime = 'application/json;charset=utf-8'
    ext = 'json'
  } else {
    const mdCode = (raw: string) => printable(raw).replace(/`/g, '\\`')
    const lines = [
      `# Ometsuke Process Forensics Dossier — ${printable(report.name)} (PID ${String(report.pid)})`,
      '',
      `- **Captured at:** ${printable(report.captured_at)}`,
      `- **Host:** ${printable(report.hostname)}`,
      `- **Binary:** \`${mdCode(report.binary)}\`${report.exe_deleted ? ' **(DELETED ON DISK)**' : ''}`,
      `- **Executable SHA-256:** \`${mdCode(report.exe_sha256 || 'unavailable')}\``,
      `- **Risk score:** ${String(report.anomaly_score)}/100 (${printable(report.top_severity)})`,
      `- **Memory:** RSS ${formatMemKB(report.totals.rss_kb)} · PSS ${formatMemKB(report.totals.pss_kb)} · VmSize ${formatMemKB(report.totals.vm_size_kb)} · Anon ${formatMemKB(report.totals.anon_kb)}`,
      `- **Hardening:** Seccomp=${String(report.totals.seccomp_mode)} · NoNewPrivs=${String(report.totals.no_new_privs)} · CapEff=\`${mdCode(report.totals.cap_eff)}\``,
      '',
      `## Findings (${String(report.findings.length)})`,
      ...(report.findings.length === 0
        ? ['- None detected.']
        : report.findings.map((f) => `- **[${printable(f.severity).toUpperCase()}] [${printable(f.mitre)}] ${printable(f.title)}** — ${printable(f.detail)}`)),
      '',
      `## Flagged VMA Regions`,
      ...report.regions
        .filter((r) => r.flags.length > 0)
        .map(
          (r) =>
            `- \`0x${mdCode(r.start)}-0x${mdCode(r.end)}\` \`${mdCode(r.perms)}\` (${formatMemKB(r.size_kb)}) [${r.flags.map(printable).join(', ')}] \`${mdCode(r.pathname || '[anon]')}\``,
        ),
      '',
      `## Open File Descriptors (${String(report.open_fds.length)})`,
      ...report.open_fds
        .slice(0, 40)
        .map(
          (fd) =>
            `- FD ${String(fd.fd)} [${printable(fd.kind)}] \`${mdCode(fd.target)}\`${fd.suspicious ? ' — SUSPICIOUS: ' + printable(fd.reason) : ''}`,
        ),
      '',
    ]
    content = lines.join('\n')
    mime = 'text/markdown;charset=utf-8'
    ext = 'md'
  }
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `ometsuke-forensics-pid-${String(report.pid)}.${ext}`
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
