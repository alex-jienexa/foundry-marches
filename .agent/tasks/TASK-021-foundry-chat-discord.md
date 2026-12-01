---
id: TASK-021
title: Двусторонний текстовый мост Foundry Chat ↔ Discord
status: done
priority: medium
assignee: unassigned
created_at: '2026-11-29'
updated_at: '2026-12-01'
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
- Relay subscription использует `GET /chat/subscribe?publicOnly=true` с отдельным ключом `chat:subscribe`, привязанным к одному clientId. В public-only режиме Relay проверяет privacy metadata на сервере и строит allowlisted payload до SSE delivery; Foundry user binding для этого режима не требуется.
- `FOUNDRY_RELAY_CHAT_READ_USER_ID` может указывать на GM User ID. Бот передаёт этот ID как `userId` вместе с обязательным `publicOnly=true`; Relay не использует его для расширения видимости. `FOUNDRY_RELAY_HEADLESS_USER_ID` остаётся отдельной настройкой для подавления echo Puffy.
- Дополнительный fail-closed фильтр бота требует type=base, isRoll=false, blind=false, присутствующее пустое whisper array, message ID и author ID; неизвестные/неполные события отклоняются.
- В DEV проверить на реальном Foundry v14, что обычный публичный OOC текст доставляется, а whispers, blind rolls, dice rolls, IC/emote и GM-only/private события не появляются в Discord.
- Whisper, blind, GM-only, self-only, rolls и неизвестные типы не пересылать в общий Discord-канал. Для дополнительной гарантии все не-roll сообщения с непустым whisper array также отбрасываются. Roll forwarding остаётся вне v1.
- Безопасно преобразовывать Foundry HTML в plain text/ограниченный Discord markdown, neutralize mentions и ограничивать длину.
- Дедупликация по Foundry ChatMessage ID; повтор SSE/reconnect не должен создавать дубли.
- Relay SSE не является durable queue и не воспроизводит пропущенные события после offline; reconnect восстанавливает live-подписку, но не гарантирует offline catch-up или exactly-once между перезапусками процесса.
- Перед отправкой в Discord экранируются markdown-ссылки, заголовки, цитаты и списки; AllowedMentions остаётся пустым, чтобы содержимое не вызывало ping.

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

1. **Discord → Foundry — implementation complete:** Gateway MessageCreate listener, one-guild/channel allow-list, backend re-validation, HTML escaping, dedicated Relay POST `/chat` client, public OOC-only payload, delivery ledger keyed by Discord message ID and no automatic retry after ambiguous timeout.
2. **Foundry → Discord — implemented:** bot requests `publicOnly=true`, validates the flattened allowlisted payload again, rejects missing privacy markers and Puffy echoes, and retains reconnect/deduplication behavior. No dedicated non-GM Foundry user is required.
3. **Relay dependency — merged and manually verified:** `deploy/v14-headless-scoped` includes the public-only SSE mode and the Foundry V14 payload compatibility fix (PR #13, merge commit `1641b88`). It accepts the observed public V14 `type=base`, `whisper=[]` event even when `blind`/`style` are omitted, continues rejecting non-empty whisper lists, and formats character authors as `[Character Name (User Name)]`. The Relay key is restricted to one client and `chat:subscribe` only; no `scopedUserId` is required for `publicOnly=true`.
4. **Acceptance — complete 2026-12-01:** owner confirmed that the chat bridge works end to end after the Foundry V14 Relay correction. Main repository Project checks run `46616968838` passed on branch HEAD `a8e81c1`; Relay PR #13 was merged. The verification record is `docs/verification/chat-bridge-2026-12-01.md`.

## Acceptance criteria

- [x] Все обычные пользовательские текстовые сообщения из настроенного Discord-канала появляются в Foundry от имени Puffy с подписью Discord display name.
- [ ] Сообщения из других каналов/guild, боты, webhooks и system events не отправляются в Foundry.
- [ ] В Foundry всегда создаётся только публичное OOC сообщение с пустым whisper list; пользователь не может влиять на Foundry author/type/speaker/whisper.
- [ ] API повторно проверяет channel/guild IDs; Relay write key доступен только backend и имеет chat:send scope для одного clientId.
- [ ] HTML injection, mention markup, oversized content и control chars безопасно обрабатываются.
- [ ] Повторное получение того же Discord message ID не создаёт дубликат; timeout/unknown outcome не приводит к автоматическому повтору.
- [ ] Публичное обычное Foundry OOC text message появляется в Discord; read key bound to one Relay client and scoped only to `chat:subscribe`.
- [ ] Бот запрашивает Relay с `publicOnly=true`; `FOUNDRY_RELAY_CHAT_READ_USER_ID` может быть GM ID, отдельный Non-GM Foundry user не нужен.
- [ ] Whisper, blind, GM-only/private, roll, IC/emote и unknown visibility states не появляются в Discord.
- [ ] Сообщения Puffy, созданные Discord bridge, не отражаются обратно.
- [ ] Интеграционные тесты покрывают allow-list, sanitization, delivery ledger, Relay failure, privacy fail-closed и deduplication.
- [ ] Dice rolls и Item cards не реализуются в первой версии.

## Примечания

Relay implementation is published from `deploy/v14-headless-scoped` (commit `4e14995e183ea64c4e008469d7384a415dd2ece2`); do not refer to the older `feat/chat-send-scope` branch as the deployment source. The immutable image is `ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-4e14995e183ea64c4e008469d7384a415dd2ece2`. `chat:send` grants POST `/chat` only; `chat:subscribe` grants GET `/chat/subscribe` only and enforces client+user scoping. The bridge write key must be restricted to one client and available only to the backend. The SSE key must have only `chat:subscribe` and be restricted to the same client. The bot must explicitly request `publicOnly=true`; no non-GM `scopedUserId` is required for this server-side public-only mode. `FOUNDRY_RELAY_CHAT_READ_USER_ID` may contain the GM User ID. The Relay workflow passed, but the main application's CI and manual DEV privacy/author acceptance are tracked separately. Never use broad `chat:write` for the bridge.

## Завершение — 2026-12-01

- Владелец подтвердил работоспособность чата после исправления фактического Foundry V14 event payload в Relay.
- Для публичного сообщения V14 допускается отсутствие сериализованных `blind=false` и `style`, если документ имеет `type=base`, `whisper=[]`, а rolls отсутствуют/пусты. Relay формирует нормализованный allowlisted payload с `blind=false` и `isRoll=false`.
- Сообщения с непустым `whisper` по-прежнему блокируются; в проверенной последовательности это включало сообщения только ГМу, вслепую и только себе.
- Персонажные сообщения публикуются с автором `[Имя-Персонажа (Пользователь)]`; Relay передаёт только публичный alias и не раскрывает actor/scene/token identifiers.
- Relay PR #13 merged: `1641b88e14bb2f3ae3000e033dabb1a27c42d081`.
- Main repository Project checks: run [46616968838](https://github.com/alex-jienexa/foundry-marches/actions/runs/46616968838), success on `a8e81c1fadd06aead9d9f7e6445aa740449e1827`.
- Remaining product release gates (TASK-014/TASK-018 and explicit deployment approval) are separate from completion of this feature.
