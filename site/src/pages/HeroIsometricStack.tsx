export function HeroIsometricStack() {
  return (
    <figure className="m-0 flex h-full flex-col justify-between border border-border bg-surface-sunken">
      <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[12px] py-[8px]">
        <span className="font-mono text-label uppercase tracking-[0.06em] text-ink">
          ISOMETRIC DEFENSE STACK · RING 3 → RING 0
        </span>
        <span className="font-mono text-code-sm text-live">X25519MLKEM768 · ML-DSA-65</span>
      </div>

      <div className="dot-grid flex flex-1 items-center justify-center p-[14px]">
        <svg
          viewBox="0 0 660 404"
          role="img"
          aria-label="Isometric four-layer Ometsuke security stack: AI Agents at top, Human Seal Gate, Post-Quantum Zero-Trust Hub, and Ring 0 Linux eBPF Kernel Fleet at the foundation"
          className="h-auto w-full max-w-[600px]"
        >
          {/* Vertical cryptographic data spine */}
          <line x1="330" y1="74" x2="330" y2="338" className="stroke-live" strokeWidth="1.5" strokeDasharray="4 3" />

          {/* LAYER 1 (Foundation): Ring 0 Linux Kernel eBPF Fleet */}
          <g>
            <path d="M330 256 L494 316 L330 376 L166 316 Z" className="fill-success-soft stroke-success" strokeWidth="1.5" />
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
            <line x1="140" y1="316" x2="162" y2="316" className="stroke-success" strokeWidth="1.2" />
            <text x="10" y="313" className="fill-success font-mono text-[10.5px] font-semibold">
              01 · RING 0 eBPF
            </text>
            <text x="10" y="328" className="fill-ink-muted font-mono text-[9.5px]">
              Cannot be prompt-injected
            </text>
          </g>

          {/* LAYER 2: Post-Quantum Zero-Trust Control Plane */}
          <g>
            <path d="M330 182 L478 236 L330 290 L182 236 Z" className="fill-surface-raised stroke-live" strokeWidth="1.5" />
            <path d="M182 236 L330 290 L330 300 L182 246 Z" className="fill-surface stroke-live" strokeWidth="1.1" />
            <path d="M478 236 L330 290 L330 300 L478 246 Z" className="fill-surface-sunken stroke-live" strokeWidth="1.1" />
            <path d="M330 218 L372 234 L330 250 L288 234 Z" className="fill-live stroke-bg" strokeWidth="1.2" />
            <text x="330" y="238" textAnchor="middle" className="fill-bg font-mono text-[9.5px] font-semibold">
              PQ-HYBRID
            </text>
            <line x1="482" y1="236" x2="504" y2="236" className="stroke-live" strokeWidth="1.2" />
            <text x="510" y="233" className="fill-live font-mono text-[10.5px] font-semibold">
              02 · PQ ZERO-TRUST
            </text>
            <text x="510" y="248" className="fill-ink-muted font-mono text-[9.5px]">
              HPKE + ML-DSA-65 · 0 ports
            </text>
          </g>

          {/* LAYER 3: Human Seal Gate & Audit Chain */}
          <g>
            <path d="M330 110 L462 158 L330 206 L198 158 Z" className="fill-warning-soft stroke-accent" strokeWidth="1.5" />
            <path d="M198 158 L330 206 L330 215 L198 167 Z" className="fill-accent stroke-accent" strokeWidth="1.1" />
            <path d="M462 158 L330 206 L330 215 L462 167 Z" className="fill-surface-raised stroke-accent" strokeWidth="1.1" />
            <rect x="290" y="145" width="80" height="24" className="fill-surface stroke-accent" strokeWidth="1.2" />
            <text x="330" y="161" textAnchor="middle" className="fill-ink font-mono text-[10px] font-semibold">
              ✓ HUMAN SEAL
            </text>
            <line x1="140" y1="158" x2="194" y2="158" className="stroke-accent" strokeWidth="1.2" />
            <text x="10" y="155" className="fill-warning font-mono text-[10.5px] font-semibold">
              03 · HUMAN GATE
            </text>
            <text x="10" y="170" className="fill-ink-muted font-mono text-[9.5px]">
              SHA-256 chain · 0 auto-kill
            </text>
          </g>

          {/* LAYER 4 (Top): AI Coding / Ops Agents & MCP */}
          <g>
            <path d="M330 24 L452 70 L330 116 L208 70 Z" className="fill-surface stroke-border-strong" strokeWidth="1.4" strokeDasharray="4 2" />
            <text x="330" y="66" textAnchor="middle" className="fill-ink font-mono text-[10.5px] font-semibold">
              AI AGENTS · MCP · RUNNERS
            </text>
            <text x="330" y="81" textAnchor="middle" className="fill-ink-muted font-mono text-[9.5px]">
              21 read-only + 2 proposal tools
            </text>
            <line x1="456" y1="70" x2="504" y2="70" className="stroke-danger" strokeWidth="1.2" />
            <text x="510" y="67" className="fill-danger font-mono text-[10.5px] font-semibold">
              04 · UNTRUSTED AI
            </text>
            <text x="510" y="82" className="fill-ink-muted font-mono text-[9.5px]">
              Prompt-injectable Ring 3
            </text>
          </g>
        </svg>
      </div>

      <div className="grid grid-cols-3 border-t border-border bg-surface text-center font-mono text-code-sm">
        <div className="border-r border-border px-[8px] py-[8px]">
          <div className="font-semibold text-success">Ring 0 Truth</div>
          <div className="text-[11px] text-ink-muted">eBPF LSM &amp; kprobes</div>
        </div>
        <div className="border-r border-border px-[8px] py-[8px]">
          <div className="font-semibold text-live">Post-Quantum</div>
          <div className="text-[11px] text-ink-muted">ML-DSA-65 + X-Wing</div>
        </div>
        <div className="px-[8px] py-[8px]">
          <div className="font-semibold text-warning">Human Sealed</div>
          <div className="text-[11px] text-ink-muted">Zero auto-enforce</div>
        </div>
      </div>
    </figure>
  )
}
