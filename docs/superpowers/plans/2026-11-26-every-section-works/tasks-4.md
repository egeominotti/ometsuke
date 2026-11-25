# Every section works: Tasks 10–11

Constraints, decisions and the file map are in [README.md](README.md); the operations and words in [contract.md](contract.md); the verified facts in [external-apis.md](external-apis.md).

### Task 10: Policies: copies, load, switch, reconcile

**Files:**
- Create: `internal/adapter/sqlite/migrations/0008_policies.sql`, `internal/adapter/sqlite/policies.go`; `internal/app/port/porttest/store_contract_policies.go`; `internal/app/policies/service.go`, `load.go`, `switch.go`, `reconcile.go`, `importdir.go`, with `service_test.go`, `load_test.go`, `switch_test.go`, `reconcile_test.go`, `importdir_test.go`
- Modify: `internal/app/port/store.go` (`Policies()`), `porttest/store.go`, `internal/bootstrap/wire_source.go` (`OnConnect`, the import at start), `docs/architecture/runtime.md` (sections 2 and 6)

**Interfaces:**
- Consumes: `port.PolicySchema`, `port.PolicyGateway` through `agent.Supervisor.Agent()`, `port.AuditLog`, `policy.NewLoad`, `policy.NewModeChange`, `audit.NewSeal`, `audit.Sealed`, `audit.ByOmetsuke`.
- Produces:

```go
package port
type PolicyRepository interface {
    Put(ctx context.Context, c policy.Copy) error             // by c.Spec.Name; replaces
    Get(ctx context.Context, name string) (policy.Copy, error) // errs.ErrNotFound
    List(ctx context.Context) ([]policy.Copy, error)          // by name
}

package policies
type Options struct{ Operator, Dir string }
func New(agent func() (port.Agent, error), schema port.PolicySchema, uow port.UnitOfWork, clock func() time.Time, o Options, log *slog.Logger) *Service
func (s *Service) List(ctx context.Context) ([]policy.Policy, error)   // Tetragon's policies in its order, then the copies it does not list, by name
func (s *Service) Get(ctx context.Context, name string) (policy.Policy, error)
func (s *Service) Validate(text string) (policy.Spec, []policy.Problem)
func (s *Service) Load(ctx context.Context, text, reason string) (name string, err error)
func (s *Service) Enforce(ctx context.Context, name, reason, confirm string) error
func (s *Service) Watch(ctx context.Context, name, reason, confirm string) error
func (s *Service) Reconcile(ctx context.Context, a port.Agent)         // for agent.Options.OnConnect
func (s *Service) Import(ctx context.Context) error                    // reads Options.Dir once, at start
```

`List`, `Get`, `Load`, `Enforce` and `Watch` return the agent's `errs.NotConfigured` when no agent is connected; `Validate` and `Import` need none.

Rules:

- **The table** (`0008_policies.sql`): `policy_copies(name PRIMARY KEY, text, hash, description, hooks, actions, lines, added_at, checked_at, loaded_at, problems, enforce_by, enforce_at, enforce_reason, enforce_source, reset_at)`; lists are JSON, absent times 0.
- **Load.** Parse; any problem → `errs.ErrInvalid` whose text lists them as `path: message`, one per line. A copy of that name with another hash that Tetragon lists now → `ErrConflict` "A different text is loaded under this name." Build the seal (`audit.NewSeal(audit.Operator(o.Operator), now, approved, reason, "")`) and `policy.NewLoad`. One unit of work: put the copy with `CheckedAt` and `LoadedAt` now, append `Sealed(seal, "policy-load", name, "")`. After it commits: `AddPolicy(schema.InWatch(text))`. If Tetragon refuses: one unit of work clears `LoadedAt` and appends `ByOmetsuke(now, "policy-refused", name, "load", <Tetragon's words>)`; the error is returned. Then read `Policies` back: if the policy came up in `enforce` (it must not: its text says monitor), `SetPolicyMode(name, watch)` and append `ByOmetsuke(now, "policy-reset", name, "", "It came up enforcing; Ometsuke returned it to watching")`.
- **Enforce / Watch.** `Get`; the seal; `policy.NewModeChange(p, to, seal, confirm)`, whose refusals pass through. One unit of work: set or clear `Copy.Enforce`, clear `ResetAt`, append `Sealed(seal, "policy-enforce" | "policy-watch", name, "")`. After it commits: `SetPolicyMode`, then read `Policies` back. If the call failed, or the mode read back is not the one asked for (`ConfigureTracingPolicy` is not atomic): one unit of work restores `Copy.Enforce` to what the read-back mode means and appends `ByOmetsuke(now, "policy-refused", name, "enforce" | "watch", <why>)`; return `errs.Unavailable("Tetragon refused the switch", <why>)`. Two calls for one policy at once: the second waits for the first (one mutex per service) and then meets the domain's refusal.
- **Reconcile**, on every connection: read `Policies`. Every copy with `LoadedAt` set that Tetragon does not list is added again through `InWatch`; then one record `ByOmetsuke(now, "policy-reload", <first name>, <count>, "Kept copies were reloaded in watch mode")` when any was. Every copy with `Enforce` set whose policy is not in `enforce` now gets `Enforce` cleared and `ResetAt` now, with `ByOmetsuke(now, "policy-reset", name, "", "Enforcing again needs a new seal")`. A copy with `Enforce` set whose policy is still enforcing is left alone: Ometsuke restarting does not touch a running kernel. A reload Tetragon refuses is recorded (`"policy-refused"`, detail `reload`) and the rest go on. `Reconcile` never calls `SetPolicyMode(…, enforce)`: the gateway fake of its tests fails the test if it ever receives that call.
- **Import:** every regular file `*.yaml` or `*.yml` directly in `Dir`, not through a symbolic link, at most 256 KiB. Parsed; a text without a usable name is logged and skipped. No copy of that name → a copy with the problems found and `LoadedAt` zero (it shows as `unproven`). The same hash → nothing. Another hash, never loaded → replaced. Another hash, loaded → kept, with a warning that names the file. Import never calls the gateway.

- [ ] **Step 1: Write the failing tests** (on `porttest.NewAgent`'s gateway, `porttest`'s schema fake and store; `tetragontest` is not needed here).
  - `store_contract_policies.go`: put, get, list by name, replace, a missing name is `ErrNotFound`, a seal round-trips with its source; the fake and SQLite.
  - `load_test.go`: `a valid policy loads in watch mode` (the gateway received the text with `policy-mode: monitor`; the copy has `LoadedAt`; one audit record `policy-load`, approved, by the operator, source `written`); `problems refuse the load` (nothing sent, nothing recorded, the error lists `spec.kprobes.0.selectors.0.matchArgs.0.operator: …`); `an empty reason refuses the load` (`ErrSealRequired`, nothing sent); `a refusal by Tetragon is recorded` (two records: the seal, then `policy-refused`; `LoadedAt` is zero); `a different loaded text is a conflict`; `a policy that comes up enforcing is returned to watching`; `without an agent it is not configured`.
  - `switch_test.go`: `a proven policy is switched` (gateway called with `enforce`; copy sealed; one record `policy-enforce`); `the name must be typed exactly`; `an incomplete proof is a conflict and sends nothing`; `a refused switch keeps watching` (`FailNext` on set mode → records `policy-enforce` then `policy-refused`; `Copy.Enforce` nil; the error is `ErrUnavailable`); `a half-applied switch is read back` (the gateway accepts but still lists `watch` → the same outcome); `returning to watching` (records `policy-watch`; `Enforce` cleared); `returning a watching policy is a conflict`; `two switches at once make one` (the second gets `ErrConflict`).
  - `reconcile_test.go`: `reconcile reloads in watch mode` (two kept copies missing in Tetragon → both added with monitor; one record "policy-reload" with detail `2`); `an enforcing policy comes back watching` (`Enforce` cleared, `ResetAt` set, one `policy-reset`; the gateway never received `enforce`); `a policy still enforcing is left alone`; `a never-loaded copy is not loaded`; `a refused reload is recorded and the others still load`; `reconcile never asks for enforce` (across every case of the file the fake gateway received no `SetPolicyMode` with `enforce`).
  - `importdir_test.go`: a valid file becomes an unproven copy; a file with a schema problem becomes a copy with its problem; a changed file of a loaded policy is kept as loaded; a symbolic link and a 300 KiB file are skipped; a missing directory is created 0700 and is not an error; nothing reaches the gateway.
  - `service_test.go`: `List` puts Tetragon's policies first in its order and the unproven copies after, by name; a policy `tetra` loaded has a status and no copy.
- [ ] **Step 2: Run them.** `go test ./internal/app/policies/ ./internal/adapter/sqlite/ ./internal/app/port/porttest/` → FAIL.
- [ ] **Step 3: Implement.** Wire `Reconcile` to the supervisor's `OnConnect` and `Import` before the supervisor starts.
- [ ] **Step 4: Verify.** The Go commands → PASS. Update `docs/architecture/runtime.md` sections 2 and 6 to the sequence above.
- [ ] **Step 5: Commit** — "Load, switch and reconcile policies under a person's seal".

### Task 11: Policies in the console

**Files:**
- Create: `internal/app/policies/view.go`, `view_would.go`, `words.go`, `view_test.go`, `words_test.go`; `internal/adapter/httpapi/policies.go`, `policies_seal.go`, `policies_test.go`; `internal/adapter/shared/apitypes/mapping_policies.go` (+ test); `web/src/api/http/policies.ts`, `policies.test.ts`; `web/src/features/policies/ModeDialog.tsx`, `LoadPage.tsx`, `WatchPage.tsx`, `load.test.tsx`, `watch.test.tsx`; `e2e/policies_test.go`
- Modify: `internal/app/api.go` (`Policies`), `internal/app/health/` (the status's `Enforcing`), `api/openapi.yaml` (the nine policy operations of contract section 4 and their schemas), `web/src/api/pending/policies.ts` (three methods), `web/src/fixtures/policies.ts`, `web/src/api/http/client.ts`, `web/src/app/routes.tsx`, `web/src/features/policies/PoliciesPage.tsx` (the header's button becomes a link), `EnforceDialog.tsx` (exports `Dialog` and `Facts`), `policies.test.tsx`

**Interfaces:**
- Consumes: `policies.Service`, `app.Viewer.Entries`, `words.Sentence`, the `useSeal` hook, `Dialog`, `Field`, `TextArea`, `TextInput`, `Notice`, `Button`, `ButtonLink`, `PolicyBlock`.
- Produces:

```go
package app
type Policies interface {
    View(ctx context.Context) (policies.ListView, error)
    Overview(ctx context.Context) (policies.Overview, error) // errs.NotConfigured without an agent: Overview then draws its inline state
    Policy(ctx context.Context, name string) (policies.PolicyView, error)
    EnforcePreview(ctx context.Context, name string) (policies.EnforceView, error)
    Validate(text string) (name string, problems []policy.Problem)
    Load(ctx context.Context, text, reason string) (string, error)
    Enforce(ctx context.Context, name, reason, confirm string) error
    Watch(ctx context.Context, name, reason, confirm string) error
}
```

```ts
// added to PoliciesApi (web/src/api/pending/policies.ts)
validate(text: string): Promise<{ name: string; problems: { path: string; message: string }[] }>
load(text: string, reason: string): Promise<{ name: string }>
returnToWatching(name: string, reason: string): Promise<void>
```

Rules:

- **Views** follow contract section 5, "Policies", word for word. `meta` is "TracingPolicy, {n} hook(s), {lines} lines", or "Loaded outside Ometsuke; its text is not kept here" for a policy without a copy, whose `text` is then empty. `hooks[]`: `name` the hook's description, `covers` empty (nothing says what a hook covers), `attached` and `tone` from its state. `memory` formats `MemoryBytes`.
- **What it would have done** (`view_would.go`): the policy's newest entries from the ledger (`Entries` with `Policy: name`, at most 200). Which of them count depends on what step 1 of Task 9 found. If a held-back action is stamped on the event: the rows are the entries whose `action` is `sigkill`, `signal` or `override`, at most 10, `{at, command}`, and the title is "While it watched it would have acted {HeldBack} times". If the event only says `post`: the rows are the newest 10 entries and the title is "While it watched it matched {Post} times; {HeldBack} actions were held back". In enforce the title is "Since it loaded it acted {Acted} times". `would.warning` is never set: Ometsuke cannot tell a legitimate program from another. The enforce preview's `warning` is `{title: "{k} programs matched while it watched", rows: the distinct binaries with "seen {n} times", advice: "If any of them is legitimate here, change the policy first: in enforce it will be stopped."}`, absent when nothing matched, and replaced by the "has not matched anything" notice of contract section 5 when the counters are zero.
- **Handlers.** `enforcePolicy` and `watchPolicy` pass `reason` and `confirm` to the use case; `loadPolicy` answers `{name}`; a list of problems is `detail` of the 400. `sealed_as` is the operator's name. The policy name in the path is checked against the name pattern of Task 8 before anything else (400), so no name with a slash or a control character reaches a query or a log.
- **The console.** `policies.ts` maps the views and the three new calls; `switchToEnforce(name, reason)` posts `{reason, confirm: name}`: the page has already made the person type the name, and the server compares it again. The "Load a policy" button of `PoliciesPage` becomes a `ButtonLink` to `/policies/load` with the same look. `ModeDialog.tsx` holds what `LoadPage` and `WatchPage` share with `SealedSwitch` (the frame, the reason field, the status line), built from `Dialog` and `Facts`, which `EnforceDialog.tsx` now exports unchanged. The two pages are contract section 2, word for word; their routes sit beside `/policies/:name/enforce` and use the dialog shell. Both invalidate `['pending', 'policies']` and `['instruments']`.
- **The top bar:** `Enforcing(ctx)` answers "{k} of {n} policies" from `List`; without an agent it answers not ok and the field is left out.

- [ ] **Step 1: Write the failing tests.**
  - `words_test.go`, `view_test.go`: every phrase of contract section 5, "Policies": the summary for 6 policies in the mockup's mix reads "Six policies are known to this host. One enforces, two watch, one is only partly attached, one failed to load, and one has never been loaded." with "One enforces" strong; one watching policy reads "One policy is known to this host. One watches."; none reads "No policy is known to this host."; each `hook_note`, `did`, `memory` (`0`, `212 kB`, `1.1 MB`), `next` with its address; the five proof steps with their notes for an unproven, a watching and an enforcing policy; every `why_not`; a policy name of 62 characters and a Tetragon error holding a newline and an escape sequence pass through unchanged in the view and are cut to 120 characters in `hook_note`.
  - `policies_test.go` (httpapi, a fake `app.Policies`): each operation's 200 and its statuses of contract section 4; `not_configured` on the five that need an agent while `validatePolicy` still answers; `/api/v1/policies/..%2Fx` and a name with a newline are 400; `enforcePolicy` without `confirm` is 400; a cross-origin `enforcePolicy` is 403 and the use case is not called.
  - `policies.test.ts`: each view maps (`hook_note` → `hookNote`, `can_enforce` → `canEnforce`, `why_not` → `whyNot`, `sealed_as` → `sealedAs`); `switchToEnforce('p', 'r')` posts `{"reason":"r","confirm":"p"}`; a 409 rejects with the problem's title; `not_configured` rejects with `NotAvailableError('policies', …)`.
  - `load.test.tsx`: "Check it against the schema" lists two problems as `path: message`, and a clean text shows "It matches the Tetragon 1.8.0 schema."; "Seal and load" with an empty reason shows the alert of `useSeal` and calls nothing; with a reason it calls `load(text, reason)` once and goes to `/policies/<name>`; with `?name=` the text is the kept copy's and read-only; a failure shows the problem's title and allows another try; the text area's content with markup appears as text.
  - `watch.test.tsx`: the name must be typed exactly; "Seal and watch" calls `returnToWatching(name, reason)` and goes to `/audit`; "Keep enforcing" goes back.
  - `policies.test.tsx` (changed): "Load a policy" is a link to `/policies/load`.
  - `e2e/policies_test.go` (the binary on `tetragontest`, `-policies` on a temporary directory holding `ometsuke-lab-enforce.yaml`): `TestPolicyLifecycle`: the list shows it `unproven` with next "Load it in watch mode"; `POST /policies/validate` of `bad-operator.yaml` answers one problem; `POST /policies/load` with its text and a reason answers its name, the fake lists it in monitor, the list shows `watching`, the audit log's newest row is "Loaded a policy in watch mode"; the preview says `can_enforce` true with the "has not matched" warning; after `SetCounters` with 3 held-back kills the policy says "Would have killed 3"; `POST …/enforce` with a wrong `confirm` is 400 and with the right one 204, the fake lists `enforce`, the status says "1 of 1 policies", the audit row is "Switched a policy to enforce"; `POST …/watch` returns it. `TestRestartReturnsToWatching`: enforce, then stop the fake, start a new one on the same socket: within 10 s the policy is listed again in monitor, the proof's last note says Tetragon restarted, and the audit log holds the reload and the reset. `TestRefusedSwitch`: `FailNext("ConfigureTracingPolicy", …)` → 502, the policy still watches, the audit log holds the refusal with Tetragon's words. `TestPoliciesWhileReplaying`: `GET /api/v1/policies` is 503 `not_configured` with "This instance replays a recording"; `POST /policies/validate` still answers.
- [ ] **Step 2: Run them** → FAIL.
- [ ] **Step 3: Implement**, then `go generate ./...` and `pnpm generate`.
- [ ] **Step 4: Verify.** The Go and console commands → PASS. `pnpm visual` is unchanged for `Policies`, `PolicyDetail` and `ConfirmEnforce`; if the header's link moves a pixel, stop and report.
- [ ] **Step 5: Commit** — "Make Policies work: list, proof, load, enforce and return to watching".
