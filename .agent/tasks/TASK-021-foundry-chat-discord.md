---
id: TASK-021
title: Двусторонний текстовый мост Foundry Chat ↔ Discord
status: backlog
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

Сделать отдельный Discord-канал двусторонним текстовым мостом для обычных публичных сообщений Foundry. В первой версии поддерживаются только текстовые сообщения. Интеграция не является универсальным прокси Foundry и не должна раскрывать информацию, доступную Headless GM, но скрытую от игроков.

Конфигурация использует отдельный DISCORD_CHAT_CHANNEL_ID. Он не совпадает автоматически с мастер-каналом аудита (DISCORD_ADMIN_CHANNEL_ID).

## Направление Foundry → Discord

- Использовать уже проверенный SSE/hooks transport TASK-002; не опрашивать Relay на каждое сообщение.
- Определить фактический hook/event type и payload на Foundry v14/PF2e, сохранить обезличенные fixtures и написать отдельный handler обычных chat messages.
- Публиковать только сообщения, которые достоверно являются общедоступными: отсутствие адресатов whisper, blind=false, допустимый обычный chat type и достаточные метаданные видимости.
- Политика fail-closed: если privacy fields отсутствуют, противоречат друг другу или тип события неизвестен, сообщение не публикуется. Нельзя считать сообщение публичным только потому, что его получил Headless GM.
- Whisper, blind rolls, GM-only, self-only и иные адресные/скрытые сообщения никогда не пересылаются в общий Discord-канал.
- Сообщение отображается как **[ИМЯ_АВТОРА]**: текст; имя берётся из Foundry author/speaker metadata, не из недоверенного HTML тела.
- Преобразовывать Foundry HTML в безопасный Discord plain text/ограниченный markdown; экранировать mentions, markdown и управляющие символы, ограничивать длину.
- Не пересылать обратно сообщения, созданные самим Headless-пользователем Puffy через Discord bridge. Использовать author user ID и, если поддерживается, явный source marker.
- Дедупликация по стабильному Foundry ChatMessage ID; повтор SSE/reconnect не должен создавать повторные Discord сообщения. Обработать edits/deletes/redactions отдельной политикой; до её реализации неизвестные изменения не публиковать как новые сообщения.

## Направление Discord → Foundry

- Зарегистрировать guild slash command /chat message:<текст>. Это именно Discord Application Command, а не парсер произвольного текста в канале.
- Команда работает только в канале DISCORD_CHAT_CHANNEL_ID; в любом другом канале бот отвечает ephemeral отказом и не обращается к Relay.
- Проверять guild, Discord user registration, допустимость отправки и длину сообщения на backend, а не только в обработчике бота.
- Автор Foundry-сообщений всегда — заранее настроенный Headless Foundry user Puffy. Discord-пользователь не может выбрать автора, тип сообщения, whisper recipients, blind flag, speaker Actor или произвольные Foundry поля.
- Текст отображается в Foundry от имени Puffy с явной подписью Discord-автора: **[ИМЯ_ПОЛЬЗОВАТЕЛЯ]:** сообщение (в Foundry хранится безопасно сформированный HTML).
- Создавать только обычное публичное текстовое ChatMessage: пустой whisper recipients, blind=false, фиксированный допустимый текстовый type. Все значения privacy/type должны задаваться сервером, не клиентом.
- Проверить точный Relay endpoint, payload и scope для создания ChatMessage. Нельзя предполагать, что наличие chat:read означает возможность записи.
- Если Relay поддерживает write: использовать отдельный narrowly-scoped credential для операции создания публичного chat message, не добавлять write scope к общему read credential. Credential доступен только backend, не Discord bot command payload и не игрокам.
- Если Relay не поддерживает безопасное создание сообщения, остановиться на отдельном техническом spike для минимального Foundry-side bridge; не вводить generic write proxy и не обходить права Foundry.
- После отправки читать/получать результат либо подтверждение Relay и безопасно обрабатывать timeout без слепого повтора. Идемпотентность/защита от двойной отправки обязательна.
- Ошибки Foundry/Relay возвращать пользователю ephemeral; не подтверждать доставку до подтверждения результата.

## Безопасность и приватность

- Headless user имеет более широкую видимость, чем обычный игрок. Нельзя использовать его видимость как критерий публикации.
- Для inbound событий нужна положительная проверка public visibility по полям фактического Foundry payload; неизвестное состояние означает drop + диагностический лог без тела/секретов.
- Outbound разрешён только в один настроенный публичный текстовый канал. Никакого выбора канала, получателей, whisper или GM mode пользователем.
- Защититься от циклов Foundry → Discord → Foundry → Discord.
- Не логировать приватное тело сообщения и credentials. Аудировать конфигурацию канала и административные изменения.
- Отделить read-only Relay credentials для событий/снимков от единственной write capability для создания публичного ChatMessage.

## Явно отложено

- Трансляция бросков кубов Foundry → Discord, включая public/whisper/blind roll handling — отдельная проверка payload и privacy model.
- Запуск бросков из Discord/Foundry от Discord-пользователя — не реализуется в TASK-021; возможен только в будущем отдельным решением и отдельным security review.
- Пересылка ссылок на способности, заклинания и другие Foundry Items/Chat cards — отдельная проверка типов документов, UUID/permissions, безопасного рендеринга и доступности ссылок.
- Вложения, изображения, видео, аудио, rich embeds, edit/delete synchronization и reply/thread semantics — вне первой версии до отдельной спецификации.

## Этапы реализации

1. **Spike / payload discovery:** собрать реальные публичные, whisper, blind и roll event payloads с Foundry v14; подтвердить Relay chat-create API/scope и способ идентифицировать Puffy. Никакой код записи до подтверждения контракта.
2. **Inbound read-only:** typed SSE handler, public-only policy, safe text conversion, deduplication и Discord delivery.
3. **Outbound public text:** /chat channel allow-list, backend authorization, фиксированный public ChatMessage create от Puffy, отдельный credential/endpoint, idempotency и read-back.
4. **Acceptance:** два пользователя Foundry и Discord, приватные/GM-only тестовые сообщения, повтор SSE, reconnect, ошибки Relay, запрещённый канал, циклическая доставка и подтверждение автора Puffy.

## Acceptance criteria

- [ ] Публичное обычное Foundry text message появляется в единственном настроенном Discord-канале ровно один раз.
- [ ] Whisper, blind, GM-only и сообщения с неизвестной/неполной visibility metadata не появляются в Discord.
- [ ] Автор Foundry корректно отображается; сообщения от Puffy, созданные bridge, не отражаются обратно.
- [ ] /chat message принимается только в allow-listed Discord channel; в других каналах команда ничего не пишет в Foundry.
- [ ] Сообщение, отправленное через Discord, создаётся в Foundry автором Puffy и содержит безопасную подпись Discord-автора.
- [ ] Пользователь не может задать whisper, blind, roll type, speaker Actor, канал назначения или произвольные поля ChatMessage.
- [ ] Общий read credential остаётся read-only; chat write capability изолирована и ограничена созданием публичного текста.
- [ ] Retry/reconnect/timeout не создаёт дубликаты и не вызывает цикл пересылки.
- [ ] Интеграционные тесты покрывают privacy fail-closed, allow-list, authorization, deduplication, formatting и Relay failure.
- [ ] Отложенные dice rolls и Item cards не реализуются и не включаются в acceptance первой версии.

## Примечания

SSE/hooks transport end-to-end проверен в TASK-002; прикладные event handlers ещё не реализованы. До начала write-части обязательно подтвердить, что используемый Relay действительно предоставляет узкую операцию создания ChatMessage и может аутентифицировать её как Puffy.