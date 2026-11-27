# Console runtime review

This review follows the 24 route definitions in the console, including the fallback route, through the HTTP API and the Go services. The baseline is `8073d4d`. Runtime checks use synthetic observations, loopback provider fixtures, or monitor-only lab scenarios. [Route definitions](../../web/src/app/routes.tsx)

## Coverage

| Console area | Algorithms and behavior examined | Verification |
|---|---|---|
| Overview, First run | Initial ledger snapshot, SSE subscription, reconnect and redirect when the first observation arrives | Delayed-stream Chromium test on a live fixture, overview and onboarding suites |
| Events and event detail | Cursor ordering, timestamp ties, process merging during ingest, filtering and bounded lineage | SQLite query plan, store contracts, binary pagination test and ledger benchmarks |
| Process tree | Container-prefix resolution, ordered and bounded forest, live inventory, process-to-case lookup | Store contracts, case selection and Chromium tree checks |
| Alert | Correlation, duplicate observations, delivery revisions, channel scheduling and retry after receiver failure | Worker clock tests, binary alert lifecycle, three local Compose receivers |
| Threat signals and Assistant | Correlation inputs, evidence selection, local drafts and numbered citations | Application and binary tests with synthetic observations and local provider fixtures |
| Decisions, case detail and Decision graphs | Case evidence joins and tie-breaking, CEL reads, replay and bounded decision queue | Fake and SQLite store contracts, graph and case replay tests, production queue burst test |
| Policies, policy detail, Load, Watch and Enforce dialogs | Reconciliation by load identity, watched observations, permissions and seals | Policy lifecycle, verification and browser suites |
| Protection mode and Autonomous investigation | Profile revisions, approval scope, exact target matching and review | Application and binary tests with controlled agent and model fixtures |
| Firewall | Workload generations, rolling evidence, dropped counters and shutdown during a drain | Cancellation at the drain boundary, retained-history tests and monitor-only lab |
| Health and Audit log | Source state, unavailable measurements, record ordering and bounded history | Health and audit application, HTTP and browser suites |
| Settings, Model providers and Model usage | Session ownership, configuration revisions, token provenance and daily budget accumulation | Provider protocol fixtures, budget store contract and binary usage checks |
| Shared navigation and unknown routes | Contextual help, operator session refresh, theme changes and fallback navigation | Browser tests, visual comparisons and accessibility checks |
| Development stack | Startup exit status, readiness across ingress and gateway, receiver initialization and restart | Isolated Compose project with synthetic events |

## Reproduced defects

- **Onboarding and process tree.** An initial snapshot could be empty when the first events arrived before the SSE subscription opened. In the browser reproducer the API already held 53 entries. Opening the subscription now refreshes active snapshot queries. The tree also reconciles on reconnect. [Browser regression](../../web/e2e/first-run.spec.ts)
- **Live views under load.** A slow snapshot response could also hide an event received after the subscription opened. Invalidation now schedules a follow-up read when an event overlaps an in-flight request. In the sustained-feed test, a snapshot taking 1.5 seconds catches up with 30 events arriving 400 ms apart. [Live query tests](../../web/src/api/hooks/useStaleOn.test.tsx)
- **Operator access.** A theme change in another tab caused two session requests when the Alert page and contextual help were both open. Session invalidation now belongs to the query cache's provider. The browser issued zero session requests for a theme change and one for a changed token. [Session handling](../../web/src/api/session.ts)
- **Alert workers.** Three disabled channels opened 30 read transactions over ten seconds of simulated idle time. Each worker now sleeps after its initial state check and wakes on a committed configuration change. The regression measures zero further reads while disabled. [Worker regression](../../internal/app/alerts/idle_test.go)
- **Process investigations.** A process with 514 events triggered 514 separate citation lookups. One SQLite join now selects the newest associated case by opening time and case ID, including sealed cases. [Case regression](../../internal/app/cases/process_insight_test.go)
- **Decision graphs.** Read steps could request an evidence window because a string or field name resembled a stored input. The matcher and evaluator now use variable references from the compiled CEL tree, respecting locally bound iterators. Event-only conditions can complete when window data is unavailable. [Predicate regressions](../../internal/adapter/cel/inputs_test.go)
- **Firewall telemetry.** Cancellation between consuming kernel counters and saving their history lost the last sample. The worker gives an already consumed sample a bounded write during shutdown. A new service instance can read the three attempts and two lost records from the regression. [Shutdown regression](../../internal/app/egresscontrol/evidence_test.go)
- **Model accounting.** An explicit provider report of zero input and zero output tokens used to fall back to the maximum output allowance. Reported zeroes now survive accounting, and missing input and output are handled independently. The daily counter also saturates at the representable maximum and reads overflowed totals from older SQLite databases. [Protocol regression](../../internal/adapter/llm/openai_wire_test.go) · [Binary regression](../../e2e/model_usage_test.go)
- **Development startup.** Successful delivery inside the simulator could hide an ingress process that had already exited. Startup now checks the ingress TCP listener and Unix socket. With Compose 2.26.1 and Docker API 1.43, the three services together performed 22.3 health probes per minute, down from 58.5. With the image already built, startup took 21 seconds with empty volumes and 20 seconds with the existing volumes. [Compose configuration](../../compose.dev.yaml)

## Ledger measurements

The Debian lab VM ran the same benchmark harness twice. A Go build overlay supplied the baseline versions of `internal/adapter/sqlite/entries.go` and `processes.go` for the first run. Each timing is the median of seven runs of 50 operations. The database contains 300,000 synthetic entries. Five consecutive entries share a timestamp. The process benchmark starts each run with its processes already present. [Benchmark source](../../internal/adapter/sqlite/ledger_bench_test.go)

| Operation | Baseline | Revised |
|---|---:|---:|
| Read 100 entries near the newest end | 0.313 ms | 0.257 ms |
| Read 100 entries halfway through the ledger | 5.668 ms | 0.274 ms |
| Read 100 entries after passing 299,000 entries | 11.007 ms | 0.274 ms |
| Merge 500 observations covering five processes | 4.010 ms | 0.097 ms |
| Merge 500 observations covering 500 processes | 4.192 ms | 4.148 ms |

SQLite now seeks to the cursor in the timestamp and ID index. Process ingest folds observations in arrival order and writes each process once per batch. The all-distinct workload serves as a control for the grouping overhead.

```sh
go test -run '^$' -bench '^(BenchmarkLedgerPageDepth|BenchmarkProcessObservationBatch)$' \
  -benchtime=50x -count=7 ./internal/adapter/sqlite
```

## Initial verification

On the Debian lab guest, 63 Go packages passed with the race detector. A separate WAL test ingested 300,000 entries. Bun ran 785 frontend unit tests. Playwright passed 195 visual checks and 152 Chromium end-to-end tests. The optional browser scenario using a live local Qwen model was skipped.

Five monitor-only checks passed against the guest's Tetragon agent. They covered agent health, live events, workload egress, container replacement, and alert delivery with the console closed.

## Concurrency follow-up

| Scenario | Failure observed | Behavior after the change |
|---|---|---|
| Four simultaneous audit exports paused at the destination | A separate read of the audit log timed out because all four SQLite readers were pinned. | A download captures the highest immutable record ID, reads pages of 128 rows, and writes each page after releasing its reader. All four downloads kept the original 521 records while the dashboard could read two later records. |
| An independent nested snapshot requested by each of four occupied readers | All four callers waited on their own pool until cancelled. The reproduction used the storage interface directly. | Acquiring a reader uses the caller's deadline or a five-second fallback. Saturation without a caller deadline returns a retryable availability error. Active transactions keep the caller's original context. |
| A provider save waiting for SQLite | An independent settings read and an already-cancelled second save both remained queued behind the first save. | Readers see the last applied revision throughout disk and database I/O. Cancellation releases queued save requests. |
| A notification acknowledged as the daemon shuts down | A local SMTP receiver accepted an email, but after restart its receipt still showed pending with zero attempts. | An interrupted write gets up to two seconds to record the positive acknowledgement. An edit waiting on delivery, or a firewall operation queued behind I/O, can exit on cancellation. |
| A health sample or status request completes after a reconnect | A delayed scrape charged seven losses to the next connection. A delayed status reply replaced the newer cached agent version and connection time. Concurrent samples could also count the same seven losses twice. | Stream counters retain their observation time, a scrape spanning connections is excluded, and sampling serializes the baseline update with persistence. The newer version and connection time survive a late reply. |
| Case explanations recover while new cases arrive | A transient queue read could stop recovery. Reading the entire backlog and restarting at the first record could repeat model work. | The worker reads by case ID, admits at most 128 resident cases, backs off on read failures, and retries the result write using the same generated answer. Opening a case while the model is off schedules zero calls, including if the operator enables it just after the commit. Overview loads its two visible cases. |
| The stdio client's output pauses mid-response | The MCP bridge stayed alive after SIGTERM while its client kept the pipe open. | The CLI can interrupt the SDK output pipe and finish shutdown. An output failure also ends the session while client input remains open. Cancelling an individual call leaves the session usable. The bridge cancels pending HTTP calls on shutdown, and the HTTP server propagates request cancellation for protocol versions that tie the operation to its HTTP request. |

SQLite, HTTP, CLI, and worker regressions use synthetic fixtures. The SMTP acknowledgement test covers orderly shutdown after successful delivery. A subsequent hard-kill test reproduced a duplicate risk after the relay received DATA. The email worker now records that it is about to complete DATA and holds an uncertain receipt for relay verification if interrupted. [Receipt recovery](../alerts.md#read-delivery-receipts)

If both attempts to store a completed case explanation fail, its durable job remains in the queue for recovery on the next process start.

With 60,000 audit records at one timestamp, the lab compared two ways to read 128 rows after record 59,000. A tuple cursor took a median of 4.04 ms per page across three runs of 50 reads. Seeking by both timestamp and ID within the tie group took 0.12 ms. The plan regression checks that SQLite uses the ID bound and avoids a temporary sort. [Query plan test](../../internal/adapter/sqlite/plan_test.go)

The follow-up ran the concurrency regressions with Go's race detector six times each at one, four, and eight logical CPUs. Binary tests covered audit pagination, provider settings under contention, shutdown after SMTP acknowledgement, recovery of 133 case explanations, and MCP shutdown with an unread pipe. A separate test exercised cancellation of an outstanding MCP request through the bridge and the HTTP server. Chromium exercised the console against the built binary. [Binary regressions](../../e2e/) · [Bridge cancellation test](../../internal/adapter/mcp/bridge/cancellation_test.go)

With eight concurrent readers, SQLite ingested 300,000 synthetic entries at 16,244 entries per second on the lab guest. Read latency at the 99th percentile was 17.05 ms and the write-ahead log peaked at 22.0 MB. [Load test](../../internal/adapter/sqlite/wal_test.go)
