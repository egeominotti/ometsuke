import { useState } from 'react'
import { cx, Panel, Tag } from '@/components/Primitives'
import { BUYER_PERSONAS } from './useCasesData'

export function HomeUseCasesSection() {
  const [activeId, setActiveId] = useState(BUYER_PERSONAS[0].id)
  const active = BUYER_PERSONAS.find((p) => p.id === activeId) ?? BUYER_PERSONAS[0]

  return (
    <section id="who-it-serves" aria-label="Business outcomes by security and platform buyer">
      <Panel ticks className="p-[22px] lg:p-[28px]">
        <div className="mb-[16px] flex flex-wrap items-end justify-between gap-[12px]">
          <div className="space-y-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="accent">Enterprise Outcomes</Tag>
              <Tag tone="live">Zero Vendor Lock-In</Tag>
              <Tag tone="success">Deploy in One Day</Tag>
            </div>
            <h2 className="m-0 font-display text-[26px] font-medium leading-[32px] tracking-[-0.01em] text-ink lg:text-[30px] lg:leading-[36px]">
              Why security, platform, and AI leaders standardize on Ometsuke.
            </h2>
            <p className="m-0 max-w-[80ch] text-body text-ink-muted">
              Select your team&apos;s mandate to see how Ometsuke reduces breach blast radius, eliminates EDR outage
              risk, and accelerates European &amp; global compliance audits.
            </p>
          </div>
          <a
            href="#enterprise-pilot"
            className="inline-flex h-[34px] items-center bg-accent px-[14px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
          >
            Start 14-day pilot →
          </a>
        </div>

        {/* Role selector tabs */}
        <div className="mb-[14px] grid grid-cols-1 gap-[6px] sm:grid-cols-3" role="tablist" aria-label="Buyer roles">
          {BUYER_PERSONAS.map((persona) => {
            const selected = persona.id === activeId
            return (
              <button
                key={persona.id}
                type="button"
                role="tab"
                aria-selected={selected}
                onClick={() => setActiveId(persona.id)}
                className={cx(
                  'border px-[12px] py-[10px] text-left transition-colors',
                  selected
                    ? 'border-live bg-surface-raised'
                    : 'border-border bg-surface-sunken hover:border-border-strong hover:bg-surface',
                )}
              >
                <div className="flex items-center justify-between gap-[6px]">
                  <span className="text-subtitle text-ink">{persona.role}</span>
                  <span className="font-mono text-[10px] uppercase text-live">{selected ? 'ACTIVE' : 'VIEW'}</span>
                </div>
                <div className="mt-[2px] font-mono text-[11px] text-ink-muted">{persona.badge}</div>
              </button>
            )
          })}
        </div>

        <div className="grid grid-cols-1 gap-[14px] border border-border bg-surface-sunken p-[18px] lg:grid-cols-12">
          <div className="flex flex-col justify-between gap-[14px] lg:col-span-7">
            <div className="space-y-[10px]">
              <div className="font-mono text-label uppercase text-live">
                {active.role} · {active.badge}
              </div>
              <h3 className="m-0 font-display text-[22px] font-medium leading-[28px] text-ink">{active.headline}</h3>
              <div className="grid grid-cols-1 gap-[10px] sm:grid-cols-2">
                <div className="border border-border bg-surface p-[12px]">
                  <div className="font-mono text-label uppercase text-danger">The operational gap</div>
                  <p className="mt-[4px] mb-0 text-caption leading-[18px] text-ink-muted">{active.pain}</p>
                </div>
                <div className="border border-border bg-surface p-[12px]">
                  <div className="font-mono text-label uppercase text-success">The Ometsuke guarantee</div>
                  <p className="mt-[4px] mb-0 text-caption leading-[18px] text-ink">{active.outcome}</p>
                </div>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-[8px]">
              {active.proofs.map((item) => (
                <div key={item.label} className="border border-border bg-surface px-[10px] py-[8px]">
                  <div className="font-mono text-[20px] font-semibold leading-[24px] tabular text-live">{item.metric}</div>
                  <div className="mt-[2px] text-[11px] text-ink-muted">{item.label}</div>
                </div>
              ))}
            </div>
          </div>

          <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-5">
            <div>
              <div className="mb-[10px] font-mono text-label uppercase text-ink-muted">What your team gets Day 1</div>
              <ul className="m-0 list-none space-y-[8px] p-0">
                {active.deliverables.map((line) => (
                  <li key={line} className="flex items-start gap-[8px] text-caption leading-[18px] text-ink">
                    <span aria-hidden="true" className="mt-[1px] font-mono text-success">✓</span>
                    <span>{line}</span>
                  </li>
                ))}
              </ul>
            </div>

            <div className="mt-[16px] flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[12px]">
              <span className="font-mono text-[11px] text-ink-muted">Apache-2.0 core · Zero lock-in</span>
              <a
                href={active.ctaHref}
                className="inline-flex h-[32px] items-center border border-border-strong bg-surface-sunken px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
              >
                {active.ctaLabel}
              </a>
            </div>
          </div>
        </div>
      </Panel>
    </section>
  )
}
