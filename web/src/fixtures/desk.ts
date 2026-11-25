import { ProblemError } from '../api/client'
import type { DeskApi, DeskCase, WaitingCase } from '../api/pending/desk'
import { answerFor, CASE_0142, DECISIONS, WAITING } from './desk-cases'
import { FIRST_ENTRY } from './ledger-events'
import { KILLED_EXEC_ID } from './ledger-tree'

const [CASE_A, CASE_B] = WAITING as [WaitingCase, WaitingCase]
const common = ({ id, to, severity, at, title, command }: WaitingCase) => ({ id, to, severity, at, title, command })

/** The two cases of the Overview mockup (Main:60-104); the first is the one the page is about. */
const CASES: DeskCase[] = [
  {
    ...common(CASE_A),
    container: 'checkout-api',
    hops: [{ text: 'not in the image' }, { text: 'downloaded and executed', value: '0.94' }, { text: 'isolate the container', action: true }],
    primary: true,
  },
  {
    ...common(CASE_B),
    container: 'billing-worker',
    hops: [
      { text: 'started from outside the container' },
      { text: 'legitimate administration', value: '0.52', uncertain: true },
      { text: 'keep observing', action: true },
    ],
    primary: false,
  },
]

const notFound = () => Promise.reject(new ProblemError({ title: 'Not found', status: 404 }))

/** The desk of the mockups. Sealing and asking answer at once and change nothing. */
export const fixtureDesk: DeskApi = {
  // The Decisions screen and case 0142 (Decisions:30-80, DecisionDetail:25-158).
  list: () => Promise.resolve(DECISIONS),
  case: (id) => (id === CASE_0142.id ? Promise.resolve(CASE_0142) : notFound()),
  seal: (id) => (id === CASE_0142.id ? Promise.resolve() : notFound()),
  ask: (id, question) => (id === CASE_0142.id ? Promise.resolve(answerFor(question)) : notFound()),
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
