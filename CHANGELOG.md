# Changelog

All notable changes to Ometsuke are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [semantic versioning](https://semver.org/spec/v2.0.0.html): 0.0.x for fixes and for each later plan of the roadmap, 0.1.0 when the seven plans are done, 1.0.0 when the API and the data format are stable.

## [Unreleased]

## [0.2.0] - 2026-12-17

### Security

- Go 1.27.5 (toolchain and Docker build images) fixes the standard-library advisories GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http`, `net/http/httputil`, `encoding/json` and `mime/multipart`.
- `golang.org/x/net` v0.64.0 fixes GO-2026-7051 (excessive CPU in IDNA processing, reachable through `net/http/httputil.ReverseProxy`).

### Changed

- Ometsuke is now licensed under the MIT License. Releases up to v0.0.2 remain under Apache-2.0. The public site and README no longer carry plans, pilots or gated documentation: the project, its documentation and every feature are free.

### Added

- One-line installer `scripts/get.sh`: downloads a GitHub release, verifies its SHA-256 against `checksums.txt` (optionally its build attestation) and installs per user; `--stack standalone|hub|agent` runs the archive's `install-stack.sh` on Linux as root. Linux archives now ship `install-stack.sh`.
- Live console demo on the documentation site at `/demo/`: the real console's fixtures build, with synthetic data and no network calls.
- OpenID Connect (PKCE + JWKS RS256/ES256/EdDSA), static bearer token auth, RBAC roles (`viewer`, `operator`, `admin`), TLS (`-tls-cert`/`-tls-priv`), and non-loopback listener gating (`S-7`). Authenticated operator identities are stamped directly on audit seals.
- Multi-host hub endpoints (`/api/v1/fleet/*`, `/api/v1/nodes*`), SQLite fleet node/policy storage (`0021_fleet_nodes.sql`), and the `ometsuke agent` node agent for streaming Tetragon events, heartbeats and monitor-first policy sync (`S-8`).
- Curated monitor-first TracingPolicy catalog (`policies/`: reverse-shell, credential-theft, crypto-miner, container-escape, anomalous-egress), curated decision graphs (`graphs/catalog/`), and the `ometsuke benchmark` Section 7 evaluation harness.
- Enterprise alert & SIEM delivery channels (Slack Block Kit, PagerDuty Events API v2, Syslog RFC 5424 over TCP/TLS, OTLP/HTTP `/v1/logs`) and explicitly sealed response actions (`E-7`: `POST /api/v1/actions/execute` for `kill-process`, `pause-container`, `isolate-container`).
- Turnkey Kubernetes Helm chart (`deploy/helm/ometsuke/`) and single-command Linux stack installer (`scripts/install-stack.sh`). [Fleet and Auth guide](docs/fleet-and-auth.md)
- Unified OpenAPI contracts and React console UI for enterprise alert channels (Slack, PagerDuty, Syslog, OTLP), OIDC/token RBAC identity and sign-out in Operator menu, multi-node Fleet management (`/nodes` + ledger `node` filter), curated policy and graph catalogs (`/policies/load?catalog=1`, `/graphs/catalog`), and sealed E-7 response execution (`/actions/execute`).
- MCP non-enforcing proposal tools (`policy_propose`, `case_recommend`) stored outside `kept_policies` with mandatory `agent-proposal` audit attribution (`A-4`/`A-5`), plus local monitor-first unproven policy drafting directly from any case (`E-8`: `/api/v1/decisions/{id}/policy-draft`).
- Decision graph `investigated` step (`J-7`), comparative replay across graph revisions or thresholds (`J-8`: `POST /api/v1/graphs/compare` and `/graphs/compare`), and visual/YAML Decision Graph Editor with atomic `0600` sealed saves and hot-reload (`J-9`: `/api/v1/graphs/{name}/source`, `POST /api/v1/graphs/validate`, `PUT /api/v1/graphs/{name}`, and `/graphs/editor`).
- Linear in-place `exec` replacement folding (`ledger.FoldExecReplacements` and Process tree folding) and read-only Docker container overlay diff enrichment (`GET /containers/{id}/changes` exposed as `image.changes_known` and `image.added_files` in CEL).

## [0.1.0] - 2026-11-27

The seven prototype plans are complete, following the version convention for 0.1.0. [Roadmap](docs/superpowers/plans/README.md) · [Lab evidence and remaining checks](docs/research/lab-validation-v0.1.0.md)

### Runtime and delivery

- Email delivery records its attempt before the SMTP relay can accept it. If the final acknowledgement is lost, Alert shows the Message-ID and pauses automatic retries. An operator can record the original relay's verified outcome or queue a confirmed non-delivery for its original destination. [Alert delivery](docs/alerts.md)
- Slow audit downloads release SQLite readers between pages. Provider settings remain readable during a save, alert receipts survive an orderly shutdown after acknowledgement, and cancelled alert and firewall operations leave the queue. Health attributes loss samples to their connection across reconnects.
- Case explanations recover in bounded pages, retry interrupted reads and reuse a generated result when retrying a database write. SQLite counts the cases, and Overview loads only the two it displays. The MCP stdio command cancels outstanding tool calls on shutdown and can exit when its client stops reading.
- First run and Process tree refresh when the event stream connects. Deep ledger pages seek directly to the cursor, repeated process observations share one write per process, and case links use one indexed query. Disabled notification channels sleep until re-enabled. [Console runtime review](docs/research/console-runtime-review.md)
- Model usage preserves explicitly reported zero token counts. The firewall saves already drained evidence during graceful shutdown, and the development stack checks that its browser endpoint can reach the gateway.

- The dashboard, CI and release workflows run JavaScript with the project's pinned Bun version. The development launcher supports hot reload against the Docker Compose lab. CI checks the console build, runs the browser suites and verifies the release toolchain.
- The judge honors a rate-limit response whose body is interrupted. Binary test servers now bind an available loopback port directly. The lab guest reclaims old Go cache objects when disk space runs low. [Lab cache maintenance](docs/lab-cache.md)
- Ledger density reads use a 30-second SQLite rollup table, container/policy/severity/kind/alert-peer queries use ordered and partial indexes without temporary B-trees, SQLite row scanners and process batch upserts cut heap allocations, evaluation matching batches store reads, and evidence screening runs a single-pass zero-allocation Aho-Corasick automaton. Model endpoints fall back to IPv6 loopback for `localhost`, singleflight caches and case workers handle panics and shutdown cleanly, and the console fixes cross-tab operator token refresh, Case Q&A poll deduplication, AI help focus/draft retention, protection poll cancellation, stream teardown, custom egress bounds, autonomy instrument refresh, watch-mode titles, and O(1) live ledger buffering.

- **Watch → Alert → Notification channels** adds SMTP email and Telegram alongside webhooks. Each channel has its own opt-in, delivery receipts and retries. The plain console URL shows all three forms and the operator link enables saves. A development Compose stack runs synthetic activity and local receivers for each channel. [Alert guide](docs/alerts.md) · [Docker Compose lab](docs/development-compose.md)

- Linux installations can use a supervised systemd service with private operator-link delivery. [Service setup](docs/systemd.md)
- `ometsuke backup-ledger` writes an owner-only, integrity-checked SQLite snapshot while the console is running. [Backup and recovery](docs/backup-recovery.md)
- **Enforce → Firewall** opens outbound TCP observations and reviewed destination allowlists for individual Linux workloads, with 60-second trials, alerts and local recovery. The page identifies live, recorded and simulated data. [Workload firewall](docs/workload-egress.md)

### Added

- Alert records supported anomalies as the ledger is ingested. A configurable webhook delivers them in the background with retries and a stable notification ID. The console links findings to their evidence and shows delivery receipts. [Alert guide](docs/alerts.md)

- Overview offers 1, 5, 15, 30 and 60 minutes of recorded data and a real-time view of the current minute. Events shows the active Tetragon filter or why there is no live filter.
- A user-local installer works from source and extracted release archives. The first-run guide opens a private example with `ometsuke demo`.
- Live Unix gRPC, first-run connection and reconnect, with Docker enrichment and sampled event loss by stage. [Tetragon operations research](docs/research/tetragon-operations.md)
- Versioned decision graphs with bounded CEL, provider and version pins, the embedded `exec-in-container` revision and optional jev or Liquid AI adapters. A read-only preview walks the newest 200 local ledger entries at most and reports missing judgments separately.
- Cases with numbered evidence, configurable explanations and answers over Anthropic Messages, OpenAI Chat Completions and Responses, Gemini and Ollama, entry insights and operator seals. Sealing records a decision and its reason provenance.
- Decision graphs display the installed revision, its starting condition, directed branches and terminal outcomes. Operators can inspect each step and open a recorded case that followed the same revision.
- AI help throughout the console, including first run, audit, provider settings and individual graph steps. Local guidance remains available before a model is configured.
- Threat signals correlate temporary executable starts with later TCP connect observations from the same execution, and surface monitored opens of account databases. Findings link to ledger evidence and offer a scoped watch. A correlated connection also offers a reviewable, monitor-first socket policy.
- Autonomous protection supports a separately sealed temporary directory, automatic monitoring and a bounded, evidence-checked AI assessment for exact socket responses. Each proposed block requires its own operator seal. Operators can inspect withheld and applied counts and revoke the delegation.
- Model usage lists recorded language-model and judge operations, reported and estimated token counts, missing usage, HTTP attempts and retries, request latency, outcomes and estimated cost. The report filters by UTC date, protocol, model and operation.
- Protection profiles can monitor one verified policy load, open an audited review on a fresh withheld action and pause when its load or counters change. The operator can disarm the profile or open the existing enforcement review.
- Guided policy setup for file opens or TCP connections by exact path or directory. Each draft shows its YAML and schema result before an operator can seal its load.
- Policy schema validation, monitor-mode loading, live status, sealed mode changes and restore of absent managed copies in monitor mode. An operator can edit a kept policy as a new draft, validate its new name and seal its load in watch mode. [Policy research](docs/research/tetragon-tracing-policy.md)
- An append-only application audit with NDJSON export. Operators can configure the language model, jev, Liquid AI, and the daily budget from Settings. Changes apply to new calls and persist in an owner-only file.
- Configuration from flags, environment and an owner-only `KEY=VALUE` file, with provider and daily budget settings.
- The `/mcp` Streamable HTTP endpoint, off by default, with nine read-only tools and the `ometsuke mcp-stdio` bridge.
- A 129-entry synthetic replay fixture preserves the event sequence and process relationships from a monitored lab scenario. Its end-to-end test opens a case using a loopback judge. [Recording provenance](testdata/recordings/README.md#scenario-download-runjsonl)

New OpenAPI operations:

- `checkSession` checks the console's run token at `POST /api/v1/session`.
- `getProviderConfiguration` and `updateProviderConfiguration` read and save the provider configuration.
- `assist` answers a section question and optionally returns a watch policy draft for review.
- `getAgent` reads connection state.
- `connectAgent` connects to and saves a local agent socket.
- `getStatus` reads the console's instruments.
- `getHealth` reads the health report.
- `getHealthOverview` reads the overview's health clause.
- `listAudit` reads recent audit rows.
- `exportAudit` streams the audit in NDJSON.
- `listPolicies` reads the policy catalog.
- `getPoliciesOverview` reads the overview's policy clause.
- `getPolicy` reads one policy and its proof.
- `getEnforcePreview` reads the effect and evidence for switching mode.
- `validatePolicy` checks policy text locally.
- `loadPolicy` records a seal and loads a policy in watch mode.
- `enforcePolicy` applies an explicitly sealed switch to enforce.
- `watchPolicy` applies an explicitly sealed return to watch.
- `listDecisions` reads the case desk.
- `getDeskOverview` reads the overview's desk clause.
- `getCase` reads the route, evidence and explanation of one case.
- `sealCase` records an operator's decision.
- `askCase` asks about a case's evidence.
- `getEntryInsight` reads an entry's case link or insight.
- `getProcessInsight` reads a process's newest linked case.
- `getGraphs` reads graph revisions and measurements.
- `replayGraph` previews one loaded revision using local evidence and matching recorded judgments.
- `getSettings` reads the running settings.

### Changed

- The console connects every section to the runtime API. Operations needing an unavailable source return a `not_configured` problem and the console explains what to set.
- `Problem.code` gives callers a stable classification, including `not_configured`, `conflict`, `seal_required`, `budget_exhausted` and the request-guard refusals.
- A request body may name only the properties of its schema, in their exact spelling (400 otherwise).
- The existing database migrates in place. A binary from an older release refuses a database at a newer schema version. Copy the data directory before upgrading if you may roll back.

### Fixed

- Process tree: an arrow key moves the selection in the same frame on a slower machine too. The step waited for the address to change, which the router renders in slices, so a tree of 2,000 processes showed it a frame or two late.

### Security

- Exact file watch candidates require a resolved Tetragon file argument. SQLite migration 0012 preserves previous entries for inspection. Use fresh evidence or replay the original recording to establish this property for a new file watch.

- Mutations require the console's per-run token, a same-origin request and a schema-matching JSON body. The one-time link delivers the token in its fragment, and `checkSession` validates it before the console stores it.
- A configured provider receives bounded, redacted and numbered evidence. References outside the supplied document are discarded. Model output cannot apply a policy or a case action.
- Credentials are read from the environment or a regular `0600` file. Settings exposes provenance. The read-only MCP endpoint stays behind the Host check, refuses foreign origins and receives no token.
- Mode changes use the checked text and the current managed policy identity. Reconnect restores only absent copies in monitor mode. Direct Tetragon socket access remains privileged. [Security policy](SECURITY.md) · [Runtime](docs/architecture/runtime.md)

## [0.0.2] - 2026-11-25

The web console, embedded in the binary.

### Added

- The web console (React, TypeScript, Vite), built into `internal/adapter/web/dist`, embedded in the binary and served at `/` by the same loopback listener as the API, behind the same Host check. No second listener, no CORS, nothing loaded from another host.
- Live screens on the real API and the live stream: Overview (the event density strip, the newest entries), Events (the ledger with filters by kind, policy, severity and container, and the detail of an entry) and Process tree (everything that ran in a container, by who started what). A first-run screen while the ledger is empty.
- The screens of the later plans, built from the mockups: Decisions and the case with its seal, Decision graphs, Policies, the policy detail and the sealed confirmation of enforcement, Health, Audit log and Settings. In this release they show "Not available yet": the console never shows invented data.
- A dark and a light theme that follow the operating system; the Operator menu overrides the choice and remembers it.
- Two operations in the contract, `listContainers` and `getDensity`.
- A recording of real Tetragon v1.8.0 events from a Debian 13 lab VM, `testdata/recordings/lab-docker-exec.jsonl`, with end-to-end tests on it.
- Tests of the console: unit tests (Vitest), an identity check of every screen against its mockup in both themes, and end-to-end tests of the built binary in Chromium with an accessibility check (axe) of every screen in both themes.
- Benchmarks of decode, ingest, the API and the stream on the project's own data, with the results in `docs/architecture/quality.md`.
- CI checks the console: lint, types, unit tests, generated sources, the committed build, identity, end to end and `pnpm audit`.
- Releases carry CycloneDX SBOMs (Go modules per target, the console's packages), `THIRD_PARTY_NOTICES` in each archive, build-provenance attestations of the archives, the SBOMs and `checksums.txt` while the repository is public, and the two recordings for the quick start. A release is made only when `web/package.json` and `api/openapi.yaml` state the tag's version.
- `LICENSE` (Apache-2.0), `SECURITY.md`, `CONTRIBUTING.md` and this changelog.

### Changed

- The ledger records the process of every event, not only of execs and exits, and maps the exit status, the event's parent, the working directory, the login user ID, and an image replaced in place by an exec without `clone`.
- Containers are named by their short or full Docker ID, matched by a bounded prefix lookup.
- SQLite: statements are prepared once per transaction (ingest about twice as fast); reads use a pool of four `query_only` connections beside the single writer (reads during ingest from 40 ms to 0.67 ms at p95); a `(container_id, started, exec_id)` index serves the process tree (66 ms to 5.3 ms at p95); `cache_size` is 16 MiB per connection.
- SQLite: the write-ahead log is bounded under continuous readers. Once it reaches 16 MB, a checkpoint runs behind a short read gate; over 300,000 events with 8 readers the file stays near 22 MB, where it had grown to 153–314 MB on the VM and 199 MB on the Mac.
- The stream and the row lists are encoded with `encoding/json/v2`.
- The contract states that an exit by a signal has status 0, as Tetragon reports it.
- Contract changes from 0.0.1, all from naming containers by their Docker ID:
  - `getContainerTree` of a container the ledger has never seen answers 404 with a `Problem`; 0.0.1 answered 200 with an empty tree.
  - A container ID that is not 12 to 64 hex characters, in `getContainerTree` or in the `container` filter of `listEntries`, answers 400; so does one that matches more than one stored container, unless a stored ID equals it.
  - `listEntries?container=web`, a container's name rather than its ID, answers 400; 0.0.1 answered 200 with an empty page.
- Release archives unpack into one directory, `ometsuke_<version>_<os>_<arch>/`, instead of into the current one.
- A checkpoint of the write-ahead log that gives up on one of its bounded waits is logged at debug level; five in a row, or any other failure, log one warning.

### Fixed

- Release binaries are stamped `vcs.modified=false` with the tagged revision. 0.0.1 wrote each archive into the checkout before building the next binary, so its linux/arm64 and darwin/arm64 binaries say `vcs.modified=true`. The release now writes outside the checkout and checks the stamp of every binary.
- A stored login user ID or exit status outside 32 bits is refused instead of being truncated.
- A request target that is not an absolute path is answered 400; the console's clean-path redirect had echoed the opaque form `http:\host/x` as `/\host/x`, which browsers read as another host.

### Security

- Every response carries a strict Content-Security-Policy (this origin only, no inline script or style, no `data:` images, no framing), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device. Every answer under `/api` carries `Cache-Control: no-store`, so no cache keeps ledger data.
- The database and its write-ahead files are created `0600`, and earlier files are reset to it; the data directory is created `0700` (an existing directory is left as it is; the files inside are `0600`).
- A second instance on the same data directory is refused at start.
- Every hashed asset of the console is served as immutable, and a test keeps every file under `assets/` hashed.

### Upgrading from 0.0.1

- The database migrates in place at the first start of 0.0.2. After that, 0.0.1 refuses to open it ("database was created by a newer ometsuke"); copy the data directory first if you may go back.
- Rows written by 0.0.1 keep what 0.0.1 knew: no exit codes, login user IDs or working directories, and an image that an exec replaced in place still reads as running. The events were not stored raw, so nothing can fill them in. For the full picture, replay the recording into a new data directory (`-data`).

## [0.0.1] - 2026-11-25

The ledger core.

### Added

- Replay of a recording of Tetragon events (its JSON export, `tetra getevents -o json`) into a SQLite ledger, at the recorded pace or as fast as possible.
- The domain of the ledger: entries, their kind and severity, the gaps an event arrived with, processes, lineage and containers.
- A loopback HTTP API from the contract in `api/openapi.yaml` (`listEntries`, `getEntry`, `getContainerTree`), with a live stream of new entries over server-sent events. The listener refuses a non-loopback address, and every request whose Host is not loopback gets 403.
- Clean architecture with ports, one shared fake per port and a contract suite that the fake and the real adapter both pass; `internal/archtest` enforces the dependency rule and the 300-line limit.
- End-to-end tests that build the binary and check it from outside.
- CI on every push and pull request, and release archives for linux/amd64, linux/arm64 and darwin/arm64 with `checksums.txt`.

[Unreleased]: https://github.com/egeominotti/ometsuke/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/egeominotti/ometsuke/compare/v0.0.2...v0.2.0
[0.1.0]: https://github.com/egeominotti/ometsuke/compare/v0.0.2...v0.1.0
[0.0.2]: https://github.com/egeominotti/ometsuke/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/egeominotti/ometsuke/releases/tag/v0.0.1
