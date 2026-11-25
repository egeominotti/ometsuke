# Ledger core: Tasks 9–12

Constraints, review focus and file map are in [README.md](README.md).

### Task 9: Ingest

**Files:**
- Create: `internal/app/port/porttest/sources.go`, `internal/app/ingest/ingest.go`, `internal/app/ingest/ingest_test.go`

**Interfaces:**
- Consumes: the ports and fakes of Task 4; `ledger.ProcessUpdates`.
- Produces in `porttest`:
  - `func Source(es ...ledger.Entry) port.EventSource`: yields the entries, then ends.
  - `func HoldingSource(es ...ledger.Entry) port.EventSource`: yields the entries, then waits until `ctx` ends.
  - `func FailingSource(err error, es ...ledger.Entry) port.EventSource`: yields the entries, then `err`.
- Produces in `ingest`:
  - `type Config struct{ BatchSize int; FlushEvery time.Duration }`. Zero values mean 500 and 100 ms.
  - `func New(src port.EventSource, dir port.ContainerDirectory, uow port.UnitOfWork, pub port.Publisher, cfg Config, log *slog.Logger) *Service`.
  - `(*Service) Run(ctx context.Context) error`.
- **Flushing:** a batch is flushed when it reaches `BatchSize`, every `FlushEvery`, and when the source ends.
- **Container lookups, before each flush:** every container ID in the batch that this service has not yet settled is looked up.
  - Found: store it.
  - `errs.ErrNotFound`: store `Container{ID}` only.
  - Any other error: log a warning, store nothing, and try again with a later batch.
- **One unit of work per batch:** `Entries().Add`, `Processes().Upsert(ledger.ProcessUpdates(batch))`, and `Containers().Put` for each settled container. After the commit, publish each entry in source order.
- **How `Run` ends:**
  - Source ends: flush, return nil.
  - Source yields an error: flush what is held, return the error wrapped.
  - `ctx` ends: flush what is held using a new context with a 2-second timeout, then return `ctx.Err()`.
  - A store error during a flush: return it.

- [ ] **Step 1: Write the failing tests.**
  - `TestIngestStoresAndPublishesInOrder`: three entries (exec A in container `c1`; exec B, child of A, in `c1`; exit A) with batch size 2 → `Run` returns nil; `List` returns 3; the recorder saw them in source order.
  - `TestIngestMergesProcesses`: process A has its binary and its exit.
  - `TestIngestLooksUpEachContainerOnce`: four entries in `c1` over two batches → `Lookups == 1`, and the container is stored with its name.
  - `TestIngestStoresUnknownContainer`: `c2` unknown → stored as `{ID: "c2"}`; `Lookups == 1` after two batches.
  - `TestIngestRetriesFailedLookup`: `Containers.Err` set → the entries are stored, the container is not, and `Lookups == 2` after two batches.
  - `TestIngestFlushesOnTimer`: `HoldingSource` with one entry, batch size 100, flush every 10 ms → the entry is listed within 1 second, while `Run` is still running.
  - `TestIngestReturnsSourceError`: `FailingSource(errBoom, e1)` → the returned error matches `errBoom`, and `e1` is stored.
  - `TestIngestFlushesOnCancel`: `HoldingSource` with one entry, batch size 100, flush every hour; cancel after 50 ms → `Run` returns `context.Canceled`, and the entry is stored.
- [ ] **Step 2: Run them.** `go test ./internal/app/ingest/` → FAIL.
- [ ] **Step 3: Implement.** Read the source in its own goroutine, feeding a channel of capacity `BatchSize`. The main loop selects on that channel, a ticker and `ctx`.
- [ ] **Step 4: Run them.** `go test -race ./internal/app/... ./internal/archtest/` → PASS.
- [ ] **Step 5: Commit** — "Add the ingest use case".

### Task 10: View and the driving interfaces

**Files:**
- Create: `internal/app/view/view.go`, `internal/app/view/view_test.go`, `internal/app/api.go`, `internal/app/apptest/{viewer,feed}.go`

**Interfaces:**
- Consumes: Tasks 3, 4 and 8.
- Produces in `view`:
  - `func New(uow port.UnitOfWork) *Service`.
  - `(*Service) Entries(ctx, q ledger.Query) (ledger.Page, error)`: normalizes the query first.
  - `(*Service) Entry(ctx, id ledger.EntryID) (ledger.Detail, error)`.
  - `(*Service) Tree(ctx, id ledger.ContainerID) ([]ledger.TreeNode, error)`: an empty ID is `errs.ErrInvalid`.
- Produces in `app`:
  - `type Viewer interface{ Entries(…); Entry(…); Tree(…) }`, with the `view.Service` signatures.
  - `type Feed interface{ Subscribe() live.Subscription }`.
- Produces in `apptest`:
  - `type Viewer struct{ Page ledger.Page; Detail ledger.Detail; Tree []ledger.TreeNode; Err error; LastQuery ledger.Query }`, implementing `app.Viewer`.
  - `type Subscription struct{…}`, implementing `live.Subscription`, with `NewSubscription()`, `Send(ledger.Entry)`, `Drop()` and `Closed() bool`.
  - `type Feed struct{ Sub *Subscription }`, implementing `app.Feed`.
- **`Entry` reads everything in one unit of work.**
  - The process comes from `Processes().Get`. If it is missing, it is built from the entry's own `ProcessRef`.
  - The container comes from `Containers().Get` when the entry has one. If it is missing, it is `Container{ID}`.
  - The lineage is `ledger.Lineage(process, get, ledger.LineageLimit)`. `get` reads the repository, treats not-found as absent, and makes `Entry` fail on any other error.

- [ ] **Step 1: Write the failing tests.** Seed the fake store from Task 4 with this chain:
  - `node` (pid 1, parent `ghost`);
  - `sh` (pid 52699);
  - `sh` (pid 52707);
  - `kworkerd` (pid 52714), with a kprobe entry, in container `c` named `checkout-api`.

  The tests:
  - `TestEntryDetailWithLineage`: the process binary is `/tmp/.x/kworkerd`; the container name is `checkout-api`; the lineage binaries are `["/bin/sh", "/bin/sh", "/usr/bin/node"]`.
  - `TestEntryDetailWithoutStoredProcess`: an entry whose process was never stored → the detail's exec ID is the entry's, and the lineage is empty.
  - `TestEntryNotFound`: matches `errs.ErrNotFound`.
  - `TestEntriesRejectsBadLimit`: `Limit: -1` matches `errs.ErrInvalid`.
  - `TestTree`: one root, `node`, with its children in start order.
  - `TestTreeRequiresContainer`: an empty ID matches `errs.ErrInvalid`.
  - Compile-time checks: `var _ app.Viewer = (*view.Service)(nil)` and `var _ app.Feed = (*live.Hub)(nil)`.
- [ ] **Step 2: Run them.** `go test ./internal/app/...` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run them.** `go test ./internal/app/... ./internal/archtest/` → PASS.
- [ ] **Step 5: Commit** — "Add the view use case and the driving interfaces".

### Task 11: Wire contract and HTTP API

**Files:**
- Create: `api/openapi.yaml`, `api/oapi-codegen.yaml`
- Create: `internal/adapter/shared/apitypes/{generate,mapping,cursor}.go`, `internal/adapter/shared/apitypes/mapping_test.go`; generated `api.gen.go`
- Create: `internal/adapter/httpapi/{server,errors,stream}.go`, `internal/adapter/httpapi/{server,stream}_test.go`

**Interfaces:**
- Consumes: `app.Viewer`, `app.Feed`, `apptest`.
- **Contract:** OpenAPI 3.0.3, `info.version: 0.0.1`. Every property name is snake_case. Every array is required, and is sent as `[]`, never null.

| Operation | Request | Responses |
|---|---|---|
| `listEntries`: `GET /api/v1/entries` | `kind` (array, form, explode), `min_severity`, `container`, `policy`, `before` (opaque cursor), `limit` (1–500) | 200 `EntryPage`; 400 `Problem` |
| `getEntry`: `GET /api/v1/entries/{id}` | — | 200 `EntryDetail`; 404 `Problem` |
| `getContainerTree`: `GET /api/v1/containers/{id}/tree` | — | 200 `ProcessTree`; 400 `Problem` |

  Schemas:
  - `Kind`, `Severity` and `Gap` are enums of the domain values.
  - `Process`: `exec_id`, `parent_exec_id`, `pid`, `uid`, `binary`, `args`, `container_id`, `in_init_tree`, `started`, `exited` (nullable), `exit_signal`.
  - `Entry`: `id`, `at`, `node`, `kind`, `severity`, `process`, `hook`, `args`, `policy`, `tags`, `action`, `gaps`, `exit_signal`.
  - `Container`: `id`, `name`, `image`.
  - `EntryDetail`: `entry`, `process`, `container`, `lineage`.
  - `EntryPage`: `entries`, `next` (nullable).
  - `TreeNode`: `process`, `children` (recursive).
  - `ProcessTree`: `roots`.
  - `Problem`: `title`, `status`, `detail`; content type `application/problem+json`.

  The info description documents `GET /api/v1/stream`: server-sent events, `event: entry` with an `Entry` as `data`, and `event: reset` when the client fell behind. The stream is kept out of `paths`, so the generator does not handle it.
- **Generator:** `oapi-codegen.yaml` sets `package: apitypes`, `output: api.gen.go`, and generates `models`, `std-http-server` and `strict-server`. `generate.go` holds `//go:generate go tool oapi-codegen -config ../../../../api/oapi-codegen.yaml ../../../../api/openapi.yaml`.
- Produces in `apitypes`:
  - `FromEntry(ledger.Entry) Entry`, `FromProcess(ledger.Process) Process`, `FromDetail(ledger.Detail) EntryDetail`, `FromPage(ledger.Page) EntryPage`, `FromTree([]ledger.TreeNode) ProcessTree`.
  - `ToQuery(ListEntriesParams) (ledger.Query, error)`.
  - `EncodeCursor(ledger.Cursor) string`: base64url without padding of `<unixnano>:<id>`. `DecodeCursor(string) (ledger.Cursor, error)`: rejects malformed input with `errs.ErrInvalid`.
- Produces in `httpapi`: `func New(v app.Viewer, f app.Feed, log *slog.Logger) http.Handler`. It serves the generated strict handler and `GET /api/v1/stream` on one `http.ServeMux`.
- **Errors:** `problemFor(err) (int, apitypes.Problem)` is the only place errors become statuses. Handlers and the strict server's error handler both use it.

| Error | Status | Title | Detail |
|---|---|---|---|
| `errs.ErrInvalid` | 400 | `Invalid request` | the error text |
| `errs.ErrNotFound` | 404 | `Not found` | the error text |
| anything else | 500 | `Unavailable` | none; the error is logged, never sent |

- **Stream:**
  - Headers `text/event-stream` and `Cache-Control: no-store`.
  - Each entry is written as `event: entry` and one `data:` line of `json.Marshal(FromEntry(e))`, then flushed.
  - `: ping` is written every 15 seconds.
  - When the subscription's channel closes and `Dropped()` is true, the handler writes `event: reset` with `data: {}` and returns.
  - When the client disconnects, the handler calls `Close()`.

- [ ] **Step 1: Write the contract and generate.** `go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest`, then `go generate ./...` and `go build ./...`. If generation fails, stop and report.
- [ ] **Step 2: Write the failing tests.**
  - `mapping_test.go`:
    - `TestCursorRoundTrip`.
    - `TestDecodeCursorRejectsGarbage`: `!!!` matches `errs.ErrInvalid`.
    - `TestFromEntryUsesEmptyArrays`: nil `Args`, `Tags` and `Gaps` marshal as `[]`.
    - `TestFromProcessNullExit`: a zero `Exited` marshals as `null`.
  - `server_test.go` (through `httptest`, with `apptest.Viewer`):
    - `TestListEntries`: `?limit=2&kind=exec&kind=kprobe&min_severity=high` → 200 with two entries; `next` decodes to the page's cursor; the viewer got kinds `[exec, kprobe]`, minimum severity High and limit 2.
    - `TestListEntriesBeforeCursor`: the viewer receives the decoded cursor.
    - `TestBadCursorIs400`: content type `application/problem+json`, title `Invalid request`.
    - `TestInvalidQueryIs400`.
    - `TestEntryNotFoundIs404`.
    - `TestUnexpectedErrorIs500WithoutDetail`: `errors.New("disk on fire")` → 500, and the body does not contain `disk on fire`.
    - `TestContainerTree`.
  - `stream_test.go` (with `apptest.Feed`):
    - `TestStreamKeepsArgumentsExact`: `Args` of `"a\nb"`, `"\"q\""` and `"</script>"` arrive in exactly one `data:` line and decode to the same strings.
    - `TestStreamSendsResetWhenDropped`: `Drop()` → the body contains `event: reset`, and the response ends.
    - `TestStreamClosesSubscriptionOnDisconnect`: cancelling the request makes `Closed()` true within 1 second.
- [ ] **Step 3: Run them.** `go test ./internal/adapter/...` → FAIL.
- [ ] **Step 4: Implement.**
- [ ] **Step 5: Run them.** `go test -race ./internal/... ` → PASS.
- [ ] **Step 6: Commit** the contract, the generated file and the adapters — "Add the wire contract and the HTTP API".

### Task 12: Composition root, binary, end-to-end test

**Files:**
- Create: `internal/bootstrap/{config,serve}.go`, `internal/bootstrap/{config,serve}_test.go`, `cmd/ometsuke/main.go`, `e2e/binary_test.go`
- Modify: `AGENTS.md`, the "Commands" section

**Interfaces:**
- Consumes: every task above.
- Produces:
  - `type Config struct{ Listen, DataDir, Replay string; ReplaySpeed float64 }`.
  - `func ParseConfig(args []string, getenv func(string) string) (Config, error)`.
  - `func ValidateListen(addr string) error`.
  - `func Serve(ctx context.Context, cfg Config, ln net.Listener, log *slog.Logger) error`.
  - `func Run(ctx context.Context, cfg Config, log *slog.Logger) error`.
- **Configuration:**

| Flag | Environment variable | Default |
|---|---|---|
| `-listen` | `OMETSUKE_LISTEN` | `127.0.0.1:7070` |
| `-data` | `OMETSUKE_DATA` | `./ometsuke-data` |
| `-replay` | `OMETSUKE_REPLAY` | none, required |
| `-replay-speed` | `OMETSUKE_REPLAY_SPEED` | `0` |

  A flag wins over the environment, and the environment over the default. A missing replay is an error: `-replay is required until the Tetragon source lands`.
- **`Serve`:**
  - Wiring:
    1. Create `DataDir` with mode 0700.
    2. Open `DataDir/ometsuke.db`.
    3. Open the replay, which serves as both source and container directory.
    4. `live.NewHub(256)`.
    5. `ingest.New(…, ingest.Config{}, log)`.
    6. `view.New(store)`.
    7. `httpapi.New(view, hub, log)`.
    8. An `http.Server` with `ReadHeaderTimeout` of 5 s.
  - How it ends:
    - Ingest returning nil logs `replay finished`, and the server keeps serving.
    - An ingest error shuts the server down and is returned.
    - `ctx` ending shuts down gracefully within 5 s and returns nil.
  - The store is closed last.
- **`main`:**
  - `signal.NotifyContext` on interrupt and SIGTERM.
  - `slog` text logs to stderr.
  - A configuration error exits 2; a run error exits 1.
  - `-version` prints `ometsuke <version>` and exits 0 before any other flag is checked. `version` is a package variable in `main`, `dev` by default, set at release time with `-ldflags "-X main.version=<tag>"`. `e2e` adds `TestBinaryPrintsVersion`: the binary built by `TestMain` prints `ometsuke dev`.

- [ ] **Step 1: Write the failing tests.**
  - `TestValidateListen` (table): accepted `127.0.0.1:7070`, `[::1]:7070`, `localhost:7070`; refused `0.0.0.0:7070`, `:7070`, `192.168.1.5:7070`, `nonsense`.
  - `TestParseConfigPrecedence`: a flag beats the environment, the environment beats the default, and a missing replay is an error.
  - `TestServeEndToEnd`:
    - Setup: `Serve` on `127.0.0.1:0`, with the fixture and a temporary data directory. Poll `GET /api/v1/entries?limit=20` for up to 3 seconds, until it returns 11 entries.
    - Entries: entry 0 is an exit; entry 1 is the kprobe, with severity `critical`.
    - Detail of entry 1: lineage binaries `["/bin/sh", "/bin/sh", "/usr/bin/node"]`; container name `checkout-api`.
    - Tree of `9c41d07be2a1f3c5d8e0b7a6c4f2e1d`:
      - one root, `/usr/bin/node`;
      - its children: `["/usr/bin/tar", "/bin/sh"]`;
      - that `/bin/sh` child's children: `["/bin/sh", "/usr/bin/curl"]`.
    - Shutdown: cancelling returns nil within 5 seconds.
  - `TestServeTwiceKeepsOneCopy`: a second `Serve` on the same data directory still lists 11 entries.
- [ ] **Step 2: Write the failing end-to-end tests of the built binary** in `e2e/binary_test.go` (package `e2e`, standard library only; skipped under `go test -short`). `TestMain` builds `./cmd/ometsuke` once into a temporary directory. Each test starts the binary as a separate process on a free loopback port, with its own temporary data directory, polls `GET /api/v1/entries` until the server answers (at most 5 seconds), and stops the process with SIGINT in cleanup.
  - `TestBinaryServesRecording`: with `-replay` on the fixture → within 5 seconds the API lists 11 entries; the kprobe entry's detail has container `checkout-api` and lineage binaries `["/bin/sh", "/bin/sh", "/usr/bin/node"]`; the tree of `9c41d07be2a1f3c5d8e0b7a6c4f2e1d` has the single root `/usr/bin/node`.
  - `TestBinaryStreamsLive`: with `-replay-speed 50` (about five seconds for the whole recording), open `GET /api/v1/stream` as soon as the server answers → at least one `event: entry` arrives within 10 seconds, and its `data:` line decodes to an entry.
  - `TestBinaryShutsDownCleanly`: SIGINT → the process exits with status 0 within 5 seconds.
  - `TestBinaryRefusesNonLoopback`: `-listen 0.0.0.0:0` → exit status 2, and stderr names loopback.
  - `TestBinaryRestartKeepsOneCopy`: run on a data directory, stop it, run again on the same directory → still 11 entries.
- [ ] **Step 3: Run them.** `go test ./internal/bootstrap/ ./e2e/` → FAIL.
- [ ] **Step 4: Implement** `config.go`, `serve.go` and `main.go`.
- [ ] **Step 5: Run the whole suite.** `go vet ./... && go test -race ./...` → PASS, including `e2e`.
- [ ] **Step 6: Try the binary by hand.**
  - `go run ./cmd/ometsuke -replay testdata/recordings/checkout-attack.jsonl`, then `curl -s '127.0.0.1:7070/api/v1/entries?limit=3'` → three entries, newest first.
  - `go run ./cmd/ometsuke -replay x -listen 0.0.0.0:7070` exits 2, naming loopback.
- [ ] **Step 7: Record the commands in `AGENTS.md`** under "Commands": `go test -race ./...` (everything, end-to-end included), `go test -short ./...` (without the end-to-end tests), `go generate ./...`, and the run command above.
- [ ] **Step 8: Commit** — "Add the composition root, the ometsuke binary and end-to-end tests".
