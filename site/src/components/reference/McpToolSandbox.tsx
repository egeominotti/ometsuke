import { useState } from 'react'
import { CopyButton, cx, Panel, Tag } from '@/components/Primitives'
import { MCP_PREFACE, type McpToolItem } from '@/data/content'
import { MINI_TONE_STYLES, MiniIsoMonolith } from './MiniIsoMonolith'

export function McpTrustBanner({ activeMode }: { activeMode: 'all' | 'read-only' | 'proposal' }) {
  const isProposal = activeMode === 'proposal'
  const tone = isProposal ? 'warning' : 'success'
  const s = MINI_TONE_STYLES[tone]
  const badge = isProposal
    ? 'PROPOSAL TOOLS → SAVED UNPROVEN · SEAL GATE BLOCKED'
    : '21 READ-ONLY + 2 PROPOSALS · ZERO AUTO-ENFORCE'
  const badgeW = Math.max(240, badge.length * 6.2 + 20)

  return (
    <Panel className="space-y-[10px] p-[14px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex items-center gap-[8px]">
          <Tag tone={tone}>Isometric MCP Trust Boundary</Tag>
          <span className="font-mono text-code-sm text-ink-muted">
            Click Try tools/call on any of the 23 tools below to test JSON-RPC framing &amp; redaction
          </span>
        </div>
      </div>

      <div className="dot-grid border border-border bg-bg p-[8px]">
        <svg
          viewBox="0 0 640 174"
          role="img"
          aria-label={`Isometric MCP security architecture: ${badge}`}
          className="h-auto w-full"
        >
          <line x1={82} y1={108} x2={240} y2={108} className="stroke-live" strokeWidth={2.2} />
          <line x1={240} y1={108} x2={398} y2={108} className={s.stroke} strokeWidth={2.2} />
          <line
            x1={398}
            y1={108}
            x2={556}
            y2={108}
            className={isProposal ? 'stroke-danger' : 'stroke-border-strong'}
            strokeWidth={isProposal ? 2.2 : 1.3}
            strokeDasharray="4 4"
          />
          <line x1={320} y1={34} x2={320} y2={78} className={s.stroke} strokeWidth={1.2} strokeDasharray="3 3" />

          <MiniIsoMonolith x={82} y={108} title="AI AGENT" sub="Claude / Cursor / Codex" tone="live" active />
          <MiniIsoMonolith x={240} y={108} title="MCP BRIDGE" sub="stdio · 0 token" tone="live" active />
          <MiniIsoMonolith
            x={398}
            y={108}
            title="REDACTED + PREFACE"
            sub="PQ Reverse RPC"
            tone={isProposal ? 'warning' : 'success'}
            active
          />
          <MiniIsoMonolith
            x={556}
            y={108}
            title="KERNEL / SEAL GATE"
            sub="No kill or enforce"
            tone="danger"
            active={isProposal}
            blocked
          />

          <g transform="translate(320, 22)">
            <rect x={-badgeW / 2} y={-11} width={badgeW} height={21} className={cx('fill-surface', s.stroke)} strokeWidth={1.3} />
            <text x={0} y={2} textAnchor="middle" className={cx('font-mono text-[9.5px] font-semibold', s.text)}>
              {badge}
            </text>
          </g>
        </svg>
      </div>
    </Panel>
  )
}

function buildSampleArgs(tool: McpToolItem): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  for (const arg of tool.args) {
    if (arg.name.includes('node')) out[arg.name] = 'ometsuke-node-01'
    else if (arg.name.includes('pid')) out[arg.name] = 4201
    else if (arg.name.includes('limit')) out[arg.name] = 10
    else if (arg.name.includes('yaml')) out[arg.name] = 'apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\n...'
    else if (arg.name.includes('case')) out[arg.name] = 'case-0419'
    else if (arg.name.includes('status')) out[arg.name] = 'online'
    else if (arg.required) out[arg.name] = arg.type === 'integer' || arg.type === 'number' ? 1 : 'sample'
  }
  return out
}

function buildSimulatedToolResult(tool: McpToolItem) {
  if (tool.mode === 'proposal') {
    return {
      status: 'UNPROVEN',
      kernel_loaded: false,
      seal_gate: 'BLOCKED (human operator approval required)',
      audit_action: 'ActAgentProposal',
      tool: tool.name,
      schema_valid: true,
    }
  }
  return {
    tool: tool.name,
    read_only_hint: true,
    destructive_hint: false,
    secrets_redacted: true,
    node_scope: tool.args.some((a) => a.name.includes('node')) ? 'ometsuke-node-01 (PQ Reverse RPC)' : 'hub-local',
    records_returned: 4,
  }
}

export function McpToolRunner({ tool }: { tool: McpToolItem }) {
  const [open, setOpen] = useState(false)

  const rpcReq = JSON.stringify(
    {
      jsonrpc: '2.0',
      id: 1,
      method: 'tools/call',
      params: { name: tool.name, arguments: buildSampleArgs(tool) },
    },
    null,
    2,
  )

  const rpcRes = JSON.stringify(
    {
      jsonrpc: '2.0',
      id: 1,
      result: {
        content: [
          { type: 'text', text: MCP_PREFACE.slice(0, 118) + '…' },
          { type: 'text', text: JSON.stringify(buildSimulatedToolResult(tool)) },
        ],
      },
    },
    null,
    2,
  )

  return (
    <div className="mt-[10px] space-y-[8px]">
      <div className="flex flex-wrap items-center justify-between gap-[6px]">
        <button
          type="button"
          aria-expanded={open}
          onClick={() => setOpen((v) => !v)}
          className="h-[26px] border border-live bg-surface-raised px-[10px] text-[11px] font-semibold uppercase tracking-[0.05em] text-ink hover:opacity-90 rounded-sm"
        >
          {open ? 'Hide JSON-RPC test' : 'Try tools/call ▶'}
        </button>
        {tool.mode === 'proposal' && <Tag tone="danger">Blocked at Seal Gate</Tag>}
      </div>

      {open && (
        <div className="space-y-[8px] border border-border bg-bg p-[10px]">
          <div className="flex items-center justify-between gap-[6px]">
            <span className="font-mono text-[10px] uppercase tracking-[0.06em] text-ink-muted">JSON-RPC 2.0 Request</span>
            <CopyButton text={rpcReq} label="Copy JSON-RPC" />
          </div>
          <pre
            tabIndex={0}
            aria-label={`JSON-RPC request for ${tool.name}`}
            className="m-0 overflow-x-auto border border-border bg-surface-sunken p-[8px] font-mono text-[11.5px] leading-[17px] text-ink"
          >
            <code>{rpcReq}</code>
          </pre>
          <div className="flex flex-wrap items-center gap-[6px]">
            <Tag tone={tool.mode === 'proposal' ? 'warning' : 'success'}>
              {tool.mode === 'proposal' ? 'Saved as Unproven (not loaded)' : 'Read-only · Preface attached'}
            </Tag>
          </div>
          <pre
            tabIndex={0}
            aria-label={`Simulated response for ${tool.name}`}
            className="m-0 overflow-x-auto border border-border bg-surface-sunken p-[8px] font-mono text-[11.5px] leading-[17px] text-ink"
          >
            <code>{rpcRes}</code>
          </pre>
        </div>
      )}
    </div>
  )
}
