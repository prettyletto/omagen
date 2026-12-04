#!/usr/bin/env python3
"""Validate a release version against the packaged Omagen artifacts."""

from __future__ import annotations

import json
import re
import subprocess
from pathlib import Path


RELEASE_VERSION = re.compile(r"v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?")


def validate_release_version(root: Path, release_version: str) -> str:
    """Return the normalized package version or raise a specific validation error."""
    if not RELEASE_VERSION.fullmatch(release_version):
        raise ValueError("release version must be a semantic version beginning with v")

    expected = release_version[1:]
    for relative_path in ("manifest.json", "bar-manifest.json"):
        path = root / relative_path
        try:
            manifest = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            raise ValueError(f"{relative_path}: unable to read package version: {exc}") from exc
        if not isinstance(manifest, dict):
            raise ValueError(f"{relative_path}: manifest must be a JSON object")
        actual = manifest.get("version")
        if actual != expected:
            raise ValueError(
                f"{relative_path}: version {actual!r} does not match release version {release_version!r}"
            )

    binary_path = root / "bin/omagen"
    try:
        result = subprocess.run(
            [str(binary_path), "ping"],
            check=False,
            capture_output=True,
            text=True,
        )
    except OSError as exc:
        raise ValueError(f"bin/omagen: unable to run package version probe: {exc}") from exc
    if result.returncode != 0:
        detail = result.stderr.strip() or f"exit status {result.returncode}"
        raise ValueError(f"bin/omagen: package version probe failed: {detail}")
    try:
        response = json.loads(result.stdout)
    except json.JSONDecodeError as exc:
        raise ValueError(f"bin/omagen: package version probe returned invalid JSON: {exc}") from exc
    if not isinstance(response, dict):
        raise ValueError("bin/omagen: package version probe must return a JSON object")
    actual = response.get("version")
    if actual != expected:
        raise ValueError(
            f"bin/omagen: version {actual!r} does not match release version {release_version!r}"
        )
    return expected
