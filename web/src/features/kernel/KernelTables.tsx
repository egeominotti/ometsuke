import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { type KernelHookBridge, type KernelModuleInfo, formatBytes } from './kernelTree'

export function KernelModulesTable({ modules, needle }: { modules: KernelModuleInfo[]; needle: string }) {
  const rows = modules.filter((m) => needle === '' || m.name.toLowerCase().includes(needle))
  return (
    <Panel as="section" scroll label="Loaded Linux kernel modules">
      <div role="table" aria-label="Loaded Linux kernel modules" className="min-w-[640px]">
        <div role="row" className="grid grid-cols-[minmax(0,1fr)_120px_100px_100px] bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase">
          <div role="columnheader">Module</div>
          <div role="columnheader">Size</div>
          <div role="columnheader">Ref count</div>
          <div role="columnheader">State</div>
        </div>
        {rows.length === 0 ? (
          <p className="m-0 px-[16px] py-[16px] text-caption text-ink-muted">No matching kernel modules found.</p>
        ) : (
          rows.map((m) => (
            <div key={m.name} role="row" className="grid grid-cols-[minmax(0,1fr)_120px_100px_100px] items-center border-t border-border px-[16px] py-[9px] font-mono text-code-sm">
              <div role="cell" className="font-semibold text-ink">
                {printable(m.name)}
              </div>
              <div role="cell" className="text-ink-muted">
                {formatBytes(m.size_bytes)}
              </div>
              <div role="cell" className="text-ink-muted">
                {String(m.instances)}
              </div>
              <div role="cell">
                <Tag tone={m.state === 'Live' ? 'success' : 'warning'}>{printable(m.state)}</Tag>
              </div>
            </div>
          ))
        )}
      </div>
    </Panel>
  )
}

export function KernelBridgesTable({
  bridges,
  needle = '',
  onSelectPid,
}: {
  bridges: KernelHookBridge[]
  needle?: string
  onSelectPid: (pid: number) => void
}) {
  const rows = bridges.filter(
    (br) =>
      needle === '' ||
      br.hook.toLowerCase().includes(needle) ||
      br.kernel_subsystem.toLowerCase().includes(needle) ||
      br.binary.toLowerCase().includes(needle) ||
      br.process_name.toLowerCase().includes(needle) ||
      br.policy.toLowerCase().includes(needle) ||
      String(br.pid).includes(needle),
  )
  return (
    <Panel as="section" scroll label="Active eBPF hook bridges">
      <div role="table" aria-label="Active eBPF hook bridges" className="min-w-[820px]">
        <div role="row" className="grid grid-cols-[90px_minmax(0,1fr)_180px_110px_140px_70px] bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase">
          <div role="columnheader">PID</div>
          <div role="columnheader">Process &amp; policy</div>
          <div role="columnheader">Hook</div>
          <div role="columnheader">Kernel target</div>
          <div role="columnheader">Last seen</div>
          <div role="columnheader" className="text-right">
            Hits
          </div>
        </div>
        {rows.length === 0 ? (
          <p className="m-0 px-[16px] py-[16px] text-caption text-ink-muted">No matching active eBPF hook bridges recorded.</p>
        ) : (
          rows.map((br) => (
            <div key={`${String(br.pid)}-${br.hook}`} role="row" className="grid grid-cols-[90px_minmax(0,1fr)_180px_110px_140px_70px] items-center border-t border-border px-[16px] py-[10px] font-mono text-code-sm">
              <div role="cell">
                <Button variant="outline" size={28} onClick={() => onSelectPid(br.pid)}>
                  {String(br.pid)}
                </Button>
              </div>
              <div role="cell" className="flex min-w-0 flex-col">
                <span className="truncate font-semibold text-ink">{printable(br.binary || br.process_name)}</span>
                <span className="truncate text-caption text-ink-muted">{printable(br.policy || br.container || 'base monitor')}</span>
              </div>
              <div role="cell" className="text-live">
                {printable(br.hook)}
              </div>
              <div role="cell">
                <Tag tone="warning">{`kernel:${printable(br.kernel_subsystem)}`}</Tag>
              </div>
              <div role="cell" className="text-ink-muted">
                {br.last_at ? daySecond(br.last_at) : '—'}
              </div>
              <div role="cell" className="text-right font-semibold text-ink">
                {`${String(br.hits)}x`}
              </div>
            </div>
          ))
        )}
      </div>
    </Panel>
  )
}
