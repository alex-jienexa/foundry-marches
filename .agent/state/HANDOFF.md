# Текущая точка продолжения — TASK-041 / TASK-042 (2026-12-15)

## Ветка и границы

- Репозиторий: alex-jienexa/foundry-marches
- Ветка: docs/ux-improvement-plan
- Базовый main на момент аудита: 1bbe7b8b5e713afa8fecf544988ca979cbd0956a
- Последний CI для реализации: Project checks #1435 на commit 3c66fc149d5c1ae31223af6e8afd429c378853ac — success, 7/7 jobs.
- Последний CI после task-status/audit/handoff reconciliation: Project checks #1443 на commit 5b5fa97ab1226828251faf093a2cd6f172d2835c — success, 7/7 jobs.
- Сравнение с main: 108 commits ahead, 0 behind, 46 files changed.
- PR не создан, merge не выполнялся. Production, Foundry Actor data и Relay credentials не затрагивались.

## Owner status updates

- TASK-025: done — owner confirmed DEV acceptance.
- TASK-035: done — owner confirmed upstream Relay 4.0.0 DEV acceptance.
- TASK-037: done — owner reported manual /me verification without remaining issues.
- TASK-038: done — owner reported manual /say player/GM verification without remaining issues.
- TASK-040: done — owner reported manual /notifications verification without remaining issues.
- TASK-036: review — owner clarified HTTP 400 acknowledgement issue was already fixed; final live evidence still needs recording.
- TASK-043: review — independent owner review remains.

## Реализация TASK-041 — character card action hub

- Существующая карточка персонажа сохранена; добавлены действия: «Приключения», «Написать», «Сделки», «Обновить», «В кабинет».
- Инвентарь и заклинания остаются разделами карточки.
- «Написать» открывает приватную modal-форму. Сохраняется opaque flow key, а публикация проходит через тот же Backend ownership resolution и webhook path, что и /say.
- Если RP-канал не настроен, кнопка «Написать» скрыта; help также не рекламирует /say.
- «Приключения» открывает существующий каталог; opaque context key сохраняет возврат к исходной карточке на страницах и в деталях.
- «Сделки» открывает существующий per-user list; список и карточка сделки получают кнопку возврата к персонажу. Это не добавляет новых deal writes и не закрывает TASK-030–033.
- «Обновить» повторно читает актуальный CharacterDetail snapshot из Backend. Footer честно указывает, что данные — снимок последней синхронизации, не live.
- Кнопка управления/выдачи предметов из карточки скрыта до acceptance TASK-027; устаревший action отклоняется с пояснением.
- Backend остаётся авторитетом по ownership/RBAC; скрытие кнопки не заменяет authorization.

## Реализация TASK-042 — contextual /help

- /help различает незарегистрированного, зарегистрированного без персонажа, игрока и GM.
- Backend HelpStatus теперь возвращает can_manage, вычисленный по тем же role permissions / Discord role mappings, что и другие Backend authorization checks.
- GM help перечисляет доступные GM-сценарии: adventure create/panel/edit/manage/announce/reserve, character linking/lifecycle, calendar и Foundry sync.
- Player help перечисляет /me, карточку, инвентарь/заклинания, приключения, заявки, уведомления и календарь.
- Незавершённые item-give, deal-edit/execution и reward-management функции не рекламируются.
- /say скрывается, если RP channel не настроен.
- Кнопка «Открыть кабинет» ведёт в /me.

## Статусы TASK-001–043

- done: 001, 002, 005, 021, 022, 023, 024, 025, 034, 035, 037, 038, 040 (13).
- in_progress: 003, 004, 014, 015, 017, 019, 026, 027, 029, 030, 031, 032, 033, 039 (14).
- review: 036, 041, 042, 043 (4).
- ready: 016 (1).
- backlog: 006–013, 018, 020 (10).
- blocked: 028 (1).
- TASK-039 remains open: compatibility filter and several status/RBAC/stale-component edge-case criteria are not yet checked.
- TASK-041/042 remain in review until manual Discord visual and role-based acceptance.

## CI evidence

- Project checks #1443 on 5b5fa97: success, 7/7 jobs. This run includes the final task-status, audit and handoff updates.
- Project checks #1435 on 3c66fc1: success, 7/7 jobs. This run includes TASK-041/042 implementation and automated tests.
- Backend: gofmt, go test ./..., go vet ./... — success.
- Compose build — success.
- Documentation and Operations — success.
- PostgreSQL 15/16/18 — success.
- Run #1443: https://github.com/alex-jienexa/foundry-marches/actions/runs/49560051204
- Run #1435: https://github.com/alex-jienexa/foundry-marches/actions/runs/49559122453
- Earlier CI iterations caught gofmt and test expectation issues; these were corrected before #1435. Do not describe the first CI attempts as green.

## Следующие действия

1. Manual Discord review TASK-041: player and GM, 0/1/2 characters, /say modal, RP channel disabled, adventure and deal return navigation, item-write control absent.
2. Manual Discord review TASK-042: unregistered, registered-unlinked, player, GM and RP channel disabled.
3. Complete TASK-039 compatibility filter and remaining acceptance criteria.
4. Record TASK-036 live acceptance and obtain independent TASK-043 owner review.
5. Do not deploy Production, use revoked Relay credentials or perform any Foundry write outside the explicitly authorized narrow TASK-019 scope.
