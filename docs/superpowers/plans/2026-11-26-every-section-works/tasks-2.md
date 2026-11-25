# Every section works: Tasks 4–6

Constraints, decisions and the file map are in [README.md](README.md); the operations and words in [contract.md](contract.md); the verified facts in [external-apis.md](external-apis.md).

### Task 4: The agent supervisor, connect and first run

**Files:**
- Create: `internal/app/agent/supervisor.go`, `state.go`, `supervisor_test.go`, `connect_test.go`; `internal/adapter/sqlite/migrations/0005_settings.sql`, `internal/adapter/sqlite/settings.go`; `internal/app/port/porttest/store_contract_settings.go`; `internal/adapter/httpapi/agent.go`, `agent_test.go`; `internal/bootstrap/wire_source.go`, `wire_source_test.go`; `web/src/api/http/agent.ts`, `agent.test.ts`; `e2e/agent_test.go`
- Modify: `internal/domain/health/agent.go` (`Connection`), `internal/app/port/store.go` (`Settings()`), `porttest/store.go`, `internal/app/api.go`, `internal/app/apptest/` (a fake `AgentControl`), `api/openapi.yaml` (`getAgent`, `connectAgent`), `internal/adapter/shared/apitypes/` (generated, `mapping_agent.go`), `internal/adapter/httpapi/server.go`, `internal/bootstrap/serve.go`, `web/src/api/http/client.ts`, `web/src/features/first-run/FirstRunPage.tsx` (one constant)

**Interfaces:**
- Consumes: `port.AgentDialer`, `port.Agent`, `ingest.New`, `errs.NotConfigured`, `errs.Unavailable`, `porttest.Dialer`.
- Produces:

```go
package health
type ConnState string  // "none", "connecting", "connected", "reconnecting", "replay"
type Connection struct{ State ConnState; Socket string; Since time.Time; Problem string; Filter string }

package port
// SettingsRepository keeps the few values Ometsuke itself sets. Get of a missing key is errs.ErrNotFound.
type SettingsRepository interface {
    Get(ctx context.Context, key string) (string, error)
    Put(ctx context.Context, key, value string) error
}

package agent
type Runner func(ctx context.Context, a port.Agent) error            // ingests a's events until they end
type Options struct {
    Socket    string          // from -tetragon; "" means the saved one
    Replaying bool            // -replay was given: Connect is refused
    Filter    string
    OnConnect func(ctx context.Context, a port.Agent)   // Task 10 hangs policies.Reconcile here
    Sleep     func(ctx context.Context, d time.Duration) error   // nil means a timer
}
func New(d port.AgentDialer, uow port.UnitOfWork, run Runner, clock func() time.Time, o Options, log *slog.Logger) *Supervisor
func (s *Supervisor) Run(ctx context.Context) error       // returns ctx's error; never a dial or stream error
func (s *Supervisor) Connect(ctx context.Context, socket string) error
func (s *Supervisor) State() health.Connection
func (s *Supervisor) Agent() (port.Agent, error)          // errs.NotConfigured with the words of contract section 2

package app
type AgentControl interface {
    State() health.Connection
    Connect(ctx context.Context, socket string) error
}

package httpapi
// Deps is everything the API serves. New takes it from this task on; later tasks add one field each
// (Health, Audit, Policies, Desk, Graphs, Settings, MCP). An operation whose field is nil answers
// errs.NotConfigured("Not built yet", "This section arrives with a later task of the plan.").
type Deps struct{ Viewer app.Viewer; Feed app.Feed; Agent app.AgentControl; Shutdown <-chan struct{}; Log *slog.Logger; Console http.Handler }
func New(d Deps) http.Handler
```

Rules:

- **Run.** With no socket (none given, none saved under the key `tetragon.socket`) the state is `none` and `Run` waits for `Connect`. With one: dial; on failure the state is `reconnecting` with the failure's detail as `Problem`, sleep, dial again; the sleeps are 1 s, 2 s, 4 s … capped at 30 s, and go back to 1 s once a connection has lasted 60 s. On success: `connected`, `Since` now, `OnConnect`, then `run(ctx, agent)`; when it returns with an error or without one, close the agent and go on to `reconnecting`. `Agent()` answers the live connection only while `connected`.
- **Connect.** `Replaying` → `ErrConflict` "This instance replays a recording." A socket set by `-tetragon` → `ErrConflict` "The socket is set by -tetragon; start Ometsuke without it to connect from here." Otherwise validate, dial once (the dialer's errors pass through, so the console shows what is wrong), save the socket in settings, and hand the open connection to `Run`, which closes the previous one. Two `Connect` calls at once: the second waits for the first.
- **The stream once per entry.** A reconnect re-reads nothing (Tetragon's stream has no replay), and what is stored is stored once because `EntryRepository.Add` is by ID. `Runner` in bootstrap is `ingest.New(agent, directory, store, publisher, …).Run`, one `ingest.Service` per connection.
- **Wiring** (`wire_source.go`): `-replay` → today's path, `State()` is `replay`; otherwise the supervisor is the function `supervise` runs in place of ingest. `finished` is logged only for a replay. The directory is the recording's sidecar when replaying and, until Task 5, an empty one that answers `errs.ErrNotFound`.
- **API** (contract section 4): `getAgent` maps `State()`; `connectAgent` calls `Connect`. The console's `agent.filter()` reads `getAgent` and raises `NotAvailableError('agent', …)` with the words of contract section 2 unless the state is `connected`; `agent.connect(socket)` posts. In `FirstRunPage.tsx` the constant `NOT_IN_THIS_RELEASE` becomes "Ometsuke cannot connect from here: it was started on a recording." and is shown for the 409; nothing else in the page changes. After a connection the page leaves by itself, as it does today, when the first entry arrives.

- [ ] **Step 1: Write the failing tests.**
  - `supervisor_test.go` (on `porttest.Dialer`, `porttest.NewAgent`, `porttest.NewStore`, a recording `Sleep`): `connects at start and ingests` (three entries stored, state `connected`); `a broken stream reconnects` (`Break()` → state `reconnecting` → the dialer is called again → entries sent on the second connection are stored, and one sent on both is stored once); `dial failures back off` (five failures → sleeps of 1, 2, 4, 8, 16 s; the twelfth is 30 s); `the backoff starts again after a minute connected`; `on connect runs before the stream` (`OnConnect` is called once per connection); `run ends with the context` (returns `context.Canceled`, the agent is closed, and the goroutine that ran the stream has ended: the test waits on its done channel).
  - `connect_test.go`: `connect saves the socket` (a second supervisor on the same store, with no `Socket`, dials it at start); `connect while replaying is a conflict`; `connect over -tetragon is a conflict`; `a socket that is not unix is invalid`; `permission denied says what to do` (the dialer fails with the `EACCES` sentence → `Connect` returns it unchanged and the state stays `none`); `connecting twice replaces the connection` (the first agent is closed).
  - `store_contract_settings.go`: put then get; a missing key is `errs.ErrNotFound`; put replaces; run by the fake and by SQLite.
  - `agent_test.go` (httpapi, fake `AgentControl`): `getAgent` in each state; `connectAgent` 204, 400, 409, 502 with the detail; a GET to `/api/v1/agent/connect` is 405.
  - `agent.test.ts`: `filter()` returns the expression when connected and rejects with `NotAvailableError` whose heading is "Not connected to Tetragon" otherwise; `connect` posts `{socket}` as JSON and rejects with the problem's title on 502.
  - `e2e/agent_test.go` (the binary, `tetragontest` in the test process): `TestFirstRunConnects`: started with neither flag, `GET /api/v1/agent` says `none` and the ledger is empty; `POST /api/v1/agent/connect` with the fake's address answers 204; within 5 s `GET /api/v1/entries?limit=100` holds 53 entries and the state is `connected`. `TestConnectionSurvivesARestart`: stop the binary, start it again with no flag: it is `connected` again. `TestStreamBreak`: `Break()` → the state passes through `reconnecting` and returns to `connected`, and `Send` of a new line arrives. `TestConnectRefusals`: a socket path that does not exist → 502 naming it; while `-replay` → 409.
- [ ] **Step 2: Run them.** `go test ./internal/app/agent/ ./internal/adapter/... ./e2e/` and `pnpm test` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Verify.** The Go and console commands → PASS.
- [ ] **Step 5: Commit** — "Connect to a live Tetragon agent, from the flag or the first run screen".

### Task 5: Container names from Docker

**Files:**
- Create: `internal/adapter/docker/docker.go`, `docker_test.go`, `lab_test.go`
- Modify: `internal/bootstrap/wire_source.go`, `wire_source_test.go`, `docs/architecture/adapters.md` (what was verified)

**Interfaces:**
- Consumes: `port.ContainerDirectory`, `porttest`'s container directory contract, `errs.ErrNotFound`.
- Produces: `func docker.New(socket string, log *slog.Logger) *Directory`, a `port.ContainerDirectory`.

Rules:

- `Lookup(ctx, id)` sends `GET http://docker/containers/{id}/json` over the Unix socket (an `http.Transport` whose `DialContext` dials the socket; 2 s per request). 200 → `ledger.Container{ID: id, Name: the answer's Name without its leading "/", Image: Config.Image}`; 404 → `errs.ErrNotFound`; anything else, a refused connection included → an error that is not `ErrNotFound`, logged once a minute at most.
- The ID stored is the one asked for (the 31 characters Tetragon reports), not Docker's 64.
- Answers are cached: a found container for the life of the process, at most 4,096 of them (the map is emptied when full); a miss for 30 s.
- The adapter only ever sends GET. Docker's socket can start containers; nothing here may.
- Wiring: live and `Docker` not `off` → this adapter when the socket's file exists, else the empty directory, with one log line saying container names are off and why.

- [ ] **Step 1: Write the failing tests.**
  - `docker_test.go` (an `httptest` server listening on a Unix socket): the directory contract passes; `/checkout-api` becomes `checkout-api`; a 404 is `ErrNotFound` and is not asked again within 30 s (the server counts requests); a found container is asked once; a 500 is an error and not `ErrNotFound`; a container name holding control characters is returned unchanged (the console prints it); `only GET is ever sent` (the server fails the test on any other method across every test of the file).
  - `lab_test.go` (`//go:build linux`, needs `OMETSUKE_LAB_DOCKER=unix:///var/run/docker.sock`): `TestLabPrefix` starts `debian:trixie-slim` as `ometsuke-lab-names` with `sleep 30`, takes the first 31 characters of its ID, and expects `Lookup` to return that name and image; it removes the container at the end.
- [ ] **Step 2: Run them** → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Verify.** The Go commands → PASS; on the VM `-run TestLabPrefix` → PASS. Correct the sentence in `docs/architecture/adapters.md` about the prefix to say it was run, with the date.
- [ ] **Step 5: Commit** — "Name live containers from Docker".

### Task 6: Health and the top bar

**Files:**
- Create: `internal/domain/health/loss.go`, `host.go`, `loss_test.go`; `internal/app/words/sentence.go`; `internal/app/port/health.go`, `porttest/health.go`, `porttest/health_contract.go`; `internal/adapter/metrics/metrics.go`, `metrics_test.go`, `testdata/metrics-v1.8.0.txt`; `internal/adapter/hostinfo/host_linux.go`, `host_other.go`, `host_test.go`; `internal/adapter/sqlite/migrations/0006_loss.sql`, `internal/adapter/sqlite/loss.go`; `porttest/store_contract_loss.go`; `internal/app/health/read.go`, `sampler.go`, `words.go`, `probes.go`, `read_test.go`, `sampler_test.go`, `words_test.go`; `internal/adapter/httpapi/health.go`, `health_test.go`; `internal/adapter/shared/apitypes/mapping_sentence.go`, `mapping_health.go` (+ tests); `web/src/api/http/sentence.ts`, `health.ts`, tests; `e2e/health_test.go`
- Modify: `internal/app/port/store.go` (`Loss()`), `internal/app/api.go`, `api/openapi.yaml` (`SentencePart`, `Reading`, `Tone`, `getStatus`, `getHealth`, `getHealthOverview`), `internal/bootstrap/serve.go`, `web/src/api/http/status.ts`, `client.ts`, `docs/research/tetragon-operations.md`

**Interfaces:**
- Consumes: `agent.Supervisor` (`State`, `Agent`), `health.AgentInfo`, `health.Stream`, `app.Viewer.Density`.
- Produces:

```go
package health
type Stage string  // "ring-buffer", "agent-queue", "process-data", "stream", "ledger"
type Reading struct{ Stage Stage; Passed, Lost uint64 }
type Cache struct{ Size, Capacity, Evictions uint64 }
type Loss struct{ Readings []Reading; Cache Cache }        // what Tetragon's metrics say now
type Host struct{ Release, Arch string; BTF bool; Known bool }
// LossEvent is one increase of a stage's lost counter, as the sampler saw it.
type LossEvent struct{ At time.Time; Stage Stage; Lost uint64 }
// Delta returns what was lost between two readings of one stage; a counter that went down (the agent restarted) counts from zero.
func Delta(before, after uint64) uint64

package port
type LossMeter interface{ Loss(ctx context.Context) (health.Loss, error) }
type HostProbe interface{ Host(ctx context.Context) health.Host }
type LossRepository interface {
    Add(ctx context.Context, e health.LossEvent) error
    Since(ctx context.Context, from time.Time) ([]health.LossEvent, error)   // oldest first
}

package app
type Health interface {
    Report(ctx context.Context) (health.Report, error)     // errs.NotConfigured without a connected agent
    Status(ctx context.Context) health.Instruments
    Overview(ctx context.Context) health.Clause
}
```

`health.Report`, `health.Instruments` and `health.Clause` live in `internal/app/health` (they carry sentences, which are the application's): `Report{Summary Sentence; Stages []StageRow; KernelLine string; Probes []ProbeRow; Agent AgentRows}`, and `Sentence` is `[]Part` with `Part{Kind, Text, Tone string; At time.Time; To string; Code bool; Ref int}`, declared once in `internal/app/words` and mapped to `apitypes.SentencePart` in `mapping_sentence.go`.

Rules:

- **Metrics** (`adapter/metrics`): `New(url string, client *http.Client)`; one GET with a 3 s deadline, parsed with `expfmt`; the sums of external-apis section 2. A metric that is absent reads as 0 and its stage is still returned; a scrape that fails is an error, and the report then leaves the metric stages out and says "Tetragon's metrics did not answer at {url}." in the summary. Read the names from the capture, not from this plan: if the lab's scrape names one differently, the capture wins and `docs/research/tetragon-operations.md` is corrected.
- **The capture.** On the VM: `echo localhost:2112 | sudo tee /etc/tetragon/tetragon.conf.d/metrics-server && sudo systemctl restart tetragon && curl -s http://localhost:2112/metrics > metrics-v1.8.0.txt`. It holds process names in labels (`tetragon_events_total{binary=…}`): keep only the lines of the metrics the adapter reads and of `tetragon_build_info`. Leave the server on; Task 22 documents it.
- **Sampler** (`app/health/sampler.go`): every 15 s while connected, read the meter and the agent's `Stream()`, and for each stage whose lost count rose since the last sample store a `LossEvent` with the increase. The first sample after a connection only sets the baseline, so what was lost before Ometsuke connected is not claimed. The ledger stage's lost is `Stream().Unmapped`; the stream stage adds `RateLimited`.
- **Report** follows contract section 5, "Health". "Since it connected" is `Connection.Since`. The ledger stage's load is `Density` over 15 minutes. `lost.at` is the newest `LossEvent` of the stage.
- **Probes** (`probes.go`): a table from the probe names **found in `testdata/tetragon/info.json`** to the mockup's words (`Health:54-58`: "Kill a process" / "signal helper", "Refuse a system call" / "override helper", "Refuse a security hook" / "fmod_ret on security_ functions", "Many hooks at once" / "kprobe multi", "Large programs" / "needed for most filters", "LSM programs" / "add bpf to lsm= at boot to enable"). Map a name only when the capture and Tetragon's source at `v1.8.0` (`pkg/bpf` feature detection; read it) agree on what the probe means; every other probe is listed under its own name with an empty note. Enabled → `available`, `success`; disabled → `missing`, `danger`; nil → `unknown`, `info`.
- **Host** (`hostinfo`): on Linux `unix.Uname` for the release and machine, and whether `/sys/kernel/btf/vmlinux` exists; elsewhere `Known: false`.
- **Status** (`getStatus`): `host` is left out (the console takes it from the newest entry, as today); `tetragon` and `lost` as contract section 5; `enforcing`, `budget` and `waiting` are absent until Tasks 10 and 16 fill them through two small interfaces the status handler is given (`Enforcing(ctx) (string, bool)`, `Desk(ctx) (budget string, waiting int, ok bool)`), nil until then.

- [ ] **Step 1: Capture `metrics-v1.8.0.txt`** on the VM and trim it as the rule says.
- [ ] **Step 2: Write the failing tests.**
  - `loss_test.go`: `Delta(5, 9) == 4`, `Delta(9, 9) == 0`, `Delta(9, 2) == 2`.
  - `metrics_test.go`: the capture parses into the four metric stages and the cache with the capture's numbers; an empty body gives four stages of zero; a 500 and a body that is not the exposition format are errors; `http://10.0.0.1` is never dialled (the constructor refuses a host that is not loopback); the health contract passes for the fake and the adapter.
  - `sampler_test.go`: the first sample stores nothing; a rise of 3 on the ring buffer stores one event of 3 at the sample's time; a counter that fell to 2 stores 2; a failing meter stores nothing and does not stop the sampler; nothing is sampled while not connected.
  - `words_test.go`: each summary of contract section 5, word for word, including the `at` part's tone and text `"3 events were lost, the last at {at}"`; without a metrics address only the ledger stage is listed and the sentence about `metrics-server` is there; each top bar reading in each state; thousands separators (`6,180 in 15 minutes`); a probe the table does not know is listed under its own name.
  - `read_test.go`: without a connected agent `Report` is `errs.NotConfigured` with "Not connected to Tetragon", and while replaying with "This instance replays a recording"; `Overview` is then an empty clause.
  - `health_test.go` (httpapi) and `mapping_sentence_test.go`: `getHealth` 200 and 503; a sentence with every kind of part maps field by field.
  - `sentence.test.ts`, `health.test.ts`: every kind of part maps to its `Part`; an unknown kind becomes its text; `report()` maps `connected_since` to `connectedSince` and `lost.at: null` stays null; a 503 `not_configured` rejects with `NotAvailableError('health', …)`.
  - `e2e/health_test.go`: on `tetragontest` plus an `httptest` metrics server serving the capture: `GET /api/v1/health` lists five stages; raising `…ringbuf_events_lost_total` by 3 shows `lost.count == 3` on the ring buffer within 35 s (two samples of the 15 s sampler) and the top bar's `lost.text == "3"`; on a replay `GET /api/v1/health` is 503 `not_configured` and `GET /api/v1/status` has `tetragon.text == "replaying a recording"`.
- [ ] **Step 3: Run them** → FAIL.
- [ ] **Step 4: Implement.**
- [ ] **Step 5: Verify.** The Go and console commands → PASS; `pnpm visual` unchanged.
- [ ] **Step 6: Commit** — "Show Tetragon's health, kernel capabilities and loss by stage".
