import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'
import { CopyButton, cx, Panel, SectionSeal, Tag } from '@/components/Primitives'
import { McpToolRunner, McpTrustBanner } from '@/components/reference/McpToolSandbox'
import { ScenarioSimulator } from '@/components/simulator/ScenarioSimulator'
import { ALL_MCP_TOOLS, MCP_PREFACE } from '@/data/content'

const STDIO_SNIPPET = `{
  "mcpServers": {
    "ometsuke": {
      "command": "ometsuke",
      "args": ["mcp-stdio", "-server", "http://127.0.0.1:7070/mcp"]
    }
  }
}`

export function McpPage() {
  const [searchParams] = useSearchParams()
  const [filterMode, setFilterMode] = useState<'all' | 'read-only' | 'proposal'>('all')
  const [showWalkthrough, setShowWalkthrough] = useState(false)
  const highlight = searchParams.get('tool')

  const readOnlyCount = ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length
  const proposalCount = ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length
  const visible = ALL_MCP_TOOLS.filter((t) => filterMode === 'all' || t.mode === filterMode)

  useEffect(() => {
    document.title = `MCP Agent Tools (${ALL_MCP_TOOLS.length}) — Ometsuke Docs`
  }, [])

  return (
    <div className="mx-auto max-w-[1280px] space-y-[20px] px-[20px] py-[24px] lg:px-[32px]">
      <Panel ticks className="p-[22px]">
        <div className="flex items-start gap-[14px]">
          <SectionSeal kind="watch" />
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-[8px]">
              <span className="text-label uppercase tracking-[0.06em] text-ink-muted">Model Context Protocol</span>
              <Tag tone="success">{readOnlyCount} Read-Only</Tag>
              <Tag tone="warning">{proposalCount} Non-Enforcing Proposals</Tag>
              <Tag tone="info">Off by default (-mcp)</Tag>
            </div>
            <h1 className="mt-[4px] mb-[6px] font-display text-[28px] font-medium leading-[34px] text-ink">
              MCP Agent Tools Reference
            </h1>
            <p className="m-0 max-w-[76ch] text-body text-ink-muted">
              Parsed directly from <code className="font-mono text-code-sm">internal/adapter/mcp/</code>. Start Ometsuke
              with <code className="font-mono text-code-sm">-mcp</code> to serve Streamable HTTP on loopback, or bridge
              stdio clients with <code className="font-mono text-code-sm">ometsuke mcp-stdio</code>. No MCP tool can kill
              a process, seal a case, or load a kernel policy.
            </p>
          </div>
          <button
            type="button"
            aria-expanded={showWalkthrough}
            onClick={() => setShowWalkthrough((v) => !v)}
            className="h-[32px] shrink-0 border border-live bg-surface-raised px-[12px] text-label uppercase tracking-[0.06em] text-ink hover:opacity-90 rounded-sm"
          >
            {showWalkthrough ? 'Hide 3D Walkthrough' : '3D MCP Walkthrough'}
          </button>
        </div>
      </Panel>

      {showWalkthrough && <ScenarioSimulator initialScenario="mcp-read-only" />}

      <McpTrustBanner activeMode={filterMode} />

      {/* Untrusted boundary notice + stdio setup */}
      <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
        <Panel className="border-l-[3px] border-l-danger bg-danger-soft p-[16px] lg:col-span-6">
          <div className="text-label uppercase tracking-[0.06em] text-danger">
            Untrusted telemetry boundary (protocol.Preface)
          </div>
          <p className="mt-[6px] mb-0 font-mono text-code-sm leading-[19px] text-ink">{MCP_PREFACE}</p>
        </Panel>

        <Panel className="overflow-hidden lg:col-span-6">
          <div className="flex items-center justify-between border-b border-border bg-surface-sunken px-[12px] py-[7px]">
            <span className="text-label uppercase tracking-[0.06em] text-ink-muted">
              Claude Desktop / Cursor / Codex stdio config
            </span>
            <CopyButton text={STDIO_SNIPPET} />
          </div>
          <pre
            tabIndex={0}
            aria-label="MCP stdio bridge JSON configuration"
            className="m-0 overflow-x-auto bg-surface-sunken p-[12px] font-mono text-code-sm leading-[18px] text-ink"
          >
            <code>{STDIO_SNIPPET}</code>
          </pre>
        </Panel>
      </div>

      {/* Mode filter */}
      <div className="flex flex-wrap items-center gap-[8px]">
        {(
          [
            ['all', `All tools (${ALL_MCP_TOOLS.length})`],
            ['read-only', `Read-only inspection (${readOnlyCount})`],
            ['proposal', `Audited proposals (${proposalCount})`],
          ] as const
        ).map(([mode, label]) => (
          <button
            key={mode}
            type="button"
            onClick={() => setFilterMode(mode)}
            className={cx(
              'h-[32px] border px-[12px] text-label uppercase tracking-[0.06em] rounded-sm',
              filterMode === mode
                ? 'border-live bg-surface-raised text-ink'
                : 'border-border-strong bg-surface text-ink-muted hover:text-ink',
            )}
          >
            {label}
          </button>
        ))}
      </div>

      {/* Tool cards */}
      <div className="grid grid-cols-1 gap-[12px] md:grid-cols-2">
        {visible.map((tool) => {
          const isHighlighted = highlight === tool.name
          return (
            <Panel key={tool.name} ticks={isHighlighted} className="flex flex-col justify-between p-[16px]">
              <div className="space-y-[10px]">
                <div className="flex flex-wrap items-center justify-between gap-[8px]">
                  <code className="font-mono text-[15px] font-medium text-ink">{tool.name}</code>
                  <div className="flex items-center gap-[6px]">
                    <Tag tone="info">{tool.category}</Tag>
                    <Tag tone={tool.mode === 'read-only' ? 'success' : 'warning'}>
                      {tool.mode === 'read-only' ? 'Read-only' : 'Proposal'}
                    </Tag>
                  </div>
                </div>
                <p className="m-0 text-body text-ink-muted">{tool.description}</p>
              </div>

              <div className="mt-[12px] border-t border-border pt-[10px]">
                <div className="mb-[6px] text-label uppercase tracking-[0.06em] text-ink-muted">Input arguments</div>
                {tool.args.length === 0 ? (
                  <span className="font-mono text-code-sm text-ink-muted">{'{} (no arguments)'}</span>
                ) : (
                  <div className="flex flex-wrap gap-[6px]">
                    {tool.args.map((a) => (
                      <span key={a.name} className="border border-border bg-surface-sunken px-[8px] py-[2px] font-mono text-code-sm">
                        <span className="text-ink">{a.name}</span>
                        {a.required && <span className="text-danger">*</span>}
                        <span className="text-ink-muted">: {a.type}</span>
                      </span>
                    ))}
                  </div>
                )}
                <McpToolRunner tool={tool} />
              </div>
            </Panel>
          )
        })}
      </div>
    </div>
  )
}
