import type { DeskApi, DeskCase } from '../api/pending/desk'
import { FIRST_ENTRY } from './ledger-events'
import { KILLED_EXEC_ID } from './ledger-tree'

/** The two cases of the Overview mockup (Main:60-104); the first is the one the page is about. */
const CASES: DeskCase[] = [
  {
    id: '0142',
    to: '/decisions/0142',
    severity: 'critical',
    at: '2026-11-25T14:02:11.482Z',
    container: 'checkout-api',
    title: 'A downloaded binary was executed and called out',
    command: '/tmp/.x/kworkerd --pool 203.0.113.7:4444',
    hops: [{ text: 'not in the image' }, { text: 'downloaded and executed', value: '0.94' }, { text: 'isolate the container', action: true }],
    primary: true,
  },
  {
    id: '0141',
    to: '/decisions/0141',
    severity: 'medium',
    at: '2026-11-25T14:00:37.105Z',
    container: 'billing-worker',
    title: 'Someone opened an interactive shell in a container',
    command: '/bin/bash -il',
    hops: [
      { text: 'started from outside the container' },
      { text: 'legitimate administration', value: '0.52', uncertain: true },
      { text: 'keep observing', action: true },
    ],
    primary: false,
  },
]

/** The desk of the mockups. */
export const fixtureDesk: DeskApi = {
  // The desk's clause of the watch and its cases (Main:32, 60-104).
  overview: () => Promise.resolve({ clause: [{ link: 'Two are waiting for your seal.', to: '/decisions' }], cases: CASES }),
  // What the language model says of the selected entry of Events (Events:95, 112-116, 123).
  forEntry: (entryId) =>
    Promise.resolve(
      entryId === FIRST_ENTRY
        ? {
            title: 'An outbound connection from a binary in /tmp',
            explanation: [
              'A program that was downloaded into /tmp less than a second earlier tried to connect to the server it came from. Nothing normally runs from /tmp in this container, and its image does not contain this program.',
            ],
            askTo: '/decisions/0142',
            caseTo: '/decisions/0142',
          }
        : {},
    ),
  // What the desk says of the selected process of the tree (ProcessTree:68-69).
  forProcess: (execId) =>
    Promise.resolve(
      execId === KILLED_EXEC_ID
        ? {
            caseLabel: 'case 0142',
            caseTo: '/decisions/0142',
            facts: [
              { label: 'Binary on disk', value: 'Written 0.36 s before it ran, by curl' },
              { label: 'In the image', value: 'No', tone: 'danger' },
            ],
          }
        : {},
    ),
}
