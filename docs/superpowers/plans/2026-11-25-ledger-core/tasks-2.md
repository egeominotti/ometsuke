# Ledger core: Tasks 5–8

Constraints, review focus and file map are in [README.md](README.md).

### Task 5: Recorded events and the Tetragon mapper

**Files:**
- Create: `testdata/recordings/checkout-attack.jsonl` and `testdata/recordings/checkout-attack.jsonl.containers.json`, both verbatim from [fixture.md](fixture.md)
- Create: `internal/adapter/shared/tetragonmap/{entry,args,gaps}.go`, `internal/adapter/shared/tetragonmap/entry_test.go`

**Interfaces:**
- Consumes: `ledger.NewEntry`, `ledger.EntryFields` and the constants of Task 2.
- Produces: `var ErrNotProcessEvent = errors.New("not a process event")`; `func Entry(ev *tetragon.GetEventsResponse) (ledger.Entry, error)`.

| Tetragon event | Kind | Hook |
|---|---|---|
| `process_exec` | exec | empty |
| `process_exit` | exit | empty; `ExitSignal` from `signal` |
| `process_kprobe` | kprobe | `function_name` |
| `process_tracepoint` | tracepoint | `subsys` + `/` + `event` |
| `process_uprobe` | uprobe | `path` + `:` + `symbol` |
| `process_lsm` | lsm | `function_name` |
| `process_usdt` | usdt | `provider` + `:` + `name` |
| `process_loader` | loader | `path` |
| anything else | — | `ErrNotProcessEvent` |

- **Process fields:** `exec_id`, `parent_exec_id`, `pid`, `uid`, `binary`, `arguments`, `docker` (→ `Container`), `in_init_tree`, `start_time` (→ `Started`). `Node` from `node_name`, `At` from `time`.
- **Policy fields:** `policy_name`, `tags` and `action` come from the policy-driven kinds. The action is its enum name lower-cased without `KPROBE_ACTION_`; `KPROBE_ACTION_UNKNOWN` becomes `ActionNone`.
- **Gaps** come from the space-separated `flags`:

| Flag | Gap |
|---|---|
| `truncArgs`, `truncFilename` | truncated |
| `miss` | parent-missing |
| `procFS` | from-procfs |
| `unknown` | process-unknown |
| `errorFilename`, `errorArgs`, `errorCWD` | read-error |

  Each gap appears once, in the order of the `Gap` constants.
- **Arguments** become strings:

| Argument | Text |
|---|---|
| `string_arg` | the string |
| numeric arguments (`int_arg`, `uint_arg`, `long_arg`, `ulong_arg`, `size_arg`) | decimal |
| `file_arg`, `path_arg` | the path |
| `sock_arg` | `<protocol> <saddr>:<sport> -> <daddr>:<dport>`, protocol lower-cased without `IPPROTO_` |
| anything else | the argument as compact protobuf JSON |

  Check the exact oneof names against the generated `KprobeArgument` type.

- [ ] **Step 1: Add the dependency.** `go get github.com/cilium/tetragon/api@v1.8.0`. Create the two fixture files.
- [ ] **Step 2: Write the failing tests.** They read the fixture's lines with `protojson.UnmarshalOptions{DiscardUnknown: true}` and map them.
  - `TestKprobeEntry` (line 10): kprobe; hook `tcp_connect`; policy `tmp-binary-connect`; tags `severity:critical`, `network`; action `sigkill`; severity Critical; args `["tcp 172.17.0.4:41922 -> 203.0.113.7:4444"]`; PID 52714; binary `/tmp/.x/kworkerd`; container `9c41d07be2a1f3c5d8e0b7a6c4f2e1d`; node `lab-vm-01`; at `2026-11-25T14:02:11.482Z`.
  - `TestExecEntries`:
    - Line 1: container empty, UID 0, binary `/usr/sbin/usermod`, args `-L deploy`, severity Low, no gaps.
    - Line 2: gaps `[from-procfs]`, in init tree.
    - Line 3: `[truncated]`.
    - Line 5: `[parent-missing]`.
    - Line 9: exec ID equals that line's `exec_id`, and its parent equals line 5's `exec_id`.
  - `TestExitEntry` (line 11): exit, `ExitSignal == "SIGKILL"`.
  - `TestNotProcessEvent`: `{"process_throttle":{"type":"THROTTLE_START","cgroup":"/sys/fs/cgroup/x"},"node_name":"lab-vm-01","time":"2026-11-25T14:03:00Z"}` matches `ErrNotProcessEvent`.
  - `TestGaps` (table): `execve clone` → none; `procFS miss truncArgs` → `[truncated parent-missing from-procfs]`; `errorArgs errorCWD` → `[read-error]`; `unknown` → `[process-unknown]`.
- [ ] **Step 3: Run them.** `go test ./internal/adapter/...` → FAIL.
- [ ] **Step 4: Implement** the mapper as in the tables above.
- [ ] **Step 5: Run them.** `go test ./internal/adapter/... ./internal/archtest/` → PASS.
- [ ] **Step 6: Commit** — "Add recorded events and the Tetragon mapper".

### Task 6: Replay source

**Files:**
- Create: `internal/adapter/replay/replay.go`, `internal/adapter/replay/replay_test.go`

**Interfaces:**
- Consumes: `tetragonmap.Entry`, `tetragonmap.ErrNotProcessEvent`; `porttest.RunContainerDirectoryContract`.
- Produces:
  - `type Options struct{ Speed float64; Logger *slog.Logger }`.
  - `func Open(path string, o Options) (*Replay, error)`.
  - `(*Replay) Events(ctx context.Context) iter.Seq2[ledger.Entry, error]`, implementing `port.EventSource`.
  - `(*Replay) Lookup(ctx context.Context, id ledger.ContainerID) (ledger.Container, error)`, implementing `port.ContainerDirectory`.
  - `(*Replay) Skipped() int`.
- Behaviour:
  - `Open` fails if the file is missing. It loads `<path>.containers.json` when present: an object from container ID to `{"name", "image"}`. If that file is malformed, `Open` fails.
  - Each `Events` call reads the file from the start, one event per line. Blank lines are ignored; lines may be up to 1 MiB.
  - A line that does not parse, or is not a process event, is skipped, counted in `Skipped`, and logged at warn.
  - `Speed` 0 yields as fast as possible. A positive `Speed` waits `(At[i] − At[i−1]) / Speed` before each entry after the first, and stops waiting when `ctx` ends.
  - An I/O error is yielded once, then the sequence ends.

- [ ] **Step 1: Write the failing tests.**
  - `TestReplayYieldsRecording`: 11 entries; the first has PID 51377; the last is an exit; `Skipped() == 0`.
  - `TestReplaySkipsBadLines`: a temporary file holding fixture line 1, `{not json`, the throttle line from Task 5, and fixture line 2 → 2 entries, `Skipped() == 2`.
  - `TestReplayIgnoresUnknownFields`: fixture line 1 with `"future_field":1` added inside `process` → 1 entry.
  - `TestReplayStopsOnCancel`: `Speed: 1`; cancel after the first entry; the loop ends within 1 second, having yielded nothing more.
  - `TestReplayContainers`: `RunContainerDirectoryContract` with `{ID: "9c41d07be2a1f3c5d8e0b7a6c4f2e1d", Name: "checkout-api", Image: "registry.example/checkout-api:2.4.1"}` known and `deadbeef` unknown.
- [ ] **Step 2: Run them.** `go test ./internal/adapter/replay/` → FAIL.
- [ ] **Step 3: Implement** with `protojson.UnmarshalOptions{DiscardUnknown: true}`.
- [ ] **Step 4: Run them.** `go test ./internal/adapter/... ./internal/archtest/` → PASS.
- [ ] **Step 5: Commit** — "Add the replay event source".

### Task 7: SQLite store

**Files:**
- Create: `internal/adapter/sqlite/{store,entries,processes,containers}.go`, `internal/adapter/sqlite/migrations/0001_ledger.sql`, `internal/adapter/sqlite/store_test.go`

**Interfaces:**
- Consumes: the `port` repositories and `porttest.RunStoreContract` from Task 4; `ledger.Process.Merge`.
- Produces: `func Open(path string) (*Store, error)`; `(*Store) Do(ctx, func(port.Repos) error) error`, implementing `port.UnitOfWork`; `(*Store) Close() error`.
- **Driver and connection:** `modernc.org/sqlite`, driver name `sqlite`. The DSN is `file:<path>?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)`.
- **Migrations:** embedded with `embed.FS` from `migrations/*.sql`. Each is applied in name order, in its own transaction, and recorded in `schema_migrations(version INTEGER PRIMARY KEY)`, which `Open` creates first.
- **Tables:**
  - `entries`: one column per `Entry` field. `Args`, `Tags` and `Gaps` are stored as JSON arrays. Indexes on `(at DESC, id DESC)`, `(container_id, at DESC)` and `(policy, at DESC)`.
  - `processes`: one column per `Process` field, keyed by `exec_id`, indexed by `container_id`.
  - `containers`: `id`, `name`, `image`.
  - Times are stored as UTC Unix nanoseconds. A zero `time.Time` is stored as 0 and read back as a zero `time.Time`, not as 1970.
- **Queries:**
  - `Add` uses `INSERT OR IGNORE`.
  - `Upsert` reads the existing row, applies `Merge`, and writes the result back.
  - `List` turns the query into a `WHERE` clause, orders by `at DESC, id DESC`, and reads `limit + 1` rows to decide `Next`.

- [ ] **Step 1: Add the driver and check it builds.** `go get modernc.org/sqlite`, then `go build ./...`. If either fails, stop and report.
- [ ] **Step 2: Write the failing tests.** `TestStoreContract` runs `porttest.RunStoreContract` with each store opened on a new file in `t.TempDir()` and closed in cleanup. `TestReopenKeepsData`: add one entry, close, reopen the same file → the entry is there, and `schema_migrations` holds exactly one row.
- [ ] **Step 3: Run them.** `go test ./internal/adapter/sqlite/` → FAIL.
- [ ] **Step 4: Implement.** Keep each file under 300 lines.
- [ ] **Step 5: Run them.** `go test ./internal/... ` → PASS.
- [ ] **Step 6: Commit** — "Add the SQLite store".

### Task 8: Live hub

**Files:**
- Create: `internal/app/live/hub.go`, `internal/app/live/hub_test.go`

**Interfaces:**
- Consumes: `port.Publisher`.
- Produces:
  - `type Subscription interface{ C() <-chan ledger.Entry; Dropped() bool; Close() }`. It is an interface so that the adapters' tests can use the fake in `apptest` (Task 10).
  - `func NewHub(buffer int) *Hub`; `(*Hub) Publish(ledger.Entry)`, which never blocks and implements `port.Publisher`; `(*Hub) Subscribe() Subscription`, returning an unexported implementation.
- **Behaviour:**
  - A subscription whose buffer is full when an entry arrives is removed, marked dropped, and its channel is closed after what it already holds.
  - `Close` removes the subscription and closes its channel without marking it dropped. It is safe to call twice.

- [ ] **Step 1: Write the failing tests.**
  - `TestSubscribersReceiveInOrder`: two subscribers each receive three published entries in order.
  - `TestOverflowDropsOnlySlowSubscriber`: buffer 2. Subscriber A never reads; B reads in a goroutine. Publish three entries. A yields two entries, then its channel is closed, and `Dropped()` is true. B received all three and is not dropped. The test fails if `Publish` takes longer than 1 second.
  - `TestCloseStopsDelivery`: `Close`, then `Publish` → no panic; the channel is closed; `Dropped()` is false.
- [ ] **Step 2: Run them.** `go test ./internal/app/live/` → FAIL.
- [ ] **Step 3: Implement** with a mutex-guarded set of subscriptions and a non-blocking `select` send.
- [ ] **Step 4: Run them with the race detector.** `go test -race ./internal/app/live/ ./internal/archtest/` → PASS.
- [ ] **Step 5: Commit** — "Add the live hub".
