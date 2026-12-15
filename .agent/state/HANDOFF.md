# Текущая точка продолжения — UX planning (2026-12-15)

## Ветка

- Репозиторий: alex-jienexa/foundry-marches
- Ветка: docs/ux-improvement-plan (от main)
- Работа: документирование требований и задач улучшения Discord UX. Production и Foundry не затрагивались.

## Создано

- FM-REQ-016 — единые пользовательские сценарии Discord.
- TASK-037 — персональный кабинет /me.
- TASK-038 — /say как alias /character-say и автоматический выбор при ровно одном доступном персонаже.
- TASK-039 — каталог приключений и единый signup flow.
- TASK-040 — пользовательский центр уведомлений с аудитом существующего outbox.
- TASK-041 — связка существующей карточки персонажа с уже доступными действиями.
- TASK-042 — контекстное обновление /help.
- TASK-043 — сценарная UX-приёмка и улучшение процесса.
- docs/development/ux-process.md — user scenario template, UX acceptance checklist и правила статусов.

## Статусный аудит TASK-001–036

Реестр README синхронизируется с task frontmatter. Статусы не были массово закрыты или изменены без evidence. Текущая классификация:
- done: 001, 002, 005, 021, 022, 023, 024, 034.
- in_progress: 003, 004, 014, 015, 017, 019, 026, 027, 029, 030, 031, 032, 033.
- ready: 016, 018? (нет: TASK-018 frontmatter backlog), 020? (нет: TASK-020 backlog).
- backlog: 006–013, 018, 020.
- blocked: 028.
- review: 025, 035, 036.
TASK-034 имеет ограничение межпользовательской live acceptance, которое отражено в реестре, но статус frontmatter оставлен done как записано в задаче. TASK-035/036 не done: ожидают DEV/live acceptance.

## Критические границы

- Отозванный Relay credential не использовать.
- Никаких Production writes/deploy.
- Любые Foundry mutations требуют отдельного действующего credential и явного approval.
- TASK-028 не даёт разрешения на Party Actor writes.
- Не считать pending/ambiguous операции успешными.

## Следующий шаг

1. Проверить branch diff и согласовать UX план.
2. Выполнить TASK-043: внести scenario-first принцип в текущий FoundryMarches AGENTS/README/workflow/task template, затем завершить статус reconciliation.
3. Реализовывать UX задачи по одному пользовательскому сценарию; приёмка отдельно от CI.
