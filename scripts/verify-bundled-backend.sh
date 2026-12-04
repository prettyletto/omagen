#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
SOURCE_ROOT="$SCRIPT_ROOT"
REQUIRE_LOCAL_TOOLCHAIN=false

usage() {
    cat <<EOF
Usage: $0 [--source-root DIR] [--require-local-toolchain]

Rebuild and compare both bundled backend executables. The default source root
is this script's repository. Alternate source roots are built only by the
caller checkout's builder, never by a candidate checkout helper.
EOF
}

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    exit 1
}

while (($# > 0)); do
    case "$1" in
        --source-root)
            (($# >= 2)) || { usage >&2; exit 2; }
            SOURCE_ROOT="$2"
            shift 2
            ;;
        --require-local-toolchain)
            REQUIRE_LOCAL_TOOLCHAIN=true
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            usage >&2
            exit 2
            ;;
    esac
done

[[ -d "$SOURCE_ROOT" ]] || fail "source root is not a directory: $SOURCE_ROOT"
SOURCE_ROOT="$(cd -- "$SOURCE_ROOT" && pwd)"
BIN="$SOURCE_ROOT/bin/omagen"
STUDIO_BIN="$SOURCE_ROOT/bin/omagen-studio"
TEMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/omagen-backend-verify.XXXXXXXX")"
cleanup() {
    rm -rf -- "$TEMP_ROOT"
}
trap cleanup EXIT

for executable in "$BIN" "$STUDIO_BIN"; do
    if [[ ! -f "$executable" || -L "$executable" || ! -x "$executable" ]]; then
        printf 'FAIL: bundled executable is missing, symlinked, or not executable: %s\n' "$executable" >&2
        exit 1
    fi
done

build_args=(--source-root "$SOURCE_ROOT" --output "$TEMP_ROOT/omagen")
if [[ "$REQUIRE_LOCAL_TOOLCHAIN" == true ]]; then
    build_args+=(--require-local-toolchain)
fi
"$SCRIPT_ROOT/scripts/build-backend.sh" "${build_args[@]}"

if ! cmp -s "$BIN" "$TEMP_ROOT/omagen"; then
    printf 'FAIL: %s does not match a deterministic build of the selected backend source\n' "$BIN" >&2
    printf 'tracked: '
    sha256sum "$BIN"
    printf 'rebuilt: '
    sha256sum "$TEMP_ROOT/omagen"
    exit 1
fi

if ! cmp -s "$STUDIO_BIN" "$TEMP_ROOT/omagen-studio"; then
    printf 'FAIL: %s does not match a deterministic build of the selected backend source\n' "$STUDIO_BIN" >&2
    printf 'tracked: '
    sha256sum "$STUDIO_BIN"
    printf 'rebuilt: '
    sha256sum "$TEMP_ROOT/omagen-studio"
    exit 1
fi

printf 'Bundled backend verified against selected source: '
sha256sum "$BIN"
printf 'Bundled Studio TUI verified against selected source: '
sha256sum "$STUDIO_BIN"
