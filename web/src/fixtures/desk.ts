import type { DeskApi } from '../api/pending/desk'
import { FIRST_ENTRY } from './ledger-events'
import { KILLED_EXEC_ID } from './ledger-tree'

/** What the language model says of the selected entry of Events (Events:95, 112-116, 123). */
export const fixtureDesk: DeskApi = {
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
