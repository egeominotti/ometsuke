import type { StageNodeId, StepTone } from './scenarioTypes'

export interface NodePos {
  id: StageNodeId
  idx: number
  x: number
  y: number
  title: string
  sub: string
}

export const STAGE_NODES: NodePos[] = [
  { id: 'ring3', idx: 0, x: 92, y: 210, title: 'RING 3 · AI / PROC', sub: 'Untrusted user space' },
  { id: 'ebpf', idx: 1, x: 230, y: 122, title: 'RING 0 · eBPF', sub: 'Tetragon v1.8.0' },
  { id: 'pqtunnel', idx: 2, x: 370, y: 218, title: 'PQ ZERO-TRUST', sub: 'ML-DSA-65 + HPKE' },
  { id: 'engine', idx: 3, x: 510, y: 122, title: 'HUB · CEL & MCP', sub: 'Graphs & 23 tools' },
  { id: 'seal', idx: 4, x: 648, y: 210, title: 'HUMAN SEAL', sub: 'SHA-256 audit chain' },
]

export const POS_BY_ID = new Map(STAGE_NODES.map((n) => [n.id, n]))

export const BASE_LINKS: [StageNodeId, StageNodeId][] = [
  ['ring3', 'ebpf'],
  ['ebpf', 'pqtunnel'],
  ['pqtunnel', 'engine'],
  ['engine', 'seal'],
]

export function toneFaces(tone: StepTone) {
  switch (tone) {
    case 'critical':
    case 'danger':
      return {
        top: 'fill-danger-soft',
        left: 'fill-danger',
        right: 'fill-surface-raised',
        stroke: 'stroke-danger',
        text: 'fill-danger',
      }
    case 'warning':
      return {
        top: 'fill-warning-soft',
        left: 'fill-warning',
        right: 'fill-surface-raised',
        stroke: 'stroke-warning',
        text: 'fill-warning',
      }
    case 'success':
      return {
        top: 'fill-(--figure-block-top)',
        left: 'fill-success',
        right: 'fill-(--figure-block-side)',
        stroke: 'stroke-success',
        text: 'fill-success',
      }
    case 'live':
    default:
      return {
        top: 'fill-surface-raised',
        left: 'fill-live',
        right: 'fill-surface-sunken',
        stroke: 'stroke-live',
        text: 'fill-live',
      }
  }
}

export interface ConduitGeometry {
  pathD: string | null
  diamondX: number
  diamondY: number
  badgeX: number
  badgeY: number
  leaderY1: number
  leaderY2: number
}

export function buildConduit(
  from: NodePos,
  to: NodePos,
  badgeWidth: number,
  blockedGate?: StageNodeId,
): ConduitGeometry {
  const clampX = (x: number) => Math.min(Math.max(x, badgeWidth / 2 + 12), 728 - badgeWidth / 2)

  if (from.id === to.id) {
    const topY = from.y - (blockedGate === from.id ? 48 : 30)
    return {
      pathD: null,
      diamondX: from.x,
      diamondY: topY,
      badgeX: clampX(from.x),
      badgeY: 26,
      leaderY1: 37,
      leaderY2: topY - 4,
    }
  }

  const idxGap = Math.abs(from.idx - to.idx)
  const midX = (from.x + to.x) / 2

  // Bottom-row horizontal skip (e.g. Human Seal -> PQ Zero-Trust revocation)
  if (idxGap === 2 && from.y > 180 && to.y > 180) {
    const yA = from.y + 4
    const yB = to.y + 4
    const midY = (yA + yB) / 2
    return {
      pathD: `M${from.x} ${yA} L${to.x} ${yB}`,
      diamondX: midX,
      diamondY: midY,
      badgeX: clampX(midX),
      badgeY: 268,
      leaderY1: midY + 8,
      leaderY2: 256,
    }
  }

  // Adjacent zig-zag conduit
  if (idxGap === 1) {
    const yA = from.y - 4
    const yB = to.y - 4
    const midY = (yA + yB) / 2
    return {
      pathD: `M${from.x} ${yA} L${to.x} ${yB}`,
      diamondX: midX,
      diamondY: midY,
      badgeX: clampX(midX),
      badgeY: 26,
      leaderY1: 37,
      leaderY2: midY - 8,
    }
  }

  // Long cross-stage conduit: clean architectural overhead bus above all monoliths
  const busY = 62
  const startY = from.y - (blockedGate === from.id ? 46 : 26)
  const endY = to.y - (blockedGate === to.id ? 46 : 26)
  return {
    pathD: `M${from.x} ${startY} L${from.x} ${busY} L${to.x} ${busY} L${to.x} ${endY}`,
    diamondX: midX,
    diamondY: busY,
    badgeX: clampX(midX),
    badgeY: 26,
    leaderY1: 37,
    leaderY2: busY - 8,
  }
}
