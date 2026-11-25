import type { StatusApi } from '../api/pending/status'

/** The top bar of the mockups. */
export const fixtureStatus: StatusApi = {
  instruments: () =>
    Promise.resolve({
      host: 'lab-vm-01',
      tetragon: { text: '1.8.0 connected', tone: 'success' },
      lost: { text: '0', tone: 'success' },
      enforcing: '1 of 5 policies',
      budget: "12% of today's cap",
      waiting: 2,
    }),
}
