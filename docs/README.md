# Ometsuke documentation

Ometsuke is an open web console, decision engine, runtime DFIR workbench, and human-sealed control plane for [Cilium Tetragon](https://github.com/cilium/tetragon). Start with the [project README](../README.md) and the [operations guide](operations.md). [Changelog](../CHANGELOG.md)

## Start here

| Document | Scope |
|---|---|
| [installation.md](installation.md) | User-local installation and launching the isolated synthetic `ometsuke demo` |
| [operations.md](operations.md) | Running beside Tetragon on Linux, socket groups, SSH jump-host access, policy packs, and MCP |
| [systemd.md](systemd.md) | Supervised non-root systemd service and optional read-only forensics capability drop-in |
| [development-compose.md](development-compose.md) | Isolated local development stack with synthetic events and alert receivers |
| [backup-recovery.md](backup-recovery.md) | Hot `0600` SQLite ledger backups (`ometsuke backup-ledger`) and recovery rehearsal |

## Runtime observability, forensics & threat hunting

| Document | Scope |
|---|---|
| [forensics.md](forensics.md) | Kernel live, Firewall live, Memory forensics (VMA/FD/NS/SHA-256), Host DFIR sweep, Drift diff, Binary FIM, DNS tunneling, Watchlists, Audit hash-chain, Signed bundles, and 28 MCP tools (26 read-only + 2 non-binding proposals) |
| [threat-investigation.md](threat-investigation.md) | Correlating threat signals, reviewing evidence, and sealing targeted watch policies |
| [workload-egress.md](workload-egress.md) | Observing outbound TCP per workload, approving cgroup v2 allowlists, and local recovery |
| [autonomous-protection.md](autonomous-protection.md) | Delegated directory monitoring, positive-evidence proposals, and revocation |
| [ai-agent-guard.md](ai-agent-guard.md) | Automatic Ring 0 discovery for AI coding agents, LLM runtimes, and MCP servers with the 8-policy `ai-agent-runtime-guard` pack |

## Decision engine, AI models, alerting & fleet

| Document | Scope |
|---|---|
| [decision-graph.md](decision-graph.md) | Versioned YAML decision graphs (`read`, `judged`, `investigated`, `check`, `action`), bounded CEL expressions, 18 decision graphs (17 catalog + built-in), comparative replay, and live Graph editor |
| [language-models.md](language-models.md) | Configuring Anthropic, OpenAI, Gemini, and Ollama providers, output formats, and UTC daily spend accounting |
| [alerts.md](alerts.md) | Background alert rules and delivery across Webhook, SMTP Email, Telegram, Slack, PagerDuty, Syslog (RFC 5424), and OTLP/HTTP |
| [fleet-and-auth.md](fleet-and-auth.md) | Multi-host fleet hub/agent deployment, Helm chart, OIDC (PKCE + JWKS) & bearer token RBAC |
| [enterprise-governance.md](enterprise-governance.md) | Cross-node lateral movement, monitor-first canary rollouts, Four-Eyes cryptographic seals, multi-framework compliance, GitOps, and S3 Object Lock WORM archives |

## Architecture, design & validation

| Document | Scope |
|---|---|
| [architecture/README.md](architecture/README.md) | Four-layer clean architecture, domain/app/adapter boundaries, runtime security model, and benchmarks |
| [formal-verification.md](formal-verification.md) | 6 TLA+ formal specifications exhaustively verified with TLC 2.19 (1,936,802 states generated, 280,622 distinct, 0 errors) |
| [design/README.md](design/README.md) | Design system tokens, typography, signal palette, and visual identity checks |
| [design/mockups/README.md](design/mockups/README.md) | Screen mockup specifications verified pixel-by-pixel across dark and light themes |
| [product-requirements.md](product-requirements.md) | Product goals, requirements traceability, and non-goals |
| [research/README.md](research/README.md) | Primary research on Tetragon v1.8.0, eBPF bounds, decision models, and [lab validation](research/lab-validation-v0.1.0.md) |
| [../SECURITY.md](../SECURITY.md) · [../CONTRIBUTING.md](../CONTRIBUTING.md) | Security boundary, vulnerability reporting, and contribution workflow |
