from __future__ import annotations

from typing import Any


def format_inspect(data: dict[str, Any]) -> str:
    score = data.get("score") or {}
    tracks = score.get("tracks") or []
    master_bars = score.get("masterBars") or []
    ast_hash = str(score.get("astHash") or "")
    blob_sha = str(data.get("blobSha256") or "")

    lines = [
        f"Title:    {score.get('title') or 'Untitled'}",
        f"AST Hash: {ast_hash[:16] if ast_hash else 'n/a'}",
        f"Blob SHA: {blob_sha[:16] if blob_sha else 'n/a'}",
        f"XML Size: {data.get('xmlBytes', 0)} bytes",
        f"Bars:     {len(master_bars)}",
        f"Tracks ({len(tracks)}):",
    ]

    for track in tracks:
        t_hash = str(track.get("trackHash") or "")[:12]
        bar_count = len(track.get("bars") or [])
        capo = track.get("capo", 0)
        capo_part = f", capo {capo}" if capo else ""
        lines.append(f"  - {track.get('name') or 'Unnamed'} ({bar_count} bars, {t_hash}{capo_part})")

    return "\n".join(lines)


def format_diff(report: dict[str, Any]) -> str:
    if not report.get("changed"):
        old_hash = str(report.get("oldAstHash") or "")[:12]
        return f"Unchanged ({old_hash})"

    old_hash = str(report.get("oldAstHash") or "")[:12]
    new_hash = str(report.get("newAstHash") or "")[:12]
    lines = [f"Changed: {old_hash} -> {new_hash}"]

    if report.get("titleChanged"):
        lines.append(f"  Title: {report.get('oldTitle')} -> {report.get('newTitle')}")

    mb_changes = report.get("masterBarChanges") or []
    if mb_changes:
        lines.append(f"  Master bars changed: {len(mb_changes)}")

    for added in report.get("addedTracks") or []:
        lines.append(f"  + Track added: {added}")

    for removed in report.get("removedTracks") or []:
        lines.append(f"  - Track removed: {removed}")

    for td in report.get("trackDiffs") or []:
        label = td.get("name") or td.get("trackKey")
        bar_diffs = td.get("barDiffs") or []

        meta = []
        if td.get("tuningChanged"):
            meta.append("tuning")
        if td.get("capoChanged"):
            meta.append("capo")
        meta_str = f" [{', '.join(meta)}]" if meta else ""

        mod = [str(b.get("barIndex", 0) + 1) for b in bar_diffs if b.get("kind") == "modified"]
        add = [str(b.get("barIndex", 0) + 1) for b in bar_diffs if b.get("kind") == "added"]
        rem = [str(b.get("barIndex", 0) + 1) for b in bar_diffs if b.get("kind") == "removed"]

        chunks = []
        if mod:
            chunks.append(f"mod bars {', '.join(mod)}")
        if add:
            chunks.append(f"+bars {', '.join(add)}")
        if rem:
            chunks.append(f"-bars {', '.join(rem)}")
        detail = f": {'; '.join(chunks)}" if chunks else ""

        lines.append(f"  ~ {label}{meta_str}{detail}")

    return "\n".join(lines)


def _get(obj: dict[str, Any], *keys: str, default: str = "") -> str:
    for k in keys:
        val = obj.get(k)
        if val is not None:
            return str(val)
    return default


def format_commit(payload: dict[str, Any], branch: str) -> str:
    rev = payload.get("revision") or {}
    score = payload.get("score") or {}
    rev_id = _get(rev, "ID", "id")
    blob = _get(score, "BlobSHA256", "blob_sha256")
    return (
        f"revision: {rev_id}\n"
        f"blob:     {blob}\n"
        f"branch:   {branch}"
    )


def format_inspect(data: dict[str, Any]) -> str:
    score = data.get("score") or {}
    tracks = score.get("tracks") or []
    master_bars = score.get("masterBars") or []
    ast_hash = str(score.get("astHash") or "")
    blob_sha = str(data.get("blobSha256") or "")

    lines = [
        f"Title:    {score.get('title') or 'Untitled'}",
        f"AST Hash: {ast_hash[:16] if ast_hash else 'n/a'}",
        f"Blob SHA: {blob_sha[:16] if blob_sha else 'n/a'}",
        f"XML Size: {data.get('xmlBytes', 0)} bytes",
        f"Bars:     {len(master_bars)}",
        f"Tracks ({len(tracks)}):",
    ]

    for track in tracks:
        t_hash = str(track.get("trackHash") or "")[:12]
        bar_count = len(track.get("bars") or [])
        capo = track.get("capo", 0)
        capo_part = f", capo {capo}" if capo else ""
        lines.append(f"  - {track.get('name') or 'Unnamed'} ({bar_count} bars, {t_hash}{capo_part})")

    return "\n".join(lines)


def format_diff(report: dict[str, Any]) -> str:
    if not report.get("changed"):
        old_hash = str(report.get("oldAstHash") or "")[:12]
        return f"Unchanged ({old_hash})"

    old_hash = str(report.get("oldAstHash") or "")[:12]
    new_hash = str(report.get("newAstHash") or "")[:12]
    lines = [f"Changed: {old_hash} -> {new_hash}"]

    if report.get("titleChanged"):
        lines.append(f"  Title: {report.get('oldTitle')} -> {report.get('newTitle')}")

    mb_changes = report.get("masterBarChanges") or []
    if mb_changes:
        lines.append(f"  Master bars changed: {len(mb_changes)}")

    for added in report.get("addedTracks") or []:
        lines.append(f"  + Track added: {added}")

    for removed in report.get("removedTracks") or []:
        lines.append(f"  - Track removed: {removed}")

    for td in report.get("trackDiffs") or []:
        label = td.get("name") or td.get("trackKey")
        bar_diffs = td.get("barDiffs") or []

        meta = []
        if td.get("tuningChanged"):
            meta.append("tuning")
        if td.get("capoChanged"):
            meta.append("capo")
        meta_str = f" [{', '.join(meta)}]" if meta else ""

        mod = [str(b.get("barIndex", 0) + 1) for b in bar_diffs if b.get("kind") == "modified"]
        add = [str(b.get("barIndex", 0) + 1) for b in bar_diffs if b.get("kind") == "added"]
        rem = [str(b.get("barIndex", 0) + 1) for b in bar_diffs if b.get("kind") == "removed"]

        chunks = []
        if mod:
            chunks.append(f"mod bars {', '.join(mod)}")
        if add:
            chunks.append(f"+bars {', '.join(add)}")
        if rem:
            chunks.append(f"-bars {', '.join(rem)}")
        detail = f": {'; '.join(chunks)}" if chunks else ""

        lines.append(f"  ~ {label}{meta_str}{detail}")

    return "\n".join(lines)


def _get(obj: dict[str, Any], *keys: str, default: str = "") -> str:
    for k in keys:
        val = obj.get(k)
        if val is not None:
            return str(val)
    return default


def format_commit(payload: dict[str, Any], branch: str) -> str:
    rev = payload.get("revision") or {}
    score = payload.get("score") or {}
    rev_id = _get(rev, "ID", "id")
    blob = _get(score, "BlobSHA256", "blob_sha256")
    return (
        f"revision: {rev_id}\n"
        f"blob:     {blob}\n"
        f"branch:   {branch}"
    )


def format_branches(branches: list[dict[str, Any]]) -> str:
    if not branches:
        return "no branches yet"
    lines = []
    for b in branches:
        name = _get(b, "Name", "name")
        head = _get(b, "HeadRevisionID", "head_revision_id")
        lines.append(f"{name:<16} {head[:12]}")
    return "\n".join(lines)


def format_log(revs: list[dict[str, Any]]) -> str:
    if not revs:
        return "no revisions found"
    lines = []
    for r in revs:
        rid = _get(r, "ID", "id")[:12]
        created = _get(r, "CreatedAt", "created_at")
        author = _get(r, "Author", "author")
        msg = _get(r, "Message", "message")
        meta = f"{rid}  {created}"
        if author:
            meta += f"  <{author}>"
        lines.append(f"{meta}  {msg}" if msg else meta)
    return "\n".join(lines)

def format_branches(branches: list[dict[str, Any]]) -> str:
    if not branches:
        return "no branches yet"
    lines = []
    for b in branches:
        name = _get(b, "Name", "name")
        head = _get(b, "HeadRevisionID", "head_revision_id")
        lines.append(f"{name:<16} {head[:12]}")
    return "\n".join(lines)


def format_log(revs: list[dict[str, Any]]) -> str:
    if not revs:
        return "no revisions found"
    lines = []
    for r in revs:
        rid = _get(r, "ID", "id")[:12]
        created = _get(r, "CreatedAt", "created_at")
        author = _get(r, "Author", "author")
        msg = _get(r, "Message", "message")
        meta = f"{rid}  {created}"
        if author:
            meta += f"  <{author}>"
        lines.append(f"{meta}  {msg}" if msg else meta)
    return "\n".join(lines)