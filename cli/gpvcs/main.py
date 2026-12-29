from __future__ import annotations

import argparse
import json
import sys

from gpvcs.client import APIError, diff_refs, inspect_score, resolve_url
from gpvcs.formatters import format_diff, format_inspect


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="gpvcs", description="Guitar Pro semantic VCS CLI")
    parser.add_argument("--api-url", default=None, help="Go API base URL (default: http://127.0.0.1:8080)")
    parser.add_argument("--json", action="store_true", help="Print raw JSON response")

    sub = parser.add_subparsers(dest="command", required=True)

    p_inspect = sub.add_parser("inspect", help="Inspect parsed score and AST summary by blob SHA-256")
    p_inspect.add_argument("sha")

    p_diff = sub.add_parser("diff", help="Diff two branches or revisions")
    p_diff.add_argument("base")
    p_diff.add_argument("target")

    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    base_url = resolve_url(args.api_url)
    try:
      if args.command == "inspect":
         result = inspect_score(base_url, args.sha)
         print(json.dumps(result, indent=2) if args.json else format_inspect(result))
         return 0

      if args.command == "diff":
         result = diff_refs(base_url, args.base, args.target)
         print(json.dumps(result, indent=2) if args.json else format_diff(result))
         return 0

    except APIError as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1

    return 1


if __name__ == "__main__":
    raise SystemExit(main())