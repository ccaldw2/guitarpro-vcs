from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from gpvcs.client import APIError, diff_scores, inspect_score
from gpvcs.formatters import format_diff, format_inspect


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="app", description="Guitar Pro semantic VCS CLI")
    parser.add_argument("--api-url", default=None, help="Go API base URL (default: http://127.0.0.1:8080)")
    parser.add_argument("--json", action="store_true", help="Print raw JSON response")

    sub = parser.add_subparsers(dest="command", required=True)

    p_inspect = sub.add_parser("inspect", help="Inspect a .gp file via the API")
    p_inspect.add_argument("file", type=Path, help="Path to .gp file")

    p_diff = sub.add_parser("diff", help="Diff two .gp files via the API")
    p_diff.add_argument("old_file", type=Path, help="Path to old .gp file")
    p_diff.add_argument("new_file", type=Path, help="Path to new .gp file")

    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)

    try:
        if args.command == "inspect":
            result = inspect_score(args.file, api_url=args.api_url)
            print(json.dumps(result, indent=2) if args.json else format_inspect(result))
            return 0

        if args.command == "diff":
            result = diff_scores(args.old_file, args.new_file, api_url=args.api_url)
            print(json.dumps(result, indent=2) if args.json else format_diff(result))
            return 0

    except APIError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1

    return 1


if __name__ == "__main__":
    raise SystemExit(main())