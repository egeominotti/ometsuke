import { cx } from '@/components/Primitives'
import type { ScenarioStep, StepTone } from './scenarioTypes'
import { BASE_LINKS, buildConduit, type NodePos, POS_BY_ID, STAGE_NODES, toneFaces } from './stageGeometry'

function IsometricMonolith({
  node,
  active,
  primary,
  blocked,
  tone,
}: {
  node: NodePos
  active: boolean
  primary: boolean
  blocked: boolean
  tone: StepTone
}) {
  const faces = toneFaces(tone)
  return (
    <g transform={`translate(${node.x}, ${node.y})`}>
      <path d="M0 32 L42 12 L0 -8 L-42 12 Z" className="fill-surface-sunken stroke-border" strokeWidth={1} />
      <path
        d="M-32 4 L0 20 V30 L-32 14 Z"
        className={cx(active ? faces.left : 'fill-surface', active ? faces.stroke : 'stroke-border-strong')}
        strokeWidth={1.2}
      />
      <path
        d="M32 4 L0 20 V30 L32 14 Z"
        className={cx(active ? faces.right : 'fill-surface-sunken', active ? faces.stroke : 'stroke-border-strong')}
        strokeWidth={1.2}
      />
      <path
        d="M0 -24 L32 -8 L0 8 L-32 -8 Z"
        className={cx(active ? faces.top : 'fill-surface-raised', active ? faces.stroke : 'stroke-border-strong')}
        strokeWidth={active ? 1.5 : 1.1}
        strokeDasharray={blocked ? '4 2' : undefined}
      />
      <path
        d="M-32 -8 L0 8 V16 L-32 0 Z"
        className={cx(active ? faces.left : 'fill-surface', active ? faces.stroke : 'stroke-border-strong')}
        strokeWidth={1.2}
      />
      <path
        d="M32 -8 L0 8 V16 L32 0 Z"
        className={cx(active ? faces.right : 'fill-surface-sunken', active ? faces.stroke : 'stroke-border-strong')}
        strokeWidth={1.2}
      />
      {active && <path d="M0 -14 L10 -9 L0 -4 L-10 -9 Z" className={cx(faces.left, 'stroke-bg')} strokeWidth={1} />}
      {primary && (
        <g className={cx('fill-none', faces.stroke)} strokeWidth={1.8}>
          <path d="M-44 -20 V-30 H-34" />
          <path d="M34 -30 H44 V-20" />
          <path d="M-44 26 V36 H-34" />
          <path d="M34 36 H44 V26" />
        </g>
      )}
      {blocked && (
        <g>
          <rect x={-36} y={-44} width={72} height={16} className="fill-danger-soft stroke-danger" strokeWidth={1.2} />
          <text x={0} y={-33} textAnchor="middle" className="fill-danger font-mono text-[9px] font-semibold">
            GATE BLOCKED
          </text>
        </g>
      )}
      <text
        x={0}
        y={50}
        textAnchor="middle"
        className={cx('font-mono text-[10px] font-semibold', active ? 'fill-ink' : 'fill-ink-muted')}
      >
        {node.title}
      </text>
      <text x={0} y={63} textAnchor="middle" className="fill-ink-muted font-mono text-[9px]">
        {node.sub}
      </text>
    </g>
  )
}

export function IsometricScenarioStage({ step, scenarioTitle }: { step: ScenarioStep; scenarioTitle: string }) {
  const from = POS_BY_ID.get(step.fromNode) ?? STAGE_NODES[0]
  const to = POS_BY_ID.get(step.toNode) ?? STAGE_NODES[0]
  const faces = toneFaces(step.tone)
  const labelText = from.id === to.id ? step.packetLabel : `${step.packetLabel} ${to.x > from.x ? '→' : '←'}`
  const badgeWidth = Math.max(128, labelText.length * 6.8 + 20)
  const geo = buildConduit(from, to, badgeWidth, step.blockedGate)

  return (
    <div className="dot-grid border border-border bg-surface-sunken p-[12px]">
      <svg
        viewBox="0 0 740 302"
        role="img"
        aria-label={`${scenarioTitle} — Step ${step.index} of 5: ${step.title}. Active flow from ${from.title} to ${to.title} carrying ${step.packetLabel}.`}
        className="h-auto w-full"
      >
        <path
          d="M40 210 L230 96 L370 218 L510 96 L700 210"
          fill="none"
          className="stroke-border"
          strokeWidth={1}
          strokeDasharray="3 4"
        />

        {BASE_LINKS.map(([aId, bId]) => {
          const a = POS_BY_ID.get(aId)
          const b = POS_BY_ID.get(bId)
          if (!a || !b) return null
          return (
            <line
              key={`${aId}-${bId}`}
              x1={a.x}
              y1={a.y + 4}
              x2={b.x}
              y2={b.y + 4}
              className="stroke-border-strong"
              strokeWidth={1.2}
              strokeDasharray="4 4"
            />
          )
        })}

        {geo.pathD && (
          <path d={geo.pathD} fill="none" className={faces.stroke} strokeWidth={2.6} strokeLinejoin="miter" />
        )}

        {STAGE_NODES.map((node) => (
          <IsometricMonolith
            key={node.id}
            node={node}
            active={step.activeNodes.includes(node.id)}
            primary={node.id === step.toNode}
            blocked={step.blockedGate === node.id}
            tone={step.tone}
          />
        ))}

        <line
          x1={geo.diamondX}
          y1={geo.leaderY1}
          x2={geo.diamondX}
          y2={geo.leaderY2}
          className={faces.stroke}
          strokeWidth={1.2}
          strokeDasharray="3 3"
        />
        {geo.pathD && (
          <path
            d={`M${geo.diamondX} ${geo.diamondY - 7} L${geo.diamondX + 10} ${geo.diamondY} L${geo.diamondX} ${geo.diamondY + 7} L${geo.diamondX - 10} ${geo.diamondY} Z`}
            className={cx(faces.left, 'stroke-bg')}
            strokeWidth={1.3}
          />
        )}

        <g transform={`translate(${geo.badgeX}, ${geo.badgeY})`}>
          <rect
            x={-badgeWidth / 2}
            y={-12}
            width={badgeWidth}
            height={22}
            className={cx('fill-surface', faces.stroke)}
            strokeWidth={1.4}
          />
          <text x={0} y={2} textAnchor="middle" className={cx('font-mono text-[10px] font-semibold', faces.text)}>
            {labelText}
          </text>
        </g>
      </svg>
    </div>
  )
}
