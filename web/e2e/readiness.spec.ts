import { expect, test } from '@playwright/test'
import { listeningPort } from './binary.ts'

test('readiness waits for the complete listening line on stderr', () => {
  const partial = 'time=2026-11-27T12:00:00Z level=INFO msg=listening addr=127.0.0.1:54'
  expect(listeningPort(partial)).toBeUndefined()
  expect(listeningPort(partial + '321\n')).toBe(54321)
})
