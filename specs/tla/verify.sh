#!/usr/bin/env bash
set -euo pipefail

# Exhaustively model-check every TLA+ specification in specs/tla using TLC 2.19.
# Downloads official tla2tools.jar v1.7.4 into a user-private cache directory
# and verifies its SHA-256 before running TLC either with a local Java runtime
# or Docker eclipse-temurin:21.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DEFAULT_TLA_DIR="${XDG_CACHE_HOME:-${HOME}/.cache}/ometsuke-tla"
TLA_DIR="${TLA_DIR:-${TLA_CACHE_DIR:-${DEFAULT_TLA_DIR}}}"
TLA_JAR="${TLA_DIR}/tla2tools.jar"
TLA_URL="https://github.com/tlaplus/tlaplus/releases/download/v1.7.4/tla2tools.jar"
TLA_SHA256="936a262061c914694dfd669a543be24573c45d5aa0ff20a8b96b23d01e050e88"

mkdir -p "${TLA_DIR}"
chmod 0700 "${TLA_DIR}" 2>/dev/null || true
if [[ ! -f "${TLA_JAR}" ]]; then
  tmp_jar="$(mktemp "${TLA_DIR}/tla2tools.jar.XXXXXX")"
  trap 'rm -f "${tmp_jar}"' EXIT
  curl -fsSL -o "${tmp_jar}" "${TLA_URL}"
  mv "${tmp_jar}" "${TLA_JAR}"
  trap - EXIT
fi

got_sha="$(shasum -a 256 "${TLA_JAR}" | awk '{print $1}')"
if [[ "${got_sha}" != "${TLA_SHA256}" ]]; then
  echo "tla2tools.jar SHA-256 mismatch: got ${got_sha}, want ${TLA_SHA256}" >&2
  exit 1
fi

SPECS=(FourEyesSeal ZeroAutoEnforce PQFleetEnrollment AuditHashChain ReverseRPCBroker PQKeyRotation)

run_tlc() {
  local spec="$1"
  echo "==> TLC verifying ${spec}.tla"
  if command -v java >/dev/null 2>&1 && java -version >/dev/null 2>&1; then
    java -XX:+UseParallelGC -cp "${TLA_JAR}" tlc2.TLC \
      -workers auto -cleanup -metadir "${TLA_DIR}/meta-${spec}" \
      -config "${SCRIPT_DIR}/${spec}.cfg" "${SCRIPT_DIR}/${spec}.tla"
  else
    docker run --rm \
      -v "${TLA_DIR}:/tla:ro" \
      -v "${SCRIPT_DIR}:/specs:ro" \
      eclipse-temurin:21-jre-alpine \
      java -XX:+UseParallelGC -cp /tla/tla2tools.jar tlc2.TLC \
        -workers auto -cleanup -metadir /tmp/tlc-meta \
        -config "/specs/${spec}.cfg" "/specs/${spec}.tla"
  fi
}

for spec in "${SPECS[@]}"; do
  run_tlc "${spec}"
done

echo "All ${#SPECS[@]} Ometsuke TLA+ specifications verified by TLC with zero errors."
