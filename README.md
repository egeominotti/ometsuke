<p align="center">
  <img src="brand/ometsuke-lockup.svg" alt="Ometsuke" width="720">
</p>

# ometsuke

A web UI for [Tetragon](https://github.com/cilium/tetragon) and eBPF runtime security, with AI-assisted triage.

**Status:** the ledger core runs on recorded events: it replays a recording of Tetragon events into a SQLite ledger and serves it on a loopback HTTP API with a live stream. The rest (the web console, the decision graph with its judge and LLM, the live Tetragon connection) is planned and not built yet.

The name comes from the *ōmetsuke* (大目付), the chief inspectors of the Tokugawa shogunate.

## Build and test

```sh
go test -race ./...
go run ./cmd/ometsuke -replay testdata/recordings/checkout-attack.jsonl
```

The first command runs every test, including end-to-end tests of the built binary. The second serves the console on `127.0.0.1:7070`, replaying a recorded attack; the listen address must be loopback.

Every push is checked by GitHub Actions. A release is built when a `v*` tag is pushed, as `ometsuke_<tag>_<os>_<arch>.tar.gz` for linux/amd64, linux/arm64 and darwin/arm64, with a `checksums.txt`.
