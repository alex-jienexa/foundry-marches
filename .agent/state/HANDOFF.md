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
- TASK-042 — контекстное обновление /help (backlog до появления сценариев, которые оно описывает).
- TASK-043 — сценарная UX-приёмка и улучшение процесса.
- docs/development/ux-process.md — сценарный шаблон, UX acceptance checklist и правила статусов.
- Root AGENTS.md и workflow/task template требуют сценарного проектирования.

## Аудит статусов TASK-001–036

Статусы frontmatter проверены для всех 36 задач и отражены в таблице README. Массового изменения task frontmatter без evidence не выполнялось.

- done: 001, 002, 005, 021, 022, 023, 024, 034.
- in_progress: 003, 004, 014, 015, 017, 019, 026, 027, 029, 030, 031, 032, 033.
- ready: 016.
- backlog: 006–013, 018, 020.
- blocked: 028.
- review: 025, 035, 036.

TASK-034 оставлен done согласно frontmatter; ограничение межпользовательской live acceptance отмечено в README. TASK-025/035/036 остаются review до требуемых DEV/live acceptance. TASK-021 done — приёмка custom Relay историческая; upstream Relay 4.0.0 проверяется отдельно в TASK-035.

## Критические границы

- Отозванный Relay credential не использовать.
- Никаких Production writes/deploy.
- Любые Foundry mutations требуют отдельного действующего credential и явного approval.
- TASK-028 не даёт разрешения на Party Actor writes.
- Не считать pending/ambiguous операции успешными.

## Следующий шаг

1. Проверить branch diff и согласовать UX план.
2. Выполнить TASK-043: проверить реестр и status reconciliation по полным acceptance evidence; текущая таблица синхронизирована с frontmatter, но полный повторный прогон всех CI/DEV проверок не выполнялся.
3. Реализовывать UX задачи по одному пользовательскому сценарию; приёмка отдельно от CI.
