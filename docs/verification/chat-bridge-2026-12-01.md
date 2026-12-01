# Foundry Chat ↔ Discord — итоговая приёмка 2026-12-01

## Результат

**Функция принята владельцем:** после исправления Foundry V14 payload владелец подтвердил, что двусторонний чат работает.

В основном приложении реализованы оба направления:

- Discord → Foundry: сообщения только из одного настроенного guild/channel, отправка через отдельный Relay `chat:send` key, только публичный OOC ChatMessage от текущего Headless пользователя Puffy.
- Foundry → Discord: Relay SSE `publicOnly=true`, серверная allowlist-проверка Relay и дополнительная fail-closed проверка в боте.
- Для Discord-сообщений backend повторно проверяет guild/channel, экранирует пользовательский текст и ведёт delivery ledger по Discord message ID без сохранения текста.
- Для Foundry-сообщений бот очищает HTML, нейтрализует mentions, ограничивает длину и подавляет echo от Puffy.

## Проверка фактического Foundry V14 payload

Владелец создал пять сообщений последовательно и сопоставил их с Relay diagnostic logs:

| Тип | Source payload | Relay public-only |
|---|---|---|
| Общедоступное | `type=base`, `whisper=[]`, поля `blind` и `style` отсутствуют | Разрешено |
| Только ГМу | `whisper` содержит получателей | Отклонено |
| Вслепую | `whisper` содержит получателей | Отклонено |
| Только себе | `whisper` содержит одного получателя | Отклонено |
| От лица персонажа | `type=base`, `whisper=[]`, заполнен `speaker.alias`; `blind` и `style` отсутствуют | Разрешено |

Для V14 Relay принимает публичный base message с явно пустым `whisper` и пустым `rolls`, даже если сериализатор модуля не передал default `blind=false`, `isRoll=false` и `style`. Явный `blind=true`, непустой `whisper`, rolls, non-base document type, malformed metadata, rich content и не-create events блокируются. В SSE Relay передаёт минимальный нормализованный payload с `blind=false` и `isRoll=false`; бот повторно проверяет эти признаки.

Для персонажного сообщения автор формируется как `[Имя-Персонажа (Пользователь)]`. Relay использует только публичный `speaker.alias` и `author.name`; внутренние actor/scene/token identifiers не передаются.

## Relay CI и публикация

- PR [#13 — Fix Foundry V14 public and character chat forwarding](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/pull/13) merged в `deploy/v14-headless-scoped`.
- Merge commit: `1641b88e14bb2f3ae3000e033dabb1a27c42d081`.
- Relay Go CI: run [46658431857](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/actions/runs/46658431857) — SUCCESS.
- Relay image publish: run [46658431669](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/actions/runs/46658431669) — SUCCESS; Go tests, Docker build and GHCR publish passed.
- Immutable image tag: `ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-1641b88e14bb2f3ae3000e033dabb1a27c42d081`.

## CI основного приложения

Project checks run [46616968838](https://github.com/alex-jienexa/foundry-marches/actions/runs/46616968838) завершился SUCCESS на branch `feat/v0.3`, commit `a8e81c1fadd06aead9d9f7e6445aa740449e1827`.

Успешные jobs: документация/PAD, Go formatting/tests/vet, operations scripts/ShellCheck, Compose и PostgreSQL 15/16/18 (schema, migrations, idempotency, privilege checks, persistence/sync integration tests; restore rehearsal на PG18). В PostgreSQL 15/16 restore rehearsal был skipped согласно workflow; PG18 restore rehearsal прошёл.

## Ограничения первой версии

- SSE — live stream, не durable queue: события, пропущенные во время offline, не воспроизводятся после reconnect.
- Deduplication ограничена процессом; exactly-once между перезапусками не гарантируется.
- Discord → Foundry не выполняет автоматический retry после ambiguous timeout, чтобы не создать дубликат.
- Dice rolls, запуск бросков из Discord, Item/spell/action cards, attachments, images, embeds, edits/deletes и reply/thread synchronization не входят в первую версию.
- Foundry остаётся источником истины для Actor/PF2e данных; мост не расширяет общие Foundry write permissions.

## Release gate

Завершение TASK-021 и успешный CI не означают автоматическое разрешение Production deployment. Перед обновлением отдельного окружения необходимо проверить migration `0010_discord_chat_bridge.sql`, оба client-bound Relay keys, `DISCORD_CHAT_CHANNEL_ID`, Discord Message Content Intent, backup/rollback и health/readiness. Production CD остаётся выключенным до выполнения TASK-014/TASK-018 и явного одобрения владельца.
