import { PNG } from 'pngjs'
import { describe, expect, it } from 'vitest'
import { parseApprovals } from './approvals.ts'
import { judge, type Capture } from './gate.ts'

const GROUND = [21, 22, 25]
const INK = [233, 233, 236]

function page(width: number, height: number, lines: string[] = ['Overview'], ink?: { x: number; y: number; w: number; h: number }): Capture {
  const png = new PNG({ width, height })
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const inside = ink !== undefined && x >= ink.x && x < ink.x + ink.w && y >= ink.y && y < ink.y + ink.h
      png.data.set([...(inside ? INK : GROUND), 255], (y * width + x) * 4)
    }
  }
  return { png: PNG.sync.write(png), size: { width, height }, lines, marks: [], corners: [] }
}

const kinds = (problems: string[]): string[] => problems.map((p) => p.slice(0, p.indexOf(':')))
const region = (x: number, y: number, width: number, height: number) =>
  parseApprovals([{ screen: 'Main.dc.html', theme: 'dark', kind: 'region', region: { x, y, width, height }, reason: 'r' }])

describe('judge', () => {
  const reference = page(100, 80)

  it('passes an equal page', () => {
    expect(judge(reference, page(100, 80), []).problems).toEqual([])
  })

  it('allows a page one pixel larger or smaller, not two', () => {
    expect(kinds(judge(reference, page(101, 79), []).problems)).toEqual([])
    expect(kinds(judge(reference, page(100, 82), []).problems)).toEqual(['size'])
  })

  it('fails on pixels, text and marks, and lists every problem', () => {
    const wrong = { ...page(100, 80, ['Overvue'], { x: 10, y: 10, w: 3, h: 3 }), marks: [{ text: '✓', color: 'a', background: 'b', border: 'c' }] }
    expect(kinds(judge(reference, wrong, []).problems)).toEqual(['pixels', 'text', 'marks'])
  })

  it('fails on a corner radius', () => {
    const square = { ...reference, corners: [{ text: 'Operator', radius: '0px 0px 0px 0px' }] }
    expect(kinds(judge({ ...reference, corners: [{ text: 'Operator', radius: '2px 2px 2px 2px' }] }, square, []).problems)).toEqual(['corners'])
  })

  it('lets an approved region differ, and reports a region that does not as stale', () => {
    const inked = page(100, 80, ['Overview'], { x: 10, y: 10, w: 20, h: 20 })
    expect(judge(reference, inked, region(5, 5, 30, 30)).problems).toEqual([])
    expect(judge(reference, reference, region(5, 5, 30, 30)).problems).toEqual([
      'remove the stale approval: Main.dc.html dark region: {"x":5,"y":5,"width":30,"height":30}',
    ])
  })

  it('compares the overflow beyond the viewport, since captures hold the whole page', () => {
    const tall = page(100, 120)
    const ruleRemoved = page(100, 120, ['Overview'], { x: 0, y: 100, w: 100, h: 1 })
    expect(kinds(judge(tall, ruleRemoved, []).problems)).toEqual(['pixels'])
  })
})
