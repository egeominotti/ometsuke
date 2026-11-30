#!/usr/bin/env bash
set -euo pipefail

# Prevent macOS BSD cp/tar from emitting AppleDouble (._*) files or xattr metadata.
export COPYFILE_DISABLE=1
export COPY_EXTENDED_ATTRIBUTES_DISABLE=1

# Builds a self-contained, zero-internet air-gapped Linux deployment bundle
# containing: static CGO_ENABLED=0 binary, all 116 curated TracingPolicies,
# all 18 CEL decision graphs, Helm chart, hardened systemd units, offline
# installer script, and SHA-256 checksums.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ARCH="${1:-amd64}"
VERSION="${2:-$(git -C "$ROOT_DIR" describe --tags --always --dirty 2>/dev/null || echo dev)}"
OUT_DIR="${3:-$ROOT_DIR/dist}"

case "$ARCH" in
  amd64|arm64) ;;
  *) echo "Unsupported arch: $ARCH (use amd64 or arm64)" >&2; exit 2 ;;
esac

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT

BUNDLE_NAME="ometsuke-airgap-${VERSION}-linux-${ARCH}"
BUNDLE_ROOT="$STAGE/$BUNDLE_NAME"
mkdir -p "$BUNDLE_ROOT"/{bin,policies,graphs,helm,systemd} "$OUT_DIR"

echo "==> Building static Linux/$ARCH Ometsuke binary ($VERSION)"
(
  cd "$ROOT_DIR"
  CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o "$BUNDLE_ROOT/bin/ometsuke" ./cmd/ometsuke
)

echo "==> Bundling curated policies, decision graphs, and Helm chart"
cp -R "$ROOT_DIR/policies/." "$BUNDLE_ROOT/policies/"
cp -R "$ROOT_DIR/graphs/." "$BUNDLE_ROOT/graphs/"
cp -R "$ROOT_DIR/deploy/helm/ometsuke" "$BUNDLE_ROOT/helm/"

cat >"$BUNDLE_ROOT/systemd/ometsuke-hub.service" <<'EOF'
[Unit]
Description=Ometsuke eBPF Runtime Security Hub
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=ometsuke
Group=ometsuke
EnvironmentFile=-/etc/ometsuke/hub.env
ExecStart=/usr/local/bin/ometsuke -data=/var/lib/ometsuke -operator-link=file -require-four-eyes=true
Restart=on-failure
RestartSec=5s
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/ometsuke
PrivateTmp=true
CapabilityBoundingSet=

[Install]
WantedBy=multi-user.target
EOF

cat >"$BUNDLE_ROOT/systemd/ometsuke-agent.service" <<'EOF'
[Unit]
Description=Ometsuke Post-Quantum Fleet Node Agent
After=network-online.target tetragon.service
Wants=network-online.target

[Service]
Type=simple
User=ometsuke-agent
Group=ometsuke-agent
EnvironmentFile=-/etc/ometsuke/agent.env
ExecStart=/usr/local/bin/ometsuke agent -credentials=/var/lib/ometsuke-agent/credentials.json -tetragon=unix:///var/run/tetragon/tetragon.sock -deadman-timeout=60s
Restart=always
RestartSec=5s
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/ometsuke-agent
PrivateTmp=true
AmbientCapabilities=CAP_SYS_PTRACE CAP_DAC_READ_SEARCH
CapabilityBoundingSet=CAP_SYS_PTRACE CAP_DAC_READ_SEARCH

[Install]
WantedBy=multi-user.target
EOF

cat >"$BUNDLE_ROOT/install-airgap.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
echo "==> Verifying offline bundle SHA-256 checksums..."
(cd "$HERE" && sha256sum -c SHA256SUMS.txt >/dev/null)
echo "==> Provisioning dedicated service users..."
id -u ometsuke >/dev/null 2>&1 || useradd --system --home-dir /var/lib/ometsuke --shell /usr/sbin/nologin ometsuke
id -u ometsuke-agent >/dev/null 2>&1 || useradd --system --home-dir /var/lib/ometsuke-agent --shell /usr/sbin/nologin ometsuke-agent
echo "==> Installing ometsuke binary, curated policies, and systemd units..."
install -m 0755 "$HERE/bin/ometsuke" /usr/local/bin/ometsuke
install -d -m 0750 -o root -g ometsuke /etc/ometsuke
install -d -m 0700 -o ometsuke -g ometsuke /var/lib/ometsuke
install -d -m 0700 -o ometsuke-agent -g ometsuke-agent /var/lib/ometsuke-agent
install -d -m 0755 /usr/share/ometsuke
cp -R "$HERE/policies" /usr/share/ometsuke/
cp -R "$HERE/graphs" /usr/share/ometsuke/
install -m 0644 "$HERE/systemd/ometsuke-hub.service" /etc/systemd/system/ometsuke-hub.service
install -m 0644 "$HERE/systemd/ometsuke-agent.service" /etc/systemd/system/ometsuke-agent.service
if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload
fi
echo "Air-gap installation complete. Configure /etc/ometsuke/{hub,agent}.env and enable systemd units."
EOF
chmod 0755 "$BUNDLE_ROOT/install-airgap.sh"

# Strip macOS AppleDouble (._*) and Finder (.DS_Store) files before checksumming.
find "$BUNDLE_ROOT" -type f \( -name '._*' -o -name '.DS_Store' \) -delete

echo "==> Computing SHA256SUMS.txt"
(
  cd "$BUNDLE_ROOT"
  if command -v sha256sum >/dev/null 2>&1; then
    find . -type f ! -name SHA256SUMS.txt | sort | xargs sha256sum >SHA256SUMS.txt
  else
    find . -type f ! -name SHA256SUMS.txt | sort | xargs shasum -a 256 >SHA256SUMS.txt
  fi
)

TARBALL="$OUT_DIR/${BUNDLE_NAME}.tar.gz"
TAR_FLAGS=()
for flag in --no-xattrs --no-mac-metadata; do
  if tar "$flag" -cf /dev/null -C "$BUNDLE_ROOT" SHA256SUMS.txt >/dev/null 2>&1; then
    TAR_FLAGS+=("$flag")
  fi
done
tar ${TAR_FLAGS[@]+"${TAR_FLAGS[@]}"} -C "$STAGE" -czf "$TARBALL" "$BUNDLE_NAME"
echo "Built air-gap offline bundle: $TARBALL ($(wc -c <"$TARBALL" | tr -d ' ') bytes)"
