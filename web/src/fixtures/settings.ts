import type { ProviderSettings, SettingsApi, SettingsView } from '../api/pending/settings'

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
    'The judge estimates a probability for each graph question. The language model explains cases using ledger evidence. Ometsuke screens outbound data for common secrets. Keep credentials out of process arguments.',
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

export function fixtureSettings(): SettingsApi {
  let current: ProviderSettings = {
    revision: '1', judge: 'jev', llm: { provider: 'openai-chat', model: 'example-model', base_url: 'https://api.example/v1', format: 'schema', has_key: true },
    jev: { base_url: 'https://api.typesafe.ai', has_key: true }, liquid: { base_url: 'https://api.liquid.ai', has_key: false },
    budget_usd: '5.00', when_out: 'person',
  }
  return {
    read: () => Promise.resolve(SETTINGS),
    providers: () => Promise.resolve(current),
    saveProviders: (update) => {
      const { llm, jev, liquid } = update
      const configured = (key: string | undefined, previous: boolean) => key === undefined ? previous : key.length > 0
      current = {
        revision: String(Number(current.revision) + 1), judge: update.judge, budget_usd: update.budget_usd, when_out: update.when_out,
        llm: { provider: llm.provider, model: llm.model, format: llm.format, base_url: llm.base_url, has_key: configured(llm.key, current.llm.has_key) },
        jev: { base_url: jev.base_url, has_key: configured(jev.key, current.jev.has_key) },
        liquid: { base_url: liquid.base_url, has_key: configured(liquid.key, current.liquid.has_key) },
      }
      return Promise.resolve(current)
    },
  }
}
