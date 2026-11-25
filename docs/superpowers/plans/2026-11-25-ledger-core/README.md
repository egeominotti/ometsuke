# Ledger core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replay recorded Tetragon events into a SQLite ledger and serve it over a loopback HTTP API, with a live stream, on the clean architecture of `docs/architecture/`.

**Architecture:** Domain types and rules in `internal/domain`; use cases and ports in `internal/app`; a replay source, a SQLite store and an HTTP API as adapters; one composition root. Every port has one shared fake and a contract suite the real adapter also passes. Architecture tests enforce the dependency rule and the 300-line limit.

**Tech Stack:** Go 1.27; `github.com/cilium/tetragon/api` v1.8.0; `google.golang.org/protobuf`; `modernc.org/sqlite`; `oapi-codegen` v2 run as a Go tool; standard `net/http`, `log/slog`, `iter`.

**Spec:** `docs/product-requirements.md`, `docs/architecture/` (all six files), `AGENTS.md`.

**Files of this plan:** this file (constraints, review focus, file map); [tasks-1.md](tasks-1.md) (Tasks 1–4); [tasks-2.md](tasks-2.md) (Tasks 5–8); [tasks-3.md](tasks-3.md) (Tasks 9–12); [tasks-4.md](tasks-4.md) (Task 13); [fixture.md](fixture.md) (the recorded events, verbatim).

## Global Constraints

- Module path `github.com/egeominotti/ometsuke`; `go 1.27`.
- No hand-written file longer than 300 lines, code, tests and documents alike. Generated Go files carry `// Code generated ... DO NOT EDIT.` and are exempt.
- `internal/domain/...` imports only the standard library and other `internal/domain/...` packages. `internal/app/...` imports only the standard library, `internal/domain/...` and other `internal/app/...` packages. A package under `internal/adapter/` imports no other adapter except packages under `internal/adapter/shared/`. These rules apply to test files too.
- No package outside `internal/adapter/` and `internal/bootstrap` imports a third-party module.
- Processes are keyed by exec ID, never by PID.
- The listen address must be loopback; the default is `127.0.0.1:7070`.
- Event text (binaries, arguments, paths) is passed through unchanged as data; nothing in this plan interprets it.
- Every port's fake lives in `internal/app/port/porttest`, and every use case's fake in `internal/app/apptest`; no test defines its own fake of either.
- Code, comments, identifiers and commit messages in English. Each task ends in one commit; commit messages end with the attribution line the session's instructions give. Do not push.
- If a third-party tool or module named here fails to install or build, stop and report; do not replace it or hand-write what it should generate.

## Review Focus

1. **A replay file with a malformed line, or a field from a newer Tetragon:** the line is skipped and counted, the replay goes on (Task 6, `TestReplaySkipsBadLines` and `TestReplayIgnoresUnknownFields`).
2. **The same event stored twice** (a reconnect, or a replay into an existing data directory): one row (Task 4 contract, `AddIgnoresDuplicates`; Task 12 replays twice into one directory).
3. **An exit with no exec seen** (a process older than Tetragon or than this database): a process record with its exit set; lineage stops cleanly at it (Task 3, `TestMergeExitBeforeExec`; Task 4 contract, `UpsertExitFirst`).
4. **Command lines carrying newlines, quotes or markup:** they reach the API and the stream as exact strings, one SSE data line per event (Task 11, `TestStreamKeepsArgumentsExact`).
5. **A viewer that stops reading the stream:** it is dropped and told to reset; ingest never blocks on it (Task 8, `TestOverflowDropsOnlySlowSubscriber`; Task 11, `TestStreamSendsResetWhenDropped`).

## File map

```
go.mod, go.sum                                   Task 1, grown by later tasks
internal/archtest/deps_test.go, length_test.go   Task 1
internal/domain/errs/errs.go                     Task 2
internal/domain/ledger/                          Tasks 2–3
  kind.go entry.go severity.go process.go lineage.go query.go detail.go (+ _test.go each)
internal/app/port/{events,store}.go              Task 4
internal/app/port/porttest/                      Task 4 (+ sources in Task 9)
  entries.go store.go store_contract.go containers.go publisher.go sources.go
testdata/recordings/checkout-attack.jsonl        Task 5 (verbatim from fixture.md)
testdata/recordings/checkout-attack.jsonl.containers.json
internal/adapter/shared/tetragonmap/{entry,args,gaps}.go + entry_test.go   Task 5
internal/adapter/replay/replay.go + replay_test.go                         Task 6
internal/adapter/sqlite/{store,entries,processes,containers}.go, migrations/0001_ledger.sql + store_test.go   Task 7
internal/app/live/hub.go + hub_test.go           Task 8
internal/app/ingest/ingest.go + ingest_test.go   Task 9
internal/app/view/view.go + view_test.go         Task 10
internal/app/api.go                              Task 10
internal/app/apptest/{viewer,feed}.go            Task 10: shared fakes of the use cases, for the driving adapters' tests
api/openapi.yaml, api/oapi-codegen.yaml          Task 11
internal/adapter/shared/apitypes/{generate.go,mapping.go,cursor.go,api.gen.go} + tests   Task 11
internal/adapter/httpapi/{server,errors,stream}.go + server_test.go, stream_test.go       Task 11
internal/bootstrap/{config,serve}.go + config_test.go, serve_test.go   Task 12
cmd/ometsuke/main.go                             Task 12
e2e/binary_test.go                               Task 12: end-to-end tests of the built binary, from outside, over HTTP
.github/workflows/{ci,release}.yml, .github/dependabot.yml   Task 13
```

## Task index

| # | Task | File |
|---|---|---|
| 1 | Module skeleton and architecture tests | tasks-1.md |
| 2 | Domain: entries and severity | tasks-1.md |
| 3 | Domain: processes, lineage, tree, queries | tasks-1.md |
| 4 | Ports, fakes and the store contract | tasks-1.md |
| 5 | Recorded events and the Tetragon mapper | tasks-2.md |
| 6 | Replay source | tasks-2.md |
| 7 | SQLite store | tasks-2.md |
| 8 | Live hub | tasks-2.md |
| 9 | Ingest | tasks-3.md |
| 10 | View and the driving interfaces | tasks-3.md |
| 11 | Wire contract and HTTP API | tasks-3.md |
| 12 | Composition root, binary, end-to-end tests | tasks-3.md |
| 13 | Continuous integration and delivery | tasks-4.md |
