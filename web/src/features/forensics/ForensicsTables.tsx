import type { components } from '@/api/generated/schema'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'

type HostForensicsSweep = components['schemas']['HostForensicsSweep']
type PersistenceItem = components['schemas']['ForensicsPersistenceItem']
type SUIDItem = components['schemas']['ForensicsSUIDItem']

function sevTone(sev: string): { tone: 'danger' | 'warning' | 'live' | 'info' | 'success'; filled: boolean } {
  if (sev === 'critical') return { tone: 'danger', filled: true }
  if (sev === 'high') return { tone: 'danger', filled: false }
  if (sev === 'medium') return { tone: 'warning', filled: false }
  if (sev === 'low') return { tone: 'live', filled: false }
  return { tone: 'info', filled: false }
}

export function PersistenceTable({ items, needle }: { items: PersistenceItem[]; needle: string }) {
  const rows = items.filter((p) => {
    if (needle === '') return true
    return (
      p.path.toLowerCase().includes(needle) ||
      p.detail.toLowerCase().includes(needle) ||
      p.category.toLowerCase().includes(needle) ||
      p.mitre.toLowerCase().includes(needle)
    )
  })
  return (
    <Panel as="section" scroll label="Host persistence artifacts">
      <div role="table" aria-label="Host persistence artifacts" className="min-w-[760px]">
        <div
          role="row"
          className="grid grid-cols-[100px_240px_minmax(0,1fr)_96px_100px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">Vector</div>
          <div role="columnheader">Path</div>
          <div role="columnheader">Observed command / metadata</div>
          <div role="columnheader">MITRE</div>
          <div role="columnheader">Verdict</div>
        </div>
        {rows.length === 0 ? (
          <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">No matching persistence artifacts on this host.</p>
        ) : (
          rows.map((p, idx) => {
            const st = sevTone(p.severity)
            return (
              <div
                key={`${p.category}-${p.path}-${String(idx)}`}
                role="row"
                className="grid grid-cols-[100px_240px_minmax(0,1fr)_96px_100px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] font-mono text-code-sm"
              >
                <div role="cell">
                  <Tag tone={p.suspicious ? 'danger' : 'live'}>{printable(p.category)}</Tag>
                </div>
                <div role="cell" className="truncate font-semibold text-ink">
                  {printable(p.path)}
                </div>
                <div role="cell" className="flex min-w-0 flex-col">
                  <span className="truncate text-ink">{printable(p.detail)}</span>
                  {p.reason !== '' && <span className="truncate text-caption text-danger">{printable(p.reason)}</span>}
                </div>
                <div role="cell">
                  <Tag tone="live">{printable(p.mitre)}</Tag>
                </div>
                <div role="cell">
                  <Tag tone={p.suspicious ? st.tone : 'success'} filled={p.suspicious && st.filled}>
                    {p.suspicious ? printable(p.severity) : 'clean'}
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

export function SUIDTable({ items, needle }: { items: SUIDItem[]; needle: string }) {
  const rows = items.filter(
    (b) =>
      needle === '' ||
      b.path.toLowerCase().includes(needle) ||
      b.reason.toLowerCase().includes(needle) ||
      b.mitre.toLowerCase().includes(needle),
  )
  return (
    <Panel as="section" scroll label="SUID and SGID privilege escalation surface">
      <div role="table" aria-label="SUID and SGID privilege escalation surface" className="min-w-[680px]">
        <div
          role="row"
          className="grid grid-cols-[72px_minmax(0,1fr)_100px_96px_100px] gap-x-[10px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">Mode</div>
          <div role="columnheader">Executable path</div>
          <div role="columnheader" className="text-right">
            Size
          </div>
          <div role="columnheader">MITRE</div>
          <div role="columnheader">Verdict</div>
        </div>
        {rows.length === 0 ? (
          <p className="m-0 px-[14px] py-[16px] text-caption text-ink-muted">No matching SUID/SGID binaries scanned.</p>
        ) : (
          rows.map((b) => (
            <div
              key={b.path}
              role="row"
              className="grid grid-cols-[72px_minmax(0,1fr)_100px_96px_100px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] font-mono text-code-sm"
            >
              <div role="cell" className={b.suspicious ? 'font-semibold text-danger' : 'text-ink-muted'}>
                {printable(b.mode)}
              </div>
              <div role="cell" className="flex min-w-0 flex-col">
                <span className="truncate font-semibold text-ink">{printable(b.path)}</span>
                {b.reason !== '' && <span className="truncate text-caption text-danger">{printable(b.reason)}</span>}
              </div>
              <div role="cell" className="text-right text-ink-muted">
                {`${String(Math.max(1, Math.round(b.size_bytes / 1024)))} KiB`}
              </div>
              <div role="cell">
                <Tag tone="live">{printable(b.mitre)}</Tag>
              </div>
              <div role="cell">
                <Tag tone={b.suspicious ? 'danger' : 'success'} filled={b.suspicious}>
                  {b.suspicious ? printable(b.severity) : 'standard'}
                </Tag>
              </div>
            </div>
          ))
        )}
      </div>
    </Panel>
  )
}

export function KernelTaintPanel({ sweep }: { sweep: HostForensicsSweep }) {
  const activeNode = useActiveNode()
  const copyChain = useCopy()
  const nodeQs = activeNode ? `&node=${encodeURIComponent(activeNode)}` : ''
  return (
    <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-2">
      <Panel as="section" aria-label="Linux kernel taint bitmask analysis" className="flex flex-col gap-[10px] p-[16px]">
        <div className="flex items-center justify-between gap-[8px]">
          <span className="text-label text-ink-muted uppercase">Kernel taint decoder (/proc/sys/kernel/tainted)</span>
          <Tag tone={sweep.taint.tainted ? 'warning' : 'success'} filled={false}>
            {sweep.taint.tainted ? `mask ${String(sweep.taint.raw_mask)}` : 'untainted (0)'}
          </Tag>
        </div>
        {sweep.taint.flags.length === 0 ? (
          <p className="m-0 text-caption text-ink-muted">
            Kernel taint bitmask is 0: no out-of-tree, unsigned or force-loaded modules detected.
          </p>
        ) : (
          sweep.taint.flags.map((fl) => {
            const st = sevTone(fl.severity)
            return (
              <div key={fl.bit} className="flex items-start justify-between gap-[8px] border border-border bg-surface-sunken p-[10px]">
                <div className="flex min-w-0 flex-col gap-[2px]">
                  <span className="font-mono text-code-sm font-semibold text-ink">
                    {`Bit ${String(fl.bit)} [${printable(fl.letter)}] · ${printable(fl.name)}`}
                  </span>
                  <span className="text-caption text-ink-muted">{printable(fl.description)}</span>
                </div>
                <Tag tone={st.tone} filled={st.filled}>
                  {printable(fl.severity)}
                </Tag>
              </div>
            )
          })
        )}
        {sweep.suspicious_modules.length > 0 && (
          <div className="flex flex-wrap items-center gap-[6px] border-t border-border pt-[8px]">
            <span className="text-label uppercase text-danger">Suspicious modules:</span>
            {sweep.suspicious_modules.map((mod) => (
              <Tag key={mod} tone="danger">
                {printable(mod)}
              </Tag>
            ))}
          </div>
        )}
        <div className="flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[8px] font-mono text-code-sm text-ink-muted">
          <span className="truncate">{`Chain SHA-256: ${sweep.chain_hash_sha256.slice(0, 24)}…`}</span>
          <Button variant="outline" size={28} onClick={() => copyChain.copy(sweep.chain_hash_sha256)}>
            {copyChain.said || 'Copy digest'}
          </Button>
        </div>
      </Panel>

      <Panel as="section" aria-label="Hidden PID rootkit cross-view detector" className="flex flex-col gap-[10px] p-[16px]">
        <div className="flex items-center justify-between gap-[8px]">
          <span className="text-label text-ink-muted uppercase">Hidden PID cross-view (LKM rootkit check)</span>
          <Tag tone={sweep.hidden_pids.suspicious ? 'danger' : 'success'} filled={sweep.hidden_pids.suspicious}>
            {sweep.hidden_pids.suspicious ? `${String(sweep.hidden_pids.hidden_pids.length)} hidden` : 'consistent'}
          </Tag>
        </div>
        <p className="m-0 text-caption text-ink">{printable(sweep.hidden_pids.detail)}</p>
        <div className="font-mono text-code-sm text-ink-muted">
          {`readdir(/proc) count: ${String(sweep.hidden_pids.proc_dir_count)} · cross-view probes: ${String(sweep.hidden_pids.cross_view_checked)}`}
        </div>
        {sweep.hidden_pids.hidden_pids.length > 0 && (
          <div className="flex flex-col gap-[6px] border-t border-border pt-[8px]">
            <span className="text-label uppercase text-danger">Hidden PIDs detected</span>
            <div className="flex flex-wrap gap-[8px] font-mono text-code-sm">
              {sweep.hidden_pids.hidden_pids.map((pid) => (
                <div key={pid} className="flex items-center gap-[8px] border border-danger bg-danger-soft px-[8px] py-[4px]">
                  <span className="font-semibold text-danger">{`PID ${String(pid)}`}</span>
                  <AppLink href={`/memory/${String(pid)}`}>Memory</AppLink>
                  <AppLink href={`/actions/execute?kind=freeze-process&pid=${String(pid)}${nodeQs}`}>SIGSTOP</AppLink>
                </div>
              ))}
            </div>
          </div>
        )}
      </Panel>
    </div>
  )
}

export function downloadHostForensics(sweep: HostForensicsSweep, format: 'json' | 'md') {
  let content: string
  let mime: string
  let ext: string
  if (format === 'json') {
    content = JSON.stringify(sweep, null, 2)
    mime = 'application/json;charset=utf-8'
    ext = 'json'
  } else {
    const mdCode = (raw: string) => printable(raw).replace(/`/g, '\\`')
    const lines = [
      `# Ometsuke Host DFIR Sweep Report — ${printable(sweep.hostname)}`,
      '',
      `- **Captured at:** ${printable(sweep.captured_at)}`,
      `- **Kernel:** Linux ${printable(sweep.kernel_release)}`,
      `- **Risk score:** ${String(sweep.risk_score)}/100 (${printable(sweep.overall_severity)})`,
      `- **Chain-of-Custody SHA-256:** \`${mdCode(sweep.chain_hash_sha256)}\``,
      `- **Kernel taint mask:** ${String(sweep.taint.raw_mask)} (${sweep.taint.flags.map((f) => printable(f.letter) + ':' + printable(f.name)).join(', ') || 'clean'})`,
      `- **Hidden PIDs:** ${printable(sweep.hidden_pids.detail)}`,
      '',
      `## Flagged Persistence Artifacts`,
      ...sweep.persistence
        .filter((p) => p.suspicious)
        .map(
          (p) =>
            `- **[${printable(p.severity).toUpperCase()}] [${printable(p.mitre)}] \`${mdCode(p.path)}\`** — ${printable(p.reason)} (\`${mdCode(p.detail)}\`)`,
        ),
      '',
      `## Flagged SUID / SGID Binaries`,
      ...sweep.suid_binaries
        .filter((s) => s.suspicious)
        .map(
          (s) =>
            `- **[${printable(s.severity).toUpperCase()}] [${printable(s.mitre)}] \`${mdCode(s.path)}\` (${printable(s.mode)})** — ${printable(s.reason)}`,
        ),
      '',
    ]
    content = lines.join('\n')
    mime = 'text/markdown;charset=utf-8'
    ext = 'md'
  }
  const safeHost = (sweep.hostname || 'host').replace(/[^a-zA-Z0-9._-]/g, '_') || 'host'
  const blob = new Blob([content], { type: mime })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `ometsuke-dfir-sweep-${safeHost}.${ext}`
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
