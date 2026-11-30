import { useState } from 'react'
import { Link } from 'react-router'
import { cx, Tag } from '@/components/Primitives'
import { ALL_MCP_TOOLS, ALL_POLICIES } from '@/data/content'
import { buildHeroLayers, type HeroLayerId } from './heroStackData'

export function HeroIsometricStack() {
  const mcpReadOnly = ALL_MCP_TOOLS.filter((t) => t.mode === 'read-only').length
  const mcpProposal = ALL_MCP_TOOLS.filter((t) => t.mode === 'proposal').length
  const layers = buildHeroLayers(mcpReadOnly, mcpProposal, ALL_POLICIES.length)
  const [activeId, setActiveId] = useState<HeroLayerId>('human-seal')
  const active = layers.find((l) => l.id === activeId) ?? layers[0]

  const isDimmed = (id: HeroLayerId) => activeId !== id

  return (
    <figure className="m-0 flex h-full flex-col justify-between border border-border bg-surface-sunken">
      <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[12px] py-[8px]">
        <div className="flex items-center gap-[8px]">
          <span aria-hidden="true" className="om-live-dot inline-block h-[7px] w-[7px] bg-success" />
          <span className="font-mono text-label uppercase tracking-[0.06em] text-ink">
            INTERACTIVE DEFENSE STACK · RING 3 → RING 0
          </span>
        </div>
        <span className="font-mono text-code-sm text-live">CLICK LAYER TO INSPECT</span>
      </div>

      <div className="dot-grid flex flex-1 items-center justify-center p-[12px]">
        <svg
          viewBox="0 0 660 404"
          role="img"
          aria-label="Interactive isometric four-layer Ometsuke security stack: Untrusted AI Agents at top, Four-Eyes Human Seal Gate, Post-Quantum Zero-Trust Hub, and Ring 0 Linux eBPF Kernel Fleet at the foundation"
          className="h-auto w-full max-w-[600px]"
        >
          {/* Vertical cryptographic telemetry spine */}
          <line x1="330" y1="74" x2="330" y2="338" className="om-spine-flow stroke-live" strokeWidth="1.6" />
          <circle cx="330" cy="116" r="3" className="fill-danger" />
          <circle cx="330" cy="182" r="3.2" className="fill-accent" />
          <circle cx="330" cy="256" r="3" className="fill-live" />

          {/* LAYER 1 (Foundation): Ring 0 Linux Kernel eBPF Fleet */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'ring0'}
            data-dimmed={isDimmed('ring0')}
            onClick={() => setActiveId('ring0')}
            onMouseEnter={() => setActiveId('ring0')}
          >
            <path
              d="M330 256 L494 316 L330 376 L166 316 Z"
              className="fill-success-soft stroke-success"
              strokeWidth={activeId === 'ring0' ? 2.2 : 1.4}
            />
            <path d="M166 316 L330 376 L330 388 L166 328 Z" className="fill-(--figure-block-side) stroke-success" strokeWidth="1.2" />
            <path d="M494 316 L330 376 L330 388 L494 328 Z" className="fill-success stroke-success" strokeWidth="1.2" />
            {[
              { x: 256, y: 304, tone: 'ok' },
              { x: 330, y: 328, tone: 'ok' },
              { x: 404, y: 304, tone: 'warn' },
            ].map((srv) => (
              <g key={`${srv.x}-${srv.y}`} transform={`translate(${srv.x - 18}, ${srv.y - 22})`}>
                <path
                  d="M18 4 L34 12 L18 20 L2 12 Z"
                  className={srv.tone === 'warn' ? 'fill-warning-soft stroke-warning' : 'fill-(--figure-block-top) stroke-border-strong'}
                  strokeWidth="1.1"
                />
                <path
                  d="M2 12 L18 20 V30 L2 22 Z"
                  className={srv.tone === 'warn' ? 'fill-warning stroke-warning' : 'fill-success stroke-border-strong'}
                  strokeWidth="1.1"
                />
                <path
                  d="M34 12 L18 20 V30 L34 22 Z"
                  className={srv.tone === 'warn' ? 'fill-surface-raised stroke-warning' : 'fill-(--figure-block-side) stroke-border-strong'}
                  strokeWidth="1.1"
                />
              </g>
            ))}
            <line x1="140" y1="316" x2="162" y2="316" className="stroke-success" strokeWidth="1.4" />
            <text x="10" y="313" className="fill-success font-mono text-[10.5px] font-semibold">
              01 · RING 0 eBPF
            </text>
            <text x="10" y="328" className="fill-ink-muted font-mono text-[9.5px]">
              Cannot be prompt-injected
            </text>
          </g>

          {/* LAYER 2: Post-Quantum Zero-Trust Control Plane */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'pq-hub'}
            data-dimmed={isDimmed('pq-hub')}
            onClick={() => setActiveId('pq-hub')}
            onMouseEnter={() => setActiveId('pq-hub')}
          >
            <path
              d="M330 182 L478 236 L330 290 L182 236 Z"
              className="fill-surface-raised stroke-live"
              strokeWidth={activeId === 'pq-hub' ? 2.2 : 1.4}
            />
            <path d="M182 236 L330 290 L330 300 L182 246 Z" className="fill-surface stroke-live" strokeWidth="1.1" />
            <path d="M478 236 L330 290 L330 300 L478 246 Z" className="fill-surface-sunken stroke-live" strokeWidth="1.1" />
            <path d="M330 218 L378 234 L330 250 L282 234 Z" className="fill-live stroke-bg" strokeWidth="1.2" />
            <text x="330" y="238" textAnchor="middle" className="fill-bg font-mono text-[9.5px] font-semibold">
              PQ-HYBRID
            </text>
            <line x1="482" y1="236" x2="504" y2="236" className="stroke-live" strokeWidth="1.4" />
            <text x="510" y="233" className="fill-live font-mono text-[10.5px] font-semibold">
              02 · PQ ZERO-TRUST
            </text>
            <text x="510" y="248" className="fill-ink-muted font-mono text-[9.5px]">
              ML-DSA-65 + ML-KEM-768
            </text>
          </g>

          {/* LAYER 3: Four-Eyes Human Seal Gate & Audit Chain */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'human-seal'}
            data-dimmed={isDimmed('human-seal')}
            onClick={() => setActiveId('human-seal')}
            onMouseEnter={() => setActiveId('human-seal')}
          >
            <path
              d="M330 110 L462 158 L330 206 L198 158 Z"
              className="fill-warning-soft stroke-accent"
              strokeWidth={activeId === 'human-seal' ? 2.2 : 1.4}
            />
            <path d="M198 158 L330 206 L330 215 L198 167 Z" className="fill-accent stroke-accent" strokeWidth="1.1" />
            <path d="M462 158 L330 206 L330 215 L462 167 Z" className="fill-surface-raised stroke-accent" strokeWidth="1.1" />
            <rect x="280" y="145" width="100" height="24" className="fill-surface stroke-accent" strokeWidth="1.3" />
            <text x="330" y="161" textAnchor="middle" className="fill-ink font-mono text-[10px] font-semibold">
              ✓ FOUR-EYES SEAL
            </text>
            <line x1="140" y1="158" x2="194" y2="158" className="stroke-accent" strokeWidth="1.4" />
            <text x="10" y="155" className="fill-warning font-mono text-[10.5px] font-semibold">
              03 · FOUR-EYES
            </text>
            <text x="10" y="170" className="fill-ink-muted font-mono text-[9.5px]">
              TLC proven · 0 auto-kill
            </text>
          </g>

          {/* LAYER 4 (Top): AI Coding / Ops Agents & MCP */}
          <g
            className="om-iso-layer"
            data-active={activeId === 'ai-agents'}
            data-dimmed={isDimmed('ai-agents')}
            onClick={() => setActiveId('ai-agents')}
            onMouseEnter={() => setActiveId('ai-agents')}
          >
            <path
              d="M330 24 L452 70 L330 116 L208 70 Z"
              className="fill-surface stroke-border-strong"
              strokeWidth={activeId === 'ai-agents' ? 2.1 : 1.4}
              strokeDasharray="4 2"
            />
            <text x="330" y="66" textAnchor="middle" className="fill-ink font-mono text-[10.5px] font-semibold">
              AI AGENTS · MCP · RUNNERS
            </text>
            <text x="330" y="81" textAnchor="middle" className="fill-ink-muted font-mono text-[9.5px]">
              {mcpReadOnly} read-only + {mcpProposal} proposal tools
            </text>
            <line x1="456" y1="70" x2="504" y2="70" className="stroke-danger" strokeWidth="1.4" />
            <text x="510" y="67" className="fill-danger font-mono text-[10.5px] font-semibold">
              04 · UNTRUSTED AI
            </text>
            <text x="510" y="82" className="fill-ink-muted font-mono text-[9.5px]">
              Prompt-injectable Ring 3
            </text>
          </g>
        </svg>
      </div>

      {/* Keyboard-accessible layer tabs + live architectural inspector */}
      <div className="border-t border-border bg-surface">
        <div className="grid grid-cols-2 border-b border-border sm:grid-cols-4" role="tablist" aria-label="Defense stack layers">
          {layers.map((layer) => {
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
                    ? 'bg-surface-raised font-semibold text-ink border-b-2 border-b-live'
                    : 'bg-surface text-ink-muted hover:bg-surface-sunken hover:text-ink',
                )}
              >
                {layer.shortLabel}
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
            <Link to={active.docSlug} className="font-mono text-code-sm text-link hover:text-ink">
              Deep dive →
            </Link>
          </div>
          <div className="text-caption font-semibold text-ink">{active.title}</div>
          <p className="m-0 text-caption leading-[18px] text-ink-muted">{active.summary}</p>
          <div className="border-t border-border pt-[6px] font-mono text-[11px] text-live">{active.proof}</div>
        </div>
      </div>
    </figure>
  )
}
