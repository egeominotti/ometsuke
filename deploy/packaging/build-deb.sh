#!/usr/bin/env bash
set -euo pipefail

# Builds a self-contained Debian .deb package for Ometsuke using dpkg-deb.
# Usage: deploy/packaging/build-deb.sh <version> <arch: amd64|arm64> <binary-path> <out-dir>
VERSION="${1:-0.1.0}"
ARCH="${2:-amd64}"
BIN_PATH="${3:-dist/ometsuke}"
OUT_DIR="${4:-dist}"

if [[ ! -f "$BIN_PATH" ]]; then
  echo "error: binary not found at $BIN_PATH" >&2
  exit 1
fi

STAGE="$(mktemp -d)"
chmod 0755 "$STAGE"
trap 'rm -rf "$STAGE"' EXIT

install -d -m 0755 \
  "$STAGE/DEBIAN" \
  "$STAGE/usr/local/bin" \
  "$STAGE/etc/systemd/system" \
  "$STAGE/usr/share/doc/ometsuke/examples"

install -m 0755 "$BIN_PATH" "$STAGE/usr/local/bin/ometsuke"
install -m 0644 deploy/systemd/ometsuke.service "$STAGE/etc/systemd/system/ometsuke.service"
install -m 0644 deploy/systemd/ometsuke-forensics.conf "$STAGE/usr/share/doc/ometsuke/examples/ometsuke-forensics.conf"
install -m 0644 LICENSE README.md "$STAGE/usr/share/doc/ometsuke/"

cat > "$STAGE/DEBIAN/control" <<EOF
Package: ometsuke
Version: ${VERSION#v}
Section: admin
Priority: optional
Architecture: ${ARCH}
Maintainer: Ometsuke Maintainers <security@ometsuke.invalid>
Description: Open web console, CEL decision engine and DFIR workbench for Cilium Tetragon
 Ometsuke runs beside Cilium Tetragon over its Unix gRPC socket, records a
 local SQLite WAL ledger, evaluates bounded CEL decision graphs, performs
 read-only memory/DFIR/IOC inspection, and gates all enforcement behind
 explicit human seals.
EOF

cat > "$STAGE/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if ! getent group ometsuke >/dev/null 2>&1; then
  groupadd --system ometsuke || true
fi
if ! id -u ometsuke >/dev/null 2>&1; then
  useradd --system --gid ometsuke --home-dir /var/lib/ometsuke --shell /usr/sbin/nologin ometsuke || true
fi
install -d -m 0700 -o ometsuke -g ometsuke /var/lib/ometsuke
if command -v systemctl >/dev/null 2>&1; then
  systemctl daemon-reload || true
fi
EOF
chmod 0755 "$STAGE/DEBIAN/postinst"

mkdir -p "$OUT_DIR"
OUT_DEB="${OUT_DIR}/ometsuke_${VERSION#v}_${ARCH}.deb"
dpkg-deb --root-owner-group --build "$STAGE" "$OUT_DEB"
echo "Built $OUT_DEB"
