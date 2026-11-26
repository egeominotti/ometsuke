import type { GraphTopology } from '../api/pending/graphs'

/** The recorded sample revision in the Graphs boards. The live page receives the installed revision. */
export const SAMPLE_TOPOLOGY: GraphTopology = {
  name: 'exec-in-container', revision: 7, start: 'image',
  enter: 'event.kind == "exec" && process.container_id != ""', judge: { name: 'jev', version: '1.13.0' },
  nodes: [
    { id: 'image', kind: 'read', label: 'Is the binary part of the container image?', rule: 'image.files.contains(process.binary)' },
    { id: 'download', kind: 'judged', label: 'Was it downloaded from the network and then executed?', rule: 'No at or below 0.15. Yes at or above 0.85.' },
    { id: 'connect', kind: 'read', label: 'Did it open a connection to the outside?', rule: 'entries.exists(e, e.hook == "tcp_connect")' },
    { id: 'close', kind: 'close', label: 'Close the event', rule: 'Record and close' },
    { id: 'review', kind: 'action', label: 'Send for human review', rule: 'review' },
    { id: 'isolate', kind: 'action', label: 'Propose to isolate the container', rule: 'isolate-container' },
    { id: 'kill', kind: 'action', label: 'Propose to terminate the process', rule: 'kill-process' },
  ],
  edges: [
    { from: 'image', to: 'download', answer: 'no', label: 'Binary missing from the image' },
    { from: 'image', to: 'close', answer: 'yes', label: 'Binary present in the image' },
    { from: 'download', to: 'connect', answer: 'yes', label: 'Download and execution supported' },
    { from: 'download', to: 'close', answer: 'no', label: 'Download unsupported' },
    { from: 'download', to: 'review', answer: 'uncertain', label: 'Probability between the thresholds' },
    { from: 'connect', to: 'isolate', answer: 'yes', label: 'Outbound connection observed' },
    { from: 'connect', to: 'kill', answer: 'no', label: 'No outbound connection observed' },
  ],
  recorded: {
    case_id: '0142', to: '/decisions/0142', nodes: ['image', 'download', 'connect', 'isolate'],
    edges: [
      { from: 'image', to: 'download', answer: 'no' },
      { from: 'download', to: 'connect', answer: 'yes' },
      { from: 'connect', to: 'isolate', answer: 'yes' },
    ],
  },
}
