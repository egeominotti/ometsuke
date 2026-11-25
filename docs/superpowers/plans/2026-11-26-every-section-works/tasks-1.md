# Every section works: Tasks 1–3

Constraints, decisions and the file map are in [README.md](README.md); the operations and words in [contract.md](contract.md); the verified facts in [external-apis.md](external-apis.md). The verification commands are at the end of the README.

### Task 1: Configuration: sources, credentials, operator

**Files:**
- Create: `internal/bootstrap/secret.go`, `internal/bootstrap/config_file.go`, `internal/bootstrap/config_check.go`, tests `secret_test.go`, `config_file_test.go`, `config_check_test.go`
- Modify: `internal/bootstrap/config.go` (the new flags; validation moves to `config_check.go` so the file stays under 300 lines), `internal/bootstrap/config_test.go`, `cmd/ometsuke/main.go`, `cmd/ometsuke/main_test.go`

**Interfaces:**
- Produces:

```go
// Secret is a credential and where it came from. Its value is reachable only through Reveal.
type Secret struct{ /* unexported */ }
func (s Secret) Set() bool
func (s Secret) Reveal() string          // the only way to the value; called by the adapter that sends it
func (s Secret) Source() string          // "the environment (TYPESAFE_API_KEY)" or "the config file /etc/ometsuke/ometsuke.env"
func (s Secret) String() string          // "[set]" or "[not set]"; LogValue and MarshalJSON return the same

type Config struct {
    Listen, DataDir, Replay string; ReplaySpeed float64; Version bool        // as today
    Tetragon, TetragonMetrics, TetragonFilter string
    Docker, PoliciesDir, GraphsDir, Operator, ConfigFile string
    MCP bool
    Judge string                              // "", "jev" or "liquid"
    TypesafeKey, LiquidKey, AnthropicKey Secret
    TypesafeURL, LiquidURL, AnthropicURL, LLMModel string
    BudgetMicros int64                        // millionths of a US dollar per day
    WhenBudgetOut string                      // "person" or "record"
}
// FileReader returns a file's mode and content. main passes one built on os.Stat and os.ReadFile.
type FileReader func(path string) (fs.FileMode, []byte, error)
func ParseConfig(args []string, getenv func(string) string, read FileReader, account func() string) (Config, error)
```

The settings. A flag wins over the environment, the environment over the config file, the file over the default. Secrets have no flag.

| Flag | Environment or file key | Default | Rule |
|---|---|---|---|
| `-tetragon` | `OMETSUKE_TETRAGON` | none | `unix://` followed by an absolute path; not together with `-replay` ("give -tetragon or -replay, not both") |
| `-replay` | `OMETSUKE_REPLAY` | none | no longer required |
| `-tetragon-metrics` | `OMETSUKE_TETRAGON_METRICS` | none | an `http` URL whose host is loopback |
| `-tetragon-filter` | `OMETSUKE_TETRAGON_FILTER` | none | at most 1,024 characters; passed to Tetragon unchanged |
| `-docker` | `OMETSUKE_DOCKER` | `unix:///var/run/docker.sock` | `unix://` and an absolute path, or `off` |
| `-policies` | `OMETSUKE_POLICIES` | `<data>/policies` | a directory; created 0700 when missing |
| `-graphs` | `OMETSUKE_GRAPHS` | none (the built-in graph only) | a directory that exists |
| `-operator` | `OMETSUKE_OPERATOR` | `account()` | 1 to 64 printable characters |
| `-mcp` | `OMETSUKE_MCP` (`1` or `true`) | off | |
| `-config` | `OMETSUKE_CONFIG` | none | see below |
| none | `OMETSUKE_JUDGE` | the first of `jev`, `liquid` whose key is set | `jev` or `liquid`; naming one whose key is not set is an error that names the key |
| none | `TYPESAFE_API_KEY`, `LIQUID_API_KEY`, `ANTHROPIC_API_KEY` | not set | secrets |
| none | `TYPESAFE_BASE_URL`, `LIQUID_BASE_URL`, `ANTHROPIC_BASE_URL` | `https://api.typesafe.ai`, `https://api.liquid.ai`, the SDK's own | `https`, or `http` on a loopback host |
| none | `OMETSUKE_LLM_MODEL` | `claude-opus-5-5` | not empty |
| none | `OMETSUKE_BUDGET_USD` | `1.00` | a decimal from 0 to 10000, at most two decimals; stored as micros |
| none | `OMETSUKE_BUDGET_WHEN_OUT` | `person` | `person` or `record` |

The config file: lines of `KEY=VALUE`; blank lines and lines starting with `#` are skipped; a value in matching single or double quotes loses them; nothing is expanded. It is refused when it is not a regular file, when any group or other permission bit is set ("%s is readable by others: run chmod 600 %s"), when a line has no `=`, and when a key is not one of the table ("unknown key %q in %s"), so a typed-wrong key is never ignored in silence. An error never prints a value.

- [ ] **Step 1: Write the failing tests.**
  - `secret_test.go`: `fmt.Sprint`, `%v`, `%+v`, `%#v`, `slog` with a text and a JSON handler, and `json.Marshal` of a set `Secret` and of a `Config` holding one never contain its value and do contain `[set]`; `Reveal` returns it; `Source` names the variable or the file.
  - `config_file_test.go`: a 0600 file with `ANTHROPIC_API_KEY="k1"` sets the key with the file as its source; the environment's `ANTHROPIC_API_KEY=k2` wins and names the environment; mode 0640 is refused with the chmod sentence; `OMETSUKE_TETRAGN=x` is refused naming the key; a line without `=` is refused with its line number and without its text.
  - `config_check_test.go`: no `-replay` and no `-tetragon` parses (first run); both fail with "give -tetragon or -replay, not both"; `-tetragon tcp://1.2.3.4:54321`, `-tetragon unix://relative.sock` and `-tetragon localhost:54321` fail; `-tetragon-metrics http://10.0.0.5:2112/metrics` fails as not loopback and `http://127.0.0.1:2112/metrics` passes; `TYPESAFE_BASE_URL=http://example.com` fails and `http://127.0.0.1:9` passes; `OMETSUKE_BUDGET_USD=2.50` gives `BudgetMicros == 2_500_000`, `-1`, `1.005` and `abc` fail; `OMETSUKE_JUDGE=liquid` without `LIQUID_API_KEY` fails naming `LIQUID_API_KEY`; with only `TYPESAFE_API_KEY` set `Judge == "jev"`; with no key `Judge == ""`; `Operator` defaults to what `account` returns; `PoliciesDir` defaults to `<data>/policies`.
  - `main_test.go`: `-h` lists `-tetragon`, `-policies`, `-mcp`, `-config` and none of the secret names as flags.
- [ ] **Step 2: Run them.** `go test ./internal/bootstrap/ ./cmd/ometsuke/` → FAIL (undefined `Secret`, `FileReader`).
- [ ] **Step 3: Implement.** Secrets are read after the file and the environment are merged, each into a `Secret` with its source. `main.go` passes a `FileReader` on `os.Stat`/`os.ReadFile` and an `account` on `os/user.Current`, falling back to `"Operator"`.
- [ ] **Step 4: Verify.** The Go commands → PASS. `go run ./cmd/ometsuke -replay testdata/recordings/lab-docker-exec.jsonl` still serves; `go run ./cmd/ometsuke -tetragon unix:///x -replay y` exits 2 with the sentence.
- [ ] **Step 5: Commit** — "Add the configuration of sources, credentials and the operator".

### Task 2: Errors, problems and safe mutations

**Files:**
- Create: `internal/adapter/httpapi/guard.go`, `guard_test.go`, `web/src/api/http/problem.ts`, `problem.test.ts`
- Modify: `internal/domain/errs/errs.go` (+ `errs_test.go`), `api/openapi.yaml` (`Problem.code`), `internal/adapter/httpapi/errors.go`, `errors_test.go`, `server.go`, `web/src/api/client.ts`, `web/src/api/unavailable.ts`, `web/src/api/hooks/loadable.ts`, `web/src/api/http/ledger.ts` (uses `problem.ts`), `web/src/components/NotAvailable.tsx`, `PageStates.tsx`, `states.test.tsx`, every page test that asserts an unavailable heading, `web/e2e/pending.spec.ts`

**Interfaces:**
- Produces:

```go
package errs
var ErrConflict, ErrSealRequired, ErrBudgetExhausted, ErrNotConfigured, ErrUnavailable error
// NotConfigured is an ErrNotConfigured that carries the heading and what to set (contract section 2).
func NotConfigured(title, detail string) error
// Unavailable is an ErrUnavailable that carries the dependency's sentence and what is wrong.
func Unavailable(title, detail string) error
// Words returns the title and detail of an error built by NotConfigured or Unavailable.
func Words(err error) (title, detail string, ok bool)
```

```go
package httpapi
// guarded refuses a request that changes something unless it is same-origin JSON of at most 1 MiB.
func guarded(next http.Handler) http.Handler
```

```ts
// client.ts
export interface Why { heading: string; text: string }
export class NotAvailableError extends Error { readonly area: Area; readonly why: Why; constructor(area: Area, why: Why) }
// http/problem.ts
export function unwrap<T>(area: Area | undefined, answer: { data?: T; error?: unknown; response: Response }): T
```

Rules:

- `problemFor` follows the table of contract section 1 and stays the only place an error becomes a status. `ErrConflict`, `ErrNotConfigured` and `ErrUnavailable` send their own words; an `ErrConflict` without words sends "Conflict". The 500 answer still carries no detail.
- `guarded` wraps the mux inside `secured(loopbackOnly(…))`. For a method other than GET, HEAD or OPTIONS: `http.NewCrossOriginProtection().Check(r)` failing → 403 `forbidden_origin`; a media type other than `application/json` → 415 `not_json`; the body is wrapped in `http.MaxBytesReader(w, r.Body, 1<<20)` and a read past it → 413 `too_large`. GET and HEAD pass untouched. The stream's handler is behind it too and is unaffected.
- `unwrap`: the data; a problem with `code === 'not_configured'` and a known `area` → `NotAvailableError(area, { heading: title, text: detail ?? '' })`; any other problem → `ProblemError`; anything else → `Error`.
- `Loadable`'s `unavailable` gains `why: Why`; `PageStates` passes it on; `NotAvailable` takes `why` instead of looking the area up: the label reads "Not configured", the heading and the paragraph are the server's, through `printable()`; the link stays. `NotAvailableInline`, the section inside Overview, takes `why` too: the same label and `why.heading` followed by a full stop as its one sentence. The table of words in `NotAvailable.tsx` is deleted; `createUnavailable(area, why)` takes the words, for tests.
- Until its own task replaces it, each area of `createHttpClient` is `createUnavailable(area, { heading: 'Not built yet', text: 'This section arrives with a later task of the plan.' })`. Task 20 removes the last one, and with it `unavailable.ts` from the production client.

- [ ] **Step 1: Write the failing tests.**
  - `errs_test.go`: `errors.Is(NotConfigured("a", "b"), ErrNotConfigured)`; `Words` returns `"a", "b", true`; wrapped with `fmt.Errorf("x: %w", …)` both still hold; `Words(ErrNotFound)` is not ok.
  - `errors_test.go`: a table of each error of contract section 1 → its status, `code` and `title`; `NotConfigured("Not connected to Tetragon", "Start …")` → 503 with that title and detail; an unknown error → 500 with no detail and no `code`.
  - `guard_test.go`: `a cross-origin post is refused` (POST with `Origin: https://evil.example` and `Sec-Fetch-Site: cross-site` → 403 `forbidden_origin`, the inner handler not called); `a form post is refused` (`Content-Type: application/x-www-form-urlencoded`, same-origin → 415); `text/plain` → 415; `a same-origin JSON post passes`; `a post without Origin or Sec-Fetch-Site passes` (curl, an agent's HTTP client); a body of 1 MiB + 1 → 413; GET with a cross-site `Origin` passes.
  - `problem.test.ts`: `not_configured` with area `policies` → `NotAvailableError` whose `why` is the title and detail; the same without an area → `ProblemError`; 404 → `ProblemError`; a body that is not a problem → `Error("The API answered 500")`.
  - `states.test.tsx`: `NotAvailable` prints "Not configured", the heading and the text it was given, and no word of the old table; hostile words (`<img onerror>`, a right-to-left override) appear as text.
- [ ] **Step 2: Run them.** `go test ./internal/domain/errs/ ./internal/adapter/httpapi/` and `pnpm test` → FAIL.
- [ ] **Step 3: Implement**, then `go generate ./...` and `pnpm generate` for `Problem.code`.
- [ ] **Step 4: Update `web/e2e/pending.spec.ts`:** every pending route shows "Not configured" and "Not built yet"; the three other tests keep their assertions. Run the Go and console commands → PASS.
- [ ] **Step 5: Commit** — "Add not-configured answers and guard every request that changes something".

### Task 3: Tetragon adapter: events and agent information

**Files:**
- Create: `internal/domain/health/agent.go`, `agent_test.go`; `internal/app/port/agent.go`; `internal/app/port/porttest/agent.go`, `agent_contract.go`, `agent_test.go`; `internal/adapter/tetragon/client.go`, `events.go`, `info.go`, `client_test.go`, `lab_test.go`; `internal/adapter/tetragon/tetragontest/server.go`, `events.go`, `policies.go`, `server_test.go`; `testdata/tetragon/info.json`, `testdata/tetragon/README.md`
- Modify: `go.mod` (`google.golang.org/grpc` becomes a direct requirement), `docs/research/tetragon-api.md`

**Interfaces:**
- Consumes: `tetragonmap.Entry`, `porttest.RunEventSourceContract`, `errs.Unavailable`.
- Produces:

```go
package health
type Probe struct{ Name string; Enabled *bool }          // nil when Tetragon did not say
type AgentInfo struct {
    Version string                // as GetVersion sends it
    Running bool                  // GetHealth says HEALTH_STATUS_RUNNING
    Detail  string                // GetHealth's details when it is not running
    Probes  []Probe               // in Tetragon's order
    Conf    map[string]string     // GetInfo.conf, each value printed; a value that cannot be decoded is left out
}
// Stream counts what the stream carried besides entries, since the connection opened.
type Stream struct{ Received, RateLimited, Throttled, Unmapped uint64 }
```

```go
package port
// Agent is one connection to a Tetragon agent. Task 9 adds PolicyGateway to it.
type Agent interface {
    EventSource
    Info(ctx context.Context) (health.AgentInfo, error)
    Stream() health.Stream
    Close() error
}
// AgentDialer opens a connection. addr is "unix://" and an absolute path; anything else is errs.ErrInvalid.
// A socket that is missing, refuses, or may not be opened is an errs.Unavailable whose detail says which.
type AgentDialer interface{ Dial(ctx context.Context, addr string) (Agent, error) }
```

```go
package tetragon
type Dialer struct{ Filter string; Log *slog.Logger }      // implements port.AgentDialer
package tetragontest
type Options struct{ Recording string; Info *tetragon.GetInfoResponse; Version string }
// Start serves a fake FineGuidanceSensors on a Unix socket in t.TempDir() until the test ends.
func Start(t testing.TB, o Options) *Server
func (s *Server) Addr() string            // "unix://…"
func (s *Server) Break()                  // ends every open GetEvents stream with UNAVAILABLE
func (s *Server) Send(lines ...string)    // more events, as export JSON lines, to every open stream
func (s *Server) Filters() []string       // the cel_expression of each GetEvents request seen
```

```go
package porttest
func NewAgent(es ...ledger.Entry) *Agent       // the fake port.Agent; Break(), Send(...), SetInfo(...)
type Dialer struct{ /* dials are counted; Fail(err) makes the next n fail */ }
func RunAgentContract(t *testing.T, dial func(t *testing.T) port.Agent, want []ledger.Entry)
```

Rules:

- `Dial`: check `addr`; `net.Dial("unix", path)` once with a 2 s deadline to tell the three failures apart (`ENOENT` → "no socket at {path}: is Tetragon running?"; `EACCES` → "the account running Ometsuke may not open {path}: add it to the socket's group, or run Ometsuke as root"; `ECONNREFUSED` → "nothing is listening at {path}"), each as `errs.Unavailable("Tetragon did not answer", …)`; then `grpc.NewClient("unix://"+path, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(16<<20)))` and `GetVersion` with a 5 s deadline. No retry policy: the supervisor of Task 4 owns reconnection.
- `Events`: `GetEvents` with `AllowList: [{CelExpression: Filter}]` only when `Filter` is set (re-read `Filter` and `GetEventsRequest` in `events.proto` at `v1.8.0` first and correct `docs/research/tetragon-api.md`'s provenance line). Each response goes through `tetragonmap.Entry`. `ErrNotProcessEvent`: a `rate_limit_info` adds its `number_of_dropped_process_events` to `RateLimited`, a `process_throttle` adds one to `Throttled`, anything else one to `Unmapped`. An entry the domain refuses adds one to `Unmapped` and is logged at debug without its text. A stream error is yielded once and ends the sequence; a cancelled context ends it without an error.
- `Info`: `GetVersion`, `GetInfo` and `GetHealth` (`event_set: [HEALTH_STATUS_TYPE_STATUS]`), each with a 5 s deadline. `Conf` values: decode the `Any` as the well-known wrapper it holds (`StringValue`, `BoolValue`, `Int64Value`, …); what the capture below shows otherwise is handled as the capture shows it.
- `tetragontest` is the only fake of the wire. Its `GetEvents` sends the recording's lines (protojson, `DiscardUnknown`), then holds the stream open; `GetInfo` answers `Options.Info`, by default the capture. Its policy calls arrive in Task 9; until then they answer `Unimplemented`.
- **The capture.** On the lab VM run `sudo tetra info` and `sudo tetra version`, save the first as `testdata/tetragon/info.json`, and read it before committing: it holds the agent's configuration, so check it for anything that is not a path, a size or a flag, and replace such a value with `"[removed]"`. `testdata/tetragon/README.md` says when, where and with which command it was taken.

- [ ] **Step 1: Capture `info.json` on the VM** and write `testdata/tetragon/README.md`.
- [ ] **Step 2: Write the failing tests.**
  - `agent_contract.go` / `agent_test.go` (the fake) and `client_test.go` (the adapter on `tetragontest` with `testdata/recordings/lab-docker-exec.jsonl`): `RunEventSourceContract` passes with the recording's 53 entries; `Info` returns the capture's version and its probes in order; after `Break()` the sequence yields exactly one error and ends; `Stream().Received == 53`.
  - `client_test.go`: `a missing socket says so` (detail contains "is Tetragon running?"); `a socket that may not be opened says what to do` (a socket file chmod 000, skipped when the test runs as root; detail contains "add it to the socket's group"); `tcp://127.0.0.1:1` and `unix://relative` are `errs.ErrInvalid`; `the filter is sent` (`Filters()` holds the expression); `no filter sends no allow list`; `a rate limit event is counted` (`Send` a line `{"rate_limit_info":{"number_of_dropped_process_events":"7"},"time":…}` → `Stream().RateLimited == 7`, no entry); `an event the ledger does not record is counted` (`Unmapped == 1`).
  - `lab_test.go` (`//go:build linux`, skipped unless `OMETSUKE_LAB_TETRAGON` is set): `TestLabEvents` dials the real socket, starts `/usr/bin/true` with a marker argument `ometsuke-lab-<random>`, and expects an `exec` entry whose `Process.Args` holds the marker within 5 s; `TestLabInfo` expects a version containing `1.8.0`, `Running`, and exactly the probe names of `testdata/tetragon/info.json`, in its order.
- [ ] **Step 3: Run them.** `go test ./internal/adapter/tetragon/... ./internal/app/port/porttest/` → FAIL.
- [ ] **Step 4: Implement.**
- [ ] **Step 5: Verify.** The Go commands → PASS. On the VM, the lab command of the README with `-run 'TestLab(Events|Info)'` → PASS; paste its output in the report.
- [ ] **Step 6: Commit** — "Add the Tetragon gRPC source and the agent's information".
