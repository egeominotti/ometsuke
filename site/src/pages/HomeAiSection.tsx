import { Link } from 'react-router'
import { ALL_MCP_TOOLS } from '@/data/content'
import { DecisionIcon, HealthIcon, RecordIcon, WatchIcon } from '@/generated/icons'
import { Panel, Tag } from '@/components/Primitives'

function buildAiSurfaces(readOnly: number, proposal: number) {
  return [
    {
      icon: DecisionIcon,
      tag: 'port.Judge · Pinned',
      tone: 'live' as const,
      title: 'Calibrated Probability Judges',
      body: 'Decision graphs route ambiguous kernel sequences to pinned probability judges (jev or Liquid AI) and compare their score against explicit low / high / cut thresholds before opening a case.',
      specs: ['jev & Liquid AI', 'Thresholds 0.15 / 0.85 / 0.90', 'UTC spend cap'],
      to: '/docs/decision-graph',
      cta: 'Decision graphs',
    },
    {
      icon: RecordIcon,
      tag: '5 Protocols · Local or Cloud',
      tone: 'info' as const,
      title: 'Evidence-Cited LLM Explanations & Q&A',
      body: 'Ask questions on any waiting case, threat signal, or console screen using Anthropic, OpenAI Chat, OpenAI Responses, Google Gemini, or local Ollama. Answers cite only numbered ledger entries from a bounded, redacted evidence packet.',
      specs: ['Anthropic · OpenAI · Gemini · Ollama', 'Contextual PageHelp', 'Prompt-injection screening'],
      to: '/docs/language-models',
      cta: 'Model configuration',
    },
    {
      icon: WatchIcon,
      tag: 'Streamable HTTP · stdio',
      tone: 'success' as const,
      title: 'MCP Server for Autonomous AI Agents',
      body: 'Connect Claude, Cursor, Codex, or custom SOC agents over loopback /mcp or ometsuke mcp-stdio. Agents inspect live kernel topology, process VMAs, DFIR drift, Binary FIM, and audit hash chains without ever touching the mutation token.',
      specs: [`${readOnly} read-only fleet & DFIR tools`, `${proposal} audited proposal tools`, 'Untrusted-data preface'],
      to: '/reference/mcp',
      cta: 'Explore MCP tools',
    },
    {
      icon: HealthIcon,
      tag: 'Hard Safety Boundary',
      tone: 'warning' as const,
      title: 'Bounded, Audited, Zero Auto-Enforce',
      body: 'Models never receive raw secrets, never write unvalidated YAML into the kernel, and have no code path to kill a process or flip a policy to enforce. Every proposal stays Unproven until a human operator inspects and seals it.',
      specs: ['Zero enforcement tools', 'Redacted evidence packets', 'Per-call cost & audit trail'],
      to: '/docs/autonomous-protection',
      cta: 'AI safety boundary',
    },
  ] as const
}

export function HomeAiSection() {
  const readOnly = ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length
  const proposal = ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length
  const aiSurfaces = buildAiSurfaces(readOnly, proposal)

  return (
    <Panel ticks className="p-[20px] lg:p-[24px]">
      <div className="mb-[16px] flex flex-wrap items-start justify-between gap-[12px]">
        <div className="space-y-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <span className="text-label uppercase tracking-[0.06em] text-ink-muted">AI Architecture &amp; Guardrails</span>
            <Tag tone="live">Calibrated Judges</Tag>
            <Tag tone="info">5 LLM Protocols</Tag>
            <Tag tone="success">
              {readOnly} Read + {proposal} Proposal MCP
            </Tag>
          </div>
          <h2 className="m-0 font-display text-heading font-medium text-ink">
            How Ometsuke uses AI without handing over the kernel
          </h2>
          <p className="m-0 max-w-[78ch] text-body text-ink-muted">
            AI in Ometsuke is split into three bounded roles &mdash; calibrated probability judges inside decision graphs,
            evidence-cited LLM investigators with daily UTC budgets, and a read-only MCP workbench for external agents.
            Kernel data is treated as hostile input and enforcement always stops at a human seal.
          </p>
        </div>
        <Link
          to="/docs/language-models"
          className="inline-flex h-[32px] items-center border border-border-strong px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:bg-surface-raised rounded-sm"
        >
          Configure AI providers
        </Link>
      </div>

      <div className="grid grid-cols-1 gap-[12px] md:grid-cols-2">
        {aiSurfaces.map((item) => {
          const Icon = item.icon
          return (
            <div
              key={item.title}
              className="flex flex-col justify-between border border-border bg-surface-sunken p-[16px]"
            >
              <div>
                <div className="mb-[8px] flex flex-wrap items-center justify-between gap-[8px]">
                  <div className="flex items-center gap-[8px]">
                    <span className="inline-flex h-[26px] w-[26px] items-center justify-center border border-border-strong bg-surface text-live">
                      <Icon size={15} />
                    </span>
                    <span className="text-subtitle text-ink">{item.title}</span>
                  </div>
                  <Tag tone={item.tone}>{item.tag}</Tag>
                </div>
                <p className="m-0 text-body text-ink-muted">{item.body}</p>
              </div>
              <div className="mt-[12px] flex flex-wrap items-center justify-between gap-[8px] border-t border-border pt-[10px]">
                <div className="flex flex-wrap gap-[6px]">
                  {item.specs.map((spec) => (
                    <span
                      key={spec}
                      className="border border-border bg-surface px-[7px] py-[2px] font-mono text-code-sm text-ink-muted"
                    >
                      {spec}
                    </span>
                  ))}
                </div>
                <Link to={item.to} className="text-label uppercase tracking-[0.06em] text-link hover:text-ink">
                  {item.cta} →
                </Link>
              </div>
            </div>
          )
        })}
      </div>
    </Panel>
  )
}
