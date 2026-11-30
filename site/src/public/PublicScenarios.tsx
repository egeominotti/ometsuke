import { useState } from 'react'
import { cx, Tag, type TagTone } from '@/components/Primitives'
import type { DashTab } from './PublicDashboardPreview'

interface Scenario {
  id: string
  label: string
  env: string
  tone: TagTone
  headline: string
  incident: string
  withoutOmetsuke: string
  withOmetsuke: string
  kpis: { value: string; label: string }[]
  consoleTab: DashTab
  cta: string
}

const SCENARIOS: Scenario[] = [
  {
    id: 'ai-agent',
    label: 'Runaway AI Agent',
    env: 'Dev Server / AI Coding Host',
    tone: 'critical',
    headline: 'An AI coding assistant gets tricked into exfiltrating production secrets.',
    incident:
      'A prompt hidden inside a dependency or ticket instructs an autonomous agent to read local .env files and SSH keys, then upload them to an external server.',
    withoutOmetsuke:
      'Application logs look normal because the agent already has shell access. Secrets leave the machine silently before anyone notices.',
    withOmetsuke:
      'Kernel Live traces the exact command chain back to the agent, Firewall Live flags the unknown destination in real time, and an engineer freezes the process with one click while the server stays online.',
    kpis: [
      { value: 'OS layer', label: 'Process lineage traced' },
      { value: 'Monitor first', label: 'No surprise auto-kill' },
      { value: 'Human gate', label: 'Explicit freeze sign-off' },
    ],
    consoleTab: 'kernel',
    cta: 'See Kernel Live in action',
  },
  {
    id: 'edge-iot',
    label: 'Compromised ARM64 Edge Node',
    env: '64-bit ARM Linux Gateway / SBC',
    tone: 'live',
    headline: 'A remote 64-bit ARM edge gateway or Linux board gets compromised.',
    incident:
      'An attacker exploits an exposed service on a remote ARM64 Linux gateway (such as a 64-bit Raspberry Pi or industrial box) and launches a reverse shell from temporary storage.',
    withoutOmetsuke:
      'Running a full security console and database locally overloads low-power boards, so field Linux devices often run with zero runtime visibility.',
    withOmetsuke:
      'The static linux/arm64 agent streams telemetry outbound to your central Hub with zero inbound ports and no local database. If Hub contact drops during enforcement, the 60-second deadman timer rolls policies back automatically.',
    kpis: [
      { value: 'linux/arm64', label: 'Static binary, zero C deps' },
      { value: '60 s deadman', label: 'Auto-rollback on link loss' },
      { value: '0 ports', label: 'Outbound-only PQ tunnel' },
    ],
    consoleTab: 'fleet',
    cta: 'Inspect edge node in Fleet view',
  },
  {
    id: 'fileless-ram',
    label: 'Fileless Memory Attack',
    env: 'Production Web / API Server',
    tone: 'warning',
    headline: 'Malicious code runs purely in RAM and erases itself from disk.',
    incident:
      'An intruder abuses a vulnerable package to execute a payload in process memory and immediately deletes the binary on disk.',
    withoutOmetsuke:
      'Disk-only scanners see nothing suspicious. If an automated tool kills or reboots the host, volatile forensic evidence is lost.',
    withOmetsuke:
      'Memory Forensics surfaces writable and executable memory regions in read-only mode so your team inspects live evidence safely, with remote kill disabled by default unless explicitly opted in and approved.',
    kpis: [
      { value: 'Read-only', label: 'Non-destructive RAM scan' },
      { value: 'Opt-in only', label: 'Remote kill off by default' },
      { value: 'Audit logged', label: 'Evidence preserved before action' },
    ],
    consoleTab: 'memory',
    cta: 'Try Memory Forensics view',
  },
  {
    id: 'silent-exfil',
    label: 'Silent Data Exfiltration',
    env: 'Regulated Production Fleet',
    tone: 'success',
    headline: 'A background service quietly streams data out over HTTPS.',
    incident:
      'A compromised worker process opens an encrypted outbound connection on port 443 to an unfamiliar endpoint and starts transferring records.',
    withoutOmetsuke:
      'Traditional port firewalls only see allowed outbound port 443 traffic and cannot attribute the flow to the exact process behind it.',
    withOmetsuke:
      'Firewall Live maps outbound flows to the originating workload, previews impact before enforcing, and records dual human sign-off in a hash-chained archive for NIS2, DORA, and ISO 27001 audits.',
    kpis: [
      { value: 'Per-workload', label: 'Process-attributed egress' },
      { value: 'Previewed', label: 'Impact check before enforce' },
      { value: 'Hash-chained', label: 'Tamper-evident audit record' },
    ],
    consoleTab: 'firewall',
    cta: 'Open Firewall Live view',
  },
]

export function PublicScenarios({ onSelectConsoleTab }: { onSelectConsoleTab: (tab: DashTab) => void }) {
  const [activeId, setActiveId] = useState(SCENARIOS[0].id)
  const active = SCENARIOS.find((s) => s.id === activeId) ?? SCENARIOS[0]

  return (
    <section
      id="scenarios"
      aria-label="Real-world attack scenarios"
      className="w-full scroll-mt-[56px] border-b border-border bg-bg"
    >
      <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="mb-[20px] flex flex-wrap items-end justify-between gap-[14px]">
          <div className="space-y-[8px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="critical">Real-World Scenarios</Tag>
              <Tag tone="live">Plain-English Breakdown</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              What actually happens when something goes wrong.
            </h2>
            <p className="m-0 max-w-[82ch] text-[15px] leading-[24px] text-ink-muted">
              No abstract jargon. Pick a real production incident below to see what traditional tools miss and how
              Ometsuke stops the threat without taking your systems offline.
            </p>
          </div>
          <button
            type="button"
            onClick={() => onSelectConsoleTab(active.consoleTab)}
            className="inline-flex h-[36px] items-center border-0 bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            {active.cta} →
          </button>
        </div>

        <div className="mb-[16px] grid grid-cols-1 gap-[8px] sm:grid-cols-2 xl:grid-cols-4" role="tablist" aria-label="Real-world scenarios">
          {SCENARIOS.map((item, idx) => {
            const selected = item.id === activeId
            return (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={selected}
                onClick={() => setActiveId(item.id)}
                className={cx(
                  'border px-[14px] py-[12px] text-left transition-colors',
                  selected ? 'border-live bg-surface-raised' : 'border-border bg-surface hover:border-border-strong',
                )}
              >
                <div className="flex items-center justify-between gap-[6px]">
                  <span className="font-mono text-[11px] font-semibold text-live">0{idx + 1}</span>
                  <Tag tone={item.tone}>{selected ? 'Active' : 'Scenario'}</Tag>
                </div>
                <div className="mt-[6px] text-subtitle text-ink">{item.label}</div>
                <div className="mt-[2px] font-mono text-[11px] text-ink-muted">{item.env}</div>
              </button>
            )
          })}
        </div>

        <div className="corner-ticks border border-border bg-surface p-[22px] lg:p-[28px]">
          <div className="mb-[18px] flex flex-wrap items-center justify-between gap-[10px] border-b border-border pb-[14px]">
            <div>
              <div className="font-mono text-label uppercase text-live">{active.env}</div>
              <h3 className="mt-[4px] mb-0 font-display text-[22px] font-medium leading-[28px] text-ink lg:text-[26px] lg:leading-[32px]">
                {active.headline}
              </h3>
            </div>
            <Tag tone={active.tone}>{active.label}</Tag>
          </div>

          <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-3">
            <div className="border border-border bg-surface-sunken p-[16px]">
              <div className="font-mono text-label uppercase text-warning">01 / The Incident</div>
              <p className="mt-[8px] mb-0 text-body leading-[22px] text-ink">{active.incident}</p>
            </div>
            <div className="border border-danger bg-danger-soft p-[16px]">
              <div className="font-mono text-label uppercase text-danger">02 / Without Ometsuke</div>
              <p className="mt-[8px] mb-0 text-body leading-[22px] text-ink">{active.withoutOmetsuke}</p>
            </div>
            <div className="border border-success bg-success-soft p-[16px]">
              <div className="font-mono text-label uppercase text-success">03 / With Ometsuke</div>
              <p className="mt-[8px] mb-0 text-body leading-[22px] text-ink">{active.withOmetsuke}</p>
            </div>
          </div>

          <div className="mt-[16px] flex flex-wrap items-center justify-between gap-[14px] border-t border-border pt-[16px]">
            <div className="grid flex-1 grid-cols-1 gap-[10px] sm:grid-cols-3">
              {active.kpis.map((kpi) => (
                <div key={kpi.label} className="border border-border bg-surface-sunken px-[14px] py-[10px]">
                  <div className="font-mono text-[18px] font-semibold leading-[22px] tabular text-ink">{kpi.value}</div>
                  <div className="mt-[2px] text-caption text-ink-muted">{kpi.label}</div>
                </div>
              ))}
            </div>
            <button
              type="button"
              onClick={() => onSelectConsoleTab(active.consoleTab)}
              className="inline-flex h-[40px] shrink-0 items-center border border-border-strong bg-surface-raised px-[16px] text-body-strong text-ink hover:border-live rounded-sm"
            >
              {active.cta} →
            </button>
          </div>
        </div>
      </div>
    </section>
  )
}
