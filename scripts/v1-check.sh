#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND="$ROOT/backend"
BIN="$ROOT/bin/omagen"
MANIFEST="$ROOT/manifest.json"
BAR_MANIFEST="$ROOT/bar-manifest.json"

fail() {
    printf '\nFAIL: %s\n' "$*" >&2
    exit 1
}

section() {
    printf '\n==> %s\n' "$1"
}

section "Go formatting"
unformatted="$(cd "$BACKEND" && gofmt -l .)"
if [[ -n "$unformatted" ]]; then
    printf '%s\n' "$unformatted" >&2
    fail "Go files are not formatted"
fi

section "Repository"
[[ -d "$BACKEND" ]] || fail "backend directory missing"
[[ -f "$BACKEND/go.mod" ]] || fail "backend/go.mod missing"

section "Architecture routing"
"$ROOT/scripts/architecture-check.sh"

section "Omarchy 4.6 bar startup compatibility"
python3 "$ROOT/scripts/test-omarchy-46-bar-startup.py" || fail "Omarchy 4.6 full-bar startup contract failed"
section "Private desktop runner report"
python3 -m unittest scripts.tests.test_private_desktop_release_run -v || fail "private desktop runner report tests failed"

section "Product documentation projection"
python3 "$ROOT/scripts/test-product-docs-promotion.py"
branch="$(git -C "$ROOT" branch --show-current 2>/dev/null || true)"
if [[ "$branch" == "main" || "${GITHUB_BASE_REF:-}" == "main" || "${GITHUB_REF:-}" == "refs/heads/main" ]]; then
    python3 "$ROOT/scripts/promote-product-docs.py" --check
else
    python3 "$ROOT/scripts/promote-product-docs.py" --check-source
fi

section "Go tests"
(cd "$BACKEND" && go test ./...)

section "Go race tests"
(cd "$BACKEND" && go test -race ./...)

section "Go vet"
(cd "$BACKEND" && go vet ./...)

section "Backend binary"
[[ -x "$BIN" ]] || fail "bin/omagen is missing or not executable"

section "Reproducible bundled backend"
"$ROOT/scripts/verify-bundled-backend.sh"

section "CLI smoke tests"
"$BIN" --help >/dev/null || fail "omagen --help failed"
"$BIN" help >/dev/null || fail "omagen help failed"
"$BIN" demo capabilities | python3 -m json.tool >/dev/null
"$BIN" look-feel list | python3 -m json.tool >/dev/null || fail "look-feel catalog failed"
"$ROOT/bin/omagen-studio" --help >/dev/null
"$ROOT/scripts/test-omagen-theme-set.sh" || fail "theme-set dispatch tests failed"
"$ROOT/scripts/test-install-command.sh" || fail "installer command ownership tests failed"
"$ROOT/scripts/test-install-branch.sh" || fail "branch installer provenance tests failed"
"$ROOT/scripts/test-uninstall.sh" || fail "uninstall recovery and ownership tests failed"
"$ROOT/scripts/test-lazy-studio-contract.sh" || fail "lazy Studio lifecycle contract failed"

section "Marketplace preflight"
marketplace_report="$(mktemp "${TMPDIR:-/tmp}/omagen-marketplace-report.XXXXXX.json")"
trap 'rm -f -- "$marketplace_report"' EXIT
python3 "$ROOT/scripts/marketplace-preflight.py" \
    --commit "$(git -C "$ROOT" rev-parse HEAD)" \
    --report "$marketplace_report" || fail "marketplace preflight failed"

section "Shader source/QSB provenance"
python3 "$ROOT/scripts/verify-shader-provenance.py" || fail "shader provenance check failed"

section "Fresh package validation"
"$ROOT/scripts/test-fresh-package.sh" || fail "fresh package validation failed"

capabilities="$($BIN demo capabilities)" || fail "demo capabilities failed"
OMAGEN_CAPABILITIES_JSON="$capabilities" python3 - <<'PY'
import json
import os
import sys

data = json.loads(os.environ["OMAGEN_CAPABILITIES_JSON"])
for key in ("terminal", "editor", "monitor", "file_manager"):
    if key not in data:
        raise SystemExit(f"missing capability: {key}")
if not isinstance(data["terminal"], dict):
    raise SystemExit("invalid terminal capability")
if not data["terminal"].get("command"):
    if os.environ.get("OMAGEN_HEADLESS_CI") == "1":
        print("WARNING: no terminal capability available in headless CI; resolver contract was validated", file=sys.stderr)
    else:
        raise SystemExit("no terminal capability available")
PY

section "Manifest"
[[ -f "$MANIFEST" ]] || fail "manifest.json missing"
[[ -f "$BAR_MANIFEST" ]] || fail "bar-manifest.json missing"
python3 - "$MANIFEST" "$BIN" <<'PY'
import json
import subprocess
import sys

with open(sys.argv[1], encoding="utf-8") as stream:
    manifest = json.load(stream)

if manifest.get("id") != "pretty.omagen":
    raise SystemExit(f"unexpected plugin id: {manifest.get('id')!r}")
if manifest.get("keepLoaded") is not True:
    raise SystemExit("manifest keepLoaded must be true")

binary = json.loads(subprocess.check_output([sys.argv[2], "ping"], text=True))
if manifest.get("version") != binary.get("version"):
    raise SystemExit(f"manifest version {manifest.get('version')!r} does not match binary version {binary.get('version')!r}")
PY
python3 - "$MANIFEST" "$BAR_MANIFEST" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as stream:
    overlay = json.load(stream)
with open(sys.argv[2], encoding="utf-8") as stream:
    bar = json.load(stream)

if bar.get("id") != "pretty.omagen.bar":
    raise SystemExit(f"unexpected bar plugin id: {bar.get('id')!r}")
if bar.get("version") != overlay.get("version"):
    raise SystemExit(f"bar manifest version {bar.get('version')!r} does not match overlay version {overlay.get('version')!r}")
if bar.get("kinds") != ["bar"]:
    raise SystemExit(f"bar manifest kinds must be ['bar']: {bar.get('kinds')!r}")
if bar.get("entryPoints", {}).get("bar") != "OmagenBar.qml":
    raise SystemExit("bar manifest must point at OmagenBar.qml")
PY

section "Omarchy plugin validator"
if command -v omarchy >/dev/null 2>&1; then
    omarchy plugin validate "$ROOT" || fail "omarchy plugin validate failed"
else
    printf 'WARNING: omarchy unavailable; skipping native plugin validation\n' >&2
fi

section "Required plugin files"
required=(
    "Omagen.qml"
    "OmagenBarWidget.qml"
    "OmagenBar.qml"
    "bar/MonitorMovePolicy.js"
    "bar/MonitorMoveGuard.qml"
    "NativeBarClone.qml"
    "WorkspacePresentation.qml"
    "BarModel.js"
    "manifest.json"
    "bar-manifest.json"
    "bin/omagen"
    "bin/omagen-theme-set"
    "bin/omagen-studio"
    "scripts/install-branch.sh"
    "scripts/build-backend.sh"
    "scripts/verify-bundled-backend.sh"
    "scripts/test-install-branch.sh"
    "uninstall.sh"
    "scripts/test-uninstall.sh"
    "scripts/marketplace-preflight.py"
    "scripts/test-marketplace-preflight.py"
    "scripts/promote-product-docs.py"
    "scripts/test-product-docs-promotion.py"
    "scripts/verify-main-promotion.py"
    "scripts/verify-shader-provenance.py"
    "scripts/test-fresh-package.sh"
    "docs/shader-provenance.json"
    "docs/product/README.md"
    "docs/product/README.authoring.md"
    "docs/product/assets/README.md"
    "docs/product/assets/branding/omagen-icon.png"
    "docs/product/assets/branding/omagen-wordmark.png"
    "docs/product/assets/demos/omagen-demo-v2.gif"
    "docs/product/assets/social/omagen-social-preview-v2.png"
    "docs/product/demos/README.md"
    "docs/product/examples/README.md"
    "docs/product/release-notes/README.md"
    "NOTICE.md"
    "qml/services/BackendService.qml"
    "qml/gateways/BackendCommand.qml"
    "qml/gateways/SessionGateway.qml"
    "qml/gateways/GenerationGateway.qml"
    "qml/gateways/PreviewGateway.qml"
    "qml/gateways/ApplyGateway.qml"
    "qml/gateways/DemoGateway.qml"
    "qml/gateways/LookFeelGateway.qml"
    "qml/gateways/RuntimeGateway.qml"
    "qml/gateways/ConfigurationArgs.js"
    "qml/state/SessionState.qml"
    "qml/views/SetupWindow.qml"
    "qml/views/AdvancedRuntimeSetupWindow.qml"
    "qml/views/LiveCanvasPanel.qml"
    "qml/views/ShellDemoPanel.qml"
    "qml/views/BarDemoPanel.qml"
    "qml/components/ShellLab.qml"
    "qml/components/ShellRangeField.qml"
    "qml/components/BarDockControls.qml"
    "qml/components/BarWorkspaceControls.qml"
    "qml/tests/tst_OmarchyMoveCompatibility.qml"
    "scripts/test-omarchy-46-bar-startup.py"
    "scripts/private-desktop-release-run.zsh"
    "scripts/private-desktop/run.py"
    "scripts/private-desktop/report.py"
    "scripts/private-desktop/matrix.json"
    "scripts/private-desktop/control_input_probe.py"
    "scripts/tests/test_private_desktop_release_run.py"
    "fixtures/private-desktop/readiness-control.png"
    "fixtures/private-desktop/portal-fixture.png"
    "fixtures/private-desktop/inventory.json"
)
for relative in "${required[@]}"; do
    [[ -e "$ROOT/$relative" ]] || fail "missing required file: $relative"
done

section "Demo assets"
demo_files=(
    "demo/sample.go"
    "demo/config.json"
    "demo/assets/palette.txt"
    "demo/scripts/build.sh"
)
for relative in "${demo_files[@]}"; do
    [[ -e "$ROOT/$relative" ]] || fail "missing demo asset: $relative"
done

section "No plugin symlinks"
while IFS= read -r -d '' link; do
    fail "symlink is not allowed in V1 package: ${link#$ROOT/}"
done < <(find "$ROOT" -type l -print0)

section "QML syntax"
if command -v qmllint >/dev/null 2>&1; then
    mapfile -d '' qml_files < <(find "$ROOT" -name '*.qml' -print0)
    if ((${#qml_files[@]} > 0)); then
        qmllint "${qml_files[@]}" || fail "qmllint failed"
    fi
else
    printf 'WARNING: qmllint unavailable; skipping QML lint\n' >&2
fi

printf '\nV1 automated regression gate: PASS\n'
