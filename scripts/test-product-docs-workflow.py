#!/usr/bin/env python3
"""Guard the product promotion workflow's manual PR handoff contract."""

from __future__ import annotations

import re
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = ROOT / ".github/workflows/product-docs.yml"
QUALITY = ROOT / ".github/workflows/quality.yml"
RUNBOOK = ROOT / "docs/development/release-process.md"


def main() -> int:
    workflow = WORKFLOW.read_text(encoding="utf-8")
    quality = QUALITY.read_text(encoding="utf-8")
    runbook = RUNBOOK.read_text(encoding="utf-8")
    failures: list[str] = []

    def require(condition: bool, message: str) -> None:
        if not condition:
            failures.append(message)

    permissions = re.search(r"(?m)^permissions:\n((?:[ \t]+[^\n]*\n)+)", workflow)
    require(permissions is not None, "workflow permissions block is missing")
    if permissions is not None:
        permission_lines = {
            line.strip()
            for line in permissions.group(1).splitlines()
            if line.strip()
        }
        require(
            permission_lines == {"contents: write"},
            "promotion must request only contents: write permission",
        )

    require(
        "pull-requests: write" not in workflow,
        "promotion must not request pull-requests: write",
    )
    require("gh pr create" not in workflow, "promotion must not create a PR automatically")
    require("GH_TOKEN:" not in workflow, "promotion must not pass a PR-creation token")
    require(
        "git rev-parse refs/remotes/origin/dev" in workflow
        and "python3 scripts/promote-product-docs.py --check-source" in workflow,
        "promotion must retain exact-source validation",
    )
    require(
        "default: v2.0.4" in workflow and "default: release/v2.0.4" in workflow,
        "promotion defaults must match the forward package version",
    )
    require(
        re.search(r'git push origin "HEAD:\$RELEASE_BRANCH"', workflow) is not None,
        "promotion must retain the release branch push",
    )
    version_check_index = workflow.find("--check-release-version")
    version_command_index = workflow.rfind("python3 scripts/promote-product-docs.py", 0, version_check_index)
    branch_create_index = workflow.find('git switch -c "$RELEASE_BRANCH"')
    push_index = workflow.find('git push origin "HEAD:$RELEASE_BRANCH"')
    require(
        version_command_index >= 0
        and version_check_index > version_command_index
        and branch_create_index >= 0
        and version_check_index < branch_create_index < push_index,
        "package release-version validation must finish before release-branch creation and push",
    )
    require(
        "continue-on-error:" not in workflow,
        "generation, validation, and push failures must remain hard failures",
    )

    summary_marker = 'cat >> "$GITHUB_STEP_SUMMARY" <<EOF'
    require(summary_marker in workflow, "successful run must append a handoff to GITHUB_STEP_SUMMARY")
    summary_index = workflow.find(summary_marker)
    push_index = workflow.find('git push origin "HEAD:$RELEASE_BRANCH"')
    require(
        push_index >= 0 and summary_index > push_index,
        "manual handoff must be emitted only after the branch push step",
    )
    summary = workflow[summary_index:] if summary_index >= 0 else ""
    require(
        'compare_url="${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}/compare/main...${RELEASE_BRANCH}?expand=1"'
        in workflow,
        "manual handoff must construct a direct main-to-release comparison link",
    )
    require(
        'pr_title="Promote ${RELEASE_VERSION} product snapshot to main"' in workflow,
        "manual handoff must construct a suggested PR title",
    )
    for label, snippet in (
        ("release branch", "- **Head:** ${RELEASE_BRANCH}"),
        ("full source SHA", "- **Source SHA:** ${SOURCE_SHA}"),
        ("main target", "- **Base:** main"),
        ("comparison URL in summary", "[Open the comparison](${compare_url})"),
        ("suggested title in summary", "- **Suggested title:** ${pr_title}"),
        ("review body", "## Controlled product promotion"),
        ("stable validation expectations", "stable CI verifies the recorded dev SHA"),
    ):
        require(snippet in summary, f"manual handoff must include {label}")
    if summary_index >= 0:
        handoff_start = workflow.rfind("      - name:", 0, summary_index)
        require(
            "name: Write manual PR handoff" in workflow[handoff_start:summary_index]
            and "\n      - name:" not in workflow[summary_index:],
            "the GITHUB_STEP_SUMMARY content must belong to the final handoff step",
        )

    require(
        "python3 scripts/test-product-docs-workflow.py" in quality,
        "documentation quality job must run the workflow regression check",
    )
    require(
        "manual pull request" in runbook.lower()
        and "comparison link" in runbook.lower(),
        "release guide must direct the maintainer to the summary's manual PR details",
    )
    require(
        "opens a pull request into `main`" not in runbook,
        "release guide must not claim the workflow opens the pull request",
    )

    if failures:
        for failure in failures:
            print(f"FAIL: {failure}", file=sys.stderr)
        return 1

    print("Product documentation workflow handoff tests: PASS")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
