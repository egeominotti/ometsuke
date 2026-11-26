import type { components } from '../api/generated/schema'

type Bucket = components['schemas']['DensityBucket']

const FROM = Date.parse('2026-11-25T13:47:30Z')

/** The square heights of the strip in Main:159, oldest first. */
const HEIGHTS = [4, 4, 5, 4, 4, 5, 4, 4, 4, 5, 4, 4, 4, 5, 4, 4, 4, 5, 4, 4, 5, 4, 4, 4, 5, 4, 6, 4, 4, 9]

// Each bucket's routine squares x 50 - 17 (- 27 in the first) low entries, at 50 a square; bucket
// 26 tops its column with one medium square, bucket 29 with one medium and three high (Main:162-163).
function bucketOf(height: number, i: number): Bucket {
  const louder = i === 26 ? 1 : i === 29 ? 4 : 0
  const bucket = { start: new Date(FROM + i * 30_000).toISOString(), low: (height - louder) * 50 - (i === 0 ? 27 : 17), medium: 0, high: 0, critical: 0 }
  if (i === 26) return { ...bucket, medium: 50 }
  if (i === 29) return { ...bucket, medium: 50, high: 100, critical: 50 }
  return bucket
}

/** The window of the mockups: 15 minutes ending at the fixture clock, 6,180 entries in all. */
const fixtureDensity: components['schemas']['Density'] = {
  from: '2026-11-25T13:47:30Z',
  until: '2026-11-25T14:02:30Z',
  bucket_seconds: 30,
  total: 6180,
  buckets: HEIGHTS.map(bucketOf),
}

/** The longer watch windows regroup the same fixture counts into 30 wider columns. */
export function densityInWindow(windowSeconds?: number): components['schemas']['Density'] {
  if (windowSeconds === undefined) return fixtureDensity
  const bucketCount = fixtureDensity.buckets.length
  const bucketSeconds = windowSeconds / bucketCount
  const step = bucketSeconds * 1000
  const newest = Date.parse(fixtureDensity.until) - 1
  const until = (Math.floor(newest / step) + 1) * step
  const from = until - windowSeconds * 1000
  const buckets = Array.from({ length: bucketCount }, (_, i) => ({
    start: new Date(from + i * step).toISOString(), low: 0, medium: 0, high: 0, critical: 0,
  }))
  let total = 0
  for (const source of fixtureDensity.buckets) {
    const bucket = buckets[Math.floor((Date.parse(source.start) - from) / step)]
    if (bucket === undefined) continue
    bucket.low += source.low
    bucket.medium += source.medium
    bucket.high += source.high
    bucket.critical += source.critical
    total += source.low + source.medium + source.high + source.critical
  }
  return { from: new Date(from).toISOString(), until: new Date(until).toISOString(), bucket_seconds: bucketSeconds, total, buckets }
}
