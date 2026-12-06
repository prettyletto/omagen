#!/usr/bin/env python3
"""Shared fail-closed result helpers for private desktop runs."""

from __future__ import annotations

from typing import Any

STATUSES = {"PASS", "FAIL", "BLOCKED", "NOT_RUN", "INCOMPLETE"}
REQUIRED_CASES = (
    "setup", "preview-visible-restore", "disposable-apply", "demo-cleanup",
    "interrupted-recovery", "install-upgrade-uninstall-rollback",
)


def result(name: str, status: str, reason: str, **evidence: Any) -> dict[str, Any]:
    if status not in STATUSES:
        raise ValueError(f"unsupported status: {status}")
    return {"name": name, "status": status, "reason": reason, "evidence": evidence}


def overall_status(results: list[dict[str, Any]]) -> str:
    statuses = [item["status"] for item in results]
    if "FAIL" in statuses:
        return "FAIL"
    if "BLOCKED" in statuses:
        return "BLOCKED"
    if "INCOMPLETE" in statuses or "NOT_RUN" in statuses or not statuses:
        return "INCOMPLETE"
    return "PASS" if all(status == "PASS" for status in statuses) else "INCOMPLETE"


def plugin_identity(plugins: Any) -> dict[str, Any]:
    """Accept only structured shell listPlugins evidence for the full bar."""
    if isinstance(plugins, dict):
        plugins = plugins.get("plugins", plugins.get("result", plugins))
    if isinstance(plugins, dict):
        plugins = [dict(value, id=key) if isinstance(value, dict) else {"id": key, "active": value}
                   for key, value in plugins.items()]
    if not isinstance(plugins, list):
        return {"status": "INCOMPLETE", "active": None, "reason": "structured plugin list unavailable"}
    entry = next((p for p in plugins if isinstance(p, dict) and
                  p.get("id", p.get("name", p.get("pluginId"))) == "pretty.omagen.bar"), None)
    if entry is None or not isinstance(entry.get("active"), bool):
        return {"status": "INCOMPLETE", "active": None,
                "reason": "pretty.omagen.bar active state missing"}
    active = entry["active"]
    fallback = next((p for p in plugins if isinstance(p, dict) and
                     p.get("id", p.get("name", p.get("pluginId"))) == "omarchy.bar"), None)
    fallback_active = fallback.get("active") if fallback else None
    if not isinstance(fallback_active, bool):
        return {"status": "INCOMPLETE", "active": active, "native_fallback_active": None,
                "reason": "native omarchy.bar active state missing"}
    if active and fallback_active:
        return {"status": "FAIL", "active": True, "native_fallback_active": True,
                "reason": "Omagen and native full bar both report active"}
    return {"status": "PASS" if active else "FAIL", "active": active,
            "native_fallback_active": fallback_active,
            "reason": "Omagen active and native fallback inactive" if active else "pretty.omagen.bar is inactive"}


def control_input_evidence(payload: Any) -> dict[str, Any]:
    """Require the exact expected string to have arrived in the control entry."""
    if not isinstance(payload, dict):
        return {"status": "INCOMPLETE", "reason": "observable keyboard control evidence unavailable"}
    if payload.get("status") == "PASS" and isinstance(payload.get("marker"), str) and payload.get("observed") == payload.get("marker"):
        return {"status": "PASS", "reason": "focused private Foot control client observed the exact injected text",
                "marker": payload["marker"], "observed": payload["observed"]}
    return {"status": "INCOMPLETE", "reason": str(payload.get("reason", "control keyboard marker was not observed")),
            "probe_status": payload.get("status"), "probe_evidence": payload}


def pointer_click_evidence(probe: Any, fixture: Any) -> dict[str, Any]:
    """Pass only when the scoped click route changes the visible control state."""
    if not isinstance(probe, dict) or not isinstance(fixture, dict):
        return {"status": "INCOMPLETE", "reason": "virtual-pointer and click-fixture evidence are both required"}
    if (probe.get("status") != "SENT" or
            probe.get("route") != "zwlr_virtual_pointer_manager_v1" or
            probe.get("absolute_motion") is not True or
            probe.get("motion_prime") is not True or
            probe.get("left_press_release") is not True):
        return {"status": "INCOMPLETE", "reason": "scoped target motion, re-entry prime, and left press/release were not confirmed",
                "probe_evidence": probe}
    if (type(probe.get("pointer_ready_delay_ms")) is not int or probe["pointer_ready_delay_ms"] < 250
            or type(probe.get("pointer_teardown_delay_ms")) is not int or probe["pointer_teardown_delay_ms"] < 100):
        return {"status": "INCOMPLETE", "reason": "virtual pointer was not given time to become ready and deliver its release",
                "probe_evidence": probe}
    cleanup = fixture.get("browser_cleanup")
    if not isinstance(cleanup, dict) or cleanup.get("status") != "PASS":
        return {"status": "INCOMPLETE", "reason": "private click fixture browser was not confirmed closed",
                "cleanup_evidence": cleanup}
    before, after = fixture.get("before_count"), fixture.get("after_count")
    before_title, after_title = fixture.get("before_title"), fixture.get("after_title")
    if (type(before) is not int or type(after) is not int or after <= before or
            before_title != f"Private click control | clicks: {before}" or
            after_title != f"Private click control | clicks: {after}"):
        return {"status": "INCOMPLETE", "reason": "visible click count and matching document title did not advance",
                "probe_evidence": probe, "fixture_evidence": fixture}
    return {"status": "PASS", "reason": "private control count and title changed after the ready, primed virtual-pointer click",
            "before_count": before, "after_count": after,
            "before_title": before_title, "after_title": after_title,
            "route": probe["route"],
            "motion_prime": probe["motion_prime"],
            "pointer_ready_delay_ms": probe["pointer_ready_delay_ms"],
            "pointer_teardown_delay_ms": probe["pointer_teardown_delay_ms"],
            "browser_cleanup": cleanup}


def omagen_pointer_click_evidence(control_probe: Any, control_fixture: Any,
                                  probe: Any, before: Any, summoned: Any,
                                  after_pointer: Any, after_escape: Any,
                                  pid: int) -> dict[str, Any]:
    """Require a proven control click to transition Omagen layers, then Escape."""
    control = pointer_click_evidence(control_probe, control_fixture)
    if control.get("status") != "PASS":
        return {"status": "BLOCKED", "reason": "Omagen pointer action requires the private control click to pass",
                "control": control}
    if (not isinstance(probe, dict) or probe.get("status") != "SENT" or
            probe.get("route") != "zwlr_virtual_pointer_manager_v1" or
            probe.get("motion_prime") is not True or
            probe.get("left_press_release") is not True):
        return {"status": "INCOMPLETE", "reason": "Omagen virtual-pointer click was not confirmed",
                "probe_evidence": probe}

    def matching(payload: Any) -> list[dict[str, Any]] | None:
        if not isinstance(payload, dict) or not payload:
            return None
        try:
            return [layer for output in payload.values() for level in output["levels"].values()
                    for layer in level if isinstance(layer, dict)
                    and layer.get("namespace") in {"omagen-advanced-runtime-setup", "omagen-setup"}
                    and str(layer.get("pid")) == str(pid)]
        except (KeyError, TypeError):
            return None

    initial = matching(before)
    opened = matching(summoned)
    clicked = matching(after_pointer)
    escaped = matching(after_escape)
    if any(value is None for value in (initial, opened, clicked, escaped)):
        return {"status": "INCOMPLETE", "reason": "private Omagen layer snapshots were not structured"}
    assert initial is not None and opened is not None and clicked is not None and escaped is not None
    initial_advanced = [item for item in initial if item.get("namespace") == "omagen-advanced-runtime-setup"]
    opened_advanced = [item for item in opened if item.get("namespace") == "omagen-advanced-runtime-setup"]
    clicked_advanced = [item for item in clicked if item.get("namespace") == "omagen-advanced-runtime-setup"]
    clicked_setup = [item for item in clicked if item.get("namespace") == "omagen-setup"]
    escaped_layers = [item for item in escaped if item.get("namespace") in
                      {"omagen-advanced-runtime-setup", "omagen-setup"}]
    if initial_advanced or not opened_advanced:
        return {"status": "INCOMPLETE", "reason": "runtime setup prompt was not observed in the expected state",
                "before": initial, "after_summon": opened}
    if clicked_advanced or not clicked_setup:
        return {"status": "FAIL", "reason": "private click did not close the runtime prompt and open Omagen Setup",
                "after_pointer": clicked, "probe_evidence": probe}
    if escaped_layers:
        return {"status": "FAIL", "reason": "Omagen Setup remained open after scoped Escape",
                "after_escape": escaped_layers}
    return {"status": "PASS", "reason": "private click opened Omagen Setup and scoped Escape closed it",
            "shell_pid": pid, "route": probe["route"], "motion_prime": True,
            "control_click": control, "after_pointer": clicked, "after_escape": escaped_layers}


def overlay_layer_evidence(before: Any, summoned: Any, dismissed: Any, pid: int) -> dict[str, Any]:
    """Require the Omagen setup layer to appear for this shell PID and vanish after Escape."""
    def matching(payload: Any) -> list[dict[str, Any]] | None:
        if not isinstance(payload, dict) or not payload:
            return None
        try:
            return [layer for output in payload.values() for level in output["levels"].values()
                    for layer in level if isinstance(layer, dict)
                    and layer.get("namespace") in {"omagen-advanced-runtime-setup", "omagen-setup"}
                    and str(layer.get("pid")) == str(pid)]
        except (KeyError, TypeError):
            return None
    initial, opened, closed = matching(before), matching(summoned), matching(dismissed)
    if initial is None or opened is None or closed is None:
        return {"status": "INCOMPLETE", "reason": "private compositor layer snapshots were not structured"}
    if initial:
        return {"status": "INCOMPLETE", "reason": "Omagen setup footprint was already present before summon", "before": initial}
    if not opened:
        return {"status": "INCOMPLETE", "reason": "real summon did not expose an Omagen setup layer for the exact shell PID",
                "before": initial, "after_summon": opened}
    if closed:
        return {"status": "INCOMPLETE", "reason": "Omagen setup layer remained after scoped Escape", "after_escape": closed}
    return {"status": "PASS", "reason": "Omagen setup layer appeared on summon and vanished after scoped Escape",
            "before": initial, "after_summon": opened, "after_escape": closed}
