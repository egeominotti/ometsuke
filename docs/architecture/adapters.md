# Architecture: adapters

Every adapter implements one or more ports from [application.md](application.md), or calls use cases from outside. Adapters never import each other. Back to the [overview](README.md).

## 1. Driven adapters

| Adapter | Port | Notes |
|---|---|---|
| `tetragon` | EventSource, PolicyGateway, CapabilityProbe | gRPC over the Unix socket, with the stream's own filters. Uses `github.com/cilium/tetragon/api` v1.8.0, which was verified to import on its own and to parse exported events |
| `shared/tetragonmap` | none | `func Entry(*tetragon.GetEventsResponse) (ledger.Entry, error)` and the gap derivation. Used by `tetragon` and `replay` alike |
| `replay` | EventSource | Reads `tetra getevents -o json` output: one event per line, protobuf JSON with snake_case names, the same format as Tetragon's export file |
| `docker` | ContainerDirectory | Plain HTTP over the socket `-docker` names (`/var/run/docker.sock` by default), GET only, 2 s per request: `GET /containers/{id}/json`, the name without its leading `/` and `Config.Image`, under the 31 characters Tetragon reports. Docker resolves that prefix: run on the lab VM on 2026-11-25 (Docker 26.1.5, API 1.45) by `TestLabPrefix`, and end to end with Tetragon v1.8.0. Docker resolves a name before a prefix (run the same day), so an answer whose `Id` does not start with the prefix, a container named like it, is not taken. Found containers are cached for the life of the process, misses for 30 s, at most 4,096 of each. Ingest asks on its own path, so a failure is kept for 30 s too, as an error that is not `ErrNotFound` (the container is asked again later, not settled as unknown): a Docker that cannot be reached or does not answer in 2 s fails every lookup at once until then, and an error answer (a 5xx, a body that is not JSON, one over 4 MiB) fails that ID. A failure the caller's own context caused is not kept. Warnings come at most once a minute with the count held back. A name or an image over 256 bytes is cut at a character boundary and ends in `…`. The socket is looked for at start only: if it is missing then, container names are off until Ometsuke starts again |
| `metrics` | LossMeter | Reads Tetragon's metrics endpoint |
| `sqlite` | UnitOfWork and repositories | One file in WAL mode: one connection writes, four read-only connections (`mode=ro`, `query_only`) serve Read beside it. The -wal file is bounded: see below. Statements are prepared once per transaction. Migrations are embedded and run at start. The audit table rejects updates and deletes with triggers |
| `cel` | ExpressionEngine | The same expression language Tetragon uses in its filters |
| `graphfile` | none | YAML into a DTO, then `decision.NewGraph`. It validates nothing itself |
| `policyschema` | PolicySchema | Tetragon's JSON Schema for the pinned version, embedded |
| `judge/jev`, `judge/liquid` | Judge | Each maps a domain question to its vendor's request. HTTP, retries and cost accounting come from `shared/httpjson` |
| `llm` | Explainer | Prompts are built from domain types only, with event text fenced as untrusted data. Answers must parse into `casework.Explanation`, or they are discarded. HTTP comes from `shared/httpjson` |
| `screen` | Screener | Flags text that addresses a model |

**The write-ahead log and its bound.** SQLite starts the -wal file again from its beginning only when a writer finds no reader using it. Viewers that read without a pause never leave such a moment, so on its own the file grows with everything ingest writes: 300 MB and more over a 300,000-event ingest under 8 readers. The `sqlite` adapter bounds it. After a commit leaves the file at 16 MB or more, a goroutine closes a gate in front of `Read`, waits for the reads in flight, runs `wal_checkpoint(TRUNCATE)` on the writer and opens the gate again; `journal_size_limit` caps the file at 8 MB whenever SQLite restarts it on its own. The trade-off: while the gate is closed, new reads wait for the checkpoint, and the writer waits for it between two batches. Both are short because the log is never large (measured in [quality.md](quality.md) section 4: the file stays near 22 MB, batches stay within the 200 ms budget, and ingest under readers gets faster, as readers search a short log). Both waits of a checkpoint are bounded (1 s for the reads in flight, 250 ms for the writer), so the nestings `port.UnitOfWork` allows (a Read inside a Read or a Do, a Do inside a Read) never wait on themselves: a nested call that holds what the checkpoint needs makes it give up, open the gate and try again later. A Do inside a Do is not allowed: it waits for the Do around it until its own context ends, then fails with the context's error, as the contract suite checks for the fake and SQLite alike. A Read also gives up at the gate when its context ends. A checkpoint that fails backs off, from 1 s doubling to a minute; a request made during the backoff, even one queued while the failed checkpoint ran, is dropped, and the next commit after it asks again. A checkpoint that gives up on one of its bounded waits is expected now and then and is logged at debug level; five give-ups in a row, or any other failure, log one warning, and the success that ends a run of failures that warned logs once.

`shared/tetragonmap`, `shared/httpjson` and `shared/apitypes` are helpers, not adapters: they implement no port, and they are the only packages adapters may import from one another. `shared/apitypes` holds the code generated from `api/openapi.yaml` (wire types and the server interface) and the single hand-written mapping from domain types to wire types.

## 2. Driving adapters

| Adapter | Notes |
|---|---|
| `httpapi` | Implements the server interface generated into `shared/apitypes` from `api/openapi.yaml`. Handlers call use cases and return the shared wire types. Domain errors become HTTP statuses in one function |
| `mcp` | The interface for AI agents: an MCP server, using the official Go SDK (`github.com/modelcontextprotocol/go-sdk`), on the streamable HTTP transport at `/mcp` of the same loopback listener. Off unless configured. Each tool calls one use case and returns the shared wire types, so agents and the web interface see the same shapes. Event text in results is wrapped as untrusted data. There is no tool that seals |
| `web` | Serves the console's build, committed at `internal/adapter/web/dist` and embedded with `go:embed`, through the `httpapi` listener: one Host check and one set of security headers cover the API and the console. GET and HEAD only. Hashed files under `assets/` are served as immutable; a missing file is 404, and any other path is a route of the console and gets `index.html`. Sent uncompressed on purpose: see [runtime.md](runtime.md) section 5 |

The MCP tools, in the order they arrive:

| Tool | Use case | When |
|---|---|---|
| `ledger_query`, `ledger_entry`, `process_tree` | `view` | With the ledger |
| `policies_list`, `policy_validate` | `policies` | With policies |
| `cases_list`, `case_read` | `cases` | With cases |
| `policy_draft`, `case_recommend` | `policies`, `cases` | Proposals: audited with the agent's name, sealed only by a person |

## 3. Web interface

`web/` is a Vite application in the same inward-only layering as the Go code. ESLint (`eslint-plugin-boundaries`) enforces the table below, as `internal/archtest` does for Go.

```
web/src/
  api/          ConsoleClient (client.ts), the only door to data: the HTTP client on the generated types
                (generated/, from api/openapi.yaml), the live stream, the query hooks, and the provisional
                interfaces of later plans (pending/). The only code that knows a URL
  domain/       pure functions: format a time, shorten an exec ID, printable() for event text. No React
  theme/        generated/ (from tokens.json, and the seal glyphs), never edited by hand; and four
                hand-written files: figure.css (the figure colours), fonts.css (the @font-face rules),
                base.css and app.css
  components/   the design language as components: Tag, Seal, Gauge, RouteStep, PolicyBlock, Panel,
                the state panels, the one menu on radix-ui. They never fetch data
  features/     one folder per screen. Composes components with queries
  fixtures/     a ConsoleClient on fixed data, for the identity check and `pnpm dev:fixtures`; never in
                the production build
  app/          router, providers, the shell (top bar and sidebar)
web/visual/     the identity check: a renderer of the mockups, and the gate that compares each screen
web/e2e/        Playwright on the built binary
```

| Folder | May import |
|---|---|
| `domain` | nothing |
| `theme` | nothing |
| `api` | `domain` |
| `components` | `domain`, `theme` |
| `features` | `api`, `components`, `domain` |
| `fixtures` | `api`, `domain`; imported only by `app/main.tsx`, in the fixtures build |
| `app` | everything |

**`ConsoleClient` is the door to data.** Every screen asks it, through the hooks in `api/hooks`. A later plan that adds an area's operations replaces that area's implementation in `api/`; no component changes. An area whose backend does not exist answers `NotAvailableError`, and the screen shows the unavailable state; the production build contains no fixture.

React Query holds server state; the UI keeps no copy of domain rules. It does not decide severity, verdicts or whether a seal is allowed; it shows what the API says, in the order it says it, and sends what the person chose.

**`web/visual/` is the identity check.** A test-only renderer turns each mockup in `docs/design/mockups/` into a page; Playwright compares it with the console on fixtures, in both themes: page size, every pixel against a threshold derived from the closest pair of token colours, the visible text, and the computed colours of seals and filled tags. A difference passes only when `web/visual/approved-differences.json` lists it with its reason.

The design language and the screens it must produce are in [../design/README.md](../design/README.md).
