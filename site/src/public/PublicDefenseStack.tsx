import { useState } from 'react'
import { Link } from 'react-router'
import { cx, Tag, type TagTone } from '@/components/Primitives'

type LayerId = 'kernel' | 'mesh' | 'approval' | 'ai'

interface StackLayer {
  id: LayerId
  code: string
  tab: string
  title: string
  badge: string
  tone: TagTone
  summary: string
}

const LAYERS: StackLayer[] = [
  {
    id: 'kernel',
    code: '01 / KERNEL',
    tab: 'Kernel Layer',
    title: 'Direct Linux kernel visibility',
    badge: 'Execution ground truth',
    tone: 'success',
    summary:
      'Observes process launches, credential file reads, and outbound connections directly inside the operating system. Prompt manipulation in user space cannot hide activity from the kernel.',
  },
  {
    id: 'mesh',
    code: '02 / TRANSPORT',
    tab: 'Fleet Mesh',
    title: 'Post-quantum encrypted fleet channels',
    badge: 'Zero inbound ports',
    tone: 'live',
    summary:
      'Managed Linux hosts initiate outbound-only connections protected by hybrid post-quantum cryptography. Production servers never expose listening control ports.',
  },
  {
    id: 'approval',
    code: '03 / GOVERNANCE',
    tab: 'Human Gate',
    title: 'Dual operator sign-off and tamper-evident log',
    badge: 'Zero auto-kill',
    tone: 'warning',
    summary:
      'Containment actions and enforcement changes remain blocked until two separate authorized operators review and sign off. Every approval is chained in an immutable audit record.',
  },
  {
    id: 'ai',
    code: '04 / AI BOUNDARY',
    tab: 'AI Boundary',
    title: 'Strict separation for autonomous tools',
    badge: 'Read and advise only',
    tone: 'critical',
    summary:
      'Autonomous coding tools and security assistants can inspect curated telemetry and propose responses, with no technical path to terminate production workloads.',
  },
]

export function PublicDefenseStack() {
  const [activeId, setActiveId] = useState<LayerId>('approval')
  const active = LAYERS.find((l) => l.id === activeId) ?? LAYERS[0]
  const isDimmed = (id: LayerId) => activeId !== id

  return (
    <figure className="m-0 flex h-full flex-col justify-between border border-border bg-surface-sunken">
      <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[12px] py-[8px]">
        <div className="flex items-center gap-[8px]">
          <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-success" />
          <span className="font-mono text-label uppercase tracking-[0.06em] text-ink">
            ARCHITECTURE LAYERS / INTERACTIVE VIEW
          </span>
        </div>
        <span className="font-mono text-code-sm text-live">SELECT ANY LAYER</span>
      </div>

      <div className="dot-grid flex flex-1 items-center justify-center p-[12px]">
        <svg
          viewBox="0 0 660 404"
          role="img"
          aria-label="Four security layers: AI Boundary at top, Dual Human Approval Gate, Post-Quantum Fleet Mesh, and Linux Kernel Layer at the base"
          className="h-auto w-full max-w-[600px]"
        >
          <line x1="330" y1="74" x2="330" y2="338" className="om-spine-flow stroke-live" strokeWidth="1.6" />
          <circle cx="330" cy="116" r="3" className="fill-danger" />
          <circle cx="330" cy="182" r="3.2" className="fill-accent" />
          <circle cx="330" cy="256" r="3" className="fill-live" />

          {/* LAYER 1: Kernel */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'kernel'}
            data-dimmed={isDimmed('kernel')}
            onClick={() => setActiveId('kernel')}
            onMouseEnter={() => setActiveId('kernel')}
          >
            <path d="M330 256 L494 316 L330 376 L166 316 Z" className="fill-success-soft stroke-success" strokeWidth={activeId === 'kernel' ? 2.2 : 1.4} />
            <path d="M166 316 L330 376 L330 388 L166 328 Z" className="fill-(--figure-block-side) stroke-success" strokeWidth="1.2" />
            <path d="M494 316 L330 376 L330 388 L494 328 Z" className="fill-success stroke-success" strokeWidth="1.2" />
            {[
              { x: 256, y: 304, tone: 'ok' },
              { x: 330, y: 328, tone: 'ok' },
              { x: 404, y: 304, tone: 'warn' },
            ].map((srv) => (
              <g key={`${srv.x}-${srv.y}`} transform={`translate(${srv.x - 18}, ${srv.y - 22})`}>
                <path d="M18 4 L34 12 L18 20 L2 12 Z" className={srv.tone === 'warn' ? 'fill-warning-soft stroke-warning' : 'fill-(--figure-block-top) stroke-border-strong'} strokeWidth="1.1" />
                <path d="M2 12 L18 20 V30 L2 22 Z" className={srv.tone === 'warn' ? 'fill-warning stroke-warning' : 'fill-success stroke-border-strong'} strokeWidth="1.1" />
                <path d="M34 12 L18 20 V30 L34 22 Z" className={srv.tone === 'warn' ? 'fill-surface-raised stroke-warning' : 'fill-(--figure-block-side) stroke-border-strong'} strokeWidth="1.1" />
              </g>
            ))}
            <line x1="140" y1="316" x2="162" y2="316" className="stroke-success" strokeWidth="1.4" />
            <text x="10" y="313" className="fill-success font-mono text-[10.5px] font-semibold">01 / KERNEL</text>
            <text x="10" y="328" className="fill-ink-muted font-mono text-[9.5px]">Direct OS observation</text>
          </g>

          {/* LAYER 2: Encrypted Fleet Mesh */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'mesh'}
            data-dimmed={isDimmed('mesh')}
            onClick={() => setActiveId('mesh')}
            onMouseEnter={() => setActiveId('mesh')}
          >
            <path d="M330 182 L478 236 L330 290 L182 236 Z" className="fill-surface-raised stroke-live" strokeWidth={activeId === 'mesh' ? 2.2 : 1.4} />
            <path d="M182 236 L330 290 L330 300 L182 246 Z" className="fill-surface stroke-live" strokeWidth="1.1" />
            <path d="M478 236 L330 290 L330 300 L478 246 Z" className="fill-surface-sunken stroke-live" strokeWidth="1.1" />
            <path d="M330 218 L378 234 L330 250 L282 234 Z" className="fill-live stroke-bg" strokeWidth="1.2" />
            <text x="330" y="238" textAnchor="middle" className="fill-bg font-mono text-[9.5px] font-semibold">PQ MESH</text>
            <line x1="482" y1="236" x2="504" y2="236" className="stroke-live" strokeWidth="1.4" />
            <text x="510" y="233" className="fill-live font-mono text-[10.5px] font-semibold">02 / TRANSPORT</text>
            <text x="510" y="248" className="fill-ink-muted font-mono text-[9.5px]">Outbound only, zero ports</text>
          </g>

          {/* LAYER 3: Dual Human Approval */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'approval'}
            data-dimmed={isDimmed('approval')}
            onClick={() => setActiveId('approval')}
            onMouseEnter={() => setActiveId('approval')}
          >
            <path d="M330 110 L462 158 L330 206 L198 158 Z" className="fill-warning-soft stroke-accent" strokeWidth={activeId === 'approval' ? 2.2 : 1.4} />
            <path d="M198 158 L330 206 L330 215 L198 167 Z" className="fill-accent stroke-accent" strokeWidth="1.1" />
            <path d="M462 158 L330 206 L330 215 L462 167 Z" className="fill-surface-raised stroke-accent" strokeWidth="1.1" />
            <rect x="278" y="145" width="104" height="24" className="fill-surface stroke-accent" strokeWidth="1.3" />
            <text x="330" y="161" textAnchor="middle" className="fill-ink font-mono text-[10px] font-semibold">DUAL HUMAN SEAL</text>
            <line x1="140" y1="158" x2="194" y2="158" className="stroke-accent" strokeWidth="1.4" />
            <text x="10" y="155" className="fill-warning font-mono text-[10.5px] font-semibold">03 / HUMAN GATE</text>
            <text x="10" y="170" className="fill-ink-muted font-mono text-[9.5px]">Verified two-person sign-off</text>
          </g>

          {/* LAYER 4: AI Boundary */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'ai'}
            data-dimmed={isDimmed('ai')}
            onClick={() => setActiveId('ai')}
            onMouseEnter={() => setActiveId('ai')}
          >
            <path d="M330 24 L452 70 L330 116 L208 70 Z" className="fill-surface stroke-border-strong" strokeWidth={activeId === 'ai' ? 2.1 : 1.4} strokeDasharray="4 2" />
            <text x="330" y="66" textAnchor="middle" className="fill-ink font-mono text-[10.5px] font-semibold">AI AGENTS AND ASSISTANTS</text>
            <text x="330" y="81" textAnchor="middle" className="fill-ink-muted font-mono text-[9.5px]">Isolated from enforcement</text>
            <line x1="456" y1="70" x2="504" y2="70" className="stroke-danger" strokeWidth="1.4" />
            <text x="510" y="67" className="fill-danger font-mono text-[10.5px] font-semibold">04 / AI BOUNDARY</text>
            <text x="510" y="82" className="fill-ink-muted font-mono text-[9.5px]">Untrusted user space</text>
          </g>
        </svg>
      </div>

      <div className="border-t border-border bg-surface">
        <div className="grid grid-cols-2 border-b border-border sm:grid-cols-4" role="tablist" aria-label="Architecture layers">
          {LAYERS.map((layer) => {
            const selected = layer.id === activeId
            return (
              <button
                key={layer.id}
                type="button"
                role="tab"
                aria-selected={selected}
                onClick={() => setActiveId(layer.id)}
                className={cx(
                  'border-r border-border px-[8px] py-[7px] text-left font-mono text-[11px] last:border-r-0 transition-colors',
                  selected
                    ? 'border-b-2 border-b-live bg-surface-raised font-semibold text-ink'
                    : 'bg-surface text-ink-muted hover:bg-surface-sunken hover:text-ink',
                )}
              >
                {layer.tab}
              </button>
            )
          })}
        </div>

        <div className="space-y-[6px] px-[12px] py-[10px]">
          <div className="flex flex-wrap items-center justify-between gap-[6px]">
            <div className="flex flex-wrap items-center gap-[6px]">
              <span className="font-mono text-label uppercase text-ink-muted">{active.code}</span>
              <Tag tone={active.tone}>{active.badge}</Tag>
            </div>
            <Link to="/docs/architecture/overview" className="font-mono text-code-sm text-link hover:text-ink">
              Read the architecture
            </Link>
          </div>
          <div className="text-caption font-semibold text-ink">{active.title}</div>
          <p className="m-0 text-caption leading-[18px] text-ink-muted">{active.summary}</p>
        </div>
      </div>
    </figure>
  )
}
