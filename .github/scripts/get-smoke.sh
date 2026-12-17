#!/bin/sh
# Exercise the one-line installer (scripts/get.sh) against a fake release
# mirror served over file://, without network access or the user's PATH.
set -eu

root=$(CDPATH='' cd -P "$(dirname "$0")/../.." && pwd)
get="$root/scripts/get.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' 0
trap 'exit 1' HUP INT TERM

fail() {
    printf '%s\n' "get smoke: $*" >&2
    exit 1
}

# status WANT CMD...: run CMD, keep its output in $work/last-output, and
# require exit status WANT.
status() {
    want=$1
    shift
    got=0
    "$@" >"$work/last-output" 2>&1 || got=$?
    if [ "$got" -ne "$want" ]; then
        cat "$work/last-output" >&2
        fail "wanted exit $want, got $got: $*"
    fi
}

said() {
    grep -Fq -- "$1" "$work/last-output" || {
        cat "$work/last-output" >&2
        fail "output lacks: $1"
    }
}

digest() {
    if command -v sha256sum >/dev/null 2>&1; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}

[ -x "$get" ] || fail "scripts/get.sh is missing or not executable"

case "$(uname -s)" in Linux) host_os=linux ;; Darwin) host_os=darwin ;; *) fail "unsupported test host" ;; esac
case "$(uname -m)" in x86_64 | amd64) host_arch=amd64 ;; aarch64 | arm64) host_arch=arm64 ;; *) fail "unsupported test host" ;; esac

# Fake tools: uname follows FAKE_UNAME_S/FAKE_UNAME_M, id reports root, gh
# refuses every attestation.
shims="$work/shims"
mkdir -p "$shims/uname" "$shims/root" "$shims/gh"
real_uname=$(command -v uname)
cat >"$shims/uname/uname" <<FAKE
#!/bin/sh
case "\$1" in
    -s) [ -n "\${FAKE_UNAME_S:-}" ] && { printf '%s\n' "\$FAKE_UNAME_S"; exit 0; } ;;
    -m) [ -n "\${FAKE_UNAME_M:-}" ] && { printf '%s\n' "\$FAKE_UNAME_M"; exit 0; } ;;
esac
exec "$real_uname" "\$@"
FAKE
# shellcheck disable=SC2016 # the shim expands its own arguments.
printf '#!/bin/sh\n[ "$1" = -u ] && { echo 0; exit 0; }\nexec /usr/bin/id "$@"\n' >"$shims/root/id"
printf '#!/bin/sh\necho "attestation not found" >&2\nexit 1\n' >"$shims/gh/gh"
chmod +x "$shims/uname/uname" "$shims/root/id" "$shims/gh/gh"
SHIM_PATH="$shims/uname:$PATH"

# A mirror: BASE/latest holds the tag; BASE/<tag>/ holds the archives and
# checksums.txt. v9.9.9 ships install.sh and install-stack.sh; v9.9.8 is an
# older layout with neither.
mirror="$work/mirror"
make_archive() { # TAG OS ARCH BINARY EXTRAS
    name="ometsuke_$1_$2_$3"
    stage="$work/stage/$name"
    mkdir -p "$stage" "$mirror/$1"
    cp "$4" "$stage/ometsuke"
    chmod 0755 "$stage/ometsuke"
    if [ "$5" = yes ]; then
        cp "$root/scripts/install.sh" "$stage/install.sh"
        cat >"$stage/install-stack.sh" <<'STUB'
#!/usr/bin/env bash
[[ -x ./ometsuke ]] || { echo "stub: no ./ometsuke in $PWD" >&2; exit 9; }
printf '%s\n' "$*" >"$STACK_LOG"
STUB
    fi
    (cd "$work/stage" && tar -czf "$mirror/$1/$name.tar.gz" "$name")
    rm -rf "$stage"
}
for tag in v9.9.9 v9.9.8; do
    (cd "$root" && CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=$tag" -o "$work/ometsuke-$tag" ./cmd/ometsuke)
    extras=no
    [ "$tag" = v9.9.9 ] && extras=yes
    make_archive "$tag" "$host_os" "$host_arch" "$work/ometsuke-$tag" "$extras"
    [ "$host_os/$host_arch" = linux/amd64 ] || make_archive "$tag" linux amd64 "$work/ometsuke-$tag" "$extras"
    (cd "$mirror/$tag" && digest ./*.tar.gz | sed 's#  \./#  #' >checksums.txt)
done
printf '%s\n' v9.9.9 >"$mirror/latest"
export OMETSUKE_DOWNLOAD_URL="file://$mirror"
export TMPDIR="$work/tmp"
mkdir "$TMPDIR"
export NO_COLOR=1
unset OMETSUKE_VERSION OMETSUKE_BIN_DIR

no_temp_left() {
    [ -z "$(ls -A "$TMPDIR")" ] || fail "temporary files left in TMPDIR: $(ls -A "$TMPDIR")"
}

# 1. Usage.
status 0 sh "$get" --help
said 'Usage'
status 2 sh "$get" --bin-dir
status 2 sh "$get" --bogus
status 2 sh "$get" --stack sideways
status 2 sh "$get" --hub-url https://hub.example
no_temp_left

# 2. Latest release through a pipe, as the README runs it.
bin="$work/bin dir"
# shellcheck disable=SC2016 # sh -c expands its own arguments.
status 0 sh -c 'cat "$1" | sh -s -- --bin-dir "$2"' sh "$get" "$bin"
[ "$("$bin/ometsuke" -version)" = 'ometsuke v9.9.9' ] || fail "latest install"
[ -f "$bin/.ometsuke-install.sha256" ] || fail "no receipt"
said 'export PATH="'
said 'ometsuke demo'
no_temp_left

# 3. An older archive without install.sh, then an upgrade over it.
old="$work/old bin"
status 0 sh "$get" --version v9.9.8 --bin-dir "$old"
[ "$("$old/ometsuke" -version)" = 'ometsuke v9.9.8' ] || fail "older archive install"
LC_ALL=C awk 'length($0) != 64 || /[^0-9a-f]/ { bad = 1 } END { exit (bad || NR != 1) }' "$old/.ometsuke-install.sha256" ||
    fail "older archive receipt"
status 0 env OMETSUKE_BIN_DIR="$old" sh "$get"
[ "$("$old/ometsuke" -version)" = 'ometsuke v9.9.9' ] || fail "upgrade over older install"
printf '%s\n' unrelated >"$work/unrelated"
mkdir "$work/taken"
cp "$work/unrelated" "$work/taken/ometsuke"
status 1 sh "$get" --version v9.9.8 --bin-dir "$work/taken"
[ "$(cat "$work/taken/ometsuke")" = unrelated ] || fail "replaced an unrelated file"
no_temp_left

# 4. Download and integrity failures leave the destination alone.
before=$(digest "$bin/ometsuke")
status 1 sh "$get" --version v0.0.0 --bin-dir "$bin"
said 'download'
cp -R "$mirror" "$work/bad"
printf 'x' >>"$work/bad/v9.9.9/ometsuke_v9.9.9_${host_os}_${host_arch}.tar.gz"
status 1 env OMETSUKE_DOWNLOAD_URL="file://$work/bad" sh "$get" --bin-dir "$bin"
said 'checksum'
status 1 env PATH="$shims/gh:$PATH" sh "$get" --verify-provenance --bin-dir "$bin"
said 'provenance'
[ "$(digest "$bin/ometsuke")" = "$before" ] || fail "a failed run changed the installed binary"
no_temp_left

# 5. Root without --stack stops before any download.
status 1 env PATH="$shims/root:$PATH" OMETSUKE_DOWNLOAD_URL=file:///nonexistent sh "$get" --bin-dir "$work/root bin"
said 'regular account'
[ ! -e "$work/root bin" ] || fail "made a directory as root"

# 6. Unsupported platform.
status 1 env PATH="$SHIM_PATH" FAKE_UNAME_S=Darwin FAKE_UNAME_M=x86_64 sh "$get" --bin-dir "$work/intel"
said 'darwin/x86_64'
said 'go build'
[ ! -e "$work/intel" ] || fail "made a directory for an unsupported platform"

# 7. --stack needs Linux and root, then runs the archive's install-stack.sh.
status 1 env PATH="$SHIM_PATH" FAKE_UNAME_S=Darwin FAKE_UNAME_M=arm64 sh "$get" --stack hub
said 'Linux'
status 1 env PATH="$SHIM_PATH" FAKE_UNAME_S=Linux FAKE_UNAME_M=x86_64 sh "$get" --stack hub
said 'root'
# The re-run hint keeps every option and the token's name, never its value.
status 1 env PATH="$SHIM_PATH" FAKE_UNAME_S=Linux FAKE_UNAME_M=x86_64 OMETSUKE_FLEET_TOKEN=s3cret-token \
    sh "$get" --stack agent --hub-url https://hub.example --node-id n1 --version v9.9.9
said "| sudo OMETSUKE_FLEET_TOKEN=… OMETSUKE_DOWNLOAD_URL=file://$mirror sh -s -- --stack agent --hub-url https://hub.example --node-id n1 --version v9.9.9"
! grep -Fq s3cret-token "$work/last-output" || fail "the root hint printed the fleet token"
status 2 env PATH="$shims/root:$SHIM_PATH" FAKE_UNAME_S=Linux FAKE_UNAME_M=x86_64 sh "$get" --stack agent
said '--hub-url'
export STACK_LOG="$work/stack-args"
status 0 env PATH="$shims/root:$SHIM_PATH" FAKE_UNAME_S=Linux FAKE_UNAME_M=x86_64 OMETSUKE_FLEET_TOKEN=t \
    sh "$get" --stack agent --hub-url https://hub.example --node-id n1
[ "$(cat "$STACK_LOG")" = '--agent --hub-url https://hub.example --node-id n1' ] || fail "stack arguments: $(cat "$STACK_LOG")"

# 8. A release without install-stack.sh cannot run --stack.
status 1 env PATH="$shims/root:$SHIM_PATH" FAKE_UNAME_S=Linux FAKE_UNAME_M=x86_64 sh "$get" --stack standalone --version v9.9.8
said 'predates --stack'
no_temp_left
printf '%s\n' 'get smoke: passed'
