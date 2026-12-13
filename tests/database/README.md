# Проверки PostgreSQL baseline

Исходные `schema_tests.sql` (166 проверок) и `schema_race_tests.sh` (9 проверок / 3 сценария двух сессий) сохранены побайтово. Race-скрипт использует реальные параллельные psql-сессии и задержки, а не mock.

## Запуск из корня репозитория

Нужны PostgreSQL 15 или 16 с `btree_gist`, клиент `psql`, Bash. Создайте **отдельную пустую** БД вне production:

```bash
export PGHOST=localhost PGPORT=5432 PGUSER=postgres PGDATABASE=foundry_marches_test
# Пароль — через .pgpass / секрет окружения, не в Git и не в командной строке.
createdb "$PGDATABASE"
psql -X -v ON_ERROR_STOP=1 -f docs/database/schema.sql
psql -X -v ON_ERROR_STOP=1 -f tests/database/schema_tests.sql
bash tests/database/schema_race_tests.sh
```

Не перезапускайте baseline или fixtures в той же БД: для нового полного прогона создайте новую пустую БД. Очистка/удаление — вручную после проверки адреса и имени. Проверки меняют данные; не запускать на production.

Успех: `passed 166 / 166`, `all race checks passed`, у всех команд код 0. Исходный race-скрипт использует `ON_ERROR_STOP=0` для ожидаемых отказов и не везде немедленно прерывается при ошибке fixture; CI обязан запускать его только после успешных DDL и функциональных тестов. Это не исчерпывающая верификация всех возможных гонок.

[Матрица CI](../../.github/workflows/ci.yml) повторяет прогон на PG15 и PG16. [Результаты выполненной локальной проверки](../../docs/verification.md).


## GM character-connect и undo: конкурентные PostgreSQL проверки

После применения baseline и последовательных миграций 0002–0010 на отдельной тестовой БД с именем, оканчивающимся на `_test`, запустите:

```bash
bash tests/database/character_connect_race_tests.sh
```

Скрипт использует параллельные PostgreSQL-сессии. Он проверяет, что обычный переход `active → draft` запрещён, а GM undo разрешён только с обоими transaction-local параметрами; что reconnect не конфликтует с idempotent GM review; что две одновременные попытки не создают второй character row, второй текущий action или вторую Actor link; и что счётчик PostgreSQL deadlocks не увеличивается. Старые отклонённые записи `character_link_actions` сохраняются как история; проверяется уникальность текущего action с `review_decision IS NULL`, а не удаление истории.

CI выполняет baseline checks и этот сценарий на PostgreSQL 15, 16 и 18. Скрипт проверяет DB lock choreography, но не заменяет ручную проверку Discord UI и полного HTTP flow в DEV guild.


## Discord chat bridge delivery ledger

Migration `0010_discord_chat_bridge.sql` creates the at-most-once Discord message reservation table. The backend role receives only SELECT/INSERT/UPDATE; it cannot delete or truncate delivery history. The table stores message IDs and delivery status, never message bodies. CI re-applies migration 0010 and checks these exact privileges through `operations_tests.sql`.


## Campaigns and game-world membership

После baseline и migrations 0002–0012 на отдельной тестовой БД выполните:

```bash
psql -X -v ON_ERROR_STOP=1 -f tests/database/campaign_tests.sql
```

Fixture проверяет seed Северного Королевства, одну активную кампанию приложения, many-to-many membership (общий мир и несколько миров в кампании), единственный default world, защищённое переключение кампании и неизменность игровых часов при переключении. Дополнительные миры существуют только в транзакционном CI fixture и откатываются.


## Сделки с предметами

После baseline и последовательных миграций 0002–0025 на отдельной DEV/test БД:

```bash
psql -X -v ON_ERROR_STOP=1 -f tests/database/item_deals_tests.sql
```

Проверка подтверждает наличие таблиц сделок, активных триггеров неизменяемости истории и границы runtime-привилегий. Ручной Discord/Foundry сценарий описан в [item-deals-dev-acceptance.md](../../docs/testing/item-deals-dev-acceptance.md). Этот SQL smoke test не является тестом исполнения Relay операций или доставки Discord outbox.
