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

## Remaining work

| Requirement | Open work |
|---|---|
| J-7 | Feed a model investigation back into a decision graph |
| J-8 | Compare two judges or revisions on a recording and tune thresholds |
| J-9 | Edit a decision graph from the console |
| E-7 | Carry out a sealed process or container action |
| E-8 | Draft an unproven policy from a case |
| A-4, A-5 | Accept and audit proposals from named agents |
| S-7, S-8 | Add sign-in and Kubernetes support |
| Verification | The lab report records real-kernel checks, provider calls and anything left unrun |

Events supports pausing and resuming the displayed stream. Settings supports provider, credential and budget changes for future calls. The workload firewall is on the feature branch. [Firewall implementation and verification](2026-11-26-workload-egress.md)

The case audit distinguishes an operator-authored reason, an accepted draft and an edited draft. A seal records the decision while executing the proposed action remains E-7.

The lineage view still shows exec images that replaced one another as separate steps. Folding them into one process step and aligning the lineage limit with that display remain follow-up work. [Live verification](../../research/lab-validation-v0.1.0.md)
