# Ometsuke: architecture

**Status:** draft for the maintainer's review. It describes how the system in [../product-requirements.md](../product-requirements.md) is put together. Go and TypeScript snippets show the shape of each boundary; they are not final code.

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
| Domain | Entities, value objects, invariants, pure domain services | Go standard library only |
| Application | Use cases, and the ports they need | Domain |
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
    decision/                 Graph, Step, Thresholds, Verdict, Route, Question, Judgment, Walk
    casework/                 Case, Seal, Explanation, Reference
    policy/                   Policy, Mode, Standing, Hook, Counters, Proof, ModeChange
    audit/                    Record, Actor
    disclosure/               Redaction rules and what may leave the host
    budget/                   Daily budget and spend
    health/                   Kernel capabilities and event loss by stage, as values
  app/
    port/                     Every driven port, in one package
    port/porttest/            One in-memory fake per port, and the contract suites
    ingest/                   Source → enrich → store → publish → decide
    live/                     Fan-out of new entries to web viewers and agents
    view/                     Query entries, entry detail, lineage, process tree
    decide/                   Run graphs, open cases
    cases/                    Explain, answer, seal
    policies/                 Validate, load in watch mode, switch mode, reconcile after restart
    health/                   Connection, loss by stage, kernel capabilities
  adapter/
    shared/tetragonmap/       Tetragon protobuf → domain. The only mapper, shared by live and replay
    shared/httpjson/          What the judges and the model share: HTTP, retries, timeouts, cost accounting
    shared/apitypes/          Generated from api/openapi.yaml, plus the one domain → wire mapping. Used by httpapi and mcp
    tetragon/                 gRPC client: events, policies, probes
    replay/                   Event source that reads recorded Tetragon JSON
    docker/                   Container name and image over the Docker socket
    metrics/                  Tetragon's Prometheus loss counters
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

- a package under `internal/domain` imports anything outside the Go standard library;
- a package under `internal/app` imports anything under `internal/adapter` or `internal/bootstrap`;
- a package under `internal/adapter` imports another adapter. The only packages adapters may share live under `internal/adapter/shared/`, and those import no adapter themselves;
- a file written by hand in the repository has more than 300 lines.

**Generated files** are exempt from the length rule only. A Go file is generated when it carries the standard `// Code generated ... DO NOT EDIT.` line; other generated files live under a folder named `generated/`. Where a generator can split its output (per tag, per area), it is configured to.

For TypeScript, ESLint's `max-lines` rule is set to 300 and the import rules in [adapters.md](adapters.md) are enforced the same way.
