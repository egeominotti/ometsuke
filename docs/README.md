# Ometsuke documentation

The v0.1.0 prototype runs beside a live agent or on a recording and connects every console section to the runtime API. Start with the [project README](../README.md) and the [operations guide](operations.md). The requirements and lab report distinguish implemented features from deferred work and real-service verification. [Changelog](../CHANGELOG.md)

| Document | What it answers |
|---|---|
| [product-requirements.md](product-requirements.md) | What problem Ometsuke solves, for whom, what the first prototype must do, and how we will know it works |
| [architecture/](architecture/README.md) | Clean architecture: layers, domain, ports, use cases, adapters, runtime, sources of truth, testing |
| [decision-graph.md](decision-graph.md) | How an event becomes a proposed action: the kinds of step, the file format, the rules |
| [installation.md](installation.md) | Install for one user and start the isolated demo |
| [language-models.md](language-models.md) | Connect local or hosted language models and choose their output format |
| [development-compose.md](development-compose.md) | Start the isolated development stack, emit synthetic observations and inspect the three local receivers |
| [alerts.md](alerts.md) | Investigate a finding, configure webhook, email and Telegram, and verify per-channel receipts |
| [workload-egress.md](workload-egress.md) | Observe outbound TCP, approve a workload allowlist and recover locally |
| [autonomous-protection.md](autonomous-protection.md) | Run a directory investigation, review exact socket responses and revoke the delegation |
| [threat-investigation.md](threat-investigation.md) | Follow a signal to its ledger evidence, review a policy for that executable and verify what the kernel observed |
| [operations.md](operations.md) | Start beside Tetragon on Linux, configure local sockets, metrics, Docker and credentials |
| [systemd.md](systemd.md) | Run the console as a supervised Linux service under a dedicated account |
| [backup-recovery.md](backup-recovery.md) | Copy an active ledger, preserve a complete installation and rehearse recovery |
| [design/](design/README.md) | The design language every screen follows, and the tokens it names |
| [design/mockups/](design/mockups/README.md) | **The specification of every screen.** Read a screen's mockup (dark and light) before changing what it shows; the web interface must be identical to it |
| [research/defensive-evaluation.md](research/defensive-evaluation.md) | Reproduce an incident-like sequence and a legitimate lookalike, compare operator evidence and review the real DeepSeek results |
| [research/](research/README.md) | What Tetragon, eBPF and the two decision models actually do, with sources |
| [research/lab-validation-v0.1.0.md](research/lab-validation-v0.1.0.md) | The tested kernel, commands, results and checks left pending |
| [Console runtime review](research/console-runtime-review.md) | Section coverage, reproduced defects and SQLite benchmarks on a 300,000-entry ledger |
| [superpowers/plans/](superpowers/plans/README.md) | The roadmap of seven plans, and the detailed plan of each one built so far |
| [screenshots/](screenshots/) | The README's screenshots of the console, both themes |
| [../SECURITY.md](../SECURITY.md), [../CONTRIBUTING.md](../CONTRIBUTING.md) | How to report a vulnerability; how to contribute |

Start with the product requirements. Read the research before stating anything about Tetragon or eBPF.
