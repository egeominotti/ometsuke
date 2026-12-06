import type { components } from '@/api/generated/schema'
import type { Tone } from '@/domain/sentence'

type S = components['schemas']

export type FirewallLiveSnapshot = S['FirewallLiveSnapshot']
export type FirewallFlowEdge = S['FirewallFlowEdge']
export type FirewallWorkloadGate = S['FirewallWorkloadGate']
export type FirewallSocketInfo = S['FirewallSocketInfo']
export type FirewallVerdict = S['FirewallVerdict']

export interface VerdictStyle {
  label: string
  tone: Tone
  filled: boolean
  stroke: string
  fill: string
  text: string
}

export function verdictMeta(verdict: FirewallVerdict): VerdictStyle {
  switch (verdict) {
    case 'blocked':
      return {
        label: 'blocked',
        tone: 'danger',
        filled: true,
        stroke: 'stroke-danger',
        fill: 'fill-danger',
        text: 'fill-danger',
      }
    case 'flagged':
      return {
        label: 'flagged',
        tone: 'warning',
        filled: false,
        stroke: 'stroke-warning',
        fill: 'fill-warning',
        text: 'fill-warning',
      }
    case 'allowed':
      return {
        label: 'allowed',
        tone: 'success',
        filled: false,
        stroke: 'stroke-success',
        fill: 'fill-success',
        text: 'fill-success',
      }
    default:
      return {
        label: 'observed',
        tone: 'live',
        filled: false,
        stroke: 'stroke-live',
        fill: 'fill-live',
        text: 'fill-live',
      }
  }
}

export function destClassMeta(destClass: string): { label: string; tone: Tone } {
  switch (destClass) {
    case 'cloud-imds':
      return { label: 'cloud IMDS', tone: 'danger' }
    case 'c2-stratum':
      return { label: 'C2 / Stratum', tone: 'danger' }
    case 'ssh-lateral':
      return { label: 'SSH lateral', tone: 'warning' }
    case 'external':
      return { label: 'external', tone: 'live' }
    case 'loopback':
      return { label: 'loopback', tone: 'success' }
    case 'kernel-sock':
      return { label: 'kernel socket', tone: 'info' }
    default:
      return { label: 'private LAN', tone: 'info' }
  }
}

export function gateModeTone(mode: string): Tone {
  switch (mode) {
    case 'enforced':
      return 'success'
    case 'trial':
      return 'warning'
    case 'observe':
      return 'live'
    default:
      return 'info'
  }
}

export function formatEndpoint(addr: string, port: number): string {
  const host = addr.includes(':') ? `[${addr}]` : addr
  return port > 0 ? `${host}:${String(port)}` : host
}
