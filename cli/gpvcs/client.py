from __future__ import annotations

import base64
import json
import os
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
    url: str,
    body: bytes,
    content_type: str,
    timeout: float = 15.0,
) -> dict[str, Any]:
    req = urllib.request.Request(
        url,
        data=body,
        headers={"Content-Type": content_type},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req, timeout=timeout) as resp:
            payload = resp.read().decode("utf-8")
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode("utf-8", errors="replace").strip()
        raise APIError(f"HTTP {exc.code}: {detail or exc.reason}") from exc
    except urllib.error.URLError as exc:
        raise APIError(f"Failed to connect to {url}: {exc.reason}") from exc

    try:
        return json.loads(payload)
    except json.JSONDecodeError as exc:
        raise APIError(f"Invalid JSON response: {exc}") from exc


def inspect_score(gp_path: Path, api_url: str | None = None) -> dict[str, Any]:
    if not gp_path.is_file():
        raise APIError(f"File not found: {gp_path}")
    url = f"{resolve_url(api_url)}/v1/inspect"
    return _request_json(url, gp_path.read_bytes(), "application/octet-stream")


def diff_scores(old_path: Path, new_path: Path, api_url: str | None = None) -> dict[str, Any]:
    for p in (old_path, new_path):
        if not p.is_file():
            raise APIError(f"File not found: {p}")
    url = f"{resolve_url(api_url)}/v1/diff"
    encoded = json.dumps({
        "oldBase64": base64.b64encode(old_path.read_bytes()).decode("ascii"),
        "newBase64": base64.b64encode(new_path.read_bytes()).decode("ascii"),
    }).encode("utf-8")
    return _request_json(url, encoded, "application/json")