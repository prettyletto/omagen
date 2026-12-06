#!/usr/bin/env zsh
set -euo pipefail
umask 077

ROOT=${0:A:h:h}
PYTHON=${PYTHON:-python3}
usage() {
  print 'Usage: scripts/private-desktop-release-run.zsh --candidate <full-git-sha> [--source-repo <path>] [--artifacts <empty-directory>]'
  print '       [--source-repo <local-checkout>]'
}

candidate=''
artifacts=''
source_repo="$ROOT"
while (( $# )); do
  case "$1" in
    --candidate) (( $# >= 2 )) || { usage >&2; exit 2; }; candidate=$2; shift 2 ;;
    --artifacts) (( $# >= 2 )) || { usage >&2; exit 2; }; artifacts=$2; shift 2 ;;
    --source-repo) (( $# >= 2 )) || { usage >&2; exit 2; }; source_repo=$2; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) print -u2 "Unknown argument: $1"; usage >&2; exit 2 ;;
  esac
done
[[ "$candidate" =~ '^[0-9a-fA-F]{40}$' ]] || {
  print -u2 'Candidate must be a full 40-character Git SHA.'; exit 2
}
source_repo=${source_repo:A}
git -C "$source_repo" cat-file -e "$candidate^{commit}" 2>/dev/null || {
  print -u2 'Candidate commit is not present in this checkout.'; exit 2
}

if [[ -z "$artifacts" ]]; then
  artifacts="${TMPDIR:-/tmp}/omagen-private-desktop/$(date -u +%Y%m%dT%H%M%SZ)-$candidate"
fi
mkdir -p "$artifacts"
artifacts=${artifacts:A}
if [[ -n "$(/usr/bin/find "$artifacts" -mindepth 1 -maxdepth 1 -print -quit)" ]]; then
  print -u2 "Artifact directory must be empty: $artifacts"
  exit 2
fi
session_id=''
cleanup_status='NOT_RUN'
report_status=0

write_report() {
  "$PYTHON" "$ROOT/scripts/private-desktop/run.py" report \
    --root "$ROOT" --candidate "$candidate" --artifacts "$artifacts" \
    --session-json "$artifacts/session.json" --cleanup "$cleanup_status" \
    --output "$artifacts/report.json"
}

cleanup() {
  local original=$?
  # A handled signal can arrive after `start` has written session.json but
  # before the following assignment completes. Recover only that run's ID.
  if [[ -z "$session_id" && -f "$artifacts/session.json" ]]; then
    session_id=$($PYTHON -c 'import json,sys; print(json.load(open(sys.argv[1])).get("id", ""))' "$artifacts/session.json" 2>/dev/null || true)
  fi
  if [[ -n "$session_id" ]]; then
    local session_dir=$("$PYTHON" -c 'import json,sys; print(json.load(open(sys.argv[1]))["session"])' "$artifacts/session.json" 2>/dev/null || true)
    if agent-desktop stop "$session_id" >"$artifacts/stop.log" 2>&1; then
      cleanup_status='PASS'
    else
      cleanup_status='FAIL'
    fi
    if [[ -n "$session_dir" ]]; then
      for log in "$session_dir"/app-*.log(N); do
        [[ -f "$log" ]] && cp -- "$log" "$artifacts/$(basename "$log")"
      done
    fi
  fi
  write_report || true
  return $original
}
on_signal() {
  local signal=$1
  case "$signal" in
    HUP) exit 129 ;;
    INT) exit 130 ;;
    TERM) exit 143 ;;
  esac
}
trap cleanup EXIT
trap 'on_signal HUP' HUP
trap 'on_signal INT' INT
trap 'on_signal TERM' TERM

agent-desktop doctor >"$artifacts/doctor.txt" 2>&1 || {
  print -u2 "Private desktop prerequisites failed; see $artifacts/doctor.txt"
  exit 1
}
agent-desktop start >"$artifacts/session.json"
session_id=$("$PYTHON" -c 'import json,sys; print(json.load(open(sys.argv[1]))["id"])' "$artifacts/session.json")
"$PYTHON" "$ROOT/scripts/private-desktop/run.py" snapshot --root "$ROOT" --artifacts "$artifacts"

# Candidate files are exported from the requested immutable commit. Package
# staging uses each manifest's own declared product identity and preserves the
# two install roots independently.
"$PYTHON" "$ROOT/scripts/private-desktop/run.py" stage \
  --root "$ROOT" --source-repo "$source_repo" --candidate "$candidate" --artifacts "$artifacts"

# Start the stock Omarchy shell in a new private D-Bus session with a scrubbed
# environment. Do not inherit host HOME, XDG paths, DBus address, or services.
private_home=$("$PYTHON" -c 'import json,sys; print(json.load(open(sys.argv[1]))["home"])' "$artifacts/session.json")
private_runtime=$("$PYTHON" -c 'import json,sys; print(json.load(open(sys.argv[1]))["runtime"])' "$artifacts/session.json")
private_wayland=$("$PYTHON" -c 'import json,sys; print(json.load(open(sys.argv[1]))["wayland_display"])' "$artifacts/session.json")
private_instance=$("$PYTHON" -c 'import json,sys; print(json.load(open(sys.argv[1]))["instance"])' "$artifacts/session.json")
quickshell_bin=/usr/bin/quickshell
if [[ -x "$quickshell_bin" && -f /usr/share/omarchy/shell/shell.qml ]]; then
  agent-desktop launch "$session_id" -- /usr/bin/env -i \
    "HOME=$private_home" "PATH=/usr/local/bin:/usr/bin:/bin" \
    "XDG_CONFIG_HOME=$private_home/.config" "XDG_DATA_HOME=$private_home/.local/share" \
    "XDG_CACHE_HOME=$private_home/.cache" "XDG_STATE_HOME=$private_home/.local/state" \
    "XDG_RUNTIME_DIR=$private_runtime" "XDG_SESSION_TYPE=wayland" \
    "WAYLAND_DISPLAY=$private_wayland" "HYPRLAND_INSTANCE_SIGNATURE=$private_instance" \
    "OMARCHY_PATH=/usr/share/omarchy" "QT_QPA_PLATFORM=wayland" \
    /usr/bin/dbus-run-session -- "$quickshell_bin" -p /usr/share/omarchy/shell/shell.qml \
    >"$artifacts/private-shell-launch.log" 2>&1 || true
  for attempt in 1 2 3; do
    sleep 3
    agent-desktop status "$session_id" >"$artifacts/session-status.json" 2>&1 || true
    agent-desktop inspect "$session_id" monitors >"$artifacts/monitors.json" 2>&1 || true
    agent-desktop inspect "$session_id" layers >"$artifacts/layers.json" 2>&1 || true
    "$PYTHON" "$ROOT/scripts/private-desktop/run.py" identity \
      --root "$ROOT" --artifacts "$artifacts" --session-status "$artifacts/session-status.json" \
      >"$artifacts/identity-command.log" 2>&1 || true
    if rg -q '"status": "PASS"' "$artifacts/identity.json"; then
      break
    fi
  done
  wtype_bin=$(whence -p wtype 2>/dev/null || true)
  if [[ -n "$wtype_bin" && -x /usr/bin/foot && -x /usr/bin/python3 ]]; then
    marker="OMAGEN_PRIVATE_INPUT_${$}_READY"
    agent-desktop launch "$session_id" -- /usr/bin/env -i \
      "HOME=$private_home" "PATH=/usr/local/bin:/usr/bin:/bin" \
      "XDG_CONFIG_HOME=$private_home/.config" "XDG_DATA_HOME=$private_home/.local/share" \
      "XDG_CACHE_HOME=$private_home/.cache" "XDG_STATE_HOME=$private_home/.local/state" \
      "XDG_RUNTIME_DIR=$private_runtime" "XDG_SESSION_TYPE=wayland" "WAYLAND_DISPLAY=$private_wayland" \
      /usr/bin/foot --app-id org.omagen.PrivateInputProbe --title 'Omagen private input readiness' \
      /usr/bin/python3 "$ROOT/scripts/private-desktop/control_input_probe.py" \
      --evidence "$artifacts/keyboard-control.json" --marker "$marker" \
      >"$artifacts/keyboard-control-launch.log" 2>&1 || true
    focused=false
    for attempt in 1 2 3 4 5 6 7 8; do
      agent-desktop inspect "$session_id" clients >"$artifacts/keyboard-control-clients.json" 2>&1 || true
      if "$PYTHON" -c 'import json,sys; rows=json.load(open(sys.argv[1])); sys.exit(0 if any(r.get("focusHistoryID")==0 and r.get("class")=="org.omagen.PrivateInputProbe" for r in rows) else 1)' "$artifacts/keyboard-control-clients.json"; then
        focused=true
        break
      fi
      sleep 1
    done
    print -r -- "{\"focused_control_client\":$focused,\"expected_class\":\"org.omagen.PrivateInputProbe\",\"client_snapshot\":\"$artifacts/keyboard-control-clients.json\"}" >"$artifacts/keyboard-control-focus.json"
    if [[ "$focused" == true ]]; then
      env XDG_RUNTIME_DIR="$private_runtime" WAYLAND_DISPLAY="$private_wayland" "$wtype_bin" -s 100 -- "$marker" >"$artifacts/keyboard-control-wtype.log" 2>&1 || true
      env XDG_RUNTIME_DIR="$private_runtime" WAYLAND_DISPLAY="$private_wayland" "$wtype_bin" -k Return >>"$artifacts/keyboard-control-wtype.log" 2>&1 || true
      for attempt in 1 2 3 4; do
        [[ -s "$artifacts/keyboard-control.json" ]] && break
        sleep 1
      done
    fi
  fi
  if [[ -f "$artifacts/keyboard-control.json" && -f "$artifacts/identity.json" ]]; then
    # Prove and close the control browser before exercising pointer input on
    # Omagen; otherwise the fixture can remain focused and hide UI failures.
    "$PYTHON" "$ROOT/scripts/private-desktop/run.py" pointer \
      --root "$ROOT" --artifacts "$artifacts" >"$artifacts/pointer-command.log" 2>&1 || true
    "$PYTHON" "$ROOT/scripts/private-desktop/run.py" overlay \
      --root "$ROOT" --artifacts "$artifacts" >"$artifacts/overlay-command.log" 2>&1 || true
  fi
  agent-desktop screenshot "$session_id" "$artifacts/private-desktop.png" >"$artifacts/screenshot.log" 2>&1 || true
else
  print 'Quickshell/stock Omarchy shell unavailable; plugin identity remains incomplete.' >"$artifacts/private-shell-launch.log"
fi

# Keep the control probe useful when shell startup is unavailable; otherwise
# it is run before the Omagen overlay above so focus and cleanup are ordered.
if [[ ! -f "$artifacts/pointer-control.json" ]]; then
  "$PYTHON" "$ROOT/scripts/private-desktop/run.py" pointer \
    --root "$ROOT" --artifacts "$artifacts" >"$artifacts/pointer-command.log" 2>&1 || true
fi

write_report || report_status=$?
print "Private desktop run created: $session_id"
print "Report: $artifacts/report.json"
print 'Interactive release cases are gated unless native input and portal readiness pass.'
exit "$report_status"
