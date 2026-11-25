import { describe, expect, it } from 'vitest'
import { windowWords } from './density'

const window15 = { from: '2026-11-25T13:47:30Z', until: '2026-11-25T14:02:30Z', bucket_seconds: 30, total: 6180, buckets: [] }

describe('windowWords', () => {
  it('says "in the last" while the window ends within a minute of now', () => {
    expect(windowWords(window15, new Date('2026-11-25T14:02:30Z'))).toBe('In the last 15 minutes')
    expect(windowWords(window15, new Date('2026-11-25T14:01:45Z'))).toBe('In the last 15 minutes')
    expect(windowWords(window15, new Date('2026-11-25T14:03:30Z'))).toBe('In the last 15 minutes')
  })

  it('names the end of a window that is not now', () => {
    expect(windowWords(window15, new Date('2026-11-25T15:02:30Z'))).toBe('In the 15 minutes before 14:02 UTC')
    expect(windowWords(window15, new Date('2026-11-25T13:02:30Z'))).toBe('In the 15 minutes before 14:02 UTC')
  })

  it('counts the window from its own bounds', () => {
    const hour = { ...window15, from: '2026-11-25T13:02:30Z' }
    expect(windowWords(hour, new Date('2026-11-25T14:02:30Z'))).toBe('In the last 60 minutes')
  })
})
