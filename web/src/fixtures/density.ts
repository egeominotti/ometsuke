import type { components } from '../api/generated/schema'

/** The window of the mockups: 15 minutes ending at the fixture clock. Task 12 fills the buckets. */
export const fixtureDensity: components['schemas']['Density'] = {
  from: '2026-11-25T13:47:30Z',
  until: '2026-11-25T14:02:30Z',
  bucket_seconds: 30,
  total: 6180,
  buckets: [],
}
