import { cx, Panel, Tag } from '@/components/Primitives'
import { ALL_POLICIES, API_VERSION, assetUrl, demoUrl, GITHUB_URL, STARTER_PACKS } from '@/data/content'
import { HeroIsometricStack } from './HeroIsometricStack'

export function HomeHeroSection() {
  return (
    <>
      {/* ARCHITECTURAL TELEMETRY RIBBON */}
      <div className="flex flex-wrap items-center justify-between gap-[10px] border border-border bg-surface px-[14px] py-[8px] font-mono text-[11px] uppercase tracking-[0.06em]">
        <div className="flex flex-wrap items-center gap-[10px]">
          <span className="inline-flex items-center gap-[6px] font-semibold text-ink">
            <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-success" />
            ometsuke.dev
          </span>
          <span className="text-border-strong">/</span>
          <span className="text-ink-muted">v{API_VERSION} · MIT · FREE &amp; OPEN SOURCE</span>
          <span className="hidden text-border-strong sm:inline">/</span>
          <span className="hidden text-live sm:inline">SELF-HOSTED · ZERO SAAS LOCK-IN</span>
        </div>
        <div className="flex flex-wrap items-center gap-[10px]">
          <a href="#formal-proofs" className="text-success hover:text-ink">
            TLC 2.19: 1,936,802 STATES · 0 ERR
          </a>
          <span className="hidden text-border-strong md:inline">·</span>
          <a href={GITHUB_URL} className="hidden text-success hover:text-ink md:inline">
            FREE &amp; OPEN SOURCE · MIT →
          </a>
        </div>
      </div>

      {/* FLAGSHIP BUYER-FIRST HERO */}
      <Panel ticks className="om-hero-band p-[24px] lg:p-[32px]">
        <div className="grid grid-cols-1 gap-[28px] lg:grid-cols-12">
          <div className="flex flex-col justify-between gap-[20px] lg:col-span-6">
            <div className="space-y-[14px]">
              <div className="flex items-center gap-[12px]">
                <img
                  src={assetUrl('ometsuke-icon.svg')}
                  alt="Ometsuke inspector emblem"
                  width={56}
                  height={56}
                  className="block shrink-0 border border-border-strong bg-brand-night p-[4px]"
                />
                <div className="flex flex-wrap items-center gap-[6px]">
                  <Tag tone="critical">AI-Agent Ring 0 Guard</Tag>
                  <Tag tone="live">Post-Quantum TLS 1.3</Tag>
                  <Tag tone="success">NIS2 · DORA · AI Act</Tag>
                  <Tag tone="warning">Zero Auto-Enforce</Tag>
                </div>
              </div>

              <h1 className="m-0 font-display text-[34px] font-medium leading-[40px] tracking-[-0.015em] text-ink lg:text-[44px] lg:leading-[48px]">
                Stop prompt-injected AI agents &amp; runtime breaches at Linux Ring 0.
              </h1>

              <p className="m-0 max-w-[60ch] text-subtitle font-normal text-ink-muted">
                The self-hosted Cilium Tetragon eBPF control plane built for regulated enterprises and AI-powered Linux
                fleets. Deploy one static Go binary with Post-Quantum Reverse RPC (
                <span className="font-mono text-code-sm text-ink">X25519MLKEM768 + ML-DSA-65</span>), Four-Eyes
                cryptographic approvals, and mathematically proven safety — with zero cloud lock-in and zero production
                lockouts.
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-[8px]">
              <a
                href={demoUrl()}
                className="inline-flex h-[38px] items-center bg-accent px-[14px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
              >
                Open the live demo →
              </a>
              <a
                href="#live-sandbox"
                className="inline-flex h-[38px] items-center border border-border-strong bg-surface px-[12px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                Try live console ↓
              </a>
              <a
                href="#four-eyes-lab"
                className="inline-flex h-[38px] items-center border border-border-strong bg-surface px-[12px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                Test Four-Eyes gate ↓
              </a>
            </div>

            <div className="grid grid-cols-2 gap-[8px] border-t border-border pt-[14px] sm:grid-cols-4">
              <MetricCell value="0" label="Auto-kill outages" tone="success" />
              <MetricCell value={`${ALL_POLICIES.length}`} label={`Policies · ${STARTER_PACKS.length} packs`} tone="live" />
              <MetricCell value="5" label="Compliance frameworks" tone="warning" />
              <MetricCell value="0 ports" label="PQ outbound fleet" tone="live" />
            </div>
          </div>

          <div className="lg:col-span-6">
            <HeroIsometricStack />
          </div>
        </div>
      </Panel>
    </>
  )
}

function MetricCell({ value, label, tone }: { value: string; label: string; tone: 'live' | 'success' | 'warning' }) {
  const toneCls = tone === 'live' ? 'text-live' : tone === 'success' ? 'text-success' : 'text-warning'
  return (
    <div className="border border-border bg-surface-sunken px-[10px] py-[8px]">
      <div className={cx('font-mono text-[18px] font-semibold leading-[22px] tabular', toneCls)}>{value}</div>
      <div className="mt-[2px] text-[11px] text-ink-muted">{label}</div>
    </div>
  )
}
