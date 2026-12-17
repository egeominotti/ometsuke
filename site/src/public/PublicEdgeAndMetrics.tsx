import { Link } from 'react-router'
import { Tag } from '@/components/Primitives'

const MEASURED_KPIS = [
  {
    value: '16,244 ev/s',
    label: 'Sustained event ingest',
    detail:
      'Measured on Debian 13 (Linux 6.12) across 300,000 events with 8 concurrent readers, 17.05 ms p99 read, and 22.0 MB peak write-ahead log.',
  },
  {
    value: '0.27 ms',
    label: 'Deep ledger pagination',
    detail:
      'Measured median read of 100 events after skipping 299,000 records on the Linux 6.12 lab host (0.257 ms at newest head).',
  },
  {
    value: '0.12 ms',
    label: 'Audit log seek under ties',
    detail:
      'Measured median read of 128 audit rows across 60,000 records sharing an identical timestamp, avoiding temporary sorts.',
  },
  {
    value: '1,936,802',
    label: 'Formally verified states',
    detail:
      'Exhaustive mathematical verification across 6 core safety specs (dual approval, zero auto-kill, key rotation, audit chain): 0 violations.',
  },
  {
    value: '60 s Deadman',
    label: 'Fail-safe policy rollback',
    detail:
      'Remote fleet agents revert newly enforced rules automatically if Hub heartbeat fails, preventing remote node lockouts.',
  },
  {
    value: 'x86_64 + ARM64',
    label: 'Static Hub offloading',
    detail:
      'Single static Linux binaries with zero C runtime libraries. Edge agents connect outbound only (0 inbound ports) with no local UI or DB.',
  },
] as const

const TARGET_DEVICES = [
  { name: 'Linux Servers & VPS', arch: 'x86_64 / ARM64', mode: 'Kernel 4.19+ / 5.10+' },
  { name: '64-bit ARM Edge & SBCs (e.g. RPi)', arch: 'linux/arm64 static', mode: 'Edge Agent → Hub' },
  { name: 'AI Agent & Dev Workstations', arch: 'Linux hosts / containers', mode: 'OS Boundary + Egress' },
  { name: 'Kubernetes & Air-Gapped Fleets', arch: 'x86_64 / ARM64', mode: '0 Inbound Ports' },
] as const

export function PublicEdgeAndMetrics() {
  return (
    <section
      id="edge-iot"
      aria-label="Embedded Linux, ARM64 hub offloading, and measured lab benchmarks"
      className="w-full scroll-mt-[56px] border-b border-border bg-surface"
    >
      <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="mb-[24px] flex flex-wrap items-end justify-between gap-[16px]">
          <div className="space-y-[8px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="live">ARM64 Edge &amp; Linux</Tag>
              <Tag tone="success">Central Hub Offloading</Tag>
              <Tag tone="warning">Measured Lab Data</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Heavy analysis runs on your Hub, not on constrained Linux edge nodes.
            </h2>
            <p className="m-0 max-w-[82ch] text-[15px] leading-[24px] text-ink-muted">
              Ometsuke compiles natively for 64-bit Linux on x86_64 and ARM64 (kernel 5.10+ on ARM64, including
              64-bit Raspberry Pi boards and industrial gateways). Remote nodes run only the outbound agent while your
              central Hub handles storage, correlation, dashboard rendering, alerts, and human approvals.
            </p>
          </div>
          <Link
            to="/docs/fleet-and-auth"
            className="inline-flex h-[36px] items-center border border-border-strong bg-surface-raised px-[16px] text-body-strong text-ink hover:border-live rounded-sm"
          >
            Read the fleet guide
          </Link>
        </div>

        <div className="grid grid-cols-1 gap-[20px] lg:grid-cols-12">
          {/* Left: Edge-to-Hub offloading */}
          <div className="corner-ticks flex flex-col justify-between border border-border bg-surface-sunken p-[20px] lg:col-span-5">
            <div className="space-y-[14px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border pb-[10px]">
                <span className="font-mono text-label uppercase text-live">EDGE OFFLOADING ARCHITECTURE</span>
                <Tag tone="success">x86_64 + ARM64</Tag>
              </div>

              <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2">
                <div className="border border-border bg-surface p-[14px]">
                  <div className="font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-warning">
                    ON MANAGED EDGE NODE
                  </div>
                  <div className="mt-[4px] text-subtitle text-ink">Outbound Agent Mode</div>
                  <ul className="mt-[8px] mb-0 list-none space-y-[5px] p-0 text-caption text-ink-muted">
                    <li>• Forwards native OS events outbound</li>
                    <li>• 0 inbound ports opened on host</li>
                    <li>• No local web UI or audit DB</li>
                    <li>• 60 s deadman rollback if link drops</li>
                    <li>• Remote actions disabled by default</li>
                  </ul>
                </div>

                <div className="border border-live bg-surface p-[14px]">
                  <div className="font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-live">
                    OFFLOADED TO CENTRAL HUB
                  </div>
                  <div className="mt-[4px] text-subtitle text-ink">Control Plane &amp; Storage</div>
                  <ul className="mt-[8px] mb-0 list-none space-y-[5px] p-0 text-caption text-ink-muted">
                    <li>• Event ledger &amp; rule evaluation</li>
                    <li>• Hash-chained audit log &amp; exports</li>
                    <li>• Web console, Slack, SIEM &amp; PagerDuty</li>
                    <li>• Single or dual human approvals</li>
                    <li>• On-demand live remote inspection</li>
                  </ul>
                </div>
              </div>

              <div className="border border-border bg-surface p-[12px]">
                <div className="mb-[8px] font-mono text-[10px] font-semibold uppercase tracking-[0.06em] text-ink-muted">
                  SUPPORTED 64-BIT LINUX TARGETS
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
              <span>Not for bare-metal microcontrollers (requires 64-bit Linux)</span>
              <span className="text-success">Air-gap compatible</span>
            </div>
          </div>

          {/* Right: 6 Real Measured KPIs */}
          <div className="flex flex-col justify-between gap-[12px] lg:col-span-7">
            <div className="grid flex-1 grid-cols-1 gap-[12px] sm:grid-cols-2 xl:grid-cols-3">
              {MEASURED_KPIS.map((kpi) => (
                <div key={kpi.label} className="flex flex-col justify-between border border-border bg-surface-sunken p-[18px]">
                  <div>
                    <div className="font-mono text-[22px] font-semibold leading-[26px] tabular text-live">{kpi.value}</div>
                    <div className="mt-[6px] text-subtitle text-ink">{kpi.label}</div>
                    <p className="mt-[6px] mb-0 text-caption leading-[19px] text-ink-muted">{kpi.detail}</p>
                  </div>
                </div>
              ))}
            </div>
            <div className="border border-border bg-surface-sunken px-[14px] py-[10px] font-mono text-[11px] text-ink-muted">
              Measured data: throughput and latency come from our Debian 13 (Linux 6.12) lab benchmarks; state count
              comes from exhaustive formal model checking. Reproducible benchmark scripts ship in the open repository.
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
