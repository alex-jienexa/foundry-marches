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

Нужен двусторонний текстовый канал: Foundry → выделенный Discord channel и Discord slash command /chat → Foundry ChatMessage от имени Puffy с явной подписью Discord-автора. Это требует одной узкой операции записи в Foundry Chat, но не разрешает произвольные записи в Foundry.

## Предлагаемое решение

1. Первая версия передаёт только обычные публичные текстовые сообщения. Dice rolls, item/spell/action cards, attachments и прочие rich message types не входят в первый scope.
2. Foundry → Discord использует проверенный SSE transport и отдельный typed handler для ChatMessage events. Сообщение допускается только при положительно подтверждённой публичной видимости: пустой whisper recipients, blind=false, разрешённый текстовый type и достаточные visibility metadata. Любое неизвестное, неполное или противоречивое состояние блокирует публикацию (fail-closed).
3. Имя автора берётся из структурированных Foundry user/speaker fields, а тело сообщения проходит HTML-to-text sanitization, Discord mention neutralization, markdown escaping и length limits.
4. События от самого Headless user Puffy, созданные Discord bridge, не пересылаются обратно. Используются stable message ID для deduplication и author/source marker, если Relay/Foundry payload его сохраняет.
5. Discord → Foundry использует guild slash command /chat с обязательным message option. Команда разрешена только в одном DISCORD_CHAT_CHANNEL_ID. Вне него — ephemeral отказ без обращения к Foundry.
6. Backend повторно проверяет guild, allow-listed channel, Discord registration/authorization и ограничения длины. Клиент не может задавать Foundry author, whisper recipients, blind, roll type, speaker Actor, world или произвольные ChatMessage fields.
7. Все исходящие сообщения создаются только от заранее настроенного Headless Foundry user Puffy, как обычный публичный текстовый ChatMessage (whisper empty, blind false, фиксированный text type). В содержимом есть подпись Discord-автора.
8. Операция создания ChatMessage — отдельное узкое исключение из read-only модели ADR-0003. Общий Relay read credential остаётся read-only. Если Relay поддерживает нужную операцию, она получает отдельный narrowly-scoped credential, доступный только backend. Никакого generic Relay write proxy.
9. До реализации write-path обязательный spike должен подтвердить фактический Relay endpoint, payload, chat write scope, поведение от имени Puffy и семантику idempotency/timeout. Если Relay не поддерживает безопасную узкую операцию, implementation блокируется до отдельного решения по минимальному Foundry-side bridge.
10. Доставка и конфигурация аудируются; приватное тело и секреты не попадают в application logs. Timeout не должен приводить к слепому повтору и дублированию.

## Последствия

- У проекта появляются два независимых направления доставки, но только один разрешённый outbound message type.
- Headless visibility никогда не считается доказательством публичности; visibility проверяется по данным самого сообщения.
- DISCORD_CHAT_CHANNEL_ID отделён от DISCORD_ADMIN_CHANNEL_ID и не выбирается пользователем.
- Read-only scopes остаются неизменными. Возможность chat write не включается в общий Relay key.
- Dice roll rendering, dice execution, Item cards и Foundry rich content остаются отдельными будущими решениями с собственными privacy/security checks.
- Реализация зависит от подтверждения Relay chat-create contract; наличие chat:read не доказывает наличие chat:write/create.

## Проверка и критерии принятия

- Payload fixtures для public, whisper, blind, GM-only, roll и unknown message types получены на фактической версии Foundry/Relay.
- Privacy tests доказывают, что любое неизвестное или private visibility state блокирует outbound Discord delivery.
- /chat нельзя использовать из другого канала или guild; backend проверяет ограничения независимо от Discord UI.
- Foundry видит автора Puffy; Discord username присутствует только как безопасная подпись содержимого.
- Повтор SSE, reconnect и timeout не создают дубликаты и циклы.
- Проверены отдельный credential, минимальный scope, отсутствие generic write proxy и безопасное поведение при Relay outage.

## Статус

Предложено для согласования. Это архитектурная фиксация предлагаемого подхода, а не утверждение, что Relay chat-create API уже найден или что запись в Foundry реализована.