---
id: TASK-021
title: Двусторонний текстовый мост Foundry Chat ↔ Discord
status: in_progress
priority: medium
assignee: unassigned
created_at: '2026-11-29'
updated_at: '2026-11-30'
estimate: null
parent: null
depends_on:
- TASK-002
- TASK-003
requirement_ids: []
files_owned:
- src/backend/
- tests/
- docs/
labels:
- foundry
- discord
- sse
- chat
- privacy
- v0.3
---

# TASK-021 — Foundry Chat ↔ Discord: обычные публичные текстовые сообщения

## Цель и границы первой версии

Выделенный Discord-канал является общим чатом кампании. Все обычные сообщения пользователей, написанные в нём, автоматически отправляются в Foundry от имени Headless-пользователя Puffy. Обычные публичные текстовые сообщения Foundry транслируются в тот же Discord-канал. Slash command не требуется.

Конфигурация использует отдельный DISCORD_CHAT_CHANNEL_ID, не совпадающий автоматически с мастер-каналом аудита DISCORD_ADMIN_CHANNEL_ID. Discord → Foundry включается только при совместной настройке этого channel ID и отдельного Relay chat-send API key.

## Направление Discord → Foundry (первая реализуемая часть)

- Discord Gateway MessageCreate handler принимает только обычные human-authored messages из точного DISCORD_CHAT_CHANNEL_ID и настроенного DISCORD_GUILD_ID.
- Игнорировать сообщения ботов, webhook, system events и сообщения без текстового тела. Вложения, изображения, Discord embeds и edits/deletes не входят в v1.
- Для чтения content включить Guild Messages + Message Content intents в коде и privileged Message Content Intent в Discord Developer Portal. Если channel ID не настроен, privileged intent не запрашивать.
- В Foundry текст отображается как <strong>[Discord display name]</strong>: message. Display name берётся из guild nickname, затем global name/username; все пользовательские данные HTML-экранируются.
- Backend повторно проверяет guild ID, точный channel ID, Discord snowflake IDs, имя и размер текста. Пользователь не может выбрать Foundry user, speaker, message type, whisper recipients или другие поля Relay.
- Relay endpoint: POST /chat?clientId=...; body задаёт только content, chatType=0 (OOC) и пустой whisper array. userId намеренно не передаётся, чтобы Relay использовал текущую Headless Foundry session user (ожидается Puffy; подтвердить ручным DEV тестом).
- Для записи использовать отдельный FOUNDRY_RELAY_CHAT_API_KEY, созданный в Relay с chat:send и привязанный к единственному настроенному clientId. Не использовать общий read key и не выдавать entity:write, roll:execute или другие write scopes.
- API key доступен только backend. Discord bot общается только с защищённым внутренним backend endpoint через DISCORD_BOT_API_TOKEN.
- Таблица discord_chat_bridge_messages хранит только Discord message ID, sender/channel IDs, статус и Foundry message ID; тело сообщения не сохраняется.
- Relay POST не повторять автоматически: API не документирует idempotency key, а timeout может случиться после создания сообщения. Повторный Discord event блокируется по уникальному message ID; pending/unknown outcome требует ручной сверки.
- Защититься от цикла: Foundry-originated event от Puffy, созданный мостом, не должен обратно публиковаться в Discord (при реализации обратного направления).

## Направление Foundry → Discord

- Использовать Relay GET /chat/subscribe (chat:subscribe) и/или проверенный SSE transport TASK-002; не опрашивать Relay на каждое сообщение.
- Relay chat events содержат author, speaker, content, type, whisper, flags и isRoll. События читаются с правами обычного Foundry user, поэтому Relay не должен отдавать сообщения, которые этот пользователь не видит. Дополнительный fail-closed фильтр требует type=base, isRoll=false, непустое/присутствующее поле whisper с пустым массивом; если blind присутствует и true — событие отклоняется.
- В DEV проверить на реальном Foundry v14, что non-GM scoped user не получает whisper к другим пользователям, blind rolls и GM-only сообщения; отдельно проверить, что собственные whisper observer-user отклоняются фильтром.
- Whisper, blind, GM-only, self-only, rolls и неизвестные типы не пересылать в общий Discord-канал. Для дополнительной гарантии все не-roll сообщения с непустым whisper array также отбрасываются. Roll forwarding остаётся вне v1.
- Безопасно преобразовывать Foundry HTML в plain text/ограниченный Discord markdown, neutralize mentions и ограничивать длину.
- Дедупликация по Foundry ChatMessage ID; повтор SSE/reconnect не должен создавать дубли.

## Безопасность и приватность

- Headless user имеет более широкую видимость, чем обычный игрок. Нельзя использовать факт доставки события Puffy как доказательство публичности.
- Outbound Discord messages принимаются только в одном allow-listed channel; backend повторно проверяет канал независимо от Discord Gateway filter.
- Foundry write key изолирован от read-only key и ограничен chat:send + одним Relay client. Никакого generic Relay write proxy.
- Не логировать текст сообщений и credentials. Держать отдельный audit/delivery ledger без тел сообщений.
- Никаких whisper, blind, roll execution, speaker Actor или произвольных Foundry fields из Discord.

## Явно отложено

- Dice roll rendering/forwarding Foundry → Discord, включая public/whisper/blind handling — отдельная проверка payload и privacy model.
- Запуск бросков из Discord — не реализуется.
- Пересылка ссылок на способности, заклинания и другие Foundry Items/Chat cards — отдельная проверка document types, UUID/permissions и безопасного рендеринга.
- Вложения, изображения, видео, аудио, rich embeds, edit/delete synchronization и reply/thread semantics — вне первой версии.

## Этапы реализации

1. **Discord → Foundry:** gateway listener, one-channel allow-list, backend validation, isolated Relay chat sender, at-most-once reservation and text sanitization реализованы; требуется CI и DEV verification, включая проверку автора Puffy.
2. **Foundry → Discord:** player-scoped SSE consumer (scopedUserId + explicit userId), chat:subscribe-only key, allowlisted public text event policy, HTML-to-text conversion, Item-link/card suppression, author echo suppression and bounded in-memory deduplication реализованы; требуется DEV privacy acceptance.
3. **Acceptance:** два пользователя, channel allow-list, Message Content Intent, Puffy identity, non-GM source permission filtering, private message suppression, reconnect/retry/unknown outcome, no echo loop.

## Acceptance criteria

- [ ] Все обычные пользовательские текстовые сообщения из настроенного Discord-канала появляются в Foundry от имени Puffy с подписью Discord display name.
- [ ] Сообщения из других каналов/guild, боты, webhooks и system events не отправляются в Foundry.
- [ ] В Foundry всегда создаётся только публичное OOC сообщение с пустым whisper list; пользователь не может влиять на Foundry author/type/speaker/whisper.
- [ ] API повторно проверяет channel/guild IDs; Relay write key доступен только backend и имеет chat:send scope для одного clientId.
- [ ] HTML injection, mention markup, oversized content и control chars безопасно обрабатываются.
- [ ] Повторное получение того же Discord message ID не создаёт дубликат; timeout/unknown outcome не приводит к автоматическому повтору.
- [ ] Публичное обычное Foundry text message появляется в Discord ровно один раз; SSE key bound to a non-GM Foundry user/client and privacy policy is tested.
- [ ] Whisper, blind, GM-only, self-only, roll и unknown visibility states не появляются в Discord.
- [ ] Сообщения Puffy, созданные Discord bridge, не отражаются обратно.
- [ ] Интеграционные тесты покрывают allow-list, sanitization, delivery ledger, Relay failure, privacy fail-closed и deduplication.
- [ ] Dice rolls и Item cards не реализуются в первой версии.

## Примечания

Официальная Relay API reference подтверждает POST /chat (в текущей версии требует chat:write) и GET /chat/subscribe (требует только chat:subscribe). Отдельные scopes chat:send (только POST /chat) и chat:subscribe (только GET /chat/subscribe) подготовлены в ветке Relay feat/chat-send-scope, но ещё не слиты/развёрнуты. В этой ветке также добавлены enforcement client+user scope для SSE, отказ от override userId и fail-closed whisper/blind filtering. Write key должен быть ограничен одним clientId. SSE read key должен иметь только chat:subscribe и быть привязан к одному clientId и non-GM scopedUserId; этот же userId передаётся явно. В feat/v0.3 реализованы оба направления, но CI/DEV acceptance pending. Реальный DEV тест должен подтвердить фильтрацию whisper/blind/GM-only и авторство Puffy.