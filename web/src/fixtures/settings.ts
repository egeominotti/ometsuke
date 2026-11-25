import type { SettingsApi, SettingsView } from '../api/pending/settings'

/** The Settings mockup (Settings:39-81, 95-99), word for word. It names where the key comes from, never a key. */
export const SETTINGS: SettingsView = {
  links: [
    { name: 'Tetragon', role: 'events and policies', address: 'unix:///var/run/tetragon/tetragon.sock', state: 'connected', tone: 'success' },
    { name: 'Docker', role: 'container names and images', address: 'unix:///var/run/docker.sock', state: 'connected', tone: 'success' },
    {
      name: 'jev',
      role: 'the judge in use: a probability per question',
      // Two spaces, as the mockup writes them; the page shows one.
      address: 'https://api.typesafe.ai  model jev-1.13.0',
      state: 'in use',
      tone: 'success',
    },
    {
      name: 'Liquid AI d1-ultra',
      role: 'a second judge, ready to compare',
      address: 'Liquid AI API  model d1-ultra-20261015',
      state: 'not in use',
      tone: 'muted',
    },
    {
      name: 'Language model',
      role: 'explains, investigates, answers you',
      address: 'endpoint and model from ometsuke.yaml, key from the environment',
      state: 'reachable',
      tone: 'success',
    },
  ],
  linksNote:
    'A judge, jev or d1-ultra, puts a number on a question the graph asks; thresholds are tuned per judge, so replay recorded events before switching. The language model explains what happened in plain words, investigates the uncertain cases and answers your questions. Neither can act: every action needs a seal. Entries sent to either are screened first and can carry command lines, so keep secrets out of arguments or turn on redaction below.',
  judgment: {
    low: '0.15',
    high: '0.85',
    cut: '0.90',
    note: 'These are the defaults for new questions. They were tuned on jev 1.13.0; a graph keeps its own values per question.',
    budgetPercent: 12,
    whenOut: [
      { label: 'Stop judging and bring uncertain events to a person', selected: true },
      { label: 'Stop judging and only record', selected: false },
    ],
    whenOutNote: 'A flood of events cannot spend more than this. The kernel policies keep working either way.',
  },
  access: {
    rows: [
      { label: 'Listening on', value: '127.0.0.1:7070', mono: true },
      { label: 'Reach from elsewhere', value: 'Off. Turning it on requires sign-in first.' },
      { label: 'Actions that need a seal', value: 'Kill, isolate, load a policy, switch to enforce' },
      { label: 'Ledger kept for', value: '7 days, then only entries tied to a case' },
      { label: 'Audit log kept for', value: 'Always' },
      { label: 'Policies after a restart', value: "Reloaded from Ometsuke's own copies" },
    ],
    redact: {
      checked: true,
      label: 'Redact secrets in arguments before anything leaves this host',
      note: 'Patterns for tokens, passwords and keys are replaced before an entry is sent for judgment.',
    },
  },
}

export const fixtureSettings: SettingsApi = {
  read: () => Promise.resolve(SETTINGS),
}
