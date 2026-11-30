export interface FormalSpecItem {
  id: string
  file: string
  title: string
  generated: number
  distinct: number
  barWidthClass: string
  mapsTo: string[]
  invariants: string[]
  summary: string
  counterexampleFix?: {
    title: string
    detail: string
  }
}

export const FORMAL_TOTALS = {
  specs: 6,
  generated: '1,931,648',
  distinct: '279,404',
  errors: 0,
  bugsFixed: 3,
  tlcVersion: 'TLC 2.19 · tla2tools.jar v1.7.4',
  verifyCmd: './specs/tla/verify.sh',
} as const

export const FORMAL_SPECS: FormalSpecItem[] = [
  {
    id: 'zero-auto-enforce',
    file: 'ZeroAutoEnforce.tla',
    title: 'Zero Auto-Enforce under Adversarial AI & Fleet Drift',
    generated: 1367937,
    distinct: 161904,
    barWidthClass: 'w-full',
    mapsTo: ['internal/app/fleet/rollout.go', 'internal/domain/decision/'],
    invariants: ['ZeroAutoEnforceInvariant', 'DesiredEnforceRequiresHumanSeal', 'MonotonicPolicyRevision'],
    summary:
      'Models adversarial AI/MCP agents, out-of-order packets, and duplicated fleet sync messages. Proves no policy can transition into enforce without an explicit human seal.',
  },
  {
    id: 'pq-enrollment',
    file: 'PQFleetEnrollment.tla',
    title: 'Post-Quantum Fleet Enrollment & Single-Use Tokens',
    generated: 299130,
    distinct: 53363,
    barWidthClass: 'w-[48%]',
    mapsTo: ['internal/adapter/sqlite/fleet_pq.go', 'internal/app/fleet/'],
    invariants: ['SingleUseTokenEnforcement', 'NoAttackerHijack', 'RevokedNodeExcluded', 'NonceReplayIntegrity'],
    summary:
      'Exhaustively verifies ML-DSA-65 + Ed25519 enrollment under concurrent attackers, token reuse races, and mid-enrollment revocations.',
    counterexampleFix: {
      title: 'Hardened atomic single-use token consumption',
      detail:
        'ConsumeEnrollmentAndStoreCred enforces WHERE id = ? AND (max_uses = 0 OR uses_count < max_uses) AND revoked_at IS NULL AND expires_at > ? with RowsAffected() == 1.',
    },
  },
  {
    id: 'pq-rotation',
    file: 'PQKeyRotation.tla',
    title: 'Post-Quantum Key Rotation & Permanent Revocation',
    generated: 145041,
    distinct: 21904,
    barWidthClass: 'w-[34%]',
    mapsTo: ['internal/adapter/sqlite/fleet_pq.go', 'internal/app/fleet/'],
    invariants: ['OnlyActiveKeyAccepted', 'RevokedHasNoActiveKey', 'RotatedCompromisedKeyRejected', 'RevocationPermanent'],
    summary:
      'Proves monotonic key generation, immediate rejection of rotated-out compromised keys, and permanent exclusion of revoked nodes.',
  },
  {
    id: 'audit-chain',
    file: 'AuditHashChain.tla',
    title: 'Tamper-Evident SHA-256 Audit Chain & WORM Export',
    generated: 84767,
    distinct: 33907,
    barWidthClass: 'w-[26%]',
    mapsTo: ['internal/domain/audit/', 'internal/adapter/httpapi/compliance_gitops.go'],
    invariants: ['UntamperedChainAlwaysValid', 'TamperAlwaysDetected', 'WORMNeverCertifiesTamperedChain'],
    summary:
      'Proves zero silent corruption across append-only audit entries and guarantees WORM S3 Object Lock exports refuse any tampered chain.',
  },
  {
    id: 'four-eyes',
    file: 'FourEyesSeal.tla',
    title: 'Two-Person Cryptographic Seal & Replay Prevention',
    generated: 29768,
    distinct: 7228,
    barWidthClass: 'w-[18%]',
    mapsTo: ['internal/domain/seal/foureyes.go', 'internal/adapter/sqlite/seals.go'],
    invariants: ['NoSelfApproval', 'EnforceRequiresCryptoDualSeal', 'NoApprovalReplay', 'TerminalImmutability'],
    summary:
      'Proves dual-operator separation, expiration enforcement, single-consumption replay protection, and liveness (EventuallyResolved).',
    counterexampleFix: {
      title: 'Caught & fixed Four-Eyes TOCTOU overwrite',
      detail:
        'TLC produced a counterexample where a concurrent Reject overwrote an already-sealed approval. Hardened with atomic SQLite CAS (AND status = "pending_second_seal" -> HTTP 409).',
    },
  },
  {
    id: 'reverse-rpc',
    file: 'ReverseRPCBroker.tla',
    title: 'Outbound Reverse Live RPC Isolation & Reply Binding',
    generated: 5005,
    distinct: 1098,
    barWidthClass: 'w-[12%]',
    mapsTo: ['internal/app/fleet/broker.go', 'internal/adapter/fleethttp/rpc.go'],
    invariants: ['NoCrossNodeDelivery', 'SingleReplyPerCall', 'RevokedNodeNeverActive', 'EveryCallEventuallyTerminates'],
    summary:
      'Proves strict tenant/node isolation on outbound-only hub-to-agent RPC tunnels with guaranteed termination on disconnect or revoke.',
    counterexampleFix: {
      title: 'Caught & fixed 4-state cross-node RPC reply spoofing',
      detail:
        'TLC found a 4-state counterexample where a compromised peer spoofed another node’s RequestID reply. Broker.DeliverReply now binds pendingCall.nodeID and verifies sender identity on every reply.',
    },
  },
]
