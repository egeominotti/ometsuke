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
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
epoch="$(git log -1 --format=%ct)"
guides=(SECURITY.md docs/{alerts,autonomous-protection,backup-recovery,decision-graph,fleet-and-auth,forensics,installation,language-models,operations,systemd,threat-investigation,workload-egress}.md
  docs/research/lab-validation-v0.1.0.md)
revision="$(git rev-parse HEAD)"
repo_url="https://github.com/${GITHUB_REPOSITORY:-egeominotti/ometsuke}/blob/$revision"

# Keep operating instructions offline, including the two historical root
# entry points. Source and research references use the release revision.
python3 - "$work/guides" "$repo_url" "${guides[@]}" <<'PY'
import os
import re
import sys
from pathlib import Path
from urllib.parse import urlsplit

output = Path(sys.argv[1])
repo_url = sys.argv[2]
guides = {Path(name) for name in sys.argv[3:]}
copies = {path: path for path in guides}
copies[Path("INSTALL.md")] = Path("docs/installation.md")
copies[Path("operations.md")] = Path("docs/operations.md")
for destination, source in copies.items():
    def archive_link(match):
        url = urlsplit(match[1])
        if url.scheme or not url.path:
            return match[0]
        target = (source.parent / url.path).resolve().relative_to(Path.cwd())
        if not target.is_file():
            sys.exit(f"{source}: missing source link {match[1]}")
        if target in guides:
            path = os.path.relpath(target, destination.parent)
        else:
            path = f"{repo_url}/{target}"
        return "](" + url._replace(path=path).geturl() + ")"

    contents = re.sub(r"\]\(([^\s)]+)\)", archive_link, source.read_text())
    path = output / destination
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(contents)
PY
for target in "${targets[@]}"; do
  os="${target%/*}"
  arch="${target#*/}"
  name="ometsuke_${tag}_${os}_${arch}"
  stage="$(mktemp -d "$work/stage.XXXXXXXX")"
  dir="$stage/$name"
  mkdir -p "$dir/recordings" "$dir/docs"
  # An artifact does not keep file modes: the binary gets the mode go build
  # gives it.
  install -m 0755 "$bins/bin-${os}_${arch}/ometsuke" "$dir/ometsuke"
  install -m 0755 scripts/install.sh "$dir/install.sh"
  cp -R "$work/guides/." "$dir/"
  if [[ "$os" == linux ]]; then
    mkdir -p "$dir/deploy/systemd"
    install -m 0644 deploy/systemd/ometsuke.service "$dir/deploy/systemd/"
    # scripts/get.sh --stack runs this copy, covered by the archive checksum.
    install -m 0755 scripts/install-stack.sh "$dir/install-stack.sh"
  fi
  install -m 0644 LICENSE README.md CHANGELOG.md "$inventory/THIRD_PARTY_NOTICES" "$dir/"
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
  dir="$(mktemp -d "$work/check.XXXXXXXX")"
  tar -C "$dir" -xzf "$archive"
  python3 - "$dir/$name" <<'PY'
import re
import sys
from pathlib import Path
from urllib.parse import urlsplit

root = Path(sys.argv[1]).resolve()
for guide in [root / "operations.md", root / "INSTALL.md", *sorted((root / "docs").rglob("*.md")), root / "SECURITY.md"]:
    for link in re.findall(r"\]\(([^\s)]+)\)", guide.read_text()):
        url = urlsplit(link)
        if url.scheme or not url.path:
            continue
        target = (guide.parent / url.path).resolve()
        if not target.is_relative_to(root) or not target.is_file():
            sys.exit(f"{guide.relative_to(root)}: missing archive link {link}")
PY
  [ -x "$dir/$name/ometsuke" ] || { echo "$name.tar.gz has no executable ometsuke" >&2; exit 1; }
  [ -x "$dir/$name/install.sh" ] || { echo "$name.tar.gz has no executable install.sh" >&2; exit 1; }
  for item in "${guides[@]}" INSTALL.md operations.md; do
    cmp "$work/guides/$item" "$dir/$name/$item"
  done
  for item in docs/backup-recovery.md docs/operations.md docs/systemd.md; do
    cmp "$item" "$dir/$name/$item"
  done
  if [[ "${target%/*}" == linux ]]; then
    cmp deploy/systemd/ometsuke.service "$dir/$name/deploy/systemd/ometsuke.service"
  else
    [ ! -e "$dir/$name/deploy/systemd/ometsuke.service" ] || { echo "$name contains a Linux service unit" >&2; exit 1; }
  fi
  [ -s "$dir/$name/INSTALL.md" ] || { echo "$name.tar.gz has no INSTALL.md" >&2; exit 1; }
  [ -s "$dir/$name/THIRD_PARTY_NOTICES" ] || { echo "$name.tar.gz has no THIRD_PARTY_NOTICES" >&2; exit 1; }
done
dir="$(mktemp -d "$work/install.XXXXXXXX")"
tar -C "$dir" -xzf "$out/ometsuke_${tag}_linux_amd64.tar.gz"
got="$("$dir/ometsuke_${tag}_linux_amd64/ometsuke" -version)"
[ "$got" = "ometsuke ${tag}" ] || { echo "version prints: $got" >&2; exit 1; }
"$dir/ometsuke_${tag}_linux_amd64/install.sh" --bin-dir "$dir/installed bin"
[ "$("$dir/installed bin/ometsuke" -version)" = "$got" ]
