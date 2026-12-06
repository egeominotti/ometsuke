package fleethttp

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func (h *Handler) serveInstallScript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if h.pq == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "enrollment unavailable")
		return
	}
	if !h.pq.AllowEnrollIP(clientIP(r)) {
		writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	rawTok := strings.TrimSpace(r.URL.Query().Get("token"))
	if rawTok == "" {
		rawTok = bearerToken(r)
	}
	tok, ok, err := h.pq.ValidateEnrollmentToken(r.Context(), rawTok)
	if err != nil || !ok {
		writeJSONError(w, http.StatusUnauthorized, "invalid or expired enrollment token")
		return
	}
	scheme := "https"
	if r.TLS == nil && (strings.HasPrefix(r.Host, "127.0.0.1") || strings.HasPrefix(r.Host, "localhost") || strings.HasPrefix(r.Host, "[::1]")) {
		scheme = "http"
	}
	// Never trust an arbitrary ?hub= query override (prevents binary download hijacking).
	hubURL := scheme + "://" + r.Host
	const forbiddenShellChars = "'\"`$;|&#\r\n\t <>()*?\\"
	if strings.ContainsAny(hubURL, forbiddenShellChars) || strings.ContainsAny(rawTok, forbiddenShellChars) {
		writeJSONError(w, http.StatusBadRequest, "invalid hub URL or token characters")
		return
	}
	cluster := strings.TrimSpace(tok.Cluster)
	if cluster == "" {
		if qCluster := strings.TrimSpace(r.URL.Query().Get("cluster")); qCluster != "" && !strings.ContainsAny(qCluster, forbiddenShellChars) {
			cluster = qCluster
		}
	} else if strings.ContainsAny(cluster, forbiddenShellChars) {
		writeJSONError(w, http.StatusBadRequest, "invalid cluster characters")
		return
	}

	w.Header().Set("Content-Type", "text/x-shellscript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, renderInstallScript(hubURL, rawTok, cluster))
}

func (h *Handler) serveBinary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if h.pq == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "binary distribution unavailable")
		return
	}
	if !h.pq.AllowEnrollIP(clientIP(r)) {
		writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	rawTok := strings.TrimSpace(r.URL.Query().Get("token"))
	if rawTok == "" {
		rawTok = bearerToken(r)
	}
	_, ok, _ := h.pq.ValidateEnrollmentToken(r.Context(), rawTok)
	if !ok && !h.validNodeToken(r) {
		writeJSONError(w, http.StatusUnauthorized, "valid enrollment token required")
		return
	}
	arch := r.URL.Query().Get("arch")
	if arch != "amd64" && arch != "arm64" {
		writeJSONError(w, http.StatusBadRequest, "arch must be amd64 or arm64")
		return
	}
	binPath := h.resolveAgentBinary(arch)
	if binPath == "" {
		writeJSONError(w, http.StatusNotFound, "no linux/"+arch+" agent binary hosted on this hub; configure -agent-binaries")
		return
	}
	f, err := os.Open(binPath)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "cannot read agent binary")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "cannot stat agent binary")
		return
	}
	digest, err := cachedFileSHA256(binPath, f, info)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "cannot hash agent binary")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	w.Header().Set("X-Ometsuke-SHA256", digest)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, f)
}

func (h *Handler) resolveAgentBinary(arch string) string {
	if h.agentBinDir != "" {
		cand := filepath.Join(h.agentBinDir, "ometsuke-linux-"+arch)
		if info, err := os.Stat(cand); err == nil && info.Mode().IsRegular() {
			return cand
		}
	}
	if runtime.GOOS == "linux" && runtime.GOARCH == arch {
		if exe, err := os.Executable(); err == nil {
			return exe
		}
	}
	return ""
}

func renderInstallScript(hubURL, token, cluster string) string {
	return fmt.Sprintf(`#!/usr/bin/env sh
set -eu
# Ometsuke Post-Quantum Zero-Trust Node Agent Installer
# Verifies binary SHA-256, grants non-disruptive Tetragon socket ACL, enrolls ML-DSA-65+Ed25519+HPKE keys.

HUB_URL='%s'
ENROLL_TOKEN='%s'
CLUSTER='%s'
ALLOW_REMOTE_ACTIONS=0
AUTO_SUFFIX=0
INSECURE_HTTP=0
SKIP_TETRAGON=0
HUB_CA=''

for arg in "$@"; do
  case "$arg" in
    --allow-remote-actions) ALLOW_REMOTE_ACTIONS=1 ;;
    --auto-suffix) AUTO_SUFFIX=1 ;;
    --insecure-allow-http) INSECURE_HTTP=1 ;;
    --skip-tetragon) SKIP_TETRAGON=1 ;;
    --hub-ca=*) HUB_CA="${arg#--hub-ca=}" ;;
  esac
done

case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

if [ -n "$HUB_CA" ]; then
  case "$HUB_CA" in
    *[!A-Za-z0-9._/@:+-]*|-*)
      echo "[ometsuke] Invalid --hub-ca path" >&2; exit 2 ;;
  esac
  if [ ! -f "$HUB_CA" ]; then
    echo "[ometsuke] --hub-ca file not found: $HUB_CA" >&2; exit 2
  fi
fi

TMP_BIN="$(mktemp /tmp/ometsuke-bin.XXXXXX)"
TMP_HDR="$(mktemp /tmp/ometsuke-hdr.XXXXXX)"
trap 'rm -f "$TMP_BIN" "$TMP_HDR"' EXIT

echo "[ometsuke] Downloading linux/$ARCH binary from $HUB_URL..."
if [ -n "$HUB_CA" ]; then
  curl -fsS --cacert "$HUB_CA" -H "Authorization: Bearer ${ENROLL_TOKEN}" -D "$TMP_HDR" -o "$TMP_BIN" "${HUB_URL}/api/v1/fleet/binary?arch=${ARCH}"
else
  curl -fsS -H "Authorization: Bearer ${ENROLL_TOKEN}" -D "$TMP_HDR" -o "$TMP_BIN" "${HUB_URL}/api/v1/fleet/binary?arch=${ARCH}"
fi
WANT_SHA="$(grep -i '^x-ometsuke-sha256:' "$TMP_HDR" | tail -n 1 | awk '{gsub(/\r/,"",$2); print tolower($2)}')"
GOT_SHA="$(sha256sum "$TMP_BIN" | awk '{print tolower($1)}')"
if [ -z "$WANT_SHA" ] || [ "$WANT_SHA" != "$GOT_SHA" ]; then
  echo "[ometsuke] SHA-256 verification FAILED (want=$WANT_SHA got=$GOT_SHA)" >&2
  exit 1
fi
install -o root -g root -m 0755 "$TMP_BIN" /usr/local/bin/ometsuke
echo "[ometsuke] Verified binary SHA-256: $GOT_SHA"

if ! id -u ometsuke-agent >/dev/null 2>&1; then
  useradd --system --user-group --home-dir /var/lib/ometsuke-agent --no-create-home --shell /usr/sbin/nologin ometsuke-agent
fi
install -d -m 0700 -o ometsuke-agent -g ometsuke-agent /var/lib/ometsuke-agent

# Grant non-disruptive live read/write access to Tetragon socket without restarting Tetragon
if [ -S /var/run/tetragon/tetragon.sock ]; then
  if command -v setfacl >/dev/null 2>&1; then
    setfacl -m u:ometsuke-agent:rx /var/run/tetragon 2>/dev/null || true
    setfacl -m u:ometsuke-agent:rw,g:ometsuke-agent:rw /var/run/tetragon/tetragon.sock || true
  else
    chgrp ometsuke-agent /var/run/tetragon/tetragon.sock && chmod g+rw /var/run/tetragon/tetragon.sock || true
  fi
  if [ -d /etc/systemd/system ]; then
    install -d -m 0755 /etc/systemd/system/tetragon.service.d
    cat >/etc/systemd/system/tetragon.service.d/ometsuke-agent.conf <<'DROPIN'
[Service]
ExecStartPost=/usr/bin/timeout 20 /bin/sh -ec 'until test -S /var/run/tetragon/tetragon.sock; do sleep 0.1; done; if command -v setfacl >/dev/null 2>&1; then setfacl -m u:ometsuke-agent:rx /var/run/tetragon 2>/dev/null || true; setfacl -m u:ometsuke-agent:rw,g:ometsuke-agent:rw /var/run/tetragon/tetragon.sock; else chgrp ometsuke-agent /var/run/tetragon/tetragon.sock && chmod g+rw /var/run/tetragon/tetragon.sock; fi'
DROPIN
  fi
elif [ "$SKIP_TETRAGON" -eq 0 ]; then
  echo "[ometsuke] Note: /var/run/tetragon/tetragon.sock not detected yet; agent will connect once Tetragon starts."
fi

NODE_ID="$(hostname -s 2>/dev/null || hostname)"
if [ "$AUTO_SUFFIX" -eq 1 ]; then
  NODE_ID="${NODE_ID}-$(head -c 3 /dev/urandom | od -An -tx1 | tr -d ' \n')"
fi

set -- -hub "$HUB_URL" -node-id "$NODE_ID" -credentials /var/lib/ometsuke-agent/credentials.json
if [ -n "$CLUSTER" ]; then set -- "$@" -cluster "$CLUSTER"; fi
if [ "$ALLOW_REMOTE_ACTIONS" -eq 1 ]; then set -- "$@" -allow-remote-actions; fi
if [ "$INSECURE_HTTP" -eq 1 ]; then set -- "$@" -insecure-allow-http; fi
if [ -n "$HUB_CA" ]; then set -- "$@" -hub-ca "$HUB_CA"; fi

echo "[ometsuke] Enrolling Post-Quantum identity (ML-DSA-65 + Ed25519 + HPKE MLKEM768X25519)..."
if command -v sudo >/dev/null 2>&1; then
  sudo -u ometsuke-agent env OMETSUKE_ENROLL_TOKEN="$ENROLL_TOKEN" /usr/local/bin/ometsuke agent enroll "$@"
else
  OMETSUKE_ENROLL_TOKEN="$ENROLL_TOKEN" su -s /bin/sh ometsuke-agent -c 'exec /usr/local/bin/ometsuke agent enroll "$@"' -- _ "$@"
fi

CAPS="CAP_SYS_PTRACE CAP_DAC_READ_SEARCH"
RUN_EXTRA=""
if [ "$ALLOW_REMOTE_ACTIONS" -eq 1 ]; then
  CAPS="$CAPS CAP_KILL"
  RUN_EXTRA="$RUN_EXTRA -allow-remote-actions"
fi
if [ "$INSECURE_HTTP" -eq 1 ]; then RUN_EXTRA="$RUN_EXTRA -insecure-allow-http"; fi
if [ -n "$HUB_CA" ]; then RUN_EXTRA="$RUN_EXTRA -hub-ca ${HUB_CA}"; fi

cat >/etc/systemd/system/ometsuke-agent.service <<UNIT
[Unit]
Description=Ometsuke Post-Quantum Fleet Node Agent
After=network-online.target tetragon.service
Wants=network-online.target

[Service]
Type=simple
User=ometsuke-agent
Group=ometsuke-agent
AmbientCapabilities=${CAPS}
CapabilityBoundingSet=${CAPS}
NoNewPrivileges=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/ometsuke-agent
ExecStart=/usr/local/bin/ometsuke agent -credentials /var/lib/ometsuke-agent/credentials.json -tetragon unix:///var/run/tetragon/tetragon.sock${RUN_EXTRA}
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
systemctl enable --now ometsuke-agent.service
echo "[ometsuke] Enrolled and running as node '${NODE_ID}'."
`, hubURL, token, cluster)
}
