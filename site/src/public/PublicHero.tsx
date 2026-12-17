import { Link } from 'react-router'
import { demoUrl, GITHUB_URL } from '@/data/content'
import { cx, Tag } from '@/components/Primitives'
import { publicAssetUrl } from './publicAssets'
import { PublicDefenseStack } from './PublicDefenseStack'

export function PublicHero() {
  return (
    <section id="platform" aria-label="Ometsuke product overview" className="w-full border-b border-border bg-surface">
      <div className="flex w-full flex-wrap items-center justify-between gap-[10px] border-b border-border bg-surface-sunken px-[20px] py-[9px] font-mono text-[11px] uppercase tracking-[0.06em] md:px-[40px] xl:px-[64px]">
        <div className="flex flex-wrap items-center gap-[10px]">
          <span className="inline-flex items-center gap-[6px] font-semibold text-ink">
            <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-success" />
            ometsuke.dev
          </span>
          <span className="hidden text-border-strong sm:inline">/</span>
          <span className="hidden text-ink-muted sm:inline">LINUX SERVERS, ARM64 IOT &amp; AI AGENTS</span>
          <span className="hidden text-border-strong md:inline">/</span>
          <span className="hidden text-live md:inline">HUB OFFLOADING · SELF-HOSTED</span>
        </div>
        <a href={GITHUB_URL} className="text-success hover:text-ink">
          FREE &amp; OPEN SOURCE · MIT LICENSE
        </a>
      </div>

      <div className="om-hero-band w-full px-[20px] py-[40px] md:px-[40px] lg:py-[56px] xl:px-[64px]">
        <div className="grid w-full grid-cols-1 items-stretch gap-[32px] lg:grid-cols-12 xl:gap-[48px]">
          <div className="flex flex-col justify-between gap-[24px] lg:col-span-6">
            <div className="space-y-[18px]">
              <div className="flex items-center gap-[14px]">
                <img
                  src={publicAssetUrl('ometsuke-icon.svg')}
                  alt="Ometsuke emblem"
                  width={56}
                  height={56}
                  className="block shrink-0 border border-border-strong bg-brand-night p-[4px]"
                />
                <div className="flex flex-wrap items-center gap-[6px]">
                  <Tag tone="critical">AI Agent Guard</Tag>
                  <Tag tone="live">Servers &amp; ARM64 IoT</Tag>
                  <Tag tone="success">Hub Offloading</Tag>
                  <Tag tone="warning">Zero Auto-Kill</Tag>
                </div>
              </div>

              <h1 className="m-0 font-display text-[36px] font-medium leading-[42px] tracking-[-0.02em] text-ink md:text-[46px] md:leading-[52px] xl:text-[54px] xl:leading-[58px]">
                Runtime security for Linux servers, IoT devices, and AI agents.
              </h1>

              <p className="m-0 max-w-[62ch] text-[16px] font-normal leading-[26px] text-ink-muted">
                Ometsuke watches what actually runs on your Linux machines, from a Raspberry Pi or single startup
                server to a regulated enterprise fleet. When an attacker or runaway AI agent tries to steal secrets,
                open a backdoor, or hide in memory, you see live proof immediately and stay in control before anything
                is frozen.
              </p>
            </div>

            <div className="flex flex-wrap items-center gap-[10px]">
              <a
                href={demoUrl()}
                className="inline-flex h-[42px] items-center bg-accent px-[20px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
              >
                Open the live demo
              </a>
              <Link
                to="/docs/installation"
                className="inline-flex h-[42px] items-center border border-border-strong bg-surface px-[16px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                Install in one command
              </Link>
              <a
                href="#scenarios"
                className="inline-flex h-[42px] items-center border border-border-strong bg-surface px-[16px] text-body-strong text-ink hover:bg-surface-raised rounded-sm"
              >
                See real scenarios
              </a>
            </div>

            <div className="grid grid-cols-2 gap-[10px] border-t border-border pt-[18px] sm:grid-cols-4">
              <OutcomeTile value="16,244 ev/s" label="Measured ingest rate" tone="live" />
              <OutcomeTile value="0.27 ms" label="Deep ledger read" tone="success" />
              <OutcomeTile value="1,936,802" label="Verified safety states" tone="warning" />
              <OutcomeTile value="Zero" label="Auto-kills &amp; open ports" tone="success" />
            </div>
          </div>

          <div className="lg:col-span-6">
            <PublicDefenseStack />
          </div>
        </div>
      </div>
    </section>
  )
}

function OutcomeTile({ value, label, tone }: { value: string; label: string; tone: 'live' | 'success' | 'warning' }) {
  const cls = tone === 'live' ? 'text-live' : tone === 'success' ? 'text-success' : 'text-warning'
  return (
    <div className="border border-border bg-surface-sunken px-[12px] py-[10px]">
      <div className={cx('whitespace-nowrap font-mono text-[16px] font-semibold leading-[22px] tabular xl:text-[18px]', cls)}>
        {value}
      </div>
      <div className="mt-[2px] text-caption text-ink-muted">{label}</div>
    </div>
  )
}
