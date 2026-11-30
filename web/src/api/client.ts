import type { Area, Sentence, Why } from '../domain/sentence'
import type { components } from './generated/schema'
import type { AgentApi } from './pending/agent'
import type { AuditApi } from './pending/audit'
import type { DeskApi } from './pending/desk'
import type { GraphsApi } from './pending/graphs'
import type { HealthApi } from './pending/health'
import type { PoliciesApi } from './pending/policies'
import type { SettingsApi } from './pending/settings'
import type { StatusApi } from './pending/status'

type S = components['schemas']
export type AssistRequest = S['AssistRequest']
export type AssistResponse = S['AssistResponse']
export type UsageFilter = Partial<Pick<S['ModelUsageGroup'], 'protocol' | 'model' | 'operation'>>
export type AssistSection = AssistRequest['section']

export type { Area, Sentence, Why }

/** An area whose source is not configured was asked for data; `why` holds the server's words. */
export class NotAvailableError extends Error {
  readonly area: Area
  readonly why: Why
  constructor(area: Area, why: Why) {
    super(why.heading)
    this.name = 'NotAvailableError'
    this.area = area
    this.why = why
  }
}

/** A request that changes something was not sent: the console holds no token from the operator link. */
export class MissingTokenError extends Error {
  constructor() {
    super('The console holds no token from the operator link')
    this.name = 'MissingTokenError'
  }
}

/** The API answered with a problem document; the message is its title. */
export class ProblemError extends Error {
  readonly problem: S['Problem']
  constructor(problem: S['Problem']) {
    super(problem.title)
    this.name = 'ProblemError'
    this.problem = problem
  }
}

export interface EntryQuery {
  kind?: S['Kind'][]
  minSeverity?: S['Severity']
  container?: string
  policy?: string
  node?: string
  before?: string
  limit?: number
}

export interface LiveStatus {
  state: 'connecting' | 'live' | 'reconnecting'
  perMinute: number
}

export interface StreamHandlers {
  onEntry(e: S['Entry']): void
  onStatus(s: LiveStatus): void
  onReset(): void
  onOpen(): void
}

export interface LedgerApi {
  entries(q: EntryQuery, signal?: AbortSignal): Promise<S['EntryPage']>
  /** A missing entry rejects with a `ProblemError` of status 404. */
  entry(id: string, signal?: AbortSignal): Promise<S['EntryDetail']>
  tree(containerId: string, signal?: AbortSignal): Promise<S['ProcessTree']>
  containers(signal?: AbortSignal): Promise<S['Container'][]>
  density(signal?: AbortSignal, windowSeconds?: number, realtime?: boolean): Promise<S['Density']>
  stream(h: StreamHandlers): { close(): void }
}

/** The only door between the screens and any data. */
export interface ConsoleClient {
  /** The fixture client answers a fixed instant. */
  now(): Date
  canOperate(): Promise<boolean>
  assist(request: AssistRequest): Promise<AssistResponse>
  modelUsage(from: string, to: string, filters?: UsageFilter): Promise<S['ModelUsageReport']>
  alerts: {
    read: () => Promise<S['AlertOverview']>
    update: (request: S['AlertSettingsUpdate']) => Promise<S['AlertSettings']>
    updateChannel: (channel: S['AlertChannel'], request: S['AlertChannelUpdate']) => Promise<S['AlertChannelSettings']>
    resolveEmail: (id: string, request: S['AlertEmailResolution']) => Promise<void>
    uncertainEmails: (after?: string) => Promise<S['UncertainEmailPage']>
  }
  threats(): Promise<S['ThreatSignals']>
  autonomy: {
    read: () => Promise<S['AutonomyView']>
    update: (request: S['AutonomyChange'], fourEyesApprovalId?: string) => Promise<S['AutonomyView']>
  }
  egress: {
    read: (query: { target?: string; generation?: string; from?: string; until?: string }, signal?: AbortSignal) => Promise<S['EgressView']>
    update: (request: S['EgressChange'], fourEyesApprovalId?: string) => Promise<S['EgressView']>
  }
  protection: { read: () => Promise<S['ProtectionView']>; update: (request: S['ProtectionChange']) => Promise<S['ProtectionView']> }
  auth: {
    me: () => Promise<S['AuthIdentity']>
  }
  fleet: {
    listNodes: () => Promise<S['FleetNode'][]>
    node: (id: string) => Promise<S['FleetNode']>
    policies: (id: string) => Promise<S['FleetDesiredPolicy'][]>
    assignPolicy: (id: string, request: S['FleetPolicyAssignRequest']) => Promise<S['FleetDesiredPolicy']>
  }
  actions: {
    execute: (request: S['ActionExecuteRequest']) => Promise<S['ActionExecuteOutcome']>
  }
  catalog: {
    policies: () => Promise<S['CatalogPolicy'][]>
    packs: () => Promise<S['CatalogPack'][]>
    loadPack: (id: string, request: S['PolicyPackLoadRequest']) => Promise<S['PolicyPackLoadResult']>
    allowlistDraft: (request: S['PolicyAllowlistRequest']) => Promise<S['PolicyAllowlistDraft']>
    graphs: () => Promise<S['CatalogGraph'][]>
  }
  hardening: {
    posture: () => Promise<S['KernelPostureReport']>
  }
  incidents: {
    timeline: () => Promise<S['IncidentTimelineList']>
  }
  kernelLive: {
    snapshot: () => Promise<S['KernelLiveSnapshot']>
  }
  firewallLive: {
    snapshot: () => Promise<S['FirewallLiveSnapshot']>
  }
  memory: {
    overview: () => Promise<S['HostMemoryOverview']>
    process: (pid: number) => Promise<S['ProcessMemoryReport']>
  }
  forensics: {
    sweep: () => Promise<S['HostForensicsSweep']>
    iocScan: (query?: {
      ips?: string
      ports?: string
      hashes?: string
      patterns?: string
      builtin?: boolean
    }) => Promise<S['ForensicsIOCScanResult']>
  }
  proposals: {
    policyDrafts: () => Promise<S['PolicyDraft'][]>
    caseRecommendations: (caseId: string) => Promise<S['CaseRecommendation'][]>
    draftCasePolicy: (caseId: string) => Promise<S['CasePolicyDraft']>
  }
  ledger: LedgerApi
  status: StatusApi
  desk: DeskApi
  graphs: GraphsApi
  policies: PoliciesApi
  health: HealthApi
  audit: AuditApi
  settings: SettingsApi
  agent: AgentApi
}
