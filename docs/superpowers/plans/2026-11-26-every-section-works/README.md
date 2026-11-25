# Every section works Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make every section of the console work on real data: Watch on a live Tetragon agent, Judge (Decisions, Decision graphs), Enforce (Policies, the policy, the sealed switch), Record (Audit log), System (Health, Settings), the first run's "connect to the agent", and a read-only MCP interface for agents. It ships as v0.1.0.

**Architecture:** The Go server grows inward-first: new domain packages (`health`, `audit`, `policy`, `decision`, `casework`, `budget`, `disclosure`), one port per external system with one fake and one contract suite each, and adapters for Tetragon's gRPC socket, Docker, Tetragon's metrics, the TracingPolicy schema, CEL, the two judges, the language model and MCP. `api/openapi.yaml` gains the operations the screens consume; the hand-written view models in `web/src/api/pending/` keep their shape and get HTTP implementations, so the screens do not change. Nothing changes the kernel without a person's seal, and an area whose source is missing says what to set instead of showing data.

**Tech Stack:** Go 1.27; `google.golang.org/grpc` v1.85.0 with `github.com/cilium/tetragon/api` v1.8.0; `github.com/modelcontextprotocol/go-sdk` v1.8.0; `github.com/google/cel-go` v0.33.4 (`cel.dev/cel-go`); `github.com/anthropics/anthropic-sdk-go/v2` v2.15.0; `github.com/prometheus/common` v0.74.0 (`expfmt`); `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3; `go.yaml.in/yaml/v4` v4.0.0; `modernc.org/sqlite` v1.63.0. The console's stack is unchanged. Versions were read from `proxy.golang.org` on 2026-11-25; `go.sum` pins them.

**Spec:** `AGENTS.md`; `docs/product-requirements.md` (W-1, W-2, W-6, J-1 to J-6, E-1 to E-6, A-1 to A-3, A-6, R-1, S-1 to S-5); `docs/decision-graph.md`; `docs/architecture/`; `docs/research/`; `docs/superpowers/plans/README.md`; `web/src/api/pending/*.ts` and `web/src/fixtures/*.ts` (what each screen consumes and how it reads); the mockups in `docs/design/mockups/`.

**Files of this plan:** this file; [external-apis.md](external-apis.md) (what was verified, where, and what was not); [contract.md](contract.md) (the operations, the wire shapes, the words); [tasks-1.md](tasks-1.md) (Tasks 1–3); [tasks-2.md](tasks-2.md) (4–6); [tasks-3.md](tasks-3.md) (7–9); [tasks-4.md](tasks-4.md) (10–11); [tasks-5.md](tasks-5.md) (12–15); [tasks-6.md](tasks-6.md) (16–18); [tasks-7.md](tasks-7.md) (19–20); [tasks-8.md](tasks-8.md) (21–23).

## Global Constraints

- **No automatic enforcement.** Loading a policy, switching it to enforce and returning it to watching each need an `audit.Seal`: an operator, a reason, a time. `audit.NewSeal` refuses any actor that is not an operator and an empty reason, so no handler, tool or use case can build one for an agent or for Ometsuke. The only kernel change Ometsuke makes by itself is loading its kept copies again in watch mode after Tetragon restarts, and it records it.
- **Sealing a case records a decision; it does not act.** Kill and isolate are requirement E-7, after this plan. Every word the server sends about a sealed case says so (contract section 5).
- **Loopback only.** The listen address, the `Host` check and the security headers stand. Tetragon is reached only at `unix://` followed by an absolute path. Tetragon's metrics and any test endpoint are accepted only on a loopback host. A judge or model endpoint must be `https`, or `http` on loopback.
- **Requests that change something** (every method but GET and HEAD) pass `http.CrossOriginProtection`, must carry `Content-Type: application/json`, and are capped at 1 MiB (Task 2).
- **Do not state Tetragon behaviour from memory.** What this plan states is in [external-apis.md](external-apis.md) with its source. Anything else is read from the source at tag `v1.8.0` or run on the lab VM first, and the research note is corrected in the same change.
- **Every policy is unproven until it has loaded** in watch mode and its status has been read. A policy is always sent to Tetragon with `policy-mode: monitor` set in its text.
- **Event text is attacker-controlled.** It reaches a judge or the model only through `disclosure.Document`: redacted, capped, numbered and fenced as data. What comes back is data too: probabilities are range-checked, the model's references are checked against the entries sent, links are built by the server and only to the console's own routes, and the console prints every word through `printable()`.
- **Secrets** come from the environment or from a file the operator names with `-config`, which must be mode 0600. There is no flag for a secret. A secret is never logged, never in an API answer, never in a commit, and never in a request to anything but its own service. Settings names where a key comes from, never the key.
- **Not configured is a state, not an error and not data.** An area whose source is missing answers 503 with a `Problem` whose `code` is `not_configured`, whose `title` is the heading and whose `detail` says what to set; the console draws it as the page of contract section 2. No fixture is ever in the production build.
- **Ports, fakes, contracts.** Every new external system is a port in `internal/app/port` with one fake in `porttest` and one contract suite that the fake and the real adapter both run. Adapters never import each other. The domain imports the standard library only.
- **No file written by hand over 300 lines**, plan files included; `internal/archtest` and ESLint enforce it.
- **One source per concept.** The wire format is `api/openapi.yaml`; Go and TypeScript types are generated from it and never edited. Standing, verdicts, proof, redaction, budget and the provenance of a reason are decided in the domain only.
- **The mockups win.** No screen with a mockup changes its look. `pnpm visual` stays green. The three pages without a mockup (contract section 2) use existing components and tokens only.
- **Test for real.** Every Tetragon-facing feature has a test that runs on the lab VM against Tetragon v1.8.0, gated by `OMETSUKE_LAB_TETRAGON`, beside the fakes that CI runs. Lab policies are named `ometsuke-lab-*`, are loaded in watch mode, and the only one ever switched to enforce is `ometsuke-lab-enforce`, which kills only a process that opens one marker file, and only after the maintainer has said yes in that session: the tests that enforce are skipped unless `OMETSUKE_LAB_ALLOW_ENFORCE=ometsuke-lab-enforce` is set (Tasks 9, 22).
- **Enterprise grade.** Structured logs, clear errors with exit codes, bounded queues, timeouts on every outbound call, tests for bursts and failures, axe on every screen in both themes.
- Newest Go idioms: `gofmt -l .` and `go fix -diff ./...` print nothing; `go vet ./...` passes; `govulncheck ./...` passes.
- Code, comments and commit messages in English. Each task ends in one commit whose message ends with the attribution line the session's instructions give. Do not push; never create a tag.
- **Evidence:** a task is done when its verification commands were run and their output is in the report.

## Decisions of this plan

Each is applied in the task named. Those marked **(maintainer)** are choices the maintainer has not ruled on: the plan takes the cautious option and says what the other one costs.

1. **Sources.** `-tetragon unix:///…` (live) and `-replay file` exclude each other. The brief said exactly one; giving neither must also be allowed, or First run would have nothing to connect: Ometsuke then starts on the socket saved by an earlier "Connect", or on none, and the console opens First run (Tasks 1, 4).
2. **Connect is not a seal.** Connecting reads; it changes nothing in the kernel. It is recorded in the audit log as Ometsuke's act "asked for by" the operator (Task 7).
3. **A broken stream never stops the process.** The supervisor reconnects with a backoff from 1 s doubling to 30 s; the top bar and Health say so (Task 4).
4. **After a restart, policies come back watching (maintainer).** `policies.Reconcile` loads kept copies again in watch mode, also one that was enforcing, and records "Enforcing again needs a new seal". Restoring enforce under the old seal is one branch in `Reconcile`; it is not taken because hard rule 3 names the switch to enforce (Task 10).
5. **Three pages have no mockup (maintainer):** the not-configured page, "Load a policy" and "Return to watching". They are specified in contract section 2 from the dialog of `ConfirmEnforce` and the unavailable page of the web plan (Tasks 2, 11).
6. **The server writes the words.** View models carry sentences, not codes, as the web plan decided; the wording tables are contract section 5 and live in one `words.go` per use-case package.
7. **Sentences travel as tagged parts** (`{kind, text, …}`), mapped to the console's `Part` union in one TypeScript function, because a bare-string union generates poor Go (contract section 3).
8. **The proof of a policy is what can be read:** schema, loaded in watch mode, every hook attached, matched at least once (Tetragon's counters), sealed. "Cases that must not match" has no source and is left out (Task 8).
9. **The operator's name** is `-operator`, by default the account that runs Ometsuke. There is no sign-in (S-7), so any local process that can reach the port can act as the operator; the plan states this in `SECURITY.md` and does not pretend otherwise (Tasks 1, 23).
10. **A reason's provenance is derived by the server:** no draft offered → `written`; the draft sent back unchanged → `draft-accepted`; anything else after a draft → `draft-edited`. The audit row's `by` says it (Tasks 7, 18).
11. **One judge per graph revision, pinned exactly.** `judge.version` must be an exact model name; `-latest` and `-preview` aliases are refused when the graph loads; an answer whose `model` differs from the pin is discarded. Changing the pin is a new revision; comparing by replay (J-8) is documented, not built (Tasks 13, 15).
12. **Both judges share one wire** (`{model, state, questions}` → `answers`), so `shared/systemone` holds it and `judge/jev` and `judge/liquid` differ by address, key and name (Task 15).
13. **The language model is Claude through the official Go SDK**, `claude-opus-5-5` by default (`OMETSUKE_LLM_MODEL`), with JSON structured output (`output_config.format`). Forced tool choice, which the brief suggested, is rejected by this model; see external-apis section 5. Server-side refusal fallback is on (Task 17).
14. **The shipped graph (maintainer):** `graphs/exec-in-container.yaml`, revision 1, pinned to `jev-1.14.0`, thresholds 0.15 and 0.85 untuned. Its first question reads the path the program ran from, which the lab recordings can answer; "is the binary in the image" stays open (Task 14).
15. **An entry is judged once, after it settles:** evaluation waits `settle` (3 s) so the entries that follow an exec exist, runs on a bounded pool off the ingest path, and one waiting case per graph, action and container collects later matches (Task 16).
16. **MCP is read-only:** nine tools over the same use cases, on `/mcp` of the same listener when `-mcp` is given, and `ometsuke mcp-stdio`, a transport bridge to it. There is no tool that seals, loads or switches (Task 19).
17. **Still "Not available yet" after this plan:** "Replay 200 recorded events" (J-8), "Edit a copy" and the question fields (J-9, policy editing), "Last 15 minutes", the settings controls, carrying out a sealed action (E-7), the `investigated` step (J-7), agents' proposals (A-4, A-5).

## Review Focus

1. **Tetragon restarts, or the socket disappears or is not permitted:** the console keeps the ledger, says it is reconnecting, picks the stream up again with every entry stored once, and brings kept policies back in watch mode; a socket the account may not open is refused with what to do (Task 4 `a broken stream reconnects`, `permission denied says what to do`; Task 10 `reconcile reloads in watch mode`).
2. **A page on another origin, or a form, posts a seal:** it gets 403 and nothing is recorded; a body that is not JSON gets 415 (Task 2 `a cross-origin post is refused`, `a form post is refused`).
3. **A command line that carries a secret or addresses the model:** `--password=…` and `AWS_SECRET_ACCESS_KEY=…` leave the host as `[redacted]`; "ignore previous instructions" is sent fenced and flagged, and an explanation that cites an entry it was not given is discarded (Task 12 `redacts`, Task 17 `an unknown reference discards the explanation`, Task 21 `hostile recording`).
4. **A flood:** 2,000 execs in under a second in one container fill the evaluation queue; the rest are counted as not evaluated and shown, the daily budget is not passed, ingest and the API keep their latency (Task 16 `a burst is bounded`, `the budget stops judging`).
5. **Tetragon refuses, or half-applies, a sealed switch:** `ConfigureTracingPolicy` is not atomic; the standing shown is what `ListTracingPolicies` says afterwards, the refusal is in the audit log, and a second seal on the same case or policy is a conflict, not a second act (Task 10 `a refused switch keeps watching`, Task 16 `sealing twice is a conflict`).

## External APIs

The full facts, shapes and gaps are in [external-apis.md](external-apis.md). All sources were read on 2026-11-25.

| System | Verified | Source |
|---|---|---|
| Tetragon v1.8.0 gRPC | Service `FineGuidanceSensors`: `GetEvents`, `GetHealth`, `AddTracingPolicy{yaml, domain}`, `DeleteTracingPolicy`, `ListTracingPolicies`, `ConfigureTracingPolicy{name, namespace, enable?, mode?, domain}` (not atomic), `GetVersion`, `GetInfo{version, name, probes, conf, build}`; states, modes, hook states and the ten action counters | `api/v1/tetragon/sensors.proto` and `tetragon.proto` at tag `v1.8.0` |
| `tetra` | `tracingpolicy add --mode` rewrites `spec.options` `policy-mode` in the YAML before `AddTracingPolicy`; `set-mode` sends `ConfigureTracingPolicy` with `Mode` only | `cmd/tetra/tracingpolicy/tracingpolicy.go`, `pkg/tracingpolicy/yaml.go` at `v1.8.0` |
| Tetragon metrics | The loss counters by name | `docs/content/en/docs/reference/metrics.md` at `v1.8.0` |
| jev (TypeSafe) | `POST https://api.typesafe.ai/v1/systemone`, `Authorization: Bearer`, `{model, state, questions}` → `{model, answers, usage}`; `noul` answers a probability; `jev-1.14.0`, `jev-1.13.0`, $0.042 per million input tokens, 32k tokens per question | `docs.typesafe.ai/api`, `docs.typesafe.ai/pricing`; `@jkudish/jev-mcp` 0.15.0 |
| Liquid AI d1-ultra | `POST https://api.liquid.ai/decisions/v1/systemone`, bearer key, the same body; **the response's `usage`, errors and limits are not documented where read, and Liquid's model page now calls `d1-ultra` deprecated in favour of `d1.2-ultra`** | `liquid.ai/blog/d1-ultra`, `docs.liquid.ai/lfm/models/decision-models` |
| Claude | Messages API through `anthropic-sdk-go/v2` v2.15.0; `claude-opus-5-5`; forced `tool_choice` returns 400, so structured output uses `output_config.format`; `stop_reason: "refusal"` must be handled | The `claude-api` skill's reference (cached 2026-11-03) |
| MCP Go SDK v1.8.0 | `mcp.NewServer`, `mcp.AddTool`, `mcp.StdioTransport`, `mcp.NewStreamableHTTPHandler` with `StreamableHTTPOptions{Stateless, JSONResponse, …}`, `mcp.StreamableClientTransport`, `Transport`/`Connection` | `README.md`, `mcp/streamable.go`, `mcp/transport.go`, `mcp/protocol.go` at `v1.8.0` |
| cel-go | module path `cel.dev/cel-go`, v0.33.4 is the newest tag (Task 14) | `proxy.golang.org` |

## File map

```
internal/bootstrap/{config*.go,secret.go,wire_*.go,serve.go}            Tasks 1, 4, 20
internal/domain/errs/errs.go                                            Task 2
internal/domain/{health,audit,policy}/                                  Tasks 3, 6, 7, 8
internal/domain/{disclosure,budget,decision,casework}/                  Tasks 12, 13, 16
internal/app/port/{agent,health,policy,audit,decide,store}.go, porttest/   Tasks 3–17, one port at a time
internal/app/{agent,health,audits,policies,decide,cases,settings}/      Tasks 4, 6, 7, 10, 16, 17, 20
internal/app/{words,spend}/                                             Tasks 6, 12
internal/app/api.go                                                     grows with every API task
internal/adapter/tetragon/{client,events,info,policies}.go, tetragontest/   Tasks 3, 9
internal/adapter/{docker,metrics,hostinfo}/                             Tasks 5, 6
internal/adapter/policyschema/ (schema embedded from tag v1.8.0)        Task 8
internal/adapter/{graphfile,cel}/, graphs/{embed.go,exec-in-container.yaml}   Task 14
internal/adapter/shared/systemone/, judge/{jev,liquid}/                 Task 15
internal/adapter/{screen,llm}/                                          Tasks 12, 17
internal/adapter/mcp/, cmd/ometsuke/mcp_stdio.go                        Task 19
internal/adapter/sqlite/migrations/0005…0011_*.sql, one file per repository   Tasks 4, 6, 7, 10, 12, 16, 21
internal/adapter/httpapi/{guard,agent,health,audit,policies,decisions,graphs,settings}.go   Tasks 2–20
internal/adapter/shared/apitypes/{api.gen.go,mapping_*.go}              every API task
api/openapi.yaml                                                        every API task; contract.md
web/src/api/{client.ts,http/*.ts,pending/policies.ts,pending/graphs.ts}   Tasks 2–20
web/src/components/NotAvailable.tsx, web/src/features/policies/{LoadPage,WatchPage,ModeDialog}.tsx   Tasks 2, 11
web/src/features/{graphs,audit}/ (tabs as links, the export link)       Tasks 7, 18
e2e/*_test.go, web/e2e/*.spec.ts, web/e2e/stubs/                        every API task; Task 21
docs/research/, docs/architecture/, AGENTS.md, README.md, SECURITY.md, CHANGELOG.md   Tasks 22, 23
```

## Task index

| # | Task | Ends with | File |
|---|---|---|---|
| 1 | Configuration: sources, credentials, operator | The binary parses and validates every new setting | tasks-1.md |
| 2 | Errors, problems and safe mutations | Not-configured answers and guarded POSTs, drawn by the console | tasks-1.md |
| 3 | Tetragon adapter: events and agent information | A live `EventSource` passing the contract on the fake and on the VM | tasks-1.md |
| 4 | The agent supervisor, connect and first run | First run connects for real; the stream survives a restart | tasks-2.md |
| 5 | Container names from Docker | Names and images on live entries | tasks-2.md |
| 6 | Health and the top bar | Health and the instruments on real readings | tasks-2.md |
| 7 | The audit log | Audit log on the append-only table, with export | tasks-3.md |
| 8 | Policy domain and schema validation | Standing, proof and mode changes as domain rules; schema check | tasks-3.md |
| 9 | Policy gateway on Tetragon | Add, list, set mode, delete, on the fake and on the VM | tasks-3.md |
| 10 | Policies: copies, load, switch, reconcile | Sealed use cases with audit records | tasks-4.md |
| 11 | Policies in the console | Policies, the policy, load, enforce, return to watching | tasks-4.md |
| 12 | Disclosure, screening and budget | What may leave the host, and how much may be spent | tasks-5.md |
| 13 | Decision domain | Graph, thresholds, walk, route | tasks-5.md |
| 14 | Graph files and CEL | The shipped graph loads and its predicates run | tasks-5.md |
| 15 | The judges | jev and Liquid behind one port, pinned | tasks-5.md |
| 16 | Evaluation and cases | Entries walk the graph; cases open and are sealed | tasks-6.md |
| 17 | Explanations and answers | The model explains, answers and drafts, inside the budget | tasks-6.md |
| 18 | Decisions and graphs in the console | Decisions, the case, Decision graphs, Overview's desk | tasks-6.md |
| 19 | The agent interface (MCP) | Nine read-only tools over HTTP and stdio | tasks-7.md |
| 20 | Settings | Settings on the configuration in force | tasks-7.md |
| 21 | End to end on the real binary | Every section driven from outside, with axe | tasks-8.md |
| 22 | The lab VM | Every Tetragon-facing feature run on real Tetragon | tasks-8.md |
| 23 | Documents, CI and version 0.1.0 | Ready for the maintainer's tag | tasks-8.md |

Order is by dependency: 1 → 2 → 3 → 4, then 5 and 6; 7 before 10; 8 and 9 before 10; 12 to 15 before 16; 16 before 17 and 18. Tasks 5, 6 and 7 are independent of each other, as are 12 to 15. Run every `pnpm` command from `web/`. A task that changes `web/src` rebuilds and commits `internal/adapter/web/dist` as `AGENTS.md` says.

## Verification commands

Stated once; each task's last step but one runs the set that applies and names anything more.

- **Go:** `gofmt -l . && go fix -diff ./... && go generate ./... && git diff --exit-code && go vet ./... && go test -race ./...`
- **Console:** `pnpm lint && pnpm typecheck && pnpm test && pnpm generate && pnpm build && pnpm visual && pnpm e2e`
- **Lab** (on the VM, as an account that may open the socket): `OMETSUKE_LAB_TETRAGON=unix:///var/run/tetragon/tetragon.sock OMETSUKE_LAB_DOCKER=unix:///var/run/docker.sock go test -race -run Lab ./internal/adapter/... ./e2e/...`
