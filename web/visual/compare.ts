/* Pixel identity. A pixel differs when its colour is further from the mockup's than the two closest
   distinct colours of the theme are from each other; anti-aliased pixels count like any other. A
   screen passes when no 8-connected cluster of differing pixels is larger than MAX_CLUSTER and they
   number MAX_TOTAL at most. */
import pixelmatch from 'pixelmatch'
import { PNG } from 'pngjs'
import { THEMES, palette } from './sources.ts'

/* The budget is the floor, and the floor is 0. Measured on 2026-11-25 with anti-aliased pixels
   included, every screen in both themes differed by 0 pixels from its mockup on macOS (Chromium of
   Playwright 1.65, Apple Silicon) and on Linux (the same Chromium, Debian 13, x86-64), even at a
   threshold of 0. So any differing pixel fails, and an approval is the only allowance: with 8 in a
   cluster and 200 in all, a Pause icon swapped for Resume (17 pixels, most of them anti-aliased)
   and a 4px radius on an unbordered button passed. */
export const MAX_CLUSTER = 0
export const MAX_TOTAL = 0
/** How far below the closest pair the threshold sits: the margin covers pixelmatch's lookup tables. */
const MARGIN = 0.9

export type Region = { x: number; y: number; width: number; height: number }

const linear = (c: number): number => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)

/** Toe-corrected OKLab lightness and a, b of a `#rrggbb` colour, as pixelmatch 8 computes them. */
function oklab(hex: string): [number, number, number] {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => linear(parseInt(hex.slice(i, i + 2), 16) / 255))
  const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b)
  const m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b)
  const s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b)
  const L = 0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s
  const [k1, k2] = [0.206, 0.03]
  const k3 = (1 + k1) / (1 + k2)
  const x = k3 * L - k1
  const lr = 0.5 * (x + Math.sqrt(x * x + 4 * k2 * k3 * L))
  return [lr, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s]
}

/** pixelmatch's HyAB distance in OKLab: 0 for equal colours, 1 for black against white. */
export function colourDistance(a: string, b: string): number {
  const [l1, a1, b1] = oklab(a)
  const [l2, a2, b2] = oklab(b)
  return Math.abs(l1 - l2) + Math.hypot(a1 - a2, b1 - b2)
}

/** The closest pair of distinct colours within any one of the palettes. */
export function closestPair(palettes: string[][]): { a: string; b: string; distance: number } {
  let best = { a: '', b: '', distance: Infinity }
  for (const colours of palettes) {
    colours.forEach((a, i) => {
      for (const b of colours.slice(i + 1)) {
        const distance = colourDistance(a, b)
        if (distance > 0 && distance < best.distance) best = { a, b, distance }
      }
    })
  }
  if (best.distance === Infinity) throw new Error('no two distinct colours to derive the threshold from')
  return best
}

/** Derived when the check starts, from tokens.json and figure.css in both themes. */
export const PIXEL_THRESHOLD = MARGIN * closestPair(THEMES.map(palette)).distance

function read(png: Buffer): PNG {
  return PNG.sync.read(png)
}

function checkRegion(image: PNG, r: Region): void {
  const whole = [r.x, r.y, r.width, r.height].every(Number.isInteger)
  if (!whole || r.x < 0 || r.y < 0 || r.width < 1 || r.height < 1 || r.x + r.width > image.width || r.y + r.height > image.height) {
    throw new Error(`region ${JSON.stringify(r)} is not inside the ${String(image.width)}×${String(image.height)} image`)
  }
}

/** Paints a mask in magenta, so the masked pixels are equal on both images. */
function paint(image: PNG, r: Region): void {
  checkRegion(image, r)
  for (let y = r.y; y < r.y + r.height; y++) {
    for (let x = r.x; x < r.x + r.width; x++) image.data.set([255, 0, 255, 255], (y * image.width + x) * 4)
  }
}

function crop(image: PNG, r: Region): PNG {
  checkRegion(image, r)
  const out = new PNG({ width: r.width, height: r.height })
  PNG.bitblt(image, out, r.x, r.y, r.width, r.height, 0, 0)
  return out
}

/** The width and height a PNG declares in its header. */
export function pngSize(png: Buffer): { width: number; height: number } {
  if (png.length < 24 || png.toString('latin1', 12, 16) !== 'IHDR') throw new Error('not a PNG')
  return { width: png.readUInt32BE(16), height: png.readUInt32BE(20) }
}

/** The top left `width`×`height` of an image. */
export function cropTo(png: Buffer, width: number, height: number): Buffer {
  return PNG.sync.write(crop(read(png), { x: 0, y: 0, width, height }))
}

/** The size of the largest 8-connected group of set cells of a mask. */
function largestCluster(mask: Uint8Array, width: number, height: number): number {
  const seen = new Uint8Array(mask.length)
  const stack: number[] = []
  let largest = 0
  for (let start = 0; start < mask.length; start++) {
    if (!mask[start] || seen[start]) continue
    let size = 0
    seen[start] = 1
    stack.push(start)
    while (stack.length > 0) {
      const i = stack.pop() ?? 0
      size++
      const x = i % width
      const y = (i - x) / width
      for (let dy = -1; dy <= 1; dy++) {
        for (let dx = -1; dx <= 1; dx++) {
          const nx = x + dx
          const ny = y + dy
          const n = ny * width + nx
          if (nx < 0 || ny < 0 || nx >= width || ny >= height || !mask[n] || seen[n]) continue
          seen[n] = 1
          stack.push(n)
        }
      }
    }
    largest = Math.max(largest, size)
  }
  return largest
}

export interface PixelDiff {
  /** Differing pixels, anti-aliased ones included. */
  total: number
  /** The largest 8-connected cluster of them. */
  largestCluster: number
  /** The differing pixels in red over a faded copy of the expected image. */
  diff: Buffer
}

function sameSize(a: PNG, b: PNG): void {
  if (a.width !== b.width || a.height !== b.height) {
    throw new Error(`the images differ in size: ${String(a.width)}×${String(a.height)} and ${String(b.width)}×${String(b.height)}`)
  }
}

function differ(a: PNG, b: PNG): PixelDiff {
  sameSize(a, b)
  const { width, height } = a
  const options = { threshold: PIXEL_THRESHOLD, includeAA: true }
  const drawn = new PNG({ width, height })
  const total = pixelmatch(a.data, b.data, drawn.data, width, height, { ...options, diffMask: true })
  const mask = new Uint8Array(width * height)
  for (let i = 0; i < mask.length; i++) mask[i] = drawn.data[i * 4 + 3] === 255 ? 1 : 0
  const diff = new PNG({ width, height })
  pixelmatch(a.data, b.data, diff.data, width, height, options)
  return { total, largestCluster: total === 0 ? 0 : largestCluster(mask, width, height), diff: PNG.sync.write(diff) }
}

/** The differing pixels once the masks are painted on both images. */
export function comparePng(expected: Buffer, actual: Buffer, masks: Region[]): PixelDiff {
  const a = read(expected)
  const b = read(actual)
  sameSize(a, b)
  for (const mask of masks) {
    paint(a, mask)
    paint(b, mask)
  }
  return differ(a, b)
}

export function pixelsPass(d: PixelDiff): boolean {
  return d.largestCluster <= MAX_CLUSTER && d.total <= MAX_TOTAL
}

/** Whether any pixel inside the region differs: an approved region that does not is stale. */
export function regionDiffers(expected: Buffer, actual: Buffer, region: Region): boolean {
  const a = read(expected)
  const b = read(actual)
  sameSize(a, b)
  return differ(crop(a, region), crop(b, region)).total > 0
}
