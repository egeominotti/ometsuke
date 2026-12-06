# Architecture: quality

What keeps the code DRY and correct. Back to the [overview](README.md).

## 1. Single sources of truth

| Concept | Source | Everything else |
|---|---|---|
| Event model | Tetragon's protobuf, `api` v1.8.0 | One mapper into domain types, used by live and replay |
| Domain rules | `internal/domain` | Used by use cases, replay and tests; never re-implemented in handlers or the UI |
| Wire contract | `api/openapi/` (bundled into the generated `api/openapi.yaml`) | Generated into `shared/apitypes` for Go, used by both `httpapi` and `mcp`; TypeScript client types are generated from it too |
| Design values | `docs/design/tokens.json` | CSS variables and the Tailwind theme are generated from it; the seven figure colours it lacks live in `web/src/theme/figure.css` only |
| Icons | `brand/icons/*.svg` | React icon components are generated from them, and the wordmark from `brand/` |
| Fonts | `@fontsource` packages at the locked versions | Bundled by the build from `web/src/theme/fonts.css`; the seven seal characters subset from Noto Sans JP by `bun run --bun generate`; the licences in `web/public/licenses/` |
| The console build | `web/src` and `web/bun.lock` | `internal/adapter/web/dist`, built by `bun run --bun build`, committed and embedded |
| Screens | `docs/design/mockups/` | The console is checked against them pixel by pixel (`web/visual/`) |
| Policy schema | Tetragon's JSON Schema at the pinned version | Embedded in `policyschema` |
| Severity | One function in `domain/ledger` | The API sends it; the UI only displays it |
| Thresholds to verdict | `decision.Thresholds.Verdict` | Live evaluation, replay and the gauge's labels |
| Audit record | Domain methods | Persisted by `sqlite`, shown by the UI |
| Fakes | `app/port/porttest` | Every test uses these; no test defines its own fake of a port |
| Configuration | `bootstrap.Config` | Flags, environment and file only fill it |

Generated files are never edited by hand; a check in CI fails if regenerating them changes anything: `go generate ./...` for the Go API types, `bun run --bun generate` for the theme, icons, wordmark and TypeScript API types, and `bun run --bun build` for the committed console build, which must equal what the commit's sources produce.

## 2. Testing

| Layer | How it is tested |
|---|---|
| Domain | Table tests of every constructor and method. No fakes, no I/O |
| Application | Use cases against the fakes in `porttest` |
| Ports | One contract suite per port in `porttest`. The fake and the real adapter both run it, so a fake cannot drift from the real thing |
| Adapters | The contract suite, plus their own cases: golden files for `tetragonmap` from real recorded events, a SQLite database file in a temporary directory for `sqlite` |
| Architecture | `internal/archtest`: the dependency rule and the 300-line limit, as in [README.md](README.md) section 4 |
| Whole binary | Replay a recording through the built binary and check the API's answers (`e2e/`) |
| Console units | Vitest with Testing Library and jsdom: display functions, components, the client, the stream's reset and reconnect, the unavailable states (`bun run --bun test`) |
| Console identity | Every screen against its mockup in both themes, on the fixtures build: page size, pixels at a threshold derived from the closest pair of token colours, text, seal and tag colours; approved differences listed with a reason (`bun run --bun visual`) |
| Console end to end | Playwright on the built binary, both recordings: every screen, the live stream, hostile event text, keyboard use, no sideways scroll at 1024 px, and axe on every screen in both themes (`bun run --bun e2e`) |
| On a kernel | Live Tetragon, monitor-mode loads and counters on the Linux guest. The real enforcement check requires separate approval. [Lab observations](../research/lab-validation-v0.1.0.md) |

### Security rules exercised by the tests

| Rule | Test and observation |
|---|---|
| Agents inspect runtime & DFIR state without enforcement authority | The real binary advertises 28 tools (26 read-only + 2 audited non-enforcing proposal tools) over Streamable HTTP and stdio. Viewing a pending case cannot schedule a provider call. [MCP binary tests](../../e2e/mcp_test.go) · [Case reader regression](../../internal/app/cases/read_only_test.go) |
| Provider evidence stays inside the screened document | Loopback doubles capture judge and model requests. The local ledger retains its original evidence. A separate test keeps the container display name inside the document when forming the model's proposal. [Provider disclosure](../../e2e/hostile_test.go) · [Case brief regression](../../internal/app/cases/brief_boundary_test.go) |
| A person authorizes mutations | The binary checks the console origin and per-run token (or OIDC/token RBAC). Concurrent case seals produce one audit record. Policy mode changes require the matching managed copy and a human seal. [HTTP guard](../../e2e/guard_test.go) · [Case seals](../../internal/app/cases/seal_test.go) · [Policy service](../../internal/app/policies/service_test.go) |
| Hosted model use is opt-in during testing | CI uses local doubles. Separate live tests require a provider-specific activation flag and credential. [jev](../../internal/adapter/judge/jev/real_test.go) · [Liquid AI](../../internal/adapter/judge/liquid/real_test.go) · [Anthropic](../../internal/adapter/llm/real_test.go) |
| Infrastructure dependencies stay in adapters and bootstrap | The architecture test inspects imports, including those in test packages, and enforces the 300-line cap on hand-written files. [Dependency rule](../../internal/archtest/deps_test.go) · [MCP test adapter](../../internal/adapter/mcp/mcptest/client.go) |

## 3. Verified, assumed, open

- **Verified on real Linux 6.12 + Tetragon v1.8.0 (Proxmox lab VM `ometsuke-lab`):**
  - All **116 curated monitor-first TracingPolicies** (across **8 categories** and **7 starter packs**) loaded and passed schema + live kernel verification (`116/116 PASS`).
  - Live **Kernel live**, **Firewall live**, **CIS/KSPP Kernel hardening posture**, **Memory forensics** (100% cross-UID VMA/FD/NS/SHA-256 detection of real `RWX`, fileless `memfd_create`, and unlinked FDs under non-root `CAP_SYS_PTRACE` + `CAP_DAC_READ_SEARCH`), and **Host DFIR sweep** (kernel taint, hidden-PID cross-view, persistence, SUID, IOC hunter) ran against real kernel telemetry.
  - Docker `GET /containers/{id}/changes` overlay diffs feed CEL `image.added_files` on real container workloads (bind mounts and `tmpfs` remain outside Docker overlay diff scope).
- **Verified in CI & binary suites:** `CGO_ENABLED=0` static builds for `linux/amd64`, `linux/arm64`, and `darwin/arm64`; `oapi-codegen` + `openapi-typescript` drift checks; **28 MCP tools** (`26` read-only + `2` non-binding proposals) over HTTP and `mcp-stdio`; Go 1.27 Post-Quantum hybrid (`TLS 1.3 X25519MLKEM768` + `ML-DSA-65/Ed25519` + `HPKE MLKEM768X25519`) multi-node E2E and 4-VM Proxmox Linux 6.12 + Tetragon v1.8.0 lab verification; SHA-256 audit hash-chain & Ed25519 evidence bundle verification; all five LLM protocols and two judge adapters over loopback contract doubles; 105 Vitest files (`831` tests), **195** visual mockup checks, and **170+** Playwright E2E + axe accessibility checks on the built binary.
- **Open / environment-dependent:** Hosted judge threshold calibration on long-term production recordings, Linux `arm64` `Override` enforcement verification on physical hardware, and splitting large generated OpenAPI files where upstream codegen permits.

## 4. Performance

Measured, not assumed: a change for speed is kept only when its benchmark improves. The benchmarks run on our own data: the real lab recording, a synthetic recording of 300,000 lines built from it at benchmark time (`replay/replaytest`: exec IDs, pids and times vary per round, all inside 12 hours), and on the lab VM the full real export (7,916 events, `OMETSUKE_BENCH_RECORDING`).

```
go test -run '^$' -bench . -benchmem -count 10 \
  ./internal/adapter/replay/ ./internal/adapter/httpapi/ ./internal/adapter/sqlite/ ./internal/bootstrap/perf/ > new.txt
benchstat old.txt new.txt   # golang.org/x/perf/cmd/benchstat
```

The tables below come from single runs (three for the WAL bound, on the VM), which is enough for the differences they show; compare a change of a few percent with `-count 10` and `benchstat`. The long test `TestWALStaysBoundedUnderReaders` (`sqlite`, skipped with `-short`) checks the WAL bound on every full test run. Its time budgets (batch p99 and read p99, 200 ms each) are asserted only without `-race`: the race detector slows everything about tenfold, so under it the test ingests 60,000 events instead of 300,000 and only logs the times. CI runs the other tests under `-race`. The `go-wal` job runs the full WAL workload and the 20,000-publication decision burst without instrumentation. It checks the WAL and p99 budgets and the burst’s 1 ms maximum per publication. The job puts the database on tmpfs: on the runner's virtual disk a checkpoint took 190–263 ms and the batch p99 reached 176–384 ms, against 20–24 ms and 64–88 ms on tmpfs. Check them locally with `go test -run TestWALStaysBoundedUnderReaders ./internal/adapter/sqlite/`.

| Benchmark | What it measures |
|---|---|
| `replay` `BenchmarkParse`, `BenchmarkDecode` | protojson and mapping per line; whole recordings in events/s |
| `perf` `BenchmarkIngest` | recording to committed SQLite rows in a new database, events/s and allocations |
| `perf` `BenchmarkAPI` | each read operation through handler, use case, SQLite and JSON on a 300,000-entry ledger, p50/p95/p99 |
| `perf` `BenchmarkAPIUnderIngest` | `listEntries` and `getEntry` latency while 300,000 events are ingested into the same store |
| `perf` `BenchmarkIngestUnderReaders` | ingest of 300,000 events while 8 viewers read without a pause: events/s and the largest -wal file |
| `httpapi` `BenchmarkStream` | one live entry to one viewer: SSE framing, JSON and flush. `bytes/entry` is what goes on the wire; B/op divided by the 53 entries of an op is what it allocates |

Machines: **Mac**, Apple M5 Max (18 cores), macOS, Go 1.27.4 darwin/arm64; **VM**, the lab VM, AMD Ryzen 9 9950X (8 vCPU), Debian 13, kernel 6.12, Go 1.27.4 linux/amd64. One run each; ingest of 300,000 events is a single iteration, so its rate moves by about 10% between runs.

Baseline (commit of the benchmarks), Mac / VM:

| Benchmark | Mac | VM |
|---|---|---|
| Decode synthetic-300k | 153,284 events/s, 6,524 ns/event, 142 allocs/event | 106,535 events/s, 9,387 ns/event |
| Ingest synthetic-50k | 17,686 events/s, 374 allocs/event | 16,277 events/s |
| Ingest synthetic-300k | 13,727 events/s | 15,867 events/s |
| Ingest real export (7,916) | — | 18,638 events/s |
| listEntries (100) p95 | 548 µs | 815 µs |
| getEntry with lineage p95 | 61 µs | 155 µs |
| getContainerTree (2,000 of 57,000 processes) p95 | 65.7 ms | 69.1 ms |
| getDensity 24 h (300,000 rows) p95 | 113 ms | 89.8 ms |
| listEntries/getEntry under ingest p95 | 40.1 ms | 41.5 ms |
| Stream, per entry | 1,556 ns; 754 bytes on the wire, 4.1 KB allocated | 2,180 ns |

Changes, before → after, Mac / VM:

| Change | Benchmark | Mac | VM | Verdict |
|---|---|---|---|---|
| JSON: the stream encodes each entry with `json.MarshalWrite` (v2) into one buffer per stream, with options that keep v1's bytes | Stream, per entry | 1,556 → 1,256 ns; allocated 4.1 → 1.9 KB in 10.8 → 7.9 allocs (754 bytes on the wire, unchanged) | 2,180 → 1,765 ns | kept |
| JSON: row lists decode with `json.Unmarshal` (v2, invalid UTF-8 kept as U+FFFD), and `[]` skips the codec | listEntries (100); 500 | 400 → 394 µs, 5,629 → 5,036 allocs; 1,696 → 1,600 µs | 525 → 487 µs; 2,647 → 2,516 µs | kept |
| JSON: v2 API for the API's responses (the generated strict server already writes through `json.Encoder`) | `httpapi` `BenchmarkJSON`, page of 100 | v1 Encoder 67.7 µs, v2 MarshalWrite 68.4 µs | 81.0 vs 82.2 µs | not changed: no gain |
| JSON: `bytedance/sonic` v1.15.5 (measured outside the repository) | page of 100, `ConfigStd` | 94.9 µs vs v1 73.0 µs (slower on arm64) | 48.1 vs 94.5 µs | rejected: slower on darwin/arm64, and JSON is under a fifth of `listEntries` |
| SQLite: each statement prepared once per transaction (`txn`), not once per row | Ingest synthetic-50k; getEntry | 17,343 → 39,128 events/s; 55 → 47 µs | 16,277 → 34,404 events/s (whole SQLite change) | kept |
| SQLite: `Read` on a pool of 4 `query_only` connections beside the one writer (WAL); `view` reads only through it | reads under ingest p95 | 40.1 ms → 0.67 ms | 41.5 → 1.11 ms | kept |
| SQLite: index `(container_id, started DESC, exec_id DESC)` replaces `(container_id)` (migration 4) | getContainerTree p95 | 65.7 → 5.3 ms | 69.1 → 10.8 ms | kept |
| SQLite: container list by a loose index scan (needed once the old index went: 5.8 → 9.9 ms without it) | listContainers p95 | 6.4 ms → 36 µs | 5.6 ms → 104 µs | kept |
| SQLite: bound the -wal file: a checkpoint (`TRUNCATE`) behind a read gate once it reaches 16 MB, and `journal_size_limit` 8 MB (fix round 1; numbers from 3 runs on the VM) | 300k ingest under 8 readers: largest -wal; ingest events/s; batch p99 | 199 → 22 MB; 6,437 → 7,315 events/s | 153–314 → 22 MB; 7,422 → 9,305 events/s (mean); `TestWALStaysBoundedUnderReaders`: -wal ≤ 21.4 MB, batch p99 42–45 ms, the longest checkpoint 13.7 ms; with bounded waits (fix round 2) batch p99 41–50 ms, read p99 21 ms, max 31 ms | kept: inside the budget (64 MB, 200 ms) |
| …the same change, without readers | ingest synthetic-50k; synthetic-300k; listEntries; reads under ingest p95 | 38,379 → 38,415 events/s; 382 → 381 µs | 35,025 → 35,131; 32,078 → 32,380 events/s; 511 → 508 µs; 1.12 → 1.15 ms | kept: no loss (the gate costs a read lock per Read; a stat of the -wal file per commit) |
| SQLite: `cache_size` 16 MiB per connection (64 MiB gained nothing more) | getDensity 24 h p95 | 111 → 99 ms | 89.8 → 82.9 ms | kept |
| SQLite: `synchronous=NORMAL`; `mmap_size` 256 MiB | ingest, reads | no change beyond noise | — | rejected: no gain, so no durability traded |
| SQLite: keep `(container_id)` beside the new index | ingest synthetic-50k | 37.4k → 34.8k events/s | — | rejected |
| SQLite: `ncruces/go-sqlite3` v0.38.0 (wasm2go) on the same code, outside the repository | ingest synthetic-300k; getDensity 24 h | 27,076 vs 26,214 events/s (1.03×); 84 vs 95 ms | 31,077 vs 32,066 events/s (0.97×); 93.6 vs 79.1 ms | rejected: far from 1.3× on ingest; binary 31.7 vs 27.0 MB |
| SQLite: `modernc.org/sqlite` v1.64.0 | — | — | — | not published: the changelog lists it (2026-11-23, an opt-in VFS lock API only) but the module proxy and GitLab tags end at v1.63.0, which we use |
| protojson: one message reset and reused per line (`BenchmarkParseReused`); `DiscardUnknown` and the reused line buffer were already in place | Parse, per line, mean of 8 | 6,182 → 6,119 ns (1%, noise), 141 → 140 allocs | 9,066 → 9,094 ns | rejected: no gain; decode also runs beside the store, at 3 to 4 times ingest's rate, so it is not what ingest waits for |
| protojson: `sudorandom/protojsonx` v0.0.10, runtime tables (information only: experimental, unsafe) | Parse, per line | 2,925 ns, 39 allocs (2.1×) | 2,958 ns (3.1×) | not adopted, per the ruling |

### Entry filters on the lab VM

Three runs used the Proxmox guest's virtual disk, Go on linux/amd64 and `GOMAXPROCS=4`. Each read benchmark queried a 300,000-entry ledger through HTTP. Each ingest sample built another ledger from 300,000 synthetic events. The table gives the median read p95 and median ingest throughput across runs.

| Additional indexes | `min_severity=high` p95 | `kind=kprobe` p95 | Ingest, events/s (range) |
|---|---:|---:|---:|
| None | 1,311 µs | 1,320 µs | 17,226 (13,951–19,882) |
| Severity and kind | 1,350 µs | 829 µs | 14,703 (12,473–18,630) |
| Kind only | 1,335 µs | 818 µs | 14,060 (13,362–18,635) |

Each candidate index started with the named filter column, followed by `at DESC, id DESC`. The severity index gave no measured read improvement. The kind index reduced the kprobe p95 by 38%, while its median ingest rate fell 18.4%. Both candidates missed the acceptance threshold of improved reads with less than 5% ingest loss, so this measurement produced no migration.

## 5. Supply chain

- Every GitHub Action is pinned to a full commit SHA, resolved with `gh api`; Dependabot proposes updates weekly for Go modules, actions and the console's packages.
- CI runs `govulncheck` on the Go code and `bun audit --prod --audit-level high` on the console's runtime packages; installs use the lockfiles only (`go.sum`, `bun install --frozen-lockfile`).
- A release is built from the tagged commit only when CI concluded `success` on a push of that commit to `main` (the release checks it through the GitHub API instead of running CI again, and fails closed), in jobs that use no cache and write nothing into the checkout, so each binary is stamped `vcs.modified=false` with the tagged revision, which the release checks (`go version -m`); each archive unpacks into one directory, `ometsuke_<tag>_<os>_<arch>/`. It is made only when `web/package.json` and `api/openapi.yaml` state the tag's version. It carries CycloneDX SBOMs (`cyclonedx-gomod` per target; the locked dependency inventory for the console's runtime packages plus the build-time packages whose output the build embeds, listed in `.github/scripts/embedded-build-packages.txt`), `THIRD_PARTY_NOTICES` in each archive (`.github/scripts/third-party-notices.sh`, from the same list), `checksums.txt`, and, while the repository is public, a build-provenance attestation of each archive, SBOM and `checksums.txt` (`actions/attest-build-provenance`). The job that writes the SBOMs and notices installs packages and holds no write or signing permission; the job that signs and publishes checks nothing out and runs no package code. A run started by hand is a dry run: it builds and checks everything and never attests or publishes.
