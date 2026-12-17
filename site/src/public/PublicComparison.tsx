import { Link } from 'react-router'
import { cx, Tag } from '@/components/Primitives'

type CellTone = 'good' | 'warn' | 'muted'

interface ComparisonRow {
  capability: string
  ometsuke: string
  cloudEdr: { label: string; tone: CellTone }
  iotAgent: { label: string; tone: CellTone }
  alertScanner: { label: string; tone: CellTone }
}

const ROWS: ComparisonRow[] = [
  {
    capability: 'Deployment sovereignty & air-gap support',
    ometsuke: '100% self-hosted binary',
    cloudEdr: { label: 'Vendor cloud required', tone: 'muted' },
    iotAgent: { label: 'Often vendor cloud', tone: 'warn' },
    alertScanner: { label: 'Self-hosted, DIY stack', tone: 'warn' },
  },
  {
    capability: 'Target hardware scope',
    ometsuke: '64-bit Linux x86_64 & ARM64',
    cloudEdr: { label: 'Servers & endpoints', tone: 'good' },
    iotAgent: { label: 'Tiny RTOS / MCU focus', tone: 'good' },
    alertScanner: { label: 'Mainly x86_64 / K8s', tone: 'warn' },
  },
  {
    capability: 'Central Hub offloading for remote edge nodes',
    ometsuke: 'Built-in outbound Hub',
    cloudEdr: { label: 'Vendor SaaS relay', tone: 'warn' },
    iotAgent: { label: 'Telemetry push only', tone: 'warn' },
    alertScanner: { label: 'External SIEM needed', tone: 'muted' },
  },
  {
    capability: 'Live telemetry + egress firewall + read-only RAM scan',
    ometsuke: 'All 3 in one console',
    cloudEdr: { label: 'Closed telemetry model', tone: 'warn' },
    iotAgent: { label: 'Signature rules only', tone: 'muted' },
    alertScanner: { label: 'Event alerts only', tone: 'muted' },
  },
  {
    capability: 'AI coding & autonomous agent guardrails',
    ometsuke: 'Native OS boundary',
    cloudEdr: { label: 'Generic process rules', tone: 'warn' },
    iotAgent: { label: 'Not designed for AI', tone: 'muted' },
    alertScanner: { label: 'Custom rules required', tone: 'warn' },
  },
  {
    capability: 'Human approval gate & fail-safe rollback',
    ometsuke: 'Dual sign-off + 60 s rollback',
    cloudEdr: { label: 'Auto-quarantine common', tone: 'warn' },
    iotAgent: { label: 'Static block policies', tone: 'warn' },
    alertScanner: { label: 'Alert only, no gate', tone: 'muted' },
  },
  {
    capability: 'Post-quantum fleet transport (0 inbound ports)',
    ometsuke: 'Hybrid PQ outbound tunnel',
    cloudEdr: { label: 'Classical TLS typical', tone: 'warn' },
    iotAgent: { label: 'Classical TLS typical', tone: 'warn' },
    alertScanner: { label: 'Manual transport setup', tone: 'muted' },
  },
  {
    capability: 'Public formal mathematical safety verification',
    ometsuke: '1,936,802 states (0 errors)',
    cloudEdr: { label: 'Not typically published', tone: 'muted' },
    iotAgent: { label: 'Not typically published', tone: 'muted' },
    alertScanner: { label: 'None', tone: 'muted' },
  },
  {
    capability: 'NIS2, DORA, EU AI Act, SOC 2 & ISO 27001 evidence',
    ometsuke: 'Hash-chained export built in',
    cloudEdr: { label: 'Usually add-on tiers', tone: 'warn' },
    iotAgent: { label: 'Outside scope', tone: 'muted' },
    alertScanner: { label: 'Manual log assembly', tone: 'muted' },
  },
]

const OFFERINGS = [
  {
    num: '01',
    title: 'Unified Live Defense',
    kpi: '3 live modules',
    body: 'Kernel Live, Firewall Live per-workload egress control, and read-only Memory Forensics combined in one self-hosted console.',
  },
  {
    num: '02',
    title: 'Server-to-Edge Hub Mesh',
    kpi: 'x86_64 + ARM64',
    body: 'Static 64-bit Linux binaries with outbound-only Hub offloading and 60-second deadman rollback for servers, containers, and ARM64 edge boards.',
  },
  {
    num: '03',
    title: 'AI Guard & Human Control',
    kpi: '0 auto-kills',
    body: 'Monitors autonomous agents at the operating system boundary with remote kill disabled by default and human sign-off required before containment.',
  },
  {
    num: '04',
    title: 'Signed Compliance Evidence',
    kpi: '5 frameworks',
    body: 'Hash-chained audit archives, offline deployment bundles, and reproducible benchmark proofs you can rerun from the open repository.',
  },
] as const

const MEASURED_SUMMARY = [
  { value: '16,244 ev/s', label: 'Measured ingest (8 readers)' },
  { value: '0.27 ms', label: 'Median read at 299k depth' },
  { value: '1,936,802', label: 'Verified safety states (0 errors)' },
  { value: '60 s', label: 'Deadman auto-rollback timer' },
  { value: '0', label: 'Inbound ports & auto-kills' },
] as const

function cellStyle(tone: CellTone): string {
  if (tone === 'good') return 'text-success'
  if (tone === 'warn') return 'text-warning'
  return 'text-ink-muted'
}

export function PublicComparison() {
  return (
    <section
      id="compare"
      aria-label="Measured platform KPIs, architecture comparison, and deliverables"
      className="w-full scroll-mt-[56px] border-b border-border bg-bg"
    >
      <div className="w-full space-y-[32px] px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="flex flex-wrap items-end justify-between gap-[16px]">
          <div className="space-y-[8px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="accent">Architecture Comparison</Tag>
              <Tag tone="live">Measured KPIs</Tag>
              <Tag tone="success">What We Deliver</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Where Ometsuke fits compared to other security categories.
            </h2>
            <p className="m-0 max-w-[84ch] text-[15px] leading-[24px] text-ink-muted">
              Every tool category makes real trade-offs. Embedded micro-agents target tiny microcontrollers; cloud EDR
              relies on external SaaS consoles; alert scanners leave enforcement and governance to external stacks.
              Ometsuke focuses specifically on self-hosted 64-bit Linux servers, ARM64 edge nodes, and AI agents.
            </p>
          </div>
          <Link
            to="/docs/architecture/quality"
            className="inline-flex h-[36px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Reproduce the benchmarks
          </Link>
        </div>

        {/* Measured KPI bar */}
        <div className="grid grid-cols-2 gap-[10px] sm:grid-cols-3 lg:grid-cols-5">
          {MEASURED_SUMMARY.map((kpi, idx) => (
            <div
              key={kpi.label}
              className={cx(
                'border border-border bg-surface px-[14px] py-[12px]',
                idx === MEASURED_SUMMARY.length - 1 && 'col-span-2 sm:col-span-1',
              )}
            >
              <div className="font-mono text-[20px] font-semibold leading-[24px] tabular text-live">{kpi.value}</div>
              <div className="mt-[3px] text-caption text-ink-muted">{kpi.label}</div>
            </div>
          ))}
        </div>

        {/* Comparison matrix */}
        <div className="corner-ticks overflow-x-auto border border-border bg-surface">
          <div className="border-b border-border bg-surface-sunken px-[14px] py-[6px] font-mono text-[10px] uppercase tracking-[0.06em] text-ink-muted md:hidden">
            Swipe horizontally to compare all columns →
          </div>
          <table className="w-full min-w-[760px] border-collapse text-left">
            <thead>
              <tr className="border-b border-border bg-surface-sunken font-mono text-[11px] uppercase tracking-[0.06em]">
                <th scope="col" className="w-[34%] px-[16px] py-[12px] text-ink-muted">
                  Capability &amp; Architectural Trade-Off
                </th>
                <th scope="col" className="w-[21%] border-x border-live bg-accent-soft px-[16px] py-[12px] text-live">
                  Ometsuke
                </th>
                <th scope="col" className="w-[15%] px-[14px] py-[12px] text-ink-muted">
                  Cloud SaaS EDR / XDR
                </th>
                <th scope="col" className="w-[15%] px-[14px] py-[12px] text-ink-muted">
                  Embedded MCU Agents
                </th>
                <th scope="col" className="w-[15%] px-[14px] py-[12px] text-ink-muted">
                  Alert-Only Scanners
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border text-body">
              {ROWS.map((row) => (
                <tr key={row.capability} className="hover:bg-accent-soft">
                  <th scope="row" className="px-[16px] py-[12px] text-body-strong font-semibold text-ink">
                    {row.capability}
                  </th>
                  <td className="border-x border-live bg-success-soft px-[16px] py-[12px] font-mono text-caption font-semibold text-success">
                    ✓ {row.ometsuke}
                  </td>
                  <td className={cx('px-[14px] py-[12px] font-mono text-caption', cellStyle(row.cloudEdr.tone))}>
                    {row.cloudEdr.label}
                  </td>
                  <td className={cx('px-[14px] py-[12px] font-mono text-caption', cellStyle(row.iotAgent.tone))}>
                    {row.iotAgent.label}
                  </td>
                  <td className={cx('px-[14px] py-[12px] font-mono text-caption', cellStyle(row.alertScanner.tone))}>
                    {row.alertScanner.label}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* What we offer out of the box */}
        <div className="space-y-[14px]">
          <div className="font-mono text-label uppercase text-ink-muted">What Ometsuke Delivers Out of the Box</div>
          <div className="grid grid-cols-1 gap-[14px] md:grid-cols-2 xl:grid-cols-4">
            {OFFERINGS.map((item) => (
              <div key={item.num} className="flex flex-col justify-between border border-border bg-surface p-[20px]">
                <div>
                  <div className="flex items-center justify-between gap-[8px]">
                    <span className="font-mono text-[20px] font-medium text-live">{item.num}</span>
                    <Tag tone="info">{item.kpi}</Tag>
                  </div>
                  <h3 className="mt-[10px] mb-0 text-title font-semibold text-ink">{item.title}</h3>
                  <p className="mt-[8px] mb-0 text-body leading-[22px] text-ink-muted">{item.body}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  )
}
