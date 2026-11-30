#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CHART_DIR="$ROOT_DIR/deploy/helm/ometsuke"

echo "==> Verifying Helm chart structure at $CHART_DIR"
for req in Chart.yaml values.yaml templates/hub-deployment.yaml templates/agent-daemonset.yaml templates/secret.yaml; do
  if [ ! -f "$CHART_DIR/$req" ]; then
    echo "ERROR: missing required Helm chart file: $req" >&2
    exit 1
  fi
done

# 1. Verify every CLI flag referenced in Helm templates exists in Go CLI definitions.
echo "==> Checking Helm CLI flags against Go flag registrations"
HUB_FLAGS="$(grep -oE '"-[a-z0-9-]+=' "$CHART_DIR/templates/hub-deployment.yaml" | sed 's/^"-//;s/=$//' | sort -u)"
for flag in $HUB_FLAGS; do
  if ! grep -rq "\"$flag\"" "$ROOT_DIR/internal/bootstrap/"; then
    echo "ERROR: hub-deployment.yaml passes unknown flag -$flag" >&2
    exit 1
  fi
done

AGENT_FLAGS="$(grep -oE '"-[a-z0-9-]+=' "$CHART_DIR/templates/agent-daemonset.yaml" | sed 's/^"-//;s/=$//' | sort -u)"
for flag in $AGENT_FLAGS; do
  if ! grep -rq "\"$flag\"" "$ROOT_DIR/cmd/ometsuke/agent.go"; then
    echo "ERROR: agent-daemonset.yaml passes unknown flag -$flag" >&2
    exit 1
  fi
done

# 2. Validate YAML syntax of Chart.yaml & values.yaml using Bun/Go or Python.
if command -v python3 >/dev/null 2>&1; then
  python3 - "$CHART_DIR" <<'PY'
import pathlib, re, sys
chart = pathlib.Path(sys.argv[1])
chart_txt = (chart / "Chart.yaml").read_text()
for field in ("apiVersion: v2", "name: ometsuke", "version:", "appVersion:"):
    assert field in chart_txt, f"Chart.yaml missing {field}"
vals = (chart / "values.yaml").read_text()
for key in ("requireFourEyes:", "wormS3:", "oidcClusterClaim:", "deadmanTimeout:"):
    assert key in vals, f"values.yaml missing {key}"
for tpl in (chart / "templates").glob("*.yaml"):
    txt = tpl.read_text()
    opens = txt.count("{{")
    closes = txt.count("}}")
    assert opens == closes, f"{tpl.name}: unbalanced Go template delimiters ({opens} vs {closes})"
hub_tpl = (chart / "templates/hub-deployment.yaml").read_text()
for req_line in ("fsGroupChangePolicy: OnRootMismatch", "runAsGroup: 10001", "runAsNonRoot: true"):
    assert req_line in hub_tpl, f"hub-deployment.yaml missing required securityContext setting: {req_line}"
agent_tpl = (chart / "templates/agent-daemonset.yaml").read_text()
for req_line in ("supplementalGroups: [0]", "runAsNonRoot: true"):
    assert req_line in agent_tpl, f"agent-daemonset.yaml missing required securityContext setting: {req_line}"
print("Helm static manifest & template checks passed.")
PY
fi

# 3. Run helm lint + helm template when Helm CLI is available.
if command -v helm >/dev/null 2>&1; then
  echo "==> Running helm lint and helm template (with Four-Eyes + WORM S3 enabled)"
  helm lint "$CHART_DIR"
  helm template ometsuke-ci "$CHART_DIR" \
    --set hub.governance.requireFourEyes=true \
    --set hub.wormS3.endpoint=https://s3.example.com \
    --set hub.wormS3.bucket=ometsuke-worm \
    --set secrets.wormS3AccessKey=ci-key \
    --set secrets.wormS3SecretKey=ci-secret \
    --set tetragon.enabled=false >/dev/null
  echo "Helm CLI lint & template rendering passed."
else
  echo "NOTE: helm CLI not installed locally; static template + Go flag-alignment checks passed."
fi
