import { cx, Tag } from '@/components/Primitives'

type CellTone = 'good' | 'warn' | 'bad'

interface ComparisonRow {
  capability: string
  ometsuke: string
  cloudEdr: { label: string; tone: CellTone }
  iotAgent: { label: string; tone: CellTone }
  alertScanner: { label: string; tone: CellTone }
}

const ROWS: ComparisonRow[] = [
  {
    capability: '100% self-hosted & air-gap ready',
    ometsuke: 'Yes, zero cloud relay',
    cloudEdr: { label: 'SaaS cloud required', tone: 'bad' },
    iotAgent: { label: 'Vendor portal typical', tone: 'warn' },
    alertScanner: { label: 'Partial, DIY stack', tone: 'warn' },
  },
  {
    capability: 'Servers + Raspberry Pi / ARM64 IoT',
    ometsuke: 'Native x86_64 & ARM64',
    cloudEdr: { label: 'Heavy x86 focus', tone: 'warn' },
    iotAgent: { label: 'Embedded only', tone: 'warn' },
    alertScanner: { label: 'Limited ARM64 edge', tone: 'warn' },
  },
  {
    capability: 'Central Hub offloading for weak hardware',
    ometsuke: 'Built-in outbound Hub',
    cloudEdr: { label: 'Cloud dependent', tone: 'warn' },
    iotAgent: { label: 'Basic alerts only', tone: 'warn' },
    alertScanner: { label: 'Heavy local collector', tone: 'bad' },
  },
  {
    capability: 'Kernel Live + Firewall Live + Memory Forensics',
    ometsuke: 'All 3 in one console',
    cloudEdr: { label: 'Opaque black-box', tone: 'warn' },
    iotAgent: { label: 'Signatures only', tone: 'bad' },
    alertScanner: { label: 'Log alerts only', tone: 'bad' },
  },
  {
    capability: 'AI coding & autonomous agent guardrails',
    ometsuke: 'Native OS boundary',
    cloudEdr: { label: 'Not AI-agent aware', tone: 'bad' },
    iotAgent: { label: 'Not supported', tone: 'bad' },
    alertScanner: { label: 'Manual rules only', tone: 'warn' },
  },
  {
    capability: 'Zero auto-kill & dual human sign-off',
    ometsuke: 'Formally verified gate',
    cloudEdr: { label: 'Auto-kill risk', tone: 'bad' },
    iotAgent: { label: 'Static block rules', tone: 'warn' },
    alertScanner: { label: 'Alert only, no gate', tone: 'warn' },
  },
  {
    capability: 'Post-quantum fleet mesh (0 inbound ports)',
    ometsuke: 'Built-in hybrid PQ',
    cloudEdr: { label: 'Classical TLS only', tone: 'warn' },
    iotAgent: { label: 'Classical TLS only', tone: 'warn' },
    alertScanner: { label: 'Manual transport', tone: 'bad' },
  },
  {
    capability: 'Formal mathematical safety verification',
    ometsuke: '1.9M+ states checked',
    cloudEdr: { label: 'None published', tone: 'bad' },
    iotAgent: { label: 'None published', tone: 'bad' },
    alertScanner: { label: 'None', tone: 'bad' },
  },
  {
    capability: 'NIS2, DORA, EU AI Act, SOC 2 & ISO 27001 proof',
    ometsuke: 'Signed export included',
    cloudEdr: { label: 'Paid add-on tiers', tone: 'warn' },
    iotAgent: { label: 'Not included', tone: 'bad' },
    alertScanner: { label: 'Manual assembly', tone: 'bad' },
  },
]

const OFFERINGS = [
  {
    num: '01',
    title: 'Unified Live Defense',
    kpi: '3 live modules',
    body: 'Kernel Live, Firewall Live per-workload egress control, and read-only Memory Forensics combined in one fast self-hosted console.',
  },
  {
    num: '02',
    title: 'Server-to-IoT Architecture',
    kpi: 'x86_64 + ARM64',
    body: 'Single static binary with central Hub offloading so Raspberry Pi boards, industrial gateways, VPS hosts, and clusters stay protected together.',
  },
  {
    num: '03',
    title: 'AI Guard & Human Control',
    kpi: '0 auto-kills',
    body: 'Stops rogue AI agents and silent exfiltration at the operating system layer while requiring human approval before freezing any process.',
  },
  {
    num: '04',
    title: 'Audit Proof & Guided Pilots',
    kpi: '5 frameworks',
    body: 'Tamper-evident archives, offline bundles, and 14-day guided evaluations so startups and regulated enterprises prove compliance immediately.',
  },
] as const

const SUMMARY_KPIS = [
  { value: '1 binary', label: 'Zero runtime dependencies' },
  { value: '0 ports', label: 'Inbound host exposure' },
  { value: '< 0.3 ms', label: 'Query speed on 300k events' },
  { value: '1.9M+', label: 'Verified safety states' },
  { value: '0', label: 'Unattended auto-kills' },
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
      aria-label="Platform KPIs, competitive comparison, and what Ometsuke offers"
      className="w-full scroll-mt-[56px] border-b border-border bg-bg"
    >
      <div className="w-full space-y-[32px] px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="flex flex-wrap items-end justify-between gap-[16px]">
          <div className="space-y-[8px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="accent">Market Comparison</Tag>
              <Tag tone="live">Verified KPIs</Tag>
              <Tag tone="success">What We Deliver</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              How Ometsuke compares to traditional security tools.
            </h2>
            <p className="m-0 max-w-[84ch] text-[15px] leading-[24px] text-ink-muted">
              Most teams end up choosing between heavy cloud EDR suites that break production, tiny IoT monitors with
              no forensic depth, or noisy alert tools that leave you stitching logs by hand. Ometsuke brings all four
              layers together in one self-hosted platform.
            </p>
          </div>
          <a
            href="#pilot"
            className="inline-flex h-[36px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Start a 14-day evaluation
          </a>
        </div>

        {/* High-signal KPI bar */}
        <div className="grid grid-cols-2 gap-[10px] sm:grid-cols-3 lg:grid-cols-5">
          {SUMMARY_KPIS.map((kpi, idx) => (
            <div
              key={kpi.label}
              className={cx(
                'border border-border bg-surface px-[14px] py-[12px]',
                idx === SUMMARY_KPIS.length - 1 && 'col-span-2 sm:col-span-1',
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
                  Capability &amp; Operational Guarantee
                </th>
                <th scope="col" className="w-[21%] border-x border-live bg-accent-soft px-[16px] py-[12px] text-live">
                  Ometsuke
                </th>
                <th scope="col" className="w-[15%] px-[14px] py-[12px] text-ink-muted">
                  Cloud SaaS EDR / XDR
                </th>
                <th scope="col" className="w-[15%] px-[14px] py-[12px] text-ink-muted">
                  Embedded IoT Micro-Agents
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
