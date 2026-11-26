# Architecture: application

Use cases coordinate domain work through ports. Driving interfaces are in `internal/app/api.go` and the driven ports are in `internal/app/port`. [Architecture overview](README.md)

## Ports

| Port | Methods and responsibility |
|---|---|
| `EventSource`, `AgentDialer`, `Agent` | `Events` yields domain entries. `Dial` opens a live agent, whose `Info`, `Stream` and `Close` describe or end the connection |
| `PolicyGateway`, `PolicySchema` | `Policies`, `AddPolicy`, `DeletePolicy`, `SetPolicyMode` handle the live state. `Parse` validates policy text and `InWatch` prepares a monitor-mode load |
| `ContainerDirectory`, `LossMeter`, `HostProbe` | `Lookup` enriches container data, `Loss` reads the counters and `Host` describes the local kernel |
| `ExpressionEngine`, `Predicate`, `Screener` | `Compile`, `Eval` and `Screen` handle graph conditions and flag event text that addresses a model |
| `Judge`, `Explainer` | `Judge` takes the exact model pin, proposition and screened document. `Explain` and `Answer` take a numbered `Brief`. Both return usage for the spending meter |
| `Publisher` | `Publish` passes a stored entry to live subscribers and the evaluation queue |
| `UnitOfWork`, `Repos` | `Do` commits related changes together. `Read` sees one committed snapshot. Repositories cover entries, processes, containers, settings, losses, policies, audit, evaluations, cases, explanations and budget |

The audit port offers `Append`, `Newest` and `All`. The same store contract runs against SQLite and the `porttest` fake. The unit-of-work contract includes cancellation, rollback and the read and write nesting rules. [SQLite and checkpointing](adapters.md#1-driven-adapters)

## Use cases

| Package | Entry points and coordination |
|---|---|
| `ingest`, `live`, `view` | `ingest.Run` reads, enriches, stores and publishes batches. `live.Hub` fans out new entries. `view.Entries`, `Entry`, `Tree`, `Containers` and `Density` serve ledger reads |
| `agent` | `Supervisor.Run`, `State`, `Connect` and `Agent` own the connection, the saved socket and reconnects |
| `healths` | `Run` samples counters. `Report`, `Status` and `Overview` combine the connection, loss stages, feature probes and the ledger or desk readings |
| `policies` | `Import`, `Validate`, `List`, `Get`, `Load`, `Enforce`, `Watch` and `Reconcile` own kept copies, live status, seals, read-back and monitor-mode restore |
| `decide` | `Publish` admits stored entries. `Run` settles and walks matching graphs, `Graphs` reads loaded revisions and `View` projects a graph with its measurements |
| `cases` | `PrepareCase` persists pending explanation work. `CaseOpened` wakes workers. `Explanation`, `Ask`, `EntryInsight` and `ProcessInsight` read or produce explanations. `Seal` writes the case and its audit record together. `Desk` builds the console views |
| `spend` | `Meter.Reserve` holds room before calling a provider. Its settlement records actual usage. `Today` reads the current UTC day's spending |
| `audits`, `settings` | `Rows` and `Export` read the audit in its display and portable forms. `settings.View` combines startup facts, live connection state, graph pins and the shared meter |

Only the evaluation oracle calls the judge. The case service calls the explainer after constructing its evidence and making a reservation. HTTP and MCP consume application interfaces and share wire mappers. MCP receives a read-only subset of those interfaces.

## Composition root

`internal/bootstrap` resolves one `Config` from flags, the environment and an optional regular `0600` file. `Secret.Source` supplies Settings with credential provenance. Only a configured provider adapter reads its credential value.

`Serve` wires the selected source, persistence, the loopback listener and the worker services. The agent supervisor, health sampler and evaluation and explanation workers respect the runtime context. Shutdown stops and joins the workers before closing SQLite. [Runtime](runtime.md)
