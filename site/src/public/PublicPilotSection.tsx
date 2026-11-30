import { useState } from 'react'
import { Link } from 'react-router'
import { CopyButton, cx, Tag } from '@/components/Primitives'

const ENGAGEMENTS = [
  {
    id: 'starter',
    badge: 'Small Teams & Startups',
    tone: 'success' as const,
    name: 'Starter Self-Hosted',
    meta: '1 to 25 Linux Servers',
    summary: 'Fast deployment for startups, small SaaS companies, and developer teams running AI coding tools on Linux.',
    points: [
      'Runs on a single server or small cluster with minimal overhead',
      'Live web dashboard, AI agent monitoring, and instant alerts',
      'Direct onboarding call and starter policy bundle',
    ],
    cta: 'Request starter access',
  },
  {
    id: 'pilot',
    badge: 'Recommended',
    tone: 'accent' as const,
    featured: true,
    name: '14-Day Guided Pilot',
    meta: 'Growing Teams & Staging PoC',
    summary: 'Hands-on evaluation on your staging Linux, Kubernetes, or AI workload fleet with zero production risk.',
    points: [
      'Observation-first rollout with zero inbound host ports',
      'Tailored runtime controls for your AI agents and critical services',
      'Executive risk summary and compliance evidence sample',
    ],
    cta: 'Configure pilot below',
  },
  {
    id: 'enterprise',
    badge: 'Regulated & Air-Gap',
    tone: 'live' as const,
    name: 'Enterprise Deployment',
    meta: 'Custom Fleet SLA',
    summary: 'Dedicated engineering support, offline signed delivery, and dual-approval governance for regulated fleets.',
    points: [
      'SHA-256 verified offline bundles for air-gapped and sovereign Linux fleets',
      'Custom runtime rule engineering and auditor support sessions',
      'Dedicated response SLA and security advisory channel',
    ],
    cta: 'Plan enterprise rollout',
  },
] as const

const SCALES = [
  { id: 'xs', label: '1 to 10 hosts (Small Team)', track: 'Starter Self-Hosted', window: 'Same-day setup' },
  { id: 'm', label: '10 to 100 hosts', track: '14-Day Guided Pilot', window: '1 to 2 weeks' },
  { id: 'l', label: '100 to 1,000 hosts', track: 'Enterprise Pilot Track', window: '2 to 4 weeks' },
  { id: 'xl', label: '1,000+ hosts', track: 'Enterprise Sovereign Program', window: 'Custom schedule' },
] as const

const ENVIRONMENTS = ['Single VPS / Linux Servers', 'Kubernetes Clusters', 'AI & GPU Workloads'] as const

const PRIORITIES = [
  'AI Agent Governance',
  'Small-Team Server Security',
  'NIS2 / DORA / EU AI Act',
  'Dual Human Approval',
  'Air-Gapped Delivery',
] as const

export function PublicPilotSection() {
  const [scaleId, setScaleId] = useState<(typeof SCALES)[number]['id']>('xs')
  const [env, setEnv] = useState<(typeof ENVIRONMENTS)[number]>('Single VPS / Linux Servers')
  const [priorities, setPriorities] = useState<string[]>(['AI Agent Governance', 'Small-Team Server Security'])

  const togglePriority = (label: string) => {
    setPriorities((prev) =>
      prev.includes(label) ? (prev.length > 1 ? prev.filter((p) => p !== label) : prev) : [...prev, label],
    )
  }

  const scale = SCALES.find((s) => s.id === scaleId) ?? SCALES[0]

  const brief = [
    'Ometsuke Evaluation Request (ometsuke.dev)',
    `Fleet Scale: ${scale.label}`,
    `Environment: ${env}`,
    `Suggested Track: ${scale.track} (${scale.window})`,
    `Focus Areas: ${priorities.join(', ')}`,
    'Requested Access: Evaluation package and short walkthrough call.',
  ].join('\n')

  const mailto = `mailto:hello@ometsuke.dev?subject=${encodeURIComponent(
    `Ometsuke Request: ${scale.label} (${env})`,
  )}&body=${encodeURIComponent(brief)}`

  return (
    <section id="pilot" aria-label="Plans for small teams and enterprises" className="w-full border-b border-border bg-bg">
      <div className="w-full space-y-[36px] px-[20px] py-[44px] md:px-[40px] lg:py-[60px] xl:px-[64px]">
        <div className="space-y-[20px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="success">Startups & Small Teams</Tag>
              <Tag tone="accent">Guided Pilots</Tag>
              <Tag tone="live">Enterprise SLA</Tag>
            </div>
            <h2 className="m-0 font-display text-[28px] font-medium leading-[34px] tracking-[-0.015em] text-ink lg:text-[34px] lg:leading-[40px]">
              Start on one server or roll out across your fleet.
            </h2>
            <p className="m-0 max-w-[80ch] text-[15px] leading-[24px] text-ink-muted">
              Evaluation builds and technical documentation are shared directly with your team so you can get started
              fast without unnecessary friction.
            </p>
          </div>

          <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-3">
            {ENGAGEMENTS.map((tier) => (
              <div
                key={tier.id}
                className={cx(
                  'flex flex-col justify-between border p-[22px]',
                  'featured' in tier && tier.featured
                    ? 'corner-ticks border-accent bg-surface-raised'
                    : 'border-border bg-surface',
                )}
              >
                <div>
                  <div className="mb-[10px]">
                    <Tag tone={tier.tone}>{tier.badge}</Tag>
                  </div>
                  <div className="text-[20px] font-semibold text-ink">{tier.name}</div>
                  <div className="mt-[4px] font-mono text-code-sm text-live">{tier.meta}</div>
                  <p className="mt-[10px] mb-[16px] text-body leading-[21px] text-ink-muted">{tier.summary}</p>
                  <ul className="m-0 list-none space-y-[8px] border-t border-border pt-[14px] p-0">
                    {tier.points.map((pt) => (
                      <li key={pt} className="flex items-start gap-[8px] text-body leading-[20px] text-ink">
                        <span aria-hidden="true" className="font-mono text-success">✓</span>
                        <span>{pt}</span>
                      </li>
                    ))}
                  </ul>
                </div>
                <a
                  href="#pilot-builder"
                  className={cx(
                    'mt-[18px] inline-flex h-[38px] w-full items-center justify-center text-body-strong rounded-sm',
                    'featured' in tier && tier.featured
                      ? 'bg-accent text-on-accent hover:opacity-90'
                      : 'border border-border-strong bg-surface-sunken text-ink hover:bg-surface-raised',
                  )}
                >
                  {tier.cta}
                </a>
              </div>
            ))}
          </div>
        </div>

        <div id="pilot-builder" className="corner-ticks border border-border bg-surface p-[22px] lg:p-[28px]">
          <div className="mb-[18px] flex flex-wrap items-end justify-between gap-[12px]">
            <div className="space-y-[4px]">
              <Tag tone="accent">Quick Scope</Tag>
              <h2 className="m-0 font-display text-[24px] font-medium leading-[30px] text-ink">
                Prepare your evaluation brief
              </h2>
              <p className="m-0 max-w-[76ch] text-body text-ink-muted">
                Pick your server count and priorities to assemble a short summary you can email directly to us.
              </p>
            </div>
            <Link to="/access" className="font-mono text-code-sm text-link hover:text-ink">
              Need private documentation access?
            </Link>
          </div>

          <div className="grid grid-cols-1 gap-[20px] lg:grid-cols-12">
            <div className="space-y-[16px] lg:col-span-6">
              <div>
                <div className="mb-[6px] font-mono text-label uppercase text-ink-muted">1. Server count</div>
                <div className="grid grid-cols-2 gap-[8px]">
                  {SCALES.map((item) => (
                    <button
                      key={item.id}
                      type="button"
                      aria-pressed={scaleId === item.id}
                      onClick={() => setScaleId(item.id)}
                      className={cx(
                        'border px-[12px] py-[9px] text-left font-mono text-code-sm rounded-sm',
                        scaleId === item.id
                          ? 'border-live bg-surface-raised font-semibold text-ink'
                          : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {item.label}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <div className="mb-[6px] font-mono text-label uppercase text-ink-muted">2. Environment</div>
                <div className="grid grid-cols-1 gap-[8px] sm:grid-cols-3">
                  {ENVIRONMENTS.map((item) => (
                    <button
                      key={item}
                      type="button"
                      aria-pressed={env === item}
                      onClick={() => setEnv(item)}
                      className={cx(
                        'border px-[12px] py-[9px] text-left text-caption font-semibold rounded-sm',
                        env === item
                          ? 'border-live bg-surface-raised text-ink'
                          : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {item}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <div className="mb-[6px] font-mono text-label uppercase text-ink-muted">3. Focus areas</div>
                <div className="flex flex-wrap gap-[8px]">
                  {PRIORITIES.map((item) => {
                    const on = priorities.includes(item)
                    return (
                      <button
                        key={item}
                        type="button"
                        aria-pressed={on}
                        onClick={() => togglePriority(item)}
                        className={cx(
                          'border px-[12px] py-[7px] text-caption font-medium rounded-sm',
                          on
                            ? 'border-success bg-success-soft text-success'
                            : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                        )}
                      >
                        {on ? '✓ ' : '+ '}
                        {item}
                      </button>
                    )
                  })}
                </div>
              </div>
            </div>

            <div className="flex flex-col justify-between border border-border bg-surface-sunken p-[18px] lg:col-span-6">
              <div className="space-y-[12px]">
                <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border pb-[10px]">
                  <div>
                    <div className="font-mono text-label uppercase text-live">Evaluation Summary</div>
                    <div className="mt-[2px] text-subtitle text-ink">{scale.track}</div>
                  </div>
                  <Tag tone="success">{scale.window}</Tag>
                </div>
                <pre
                  aria-label="Prepared pilot evaluation summary"
                  className="m-0 overflow-x-auto whitespace-pre-wrap break-words border border-border bg-surface p-[14px] font-mono text-code-sm text-ink"
                >
                  <code>{brief}</code>
                </pre>
              </div>

              <div className="mt-[14px] flex flex-wrap items-center gap-[8px]">
                <a
                  href={mailto}
                  className="inline-flex h-[38px] items-center bg-accent px-[18px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
                >
                  Email brief (hello@ometsuke.dev)
                </a>
                <CopyButton text={brief} label="Copy brief" className="h-[38px] px-[14px]" />
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
