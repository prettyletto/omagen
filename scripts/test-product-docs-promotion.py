#!/usr/bin/env python3
"""Tests for the branch-specific product README projection."""

from __future__ import annotations

import json
import subprocess
import sys
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts/promote-product-docs.py"
VERIFY_SCRIPT = ROOT / "scripts/verify-main-promotion.py"


def run(*args: str, cwd: Path) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["python3", str(SCRIPT), "--root", str(cwd), *args],
        text=True,
        capture_output=True,
        check=False,
    )


def run_verify(*args: str, cwd: Path) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["python3", str(VERIFY_SCRIPT), "--root", str(cwd), *args],
        text=True,
        capture_output=True,
        check=False,
    )


def write_ping_binary(root: Path, version: str) -> None:
    binary = root / "bin/omagen"
    binary.parent.mkdir(parents=True, exist_ok=True)
    binary.write_text(
        "#!/bin/sh\n"
        f"printf '%s\n' '{{\"ok\":true,\"version\":\"{version}\"}}'\n",
        encoding="utf-8",
    )
    binary.chmod(0o755)


def main() -> int:
    with tempfile.TemporaryDirectory(prefix="omagen-product-docs-") as temporary:
        root = Path(temporary)
        product = root / "docs/product"
        for directory in (product / "assets", product / "demos", product / "examples", product / "release-notes"):
            directory.mkdir(parents=True)
            (directory / "README.md").write_text("# Placeholder\n", encoding="utf-8")
        (root / "CONTRIBUTING.md").write_text("# Contributing\n", encoding="utf-8")
        (product / "README.md").write_text(
            "<!-- omagen-product-readme: canonical-source -->\n"
            "# Product\n\n"
            "<!-- omagen-product-source-only:start -->\n"
            "> authoring note\n"
            "<!-- omagen-product-source-only:end -->\n\n"
            "[Install](installation.md) [Asset](assets/README.md) "
            "[Contribute](../../CONTRIBUTING.md) [External](https://example.com)\n"
            "<img src=\"../../assets/examples/example.webp\" alt=\"Example\">\n",
            encoding="utf-8",
        )
        (product / "installation.md").write_text("# Install\n", encoding="utf-8")
        (root / "assets/examples").mkdir(parents=True)
        (root / "assets/examples/example.webp").write_bytes(b"example")
        (root / "README.md").write_text("# Developer README\n", encoding="utf-8")
        (root / "manifest.json").write_text('{"version":"2.0.4"}\n', encoding="utf-8")
        (root / "bar-manifest.json").write_text('{"version":"2.0.4"}\n', encoding="utf-8")
        write_ping_binary(root, "2.0.4")

        checked = run("--check-source", cwd=root)
        if checked.returncode != 0:
            print(checked.stderr, end="")
            return 1
        version_ok = run("--check-release-version", "--release-version", "v2.0.4", cwd=root)
        if version_ok.returncode != 0:
            print("matching release version was rejected", file=sys.stderr)
            print(version_ok.stderr, end="")
            return 1
        manifest_mismatch = run("--check-release-version", "--release-version", "v2.0.5", cwd=root)
        if manifest_mismatch.returncode == 0 or "manifest.json" not in manifest_mismatch.stderr:
            print("manifest version mismatch was not identified", file=sys.stderr)
            print(manifest_mismatch.stderr, end="")
            return 1
        write_ping_binary(root, "2.0.5")
        binary_mismatch = run("--check-release-version", "--release-version", "v2.0.4", cwd=root)
        if binary_mismatch.returncode == 0 or "bin/omagen" not in binary_mismatch.stderr:
            print("backend version mismatch was not identified", file=sys.stderr)
            print(binary_mismatch.stderr, end="")
            return 1
        write_ping_binary(root, "2.0.4")

        written = run("--write", cwd=root)
        if written.returncode != 0:
            print(written.stderr, end="")
            return 1
        expected = (
            "<!-- omagen-product-readme: canonical-source -->\n"
            "# Product\n\n"
            "[Install](docs/product/installation.md) [Asset](docs/product/assets/README.md) "
            "[Contribute](CONTRIBUTING.md) [External](https://example.com)\n"
            "<img src=\"assets/examples/example.webp\" alt=\"Example\">\n"
        )
        if (root / "README.md").read_text(encoding="utf-8") != expected:
            print("unexpected projected README", file=sys.stderr)
            return 1
        verified = run("--check", cwd=root)
        if verified.returncode != 0:
            print(verified.stderr, end="")
            return 1

        (root / ".github").mkdir()
        subprocess.run(["git", "init", "-q"], cwd=root, check=True)
        subprocess.run(["git", "config", "user.email", "test@example.invalid"], cwd=root, check=True)
        subprocess.run(["git", "config", "user.name", "Product Docs Test"], cwd=root, check=True)
        subprocess.run(["git", "add", "-A"], cwd=root, check=True)
        subprocess.run(["git", "commit", "-qm", "test"], cwd=root, check=True)
        source_sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
        safe_readme = b"# Preserve this file on mismatch\n"
        (root / "README.md").write_bytes(safe_readme)
        mismatch_write = run(
            "--write",
            "--source-sha",
            source_sha,
            "--release-version",
            "v2.0.5",
            cwd=root,
        )
        if mismatch_write.returncode == 0:
            print("mismatched provenance version unexpectedly succeeded", file=sys.stderr)
            return 1
        if (root / "README.md").read_bytes() != safe_readme:
            print("mismatched promotion changed README.md", file=sys.stderr)
            return 1
        if (root / ".github/release-provenance.json").exists():
            print("mismatched promotion wrote release provenance", file=sys.stderr)
            return 1

        provenance_written = run(
            "--write",
            "--source-sha",
            source_sha,
            "--release-version",
            "v2.0.4",
            cwd=root,
        )
        if provenance_written.returncode != 0:
            print(provenance_written.stderr, end="")
            return 1
        provenance = run_verify(
            "--expected-dev-sha",
            source_sha,
            "--head-sha",
            source_sha,
            cwd=root,
        )
        if provenance.returncode != 0:
            print(provenance.stderr, end="")
            return 1
        provenance_path = root / ".github/release-provenance.json"
        provenance_data = json.loads(provenance_path.read_text(encoding="utf-8"))
        provenance_data["releaseVersion"] = "v2.0.5"
        provenance_path.write_text(json.dumps(provenance_data) + "\n", encoding="utf-8")
        mismatched_provenance = run_verify(
            "--expected-dev-sha",
            source_sha,
            "--head-sha",
            source_sha,
            cwd=root,
        )
        if mismatched_provenance.returncode == 0 or "release version" not in mismatched_provenance.stderr:
            print("main verifier accepted mismatched provenance version", file=sys.stderr)
            print(mismatched_provenance.stderr, end="")
            return 1
        provenance_data["releaseVersion"] = "v2.0.4"
        provenance_path.write_text(json.dumps(provenance_data) + "\n", encoding="utf-8")
        subprocess.run(["git", "add", "README.md", ".github/release-provenance.json"], cwd=root, check=True)
        subprocess.run(["git", "commit", "-qm", "projection"], cwd=root, check=True)
        projection_sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
        result = run_verify("--expected-dev-sha", source_sha, "--head-sha", projection_sha, cwd=root)
        if result.returncode != 0:
            print(result.stderr, end="")
            return 1
        (root / "extra.txt").write_text("unreviewed\n", encoding="utf-8")
        subprocess.run(["git", "add", "extra.txt"], cwd=root, check=True)
        subprocess.run(["git", "commit", "-qm", "unexpected release change"], cwd=root, check=True)
        drift_sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
        result = run_verify("--expected-dev-sha", source_sha, "--head-sha", drift_sha, cwd=root)
        if result.returncode == 0 or "outside the generated files" not in result.stderr:
            print("main verifier accepted an unreviewed release tree", file=sys.stderr)
            return 1

        write_ping_binary(root, "2.0.5")
        mismatched_binary = run_verify(
            "--expected-dev-sha",
            source_sha,
            "--head-sha",
            source_sha,
            cwd=root,
        )
        if mismatched_binary.returncode == 0 or "bin/omagen" not in mismatched_binary.stderr:
            print("main verifier accepted mismatched backend version", file=sys.stderr)
            print(mismatched_binary.stderr, end="")
            return 1
    print("Product documentation projection tests: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
