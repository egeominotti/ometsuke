# Enterprise Unbeatable Suite Implementation Plan

**Goal:** Deliver six production-grade enterprise capabilities across Go backend, OpenAPI, MCP, React console, docs site, and Proxmox Linux 6.12 Tetragon v1.8.0 verification.

**Architecture:** Strictly follow Ometsuke Clean Architecture (`internal/domain/` → `internal/app/` → `internal/adapter/`), keeping every hand-written file ≤ 300 lines, zero automatic enforcement without explicit Human Seal, single-source-of-truth OpenAPI + catalog generation, and full `printable()` sanitization on attacker-controlled event text.

**Tech Stack:** Go 1.27 (`crypto/ed25519`, `crypto/ecdsa`, `crypto/mldsa`, `crypto/hpke`), SQLite WAL (Migration 0028), Cilium Tetragon v1.8.0, React 19 / TypeScript 6 / Vite 8 / Tailwind v4 / Bun 1.4.4.

## Global Constraints
- Every hand-written file ≤ 300 lines (`internal/archtest` + ESLint `max-lines`).
- Zero automatic enforcement: monitor-first policies and sealed human approval on every enforcement/containment act.
- All new TracingPolicies validated against `policyschema` AND loaded live in monitor mode on Debian 13 Linux 6.12 Tetragon v1.8.0.
- All event text passed through `printable()` / redaction before UI, LLM, or MCP output.
- Strict CSP (`modal={false}` overlays, zero inline styles) and 0 `axe-core` WCAG 2.1 AA violations.

## Review Focus
1. Four-Eyes self-approval attempt (`cosigned_by == requested_by`) must always fail with `ErrInvalid`.
2. Four-Eyes cryptographic signature verification must reject tampered challenge/signature bytes cleanly.
3. Cross-node lateral movement correlation must never panic on empty/missing node IPs or malformed untrusted strings.
4. Fleet policy rollout must strictly refuse `enforce` mode and only sync `monitor` mode unless sealed.
5. `freeze-process` (`SIGSTOP`) must refuse PID 0, PID 1, and Ometsuke's own PID.

## Pillars & Deliverables
- **Pillar 1 (AI-Agent Ring 0 Guard):** `policies/ai-agent-*.yaml` (8 policies), `graphs/catalog/ai-agent-hijack.yaml`, `ai-agent-runtime-guard` pack (#7), `internal/domain/aiagent/`, `GET /api/v1/ai-agents` (`?node=`), MCP `ai_agents_inspect`.
- **Pillar 2 (Lateral Movement, Fleet Rollout & `SIGSTOP`):** `internal/domain/fleet/lateral.go`, `internal/app/fleet/rollout.go`, `KindFreezeProcess` (`SIGSTOP`) + remote PQ dispatch, `GET /api/v1/nodes/lateral-movement`, `POST /api/v1/nodes/policy-rollout`, MCP `fleet_lateral_movement`.
- **Pillar 3 (Four-Eyes Cryptographic Seal):** `internal/domain/seal/`, SQLite Migration `0028_four_eyes_seals.sql`, `internal/adapter/sqlite/seals.go`, `/api/v1/seals/approvals` CRUD/cosign/reject, MCP `seal_approvals_list`.
- **Pillar 4 (Compliance Engine):** `internal/domain/compliance/` (NIS2, DORA, EU AI Act, SOC 2, ISO 27001), `GET /api/v1/compliance/posture` & Ed25519-signed `/api/v1/compliance/export`, MCP `compliance_posture`.
- **Pillar 5 (GitOps & WORM Archive):** `internal/domain/gitops/`, `GET /api/v1/gitops/export`, `GET /api/v1/audit/worm-archive` (Ed25519-signed `.tar.gz` + WORM manifest), MCP `gitops_manifest_preview`.
- **Pillar 6 (Web Console, Docs, E2E & Proxmox Lab):** `/governance` console desk, Isometric 3D lateral movement arcs + Fleet Rollout UI, `freeze-process` action UI, `web/dist` rebuild, `site/` docs sync + Scenario 07, `e2e/` binary tests, real Proxmox Linux 6.12 Tetragon v1.8.0 policy load & full test suite.
