# Architecture: runtime

How the parts behave while running. Back to the [overview](README.md).

## 1. One event

1. `tetragon` receives an event; `tetragonmap.Entry` turns it into a domain entry with its gaps.
2. `ingest` adds container data, writes the entry and its process in the next batch, and publishes it.
3. If a graph's entry condition matches, `decide.Evaluate` runs `decision.Walk` through the oracle.
4. An action outcome opens a case in the same unit of work as its audit record.
5. The case page asks `cases.Explain`; if the model is unavailable or the budget is spent, the case still shows its route and entries.

## 2. A seal

1. `httpapi` receives the seal and builds the domain values from the request.
2. `cases.Seal` (or `policies.SwitchMode`) loads the case or policy, calls the domain method, and writes the new state and the returned audit record in one unit of work.
3. Only after that commit does `policies.SwitchMode` call Tetragon. If Tetragon refuses, the failure is written to the audit log and the policy keeps its previous mode.

## 3. Concurrency and back-pressure

- **Ingest** is a pipeline of goroutines joined by bounded channels. Entries are written in batches, by size or every 100 ms, whichever comes first.
- **Evaluation** runs in a bounded worker pool, off the ingest path. If its queue is full, the entry is stored as "not evaluated" and counted; it is never dropped silently.
- **Live viewers** each get a bounded buffer. A viewer that falls behind is disconnected and told to reload, so a slow browser cannot slow ingest. Ometsuke must keep up with Tetragon, which drops events for a listener that does not.

## 4. Errors

- The domain's errors (not found, invalid, conflict, seal required, budget exhausted) are wrapped with context by use cases, never replaced.
- `httpapi` maps them to HTTP statuses in a single function, with problem details in the body.
- Adapter errors that are not domain errors become "unavailable", and the screen says which dependency failed.

## 5. Security model

- **Reach.** Loopback only. Tetragon's socket has no authentication, so anything that can reach Ometsuke's API could change kernel policy through it.
- **The console** is embedded in the binary and served on the API's loopback listener, behind the same Host check, with a strict Content-Security-Policy on every response. It is sent uncompressed on purpose: on loopback, compression costs CPU and saves nothing. Revisit this if Ometsuke is ever served beyond loopback, behind a proxy.
- **Event text is hostile.** It is escaped in the UI, screened before reaching any model, and fenced as data in every prompt.
- **Models cannot act.** No port gives a judge or the model a path to Tetragon, Docker or the audit log.
- **Agents cannot act.** The MCP interface is off by default, loopback only, and has no sealing tool. An agent's proposals are drafts and recommendations, recorded with its name, that a person must seal. Tetragon's socket is never exposed to agents.
- **Seals.** Domain types make an unsealed mode change or case decision impossible to construct.
- **Secrets.** Redacted before leaving the host; API keys only from the environment.
- **Limits.** With root on the host, an attacker can forge events and stop the agent. Ometsuke says so where it matters.

## 6. When something fails

| Failure | Behaviour |
|---|---|
| Tetragon restarts | `ingest` reconnects; `policies.Reconcile` loads Ometsuke's copies again and records it |
| Ometsuke falls behind the stream | Tetragon drops events for this listener; the loss shows in the top bar and on the health screen |
| Judge unreachable or budget spent | The judged step answers uncertain; the case goes to a person |
| Model unreachable | No explanation; the case shows its route and entries |
| A policy fails to load or attaches only some hooks | Shown as not loaded or partly attached, with the reason per hook |
| Tetragon refuses a sealed mode change | The policy keeps its mode; the refusal is in the audit log |
