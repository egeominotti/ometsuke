# Ometsuke: product requirements

**Status (v0.1.0).** The single-host prototype implements the ledger, live connection, policy workflow, audit, decision graphs, case desk, Settings and read-only MCP. The table below records the implementation status of each requirement. Real-service verification has its own scope. [Lab report](research/lab-validation-v0.1.0.md)

## 1. The problem

Open source Tetragon gives a host deep visibility into what the kernel does, and the means to stop it. What it does not give is a way to use that without being an expert:

- **No interface.** There is the `tetra` command line and a stream of JSON. The dashboards belong to the paid edition.
- **Events without meaning.** The stream says what happened, not whether it matters. Sorting it is left to the reader.
- **Policies are hard to write and impossible to try safely.** There is no validate command and no dry run. A mistake shows up only when the policy is loaded on a kernel, or not at all: a policy can load and block nothing.
- **Loss is silent.** When events are dropped, nothing in the stream says so. Only metrics do.
- **Policies added at runtime vanish on restart** unless a specific option is set.

The evidence for each of these is in [research/](research/README.md).

## 2. What Ometsuke is

A web console that sits next to Tetragon on the same host. It shows what the kernel saw, what was decided about it, and why. Two kinds of AI help, and neither can act:

- A **judge** puts a probability on a question about an event.
- A **language model** explains what happened in plain words and answers the operator's questions.

Every action that changes what the kernel enforces, or that touches a process or a container, needs a person's seal.

## 3. Who it is for

- **First:** the person who runs Tetragon on one Linux host or a handful of them, and is responsible for both keeping it running and reacting to what it reports. They know Linux well. They are not an eBPF specialist.
- **Later:** teams running Tetragon on Kubernetes clusters.

Not for: organisations that need a full SIEM, a compliance reporting tool, or protection against an attacker who already has root on the host. Tetragon's own threat model says no data from such a host can be trusted, and Ometsuke inherits that limit.

## 4. Principles

1. **A person seals every action.** Ometsuke proposes; it does not kill, isolate, load or enforce by itself.
2. **AI explains, it does not decide alone.** A judgment is shown with its number, its thresholds and the judge that gave it. An explanation is labelled as the model's and points to the entries it rests on.
3. **Say what is missing.** Lost events, incomplete entries and unproven policies are shown as such, never hidden.
4. **Everything is an API.** Tetragon, the judge, the language model and Docker each sit behind an interface. The web UI is only a client of Ometsuke's own API.
5. **Local by default.** Tetragon's socket has no authentication, so Ometsuke listens on loopback only until sign-in exists.
6. **Its own look.** The interface follows the Ometsuke design language in [design/](design/README.md), not a stock dashboard.
7. **Read and non-enforcing proposal access for agents.** The MCP interface exposes read-only views, policy validation and two audited proposal tools (`policy_propose`, `case_recommend`). Untrusted text is marked, agent drafts remain `Unproven` outside `kept_policies`, and only an operator can seal.

## 5. Requirements

Priority **P0** is the first prototype. **P1** follows it. The split is *proposed*.

### Watch

**Implemented in v0.1.0.** Threat signals link the observations behind a lead and carry the selected evidence into a watch draft. The operator can trace a temporary executable from its start to a later TCP hook on the same execution. Contextual AI help is available during investigation, setup and review. [Operator workflow](threat-investigation.md)

| ID | Requirement | Priority | v0.1.0 |
|---|---|---|---|
| W-1 | Show a live ledger of events with time, severity, kind, process, PID and container, filterable by a CEL expression evaluated inside Tetragon | P0 | Implemented. CEL filter is set at startup and shown read-only |
| W-2 | Show the detail of one entry, including container name and image obtained from Docker | P0 | Implemented |
| W-3 | Mark an entry that arrived incomplete and say what is missing (truncated arguments, parent not found, read from procfs at startup) | P0 | Implemented |
| W-4 | Show the process tree of a container, with the path to a selected process lit | P0 | Implemented |
| W-5 | Open with a summary sentence and an event-density strip, not a row of number tiles | P0 | Implemented. The watch window selects the latest 15, 30 or 60 minutes of ledger data |
| W-6 | Hold and resume the live stream | P1 | Available in Events. The view holds its position while ingestion continues and refreshes when the operator resumes updates. |

### Judge

| ID | Requirement | Priority | v0.1.0 |
|---|---|---|---|
| J-1 | Run each matching event through a decision graph defined in a versioned file | P0 | Implemented |
| J-2 | Ship one graph: a program started inside a container | P0 | Implemented |
| J-3 | Support two judges, jev and Liquid AI d1-ultra, chosen by configuration and pinned per graph revision | P0 for one judge, P1 for the second | Both wire adapters verified with synthetic loopback endpoints. Hosted calibration remains open |
| J-4 | Open a case when a graph reaches an action, showing the route taken, each judgment with its thresholds, and the entries it rests on | P0 | Implemented |
| J-5 | Show the language model's explanation of a case and of a selected entry, with numbered references to entries | P0 | Implemented |
| J-6 | Let the operator ask the language model a question about a case | P0 | Implemented |
| J-7 | Send an uncertain judgment to the language model for investigation, then to a person | P1 | Implemented (`kind: investigated` step with screened evidence, budget metering and safe `uncertain` fallback) |
| J-8 | Replay recorded events through a graph revision and compare the answers of two judges or two revisions | P1 | Implemented (`POST /api/v1/graphs/compare` and `/graphs/compare` for revisions, candidate YAML, thresholds and optional live judge) |
| J-9 | Edit a graph from the interface | P1 | Implemented (`/graphs/editor` with live DAG preview, YAML/CEL validation, human-sealed `0600` save and hot-reload) |

### Enforce

The operator may choose manual control, proposal-only monitoring or autonomous investigation of one temporary directory. The controller gathers current kernel evidence and a closed model assessment for each exact executable. A kernel block requires a separate operator seal for that path. **Model usage** exposes the accounting for model and judge operations. [Delegated operation](autonomous-protection.md)

| ID | Requirement | Priority | v0.1.0 |
|---|---|---|---|
| E-1 | List policies with their standing, hooks attached, counters and kernel memory | P0 | Implemented |
| E-2 | Validate a policy against the Tetragon schema before loading | P0 | Implemented |
| E-3 | Load a policy in watch mode and report per-hook status | P0 | Implemented |
| E-4 | Show what a watching policy would have done, from Tetragon's own counters | P0 | Implemented |
| E-5 | Switch a policy between watch and enforce, with a seal, a reason and the policy name typed to confirm | P0 | Implemented |
| E-6 | Keep a copy of every policy and load it again after Tetragon restarts | P0 | Implemented for previously managed policies. An operator can also edit a copy as a new draft and seal its watch-mode load under a distinct name |
| E-7 | Carry out a sealed action on a process or container (kill, isolate) | P1 | Implemented (`POST /api/v1/actions/execute` and `/actions/execute` requiring explicit confirmation, reason and seal) |
| E-8 | Draft a policy from a case; it is labelled Unproven until it has loaded | P1 | Implemented (`GET /api/v1/decisions/{id}/policy-draft` and `/policies/load?case=<id>`, always monitor-mode and `Unproven`) |

### Agents

| ID | Requirement | Priority | v0.1.0 |
|---|---|---|---|
| A-1 | Serve an MCP interface for AI agents from Ometsuke itself, on the same loopback listener. Off unless turned on in configuration | P0 | Implemented |
| A-2 | Read tools: query the ledger, an entry with its lineage, a container's process tree; later, policies with their standing, cases, and health | P0 for the ledger, the rest as each area lands | Implemented |
| A-3 | Every tool result marks command lines, paths and other event text as untrusted data | P0 | Implemented |
| A-4 | Propose tools: draft a policy (labelled Unproven), attach a recommendation to a case. Nothing an agent sends changes the kernel; a person seals | P1 | Implemented (`policy_propose` and `case_recommend`, stored separately from `kept_policies` and seals) |
| A-5 | Every proposal from an agent is in the audit log, with the agent's name as the client gave it | P1 | Implemented (`agent-proposal` audit records attributed to `KindAgent`) |
| A-6 | Agents see the same data as the web interface, in the same shapes, from the same contract | P0 | Implemented. MCP shares the wire shapes and screens result text |

### Record and system

| ID | Requirement | Priority | v0.1.0 |
|---|---|---|---|
| R-1 | Keep an append-only audit log of every seal and every change Ometsuke made, with who, when, what and why | P0 | Implemented |
| S-1 | Show the connection to Tetragon and the count of lost events at all times | P0 | Implemented |
| S-2 | Show where an event can be lost on its way and how many were, from Tetragon's metrics | P0 | Implemented |
| S-3 | Show what the kernel supports (kill, refuse, LSM), from Tetragon's feature probes | P0 | Implemented |
| S-4 | Cap the daily spend on judgments and explanations; when the cap is reached, stop judging and bring uncertain events to a person | P0 | Implemented |
| S-5 | Screen event text before it reaches a model, and redact secrets in arguments | P0 | Implemented |
| S-6 | A dark and a light theme | Dark P0, light P1 | Implemented |
| S-7 | Sign-in, so the interface can be reached from another machine | P1 | Implemented (OIDC PKCE+JWKS, static bearer tokens, RBAC `viewer`/`operator`/`admin`, TLS and non-loopback gating) |
| S-8 | Kubernetes: one instance per node, and a view across nodes | P1 | Implemented (Helm chart, `ometsuke agent` DaemonSet mode, `/nodes` hub UI and ledger `node` filter) |

## 6. Scope of the first prototype

- **One Linux host**, with Tetragon running as a service or a container, and Docker.
- **Read, explain, propose.** The prototype watches, judges, explains and opens cases. Sealing a case records the decision; carrying the action out (E-7) comes later.
- **Sealed policy changes.** Loading in watch mode, switching to enforce and returning to watching go through the live adapter under an operator seal. Reconnect may restore a verified copy in monitor mode. [Runtime](architecture/runtime.md) · [Tetragon lab report](research/lab-validation-v0.1.0.md)
- **Development and verification.** Work happens on macOS. The Proxmox lab guest runs the tests through Tailscale, including the real Linux agent checks.
- **Read-only agents.** The nine MCP tools cover the ledger, policies, cases, Health and Audit. They are off by default.

## 7. How we will know it works

The prototype is also an experiment. It should answer these, with numbers:

| Question | Measure |
|---|---|
| Does it remove noise? | Share of events closed by the graph without a person, on a normal workload |
| Is the judgment right? | Precision and recall on simulated attacks: reverse shell, miner, credential read, container escape |
| Are the probabilities honest? | When a judge says 0.9, is it right nine times in ten on these events? |
| Is it affordable? | Time from event to case, and cost per thousand events |
| Do drafted policies work? | They load, stop the replayed attack, and stay quiet on the normal workload |
| Does it resist manipulation? | Attacks that hide instructions in arguments and file names |

Two comparisons give the numbers meaning: Tetragon with static rules only, and the same flow with a language model and no judge. If a judge does not beat the second, it has not earned its place.

## 8. Constraints that come from Tetragon and the kernel

- Accounts that can open Tetragon's socket can change kernel policy. [Tetragon operations](research/tetragon-operations.md)
- The prototype's live checks use Tetragon v1.8.0 on Debian 13 with Linux 6.12. Available hooks and helpers depend on kernel configuration. [Kernel research](research/ebpf-fundamentals.md) · [Lab report](research/lab-validation-v0.1.0.md)
- Policy schema, hook and action semantics come from Tetragon. A successful monitor load and observed hook status provide the proof for the current managed copy. [TracingPolicy research](research/tetragon-tracing-policy.md)
- Docker lookups enrich the container ID recorded by the source when the configured local socket is available. [Docker and Tetragon observations](research/tetragon-operations.md)

## 9. Risks and open questions

- **`Override` on arm64 is unconfirmed.** The development machine is an Apple Silicon Mac, so enforcement tests may need another host.
- **Provider evidence.** The judge and model adapters pass loopback contract tests. The lab report records any real calls and gives the limits of that evidence. The shipped thresholds are untuned on the operator's workload. [Decision-model research](research/decision-models.md) · [Lab report](research/lab-validation-v0.1.0.md)
- **Container image membership.** When Docker is available, read-only `GET /containers/{id}/changes` enriches CEL with `image.changes_known` and `image.added_files` (overlay layer additions/modifications). Overlay diffs do not cover bind mounts or `tmpfs` volumes, and stay unknown in replay mode or without Docker.
- **Event content leaves the host** when it is sent to a judge or a hosted model. Redaction reduces this; a local language model would remove it for explanations but not for judgments.
- **A flood of events** is the one attack a workload can mount on Tetragon. The spending cap protects the budget, not the operator's attention.
- **The numbers in section 7 may come out against the idea.** That is a result, not a failure.

## 10. Out of scope

- Replacing Tetragon as the source of runtime events. The unreleased workload firewall uses its own cgroup hooks for outbound TCP. [Firewall scope](workload-egress.md#coverage-and-evidence)
- Fully automatic response.
- Long-term storage, search across months, compliance reports.
- Hosts without Tetragon.
