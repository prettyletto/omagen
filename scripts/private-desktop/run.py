#!/usr/bin/env python3
"""Staging and evidence collection for the zsh private desktop entry point."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import time
from datetime import datetime, timezone

from report import REQUIRED_CASES, control_input_evidence, overlay_layer_evidence, overall_status, plugin_identity, result


def run(*args: str, cwd: Path | None = None) -> str:
    return subprocess.check_output(args, cwd=cwd, text=True, stderr=subprocess.STDOUT).strip()


def sha256(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def safe_extract(archive: Path, dest: Path) -> None:
    with tarfile.open(archive) as tar:
        root = dest.resolve()
        for member in tar.getmembers():
            target = (dest / member.name).resolve()
            if target != root and root not in target.parents:
                raise ValueError(f"unsafe candidate archive path: {member.name}")
            if member.issym() or member.islnk():
                raise ValueError(f"candidate contains unsupported link: {member.name}")
        tar.extractall(dest, filter="data")


def stage(args: argparse.Namespace) -> None:
    root, source_repo, artifacts = args.root.resolve(), args.source_repo.resolve(), args.artifacts.resolve()
    bundle = artifacts / "candidate"
    bundle.mkdir(mode=0o700, exist_ok=True)
    archive = artifacts / "candidate.tar"
    with archive.open("wb") as out:
        subprocess.run(["git", "-C", str(source_repo), "archive", "--format=tar", args.candidate], check=True, stdout=out)
    archive_digest = sha256(archive)
    safe_extract(archive, bundle)
    archive.unlink()
    overlay_manifest = json.loads((bundle / "manifest.json").read_text())
    bar_manifest = json.loads((bundle / "bar-manifest.json").read_text())
    if overlay_manifest.get("id") != "pretty.omagen" or bar_manifest.get("id") != "pretty.omagen.bar":
        raise ValueError("candidate manifests do not declare the two expected products")
    if overlay_manifest.get("entryPoints", {}).get("overlay") != "Omagen.qml":
        raise ValueError("unexpected overlay manifest entry point")
    if bar_manifest.get("entryPoints", {}).get("bar") != "OmagenBar.qml":
        raise ValueError("unexpected full-bar manifest entry point")
    session = json.loads((artifacts / "session.json").read_text())
    home = Path(session["home"])
    cfg = home / ".config/omarchy"
    plugins = cfg / "plugins"
    overlay = plugins / "pretty.omagen"
    bar = plugins / "pretty.omagen.bar"
    cfg.mkdir(parents=True, exist_ok=True, mode=0o700)
    plugins.mkdir(parents=True, exist_ok=True, mode=0o700)
    stock_shell = Path("/usr/share/omarchy/config/omarchy/shell.json")
    if not stock_shell.is_file():
        raise FileNotFoundError("stock Omarchy shell config is unavailable")
    config = json.loads(stock_shell.read_text())
    config.setdefault("bar", {})["id"] = "pretty.omagen.bar"
    config["plugins"] = [p for p in config.get("plugins", []) if p.get("id") != "pretty.omagen"]
    config["plugins"].append({"id": "pretty.omagen"})
    config.setdefault("bar", {}).setdefault("layout", {}).setdefault("right", []).append({"id": "pretty.omagen"})
    (cfg / "shell.json").write_text(json.dumps(config, indent=2) + "\n")

    # Mirror the independent payloads declared in install.sh; never duplicate
    # one product's manifest or ship all source into both plugin roots.
    overlay.mkdir()
    for name in ("manifest.json", "uninstall.sh", "Omagen.qml", "OmagenBarWidget.qml"):
        shutil.copy2(bundle / name, overlay / name)
    shutil.copytree(bundle / "demo", overlay / "demo")
    shutil.copytree(bundle / "qml", overlay / "qml", ignore=shutil.ignore_patterns("tests"))
    (overlay / "bar").mkdir()
    shutil.copy2(bundle / "bar/BarSizing.js", overlay / "bar/BarSizing.js")
    (overlay / "bin").mkdir()
    for name in ("omagen", "omagen-studio", "studio-theme-set", "omagen-file-select", "omagen-theme-set"):
        shutil.copy2(bundle / "bin" / name, overlay / "bin" / name)
        (overlay / "bin" / name).chmod(0o755)

    bar.mkdir()
    shutil.copy2(bundle / "bar-manifest.json", bar / "manifest.json")
    for name in ("OmagenBar.qml", "BarSurface.qml", "BarMoveGhostPanel.qml", "CyberpunkBarSignal.qml",
                 "NativeBarClone.qml", "WorkspacePresentation.qml", "BarModel.js"):
        shutil.copy2(bundle / name, bar / name)
    shutil.copytree(bundle / "bar", bar / "bar")
    (bar / "qml/services").mkdir(parents=True)
    shutil.copy2(bundle / "qml/services/BoundedOutputParser.qml", bar / "qml/services/BoundedOutputParser.qml")
    for name in ("glitch.frag.qsb", "glitch.vert.qsb"):
        shutil.copy2(bundle / "qml/components" / name, bar / name)
    fixture_dir = artifacts / "fixtures"
    fixture_dir.mkdir(mode=0o700, exist_ok=True)
    fixture_hashes = {}
    inventory_path = root / "fixtures/private-desktop/inventory.json"
    inventory = json.loads(inventory_path.read_text())
    expected = {entry["file"]: entry["sha256"] for entry in inventory.get("fixtures", [])}
    fixtures = sorted((root / "fixtures/private-desktop").glob("*.png"))
    if {path.name for path in fixtures} != set(expected):
        raise ValueError("fixture inventory does not match the repository fixture files")
    for fixture in fixtures:
        target = fixture_dir / fixture.name
        shutil.copyfile(fixture, target)
        fixture_hashes[fixture.name] = sha256(target)
        if fixture_hashes[fixture.name] != expected[fixture.name]:
            raise ValueError(f"fixture hash mismatch: {fixture.name}")
    shutil.copy2(inventory_path, fixture_dir / "inventory.json")
    (artifacts / "stage.json").write_text(json.dumps({
        "candidate_sha": args.candidate, "candidate_source_repo": str(source_repo),
        "candidate_archive_sha256": archive_digest,
        "stock_config_source": str(stock_shell),
        "overlay_manifest": {"id": overlay_manifest["id"], "path": str(overlay / "manifest.json")},
        "bar_manifest": {"id": bar_manifest["id"], "path": str(bar / "manifest.json")},
        "fixture_sha256": fixture_hashes,
    }, indent=2) + "\n")


def proc_status(pid: int) -> dict[str, str]:
    values: dict[str, str] = {}
    try:
        for line in Path(f"/proc/{pid}/status").read_text().splitlines():
            if line.startswith(("NoNewPrivs:", "NSpid:")):
                key, value = line.split(":", 1)
                values[key] = value.strip()
    except (OSError, ValueError):
        pass
    return values


def report(args: argparse.Namespace) -> None:
    root, artifacts = args.root.resolve(), args.artifacts.resolve()
    session_path = Path(args.session_json)
    session = json.loads(session_path.read_text()) if session_path.exists() else {}
    stage_path = artifacts / "stage.json"
    stage_data = json.loads(stage_path.read_text()) if stage_path.exists() else {}
    snapshot_path = artifacts / "runtime-snapshot.json"
    runtime_snapshot = json.loads(snapshot_path.read_text()) if snapshot_path.exists() else {}
    keyboard_path = artifacts / "keyboard-control.json"
    keyboard_data = json.loads(keyboard_path.read_text()) if keyboard_path.exists() else None
    keyboard_result = control_input_evidence(keyboard_data)
    identity_path = artifacts / "identity.json"
    identity_data = json.loads(identity_path.read_text()) if identity_path.exists() else None
    shell_logs = sorted(artifacts.glob("app-*.log"))
    shell_log_text = "\n".join(path.read_text(errors="replace") for path in shell_logs)
    fuse_denied = "fusermount3: mount failed: Operation not permitted" in shell_log_text
    try:
        packages = run("pacman", "-Q", "omarchy", "hyprland", "quickshell")
    except (OSError, subprocess.CalledProcessError):
        packages = None
    hypr = None
    qs = None
    try:
        hypr = run("Hyprland", "--version").splitlines()[0]
    except (OSError, subprocess.CalledProcessError):
        pass
    try:
        qs = run("/usr/bin/quickshell", "--version").splitlines()[0]
    except (OSError, subprocess.CalledProcessError):
        pass
    pid = session.get("pid")
    overlay_data = None
    try:
        overlay_data = json.loads((args.artifacts / "overlay-readiness.json").read_text())
    except (OSError, json.JSONDecodeError):
        pass
    bar_identity_status = identity_data.get("status", "INCOMPLETE") if identity_data else "INCOMPLETE"
    bar_identity_reason = identity_data.get("reason", "private Omarchy shell IPC identity unavailable") if identity_data else "private Omarchy shell IPC identity unavailable"
    if bar_identity_status == "PASS" and identity_data.get("bar_layer_pid_match") is True:
        bar_identity_reason = "private shell active state, disabled native fallback, and exact-PID bar layer verified"
    result_obj = {
        "schema_version": 1,
        "created_at": datetime.now(timezone.utc).isoformat(),
        "candidate_sha": args.candidate,
        "artifacts": str(artifacts),
        "runtime": {"hyprland": hypr, "quickshell": qs,
                    "package_inventory": packages,
                    "private_pid": pid, "process_group": runtime_snapshot.get("process_group"),
                    "NoNewPrivs": runtime_snapshot.get("NoNewPrivs"), "NSpid": runtime_snapshot.get("NSpid"),
                    "session_id": session.get("id"), "home": session.get("home"),
                    "runtime": session.get("runtime"), "wayland_display": session.get("wayland_display"),
                    "private_dbus": "dbus-run-session supplied to private shell launch"},
        "staging": stage_data,
        "package_gates": {"result": "INCOMPLETE", "reason": "repository package gate not run by this entry point"},
        "readiness": [
            result("active-full-bar-identity", bar_identity_status,
                   bar_identity_reason,
                   **(identity_data.get("evidence", {}) if identity_data else {})),
            result("keyboard-control", keyboard_result["status"], keyboard_result["reason"],
                   evidence_file=str(keyboard_path) if keyboard_data else None,
                   **{key: value for key, value in keyboard_result.items() if key not in {"status", "reason"}}),
            result("keyboard-omagen", overlay_data.get("status", "INCOMPLETE") if overlay_data else "INCOMPLETE",
                   overlay_data.get("reason", "private overlay summon and Escape evidence unavailable") if overlay_data else "private overlay summon and Escape evidence unavailable",
                   **({k: v for k, v in overlay_data.items() if k not in {"status", "reason"}} if overlay_data else {})),
            result("pointer-control-click", "INCOMPLETE", "no reviewed injector has passed an isolated click fixture"),
            result("pointer-omagen-click", "BLOCKED", "pointer-driven flows require a proven private click fixture"),
            result("portal-fuse", "BLOCKED" if fuse_denied else "INCOMPLETE",
                   "private document portal FUSE mount failed with Operation not permitted" if fuse_denied else "no private portal FUSE result recorded",
                   log_files=[str(p) for p in shell_logs]),
            result("portal-uri-roundtrip", "BLOCKED", "actual Omagen chooser and document portal were not exercised"),
        ],
        "matrix": {"supported-0.57-plus": {"status": "INCOMPLETE", "reason": "private candidate runtime did not execute release matrix"},
                   "pre-0.57": {"status": "INCOMPLETE", "reason": "pre-0.57 private runtime unavailable"}},
        "cases": [result(name, "BLOCKED", "native input and portal readiness gates did not pass") for name in REQUIRED_CASES],
        "cleanup": {"status": args.cleanup, "exact_session_id": session.get("id"), "artifacts_preserved": True},
        "interactive_overall": "INCOMPLETE",
        "release_overall": "INCOMPLETE",
    }
    Path(args.output).write_text(json.dumps(result_obj, indent=2) + "\n")
    # Report generation succeeds as an operation, but an incomplete run must
    # never look green to automation.
    raise SystemExit(3)


def private_shell_identity(args: argparse.Namespace) -> None:
    status = json.loads(Path(args.session_status).read_text())
    roots = {int(pid) for pid in status.get("launched_pids", []) if str(pid).isdigit()}
    if not roots:
        raise ValueError("agent-desktop reports no launched private process IDs")
    parents: dict[int, int] = {}
    candidates: list[tuple[int, str]] = []
    for name in os.listdir("/proc"):
        if not name.isdigit():
            continue
        pid = int(name)
        try:
            stat = Path(f"/proc/{pid}/stat").read_text()
            after = stat[stat.rfind(")") + 2:].split()
            ppid = int(after[1])
            cmd = Path(f"/proc/{pid}/cmdline").read_bytes().replace(b"\0", b" ").decode(errors="replace")
            parents[pid] = ppid
            candidates.append((pid, cmd))
        except (OSError, ValueError, IndexError):
            continue
    descendants = set(roots)
    changed = True
    while changed:
        changed = False
        for pid, ppid in parents.items():
            if ppid in descendants and pid not in descendants:
                descendants.add(pid)
                changed = True
    private_home = json.loads((args.artifacts / "session.json").read_text())["home"]
    private_runtime = json.loads((args.artifacts / "session.json").read_text())["runtime"]
    matches = []
    for pid, cmd in candidates:
        if pid not in descendants or "shell.qml" not in cmd:
            continue
        try:
            executable = os.path.realpath(f"/proc/{pid}/exe")
            process_env = Path(f"/proc/{pid}/environ").read_bytes().split(b"\0")
            env_values = dict(item.split(b"=", 1) for item in process_env if b"=" in item)
        except OSError:
            continue
        if executable == "/usr/bin/quickshell" and env_values.get(b"HOME", b"").decode() == private_home and env_values.get(b"XDG_RUNTIME_DIR", b"").decode() == private_runtime:
            matches.append((pid, cmd))
    if len(matches) != 1:
        (args.artifacts / "identity.json").write_text(json.dumps({"status": "INCOMPLETE", "reason": "could not identify one Quickshell PID within the private launch ancestry", "evidence": {"candidate_count": len(matches), "private_launch_roots": sorted(roots)}}, indent=2) + "\n")
        return
    pid, command = matches[0]
    env: dict[str, str] = {}
    try:
        for pair in Path(f"/proc/{pid}/environ").read_bytes().split(b"\0"):
            if b"=" in pair:
                key, value = pair.split(b"=", 1)
                env[key.decode()] = value.decode(errors="surrogateescape")
    except OSError:
        pass
    output_path = args.artifacts / "plugin-list.json"
    completed = subprocess.run(["/usr/bin/quickshell", "ipc", "--pid", str(pid), "call", "shell", "listPlugins"],
                               capture_output=True, text=True, env=env, timeout=10)
    output_path.write_text(completed.stdout + completed.stderr)
    try:
        payload = None
        for line in reversed(completed.stdout.splitlines()):
            clean = re.sub(r"\x1b\[[0-9;]*m", "", line).strip()
            try:
                payload = json.loads(clean)
                break
            except json.JSONDecodeError:
                continue
        if payload is None:
            raise json.JSONDecodeError("no JSON line", completed.stdout, 0)
        evidence = plugin_identity(payload)
        if completed.returncode != 0:
            evidence = {"status": "FAIL", "active": None, "reason": "private shell listPlugins IPC returned nonzero"}
        layers = json.loads((args.artifacts / "layers.json").read_text())
        bar_layers = [layer for output in layers.values() for level in output.get("levels", {}).values()
                      for layer in level if layer.get("namespace") == "omarchy-bar"]
        layer_match = any(str(layer.get("pid")) == str(pid) for layer in bar_layers)
        evidence["bar_layer_pid_match"] = layer_match
        if evidence.get("status") == "PASS" and not layer_match:
            evidence.update(status="INCOMPLETE", reason="active IPC identity lacks an omarchy-bar layer owned by the exact Quickshell PID")
    except (json.JSONDecodeError, OSError, AttributeError):
        evidence = {"status": "INCOMPLETE", "active": None, "reason": "shell listPlugins output was not structured JSON"}
    (args.artifacts / "identity.json").write_text(json.dumps({
        **evidence,
        "evidence": {"pid": pid, "process_group": os.getpgid(pid), "command": command,
                     "ipc_exit_code": completed.returncode, "plugin_list_output": str(output_path)},
    }, indent=2) + "\n")


def overlay_readiness(args: argparse.Namespace) -> None:
    """Exercise real shell summon and Escape against the verified private shell."""
    identity = json.loads((args.artifacts / "identity.json").read_text())
    control = json.loads((args.artifacts / "keyboard-control.json").read_text())
    pid = int(identity["evidence"]["pid"])
    session = json.loads((args.artifacts / "session.json").read_text())
    env = {}
    for pair in Path(f"/proc/{pid}/environ").read_bytes().split(b"\0"):
        if b"=" in pair:
            key, value = pair.split(b"=", 1)
            env[key.decode()] = value.decode(errors="surrogateescape")
    if control.get("status") != "PASS" or identity.get("status") != "PASS":
        raise RuntimeError("private Foot control and exact shell identity must pass first")
    if (env.get("HOME") != session["home"] or env.get("XDG_RUNTIME_DIR") != session["runtime"]
            or env.get("XDG_CONFIG_HOME") != str(Path(session["home"]) / ".config")
            or env.get("WAYLAND_DISPLAY") != session["wayland_display"]
            or env.get("HYPRLAND_INSTANCE_SIGNATURE") != session["instance"]
            or os.path.realpath(f"/proc/{pid}/exe") != "/usr/bin/quickshell"):
        raise RuntimeError("verified shell environment no longer matches the private session")
    if not (Path(session["runtime"]) / session["wayland_display"]).exists():
        raise RuntimeError("private Wayland socket for the verified shell is missing")

    def layers(label: str) -> Path:
        path = args.artifacts / f"overlay-{label}-layers.json"
        data = subprocess.check_output(["agent-desktop", "inspect", session["id"], "layers"], text=True)
        path.write_text(data)
        return path

    # Close only the identified, explicitly private Foot control window, then
    # ensure the control footprint is gone before sending Escape to Omagen.
    hypr = subprocess.check_output(["/usr/bin/hyprctl", "-j", "clients"], text=True, env=env)
    clients = json.loads(hypr)
    foot = [c for c in clients if c.get("class") == "org.omagen.PrivateInputProbe"]
    if len(foot) > 1 or (foot and not isinstance(foot[0].get("address"), str)):
        raise RuntimeError("could not uniquely identify the private Foot control window")
    if foot:
        subprocess.run(["/usr/bin/hyprctl", "dispatch", "closewindow", f"address:{foot[0]['address']}"], check=True, env=env, capture_output=True, text=True)
        time.sleep(1)
        clients = json.loads(subprocess.check_output(["/usr/bin/hyprctl", "-j", "clients"], text=True, env=env))
        if any(c.get("class") == "org.omagen.PrivateInputProbe" for c in clients):
            raise RuntimeError("private Foot control window remained open")
    before = layers("before")
    summon = None
    for attempt in range(3):
        summon = subprocess.run(["/usr/bin/quickshell", "ipc", "--pid", str(pid), "call", "shell", "summon", "pretty.omagen", "{}"],
                                capture_output=True, text=True, env=env, timeout=10)
        if summon.returncode == 0 and "ok" in summon.stdout:
            break
        time.sleep(1)
    assert summon is not None
    (args.artifacts / "overlay-summon.txt").write_text(summon.stdout + summon.stderr)
    if summon.returncode != 0 or "ok" not in summon.stdout:
        raise RuntimeError("installed shell summon pretty.omagen '{}' did not return ok")
    time.sleep(1)
    summoned = layers("summoned")
    subprocess.run(["agent-desktop", "screenshot", session["id"], str(args.artifacts / "overlay-summoned.png")],
                   check=True, capture_output=True, text=True)
    wtype = shutil.which("wtype")
    if not wtype:
        raise RuntimeError("wtype unavailable for scoped private Escape")
    subprocess.run([wtype, "-s", "100", "-k", "Escape"], check=True,
                   env={k: env[k] for k in ("XDG_RUNTIME_DIR", "WAYLAND_DISPLAY") if k in env}, capture_output=True, text=True)
    time.sleep(1)
    dismissed = layers("escape")
    evidence = overlay_layer_evidence(json.loads(before.read_text()), json.loads(summoned.read_text()), json.loads(dismissed.read_text()), pid)
    evidence.update({"shell_pid": pid, "summon_output": str(args.artifacts / "overlay-summon.txt"),
                     "layer_snapshots": [str(before), str(summoned), str(dismissed)], "escape_sent": True})
    (args.artifacts / "overlay-readiness.json").write_text(json.dumps(evidence, indent=2) + "\n")


def main() -> None:
    parser = argparse.ArgumentParser()
    sub = parser.add_subparsers(dest="command", required=True)
    for name in ("stage", "snapshot", "identity", "overlay", "report"):
        p = sub.add_parser(name)
        p.add_argument("--root", required=True, type=Path)
        p.add_argument("--artifacts", required=True, type=Path)
        if name in ("stage", "report"):
            p.add_argument("--candidate", required=True)
        if name == "stage":
            p.add_argument("--source-repo", required=True, type=Path)
        if name == "identity":
            p.add_argument("--session-status", required=True)
        if name == "report":
            p.add_argument("--session-json", required=True)
            p.add_argument("--cleanup", required=True)
            p.add_argument("--output", required=True)
    args = parser.parse_args()
    if args.command == "stage":
        stage(args)
    elif args.command == "snapshot":
        session = json.loads((args.artifacts / "session.json").read_text())
        pid = int(session["pid"])
        try:
            pgid = os.getpgid(pid)
        except (ProcessLookupError, PermissionError):
            pgid = None
        (args.artifacts / "runtime-snapshot.json").write_text(json.dumps({
            "process_group": pgid, "NoNewPrivs": proc_status(pid).get("NoNewPrivs"),
            "NSpid": proc_status(pid).get("NSpid"),
        }, indent=2) + "\n")
    elif args.command == "identity":
        private_shell_identity(args)
    elif args.command == "overlay":
        overlay_readiness(args)
    else:
        report(args)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError, subprocess.CalledProcessError, json.JSONDecodeError) as exc:
        print(f"private desktop runner: {exc}", file=sys.stderr)
        raise SystemExit(1)
