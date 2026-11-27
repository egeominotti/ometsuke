#!/usr/bin/env bash
# Writes the release's CycloneDX SBOMs (JSON) into OUT_DIR:
#   ometsuke_<tag>_<os>_<arch>.go.cdx.json  one per release target: the Go
#       modules linked into that binary, and the standard library
#       (cyclonedx-gomod, app mode, with the target's build constraints)
#   ometsuke_<tag>_web.cdx.json  the embedded console: the runtime dependencies
#       (from Bun’s installed production inventory) and the development dependencies whose output the
#       build embeds (.github/scripts/embedded-build-packages.txt: the fonts,
#       the stylesheet generator, the bundler's helpers)
#
# Usage: .github/scripts/sbom.sh TAG OUT_DIR, from the repository root, after
# `bun install --cwd web --frozen-lockfile`. Needs Go, Bun and jq.
set -euo pipefail

tag="$1"
out="$2"
targets=(linux/amd64 linux/arm64 darwin/arm64)
# Pinned; the Go checksum database verifies the module it downloads.
cyclonedx_gomod=github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@v1.12.0

mkdir -p "$out"
bin="$(mktemp -d)"
trap 'rm -rf "$bin"' EXIT
# Built for this machine first: under the target's GOOS, `go run` would build
# the tool for the target instead.
GOBIN="$bin" go install "$cyclonedx_gomod"

# The classifier skips the standard library and recognizes only the MCP
# SDK's documentation license in its mixed code and documentation notice.
# Keep the upstream declarations as evidence, including their scope.
goroot="$(go env GOROOT)"
go_licence="$goroot/LICENSE"
[ -f "$go_licence" ] || go_licence="$goroot/../LICENSE"
mcp_module=github.com/modelcontextprotocol/go-sdk
# A fresh release runner has module metadata before the SDK source is present.
# Download the version selected by go.mod before asking jq to read its license.
mcp_dir="$(go mod download -json "$mcp_module" | jq -er '.Dir | select(type == "string" and length > 0)')"

for target in "${targets[@]}"; do
  os="${target%/*}"
  arch="${target#*/}"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 "$bin/cyclonedx-gomod" app \
    -json -licenses -std -main cmd/ometsuke \
    -output "$bin/go.cdx.json" .
  jq --rawfile toolchain "$go_licence" --rawfile mcp "$mcp_dir/LICENSE" --arg module "$mcp_module" '
    def notice($name; $text): [{license: {name: $name, text: {content: $text}}}];
    .components |= map(
      if .name == "std" then
        .evidence.licenses = notice("Go standard library license"; $toolchain)
      elif .name == $module then
        .evidence.licenses = notice("MCP Go SDK code and documentation license notice"; $mcp)
      else . end)
  ' "$bin/go.cdx.json" >"$out/ometsuke_${tag}_${os}_${arch}.go.cdx.json"
  # cyclonedx-gomod reads the version from git; on a release it must be the tag.
  if [ "${GITHUB_REF_TYPE:-}" = tag ]; then
    got="$(jq -r '.metadata.component.version' "$out/ometsuke_${tag}_${os}_${arch}.go.cdx.json")"
    [ "$got" = "$tag" ] || { echo "sbom: the Go SBOM names version $got, not $tag" >&2; exit 1; }
  fi
done

bun .github/scripts/web-sbom.mjs >"$out/ometsuke_${tag}_web.cdx.json"
