# Правила миграций

## Сейчас

`docs/database/schema.sql` — baseline v0.3 для **пустой** БД. Исходник не является goose-миграцией, не идемпотентен и не содержит безопасного `Down`. Повторное применение на рабочей БД запрещено. При импорте DDL не менялся.

## Этап 1 (предлагаемый процесс)

1. Создать инфраструктуру миграций goose в задаче TASK-003. Версии Go/goose и каталог миграций закрепить там; не выдавать документацию за уже существующие команды.
2. Первая forward-only миграция должна воспроизводить весь baseline: domain/extension, таблицы, поздние FK, функции, статические и динамические триггеры, автоматы и seeds. PL/pgSQL и DO-блоки обрамить `-- +goose StatementBegin` / `StatementEnd`, проверить транзакционность выбранной версии.
3. Установку `btree_gist` выполняет уполномоченная роль. Runtime-роль не должна иметь DDL/владение таблицами; `app.writer` — маркер доверенного кода, не механизм авторизации пользователя.
4. В свежих БД PG15 и PG16 сравнить мигрированную структуру с baseline (schema-only dump с нормализацией служебных различий), выполнить 166 тестов и 9 проверок гонок.
5. Только после подтверждения эквивалентности выбрать авторитетный путь bootstrap: миграции; `schema.sql` оставить проверяемым snapshot. Пока такой перенос **не сделан**.
6. Последующие миграции добавлять новыми файлами, не переписывая применённые. Текущие SQL migration files 0002–0010 — forward-only и применяются вручную в порядке номеров; goose runner ещё не внедрён. Опасные изменения и изменение публичного API — после согласования по PAD.
   - `0005_runtime_privilege_hardening.sql` removes legacy table-level DML grants from `foundry_api`, restores only the column-level Actor/snapshot/inventory sync and link writes required by the current code, and keeps `audit_log` append-only.
   - `0008_character_self_connect_insert_grants.sql` добавляет INSERT права в таблицу персонажей.
   - `0009_character_connect_undo_transition.sql` разрешает `active → draft` только в транзакции GM undo с выделенным transaction-local контекстом; общий автомат переходов не расширяется.\n   - `0010_discord_chat_bridge.sql` создаёт at-most-once журнал Discord message IDs без хранения тел сообщений и выдаёт `foundry_api` только SELECT/INSERT/UPDATE на эту таблицу.
   - `0011_world_calendar_clock.sql` добавляет сущность игрового мира, привязывает календарь и игровые часы к миру, создаёт особые дни и исторические отметки Северного календаря, переводит часы на ручное управление и добавляет GM-only CAS endpoint. История изменения дня записывается DB trigger в append-only `game_clock_history`.
   - `0012_campaigns.sql` вводит кампании, many-to-many `campaign_worlds` и singleton `application_state`; существующий Северный мир становится default world первой активной кампании. Переключение active campaign защищено transaction-local контекстом и runtime column grants.
   - `0013_campaign_world_time_scope.sql` добавляет campaign/world scope к временным записям и составные FK без пересчёта абсолютных дней.
   - `0014_campaign_calendar_management.sql` добавляет описание календаря и узкие runtime column grants для создания/редактирования кампаний и изменения метаданных календаря из Discord; календарные правила остаются read-only для runtime role.
   - `0015_campaign_creation_world_lookup.sql` выдаёт `foundry_api` только column-level SELECT на `game_worlds.id` и `game_worlds.slug`: таблица создаётся миграцией 0011 уже после bootstrap-grants.
   - `0016_adventure_lifecycle.sql` защищает lifecycle приключений, историю и снимки заявок.
   - `0017_adventure_signup_queue.sql` добавляет атомарную очередь, предложения и TTL.
   - `0018_adventure_discord_outbox.sql` добавляет leased delivery уведомлений о предложении места.
   - `0019_adventure_gm_panel.sql` добавляет безопасное перемещение заявок в очереди и ограниченное снятие только queued/offered заявок; confirmed участников нельзя принудительно снимать.
   - `0022_adventure_item_rewards.sql` creates the durable idempotency/audit ledger for adventure Item rewards and grants `foundry_api` only SELECT/INSERT/UPDATE (no DELETE).
   - `0023_item_deals.sql` creates revisioned Item deals, approvals, per-operation ledger, append-only audit and the admin notification outbox.
   - `0024_item_deal_history_immutability.sql` blocks UPDATE/DELETE on deal revisions, positions, approvals and audit rows at the database boundary.
   - `0025_item_deal_virtual_gm_recipient.sql` allows player-to-GM offer lines without an Actor recipient and enforces the valid direction for each deal mode.
   - `0026_optional_adventure_item_transfers.sql` makes the adventure reference optional in the reward ledger so GM grants and transfers can be recorded independently of an adventure.
7. Применение при старте (как в исходном плане) — одним контролируемым migrator/lock, не одновременно API и worker. Runtime-команды не должны получать повышенные права.
8. Перед production: резервная копия и проверенное восстановление; для необратимого изменения — согласованный план восстановления, а не фиктивный откат DROP.

## Проверка baseline вручную

Только в отдельной пустой тестовой БД:

```bash
psql -X -v ON_ERROR_STOP=1 -d "$PGDATABASE" -f docs/database/schema.sql
psql -X -v ON_ERROR_STOP=1 -d "$PGDATABASE" -f tests/database/schema_tests.sql
bash tests/database/schema_race_tests.sh
```

Все три команды должны использовать одинаковые `PGHOST`, `PGPORT`, `PGUSER`, `PGDATABASE`; примеры настройки — в тестовом README. Функциональные тесты и гонки создают и меняют данные, не запускать их на кампании.


## 0027 — User notifications inbox

Migration 0027 creates a per-user inbox projection from the existing adventure event_outbox. It does not create another delivery queue: event creation and Discord DM lease/ack remain unchanged. Supported signup events can notify the participant and GM; lifecycle notifications use their explicit recipient. The unique (source_event_id, user_id) key makes repeated projection safe. Runtime access is SELECT plus UPDATE(read_at) only; domain event metadata and inbox history cannot be rewritten or deleted by the API role.

CI coverage: tests/database/user_notifications_tests.sql checks event projection, read-state isolation, idempotency and grants. Apply this migration after 0026.


## 0028 — Notification runtime grant repair

Apply `docs/database/migrations/0028_user_notifications_runtime_grants.sql` after 0027. It reapplies the narrow `foundry_api` SELECT and UPDATE(read_at) privileges on `user_notifications`; no other column or table write access is granted.
