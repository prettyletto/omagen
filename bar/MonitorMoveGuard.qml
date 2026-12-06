import QtQuick

// Hyprland before 0.57 can leave a mapped layer surface at its old global
// position after a monitor move. Keep the old remap pulse locally and enable
// it only when the bar root positively detects a version that needs it.
Item {
    id: root

    required property var window
    property bool active: false
    property bool remapping: false
    readonly property var screen: root.window ? root.window.screen : null

    visible: false

    onActiveChanged: {
        if (root.active)
            return
        settleTimer.stop()
        root.remapping = false
    }

    Timer {
        id: settleTimer
        interval: 200
        repeat: false
        onTriggered: {
            if (root.active)
                root.remapping = true
        }
    }

    Timer {
        interval: 50
        repeat: false
        running: root.active && root.remapping
        onTriggered: root.remapping = false
    }

    Connections {
        target: root.active ? root.screen : null
        function onXChanged() { settleTimer.restart() }
        function onYChanged() { settleTimer.restart() }
    }
}
