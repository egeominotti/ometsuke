import { useState } from 'react'
import { Link } from 'react-router'
import { cx, Tag } from '@/components/Primitives'

interface Framework {
  id: string
  name: string
  scope: string
  summary: string
  pillars: { area: string; detail: string }[]
}

const FRAMEWORKS: Framework[] = [
  {
    id: 'nis2',
    name: 'EU NIS2',
    scope: 'Risk Management and Incident Evidence',
    summary:
      'Provides continuous Linux runtime monitoring, preserved forensic state, modern post-quantum transport, and tamper-evident timelines for regulatory reporting.',
    pillars: [
      { area: 'Runtime Monitoring', detail: 'Continuous operating system visibility across critical hosts and container workloads.' },
      { area: 'Incident Preservation', detail: 'Non-destructive process freeze and structured incident timelines for rapid review.' },
      { area: 'Cryptographic Hygiene', detail: 'Post-quantum fleet encryption with strict identity rotation and revocation.' },
    ],
  },
  {
    id: 'dora',
    name: 'EU DORA',
    scope: 'Operational Resilience and Change Safety',
    summary:
      'Protects production continuity with pre-enforcement impact analysis, automatic rollback on connectivity loss, and verifiable dual-person approvals.',
    pillars: [
      { area: 'Lockout Prevention', detail: 'Impact review checks core system services before any rule enforces.' },
      { area: 'Lateral Movement', detail: 'Cross-host correlation surfaces suspicious movement across infrastructure tiers.' },
      { area: 'Immutable Records', detail: 'Hash-chained audit archives support offline integrity verification.' },
    ],
  },
  {
    id: 'ai-act',
    name: 'EU AI Act',
    scope: 'Human Oversight for Autonomous Systems',
    summary:
      'Maintains verifiable human authority over AI agents running on production hosts so no autonomous model can trigger unapproved containment.',
    pillars: [
      { area: 'Human Authority', detail: 'Dual human sign-off gates every high-impact enforcement transition.' },
      { area: 'Traceable Decisions', detail: 'Every review, proposal, and approval is recorded in an immutable chain.' },
      { area: 'Injection Resilience', detail: 'Operating system observation works independently from prompt-level text filters.' },
    ],
  },
  {
    id: 'soc2',
    name: 'SOC 2 Type II',
    scope: 'Logical Access and System Operations',
    summary:
      'Supports separation of duties, cluster-scoped access isolation, and continuous anomaly visibility across multi-team Linux environments.',
    pillars: [
      { area: 'Tenant Isolation', detail: 'Role and cluster scoping separates teams across shared control planes.' },
      { area: 'Change Governance', detail: 'Observation-first rollouts with signed operator authorization.' },
      { area: 'Continuous Posture', detail: 'Signed compliance exports reduce manual evidence collection during audits.' },
    ],
  },
  {
    id: 'iso27001',
    name: 'ISO 27001',
    scope: 'Technical Security Controls and Logging',
    summary:
      'Runs fully self-hosted with SHA-256 verified offline bundles, attested releases, cryptographic log integrity, and zero mandatory external cloud dependencies.',
    pillars: [
      { area: 'Protected Logging', detail: 'Tamper-evident audit chains ready for write-once archival storage.' },
      { area: 'Sovereign Hosting', detail: 'Full control over telemetry residency in private or air-gapped networks.' },
      { area: 'Strong Cryptography', detail: 'Hybrid post-quantum key exchange and API-verifiable cryptographic operator signatures.' },
    ],
  },
]

const GUARANTEES = [
  { title: 'Self-Hosted Sovereignty', body: 'All telemetry and audit logs stay inside your own network boundary.' },
  { title: 'Pre-Enforcement Preview', body: 'Assess workload impact before switching any policy out of monitor mode.' },
  { title: 'Automatic Fail-Safe', body: 'Remote hosts revert to safe observation mode if control heartbeats stop.' },
  { title: 'Air-Gapped Delivery', body: 'SHA-256 verified offline deployment bundles built for restricted environments.' },
] as const

export function PublicCompliance() {
  const [activeId, setActiveId] = useState(FRAMEWORKS[0].id)
  const active = FRAMEWORKS.find((f) => f.id === activeId) ?? FRAMEWORKS[0]

  return (
    <section id="compliance" aria-label="Regulatory readiness and operational guarantees" className="w-full border-b border-border bg-surface">
      <div className="w-full px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="mb-[20px] flex flex-wrap items-end justify-between gap-[14px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="live">Regulatory Readiness</Tag>
              <Tag tone="success">Signed Evidence</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Audit readiness for regulated Linux environments.
            </h2>
            <p className="m-0 max-w-[82ch] text-[15px] leading-[24px] text-ink-muted">
              Map live runtime posture and signed evidence directly to European and global regulatory requirements
              without sending telemetry to a third-party cloud.
            </p>
          </div>
          <Link
            to="/docs/enterprise-governance"
            className="inline-flex h-[36px] items-center border border-border-strong bg-surface-sunken px-[16px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
          >
            Read the governance guide
          </Link>
        </div>

        <div className="mb-[16px] flex flex-wrap gap-[8px]" role="tablist" aria-label="Regulatory frameworks">
          {FRAMEWORKS.map((fw) => (
            <button
              key={fw.id}
              type="button"
              role="tab"
              aria-selected={fw.id === activeId}
              onClick={() => setActiveId(fw.id)}
              className={cx(
                'inline-flex h-[34px] items-center border px-[14px] font-mono text-code-sm uppercase tracking-[0.04em] rounded-sm',
                fw.id === activeId
                  ? 'border-live bg-surface-raised font-semibold text-ink'
                  : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
              )}
            >
              {fw.name}
            </button>
          ))}
        </div>

        <div className="corner-ticks border border-border bg-surface-sunken p-[20px] lg:p-[24px]">
          <div className="mb-[12px] border-b border-border pb-[12px]">
            <div className="font-mono text-label uppercase text-live">{active.scope}</div>
            <h3 className="mt-[2px] mb-0 text-[22px] font-semibold text-ink">{active.name}</h3>
          </div>
          <p className="mt-0 mb-[16px] max-w-[86ch] text-[15px] leading-[23px] text-ink-muted">{active.summary}</p>
          <div className="grid grid-cols-1 gap-[12px] md:grid-cols-3">
            {active.pillars.map((item) => (
              <div key={item.area} className="border border-border bg-surface p-[16px]">
                <div className="font-mono text-label uppercase text-success">{item.area}</div>
                <p className="mt-[6px] mb-0 text-body leading-[21px] text-ink-muted">{item.detail}</p>
              </div>
            ))}
          </div>
        </div>

        <div className="mt-[16px] grid grid-cols-1 gap-[12px] sm:grid-cols-2 xl:grid-cols-4">
          {GUARANTEES.map((item) => (
            <div key={item.title} className="border border-border bg-surface-sunken p-[16px]">
              <div className="font-mono text-code-sm font-semibold text-ink">{item.title}</div>
              <p className="mt-[6px] mb-0 text-caption leading-[19px] text-ink-muted">{item.body}</p>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
