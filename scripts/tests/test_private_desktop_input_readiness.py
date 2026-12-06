#!/usr/bin/env python3
"""Unit checks for private desktop keyboard and pointer readiness evidence."""

from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "private-desktop"))
from report import omagen_pointer_click_evidence, pointer_click_evidence


class PointerClickReadinessTests(unittest.TestCase):
    def setUp(self):
        self.probe = {"status": "SENT", "route": "zwlr_virtual_pointer_manager_v1",
                      "absolute_motion": True, "motion_prime": True, "left_press_release": True,
                      "pointer_ready_delay_ms": 250, "pointer_teardown_delay_ms": 100}
        self.fixture = {"before_count": 0, "after_count": 1,
                        "before_title": "Private click control | clicks: 0",
                        "after_title": "Private click control | clicks: 1",
                        "browser_cleanup": {"status": "PASS", "pid": 123}}

    @staticmethod
    def layer(namespace, pid=77):
        return {"WAYLAND-1": {"levels": {"3": [{"namespace": namespace, "pid": pid}]}}}

    def test_movement_alone_is_not_a_click_pass(self):
        movement = dict(self.probe, left_press_release=False)
        self.assertEqual(pointer_click_evidence(movement, self.fixture)["status"], "INCOMPLETE")
        self.assertEqual(pointer_click_evidence(self.probe, None)["status"], "INCOMPLETE")
        no_change = dict(self.fixture, after_count=0, after_title="Private click control | clicks: 0")
        self.assertEqual(pointer_click_evidence(self.probe, no_change)["status"], "INCOMPLETE")

    def test_pass_requires_matching_visible_count_and_title_change(self):
        result = pointer_click_evidence(self.probe, self.fixture)
        self.assertEqual(result["status"], "PASS")
        self.assertEqual(result["after_count"], 1)
        wrong_title = dict(self.fixture, after_title="Private click control | clicks: 0")
        self.assertEqual(pointer_click_evidence(self.probe, wrong_title)["status"], "INCOMPLETE")

    def test_pointer_readiness_requires_reentry_prime_and_settle_delays(self):
        no_prime = dict(self.probe, motion_prime=False)
        self.assertEqual(pointer_click_evidence(no_prime, self.fixture)["status"], "INCOMPLETE")
        no_settle = dict(self.probe, pointer_ready_delay_ms=0)
        self.assertEqual(pointer_click_evidence(no_settle, self.fixture)["status"], "INCOMPLETE")

    def test_probe_is_private_wayland_only_and_fixture_has_visible_target(self):
        root = Path(__file__).resolve().parents[2]
        client = (root / "scripts/private-desktop/virtual_pointer_probe.c").read_text()
        fixture = (root / "fixtures/private-desktop/click-control.html").read_text()
        self.assertIn("zwlr_virtual_pointer_manager_v1", client)
        self.assertIn("wl_display_connect_to_fd(fd)", client)
        self.assertIn("Private compositor does not advertise", client)
        self.assertIn("motion_prime", client)
        self.assertIn("POINTER_READY_DELAY_MS", client)
        self.assertNotIn("/dev/uinput", client)
        self.assertNotIn("ydotool", client)
        self.assertIn('id="click-target"', fixture)
        self.assertIn('id="count"', fixture)
        self.assertIn("document.title =", fixture)

    def test_omagen_pointer_transition_and_escape_are_observable(self):
        result = omagen_pointer_click_evidence(
            self.probe, self.fixture, self.probe,
            {"WAYLAND-1": {"levels": {"3": []}}},
            self.layer("omagen-advanced-runtime-setup"),
            self.layer("omagen-setup"),
            {"WAYLAND-1": {"levels": {"3": []}}}, 77,
        )
        self.assertEqual(result["status"], "PASS")

    def test_omagen_pointer_failure_cases_remain_distinct(self):
        no_click = {"status": "INCOMPLETE"}
        pass_control = self.layer("omagen-setup")
        blocked = omagen_pointer_click_evidence(
            no_click, self.fixture, self.probe, {}, {}, {}, {}, 77)
        self.assertEqual(blocked["status"], "BLOCKED")
        failed_transition = omagen_pointer_click_evidence(
            self.probe, self.fixture, self.probe, {"WAYLAND-1": {"levels": {"3": []}}},
            self.layer("omagen-advanced-runtime-setup"), self.layer("omagen-advanced-runtime-setup"),
            {"WAYLAND-1": {"levels": {"3": []}}}, 77)
        self.assertEqual(failed_transition["status"], "FAIL")
        failed_escape = omagen_pointer_click_evidence(
            self.probe, self.fixture, self.probe, {"WAYLAND-1": {"levels": {"3": []}}},
            self.layer("omagen-advanced-runtime-setup"), pass_control, pass_control, 77)
        self.assertEqual(failed_escape["status"], "FAIL")

    def test_control_click_requires_confirmed_exact_browser_cleanup(self):
        fixture = dict(self.fixture, browser_cleanup={"status": "FAIL", "pid": 123})
        self.assertEqual(pointer_click_evidence(self.probe, fixture)["status"], "INCOMPLETE")


if __name__ == "__main__":
    unittest.main()
