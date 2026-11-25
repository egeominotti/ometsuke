# Ledger core: Tasks 1–4

Constraints, review focus and file map are in [README.md](README.md).

### Task 1: Module skeleton and architecture tests

**Files:**
- Create: `go.mod`, `internal/archtest/deps_test.go`, `internal/archtest/length_test.go`

**Interfaces:**
- Produces: `go test ./internal/archtest/` as the gate every later task passes.

- [ ] **Step 1: Create the module.** `go mod init github.com/egeominotti/ometsuke`, then set the `go` line to `go 1.27`.
- [ ] **Step 2: Write `TestDependencyRule` in `deps_test.go`.** It finds the repository root (the nearest parent holding `go.mod`), runs `go list -json ./...` there, and for every package checks `Imports`, `TestImports` and `XTestImports` against the rules in the README's Global Constraints. An import is standard library when its first path element has no dot. The failure message names the package and the offending import.
- [ ] **Step 3: Write `TestFileLength` in `length_test.go`.** It walks the repository root and fails, listing each path and its count, for any file over 300 lines. It skips: directories `.git`, `node_modules`, `dist`; extensions `.svg .ttf .woff2 .png .jpg`; files named `go.sum` and `package-lock.json`; any path with a `generated` segment; any file whose first 5 lines contain both `Code generated` and `DO NOT EDIT`.
- [ ] **Step 4: Prove both tests can fail.** Add `internal/adapter/probe/probe.go` (`package probe`) and `internal/domain/probe/probe.go` importing it; add a 301-line `docs/tmp.md`.
  Run: `go test ./internal/archtest/`
  Expected: FAIL naming `internal/domain/probe` and `docs/tmp.md`.
- [ ] **Step 5: Remove the three probe files.**
  Run: `go test ./internal/archtest/`
  Expected: PASS.
- [ ] **Step 6: Commit** `go.mod` and `internal/archtest/` — "Add module skeleton and architecture tests".

### Task 2: Domain: entries and severity

**Files:**
- Create: `internal/domain/errs/errs.go`, `internal/domain/ledger/{kind,entry,severity}.go`, `internal/domain/ledger/{entry,severity}_test.go`

**Interfaces:**
- Produces:
  - `errs.ErrNotFound`, `errs.ErrInvalid` (`errors.New("not found")`, `errors.New("invalid")`).
  - `type Kind string` with `KindExec="exec"`, `KindExit="exit"`, `KindKprobe="kprobe"`, `KindTracepoint="tracepoint"`, `KindUprobe="uprobe"`, `KindLSM="lsm"`, `KindUSDT="usdt"`, `KindLoader="loader"`; `func (Kind) Valid() bool`.
  - `type Gap string` with `GapTruncated="truncated"`, `GapParentMissing="parent-missing"`, `GapFromProcfs="from-procfs"`, `GapProcessUnknown="process-unknown"`, `GapReadError="read-error"`.
  - `type Action string` with `ActionNone=""`, `ActionPost="post"`, `ActionSigkill="sigkill"`, `ActionSignal="signal"`, `ActionOverride="override"`, `ActionNoPost="nopost"`.
  - `type Severity int`: `SeverityLow=1`, `SeverityMedium`, `SeverityHigh`, `SeverityCritical`; `func (Severity) String() string` (`low`…`critical`); `func ParseSeverity(string) (Severity, error)`; `func Classify(tags []string, a Action) Severity`.
  - `type ExecID string`, `type ContainerID string`, `type EntryID string`.
  - `type ProcessRef struct{ ExecID, Parent ExecID; PID, UID uint32; Binary, Args string; Container ContainerID; InInitTree bool; Started time.Time }`.
  - `type EntryFields struct{ At time.Time; Node string; Kind Kind; Process ProcessRef; Hook string; Args []string; Policy string; Tags []string; Action Action; Gaps []Gap; ExitSignal string }`.
  - `type Entry struct{ ID EntryID; Severity Severity; EntryFields }`; `func NewEntry(f EntryFields) (Entry, error)`.

- [ ] **Step 1: Write the failing tests.**
  - `TestClassify` (table): `["severity:critical","network"]`+`sigkill` → Critical; `[]`+`sigkill` → High; `[]`+`override` → High; `[]`+`signal` → High; `[]`+`post` → Low; `["severity:medium"]`+none → Medium; `["severity:low","severity:high"]`+none → High; `["severity:bogus"]`+none → Low.
  - `TestSeverityNames`: each severity round-trips through `String` and `ParseSeverity`; `ParseSeverity("urgent")` matches `errs.ErrInvalid` with `errors.Is`.
  - `TestNewEntryDerivesIDAndSeverity`: a valid exec entry gets a 16-character lowercase hex ID and `Severity == Classify(Tags, Action)`.
  - `TestNewEntryIDIsStable`: equal fields give equal IDs; `At` one nanosecond later, or another `Hook`, gives a different ID.
  - `TestNewEntryRejects` (table): zero `At`; empty `Node`; `Kind("fork")`; empty `Process.ExecID` — each matches `errs.ErrInvalid`.
- [ ] **Step 2: Run them.** `go test ./internal/domain/...` → FAIL (undefined names).
- [ ] **Step 3: Implement.** `Classify`: the highest `severity:<name>` tag wins; with none, `sigkill`, `signal` and `override` give High, anything else Low. `NewEntry` validates, then sets `ID` to the first 8 bytes, hex-encoded, of SHA-256 over `Node`, `At.UnixNano()`, `ExecID`, `Kind` and `Hook` joined by `0x00`, and `Severity` to `Classify`. Errors wrap `errs.ErrInvalid` with the field name.
- [ ] **Step 4: Run them.** `go test ./internal/domain/... ./internal/archtest/` → PASS.
- [ ] **Step 5: Commit** — "Add ledger entries and severity to the domain".

### Task 3: Domain: processes, lineage, tree, queries

**Files:**
- Create: `internal/domain/ledger/{process,lineage,query,detail}.go`, `internal/domain/ledger/{process,lineage,query}_test.go`

**Interfaces:**
- Consumes: Task 2 types.
- Produces:
  - `type Process struct{ ProcessRef; Exited time.Time; ExitSignal string }`; `func ProcessUpdates(es []Entry) []Process`; `func (p Process) Merge(newer Process) Process`.
  - `func Lineage(start Process, get func(ExecID) (Process, bool), limit int) []Process`; `const LineageLimit = 32`.
  - `type TreeNode struct{ Process Process; Children []TreeNode }`; `func Forest(ps []Process) []TreeNode`.
  - `type Container struct{ ID ContainerID; Name, Image string }`.
  - `type Cursor struct{ At time.Time; ID EntryID }`; `func (e Entry) Cursor() Cursor`.
  - `type Query struct{ Kinds []Kind; MinSeverity Severity; Container ContainerID; Policy string; Before *Cursor; Limit int }`; `const DefaultLimit = 100`, `MaxLimit = 500`; `func (q Query) Normalized() (Query, error)`; `func (q Query) Matches(e Entry) bool`.
  - `type Page struct{ Entries []Entry; Next *Cursor }`.
  - `type Detail struct{ Entry Entry; Process Process; Container Container; Lineage []Process }`.

- [ ] **Step 1: Write the failing tests.**
  - `TestProcessUpdates`: entries [exec A, kprobe A, exit A at t with signal `SIGKILL`, exec B] → three processes: A, A with `Exited==t` and `ExitSignal=="SIGKILL"`, B. Kprobe entries give none.
  - `TestMergeFillsUnknownFields`: `{ExecID:"x"}` merged with `{ExecID:"x", Binary:"/bin/sh", PID:7}` → Binary `/bin/sh`, PID 7. `{Binary:"/a"}` merged with `{Binary:"/b"}` keeps `/a`.
  - `TestMergeExitBeforeExec`: `{ExecID:"x", Exited:t, ExitSignal:"SIGKILL"}` merged with `{ExecID:"x", Binary:"/bin/sh", Started:s}` has all four values.
  - `TestLineageStopsAtMissingParent`: c→b→a, a's parent `ghost` absent → `Lineage(c)` is `[b, a]`.
  - `TestLineageStopsAtCycleAndLimit`: a↔b → `Lineage(a)` is `[b]`; c→b→a with limit 1 → `[b]`.
  - `TestForest`: root r with children started at 2 and 1 → children in start order; a process whose parent is absent is a root; roots in start order, ties by exec ID.
  - `TestQueryNormalized`: Limit 0 → 100; 600 → 500; −1 → `errs.ErrInvalid`; `Kinds{"fork"}` → `errs.ErrInvalid`.
  - `TestQueryMatches` (table): each filter alone, and `Before` keeping only entries strictly older (earlier `At`, or same `At` and smaller `ID`).
- [ ] **Step 2: Run them.** `go test ./internal/domain/...` → FAIL.
- [ ] **Step 3: Implement.** `Merge` keeps every non-zero field of the receiver and fills zero ones from `newer`; `Exited` and `ExitSignal` are taken from `newer` when set. `Lineage` walks parents nearest first and stops at an empty parent, a missing one, `limit`, or an exec ID already seen.
- [ ] **Step 4: Run them.** `go test ./internal/domain/... ./internal/archtest/` → PASS.
- [ ] **Step 5: Commit** — "Add processes, lineage, process tree and queries to the domain".

### Task 4: Ports, fakes and the store contract

**Files:**
- Create: `internal/app/port/{events,store}.go`; `internal/app/port/porttest/{entries,store,store_contract,containers,publisher}.go`; `internal/app/port/porttest/{store,containers}_test.go`

**Interfaces:**
- Consumes: Tasks 2–3.
- Produces, in `port`:
  - `EventSource{ Events(ctx) iter.Seq2[ledger.Entry, error] }`; `ContainerDirectory{ Lookup(ctx, ledger.ContainerID) (ledger.Container, error) }` (unknown → `errs.ErrNotFound`); `Publisher{ Publish(ledger.Entry) }`.
  - `UnitOfWork{ Do(ctx, func(Repos) error) error }`; `Repos{ Entries() EntryRepository; Processes() ProcessRepository; Containers() ContainerRepository }`.
  - `EntryRepository{ Add(ctx, []ledger.Entry) error; Get(ctx, ledger.EntryID) (ledger.Entry, error); List(ctx, ledger.Query) (ledger.Page, error) }` — `Add` skips IDs already stored; `List` expects a normalized query and returns newest first by (`At`, `ID`).
  - `ProcessRepository{ Upsert(ctx, []ledger.Process) error; Get(ctx, ledger.ExecID) (ledger.Process, error); ByContainer(ctx, ledger.ContainerID) ([]ledger.Process, error) }` — `Upsert` merges with `ledger.Process.Merge`.
  - `ContainerRepository{ Put(ctx, ledger.Container) error; Get(ctx, ledger.ContainerID) (ledger.Container, error) }`.
- Produces, in `porttest`:
  - `type Spec struct{ Kind ledger.Kind; Exec, Parent ledger.ExecID; PID uint32; Binary, Args string; Container ledger.ContainerID; At time.Time; Hook, Policy string; Tags []string; Action ledger.Action; ExitSignal string }`; `func MakeEntry(t testing.TB, s Spec) ledger.Entry` (node `test-node`; `Started = At` for exec; fails the test on error).
  - `func NewStore() port.UnitOfWork` (in memory; a failed `Do` leaves nothing behind).
  - `func RunStoreContract(t *testing.T, open func(*testing.T) port.UnitOfWork)`.
  - `type Containers struct{ Known map[ledger.ContainerID]ledger.Container; Err error; Lookups int }` implementing `ContainerDirectory` (`Err`, when set, is returned for unknown IDs instead of `ErrNotFound`).
  - `func RunContainerDirectoryContract(t *testing.T, d port.ContainerDirectory, known ledger.Container, unknown ledger.ContainerID)`.
  - `type Recorder struct{ … }` implementing `Publisher`, safe for concurrent use; `func (*Recorder) Entries() []ledger.Entry`.

- [ ] **Step 1: Write the contracts and their runs on the fakes.** `RunStoreContract` has these subtests, each on a fresh store:
  - `AddIgnoresDuplicates`: the same entry added in two `Do` calls → `List` returns it once.
  - `ListNewestFirstAndPaginates`: five entries, two sharing an `At`; limit 2 → pages of 2, 2, 1 in (`At`, `ID`) descending order, following `Next`; the last page's `Next` is nil.
  - `ListFilters`: kinds, minimum severity, container and policy each select exactly the matching entries.
  - `GetMissingIsNotFound`: `Entries().Get`, `Processes().Get`, `Containers().Get` on unknown keys match `errs.ErrNotFound`.
  - `UpsertMergesExit` and `UpsertExitFirst`: exec then exit, and exit then exec, both end with `Binary` and `Exited` set.
  - `ByContainer`: only that container's processes.
  - `ContainersPutGet`: a second `Put` replaces name and image.
  - `RollbackOnError`: a `Do` whose function adds an entry then returns an error leaves `List` empty, and `Do` returns that error.
  `RunContainerDirectoryContract`: the known container comes back equal; the unknown ID matches `errs.ErrNotFound`.
  `store_test.go` and `containers_test.go` run both contracts on the fakes.
- [ ] **Step 2: Run them.** `go test ./internal/app/...` → FAIL (undefined fakes).
- [ ] **Step 3: Implement the ports and the fakes.** The fake store copies its maps at the start of `Do` and swaps them in only when the function returns nil.
- [ ] **Step 4: Run them.** `go test ./internal/... ` → PASS.
- [ ] **Step 5: Commit** — "Add ports, shared fakes and the store contract".
