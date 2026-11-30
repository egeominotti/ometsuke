import { Link } from 'react-router'
import { InteractiveConsole } from '@/components/sandbox/InteractiveConsole'
import { ALL_SCENARIOS, ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_DOCS, ALL_MCP_TOOLS } from '@/data/content'
import { Panel, SectionSeal, Tag } from '@/components/Primitives'

export function PlaygroundPage() {
  return (
    <div className="mx-auto max-w-[1280px] space-y-[24px] px-[20px] py-[24px] lg:px-[32px]">
      <Panel ticks className="p-[22px]">
        <div className="flex flex-wrap items-start justify-between gap-[14px]">
          <div className="flex items-start gap-[14px]">
            <SectionSeal kind="watch" />
            <div className="space-y-[6px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone="live">Interactive Console</Tag>
                <Tag tone="success">Isometric 3D Fleet</Tag>
                <Tag tone="warning">{ALL_SCENARIOS.length} Visual Simulators</Tag>
                <Tag tone="info">All {ALL_DOCS.length} Guides &amp; 4 Reference Sandboxes</Tag>
              </div>
              <h1 className="m-0 font-display text-[28px] font-medium leading-[34px] text-ink">
                Ometsuke Live Console &amp; Isometric Scenario Lab
              </h1>
              <p className="m-0 max-w-[78ch] text-body text-ink-muted">
                Walk through {ALL_SCENARIOS.length} step-by-step 3D isometric architecture scenarios covering AI prompt
                injection, Post-Quantum Reverse RPC, Fileless DFIR, {ALL_MCP_TOOLS.length} MCP tools, cgroup v2 Egress
                Firewall, and CEL Alert pipelines — then drive the full interactive console sandbox directly in your
                browser.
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

      <ScenarioSimulator
        initialScenario="ai-prompt-injection"
        heading={`Interactive Isometric Architecture Simulators (${ALL_SCENARIOS.length} End-to-End Scenarios)`}
      />

      <InteractiveConsole
        initialTab="isometric"
        title="Full Interactive Console · Multi-Cluster AI & Production Fleet"
        subtitle="Click any isometric server monolith, click 'Simulate AI prompt-injection probe' to inject a live Ring 0 detection, then switch to Events Ledger, Kernel Live, and Sealed Case."
      />
    </div>
  )
}
