#!/bin/sh
# Exercise the source and archive installers without touching the user's PATH.
set -eu

root=$(CDPATH= cd -P "$(dirname "$0")/../.." && pwd)
work=$(mktemp -d)
demo=
cleanup() {
    if [ -n "$demo" ]; then
        kill -TERM "$demo" 2>/dev/null || :
        wait "$demo" || :
    fi
    rm -rf "$work"
}
trap cleanup 0
trap 'exit 1' HUP INT TERM

fail() {
    printf '%s\n' "install smoke: $*" >&2
    exit 1
}

status() {
    want=$1
    shift
    got=0
    "$@" >"$work/last-output" 2>&1 || got=$?
    if [ "$got" -ne "$want" ]; then
        cat "$work/last-output" >&2
        fail "wanted exit $want, got $got"
    fi
}

source="$root/scripts/install.sh"
[ -x "$source" ] || fail "source installer is missing or not executable"
"$source" --help >/dev/null
status 2 "$source" --bin-dir
status 2 "$source" --unknown
mkdir "$work/isolated tools"
cat >"$work/isolated tools/go" <<'FAKE'
#!/bin/sh
exit 97
FAKE
chmod +x "$work/isolated tools/go"

source_bin="$work/source bin"
(cd "$work" && "$source" --bin-dir "$source_bin")
[ "$("$source_bin/ometsuke" -version)" = 'ometsuke dev' ] || fail "source binary version"
status 97 env "PATH=$work/isolated tools:$PATH" "$source" --bin-dir "$source_bin"
[ "$("$source_bin/ometsuke" -version)" = 'ometsuke dev' ] || fail "failed build changed installed binary"

archive="$work/extracted archive"
mkdir "$archive"
cp "$source" "$archive/install.sh"
(cd "$root" && CGO_ENABLED=0 go build -trimpath -ldflags '-X main.version=v9.9.9' -o "$archive/ometsuke" ./cmd/ometsuke)
archive_bin="$work/archive bin"
PATH="$work/isolated tools:$PATH" "$archive/install.sh" --bin-dir "$archive_bin"
[ "$("$archive_bin/ometsuke" -version)" = 'ometsuke v9.9.9' ] || fail "archive binary version"
PATH="$work/isolated tools:$PATH" "$archive/install.sh" --bin-dir "$source_bin"
[ "$("$source_bin/ometsuke" -version)" = 'ometsuke v9.9.9' ] || fail "archive did not upgrade the source install"

# Start the installed binary from outside the source and archive directories.
cd "$work"
TMPDIR="$work" "$archive_bin/ometsuke" demo >"$work/demo-out" 2>"$work/demo-log" &
demo=$!
attempts=0
until [ "$attempts" -eq 100 ]; do
    port=$(sed -n 's/.*msg=listening addr=127[.]0[.]0[.]1:\([0-9][0-9]*\)$/\1/p' "$work/demo-log")
    if [ -n "$port" ] && curl --noproxy 127.0.0.1 --max-time 1 -fsS "http://127.0.0.1:$port/api/v1/density" >"$work/density.json" 2>/dev/null &&
        grep -Eq '"total":[[:space:]]*11([,}])' "$work/density.json"; then
        break
    fi
    kill -0 "$demo" 2>/dev/null || fail "installed demo exited while starting"
    attempts=$((attempts + 1))
    sleep 0.1
done
[ "$attempts" -lt 100 ] || fail "installed demo did not replay all 11 bundled entries"
kill -TERM "$demo"
wait "$demo"
demo=

unrelated_bin="$work/unrelated bin"
mkdir "$unrelated_bin"
printf '%s\n' unrelated >"$unrelated_bin/ometsuke"
status 1 "$archive/install.sh" --bin-dir "$unrelated_bin"
[ "$(cat "$unrelated_bin/ometsuke")" = unrelated ] || fail "installer changed an unrelated file"
printf '%s\n' changed >"$archive_bin/ometsuke"
status 1 "$archive/install.sh" --bin-dir "$archive_bin"
[ "$(cat "$archive_bin/ometsuke")" = changed ] || fail "installer changed a modified binary"
rm "$unrelated_bin/ometsuke"
ln -s "$archive_bin/ometsuke" "$unrelated_bin/ometsuke"
status 1 "$archive/install.sh" --bin-dir "$unrelated_bin"
[ -L "$unrelated_bin/ometsuke" ] || fail "installer replaced an unrelated symlink"
[ "$(cat "$archive_bin/ometsuke")" = changed ] || fail "installer followed an unrelated symlink"

cat >"$work/isolated tools/id" <<'FAKE'
#!/bin/sh
printf '%s\n' 0
FAKE
chmod +x "$work/isolated tools/id"
status 1 env "PATH=$work/isolated tools:$PATH" "$archive/install.sh" --bin-dir "$work/root rejected"
[ ! -e "$work/root rejected" ] || fail "installer made a directory while running as root"
printf '%s\n' 'install smoke: passed'
