import { useState } from 'react'
import { Link } from 'react-router'
import { cx, Tag } from '@/components/Primitives'
import { demoUrl } from '@/data/content'

interface BuyerTrack {
  id: string
  role: string
  focus: string
  headline: string
  challenge: string
  approach: string
  metrics: { value: string; label: string }[]
  deliverables: string[]
}

const TRACKS: BuyerTrack[] = [
  {
    id: 'small-teams',
    role: 'Small Teams & Startups',
    focus: '1 to 25 Servers, Fast Setup',
    headline: 'Protect production servers and AI coding agents without hiring a security operations team.',
    challenge:
      'Small engineering teams ship fast with Linux VPS hosts, containers, and AI coding assistants. Enterprise security suites are too complex, too expensive, and slow to deploy.',
    approach:
      'Ometsuke installs as a single self-hosted binary in minutes, shows plain-English alerts from day one, and never breaks production automatically.',
    metrics: [
      { value: '1+', label: 'Servers to start' },
      { value: 'Minutes', label: 'To first visibility' },
      { value: '0', label: 'Cloud SaaS lock-in' },
    ],
    deliverables: [
      'Clean web dashboard showing live host health, AI agent activity, and clear alerts',
      'Instant notifications when a tool reads credentials or opens unexpected connections',
      'Safe observation-first mode with one-click human approval before blocking anything',
    ],
  },
  {
    id: 'edge-iot',
    role: 'Embedded & IoT Edge',
    focus: 'Raspberry Pi, ARM64 & Field Nodes',
    headline: 'Protect low-power Linux boards by offloading heavy analysis to your central Hub.',
    challenge:
      'Raspberry Pi devices, industrial gateways, and remote Linux appliances lack spare RAM or CPU for heavy security stacks, yet sit outside traditional office firewalls.',
    approach:
      'Ometsuke ships a native static ARM64 binary with an outbound-only agent. Trigger evaluation, console UI, audit storage, and alerts run off-device on your central Hub.',
    metrics: [
      { value: 'ARM64', label: 'Native Linux build' },
      { value: 'Hub', label: 'Offloaded analytics' },
      { value: '0', label: 'Inbound device ports' },
    ],
    deliverables: [
      'Single static Linux ARM64 and x86_64 binary with zero runtime library dependencies',
      'On-demand remote Kernel Live, Firewall Live, and Memory Forensics over outbound tunnels',
      'Safe non-destructive freeze so field gateways never get bricked by false alarms',
    ],
  },
  {
    id: 'platform',
    role: 'Platform & DevOps',
    focus: 'Availability and Fleet Safety',
    headline: 'Deploy runtime security across Linux fleets without risking service lockouts.',
    challenge:
      'Traditional security agents open inbound management ports, depend on fragile system extensions, or disrupt critical services during policy rollouts.',
    approach:
      'Managed servers connect outbound only over encrypted channels. Every policy starts in observation mode, estimates impact before enforcement, and reverts automatically if control connectivity drops.',
    metrics: [
      { value: '0', label: 'Inbound host ports' },
      { value: 'Monitor', label: 'Default rollout mode' },
      { value: 'Auto', label: 'Fail-safe rollback' },
    ],
    deliverables: [
      'Lightweight Linux agent supporting bare metal, virtual machines, and Kubernetes',
      'Pre-enforcement impact preview flagging core system service hazards',
      'Offline deployment bundles for restricted and air-gapped networks',
    ],
  },
  {
    id: 'ciso',
    role: 'Security & Compliance',
    focus: 'Audit Evidence and Sovereignty',
    headline: 'Keep runtime telemetry inside your infrastructure and prove control to auditors.',
    challenge:
      'Regulated organizations must show human oversight, cryptographic log integrity, and post-quantum readiness without shipping host telemetry to external cloud vendors.',
    approach:
      'Ometsuke runs inside your own environment, signs compliance evidence cryptographically, and records every dual approval in a tamper-evident archive.',
    metrics: [
      { value: '5', label: 'Frameworks supported' },
      { value: 'Dual', label: 'Operator sign-off' },
      { value: '0', label: 'External telemetry calls' },
    ],
    deliverables: [
      'Continuous posture evidence for NIS2, DORA, EU AI Act, SOC 2, and ISO 27001',
      'Tamper-evident audit archives compatible with immutable object storage',
      'Verified two-person sign-off before any production enforcement change',
    ],
  },
]

export function PublicBuyers() {
  const [activeId, setActiveId] = useState(TRACKS[0].id)
  const active = TRACKS.find((t) => t.id === activeId) ?? TRACKS[0]

  return (
    <section aria-label="Business outcomes by team size and role" className="w-full border-b border-border bg-bg">
      <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="mb-[20px] flex flex-wrap items-end justify-between gap-[14px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="accent">Built for Every Scale</Tag>
              <Tag tone="live">Startups to Enterprises</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Simple enough for a startup. Rigorous enough for regulated fleets.
            </h2>
            <p className="m-0 max-w-[80ch] text-[15px] leading-[24px] text-ink-muted">
              Select your team profile to see how Ometsuke fits your infrastructure without unnecessary complexity.
            </p>
          </div>
          <a
            href={demoUrl()}
            className="inline-flex h-[36px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Open the live demo
          </a>
        </div>

        <div className="mb-[16px] grid grid-cols-1 gap-[8px] sm:grid-cols-2 xl:grid-cols-4" role="tablist" aria-label="Team profiles">
          {TRACKS.map((track) => {
            const selected = track.id === activeId
            return (
              <button
                key={track.id}
                type="button"
                role="tab"
                aria-selected={selected}
                onClick={() => setActiveId(track.id)}
                className={cx(
                  'border px-[16px] py-[12px] text-left transition-colors',
                  selected ? 'border-live bg-surface-raised' : 'border-border bg-surface hover:border-border-strong',
                )}
              >
                <div className="flex items-center justify-between gap-[6px]">
                  <span className="text-subtitle text-ink">{track.role}</span>
                  <span className="font-mono text-[10px] uppercase text-live">{selected ? 'SELECTED' : 'VIEW'}</span>
                </div>
                <div className="mt-[2px] font-mono text-[11px] text-ink-muted">{track.focus}</div>
              </button>
            )
          })}
        </div>

        <div className="corner-ticks grid w-full grid-cols-1 gap-[18px] border border-border bg-surface p-[22px] lg:grid-cols-12 lg:p-[28px]">
          <div className="flex flex-col justify-between gap-[16px] lg:col-span-7">
            <div className="space-y-[12px]">
              <div className="font-mono text-label uppercase text-live">{active.role}</div>
              <h3 className="m-0 font-display text-[24px] font-medium leading-[30px] text-ink">{active.headline}</h3>
              <div className="grid grid-cols-1 gap-[12px] sm:grid-cols-2">
                <div className="border border-border bg-surface-sunken p-[14px]">
                  <div className="font-mono text-label uppercase text-danger">Challenge</div>
                  <p className="mt-[6px] mb-0 text-body leading-[21px] text-ink-muted">{active.challenge}</p>
                </div>
                <div className="border border-border bg-surface-sunken p-[14px]">
                  <div className="font-mono text-label uppercase text-success">Approach</div>
                  <p className="mt-[6px] mb-0 text-body leading-[21px] text-ink-muted">{active.approach}</p>
                </div>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-[10px]">
              {active.metrics.map((m) => (
                <div key={m.label} className="border border-border bg-surface-sunken px-[12px] py-[10px]">
                  <div className="font-mono text-[22px] font-semibold leading-[26px] tabular text-live">{m.value}</div>
                  <div className="mt-[2px] text-caption text-ink-muted">{m.label}</div>
                </div>
              ))}
            </div>
          </div>

          <div className="flex flex-col justify-between border border-border bg-surface-sunken p-[20px] lg:col-span-5">
            <div>
              <div className="mb-[12px] font-mono text-label uppercase text-ink-muted">What you get</div>
              <ul className="m-0 list-none space-y-[10px] p-0">
                {active.deliverables.map((item) => (
                  <li key={item} className="flex items-start gap-[10px] text-body leading-[21px] text-ink">
                    <span aria-hidden="true" className="mt-[1px] font-mono text-success">✓</span>
                    <span>{item}</span>
                  </li>
                ))}
              </ul>
            </div>

            <div className="mt-[18px] flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[14px]">
              <span className="font-mono text-[11px] text-ink-muted">Scales from 1 host to global fleets</span>
              <Link
                to="/docs/installation"
                className="inline-flex h-[34px] items-center border border-border-strong bg-surface px-[14px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
              >
                Install
              </Link>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
