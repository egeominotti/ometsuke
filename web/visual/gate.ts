/* The identity gate: what makes a screen equal to its mockup. The page has the mockup's size within
   a pixel, its pixels pass the strict comparison of compare.ts, its visible text is equal, and its
   seals and filled tags have the mockup's colours and its bordered elements its corner radii, except where an approval covers a difference.
   An approval whose difference did not occur is stale and fails too. */
import { settleText, type Approval } from './approvals.ts'
import { MAX_CLUSTER, MAX_TOTAL, comparePng, cropTo, pixelsPass, pngSize, regionDiffers, type Region } from './compare.ts'
import { diffLines } from './text.ts'

/** A seal or a filled capital tag as drawn. */
export interface Mark {
  symbol?: string
  text: string
  color: string
  background: string
  border: string
}

/** A bordered element with rounded corners, named by its text. */
export interface Corner {
  text: string
  radius: string
}

export interface Capture {
  /** The whole document, not only the viewport. */
  png: Buffer
  /** The document's scroll width and height. */
  size: { width: number; height: number }
  lines: string[]
  marks: Mark[]
  corners: Corner[]
}

export interface Verdict {
  /** Empty when the screen passes. */
  problems: string[]
  diff: Buffer
  missing: string[]
  extra: string[]
}

const SIZE_TOLERANCE = 1

const hasRegion = (a: Approval): a is Approval & { region: Region } => a.region !== undefined
const describe = (a: Approval): string => `${a.screen} ${a.theme} ${a.kind}: ${a.expected ?? a.actual ?? JSON.stringify(a.region)}`

function firstDifference(expected: unknown[], actual: unknown[]): string {
  const i = expected.findIndex((m, k) => JSON.stringify(m) !== JSON.stringify(actual[k]))
  const at = i < 0 ? expected.length : i
  return `entry ${String(at)}: expected ${JSON.stringify(expected[at])}, got ${JSON.stringify(actual[at])}`
}

/** Judges the interface's capture against the mockup's, with the approvals of that screen and theme. */
export function judge(expected: Capture, actual: Capture, approvals: Approval[]): Verdict {
  const problems: string[] = []
  const e = expected.size
  const a = actual.size
  if (Math.abs(e.width - a.width) > SIZE_TOLERANCE || Math.abs(e.height - a.height) > SIZE_TOLERANCE) {
    problems.push(`size: the page is ${String(a.width)}×${String(a.height)}, the mockup ${String(e.width)}×${String(e.height)}`)
  }

  // Pixels are compared over the part both images have; a size difference already failed above.
  const ei = pngSize(expected.png)
  const ai = pngSize(actual.png)
  const width = Math.min(ei.width, ai.width)
  const height = Math.min(ei.height, ai.height)
  const left = cropTo(expected.png, width, height)
  const right = cropTo(actual.png, width, height)
  const regions = approvals.filter(hasRegion)
  const pixels = comparePng(left, right, regions.map((r) => r.region))
  if (!pixelsPass(pixels)) {
    problems.push(
      `pixels: ${String(pixels.total)} differ (at most ${String(MAX_TOTAL)}), ` +
        `the largest cluster has ${String(pixels.largestCluster)} (at most ${String(MAX_CLUSTER)})`,
    )
  }

  const text = settleText(diffLines(expected.lines, actual.lines), approvals)
  if (text.missing.length + text.extra.length > 0) {
    problems.push(`text: ${String(text.missing.length)} lines missing, ${String(text.extra.length)} extra`)
  }
  if (JSON.stringify(actual.marks) !== JSON.stringify(expected.marks)) {
    problems.push(`marks: ${firstDifference(expected.marks, actual.marks)}`)
  }
  if (JSON.stringify(actual.corners) !== JSON.stringify(expected.corners)) {
    problems.push(`corners: ${firstDifference(expected.corners, actual.corners)}`)
  }

  const stale = [...text.stale, ...regions.filter((r) => !regionDiffers(left, right, r.region))]
  for (const s of stale) problems.push(`remove the stale approval: ${describe(s)}`)
  return { problems, diff: pixels.diff, missing: text.missing, extra: text.extra }
}
