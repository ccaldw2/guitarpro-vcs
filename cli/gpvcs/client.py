from __future__ import annotations

import base64
import json
import os
import urllib.parse
import urllib.error
import urllib.request
from pathlib import Path
from typing import Any


class APIError(RuntimeError):
    pass


DEFAULT_API_URL = "http://127.0.0.1:8080"


def resolve_url(api_url: str | None = None) -> str:
    raw = api_url or os.environ.get("GPVCS_API_URL") or DEFAULT_API_URL
    return raw.rstrip("/")


def _request_json(
    method: str,
    base_url: str,
    path: str,
    query: dict[str, str] | None = None,
    body: bytes | None = None,
    content_type: str | None = None,
) -> Any:
    url = base_url.rstrip("/") + path
    if query:
        filtered = {k: v for k, v in query.items() if v != ""}
        if filtered:
            url += "?" + urllib.parse.urlencode(filtered)

    headers: dict[str, str] = {}
    if content_type:
        headers["Content-Type"] = content_type

    req = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            raw = resp.read().decode("utf-8")
            return json.loads(raw) if raw else {}
    except urllib.error.HTTPError as exc:
      detail = exc.read().decode("utf-8", errors="replace").strip()
      raise APIError(f"HTTP {exc.code}: {detail or exc.reason}") from exc
    except urllib.error.URLError as exc:
      raise APIError(f"connection error: {exc.reason}") from exc

def inspect_score(base_url: str, sha: str) -> dict[str, Any]:
    return _request_json("GET", base_url, "/inspect", query={"sha": sha})


def diff_refs(base_url: str, base: str, target: str) -> dict[str, Any]:
    return _request_json("GET", base_url, "/diff", query={"base": base, "target": target})