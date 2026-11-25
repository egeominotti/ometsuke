# Ometsuke implementation plans

The first prototype in [../../product-requirements.md](../../product-requirements.md) is built in seven plans. Each produces software that runs and is tested on its own; each later plan builds on the earlier ones and gets its own detailed plan when its turn comes.

| # | Plan | Delivers | Runs on | Requirements |
|---|---|---|---|---|
| 1 | [Ledger core](2026-11-25-ledger-core/README.md) | Recorded Tetragon events replayed into the ledger, queryable over the HTTP API and streamed live. The architecture tests, the domain, the ports with their fakes and contracts, SQLite | macOS | W-1 (field filters), W-2, W-3, W-4 as data and API |
| 2 | Agent interface, read | The MCP endpoint with `ledger_query`, `ledger_entry`, `process_tree`, off by default | macOS | A-1, A-2 (ledger), A-3, A-6 |
| 3 | Live Tetragon and the host | The Tetragon gRPC source, Docker container names, loss by stage, kernel capabilities, the health API | Linux VM | S-1, S-2, S-3, W-6 |
| 4 | Policies | Schema validation, load in watch mode, proof, sealed switch to enforce, reload after restart, the audit log; MCP `policies_list`, `policy_validate` | Linux VM for loading | E-1 to E-6, R-1 |
| 5 | Decisions | Graph files, CEL, the walk, the jev judge, budget, redaction and screening, cases opened | macOS with replay | J-1 to J-4, S-4, S-5 |
| 6 | Explanations and seals | The language model: explain, answer, investigate; sealing cases; MCP `cases_list`, `case_read` and the proposal tools | macOS with replay | J-5 to J-7, A-4, A-5 |
| 7 | Web interface | The React console on the generated contract, dark theme first, following the mockups; the counts behind the overview's density strip | macOS | W-5, the screens, S-6 |

For plan 3, plan a SQLite read pool beside the single writer, indexes on severity and kind, and an index on `(container_id, started)` for the bounded process tree. Today every read shares the one connection with ingest, so a slow read stalls ingest.

Plan 7 can start in parallel with plans 2 to 6 once plan 1 has fixed the contract. Liquid AI d1-ultra (J-3), replay comparison (J-8), graph editing (J-9), executing sealed actions (E-7), policy drafts from cases (E-8), sign-in (S-7) and Kubernetes (S-8) come after these seven.

For plan 6, a sealed decision's audit record stores where its reason came from: drafted by Ometsuke and accepted unchanged, edited by the operator, or written by the operator. A reason the model drafted is never recorded as the operator's own words.

For plan 7, the lineage of a process can pass the same pid twice: an exec without `clone` replaces the image in place (runc's `/proc/self/exe` becomes `/dev/fd/6`, systemd's `/proc/self/fd/16` becomes `/usr/bin/containerd`), and the older image is an ancestor with `replaced_by` set. The UI should fold such a pair into one step that names both images, and the walk should not spend its `LineageLimit` of 32 slots on replaced images: count steps by process, not by image, or raise the limit by the replacements met.
