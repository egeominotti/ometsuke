# Install Ometsuke

Ometsuke is free and open source under the MIT License.

## One command

```sh
curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh
ometsuke demo
```

The installer detects the platform (Linux `amd64` or `arm64`, macOS `arm64`),
downloads the latest GitHub release, and verifies the archive's SHA-256 against
the release's `checksums.txt` before it extracts anything. It then installs for
your account as described below. Pass options after `sh -s --`:

| Option | Effect |
|---|---|
| `--version vX.Y.Z` | Install that release instead of the latest (`OMETSUKE_VERSION`) |
| `--bin-dir DIR` | Install into `DIR` (`OMETSUKE_BIN_DIR`) |
| `--verify-provenance` | Also check the GitHub build attestation with `gh attestation verify` |
| `--stack standalone` | Linux, as root: install Tetragon, Ometsuke and systemd units |
| `--stack hub` | Linux, as root: install a fleet hub without Tetragon |
| `--stack agent --hub-url URL [--node-id ID]` | Linux, as root: install a node agent; set `OMETSUKE_FLEET_TOKEN` |

`--stack` runs the verified archive's own
[`install-stack.sh`](../scripts/install-stack.sh). That script downloads
Tetragon v1.8.0 from Cilium's GitHub release, checks it against the checksum
file published beside it, and runs Tetragon's installer as root. Run as root without `--stack`, the installer stops:
the per-user install never needs administrative privileges. To install from an
internal mirror, set `OMETSUKE_DOWNLOAD_URL` to an `https://` or `file://`
location holding a `latest` file with the tag and one `<tag>/` directory per
release.

To read the script first, download it with `curl -fsSLO`, inspect it, then run
`sh get.sh --help`.

## Per-user install

Install to your own account on Linux or macOS. The default destination is
`$HOME/.local/bin/ometsuke`. The installer takes no administrative privileges
and starts no service. It leaves system configuration and sockets alone.

After first run, **AI help** can explain the available connection and provider settings. For the live investigation workflow, including a sample signal and how to check the resulting policy, see the [threat investigation guide](threat-investigation.md).

### From a release archive

Verify the archive against the checksums and provenance published with the
release before extracting it. Run the installer and start the demo from the
extracted directory.

```sh
./install.sh
ometsuke demo
```

The archive contains the executable for its named platform. The installer
copies it locally and needs no Go toolchain or network connection.

### From source

Use the Go version named by `go.mod` and run these commands from a checkout.

```sh
./scripts/install.sh
ometsuke demo
```

This builds the single Go executable with its embedded console. Go can fetch
missing modules. The embedded console needs no JavaScript runtime.

## Choose a destination or upgrade

If `$HOME/.local/bin` is outside your `PATH`, run
`"$HOME/.local/bin/ometsuke" demo` directly. Use `--bin-dir` to install into
a different directory, including a path with spaces.

```sh
./install.sh --bin-dir "$HOME/Tools and utilities/bin"
"$HOME/Tools and utilities/bin/ometsuke" demo
```

Run the newer installer against the same directory to upgrade. It uses the
adjacent `.ometsuke-install.sha256` receipt to recognize previous installs.
An unrelated file, symlink or modified executable is refused. Move it yourself
or choose another destination. If an installation was forcibly stopped and
its lock remains, remove the empty `.ometsuke-install.lock` directory only
after confirming the installer exited. To uninstall, remove the executable
and its receipt from your chosen directory.

`ometsuke demo` prints a loopback link and opens the embedded console on
eleven synthetic events in a temporary ledger. Choose **Enforce → Firewall** and select **checkout-demo.service** to inspect the bundled read-only network history. Press Ctrl-C to stop it and
remove the temporary ledger. For a live agent, see the
[operations guide](operations.md).
