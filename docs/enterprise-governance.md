# Enterprise Governance, Four-Eyes Seals & Compliance

Ometsuke turns Ring 0 runtime telemetry into verifiable governance artifacts for regulated environments without ever introducing automatic enforcement.

## 1. Cross-Node Lateral Movement & Monitor-First Canary Rollout

- **Lateral Movement Correlation (`GET /api/v1/nodes/lateral-movement`):** Correlates outbound SSH, TCP, or remote execution activity from one enrolled host referencing another node's hostname, ID, or IP label with suspicious follow-up activity on the target host inside a configurable window (default 15 minutes). Correlated paths surface directly on the **Isometric 3D Fleet Map** (`/nodes`) and through the read-only MCP tool `fleet_lateral_movement`.
- **Monitor-First Canary Rollout (`POST /api/v1/nodes/policy-rollout`):** Stages starter packs (such as `ai-agent-runtime-guard`) across a cluster or percentage canary (`1–100%`) strictly in `monitor` mode. Attempting `mode: "enforce"` via fleet rollout is refused (`403`) — enforcing remains gated behind explicit human seals.
- **Forensic Non-Destructive Freeze (`freeze-process` / `SIGSTOP`):** Alongside `kill-process`, `pause-container`, and `isolate-container`, operators can execute a sealed `SIGSTOP` freeze via `/actions/execute` to pause a suspicious process in RAM for forensic inspection without destroying volatile evidence.

## 2. Two-Person (Four-Eyes) Cryptographic Seals

Stored in SQLite Migration `0028_four_eyes_seals.sql` and managed in `/governance`:

1. Operator A requests a Four-Eyes approval (`POST /api/v1/seals/approvals`), generating an immutable `payload_sha256` and signing `challenge_hex`.
2. **Self-approval is impossible:** cosigning with the same operator identity is rejected (`400`).
3. Operator B cosigns (`POST /api/v1/seals/approvals/{id}/cosign`), optionally supplying an **Ed25519** or **WebAuthn P-256 (`ecdsa-p256-sha256`)** signature over `challenge_hex`, verified in Go 1.27 standard library crypto and recorded into the SHA-256 hash-chained audit log.

## 3. Multi-Framework Compliance & Signed Exports

`GET /api/v1/compliance/posture` evaluates live runtime evidence (SHA-256 audit chain integrity, active Tetragon policies, CIS/KSPP hardening score, Post-Quantum fleet credentials, DFIR sweep state, and Four-Eyes human oversight) across **5 frameworks**: **EU NIS2**, **EU DORA**, **EU AI Act**, **SOC 2 Type II**, and **ISO/IEC 27001:2022**.

Download Ed25519-signed JSON or Markdown auditor packs via `GET /api/v1/compliance/export?framework=all&format=markdown` (`X-Ometsuke-Signature: ed25519:...`).

## 4. GitOps Policy Bundles & WORM Audit Archives

- **GitOps Export (`GET /api/v1/gitops/export`):** Generates deterministic `kustomization.yaml`, `argocd-application.yaml`, `flux-kustomization.yaml`, and SHA-256-annotated monitor-first `TracingPolicy` manifests.
- **Signed WORM Audit Archive (`GET /api/v1/audit/worm-archive`):** Exports a tamper-evident `.tar.gz` containing `audit-records.jsonl`, `chain-proof.json`, `worm-manifest.json` (S3 Object Lock `COMPLIANCE` metadata), and `manifest.sig.json` signed with the hub's Ed25519 key.
