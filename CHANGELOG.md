# Changelog

All notable changes to Ometsuke are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [semantic versioning](https://semver.org/spec/v2.0.0.html): 0.0.x for fixes and for each later plan of the roadmap, 0.1.0 when the seven plans are done, 1.0.0 when the API and the data format are stable.

## [Unreleased]

### Added

- The live Tetragon agent: `-tetragon unix:///…` connects at start; with neither `-tetragon` nor `-replay`, the first run screen connects to a socket and Ometsuke keeps it for the next start. A broken stream or a restarted agent never stops Ometsuke: it says it is reconnecting and dials again with a backoff of 1 s doubling to 30 s, and keeps the ledger. Operations `getAgent` and `connectAgent`.
- `checkSession`: the console keeps the token of a link only once Ometsuke says it is this run's, so a link with another token, opened by any page, replaces nothing.

### Changed

- A request body may name only the properties of its schema, in their exact spelling (400 otherwise).

### Fixed

- Process tree: an arrow key moves the selection in the same frame on a slower machine too. The step waited for the address to change, which the router renders in slices, so a tree of 2,000 processes showed it a frame or two late.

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

[Unreleased]: https://github.com/egeominotti/ometsuke/compare/v0.0.2...HEAD
[0.0.2]: https://github.com/egeominotti/ometsuke/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/egeominotti/ometsuke/releases/tag/v0.0.1
