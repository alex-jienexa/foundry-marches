# Проверка импорта — 2026-11-17

> Актуальная итоговая приёмка Foundry Chat ↔ Discord (2026-12-01): [отчёт](verification/chat-bridge-2026-12-01.md). Project checks run [46616968838](https://github.com/alex-jienexa/foundry-marches/actions/runs/46616968838) — SUCCESS.

## Что не проверено / не реализовано

Нет кода Go/SolidJS/бота, runtime Compose, goose-миграций и действующего OpenAPI. Не запускались production, live Foundry/PF2e/relay/WebDAV/Codex/Discord и remote GitHub Actions. Версии/тарифы/ссылки внешних интеграций из исходного плана отдельно не переисследовались. Отсутствующее ТЗ v1.0 не восстановлено. Положительные результаты ниже относятся к **переносу артефактов и baseline SQL**, не к готовому приложению.

## Реальное исполнение PostgreSQL

| Среда | Чистое применение полного schema.sql | Функциональные проверки | Проверки гонок | Код завершения |
|---|---|---|---|---|
| PostgreSQL 15.20 | PASS | 166 / 166 | 9 / 9 | 0 |
| PostgreSQL 16.16 | PASS | 166 / 166 | 9 / 9 | 0 |

Прогоны выполнены на двух независимых пустых локальных кластерах с `btree_gist`. SQL и оба исходных тестовых файла использованы **без изменений**. Последовательно выполнялись команды (из корня репозитория, PGHOST/PGPORT/PGUSER/PGDATABASE указывали отдельную тестовую БД):

```bash
psql -X -v ON_ERROR_STOP=1 -f docs/database/schema.sql
psql -X -v ON_ERROR_STOP=1 -f tests/database/schema_tests.sql
bash tests/database/schema_race_tests.sh
```

Логи сохранены полностью:

- PG15: [DDL](verification/pg15-schema.log), [166 тестов](verification/pg15-tests.log), [гонки](verification/pg15-races.log).
- PG16: [DDL](verification/pg16-schema.log), [166 тестов](verification/pg16-tests.log), [гонки](verification/pg16-races.log).
- [Сверка объектов](verification/postgresql-catalog-counts.txt): 115 таблиц, 1030 колонок, 231 физический FK, 118 non-internal триггеров. SQL содержит 51 свою функцию; расширение btree_gist дополнительно устанавливает свои функции.

Это 3 конкурентных сценария / 9 assertions, а не 9 различных сценариев: одобрение персонажей, покупка последнего товара, подтверждение последнего места. Не считать набор исчерпывающим доказательством всех бизнес-инвариантов и всех гонок.

## Целостность и воспроизводимость

```bash
python3 -m pip install -r requirements-docs.txt
python3 scripts/validate_artifacts.py
python3 scripts/generate_database_docs.py --check
bash -n tests/database/schema_race_tests.sh
python3 -m py_compile scripts/validate_artifacts.py scripts/generate_database_docs.py
```

PASS: четыре оригинала совпадают с размерами/SHA-256, все фрагменты Markdown без сокращений присутствуют в рабочих документах, baseline SQL/тесты побайтово равны оригиналам, все 12 этапов представлены задачами, metadata/dependencies PAD валидны, локальные Markdown-ссылки ведут к существующим файлам. Проверка ссылок подтверждает файлы, не содержимое якорей и не доступность внешних URL.

Проекции воспроизводятся без diff. По AST: 115 таблиц, 1030 колонок, 231 FK — числа совпадают с реально созданной БД. 272 SQL-оператора, в том числе 51 функция, 50 явных CREATE TRIGGER, 28 явных CREATE INDEX, 21 ALTER TABLE, DO, домен, extension и 4 seed INSERT. Индексы и триггеры, созданные неявно/динамически, не сводятся к этим исходным счётчикам.

## Разбор диаграмм

Node.js 22.23.2, зависимости закреплены в tools/docs/package-lock.json:

```bash
npm ci --prefix tools/docs --no-audit --no-fund
npm run check --prefix tools/docs
```

PASS: DBML-парсер принял 115 таблиц, 1030 колонок и 231 связь, Mermaid принял system, deployment, sequence и er-diagram. Это синтаксическая проверка; общая ER на 115 таблиц может быть слишком крупной для одного экрана. Для работы по таблицам предусмотрены tables.md/inventory.json. DBML/ER не заменяют SQL-инварианты.

## Перенос в Git

Пакет подготовлен относительно commit `3032d2da61c090bde83887f564f9487d1e99e27e`. Проверка `git apply --check` и фактическое применение patch выполнены на отдельной чистой копии этого snapshot; файлы сверены с подготовленным overlay. Коммит, push и deploy не выполнялись.


---

# Runtime и Foundry integration — 2026-11-18

Этот раздел дополняет историческую проверку переноса от 2026-11-17. Результаты ниже относятся к текущей реализации ветки `feat/task-004-character-decoder` и окружению владельца; они не означают завершение всех этапов продукта.

## Подтверждённая инфраструктура

- Foundry VTT 14 build 367 и PF2e 8.7.0.
- Self-hosted ThreeHats Foundry REST API Relay 3.4.1; Pairing с Foundry подтверждён.
- Relay опубликован через Caddy по HTTPS на `relay.jiene.ru`; Foundry доступен через `foundry.jiene.ru`.
- Docker Compose запускает PostgreSQL 18 Alpine и Go API. API доступен на host loopback `127.0.0.1:8080`; PostgreSQL не публикует host port.
- `GET /healthz` вернул HTTP 200 после запуска стека.
- Секреты находятся вне Git. Значения API key, Bearer token и паролей в документацию не включать.

## Foundry world sync

Владелец подтвердил успешное завершение синхронизации после синхронизации мира Foundry вслед за обновлением PF2e.

- Найдено и сохранено 11 Actor.
- Исходные снимки Actor сохранены в `foundry_actors`.
- Для всех 11 записей внутренний `world_id` — UUID `00000000-0000-4000-8000-000000000001`; `character_id` пока NULL.
- Следовательно, эти записи имеют disposition `snapshot_only`. Это ожидаемое поведение: Actor не создаются как персонажи приложения автоматически и не получают владельца по косвенным признакам.
- Внутренний WorldID приложения остаётся UUID. Relay world identifier `westmarches` не используется вместо него.
- Синхронизация read-only относительно Foundry: используются операции Relay search/get; Actor в Foundry не изменяются.

## Реализованные проверки и тесты в репозитории

- Go backend содержит REST bootstrap API, Relay HTTP adapter, PF2e decoder/calculator и слой persistence для персонажей, Actor snapshots и inventory.
- Добавлены unit/HTTP tests и opt-in PostgreSQL integration tests для persistence adapter.
- CI workflow содержит jobs `documentation`, `database` (PostgreSQL 15/16, schema tests, race tests и opt-in Go integration suite) и `backend` (gofmt, `go test ./...`, `go vet ./...`).
- На момент фиксации этого отчёта GitHub Actions не показывал workflow runs для данной ветки. Наличие workflow — не доказательство успешного удалённого прогона. Требуется проверить run после открытия PR в `main`.
- Локальные команды Go и PostgreSQL запускались владельцем в ходе разработки; этот документ не утверждает, что все проверки повторно запускались на каждом последнем commit.

## Ограничения

- Все 11 Actor пока не привязаны к персонажам приложения.
- Нет полноценного Discord OAuth, пользовательских сессий и RBAC.
- Нет полного пользовательского API, frontend и Discord bot.
- Синхронизация выполняется синхронным bootstrap endpoint с отдельным Bearer token; это временная административная модель.
- Не реализованы миграции поверх уже инициализированной БД, job queue, удаление stale Actor policy и полноценная production observability.
- Не подтверждены WebDAV ETag/If-Match, Campaign Codex exports, SSE/headless session и Relay usage/quota.
- Запись XP/уровня в Foundry не входит в текущую read-only интеграционную модель и не должна реализовываться без отдельного пересмотра архитектуры и разрешения владельца.

## Важное различие статусов

- **PASS** — проверка фактически выполнена и результат подтверждён.
- **Implemented, not fully verified** — код существует, но полный acceptance contract или live-проверка ещё не закрыты.
- **Pending** — реализация или проверка ещё впереди.

Исторические результаты PostgreSQL 15/16 и переносимых артефактов выше сохраняются без изменений.


---

# Production integration verification — 2026-11-29

Этот раздел фиксирует результаты, подтверждённые владельцем после предыдущего deployment report. Секреты и значения ключей не сохраняются.

## TASK-002 / Relay verification

- Production API key scopes: `entity:read`, `roll:read`, `chat:read`, `user:read`, `file:read`, `sheet:read`, `clients:read`. Write scopes отсутствуют. `roll:read` и `chat:read` оставлены для будущих read-only сценариев.
- SSE end-to-end проверен: Foundry events поступают через hooks. Различение и отдельная обработка каждого hook type — прикладная работа, включённая в TASK-021.
- Headless session полноценно работает в Production; watchdog поддерживает lifecycle и восстанавливает подключение.
- Relay limits: per-key request count не ограничен; environment-configured rate limit — 300 requests/min; global limits отсутствуют. Конфигурация и usage counters зафиксированы в Relay repository, branch `fix/foundry-v14-headless-auth`.
- Production integration-status: PostgreSQL, Relay и Foundry доступны; обнаружено 18 Actors. Периодическая sync настроена на 5 минут.
- TASK-002 закрыта. WebDAV ETag/If-Match и Campaign Codex не входят в её scope и остаются в TASK-007.

## TASK-003 / Application foundation

Production API, Discord bot и PostgreSQL работают; Bot → API service authentication отделена от Foundry Relay credentials. Health/readiness и integration-status проверены. Полный RBAC/audit coverage, backup/restore drill, clean install/migrations и operational monitoring остаются открытыми.

## TASK-004 / Characters and Foundry

Read-only Relay adapter, PF2e decoder, Actor/Item snapshot persistence, periodic sync и explicit Actor linking through Discord flow реализованы. Production sync обнаруживает 18 Actors. Character approval/rejection, owner confirmation, slot limits, NPC lifecycle и durable sync retry/recovery остаются открытыми.

## EOF observation

Один EOF на POST integration-status наблюдался около 14:00 local time; за следующие 25 минут не повторился и не нарушил работу приложения. Рекомендуется профилактическое изменение Bot HTTP Transport в TASK-020: client IdleConnTimeout ниже API IdleTimeout, проверка общего request timeout и regression tests. Первопричина не доказана; production hotfix не требуется.


---

# TASK-003 + TASK-014 repository implementation — 2026-11-29

**Status: implemented, verification pending.** Changes are committed to `feat/conventional-commits`; no Production deployment, host scheduler changes or database mutation were performed.

## Application and database hardening

- Discord bot now exposes `/role-revoke` (remove a direct `player`/`gm` application role) and `/role-unmap` (remove a Discord role mapping). Both backend routes require `settings.manage`, reject `owner`/`admin` role targets, execute in a DB transaction and append an audit event.
- Fresh-install bootstrap no longer grants broad INSERT/UPDATE/DELETE on `characters`, `foundry_actors` and `inventory_items`.
- Forward-only migration `0005_runtime_privilege_hardening.sql` removes those legacy table-level grants from existing installations and enforces append-only access to `audit_log`, while re-granting only the specific Foundry snapshot, inventory reconciliation and Actor-link columns required by sync.
- CI now applies migrations 0002–0005 in order, re-applies them to check idempotency, and checks runtime role attributes, audit immutability and column-level write grants.

## Operations tooling

- Backup script verifies archive readability and SHA-256, applies restrictive filesystem permissions and retention.
- Isolated restore rehearsal starts a temporary PostgreSQL 18 container with no published ports, persistent volumes or network access; it restores and validates required tables, then removes only that temporary container. A disk-space guard prevents starting the rehearsal when free space is below the configured safety floor.
- Production health report checks disk, available memory, Compose container state/restarts/resources, API liveness/readiness and recent kernel OOM evidence.
- Daily systemd service/timer templates are included in the deployment bundle. They are not installed or enabled automatically.
- Production runbook documents scheduler selection, off-host copy requirement, isolated restore and health report.

## Not yet verified

- Latest GitHub Actions run must complete successfully; a queued run is not a pass.
- Migration 0005 must be applied to existing Production only after a fresh verified backup and a reviewed deployment.
- Existing cron/systemd schedule must be inspected before enabling the provided timer; off-host replication must be configured.
- The restore rehearsal and health report must be executed on the Production host after confirming available disk capacity.
- Full route-by-route authorization and audit coverage remains open. TASK-003 and TASK-014 are still `in_progress`.


## CI verification — 2026-11-29 (commit 7045e57f)

<https://github.com/alex-jienexa/foundry-marches/actions/runs/46260605652>

All jobs passed:
- Documentation/PAD integrity, original source coverage, DB docs generation and Mermaid/DBML checks.
- Go formatting, `go test ./...` and `go vet ./...`.
- Compose development, Production and release image configuration.
- PostgreSQL schema and concurrency checks on versions 15, 16 and 18.
- Incremental migrations 0002–0005, idempotent re-application and least-privilege database role assertions.
- Shell syntax and ShellCheck for all operational scripts.
- Custom-format backup creation from an ephemeral CI DB, SHA-256 verification, restore into isolated PostgreSQL 18 and required-table validation.

This CI result does not represent a Production deployment or Production-data restore. The Production host schedule, off-host backup replication, actual Production archive restore and host resource report remain pending.

---

# TASK-003 / TASK-004 implementation update — 2026-11-29

The following repository changes are present on `feat/v0.3`. They are implementation notes, not a claim that the latest branch has passed CI or local integration tests.

## Character self-connect review

- Player self-connect now leaves the application character in `pending_approval`; the status no longer becomes active in the initial transaction.
- The master audit-channel notification offers approve, reject and undo actions.
- The review endpoint requires `characters.approve`, locks the persistent link action and linked Character/Actor rows, verifies the current owner and link still match the original claim, and updates only application-owned character status.
- Approval changes `pending_approval` to `active`. Rejection returns the character to an owned `draft`, clears `foundry_actors.character_id` and `owner_confirmed_at`, and frees the active slot; the Actor becomes available for another claim.
- Status history and append-only audit entries are written in the same transaction.
- Migration `0006_character_review.sql` stores the review decision, timestamp and reviewer; grants only the required approval/NPC metadata columns on `characters`; and removes broad UPDATE from `foundry_api` on `character_link_actions`, granting only lifecycle/review columns. Migration `0007_character_npc_owner_history.sql` preserves former-owner history.
- Repeating the same decision is idempotent; attempting the opposite decision after review is rejected.
- Approval records `approved_by`/`approved_at`; status history is emitted by the database status trigger with transaction-local actor/reason context (the API does not manually duplicate history rows).
- GM `/character-npc` and `/character-restore` commands move a linked application character between player-owned and NPC states, optionally attach a Wiki page, enforce registered-player ownership and the two-slot limit, and preserve ownership transfer history. Migration `0007_character_npc_owner_history.sql` retains the former owner when an NPC is restored.
- The GM undo flow is for a still-linked claim (for example, before review or after approval). Rejection already detaches the Actor, so an already rejected action is not undoable through the normal linked-Actor undo path.

## Backup script targeting

- `scripts/backup-postgres.sh` now explicitly targets Compose project `foundry-marches-prod` by default, overridable with `COMPOSE_PROJECT_NAME`. This prevents a host systemd invocation from silently targeting a Compose project named after the directory.
- The script change is repository-only. The production timer has not been enabled or executed by this change.

## Verification still required

- Run the branch CI after these commits; Go formatting/tests/vet, PostgreSQL migration/idempotency/privilege checks, ShellCheck and Compose validation must pass.
- Exercise approve/reject/undo in a disposable PostgreSQL-backed dev environment and test unauthorized players against each button.
- Verify the v0.2.2 upgrade path applies migration 0006 to an existing database without recreating PostgreSQL or its volume.
- On the Production host, inspect existing cron/systemd schedules before enabling the supplied timer; verify a fresh backup and isolated restore from an actual Production archive; run the host health report and configure off-host replication.
- Do not mark TASK-003, TASK-004 or TASK-014 complete until their full acceptance criteria are evidenced.


---

# Character self-connect follow-up — 2026-11-29

**Repository review status: implemented with a concurrency issue still requiring correction; runtime acceptance remains pending.**

## Behavior recorded from `feat/v0.3`

- `/character-connect` creates a `pending_approval` character and a durable `character_link_actions` row.
- GM approval changes the application character to `active` and records reviewer metadata.
- GM rejection changes the character to `draft`, clears approval metadata, detaches the Foundry Actor by setting `foundry_actors.character_id = NULL` and `owner_confirmed_at = NULL`, and frees the active slot.
- A repeated identical review decision returns `already_reviewed`; an opposite decision is rejected.
- A subsequent claim by the same owner for the same Actor reuses the latest rejected owned draft, refreshes the mapped character fields from the latest Actor snapshot, changes the status back to `pending_approval`, and inserts a new link-action history row. It does not create another character row.
- `/my-characters` lists only `active` and `unavailable` characters. Drafts and pending approvals are not shown in that roster.
- Migration `0008_character_self_connect_insert_grants.sql` adds narrow INSERT grants for `owner_user_id` and `status`; migrations `0005` and `0006` provide the other column-level insert/update permissions used by the flow.

## Code-review finding — lock order

The self-connect path now discovers a reusable rejected draft without locking it, then locks the reusable `characters` row and only afterwards locks `foundry_actors`. GM undo and review likewise lock Character before Actor. The review handler uses separate `FOR UPDATE` statements rather than a multi-table lock whose acquisition order could depend on the query plan. A source-level regression test asserts this ordering in all three handlers. A live concurrent PostgreSQL stress test remains part of DEV acceptance.

## Rejected-action boundary

A rejected action remains recorded with `state = 'linked'` and `review_decision = 'rejected'` so it can be found for draft reuse, even though its Actor is detached. The Discord bot removes the undo button when a request is rejected. For older/stale messages, the undo endpoint returns `already_rejected` without modifying the draft or a later link; the bot then removes the stale controls and explains that no further undo is needed.

## Verification still required

- Run current branch CI and record the exact commit/run result; workflow definitions alone are not a CI pass.
- Run `gofmt -w`, `go test ./...` and `go vet ./...` from `src/backend` after correcting the lock order.
- Exercise connect, approve, reject, repeated identical review, opposite review, reconnect/reuse, undo-before-review and two-slot exhaustion against disposable PostgreSQL.
- Add a test proving a rejected draft is reused only by the same owner and same world/Actor, and that another user's draft is never adopted.
- Test simultaneous reconnect and GM undo/review requests; no deadlocks, duplicate characters or partial Actor links may remain.
- Verify migration `0008` is applied to the existing DEV database. Do not infer this from the migration file or CI.
- Before any Production rollout, plan and approve migrations `0006`–`0008` in order after a fresh verified backup. No Production migration or deployment is authorized by this record.



## Follow-up fix — lock order and rejected-action controls

**Implementation committed to `feat/v0.3`; CI and runtime acceptance are tracked separately.**

- `connectActor` now performs the reusable-draft lookup without a row lock, locks the candidate `characters` row, then locks `foundry_actors`. The reuse UPDATE checks that exactly one row was updated.
- `reviewCharacterConnect` now locks the Character row and then the Actor row in separate statements.
- `undoCharacterConnect` retains Character-then-Actor order and recognizes a rejected action before trying to lock the detached Actor. It returns `already_rejected` without changing state.
- The Discord audit card removes the undo button after rejection. A stale undo button is handled safely and removed when clicked.
- Go tests assert the lock ordering in connect, review and undo handlers, test rejected-action classification, and test that the Discord review card exposes undo only after approval.

The source-level tests guard SQL statement ordering but do not replace a real concurrent PostgreSQL stress test. Run the full GitHub Actions workflow for the final commit, then exercise simultaneous reconnect/review/undo against DEV before release.


## Ручная приёмка Discord character-connect и GM review

Проводить только в DEV guild и DEV PostgreSQL после применения миграций 0002–0009 и обновления API/Discord bot. Использовать отдельный тестовый Foundry Actor и тестового игрока; не применять к Production. Сценарии выполнять по порядку, не очищая append-only историю.

1. **Первичное подключение.** Игрок выполняет `/character-connect` и выбирает Actor типа `character`. Ожидается одна карточка мастера, персонаж `pending_approval`, владелец — игрок, Actor связан с этим персонажем.
2. **Отклонение.** Мастер нажимает «Отклонить». Карточка редактируется, все кнопки исчезают; персонаж становится `draft`, Actor отвязывается, в `character_link_actions` сохраняется `review_decision='rejected'`.
3. **Старая Discord-карточка.** Если до обновления бота сохранилась старая карточка с кнопкой «Отменить привязку», нажать её. Ожидается безопасный ответ «Заявка уже отклонена», кнопки удаляются, новых изменений в БД нет. Повторить запрос для того же action — повторная операция не должна менять данные.
4. **Повторное подключение.** Игрок повторно выбирает тот же Actor. Ожидается повторное использование прежнего `character_id`, перевод черновика в `pending_approval` и ровно одна новая запись действия с `review_decision IS NULL`; новый персонаж не создаётся.
5. **Одобрение.** Мастер нажимает «Одобрить». Персонаж становится `active`, появляется в `/my-characters`; карточка сохраняет только кнопку отмены.
6. **Отмена одобренной привязки.** Мастер нажимает «Отменить привязку». Ожидается `draft`, `owner_user_id IS NULL`, Actor отвязан, action получает `state='undone'`, аудит и история transfer сохранены.
7. **Повторная отмена.** Повторить отмену того же action. Ожидается `already_undone`, без повторной записи аудита или изменения владельца.
8. **Защита кампании.** На отдельных тестовых персонажах с открытой заявкой и активным expedition member повторить undo. Операция должна завершиться HTTP 409 с раздельной понятной причиной; персонаж и Actor остаются связанными.
9. **Карточка после отклонения.** Отклонить ещё одну заявку и убедиться, что у актуальной карточки нет кнопки отмены; старый custom ID не должен изменить отклонённую заявку.
10. **Параллельные действия.** Выполнить повторное подключение одновременно с повторным нажатием мастером на уже принятое решение. Ожидается отсутствие deadlock; при конфликте запрос может безопасно попросить повторить действие, но не создавать вторую активную заявку или второй character row.

После сценариев проверить состояние выбранного Actor:

```sql
SELECT fa.actor_uuid, fa.character_id, c.status, c.owner_user_id
FROM foundry_actors fa
LEFT JOIN characters c ON c.id = fa.character_id
WHERE fa.actor_uuid = 'Actor.TEST_UUID';

SELECT id, character_id, state, review_decision, created_at
FROM character_link_actions
WHERE actor_uuid = 'Actor.TEST_UUID'
ORDER BY created_at, id;

-- Для повторного подключения должна быть ровно одна текущая нерешённая заявка.
SELECT count(*)
FROM character_link_actions
WHERE actor_uuid = 'Actor.TEST_UUID'
  AND state = 'linked'
  AND review_decision IS NULL;
```

Для CI/изолированной PostgreSQL гонки запускается `bash tests/database/character_connect_race_tests.sh` после baseline и миграций 0002–0009. Скрипт проверяет узкое исключение перехода, конкуренцию повторного подключения с idempotent GM review, единственность текущего действия и отсутствие прироста счётчика deadlock. Он не заменяет проверку реального Discord UI и ручной DEV-приёмки.



---

# Ручная DEV-приёмка character-connect — 2026-11-30

**Результат: PASS по пользовательскому сценарию.** Владелец выполнил полный сценарий в DEV Discord guild и Foundry; карточки мастера и список `/characters` проверялись после каждого шага.

1. Игрок выполнил `/character-connect`; в мастер-канале появилась заявка со статусом «Ожидает одобрения · слот зарезервирован». В `/characters` появился один новый `pending_approval` персонаж с владельцем игрока.
2. Мастер отклонил заявку. Карточка показала «Отклонено · черновик», кнопки исчезли; персонаж в `/characters` перешёл в `draft`, владелец остался у игрока.
3. Игрок повторно подключил тот же Foundry Actor. Приложение использовало прежнюю запись персонажа: общее количество записей не увеличилось, появился повторный `pending_approval`.
4. Мастер одобрил повторную заявку. Карточка показала «Одобрено · активен», оставив только кнопку отмены; `/characters` показал `active` и владельца игрока.
5. Мастер отменил привязку. Карточка сохранила результат одобрения, но кнопка исчезла; персонаж стал `draft`, владелец и Actor link были освобождены. Количество персонажей осталось прежним.

В списке также остались два ранее выведенных из игры тестовых персонажа, Вихорь, «Да иди ты нахуй» и Кукла-Персонаж. Дубликат при повторном подключении не появился.

**Вывод:** ручная DEV-приёмка основных переходов approve/reject/reconnect/undo пройдена. Она подтверждает наблюдаемое поведение Discord UI и `/characters` для данного сценария, но не заменяет отдельные PostgreSQL race tests и не доказывает все возможные конкурентные последовательности. Production не затрагивался.




---

# TASK-021 — DEV acceptance plan: automatic Foundry Chat ↔ Discord bridge

**Status: NOT RUN.** The implementation is in `feat/v0.3`; do not enable in Production. Preconditions: Relay `feat/chat-send-scope` reviewed/merged/deployed; migration 0010 applied to DEV; a client-bound `chat:send` key configured for API; a client- and non-GM-user-bound `chat:subscribe` key configured for bot; `DISCORD_CHAT_CHANNEL_ID` set identically for API/bot; Discord Message Content Intent enabled. The read user must be a regular non-GM Foundry user distinct from Puffy.

1. In the configured Discord channel, send a plain text message. Verify it appears in Foundry as a public OOC message authored by Puffy, with **[Discord display name]:** prefix.
2. Reply to a Discord message. Verify the reply text is forwarded too.
3. Send a message in another Discord channel. Verify it is not sent to Foundry.
4. Verify bot messages, webhook messages, system events and attachment-only messages are ignored.
5. Send an ordinary public text message in Foundry. Verify it appears once in the configured Discord channel as **[Foundry author]**: message.
6. Send a whisper to a different player and a GM-only message. Verify neither appears in Discord and the non-GM scoped Relay subscription does not deliver them to the bot.
7. Send a whisper addressed to the non-GM observer user. Verify the bot rejects it because the whisper list is non-empty.
8. Send public, private and blind dice rolls. Verify no roll is forwarded.
9. Post an ability/spell Item link or rich Item card. Verify it is not forwarded by the text bridge.
10. Send a Discord-originated message and verify the corresponding Puffy-authored Foundry event does not echo back to Discord.
11. Restart/reconnect the Relay event stream. Verify previously seen Foundry message IDs are not duplicated in the running bot process.
12. Cause an ambiguous Discord → Foundry request timeout. Verify the delivery ledger records `unknown`/pending and the same Discord message ID is not automatically retried.
13. Inspect `discord_chat_bridge_messages`: it must contain IDs/status only, never message body text.

Acceptance is complete only after both directions, privacy filtering, Puffy authorship, duplicate behavior and failure handling pass in DEV. The Relay key must be verified to have only `chat:subscribe` and client/user scoping; do not use an unscoped or GM-scoped key for the public Discord stream.
