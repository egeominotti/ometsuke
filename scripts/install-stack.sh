#!/usr/bin/env bash
# Turnkey Linux installer for Tetragon + Ometsuke (standalone, hub, or node agent).
set -euo pipefail

MODE="standalone"
TETRAGON_VERSION="v1.8.0"
HUB_URL=""
NODE_ID="$(hostname -f 2>/dev/null || hostname)"

usage() {
  cat <<'EOF'
Usage: install-stack.sh [--standalone | --hub | --agent --hub-url URL] [--node-id ID]

Installs Cilium Tetragon and Ometsuke with owner-only configuration and systemd units.
In --agent mode, set OMETSUKE_FLEET_TOKEN in the environment before running.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --standalone) MODE="standalone"; shift ;;
    --hub) MODE="hub"; shift ;;
    --agent) MODE="agent"; shift ;;
    --hub-url) HUB_URL="${2:-}"; shift 2 ;;
    --node-id) NODE_ID="${2:-}"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown argument: $1" >&2; usage >&2; exit 2 ;;
  esac
done

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "install-stack.sh requires Linux (eBPF/Tetragon does not run on $(uname -s))." >&2
  exit 1
fi

if [[ "${EUID}" -ne 0 ]]; then
  echo "Run install-stack.sh as root (e.g. sudo ./scripts/install-stack.sh)." >&2
  exit 1
fi

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) GOARCH="amd64" ;;
  aarch64|arm64) GOARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

install_tetragon() {
  if command -v tetragon >/dev/null 2>&1; then
    echo "Tetragon already installed: $(tetragon version 2>/dev/null | head -n1 || true)"
    return
  fi
  local tmpdir
  tmpdir="$(mktemp -d)"
  trap 'rm -rf "$tmpdir"' RETURN
  local tarball="tetragon-${TETRAGON_VERSION}-${GOARCH}.tar.gz"
  local base_url="https://github.com/cilium/tetragon/releases/download/${TETRAGON_VERSION}"
  echo "Downloading Tetragon ${TETRAGON_VERSION} (${GOARCH})..."
  curl -fsSL "${base_url}/${tarball}" -o "${tmpdir}/${tarball}"
  curl -fsSL "${base_url}/${tarball}.sha256sum" -o "${tmpdir}/${tarball}.sha256sum"
  (cd "$tmpdir" && sha256sum -c "${tarball}.sha256sum")
  tar -xzf "${tmpdir}/${tarball}" -C "$tmpdir"
  (cd "${tmpdir}/tetragon-${TETRAGON_VERSION}-${GOARCH}" && ./install.sh)
  systemctl enable --now tetragon
}

install_ometsuke_bin() {
  if [[ -x "./ometsuke" ]]; then
    install -m 0755 ./ometsuke /usr/local/bin/ometsuke
  elif command -v go >/dev/null 2>&1 && [[ -f "./go.mod" ]]; then
    echo "Building ometsuke from source..."
    CGO_ENABLED=0 go build -o /usr/local/bin/ometsuke ./cmd/ometsuke
    chmod 0755 /usr/local/bin/ometsuke
  else
    echo "Place the verified ometsuke binary in the current directory or run from a source checkout." >&2
    exit 1
  fi
}

setup_service() {
  id -u ometsuke >/dev/null 2>&1 || useradd --system --home /var/lib/ometsuke --shell /usr/sbin/nologin ometsuke
  install -d -m 0700 -o ometsuke -g ometsuke /var/lib/ometsuke /etc/ometsuke

  if [[ "$MODE" == "agent" ]]; then
    if [[ -z "$HUB_URL" || -z "${OMETSUKE_FLEET_TOKEN:-}" ]]; then
      echo "--agent requires --hub-url and OMETSUKE_FLEET_TOKEN in the environment." >&2
      exit 2
    fi
    umask 077
    printf 'OMETSUKE_FLEET_TOKEN=%s\n' "$OMETSUKE_FLEET_TOKEN" > /etc/ometsuke/agent.env
    chown ometsuke:ometsuke /etc/ometsuke/agent.env
    cat >/etc/systemd/system/ometsuke-agent.service <<EOF
[Unit]
Description=Ometsuke Fleet Node Agent
After=network-online.target tetragon.service

[Service]
User=ometsuke
EnvironmentFile=/etc/ometsuke/agent.env
ExecStart=/usr/local/bin/ometsuke agent -hub ${HUB_URL} -node-id ${NODE_ID} -tetragon unix:///var/run/tetragon/tetragon.sock
Restart=on-failure
RestartSec=5s
AmbientCapabilities=CAP_SYS_PTRACE CAP_DAC_READ_SEARCH
CapabilityBoundingSet=CAP_SYS_PTRACE CAP_DAC_READ_SEARCH

[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload
    systemctl enable --now ometsuke-agent
    echo "Ometsuke fleet agent is running and reporting to ${HUB_URL}."
    return
  fi

  local exec_cmd="/usr/local/bin/ometsuke -data /var/lib/ometsuke -operator-link file"
  local after_units="network-online.target"
  if [[ "$MODE" != "hub" ]]; then
    exec_cmd="${exec_cmd} -tetragon unix:///var/run/tetragon/tetragon.sock"
    after_units="${after_units} tetragon.service"
  fi
  cat >/etc/systemd/system/ometsuke.service <<EOF
[Unit]
Description=Ometsuke Runtime Security Console
After=${after_units}

[Service]
User=ometsuke
ExecStart=${exec_cmd}
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now ometsuke
  echo "Ometsuke is running. Read /var/lib/ometsuke/operator.url for the operator link."
}

if [[ "$MODE" != "hub" ]]; then
  install_tetragon
fi
install_ometsuke_bin
setup_service
