#!/usr/bin/env python3
"""Unit checks for fail-closed private desktop result aggregation."""

from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "private-desktop"))
from report import control_input_evidence, overlay_layer_evidence, overall_status, plugin_identity, result


class ReleaseRunReportTests(unittest.TestCase):
    def test_all_required_evidence_must_pass_for_overall_pass(self):
        self.assertEqual(overall_status([result("a", "PASS", "ok")]), "PASS")
        self.assertEqual(overall_status([result("a", "PASS", "ok"), result("b", "INCOMPLETE", "missing")]), "INCOMPLETE")

    def test_failed_or_blocked_prerequisite_never_becomes_pass(self):
        self.assertEqual(overall_status([result("a", "FAIL", "bad")]), "FAIL")
        self.assertEqual(overall_status([result("a", "BLOCKED", "gate")]), "BLOCKED")

    def test_invalid_status_is_rejected(self):
        with self.assertRaises(ValueError):
            result("bad", "SKIPPED", "not an allowed status")

    def test_required_scenarios_do_not_run_when_readiness_is_incomplete(self):
        cases = [result(name, "BLOCKED", "input/portal gate") for name in
                 ("setup", "preview-visible-restore", "disposable-apply", "demo-cleanup",
                  "interrupted-recovery", "install-upgrade-uninstall-rollback")]
        self.assertEqual(overall_status(cases), "BLOCKED")
        self.assertTrue(all(case["status"] != "PASS" for case in cases))


class PluginIdentityTests(unittest.TestCase):
    def test_active_plugin_requires_structured_id_and_boolean(self):
        active = {"plugins": [{"id": "pretty.omagen.bar", "active": True}, {"id": "omarchy.bar", "active": False}]}
        inactive = {"plugins": [{"id": "pretty.omagen.bar", "active": False}, {"id": "omarchy.bar", "active": True}]}
        self.assertEqual(plugin_identity(active)["status"], "PASS")
        self.assertEqual(plugin_identity(inactive)["status"], "FAIL")
        self.assertEqual(plugin_identity({"plugins": [{"id": "pretty.omagen.bar", "active": True}]})["status"], "INCOMPLETE")
        self.assertEqual(plugin_identity({"plugins": [{"id": "pretty.omagen.bar", "active": True}, {"id": "omarchy.bar", "active": True}]})["status"], "FAIL")
        self.assertEqual(plugin_identity({"plugins": [{"id": "other", "active": True}]})["status"], "INCOMPLETE")
        self.assertEqual(plugin_identity("omarchy-bar layer") ["status"], "INCOMPLETE")


class RunnerCleanupTests(unittest.TestCase):
    def test_cleanup_recovers_session_and_stops_before_optional_log_copy(self):
        runner = (Path(__file__).resolve().parents[1] / "private-desktop-release-run.zsh").read_text()
        cleanup = runner.split("cleanup() {", 1)[1].split("\non_signal() {", 1)[0]
        self.assertIn('[[ -z "$session_id" && -f "$artifacts/session.json" ]]', cleanup)
        self.assertIn('session_id=$($PYTHON -c', cleanup)
        stop_at = cleanup.index('agent-desktop stop "$session_id"')
        log_at = cleanup.index('for log in "$session_dir"/app-*.log(N)')
        self.assertLess(stop_at, log_at)
        self.assertIn('write_report || true', cleanup)

    def test_empty_log_glob_is_safe_in_zsh(self):
        import subprocess
        completed = subprocess.run(
            ["zsh", "-c", 'set -euo pipefail; d=$(mktemp -d); for f in "$d"/app-*.log(N); do :; done; rmdir "$d"'],
            capture_output=True, text=True, check=False,
        )
        self.assertEqual(completed.returncode, 0, completed.stderr)


class ControlInputEvidenceTests(unittest.TestCase):
    def test_control_entry_must_observe_exact_marker(self):
        self.assertEqual(control_input_evidence({"status": "PASS", "marker": "ready", "observed": "ready"})["status"], "PASS")
        self.assertEqual(control_input_evidence({"status": "PASS", "marker": "ready", "observed": "other"})["status"], "INCOMPLETE")
        self.assertEqual(control_input_evidence(None)["status"], "INCOMPLETE")
        self.assertIn("Foot", control_input_evidence({"status": "PASS", "marker": "ready", "observed": "ready"})["reason"])


class OverlayLayerEvidenceTests(unittest.TestCase):
    def layers(self, namespace=None):
        rows = [] if namespace is None else [{"namespace": namespace, "pid": 42}]
        return {"monitor": {"levels": {"1": rows}}}

    def test_real_setup_layer_must_appear_then_disappear(self):
        result = overlay_layer_evidence(self.layers(), self.layers("omagen-setup"), self.layers(), 42)
        self.assertEqual(result["status"], "PASS")
        self.assertEqual(overlay_layer_evidence(self.layers(), self.layers(), self.layers(), 42)["status"], "INCOMPLETE")
        self.assertEqual(overlay_layer_evidence(self.layers(), self.layers("omagen-setup"), self.layers("omagen-setup"), 42)["status"], "INCOMPLETE")
        self.assertEqual(overlay_layer_evidence({}, self.layers("omagen-setup"), self.layers(), 42)["status"], "INCOMPLETE")


if __name__ == "__main__":
    unittest.main()
