import type { components } from '../generated/schema'
import type { ToneOrMuted } from '../../domain/sentence'

// Settings shows the configuration in force. It never carries a secret's value: a key is named by where it comes from
// (`key from the environment`), not by what it is. Every word is the server's: a screen prints it
// through printable().

/** One service Ometsuke talks to (Settings:33-37). */
export interface SettingsLink {
  name: string
  /** What it is used for. */
  role: string
  /** Where it is reached: a socket, a URL and a model. */
  address: string
  /** `connected`, `in use`, `not in use`, `reachable`. */
  state: string
  tone: ToneOrMuted
}

/** The judgment defaults and the daily budget (Settings:43-66). */
export interface JudgmentSettings {
  /** The thresholds as the configuration writes them: `0.15`, `0.85`, `0.90`. */
  low: string
  high: string
  cut: string
  note: string
  /** How much of today's budget is used, in percent; past 100 when it was overspent. */
  budgetPercent: number
  /** What may happen when the budget runs out; exactly one is `selected`, the one in force. */
  whenOut: { label: string; selected: boolean }[]
  whenOutNote: string
}

/** One row of access and keeping (Settings:71-78). */
export interface AccessRow {
  label: string
  value: string
  mono?: boolean
}

/** The Settings screen (Settings:30-83). */
export interface SettingsView {
  links: SettingsLink[]
  /** What the judge and the language model may do, below the links (Settings:39). */
  linksNote: string
  judgment: JudgmentSettings
  access: { rows: AccessRow[]; redact: { checked: boolean; label: string; note: string } }
}

export type ProviderSettings = components['schemas']['ProviderConfiguration']
export type ProviderUpdate = components['schemas']['ProviderUpdate']

export interface SettingsApi {
  providers(): Promise<ProviderSettings>
  saveProviders(update: ProviderUpdate): Promise<ProviderSettings>
  read(): Promise<SettingsView>
}
