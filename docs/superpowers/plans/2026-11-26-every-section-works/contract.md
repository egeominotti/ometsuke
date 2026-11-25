# Every section works: the contract

Shared by every task that adds an operation. `api/openapi.yaml` is the source; this file says what goes into it and what the words are. Constraints are in [README.md](README.md). Wire names are snake_case; the console's view models (`web/src/api/pending/*.ts`) are camelCase and keep their shape: one mapper per area in `web/src/api/http/<area>.ts` turns the generated wire type into the view model, field by field, and adds nothing.

## 1. Conventions

- Every operation below may answer 500 (`Problem` without `detail`) and the statuses of this table. `Problem` gains an optional `code`.

| Error (`internal/domain/errs`) | Status | `Problem.code` | `title` |
|---|---|---|---|
| `ErrInvalid` | 400 | `invalid` | Invalid request |
| `ErrSealRequired` | 400 | `seal_required` | A seal needs a reason |
| a `Host` that is not loopback | 403 | `forbidden_host` | Forbidden host |
| cross-origin or no `Origin`, a missing or wrong mutation token, not one JSON body, too large (Task 2) | 403, 403, 415, 413 | `forbidden_origin`, `forbidden_token`, `not_json`, `too_large` | Cross-origin request refused; Console token refused; JSON only; Request too large |
| `ErrNotFound` | 404 | `not_found` | Not found |
| `ErrConflict` | 409 | `conflict` | the error's own sentence |
| `ErrBudgetExhausted` | 409 | `budget_exhausted` | Today's budget is spent |
| `ErrUnavailable` (a dependency failed) | 502 | `unavailable` | the dependency's sentence: "Tetragon did not answer" |
| `ErrNotConfigured` | 503 | `not_configured` | the heading of section 2; `detail` says what to set |

- Every request that changes something needs an `Origin` equal to the console's own loopback origin and the run's mutation token in `Ometsuke-Token` (controller ruling; a request without `Origin` is refused). The token is in no page or answer: Ometsuke prints it once to standard error as `Open the console: http://<listen>/#k=<token>`, and the console reads `k` from the fragment, strips it from the address, checks it with `checkSession` and keeps it in session and local storage only on 204, so a link with another token, which any page can open, replaces nothing and the page says "Open the link Ometsuke printed when it started." (Task 4, from Task 2's re-review); without a token, or on `forbidden_token`, the console says the same sentence (fix round 1 of Task 2). `api/openapi.yaml` is generated from its sources in `api/openapi/`, one file per area: an operation of a task goes into its area's file.
- A POST answers 204 with no body unless a schema is named. Bodies are JSON objects; unknown properties, a name in another case, or one given twice are refused (400; `httpapi/body.go`).
- Times are RFC 3339 in UTC. Counts are integers; the server formats a count only inside a sentence.
- Event text inside a view (a command, a policy name, a container name) is sent unchanged; the console prints it through `printable()`.
- A `to` is always a path of the console that the server built from an ID with `url.PathEscape`; nothing a model or an event wrote becomes a `to`.

## 2. Pages without a mockup

They use existing components and tokens only, and are not in `web/visual/screens.ts`.

**Not configured** (`NotAvailable`, Task 2): the page's header, then the panel of the web plan's reference section 5 with the `label` "Not configured", the `Problem.title` as the heading, the `Problem.detail` as the paragraph and the link "Open the ledger". The words the server sends:

| When | `title` | `detail` |
|---|---|---|
| Policies, Health, the agent's filter; no agent and no recording | Not connected to Tetragon | Start Ometsuke with `-tetragon unix:///var/run/tetragon/tetragon.sock`, or connect from the first run screen. Nothing is enforced from here until then. |
| The same, while replaying | This instance replays a recording | A recording has no kernel behind it, so there is nothing to list, load, switch or measure. Start Ometsuke with `-tetragon` instead of `-replay`. |
| Asking the model a question, no key | No language model is configured | Set `ANTHROPIC_API_KEY` in the environment, or in the file named by `-config`, and start Ometsuke again. The route and the entries are complete without it. |

Decisions, Decision graphs, Audit log and Settings always answer: without a judge a judged step reads "Not judged" and the case goes to a person; without graphs the list is empty.

**Load a policy** (`/policies/load`, and `/policies/load?name=<name>` for a kept copy; Task 11): the frame of `ConfirmEnforce` (`Shell variant="dialog"`, the 680px panel, a watching `PolicyBlock`), the title "Load a policy in watch mode", the sentence "In watch mode the kernel only counts what the policy would have done. Nothing is refused or killed."; a mono `TextArea` of 14 rows labelled "TracingPolicy, as YAML" (read-only when `name` is given); the outline button "Check it against the schema", whose answer is a `Notice` listing each problem as `path: message`, or the line "It matches the Tetragon 1.8.0 schema."; the field "Reason, kept in the audit log"; the primary button "Seal and load" with the 可 seal; the outline link "Cancel" to `/policies`; "Sealed as {operator}". A failing check or an empty reason follows `useSeal`. On success it goes to `/policies/<name>`.

**Return to watching** (`/policies/<name>/watch`; Task 11): the same frame, title "Return {name} to watching", sentence "From the moment you seal this, the kernel stops refusing and killing for this policy and only counts.", the reason field, the name typed to confirm exactly as in `SealedSwitch`, the primary "Seal and watch", the link "Keep enforcing".

## 3. Shared schemas

```yaml
Tone: {type: string, enum: [danger, warning, info, live, success, muted]}
SentencePart:   # one part of a sentence; `kind` says which fields are set
  required: [kind, text]
  properties:
    kind: {enum: [text, strong, code, tone, at, link, ref]}
    text: string            # the words; for `at` they hold "{at}"; for `ref` the empty string
    tone: Tone              # tone, at
    at: date-time           # at
    to: string              # link
    code: boolean           # link drawn in the mono face
    ref: integer            # ref: the number of an evidence row
Sentence: {type: array, items: SentencePart}
Reading: {required: [text, tone], properties: {text: string, tone: Tone}}
```

`web/src/api/http/sentence.ts` exports `toSentence(parts: S['SentencePart'][]): Sentence`: `text` → the string, `strong` → `{strong}`, `code` → `{code}`, `tone` → `{tone, text}`, `at` → `{at, text, tone?}`, `link` → `{link: text, to, code?}`, `ref` → `{ref}`; an unknown kind → its `text`.

## 4. Operations

Wire schema names are the view's name; fields are the view model's in snake_case unless noted. "nc" marks the operations that can answer `not_configured`.

| Operation | Path | Answers | Client method | Task |
|---|---|---|---|---|
| `getAgent` | GET `/api/v1/agent` | `Agent {state: none\|connecting\|connected\|reconnecting\|replay, socket, since?: date-time, filter, problem?}` | `agent.filter()` returns `filter`; `not_configured` when `state` is not `connected` (the mapper raises it) | 4 |
| `connectAgent` | POST `/api/v1/agent/connect` `{socket}` | 204; 400; 409 while replaying or when `-tetragon` set the socket; 502 with what is wrong | `agent.connect(socket)` | 4 |
| `checkSession` | POST `/api/v1/session` `{}` | 204 when the token is this run's; 403 `forbidden_token` otherwise; changes nothing | `captureToken` before it keeps a link's token | 4 |
| `getStatus` | GET `/api/v1/status` | `Status {host?, tetragon?: Reading, lost?: Reading, enforcing?, budget?, waiting?: integer}` | `status.instruments()` | 6, 10, 16 |
| `getHealth` nc | GET `/api/v1/health` | `Health` = `HealthView` | `health.report()` | 6 |
| `getHealthOverview` | GET `/api/v1/health/overview` | `{clause: Sentence}` | `health.overview()` | 6 |
| `listAudit` | GET `/api/v1/audit` | `{rows: AuditRow[]}`, newest first, at most 500; `AuditRow` adds `id: integer`, `reason_source: written\|draft-accepted\|draft-edited\|machine` | `audit.entries()` | 7 |
| `exportAudit` | GET `/api/v1/audit/export` | `application/x-ndjson`, every record oldest first, `Content-Disposition: attachment; filename="ometsuke-audit.jsonl"` | the page's link | 7 |
| `listPolicies` nc | GET `/api/v1/policies` | `Policies` = `PoliciesView` | `policies.list()` | 11 |
| `getPoliciesOverview` nc | GET `/api/v1/policies/overview` | `PoliciesOverview` | `policies.overview()` | 11 |
| `getPolicy` nc | GET `/api/v1/policies/{name}` | `Policy` = `PolicyView`; 404 | `policies.policy(name)` | 11 |
| `getEnforcePreview` nc | GET `/api/v1/policies/{name}/enforce` | `Enforce` = `EnforceView`; 404 | `policies.enforcePreview(name)` | 11 |
| `enforcePolicy` nc | POST `/api/v1/policies/{name}/enforce` `{reason, confirm}` | 204; 400; 404; 409 when the proof is incomplete; 502 when Tetragon refuses | `policies.switchToEnforce(name, reason)` sends `confirm: name` | 11 |
| `watchPolicy` nc | POST `/api/v1/policies/{name}/watch` `{reason, confirm}` | as above | `policies.returnToWatching(name, reason)` (new) | 11 |
| `validatePolicy` | POST `/api/v1/policies/validate` `{text}` | `{name, problems: [{path, message}]}`; works without an agent | `policies.validate(text)` (new) | 11 |
| `loadPolicy` nc | POST `/api/v1/policies/load` `{text, reason}` | `{name}`; 400 with the problems in `detail`; 409 when a different text is kept under that name and is loaded | `policies.load(text, reason)` (new) | 11 |
| `getGraphs` | GET `/api/v1/graphs?graph=` | `Graphs` = `GraphsView` of the named graph, or of the first by name; each `GraphTab` adds `to`; 404 for an unknown name | `graphs.view(graph?)` | 18 |
| `listDecisions` | GET `/api/v1/decisions` | `Decisions` = `DecisionsView` | `desk.list()` | 18 |
| `getDeskOverview` | GET `/api/v1/decisions/overview` | `DeskOverview` | `desk.overview()` | 18 |
| `getCase` | GET `/api/v1/decisions/{id}` | `Case` = `CaseView`; 404 | `desk.case(id)` | 18 |
| `sealCase` | POST `/api/v1/decisions/{id}/seal` `{verdict: approved\|rejected, reason}` | 204; 400; 404; 409 when already sealed | `desk.seal(id, verdict, reason)` | 18 |
| `askCase` | POST `/api/v1/decisions/{id}/questions` `{question}` | `CaseAnswer`; 400 over 500 characters; 409 `budget_exhausted`; 503 `not_configured` | `desk.ask(id, question)` | 18 |
| `getEntryInsight` | GET `/api/v1/entries/{id}/insight` | `EntryInsight`, `{}` when there is nothing to say | `desk.forEntry(id)` | 18 |
| `getProcessInsight` | GET `/api/v1/insights/process?exec_id=` | `ProcessInsight` | `desk.forProcess(execId)` | 18 |
| `getSettings` | GET `/api/v1/settings` | `Settings` = `SettingsView` | `settings.read()` | 20 |

`CaseStep` on the wire is one object: `{kind, question, note, answer?, probability?, low?, high?, target?}`; the mapper builds the union (`probability` set → the judged variant; `target` set → the action; else `answer`). The MCP tools of Task 19 return these same schemas.

## 5. Words

One table per use case; each is one function in that package's `words.go`, tested word for word. Counts inside a sentence use thousands separators (`6,180`); a duration reads as its largest unit ("7 days", "3 hours", "12 minutes").

**Top bar** (`Status`). `tetragon`: connected → "{version without a leading v} connected", `success`; reconnecting or connecting → "reconnecting", `warning`; replay → "replaying a recording", `info`; none → "not connected", `danger`. `lost`: the events lost since Ometsuke connected, `success` at 0, else `warning`; absent while replaying. `enforcing`: "{k} of {n} policies"; absent without an agent. `budget`: "{p}% of today's cap"; "not configured" when neither a judge nor the model has a key. `waiting`: the cases waiting.

**Health.** Summary, first match: not connected → the not-configured answer; reconnecting → "Tetragon is not answering at {socket}. Ometsuke is trying again; what you see ends at {last entry, clock}."; lost > 0 → "Tetragon is connected. " + `at`-part "{n} events were lost, the last at {at}" in `warning` + ". What you see for that time is incomplete."; else "Tetragon is connected and keeping up. No event was lost since it connected." When the metrics address is not set, one more `text` part: " Loss inside Tetragon is not measured: its metrics server is off. Set metrics-server in Tetragon and start Ometsuke with -tetragon-metrics." The overview's clause is `tone success` "None were lost." or `tone warning` "{n} were lost."; without an agent it is empty.

| Stage | `what` | `load` | `lost` | Listed |
|---|---|---|---|---|
| Kernel ring buffer | Programs in the kernel write here. When it is full the event is dropped. | "{received} received" | ring buffer lost + missed | with metrics |
| Agent queue | Tetragon reads the buffer into its own queue. | "{received} received" | queue lost | with metrics |
| Missing process data | An event waits briefly for the details of its process, then goes out without them. | "{n} sent incomplete" | 0 | with metrics |
| Stream to Ometsuke | Each listener has a queue. A slow listener loses events without slowing the kernel. | "{n} events received" | overflowed + the stream's rate-limit drops | with metrics |
| Ometsuke ledger | Written to the local database. | "{n} in 15 minutes" | events Ometsuke could not map or store | always |

A stage's tone is `warning` when it lost any, else `success`; `lost.at` is the time of the sample that first showed the newest loss. The kernel line is "Linux {release}, {arch}, BTF present|BTF missing", or "The kernel was not read on this system" off Linux. A probe row is `{name: the words of Task 6's table or the probe's own name, note, state: available|missing|unknown, tone: success|danger|info}`. Agent rows: "Process cache" "{size} of {capacity}, {evictions} evictions" (mono, with metrics); "Event filter" the expression or "none" (mono); "Policies kept by" "Ometsuke, loaded again in watch mode after a restart". The notice is the fixture's, word for word.

**Policies.** Standing, first match: no status and never loaded → `unproven`; state load error or error → `not loaded`; state partly enabled, or any hook not loaded → `partly attached`; enabled and mode enforce → `enforcing`; enabled → `watching`; else the state's own word. Summary: "No policy is known to this host." for none, else "{N as a word up to twelve} policy/policies is/are known to this host. " then, joined by commas and a final "and", the non-zero of "{k} enforce(s)" (strong), "{k} watch(es)", "{k} is/are only partly attached", "{k} failed to load", "{k} has/have never been loaded". `what`: the annotation `ometsuke.io/description`, else `policy.Describe`. `hooks`: "{k} of {n}", or "not loaded yet". `hook_note`: one hook → its name; all attached → "all attached"; a hook not found → "{hook} is not in this kernel"; a load error → "load failed: {error, 120 characters}"; unproven → "never ran on a kernel". `did`, since it loaded: enforcing → "Killed {signal} processes" and "refused {override} operations" for the non-zero ones, else "Nothing yet"; watching with held-back actions → "Would have killed {monitor_signal}, refused {monitor_override}"; with only `post` → "{post} entries, no actions"; not loaded → "Nothing, it never ran". `memory`: "0", "{n} kB", "{n.n} MB". `next`: unproven → "Load it in watch mode" to `/policies/load?name=`; not loaded → "Read the error"; partly attached → "See what is not covered"; watching and `can_enforce` → "Review it for enforce"; enforcing → "Return it to watching" to `/policies/{name}/watch`; else "Open". The overview's `mode` maps `partly attached` → `partial`, `unproven` → `not loaded`; its clause is " through {n} policies".

Proof steps, in order: "The text matches the Tetragon 1.8.0 schema" ("Checked on {day}." or the first problem); "It loaded in watch mode" ("State enabled, no error." or the state and error); "Every hook attached" ("{k} of {n}. A missing hook would be a gap in coverage."); "It matched while it watched" ("{n} events; {m} actions held back." or "Not yet: nothing has matched it."); "A person sealed the switch to enforce" ("Sealed on {day} by {operator}." or "Not yet." or "Sealed on {day}; Tetragon restarted since, so it watches until it is sealed again."). `can_enforce` is true when the first three are done, the policy is watching, its mode is not watch-only and its text has an action that enforces; `why_not` is the first that fails: "Ometsuke has no copy of its text, so it cannot check it. Load it from here first.", "It has no action to enforce: it only records.", "It has not loaded in watch mode.", "{k} of {n} hooks attached: enforcing now would leave a gap.". Not having matched does not block; it is the preview's warning "It has not matched anything while it watched. You would be enforcing a policy nobody has seen work." Enforce preview: `effect` "From the moment you seal this, the kernel on {node} applies {Describe, lower-cased first letter}"; facts "Watched for" "{duration}, {k} of {n} hooks attached", "Would have acted" "{m} times", "To undo" "Return it to watching, at any time"; `warning.rows` are the distinct binaries of the `would` rows with "seen {k} times".

**Audit**, `what` / `target` / `reason`: "Connected to Tetragon" / the socket / "Asked for by {operator}" (machine); "Loaded a policy in watch mode" / name / the seal's reason (approved); "Switched a policy to enforce" / name (approved); "Returned a policy to watching" / name (approved); "Tetragon refused the switch to enforce" (or "…to load the policy", "…the return to watching", "…to load the policy again") / name / Tetragon's error, 200 characters (machine); "Loaded {n} policies again after Tetragon restarted" / "{first} and {n-1} more" / "Kept copies were reloaded in watch mode" (machine); "Returned a policy to watching after Tetragon restarted" / name / "Enforcing again needs a new seal" (machine); "Opened case {id}" / "graph {name}, revision {r}" / "Route confidence {0.00}" or "Uncertain: {why}" (machine); "Approved: {proposal}" or "Rejected: {proposal}" / the case's target / the reason (approved, rejected). `by`: "Ometsuke"; "{operator}"; "{operator}, accepting Ometsuke's draft"; "{operator}, editing Ometsuke's draft".

**Decisions.** A case's `label` is "Case {id}", its ID four digits. Step `kind`: read → "Read from the event"; judged → "Judged by {judge} {version without the judge's prefix}" (the graph screen: "Judged by {judge}"); check → "Checked by code"; action → "Proposed action" (the graph screen: "Action, needs a seal"). A read or check step answers "Yes" or "No"; a judged step that was not judged answers "Not judged" with the note "No judge named {name} is configured: set TYPESAFE_API_KEY." or "Today's budget is spent." or "The judge did not answer." Proposals: `isolate-container` → "Isolate {container}" / hop "isolate the container"; `kill-process` → "Kill pid {pid}" / "kill the process"; `review` → "Keep observing" / "keep observing". `approve_label` is always "Approve"; `seal.note` is "Sealing records your decision. This release does not carry the action out: do it yourself, then seal." `status`: `waiting`, `sealed`. Decisions summary: "{Number word or count} case(s) are waiting for your seal. In the last 7 days, {n} events reached a graph: {c} were closed by the graph alone and {p} came to a person." plus " {u} were not evaluated because the queue was full." when u > 0. Without a model: `explanation` empty, `explanation_note` "No language model is configured: set ANTHROPIC_API_KEY. The route and the entries below are complete without it.", `backing` "No explanation to check" in `info`. While it is being written: note "The explanation is still being written. Read the case again in a moment." When the model declined: "The model declined to explain these entries." `backing`: "{k} of {n} claims are backed by an entry", `success` when k = n, else `warning`. `evidence_note` and `ask.note` are the fixture's, word for word; a flagged entry adds " Entry {n} contains text that addresses a model; it was sent as data."
