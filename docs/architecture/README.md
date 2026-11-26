# Ometsuke: architecture

This describes the architecture implemented for v0.1.0. The product requirements track future work and the lab report records the scope of real-service verification. [Requirements](../product-requirements.md) · [Lab report](../research/lab-validation-v0.1.0.md)

| Document | Covers |
|---|---|
| This file | Principles, layers, layout, the rules every change follows |
| [domain.md](domain.md) | Entities, value objects and the invariants they enforce |
| [application.md](application.md) | Ports, use cases, the composition root |
| [adapters.md](adapters.md) | Every adapter, and the web interface |
| [runtime.md](runtime.md) | Flows, concurrency, errors, security, failures |
| [quality.md](quality.md) | Single sources of truth, testing, what is verified and what is open |

## 1. Principles

1. **Clean architecture.** Four layers: domain, application, adapters, composition root. Source dependencies point inward only. The domain knows nothing about Tetragon, SQLite, HTTP, React or any model vendor.
2. **Ports and adapters.** The application declares what it needs as interfaces (ports). Every external system is an adapter behind one of them, so each can be replaced by a fake in tests and by another implementation in production.
3. **One source of truth per concept** ([quality.md](quality.md)). A rule, a type or a value is written once; everything else is generated from it or calls it.
4. **Invariants live in the domain.** "Every action needs a seal", "thresholds must be ordered", "an explanation may only cite entries of its case" are enforced by domain constructors and methods, so no adapter or handler can skip them.
5. **The edges are hostile.** Event text, model output and HTTP input are untrusted until a domain constructor has accepted them.
6. **Small files.** No file written by hand is longer than 300 lines. A file that would grow past that is split by responsibility.
7. **Enforced, not hoped for.** Tests fail the build when a package breaks the dependency rule or a file passes 300 lines (section 4).

## 2. Layers

```mermaid
flowchart TB
  subgraph root[Composition root: cmd/ometsuke, internal/bootstrap]
    subgraph adapters[Adapters: internal/adapter]
      subgraph app[Application: internal/app]
        domain[Domain: internal/domain]
      end
    end
  end
```

| Layer | Contains | May import |
|---|---|---|
| Domain | Entities, value objects, invariants, pure domain services | Go standard library and other domain packages |
| Application | Use cases and their ports | Go standard library, domain and other application packages |
| Adapters | Implementations of ports (driven) and entry points that call use cases (driving) | Application, domain, external libraries |
| Composition root | Configuration, wiring, process lifetime | Everything |

Adapters never import each other; what two of them must share lives under `internal/adapter/shared/`. The HTTP and MCP adapters call use cases; neither reaches into SQLite or Tetragon, and Tetragon itself is never modified.

## 3. Layout

```
cmd/ometsuke/                 main: parse flags, call bootstrap, run
internal/
  domain/
    errs/                     The few errors the domain defines: not found, invalid, conflict, seal required, budget exhausted
    ledger/                   Entry, Kind, Severity, Gap, Process, Lineage, Container, Query
    decision/                 Graph, Step, Thresholds, Route, Judgment and Walk
    casework/                 Cases, claims and explanations
    policy/                   Policy, Mode, Standing, Hook, Counters, Proof, ModeChange
    audit/                    Actor, seal, reason provenance and record
    disclosure/               Redaction rules and what may leave the host
    budget/                   Daily budget and spend
    health/                   Kernel capabilities and event loss by stage, as values
  app/
    port/                     Every driven port, in one package
    port/porttest/            One in-memory fake per port, and the contract suites
    agent/                    Live connection, saved socket and restart supervision
    ingest/                   Source, enrichment, persistence and publication
    live/                     Fan-out of new entries to web viewers
    view/                     Query entries, entry detail, lineage, process tree
    decide/                   Run graphs, open cases
    cases/                    Explanations, answers, entry insights, desk views and seals
    policies/                 Validate, load in watch mode, switch mode, reconcile after restart
    healths/                  Connection, loss by stage and kernel capabilities
    audits/                   Audit reading and export
    spend/                    Reservations, settlement and daily spending
    settings/                 Configuration and credential provenance
    words/                    Typed sentence parts and shared terms
  adapter/
    shared/tetragonmap/       Tetragon protobuf → domain. The only mapper, shared by live and replay
    shared/systemone/         Shared judge wire protocol, retries and time limits
    shared/serviceurl/        Provider address validation
    shared/apitypes/          Generated from api/openapi.yaml, plus the one domain → wire mapping. Used by httpapi and mcp
    tetragon/                 gRPC client: events, policies, probes
    replay/                   Event source that reads recorded Tetragon JSON
    docker/                   Container name and image over the Docker socket
    metrics/                  Tetragon's Prometheus loss counters
    hostinfo/                 Local kernel release, architecture and BTF observation
    sqlite/                   Repositories, unit of work, migrations
    cel/                      Expression engine for graph conditions
    graphfile/                Graph YAML → domain Graph
    policyschema/             TracingPolicy validation against Tetragon's JSON Schema
    judge/jev/                Judge: jev
    judge/liquid/             Judge: Liquid AI d1-ultra
    llm/                      Explainer: prompts built from domain types, structured answers
    screen/                   Screener: flags instructions hidden in event text
    httpapi/                  REST and server-sent events, implementing the generated contract
    mcp/                      The interface for AI agents: MCP tools over the same use cases
    web/                      The console's committed build (dist/), embedded and served
  bootstrap/                  Config type, loading, validation, wiring
  archtest/                   Dependency-rule and file-length tests
api/openapi/                  The HTTP contract, one file per area; bundled into api/openapi.yaml
graphs/                       Decision graph files
testdata/recordings/          Recorded Tetragon events in its JSON export format
web/                          The web console, built into internal/adapter/web/dist (adapters.md, section 3)
```

## 4. Rules enforced by tests

`internal/archtest` runs with the ordinary test suite and fails when:

- a package under `internal/domain` imports anything outside the standard library and the domain;
- a package under `internal/app` imports anything under `internal/adapter` or `internal/bootstrap`;
- a package under `internal/adapter` imports another adapter. The only packages adapters may share live under `internal/adapter/shared/`, and those import no adapter themselves;
- a file written by hand in the repository has more than 300 lines.

Generated files and the SHA-256-pinned upstream policy schema are exempt from the length rule. A generated Go file carries the standard `// Code generated ... DO NOT EDIT.` line. Other generated files live under a folder named `generated/`. The dependency rules still apply.

For TypeScript, ESLint's `max-lines` rule is set to 300 and the import rules in [adapters.md](adapters.md) are enforced the same way.
