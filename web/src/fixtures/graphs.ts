import type { GraphExit, GraphsApi, GraphStep, GraphsView } from '../api/pending/graphs'

import { SAMPLE_TOPOLOGY } from './graph-topology'

const step = (kind: string, question: string, rule: string, onward: string, exits: GraphExit[], selected = false, action = false): GraphStep => ({
  kind,
  question,
  rule,
  onward,
  exits,
  selected,
  action,
})

/** The graph exec-in-container and its judged question, as the Graphs mockup draws them (Graphs:107-130). */
export const GRAPHS_VIEW: GraphsView = {
  topology: SAMPLE_TOPOLOGY,
  graphs: [
    { name: 'exec-in-container', to: '/graphs?graph=exec-in-container', note: 'revision 7, in use, 212 events in 7 days', selected: true },
    { name: 'sensitive-file-write', to: '/graphs?graph=sensitive-file-write', note: 'revision 2, in use, 19 events', selected: false },
    { name: 'outbound-connect', to: '/graphs?graph=outbound-connect', note: 'revision 3, draft, not in use', selected: false },
  ],
  intro:
    'When a program starts in a container, the graph checks whether it came with the image. If the program is missing from the image, the graph looks for evidence that it was downloaded and run.',
  steps: [
    step('Read from the event', 'Is the binary part of the container image?', '!image.files.contains(process.binary)', 'no', [
      { when: 'yes', then: 'ask about the parent shell' },
    ]),
    step(
      'Judged by jev',
      'Was it downloaded from the network and then executed?',
      'no at 0.15, yes at 0.85',
      'yes',
      [
        { when: 'no', then: 'record and close' },
        { when: 'uncertain', then: 'the language model investigates' },
      ],
      true,
    ),
    step('Read from the event', 'Did it open a connection to the outside?', "events.exists(e, e.kprobe == 'tcp_connect')", 'yes', [
      { when: 'no', then: 'propose to kill the process' },
    ]),
    step('Checked by code', 'Is the route confidence 0.90 or more?', 'product of the judgments on the route', 'yes', [
      { when: 'no', then: 'bring to a person as uncertain' },
    ]),
    step(
      'Action, needs a seal',
      'Propose to isolate the container',
      'never done without a person',
      '',
      [
        { when: 'approved', then: 'cut its network' },
        { when: 'rejected', then: 'record the reason' },
      ],
      false,
      true,
    ),
  ],
  question: {
    title: 'Was it downloaded from the network and then executed?',
    judgeNote: 'judged by jev 1.13.0, pinned',
    proposition:
      'The binary that was executed had been fetched from a network address by the same process tree in the previous 60 seconds.',
    judges: ['jev 1.13.0', 'Liquid AI d1-ultra'],
    judge: 'jev 1.13.0',
    low: '0.15',
    high: '0.85',
    between: 'Uncertain: hand the entries to an investigation',
  },
  answers: {
    title: 'How it answered in 7 days',
    reached: '58 events reached this question.',
    barLabel: '41 no, 6 uncertain, 11 yes',
    parts: [
      { label: 'No, recorded and closed', value: 41, tone: 'muted' },
      { label: 'Uncertain, investigated', value: 6, tone: 'warning' },
      { label: 'Yes, went on', value: 11, tone: 'live' },
    ],
    note: 'People later rejected 1 of the 11. Thresholds are only valid for the judge and version they were tuned on. After changing either, replay recorded events and compare the answers before trusting them.',
  },
}

/** The graphs of the mockup. */
export const fixtureGraphs: GraphsApi = {
  replay: (graph) => Promise.resolve({
    graph, revision: graph === 'exec-in-container' ? 7 : graph === 'sensitive-file-write' ? 2 : 3,
    sampled: 0, skipped: 0, closed: 0, review: 0, isolate: 0, kill: 0, unavailable: 0,
  }),
  view: (graph) => Promise.resolve(graph ? { ...GRAPHS_VIEW, topology: graph === SAMPLE_TOPOLOGY.name ? SAMPLE_TOPOLOGY : undefined, graphs: GRAPHS_VIEW.graphs.map((tab) => ({ ...tab, selected: tab.name === graph })) } : GRAPHS_VIEW),
}
