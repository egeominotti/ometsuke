#!/usr/bin/env bash
# Makes and checks the release archives, one per target, and copies the SBOMs
# beside them, into OUT_DIR.
#
# Each archive holds one directory, named like the archive without .tar.gz,
# with the binary, the installer, the licences, the docs and the recordings
# the quick start replays. Archives are reproducible: fixed order, owner,
# modes and times (the tagged commit's), no gzip name.
#
# Usage: .github/scripts/archives.sh TAG BIN_DIR INVENTORY_DIR OUT_DIR, from
# the repository root, on linux/amd64 (it runs that binary). BIN_DIR holds
# bin-<os>_<arch>/ometsuke for each target, INVENTORY_DIR the SBOMs and
# THIRD_PARTY_NOTICES.
set -euo pipefail

tag="$1"
bins="$2"
inventory="$3"
out="$4"
targets=(linux/amd64 linux/arm64 darwin/arm64)

mkdir -p "$out"
epoch="$(git log -1 --format=%ct)"
for target in "${targets[@]}"; do
  os="${target%/*}"
  arch="${target#*/}"
  name="ometsuke_${tag}_${os}_${arch}"
  stage="$(mktemp -d)"
  dir="$stage/$name"
  mkdir -p "$dir/recordings"
  # An artifact does not keep file modes: the binary gets the mode go build
  # gives it.
  install -m 0755 "$bins/bin-${os}_${arch}/ometsuke" "$dir/ometsuke"
  install -m 0755 scripts/install.sh "$dir/install.sh"
  install -m 0644 docs/installation.md "$dir/INSTALL.md"
  install -m 0644 LICENSE README.md CHANGELOG.md docs/operations.md "$inventory/THIRD_PARTY_NOTICES" "$dir/"
  install -m 0644 testdata/recordings/README.md testdata/recordings/*.jsonl testdata/recordings/*.containers.json "$dir/recordings/"
  tar -C "$stage" --sort=name --owner=0 --group=0 --numeric-owner --mode=u=rwX,go=rX \
    --mtime="@${epoch}" -cf - "$name" |
    gzip -9 -n >"$out/$name.tar.gz"
done
cp "$inventory"/*.cdx.json "$out/"

# Each archive holds its one directory, with an executable binary and the
# notices; the linux/amd64 binary reports the tag.
for target in "${targets[@]}"; do
  name="ometsuke_${tag}_${target%/*}_${target#*/}"
  archive="$out/$name.tar.gz"
  top="$(tar -tzf "$archive" | cut -d/ -f1 | sort -u)"
  [ "$top" = "$name" ] || { echo "$name.tar.gz holds $top, not the one directory $name" >&2; exit 1; }
  dir="$(mktemp -d)"
  tar -C "$dir" -xzf "$archive"
  [ -x "$dir/$name/ometsuke" ] || { echo "$name.tar.gz has no executable ometsuke" >&2; exit 1; }
  [ -x "$dir/$name/install.sh" ] || { echo "$name.tar.gz has no executable install.sh" >&2; exit 1; }
  [ -s "$dir/$name/INSTALL.md" ] || { echo "$name.tar.gz has no INSTALL.md" >&2; exit 1; }
  [ -s "$dir/$name/THIRD_PARTY_NOTICES" ] || { echo "$name.tar.gz has no THIRD_PARTY_NOTICES" >&2; exit 1; }
done
dir="$(mktemp -d)"
tar -C "$dir" -xzf "$out/ometsuke_${tag}_linux_amd64.tar.gz"
got="$("$dir/ometsuke_${tag}_linux_amd64/ometsuke" -version)"
[ "$got" = "ometsuke ${tag}" ] || { echo "version prints: $got" >&2; exit 1; }
"$dir/ometsuke_${tag}_linux_amd64/install.sh" --bin-dir "$dir/installed bin"
[ "$("$dir/installed bin/ometsuke" -version)" = "$got" ]
