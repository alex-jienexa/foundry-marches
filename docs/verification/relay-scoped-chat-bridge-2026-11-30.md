# Foundry Relay scoped chat bridge — 2026-11-30

## Объём реализации

В основном репозитории foundry-marches, ветка feat/v0.3, реализованы оба направления ограниченного текстового моста:

- Discord → Foundry: Gateway MessageCreate только из настроенного guild/channel; отбрасываются bots, webhooks, system events и сообщения без текста; backend повторно проверяет allow-list; текст безопасно экранируется; Relay POST создаёт только публичное OOC-сообщение с пустым whisper list.
- Foundry → Discord: Relay SSE GET /chat/subscribe; отдельный ключ привязан к одному Relay client и обычному non-GM Foundry user через scopedUserId; дополнительно проверяются тип сообщения, roll flag, whisper и blind; неизвестные/неполные/private события блокируются; Item links/cards и сообщения от Headless Puffy не пересылаются.
- В БД добавлена migration 0010_discord_chat_bridge.sql и delivery ledger по Discord message ID. Тело сообщений в ledger не сохраняется. POST не повторяется автоматически при неоднозначном timeout, поскольку Relay не предоставляет документированный idempotency key.
- Используются отдельные credentials: FOUNDRY_RELAY_CHAT_API_KEY для записи и отдельный read key только со scope chat:subscribe. Общий read-only Relay key не получает write scopes. Широкий chat:write не применяется, так как он также разрешает delete/flush.
- Для Discord требуется DISCORD_CHAT_CHANNEL_ID; privileged Message Content Intent должен быть включён в Discord Developer Portal.

## Relay dependency: CI и публикация

Реализация Relay scopes и headless startup fix опубликована из ветки deploy/v14-headless-scoped.

- Source commit: 4e14995e183ea64c4e008469d7384a415dd2ece2.
- Workflow run: https://github.com/alex-jienexa/foundryvtt-rest-api-relay/actions/runs/46495391283 — SUCCESS.
- Подтверждённые шаги: go test ./..., Docker build и publish.
- Immutable image: ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-4e14995e183ea64c4e008469d7384a415dd2ece2.
- В image входят chat:send (только POST /chat), chat:subscribe (только GET /chat/subscribe), client+user-scoped SSE enforcement и сериализация запуска shared headless Chrome.

Успешный Relay workflow подтверждает сборку Relay, но не заменяет CI основного приложения и ручную DEV приёмку моста.

## CI основного приложения

Первый Project checks на исходном HEAD facc2366689a269b98378d71b088f899f57572e3:

- Project checks run 46406083971 — FAILURE.
- Compose, PostgreSQL 15/16/18, migration/re-run, race checks, persistence/sync integration tests, operations и documentation jobs прошли.
- Backend job остановился на проверке gofmt: src/backend/cmd/discord-bot/chat_bridge.go, chat_stream_test.go, main.go.
- go test ./... и go vet ./... были skipped из-за formatting gate и этим run не подтверждены.
- В трёх указанных файлах внесены только gofmt alignment changes отдельными commits: 0c41bdf8, 41ca353f, e8f95baf. После исправления полный Project checks run [46498255785](https://github.com/alex-jienexa/foundry-marches/actions/runs/46498255785) на commit e8f95baf завершился **success**: gofmt, go test ./..., go vet ./..., Compose, documentation, operations и PostgreSQL 15/16/18 jobs прошли. Это подтверждает кодовую проверку на e8f95baf; более поздние commits в этой документационной серии меняют только docs/PAD и имеют отдельные запуски.

## Что остаётся проверить вручную в DEV

Не отмечать TASK-021 как полностью завершённую, пока не пройдены все пункты:

1. Discord human-authored text из разрешённого канала появляется в Foundry ровно один раз; другие guild/channel, bots, webhooks и system messages игнорируются.
2. Foundry author для созданного сообщения — Headless user Puffy; сообщение публичное OOC, whisper пустой. Клиент не может подменить author/speaker/type/whisper.
3. Обычное публичное Foundry text message появляется в Discord; non-GM Relay scoped user действительно не получает whisper к другим пользователям, blind rolls и GM-only messages.
4. Unknown type, missing visibility metadata, rolls, non-empty whisper, blind и Item cards не попадают в Discord.
5. Reconnect/replayed SSE не создаёт дубликаты; сообщения Puffy не образуют echo loop.
6. Проверить ambiguous timeout Discord → Foundry: запись остаётся pending/unknown и не отправляется повторно автоматически.
7. Проверить Relay outage/recovery и поведение отдельного chat key без доступа к delete/flush.

## Безопасность и границы

- Не записывать в документацию значения API keys, Discord tokens, user secrets или содержимое .env.
- Не использовать общий Relay read key для POST.
- Не выдавать bridge credential игрокам и не использовать chat:write.
- В v1 не входят dice forwarding/execution, Item/spell/action cards, attachments, images, embeds, edits/deletes и reply/thread synchronization.
- Foundry остаётся источником истины для Actor/PF2e данных; этот мост разрешает только узкую операцию публичного ChatMessage и не расширяет Relay write proxy на другие ресурсы.