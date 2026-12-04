#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
TEMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/omagen-uninstall-test.XXXXXXXX")"
ORIGINAL_PATH="$PATH"
trap 'rm -rf -- "$TEMP_ROOT"' EXIT

fail() {
    printf 'uninstall test failed: %s\n' "$*" >&2
    exit 1
}

prepare_case() {
    local name="$1"
    local recovery_mode="$2"
    local backend_kind="${3:-regular}"

    TEST_ROOT="$TEMP_ROOT/$name"
    TEST_HOME="$TEST_ROOT/home"
    TEST_BIN_DIR="$TEST_ROOT/bin"
    CONFIG_HOME="$TEST_HOME/.config"
    STATE_HOME="$TEST_HOME/.local/state"
    CACHE_HOME="$TEST_HOME/.cache"
    PLUGIN_ROOT="$CONFIG_HOME/omarchy/plugins"
    OVERLAY_DIR="$PLUGIN_ROOT/pretty.omagen"
    BAR_DIR="$PLUGIN_ROOT/pretty.omagen.bar"
    STATE_ROOT="$STATE_HOME/omagen"
    CACHE_ROOT="$CACHE_HOME/omagen"
    SETTINGS_ROOT="$CONFIG_HOME/omagen"
    DEFAULT_HOOK="$CONFIG_HOME/omarchy/hooks/theme-set.d/omagen-theme-set"
    RECORDED_HOOK="$TEST_HOME/.config/custom-hooks/omagen-theme-set"
    USER_THEME_SET="$TEST_HOME/.local/bin/omagen-theme-set"
    UNINSTALLER="$OVERLAY_DIR/uninstall.sh"
    TEST_EVENT_LOG="$TEST_ROOT/events.log"
    RECOVERY_MODE="$recovery_mode"

    export HOME="$TEST_HOME"
    export XDG_CONFIG_HOME="$CONFIG_HOME"
    export XDG_STATE_HOME="$STATE_HOME"
    export XDG_CACHE_HOME="$CACHE_HOME"
    export XDG_BIN_HOME="$TEST_HOME/.local/bin"
    export TEST_STATE_ROOT="$STATE_ROOT"
    export TEST_EVENT_LOG RECOVERY_MODE
    export PATH="$TEST_BIN_DIR:$ORIGINAL_PATH"

    mkdir -p "$TEST_BIN_DIR" "$OVERLAY_DIR/bin" "$BAR_DIR" "$STATE_ROOT" \
        "$CACHE_ROOT" "$SETTINGS_ROOT" "$PLUGIN_ROOT/unrelated.plugin" \
        "$TEST_HOME/.local/share/omarchy/themes/user-theme"
    : >"$TEST_EVENT_LOG"
    cp "$ROOT_DIR/uninstall.sh" "$UNINSTALLER"
    chmod +x "$UNINSTALLER"
    printf 'not Omagen state\n' >"$PLUGIN_ROOT/unrelated.plugin/sentinel"
    printf 'permanent user theme\n' >"$TEST_HOME/.local/share/omarchy/themes/user-theme/sentinel"
    printf '{"bar":{"layout":{"left":[{"id":"user.widget"}]}}}\n' \
        >"$CONFIG_HOME/omarchy/shell.json"
    cp "$CONFIG_HOME/omarchy/shell.json" "$TEST_ROOT/shell.json.before"

    cat >"$TEST_BIN_DIR/omarchy" <<'EOF'
#!/usr/bin/env bash
printf 'omarchy:%s\n' "$*" >>"$TEST_EVENT_LOG"
case "$*" in
    "plugin remove pretty.omagen --yes"|"plugin remove pretty.omagen.bar --yes")
        if flock -n "$TEST_STATE_ROOT/session.lock" true; then
            printf 'session-lock:free-during-plugin-removal\n' >>"$TEST_EVENT_LOG"
        else
            printf 'session-lock:held-during-plugin-removal\n' >>"$TEST_EVENT_LOG"
        fi
        ;;
esac
exit 0
EOF
    cat >"$TEST_BIN_DIR/omarchy-shell" <<'EOF'
#!/usr/bin/env bash
printf 'omarchy-shell:%s\n' "$*" >>"$TEST_EVENT_LOG"
exit 0
EOF
    chmod +x "$TEST_BIN_DIR/omarchy" "$TEST_BIN_DIR/omarchy-shell"

    if [[ "$backend_kind" == "regular" ]]; then
        write_backend "$OVERLAY_DIR/bin/omagen"
    elif [[ "$backend_kind" == "symlink" ]]; then
        write_backend "$TEST_ROOT/untrusted-backend"
        ln -s "$TEST_ROOT/untrusted-backend" "$OVERLAY_DIR/bin/omagen"
    elif [[ "$backend_kind" != "missing" ]]; then
        fail "unknown test backend kind: $backend_kind"
    fi
}

write_backend() {
    local path="$1"
    cat >"$path" <<'EOF'
#!/usr/bin/env bash
printf 'backend:%s\n' "$*" >>"$TEST_EVENT_LOG"
case "${1:-} ${2:-}" in
    "session recover")
        [[ -f "$TEST_STATE_ROOT/active-session.json" ]] || exit 41
        case "$RECOVERY_MODE" in
            fail) exit 42 ;;
            keep-marker) exit 0 ;;
            *) rm -f -- "$TEST_STATE_ROOT/active-session.json" ;;
        esac
        ;;
    "cleanup ")
        : >"$TEST_STATE_ROOT/session.lock"
        case "$RECOVERY_MODE" in
            orphan-result)
                printf '{"ok":true,"recovery_required":true,"orphan_candidates":[{"session_id":"reported-orphan"}]}\n'
                ;;
            active-result)
                printf '{"ok":true,"active_session":"new-session"}\n'
                ;;
            invalid-result)
                printf 'not-json\n'
                ;;
            created-during-cleanup)
                mkdir -p "$TEST_STATE_ROOT/sessions/raced-session"
                printf '{"session_id":"raced-session","original_theme":"original","original_background":{"kind":"external","path":"/tmp/original.png"},"created_at":"2026-12-04T12:00:00Z"}\n' >"$TEST_STATE_ROOT/sessions/raced-session/session.json"
                printf '{"ok":true}\n'
                ;;
            *)
                printf '{"ok":true,"preview_aliases_removed":0,"temp_dirs_removed":0,"demo_dirs_removed":0,"session_dirs_removed":0}\n'
                ;;
        esac
        ;;
esac
exit 0
EOF
    chmod +x "$path"
}

write_active_marker() {
    printf '{"session_id":"test-session"}\n' >"$STATE_ROOT/active-session.json"
}

write_owned_runtime_resources() {
    mkdir -p "$(dirname -- "$DEFAULT_HOOK")" "$(dirname -- "$RECORDED_HOOK")" \
        "$XDG_BIN_HOME" "$SETTINGS_ROOT" "$STATE_ROOT" "$CACHE_ROOT"
    printf '#!/bin/sh\n# Omagen Advanced Runtime hook\n' >"$DEFAULT_HOOK"
    printf '#!/bin/sh\n# Omagen Advanced Runtime hook\n' >"$RECORDED_HOOK"
    printf '#!/usr/bin/env bash\n# Omagen user-facing theme activation adapter\n' >"$USER_THEME_SET"
    printf '{"hook_path":"%s"}\n' "$RECORDED_HOOK" >"$STATE_ROOT/advanced-runtime.json"
    printf '{"theme":"owned"}\n' >"$SETTINGS_ROOT/settings.json"
    printf 'keep as sibling\n' >"$SETTINGS_ROOT/user-note.json"
    printf 'state sentinel\n' >"$STATE_ROOT/sentinel"
    printf 'cache sentinel\n' >"$CACHE_ROOT/sentinel"
}

assert_recovery_failure_kept_state() {
    [[ -d "$OVERLAY_DIR" && -d "$BAR_DIR" ]] || fail 'a recovery failure removed a plugin directory'
    [[ -f "$STATE_ROOT/active-session.json" && -f "$STATE_ROOT/sentinel" ]] || fail 'a recovery failure removed recovery state'
    [[ -f "$CACHE_ROOT/sentinel" && -f "$SETTINGS_ROOT/settings.json" ]] || fail 'a recovery failure removed settings or cache'
    [[ -f "$DEFAULT_HOOK" && -f "$USER_THEME_SET" ]] || fail 'a recovery failure removed runtime integrations'
    if grep -q '^omarchy:plugin remove ' "$TEST_EVENT_LOG"; then
        fail 'native plugin removal ran before recovery was verified'
    fi
}

expect_uninstall_failure() {
    if "$UNINSTALLER" >/dev/null 2>&1; then
        fail 'uninstaller unexpectedly succeeded'
    fi
    assert_recovery_failure_kept_state
}

test_recovery_before_package_removal() {
    prepare_case successful-recovery success
    write_active_marker
    write_owned_runtime_resources

    if ! "$UNINSTALLER" >"$TEST_ROOT/uninstall.stdout" 2>"$TEST_ROOT/uninstall.stderr"; then
        cat "$TEST_ROOT/uninstall.stdout" "$TEST_ROOT/uninstall.stderr" >&2
        cat "$TEST_EVENT_LOG" >&2
        fail 'installed uninstaller failed after successful recovery'
    fi

    [[ ! -e "$OVERLAY_DIR" && ! -e "$BAR_DIR" ]] || fail 'successful uninstall left a plugin directory'
    [[ ! -e "$STATE_ROOT" && ! -e "$CACHE_ROOT" ]] || fail 'successful uninstall left Omagen state or cache'
    [[ ! -e "$SETTINGS_ROOT/settings.json" ]] || fail 'successful uninstall left Omagen settings'
    [[ -f "$SETTINGS_ROOT/user-note.json" ]] || fail 'successful uninstall removed sibling settings'
    [[ ! -e "$DEFAULT_HOOK" && ! -e "$RECORDED_HOOK" && ! -e "$USER_THEME_SET" ]] || fail 'successful uninstall left an Omagen-owned runtime integration'
    [[ -f "$PLUGIN_ROOT/unrelated.plugin/sentinel" ]] || fail 'successful uninstall removed an unrelated plugin'
    [[ -f "$TEST_HOME/.local/share/omarchy/themes/user-theme/sentinel" ]] || fail 'successful uninstall removed a permanent user theme'
    cmp -s "$TEST_ROOT/shell.json.before" "$CONFIG_HOME/omarchy/shell.json" || fail 'Omagen directly changed native shell.json'
    [[ ! -e "$UNINSTALLER" ]] || fail 'uninstaller did not finish after removing its installed package directory'
    grep -q '^session-lock:held-during-plugin-removal$' "$TEST_EVENT_LOG" || fail 'uninstaller did not hold the session mutation lock during plugin removal'

    python3 - "$TEST_EVENT_LOG" <<'PY'
import sys
from pathlib import Path

events = Path(sys.argv[1]).read_text(encoding="utf-8").splitlines()
recover = events.index("backend:session recover")
cleanup = events.index("backend:cleanup")
overlay_remove = events.index("omarchy:plugin remove pretty.omagen --yes")
bar_remove = events.index("omarchy:plugin remove pretty.omagen.bar --yes")
if not recover < cleanup < overlay_remove < bar_remove:
    raise SystemExit(f"uninstall order is wrong: {events!r}")
PY
}

test_missing_or_untrusted_backend_refuses() {
    for kind in missing symlink; do
        prepare_case "backend-$kind" success "$kind"
        write_active_marker
        write_owned_runtime_resources
        expect_uninstall_failure
        if grep -q '^backend:session recover$' "$TEST_EVENT_LOG"; then
            fail "$kind backend was invoked"
        fi
    done
}

test_recovery_failure_refuses() {
    prepare_case failed-recovery fail
    write_active_marker
    write_owned_runtime_resources
    expect_uninstall_failure
    grep -q '^backend:session recover$' "$TEST_EVENT_LOG" || fail 'recovery backend was not invoked'
}

test_remaining_marker_refuses() {
    prepare_case remaining-marker keep-marker
    write_active_marker
    write_owned_runtime_resources
    expect_uninstall_failure
    grep -q '^backend:session recover$' "$TEST_EVENT_LOG" || fail 'recovery backend was not invoked'
}

assert_markerless_session_preserved() {
    local session_record="$1"
    [[ -d "$OVERLAY_DIR" && -d "$BAR_DIR" ]] || fail 'markerless session data caused plugin removal'
    [[ -f "$session_record" ]] || fail "uninstaller removed markerless session data: $session_record"
    [[ -f "$STATE_ROOT/sentinel" && -f "$CACHE_ROOT/sentinel" ]] || fail 'uninstaller removed state/cache sentinels with markerless data'
    if grep -q '^backend:cleanup$' "$TEST_EVENT_LOG"; then
        fail 'cleanup ran before markerless session data was checked'
    fi
    if grep -q '^omarchy:plugin remove ' "$TEST_EVENT_LOG"; then
        fail 'native plugin removal ran with markerless session data present'
    fi
}

test_markerless_session_data_refuses_uninstall() {
    for root_kind in primary legacy; do
        prepare_case "markerless-$root_kind" success
        write_owned_runtime_resources
        if [[ "$root_kind" == primary ]]; then
            sessions_root="$STATE_ROOT/sessions"
        else
            sessions_root="$CACHE_ROOT/sessions"
        fi
        session_record="$sessions_root/orphan-session/session.json"
        mkdir -p "$(dirname -- "$session_record")"
        printf '{"session_id":"orphan-session","original_theme":"original","original_background":{"kind":"external","path":"/tmp/original.png"},"created_at":"2026-12-04T12:00:00Z"}\n' >"$session_record"

        if "$UNINSTALLER" >"$TEST_ROOT/uninstall.stdout" 2>"$TEST_ROOT/uninstall.stderr"; then
            fail "uninstaller succeeded with markerless $root_kind session data"
        fi
        grep -q 'session data exists without an active marker' "$TEST_ROOT/uninstall.stderr" || fail 'uninstaller did not explain markerless-session preservation'
        assert_markerless_session_preserved "$session_record"
    done
}

test_symlinked_session_roots_preserve_user_data() {
    for root_kind in primary legacy; do
        prepare_case "symlinked-$root_kind" success
        write_owned_runtime_resources
        if [[ "$root_kind" == primary ]]; then
            sessions_root="$STATE_ROOT/sessions"
        else
            sessions_root="$CACHE_ROOT/sessions"
        fi
        unowned_root="$TEST_ROOT/user-owned-sessions"
        mkdir -p "$(dirname -- "$sessions_root")" "$unowned_root"
        printf 'unowned session data\n' >"$unowned_root/sentinel"
        ln -s "$unowned_root" "$sessions_root"

        if "$UNINSTALLER" >"$TEST_ROOT/uninstall.stdout" 2>"$TEST_ROOT/uninstall.stderr"; then
            fail "uninstaller succeeded with symlinked $root_kind session root"
        fi
        grep -q 'session data exists without an active marker' "$TEST_ROOT/uninstall.stderr" || fail 'uninstaller did not explain unsafe session-root preservation'
        [[ -L "$sessions_root" && -f "$unowned_root/sentinel" ]] || fail "uninstaller changed symlinked $root_kind user data"
        [[ -d "$OVERLAY_DIR" && -d "$BAR_DIR" ]] || fail "symlinked $root_kind session root caused plugin removal"
        if grep -q '^backend:cleanup$' "$TEST_EVENT_LOG" || grep -q '^omarchy:plugin remove ' "$TEST_EVENT_LOG"; then
            fail "uninstaller ran cleanup or plugin removal with symlinked $root_kind session root"
        fi
    done
}

test_cleanup_recovery_result_refuses_uninstall() {
    for mode in orphan-result active-result invalid-result created-during-cleanup; do
        prepare_case "cleanup-$mode" "$mode"
        write_owned_runtime_resources

        if "$UNINSTALLER" >"$TEST_ROOT/uninstall.stdout" 2>"$TEST_ROOT/uninstall.stderr"; then
            fail "uninstaller accepted unsafe cleanup result: $mode"
        fi
        [[ -d "$OVERLAY_DIR" && -d "$BAR_DIR" ]] || fail "cleanup result $mode removed a plugin"
        [[ -f "$STATE_ROOT/sentinel" && -f "$CACHE_ROOT/sentinel" && -f "$SETTINGS_ROOT/settings.json" ]] || fail "cleanup result $mode removed user state"
        grep -q '^backend:cleanup$' "$TEST_EVENT_LOG" || fail "cleanup result $mode did not reach cleanup"
        if grep -q '^omarchy:plugin remove ' "$TEST_EVENT_LOG"; then
            fail "cleanup result $mode reached plugin removal"
        fi
    done
}

test_unmarked_integrations_are_preserved() {
    prepare_case unmarked-integrations success
    mkdir -p "$(dirname -- "$DEFAULT_HOOK")" "$XDG_BIN_HOME" "$SETTINGS_ROOT"
    printf '#!/bin/sh\n# owned by another tool\n' >"$DEFAULT_HOOK"
    printf '#!/usr/bin/env bash\n# owned by another tool\n' >"$USER_THEME_SET"
    printf '{"theme":"owned"}\n' >"$SETTINGS_ROOT/settings.json"
    printf 'keep as sibling\n' >"$SETTINGS_ROOT/user-note.json"

    "$UNINSTALLER" >/dev/null 2>&1 || fail 'uninstaller failed with no active session'

    [[ -f "$DEFAULT_HOOK" && -f "$USER_THEME_SET" ]] || fail 'uninstaller removed an unmarked hook or command'
    [[ ! -e "$SETTINGS_ROOT/settings.json" && -f "$SETTINGS_ROOT/user-note.json" ]] || fail 'settings cleanup did not preserve the sibling file'
    [[ -f "$PLUGIN_ROOT/unrelated.plugin/sentinel" ]] || fail 'uninstaller removed an unrelated plugin'
    [[ -f "$TEST_HOME/.local/share/omarchy/themes/user-theme/sentinel" ]] || fail 'uninstaller removed a permanent user theme'
    cmp -s "$TEST_ROOT/shell.json.before" "$CONFIG_HOME/omarchy/shell.json" || fail 'Omagen directly changed native shell.json'
}

test_documented_removal_path() {
    python3 - "$ROOT_DIR" <<'PY'
import re
import sys
from pathlib import Path

root = Path(sys.argv[1])
documents = (
    root / "README.md",
    root / "docs/product/README.md",
    root / "docs/product/getting-started.md",
)
command = '"${XDG_CONFIG_HOME:-$HOME/.config}/omarchy/plugins/pretty.omagen/uninstall.sh"'
for path in documents:
    content = path.read_text(encoding="utf-8")
    if command not in content:
        raise SystemExit(f"{path.relative_to(root)} does not show the installed uninstaller path")
    code_blocks = re.findall(r"```[^\n]*\n(.*?)```", content, flags=re.DOTALL)
    if any(re.search(r"omarchy\s+plugin\s+remove\s+pretty\.omagen(?:\.bar)?(?:\s|$)", block) for block in code_blocks):
        raise SystemExit(f"{path.relative_to(root)} still prescribes direct plugin removal")
PY
}

test_recovery_before_package_removal
test_missing_or_untrusted_backend_refuses
test_recovery_failure_refuses
test_remaining_marker_refuses
test_markerless_session_data_refuses_uninstall
test_symlinked_session_roots_preserve_user_data
test_cleanup_recovery_result_refuses_uninstall
test_unmarked_integrations_are_preserved
test_documented_removal_path

printf 'uninstall recovery and ownership tests passed\n'
