# Ometsuke implementation plans

Seven plans built the single-host prototype in [the product requirements](../../product-requirements.md). The ledger shipped in v0.0.1, the embedded console shipped in v0.0.2 and the integrated plans 2 through 6 complete v0.1.0. [Integrated implementation plan](2026-11-26-every-section-works/README.md)

| # | Plan | What the prototype includes |
|---|---|---|
| 1 | [Ledger core](2026-11-25-ledger-core/README.md) | SQLite persistence, replay, ledger queries, lineage and live updates |
| 2 | Agent interface | Nine read-only MCP tools over Streamable HTTP, plus a loopback stdio bridge |
| 3 | Live agent and host | Unix gRPC, reconnect, Docker enrichment, feature probes and loss sampling |
| 4 | Policies | Validation, monitor-mode load, proof, sealed mode changes, restore and audit |
| 5 | Decisions | Versioned YAML graphs, bounded CEL, pinned judge adapters, evidence and budget |
| 6 | Explanations and seals | Explanations, questions, entry insights and case seals that preserve reason provenance |
| 7 | [Web interface](2026-11-25-web-interface/README.md) | Embedded console, both themes and mockup identity checks. The integrated plan connects its sections to the real APIs |

## Follow-up work completed on this branch

| Requirement | Delivered |
|---|---|
| J-7 | `kind: investigated` graph steps feeding screened LLM investigation verdicts back into routes before human review |
| J-8 | Comparative replay (`POST /api/v1/graphs/compare` and `/graphs/compare`) across revisions, candidate YAML, thresholds and optional live judge |
| J-9 | Live visual/YAML Decision Graph Editor (`/graphs/editor`) with CEL validation, atomic `0600` sealed saves and hot-reload |
| E-7 | Explicitly sealed response action execution (`POST /api/v1/actions/execute` and `/actions/execute`) |
| E-8 | Monitor-first `Unproven` TracingPolicy drafting from any case (`GET /api/v1/decisions/{id}/policy-draft`) |
| A-4, A-5 | Audited non-enforcing MCP proposal tools (`policy_propose`, `case_recommend`) with `KindAgent` attribution |
| S-7, S-8 | OIDC/token RBAC authentication, multi-node hub/agent (`/nodes`, ledger `node` filter) and Helm chart |
| Lineage & image diff | Linear in-place `exec` replacement folding in Process tree (`ledger.FoldExecReplacements`) and read-only Docker `/containers/{id}/changes` overlay enrichment in CEL |
| Verification limits | Hosted `jev`/`Liquid AI` calibration with real API keys, Linux `arm64` `Override` confirmation and live Tetragon checks on `ometsuke-lab` remain dependent on external lab hosts/credentials. [Lab report](../../research/lab-validation-v0.1.0.md) |

Events supports pausing and resuming the displayed stream and filtering by host node. Settings supports provider, credential and budget changes for future calls. The workload firewall is implemented under Enforce → Firewall. [Firewall implementation and verification](2026-11-26-workload-egress.md)

The case audit distinguishes an operator-authored reason, an accepted draft and an edited draft. A seal records the decision, and approved cases can open the separate sealed execution dialog (`E-7`) or draft an unproven watch policy (`E-8`).
