# Ometsuke: architecture

**Status:** draft for the maintainer's review. It describes the first prototype in [product-requirements.md](product-requirements.md). The Go signatures are sketches to show the shape of each boundary, not final code.

## 1. Shape

One Go binary runs on the same host as Tetragon. It holds the web interface as embedded static files, stores its data in a local SQLite file, and listens on loopback.

```mermaid
flowchart LR
  subgraph host[Linux host]
    K[Kernel: Tetragon programs] --> T[Tetragon agent]
    T -- gRPC over Unix socket --> A[Tetragon adapter]
    T -- metrics --> M[Loss reader]
    D[Docker] --> E
    subgraph o[Ometsuke]
      A --> E[Enricher] --> S[(SQLite)]
      M --> S
      E --> G[Graph engine]
      G --> C[Cases]
      C --> S
      P[Policy manager] --> A
      API[HTTP API and event stream] --> S
      API --> P
      UI[Embedded web UI] --> API
    end
  end
  G -- question and entries --> J[Judge: jev or d1-ultra]
  C -- case and entries --> L[Language model]
```

## 2. Components

Each is a Go package with one job and an interface that lets a fake stand in for it.

| Package | Job | Depends on |
|---|---|---|
| `tetragon` | Connect to the agent. Stream events with server-side filters. List, add, delete and configure policies. Read health, version and feature probes | Tetragon's Go API package, `github.com/cilium/tetragon/api/v1/tetragon` |
| `loss` | Read Tetragon's metrics endpoint and turn the loss counters into a per-stage picture | Tetragon's metrics server being enabled |
| `enrich` | Build the process tree from `exec_id` and `parent_exec_id`. Add container name and image from Docker. Derive what is missing from an entry's flags | `tetragon`, Docker |
| `store` | Persist entries, processes, cases, judgments, explanations, policies and the audit log | SQLite |
| `graph` | Load graph files. Decide which entries enter a graph. Evaluate nodes. Produce a route | `judge`, `llm`, CEL |
| `judge` | Ask a decision model for a probability | jev or d1-ultra over HTTP |
| `llm` | Explain, investigate, answer | One language model over HTTP |
| `guard` | Screen event text for instructions aimed at a model, redact secrets, and enforce the daily budget | none |
| `policy` | Validate against the schema, load in watch mode, read status and counters, switch mode with a seal, keep copies and reload them | `tetragon`, `store` |
| `api` | Serve the HTTP API and the live event stream; serve the embedded UI | everything above |
| `replay` | Stand in for Tetragon by replaying recorded events. Used for development on macOS and for regression tests of graphs | recorded event files |

## 3. Boundaries

```go
// A source of kernel events and the policies behind them. Tetragon in production, replay in development.
type Source interface {
    Events(ctx context.Context, f Filter) (<-chan Entry, error)
    Policies(ctx context.Context) ([]PolicyStatus, error)
    AddPolicy(ctx context.Context, yaml string, mode Mode) error
    SetMode(ctx context.Context, name string, mode Mode) error
    Probes(ctx context.Context) (Probes, error)
}

// A decision model. It returns a number, never prose.
type Judge interface {
    Name() string
    Version() string
    Judge(ctx context.Context, q Question, evidence []Entry) (Judgment, error)
}

// A language model. A closed task in, a structured answer out. It has no tools and cannot act.
type Explainer interface {
    Explain(ctx context.Context, c Case) (Explanation, error)       // plain words, with entry references
    Answer(ctx context.Context, c Case, question string) (Explanation, error)
    Investigate(ctx context.Context, c Case, open Question) (Finding, error)
}
```

The language model is called without an agent loop. The graph decides what is asked and when; the model answers one bounded question at a time. This keeps cost predictable and means text from an attacker can change an answer but not the flow.

## 4. The path of one event

1. **Kernel to adapter.** Tetragon filters in the kernel, then sends the event on the stream. The adapter asks only for what a graph or the ledger needs, using the stream's own filters.
2. **Enrichment.** The entry is attached to its process and container. If Tetragon flagged it as incomplete, that is recorded with the reason.
3. **Ledger.** The entry is stored and pushed to open browsers.
4. **Graph.** If the entry matches a graph's entry condition, the graph runs. Nodes that read the event cost nothing. A judged node sends the question and a bounded set of entries to the judge.
5. **Outcome.** A route ends in "record and close", or in a proposed action, which opens a case.
6. **Explanation.** For a case, the language model writes what happened, citing entries. If it is unavailable, the case still shows the route and the entries.
7. **Seal.** A person approves or rejects, with a reason. The audit log records it.

## 5. Storage

SQLite, one file. Tables, in outline:

| Table | Holds |
|---|---|
| `entries` | Events as received, plus what is missing from each |
| `processes` | One row per `exec_id`, with parent, container and lifetime |
| `cases` | A proposed action, its state and the route that led to it |
| `judgments` | Question, judge, version, probability, thresholds, the entries sent |
| `explanations` | The model's text, the entry references, the model and version |
| `policies` | Ometsuke's own copy of each policy and its proof steps |
| `audit` | Append-only: who, when, what, why |

Entries are kept for a short window; entries tied to a case are kept with it. The audit log is never trimmed.

## 6. Security model

- **Reach.** Loopback only. Tetragon's socket has no authentication, so anything that can reach Ometsuke's API could change kernel policy through it.
- **Event text is hostile.** Command lines, paths and environment are written by the processes being watched. They are escaped in the interface, screened before reaching any model, and never treated as instructions.
- **Models cannot act.** Neither the judge nor the language model has a route to Tetragon, Docker or the audit log. They return data to the graph or the case.
- **Secrets.** Arguments are redacted before leaving the host. Keys for the judge and the model come from the environment, not from files in the repository.
- **Seals.** Loading a policy, switching to enforce and, later, killing or isolating all require a person, a reason and an audit entry.
- **Honest limits.** With root on the host an attacker can forge events and stop the agent. Ometsuke says this where it matters and does not claim otherwise.

## 7. When something fails

| Failure | Behaviour |
|---|---|
| Tetragon restarts | Reconnect, then load Ometsuke's copies of the policies again, and record it |
| Ometsuke is slow to read the stream | Tetragon drops events for this listener; the loss shows in the top bar and on the health screen |
| Judge unreachable or over budget | The node answers "uncertain"; the case goes to a person |
| Language model unreachable | No explanation; the case shows its route and entries |
| A policy fails to load or attaches only some hooks | Shown as not loaded or partly attached, with the reason per hook |

## 8. Running and developing

- **Production shape:** one binary beside Tetragon; on Kubernetes later, one per node.
- **Development on macOS:** `replay` feeds recorded events, so the ledger, the graph, cases and the interface can be built without a kernel.
- **On Linux:** a VM with Tetragon and Docker for anything that must be proven: policies loading, counters, enforcement.
- **Tests:** unit tests against fakes for every boundary; replay tests that pin a graph revision's answers on recorded events; policy tests on the Linux machine.

## 9. Decisions still open

- How to tell that a binary is not part of its container's image. One candidate is to check whether its path resolves into the container's writable layer.
- How the two judges' question types map onto one `Question`. This waits on their documentation.
- Whether graph files live in the repository, in Ometsuke's data directory, or both.
- Which language model is wired up first.
- Where Ometsuke's data directory lives and who may read it.
