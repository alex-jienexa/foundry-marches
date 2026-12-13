---
id: TASK-017
title: Automate GitHub Releases and release notes
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-11-25'
updated_at: '2026-11-29'
estimate: null
parent: null
depends_on:
- TASK-003
requirement_ids:
- FM-REQ-002
files_owned:
- .github/workflows/
- docs/release/
- CHANGELOG.md
labels:
- release
- github-actions
- conventional-commits
---

# Automate GitHub Releases and release notes

## Objective

Подготовить воспроизводимую публикацию релизов на основе обязательной политики Conventional Commits.

## Scope

- GitHub Actions workflow for tag validation and release creation.
- SemVer validation and prerelease handling.
- Release notes grouped by Conventional Commit type/scope.
- Breaking-change detection from `!` and `BREAKING CHANGE:`.
- Changelog preview/review before publication.
- Next stable target release: `v0.2.2` after adventure acceptance; optional pre-release validation tag: `v0.2.2-rc.1`.

## Excluded

Automatic Production deployment. CD is separately gated by TASK-018 and explicit owner approval.

## Acceptance criteria

- [ ] Invalid tags/versions are rejected.
- [ ] `v0.2.0-beta` is treated as prerelease, not stable.
- [ ] Release notes include user-facing feat/fix/perf and breaking changes; internal docs/chore can be omitted or grouped.
- [ ] Workflow runs on a test tag/dry-run without publishing an unintended release.
- [ ] Owner reviews generated changelog before first public release.
- [ ] No Production deploy occurs from this workflow.

## Verification

GitHub Actions dry-run and test tag; inspect generated release notes and permissions.

## Progress log

- 2026-11-25 — Created; Conventional Commits policy already exists.
- 2026-11-29 — PAD/AGENTS and commit conventions now require Russian commit descriptions/bodies and release notes. Added a Python release-note generator with Russian sections, breaking-change detection and language/format validation; added unit tests and CI checks. Updated the tag workflow with SemVer/prerelease validation, Russian release title/body and deployment-bundle attachment. Workflow dry-run/test-tag verification and owner changelog review remain pending. Production CD is not part of this workflow.


## Подготовка отдельного релиза чата — 2026-12-01

- Подготовлен draft заметок `docs/release/chat-bridge-draft.md`; SemVer намеренно не назначен, GitHub Release и tag не создавались.
- Проверен текущий `.github/workflows/publish-images.yml`: tag workflow валидирует SemVer, требует чтобы tagged commit уже входил в `main`, публикует immutable API/Bot images, формирует deployment bundle и создаёт GitHub Release в draft. Workflow не выполняет Production CD.
- На момент подготовки `feat/v0.3` опережает `main` на 252 коммита и не отстаёт от неё. Поэтому tag на текущем HEAD `feat/v0.3` не пройдёт release gate; сначала требуется согласованный merge в `main`.
- Не назначать `v0.3.0` только по факту готовности чата: этапы TASK-005 (Приключения) и TASK-006 (Награды и экономика) не реализованы. Отдельная версия для chat-only release требует решения владельца.
- Перед публикацией дополнительно проверить release notes generator на диапазоне будущего tag, workflow dry-run, migration 0010 upgrade path, deployment bundle и rollback procedure. Production deployment остаётся отдельным gate TASK-014/TASK-018.
