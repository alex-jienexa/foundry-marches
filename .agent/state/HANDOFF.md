## Latest checkpoint — исправление Foundry → Discord для Relay 4.0.0 (2026-12-14)

- По upstream документации Relay 4.0.0 подтверждено, что ChatMessage/SSE payload не содержит поле `blind` в обычном сообщении. Старый fail-closed фильтр требовал `blind=false` и поэтому молча отбрасывал каждое событие, в котором поле отсутствовало.
- Исправление принимает отсутствие `blind` только при сохранении остальных условий: non-GM user-scoped subscription, `type=base`, `isRoll=false`, явно пустой `whisper`, непустые message/author IDs; явное `blind=true` остаётся запрещено.
- Добавлено безопасное диагностическое логирование статуса SSE, причины отклонения без текста сообщения и успешной отправки в Discord.
- Добавлен регрессионный тест на Relay 4.0 payload без `blind`; обновлены ADR-0006 и инструкция Discord bridge.
- Изменения готовятся в отдельной ветке от актуального main. Не выполнять Production deploy; требуется CI и ручная проверка владельцем после сборки образов.
- Следующий шаг: проверить Go tests/vet/formatting и CI, затем выдать владельцу commit/PR и команды DEV acceptance.

## Latest checkpoint — адаптация к upstream Foundry REST API Relay 4.0.0 (2026-12-14)

- Владелец попросил адаптировать приложение к оригинальному ThreeHats Relay 4.0.0 после merge PR #7 в `main`.
- Создана ветка `feat/relay-v4-adaptation` от main после PR #7; все изменения сведены в один коммит поверх актуального main `214c7467f0b520923287e03ed4ecc6e622024cfa`. Draft PR #8: https://github.com/alex-jienexa/foundry-marches/pull/8.
- Создана задача TASK-035 и ADR-0006; ADR-0004 отмечен как исторический для кастомного Relay.
- Backend Relay chat client передаёт `userId`; write config требует отдельного non-GM integration user и Headless GM ID.
- Discord bot использует upstream `events:subscribe` + user-bound key; кастомный `publicOnly=true` удалён. Сохранены fail-closed проверки whisper/blind/roll и подавление Headless/write-user echo.
- Chat bridge directions включаются независимо. Discord → Foundry использует `chat:write`; для него обязателен reverse-proxy guard, блокирующий все `DELETE /chat*` (405), и закрытый прямой порт Relay.
- Исправлен PingRelay: HTTP 403 на корневом пути считается достижимостью Relay, поскольку endpoint allowlist scoped key может запрещать `/`; фактические scopes проверяются через `/search` и `/get`.
- Project CI прошёл на исходном рабочем дереве commit `9b3dc5445fafc555bbd863ee54c6229419e5bce0`: Go formatting/tests/vet, Compose validation/build, documentation/operations checks и PostgreSQL 15/16/18 matrix. После сведения изменений в один commit поверх свежего main запущена повторная проверка финального head; ожидается её результат.
- После CI статус TASK-035 переведён в `review`. Нужна ручная DEV-приёмка владельцем на чистом Relay 4.0.0; Production не затрагивался.
- Никакие Relay credentials не выпускались/не использовались; pairing, deploy, Foundry writes и Production изменения не выполнялись.
- Следующий шаг владельца: развернуть upstream Relay 4.0.0 в DEV, создать scoped keys, настроить non-GM integration user и Caddy DELETE guard, затем проверить Actor/Item API, DEV `/give` и оба направления Chat bridge.

## Latest checkpoint — TASK-030–033 implementation started (2026-12-13)

- Added first code slice for negotiated Item deals: migration 0023, server-side deal/revision/line/approval/audit/outbox tables, participant-authorized Backend API, and Discord commands/cards for creating, listing, editing, approving, rejecting and cancelling offers.
- Any position edit creates a new revision; approvals are keyed by deal+revision. Offers do not reserve or mutate Foundry Items.
- GM virtual-side flow currently supports catalog/world Item offers to a player's character. Player-to-GM Item removal remains disabled until the Relay 3.4.1 POST /remove contract is verified.
- This is not completion of TASK-030–033: Actor→Actor execution, GM grant execution through the deal approval lifecycle, durable outbox claim/ack delivery to DISCORD_ADMIN_CHANNEL_ID, API/Discord tests, gofmt and full CI remain to be completed/verified.
- No Relay API calls; revoked credential remains unused. No Production changes.
- Next: verify/fix code with gofmt and CI, add operation execution and admin outbox worker, then test Discord interactions on DEV without Foundry mutation until a new credential and explicit owner approval are available.

## Latest checkpoint — PR #7: выдача из карточки и архитектура сделок (2026-12-13)

- PR Draft #7 в feat/v0.3; последние изменения: ADR-0005/FM-REQ-015 и задачи TASK-030–033.
- TASK-027: в карточку Compendium/World Item добавлена кнопка «Выдать персонажу». Она открывает modal adventure UUID + quantity, затем использует существующий ItemTargetsPath, текущий character selection flow и одноразовое подтверждение ItemGivePath. Нового Backend/Relay write path нет.
- Commit 278525a исправил gofmt; CI для этого HEAD: Backend, Documentation, Compose и Operations прошли; PostgreSQL 15/16/18 выполняются на момент checkpoint.
- TASK-030: зафиксирована серверно-авторитетная модель переговоров с revision, встречными предложениями и сбросом подтверждений. TASK-031/032/033 отдельно описывают Actor→Actor execution, виртуальную сторону Мастера с /remove gate и admin audit/outbox.
- Relay не изменяется. Ранее использованный Relay credential отозван; никаких Relay calls. Живая DEV acceptance требует нового credential и отдельного owner approval.
- Валюта, магазины и покупка/продажа за монеты исключены. TASK-028/029 не запускать.
- В текущем коде ещё не реализованы полноценные сделки TASK-030–033. Нельзя считать их завершёнными до DB/API/Discord реализации, тестов и DEV acceptance.
- Не менять Production.

## Latest checkpoint — оптимизация поиска предметов TASK-026 (2026-12-12)

- Relay `GET /search` теперь получает параметр `limit` от Backend; Backend вычисляет лимит как `page * 10 + 1`, с верхней границей 500. Поэтому первая страница запрашивает 11 результатов, вторая — 21, чтобы получить look-ahead для `has_next`, вместо прежних 500 на каждый запрос.
- Discord Item search нумерует результаты сквозным образом: `(page - 1) * page_size + index + 1`; на второй странице номера 11–20.
- Добавлены тесты лимита страницы и сквозной нумерации. Project checks run `49001652655` прошёл; владелец подтвердил ручную DEV-проверку именно оптимизации поиска.
- Изменения только в read-only Item search и отображении Discord. Реализация Discord flow TASK-027 ещё не начиналась; план уточнён в `.agent/tasks/TASK-027-item-give-to-character.md`.
- Не вызывать Relay: ранее использованный Relay credential отозван владельцем. Ни DEV, ни Production не затрагивались.
- TASK-026 остаётся `in_progress`: подтверждена проверка пагинации, но остальные пункты ручной DEV-приёмки (карточка, инвентарь, выдача/transfer, авторизация, idempotency, read-back и Party Sheet research) ещё не закрыты.

## Latest checkpoint — точная проекция заклинаний PF2e 8.7.0 (2026-12-12)

- По четырём реальным entity-result JSON из Foundry V14.361 / PF2e 8.7.0 уточнена схема Spell: время `system.time.value` (строка), традиции `system.traits.traditions`, признаки отдельно в `system.traits.value`, урон в индексированном `system.damage["0"].formula/type`, защита может быть `null` или `defense.save`, дистанция/область/цель/длительность имеют самостоятельные структуры.
- Обнаружена ошибка предыдущей реализации: она искала традиции внутри `traits.value`, поэтому не показывала реальные традиции и смешивала их с признаками.
- Исправлено извлечение традиций; добавлены урон, дистанция, область, цель и длительность; пустые традиции и `defense: null` корректно пропускаются. Добавлены тесты по реальным PF2e 8.7.0 JSON.
- CI и ручная DEV-проверка Discord карточек после коммита ещё не выполнены. Relay не вызывался; credentials не использовались.

## Latest checkpoint — TASK-027–029: аудит и декомпозиция наград (2026-12-12)

- Созданы отдельные задачи TASK-027 (выдача персонажу), TASK-028 (исследование/выдача в PF2e Party Sheet) и TASK-029 (единая панель наград приключения).
- TASK-027: базовая выдача через `/item-give`, подтверждение, idempotency, durable ledger, audit и точный Foundry read-back уже реализованы в рамках TASK-026. Не хватает запуска из карточки Item и полной ручной DEV-приёмки.
- TASK-028: Party Actor не является целью; read-only исследование на целевой DEV Foundry V14/PF2e среде не выполнено. Задача заблокирована до исследования и отдельного решения владельца.
- TASK-029: миграция 0022, журнал `/adventure-rewards` и операция выдачи уже существуют. Панель подготовки draft rewards и безопасное восстановление/retry ещё не реализованы.
- Важное уточнение безопасности: ранее одобренный Relay credential владелец отозвал. Считать старое approval историческим; не использовать отозванный ключ и не выполнять Relay запросы/выдачи до появления отдельного действующего credential и необходимого разрешения. Production не затрагивалась.
- Проверка была статическим аудитом GitHub-кода и документации. Тесты/CI и ручная DEV-приёмка в рамках этого документального разбиения не запускались.

## Следующие действия

1. Получить от владельца полный JSON одного заклинания через read-only `GET /get` с отдельным действующим ключом `entity:read`; не использовать отозванный credential.
2. Завершить TASK-027: добавить действие из карточки Item и провести DEV acceptance.
3. Выполнить read-only исследование Party Sheet для TASK-028 и получить отдельное решение до любой записи.
4. Реализовать панель подготовки наград и безопасное восстановление операций по TASK-029.

## Latest checkpoint — характеристики PF2e в карточках предметов (2026-12-12)

- В Discord Item detail добавлены типовые характеристики: оружие (удержание, урон, шаг дистанции, руны), броня (категория, КД, предел Ловкости, требование Силы, штраф навыков, руны), заклинания (стоимость сотворения, традиции, тип спасброска и basic save).
- Извлечение опирается на реальные PF2e поля из Actor fixture: `usage.value`, `damage`, `range`, `runes`, `category`, `acBonus`, `dexCap`, `strength`, `checkPenalty`; для spell используются `time.value`, `traits.value` и `defense.save`.
- Добавлены unit tests для weapon/armor/spell projections. Отсутствующие характеристики не отображаются как нулевые значения; generic metadata не пытается печатать defense map.
- Project checks run `48995069501` passed полностью на HEAD `0785d3631a8df040668391396cf035383c0d8d72`: backend Go format/tests/vet, Compose, Documentation, Operations, PostgreSQL 15/16/18.
- Ручная проверка Discord карточек на DEV ещё не выполнена. Production и Relay не затрагивались; пользовательский Relay key отозван владельцем.

## Следующий шаг

1. На DEV проверить карточки оружия, брони и заклинания на реальных Compendium/World Items, включая ranged weapon, weapon без рун, armor с property rune и spell с basic Reflex save.
2. Если структура конкретного spell/weapon отличается от подтверждённой схемы — добавить fixture и регрессионный тест; не показывать неизвестные map-значения напрямую.
3. Сохранить TASK-026 в `in_progress` до ручной DEV-приёмки.

## Latest checkpoint — TASK-026 Item/reward vertical implementation (2026-12-12)

- Work is in `feat/v0.3`. Implementation covers read-only Item search/detail, live Actor inventory lookup, GM-only reward addition through fixed Relay `POST /give`, operation ledger, audit, idempotency, read-back and Discord confirmation/history UX.
- Owner-approved DEV credential exception is recorded in ADR-0003: reuse existing `FOUNDRY_RELAY_API_KEY` with Relay `search` and broad `entity:write`; no new key/ENV. The key is consumed only by Backend API and the only enabled write route is fixed `POST /give`. This does not authorize Production.
- Migration `0022_adventure_item_rewards.sql` creates the durable ledger. Manual DEV acceptance is documented in `docs/testing/items-dev-acceptance.md`; release notes are draft only.
- Party Actor is not a selectable target. Party Sheet research and owner scope decision remain pending because no current DEV Foundry session is available in this work context.
- Code verification passed on HEAD `fd4c14351213cd46fb85d93dc063f2b04d243920`, Project checks run `48986862804`: Go format/tests/vet, Compose, docs, operations and PostgreSQL 15/16/18. The missing Discord confirmation handler and UUID v4 generator were implemented; formatting failures were corrected.
- Read-back now requires the exact requested target increase and source decrease. Actor-to-Actor transfers support a non-stackable/unstacked Item only for quantity 1; any ambiguous quantity remains `needs_review`. Regression tests cover over/under changes and fully consumed source Items.
- TASK-019 remains in_progress because Item removal is not implemented. TASK-026 remains in_progress until manual DEV acceptance, including Party Sheet research, is complete. No DEV/Production deployment or database migration was performed.

## Historical checkpoint — initial TASK-026 read-only slice (superseded)

This section records the initial search-only checkpoint. Its implementation/status claims are superseded by the latest TASK-026 checkpoint above. Item detail, Actor inventory lookup, GM reward addition, operation history and Discord confirmation UX are now implemented. The earlier hold on the DEV write credential was superseded by the owner approval recorded in ADR-0003. The current blockers are manual DEV acceptance and Party Sheet research; no Production deployment is authorized.

## Latest checkpoint — исправления Discord UX приключений по DEV-приёмке (2026-12-12)

- Владелец сообщил четыре дефекта: форматирование adventure-команд в `/help`, потеря причины из modal отмены, отсутствие доступа к заявкам из панелей, невозможность выбрать канал анонса.
- В DiscordGo v0.29.0 modal `ActionsRow`/`TextInput` декодируются в pointer-типы; прежний helper проверял только value-типы и поэтому не извлекал `reason`. Исправление учитывает оба варианта и покрыто тестом реального JSON-декодирования.
- Backend уже возвращал четыре активных состояния заявок, но Discord selector фильтровал только `queued`/`offered`. Selector расширен на `pending_confirmation`/`confirmed`; для этих состояний действия read-only согласно TASK-025, без GM override.
- `/adventure-announce` получает необязательный channel option; бот проверяет принадлежность канала серверу, тип и права. При публикации в другой канал после регистрации новой карточки старые кнопки отключаются.
- Реализация, регрессионные тесты и DEV acceptance docs собраны в доработку. Project CI прошёл полностью: push run `48962177729` и PR run `48962180809` на HEAD `0744f8575333cdf6a94f6f61694c31c57f79fc0a`; backend format/tests/vet, Compose, Operations, Documentation и PostgreSQL 15/16/18 зелёные. Ручная DEV-проверка владельцем остаётся обязательной.
- Production не затрагивалась, deployment не выполнялся.

## Latest checkpoint — исправление синхронизации Actor из Scene Token (2026-12-12)

- Relay search возвращает как канонические `Actor.<id>`, так и ссылки `Scene.<scene>.Token.<token>.Actor.<id>`. Backend нормализует обе формы к UUID world Actor, проверяет совпадение поля `id`, дедуплицирует результаты и предпочитает прямую запись Actor.
- Добавлены регрессионные тесты на оба UUID, дубликаты, приоритет канонической записи, fallback по ID, некорректные UUID/ID, пустое имя и неожиданный documentType.
- Изменения собраны одним коммитом; автоматическая проверка CI после push должна подтвердить форматирование, тесты и vet. Ручная DEV-проверка синхронизации остаётся следующим шагом.
- Foundry и Relay не изменялись; Production не затрагивалась.

## Latest checkpoint — TASK-025 и PR Stage 4–6 (2026-12-11)

- Работа ведётся в `feat/v0.3`, PR Draft #6. Текущий проверенный кодовый HEAD: `72bf5ab7d6a29def24453659e9fb495664a1b0c8`; Project checks run `48873851840` passed полностью (Go format/tests/vet, Compose, docs, operations, PostgreSQL 15/16/18, migration rerun и isolated backup restore). Ручная DEV-приёмка ещё не пройдена.
- Изучены `AGENTS.md`, `pad.yaml`, PAD protocols, роли Implementer/Integrator/Reviewer и Conventional Commit policy. В репозитории нет доступного PAD CLI/отдельного PAD-инструмента; работа ведётся через GitHub repository API. Локальный git status/log недоступен в этом сеансе, поэтому ancestry проверяется GitHub compare/PR.
- Панель API дополнена ссылкой на Discord-анонс и последними событиями; управление очередью/вместимостью и обновление исходного Embed через outbox уже присутствуют.
- Удалена slash-команда `/character-create`: обычный `/character-connect` создаёт запись автоматически. `/character-draft` оставлена как мастерский резервный сценарий.
- Миграция 0020 расширяет outbox через отдельную функцию `claim_adventure_discord_notifications_v2`; исходный контракт 0018 сохраняется для безопасного повторного прогона миграций. Тест очереди изолирует старые outbox-события от проверяемого предложения места.
- Modal переноса и подтверждения отмены/отмены готовности с обязательной причиной добавлены. CI зелёный; остаются RBAC/stale interaction review и ручная DEV-приёмка. TASK-025 находится в review, не переводить в done до выполнения всех критериев.
- В ходе удалённой работы создано несколько промежуточных коммитов из-за обнаруженных форматирующих и миграционных проблем. Не переписывать историю: PAD запрещает force-push/rebase без отдельного разрешения. Дальнейшие изменения объединять в один законченный функциональный коммит.
- Не выполнять Production deployment и не менять Production DB.

## Next actions

1. Выполнить ручную DEV-приёмку TASK-026 по `docs/testing/items-dev-acceptance.md`, включая search, card, inventory, Compendium reward, Actor transfer, authorization, idempotency, ambiguous outcome и audit.
2. На целевой DEV версии Foundry V14/PF2e исследовать Party Sheet read-only; задокументировать тип Actor и необходимость отдельного ADR/approval. Не включать Party write.
3. Продолжить TASK-015: Actor embedded Item search, cache freshness и Relay outage semantics; TASK-019: отдельное решение по Item removal.
4. Не выполнять Production deployment и не менять Production DB; сохранить Draft PR до завершения приёмки.

## Latest checkpoint — TASK-005 принят в DEV; следующий этап и расширение GM панели (2026-12-09)

- Владелец подтвердил успешную ручную DEV-приёмку приключений: создание, lifecycle-переходы, /adventure-panel, Embed-анонс и запись через приватный выбор персонажа.
- Последний проверенный кодовый checkpoint: 24fdfea6bd9a83eb462a06f9b80a8ea61702c702; Project checks run 48256594296 passed. Подтверждение относится к DEV, не к Production.
- TASK-005 переведён в done. Дополнительные кнопки мастера для состава/очереди, ручного порядка и заявок выделены в TASK-025.
- По PR #6: Stage 4 (регистрация/очередь) в основном реализован; Stage 5 API и Stage 6 Discord реализованы на базовом уровне. Остатки Stage 4/6 и полноценный UI Stage 7 остаются в плане.
- Не путать нумерацию: Stage 4 PR #6 — очередь заявок; Stage 4 основной roadmap — награды и экономика (TASK-006).

## Previous checkpoint — TASK-005 adventure Discord UX complete in code (2026-12-09)

- Branch: `feat/v0.3`; latest feature commit: `24fdfea6bd9a83eb462a06f9b80a8ea61702c702`.
- UX commit: `a33718cd39dc2d8dad4a05a23e40068940396d8f`; build/test correction: `b1838d12e3604e4fe9b181042250a91e9bf8c2df`; command test correction: `b0929917ad64457f467cc9654d178b5aabd54bd8`.
- Latest addition: `/adventure-panel adventure_id:<UUID>` opens the private GM card without mutating state. Registered adventure commands are dispatched through the same command registry and regression-tested.
- GM card is shown after adventure create/manage/edit. It explains the current state and next allowed step; buttons are restricted to valid transitions. Actions requiring a reason or schedule fields remain in `/adventure-manage`; draft fields can be changed with `/adventure-edit`.
- `/adventure-announce` publishes an Embed to the channel where invoked. While registration is open, the GM card also offers an announce button. Players click **Записаться**, receive a private selector of their own active characters, and submit through existing ownership/level/registration checks.
- API action `details` is protected by `adventures.publish` and scoped to the active campaign. Transition errors include current status and allowed actions.
- Final Project checks run `48256594296` passed on commit `24fdfea`: backend formatting/tests/vet, Compose image build, operations, documentation, PostgreSQL 15/16/18 and isolated PostgreSQL 18 restore rehearsal.
- Manual DEV acceptance remains pending. No new DB migration is required for this UX change. No deployment was performed. Use `docs/testing/adventure-dev-acceptance.md` after updating DEV API and Discord bot.

## Latest checkpoint — TASK-005 parts A/B implementation started (2026-12-02)

- Branch: `feat/v0.3`; parent checkpoint `9b84b0b4f93ae1c152fad48f09f6a12ee77a677e`.
- Owner confirmed rules for pre-publication GM reservations, immutable signup level snapshots, master-controlled reschedule/cancellation, readiness cancellation and nullable/unknown schedule.
- Current change adds migration 0016, DB lifecycle guards/history, internal adventure management endpoints and PostgreSQL/Go tests. Discord commands, player signup/queue, offer expiry and outbox are not implemented yet.
- Project checks run `46904273877` (push, run 624) passed on `e01a3a1`: documentation, Go formatting/tests/vet, Compose, operations, PostgreSQL 15/16/18 baseline and incremental migrations including 0016 rerun, runtime grants, adventure lifecycle fixture, Foundry persistence/sync integration; isolated PostgreSQL 18 restore rehearsal passed.
- Manual DEV acceptance is pending. No DEV or Production migration has been applied; no deployment performed.

## Latest checkpoint — TASK-022/TASK-023 completed (2026-12-02)

- Branch: `feat/v0.3`.
- TASK-024 functional implementation: `9fe940831cf2f7fd79298419ddd9412ae9a74650`.
- TASK-022 and TASK-023: owner confirmed all described DEV acceptance checks passed on the existing North world; the original game-clock value was restored.
- Formatting correction: `aa14116b5bb6f262e6f73415cb5f19aee918113f`.
- Migration 0015 runtime-grant correction: `deeaf6910b4dbec9e50735108171e9019c01f6ba`.
- Project checks run `46856482055` completed successfully on `deeaf691`.
- Owner applied migrations 0014–0015 in DEV and confirmed that `/campaign-create`, `/campaign-edit`, and `/calendar-edit` work. The original `/campaign`, `/calendar`, and `/calendar-set` North-world flow had already been accepted.
- First `/campaign-create` attempt exposed missing runtime SELECT on `game_worlds`. Migration 0015 grants only `SELECT(id, slug)` to `foundry_api`; lookup no longer uses unnecessary `FOR SHARE`, avoiding broader UPDATE grants.
- TASK-024 is marked `done`; registry and `current.yaml` updated. No Production deployment or mutation was performed.
- TASK-022 is marked `done`: player read state, denied player clock mutation, GM forward/backward clock set, stale expected day → HTTP 409; original clock value restored. Automated migration, DB guard/history/race and PostgreSQL 15/16/18 checks were previously green (runs `46749688823` and `46749704192`).
- TASK-023 is marked `done`: North absolute/date roundtrips, neighboring dates, state/convert/clock consistency and GM/player/stale-write behavior accepted by owner. Automated North 200-day regression, no-fallback and alternative-calendar fixture passed Project checks run `46833899687` on PostgreSQL 15/16/18.

## Repository task audit

- TASK-001, TASK-002 and TASK-021: `done`.
- TASK-024: `done` after owner DEV acceptance and CI run 46856482055.
- TASK-003, TASK-004, TASK-014 and TASK-017: `in_progress`; each retains explicit incomplete acceptance criteria.
- TASK-022 and TASK-023: `done` after owner-confirmed DEV acceptance and existing CI evidence.
- TASK-015, TASK-019 and TASK-026: `in_progress`; TASK-016: `ready`.
- TASK-005: `in_progress`; TASK-006–TASK-013 and TASK-018–TASK-020 retain their individual task-file statuses.
- Do not infer completion of a whole roadmap stage from a vertical feature. TASK-023 is a calendar engine slice, not completion of TASK-009.
- No repository-wide task status was bulk-changed: only TASK-024 had complete evidence and owner confirmation.

## Historical next actions — previous repository checkpoint (2026-12-09)

The following items belong to the earlier TASK-005 checkpoint and are retained as history, not as the current TASK-026 work queue.

1. TASK-005: adventure management UX, read-only panel and player signup announcement were implemented and CI-verified. DEV acceptance was tracked separately; no Production deployment.
2. TASK-004: finish the remaining DEV acceptance for character-connect restrictions and sync outage/recovery matrix.
3. TASK-003/TASK-014: complete RBAC route/audit review, verify Production backup schedule, off-host copy, isolated restore from a real Production archive, and host health report.
4. TASK-017/TASK-018: retain release/deployment gates; no automatic Production CD without backup/restore gate and explicit owner approval.
5. TASK-006 remains an unimplemented roadmap stage; do not label v0.3 as a complete stage release on the basis of calendar/chat work.

## Operating rules

- Keep changes on `feat/v0.3`; use minimal commits, one coherent function per commit, Conventional Commits in Russian.
- Do not rewrite history or force-push.
- Do not deploy or alter Production without explicit approval.
- User-facing DEV tests use only North; additional worlds belong in PostgreSQL CI fixtures.


## Latest checkpoint — TASK-027: выдача из карточки Item (2026-12-12)

- Уточнён канонический `.agent/tasks/TASK-027-item-give-to-character.md`; отдельный дублирующий файл не создаётся.
- По аудиту кода подтверждено: карточка строится в `showItemInfo` через `ItemDetailPath`; кнопки результатов поиска ведут в `handleItemInfoButton`. Отдельной кнопки запуска выдачи из карточки пока нет.
- Работающий API уже подключён и должен быть повторно использован: `ItemTargetsPath` → `POST /api/internal/discord/items/targets` для списка персонажей; `ItemGivePath` → `POST /api/internal/discord/items/give` для выдачи. Backend `giveAdventureItem` уже выполняет GM/adventure/Actor checks, durable ledger, idempotency, audit и точный Foundry read-back.
- План TASK-027: добавить в карточку действие «Выдать персонажу», затем Discord flow приключение → получатель → количество → сводка/подтверждение; pending state привязать к Discord user/guild и сделать одноразовым. Вызов существующего API оставить единственной точкой мутации.
- Первая версия из карточки покрывает Compendium/World Item. Actor→Actor transfer остаётся в существующей команде до отдельного UX; Party Actor остаётся в TASK-028; общая панель наград — TASK-029.
- Владелец подтвердил ручную проверку оптимизации пагинации поиска. Это закрывает именно проверку page-aware поиска, но не означает автоматическое закрытие TASK-026: остальные card/inventory/give/transfer/auth/idempotency/read-back и Party Sheet проверки по текущему acceptance остаются отдельными.
- Relay credential отозван владельцем. Не использовать его и не вызывать Relay; реальная DEV-выдача ждёт нового действующего credential и отдельного разрешения. Документирование и кодирование Discord UX/тестов могут идти без Relay. Production не затрагивать.
