## Latest checkpoint — TASK-024 campaign/world foundation (2026-12-02)

- Branch: feat/v0.3
- HEAD: d8c92a3bc0e2cda44d33c087ded495faf392ddfe.
- Project checks: runs 46839802283 and 46839810804 — success; Go format/tests/vet, docs, Compose, operations, migrations and campaign fixtures passed on PostgreSQL 15/16/18.
- Added forward-only migration 0012: campaigns, many-to-many campaign_worlds, exactly one default world per committed campaign, application_state singleton and protected active-campaign changes.
- Seeded «Северное Королевство» as the first active campaign using the existing primary game world as its default. No existing game_clock/calendar rows or absolute days are rewritten.
- Added campaign_tests.sql with transactional fixtures for shared worlds, multiple worlds per campaign, default-world uniqueness, authorized campaign switch and unchanged game_clock.
- Updated Compose bootstrap, CI migration/re-run chain, migration docs, calendar design, task index and TASK-024.
- This is the database foundation only. Campaign API, calendar world selection, temporal-record scoping and Discord commands remain open in TASK-024.
- No local checkout is available in this execution context; verification was performed by GitHub Actions. Migration 0012 and campaign fixture passed on PostgreSQL 15/16/18, including safe re-run. DEV and Production were not changed.
- DEV and Production were not changed.

## Next action

Run Project checks for the new commit. If migration or test errors appear, correct them in the same logical feature and rerun CI. Then implement the campaign API and active-campaign world selection in calendar state/convert/clock-set. Do not request that the owner creates another world; all multi-world coverage belongs in PostgreSQL CI fixtures.

---

## Latest verified checkpoint — TASK-023 (2026-12-02)

- Branch: feat/v0.3
- HEAD: ebc7f1be486586c330e8d56737220f34eb23f0d2
- Project checks: run 46833899687 — success across backend (gofmt, go test ./..., go vet), Compose, operations, documentation and PostgreSQL 15/16/18.
- DB integration tests load actual North calendar rules from PostgreSQL, verify 3 Снеготая 2389 года, День Отчёта, weekday and 200-day roundtrip.
- A second PostgreSQL calendar fixture verifies a 3-month calendar, leap rule, intercalary month, 3-day week, year zero, special day, genitive fallback and roundtrip.
- Version lookup before effective_from_day returns errCalendarVersionNotFound; no North fallback.
- Discord calendar convert/state/clock-set use DB-loaded calendar version snapshots. Calendar API includes is_intercalary and genitive fallback.
- TASK-023 remains in_progress only for DEV acceptance. No DEV or Production deployment was performed in this work.
- Next: deploy to DEV only when owner chooses, test /calendar/convert with North and alternate calendar, /calendar state, GM /calendar-set, player denial and stale expected day 409. Do not touch Production.

## Актуальный checkpoint — TASK-023 DB-driven calendar engine (2026-12-02)

- Рабочая ветка: feat/v0.3. Последний CI-подтверждённый HEAD до TASK-023: b2ad8d73d2ae228668df3db48e1d6d96945ef2a6; Embed-команды календаря проверены владельцем, Project checks run 551 завершился success.
- В TASK-023 добавлены чистый Go Engine с календарными правилами, leap/intercalary/special-day логикой и DB snapshot loader; calendar convert/state/clock set переключены на snapshot выбранной calendar_version.
- Статический North calendar больше не используется Discord API как fallback. North остается регрессионной fixture.
- Engine anchor трактуется как дата, соответствующая effective_from_day; версия выбирается по effective_from_day. Leap rule трактуется как year ≡ offset_years (mod every_n_years), extra_days вставляются в month_ord. Эти правила закреплены в TASK-023.
- Добавлены unit tests для North date/weekday/format, leap year, intercalary month, year zero и anchor date. Полный PostgreSQL fixture для второго календаря пока не добавлен.
- Первый CI run 46832396861 завершился failure на gofmt; форматирование исправлено. Project checks run 555 (commit c3c420b) завершился success по всем jobs: Go format/tests/vet, Compose, docs и PostgreSQL 15/16/18. Он включал North database anchor regression, но ещё не включал новый alternative-calendar PostgreSQL fixture.
- DEV не менялся в рамках TASK-023; Production не затрагивать.
- После c3c420b добавлен PostgreSQL integration fixture альтернативного календаря (3 месяца, intercalary month, 3-day week, leap rule, year zero) и CI запуск для него. CI run 46833323926 остановился на compile error (нельзя взять адрес константы effectiveFrom); исправление внесено, повторный CI ожидается. Следующий шаг: проверить CI нового HEAD, затем проверить calendar convert/state/clock set на DEV.

# Передача контекста FoundryMarches

## Дополнение — Северный календарь (2026-12-01)

- В feat/v0.3 добавлена первая доменная реализация Северного календаря: абсолютный день ↔ дата, 12 месяцев, пять дней недели, пять особых дней вне недельного цикла, отсутствие года 0, отрицательные годы и русское форматирование.
- Спецификация и будущий API для сайта: docs/development/north-calendar-design.md.
- Реализованное покрытие unit tests включает границы месяцев/особых дней, обратимость преобразований, отрицательные годы, начало каждого месяца с Первосвета, текущую дату и переполнение int64. Изолированный локальный прогон Go tests прошёл; полный backend/CI прогон в checkout репозитория не выполнялся.
- SQL ownership по игровым мирам, многомировые game_clock, таблицы особых дней/исторических отметок, seed 3 Снеготая 2389, repository и HTTP API пока не реализованы. Не считать календарную систему end-to-end готовой.
- Следующий шаг: согласовать и реализовать forward-only migration 0011 с обновлением baseline schema.sql, Compose fresh-install и PostgreSQL tests; затем repository/API. Не использовать foundry_worlds как игровую сущность мира.
- Сохранить TASK-005 зависимость от TASK-004; календарную вертикаль можно продолжать независимо, но полный lifecycle приключений не закрывать до dependency/acceptance gate.

## Состояние на 2026-11-29

Рабочая ветка: `feat/v0.3`. Она создана от актуального `main`; содержит release v0.2.1 notes, план v0.3 и текущие изменения TASK-003/004/014. Перед следующими изменениями проверить точный HEAD и SHA файлов. Не создавать PR и не выполнять merge: владелец делает это самостоятельно.

## Состояние этапов и версия

- TASK-002 / этап 0 — `done`: scopes, SSE hooks, Production Headless lifecycle + watchdog и Relay limits/usage проверены.
- TASK-003 / этап 1 — `in_progress`: Production v0.2.1 API/Bot/PostgreSQL работают; остаются полный RBAC/audit route matrix, Production backup/restore drill, host monitoring и feedback.
- TASK-004 / этап 2 — `in_progress`: read-only sync (18 Actors / 5 min), Actor/Item snapshots и explicit linking реализованы. В ветке `feat/v0.3` добавлен GM approve/reject flow с migration 0006; остаются dev/CI verification и полная durable sync retry/recovery matrix; NPC lifecycle реализован в коде.
- Production version — v0.2.1 (`sha-e5c3747`); после проверки приключений запланирован релиз v0.2.2. Полные требования v0.3: [v0.3](../../docs/development/v0.3-requirements.md). Следующий продуктовый scope — TASK-005 (приключения) и TASK-006 (награды/экономика).

## Подтверждённая конфигурация Relay

- Production API key scopes: `entity:read`, `roll:read`, `chat:read`, `user:read`, `file:read`, `sheet:read`, `clients:read`; write scopes отсутствуют. For TASK-021, Relay branch `feat/chat-send-scope` adds non-destructive `chat:send`, chat-only `chat:subscribe`, and scoped SSE privacy enforcement; it is not merged/deployed.
- SSE end-to-end работает через hooks; прикладная обработка каждого hook type должна быть раздельной.
- Headless session полноценно работает в Production и поддерживается watchdog.
- Per-key request count не ограничен; environment-configured rate limit — 300 requests/min; global limits отсутствуют. Конфигурация/usage counters записаны в Relay repository branch `fix/foundry-v14-headless-auth`.

## Действующее решение по Foundry

[ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md) принято владельцем 2026-11-25.

- Foundry — единственный источник истины для Actor sheet data и PF2e mechanics.
- Relay integration read-only.
- Приложение не пишет XP, level, coins/currency, attributes, abilities, HP, AC, skills, class, ancestry, background, ownership/permissions, Actor flags или любые произвольные Actor fields.
- Единственное исключение — GM-authorized add/remove Item на существующем Actor (equipment, abilities и другие Items). Это отдельная узкая задача TASK-019.
- Item mutation требует server-side GM authorization, stable Item identifiers, dedicated least-privilege credential, operation ID/idempotency, audit, read-after-write verification и безопасного поведения при timeout/outage.
- Generic Relay write proxy запрещён. Read credentials остаются read-only; не выдавать write scope до завершения TASK-019 security review и owner approval.
- Ручные изменения в Foundry поступают в приложение через sync; приложение не перезаписывает их.
- App-owned campaign state хранится в PostgreSQL и не даёт приложению права записи в Foundry.

## Подтверждённый Production

- Production развёрнут в `/opt/foundry-marches/`, Compose project `foundry-marches-prod`.
- Отдельные API, Discord bot и PostgreSQL 18 Alpine; новая независимая Production БД, без переноса Dev данных.
- API доступен на loopback `127.0.0.1:8081`; PostgreSQL не опубликован на host port.
- Отдельные network и volume; API/Bot/PostgreSQL имеют memory limits и container hardening.
- Образы опубликованы в GHCR с immutable tag `sha-8a69f78`.
- Discord bot подключён к production guild.
- `/integration-status`: PostgreSQL, Foundry Relay и Foundry доступны; Foundry обнаруживает 18 Actor.
- Фоновая Foundry sync включена с интервалом 5 минут.
- `GET /livez` и `GET /readyz` вернули HTTP 200 `ok`.
- Владелец подтвердил работоспособность бота; пользовательская обратная связь ещё ожидается.
- Backup script, isolated restore rehearsal, host health report and systemd timer templates added to deployment bundle. CI restore rehearsal passed on 2026-11-29; no Production schedule enabled and no restore from a Production backup claimed yet.

### Изоляция и безопасность

Не трогать существующий Compose project `jienexyz`, его PostgreSQL volume/данные, Caddy, Redis, `catalog-container` и `rosochkinsad.ru`. Не удалять volumes и не выполнять destructive DB operations. Не просить/не публиковать значения `.env.prod`, токенов и ключей. Не менять firewall или Caddy без отдельного запроса.

Сервер Ubuntu 24.04, 1 vCPU, около 1.9 GiB RAM и 19 GiB root disk; свободное место после установки образов было около 4.7 GB. Наблюдать RAM/OOM и диск.

## Актуальные задачи

**Совместный активный фокус: TASK-003 + TASK-014.** Они выполняются как единый operational hardening workstream, сохраняя раздельные acceptance criteria.

Индекс: [tasks](../tasks/README.md); дорожная карта: [roadmap](../../docs/development/roadmap.md).

1. **TASK-003 + TASK-014 — foundation and Production operations:** review CI result; deploy migration 0005 only after backup; verify current backup schedule; copy backup off-host; run isolated restore rehearsal if disk allows; execute health report; complete RBAC/audit route matrix.
2. **TASK-005 — Adventures / stage 3:** full adventure lifecycle, applications, capacity and waitlist.
3. **TASK-006 — Rewards & economy / stage 4:** app-owned ledger, rewards, shops, treasure budgets and safe fulfillment.
4. **TASK-015 — Foundry Item search:** read-only Actor/Compendium search.
5. **TASK-016 — NPC Discord webhooks:** GM-only, dynamic NPC name/avatar, channel allow-list, secure credentials and audit.
6. **TASK-017 — Release automation:** GitHub Actions Release, SemVer validation and Conventional Commit release notes.
7. **TASK-020 — Idle HTTP connections:** preventive Bot → API keep-alive lifecycle improvement; low priority, not a production incident.
8. **TASK-021 — Foundry Chat ↔ Discord:** оба направления обычного публичного текста реализованы; Relay scoped image опубликован. Остались main-app CI после gofmt и ручная DEV privacy/author acceptance. Dice и Item cards остаются deferred.
9. **TASK-004 — Characters/Foundry:** finish approval/rejection, ownership confirmation, slots, NPC lifecycle and sync retry/recovery.
10. **TASK-018 — Deployment gate:** immutable image update, health checks and rollback. Automatic CD stays disabled until gates pass and owner explicitly approves.
11. **TASK-019 — GM Item add/remove:** sole Foundry write exception, only after security review and narrow adapter design.

Continue full product stages 3–11; vertical tasks do not replace stage acceptance.

## Engineering process

- Conventional Commits 1.0.0 is mandatory; see `.agent/context/COMMIT_CONVENTIONS.md`. Commit descriptions/bodies and release notes are Russian; type/scope syntax remains standard English.
- No PR/merge unless explicitly requested.
- Do not claim tests/build/CI passed without actual output or confirmed CI.
- Work only in `src/` for application code; docs and PAD remain outside `src/`.
- Before GitHub edits, verify branch HEAD and fetch current file SHA. Use separate Conventional Commit per file update per current project workflow.

## Known implementation constraints

- Preserve raw Actor snapshots, unknown fields, nulls and empty objects.
- Distinguish real `Actor.items[]` from Compendium references in `system.items`.
- Never use localized Item names as identifiers; use IDs, slugs, UUID and compendiumSource.
- Do not execute arbitrary PF2e Rule Elements.
- Do not create Actors automatically or infer ownership.
- Do not use Foundry sync token as user authentication.
- Never enable generic Relay write scopes or expose write credential to players.
- Never disturb unrelated host services or Production volumes.


## EOF observation — 2026-11-29

Bot → API integration-status вернул EOF один раз около 14:00 local time; за следующие 25 минут ошибка не повторилась и приложение продолжало работать. Не считать блокирующим production bug и не выполнять hotfix/restart. Возможное совпадение Bot health interval 60s и API IdleTimeout 60s остаётся гипотезой. Профилактика вынесена в TASK-020 для v0.3.

## TASK-003 + TASK-014 implementation — 2026-11-29

Repository-only changes in feat/conventional-commits:
- Added audited /role-revoke and /role-unmap Discord commands; server-side settings.manage check and role allow-list permit only player/gm.
- Added migration 0005_runtime_privilege_hardening.sql to remove legacy broad DML grants from foundry_api while retaining narrow column-level Foundry snapshot/inventory sync and Actor-link writes plus append-only audit access. Fresh Compose bootstrap also no longer grants broad DML.
- Added SQL privilege-boundary assertions and CI migration/re-run checks.
- Hardened backup artifact permissions/checksum; added isolated disposable PostgreSQL restore rehearsal, disk-space guard, host resource/container/API/OOM report and systemd backup service/timer templates.
- Deployment bundle now includes the new migration, scripts and unit files; production runbook documents installation and verification.

Pending human/host verification:
- GitHub Actions CI passed on commit 7045e57f: docs integrity, Go formatting/tests/vet, Compose validation, PostgreSQL 15/16/18 migrations/privileges, ShellCheck and isolated PostgreSQL 18 restore rehearsal.
- Apply migration 0005 to existing Production DB only after a fresh verified backup and approved deployment.
- Confirm whether cron/systemd backup schedule already exists before enabling the supplied timer; configure off-host copy.
- Verify Production backup/restore from a real Production archive and run the health report on server after checking available disk space.
- Complete full authorization and audit test matrix; TASK-003 and TASK-014 remain in_progress.

## Актуализация feat/v0.3 — 2026-11-29

- Добавлены `docs/release/v0.2.1.md` и `docs/development/v0.3-implementation-plan.md`.
- Обновлены `pad.yaml`, `AGENTS.md` и правила коммитов: русский — основной язык проекта; описания/тела коммитов и заметки релизов должны быть русскими.
- Добавлены `scripts/generate-release-notes.py`, тесты и CI checks; release workflow формирует русскоязычный draft release и отклоняет англоязычные пользовательские feat/fix/perf/revert descriptions.
- Исправлен backup script: по умолчанию явно использует Compose project `foundry-marches-prod`.
- Добавлен self-connect GM review flow: pending approval, approve/reject buttons, permission `characters.approve`, transaction locks, status history, append-only audit и сохранённое идемпотентное решение.
- Добавлен NPC lifecycle: `/character-npc` и `/character-restore`, optional Wiki page association, GM permission `characters.retire`, ownership transfer history, slot limit and expedition/signup guards; Foundry Actor не изменяется.
- Добавлена migration `0006_character_review.sql`; UPDATE права `foundry_api` на `character_link_actions` ограничены lifecycle/review колонками. Compose init и CI sequence обновлены.
- Документация Discord/operations и task records обновлены. Последние изменения ветки ещё не подтверждены CI или локальным Go/PostgreSQL/Discord dev run. Не развёртывать в Production.
- Production TASK-014 ещё требует проверки расписания, включения timer только при необходимости, off-host copy, restore из реального Production backup и health report.


## GM character-connect undo и конкурентность — 2026-11-30

Ветка `feat/v0.3`, проверенный кодовый commit `dfb8bf1e706aa15cbf52821ef73402d1d0610d74` (CI run [46317521025](https://github.com/alex-jienexa/foundry-marches/actions/runs/46317521025), success).

- Migration `0009_character_connect_undo_transition.sql` разрешает `character: active → draft` только если транзакция установила `app.character_link_undo=on` и точный audit reason GM undo. Общий `state_transitions` baseline не расширялся и остаётся неизменным.
- `undoCharacterConnect` устанавливает transaction-local undo context. PostgreSQL ошибки open signups и active expedition возвращают отдельные HTTP 409; прочие ошибки логируются с SQLSTATE и возвращают HTTP 500 вместо ложного сообщения об активной заявке/экспедиции.
- `UnlinkActor` теперь блокирует Character, затем Foundry Actor и перепроверяет связь после получения второй блокировки.
- Старые Discord-карточки с undo после rejection получают `already_rejected`; бот удаляет устаревшие компоненты. Кнопки также удаляются для `already_undone`. Добавлены unit tests.
- `tests/database/character_connect_race_tests.sh` выполняет реальные параллельные psql-сессии после миграций 0002–0009: проверяет ограниченный переход, конкуренцию reconnect с idempotent GM review, повторное подключение и отсутствие повторной активной заявки/связи/deadlock. CI прогоняет это на PostgreSQL 15, 16 и 18.
- CI success: backend gofmt/go test/go vet, docs integrity/generated projections, Compose, SQL baseline checks, migrations/re-run, database race tests, persistence/sync integration tests; backup restore rehearsal на PG18 также прошёл.
- Ручная DEV guild / Foundry приёмка ещё не выполнена. Не развёртывать в Production до ручной DEV проверки и отдельного решения владельца. Порядок ручной приёмки описан в `docs/verification.md`.



## Ручная приёмка character-connect и Foundry Chat bridge — 2026-11-30

- Владелец выполнил ручную DEV guild / Foundry приёмку полного сценария character-connect: первая заявка → reject → повторное подключение того же Actor без дубликата → approve → GM undo. После каждого шага сверялись Discord audit card и /characters. Результат PASS; см. docs/verification.md.
- После approve/reject заголовок Discord audit card теперь меняется с «Новая заявка на персонажа» на «Заявка одобрена» или «Заявка отклонена». Это косметическое изменение; отдельная ручная проверка не запрашивалась и не заявляется.
- В TASK-021 уточнён scope: только обычный публичный текст в первом релизе, двусторонняя связь через выделенный DISCORD_CHAT_CHANNEL_ID, /chat только в этом канале, сообщения в Foundry создаются от Headless Puffy с явной подписью Discord-автора.
- Для Foundry → Discord обязательна fail-closed проверка публичности по реальному ChatMessage payload. Headless visibility не является разрешением на публикацию; whisper, blind, GM-only и неизвестные типы блокируются.
- Dice roll forwarding, dice execution из Discord и Foundry Item/spell/action cards отложены до отдельных payload/privacy/security checks.
- Добавлен proposed ADR-0004. Важный блокер outbound: подтвердить конкретный Relay ChatMessage create endpoint/payload/scope и возможность фиксированного автора Puffy. chat:read не означает chat:write. Общий Relay read credential остаётся read-only; отдельная write capability не разрешена до согласования ADR и security review.
- Никакая Foundry Chat write operation, production configuration или deployment этими документационными фиксациями не выполнялись.



## TASK-021 — Foundry Chat ↔ Discord: обновление 2026-11-30

- В основном репозитории feat/v0.3 реализованы оба направления: Discord Gateway MessageCreate → backend → Relay POST /chat и Relay player-scoped SSE GET /chat/subscribe → Discord.
- Discord ingress ограничен точными DISCORD_GUILD_ID и DISCORD_CHAT_CHANNEL_ID; игнорируются bots, webhooks, system/attachment-only messages. Backend повторно валидирует guild/channel и форматирует текст безопасно.
- Для Discord → Foundry используется отдельный FOUNDRY_RELAY_CHAT_API_KEY со scope chat:send; запрос создаёт только public OOC ChatMessage (chatType=0, whisper=[]), без пользовательского выбора Foundry author/speaker/type. Таблица discord_chat_bridge_messages хранит message ID и состояние доставки, не текст; POST не ретраится автоматически после ambiguous timeout.
- Для Foundry → Discord используется отдельный Relay key только со scope chat:subscribe, ограниченный одним clientId и обычным non-GM scopedUserId; этот же userId передаётся явно. SSE consumer fail-closed блокирует неизвестные/неполные/private события, rolls, non-empty whisper, blind=true, Puffy echo и Item links/cards; есть reconnect и bounded deduplication.
- Relay deployment source: branch deploy/v14-headless-scoped, commit 4e14995e183ea64c4e008469d7384a415dd2ece2. CI run [46495391283](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/actions/runs/46495391283) success: go test ./... + Docker build/publish. Immutable image: ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-4e14995e183ea64c4e008469d7384a415dd2ece2. Включает chat:send (POST-only), chat:subscribe (SSE-only), client/user-scoped SSE privacy enforcement и browserStartMu fix для сериализации shared Chrome startup.
- Не использовать chat:write: он также разрешает DELETE /chat/:messageId и DELETE /chat (flush). Общий Relay read key остаётся read-only.
- Основной repo CI run [46406083971](https://github.com/alex-jienexa/foundry-marches/actions/runs/46406083971) на HEAD facc236 завершился failure на gofmt в chat_bridge.go, chat_stream_test.go и main.go; остальные jobs прошли. Внесены только gofmt alignment fixes commits 0c41bdf8, 41ca353f, e8f95baf. Полный Project checks [46498255785](https://github.com/alex-jienexa/foundry-marches/actions/runs/46498255785) на e8f95baf завершился success: gofmt, go test ./..., go vet ./..., Compose, docs, operations и PostgreSQL 15/16/18 jobs прошли.
- Ручная DEV acceptance самого моста не подтверждена. Требуется проверить: author Puffy и public OOC payload; non-GM source-side filtering whisper/blind/GM-only; allow-list; duplicate/reconnect/no-echo; ambiguous timeout/no retry; Relay outage/recovery. TASK-021 остаётся in_progress до прохождения этих проверок.
- Подробный отчёт: docs/verification/relay-scoped-chat-bridge-2026-11-30.md. ADR-0004 принят как архитектурное решение с указанными DEV gates.


## TASK-021 — уточнение моста Discord ↔ Foundry — 2026-11-30

- Повторно проверен актуальный код обеих сторон на `feat/v0.3`: Discord Gateway → защищённый backend endpoint → отдельный Relay `chat:send` ChatClient; Relay `chat:subscribe` SSE → Discord. Базовая реализация уже находилась в ветке.
- Усилено экранирование Discord Markdown в Foundry → Discord: дополнительно экранируются квадратные/круглые скобки, заголовки, цитаты и маркеры списков, чтобы текст не превращался в активные Markdown-ссылки/структурную разметку. `AllowedMentions` остаётся пустым.
- Добавлен unit test на попытку внедрить Markdown-ссылку, heading, blockquote и list.
- Исправлена интеграционная документация: Relay scopes уже опубликованы из `deploy/v14-headless-scoped`, указан immutable image; устаревшая ссылка на незавершённую `feat/chat-send-scope` удалена.
- Явно задокументировано ограничение Relay SSE: reconnect восстанавливает live-подписку, но пропущенные во время offline события не воспроизводятся; bounded deduplication не является exactly-once между перезапусками.
- Commit с Go изменениями: `37fa963f5dbe94d1feb008e35e1f9ea33db2aa32`. Backend job в Project checks run `46500238328` прошёл gofmt, go test и go vet. Полный workflow на последующих HEAD ещё выполняется.
- Последний HEAD после документационных фиксаций: `4b3cae26b096304e6b1a031242959fdb5b59db22`; Project checks run `46500383257` queued.
- TASK-021 остаётся `in_progress`: ручная DEV-приёмка обязательна для подтверждения фактического автора Puffy и Relay non-GM privacy filtering (whisper/blind/GM-only), а также reconnect/no-echo/timeout. Production не изменять.


## TASK-021 завершена и принята — 2026-12-01

- Владелец подтвердил работоспособность двустороннего чата Foundry ↔ Discord после исправления фактического Foundry V14 event payload в Relay.
- Проверены пять типов Foundry сообщений: публичное и персонажное проходят; GM-only, blind и self-only с непустым `whisper` не проходят в публичный поток.
- Персонажный автор отображается как `[Имя-Персонажа (Пользователь)]`. Relay передаёт публичный `speaker.alias` и имя автора, не передавая actor/scene/token identifiers.
- Relay PR #13 merged в `deploy/v14-headless-scoped`, merge commit `1641b88e14bb2f3ae3000e033dabb1a27c42d081`. Relay Go CI и GHCR image publish успешны: runs `46658431857` и `46658431669`. Immutable image: `ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-1641b88e14bb2f3ae3000e033dabb1a27c42d081`.
- Основной репозиторий `feat/v0.3`, HEAD на момент приёмки `a8e81c1fadd06aead9d9f7e6445aa740449e1827`; Project checks run `46616968838` — SUCCESS (docs/PAD, Go format/tests/vet, operations, Compose, PostgreSQL 15/16/18).
- Итоговая запись: [docs/verification/chat-bridge-2026-12-01.md](../../docs/verification/chat-bridge-2026-12-01.md). TASK-021 переведена в `done`; setup guide и roadmap синхронизированы.
- Ограничения v1 сохраняются: SSE не воспроизводит offline события; exactly-once между перезапусками не обещается; ambiguous Discord → Foundry timeout не ретраится автоматически; dice и Item cards отложены.

## Подготовка релиза с чатом — 2026-12-01

- Создан draft release note без назначения SemVer: `docs/release/chat-bridge-draft.md`. Версию не фиксировать до согласования scope релиза.
- Ветка `feat/v0.3` на момент проверки опережает `main` на 261 коммит и не отстаёт от неё. Текущий workflow `publish-images.yml` создаёт draft GitHub Release только для SemVer tag, указывающего на commit, уже входящий в `main`; тег на одной только `feat/v0.3` будет отклонён.
- Релиз не опубликован, тег не создан, Production не обновлялся этой работой. Для публикации сначала требуется отдельное решение о версии/scope, merge `feat/v0.3` в `main`, полный release gate TASK-014/TASK-018 и явное подтверждение владельца.
- Не считать весь v0.3.0 готовым: этапы «Приключения» (TASK-005) и «Награды и экономика» (TASK-006) остаются не реализованы. Chat bridge — завершённая вертикальная функция, но сам по себе не закрывает весь scope v0.3.0.


## Внутренний API Северного календаря — 2026-12-01

- В `feat/v0.3` добавлен read-only маршрут `POST /api/internal/discord/calendar/convert` в существующий Discord API boundary; отдельная web-session авторизация не вводилась.
- Маршрут проверяет configured guild и активную зарегистрированную Discord-учётную запись, принимает абсолютный день строкой или структурированную дату и возвращает русскую дату, сезон, месяц/особый день и weekday.
- Реализация использует существующий доменный пакет `internal/calendar`; не читает и не меняет игровые часы, не хранит события и не продвигает игровое время.
- Добавлены unit tests преобразования и защита маршрута service-token middleware; документация контракта обновлена в `docs/development/north-calendar-design.md`.
- Полный backend/CI прогон должен подтвердить GitHub Actions после коммита. PostgreSQL migration, world ownership, persisted clock/events и GM management остаются следующими вертикальными шагами.


## TASK-022 — PostgreSQL календарь и GM game clock — в работе

- Добавлена forward-only migration 0011_world_calendar_clock.sql: game_worlds, world ownership календарей, world-scoped game_clock, особые дни, исторические отметки, сезоны/родительные формы месяцев и расширенный anchor.
- Seed Северного календаря сохраняет дату 3 Снеготая 2389 (absolute day 871712), 12 месяцев, 5 intercalary days и 7 historical markers с точностью year/month.
- GM endpoint POST /api/internal/discord/calendar/clock/set требует calendar.manage, expected_current_day, absolute_day, reason; обновление с блокировкой строки, audit и append-only history атомарно. Устаревший expected day → HTTP 409.
- POST /api/internal/discord/calendar/state возвращает persisted primary-world clock. Часы принудительно manual: mode=manual, time_ratio=0, last_auto_tick=NULL; DB trigger запрещает clock write без transaction-local authorization context.
- В Compose bootstrap и CI добавляется migration 0011; SQL tests покрывают seed/RBAC/guard/history; race test проверяет два конкурентных GM set.
- CI статус обновлён 2026-12-02: GitHub Actions push run 46749688823 и PR run 46749704192 прошли полностью. PostgreSQL 15/16/18, migration re-run, календарный seed, GM permission, DB guard/history/race, runtime grants, Foundry sync integration, backend Go tests/vet, Compose, documentation и operations — PASS. Ручная DEV guild проверка ещё не выполнена. Production не изменять.
- Первый CI PostgreSQL прогон выявил попытку UPDATE calendar_months внутри sealed legacy version. Исправление: не backfill-ить genitive_name в старых sealed rows; сохранить старые календари неактивными и создать отдельный Северный календарь как активный. Clock переносится на North calendar с сохранением absolute day. SQL test DO delimiter исправлен.
- Второй прогон показал, что schema_tests.sql оставляет fixture game_clock на day 130. Попытка обернуть весь schema_tests.sql в BEGIN/ROLLBACK изменила семантику SET LOCAL и сломала отдельный Foundry writer test; этот вариант отменён. Вместо него CI создаёт отдельную БД foundry_marches_migration_test, повторно применяет baseline и запускает migrations/tests/race checks там. Race script проверяет суффикс *_test.
- PostgreSQL 16 подтвердил: migration 0011, North seed, GM permission, DB guard/history, stale-write race и повторное применение migration проходят. Operations runtime role test переключён на migration DB. Следующий CI failure: Foundry sync integration test всё ещё подключался к baseline DB и не видел foundry_sync_runs; FOUNDRY_TEST_DATABASE_URL переключён на foundry_marches_migration_test.
- Уточнение CI: sync coordination integration test читает отдельную переменную FOUNDRY_SYNC_TEST_DATABASE_URL; её тоже переключили на foundry_marches_migration_test (предыдущий commit исправил только FOUNDRY_TEST_DATABASE_URL). После этого повторить full CI matrix.
- Следующий шаг: повторный CI PostgreSQL 15/16/18; затем проверить API authorization на реальном PostgreSQL и провести DEV acceptance.
