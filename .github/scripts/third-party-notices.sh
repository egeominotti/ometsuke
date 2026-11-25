#!/usr/bin/env bash
# Writes THIRD_PARTY_NOTICES to stdout: the licence of every third-party
# component the ometsuke binary contains. That is the Go standard library, each
# Go module linked into the binary on any release target, each runtime
# dependency of the embedded console (web/package.json "dependencies" and what
# they pull in), and the build-time packages whose output the console embeds
# (.github/scripts/embedded-build-packages.txt: the fonts, the stylesheet
# generator, the bundler's helpers).
#
# Run from the repository root after `pnpm --dir web install --frozen-lockfile`.
# Needs go, pnpm and jq. Fails when a component's licence cannot be found, so a
# release never ships an incomplete notice.
set -euo pipefail

targets=(linux/amd64 linux/arm64 darwin/arm64)
licence_files='^(licen[cs]e|copying|notice|patents)([._-].*)?$'

rule() { printf '\n%s\n' '================================================================================'; }

# Prints every file in a directory whose name looks like a licence, a notice or
# a patents grant, each under its name. Returns 1 when there is none.
print_licence_files() {
  local dir="$1" found=1 f
  while IFS= read -r f; do
    found=0
    printf -- '--- %s\n\n' "$(basename "$f")"
    cat "$f"
    printf '\n'
  done < <(find "$dir" -maxdepth 1 -type f | LC_ALL=C sort | while IFS= read -r p; do
    if basename "$p" | grep -qiE "$licence_files"; then echo "$p"; fi
  done)
  return "$found"
}

cat <<'EOF'
Third-party notices for Ometsuke

Ometsuke is licensed under the Apache License, Version 2.0 (see LICENSE). The
ometsuke binary also contains the third-party components listed below, each
under its own licence, reproduced here as its authors distribute it.

Sections: 1. Go standard library and runtime; 2. Go modules; 3. Web console
runtime dependencies; 4. Build-time packages whose output the console embeds:
fonts (SIL Open Font License 1.1), the stylesheet generator, the bundler.
EOF

rule
echo "1. Go standard library and runtime ($(go env GOVERSION))"
echo
goroot="$(go env GOROOT)"
if [ -f "$goroot/LICENSE" ]; then
  cat "$goroot/LICENSE"
elif [ -f "$goroot/../LICENSE" ]; then # Homebrew keeps it one level up
  cat "$goroot/../LICENSE"
else
  echo "third-party-notices: no LICENSE for the Go toolchain at $goroot" >&2
  exit 1
fi
[ -f "$goroot/PATENTS" ] && { printf -- '\n--- PATENTS\n\n'; cat "$goroot/PATENTS"; }

rule
echo "2. Go modules linked into the binary"
modules="$(
  for t in "${targets[@]}"; do
    GOOS="${t%/*}" GOARCH="${t#*/}" go list -deps \
      -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}{{"\t"}}{{.Dir}}{{end}}{{end}}' \
      ./cmd/ometsuke
  done | LC_ALL=C sort -u
)"
while IFS=$'\t' read -r module dir; do
  rule
  echo "$module"
  echo
  if ! print_licence_files "$dir"; then
    echo "third-party-notices: no licence file in Go module $module ($dir)" >&2
    exit 1
  fi
done <<<"$modules"

# Prints a section of web packages: $1 is `pnpm licenses list --json` output,
# filtered to the packages to print.
print_web_packages() {
  local name versions licence dir author
  # A unit separator, not a tab: read collapses runs of whitespace separators,
  # and an empty author would shift the fields.
  while IFS=$'\x1f' read -r name versions licence dir author; do
    rule
    echo "$name $versions ($licence)"
    echo
    if ! print_licence_files "$dir"; then
      # A few packages publish no licence file; their package.json declares it.
      echo "The package publishes no licence file. Its package.json declares the licence $licence${author:+, author $author}."
    fi
  done < <(jq -r '[.[][] | {name, license, author: (.author // ""), path: .paths[], versions}]
    | sort_by(.name) | .[] | [.name, (.versions | join(", ")), .license, .path, .author] | join("\u001f")' <<<"$1")
}

rule
echo "3. Web console runtime dependencies (embedded in the binary)"
print_web_packages "$(pnpm --dir web licenses list --prod --json)"

rule
echo "4. Build-time packages whose output the console embeds"
embedded="$(sed -e 's/#.*//' -e 's/[[:space:]]//g' -e '/^$/d' .github/scripts/embedded-build-packages.txt | jq -R . | jq -s .)"
selected="$(pnpm --dir web licenses list --json |
  jq --argjson names "$embedded" 'map_values(map(select(.name as $n | $names | index($n)))) | with_entries(select(.value | length > 0))')"
found="$(jq '[.[][] | .name] | unique | length' <<<"$selected")"
if [ "$found" -ne "$(jq length <<<"$embedded")" ]; then
  echo "third-party-notices: found $found of the packages in embedded-build-packages.txt" >&2
  exit 1
fi
print_web_packages "$selected"
