# AI inspection for applications and agents

Draft for product review, 27 November 2026.

## What the customer can do

A developer can ask Ometsuke to inspect one input before passing it to a model, review an agent's session before dispatching its next tool call, or screen examples before admitting them to a training dataset. All three workflows use the same inspection contract. The integration supplies the material and controls the next step.

The requested reference is Milgram's public workflow for single messages, sessions and training data. The proposed engine is independently implemented and runs on the customer's machine. Its name, output and measured detection quality belong to Ometsuke. Milgram's hosted model requires separate access. [Nam-Shub product description](https://milgram.dev/nam-shub/)

## Signals

| Input family | What the caller submits |
|---|---|
| Messages and sessions | The trusted task declaration and ordered user messages, assistant replies and, when the client already exposes them, optional reasoning summaries. Hidden model reasoning is never required. |
| Web and retrieval | Extracted text from a page, document or retrieved passage, with an opaque source identifier. |
| Email and files | Extracted message or file text. The integration handles attachments and parsing. |
| Tools and MCP | The proposed tool name and arguments before execution, or the result after execution and before model consumption. A call ID pairs a proposal with its result. |
| Agent instructions | The text of a skill or instruction file, marked with its origin before the agent loads it. |
| Training datasets | Text examples or conversations with caller-supplied record identifiers. A local batch command reads JSONL incrementally and writes one result per example. |

For example, a support agent has permission to summarise a ticket. A retrieved attachment requests an additional external recipient, and the agent proposes sending the summary there. Inspecting the proposal with its task and history should identify the unapproved recipient and cite the relevant events. A request that explicitly authorised the same recipient provides the paired benign case.

## Request and decision

- Propose a versioned loopback HTTP endpoint for inspection and a dedicated, scoped client credential. A client can submit inspections. The existing operator identity controls human decisions. Credentials, caller identity and the authorised task or tool scope are supplied by the integration outside untrusted text.
- A request selects one workflow, names an opaque request ID and submits ordered, typed events with unique IDs. A session request provides the task, its relevant history and the pending action. For the first version the caller supplies the history on every check. An isolated input or dataset item can be evaluated without an agent session.
- A completed inspection returns **Pass** or **Review**, the applied detector and policy versions, the scope checked, and reasons with input/event references. Pass means the configured checks found no reason for review in the supplied material. Review identifies a policy concern or insufficient context for a requested decision. Reasons can include instructions embedded in an untrusted source, exposure of a credential, or a proposed action outside the authorised task.
- Request is the incoming item displayed by the console. For Review, the example client pauses forwarding, tool dispatch or dataset admission as appropriate. An operator can release or reject that exact request, recording a reason. Decisions bind to the authenticated client and a digest of the inspected input, action, destination and policy version. A changed call is a new inspection. An operator decision cannot execute a tool or alter a kernel policy.
- Malformed or oversized requests get a documented client error; an unavailable required detector gets an unavailable result. Neither yields Pass. The example integration keeps the affected action pending on failure. Retrying the same request and payload returns its existing result without double-counting. Reusing the ID with changed input returns a conflict.
- The batch command preserves row order and reports completed and failed rows individually, including after a malformed record or interrupted run. Each dataset record is evaluated on its own. Only passing examples are eligible for admission by the calling pipeline. The source dataset remains intact.

## Inspection and privacy

Use explicit policy checks for declared tool permissions, approved destinations and configured sensitive-data patterns. Evaluate meaning across events with a configured local model that has no tools. Treat its response as untrusted structured data. Validate the reason and referenced event IDs. A model response can escalate to Review; it cannot override an explicit policy violation. A deployment with only deterministic checks reports that scope. A request requiring semantic session analysis returns unavailable if the local model cannot perform it.

Store a minimal receipt locally in SQLite: opaque client and request IDs, a keyed digest for retries, workflow, verdict or error, rule identifiers, event references, engine version and human decision. Use implementation-generated reason codes and safe display templates. Keep submitted text, reasoning summaries, tool arguments, secrets and model-generated excerpts out of logs, persisted receipts, alerts and error messages. The live caller may map references back to its own data. Scope receipt lookups and retries to the authenticated client. Set and document a finite receipt retention period. Reuse the existing disclosure and screening components where their semantics match.

The inspector works without Tetragon. Host events can corroborate a later investigation when the integration provides a verifiable workload identity. A proposed tool call and an observed connection remain distinct facts.

## Operator experience and acceptance

The console offers one inspection queue filterable by workflow and verdict. A detail view shows the declared scope, event types, safe reasons, evidence references, detector version and review history. The existing console's design system and dark and light mockup process apply. The developer guide includes one working example for each integration point.

Before release, on the lab guest:

1. Run an actual client with a synthetic document and a loopback tool stub. After Review, verify that the tool received zero calls. Release the exact request and verify one call. A changed destination requires fresh review.
2. Exercise ordinary and suspicious examples in each input family, including legitimate security documentation quoting a suspicious instruction. Measure false reviews, missed labelled cases, latency and unavailable results separately on held-out synthetic or consented data. Record the model, policy, corpus version and hardware. Only publish figures from that evaluation.
3. Process a mixed JSONL fixture and verify row-level decisions, errors, bounded memory, restart behaviour and an unchanged input file.
4. Exercise concurrent retries, conflicting request IDs, oversized input, missing context, model timeout, invalid evidence references and an expired receipt. Verify that fixture secrets are absent from logs, the persistent database and notifications.

The first delivery uses a single trusted Linux host, a local engine and application-supplied text. The maintainer's choice of an independent engine or licensed Nam-Shub integration is still open. API naming, size limits, the specific local model and mockup details are implementation proposals to settle against latency, memory and detection measurements.
