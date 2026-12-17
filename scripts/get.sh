#!/bin/sh
# Ometsuke one-line installer:
#   curl -fsSL https://raw.githubusercontent.com/egeominotti/ometsuke/main/scripts/get.sh | sh
# Downloads a GitHub release archive, checks its SHA-256 against checksums.txt
# and installs the binary per user ($HOME/.local/bin). --stack (Linux, root) runs
# the verified archive's install-stack.sh, which also fetches Tetragon and checks
# it against the checksum file Cilium publishes beside it.
set -eu

REPO=egeominotti/ometsuke
SELF_URL="https://raw.githubusercontent.com/$REPO/main/scripts/get.sh"

usage() {
    cat <<'EOF'
Usage: get.sh [options]

Install Ometsuke from a GitHub release after verifying its SHA-256 checksum.

Options:
  --version TAG          Release to install (default: latest; env OMETSUKE_VERSION)
  --bin-dir DIR          Install directory (default: $HOME/.local/bin; env OMETSUKE_BIN_DIR)
  --stack MODE           Linux, as root: also install Tetragon and systemd units.
                         MODE is standalone, hub or agent
  --hub-url URL          Hub URL for --stack agent (needs OMETSUKE_FLEET_TOKEN)
  --node-id ID           Node name for --stack agent (default: the host name)
  --verify-provenance    Also verify the GitHub build attestation with gh
  -h, --help             Show this help

Environment:
  OMETSUKE_DOWNLOAD_URL  https:// or file:// mirror holding latest and <tag>/ files
  NO_COLOR               Disable coloured output
EOF
}

setup_colors() {
    if [ -t 1 ] && [ -z "${NO_COLOR:-}" ] && [ "${TERM:-}" != dumb ]; then
        bold=$(printf '\033[1m') dim=$(printf '\033[2m') green=$(printf '\033[32m')
        red=$(printf '\033[31m') cyan=$(printf '\033[36m') reset=$(printf '\033[0m') mark='✓'
    else
        bold='' dim='' green='' red='' cyan='' reset='' mark='-'
    fi
}

step() { printf '%s==>%s %s%s%s\n' "$cyan" "$reset" "$bold" "$*" "$reset"; }
ok() { printf '    %s%s%s %s\n' "$green" "$mark" "$reset" "$*"; }
die() { printf '%serror:%s %s\n' "$red" "$reset" "$*" >&2; exit 1; }
usage_error() { printf 'get.sh: %s\n\n' "$*" >&2; usage >&2; exit 2; }

parse_args() {
    version=${OMETSUKE_VERSION:-} bin_dir=${OMETSUKE_BIN_DIR:-}
    stack='' hub_url='' node_id='' provenance=''
    while [ $# -gt 0 ]; do
        case "$1" in
            -h | --help) usage; exit 0 ;;
            --verify-provenance) provenance=1; shift ;;
            --version | --bin-dir | --stack | --hub-url | --node-id)
                if [ $# -lt 2 ] || [ -z "$2" ]; then usage_error "$1 needs a value"; fi
                case "$1" in
                    --version) version=$2 ;;
                    --bin-dir) bin_dir=$2 ;;
                    --stack) stack=$2 ;;
                    --hub-url) hub_url=$2 ;;
                    --node-id) node_id=$2 ;;
                esac
                shift 2
                ;;
            *) usage_error "unknown option: $1" ;;
        esac
    done
    case "$stack" in '' | standalone | hub | agent) ;; *) usage_error "--stack must be standalone, hub or agent" ;; esac
    if [ "$stack" != agent ] && [ -n "$hub_url$node_id" ]; then
        usage_error "--hub-url and --node-id go with --stack agent"
    fi
    if [ "$stack" = agent ]; then
        [ -n "$hub_url" ] || usage_error "--stack agent needs --hub-url URL"
        [ -n "${OMETSUKE_FLEET_TOKEN:-}" ] || usage_error "--stack agent needs OMETSUKE_FLEET_TOKEN in the environment"
    fi
    if [ -n "$stack" ] && [ -n "$bin_dir" ]; then
        usage_error "--stack installs into /usr/local/bin; drop --bin-dir"
    fi
    mirror=${OMETSUKE_DOWNLOAD_URL:-}
    mirror=${mirror%/}
    case "$mirror" in '' | https://* | file://*) ;; *) usage_error "OMETSUKE_DOWNLOAD_URL must start with https:// or file://" ;; esac
}

detect_platform() {
    kernel=$(uname -s) machine=$(uname -m)
    case "$kernel" in
        Linux) os=linux ;;
        Darwin) os=darwin ;;
        *) os=$(printf '%s' "$kernel" | tr '[:upper:]' '[:lower:]') ;;
    esac
    case "$machine" in
        x86_64 | amd64) arch=amd64 ;;
        aarch64 | arm64) arch=arm64 ;;
        *) arch=$machine ;;
    esac
    case "$os/$arch" in
        linux/amd64 | linux/arm64 | darwin/arm64) ;;
        *) die "no prebuilt binary for $os/$machine. Build from source with Go 1.27:
  git clone https://github.com/$REPO && cd ometsuke && go build -o ometsuke ./cmd/ometsuke" ;;
    esac
}

check_privileges() {
    uid=$(id -u)
    if [ -n "$stack" ]; then
        [ "$os" = linux ] || die "--stack sets up Tetragon and systemd, which need Linux (this host is $os)"
        [ "$uid" = 0 ] || die "--stack needs root. Run: curl -fsSL $SELF_URL | sudo $(rerun_args)"
    elif [ "$uid" = 0 ]; then
        die "run as your regular account: Ometsuke installs per user, without root.
  For a system install with Tetragon and systemd, add --stack standalone (Linux)."
    fi
}

# The same command again, for root: every option, the fleet token by name only.
rerun_args() {
    [ "$stack" != agent ] || printf 'OMETSUKE_FLEET_TOKEN=… '
    [ -z "$mirror" ] || printf 'OMETSUKE_DOWNLOAD_URL=%s ' "$mirror"
    printf 'sh -s -- --stack %s' "$stack"
    [ -z "$hub_url" ] || printf ' --hub-url %s' "$hub_url"
    [ -z "$node_id" ] || printf ' --node-id %s' "$node_id"
    [ -z "$version" ] || printf ' --version %s' "$version"
    [ -z "$provenance" ] || printf ' --verify-provenance'
}

need() { command -v "$1" >/dev/null 2>&1 || die "$1 is required but was not found on PATH"; }

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then sum=$(sha256sum <"$1"); else sum=$(shasum -a 256 <"$1"); fi
    printf '%s\n' "${sum%% *}"
}

# fetch URL DEST: three attempts. Some curl releases exit 0 on failure when
# --retry is set, so the loop is ours and the file must exist afterwards.
fetch() {
    attempt=1
    while :; do
        rm -f "$2"
        rc=0
        curl -fsSL --proto '=https,file' --proto-redir '=https' -o "$2" "$1" || rc=$?
        if [ "$rc" -eq 0 ] && [ -f "$2" ]; then return 0; fi
        # Retry only network failures (resolve, connect, timeout, TLS, reset).
        case "$rc" in 6 | 7 | 18 | 28 | 35 | 52 | 55 | 56) ;; *) return 1 ;; esac
        [ "$attempt" -lt 3 ] || return 1
        attempt=$((attempt + 1))
        sleep "$attempt"
    done
}

resolve_version() {
    if [ -n "$version" ]; then
        case "$version" in [0-9]*) version=v$version ;; esac
        label=$version
    elif [ -n "$mirror" ]; then
        fetch "$mirror/latest" "$tmp/latest" || die "cannot read $mirror/latest; pass --version TAG"
        version=$(tr -d ' \t\r\n' <"$tmp/latest") label="$version (latest)"
    else
        url=$(curl -fsSLI --proto '=https' --proto-redir '=https' -o /dev/null -w '%{url_effective}' \
            "https://github.com/$REPO/releases/latest") || die "cannot reach GitHub to find the latest release; pass --version TAG"
        version=${url##*/} label="$version (latest)"
    fi
    case "$version" in
        v[0-9]*.[0-9]*.[0-9]*) ;;
        *) die "could not determine a release tag (got '$version'); pass --version vX.Y.Z" ;;
    esac
    case "$version" in *[!0-9A-Za-z.+-]*) die "invalid release tag '$version'" ;; esac
    if [ -n "$mirror" ]; then base="$mirror/$version"; else base="https://github.com/$REPO/releases/download/$version"; fi
}

download_and_verify() {
    archive="ometsuke_${version}_${os}_${arch}.tar.gz"
    step "Downloading $archive"
    fetch "$base/$archive" "$tmp/$archive" || die "download failed: $base/$archive
  Check that release $version exists and ships $os/$arch."
    fetch "$base/checksums.txt" "$tmp/checksums.txt" || die "download failed: $base/checksums.txt"
    ok "$(wc -c <"$tmp/$archive" | tr -d ' ') bytes"

    step "Verifying SHA-256"
    expected=$(awk -v f="$archive" '$2 == f || $2 == "*" f { print $1; exit }' "$tmp/checksums.txt")
    [ -n "$expected" ] || die "checksums.txt has no entry for $archive"
    actual=$(sha256_of "$tmp/$archive")
    [ "$expected" = "$actual" ] || die "checksum mismatch for $archive
  expected $expected
  got      $actual
  Refusing to install. Retry, or report it at https://github.com/$REPO/issues"
    ok "$actual"

    if [ -n "$provenance" ]; then
        step "Verifying build provenance"
        command -v gh >/dev/null 2>&1 || die "--verify-provenance needs the GitHub CLI (gh)"
        gh attestation verify "$tmp/$archive" --repo "$REPO" >"$tmp/provenance.log" 2>&1 ||
            { cat "$tmp/provenance.log" >&2; die "provenance verification failed for $archive"; }
        ok "attested by GitHub Actions for $REPO"
    fi

    tar -xzf "$tmp/$archive" -C "$tmp" || die "cannot extract $archive"
    dir="$tmp/ometsuke_${version}_${os}_${arch}"
    [ -f "$dir/ometsuke" ] || die "$archive does not contain the ometsuke binary"
}

# Older archives carry no install.sh: install like it does, with the same
# receipt, so later releases recognise and upgrade this copy.
install_direct() {
    umask 077
    mkdir -p "$bin_dir" || die "cannot create $bin_dir"
    target="$bin_dir/ometsuke" receipt="$bin_dir/.ometsuke-install.sha256" previous=''
    if [ -e "$target" ] || [ -L "$target" ]; then
        { [ -f "$target" ] && [ ! -L "$target" ] && [ -f "$receipt" ] && previous=$(sha256_of "$target") &&
            grep -Fqx "$previous" "$receipt"; } || die "refusing to replace $target: this installer did not put it
  there, or it changed since. Move it away or choose another --bin-dir."
    fi
    stage=$(mktemp -d "$bin_dir/.ometsuke-stage.XXXXXX")
    cp "$dir/ometsuke" "$stage/ometsuke"
    chmod 0755 "$stage/ometsuke"
    reported=$("$stage/ometsuke" -version 2>/dev/null) || reported=''
    case "$reported" in 'ometsuke '?*) ;; *) die "the downloaded binary did not report an Ometsuke version" ;; esac
    next=$(sha256_of "$stage/ometsuke")
    { if [ -n "$previous" ] && [ "$previous" != "$next" ]; then printf '%s\n' "$previous"; fi
        printf '%s\n' "$next"; } >"$stage/receipt"
    mv -f "$stage/receipt" "$receipt"
    mv -f "$stage/ometsuke" "$target"
}

install_user() {
    step "Installing into $bin_dir"
    if [ -f "$dir/install.sh" ]; then
        sh "$dir/install.sh" --bin-dir "$bin_dir" >"$tmp/install.log" 2>&1 || {
            sed 's/^/  /' "$tmp/install.log" >&2
            die "the release installer did not install into $bin_dir"
        }
    else
        install_direct
    fi
    installed=$("$bin_dir/ometsuke" -version)
    ok "$installed at $bin_dir/ometsuke"
}

install_stack() {
    step "Installing the $stack stack (Tetragon, Ometsuke, systemd)"
    [ -f "$dir/install-stack.sh" ] || die "release $version predates --stack: its archive has no install-stack.sh.
  Choose a newer release with --version."
    need bash
    set -- "--$stack"
    [ -z "$hub_url" ] || set -- "$@" --hub-url "$hub_url"
    [ -z "$node_id" ] || set -- "$@" --node-id "$node_id"
    (cd "$dir" && bash ./install-stack.sh "$@") || die "install-stack.sh failed"
    ok "stack installed"
}

finish() {
    printf '\n%sOmetsuke is installed.%s\n\n' "$bold" "$reset"
    if [ -n "$stack" ]; then
        printf '  Service status:   systemctl status ometsuke%s\n' "$([ "$stack" = agent ] && printf -- '-agent')"
        [ "$stack" = agent ] || printf '  Operator link:    sudo cat /var/lib/ometsuke/operator.url\n'
    else
        # shellcheck disable=SC2016 # $PATH is for the user's profile, unexpanded.
        case ":$PATH:" in
            *":$bin_dir:"*) ;;
            *) printf '  %s is not on your PATH. Add it to your shell profile:\n    export PATH="%s:$PATH"\n\n' \
                "$bin_dir" "$bin_dir" ;;
        esac
        printf '  Try the console:  ometsuke demo\n'
        printf '  Beside Tetragon:  ometsuke -tetragon unix:///var/run/tetragon/tetragon.sock\n'
    fi
    printf '  Documentation:    https://github.com/%s#readme\n\n' "$REPO"
}

cleanup() { [ -z "$stage" ] || rm -rf "$stage"; [ -z "$tmp" ] || rm -rf "$tmp"; }

main() {
    setup_colors
    parse_args "$@"
    detect_platform
    check_privileges
    need curl
    need tar
    command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 || die "sha256sum or shasum is required"
    if [ -z "$stack" ] && [ -z "$bin_dir" ]; then
        [ -n "${HOME:-}" ] || die "HOME is unset; pass --bin-dir DIR"
        bin_dir="$HOME/.local/bin"
    fi
    case "$bin_dir" in '' | /*) ;; *) bin_dir="$PWD/$bin_dir" ;; esac

    tmp='' stage=''
    trap cleanup 0
    trap 'exit 1' HUP INT TERM
    tmp=$(mktemp -d "${TMPDIR:-/tmp}/ometsuke-get.XXXXXX") || die "cannot create a temporary directory"

    printf '\n%sOmetsuke installer%s  %sfree and open source, MIT licensed%s\n\n' "$bold" "$reset" "$dim" "$reset"
    resolve_version
    printf '  release   %s\n  platform  %s/%s\n  target    %s\n\n' "$label" "$os" "$arch" \
        "${stack:+$stack stack (/usr/local/bin, systemd)}${bin_dir}"
    download_and_verify
    if [ -n "$stack" ]; then install_stack; else install_user; fi
    finish
}

main "$@"
