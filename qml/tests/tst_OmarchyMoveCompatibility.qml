import QtQuick
import QtTest
import "../../bar" as Bar
import "../../bar/MonitorMovePolicy.js" as MonitorMovePolicy

TestCase {
    name: "OmarchyMoveCompatibility"

    Component {
        id: monitorGuardFixture

        Item {
            id: fixture

            QtObject {
                id: mockScreen
                property int x: 0
                property int y: 0
            }

            QtObject {
                id: mockWindow
                property var screen: mockScreen
            }

            Bar.MonitorMoveGuard {
                id: monitorMoveGuard
                active: true
                window: mockWindow
            }

            property alias screenX: mockScreen.x
            property alias remapping: monitorMoveGuard.remapping
            property alias guardActive: monitorMoveGuard.active
        }
    }

    function test_pre057VersionEnablesLegacyRemap() {
        const result = MonitorMovePolicy.evaluateProbe(0,
            '{"version":"0.56.2","tag":"v0.56.2"}', false)

        verify(result.legacyRemapEnabled)
        compare(result.warning, "")
    }

    function test_057AndNewerVersionsDisableLegacyRemap() {
        const hyprland057 = MonitorMovePolicy.evaluateProbe(0,
            '{"version":"0.57.0","tag":"v0.57.0"}', false)
        const newer = MonitorMovePolicy.evaluateProbe(0,
            '{"version":"0.60.1","tag":"v0.60.1"}', false)
        const developmentTag = MonitorMovePolicy.evaluateProbe(0,
            '{"tag":"v0.57.0-117-g1234567"}', false)

        verify(!hyprland057.legacyRemapEnabled)
        verify(!newer.legacyRemapEnabled)
        verify(!developmentTag.legacyRemapEnabled)
        compare(hyprland057.warning, "")
        compare(newer.warning, "")
        compare(developmentTag.warning, "")
    }

    function test_tagIsFallbackWhenVersionFieldIsMissing() {
        const result = MonitorMovePolicy.evaluateProbe(0,
            '{"tag":"v0.56.0-117-g1234567"}', false)

        verify(result.legacyRemapEnabled)
        compare(result.warning, "")
    }

    function test_failedProbeFailsClosedAndReturnsWarning() {
        const result = MonitorMovePolicy.evaluateProbe(127,
            '{"version":"0.56.2"}', false)

        verify(!result.legacyRemapEnabled)
        verify(result.warning.length > 0)
    }

    function test_malformedOrUnknownVersionFailsClosedAndReturnsWarning() {
        const malformed = MonitorMovePolicy.evaluateProbe(0, "not json", false)
        const unknown = MonitorMovePolicy.evaluateProbe(0,
            '{"version":"unknown","tag":"unknown"}', false)

        verify(!malformed.legacyRemapEnabled)
        verify(malformed.warning.length > 0)
        verify(!unknown.legacyRemapEnabled)
        verify(unknown.warning.length > 0)
    }

    function test_truncatedOutputFailsClosedAndReturnsWarning() {
        const result = MonitorMovePolicy.evaluateProbe(0,
            '{"version":"0.56.2"}', true)

        verify(!result.legacyRemapEnabled)
        verify(result.warning.length > 0)
    }

    function test_guardRemapsAfterScreenOriginSettles() {
        const fixture = monitorGuardFixture.createObject(this)
        verify(fixture !== null)

        try {
            fixture.screenX = 100
            wait(230)
            verify(fixture.remapping)
            wait(80)
            verify(!fixture.remapping)
        } finally {
            fixture.destroy()
        }
    }

    function test_disabledGuardDoesNotRemap() {
        const fixture = monitorGuardFixture.createObject(this)
        verify(fixture !== null)

        try {
            fixture.guardActive = false
            fixture.screenX = 100
            wait(230)
            verify(!fixture.remapping)
        } finally {
            fixture.destroy()
        }
    }
}
