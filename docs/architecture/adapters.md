# Architecture: adapters

Every adapter implements one or more ports from [application.md](application.md), or calls use cases from outside. Adapters never import each other. Back to the [overview](README.md).

## 1. Driven adapters

| Adapter | Port | Notes |
|---|---|---|
| `tetragon` | EventSource, PolicyGateway, CapabilityProbe | gRPC over the Unix socket, with the stream's own filters. Uses `github.com/cilium/tetragon/api` v1.8.0, which was verified to import on its own and to parse exported events |
| `shared/tetragonmap` | none | `func Entry(*tetragon.GetEventsResponse) (ledger.Entry, error)` and the gap derivation. Used by `tetragon` and `replay` alike |
| `replay` | EventSource | Reads `tetra getevents -o json` output: one event per line, protobuf JSON with snake_case names, the same format as Tetragon's export file |
| `docker` | ContainerDirectory | Plain HTTP over `/var/run/docker.sock`; Docker accepts the ID prefix Tetragon provides. Results are cached |
| `metrics` | LossMeter | Reads Tetragon's metrics endpoint |
| `sqlite` | UnitOfWork and repositories | One file in WAL mode: one connection writes, four read-only (`query_only`) connections serve Read beside it. Statements are prepared once per transaction. Migrations are embedded and run at start. The audit table rejects updates and deletes with triggers |
| `cel` | ExpressionEngine | The same expression language Tetragon uses in its filters |
| `graphfile` | none | YAML into a DTO, then `decision.NewGraph`. It validates nothing itself |
| `policyschema` | PolicySchema | Tetragon's JSON Schema for the pinned version, embedded |
| `judge/jev`, `judge/liquid` | Judge | Each maps a domain question to its vendor's request. HTTP, retries and cost accounting come from `shared/httpjson` |
| `llm` | Explainer | Prompts are built from domain types only, with event text fenced as untrusted data. Answers must parse into `casework.Explanation`, or they are discarded. HTTP comes from `shared/httpjson` |
| `screen` | Screener | Flags text that addresses a model |

`shared/tetragonmap`, `shared/httpjson` and `shared/apitypes` are helpers, not adapters: they implement no port, and they are the only packages adapters may import from one another. `shared/apitypes` holds the code generated from `api/openapi.yaml` (wire types and the server interface) and the single hand-written mapping from domain types to wire types.

## 2. Driving adapters

| Adapter | Notes |
|---|---|
| `httpapi` | Implements the server interface generated into `shared/apitypes` from `api/openapi.yaml`. Handlers call use cases and return the shared wire types. Domain errors become HTTP statuses in one function |
| `mcp` | The interface for AI agents: an MCP server, using the official Go SDK (`github.com/modelcontextprotocol/go-sdk`), on the streamable HTTP transport at `/mcp` of the same loopback listener. Off unless configured. Each tool calls one use case and returns the shared wire types, so agents and the web interface see the same shapes. Event text in results is wrapped as untrusted data. There is no tool that seals |
| `web` | Serves the built UI from the binary |

The MCP tools, in the order they arrive:

| Tool | Use case | When |
|---|---|---|
| `ledger_query`, `ledger_entry`, `process_tree` | `view` | With the ledger |
| `policies_list`, `policy_validate` | `policies` | With policies |
| `cases_list`, `case_read` | `cases` | With cases |
| `policy_draft`, `case_recommend` | `policies`, `cases` | Proposals: audited with the agent's name, sealed only by a person |

## 3. Web interface

The same rule in TypeScript: inner folders never import outer ones.

```
ui/src/
  api/          generated types, the fetch client and the live stream hook. The only code that knows a URL
  domain/       pure functions: format a time, shorten an exec ID, label a probability. No React
  theme/        generated from tokens.json; never edited by hand
  components/   the design language as components: Tag, Seal, Gauge, Route, PolicyBlock, LedgerRow, CornerTicks.
                Built on shadcn/ui where it helps, always restyled to the tokens. They never fetch data
  features/     one folder per screen. Composes components with queries
  app/          router, providers, the shell (top bar and sidebar)
```

| Folder | May import |
|---|---|
| `domain` | nothing |
| `theme` | nothing |
| `api` | `domain` |
| `components` | `domain`, `theme` |
| `features` | `api`, `components`, `domain` |
| `app` | everything |

React Query holds server state; the UI keeps no copy of domain rules. It does not decide severity, verdicts or whether a seal is allowed; it shows what the API says and sends what the person chose.

The design language and the screens it must produce are in [../design/README.md](../design/README.md).
