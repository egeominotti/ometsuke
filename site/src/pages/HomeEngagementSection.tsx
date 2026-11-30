import { useState } from 'react'
import { CopyButton, cx, Panel, Tag } from '@/components/Primitives'
import { DEPLOY_TARGETS, ENGAGEMENT_TIERS, FLEET_SIZES, PILOT_PRIORITIES } from './engagementData'

export function HomeEngagementSection() {
  const [sizeId, setSizeId] = useState<(typeof FLEET_SIZES)[number]['id']>('mid')
  const [targetId, setTargetId] = useState<(typeof DEPLOY_TARGETS)[number]['id']>('ai-gpu')
  const [selectedPriorities, setSelectedPriorities] = useState<string[]>(['ai-guard', 'compliance', 'four-eyes'])

  const togglePriority = (id: string) => {
    setSelectedPriorities((prev) =>
      prev.includes(id) ? (prev.length > 1 ? prev.filter((item) => item !== id) : prev) : [...prev, id],
    )
  }

  const fleet = FLEET_SIZES.find((f) => f.id === sizeId) ?? FLEET_SIZES[1]
  const target = DEPLOY_TARGETS.find((t) => t.id === targetId) ?? DEPLOY_TARGETS[0]
  const activePriorities = PILOT_PRIORITIES.filter((p) => selectedPriorities.includes(p.id))

  const briefText = [
    'Ometsuke Enterprise Pilot Brief (ometsuke.dev)',
    `Fleet Scale: ${fleet.label}`,
    `Environment: ${target.label}`,
    `Recommended Track: ${fleet.tier} (${fleet.timeline})`,
    `Priorities: ${activePriorities.map((p) => p.label).join(', ')}`,
    'Recommended Architecture Baseline:',
    `- ${target.flag}`,
    ...activePriorities.map((p) => `- ${p.flag}`),
    '- Hard safety boundary: monitor-first rollout, Blast Radius Preview, zero auto-enforce.',
  ].join('\n')

  const mailtoHref = `mailto:hello@ometsuke.dev?subject=${encodeURIComponent(
    `Ometsuke Pilot Inquiry — ${fleet.label} (${target.label})`,
  )}&body=${encodeURIComponent(briefText)}`

  return (
    <section id="enterprise-engagement" aria-label="Open-source core, enterprise pilot, and scope configurator" className="space-y-[18px]">
      {/* TRANSPARENT ENGAGEMENT TIERS */}
      <Panel className="p-[22px] lg:p-[28px]">
        <div className="mb-[18px] flex flex-wrap items-end justify-between gap-[12px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="success">Open Core · Apache-2.0</Tag>
              <Tag tone="accent">Enterprise Ready</Tag>
              <Tag tone="info">No Seat Tax · No SaaS Lock-In</Tag>
            </div>
            <h2 className="m-0 font-display text-[26px] font-medium leading-[32px] tracking-[-0.01em] text-ink lg:text-[30px] lg:leading-[36px]">
              Start free on Apache-2.0. Scale with an engineering partner.
            </h2>
            <p className="m-0 max-w-[80ch] text-body text-ink-muted">
              Every core security invariant — Four-Eyes seals, Post-Quantum TLS 1.3, 116 policies, and TLA+ proofs —
              lives in the open codebase. Enterprise teams engage us for guided staging pilots, custom Ring 0 policies,
              air-gap distribution, and compliance readiness.
            </p>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-[14px] lg:grid-cols-3">
          {ENGAGEMENT_TIERS.map((tier) => (
            <div
              key={tier.id}
              className={cx(
                'flex flex-col justify-between border p-[18px]',
                tier.featured ? 'corner-ticks border-accent bg-surface-raised' : 'border-border bg-surface-sunken',
              )}
            >
              <div>
                <div className="mb-[8px]">
                  <Tag tone={tier.tone}>{tier.badge}</Tag>
                </div>
                <div className="text-title text-ink">{tier.name}</div>
                <div className="mt-[4px] font-mono text-[19px] font-medium text-ink">{tier.priceLabel}</div>
                <p className="mt-[6px] mb-[14px] text-caption leading-[18px] text-ink-muted">{tier.subtitle}</p>
                <ul className="m-0 list-none space-y-[7px] border-t border-border pt-[12px] p-0">
                  {tier.bullets.map((b) => (
                    <li key={b} className="flex items-start gap-[8px] text-caption leading-[18px] text-ink">
                      <span aria-hidden="true" className="font-mono text-success">✓</span>
                      <span>{b}</span>
                    </li>
                  ))}
                </ul>
              </div>
              <a
                href={tier.ctaHref}
                className={cx(
                  'mt-[16px] inline-flex h-[34px] w-full items-center justify-center text-body-strong rounded-sm',
                  tier.featured
                    ? 'bg-accent text-on-accent hover:opacity-90'
                    : 'border border-border-strong bg-surface text-ink hover:bg-surface-raised',
                )}
              >
                {tier.ctaLabel}
              </a>
            </div>
          ))}
        </div>
      </Panel>

      {/* INTERACTIVE PILOT SCOPE & ARCHITECTURE BRIEF CONFIGURATOR */}
      <Panel id="enterprise-pilot" ticks className="p-[22px] lg:p-[28px]">
        <div className="mb-[16px] flex flex-wrap items-end justify-between gap-[12px]">
          <div className="space-y-[4px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="accent">14-Day Pilot Configurator</Tag>
              <Tag tone="live">Instant Architecture Brief</Tag>
            </div>
            <h2 className="m-0 font-display text-[24px] font-medium leading-[30px] text-ink">
              Scope your Ometsuke deployment in 15 seconds
            </h2>
            <p className="m-0 max-w-[78ch] text-body text-ink-muted">
              Select your fleet profile below to generate a concrete Ring 0 onboarding brief — zero forms, zero sales
              spam, ready to send directly to engineering.
            </p>
          </div>
        </div>

        <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
          <div className="space-y-[14px] lg:col-span-6">
            <div>
              <div className="mb-[6px] font-mono text-label uppercase text-ink-muted">1. Linux / Kubernetes fleet scale</div>
              <div className="grid grid-cols-2 gap-[6px]">
                {FLEET_SIZES.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    aria-pressed={sizeId === item.id}
                    onClick={() => setSizeId(item.id)}
                    className={cx(
                      'border px-[10px] py-[8px] text-left font-mono text-code-sm rounded-sm',
                      sizeId === item.id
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
              <div className="mb-[6px] font-mono text-label uppercase text-ink-muted">2. Primary runtime environment</div>
              <div className="grid grid-cols-1 gap-[6px] sm:grid-cols-3">
                {DEPLOY_TARGETS.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    aria-pressed={targetId === item.id}
                    onClick={() => setTargetId(item.id)}
                    className={cx(
                      'border px-[10px] py-[8px] text-left text-caption font-semibold rounded-sm',
                      targetId === item.id
                        ? 'border-live bg-surface-raised text-ink'
                        : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                    )}
                  >
                    {item.label}
                  </button>
                ))}
              </div>
            </div>

            <div>
              <div className="mb-[6px] font-mono text-label uppercase text-ink-muted">3. Security &amp; governance priorities</div>
              <div className="flex flex-wrap gap-[6px]">
                {PILOT_PRIORITIES.map((item) => {
                  const active = selectedPriorities.includes(item.id)
                  return (
                    <button
                      key={item.id}
                      type="button"
                      aria-pressed={active}
                      onClick={() => togglePriority(item.id)}
                      className={cx(
                        'border px-[10px] py-[6px] text-caption font-medium rounded-sm',
                        active
                          ? 'border-success bg-success-soft text-success'
                          : 'border-border bg-surface-sunken text-ink-muted hover:border-border-strong hover:text-ink',
                      )}
                    >
                      {active ? '✓ ' : '+ '}
                      {item.label}
                    </button>
                  )
                })}
              </div>
            </div>
          </div>

          <div className="flex flex-col justify-between border border-border bg-surface-sunken p-[16px] lg:col-span-6">
            <div className="space-y-[10px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border pb-[8px]">
                <div>
                  <div className="font-mono text-label uppercase text-live">Recommended Pilot Blueprint</div>
                  <div className="mt-[2px] text-subtitle text-ink">{fleet.tier}</div>
                </div>
                <Tag tone="success">{fleet.timeline}</Tag>
              </div>

              <pre
                aria-label="Generated enterprise pilot architecture brief"
                className="m-0 overflow-x-auto whitespace-pre-wrap break-words border border-border bg-surface p-[12px] font-mono text-code-sm text-ink"
              >
                <code>{briefText}</code>
              </pre>
            </div>

            <div className="mt-[12px] flex flex-wrap items-center gap-[8px]">
              <a
                href={mailtoHref}
                className="inline-flex h-[36px] items-center bg-accent px-[16px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
              >
                Send pilot brief (hello@ometsuke.dev) →
              </a>
              <CopyButton text={briefText} label="Copy brief" className="h-[36px] px-[12px]" />
            </div>
          </div>
        </div>
      </Panel>
    </section>
  )
}
