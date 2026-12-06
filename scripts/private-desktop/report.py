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
