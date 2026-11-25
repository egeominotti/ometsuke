# Ometsuke: product requirements

**Status:** draft for the maintainer's review. Built (v0.0.2): recorded events replayed into the ledger, queryable over the HTTP API and streamed live, and the web console embedded in the binary, with Overview, Events and Process tree live and the other screens showing "Not available yet". The rest is not built. Sections marked *proposed* are the author's suggestions and need a yes or a change before work starts.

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
7. **Agents are users too.** AI agents reach Tetragon through Ometsuke's agent interface, never through Tetragon's socket, and Tetragon is not modified. They follow a person's rules minus the seal: they can read and propose, never act.

## 5. Requirements

Priority **P0** is the first prototype. **P1** follows it. The split is *proposed*.

### Watch

| ID | Requirement | Priority |
|---|---|---|
| W-1 | Show a live ledger of events with time, severity, kind, process, PID and container, filterable by a CEL expression evaluated inside Tetragon | P0 |
| W-2 | Show the detail of one entry, including container name and image obtained from Docker | P0 |
| W-3 | Mark an entry that arrived incomplete and say what is missing (truncated arguments, parent not found, read from procfs at startup) | P0 |
| W-4 | Show the process tree of a container, with the path to a selected process lit | P0 |
| W-5 | Open with a summary sentence and an event-density strip, not a row of number tiles | P0 |
| W-6 | Hold and resume the live stream | P1 |

### Judge

| ID | Requirement | Priority |
|---|---|---|
| J-1 | Run each matching event through a decision graph defined in a versioned file | P0 |
| J-2 | Ship one graph: a program started inside a container | P0 |
| J-3 | Support two judges, jev and Liquid AI d1-ultra, chosen by configuration and pinned per graph revision | P0 for one judge, P1 for the second |
| J-4 | Open a case when a graph reaches an action, showing the route taken, each judgment with its thresholds, and the entries it rests on | P0 |
| J-5 | Show the language model's explanation of a case and of a selected entry, with numbered references to entries | P0 |
| J-6 | Let the operator ask the language model a question about a case | P0 |
| J-7 | Send an uncertain judgment to the language model for investigation, then to a person | P1 |
| J-8 | Replay recorded events through a graph revision and compare the answers of two judges or two revisions | P1 |
| J-9 | Edit a graph from the interface | P1 |

### Enforce

| ID | Requirement | Priority |
|---|---|---|
| E-1 | List policies with their standing, hooks attached, counters and kernel memory | P0 |
| E-2 | Validate a policy against the Tetragon schema before loading | P0 |
| E-3 | Load a policy in watch mode and report per-hook status | P0 |
| E-4 | Show what a watching policy would have done, from Tetragon's own counters | P0 |
| E-5 | Switch a policy between watch and enforce, with a seal, a reason and the policy name typed to confirm | P0 |
| E-6 | Keep a copy of every policy and load it again after Tetragon restarts | P0 |
| E-7 | Carry out a sealed action on a process or container (kill, isolate) | P1 |
| E-8 | Draft a policy from a case; it is labelled Unproven until it has loaded | P1 |

### Agents

| ID | Requirement | Priority |
|---|---|---|
| A-1 | Serve an MCP interface for AI agents from Ometsuke itself, on the same loopback listener. Off unless turned on in configuration | P0 |
| A-2 | Read tools: query the ledger, an entry with its lineage, a container's process tree; later, policies with their standing, cases, and health | P0 for the ledger, the rest as each area lands |
| A-3 | Every tool result marks command lines, paths and other event text as untrusted data | P0 |
| A-4 | Propose tools: draft a policy (labelled Unproven), attach a recommendation to a case. Nothing an agent sends changes the kernel; a person seals | P1 |
| A-5 | Every proposal from an agent is in the audit log, with the agent's name as the client gave it | P1 |
| A-6 | Agents see the same data as the web interface, in the same shapes, from the same contract | P0 |

### Record and system

| ID | Requirement | Priority |
|---|---|---|
| R-1 | Keep an append-only audit log of every seal and every change Ometsuke made, with who, when, what and why | P0 |
| S-1 | Show the connection to Tetragon and the count of lost events at all times | P0 |
| S-2 | Show where an event can be lost on its way and how many were, from Tetragon's metrics | P0 |
| S-3 | Show what the kernel supports (kill, refuse, LSM), from Tetragon's feature probes | P0 |
| S-4 | Cap the daily spend on judgments and explanations; when the cap is reached, stop judging and bring uncertain events to a person | P0 |
| S-5 | Screen event text before it reaches a model, and redact secrets in arguments | P0 |
| S-6 | A dark and a light theme | Dark P0, light P1 |
| S-7 | Sign-in, so the interface can be reached from another machine | P1 |
| S-8 | Kubernetes: one instance per node, and a view across nodes | P1 |

## 6. Scope of the first prototype (*proposed*)

- **One Linux host**, with Tetragon running as a service or a container, and Docker.
- **Read, explain, propose.** The prototype watches, judges, explains and opens cases. Sealing a case records the decision; carrying the action out (E-7) comes later.
- **Policy modes are the one thing it changes.** Loading in watch mode and switching to enforce go through Tetragon's API, always with a seal.
- **Development on macOS** runs against a fake Tetragon that replays recorded events. A Linux machine is needed for anything that must be true on a kernel.
- **Agents read from the start.** The MCP interface ships with the ledger tools; propose tools follow once policies and cases exist.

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

- Anyone who can open Tetragon's socket can change kernel policy.
- Linux 4.19 or later with BTF; arm64 needs 5.10 or later. Blocking through LSM needs `bpf` in the `lsm=` boot list.
- `Sigkill` does not guarantee the operation in flight is stopped. Refusing an operation needs `Override`, which works only on system calls and `security_` functions.
- A policy holds one kind of hook, five selectors per hook, five arguments and three actions per selector.
- Without Kubernetes, an event carries only a container ID prefix.

## 9. Risks and open questions

- **`Override` on arm64 is unconfirmed.** The development machine is an Apple Silicon Mac, so enforcement tests may need another host.
- **Neither judge's official documentation has been read.** d1-ultra's API shape and its three question types are unknown; see [research/decision-models.md](research/decision-models.md).
- **Telling whether a binary belongs to the container image** is the first question of the first graph, and the reliable way to answer it has not been chosen.
- **Event content leaves the host** when it is sent to a judge or a hosted model. Redaction reduces this; a local language model would remove it for explanations but not for judgments.
- **A flood of events** is the one attack a workload can mount on Tetragon. The spending cap protects the budget, not the operator's attention.
- **The numbers in section 7 may come out against the idea.** That is a result, not a failure.

## 10. Out of scope

- Replacing Tetragon or writing eBPF programs of our own.
- Fully automatic response.
- Long-term storage, search across months, compliance reports.
- Hosts without Tetragon.
