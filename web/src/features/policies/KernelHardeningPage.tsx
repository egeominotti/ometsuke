import { useState } from 'react'

import { usePending } from '@/api/hooks/usePending'
import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { cx } from '@/components/cx'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { PolicyBlock } from '@/components/PolicyBlock'
import { Rail } from '@/components/Rail'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { StatusWord } from '@/components/StatusWord'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { CatalogInspector } from './CatalogInspector'
import { KernelPosturePanel } from './KernelPosturePanel'
import { parsePolicyMeta } from './catalogMeta'

const CRUMB = { label: 'Policies', to: '/policies' }
const ROW_GRID = 'grid grid-cols-[12px_26px_minmax(0,1fr)_auto] items-center gap-x-[12px]'

const LAYERS: { id: string; title: string; subtitle: string; ids: Set<string> }[] = [
  {
    id: 'ebpf-modules',
    title: 'eBPF, kernel modules and kexec',
    subtitle: 'Observe runtime kernel code loading, persistent eBPF links, module unloads and live kexec replacement.',
    ids: new Set(['bpf-program-load', 'kh-bpf-map-create', 'kh-bpf-link-create', 'kernel-module-load', 'kh-kernel-module-unload', 'kh-kexec-load']),
  },
  {
    id: 'sysctl-lsm-boot',
    title: 'Sysctl, LSM and boot integrity',
    subtitle: 'Protect /proc/sys tuning knobs, securityfs/AppArmor/SELinux controls, UEFI firmware and /boot.',
    ids: new Set(['kh-sysctl-kernel-write', 'kh-sysctl-net-write', 'kh-sysctl-vm-fs-write', 'kh-sysctl-conf-write', 'kh-lsm-securityfs-write', 'kh-boot-grub-write', 'kh-firmware-efi-write']),
  },
  {
    id: 'memory-devices',
    title: 'Kernel memory, symbols and raw devices',
    subtitle: 'Detect /dev/mem, /proc/kallsyms KASLR leaks, raw block access, kernel keyring and cross-process memory writes.',
    ids: new Set(['kh-raw-memory-dev', 'kh-kallsyms-leak', 'kh-raw-block-device', 'kh-process-vm-rw', 'kh-ptrace-syscall', 'kh-keyctl-keyring']),
  },
  {
    id: 'syscall-surface',
    title: 'High-risk syscall attack surface',
    subtitle: 'Monitor io_uring, userfaultfd, perf_event_open, mount/pivot_root and host reboot/swap controls.',
    ids: new Set(['kh-io-uring-setup', 'kh-userfaultfd-abuse', 'kh-perf-event-open', 'kh-mount-operations', 'kh-reboot-power']),
  },
]

const KEY_PROBES = new Set(['Kill a process', 'Refuse a security hook', 'LSM programs', 'Many hooks at once', 'Large programs'])

/** Dedicated Linux kernel hardening workbench combining live sysctl posture audit, eBPF probes and 24 policies. */
export function KernelHardeningPage() {
  const activeNode = useActiveNode()
  const catalog = usePending(['catalog', 'policies'], (c) => c.catalog.policies())
  const health = usePending(['health', 'report'], (c) => c.health.report())
  const livePolicies = usePending(['policies', 'list', activeNode ?? 'local'], (c) => c.policies.list())
  const [query, setQuery] = useState('')
  const [selectedId, setSelectedId] = useState<string | undefined>(undefined)
  const needle = query.trim().toLowerCase()

  const standingByName = new Map<string, string>()
  if (livePolicies.status === 'ready') {
    for (const row of livePolicies.data.rows) {
      if (row.standing !== 'not loaded' && row.standing !== 'unproven') {
        standingByName.set(row.name, row.standing)
      }
    }
  }

  const hardeningPolicies =
    catalog.status === 'ready'
      ? catalog.data.filter((p) => {
          if (p.category !== 'kernel-hardening') return false
          if (needle === '') return true
          return (
            p.title.toLowerCase().includes(needle) ||
            p.name.toLowerCase().includes(needle) ||
            p.summary.toLowerCase().includes(needle) ||
            p.yaml.toLowerCase().includes(needle)
          )
        })
      : []

  const activePolicy = hardeningPolicies.find((p) => p.id === selectedId) ?? hardeningPolicies[0]
  const visibleLayers = [
    ...LAYERS,
    {
      id: 'other-controls',
      title: 'Other kernel hardening controls',
      subtitle: 'Additional monitor-first kernel hardening policies.',
      ids: new Set(
        hardeningPolicies
          .filter((p) => !LAYERS.some((l) => l.ids.has(p.id)))
          .map((p) => p.id),
      ),
    },
  ]
    .map((layer) => ({ ...layer, items: hardeningPolicies.filter((p) => layer.ids.has(p.id)) }))
    .filter((layer) => layer.items.length > 0)

  return (
    <>
      <PageHeader seal={<SectionSeal icon="enforce" size={32} />} title="Kernel hardening" crumb={CRUMB}>
        <AppLink href="/kernel-live">Kernel live</AppLink>
        <AppLink href="/policies/load?catalog=1">Full policy catalog</AppLink>
        <AppLink href="/threats/timeline">Incident timeline</AppLink>
        <AppLink href="/health">Kernel health</AppLink>
      </PageHeader>
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        Monitor-first Tetragon TracingPolicies and read-only CIS/KSPP posture checks protecting the Linux kernel attack surface.
      </p>
      {activeNode !== null && (
        <p className="m-0 text-caption text-ink-muted">
          {`Showing posture and loaded status for node ${printable(activeNode)}. Loading a policy from this catalog loads onto the local hub; assign policies to remote nodes from `}
          <AppLink href="/nodes">Nodes</AppLink>.
        </p>
      )}

      {health.status === 'ready' && (
        <Panel as="section" aria-label="Host kernel readiness" className="flex flex-col gap-[12px] p-[18px]">
          <div className="flex flex-wrap items-baseline justify-between gap-[12px]">
            <h2 className="m-0 text-subtitle">{activeNode !== null ? 'Hub kernel readiness (local)' : 'Host kernel readiness'}</h2>
            <span className="font-mono text-code-sm text-ink-muted">{printable(health.data.kernel.line)}</span>
          </div>
          <div className="grid grid-cols-[repeat(auto-fit,minmax(200px,1fr))] gap-[10px]">
            {health.data.kernel.probes
              .filter((probe) => KEY_PROBES.has(probe.name))
              .map((probe) => (
                <div key={probe.name} className="flex items-baseline justify-between gap-[8px] border border-border bg-surface-sunken px-[12px] py-[8px]">
                  <span className="text-caption">{printable(probe.name)}</span>
                  <StatusWord tone={probe.tone} mark={false}>
                    {printable(probe.state)}
                  </StatusWord>
                </div>
              ))}
          </div>
        </Panel>
      )}

      <KernelPosturePanel />

      {catalog.status === 'loading' && <StatePanel state="loading">Reading kernel hardening catalog</StatePanel>}
      {catalog.status === 'unavailable' && <StatePanel state="empty">{catalog.why.text}</StatePanel>}
      {catalog.status === 'error' && (
        <StatePanel state="error" onRetry={() => catalog.retry()}>
          {catalog.message}
        </StatePanel>
      )}

      {catalog.status === 'ready' && (
        <div className="flex flex-col gap-[16px]">
          <Panel className="flex flex-wrap items-center justify-between gap-[12px] p-[14px]">
            <span className="font-mono text-code-sm text-ink-muted">
              {`Showing ${hardeningPolicies.length} kernel hardening controls across ${visibleLayers.length} defense ${visibleLayers.length === 1 ? 'layer' : 'layers'}.`}
            </span>
            <label className="flex items-center gap-[8px] text-caption text-ink-muted">
              <span className="sr-only">Filter kernel hardening policies</span>
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Search sysctl, io_uring, bpf, kexec"
                aria-label="Filter kernel hardening policies"
                className="h-[34px] w-[260px] max-w-full rounded-[3px] border border-border-strong bg-surface-sunken px-[10px] text-[13px] text-ink placeholder:text-ink-muted focus:border-focus focus:outline-none"
              />
            </label>
          </Panel>

          {hardeningPolicies.length === 0 ? (
            <StatePanel state="empty">No kernel hardening controls match the current filter.</StatePanel>
          ) : (
            <div className="grid grid-cols-1 items-start gap-[16px] xl:grid-cols-[minmax(0,1fr)_440px]">
              <div className="flex min-w-0 flex-col gap-[16px]">
                {visibleLayers.map((layer) => {
                  const items = layer.items
                  return (
                    <section key={layer.id} aria-label={layer.title} className="flex flex-col gap-[8px]">
                      <div className="flex flex-col gap-[2px]">
                        <h2 className="m-0 text-subtitle">{`${layer.title} (${items.length})`}</h2>
                        <p className="m-0 text-caption text-ink-muted">{layer.subtitle}</p>
                      </div>
                      <Panel>
                        {items.map((policy, idx) => {
                          const selected = activePolicy?.id === policy.id
                          const meta = parsePolicyMeta(policy.yaml)
                          const primaryHook = meta.hooks[0] ?? 'kprobe'
                          const standing = standingByName.get(policy.name)
                          return (
                            <div
                              key={policy.id}
                              className={cx(
                                ROW_GRID,
                                'px-[16px] py-[11px] transition-colors',
                                idx > 0 && 'border-t border-border',
                                selected ? 'bg-surface-raised' : 'hover:bg-surface-sunken',
                              )}
                            >
                              <Rail tone={selected ? 'live' : standing ? 'success' : 'warning'} strong={selected} />
                              <PolicyBlock standing={standing === 'enforcing' ? 'enforcing' : 'watching'} size={26} strokeWidth={1.2} />
                              <button
                                type="button"
                                onClick={() => setSelectedId(policy.id)}
                                aria-pressed={selected}
                                className="flex min-w-0 cursor-pointer flex-col items-start gap-[3px] border-0 bg-transparent p-0 text-left"
                              >
                                <div className="flex flex-wrap items-center gap-[8px]">
                                  <span className="text-[14px] font-semibold leading-[19px] text-ink">{printable(policy.title)}</span>
                                  {standing !== undefined && (
                                    <Tag tone={standing === 'enforcing' ? 'success' : 'live'} filled={standing === 'enforcing'}>
                                      {standing === 'enforcing' ? 'enforcing' : 'active'}
                                    </Tag>
                                  )}
                                  <span className="border border-border bg-surface-sunken px-[6px] py-[1px] font-mono text-code-sm text-ink-muted">
                                    {printable(primaryHook)}
                                    {meta.hooks.length > 1 ? ` +${meta.hooks.length - 1}` : ''}
                                  </span>
                                </div>
                                <span className="line-clamp-1 text-caption text-ink-muted">{printable(policy.summary)}</span>
                              </button>
                              <AppLink
                                href={'/policies/load?catalog=' + encodeURIComponent(policy.id)}
                                aria-label={`Load ${printable(policy.title)} in watch mode`}
                                className="shrink-0 font-mono text-code-sm"
                              >
                                Load
                              </AppLink>
                            </div>
                          )
                        })}
                      </Panel>
                    </section>
                  )
                })}
              </div>

              <CatalogInspector key={activePolicy?.id ?? 'none'} policy={activePolicy} liveStanding={activePolicy ? standingByName.get(activePolicy.name) : undefined} />
            </div>
          )}
        </div>
      )}
    </>
  )
}
