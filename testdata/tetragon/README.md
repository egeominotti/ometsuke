# Captures of the Tetragon agent

## info.json

Tetragon's answer to `GetInfo`, as protojson laid out with one probe and one setting per line: the agent's name and version, the kernel features it probed, in the order it sent them, its configuration (`conf`, each value an `Any`) and its build. `tetragontest` answers it by default, and the lab test `TestLabInfo` compares the real agent's probes with it.

Taken on 2026-11-25 at 18:44:01 UTC on the lab VM `ometsuke-lab` (Debian 13, kernel 6.12.118, Tetragon v1.8.0 as a systemd service; `sudo tetra version --server` printed `CLI version: v1.8.0` and `Server version: v1.8.0`), from a checkout of this repository, with:

```sh
sudo env PATH="$PATH:/usr/local/go/bin" GOMODCACHE="$(go env GOMODCACHE)" GOCACHE=/tmp/ometsuke-gocache \
  OMETSUKE_LAB_TETRAGON=unix:///var/run/tetragon/tetragon.sock \
  OMETSUKE_LAB_CAPTURE_INFO="$PWD/testdata/tetragon/info.json" \
  go test -count=1 -run TestLabCaptureInfo ./internal/adapter/tetragon/
```

`sudo` because the socket is `root:root`, mode 0660. The capture is not the output of `sudo tetra info`, which the plan named: `tetra info` decodes the answer into a Go map before printing it (`pkg/tetragoninfo/info.go` `Decode` at v1.8.0), so its probes come out sorted by name and their order is lost. Both were taken; they hold the same 23 probes with the same values and the same 103 configuration keys with the same values.

What it shows, and what the adapter relies on:

- The probes come in the order of `bpf.FeatureProbes` (`pkg/bpf/detect_linux.go`), starting with `override_return`. Every probe carries `Enabled`.
- The configuration's order changes from one call to the next: Tetragon walks `viper.AllSettings()`, a Go map (`encodeConf` in `pkg/tetragoninfo/info.go`). Its values are `StringValue` (48, durations included, as `"15s"`), `BoolValue` (34), `Int64Value` (19) and `ListValue` (2, both empty). `encodeConf` also knows `DoubleValue` and lists of ints, and sends the key without a value for a type it cannot wrap; none occurs here.

Reviewed before committing for anything that is not a path, a size or a flag, to be replaced by `"[removed]"`: nothing had to be. The values are paths (`export-filename`, `bpf-lib`, `tracing-policy-dir`, the socket in `server-address`), sizes and counts, flags, log settings, and the health server's port `:6789`; every TLS file, kubeconfig and cluster name is empty, and `build` holds only `goVersion` `go1.27.3` (commit, time and modified are empty).
