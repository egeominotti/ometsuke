import { PNG } from 'pngjs'
import { describe, expect, it } from 'vitest'
import { MAX_DIFF_RATIO, PIXEL_THRESHOLD, comparePng, regionDiffers, type Region } from './compare.ts'

type Rgb = [number, number, number]

function image(width: number, height: number, ground: Rgb, block?: Region & { colour: Rgb }): Buffer {
  const png = new PNG({ width, height })
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const inside = block && x >= block.x && x < block.x + block.width && y >= block.y && y < block.y + block.height
      const [r, g, b] = inside ? block.colour : ground
      const i = (y * width + x) * 4
      png.data[i] = r
      png.data[i + 1] = g
      png.data[i + 2] = b
      png.data[i + 3] = 255
    }
  }
  return PNG.sync.write(png)
}

const GROUND: Rgb = [21, 22, 25]
const BLOCK = { x: 60, y: 80, width: 20, height: 20 }

describe('comparePng', () => {
  it('uses the limits of the plan', () => {
    expect(PIXEL_THRESHOLD).toBe(0.1)
    expect(MAX_DIFF_RATIO).toBe(0.001)
  })

  it('finds nothing between equal images', () => {
    const { ratio, diff } = comparePng(image(200, 200, GROUND), image(200, 200, GROUND), [])
    expect(ratio).toBe(0)
    expect(PNG.sync.read(diff).width).toBe(200)
  })

  it('counts a changed 20×20 block in a 200×200 image as 1%', () => {
    const changed = image(200, 200, GROUND, { ...BLOCK, colour: [233, 233, 236] })
    expect(comparePng(image(200, 200, GROUND), changed, []).ratio).toBe(0.01)
  })

  it('ignores the block under a mask', () => {
    const changed = image(200, 200, GROUND, { ...BLOCK, colour: [233, 233, 236] })
    expect(comparePng(image(200, 200, GROUND), changed, [BLOCK]).ratio).toBe(0)
  })

  it('throws on images of different sizes', () => {
    expect(() => comparePng(image(200, 200, GROUND), image(200, 100, GROUND), [])).toThrow(/200×200.*200×100/)
  })

  it('throws on a mask outside the image', () => {
    expect(() => comparePng(image(20, 20, GROUND), image(20, 20, GROUND), [{ x: 10, y: 10, width: 20, height: 5 }])).toThrow()
  })

  it('tells whether a region differs', () => {
    const changed = image(200, 200, GROUND, { ...BLOCK, colour: [233, 233, 236] })
    expect(regionDiffers(image(200, 200, GROUND), changed, BLOCK)).toBe(true)
    expect(regionDiffers(image(200, 200, GROUND), changed, { x: 0, y: 0, width: 50, height: 50 })).toBe(false)
  })
})
