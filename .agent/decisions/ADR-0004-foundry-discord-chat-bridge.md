---
id: ADR-0004
title: Ограниченный двусторонний мост публичного текстового чата Foundry и Discord
status: proposed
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
2. Foundry → Discord использует проверенный SSE transport и отдельный typed handler для ChatMessage events. Сообщение допускается только при положительно подтверждённой публичной видимости: пустой whisper recipients, blind=false, разрешённый текстовый type и достаточные visibility metadata. Любое неизвестное, неполное или противоречивое состояние блокирует публикацию (fail-closed).
3. Имя автора берётся из структурированных Foundry user/speaker fields, а тело сообщения проходит HTML-to-text sanitization, Discord mention neutralization, markdown escaping и length limits.
4. События от самого Headless user Puffy, созданные Discord bridge, не пересылаются обратно. Используются stable message ID для deduplication и author/source marker, если Relay/Foundry payload его сохраняет.
5. Discord → Foundry использует Discord Gateway MessageCreate events. Бот принимает только обычные human-authored сообщения из точного DISCORD_CHAT_CHANNEL_ID и настроенного guild; slash command не используется. Сообщения из других каналов игнорируются.
6. Backend повторно проверяет guild, allow-listed channel, Discord snowflake IDs и ограничения длины. Клиент не может задавать Foundry author, whisper recipients, blind, roll type, speaker Actor, world или произвольные ChatMessage fields.
7. Все исходящие сообщения создаются только от текущего Headless Foundry session user (ожидается Puffy; подтвердить в DEV), как обычный публичный OOC ChatMessage (whisper empty, chatType=0). В содержимом есть безопасная HTML подпись Discord-автора.
8. Операция создания ChatMessage — отдельное узкое исключение из read-only модели ADR-0003. Общий Relay read credential остаётся read-only. Для POST /chat используется отдельный FOUNDRY_RELAY_CHAT_API_KEY со scope chat:write, ограниченный одним clientId и доступный только backend. Никакого generic Relay write proxy.
9. Relay API reference подтверждает POST /chat с chat:write. Перед DEV acceptance проверить реальный response, что автором сообщения является Puffy, и применимость client-bound scoped key. POST не повторять автоматически: Relay не документирует idempotency key. Таблица discord_chat_bridge_messages резервирует Discord message ID; ambiguous timeout получает статус unknown.
10. Доставка и конфигурация аудируются; приватное тело и секреты не попадают в application logs. Timeout не должен приводить к слепому повтору и дублированию.

## Последствия

- У проекта появляются два независимых направления доставки, но только один разрешённый outbound message type.
- Headless visibility никогда не считается доказательством публичности; visibility проверяется по данным самого сообщения.
- DISCORD_CHAT_CHANNEL_ID отделён от DISCORD_ADMIN_CHANNEL_ID и не выбирается пользователем; все обычные human-authored messages из него автоматически пересылаются в Foundry.
- Read-only scopes остаются неизменными. Возможность chat write не включается в общий Relay key.
- Dice roll rendering, dice execution, Item cards и Foundry rich content остаются отдельными будущими решениями с собственными privacy/security checks.
- Relay chat-create contract подтверждён документацией как POST /chat + chat:write; фактическая авторизация отдельного client-bound key и автор Puffy должны быть проверены в DEV.

## Проверка и критерии принятия

- Payload fixtures для public, whisper, blind, GM-only, roll и unknown message types получены на фактической версии Foundry/Relay.
- Privacy tests доказывают, что любое неизвестное или private visibility state блокирует outbound Discord delivery.
- Любое сообщение вне allow-listed Discord channel/guild не принимается; backend проверяет ограничения независимо от Gateway filter.
- Foundry видит автора Puffy; Discord username присутствует только как безопасная подпись содержимого.
- Повтор SSE, reconnect и timeout не создают дубликаты и циклы.
- Проверены отдельный credential, минимальный scope, отсутствие generic write proxy и безопасное поведение при Relay outage.

## Статус

Предложено для согласования. В feat/v0.3 начата реализация Discord → Foundry; до DEV acceptance не считать канал включённым в production. Foundry → Discord остаётся заблокированным до подтверждения blind/whisper visibility metadata.