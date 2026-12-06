import { Button } from '@/components/Button'
import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import {
  depthIndentClass,
  formatBytes,
  formatRSS,
  type KernelHookBridge,
  type KernelModuleInfo,
  stateLabel,
  type TreeRow,
} from './kernelTree'

export function KernelProcessTable({
  rows,
  selectedPid,
  onSelectPid,
}: {
  rows: TreeRow[]
  selectedPid: number | undefined
  onSelectPid: (pid: number) => void
}) {
  return (
    <Panel as="section" aria-label="Live kernel and user space process tree" className="min-w-0">
      <div role="table" aria-label="Live kernel and user space process tree">
        <div
          role="row"
          className="grid grid-cols-[12px_72px_minmax(0,1fr)_96px_88px] items-center gap-x-[10px] bg-surface-sunken px-[14px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">
            <span className="sr-only">Ring</span>
          </div>
          <div role="columnheader">PID</div>
          <div role="columnheader">Process lineage &amp; hooks</div>
          <div role="columnheader">Space</div>
          <div role="columnheader" className="text-right">
            Memory
          </div>
        </div>
        <div className="max-h-[720px] overflow-y-auto">
          {rows.length === 0 ? (
            <p className="m-0 px-[16px] py-[18px] text-caption text-ink-muted">
              No matching kernel threads or user-space processes in this view.
            </p>
          ) : (
            rows.map(({ node, depth, childCount }) => {
              const selected = selectedPid === node.pid
              const st = stateLabel(node.state)
              return (
                <div
                  key={node.pid}
                  role="row"
                  className={cx(
                    'grid grid-cols-[12px_72px_minmax(0,1fr)_96px_88px] items-center gap-x-[10px] border-t border-border px-[14px] py-[9px] transition-colors',
                    selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                  )}
                >
                  <div role="cell">
                    <Rail tone={selected ? 'live' : node.recent_events > 0 ? 'warning' : node.space === 'kernel' ? 'warning' : 'success'} strong={selected} />
                  </div>
                  <div role="cell" className="font-mono text-code-sm text-ink-muted">
                    {String(node.pid)}
                  </div>
                  <div role="cell" className="min-w-0">
                    <button
                      type="button"
                      onClick={() => onSelectPid(node.pid)}
                      aria-pressed={selected}
                      className={cx('flex min-w-0 cursor-pointer flex-col items-start gap-[3px] border-0 bg-transparent p-0 text-left', depthIndentClass(depth))}
                    >
                      <div className="flex flex-wrap items-center gap-[6px]">
                        <span className="font-mono text-code-sm font-semibold text-ink">
                          {depth > 0 ? '└ ' : ''}
                          {printable(node.name)}
                        </span>
                        <Tag tone={st.tone}>{printable(node.subsystem)}</Tag>
                        {childCount > 0 && (
                          <span className="font-mono text-code-sm text-ink-muted">{`(${String(childCount)})`}</span>
                        )}
                        {node.active_hooks.slice(0, 2).map((h) => (
                          <span key={h} className="border border-warning bg-surface-sunken px-[5px] py-[1px] font-mono text-code-sm text-warning">
                            {printable(h)}
                          </span>
                        ))}
                      </div>
                      {node.container !== '' && (
                        <span className="font-mono text-code-sm text-live">{`container: ${printable(node.container)}`}</span>
                      )}
                    </button>
                  </div>
                  <div role="cell">
                    <Tag tone={node.space === 'kernel' ? 'warning' : 'live'}>{node.space === 'kernel' ? 'Ring 0' : 'Ring 3'}</Tag>
                  </div>
                  <div role="cell" className="text-right font-mono text-code-sm text-ink-muted">
                    {formatRSS(node.rss_kb, node.space)}
                  </div>
                </div>
              )
            })
          )}
        </div>
      </div>
    </Panel>
  )
}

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
