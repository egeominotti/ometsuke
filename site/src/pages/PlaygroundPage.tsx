import { Link } from 'react-router'
import { InteractiveConsole } from '@/components/sandbox/InteractiveConsole'
import { Panel, SectionSeal, Tag } from '@/components/Primitives'

export function PlaygroundPage() {
  return (
    <div className="mx-auto max-w-[1280px] space-y-[20px] px-[20px] py-[24px] lg:px-[32px]">
      <Panel ticks className="p-[22px]">
        <div className="flex flex-wrap items-start justify-between gap-[14px]">
          <div className="flex items-start gap-[14px]">
            <SectionSeal kind="watch" />
            <div className="space-y-[6px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone="live">Interactive Console</Tag>
                <Tag tone="success">Isometric 3D Fleet</Tag>
                <Tag tone="warning">AI-Era Attack Simulation</Tag>
              </div>
              <h1 className="m-0 font-display text-[28px] font-medium leading-[34px] text-ink">
                Ometsuke Live Console Sandbox
              </h1>
              <p className="m-0 max-w-[78ch] text-body text-ink-muted">
                Explore Ometsuke&apos;s Post-Quantum Isometric Fleet Map, filter Ring 0 Tetragon events, inspect live
                Ring 3 → eBPF → Ring 0 bridges, and seal an AI-agent incident case into the SHA-256 audit chain —
                directly in your browser with zero setup.
              </p>
            </div>
          </div>
          <Link
            to="/docs/fleet-and-auth"
            className="inline-flex h-[32px] items-center border border-border-strong px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
          >
            Deploy on real Linux →
          </Link>
        </div>
      </Panel>

      <InteractiveConsole
        initialTab="isometric"
        title="Full Interactive Console · Multi-Cluster AI & Production Fleet"
        subtitle="Click any isometric server monolith, click 'Simulate AI prompt-injection probe' to inject a live Ring 0 detection, then switch to Events Ledger, Kernel Live, and Sealed Case."
      />
    </div>
  )
}
