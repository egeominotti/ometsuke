import { PNG } from 'pngjs'
import { describe, expect, it } from 'vitest'
import {
  MAX_CLUSTER,
  MAX_TOTAL,
  PIXEL_THRESHOLD,
  closestPair,
  colourDistance,
  comparePng,
  cropTo,
  pixelsPass,
  pngSize,
  regionDiffers,
  type Region,
} from './compare.ts'
import { THEMES, palette } from './sources.ts'

type Rgb = [number, number, number]
const rgb = (hex: string): Rgb => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)) as Rgb

/** A ground with some pixels painted another colour. */
function image(width: number, height: number, ground: Rgb, paint: (x: number, y: number) => Rgb | undefined = () => undefined): Buffer {
  const png = new PNG({ width, height })
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const [r, g, b] = paint(x, y) ?? ground
      const i = (y * width + x) * 4
      png.data.set([r, g, b, 255], i)
    }
  }
  return PNG.sync.write(png)
}

const inside = (r: Region, x: number, y: number): boolean => x >= r.x && x < r.x + r.width && y >= r.y && y < r.y + r.height
const block = (r: Region, colour: Rgb) => (x: number, y: number) => (inside(r, x, y) ? colour : undefined)

const GROUND: Rgb = [21, 22, 25]
const INK: Rgb = [233, 233, 236]
const BLOCK = { x: 60, y: 80, width: 20, height: 20 }
const plain = image(200, 200, GROUND)

describe('the threshold', () => {
  const pairs = THEMES.map((theme) => palette(theme))
  const closest = closestPair(pairs)

  it('measures colours as pixelmatch does: 1 is black against white', () => {
    expect(colourDistance('#000000', '#ffffff')).toBeCloseTo(1, 3)
    expect(colourDistance('#151619', '#151619')).toBe(0)
  })

  it('sits slightly below the closest pair of distinct colours of the theme', () => {
    for (const p of pairs) expect(p.length).toBeGreaterThan(20)
    expect(closest.a).not.toBe(closest.b)
    expect(PIXEL_THRESHOLD).toBeLessThan(closest.distance)
    expect(PIXEL_THRESHOLD).toBeGreaterThanOrEqual(closest.distance * 0.85)
  })

  it('tells apart the two closest colours of the theme', () => {
    const changed = image(200, 200, rgb(closest.a), block(BLOCK, rgb(closest.b)))
    expect(comparePng(image(200, 200, rgb(closest.a)), changed, []).total).toBe(400)
  })
})

describe('comparePng', () => {
  it('finds nothing between equal images', () => {
    const result = comparePng(plain, plain, [])
    expect(result).toMatchObject({ total: 0, largestCluster: 0 })
    expect(pixelsPass(result)).toBe(true)
    expect(PNG.sync.read(result.diff).width).toBe(200)
  })

  it('counts a changed 20×20 block as one cluster of 400 pixels', () => {
    const result = comparePng(plain, image(200, 200, GROUND, block(BLOCK, INK)), [])
    expect(result).toMatchObject({ total: 400, largestCluster: 400 })
    expect(pixelsPass(result)).toBe(false)
  })

  it('has no budget: the floor measured on both platforms is 0', () => {
    expect([MAX_CLUSTER, MAX_TOTAL]).toEqual([0, 0])
  })

  it('fails one differing pixel', () => {
    const one = comparePng(plain, image(200, 200, GROUND, block({ x: 5, y: 5, width: 1, height: 1 }, INK)), [])
    expect(one).toMatchObject({ total: 1, largestCluster: 1 })
    expect(pixelsPass(one)).toBe(false)
  })

  it('counts anti-aliased pixels: an edge softened by one column of blended pixels fails', () => {
    // Pixelmatch reads the blended column as anti-aliasing; left out, it would pass.
    const sharp = image(200, 200, GROUND, block(BLOCK, INK))
    const mid: Rgb = [127, 128, 131]
    const softened = image(200, 200, GROUND, (x, y) => (inside(BLOCK, x, y) ? INK : x === BLOCK.x + BLOCK.width && y >= BLOCK.y && y < BLOCK.y + BLOCK.height ? mid : undefined))
    const result = comparePng(sharp, softened, [])
    expect(result.total).toBe(BLOCK.height)
    expect(pixelsPass(result)).toBe(false)
  })

  it('joins pixels that touch at a corner', () => {
    const diagonal = image(200, 200, GROUND, (x, y) => (x === y && x >= 10 && x < 19 ? INK : undefined))
    expect(comparePng(plain, diagonal, []).largestCluster).toBe(9)
  })

  it('counts scattered pixels one by one', () => {
    const scattered = image(200, 200, GROUND, (x, y) => (x % 4 === 0 && y % 4 === 0 && (y / 4) * 50 + x / 4 < 20 ? INK : undefined))
    expect(comparePng(plain, scattered, [])).toMatchObject({ total: 20, largestCluster: 1 })
  })

  it('ignores the block under a mask', () => {
    expect(comparePng(plain, image(200, 200, GROUND, block(BLOCK, INK)), [BLOCK]).total).toBe(0)
  })

  it('throws on images of different sizes and on a mask outside the image', () => {
    expect(() => comparePng(plain, image(200, 100, GROUND), [])).toThrow(/200×200.*200×100/)
    expect(() => comparePng(plain, plain, [{ x: 190, y: 10, width: 20, height: 5 }])).toThrow()
  })

  it('tells whether a region differs, at the same threshold', () => {
    const faint = image(200, 200, GROUND, block(BLOCK, [26, 27, 30]))
    expect(regionDiffers(plain, faint, BLOCK)).toBe(true)
    expect(regionDiffers(plain, faint, { x: 0, y: 0, width: 50, height: 50 })).toBe(false)
  })

  it('crops an image to the top left', () => {
    expect(pngSize(image(30, 20, GROUND))).toEqual({ width: 30, height: 20 })
    const cropped = PNG.sync.read(cropTo(image(200, 200, GROUND, block(BLOCK, INK)), 70, 90))
    expect([cropped.width, cropped.height]).toEqual([70, 90])
    expect(comparePng(cropTo(plain, 70, 90), PNG.sync.write(cropped), []).total).toBe(100)
  })
})
