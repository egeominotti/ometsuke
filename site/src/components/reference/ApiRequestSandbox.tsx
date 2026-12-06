import { useState } from 'react'
import { CopyButton, cx, Panel, Tag } from '@/components/Primitives'
import type { ApiEndpoint } from '@/data/content'
import { MINI_TONE_STYLES, MiniIsoMonolith } from './MiniIsoMonolith'

export function ApiTrustBanner({
  withToken,
  onToggleToken,
  remoteNode,
  onToggleRemote,
}: {
  withToken: boolean
  onToggleToken: () => void
  remoteNode: boolean
  onToggleRemote: () => void
}) {
  const tone = !withToken ? 'warning' : remoteNode ? 'live' : 'success'
  const s = MINI_TONE_STYLES[tone]
  const badge = !withToken
    ? 'READ-ONLY MODE · MUTATIONS RETURN 403'
    : remoteNode
      ? 'PQ REVERSE RPC PROXY → ?node=ometsuke-node-02'
      : 'AUTHENTICATED LOOPBACK + SEALED MUTATIONS'
  const badgeW = Math.max(228, badge.length * 6.2 + 20)

  return (
    <Panel className="space-y-[10px] p-[14px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <Tag tone={tone}>Interactive Isometric Request Sandbox</Tag>
          <span className="font-mono text-code-sm text-ink-muted">
            Toggle token &amp; remote PQ proxy, then click Simulate Request on any endpoint below
          </span>
        </div>
        <div className="flex flex-wrap gap-[6px]">
          <button
            type="button"
            aria-pressed={withToken}
            onClick={onToggleToken}
            className={cx(
              'h-[28px] border px-[10px] font-mono text-code-sm rounded-sm',
              withToken ? 'border-success bg-surface-raised text-success' : 'border-danger bg-danger-soft text-danger',
            )}
          >
            Ometsuke-Token: {withToken ? 'PRESENT' : 'MISSING (403)'}
          </button>
          <button
            type="button"
            aria-pressed={remoteNode}
            onClick={onToggleRemote}
            className={cx(
              'h-[28px] border px-[10px] font-mono text-code-sm rounded-sm',
              remoteNode ? 'border-live bg-surface-raised text-live' : 'border-border-strong bg-surface text-ink-muted',
            )}
          >
            Scope: {remoteNode ? '?node=ometsuke-node-02 (PQ RPC)' : 'Local Hub'}
          </button>
        </div>
      </div>

      <div className="dot-grid border border-border bg-bg p-[8px]">
        <svg
          viewBox="0 0 640 174"
          role="img"
          aria-label={`Isometric HTTP API security pipeline: ${badge}`}
          className="h-auto w-full"
        >
          <line x1={82} y1={108} x2={240} y2={108} className="stroke-live" strokeWidth={2.2} />
          <line x1={240} y1={108} x2={398} y2={108} className={s.stroke} strokeWidth={2.2} />
          <line
            x1={398}
            y1={108}
            x2={556}
            y2={108}
            className={remoteNode ? 'stroke-live' : 'stroke-success'}
            strokeWidth={2.2}
          />
          <line x1={320} y1={34} x2={320} y2={78} className={s.stroke} strokeWidth={1.2} strokeDasharray="3 3" />

          <MiniIsoMonolith x={82} y={108} title="API CLIENT" sub="Loopback / OIDC" tone="live" active />
          <MiniIsoMonolith
            x={240}
            y={108}
            title="TOKEN & HOST GATE"
            sub={withToken ? 'Ometsuke-Token OK' : 'Mutations 403'}
            tone={withToken ? 'success' : 'danger'}
            active
            blocked={!withToken}
          />
          <MiniIsoMonolith x={398} y={108} title="HUB HTTPAPI" sub="Strict CSP + Audit" tone="live" active />
          <MiniIsoMonolith
            x={556}
            y={108}
            title={remoteNode ? 'PQ REVERSE RPC' : 'SQLITE WAL'}
            sub={remoteNode ? 'HPKE -> node-02' : 'Local ledger & state'}
            tone={remoteNode ? 'live' : 'success'}
            active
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

function buildSimulatedResponse(ep: ApiEndpoint, withToken: boolean, remoteNode: boolean) {
  if (ep.mutating && !withToken) {
    return {
      status: 403,
      label: '403 Forbidden',
      tone: 'danger' as const,
      body: JSON.stringify(
        {
          error: 'mutation_token_required',
          message: 'Include the run Ometsuke-Token header (or operator OIDC session) for mutating routes.',
          endpoint: `${ep.method} ${ep.path}`,
        },
        null,
        2,
      ),
    }
  }

  const node = remoteNode ? 'ometsuke-node-02' : 'linux-edge-01'
  const path = ep.path.toLowerCase()
  let payload: Record<string, unknown> = {
    ok: true,
    operation: ep.operationId,
    node,
    transport: remoteNode ? 'pq-reverse-rpc (HPKE MLKEM768X25519 + ML-DSA-65)' : 'local-loopback',
  }

  if (path.includes('nodes')) {
    payload = {
      nodes: [
        { id: 'ometsuke-node-01', cluster: 'prod-eu', status: 'online', tls: 'X25519MLKEM768', sig: 'ML-DSA-65+Ed25519' },
        { id: 'ometsuke-node-02', cluster: 'prod-eu', status: 'online', tls: 'X25519MLKEM768', sig: 'ML-DSA-65+Ed25519' },
      ],
      total: 4,
    }
  } else if (path.includes('forensics') || path.includes('memory') || path.includes('kernel')) {
    payload = {
      hostname: node,
      live: true,
      memfd_exec: 0,
      rwx_regions: 0,
      binary_fim_flagged: 0,
      audit_chain_valid: true,
      proxied_via: remoteNode ? 'outbound-pq-tunnel' : 'local-procfs',
    }
  } else if (path.includes('policies')) {
    payload = {
      policy: 'ometsuke-credential-theft',
      mode: ep.mutating ? 'monitor (seal required for enforce)' : 'monitor',
      tetragon_status: 'enabled',
      audit_recorded: ep.mutating,
    }
  } else if (path.includes('cases') || path.includes('graphs')) {
    payload = {
      case_id: 'case-0419',
      graph: 'credential-theft.yaml',
      judge_probability: 0.94,
      seal_state: ep.mutating ? 'sealed-by-operator' : 'awaiting-human-seal',
    }
  }

  return {
    status: ep.method === 'POST' ? 201 : 200,
    label: ep.method === 'POST' ? '201 Created' : '200 OK',
    tone: 'success' as const,
    body: JSON.stringify(payload, null, 2),
  }
}

export function EndpointTryPanel({
  ep,
  withToken,
  remoteNode,
}: {
  ep: ApiEndpoint
  withToken: boolean
  remoteNode: boolean
}) {
  const [ran, setRan] = useState(false)
  const supportsNode =
    remoteNode &&
    ep.method === 'GET' &&
    /forensics|kernel|firewall|memory|hardening|events/.test(ep.path)
  const targetPath = supportsNode ? `${ep.path}${ep.path.includes('?') ? '&' : '?'}node=ometsuke-node-02` : ep.path
  const curl = ep.mutating
    ? withToken
      ? `curl -X ${ep.method} -H "Ometsuke-Token: $TOKEN" -H "Content-Type: application/json" http://127.0.0.1:7070${targetPath}`
      : `curl -X ${ep.method} -H "Content-Type: application/json" http://127.0.0.1:7070${targetPath}`
    : `curl -sS http://127.0.0.1:7070${targetPath}`

  const sim = buildSimulatedResponse(ep, withToken, supportsNode)

  return (
    <div className="space-y-[10px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px] border border-border bg-surface px-[10px] py-[8px]">
        <code className="min-w-0 flex-1 overflow-x-auto font-mono text-code-sm text-ink">{curl}</code>
        <div className="flex items-center gap-[6px]">
          <button
            type="button"
            onClick={() => setRan((v) => !v)}
            className="h-[26px] border border-live bg-surface-raised px-[10px] text-[11px] font-semibold uppercase tracking-[0.05em] text-ink hover:bg-accent-soft rounded-sm"
          >
            {ran ? 'Hide simulation' : 'Simulate Request ▶'}
          </button>
          <CopyButton text={curl} label="Copy curl" />
        </div>
      </div>

      {ran && (
        <div className="border border-border bg-bg">
          <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[10px] py-[6px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone={sim.tone}>{sim.label}</Tag>
              <span className="font-mono text-[11px] text-ink-muted">
                X-Content-Type-Options: nosniff · Cache-Control: no-store
              </span>
            </div>
            <CopyButton text={sim.body} label="Copy JSON" />
          </div>
          <pre
            tabIndex={0}
            aria-label={`Simulated response for ${ep.method} ${ep.path}`}
            className="m-0 overflow-x-auto px-[12px] py-[10px] font-mono text-code-sm leading-[18px] text-ink"
          >
            <code>{sim.body}</code>
          </pre>
        </div>
      )}
    </div>
  )
}
