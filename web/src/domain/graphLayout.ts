import type { components } from '../api/generated/schema'

type Graph = components['schemas']['GraphTopology']
export const NODE_WIDTH = 204
export const NODE_HEIGHT = 90
const COLUMN = NODE_WIDTH + 24
const ROW = NODE_HEIGHT + 60
const MARGIN = 24

interface Position { x: number; y: number; rank: number }

/** Give a node its deepest predecessor's rank so every arrow points down, including joins. */
export function graphLayout(graph: Graph) {
  const incoming = new Map(graph.nodes.map((node) => [node.id, 0]))
  const predecessors = new Map<string, Graph['edges']>(graph.nodes.map((node) => [node.id, []]))
  const outgoing = new Map<string, Graph['edges']>(graph.nodes.map((node) => [node.id, []]))
  for (const edge of graph.edges) {
    if (!incoming.has(edge.to) || !outgoing.has(edge.from)) return undefined
    incoming.set(edge.to, (incoming.get(edge.to) ?? 0) + 1)
    outgoing.get(edge.from)?.push(edge)
    predecessors.get(edge.to)?.push(edge)
  }
  const queue = graph.nodes.filter((node) => !incoming.get(node.id)).map((node) => node.id)
  const depth = new Map<string, number>()
  for (const id of queue) {
    for (const edge of outgoing.get(id) ?? []) {
      depth.set(edge.to, Math.max(depth.get(edge.to) ?? 0, (depth.get(id) ?? 0) + 1))
      const remaining = (incoming.get(edge.to) ?? 0) - 1
      incoming.set(edge.to, remaining)
      if (remaining === 0) queue.push(edge.to)
    }
  }
  if (!queue.length || queue.length !== graph.nodes.length) return undefined
  const levels: string[][] = []
  for (const id of queue) (levels[depth.get(id) ?? 0] ??= []).push(id)
  const widest = Math.max(...levels.map((level) => level.length))
  const contentWidth = widest * COLUMN - (COLUMN - NODE_WIDTH)
  const positions = new Map<string, Position>()
  levels.forEach((level, rank) => {
    const inset = MARGIN + (widest - level.length) * COLUMN / 2
    level.forEach((id, index) => positions.set(id, { x: inset + index * COLUMN, y: MARGIN + rank * ROW, rank }))
  })

  // Long branches use separate outer lanes so an arrow cannot run through an intermediate node.
  let lanes = 0
  const lines = graph.edges.map((edge) => {
    const from = positions.get(edge.from)!
    const to = positions.get(edge.to)!
    const siblings = outgoing.get(edge.from)!
    const sourceX = from.x + NODE_WIDTH * (siblings.indexOf(edge) + 1) / (siblings.length + 1)
    const sourceY = from.y + NODE_HEIGHT
    const arrivals = predecessors.get(edge.to)!
    const targetX = to.x + NODE_WIDTH * (arrivals.indexOf(edge) + 1) / (arrivals.length + 1)
    const bend = sourceY + 38 + (siblings.indexOf(edge) - 1) * 7
    let path = 'M ' + sourceX + ' ' + sourceY + ' V ' + bend
    if (to.rank > from.rank + 1) {
      const lane = MARGIN + contentWidth + 20 + 12 * lanes++
      path += ' H ' + lane + ' V ' + (to.y - 20)
    }
    path += ' H ' + targetX + ' V ' + (to.y - 3)
    return { edge, path, labelX: sourceX, labelY: sourceY + 18 }
  })
  return { positions, lines, width: contentWidth + 2 * MARGIN + lanes * 12 + 16, height: (levels.length - 1) * ROW + NODE_HEIGHT + 2 * MARGIN }
}
