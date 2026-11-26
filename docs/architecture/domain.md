# Architecture: domain

Domain packages use Go's standard library and other domain packages. Constructors and methods enforce the invariants near their types. [Architecture overview](README.md)

## ledger

- **Entry:** one event: time, node, kind, process reference, hook or tracepoint, arguments, policy, what the kernel did, and the gaps it arrived with.
- **Gap.** Records truncated arguments, missing parents, startup process data or unknown processes. The shared mapper translates Tetragon's flags. [Tetragon event formats](../research/tetragon-events.md)
- **Severity:** assigned by one domain function from the policy's tags (`severity:<level>`) and the kernel's action. Nothing else decides severity: the API sends it, the UI only displays it.
- **Process and Lineage:** keyed by exec ID, never by PID. Lineage is built from parent exec IDs and tolerates gaps: a missing parent ends the line, it does not fail it.
- **Container:** ID, name, image. Name and image may be unknown.

## decision

- **Thresholds:** `0 ≤ No < Yes ≤ 1`, checked at construction. `Verdict(p)` returns yes, no or uncertain, and is the only place that comparison is made.
- **Graph.** `NewGraph` checks required fields, reachability, acyclicity, valid exits and the exact provider pin for judged steps. `close` ends evaluation. An action step ends in a proposal.
- **Route.** `Confidence` multiplies the probabilities of the exits taken on judged hops. An unjudged hop contributes zero, a `no` uses `1 - p`, and `yes` and `uncertain` use `p`.
- **Walk.** `Walk` evaluates one route over `Oracle.Read` and `Oracle.Judge`. The same traversal handles live and replayed entries. A provider explanation runs after a case is opened.

The graph's file format and its rules are in [../decision-graph.md](../decision-graph.md).

## casework

- **Case.** An action outcome opens a case in `waiting`. `Case.SealWith` accepts one operator decision, moves the case to `sealed` and returns the audit record.
- **Explanation.** `NewExplanation` checks the title, claim count, claim lengths and each reference against the number of supplied entries. `Backed` counts claims with at least one citation. The application maps those references to the case's evidence order before storing them.

## policy

- **Mode and standing.** `Policy.Standing` reports the observed mode and load or hook state. The modes are `watch`, `watch-only` and `enforce`. [Tetragon policy modes and status](../research/tetragon-tracing-policy.md)
- **Proof.** `Policy.Proof` exposes schema, load, attached hooks, matches and the standing seal. `SameLoad` binds the observed policy to the checked text, current session, namespace, domain and policy ID. `CanEnforce` requires a verified watch-mode load, all hooks attached and an enforcing action. A lack of matches is shown in the preview.
- **Changes.** `NewLoad` validates schema problems and approval. `NewModeChange` checks the typed name, destination, proof and operator seal. The application records the change and the observed outcome.

## audit, disclosure, budget

- **Audit.** `NewSeal`, `Sealed`, `ByOmetsuke` and `Record.Check` define actor, verdict and reason provenance. An operator's reason is classified as written, draft accepted or draft edited.
- **Disclosure.** `Redact` and `NewDocument` bound, redact, screen and number event evidence. Each event-derived value is fenced as data before a provider request.
- **Budget.** `Day.Reserve` checks the UTC daily cap against recorded spending and outstanding reservations. `Price.Cost` turns usage into microdollars.
- **Health.** `Delta` interprets a falling counter as a reset. `AddLossCounts` caps aggregates at the largest integer the browser can represent precisely.

## errors

The domain defines a small set of errors: not found, invalid, conflict, seal required, budget exhausted. Use cases wrap them with context and never invent new kinds; [runtime.md](runtime.md) says how they reach the screen.
