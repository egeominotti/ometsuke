import { describe, expect, it } from 'vitest'
import { axisLabels, densityColumns, densitySummary, legendWords, windowWords } from './density'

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

const bucket = (i: number, counts: Partial<Record<'low' | 'medium' | 'high' | 'critical', number>> = {}) => ({
  start: new Date(Date.parse(window15.from) + i * 30_000).toISOString(),
  low: 0,
  medium: 0,
  high: 0,
  critical: 0,
  ...counts,
})

/** The heights of Main:159; routine squares x 50 - 17 (- 27 in bucket 0), and the two loud buckets. */
const HEIGHTS = [4, 4, 5, 4, 4, 5, 4, 4, 4, 5, 4, 4, 4, 5, 4, 4, 4, 5, 4, 4, 5, 4, 4, 4, 5, 4, 6, 4, 4, 9]
const mockupBuckets = HEIGHTS.map((h, i) => {
  if (i === 26) return bucket(i, { low: (h - 1) * 50 - 17, medium: 50 })
  if (i === 29) return bucket(i, { low: (h - 4) * 50 - 17, medium: 50, high: 100, critical: 50 })
  return bucket(i, { low: h * 50 - (i === 0 ? 27 : 17) })
})

describe('densityColumns', () => {
  it('draws the counts of the mockup at 50 events a square', () => {
    const d = { ...window15, buckets: mockupBuckets }
    expect(mockupBuckets.reduce((n, b) => n + b.low + b.medium + b.high + b.critical, 0)).toBe(6180)
    const { perSquare, columns } = densityColumns(d)
    expect(perSquare).toBe(50)
    expect(columns.map((c) => c.routine + c.medium + c.high)).toEqual(HEIGHTS)
    expect(columns[26]).toEqual({ routine: 5, medium: 1, high: 0 })
    expect(columns[29]).toEqual({ routine: 5, medium: 1, high: 3 })
  })

  it('draws the recording one event a square', () => {
    const buckets = Array.from({ length: 30 }, (_, i) =>
      i === 29 ? bucket(i, { low: 7, critical: 1 }) : [21, 23, 26].includes(i) ? bucket(i, { low: 1 }) : bucket(i),
    )
    const { perSquare, columns } = densityColumns({ ...window15, total: 11, buckets })
    expect(perSquare).toBe(1)
    expect(columns[29]).toEqual({ routine: 7, medium: 0, high: 1 })
    expect(columns[21]).toEqual({ routine: 1, medium: 0, high: 0 })
    expect(columns[0]).toEqual({ routine: 0, medium: 0, high: 0 })
  })

  it('takes the next step of the scale when a column would need more than 9 squares', () => {
    expect(densityColumns({ ...window15, buckets: [bucket(0, { low: 10 })] }).perSquare).toBe(2)
    expect(densityColumns({ ...window15, buckets: [bucket(0, { low: 9 })] }).perSquare).toBe(1)
    expect(densityColumns({ ...window15, buckets: [bucket(0, { low: 4501 })] }).perSquare).toBe(1000)
  })

  it('ends on counts that are not finite numbers, drawing them as no squares', () => {
    for (const bad of [Number.NaN, Number.POSITIVE_INFINITY, -5]) {
      const { perSquare, columns } = densityColumns({ ...window15, buckets: [bucket(0, { low: bad, medium: 3 }), bucket(1, { critical: bad })] })
      expect(perSquare).toBe(1)
      expect(columns).toEqual([
        { routine: 0, medium: 3, high: 0 },
        { routine: 0, medium: 0, high: 0 },
      ])
    }
  })

  it('ends on the largest finite count', () => {
    const { perSquare, columns } = densityColumns({ ...window15, buckets: [bucket(0, { low: Number.MAX_VALUE })] })
    expect(Number.isFinite(perSquare)).toBe(true)
    expect(columns[0]?.routine).toBeLessThanOrEqual(9)
  })

  it('draws an empty window one event a square, without squares', () => {
    const { perSquare, columns } = densityColumns({ ...window15, total: 0, buckets: [bucket(0), bucket(1)] })
    expect(perSquare).toBe(1)
    expect(columns).toEqual([
      { routine: 0, medium: 0, high: 0 },
      { routine: 0, medium: 0, high: 0 },
    ])
  })
})

describe('axisLabels', () => {
  it('names the start, the two thirds and the end of the window', () => {
    expect(axisLabels(window15)).toEqual(['13:47', '13:52', '13:57', '14:02 UTC'])
  })
})

describe('legendWords', () => {
  it('names the column and what a square stands for', () => {
    expect(legendWords(30, 50)).toBe('Each column is 30 seconds, each square about 50 events.')
    expect(legendWords(60, 1000)).toBe('Each column is 1 minute, each square about 1,000 events.')
    expect(legendWords(120, 2)).toBe('Each column is 2 minutes, each square about 2 events.')
    expect(legendWords(90, 5)).toBe('Each column is 90 seconds, each square about 5 events.')
    expect(legendWords(1, 5)).toBe('Each column is 1 second, each square about 5 events.')
  })

  it('says "each square one event" at one event a square', () => {
    expect(legendWords(30, 1)).toBe('Each column is 30 seconds, each square one event.')
  })
})

describe('densitySummary', () => {
  it('counts the classes and says when the loud ones came', () => {
    const d = { ...window15, buckets: mockupBuckets }
    expect(densitySummary(d)).toBe(
      'By severity: 5,930 low, 100 medium, 150 high or critical. High or critical events came in the 30 seconds from 14:02:00Z.',
    )
  })

  it('names up to three columns, then how many and the latest', () => {
    const loud = (i: number) => bucket(i, { high: 1 })
    expect(densitySummary({ ...window15, buckets: [loud(0), loud(2)] })).toBe(
      'By severity: 0 low, 0 medium, 2 high or critical. High or critical events came in the 30 seconds from 13:47:30Z and 13:48:30Z.',
    )
    expect(densitySummary({ ...window15, buckets: [loud(0), loud(1), loud(2), loud(3)] })).toBe(
      'By severity: 0 low, 0 medium, 4 high or critical. High or critical events came in 4 columns, the latest the 30 seconds from 13:49:00Z.',
    )
  })

  it('says nothing of loud ones when there are none, and nothing at all for an empty window', () => {
    expect(densitySummary({ ...window15, buckets: [bucket(0, { low: 3 })] })).toBe('By severity: 3 low, 0 medium, 0 high or critical.')
    expect(densitySummary({ ...window15, buckets: [bucket(0)] })).toBe('')
  })
})
