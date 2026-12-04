#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/omagen-branch-test.XXXXXX")"
REAL_GIT="$(command -v git)"
trap 'rm -rf -- "$TMP_ROOT"' EXIT

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    exit 1
}

SOURCE_DIR="$TMP_ROOT/candidate"
mkdir -p "$SOURCE_DIR/bin" "$SOURCE_DIR/backend" "$SOURCE_DIR/scripts"
cat >"$SOURCE_DIR/backend/go.mod" <<'EOF'
module example.invalid/omagen-test

go 1.26.6
EOF

cat >"$SOURCE_DIR/bin/omagen" <<'EOF'
#!/usr/bin/env bash
printf 'omagen\n' >>"$INSTALL_BRANCH_TEST_EVENTS"
EOF
cat >"$SOURCE_DIR/bin/omagen-studio" <<'EOF'
#!/usr/bin/env bash
printf 'omagen-studio\n' >>"$INSTALL_BRANCH_TEST_EVENTS"
EOF
printf 'different omagen output\n' >"$SOURCE_DIR/bin/mismatch-omagen"
printf 'different studio output\n' >"$SOURCE_DIR/bin/mismatch-studio"
cat >"$SOURCE_DIR/dev-install.sh" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail
candidate_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
printf 'installer\n' >>"$INSTALL_BRANCH_TEST_EVENTS"
"$candidate_dir/bin/omagen"
"$candidate_dir/bin/omagen-studio"
EOF
for helper in build-backend.sh verify-bundled-backend.sh; do
    cat >"$SOURCE_DIR/scripts/$helper" <<'EOF'
#!/usr/bin/env bash
printf 'fetched-helper\n' >>"$INSTALL_BRANCH_TEST_HELPERS"
exit 91
EOF
done
chmod +x "$SOURCE_DIR/bin/omagen" "$SOURCE_DIR/bin/omagen-studio" "$SOURCE_DIR/dev-install.sh" "$SOURCE_DIR/scripts/"*.sh

"$REAL_GIT" -C "$SOURCE_DIR" init --quiet
"$REAL_GIT" -C "$SOURCE_DIR" config user.name 'Installer Test'
"$REAL_GIT" -C "$SOURCE_DIR" config user.email 'installer-test@example.invalid'
"$REAL_GIT" -C "$SOURCE_DIR" add .
"$REAL_GIT" -C "$SOURCE_DIR" commit --quiet -m 'test candidate'
COMMIT="$("$REAL_GIT" -C "$SOURCE_DIR" rev-parse HEAD)"

setup_case() {
    CASE_DIR="$TMP_ROOT/$1"
    FAKE_BIN="$CASE_DIR/fake-bin"
    mkdir -p "$FAKE_BIN" "$CASE_DIR/tmp"
    export PATH="$FAKE_BIN:/usr/bin:/bin"
    export TMPDIR="$CASE_DIR/tmp"
    export INSTALL_BRANCH_TEST_REAL_GIT="$REAL_GIT"
    export INSTALL_BRANCH_TEST_REMOTE="$SOURCE_DIR"
    export INSTALL_BRANCH_TEST_SOURCE_DIR="$SOURCE_DIR"
    export INSTALL_BRANCH_TEST_EVENTS="$CASE_DIR/events.log"
    export INSTALL_BRANCH_TEST_HELPERS="$CASE_DIR/fetched-helpers.log"
    export INSTALL_BRANCH_TEST_GIT_LOG="$CASE_DIR/git.log"
    export INSTALL_BRANCH_TEST_GH_LOG="$CASE_DIR/gh.log"
    export INSTALL_BRANCH_TEST_GO_LOG="$CASE_DIR/go.log"
    export INSTALL_BRANCH_TEST_GH_MODE="$2"
    export INSTALL_BRANCH_TEST_GO_MODE="$3"
    export INSTALL_BRANCH_TEST_GO_VERSION="1.26.6"
    export OMAGEN_TEST_BRANCH=nightly
    export OMAGEN_TEST_COMMIT="$COMMIT"
    export GH_PROMPT_DISABLED=1

    cat >"$FAKE_BIN/git" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail
if [[ "${1:-}" == init ]]; then
    printf 'INIT:%s\n' "${@: -1}" >>"$INSTALL_BRANCH_TEST_GIT_LOG"
fi
if [[ "${1:-}" == -C && "${3:-}" == fetch && "${6:-}" == https://github.com/prettyletto/omagen.git ]]; then
    exec "$INSTALL_BRANCH_TEST_REAL_GIT" -C "$2" fetch --depth 1 "$INSTALL_BRANCH_TEST_REMOTE" "${7:?missing requested commit}"
fi
exec "$INSTALL_BRANCH_TEST_REAL_GIT" "$@"
EOF
    chmod +x "$FAKE_BIN/git"

    cat >"$FAKE_BIN/gh" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail
printf '%s\n' "$*" >>"$INSTALL_BRANCH_TEST_GH_LOG"
if [[ -e "$INSTALL_BRANCH_TEST_EVENTS" ]]; then
    printf 'fetched code ran before provenance verification\n' >&2
    exit 98
fi
if [[ "$*" != *"--repo prettyletto/omagen"* || \
      "$*" != *"--hostname github.com"* || \
      "$*" != *"--signer-workflow prettyletto/omagen/.github/workflows/verify-bundled-backend.yml"* || \
      "$*" != *"--source-digest $OMAGEN_TEST_COMMIT"* || \
      "$*" != *"--deny-self-hosted-runners"* || \
      "$*" != *"--predicate-type https://slsa.dev/provenance/v1"* ]]; then
    printf 'required attestation constraints were not provided\n' >&2
    exit 97
fi
case "$INSTALL_BRANCH_TEST_GH_MODE:$*" in
    valid:*) exit 0 ;;
    partial:*bin/omagen-studio*) printf 'test attestation unavailable\n' >&2; exit 1 ;;
    fail:*) printf 'test attestation unavailable\n' >&2; exit 1 ;;
    *) exit 96 ;;
esac
EOF
    chmod +x "$FAKE_BIN/gh"

    cat >"$FAKE_BIN/go" <<'EOF'
#!/usr/bin/env bash
set -Eeuo pipefail
printf 'GOTOOLCHAIN=%s %s\n' "${GOTOOLCHAIN:-}" "$*" >>"$INSTALL_BRANCH_TEST_GO_LOG"
case "${1:-}" in
    version)
        [[ "$INSTALL_BRANCH_TEST_GO_MODE" == missing ]] && exit 127
        printf 'go version go%s linux/amd64\n' "$INSTALL_BRANCH_TEST_GO_VERSION"
        ;;
    build)
        output=''
        next_is_output=false
        for arg in "$@"; do
            if [[ "$next_is_output" == true ]]; then
                output="$arg"
                next_is_output=false
            elif [[ "$arg" == -o ]]; then
                next_is_output=true
            fi
        done
        [[ -n "$output" ]] || { printf 'fake go build did not receive -o\n' >&2; exit 2; }
        if [[ "$output" == */omagen-studio ]]; then
            input="$INSTALL_BRANCH_TEST_SOURCE_DIR/bin/omagen-studio"
            [[ "$INSTALL_BRANCH_TEST_GO_MODE" != mismatch-studio ]] || input="$INSTALL_BRANCH_TEST_SOURCE_DIR/bin/mismatch-studio"
        else
            input="$INSTALL_BRANCH_TEST_SOURCE_DIR/bin/omagen"
            [[ "$INSTALL_BRANCH_TEST_GO_MODE" != mismatch-omagen ]] || input="$INSTALL_BRANCH_TEST_SOURCE_DIR/bin/mismatch-omagen"
        fi
        cp "$input" "$output"
        ;;
    *) printf 'unexpected go invocation: %s\n' "$*" >&2; exit 2 ;;
esac
EOF
    chmod +x "$FAKE_BIN/go"
}

run_bootstrap() {
    local tty_mode="$1"
    local answer="$2"
    local output rc
    if [[ "$tty_mode" == tty ]]; then
        if output="$(python3 - "$ROOT_DIR/scripts/install-branch.sh" "$answer" <<'PY'
import fcntl
import os
import pty
import select
import subprocess
import sys
import termios
import time

script_path, answer = sys.argv[1:]
master_fd, slave_fd = pty.openpty()

def acquire_terminal():
    os.setsid()
    fcntl.ioctl(slave_fd, termios.TIOCSCTTY, 0)

process = subprocess.Popen(
    [script_path],
    stdin=slave_fd,
    stdout=slave_fd,
    stderr=slave_fd,
    env=os.environ.copy(),
    preexec_fn=acquire_terminal,
    close_fds=True,
)
os.close(slave_fd)
if answer:
    os.write(master_fd, (answer + "\n").encode())

output = bytearray()
deadline = time.monotonic() + 30
while time.monotonic() < deadline:
    ready, _, _ = select.select([master_fd], [], [], 0.1)
    if ready:
        try:
            chunk = os.read(master_fd, 65536)
        except OSError:
            break
        if not chunk:
            break
        output.extend(chunk)
    if process.poll() is not None and not ready:
        break
if process.poll() is None:
    process.kill()
    process.wait()
    output.extend(b"\nPTY test timed out\n")
    result = 124
else:
    result = process.returncode
try:
    while True:
        chunk = os.read(master_fd, 65536)
        if not chunk:
            break
        output.extend(chunk)
except OSError:
    pass
os.close(master_fd)
sys.stdout.buffer.write(output)
raise SystemExit(result)
PY
)"; then
            rc=0
        else
            rc=$?
        fi
    else
        if output="$("$ROOT_DIR/scripts/install-branch.sh" </dev/null 2>&1)"; then
            rc=0
        else
            rc=$?
        fi
    fi
    RUN_OUTPUT="$output"
    RUN_RC="$rc"
}

assert_no_candidate_code() {
    [[ ! -s "$INSTALL_BRANCH_TEST_EVENTS" ]] || fail "candidate installer or executable ran before verification/confirmation"
    [[ ! -e "$INSTALL_BRANCH_TEST_HELPERS" ]] || fail "a helper script from the fetched checkout ran before verification"
}

assert_temp_checkout_removed() {
    [[ -s "$INSTALL_BRANCH_TEST_GIT_LOG" ]] || fail "git init was not recorded"
    local checkout_path
    checkout_path="$(sed -n 's/^INIT://p' "$INSTALL_BRANCH_TEST_GIT_LOG" | head -n 1)"
    [[ -n "$checkout_path" ]] || fail "temporary checkout path was not recorded"
    [[ ! -e "$checkout_path" ]] || fail "temporary checkout was not cleaned: $checkout_path"
}

assert_installed_after_success() {
    [[ -f "$INSTALL_BRANCH_TEST_EVENTS" ]] || fail "verified installer did not run"
    [[ "$(<"$INSTALL_BRANCH_TEST_EVENTS")" == $'installer\nomagen\nomagen-studio' ]] || fail "installer/executable event order was unexpected"
    [[ ! -e "$INSTALL_BRANCH_TEST_HELPERS" ]] || fail "candidate helper was executed during fallback"
    assert_temp_checkout_removed
}

assert_gh_constraints() {
    [[ -f "$INSTALL_BRANCH_TEST_GH_LOG" ]] || fail "GitHub attestation verification was not attempted"
    [[ "$(wc -l <"$INSTALL_BRANCH_TEST_GH_LOG")" -eq 2 ]] || fail "attestation verification did not check exactly two executables"
    grep -Fq -- "--source-digest $COMMIT" "$INSTALL_BRANCH_TEST_GH_LOG" || fail "attestation verification omitted the exact source commit"
    grep -Fq -- "--repo prettyletto/omagen" "$INSTALL_BRANCH_TEST_GH_LOG" || fail "attestation verification omitted the expected repository"
    grep -Fq -- "--signer-workflow prettyletto/omagen/.github/workflows/verify-bundled-backend.yml" "$INSTALL_BRANCH_TEST_GH_LOG" || fail "attestation verification omitted the expected workflow"
    grep -Fq -- "bin/omagen " "$INSTALL_BRANCH_TEST_GH_LOG" || fail "attestation verification omitted bin/omagen"
    grep -Fq -- "bin/omagen-studio " "$INSTALL_BRANCH_TEST_GH_LOG" || fail "attestation verification omitted bin/omagen-studio"
}

run_case() {
    local name="$1" gh_mode="$2" go_mode="$3" tty_mode="$4" answer="$5" expected="$6"
    setup_case "$name" "$gh_mode" "$go_mode"
    run_bootstrap "$tty_mode" "$answer"
    if [[ "$expected" == success ]]; then
        [[ "$RUN_RC" -eq 0 ]] || fail "$name failed unexpectedly (exit $RUN_RC): $RUN_OUTPUT"
        assert_installed_after_success
    else
        [[ "$RUN_RC" -ne 0 ]] || fail "$name unexpectedly succeeded"
        assert_no_candidate_code
        [[ ! -e "$INSTALL_BRANCH_TEST_EVENTS" ]] || fail "$name modified the simulated host before verification"
        [[ ! -e "$INSTALL_BRANCH_TEST_HELPERS" ]] || fail "$name ran a helper from the fetched checkout"
        assert_temp_checkout_removed
    fi
}

run_case attested valid match tty yes success
assert_gh_constraints
[[ ! -e "$INSTALL_BRANCH_TEST_GO_LOG" ]] || fail "attested path unexpectedly used the Go fallback"
[[ "$RUN_OUTPUT" == *"SHA-256 fingerprint"* && "$RUN_OUTPUT" == *"not proof"* ]] || fail "attested output did not distinguish fingerprints from proof"
[[ "$RUN_OUTPUT" == *"GitHub artifact attestation"* ]] || fail "attested output omitted its verification method"

run_case rebuilt fail match tty yes success
assert_gh_constraints
[[ -s "$INSTALL_BRANCH_TEST_GO_LOG" ]] || fail "local rebuild fallback was not used"
[[ "$RUN_OUTPUT" == *"local reproducible build"* ]] || fail "fallback output omitted its verification method"
grep -Fq -- 'GOTOOLCHAIN=local' "$INSTALL_BRANCH_TEST_GO_LOG" || fail "fallback did not disable toolchain downloads"

run_case partial-attestation partial match tty yes success
assert_gh_constraints
[[ -s "$INSTALL_BRANCH_TEST_GO_LOG" ]] || fail "incomplete attestation did not trigger a complete local rebuild"

run_case mismatch-omagen fail mismatch-omagen none '' failure
run_case mismatch-studio fail mismatch-studio none '' failure
run_case missing-toolchain fail missing none '' failure
[[ "$RUN_OUTPUT" == *"SHA-256 fingerprint"* ]] || fail "hash-only failure did not display fingerprints for review"
[[ "$RUN_OUTPUT" != *"is proof"* ]] || fail "hash-only failure treated a fingerprint as proof"

run_case declined valid match tty no failure
[[ "$RUN_OUTPUT" == *"confirmation"* ]] || fail "decline path did not reach the confirmation prompt"

run_case noninteractive valid match none '' failure
[[ "$RUN_OUTPUT" == *"interactive"* ]] || fail "noninteractive path did not explain the confirmation requirement"

setup_case invalid-commit valid match none
export OMAGEN_TEST_COMMIT=1234
run_bootstrap none ''
[[ "$RUN_RC" -eq 2 ]] || fail "invalid commit did not fail with usage status 2"
[[ ! -s "$INSTALL_BRANCH_TEST_GIT_LOG" ]] || fail "invalid commit fetched a checkout"
[[ ! -e "$INSTALL_BRANCH_TEST_EVENTS" ]] || fail "invalid commit executed candidate code"

python3 - <<'PY'
from pathlib import Path

workflow = Path('.github/workflows/verify-bundled-backend.yml').read_text(encoding='utf-8')
marker = 'name: Attest the verified package executable'
if marker not in workflow:
    raise SystemExit('attestation step is missing from the bundled-backend workflow')
step = workflow.split(marker, 1)[1].split('\n      - name:', 1)[0]
for subject in ('bin/omagen', 'bin/omagen-studio'):
    if subject not in step:
        raise SystemExit(f'attestation subjects omit {subject}')
PY

printf 'branch installer provenance and ordering tests passed\n'
