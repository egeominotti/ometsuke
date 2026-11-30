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
      { value: '0', label: 'Secrets leaked' },
      { value: '0 min', label: 'Server downtime' },
      { value: '1 click', label: 'Human freeze decision' },
    ],
    consoleTab: 'kernel',
    cta: 'See Kernel Live in action',
  },
  {
    id: 'edge-iot',
    label: 'Hacked Raspberry Pi / IoT',
    env: 'ARM64 Embedded Gateway',
    tone: 'live',
    headline: 'A field Raspberry Pi or industrial gateway gets compromised remotely.',
    incident:
      'An attacker exploits an exposed service on a low-power ARM64 edge node and launches a hidden reverse shell from temporary storage.',
    withoutOmetsuke:
      'Heavy enterprise security agents cannot run on constrained hardware, leaving remote IoT and embedded Linux gateways blind and unmanaged.',
    withOmetsuke:
      'The lightweight ARM64 agent runs locally with zero inbound ports and offloads heavy analysis to your central Hub. Operators spot the shell immediately and pause the rogue process without bricking the device.',
    kpis: [
      { value: 'ARM64', label: 'Native edge support' },
      { value: 'Offloaded', label: 'Analysis on central Hub' },
      { value: '0', label: 'Inbound ports opened' },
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
      'An intruder abuses a vulnerable package to inject an executable payload straight into process memory and immediately deletes the file on disk.',
    withoutOmetsuke:
      'File scanners see nothing suspicious on disk. If an automated tool kills or reboots the host, volatile forensic evidence disappears forever.',
    withOmetsuke:
      'Memory Forensics surfaces writable and executable memory regions in read-only mode, captures volatile proof safely, and lets your team contain the threat without breaking live customer traffic.',
    kpis: [
      { value: 'Read-only', label: 'Memory inspection' },
      { value: '100%', label: 'Volatile proof preserved' },
      { value: 'Online', label: 'Customer API unaffected' },
    ],
    consoleTab: 'memory',
    cta: 'Try Memory Forensics view',
  },
  {
    id: 'silent-exfil',
    label: 'Silent Data Exfiltration',
    env: 'Regulated Production Fleet',
    tone: 'success',
    headline: 'A background service quietly streams customer data out over HTTPS.',
    incident:
      'A compromised worker process opens an encrypted outbound connection on port 443 to an unfamiliar foreign endpoint and begins exporting records.',
    withoutOmetsuke:
      'Traditional network firewalls only see allowed outbound port 443 traffic and cannot tell which workload opened the connection or why.',
    withOmetsuke:
      'Firewall Live maps every outbound flow directly to the workload behind it, previews blocking impact before enforcing, and saves dual human sign-off for NIS2, DORA, and ISO 27001 audits.',
    kpis: [
      { value: 'Per-app', label: 'Outbound egress map' },
      { value: 'Previewed', label: 'Impact before blocking' },
      { value: 'Signed', label: 'Audit record archived' },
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
