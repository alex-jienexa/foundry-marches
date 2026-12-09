---
id: TASK-005
title: 3. Приключения
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-11-17'
updated_at: '2026-12-09'
estimate: null
parent: null
depends_on:
- TASK-004
requirement_ids:
- FM-REQ-004
files_owned:
- src/
- tests/
- docs/
- .github/workflows/ci.yml
labels:
- stage-3
- in-progress
---

# 3. Приключения

## Objective

Реализовать полный этап 3 из [дорожной карты](../../docs/development/roadmap.md), не сокращая его до каркаса.

## Scope

создание, одобрение, публикация, заявки, очередь с предложениями, сообщения Discord

## Sources and preconditions

- [FM-REQ-004](../requirements/FM-REQ-004.md), [полный раздел](../../docs/architecture/overview.md), [SQL](../../docs/database/schema.sql).
- [Нерешённые вопросы](../../docs/development/open-questions.md), [пробелы исходников](../../docs/development/source-gaps.md).
- Внешние доступы/изменения в Foundry/WebDAV и деплой требуют отдельного разрешения. Для спайка нужны тестовые Actor/мир и заметки; текущий импорт таких разрешений не даёт.
- Пути files_owned для будущего кода предварительные; перед параллельной работой разбить на дочерние задачи с непересекающимся владением файлами.

## Acceptance criteria

- [ ] Состав этапа выполнен полностью, либо оставшаяся часть явно блокирует его закрытие.
- [ ] Проверки: две параллельные заявки на последнее место: одна получает предложение; истечение переводит предложение следующему; перенос приключения не ломает периоды
- [ ] Готово, когда: сценарий B из ТЗ целиком
- [ ] API/бот/UI, миграции, тесты и документация согласованы в порядке исходного плана, где применимо.
- [ ] Открытые продуктовые решения не подменены предположениями; подтверждения записаны.

## Подтверждённые решения владельца — 2026-12-02

- До открытия регистрации мастер может предварительно закреплять обязательных персонажей. Такая заявка занимает место; игроки не видят приключение и запись до публикации.
- Уровень персонажа фиксируется при подаче заявки. Изменения уровня позже не пересчитывают состав и не меняют снимок; решение остаётся за мастером.
- Перенос и полная отмена выполняются мастером без обязательного согласия игроков.
- Отмена готовности — отдельная операция: `registration_closed` → `registration_open`, реальные и игровые даты очищаются (`NULL`), регистрация снова доступна.
- `starts_at = NULL` — допустимое «на неопределённый срок». Без даты активные заявки не получают временной диапазон `during`; фиктивная длительность не подставляется.

## Реализация

Подробности текущей модели и внутренних операций: [модель и lifecycle приключений](../../docs/database/adventure-lifecycle.md).

- 0016: защищённые переходы приключений через `transition_adventure()`, append-only `adventure_events`, GM reservations, неизменяемые снимки уровня и поддержка неизвестной даты.
- Backend: lifecycle API, GM reservation, player signup/withdraw/offer decisions, очередь и TTL expiry worker.
- Discord: player slash-команды /adventures, /adventure-apply, /adventure-mine, /adventure-withdraw, /adventure-offer; GM slash-команды /adventure-create, /adventure-manage, /adventure-edit, /adventure-announce и /adventure-reserve. Карточка мастера подсказывает следующий допустимый переход и показывает контекстные кнопки; публичный Embed-анонс позволяет игроку выбрать своего активного персонажа и записаться.
- Discord DM delivery: outbox offers are claimed with a DB lease token and acknowledged after sending. Предложения отправляются адресату в личные сообщения; предварительные GM reservations не порождают player-visible events. Stale offer events are filtered by the current expiry snapshot.

## Verification

- CI для частей C/D: run 46910972597 завершился успешно на commit 72df275d33deafed5a0d1705c024392191113e13 (backend, Compose, operations, docs, PostgreSQL 15/16/18).
- Project checks run 46922142447 passed on commit 9be0995eac96c4609daf77dec9e8dcb10aa34707.
- Project checks run 46922671018 passed on commit ad7ea7fa54b6d52405c94ba3e1c0bda4c8dac91c: backend formatting/tests/vet, Compose, operations, documentation and PostgreSQL 15/16/18.
- Final Project checks run 46923474876 passed on commit 834565d1670701efa935d477718d4ac81c10b8b0: backend formatting/tests/vet, Compose, operations, documentation and PostgreSQL 15/16/18.
- Discord integration commits: c52e5645 (commands + outbox delivery), 9be0995e (gofmt and test correction), ad7ea7fa (hide GM reservations from player lists until publication), 834565d1 (cross-user withdrawal denial test).
- PostgreSQL fixture now uses three independent users/Discord IDs to verify character ownership, cross-user offer decisions and withdrawal denial, queue promotion, correct DM recipient mapping, lease retry and pre-publication reservation visibility.
- Project checks run 48255313348 passed on commit b0929917ad64457f467cc9654d178b5aabd54bd8: backend formatting/tests/vet, Compose image build, operations, documentation, PostgreSQL 15/16/18 and isolated PostgreSQL 18 restore rehearsal.
- Final Project checks run 48256594296 passed on commit 24fdfea6bd9a83eb462a06f9b80a8ea61702c702 after adding read-only `/adventure-panel` and testing that every registered adventure command is routed to its handler.
- Manual DEV acceptance is pending. Migrations 0016–0018 have not been applied to DEV or Production; no deployment was performed.
- Discord UX follow-up implemented: state-aware GM Embed cards with only valid lifecycle buttons and next-step guidance, reopenable without mutation via `/adventure-panel`; API errors list allowed actions for current state; `/adventure-edit` supports draft-only edits; `/adventure-announce` posts a public Embed with a private active-character selector and server-validated signup.
- 2026-12-02 — GitHub Actions Project checks run `46904273877` (run 624) passed on commit `e01a3a131f97edfa5fc4a25bb4156909df3f5d72`: docs validation, Go format/tests/vet, Compose, operations, PostgreSQL 15/16/18 baseline checks, incremental migrations including 0016 and rerun, runtime grants/append-only boundary, adventure lifecycle fixture, Foundry persistence/sync integration tests and isolated PostgreSQL 18 restore rehearsal.
- Manual DEV acceptance is not performed. Migrations 0016–0018 have not been applied to DEV or Production; no deployment was performed.


## Progress log

- 2026-11-17 — Создана из полного этапа v0.3. Реализация не начата.
- 2026-12-02 — Владелец утвердил правила предварительных GM reservations, snapshot уровня, переноса/отмены и неопределённой даты. Начата совместная реализация частей A и B.
- 2026-12-02 — Project checks run 46904273877 passed; manual DEV acceptance remains pending.
- 2026-12-02 — части C/D и базовая Discord-интеграция реализованы. Slash-команды игроков/мастера, приватные DM предложений, leased outbox delivery и тесты межпользовательской изоляции добавлены. Project checks run 46923474876 прошёл на 834565d.
- 2026-12-09 — UX-улучшение приключений: карточка мастера с подсказкой следующего допустимого перехода и контекстными кнопками, подробные сообщения о допустимых действиях, редактирование черновика и публичный Embed-анонс с приватным выбором персонажа. Project checks run 48255313348 прошёл на b092991; ручная DEV-приёмка после применения миграций 0016–0018 остаётся отдельным этапом.
