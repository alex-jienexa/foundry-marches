---
id: ADR-0004
title: Ограниченный двусторонний мост публичного текстового чата Foundry и Discord
status: accepted
date: '2026-11-30'
deciders:
  - project-owner
related_requirements:
  - FM-REQ-014
related_tasks:
  - TASK-021
---

# ADR-0004: Ограниченный двусторонний мост публичного текстового чата Foundry и Discord

## Контекст

Проект уже имеет проверенный SSE/hooks transport через Foundry Relay и read scopes chat:read и roll:read. Headless-пользователь Foundry (Puffy) имеет более широкую видимость сообщений, чем обычный игрок. Простая пересылка всех полученных событий в общий Discord-канал создаст риск утечки whisper, blind rolls и GM-only сообщений.

Нужен двусторонний текстовый канал: Foundry → выделенный Discord channel и автоматическая пересылка всех обычных пользовательских сообщений из этого канала → Foundry ChatMessage от имени Puffy с явной подписью Discord-автора. Команда /chat не нужна: сам канал является allow-list. Это требует одной узкой операции записи в Foundry Chat, но не разрешает произвольные записи в Foundry.

## Предлагаемое решение

1. Первая версия передаёт только обычные публичные текстовые сообщения. Dice rolls, item/spell/action cards, attachments и прочие rich message types не входят в первый scope.
2. Foundry → Discord использует GET /chat/subscribe и отдельный typed SSE handler. Read key обязан быть привязан к одному clientId и к отдельному обычному non-GM Foundry user через Relay scopedUserId; тот же userId передаётся явно при подписке. Relay permission filtering является первичной privacy boundary: событие не должно содержать сообщения, невидимые этому пользователю. Второй fail-closed слой требует type=base, isRoll=false, присутствующее пустое whisper array; blind=true, неизвестные поля/типы и любые whisper recipients блокируются. В DEV отдельно проверяется фактическая фильтрация whisper/blind/GM-only.
3. Имя автора берётся из структурированных Foundry user/speaker fields, а тело сообщения проходит HTML-to-text sanitization, Discord mention neutralization, markdown escaping и length limits.
4. События от самого Headless user Puffy, созданные Discord bridge, не пересылаются обратно (сравнение author ID с настроенным FOUNDRY_RELAY_HEADLESS_USER_ID). Используются stable message ID для bounded deduplication.
5. Discord → Foundry использует Discord Gateway MessageCreate events. Бот принимает только обычные human-authored сообщения из точного DISCORD_CHAT_CHANNEL_ID и настроенного guild; slash command не используется. Сообщения из других каналов игнорируются.
6. Backend повторно проверяет guild, allow-listed channel, Discord snowflake IDs и ограничения длины. Клиент не может задавать Foundry author, whisper recipients, blind, roll type, speaker Actor, world или произвольные ChatMessage fields.
7. Все исходящие сообщения создаются только от текущего Headless Foundry session user (ожидается Puffy; подтвердить в DEV), как обычный публичный OOC ChatMessage (whisper empty, chatType=0). В содержимом есть безопасная HTML подпись Discord-автора.
8. Операция создания ChatMessage — отдельное узкое исключение из read-only модели ADR-0003. Общий Relay read credential остаётся read-only. Для POST /chat используется отдельный FOUNDRY_RELAY_CHAT_API_KEY со scope chat:send, ограниченный одним clientId и доступный только backend. Никакого generic Relay write proxy.
9. Relay scopes опубликованы из ветки deploy/v14-headless-scoped (commit 4e14995e183ea64c4e008469d7384a415dd2ece2; успешный workflow 46495391283). Immutable image: ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-4e14995e183ea64c4e008469d7384a415dd2ece2. chat:send разрешает только POST /chat; chat:subscribe — только GET /chat/subscribe и требует client+user-scoped key, не допускает override userId и применяет fail-closed privacy filtering. Широкий chat:write также разрешает delete/flush и для моста запрещён. Перед DEV acceptance проверить фактическую фильтрацию whisper/blind/GM-only и автора Puffy. POST не повторять автоматически: Relay не документирует idempotency key. Таблица discord_chat_bridge_messages резервирует Discord message ID; ambiguous timeout получает статус unknown.
10. Доставка и конфигурация аудируются; приватное тело и секреты не попадают в application logs. Timeout не должен приводить к слепому повтору и дублированию.

## Последствия

- У проекта появляются два независимых направления доставки, но только один разрешённый outbound message type.
- Headless visibility никогда не считается доказательством публичности; visibility проверяется по данным самого сообщения.
- DISCORD_CHAT_CHANNEL_ID отделён от DISCORD_ADMIN_CHANNEL_ID и не выбирается пользователем; все обычные human-authored messages из него автоматически пересылаются в Foundry.
- Read-only scopes остаются неизменными. Возможность chat write не включается в общий Relay key.
- Dice roll rendering, dice execution, Item cards и Foundry rich content остаются отдельными будущими решениями с собственными privacy/security checks.
- Relay chat-create contract подтверждён документацией как POST /chat + chat:send; фактическая авторизация отдельного client-bound key и автор Puffy должны быть проверены в DEV.

## Проверка и критерии принятия

- Payload fixtures для public, whisper, blind, GM-only, roll и unknown message types получены на фактической версии Foundry/Relay.
- Privacy tests доказывают, что любое неизвестное или private visibility state блокирует outbound Discord delivery.
- Любое сообщение вне allow-listed Discord channel/guild не принимается; backend проверяет ограничения независимо от Gateway filter.
- Foundry видит автора Puffy; Discord username присутствует только как безопасная подпись содержимого.
- Повтор SSE, reconnect и timeout не создают дубликаты и циклы.
- Проверены отдельный credential, минимальный scope, отсутствие generic write proxy и безопасное поведение при Relay outage.

## Статус

Решение принято владельцем для узкого v1 scope: только обычные публичные текстовые сообщения, без dice, Item cards и вложений. Оба направления реализованы в `feat/v0.3`; Relay scopes и user-scoped SSE privacy enforcement опубликованы в immutable GHCR image (см. TASK-021 и verification report). Это архитектурное принятие не заменяет эксплуатационную приёмку: перед включением моста в Production требуется DEV acceptance, подтверждающая фактическую фильтрацию whisper/blind/GM-only на стороне Relay и автора Puffy для POST `/chat`.

**Историческая оговорка:** этот ADR фиксирует реализацию на кастомном Relay с `chat:send`, `chat:subscribe` и `publicOnly=true`. При переходе на upstream ThreeHats Relay 4.0.0 эти scope/параметры больше не применяются; актуальные credentials, privacy boundary и обязательный reverse-proxy guard определены в [ADR-0006](ADR-0006-upstream-relay-v4-integration.md).