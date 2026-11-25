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
export const fixtureDensity: components['schemas']['Density'] = {
  from: '2026-11-25T13:47:30Z',
  until: '2026-11-25T14:02:30Z',
  bucket_seconds: 30,
  total: 6180,
  buckets: HEIGHTS.map(bucketOf),
}
