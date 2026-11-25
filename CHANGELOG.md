# Changelog

All notable changes to Ometsuke are listed here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [semantic versioning](https://semver.org/spec/v2.0.0.html): 0.0.x for fixes and for each later plan of the roadmap, 0.1.0 when the seven plans are done, 1.0.0 when the API and the data format are stable.

## [Unreleased]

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

### Fixed

- A stored login user ID or exit status outside 32 bits is refused instead of being truncated.
- A request target that is not an absolute path is answered 400; the console's clean-path redirect had echoed the opaque form `http:\host/x` as `/\host/x`, which browsers read as another host.

### Security

- Every response carries a strict Content-Security-Policy (this origin only, no inline script or style, no `data:` images, no framing), `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, same-origin opener and resource policies, and a Permissions-Policy that denies every device.
- The database and its write-ahead files are created `0600`, and earlier files are reset to it; the data directory is created `0700` (an existing directory is left as it is; the files inside are `0600`).
- A second instance on the same data directory is refused at start.
- Every hashed asset of the console is served as immutable, and a test keeps every file under `assets/` hashed.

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
