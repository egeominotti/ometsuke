/* Pixel identity (plan Decision 8): at most 0.1% of the pixels differ at pixelmatch threshold 0.1. */
import pixelmatch from 'pixelmatch'
import { PNG } from 'pngjs'

export const PIXEL_THRESHOLD = 0.1
export const MAX_DIFF_RATIO = 0.001

export type Region = { x: number; y: number; width: number; height: number }

/** The colour painted over a mask on both images, so the masked pixels are equal. */
const MASK: readonly [number, number, number] = [255, 0, 255]

function read(png: Buffer): PNG {
  return PNG.sync.read(png)
}

function checkRegion(image: PNG, r: Region): void {
  const whole = [r.x, r.y, r.width, r.height].every(Number.isInteger)
  if (!whole || r.x < 0 || r.y < 0 || r.width < 1 || r.height < 1 || r.x + r.width > image.width || r.y + r.height > image.height) {
    throw new Error(`region ${JSON.stringify(r)} is not inside the ${String(image.width)}×${String(image.height)} image`)
  }
}

function paint(image: PNG, r: Region): void {
  checkRegion(image, r)
  for (let y = r.y; y < r.y + r.height; y++) {
    for (let x = r.x; x < r.x + r.width; x++) {
      const i = (y * image.width + x) * 4
      image.data[i] = MASK[0]
      image.data[i + 1] = MASK[1]
      image.data[i + 2] = MASK[2]
      image.data[i + 3] = 255
    }
  }
}

function sameSize(a: PNG, b: PNG): void {
  if (a.width !== b.width || a.height !== b.height) {
    throw new Error(`the images differ in size: ${String(a.width)}×${String(a.height)} and ${String(b.width)}×${String(b.height)}`)
  }
}

/** The share of pixels that differ once the masks are painted on both images, and the diff image. */
export function comparePng(expected: Buffer, actual: Buffer, masks: Region[]): { ratio: number; diff: Buffer } {
  const a = read(expected)
  const b = read(actual)
  sameSize(a, b)
  for (const mask of masks) {
    paint(a, mask)
    paint(b, mask)
  }
  const diff = new PNG({ width: a.width, height: a.height })
  const count = pixelmatch(a.data, b.data, diff.data, a.width, a.height, { threshold: PIXEL_THRESHOLD })
  return { ratio: count / (a.width * a.height), diff: PNG.sync.write(diff) }
}

function crop(image: PNG, r: Region): PNG {
  checkRegion(image, r)
  const out = new PNG({ width: r.width, height: r.height })
  PNG.bitblt(image, out, r.x, r.y, r.width, r.height, 0, 0)
  return out
}

/** Whether any pixel inside the region differs: an approved region that does not is stale. */
export function regionDiffers(expected: Buffer, actual: Buffer, region: Region): boolean {
  const a = read(expected)
  const b = read(actual)
  sameSize(a, b)
  const ca = crop(a, region)
  const cb = crop(b, region)
  return pixelmatch(ca.data, cb.data, null, region.width, region.height, { threshold: PIXEL_THRESHOLD }) > 0
}
