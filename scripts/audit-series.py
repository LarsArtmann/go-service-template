#!/usr/bin/env python3
"""Audit-series gate: mechanical checks over docs/review/libs/.

The 21 utilization reports are snapshots and are never rewritten, so the
series rots silently: a score that no longer matches its inventory table, a
report missing its provenance header, a typo in a verify command. This gate
replays the hand checks of the 2026-11-23 replay run:

  count        exactly 21 reports beside README.md and index.html
  headers      every report has a Consumer HEAD and an Auditor row, and its
               H1 names a utilization review
  scores       the header score equals round(100 * Sum / A) over the report's
               own Capability inventory table (Fully leveraged 1, Partially
               used 0.5, everything else 0; A = rows not Not applicable)
  index        the ranking table in index.html shows each report's header score
  verify-lint  no display-replace typo (`rg -r<flag>`) in a How to verify block
  citations    every `path:line` token whose path exists in this repo points
               inside the file. The reports are snapshots of an older HEAD, so
               a stale line number is reported as a note, never a failure;
               upstream-qualified paths are out of scope.

Exit 0 when every check passes, 1 otherwise. Pure stdlib, read-only.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SERIES = ROOT / "docs" / "review" / "libs"
EXPECTED_REPORTS = 21

STATUS_WEIGHT = {
    "fully leveraged": 1.0,
    "partially used": 0.5,
    "missed opportunity": 0.0,
    "misused": 0.0,
    "not applicable": None,
}

failures: list[str] = []


def fail(check: str, message: str) -> None:
    failures.append(f"{check}: {message}")


def cells(line: str) -> list[str]:
    return [cell.strip() for cell in line.strip().strip("|").split("|")]


def section(text: str, heading: str) -> list[str]:
    lines = text.splitlines()
    collected: list[str] = []
    inside = False
    for line in lines:
        if line.startswith("## "):
            inside = line.strip() == f"## {heading}"
            continue
        if inside:
            collected.append(line)
    return collected


def header_row(text: str, label: str) -> str | None:
    for line in text.splitlines():
        if line.startswith(f"| {label}"):
            return line
    return None


def normalized_status(cell: str) -> str | None:
    words = re.sub(r"[*_`]", "", cell).strip().lower()
    for status in STATUS_WEIGHT:
        if words.startswith(status):
            return status
    return None


def inventory_counts(text: str) -> tuple[int, float, int] | None:
    rows = [
        line for line in section(text, "Capability inventory") if line.startswith("|")
    ]
    status_column = None
    for index, line in enumerate(rows):
        row = cells(line)
        if "status" in [cell.lower() for cell in row]:
            status_column = [cell.lower() for cell in row].index("status")
            rows = rows[index + 1 :]
            break
    if status_column is None:
        return None

    applicable = 0
    total = 0.0
    unknown = 0
    for line in rows:
        row = cells(line)
        if status_column >= len(row) or set(row[status_column]) <= set("-: "):
            continue
        status = normalized_status(row[status_column])
        if status is None:
            unknown += 1
            continue
        weight = STATUS_WEIGHT[status]
        if weight is None:
            continue
        applicable += 1
        total += weight
    return applicable, total, unknown


def header_score(text: str) -> int | None:
    line = header_row(text, "Adoption score")
    if line is None:
        return None
    match = re.search(r"\|\s*(\d+)/100", line)
    return int(match.group(1)) if match else None


def check_count(reports: list[Path]) -> None:
    if len(reports) != EXPECTED_REPORTS:
        fail("count", f"{len(reports)} reports, expected {EXPECTED_REPORTS}")
    for required in ("README.md", "index.html"):
        if not (SERIES / required).exists():
            fail("count", f"{required} missing")


def check_headers(path: Path, text: str) -> None:
    first = text.splitlines()[0] if text else ""
    if not (first.startswith("# ") and "utilization review" in first.lower()):
        fail("headers", f"{path.name}: H1 is not a utilization review title: {first!r}")
    for label in ("Consumer HEAD", "Auditor"):
        row = header_row(text, label)
        if row is None or len(cells(row)) < 2 or not cells(row)[1]:
            fail("headers", f"{path.name}: missing or empty {label!r} row")


def check_score(path: Path, text: str) -> int | None:
    score = header_score(text)
    counts = inventory_counts(text)
    if score is None or counts is None:
        fail("scores", f"{path.name}: cannot read score or inventory table")
        return score
    applicable, total, unknown = counts
    if unknown:
        fail(
            "scores",
            f"{path.name}: {unknown} inventory row(s) with an unreadable Status",
        )
    if applicable == 0:
        if score != 0:
            fail("scores", f"{path.name}: A = 0 but score is {score}")
        return score
    derived = round(100 * total / applicable)
    if derived != score:
        fail(
            "scores",
            f"{path.name}: header says {score}, inventory gives {derived} (Sum {total:g} of A {applicable})",
        )
    return score


def check_index(scores: dict[str, int], index: str) -> None:
    for library, score in scores.items():
        pattern = re.compile(
            r"<td>\d+</td><td>"
            + re.escape(library)
            + r"</td>(?:(?!<tr>).)*?<td[^>]*>(\d+)</td>",
            re.DOTALL,
        )
        match = pattern.search(index)
        if match is None:
            fail("index", f"{library}: no row in the ranking table")
        elif int(match.group(1)) != score:
            fail(
                "index", f"{library}: table shows {match.group(1)}, report says {score}"
            )


def check_verify_lint(path: Path, text: str) -> None:
    for offset, line in enumerate(section(text, "How to verify")):
        if re.search(r"\brg\s+-[a-zA-Z]*r[a-zA-Z]*\b", line):
            fail(
                "verify-lint",
                f"{path.name}: display-replace flag in verify block, line {line[:80]!r}",
            )


def check_citations(path: Path, text: str) -> None:
    pattern = re.compile(r"`([\w./-]+\.[a-zA-Z0-9]+):(\d+)(?:-(\d+))?`")
    for token_path, start, end in pattern.findall(text):
        target = ROOT / token_path
        if not target.is_file():
            continue
        length = (
            len(target.read_text(encoding="utf-8", errors="replace").splitlines()) + 1
        )
        for line_number in (start, end or start):
            if not 1 <= int(line_number) <= length:
                print(
                    f"note  citations: {path.name}: `{token_path}:{line_number}` "
                    f"is outside the file today ({length - 1} lines; snapshot of an older HEAD)"
                )


def main() -> int:
    if not SERIES.is_dir():
        print(f"audit-series: {SERIES} does not exist", file=sys.stderr)
        return 1

    reports = sorted(path for path in SERIES.glob("*.md") if path.name != "README.md")
    check_count(reports)

    scores: dict[str, int] = {}
    for path in reports:
        text = path.read_text(encoding="utf-8")
        check_headers(path, text)
        score = check_score(path, text)
        if score is not None:
            scores[path.stem] = score
        check_verify_lint(path, text)
        check_citations(path, text)

    index_path = SERIES / "index.html"
    if index_path.exists():
        check_index(scores, index_path.read_text(encoding="utf-8"))

    if failures:
        for failure in failures:
            print(f"FAIL {failure}", file=sys.stderr)
        print(
            f"audit-series: {len(failures)} finding(s) over {len(reports)} report(s)",
            file=sys.stderr,
        )
        return 1

    print(f"audit-series: clean over {len(reports)} report(s)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
