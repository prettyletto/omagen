#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
TEMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/omagen-build-mode-test.XXXXXXXX")"
cleanup() {
    rm -rf -- "$TEMP_ROOT"
}
trap cleanup EXIT

FIXTURE="$TEMP_ROOT/repo"
mkdir -p "$FIXTURE/scripts" "$FIXTURE/backend" "$TEMP_ROOT/fake-bin"
cp "$ROOT/scripts/build-backend.sh" "$FIXTURE/scripts/build-backend.sh"
printf 'module example.invalid/omagen\n\ngo 1.26.6\n' >"$FIXTURE/backend/go.mod"

cat >"$TEMP_ROOT/fake-bin/go" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail

output=""
while (($#)); do
    if [[ "$1" == "-o" ]]; then
        output="$2"
        shift 2
    else
        shift
    fi
done

[[ -n "$output" ]]
mkdir -p "$(dirname -- "$output")"
cat >"$output" <<'BINARY'
#!/usr/bin/env bash
exit 0
BINARY
chmod +x "$output"
EOF
chmod +x "$TEMP_ROOT/fake-bin/go"
export PATH="$TEMP_ROOT/fake-bin:$PATH"

git -C "$ROOT" check-ignore --no-index -q build/dev/bin/omagen || {
    printf 'build/dev/bin/omagen is not Git-ignored\n' >&2
    exit 1
}

"$FIXTURE/scripts/build-backend.sh" >/dev/null
[[ -x "$FIXTURE/build/dev/bin/omagen" && -x "$FIXTURE/build/dev/bin/omagen-studio" ]] || {
    printf 'default development build did not write both binaries under build/dev/bin\n' >&2
    exit 1
}
[[ ! -e "$FIXTURE/bin" ]] || {
    printf 'default development build unexpectedly created package binaries under bin/\n' >&2
    exit 1
}

"$FIXTURE/scripts/build-backend.sh" --release >/dev/null
[[ -x "$FIXTURE/bin/omagen" && -x "$FIXTURE/bin/omagen-studio" ]] || {
    printf 'release build did not write both finalized binaries under bin/\n' >&2
    exit 1
}

if "$FIXTURE/scripts/build-backend.sh" --output "$FIXTURE/bin/manual" >/dev/null 2>&1; then
    printf 'custom development output was allowed to overwrite bin/\n' >&2
    exit 1
fi

printf 'backend build mode tests passed\n'
