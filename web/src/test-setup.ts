import '@testing-library/jest-dom/vitest'
import { act, cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

afterEach(async () => {
  // Let React finish queued work while this test's jsdom window is still available.
  await act(() => {
    cleanup()
    return Promise.resolve()
  })
})
