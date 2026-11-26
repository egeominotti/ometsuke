#!/bin/sh
# Install Ometsuke for the current user from source or an extracted release.
set -eu

usage() {
    printf '%s\n' 'Usage: install.sh [--bin-dir DIR]' \
        'Installs Ometsuke for the current user. The default directory is $HOME/.local/bin.'
}

fail() {
    printf '%s\n' "install: $*" >&2
    exit 1
}

usage_error() {
    usage >&2
    exit 2
}

bin_dir=
case $# in
    0) ;;
    1)
        case "$1" in
            -h|--help) usage; exit 0 ;;
            *) usage_error ;;
        esac
        ;;
    2) [ "$1" = --bin-dir ] && [ -n "$2" ] || usage_error; bin_dir=$2 ;;
    *) usage_error ;;
esac
uid=$(id -u) || fail "cannot determine the current account"
[ "$uid" != 0 ] || fail "run as your regular account"
if [ -z "$bin_dir" ]; then
    [ -n "${HOME:-}" ] || fail "HOME is unset. Give --bin-dir DIR."
    bin_dir="$HOME/.local/bin"
fi
case "$bin_dir" in
    /*) ;;
    *) bin_dir="$PWD/$bin_dir" ;;
esac
script_dir=$(CDPATH= cd -P "$(dirname "$0")" && pwd)
source_dir="$script_dir/.."
archive_binary="$script_dir/ometsuke"
if [ "${script_dir##*/}" = scripts ] && [ -f "$source_dir/cmd/ometsuke/main.go" ] && [ -f "$source_dir/go.mod" ]; then
    command -v go >/dev/null 2>&1 || fail "a source install needs Go. A release archive already contains the binary."
    mode=source
elif [ -f "$archive_binary" ] && [ -x "$archive_binary" ] && [ ! -L "$archive_binary" ]; then
    mode=archive
else
    fail "run scripts/install.sh in a source checkout or install.sh from an extracted release archive"
fi

digest() {
    if command -v sha256sum >/dev/null 2>&1; then
        sum=$(sha256sum <"$1") || return
    elif command -v shasum >/dev/null 2>&1; then
        sum=$(shasum -a 256 <"$1") || return
    else
        fail "sha256sum or shasum is required"
    fi
    printf '%s\n' "${sum%% *}"
}

umask 077
mkdir -p "$bin_dir"
bin_dir=$(CDPATH= cd -P "$bin_dir" && pwd)
target="$bin_dir/ometsuke"
receipt="$bin_dir/.ometsuke-install.sha256"
lock="$bin_dir/.ometsuke-install.lock"
mkdir "$lock" 2>/dev/null || fail "cannot lock $bin_dir. Check its permissions or wait for another install."
stage=
cleanup() {
    if [ -n "$stage" ]; then
        rm -rf "$stage"
    fi
    rmdir "$lock"
}
trap cleanup 0
trap 'exit 1' HUP INT TERM

if [ -e "$receipt" ] || [ -L "$receipt" ]; then
    [ -f "$receipt" ] && [ ! -L "$receipt" ] &&
        LC_ALL=C awk 'length($0) != 64 || /[^0-9a-f]/ { bad = 1 } END { exit (bad || NR < 1 || NR > 2) }' "$receipt" ||
        fail "refusing to replace an unrecognized receipt at $receipt"
fi
previous=
if [ -e "$target" ] || [ -L "$target" ]; then
    [ -f "$target" ] && [ ! -L "$target" ] && [ -f "$receipt" ] ||
        fail "refusing to replace $target. Choose another --bin-dir or move the existing file first."
    previous=$(digest "$target")
    grep -Fqx "$previous" "$receipt" ||
        fail "refusing to replace $target because it differs from the installed copy"
fi

stage=$(mktemp -d "$bin_dir/.ometsuke-stage.XXXXXXXX")
if [ "$mode" = source ]; then
    (cd "$source_dir" && GOOS= GOARCH= CGO_ENABLED=0 go build -trimpath -o "$stage/ometsuke" ./cmd/ometsuke)
else
    cp "$archive_binary" "$stage/ometsuke"
fi
chmod 0755 "$stage/ometsuke"
version=$("$stage/ometsuke" -version)
case "$version" in
    'ometsuke '?*) ;;
    *) fail "the staged executable did not report an Ometsuke version" ;;
esac

# The receipt accepts the current and staged contents so an interruption
# between the two renames still allows a retry.
next=$(digest "$stage/ometsuke")
{
    if [ -n "$previous" ] && [ "$previous" != "$next" ]; then
        printf '%s\n' "$previous"
    fi
    printf '%s\n' "$next"
} >"$stage/receipt"
mv -f "$stage/receipt" "$receipt"
mv -f "$stage/ometsuke" "$target"
printf 'Installed %s at %s\n' "$version" "$target"
printf 'With %s on PATH, run ometsuke demo.\n' "$bin_dir"
