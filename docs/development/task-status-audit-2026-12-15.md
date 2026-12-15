# Аудит статусов задач TASK-001–043 — 2026-12-15

## Назначение и метод

Это аудит реестра задач и доступных подтверждений, а не заявление о повторном выполнении всех DEV/Production сценариев. Сверены frontmatter всех TASK-001–043 и индекс README; acceptance criteria, progress logs, зависимости и зафиксированные owner acceptance; документация о проверках и интеграциях; актуальный main HEAD и доступные GitHub Actions runs; последние ошибки, сообщённые владельцем.

Статус frontmatter — источник истины. Код или CI сами по себе не закрывают ручную приёмку. Отсутствие свежего evidence оставляет задачу открытой. Никаких Production host, Foundry world, Relay credential или deploy операций не выполнялось.

## Сводка

| Статус | Количество | Задачи |
|---|---:|---|
| done | 10 | 001, 002, 005, 021, 022, 023, 024, 025, 034, 035 |
| in_progress | 17 | 003, 004, 014, 015, 017, 019, 026, 027, 029, 030, 031, 032, 033, 037, 038, 039, 040 |
| review | 4 | 036, 041, 042, 043 |
| ready | 1 | 016 |
| backlog | 10 | 006–013, 018, 020 |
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
| TASK-025 | done | Владелец подтвердил завершение DEV-приёмки 2026-12-15; Project checks #1365 прошёл все 7 jobs. |
| TASK-026 | in_progress | Item search/reward pipeline частично реализованы; ручная проверка последних pagination/search изменений и оставшиеся reward сценарии открыты. |
| TASK-027 | in_progress | Fixed GM item-give path и idempotency/read-back реализованы; требуется завершить task-specific DEV acceptance и подтвердить remaining criteria. |
| TASK-028 | blocked | Требуются read-only исследование Party Sheet и отдельное решение владельца; Party Actor write запрещён до такого решения. |
| TASK-029 | in_progress | Операционный журнал существует, но draft reward management, единая панель и безопасная reconciliation/recovery не завершены. |
| TASK-030 | in_progress | Переговорный UX реализован частично; полный execution flow, delivery и тестовые критерии открыты. |
| TASK-031 | in_progress | Между двумя Actor execution не подтверждён по полному контракту; нужны Relay safety, тесты и DEV verification. |
| TASK-032 | in_progress | GM deal flow и ограниченное удаление требуют завершения и подтверждения authorization/audit/recovery. |
| TASK-033 | in_progress | Административная доставка/outbox и полный аудит/тесты остаются открыты. |
| TASK-034 | done | Закрыта по явно ограниченному owner-approved single-owner acceptance. Межпользовательский live сценарий отложен до второго тестировщика и не считается проверенным. |
| TASK-035 | done | Владелец подтвердил завершение DEV-приёмки upstream Relay 4.0.0 2026-12-15; Project checks #1365 прошёл. Production не затрагивался. |
| TASK-036 | review | Владелец уточнил 2026-12-15, что HTTP 400 acknowledgement defect уже был исправлен. Задача ждёт записи финального live Discord acceptance в task evidence; CI #1368 зелёный; live acceptance исходного acknowledgement fix по-прежнему не записана. |
| TASK-037 | in_progress | Реализованы приватная /me projection и кнопки существующих сценариев; Project checks #1402 прошёл, DEV player/GM acceptance ожидается. |
| TASK-038 | in_progress | Реализован /say alias, строгий авто-выбор при одном Actor и явный приватный выбор при нескольких; Project checks #1368 прошёл (7/7 jobs), включая режим «Мастер»; DEV acceptance ожидается. |
| TASK-039 | in_progress | Реализованы каталог из /me и /adventures, локальная пагинация, детали/signup и GM-only мастерская через manage_list и существующую /adventure-panel; Project checks #1402 passed, ручная DEV acceptance и фильтр совместимости остаются открыты. |
| TASK-040 | in_progress | Аудированы migrations 0018–0021; добавлены migration 0027, user inbox API, /notifications, pagination/read-state. Project checks #1402 прошёл, DEV acceptance ожидается. |
| TASK-041 | review | Реализованы contextual actions (inventory/spells, adventures, /say modal, deals list, refresh, /me), opaque return context, snapshot freshness note; item-write action gated until TASK-027 acceptance. CI и manual Discord acceptance ожидаются. |
| TASK-042 | review | Реализована контекстная /help для unregistered/registered-unlinked/player/GM, Backend can_manage, /me entry button и tests; CI и ручная проверка Embed ожидаются. |
| TASK-043 | review | Процесс, role matrix, acceptance checklist и статусный аудит добавлены; Project checks #1368 прошёл, остаётся независимая проверка владельцем. |

## CI evidence

Последний подтверждённый Project checks run на ветке `docs/ux-improvement-plan`:
- Run: [49549014422](https://github.com/alex-jienexa/foundry-marches/actions/runs/49549014422) — Project checks #1402 (latest UX integration).
- Commit: `8508f65879147bad214cc86ca877a5eab05a8b85`.
- Result: success, 7/7 jobs. Backend gofmt, `go test ./...`, `go vet ./...`; Compose, Documentation, Operations and PostgreSQL 15/16/18 all success.
- Run: [49529794387](https://github.com/alex-jienexa/foundry-marches/actions/runs/49529794387) — Project checks #1368.
- Commit: `c2d867316de35c0bb399715b40706a2bf6889edb`.
- Дата: 2026-12-15.
- Результат: success, 7/7 jobs (Backend, Compose, Documentation, Operations, PostgreSQL 15/16/18).
- Backend: gofmt, `go test ./...`, `go vet ./...` — success.
- Compose: development service image build — success.
- Database matrix: migration 0027, notification SQL tests, migration re-run, integration and concurrency tests — success.
- Проверка включает новую реализацию /say с автором «Мастер».
- Owner confirmed TASK-025 and TASK-035 DEV acceptance complete; TASK-036 acknowledgement defect already fixed.

Project checks #1402 включает новую итерацию навигации, интерактивный TASK-039 каталог и GM workspace, а также исправление notification custom_id. Ручная DEV acceptance всё ещё не выполнена.

## Общие блокеры и безопасность

1. TASK-003/004/014: Production backup/restore, RBAC/audit и sync recovery требуют фактической среды и подтверждения владельца.
2. TASK-018: не включать автоматический Production deploy до backup/restore rehearsal, immutable image rollback и явного approval.
3. TASK-019/026/027/029/030–033: Foundry Item mutations только через фиксированные Backend операции с GM authorization, operation ID/idempotency, audit, timeout safety и read-back.
4. TASK-028: Party Actor не является разрешённой целью записи без отдельного решения владельца и соответствующего ADR.
5. Отозванный Relay credential не использовать. DEV exception не переносить в Production. Никаких Production writes/deploy в рамках этого аудита.

## Что именно завершено и что нет

Завершена инвентаризация всех 43 task frontmatter, сверка с README, проверка доступных progress/acceptance evidence и фиксация текущего CI baseline. Не выполнялись повторно все 43 сценария, исторические CI jobs, Production host checks или DEV/Foundry mutations. Эти ограничения являются частью результата, а не поводом считать отсутствующие проверки пройденными.

## Следующий порядок

1. Провести DEV acceptance для /me, каталога приключений TASK-039, /say (включая «Мастер») и /notifications по docs/testing/player-ux-dev-acceptance.md; завершить фильтр совместимости TASK-039.
2. Записать финальный live acceptance TASK-036 после подтверждённого исправления acknowledgement.
3. Получить независимый owner review TASK-043.
5. Сохранять operational/security blockers отдельно; не затрагивать Production или запрещённые Foundry writes.
