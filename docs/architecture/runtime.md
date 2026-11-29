# Architecture: runtime

How the parts behave while running. Back to the [overview](README.md).

## 1. One event

1. The live Tetragon client or replay source hands a response to `tetragonmap.Entry`, which translates it into a domain entry with its gaps. [Tetragon event formats](../research/tetragon-events.md)
2. `ingest` adds container data, writes the entry and its process in the next batch, and publishes it.
3. The evaluation publisher admits the stored entry ID to a bounded queue. The matcher checks each graph's entry predicate and schedules a matching entry after the graph's settle interval. Workers run `decision.Walk`. A route that needs evidence reads one snapshot of the container and its entries. A process-tree question also checks their ancestry.
4. A judged step sends a screened `disclosure.Document` only when the configured provider matches the graph's exact pin and the daily meter grants the reservation. Identical questions about identical documents share their answer for ten minutes. An unreachable judge sends the route down its uncertain branch. Budget exhaustion follows the configured policy.
5. A proposal opens a waiting case together with its audit record, evaluation and judgments in one transaction. Later proposals for the same graph, action and container join the waiting case. With a configured model, the same transaction marks the explanation `writing` and wakes the workers after commit.
6. `cases.Explanation` waits up to eight seconds for a writing case. The route and entries stay available while the explanation is pending, failed or declined. Worker cancellation leaves a writing record for the next run to recover. `Ask` makes a separate bounded request over the case evidence and saves validated references.

## 2. A seal

1. `httpapi` receives the reason and confirmation. The use case checks them and builds an operator seal.
2. The policy service serializes mutations. A load keeps the original text and records the seal before sending the schema-checked text with `policy-mode: monitor`. A successful load read-back binds the checked hash to the socket, supervisor session, namespace, domain and policy ID.
3. A mode change requires that binding on the current connection. The service records the approval and proposed seal state together, checks the target again, calls Tetragon, and reads the policy back. After a refusal or a partially applied change, the recorded refusal accompanies seal state reconciled to the verified mode.
4. Tetragon's mode RPC selects a policy by name, namespace and domain. It has no atomic policy-ID precondition. A separate caller with access to the socket can change the policy between the last identity check and the RPC. [Tetragon gRPC contract](../superpowers/plans/2026-11-26-every-section-works/external-apis.md)
5. A case seal moves a waiting case to sealed and appends its audit record in one transaction. The record preserves whether the reason was written, accepted from a draft or edited. A case seal has no kernel side effect.

The automatic monitoring profile binds its review to a verified monitor load and revision. A new withheld intervention opens a proposal. Replacing the load invalidates the proposal. In an autonomous investigation a cited positive assessment opens an exact proposal. The operator must approve its executable and revision before a kernel response can be applied. The controller verifies the exact single kprobe and mode before retaining its identity. It checks the name is free before adding an enforcement copy and verifies the result in a fresh agent read. Revocation checks ownership before removing rules, processes enforcement copies first and retains unresolved names for an operator. [Autonomous response](../autonomous-protection.md)

## 3. Concurrency and back-pressure

- **Ingest** is a pipeline of goroutines joined by bounded channels. Entries are written in batches, by size or every 100 ms, whichever comes first.
- **Storage:** one SQLite file in WAL mode, one connection that writes and a pool of four `query_only` connections that read beside it, so the API does not wait for ingest (reads during a 300,000-event ingest stay near 1 ms at p95). The write-ahead log is bounded: once a commit leaves it at 16 MB or more, a checkpoint runs behind a short gate in front of reads ([adapters.md](adapters.md) section 1).
- **Evaluation** uses two workers and 10,000 admission slots by default. A slot holds an entry from publication through its last graph walk, including time spent settling. When all slots are in use, ingest continues and a counter records how many entries were skipped. The service persists the count every second. A stored entry and graph have at most one recorded evaluation. Pending work lives in memory and ends with the process.
- **Explanations** have two case workers, up to 128 resident jobs and a durable `writing` backlog. Entry insights have one worker. Both explanation and evaluation workers join before the SQLite store closes. Provider reservations use the shared daily meter.
- **Model usage** records a logical call before dispatch and counts each transport attempt separately. After restart, an unfinished call is marked interrupted. Missing usage and latency stay unknown. The register stores operational metadata and token provenance. [Model accounting](../language-models.md)
- **Health** samples every 15 seconds while connected and starts a new baseline on connection. It keeps recent raw loss samples for 30 days and carries their aggregate for the current connection. The top bar polls at the same interval. [Tetragon counter definitions](../research/tetragon-operations.md)
- **Live viewers** each get a bounded buffer. A viewer that falls behind is disconnected and told to reload, so a slow browser cannot slow ingest. Ometsuke must keep up with Tetragon, which drops events for a listener that does not.

### Threat correlation and contextual help

Threat signals read a bounded page from the ledger. The domain correlates host, execution ID, binary and event order. The response carries local links to the entries and a deterministic socket-policy template when both observations support it. The assistant resolves a selected signal again when asked, so an expired selection cannot silently draft for a different target. Graph help resolves the named step in the installed revision. Provider input uses screened facts and the interface retains source labels locally. [Operator workflow](../threat-investigation.md)

### Automatic review profile

The profile stores the operator's approval, load fingerprint, baseline intervention counters and revision. The worker reads the selected policy, opens a review once a withheld-intervention counter rises and records the transition in the same transaction as the audit record. A reset or changed load pauses the profile. An outdated operator form receives HTTP 409. The background worker reads kernel state. The policy-mode mutation remains in the operator's sealed policy workflow.

The Tetragon v1.8.0 mode RPC addresses the name, namespace and domain. It offers no expected policy ID in that mutation. Ometsuke rechecks its binding around an operator mode change. Administrators sharing the socket should serialize external writes, because an external replacement can race the request. [Tetragon v1.8.0 protocol](https://github.com/cilium/tetragon/blob/v1.8.0/api/v1/tetragon/sensors.proto)

## 4. Errors

- The domain's errors (not found, invalid, conflict, seal required, budget exhausted) are wrapped with context by use cases, never replaced.
- `httpapi` maps them to HTTP statuses in a single function, with problem details in the body.
- Adapter errors that are not domain errors become "unavailable", and the screen says which dependency failed.

## 5. Security model

- **Reach.** Without `-auth-mode`, the listener requires loopback, rejects a foreign `Host` with 403, and gates mutations on the run's mutation token. With OIDC or token authentication (`-auth-mode=oidc|token`, TLS and `-allowed-hosts`), requests authenticate via session cookie or bearer token and enforce RBAC (`viewer`, `operator`, `admin`). Tetragon's own socket still gives direct policy authority to an account that can open it. [Security policy](../../SECURITY.md) · [Fleet and Auth](../fleet-and-auth.md)
- **The console** is embedded in the binary and served on the API's loopback listener, behind the same Host check. Every response, the API's included, carries a strict Content-Security-Policy (`'self'` only, no inline script or style, no `data:` images, `object-src 'none'`, `base-uri 'none'`, `frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device. The page loads nothing from another host. Because no inline style is allowed, a Radix overlay must be non-modal: a modal one injects a `<style>` element to lock scrolling. It is sent uncompressed on purpose: on loopback, compression costs CPU and saves nothing. Revisit this if Ometsuke is ever served beyond loopback, behind a proxy.
- **Console request guard.** Before routing, `httpapi/guard.go` checks every method except GET, HEAD and OPTIONS. `Origin` must be present and equal to the request's own loopback origin, and `http.CrossOriginProtection` must accept it (403 `forbidden_origin`). `Ometsuke-Token` must hold the run's mutation token, compared in constant time (403 `forbidden_token`). The body must be one `application/json` (415 `not_json`) of at most 1 MiB, read in full by the guard (413 `too_large`). Refusals are logged at most once per code per second, with the count held back since, and never with a header. The server draws a new token with `crypto/rand` at each start. It delivers the operator URL once through standard error by default, or through a private `operator.url` file in the data directory with `-operator-link=file`. Structured logs report the delivery channel. No page or answer carries it, and `index.html` is `no-store`. The console reads `k` from the fragment, which a browser never sends, removes it from the address, asks `POST /api/v1/session` (a guarded no-op: 204 for this run's token) whether it is this run's, and only then keeps it in session and local storage for its origin, so a link with a made-up token, which any page may open, replaces nothing; it sends it back on every such request; without it, or when the server refuses it (a restart drew a new one), the console directs the reader to standard error or to the private operator link file. So: a browser on another origin cannot change anything (it has neither the `Origin` nor the token); an agent limited to MCP has no path (read-only tools, and the token is never given to them); any process that can read the operator link or the browser's profile can act as the operator, since there is no sign-in (Decision 9 of the plan), and `SECURITY.md` says so.
- **Event text is hostile.** The console renders it as text only (`dangerouslySetInnerHTML` is banned by lint) through `printable()`, which makes invisible and control characters visible; it is screened before reaching any model, and fenced as data in every prompt.
- **Models cannot act.** No port gives a judge or the model a path to Tetragon, Docker or the audit log.
- **MCP.** Nine read-only tools plus two audited non-enforcing proposal tools (`policy_propose`, `case_recommend`) are served at `/mcp`, off by default. Proposal tools write only to `agent_policy_drafts`, `case_recommendations` and the append-only audit log (`agent-proposal`, attributed to `KindAgent`); they never seal cases or alter kernel policies. The `/mcp` endpoint stays behind the loopback Host check, refuses foreign origins and never receives the console token.
- **Seals.** Domain types make an unsealed mode change or case decision impossible to construct.
- **Secrets.** Provider credentials come from the environment or a regular `0600` configuration file. Event evidence is redacted, bounded and screened before any provider call. Settings reports credential sources.
- **Data at rest.** A missing data directory is created `0700` (an existing one is left as it is), and the database and its write-ahead files `0600`, whatever the umask; files an earlier run left are reset to it. An exclusive lock on the data directory refuses a second instance.
- **Limits.** With root on the host, an attacker can forge events and stop the agent. Ometsuke says so where it matters.

## 6. When something fails

| Failure | Behaviour |
|---|---|
| Tetragon restarts, or its socket is missing | The supervisor reports `reconnecting` and retries with a backoff from 1 to 30 seconds. The ledger stays available. Before opening the next stream, `policies.Reconcile` restores absent, previously managed copies on the same socket in monitor mode and audits them. A live same-name policy is left alone unless the current session verifies its identity. [Lab observations](../research/tetragon-operations.md) |
| Tetragon refuses the event filter | Ometsuke stops with the refusal and what to correct (`-tetragon-filter`): asking again would be refused again |
| A first-run Connect while `-tetragon-filter` holds a filter Tetragon refuses | Connect answers 204 (the socket answered), then the stream is refused and Ometsuke exits 1 with the filter sentence |
| Ingest cannot write the store | Ometsuke stops with the store error and exit 1. A failed final flush on shutdown also determines the exit error |
| The account may not open the socket | Connect answers 502 with what to do: add the account to the socket's group, or run Ometsuke as root |
| Ometsuke falls behind the stream | Tetragon can drop events for this listener. Measured losses appear in the top bar and Health. [Loss counters](../research/tetragon-operations.md) |
| Judge unavailable or budget exhausted | An unavailable judge takes the uncertain exit. Budget exhaustion takes the uncertain exit with `person`, or records and closes with `record` |
| Model unreachable | No explanation; the case shows its route and entries |
| A policy fails to load or attaches only some hooks | Shown as not loaded or partly attached, with the reason per hook |
| Tetragon refuses a sealed mode change | The audit log records the refusal. The verified mode read back from Tetragon determines the standing seal |
