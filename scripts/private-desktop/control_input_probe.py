#!/usr/bin/python3
"""Read one literal line from a controlled private Foot Wayland terminal."""

import argparse
import json
import sys
from pathlib import Path


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--evidence", required=True)
    parser.add_argument("--marker", required=True)
    args = parser.parse_args()
    observed = sys.stdin.readline().rstrip("\r\n")
    passed = observed == args.marker
    Path(args.evidence).write_text(json.dumps({
        "status": "PASS" if passed else "FAIL",
        "reason": "focused private Foot stdin observed the exact injected line" if passed else "private Foot stdin differed from expected marker",
        "marker": args.marker,
        "observed": observed,
    }, indent=2) + "\n")
    return 0 if passed else 1


if __name__ == "__main__":
    raise SystemExit(main())
