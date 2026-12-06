#!/usr/bin/env bash
set -euo pipefail

# Ometsuke AI Agent Verification Harness
# Single deterministic entrypoint for coding agents (Claude Code, Gemini, Codex,
# Antigravity) to inspect repo health, route skills, and execute verification gates.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT}"

JSON_MODE=0
PROFILE="${1:-}"
for arg in "$@"; do
  if [[ "${arg}" == "--json" ]]; then
    JSON_MODE=1
  elif [[ -z "${PROFILE}" || "${PROFILE}" == "--json" ]]; then
    PROFILE="${arg}"
  fi
done
[[ -z "${PROFILE}" || "${PROFILE}" == "--json" ]] && PROFILE="help"

RESULTS_JSON=()
FAILURES=0

log() {
  if [[ "${JSON_MODE}" -eq 0 ]]; then
    printf '%s\n' "$*"
  fi
}

run_step() {
  local name="$1"
  shift
  local t0 t1 ms status out_file
  t0="$(date +%s)"
  out_file="$(mktemp)"
  if "$@" >"${out_file}" 2>&1; then
    status="pass"
  else
    status="fail"
    FAILURES=$((FAILURES + 1))
  fi
  t1="$(date +%s)"
  ms=$(( (t1 - t0) * 1000 ))
  RESULTS_JSON+=("{\"step\":\"${name}\",\"status\":\"${status}\",\"duration_ms\":${ms}}")
  if [[ "${JSON_MODE}" -eq 0 ]]; then
    if [[ "${status}" == "pass" ]]; then
      printf 'PASS [%ds] %s\n' "$((t1 - t0))" "${name}"
    else
      printf 'FAIL [%ds] %s\n' "$((t1 - t0))" "${name}" >&2
      tail -n 40 "${out_file}" >&2
    fi
  fi
  rm -f "${out_file}"
}

emit_summary() {
  if [[ "${JSON_MODE}" -eq 1 ]]; then
    local joined
    joined="$(IFS=,; echo "${RESULTS_JSON[*]:-}")"
    printf '{"profile":"%s","passed":%s,"failures":%d,"steps":[%s]}\n' \
      "${PROFILE}" "$([[ ${FAILURES} -eq 0 ]] && echo true || echo false)" "${FAILURES}" "${joined}"
  else
    if [[ "${FAILURES}" -eq 0 ]]; then
      printf '\nHARNESS [%s]: ALL CHECKS PASSED\n' "${PROFILE}"
    else
      printf '\nHARNESS [%s]: %d CHECK(S) FAILED\n' "${PROFILE}" "${FAILURES}" >&2
    fi
  fi
  [[ "${FAILURES}" -eq 0 ]]
}

check_doctor() {
  run_step "toolchain" bash -c 'go version && bun --version && git --version'
  run_step "harness-and-skills" bun test ./scripts/harness/validate.test.ts
  run_step "helm-chart-verify" ./scripts/verify-helm.sh
  run_step "archtest-300lines-and-layers" go test -count=1 ./internal/archtest/...
}

check_context() {
  bun scripts/harness/context.ts $([[ "${JSON_MODE}" -eq 1 ]] && echo "--json" || true)
  exit 0
}

run_go_fix_check() {
  local diff
  diff="$(go fix -diff ./...)"
  if [[ -n "${diff}" ]]; then
    printf '%s\n' "${diff}"
    return 1
  fi
  if [[ "$(go env GOOS)" != "linux" ]]; then
    diff="$(GOOS=linux go fix -diff ./...)"
    if [[ -n "${diff}" ]]; then
      printf '%s\n' "${diff}"
      return 1
    fi
  fi
}

run_go_vet_check() {
  go vet ./...
  if [[ "$(go env GOOS)" != "linux" ]]; then
    GOOS=linux go vet ./...
  fi
}

check_fast() {
  run_step "harness-and-skills" bun test ./scripts/harness/validate.test.ts
  run_step "gofmt" bash -c 'test -z "$(gofmt -l .)"'
  run_step "go-fix" run_go_fix_check
  run_step "go-vet" run_go_vet_check
  run_step "archtest" go test -count=1 ./internal/archtest/...
  run_step "web-lint" bash -c 'cd web && bun run --bun lint'
  run_step "web-typecheck" bash -c 'cd web && bun check'
  run_step "web-fmt-check" bash -c 'cd web && bun run fmt:check'
  run_step "site-generate-test-types" bash -c 'cd site && bun run --bun generate && bun run --bun test && bun run --bun typecheck'
}

check_go() {
  run_step "gofmt" bash -c 'test -z "$(gofmt -l .)"'
  run_step "go-fix" run_go_fix_check
  run_step "go-vet" run_go_vet_check
  run_step "go-generate-clean" bash -c 'go generate ./... && test -z "$(git diff -- api/ internal/adapter/shared/apitypes/)"'
  run_step "go-cross-build" bash -c 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /dev/null ./cmd/ometsuke && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /dev/null ./cmd/ometsuke && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o /dev/null ./cmd/ometsuke'
  run_step "go-test-short-race" go test -short -race -count=1 ./...
}

check_web() {
  run_step "web-lint" bash -c 'cd web && bun run --bun lint'
  run_step "web-typecheck" bash -c 'cd web && bun check'
  run_step "web-fmt-check" bash -c 'cd web && bun run fmt:check'
  run_step "web-unit-tests" bash -c 'cd web && bun run --bun vitest run --maxWorkers=4'
  run_step "web-generate-build-clean" bash -c 'cd web && bun run --bun generate && bun run --bun build && cd .. && test -z "$(git status --porcelain -- web/src/api/generated/ internal/adapter/web/dist/)"'
}

check_docs() {
  run_step "site-full-build" bash -c 'cd site && bun run --bun generate && bun run --bun test && bun run --bun typecheck && bun run --bun build:pages && bun run --bun build'
}

check_formal() {
  run_step "tla-tlc-all-6-specs" ./specs/tla/verify.sh
}

check_compose() {
  run_step "compose-10-stage-sim" ./dev/ctl simulate-all
}

check_visual() {
  run_step "playwright-visual-195" bash -c 'cd web && bun run --bun visual'
}

check_e2e() {
  run_step "playwright-e2e-binary" bash -c 'cd web && bun run --bun e2e'
}

usage() {
  cat <<'EOF'
Ometsuke AI Agent Verification Harness
Usage: ./scripts/agent-harness.sh <profile> [--json]

Profiles:
  doctor    Verify toolchain, skill frontmatter, harness invariants, and archtest
  context   Detect changed git files and print matching skills + required profiles
  fast      Fast inner-loop gate (Go format/vet/archtest + web lint/types + site test)
  go        Go checks, codegen cleanliness, 3-OS static cross-builds, go test -short -race
  web       ESLint, bun check, fmt:check, Vitest (--maxWorkers=4), clean dist check
  docs      Regenerate site/, test zero broken links, typecheck, SSR prerender
  formal    Run all 6 TLA+ formal specifications through TLC 2.19
  compose   Run 9-stage live Docker Compose enterprise simulation (./dev/ctl simulate-all)
  visual    Run Playwright visual mockup identity checks (195 tests, dark & light)
  e2e       Run Playwright real-binary E2E checks in Chromium (170 tests)
  ci        Full local CI parity (doctor + go + web + docs + formal + scripts + visual + e2e)
EOF
}

case "${PROFILE}" in
  doctor)  check_doctor; emit_summary ;;
  context) check_context ;;
  fast)    check_fast; emit_summary ;;
  go)      check_go; emit_summary ;;
  web)     check_web; emit_summary ;;
  docs)    check_docs; emit_summary ;;
  formal)  check_formal; emit_summary ;;
  compose) check_compose; emit_summary ;;
  visual)  check_visual; emit_summary ;;
  e2e)     check_e2e; emit_summary ;;
  ci)
    check_doctor
    check_go
    check_web
    check_docs
    check_formal
    run_step "github-scripts-tests" bun test ./.github/scripts
    check_visual
    check_e2e
    emit_summary
    ;;
  help|-h|--help) usage ;;
  *)
    printf 'Unknown profile: %s\n\n' "${PROFILE}" >&2
    usage >&2
    exit 2
    ;;
esac
