import { Link } from 'react-router'
import { Tag } from '@/components/Primitives'

const PLATFORM_KPIS = [
  {
    value: 'x86_64 + ARM64',
    label: 'Native static binaries',
    detail: 'Cloud Linux servers, VPS, bare metal, Kubernetes, Raspberry Pi 4/5, and industrial IoT gateways.',
  },
  {
    value: 'Hub Offload',
    label: 'Low-hardware edge mode',
    detail: 'Constrained devices run only the outbound agent. Storage, UI, correlation, and audits stay on your Hub.',
  },
  {
    value: '< 0.3 ms',
    label: 'Ledger query speed',
    detail: 'Measured median pagination read across 300,000 runtime events on commodity Linux hardware.',
  },
  {
    value: '1.9M+ States',
    label: 'Formally verified safety',
    detail: 'Exhaustive mathematical checks across dual approval, zero auto-kill, transport identity, and audit integrity.',
  },
  {
    value: 'Post-Quantum',
    label: 'Encrypted fleet links',
    detail: 'Hybrid quantum-resistant transport and signatures with zero inbound ports opened on remote hosts.',
  },
  {
    value: '0 Auto-Kills',
    label: 'Production safe by design',
    detail: 'Monitor-first rollout with fail-safe rollback so false alarms never crash servers or field devices.',
  },
] as const

const TARGET_DEVICES = [
  { name: 'Raspberry Pi 4 / 5', arch: 'ARM64 Linux', mode: 'Edge Agent → Hub' },
  { name: 'Industrial IoT Gateways', arch: 'ARM64 / x86_64', mode: 'Zero Inbound Ports' },
  { name: 'AI Agent & GPU Hosts', arch: 'Linux Workstations', mode: 'Kernel + Egress Guard' },
  { name: 'Cloud & Bare-Metal Fleets', arch: 'VPS / Kubernetes', mode: 'Multi-Node Hub' },
] as const

export function PublicEdgeAndMetrics() {
  return (
    <section
      id="edge-iot"
      aria-label="Embedded Linux, IoT hub offloading, and verified platform metrics"
      className="w-full scroll-mt-[56px] border-b border-border bg-surface"
    >
      <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="mb-[24px] flex flex-wrap items-end justify-between gap-[16px]">
          <div className="space-y-[8px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="live">Embedded Linux &amp; IoT</Tag>
              <Tag tone="success">Central Hub Offloading</Tag>
              <Tag tone="warning">Verified Metrics</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Runs on Raspberry Pi and IoT edge. Heavy work stays on your server.
            </h2>
            <p className="m-0 max-w-[82ch] text-[15px] leading-[24px] text-ink-muted">
              Low-power ARM64 boards and field gateways do not have spare RAM or disk for a full security console.
              Ometsuke splits the job: the device runs a lean outbound observer while your central Hub handles storage,
              analysis, alerts, and human approvals.
            </p>
          </div>
          <Link
            to="/access"
            className="inline-flex h-[36px] items-center border border-border-strong bg-surface-raised px-[16px] text-body-strong text-ink hover:border-live rounded-sm"
          >
            Request hardware sizing guide
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-[20px] lg:grid-cols-12">
          {/* Left: Edge-to-Hub offloading visual */}
          <div className="corner-ticks flex flex-col justify-between border border-border bg-surface-sunken p-[20px] lg:col-span-5">
            <div className="space-y-[14px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border pb-[10px]">
                <span className="font-mono text-label uppercase text-live">EDGE OFFLOADING ARCHITECTURE</span>
                <Tag tone="success">ARM64 + x86_64</Tag>
              </div>

              <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2">
                <div className="border border-border bg-surface p-[14px]">
                  <div className="font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-warning">
                    ON CONSTRAINED DEVICE
                  </div>
                  <div className="mt-[4px] text-subtitle text-ink">Lightweight Edge Agent</div>
                  <ul className="mt-[8px] mb-0 list-none space-y-[5px] p-0 text-caption text-ink-muted">
                    <li>• Native OS event stream</li>
                    <li>• Outbound encrypted link only</li>
                    <li>• No local web UI or heavy DB</li>
                    <li>• Remote live inspection on demand</li>
                  </ul>
                </div>

                <div className="border border-live bg-surface p-[14px]">
                  <div className="font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-live">
                    OFFLOADED TO CENTRAL HUB
                  </div>
                  <div className="mt-[4px] text-subtitle text-ink">Heavy Security Engine</div>
                  <ul className="mt-[8px] mb-0 list-none space-y-[5px] p-0 text-caption text-ink-muted">
                    <li>• Trigger evaluation &amp; scoring</li>
                    <li>• Tamper-evident audit archive</li>
                    <li>• Live console, Slack &amp; SIEM alerts</li>
                    <li>• Dual approval &amp; compliance export</li>
                  </ul>
                </div>
              </div>

              <div className="border border-border bg-surface p-[12px]">
                <div className="mb-[8px] font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-ink-muted">
                  SUPPORTED TARGET ENVIRONMENTS
                </div>
                <div className="divide-y divide-border">
                  {TARGET_DEVICES.map((d) => (
                    <div key={d.name} className="flex flex-wrap items-center justify-between gap-[8px] py-[7px] first:pt-0 last:pb-0">
                      <span className="text-caption font-semibold text-ink">{d.name}</span>
                      <div className="flex items-center gap-[8px] font-mono text-[11px]">
                        <span className="text-ink-muted">{d.arch}</span>
                        <span className="text-live">{d.mode}</span>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>

            <div className="mt-[14px] flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[12px] font-mono text-[11px] text-ink-muted">
              <span>Zero external cloud dependencies</span>
              <span className="text-success">Works in air-gapped networks</span>
            </div>
          </div>

          {/* Right: 6 Verified Platform KPIs */}
          <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2 lg:col-span-7 xl:grid-cols-3">
            {PLATFORM_KPIS.map((kpi) => (
              <div key={kpi.label} className="flex flex-col justify-between border border-border bg-surface-sunken p-[18px]">
                <div>
                  <div className="font-mono text-[22px] font-semibold leading-[26px] tabular text-live">{kpi.value}</div>
                  <div className="mt-[6px] text-subtitle text-ink">{kpi.label}</div>
                  <p className="mt-[6px] mb-0 text-caption leading-[19px] text-ink-muted">{kpi.detail}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  )
}
