# Черновик релизных заметок — двусторонний чат Foundry ↔ Discord

**Версия:** не назначена  
**Статус:** draft; не является опубликованным релизом  
**Дата подготовки:** 2026-12-01

## Кратко

Добавлен двусторонний мост обычных публичных текстовых сообщений между выделенным каналом Discord и Foundry VTT. Интеграция использует отдельные ограниченные Relay credentials и не открывает универсальную запись в Foundry.

## Новые возможности

### Discord → Foundry

- Обычные текстовые сообщения из одного настроенного Discord guild/channel автоматически создаются в Foundry от имени Headless-пользователя Puffy.
- Discord display name включается в текст сообщения.
- Backend независимо проверяет guild/channel, экранирует пользовательский текст и защищает от повторной отправки одного Discord message ID.
- В Foundry создаются только публичные OOC сообщения с пустым whisper list; пользователь не может выбирать Foundry author, speaker, message type или получателей.
- Для отправки используется отдельный Relay API key только со scope `chat:send`, ограниченный одним Foundry client.

### Foundry → Discord

- Публичные текстовые сообщения Foundry поступают в Discord через Relay SSE `publicOnly=true`.
- Relay проверяет приватность на стороне сервера до передачи события в SSE; бот выполняет дополнительную fail-closed проверку.
- GM-only, whisper, blind и self-only сообщения с получателями не публикуются в общий канал.
- Сообщения от лица персонажа отображаются с автором `[Имя-Персонажа (Пользователь)]`.
- Для подписки используется отдельный Relay key только со scope `chat:subscribe`, ограниченный одним client. Отдельный non-GM Foundry user не требуется.

## Безопасность и приватность

- Для направлений используются разные Relay credentials: `chat:send` и `chat:subscribe`. Не использовать широкий `chat:write`, поскольку он включает удаление сообщений и очистку чата.
- Текст Discord-сообщений не сохраняется в delivery ledger; там хранятся идентификаторы и состояние доставки.
- HTML и Discord Markdown очищаются/экранируются; mentions не вызывают ping.
- Relay формирует allowlisted payload и не передаёт actor/scene/token identifiers персонажа.
- Foundry остаётся источником истины для Actor/PF2e данных; мост не расширяет общие права записи.

## Ограничения первой версии

- Только обычный публичный текст.
- Dice roll forwarding и запуск бросков из Discord не поддерживаются.
- Foundry Item/spell/action cards, attachments, images, embeds, edits/deletes и reply/thread synchronization не поддерживаются.
- SSE — live stream, не durable queue: события, пропущенные во время offline, не воспроизводятся после reconnect.
- Deduplication не даёт exactly-once гарантии между перезапусками.
- Discord → Foundry не выполняет автоматический retry после ambiguous timeout, чтобы избежать дублей.

## Настройка и обновление

1. Создать отдельный Discord chat channel и задать `DISCORD_CHAT_CHANNEL_ID`; не использовать административный audit channel.
2. Включить Message Content Intent в Discord Developer Portal.
3. Создать два отдельных Relay API keys, каждый ограничить одним Foundry client: один только `chat:send`, второй только `chat:subscribe`.
4. Проверить конфигурацию `FOUNDRY_RELAY_CHAT_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_USER_ID` и `FOUNDRY_RELAY_HEADLESS_USER_ID`. Значения секретов не включать в релизные материалы.
5. Для существующей БД применить migration `0010_discord_chat_bridge.sql` до запуска новой версии; fresh Compose bootstrap включает миграцию автоматически.
6. Перед обновлением сделать и проверить backup, затем выполнить deployment gate, health/readiness checks и иметь проверенный rollback plan.

Подробные инструкции: [Discord bot setup](../integrations/discord-bot.md). Результаты приёмки: [chat bridge verification](../verification/chat-bridge-2026-12-01.md).

## Проверка

- Основной репозиторий: Project checks run [46616968838](https://github.com/alex-jienexa/foundry-marches/actions/runs/46616968838) — SUCCESS на commit `a8e81c1fadd06aead9d9f7e6445aa740449e1827`.
- Relay: PR [#13](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/pull/13) merged; Go CI run [46658431857](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/actions/runs/46658431857) — SUCCESS; image publish run [46658431669](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/actions/runs/46658431669) — SUCCESS.
- Владелец подтвердил работоспособность чата после ручной проверки Foundry V14 сообщений разных типов.

## Не входит в этот черновик

Это не релиз v0.3.0 целиком: этапы «Приключения» (TASK-005) и «Награды и экономика» (TASK-006) остаются вне завершённого scope. SemVer для отдельного релиза чата требует отдельного решения. GitHub Release, tag, merge в `main` и Production deployment не выполнялись.
