# Architecture: runtime

How the parts behave while running. Back to the [overview](README.md).

## 1. One event

1. `tetragon` receives an event; `tetragonmap.Entry` turns it into a domain entry with its gaps.
2. `ingest` adds container data, writes the entry and its process in the next batch, and publishes it.
3. If a graph's entry condition matches, `decide.Evaluate` runs `decision.Walk` through the oracle.
4. An action outcome opens a case in the same unit of work as its audit record.
5. The case page asks `cases.Explain`; if the model is unavailable or the budget is spent, the case still shows its route and entries.

## 2. A seal

1. `httpapi` receives the reason and confirmation. The use case checks them and builds an operator seal.
2. The policy service serializes mutations. A load keeps the original text and records the seal before sending the schema-checked text with `policy-mode: monitor`. A successful load read-back binds the checked hash to the socket, supervisor session, namespace, domain and policy ID.
3. A mode change requires that binding on the current connection. The service records the approval and proposed seal state together, checks the target again, calls Tetragon, and reads the policy back. After a refusal or a partially applied change, the recorded refusal accompanies seal state reconciled to the verified mode.
4. Tetragon's mode RPC selects a policy by name, namespace and domain. It has no atomic policy-ID precondition. A separate caller with access to the socket can change the policy between the last identity check and the RPC.

## 3. Concurrency and back-pressure

- **Ingest** is a pipeline of goroutines joined by bounded channels. Entries are written in batches, by size or every 100 ms, whichever comes first.
- **Storage:** one SQLite file in WAL mode, one connection that writes and a pool of four `query_only` connections that read beside it, so the API does not wait for ingest (reads during a 300,000-event ingest stay near 1 ms at p95). The write-ahead log is bounded: once a commit leaves it at 16 MB or more, a checkpoint runs behind a short gate in front of reads ([adapters.md](adapters.md) section 1).
- **Evaluation** runs in a bounded worker pool, off the ingest path. If its queue is full, the entry is stored as "not evaluated" and counted; it is never dropped silently.
- **Live viewers** each get a bounded buffer. A viewer that falls behind is disconnected and told to reload, so a slow browser cannot slow ingest. Ometsuke must keep up with Tetragon, which drops events for a listener that does not.

## 4. Errors

- The domain's errors (not found, invalid, conflict, seal required, budget exhausted) are wrapped with context by use cases, never replaced.
- `httpapi` maps them to HTTP statuses in a single function, with problem details in the body.
- Adapter errors that are not domain errors become "unavailable", and the screen says which dependency failed.

## 5. Security model

- **Reach.** Loopback only, and no authentication. The listen address must be loopback or the binary does not start, and every request whose `Host` is not a loopback address or `localhost` gets 403, which also defeats DNS rebinding. Tetragon's socket has no authentication either, so anything that can reach Ometsuke's API could change kernel policy through it once policies arrive. Never expose the port.
- **The console** is embedded in the binary and served on the API's loopback listener, behind the same Host check. Every response, the API's included, carries a strict Content-Security-Policy (`'self'` only, no inline script or style, no `data:` images, `object-src 'none'`, `base-uri 'none'`, `frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device. The page loads nothing from another host. Because no inline style is allowed, a Radix overlay must be non-modal: a modal one injects a `<style>` element to lock scrolling. It is sent uncompressed on purpose: on loopback, compression costs CPU and saves nothing. Revisit this if Ometsuke is ever served beyond loopback, behind a proxy.
- **Requests that change something** (every method but GET, HEAD and OPTIONS) pass one guard before any handler (`httpapi/guard.go`): `Origin` must be present and equal to the request's own loopback origin, and `http.CrossOriginProtection` must accept it (403 `forbidden_origin`); `Ometsuke-Token` must hold the run's mutation token, compared in constant time (403 `forbidden_token`); the body must be one `application/json` (415 `not_json`) of at most 1 MiB, read in full by the guard (413 `too_large`). Refusals are logged at most once per code per second, with the count held back since, and never with a header. The token is drawn by `crypto/rand` at every start, held only in memory, and leaves the process only in the one-time link printed to standard error once the listener is bound: `Open the console: http://<listen>/#k=<token>`; a log line says the link was printed, without it. No page or answer carries it, and `index.html` is `no-store`. The console reads `k` from the fragment, which a browser never sends, removes it from the address, asks `POST /api/v1/session` (a guarded no-op: 204 for this run's token) whether it is this run's, and only then keeps it in session and local storage for its origin, so a link with a made-up token, which any page may open, replaces nothing; it sends it back on every such request; without it, or when the server refuses it (a restart drew a new one), the console says "Open the link Ometsuke printed when it started." So: a browser on another origin cannot change anything (it has neither the `Origin` nor the token); an agent limited to MCP has no path (read-only tools, and the token is never given to them); any process that can read Ometsuke's own output or the browser's profile can act as the operator, since there is no sign-in (Decision 9 of the plan), and `SECURITY.md` says so.
- **Event text is hostile.** The console renders it as text only (`dangerouslySetInnerHTML` is banned by lint) through `printable()`, which makes invisible and control characters visible; it is screened before reaching any model, and fenced as data in every prompt.
- **Models cannot act.** No port gives a judge or the model a path to Tetragon, Docker or the audit log.
- **Agents cannot act.** The MCP interface is off by default, loopback only, and has no sealing tool. An agent's proposals are drafts and recommendations, recorded with its name, that a person must seal. Tetragon's socket is never exposed to agents.
- **Seals.** Domain types make an unsealed mode change or case decision impossible to construct.
- **Secrets.** Redacted before leaving the host; API keys only from the environment.
- **Data at rest.** A missing data directory is created `0700` (an existing one is left as it is), and the database and its write-ahead files `0600`, whatever the umask; files an earlier run left are reset to it. An exclusive lock on the data directory refuses a second instance.
- **Limits.** With root on the host, an attacker can forge events and stop the agent. Ometsuke says so where it matters.

## 6. When something fails

| Failure | Behaviour |
|---|---|
| Tetragon restarts, or its socket is missing | The agent supervisor (`internal/app/agent`) says `reconnecting` with why, and dials again after 1 s, doubling to 30 s, back to 1 s once a connection has lasted a minute. The ledger stays open and a new `ingest` reads each new stream. Tetragon resends nothing, so the restart's own few seconds are missing, as measured on the lab VM. Before ingest, `policies.Reconcile` restores absent, previously managed copies on the same socket in monitor mode and records the restoration. A live same-name policy stays as observed and any seal attribution requires current-session proof |
| Tetragon refuses the event filter | Ometsuke stops with the refusal and what to correct (`-tetragon-filter`): asking again would be refused again |
| A first-run Connect while `-tetragon-filter` holds a filter Tetragon refuses | Connect answers 204 (the socket answered), then the stream is refused and Ometsuke exits 1 with the filter sentence |
| The store fails (a full disk) | Ometsuke stops with the store's error and exit 1, as a replay does; it never shows `reconnecting` for it. A failed last flush on shutdown is kept as the exit error too |
| The account may not open the socket | Connect answers 502 with what to do: add the account to the socket's group, or run Ometsuke as root |
| Ometsuke falls behind the stream | Tetragon drops events for this listener; the loss shows in the top bar and on the health screen |
| Judge unreachable or budget spent | The judged step answers uncertain; the case goes to a person |
| Model unreachable | No explanation; the case shows its route and entries |
| A policy fails to load or attaches only some hooks | Shown as not loaded or partly attached, with the reason per hook |
| Tetragon refuses a sealed mode change | The audit log records the refusal. The verified mode read back from Tetragon determines the standing seal |
