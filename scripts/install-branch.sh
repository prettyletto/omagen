#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

# This script installs a tester-selected, exact commit from the Omagen
# repository. It deliberately refuses to execute a mutable branch head, so the
# caller can inspect the commit before running the installer. Fork testing is
# intentionally outside this marketplace-scanned bootstrap.
# Retain the branch input for compatibility with existing tester commands. It
# is informational only; it must never select the source that gets executed.
BRANCH="${OMAGEN_TEST_BRANCH:-nightly}"
COMMIT="${OMAGEN_TEST_COMMIT:-}"

die() {
    printf '%s\n' "$*" >&2
    exit 1
}

verify_github_attestation() {
    local executable="$1"
    local log_file="$2"

    if GH_PROMPT_DISABLED=1 gh attestation verify "$executable" \
        --hostname github.com \
        --repo prettyletto/omagen \
        --signer-workflow prettyletto/omagen/.github/workflows/verify-bundled-backend.yml \
        --source-digest "$actual_commit" \
        --predicate-type https://slsa.dev/provenance/v1 \
        --deny-self-hosted-runners >"$log_file" 2>&1; then
        return 0
    fi

    printf 'GitHub attestation did not verify %s:\n' "${executable#"$checkout"/}" >&2
    cat "$log_file" >&2
    return 1
}

show_fingerprints() {
    printf 'SHA-256 fingerprint (file identifier only; not proof):\n'
    sha256sum "$checkout/bin/omagen" "$checkout/bin/omagen-studio"
}

confirm_installation() {
    local answer=''
    if [[ ! -t 0 || ! -t 1 || ! -r /dev/tty || ! -w /dev/tty ]]; then
        die 'An interactive terminal is required for confirmation; the fetched installer was not run.'
    fi

    printf 'Review the selected source; provenance is not a guarantee that its code is safe. Type yes to execute its installer: ' >/dev/tty
    if ! IFS= read -r answer </dev/tty; then
        die 'Could not read installation confirmation; the fetched installer was not run.'
    fi
    [[ "$answer" == yes ]] || die 'Installation confirmation declined; the fetched installer was not run.'
}

usage() {
    cat <<EOF
Usage: OMAGEN_TEST_COMMIT=<full-sha> $0

The exact commit is required before any checked-out code is executed:
  OMAGEN_TEST_COMMIT=<40-character-sha>
  OMAGEN_TEST_BRANCH=<branch> $0
EOF
}

for arg in "$@"; do
    case "$arg" in
        -h|--help) usage; exit 0 ;;
        *) usage >&2; exit 2 ;;
    esac
done

command -v git >/dev/null 2>&1 || {
    echo "git is required to install an exact commit checkout." >&2
    exit 1
}

if [[ ! "$COMMIT" =~ ^[0-9a-f]{40}$ ]]; then
    echo "OMAGEN_TEST_COMMIT must be a full 40-character commit SHA." >&2
    echo "Refusing to execute mutable branch '$BRANCH'." >&2
    exit 2
fi

checkout_root="$(mktemp -d "${TMPDIR:-/tmp}/omagen-branch.XXXXXX")"
cleanup() {
    rm -rf -- "$checkout_root"
}
trap cleanup EXIT

checkout="$checkout_root/source"
echo "Fetching Omagen commit $COMMIT (branch hint '$BRANCH' is informational only)..."
git init --quiet "$checkout"
git -C "$checkout" remote add origin https://github.com/prettyletto/omagen.git
git -C "$checkout" fetch --depth 1 https://github.com/prettyletto/omagen.git "$COMMIT"
git -C "$checkout" checkout --detach "$COMMIT"
actual_commit="$(git -C "$checkout" rev-parse HEAD)"
[[ "$actual_commit" == "$COMMIT" ]] || {
    echo "Fetched commit does not match requested commit." >&2
    exit 1
}
echo "Testing exact commit $actual_commit."

for executable in "$checkout/bin/omagen" "$checkout/bin/omagen-studio"; do
    [[ -f "$executable" && ! -L "$executable" && -x "$executable" ]] || \
        die "Candidate executable is missing, symlinked, or not executable: ${executable#"$checkout"/}"
done
[[ -f "$checkout/dev-install.sh" && ! -L "$checkout/dev-install.sh" && -x "$checkout/dev-install.sh" ]] || \
    die 'Candidate dev-install.sh is missing, symlinked, or not executable.'

show_fingerprints

verification_method=''
attestations_verified=false
attestation_log="$checkout_root/attestation-verification.log"
if command -v gh >/dev/null 2>&1; then
    attestations_verified=true
    for executable in "$checkout/bin/omagen" "$checkout/bin/omagen-studio"; do
        if ! verify_github_attestation "$executable" "$attestation_log"; then
            attestations_verified=false
        fi
    done
    if [[ "$attestations_verified" == true ]]; then
        verification_method='GitHub artifact attestation'
    fi
else
    printf 'GitHub CLI is unavailable; trying a local reproducible build.\n' >&2
fi

if [[ -z "$verification_method" ]]; then
    printf 'No complete GitHub attestation verified both executables; trying a local reproducible build.\n' >&2
    printf 'This fallback checks byte-for-byte correspondence to source and is not CI provenance.\n' >&2
    rebuild_log="$checkout_root/rebuild-verification.log"
    if "$SCRIPT_DIR/verify-bundled-backend.sh" \
        --source-root "$checkout" \
        --require-local-toolchain >"$rebuild_log" 2>&1; then
        cat "$rebuild_log"
        verification_method='local reproducible build'
    else
        cat "$rebuild_log" >&2
        show_fingerprints >&2
        die 'No verification method verified both candidate executables; nothing from the fetched checkout was run.'
    fi
fi

printf 'Verified candidate source commit: %s\n' "$actual_commit"
printf 'Verification method: %s\n' "$verification_method"
show_fingerprints
confirm_installation

echo "Installing Omagen commit '$actual_commit'..."
"$checkout/dev-install.sh" --skip-build

echo "Omagen commit '$actual_commit' is installed."
