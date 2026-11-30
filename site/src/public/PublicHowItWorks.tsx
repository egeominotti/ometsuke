import { Tag, type TagTone } from '@/components/Primitives'
import type { DashTab } from './PublicDashboardPreview'

const WORKFLOW_STEPS: { num: string; phase: string; tone: TagTone; title: string; body: string }[] = [
  {
    num: '01',
    phase: 'Observe',
    tone: 'live',
    title: 'Continuous operating system visibility',
    body: 'Ometsuke monitors process execution, credential access, memory regions, and outbound traffic directly on your Linux hosts, covering servers, containers, and AI coding agents.',
  },
  {
    num: '02',
    phase: 'Evaluate',
    tone: 'info',
    title: 'Clear incident context without disruption',
    body: 'Anomalous runtime sequences are correlated across your hosts and presented as structured incidents with clear risk context while keeping production services running.',
  },
  {
    num: '03',
    phase: 'Approve',
    tone: 'warning',
    title: 'Verified human authorization',
    body: 'High-impact containment and enforcement changes wait for explicit human sign-off, supporting fast single-operator approval for small teams or dual approval for regulated organizations.',
  },
  {
    num: '04',
    phase: 'Prove',
    tone: 'success',
    title: 'Tamper-evident compliance records',
    body: 'Every runtime alert, operator review, and approved action is chained into a verifiable audit archive ready for internal governance and external regulatory audits.',
  },
]

const CAPABILITIES: {
  tag: string
  tone: TagTone
  title: string
  body: string
  cta: string
  tab: DashTab
}[] = [
  {
    tag: 'Kernel Live',
    tone: 'live',
    title: 'Watch user space meet the operating system live',
    body: 'Follow live process launches, privilege transitions, and AI agent shells directly across the operating system boundary without trusting user-space wrappers.',
    cta: 'Open Kernel Live view',
    tab: 'kernel',
  },
  {
    tag: 'Firewall Live',
    tone: 'warning',
    title: 'Per-workload outbound egress control',
    body: 'See every outbound connection mapped back to the exact application or AI tool that opened it. Stage egress restrictions with impact preview before blocking.',
    cta: 'Open Firewall Live view',
    tab: 'firewall',
  },
  {
    tag: 'Memory Forensics',
    tone: 'critical',
    title: 'Read-only process memory inspection',
    body: 'Surface writable and executable in-memory payloads and deleted on-disk executables without altering live application memory or crashing critical workloads.',
    cta: 'Open Memory Forensics',
    tab: 'memory',
  },
  {
    tag: 'Human Approvals',
    tone: 'success',
    title: 'Freeze threats safely with zero auto-kill',
    body: 'Pause suspicious processes in memory to preserve volatile evidence after explicit human sign-off, keeping small teams and large fleets safe from automated lockouts.',
    cta: 'Open Approval Desk',
    tab: 'approvals',
  },
]

export function PublicHowItWorks({ onSelectConsoleTab }: { onSelectConsoleTab: (tab: DashTab) => void }) {
  return (
    <section id="how-it-works" aria-label="How Ometsuke works and live telemetry modules" className="w-full border-b border-border bg-bg">
      <div className="w-full space-y-[44px] px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="space-y-[20px]">
          <div className="flex flex-wrap items-end justify-between gap-[16px]">
            <div className="space-y-[8px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone="live">How It Works</Tag>
                <Tag tone="success">Monitor First</Tag>
              </div>
              <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
                How Ometsuke protects production in four steps.
              </h2>
              <p className="m-0 max-w-[78ch] text-[15px] leading-[24px] text-ink-muted">
                Every stage separates observation from enforcement so security teams gain immediate visibility while
                operations teams retain full control over production availability.
              </p>
            </div>
            <button
              type="button"
              onClick={() => onSelectConsoleTab('fleet')}
              className="inline-flex h-[36px] items-center border border-border-strong bg-surface px-[16px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
            >
              Try the live dashboard
            </button>
          </div>

          <div className="grid grid-cols-1 gap-[14px] md:grid-cols-2 xl:grid-cols-4">
            {WORKFLOW_STEPS.map((step) => (
              <div key={step.num} className="corner-ticks flex flex-col justify-between border border-border bg-surface p-[20px]">
                <div className="space-y-[10px]">
                  <div className="flex items-center justify-between gap-[8px]">
                    <span className="font-mono text-[22px] font-medium text-live">{step.num}</span>
                    <Tag tone={step.tone}>{step.phase}</Tag>
                  </div>
                  <h3 className="m-0 text-title font-semibold text-ink">{step.title}</h3>
                  <p className="m-0 text-body leading-[22px] text-ink-muted">{step.body}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div id="capabilities" className="space-y-[16px] border-t border-border pt-[36px]">
          <div className="flex flex-wrap items-end justify-between gap-[12px]">
            <div className="space-y-[6px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone="accent">Live Telemetry Modules</Tag>
                <Tag tone="live">Kernel Live</Tag>
                <Tag tone="warning">Firewall Live</Tag>
                <Tag tone="critical">Memory Forensics</Tag>
              </div>
              <h2 className="m-0 font-display text-[24px] font-medium leading-[30px] text-ink lg:text-[28px] lg:leading-[34px]">
                Kernel Live, Firewall Live, and Memory Forensics in one console.
              </h2>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-[14px] md:grid-cols-2 xl:grid-cols-4">
            {CAPABILITIES.map((cap) => (
              <div key={cap.title} className="flex flex-col justify-between border border-border bg-surface p-[20px]">
                <div>
                  <div className="mb-[10px]">
                    <Tag tone={cap.tone}>{cap.tag}</Tag>
                  </div>
                  <h3 className="m-0 text-subtitle font-semibold text-ink">{cap.title}</h3>
                  <p className="mt-[8px] mb-0 text-body leading-[22px] text-ink-muted">{cap.body}</p>
                </div>
                <div className="mt-[16px] border-t border-border pt-[12px]">
                  <button
                    type="button"
                    onClick={() => onSelectConsoleTab(cap.tab)}
                    className="border-0 bg-transparent p-0 font-mono text-label uppercase tracking-[0.06em] text-link hover:text-ink"
                  >
                    {cap.cta} →
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  )
}
