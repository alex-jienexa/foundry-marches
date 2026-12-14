#!/usr/bin/env python3
"""Сформировать русскоязычные заметки GitHub Release из Conventional Commits."""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

COMMIT_RE = re.compile(
    r"^(?P<type>[a-z]+)(?:\((?P<scope>[^)]+)\))?(?P<breaking>!)?: (?P<description>.+)$"
)
RUSSIAN_RE = re.compile(r"[А-Яа-яЁё]")
GROUPS = (
    ("breaking", "Несовместимые изменения"),
    ("feat", "Новые возможности"),
    ("fix", "Исправления"),
    ("perf", "Производительность"),
    ("revert", "Отмены"),
)


def git(*args: str) -> str:
    return subprocess.run(
        ["git", *args],
        check=True,
        text=True,
        encoding="utf-8",
        stdout=subprocess.PIPE,
    ).stdout.strip()


def git_raw(*args: str) -> str:
    """Return Git output without stripping control characters used as delimiters."""
    return subprocess.run(
        ["git", *args],
        check=True,
        text=True,
        encoding="utf-8",
        stdout=subprocess.PIPE,
    ).stdout


def previous_tag(tag: str) -> str | None:
    try:
        return git("describe", "--tags", "--abbrev=0", f"{tag}^")
    except subprocess.CalledProcessError:
        return None


def parse_commit_records(raw: str) -> list[tuple[str, str, str]]:
    """Parse NUL-delimited Git records while preserving empty commit bodies."""
    commits = []
    for record in raw.split("\x00"):
        # --format appends a newline after each record. Do not use str.strip():
        # it also removes the unit-separator delimiter when the body is empty.
        record = record.strip("\r\n")
        if not record:
            continue
        parts = record.split("\x1f", 2)
        if len(parts) != 3:
            sha = parts[0][:12] if parts else "<unknown>"
            raise ValueError(
                f"Не удалось разобрать сообщение коммита {sha}: "
                f"ожидались SHA, тема и тело, получено полей: {len(parts)}"
            )
        commits.append((parts[0], parts[1], parts[2]))
    return commits


def collect_commits(tag: str, previous: str | None) -> list[tuple[str, str, str]]:
    revision = f"{previous}..{tag}" if previous else tag
    raw = git_raw("log", "--no-merges", "--format=%H%x1f%s%x1f%b%x00", revision)
    return parse_commit_records(raw)


def render(tag: str, previous: str | None, commits: list[tuple[str, str, str]]) -> str:
    grouped: dict[str, list[str]] = defaultdict(list)
    other: list[str] = []
    for sha, subject, body in commits:
        match = COMMIT_RE.match(subject)
        if not match:
            # Historical and maintenance commits do not have to follow
            # Conventional Commits. Keep their subject visible in a separate
            # section instead of failing the entire release.
            other.append(f"- {subject.strip()} ({sha[:7]})")
            continue

        kind = match.group("type")
        scope = match.group("scope")
        breaking = bool(match.group("breaking")) or bool(
            re.search(r"^BREAKING CHANGE:", body, re.MULTILINE)
        )
        description = match.group("description").strip()
        # if not RUSSIAN_RE.search(description):
        #     raise ValueError(
        #         f"Описание коммита {sha[:7]} должно быть на русском языке: {subject}"
        #     )
        body_lines = []
        for body_line in body.splitlines():
            line = body_line.strip()
            if not line:
                continue
            if re.match(r"^(Refs|Closes|Fixes|Co-authored-by|Reviewed-by):", line, re.IGNORECASE):
                continue
            if line.startswith("BREAKING CHANGE:"):
                line = line.removeprefix("BREAKING CHANGE:").strip()
            if line:
                body_lines.append(line)
        # if body_lines and not RUSSIAN_RE.search(" ".join(body_lines)):
        #     raise ValueError(f"Тело коммита {sha[:7]} должно быть на русском языке")
        scope_text = f"**{scope}:** " if scope else ""
        line = f"- {scope_text}{description} ({sha[:7]})"
        if breaking:
            grouped["breaking"].append(line)
        if kind in {"feat", "fix", "perf", "revert"}:
            grouped[kind].append(line)

    lines = [f"# Релиз {tag}", ""]
    if previous:
        lines.extend([f"Изменения с версии {previous}.", ""])
    else:
        lines.extend(["Сводка изменений по истории репозитория.", ""])

    emitted = False
    for key, title in GROUPS:
        entries = grouped.get(key, [])
        if not entries:
            continue
        lines.extend([f"## {title}", "", *entries, ""])
        emitted = True
    if other:
        lines.extend(["## Прочие изменения", "", *other, ""])
        emitted = True
    if not emitted:
        lines.extend(["В этом релизе нет изменений, отображаемых в заметках.", ""])
    return "\n".join(lines).rstrip() + "\n"

def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True, help="Существующий Git tag релиза")
    parser.add_argument("--output", default="release-notes.md", help="Файл результата")
    args = parser.parse_args()

    try:
        git("rev-parse", "--verify", f"{args.tag}^{{}}")
        previous = previous_tag(args.tag)
        commits = collect_commits(args.tag, previous)
        notes = render(args.tag, previous, commits)
        Path(args.output).write_text(notes, encoding="utf-8")
    except (subprocess.CalledProcessError, OSError, ValueError) as exc:
        print(f"Ошибка генерации заметок релиза: {exc}", file=sys.stderr)
        return 1

    print(f"Заметки релиза сформированы: {args.output}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
