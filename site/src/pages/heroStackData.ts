import type { TagTone } from '@/components/Primitives'

export type HeroLayerId = 'ring0' | 'pq-hub' | 'human-seal' | 'ai-agents'

export interface HeroLayerSpec {
  id: HeroLayerId
  code: string
  shortLabel: string
  title: string
  badge: string
  tone: TagTone
  summary: string
  proof: string
  docSlug: string
}

export function buildHeroLayers(mcpReadOnly: number, mcpProposal: number, policyCount: number): HeroLayerSpec[] {
  return [
    {
      id: 'ring0',
      code: '01 · RING 0 eBPF',
      shortLabel: 'Ring 0 eBPF',
      title: 'Cilium Tetragon v1.8.0 kernel hooks & read-only /proc forensics',
      badge: `${policyCount} monitor policies`,
      tone: 'success',
      summary:
        'Observes every execve, security_bprm_check, security_file_open, and tcp_connect inside the Linux kernel. Prompt-injected Ring 3 agents cannot spoof or silence eBPF.',
      proof: 'kprobes + LSM + VMA forensics · monitor-first',
      docSlug: '/docs/ai-agent-guard',
    },
    {
      id: 'pq-hub',
      code: '02 · PQ ZERO-TRUST',
      shortLabel: 'PQ Fleet Hub',
      title: 'Hybrid Post-Quantum TLS 1.3 + Outbound Reverse Live RPC',
      badge: '0 inbound ports',
      tone: 'live',
      summary:
        'Go 1.27 X25519MLKEM768 transport, ML-DSA-65 + Ed25519 hybrid node identities, and HPKE payloads stream live DFIR and policy state across NATed hosts with zero open ports.',
      proof: 'PQFleetEnrollment.tla + PQKeyRotation.tla + ReverseRPCBroker.tla',
      docSlug: '/docs/fleet-and-auth',
    },
    {
      id: 'human-seal',
      code: '03 · FOUR-EYES GATE',
      shortLabel: 'Four-Eyes Seal',
      title: 'Cryptographic dual-person approval & tamper-evident SHA-256 chain',
      badge: 'Zero auto-enforce',
      tone: 'warning',
      summary:
        'Every enforce switch and forensic SIGSTOP freeze requires explicit human approval, optional WebCrypto P-256 / Ed25519 dual cosign, and atomic one-time SQLite CAS consumption.',
      proof: 'FourEyesSeal.tla + ZeroAutoEnforce.tla + AuditHashChain.tla',
      docSlug: '/docs/formal-verification',
    },
    {
      id: 'ai-agents',
      code: '04 · UNTRUSTED AI',
      shortLabel: 'AI & MCP',
      title: 'Bounded AI workbench: eyes on the kernel, zero kill switch',
      badge: `${mcpReadOnly} read + ${mcpProposal} proposal`,
      tone: 'critical',
      summary:
        'Claude, Cursor, Codex, and SOC copilots inspect live telemetry through hostile-data framing (printable()) and calibrated probability judges without any code path to enforce.',
      proof: 'Zero enforcement tools · prompt-injection screened',
      docSlug: '/reference/mcp',
    },
  ]
}
