# Аудит статусов задач TASK-001–043 — 2026-12-15

## Назначение и метод

Это аудит реестра задач и доступных подтверждений, а не заявление о повторном выполнении всех DEV/Production сценариев. Сверены frontmatter всех TASK-001–043 и индекс README; acceptance criteria, progress logs, зависимости и зафиксированные owner acceptance; документация о проверках и интеграциях; актуальный main HEAD и доступные GitHub Actions runs; последние ошибки, сообщённые владельцем.

Статус frontmatter — источник истины. Код или CI сами по себе не закрывают ручную приёмку. Отсутствие свежего evidence оставляет задачу открытой. Никаких Production host, Foundry world, Relay credential или deploy операций не выполнялось.

## Сводка

| Статус | Количество | Задачи |
|---|---:|---|
| done | 8 | 001, 002, 005, 021, 022, 023, 024, 034 |
| in_progress | 14 | 003, 004, 014, 015, 017, 019, 026, 027, 029, 030, 031, 032, 033, 036 |
| review | 2 | 025, 035 |
| ready | 6 | 016, 037, 038, 039, 040, 041 |
| backlog | 11 | 006–013, 018, 020, 042 |
| blocked | 1 | 028 |
| **Всего** | **43** | |

## По каждой задаче

| Задача | Статус | Основание / условие закрытия |
|---|---|---|
| TASK-001 | done | Bootstrap и PAD контекст приняты; критерии отмечены выполненными. |
| TASK-002 | done | Relay spike принят владельцем; ограничения интеграции отслеживаются отдельно. |
| TASK-003 | in_progress | Остались полный RBAC/privileged route audit, audit coverage, Production backup/restore и monitoring verification. |
| TASK-004 | in_progress | Не завершены approval/NPC lifecycle, запретные write regression tests и end-to-end outage/recovery DEV acceptance. |
| TASK-005 | done | Базовый lifecycle приключений принят владельцем; расширенная GM панель вынесена в TASK-025. |
| TASK-006 | backlog | Полная экономика/ledger/магазины/награды не реализованы; Foundry валюты не входят в разрешённый write scope. |
| TASK-007 | backlog | Wiki/WebDAV/Obsidian/Codex сценарии и конфликтная синхронизация не приняты. |
| TASK-008 | backlog | Карта и исследование гексов не реализованы. |
| TASK-009 | backlog | Полный календарь/погода/регионы не реализованы; календарный движок не закрывает весь этап. |
| TASK-010 | backlog | Полный expedition lifecycle и припасы не реализованы. |
| TASK-011 | backlog | Фракции, репутация и территории не реализованы. |
| TASK-012 | backlog | Торговое предприятие не реализовано. |
| TASK-013 | backlog | Расширенные P2-функции остаются в roadmap backlog. |
| TASK-014 | in_progress | Runbook и backup script есть; Production schedule, isolated restore, host health report и off-host replication не подтверждены. |
| TASK-015 | in_progress | Поиск/карточка и часть API реализованы; actor item search, cache freshness/stale fallback и DEV acceptance открыты. |
| TASK-016 | ready | Scope/критерии определены; NPC webhook flow ещё не реализован. |
| TASK-017 | in_progress | Release automation частично есть; prerelease/version rejection, dry-run и owner changelog review не закрыты. |
| TASK-018 | backlog | Immutable image update/rollback и deploy gate зависят от доказанного backup/restore и отдельного owner approval. |
| TASK-019 | in_progress | DEV-only Item add работает через фиксированный путь; Item removal и полный security review не завершены. |
| TASK-020 | backlog | Idle HTTP lifecycle не является текущим активным приоритетом; задача и критерии сохранены. |
| TASK-021 | done | Обычный публичный Foundry Chat ↔ Discord bridge принят; upstream Relay 4.0.0 отдельно в TASK-035. |
| TASK-022 | done | DB clock, grants, race checks, CI и DEV GM/player acceptance подтверждены. |
| TASK-023 | done | DB-driven calendar engine, PostgreSQL CI и DEV acceptance подтверждены. |
| TASK-024 | done | Campaign/world/calendar integration, CI и новые Discord-команды приняты владельцем. |
| TASK-025 | review | Реализация и CI описаны; обязательны свежая DEV acceptance и независимый stale-interaction/RBAC review. |
| TASK-026 | in_progress | Item search/reward pipeline частично реализованы; ручная проверка последних pagination/search изменений и оставшиеся reward сценарии открыты. |
| TASK-027 | in_progress | Fixed GM item-give path и idempotency/read-back реализованы; требуется завершить task-specific DEV acceptance и подтвердить remaining criteria. |
| TASK-028 | blocked | Требуются read-only исследование Party Sheet и отдельное решение владельца; Party Actor write запрещён до такого решения. |
| TASK-029 | in_progress | Операционный журнал существует, но draft reward management, единая панель и безопасная reconciliation/recovery не завершены. |
| TASK-030 | in_progress | Переговорный UX реализован частично; полный execution flow, delivery и тестовые критерии открыты. |
| TASK-031 | in_progress | Между двумя Actor execution не подтверждён по полному контракту; нужны Relay safety, тесты и DEV verification. |
| TASK-032 | in_progress | GM deal flow и ограниченное удаление требуют завершения и подтверждения authorization/audit/recovery. |
| TASK-033 | in_progress | Административная доставка/outbox и полный аудит/тесты остаются открыты. |
| TASK-034 | done | Закрыта по явно ограниченному owner-approved single-owner acceptance. Межпользовательский live сценарий отложен до второго тестировщика и не считается проверенным. |
| TASK-035 | review | Нужна чистая DEV установка upstream Relay 4.0.0 и проверка ключей/scopes/chat contracts; Production не затрагивать. |
| TASK-036 | in_progress | По предоставленным владельцем логам 14.12 Discord interaction acknowledgement возвращал HTTP 400, из-за чего команда зависала. До исправления и повторной live acceptance сценарий не принят. |
| TASK-037 | ready | /me описан; реализация не начата. |
| TASK-038 | ready | /say alias описан; реализация не начата. Автовыбор только при ровно одном доступном персонаже. |
| TASK-039 | ready | Каталог приключений и signup flow описаны; реализация не начата. |
| TASK-040 | ready | Центр уведомлений описан; перед реализацией обязателен аудит и повторное использование существующего outbox/inbox. |
| TASK-041 | ready | Карточка персонажа описана как hub существующих действий; не дублировать доменную логику и не показывать незавершённые функции. |
| TASK-042 | backlog | /help зависит от появления и принятия сценариев TASK-037–041. |
| TASK-043 | review | Процесс, role matrix, acceptance checklist и статусный аудит добавлены; ожидаются CI текущей ветки и независимая проверка владельцем. |

## CI evidence

Последний подтверждённый Project checks run на main:
- Run: [49402805638](https://github.com/alex-jienexa/foundry-marches/actions/runs/49402805638)
- Commit: 1bbe7b8b5e713afa8fecf544988ca979cbd0956a
- Дата: 2026-12-14
- Результат: success. Backend (format/tests/vet), Compose, Documentation, Operations и PostgreSQL 15/16/18 jobs завершились успешно.

На ветке docs/ux-improvement-plan до текущего изменения workflow runs отсутствовали. Этот CI baseline не является результатом проверки текущего коммита и не подтверждает ручную DEV acceptance.

## Общие блокеры и безопасность

1. TASK-003/004/014: Production backup/restore, RBAC/audit и sync recovery требуют фактической среды и подтверждения владельца.
2. TASK-018: не включать автоматический Production deploy до backup/restore rehearsal, immutable image rollback и явного approval.
3. TASK-019/026/027/029/030–033: Foundry Item mutations только через фиксированные Backend операции с GM authorization, operation ID/idempotency, audit, timeout safety и read-back.
4. TASK-028: Party Actor не является разрешённой целью записи без отдельного решения владельца и соответствующего ADR.
5. Отозванный Relay credential не использовать. DEV exception не переносить в Production. Никаких Production writes/deploy в рамках этого аудита.

## Что именно завершено и что нет

Завершена инвентаризация всех 43 task frontmatter, сверка с README, проверка доступных progress/acceptance evidence и фиксация текущего CI baseline. Не выполнялись повторно все 43 сценария, исторические CI jobs, Production host checks или DEV/Foundry mutations. Эти ограничения являются частью результата, а не поводом считать отсутствующие проверки пройденными.

## Следующий порядок

1. Исправить TASK-036 interaction acknowledgement и пройти live Discord acceptance.
2. Получить owner review TASK-043 и текущей UX инициативы.
3. Выполнить TASK-025 и TASK-035 acceptance при доступности DEV окружения.
4. После согласования начать TASK-037, затем TASK-038 — по одному пользовательскому сценарию.
5. Держать operational/security blockers отдельно от пользовательских UX задач.
