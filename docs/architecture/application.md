# Architecture: application

Use cases and the ports they need. Imports the domain only. Back to the [overview](README.md).

## Ports

All driven ports live in `internal/app/port`, one interface per role, small enough that a fake is a few lines.

```go
type EventSource interface { // Tetragon live, or replay. Ends when the source ends or ctx is cancelled
    Events(ctx context.Context) iter.Seq2[ledger.Entry, error]
}
type PolicyGateway interface { // Tetragon's policy calls
    List(ctx context.Context) ([]policy.Status, error)
    Add(ctx context.Context, spec policy.Spec, m policy.Mode) error
    SetMode(ctx context.Context, name string, m policy.Mode) error
}
type CapabilityProbe interface{ Probe(ctx context.Context) (health.Capabilities, error) }
type LossMeter interface{ Loss(ctx context.Context) (health.Loss, error) }
type ContainerDirectory interface{ Lookup(ctx context.Context, id ledger.ContainerID) (ledger.Container, error) }
type PolicySchema interface{ Validate(spec policy.Spec) []policy.Problem }
type ExpressionEngine interface{ Compile(expr string) (Predicate, error) }
type Predicate interface{ Eval(f decision.Facts) (bool, error) }
type Judge interface {
    ID() decision.JudgeID // name and version
    Judge(ctx context.Context, q decision.Question, evidence []ledger.Entry) (decision.Judgment, budget.Cost, error)
}
type Explainer interface {
    Explain(ctx context.Context, c casework.Case, evidence []ledger.Entry) (casework.Explanation, budget.Cost, error)
    Answer(ctx context.Context, c casework.Case, evidence []ledger.Entry, q string) (casework.Explanation, budget.Cost, error)
    Investigate(ctx context.Context, q decision.Question, evidence []ledger.Entry) (decision.Finding, budget.Cost, error)
}
type Screener interface{ Screen(text string) disclosure.Screening }
type Publisher interface{ Publish(e ledger.Entry) } // fan-out to live viewers
type Clock interface{ Now() time.Time }
type IDs interface{ New() string }

// Persistence. Writes that belong together go through one unit of work;
// reads go through a read-only one that never waits for a write.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(Repos) error) error
	Read(ctx context.Context, fn func(Repos) error) error
}
type Repos interface {
    Entries() EntryRepository
    Processes() ProcessRepository
    Containers() ContainerRepository
    Cases() CaseRepository
    Policies() PolicyRepository
    Audit() AuditLog // append only: there is no update or delete
    Budget() BudgetRepository
}
```

`health.Capabilities` and `health.Loss` are value types in `internal/domain/health`. They cannot live beside the `health` use case, because `port` would then import a use-case package that imports `port`.

## Use cases

Each is a small struct built with the ports it needs, with one exported method per action. Use cases coordinate; they hold no business rule that the domain could hold.

| Use case | What it does | Ports | Audited |
|---|---|---|---|
| `ingest.Run` | Read the source, enrich with container data, store in batches, publish, hand matching entries to `decide` | EventSource, ContainerDirectory, UnitOfWork, Publisher | no |
| `live.Hub` | Fan out new entries to web viewers and agents; a subscriber that falls behind is dropped | none | no |
| `view.Entries`, `Entry`, `Tree` | Read the ledger: a page of entries, one entry with its lineage, a container's process tree | UnitOfWork (Read only) | no |
| `decide.Evaluate` | Walk the matching graphs for one entry; open a case on an action outcome | ExpressionEngine, Judge, Explainer, Screener, UnitOfWork, Clock | case opened |
| `cases.Explain`, `cases.Answer` | Ask the model about a case, within the budget, after redaction and screening | Explainer, Screener, UnitOfWork | no |
| `cases.Seal` | Apply a seal; the case and its audit record are written together | UnitOfWork, Clock | yes |
| `policies.Validate` | Check a policy against the schema | PolicySchema | no |
| `policies.LoadWatching` | Validate, keep Ometsuke's copy, load in watch mode | PolicySchema, PolicyGateway, UnitOfWork | yes |
| `policies.SwitchMode` | Apply a sealed mode change | PolicyGateway, UnitOfWork | yes |
| `policies.Reconcile` | After Tetragon restarts, load Ometsuke's copies again | PolicyGateway, UnitOfWork | yes, as Ometsuke |
| `health.Read` | Connection, loss by stage, capabilities | LossMeter, CapabilityProbe | no |

`decide` reaches the judge and the model only through one internal `Oracle` implementation. That is where budget, redaction and screening are applied, so no path to a model can skip them.

The two driving adapters, `httpapi` for people and `mcp` for agents, depend on the use cases through small interfaces declared in `internal/app`, so both are tested against fakes of the use cases, not against real persistence. Neither has a path the other lacks: what an agent can do is a subset of what the web interface can do, minus sealing.

## Composition root

- **One `Config` type** in `internal/bootstrap`: listen address, data directory, Tetragon socket or replay file, Docker socket, metrics URL, graph directory, judge and model endpoints, budget. Flags, environment variables and `ometsuke.yaml` all fill this one type, and it is validated once.
- **Validation refuses** a listen address that is not loopback until sign-in exists, and an unknown judge.
- **Wiring** builds adapters, injects them into use cases, and starts the ingest loop and the HTTP server under one context. Shutdown cancels the context and waits for both.
- Secrets (API keys) come from the environment only, and are never logged.
