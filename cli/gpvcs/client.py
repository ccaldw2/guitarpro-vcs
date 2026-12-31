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


def _encode_b64(file_path: str) -> str:
    return base64.b64encode(Path(file_path).read_bytes()).decode("ascii")


def inspect_score(base_url: str, target: str, version: str = "v1") -> dict[str, Any]:
    v = version.strip("/") or "v1"
    payload = json.dumps({"base64": _encode_b64(target)}).encode("utf-8")
    return _request_json(
        "POST",
        base_url,
        f"/{v}/inspect",
        body=payload,
        content_type="application/json",
    )


def diff_refs(base_url: str, base: str, target: str, version: str = "v1") -> dict[str, Any]:
    v = version.strip("/") or "v1"
    payload = json.dumps({
        "oldBase64": _encode_b64(base),
        "newBase64": _encode_b64(target),
    }).encode("utf-8")
    return _request_json(
        "POST",
        base_url,
        f"/{v}/diff",
        body=payload,
        content_type="application/json",
    )