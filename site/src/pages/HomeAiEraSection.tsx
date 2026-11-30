import { Link } from 'react-router'
import { Panel, Tag } from '@/components/Primitives'
import { ALL_MCP_TOOLS } from '@/data/content'

function buildAiEraThreats(mcpReadOnly: number, mcpProposal: number) {
  return [
    {
      code: '01 · PROMPT INJECTION → SHELL',
      mitre: 'T1059.004',
      tone: 'critical' as const,
      title: 'Prompt filters break. Linux eBPF does not.',
      problem:
        'Coding agents, CI copilots, and MCP tool runners read untrusted repos, PR comments, and web pages — then execute real shells on your Linux hosts. Two lines of hidden Markdown can hijack a system prompt.',
      defense:
        'Ometsuke observes every execve, security_bprm_check, and tcp_connect in Ring 0 via Cilium Tetragon. An injected agent cannot edit, bypass, or sweet-talk the Linux kernel.',
    },
    {
      code: '02 · CREDENTIAL & TOKEN HARVESTING',
      mitre: 'T1552.001',
      tone: 'danger' as const,
      title: 'Catch silent ~/.aws, ~/.ssh & .env exfiltration.',
      problem:
        'An AI agent with workspace access sits milliseconds away from SSH keys, cloud credentials, Kubernetes service tokens, and 169.254.169.254 metadata endpoints.',
      defense:
        'Monitor-first TracingPolicies (including the 8-policy ai-agent-runtime-guard pack) and cgroup v2 outbound workload allowlists surface exact file-open lineage before secrets leave the host.',
    },
    {
      code: '03 · FILELESS & SHADOW SUBPROCESSES',
      mitre: 'T1620',
      tone: 'warning' as const,
      title: 'Inspect Ring 3 memory without touching /proc/mem.',
      problem:
        'Agent-spawned Python, Node, or curl-pipe-sh helpers can load anonymous RWX payloads (memfd_create) or delete binaries on disk after execution.',
      defense:
        'Read-only VMA forensics, Binary FIM, OverlayFS drift checks, and cross-view hidden-PID sweeps flag anomalous memory and persistence with verifiable SHA-256 evidence bundles.',
    },
    {
      code: '04 · BOUNDED AI + POST-QUANTUM FLEET',
      mitre: 'Zero-Trust',
      tone: 'live' as const,
      title: 'Give AI agents eyes, never the enforcement trigger.',
      problem:
        'Connecting autonomous SOC agents to security tools creates a catastrophic blast radius if a model hallucinates a kill command — while multi-cloud telemetry faces harvest-now-decrypt-later threats.',
      defense: `${mcpReadOnly} read-only MCP tools + ${mcpProposal} non-enforcing proposals let AI investigate safely; Four-Eyes human seals gate every action; Go 1.27 TLS 1.3 X25519MLKEM768 + ML-DSA-65 + HPKE protects unlimited nodes with zero inbound ports.`,
    },
  ] as const
}

function buildComparisonRows(mcpReadOnly: number, mcpProposal: number) {
  const mcpTotal = mcpReadOnly + mcpProposal
  return [
    {
      criterion: 'Survives indirect prompt injection in repo / PR / tool output',
      promptOnly: 'No — runs inside the same LLM context',
      cloudEdr: 'Partial — post-hoc cloud alerts, blind to MCP lineage',
      ometsuke: 'Yes — Ring 0 eBPF hooks + printable() hostile-data framing',
    },
    {
      criterion: 'Prevents AI hallucinations from killing production workloads',
      promptOnly: 'No — tool-call allowlists are easily bypassed',
      cloudEdr: 'Risky — automated SOAR playbooks can misfire',
      ometsuke: 'Yes — zero auto-enforce proven by TLC 2.19; Four-Eyes human seal',
    },
    {
      criterion: 'Inspects AI agents & GPU clusters over Post-Quantum crypto',
      promptOnly: 'No',
      cloudEdr: 'Classical TLS only; proprietary cloud SaaS lock-in',
      ometsuke: 'Yes — native TLS 1.3 X25519MLKEM768 + ML-DSA-65 + HPKE',
    },
    {
      criterion: 'Zero inbound ports on managed Linux / Kubernetes hosts',
      promptOnly: 'N/A',
      cloudEdr: 'SaaS polling only; no live on-demand VMA/DFIR RPC',
      ometsuke: 'Yes — outbound PQ Reverse Live RPC across unlimited nodes',
    },
    {
      criterion: 'Native MCP workbench for Claude / Cursor / Codex SOC triage',
      promptOnly: 'No kernel telemetry',
      cloudEdr: 'Closed APIs or unsafe write-capable plugins',
      ometsuke: `Yes — ${mcpTotal} audited tools (${mcpReadOnly} read-only + ${mcpProposal} non-enforcing)`,
    },
  ] as const
}

export function HomeAiEraSection() {
  const mcpReadOnly = ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length
  const mcpProposal = ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length
  const aiEraThreats = buildAiEraThreats(mcpReadOnly, mcpProposal)
  const comparisonRows = buildComparisonRows(mcpReadOnly, mcpProposal)

  return (
    <Panel ticks className="p-[22px] lg:p-[28px]">
      <div className="mb-[18px] flex flex-wrap items-end justify-between gap-[12px]">
        <div className="space-y-[6px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone="critical">Why Now · The AI Agent Era</Tag>
            <Tag tone="live">Ring 0 Ground Truth</Tag>
            <Tag tone="warning">Zero Auto-Enforce</Tag>
          </div>
          <h2 className="m-0 font-display text-[26px] font-medium leading-[32px] tracking-[-0.01em] text-ink lg:text-[30px] lg:leading-[36px]">
            Prompt guardrails stop at Ring 3. AI agents execute in Ring 0.
          </h2>
          <p className="m-0 max-w-[82ch] text-body text-ink-muted">
            Software teams now grant autonomous coding agents, CI copilots, and MCP servers shell execution, Docker
            sockets, and cloud credentials across Linux fleets. When an untrusted README, pull request, or tool response
            hijacks an agent&apos;s prompt, text-level guardrails collapse immediately. Ometsuke puts an unbypassable
            Linux eBPF truth layer, Post-Quantum fleet control plane, and human-sealed decision desk underneath every
            AI-powered host.
          </p>
        </div>
        <Link
          to="/playground"
          className="inline-flex h-[34px] items-center bg-accent px-[14px] text-body-strong text-on-accent hover:opacity-90 rounded-sm"
        >
          Simulate an AI agent attack →
        </Link>
      </div>

      <div className="grid grid-cols-1 gap-[12px] md:grid-cols-2">
        {aiEraThreats.map((item) => (
          <div key={item.code} className="flex flex-col justify-between gap-[10px] border border-border bg-surface-sunken p-[16px]">
            <div className="space-y-[8px]">
              <div className="flex flex-wrap items-center justify-between gap-[6px]">
                <span className="font-mono text-label uppercase text-ink-muted">{item.code}</span>
                <Tag tone={item.tone}>{item.mitre}</Tag>
              </div>
              <h3 className="m-0 text-title font-semibold text-ink">{item.title}</h3>
              <p className="m-0 text-body text-ink-muted">{item.problem}</p>
            </div>
            <div className="border-t border-border pt-[10px] text-caption text-ink">
              <span className="font-mono text-label uppercase text-success">Ometsuke defense · </span>
              {item.defense}
            </div>
          </div>
        ))}
      </div>

      <div className="mt-[18px] overflow-x-auto border border-border bg-surface-sunken">
        <table className="w-full border-collapse text-left text-caption">
          <thead>
            <tr className="border-b border-border bg-surface font-mono text-label uppercase text-ink-muted">
              <th className="px-[12px] py-[9px]">AI-Era Security Requirement</th>
              <th className="px-[12px] py-[9px]">Prompt-Only Guardrails</th>
              <th className="px-[12px] py-[9px]">Legacy Cloud EDR</th>
              <th className="px-[12px] py-[9px] text-live">Ometsuke (Open eBPF + PQ)</th>
            </tr>
          </thead>
          <tbody>
            {comparisonRows.map((row) => (
              <tr key={row.criterion} className="border-b border-border last:border-b-0">
                <td className="px-[12px] py-[9px] font-semibold text-ink">{row.criterion}</td>
                <td className="px-[12px] py-[9px] text-ink-muted">{row.promptOnly}</td>
                <td className="px-[12px] py-[9px] text-ink-muted">{row.cloudEdr}</td>
                <td className="bg-surface px-[12px] py-[9px] font-medium text-ink">{row.ometsuke}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Panel>
  )
}
