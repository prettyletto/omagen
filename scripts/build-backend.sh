#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
SOURCE_ROOT="$SCRIPT_ROOT"
OUTPUT=''
POSITIONAL_OUTPUT=''
OUTPUT_OPTION_SET=false
REQUIRE_LOCAL_TOOLCHAIN=false
RELEASE=false

usage() {
    cat <<EOF
Usage: $0 [--source-root DIR] [--output FILE | --release] [--require-local-toolchain] [OUTPUT]

Build both bundled backend executables from the selected source root.
By default, write both executables under build/dev/bin/ in this checkout.
Use --release to write the finalized package executables under bin/.
When --require-local-toolchain is set, only an already-installed exact Go
version from backend/go.mod is accepted and toolchain downloads are disabled.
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
        --output)
            (($# >= 2)) || { usage >&2; exit 2; }
            [[ "$OUTPUT_OPTION_SET" == false && -z "$POSITIONAL_OUTPUT" ]] || { usage >&2; exit 2; }
            OUTPUT_OPTION_SET=true
            OUTPUT="$2"
            shift 2
            ;;
        --release)
            RELEASE=true
            shift
            ;;
        --require-local-toolchain)
            REQUIRE_LOCAL_TOOLCHAIN=true
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        --*)
            usage >&2
            exit 2
            ;;
        *)
            [[ -z "$POSITIONAL_OUTPUT" && "$OUTPUT_OPTION_SET" == false ]] || { usage >&2; exit 2; }
            POSITIONAL_OUTPUT="$1"
            shift
            ;;
    esac
done

if [[ -n "$POSITIONAL_OUTPUT" ]]; then
    OUTPUT="$POSITIONAL_OUTPUT"
fi

[[ -d "$SOURCE_ROOT" ]] || fail "source root is not a directory: $SOURCE_ROOT"
SOURCE_ROOT="$(cd -- "$SOURCE_ROOT" && pwd)"
[[ -f "$SOURCE_ROOT/backend/go.mod" ]] || fail "backend/go.mod is missing under $SOURCE_ROOT"

if [[ "$RELEASE" == true ]]; then
    [[ "$SOURCE_ROOT" == "$SCRIPT_ROOT" && -z "$OUTPUT" ]] || fail "--release requires this checkout and its default package paths"
    OUTPUT="$SCRIPT_ROOT/bin/omagen"
elif [[ -z "$OUTPUT" ]]; then
    [[ "$SOURCE_ROOT" == "$SCRIPT_ROOT" ]] || fail "--output is required when --source-root selects another checkout"
    OUTPUT="$SCRIPT_ROOT/build/dev/bin/omagen"
fi

if [[ "$OUTPUT" != /* ]]; then
    OUTPUT="$SCRIPT_ROOT/$OUTPUT"
fi
if [[ "$RELEASE" == false ]]; then
    for target in "$OUTPUT" "$(dirname -- "$OUTPUT")/omagen-studio"; do
        resolved="$(realpath -m -- "$target")"
        for checkout in "$SCRIPT_ROOT" "$SOURCE_ROOT"; do
            package_dir="$(realpath -m -- "$checkout/bin")"
            [[ "$resolved" != "$package_dir/"* ]] || fail "writing package binaries requires --release"
        done
    done
fi
STUDIO_OUTPUT="$(dirname -- "$OUTPUT")/omagen-studio"
TOOLCHAIN_VERSION="$(awk '$1 == "go" { print $2; exit }' "$SOURCE_ROOT/backend/go.mod")"

[[ "$TOOLCHAIN_VERSION" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]] || fail "backend/go.mod does not declare a valid Go version"

GO_TOOLCHAIN="go$TOOLCHAIN_VERSION"
GO_BIN=go
if [[ "$REQUIRE_LOCAL_TOOLCHAIN" == true ]]; then
    command -v go >/dev/null 2>&1 || fail "the pinned Go toolchain is not installed locally"
    if ! INSTALLED_TOOLCHAIN="$(GOENV=off GOTOOLCHAIN=local go version 2>/dev/null | awk '{print $3}')"; then
        fail "the pinned Go toolchain is not installed locally"
    fi
    if [[ "$INSTALLED_TOOLCHAIN" != "$GO_TOOLCHAIN" ]]; then
        GOMODCACHE="$(GOENV=off GOTOOLCHAIN=local go env GOMODCACHE)"
        CACHED_TOOLCHAIN="$GOMODCACHE/golang.org/toolchain@v0.0.1-${GO_TOOLCHAIN}.linux-amd64/bin/go"
        if [[ ! -x "$CACHED_TOOLCHAIN" ]]; then
            fail "local Go toolchain $INSTALLED_TOOLCHAIN does not match required $GO_TOOLCHAIN and no exact cached toolchain is available"
        fi
        if ! CACHED_TOOLCHAIN_VERSION="$(GOENV=off GOTOOLCHAIN=local "$CACHED_TOOLCHAIN" version 2>/dev/null | awk '{print $3}')"; then
            fail "cached Go toolchain $CACHED_TOOLCHAIN could not be inspected"
        fi
        if [[ "$CACHED_TOOLCHAIN_VERSION" != "$GO_TOOLCHAIN" ]]; then
            fail "cached Go toolchain reports $CACHED_TOOLCHAIN_VERSION instead of $GO_TOOLCHAIN"
        fi
        GO_BIN="$CACHED_TOOLCHAIN"
    fi
    GO_TOOLCHAIN=local
fi

mkdir -p "$(dirname -- "$OUTPUT")"

# This command intentionally duplicates the repository's stable source-to-
# binary transformation only through named options above. In fallback mode it
# builds candidate sources with this caller-owned script and cannot download a
# replacement compiler.
(
    cd "$SOURCE_ROOT/backend"
    GOENV=off \
    GOFLAGS= \
    GOTOOLCHAIN="$GO_TOOLCHAIN" \
    GOEXPERIMENT=nodwarf5 \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOAMD64=v1 \
    "$GO_BIN" build \
        -mod=readonly \
        -trimpath \
        -buildvcs=false \
        -ldflags='-buildid=' \
        -o "$OUTPUT" \
        ./cmd/omagen

    GOENV=off \
    GOFLAGS= \
    GOTOOLCHAIN="$GO_TOOLCHAIN" \
    GOEXPERIMENT=nodwarf5 \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOAMD64=v1 \
    "$GO_BIN" build \
        -mod=readonly \
        -trimpath \
        -buildvcs=false \
        -ldflags='-buildid=' \
        -o "$STUDIO_OUTPUT" \
        ./cmd/omagen-studio
)

chmod +x "$OUTPUT" "$STUDIO_OUTPUT"
