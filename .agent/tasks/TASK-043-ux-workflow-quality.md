---
id: TASK-043
title: Ввести сценарную UX-приёмку и процесс улучшения пользовательского опыта
status: review
priority: high
assignee: unassigned
created_at: '2026-12-15'
updated_at: '2026-12-15'
estimate: null
parent: null
depends_on: []
requirement_ids: [FM-REQ-016]
files_owned: [AGENTS.md, .agent/, docs/development/, docs/testing/]
labels: [process, ux, acceptance, pad]
---

# TASK-043 — Сценарная UX-приёмка и процесс

## User scenario

Владелец и агент проверяют не только отдельные команды и endpoints, но и то, что игрок или мастер может завершить реальную игровую задачу понятным, безопасным путём.

## Objective

Зафиксировать единый процесс UX discovery → scenario design → implementation → acceptance → feedback, устранить расхождения реестров задач и состояния, добавить повторяемую приёмку пользовательских сценариев.

## Scope

- Внести принцип «Одна игровая задача — один понятный пользовательский сценарий» в root AGENTS.md, .agent/README.md и docs/development/workflow.md, сослаться на PAD operating model.
- Добавить шаблон user scenario в task template: actor/role, intent, entry point, preconditions, steps/choices, confirmed outcome, feedback, failure/recovery, privacy/authorization.
- Для каждой UX-задачи иметь role matrix и edge cases: zero/one/many options, empty state, permission denied, stale interaction, integration timeout, partial failure.
- Вести UX acceptance checklist по сквозным сценариям игрока и мастера; endpoint test не считается приёмкой пользовательского сценария.
- Ввести короткий сбор обратной связи после DEV-приёмки: где пользователь остановился, что пришлось запоминать/вводить, какие ошибки непонятны. Не собирать лишние персональные данные.
- Сверить статусы всех TASK-001–043 по коду, тестам, CI и ручной приёмке; привести task frontmatter, .agent/tasks/README.md и state/current.yaml к согласованному виду.
- Удалить устаревшие next_actions и blockers, сохранив актуальные внешние и Production safety blockers.
- Определить критерии статусов: review — реализация готова к независимой проверке/приёмке; done — весь task contract met; blocked — явная внешняя зависимость; ready — scope/dependencies actionable.
- Не менять статус на done только по факту наличия реализации.

## Excluded

Массовое закрытие старых задач без evidence; изменение Foundry/Relay safety boundary, Production deploy policy или credentials; исследование с реальными игроками как обязательное условие для каждой небольшой задачи.

## Acceptance criteria

- [x] Root agent instructions require scenario-first reasoning and link PAD principle.
- [x] Task template requires a user scenario when task affects user-facing behavior.
- [x] Workflow documents UX discovery, scenario review, implementation, automated checks, DEV acceptance and feedback.
- [x] Task registry and state snapshot agree with task frontmatter and repository evidence; dated reconciliation is recorded.
- [x] Status changes cite concrete evidence or explain why a task remains open.
- [x] Repeatable checklist covers player, GM, operator, no/one/multiple choices, stale interaction, privacy and integration failure.
- [x] Documentation validation and Project CI pass on this branch (Project checks #1365, 7/7 jobs on `e6a5c9e`).
- [ ] Status reconciliation is independently reviewed by the owner.

## Progress log

- 2026-12-15 — Задача создана как процессная задача UX-инициативы.
- 2026-12-15 — Project checks #1365 завершился success (7/7 jobs) на `e6a5c9e`; независимый owner review статусов остаётся открытым.
