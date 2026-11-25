# Every section works: Tasks 7–9

Constraints, decisions and the file map are in [README.md](README.md); the operations and words in [contract.md](contract.md); the verified facts in [external-apis.md](external-apis.md).

### Task 7: The audit log

**Files:**
- Create: `internal/domain/audit/actor.go`, `seal.go`, `record.go`, `seal_test.go`, `record_test.go`; `internal/adapter/sqlite/migrations/0007_audit.sql`, `internal/adapter/sqlite/audit.go`, `audit_test.go`; `internal/app/port/porttest/audit.go`, `store_contract_audit.go`; `internal/app/audits/read.go`, `words.go`, `read_test.go`, `words_test.go`; `internal/adapter/httpapi/audit.go`, `audit_test.go`; `internal/adapter/shared/apitypes/mapping_audit.go`; `web/src/api/http/audit.ts`, `audit.test.ts`; `e2e/audit_test.go`
- Modify: `internal/app/port/store.go` (`Audit()`), `porttest/store.go`, `internal/app/agent/supervisor.go` and its tests (the connect record), `internal/app/api.go`, `api/openapi.yaml` (`listAudit`, `exportAudit`), `web/src/api/pending/audit.ts` (`exportTo`), `web/src/fixtures/audit.ts`, `web/src/features/audit/AuditPage.tsx`, `audit.test.tsx`, `web/src/api/http/client.ts`

**Interfaces:**
- Produces:

```go
package audit
type ActorKind string                       // "operator", "agent", "ometsuke"
type Actor struct{ Kind ActorKind; Name string }
func Operator(name string) Actor
func Agent(name string) Actor               // an MCP client, by the name it gave
func Ometsuke() Actor
type Verdict string                         // "approved", "rejected", "machine"
type ReasonSource string                    // "written", "draft-accepted", "draft-edited", "machine"
type Seal struct{ By Actor; At time.Time; Verdict Verdict; Reason string; Source ReasonSource }
// NewSeal is the only way to a Seal. It refuses, with errs.ErrSealRequired, an actor that is not an
// operator and a reason that is blank; with errs.ErrInvalid a verdict other than approved or
// rejected, a zero time, and a reason over 2,000 characters. draft is what Ometsuke offered the
// operator, "" when it offered nothing: it decides Source (README, decision 10). The reason is kept trimmed.
func NewSeal(by Actor, at time.Time, v Verdict, reason, draft string) (Seal, error)

type Action string  // "connect", "policy-load", "policy-enforce", "policy-watch", "policy-refused",
                    // "policy-reload", "policy-reset", "case-open", "case-seal"
type Record struct {
    ID      int64            // set by the log
    At      time.Time
    Actor   Actor
    Verdict Verdict
    Action  Action
    Subject string           // a policy's name, a case's ID, a socket
    Detail  string           // what the words need besides: a count, a graph and revision, a proposal
    Reason  string
    Source  ReasonSource
}
func Sealed(s Seal, a Action, subject, detail string) Record
func ByOmetsuke(at time.Time, a Action, subject, detail, reason string) Record   // Verdict and Source are machine

package port
// AuditLog is append-only: it has no update and no delete.
type AuditLog interface {
    Append(ctx context.Context, r audit.Record) (audit.Record, error)     // returns it with its ID
    Newest(ctx context.Context, limit int) ([]audit.Record, error)        // newest first by (At, ID)
    All(ctx context.Context) iter.Seq2[audit.Record, error]               // oldest first
}

package app
type Audit interface {
    Rows(ctx context.Context, limit int) ([]audits.Row, error)            // 1 to 500, newest first; listAudit asks for 500
    Export(ctx context.Context, w io.Writer) error                        // one JSON object per line
}
```

`audits.Row{ID int64; At time.Time; Verdict, What, Target, Reason, By, Source string}` is built by `audits.words.go` from a `Record`, following contract section 5, "Audit".

Rules:

- **The table** (`0007_audit.sql`): `audit(id INTEGER PRIMARY KEY AUTOINCREMENT, at, actor_kind, actor_name, verdict, action, subject, detail, reason, reason_source)`, all `NOT NULL`, with two triggers, `BEFORE UPDATE` and `BEFORE DELETE`, each `SELECT RAISE(ABORT, 'the audit log is append-only')`. The repository exposes no statement that updates or deletes.
- A record is written in the same unit of work as the change it records. A use case never builds a `Record` field by field: it calls `Sealed` or `ByOmetsuke`.
- `Supervisor.Connect` appends `ByOmetsuke(now, "connect", socket, "", "Asked for by "+operator)` after the socket is saved; `agent.Options` gains `Operator string`.
- **Export:** each line is `{"id","at","actor_kind","actor_name","verdict","action","subject","detail","reason","reason_source"}`; it streams, so a large log is never held in memory.
- **The page:** `AuditApi` gains `exportTo(): string`, which the HTTP client answers with `/api/v1/audit/export` and the fixture with the same. The header's "Export as JSON lines" becomes a link with the `download` attribute and the button's exact look (read `Button.tsx`: use `ButtonLink` if it draws a plain anchor for a path outside the router, otherwise an anchor with the same classes). `pnpm visual` must stay green for `AuditLog`; if a pixel moves, stop and report with the diff image.

- [ ] **Step 1: Write the failing tests.**
  - `seal_test.go`: an operator with a reason seals; `Agent("claude")` and `Ometsuke()` are refused with `ErrSealRequired`; `""`, `"  \n"` are refused with `ErrSealRequired`; a reason of 2,001 characters is `ErrInvalid`; verdict `machine` is `ErrInvalid`; the reason is trimmed; provenance: draft `""` → `written`; reason equal to the draft, also when only its surrounding blanks differ → `draft-accepted`; any other reason with a draft → `draft-edited`.
  - `record_test.go`: `Sealed` copies the seal's actor, time, verdict, reason and source; `ByOmetsuke` is `machine` by `Ometsuke()`.
  - `store_contract_audit.go` (the fake and SQLite): appended records come back newest first with rising IDs; `All` yields oldest first; `Newest(0)` is `ErrInvalid`; a record appended inside a `Do` that fails is not kept.
  - `audit_test.go` (sqlite): `UPDATE audit SET reason = 'x'` and `DELETE FROM audit` on the writer connection both fail with "the audit log is append-only"; a database from migration 0006 migrates and keeps its entries.
  - `words_test.go`: every row of contract section 5, "Audit", word for word; the four `by` phrasings; a subject holding control characters is passed through unchanged.
  - `supervisor_test.go` (added): `connect is recorded` (one record, action `connect`, subject the socket, by Ometsuke, reason "Asked for by ada" for operator `ada`); a refused connect records nothing.
  - `audit_test.go` (httpapi): `listAudit` maps each field; `exportAudit` answers `application/x-ndjson` with the attachment header and one line per record; an empty log answers `{"rows": []}` and an empty body.
  - `audit.test.ts`, `audit.test.tsx`: `entries()` maps `reason_source` away and keeps `by`; the page's export control is a link to `/api/v1/audit/export` named "Export as JSON lines"; an empty log shows the page's empty sentence.
  - `e2e/audit_test.go`: after `TestFirstRunConnects`' connect, `GET /api/v1/audit` holds one row "Connected to Tetragon" by "Ometsuke"; the export holds the same record as one JSON line.
- [ ] **Step 2: Run them** → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Verify.** The Go and console commands → PASS.
- [ ] **Step 5: Commit** — "Add the append-only audit log and its export".

### Task 8: Policy domain and schema validation

**Files:**
- Create: `internal/domain/policy/mode.go`, `status.go`, `spec.go`, `copy.go`, `standing.go`, `proof.go`, `change.go`, `describe.go`, with `standing_test.go`, `proof_test.go`, `change_test.go`, `describe_test.go`; `internal/app/port/policy.go`; `porttest/policy_schema.go`, `policy_schema_contract.go`; `internal/adapter/policyschema/schema.go`, `parse.go`, `monitor.go`, `schema_test.go`, `monitor_test.go`, `schema/tracingpolicy-cilium.io.json`, `schema/README.md`; `testdata/policies/ometsuke-lab-watch.yaml`, `ometsuke-lab-enforce.yaml`, `bad-operator.yaml`, `two-sections.yaml`
- Modify: `go.mod` (`santhosh-tekuri/jsonschema/v6` and `go.yaml.in/yaml/v4` become direct), `docs/research/tetragon-tracing-policy.md` (the schema's tag)

**Interfaces:**
- Consumes: `audit.Seal`.
- Produces:

```go
package policy
type Mode string        // "enforce", "watch", "watch-only"
type State string       // "enabled", "disabled", "load-error", "error", "loading", "unloading", "skipped", "partly-enabled", "unknown"
type HookState string   // "loaded", "digest-rejected", "not-found", "partly-not-found", "unknown"
type Hook struct{ Section, Description string; Index uint32; State HookState }
type Counters struct{ Post, Signal, MonitorSignal, Override, MonitorOverride, NotifyEnforcer, MonitorNotifyEnforcer, Set, MonitorSet, NoPost uint64 }
func (c Counters) Acted() uint64       // Signal + Override + NotifyEnforcer + Set
func (c Counters) HeldBack() uint64    // the four Monitor counters
type Status struct{ ID uint64; Name, Namespace, Domain, Error string; State State; Mode Mode; Hooks []Hook; Counters Counters; MemoryBytes uint64 }

type HookDecl struct{ Section, Call string }       // "kprobes", "security_file_open"
type Spec struct{ Name, Text, Description string; Hooks []HookDecl; Actions []string; Lines int }
func (s Spec) Enforces() bool                      // an action among Sigkill, Signal, Override, NotifyEnforcer, Set
func Describe(s Spec) string                       // one sentence from the hooks and the actions
type Problem struct{ Path, Message string }

type Copy struct {
    Spec       Spec
    Hash       string            // SHA-256 of Spec.Text, hex
    AddedAt, CheckedAt, LoadedAt time.Time   // LoadedAt zero: never loaded by Ometsuke
    Problems   []Problem         // of the last schema check
    Enforce    *audit.Seal       // the seal that switched it to enforce, nil when none stands
    ResetAt    time.Time         // when a restart returned it to watching; zero otherwise
}
type Policy struct{ Name string; Copy *Copy; Status *Status }       // at least one is set
type Standing string    // "enforcing", "watching", "partly attached", "not loaded", "unproven", or a State's word
func (p Policy) Standing() Standing

type ProofKind string   // "schema", "loaded", "hooks", "matched", "sealed"
type ProofStep struct{ Kind ProofKind; Done bool }
func (p Policy) Proof() []ProofStep                 // always the five, in that order
type Refusal string     // "", "no-copy", "no-actions", "not-loaded", "hooks-missing", "not-watching"
func (p Policy) CanEnforce() (bool, Refusal)

type Load struct{ Spec Spec; Seal audit.Seal }
func NewLoad(s Spec, problems []Problem, seal audit.Seal) (Load, error)              // problems → errs.ErrInvalid
type ModeChange struct{ Name string; To Mode; Seal audit.Seal }
func NewModeChange(p Policy, to Mode, seal audit.Seal, confirm string) (ModeChange, error)

package port
type PolicySchema interface {
    // Parse reads one TracingPolicy and checks it. A text that cannot be read at all gives a zero Spec and one problem.
    Parse(text string) (policy.Spec, []policy.Problem)
    // InWatch returns the text with spec.options policy-mode set to monitor, as tetra's --mode does.
    InWatch(text string) (string, error)
}
```

Rules:

- **Standing** and **CanEnforce** are the tables of contract section 5; they are decided here and nowhere else. `matched` is done when `Counters.Post + Counters.HeldBack() > 0`. `sealed` is done when the mode is enforce and `Copy.Enforce` is set.
- **NewModeChange** refuses: `confirm != p.Name` → `ErrInvalid` "the name typed does not match"; `to` other than `enforce` or `watch` → `ErrInvalid`; `to == enforce` when `CanEnforce` is false → `ErrConflict` carrying the refusal; `to == watch` when the policy is not enforcing → `ErrConflict` "it is not enforcing"; a seal whose verdict is not `approved` → `ErrSealRequired`. A `ModeChange` cannot be built any other way: its fields are set only here.
- **The schema** is the file of tag `v1.8.0` (external-apis section 7), copied byte for byte; `schema/README.md` gives its URL, its SHA-256 and the date. It is compiled once.
- **Parse**, in order, each failure a `Problem`: over 256 KiB; not YAML; more than one document; `kind` other than `TracingPolicy` ("TracingPolicyNamespaced needs Kubernetes" for that one); the schema's errors, each with its instance path; then three checks of Ometsuke's own, with the research note that backs each: `metadata.name` must match `^[a-z0-9]([a-z0-9.-]{0,61}[a-z0-9])?$` (so it is safe in an address and can be typed to confirm); more than one hook section ("one kind of hook per policy", `tetragon-tracing-policy.md` section 1); `podSelector`, `containerSelector` or `matchWorkloads` ("these need Kubernetes", section 7). `Description` is `metadata.annotations["ometsuke.io/description"]`. `Hooks` come from the one section present: `call` of a kprobe, `subsystem/event` of a tracepoint, `hook` of an LSM hook, `path` and the symbols of a uprobe. `Actions` are every `matchActions[].action` and `matchReturnActions[].action`, in order, repeated ones kept once.
- **InWatch** removes every `spec.options` entry named `policy-mode` and appends `{name: policy-mode, value: monitor}`, then marshals. The kept copy is the operator's text; what is sent is this.
- **Describe:** "Records {calls}." when nothing enforces; otherwise "{Kills the process|Refuses the operation|Kills the process and refuses the operation|Acts} on {calls}, in enforce mode." with the calls joined by commas, at most three, then "and {n} more".
- **The lab policies** follow `.agents/skills/writing-tracing-policies/SKILL.md`. `ometsuke-lab-watch`: kprobe `tcp_connect` (`syscall: false`, one `sock` argument), one selector `matchBinaries` `Prefix` `/tmp/ometsuke-lab/` with `Post`, `policy-mode: monitor`, tags `severity:low`, `ometsuke-lab`. `ometsuke-lab-enforce`: kprobe `security_file_open` (`syscall: false`, one `file` argument), one selector `matchArgs` index 0 `Equal` `/tmp/ometsuke-lab/marker` with `Sigkill`, `policy-mode: monitor`, the annotation "Kills a process that opens /tmp/ometsuke-lab/marker. Lab only." Both shapes loaded on this VM before (`shadow-file-open`, `tmp-binary-connect`).

- [ ] **Step 1: Copy the schema** from the tag and write `schema/README.md`.
- [ ] **Step 2: Write the failing tests.**
  - `standing_test.go`: one case per row of the standing table, and: a copy never loaded with a status present (loaded by `tetra`) takes the status's standing; a status only, no copy → its standing.
  - `proof_test.go`: the five steps for an unproven copy (only `schema` done), for a watching policy that matched (four done), for an enforcing sealed one (five); each `Refusal`; a status without a copy → `no-copy`; watch-only → `no-actions`; not having matched does not refuse.
  - `change_test.go`: the six refusals of `NewModeChange`; the confirm is compared exactly (`"Shadow"` ≠ `"shadow"`, a trailing space fails); `NewLoad` with one problem is `ErrInvalid` and with none carries the seal.
  - `describe_test.go`: "Records tcp_connect."; "Kills the process on security_file_open, in enforce mode."; five calls → "…, and 2 more".
  - `schema_test.go` (and the contract on the fake): the two lab policies parse with no problem, the right name, hooks and actions, and `Enforces()` false and true; `bad-operator.yaml` (`operator: "Prefixx"`) gives one problem whose path ends in `operator`; `two-sections.yaml` gives "one kind of hook per policy"; a name `Bad_Name` is a problem; two documents are a problem; 300 KiB is a problem; `kind: Pod` is a problem; not YAML (`{{{`) is one problem and a zero `Spec`.
  - `monitor_test.go`: a text without options gains the option; `policy-mode: enforce` becomes `monitor` and no second entry is left; another option (`disable-kprobe-multi`) is kept; the result parses with no problem.
- [ ] **Step 3: Run them** → FAIL.
- [ ] **Step 4: Implement.**
- [ ] **Step 5: Verify.** The Go commands → PASS. Correct `docs/research/tetragon-tracing-policy.md` section 8 to name the tag's schema.
- [ ] **Step 6: Commit** — "Add the policy domain and validation against the Tetragon schema".

### Task 9: Policy gateway on Tetragon

**Files:**
- Create: `internal/adapter/tetragon/policies.go`, `policy_map.go`, `policy_map_test.go`, `policies_test.go`, `policies_lab_test.go`; `internal/app/port/porttest/policy_gateway.go`, `policy_gateway_contract.go`
- Modify: `internal/app/port/policy.go`, `internal/app/port/agent.go` (`Agent` embeds `PolicyGateway`), `porttest/agent.go`, `internal/adapter/tetragon/tetragontest/policies.go`, `docs/research/tetragon-api.md`, `docs/research/tetragon-tracing-policy.md`

**Interfaces:**
- Consumes: `policy.Status`, `policy.Mode`, the lab policies of Task 8.
- Produces:

```go
package port
// PolicyGateway is Tetragon's policy calls. It holds no rule: what may be sent is decided before it is called.
type PolicyGateway interface {
    Policies(ctx context.Context) ([]policy.Status, error)              // every domain, in Tetragon's order
    AddPolicy(ctx context.Context, text string) error                   // the text as given
    DeletePolicy(ctx context.Context, name string) error                // an unknown name is errs.ErrNotFound
    SetPolicyMode(ctx context.Context, name string, m policy.Mode) error   // enforce or watch; else errs.ErrInvalid
}
package porttest
func RunPolicyGatewayContract(t *testing.T, gw port.PolicyGateway, lab LabPolicies, allowEnforce bool)
```

Rules:

- Each call has a 10 s deadline. `Policies` sends `ListTracingPoliciesRequest{}`; `AddPolicy` sends `{Yaml: text}` with the domain left empty, as `tetra` does; `SetPolicyMode` sends `ConfigureTracingPolicyRequest{Name, Mode}` with `Enable` nil; `DeletePolicy` sends `{Name}`.
- `policy_map.go` maps states, modes, hook states and the ten counters one to one (external-apis section 1); a value this build does not know becomes `unknown`, never a panic. `MONITOR_ONLY` → `watch-only`.
- An error from Tetragon is returned as `errs.Unavailable("Tetragon refused the policy", <its message, 200 characters>)` for add and set mode; for a name Tetragon does not know, `errs.ErrNotFound`. How Tetragon says "unknown name" and "name already loaded" is **not verified**: run the contract on the VM first (step 1) and let what it does decide the mapping and the fake.
- **The contract**, with `lab.Watch` and `lab.Enforce` (both sent through `InWatch`): add `Watch` → listed, `enabled`, `watch-only`, every hook `loaded`, counters zero; add `Enforce` → `watch` (it has an action to hold back); adding `Watch` again → what the VM shows; `SetPolicyMode(Watch, enforce)` → what the VM shows for a watch-only policy; unknown names → `ErrNotFound`; `watch-only` as a target → `ErrInvalid` without a call; delete both → gone. With `allowEnforce`: `SetPolicyMode(Enforce, enforce)` → listed as `enforce`; back to `watch` → `watch`. Every subtest deletes what it added, also when it fails.
- **Enforcing in a test is a kernel change.** `policies_lab_test.go` passes `allowEnforce` only when `OMETSUKE_LAB_ALLOW_ENFORCE=ometsuke-lab-enforce` is set, and that is set only after the maintainer has said yes in that session (hard rule 3). Without it the two subtests are skipped and the report says so.
- `tetragontest`'s policy calls implement exactly what the VM run showed, including the default mode (`watch-only` without an enforcing action) and the error texts; `SetCounters(name, policy.Counters)` and `FailNext(method string, err error)` let later tests drive it; `SetHook(name string, index int, state)` makes a policy partly attached.

- [ ] **Step 1: Run the contract's calls by hand on the VM** with `tetra` (`add`, `add` again, `set-mode` on the watch-only one, `set-mode` and `delete` of a name that does not exist, `list -o json` with and without the three policies already loaded there). Then, with `ometsuke-lab-enforce` added in watch mode, run `cat /tmp/ometsuke-lab/marker` and read the `action` of its `process_kprobe` event in the export: does a held-back kill still say `KPROBE_ACTION_SIGKILL`? Write what each printed into `docs/research/tetragon-api.md` under "Policy calls, as run on v1.8.0", with the date. Delete what was added.
- [ ] **Step 2: Write the failing tests.**
  - `policy_map_test.go`: every state, mode and hook state of the proto maps to its word; an out-of-range number maps to `unknown`; the ten counters land in their fields.
  - `policy_gateway_contract.go`, run by `porttest`'s fake (`agent_test.go`) and by `policies_test.go` on `tetragontest`: the contract above with `allowEnforce` true.
  - `policies_test.go`: `a refusal carries Tetragon's words` (`FailNext("AddTracingPolicy", status.Error(codes.Internal, "function not found"))` → `errs.ErrUnavailable` whose detail holds "function not found"); `a slow agent times out` (the fake holds the call; the context's deadline of the test, 200 ms, ends it); `counters are read` (`SetCounters` → `Policies` returns them).
  - `policies_lab_test.go` (`//go:build linux`, needs `OMETSUKE_LAB_TETRAGON`): the contract on the real agent; and `TestLabCounters`: with `Watch` loaded, copy `/usr/bin/bash` to `/tmp/ometsuke-lab/probe`, let it open a TCP connection to `127.0.0.1:9`, and expect `Counters.Post >= 1` within 5 s.
- [ ] **Step 3: Run them** → FAIL.
- [ ] **Step 4: Implement.**
- [ ] **Step 5: Verify.** The Go commands → PASS. On the VM: the lab command with `-run 'TestLab(PolicyGateway|Counters)'` → PASS, with the enforce subtests skipped unless the maintainer allowed them. Afterwards `sudo tetra tracingpolicy list` shows no `ometsuke-lab-*` policy.
- [ ] **Step 6: Commit** — "Add Tetragon's policy calls behind the policy gateway".
