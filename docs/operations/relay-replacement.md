# Переход Foundry Marches на оригинальный Foundry REST API Relay 4.0.0

> Статус: аудит приложения выполнен; инструкция подготовлена. **Миграция не выполнялась**, production не переключался. Аудит сделан по ветке `feat/v0.3`, commit `7cfebfb996f618cde8e14de965eaebb6bc775637` (14.12.2026).
>
> Целевая версия — официальный релиз [ThreeHats Relay 4.0.0](https://github.com/ThreeHats/foundryvtt-rest-api-relay/releases/tag/4.0.0), образ `threehats/foundryvtt-rest-api-relay:4.0.0`. Не использовать `latest` для production.

## 1. Результат аудита приложения

Приложение обращается к Relay из двух Go-процессов:

- **Backend API** — пакет `internal/foundrysync/relay`, конфигурация `FOUNDRY_RELAY_BASE_URL`, `FOUNDRY_RELAY_CLIENT_ID`, `FOUNDRY_RELAY_API_KEY`.
- **Discord bot** — SSE-подписка Foundry → Discord через `FOUNDRY_RELAY_CHAT_READ_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_USER_ID` и `FOUNDRY_RELAY_HEADLESS_USER_ID`.
- Дополнительно Backend API отправляет Discord → Foundry сообщения через `FOUNDRY_RELAY_CHAT_API_KEY`.

### Используемые Relay API

| Метод | Где используется | Назначение | Статус в Relay 4.0.0 |
|---|---|---|---|
| `GET /search` | `actors.go`, `items.go` | Поиск Actor, World Items и Compendium Items | Совместим |
| `GET /get` | `client.go`, `items.go` | Чтение Actor и Item по UUID | Совместим |
| `POST /give` | `items.go` | Выдача/перемещение Item между Actor | Совместим по контракту; требуется `entity:write` |
| `POST /chat` | `chat.go` | Отправка обычного публичного OOC-сообщения из Discord | Требует изменения прав/архитектуры |
| `GET /chat/subscribe` | `discord-bot/chat_bridge.go` | SSE-поток новых сообщений Foundry | Требует адаптации клиента и прав |

Других прямых Relay HTTP endpoints, WebSocket API `/ws/api` или вызовов `/proxy-asset/*` в проверенной интеграции не обнаружено.

### Что совместимо без изменения Go-кода

- Поиск Actor и Item через `GET /search`: приложение использует `filter=Actor`, `filter=documentType:Item`, `excludeCompendiums`, `minified`, `limit`. Эти параметры поддерживаются Relay 4.0.0.
- Чтение Actor/Item через `GET /get?uuid=...`.
- Выдача предмета через `POST /give`: приложение передаёт `fromUuid`, `toUuid`, `itemUuid`, `quantity`; эти поля есть в API 4.0.0.
- Ответы Relay для этих операций остаются совместимы с текущими декодерами приложения. Тем не менее перед production cutover обязательна проверка на реальном Foundry world.

### Что НЕ совместимо без изменений

**Discord → Foundry.** В нашем Relay есть отдельный узкий scope `chat:send`, который разрешает только `POST /chat`. В оригинальном Relay 4.0.0 такого scope нет: есть общий `chat:write`, разрешающий:
- `POST /chat` — отправка сообщения;
- `DELETE /chat` — очистка всей истории чата;
- `DELETE /chat/{messageId}` — удаление отдельного сообщения.

Endpoint allowlist в 4.0.0 ограничивает URL path, но не HTTP method. Поэтому allowlist `/chat` **не отделяет POST от DELETE /chat**. Выдавать приложению `chat:write` вместо `chat:send` нельзя считать эквивалентной безопасной заменой: ключ получает право очищать историю чата. До появления отдельного узкого scope в upstream или отдельной проверенной method-фильтрации на reverse proxy направление Discord → Foundry следует отключить.

**Foundry → Discord.** В нашем Relay есть кастомный `chat:subscribe` и серверный `publicOnly=true`, который перед отправкой SSE фильтрует сообщения и выдаёт нормализованный payload. В оригинальном Relay 4.0.0:
- требуется `events:subscribe`, а не `chat:subscribe`;
- `publicOnly=true` не реализован и не является границей безопасности;
- серверная фильтрация приватности работает через Foundry user binding (`scopedUserId`) и параметр `userId`;
- SSE отдаёт исходный envelope события модуля Foundry, а не нормализованное плоское сообщение, которое сейчас ожидает `foundryChatEvent` в Discord bot.

Следовательно, текущий Discord bot не должен подключаться к этому потоку без изменения парсера и повторной проверки privacy-фильтра. Для будущего включения потребуется:
1. Перевести ключ на `events:subscribe`, ограничить его `endpointAllowlist: ["/chat/subscribe"]`, привязать к одному Relay client и к отдельному **не-GM** Foundry user через `scopedUserId`.
2. Передавать тот же Foundry user ID в `userId`. Не использовать GM ID: в 4.0.0 нет кастомной серверной логики `publicOnly`, а GM видит приватные сообщения.
3. Удалить зависимость от `publicOnly=true` и разобрать upstream envelope: событие содержит вложенные `data.eventType` и `data.data.message`; текущий код ожидает поля сообщения на верхнем уровне.
4. Сохранить fail-closed правила: только `chat-create`, обычный текст, пустой `whisper`, без roll/rich content, без сообщений от Headless пользователя. Учесть, что Foundry v14 может опускать некоторые поля со значением false; трактовку отсутствующих полей нужно определить тестами, не ослабляя проверку приватности.
5. Добавить тесты на публичное сообщение, whisper другому пользователю, whisper service-user, blind message, roll, rich content, malformed envelope и сообщение от Headless пользователя.

Поскольку Backend API сейчас требует, чтобы `DISCORD_CHAT_CHANNEL_ID` и `FOUNDRY_RELAY_CHAT_API_KEY` были заданы или пусты одновременно, на время перехода следует отключить **весь двусторонний chat bridge**. Одного выключения write key при сохранённом channel ID недостаточно.

### Разделение прав основного Backend API

Текущий DEV-код использует `GiveItem` через фиксированный `POST /give`. Для этого ранее была одобрена DEV-оговорка: использовать `entity:write`, но не выдавать её Production.

В Relay 4.0.0 есть endpoint allowlist. Поэтому DEV-ключ можно ограничить путями `/get`, `/search`, `/give`: `entity:write` будет применяться только к `/give`, а не к другим write routes. Production остаётся read-only.

## 2. Таблица новых ключей

Создавать ключи после pairing Foundry world с новым Relay, чтобы можно было сразу ограничить их правильным client ID.

| Переменная приложения | Окружение | Scopes | Endpoint allowlist | Ограничения |
|---|---|---|---|---|
| `FOUNDRY_RELAY_API_KEY` | Production | `entity:read`, `search` | `/get`, `/search` | Только чтение |
| `FOUNDRY_RELAY_API_KEY` | Development | `entity:read`, `search`, `entity:write` | `/get`, `/search`, `/give` | Единственный write route — выдача Item |
| `FOUNDRY_RELAY_CHAT_READ_API_KEY` | Оба окружения, только после адаптации к upstream | `events:subscribe` | `/chat/subscribe` | Client-bound + non-GM user-bound |
| `FOUNDRY_RELAY_CHAT_API_KEY` | Оба окружения | **Не создавать пока** | — | `chat:write` слишком широк для текущей модели |

Если Development и Production работают с одним Foundry world, у ключей будет один и тот же новый Relay client ID, но сами ключи и их scopes остаются разными. Если окружения используют разные Foundry worlds, каждый ключ ограничивается своим client ID.

Для каждого нового scoped key после создания проверить `GET /key`: в ответе должны быть ожидаемые `scopes`, `clientIds`, `userBinding` и `endpointAllowlist`. Ключ показывается при создании один раз — сразу сохранить его в соответствующий secret store.

## 3. Что не менять в Foundry Marches

При чистой замене Relay не требуется миграция PostgreSQL приложения и не нужно менять внутренний world ID приложения.

Оставить без изменений:
- `FOUNDRY_WORLD_ID` — внутренний UUID записи `foundry_worlds`, **не** Relay client ID;
- `FOUNDRY_RELAY_SECRET_REF=env:FOUNDRY_RELAY_API_KEY` — это ссылка на env secret, само значение ключа в БД не хранится;
- `FOUNDRY_SYNC_API_TOKEN`;
- `DISCORD_BOT_API_TOKEN`, Discord bot token/application ID/guild ID;
- PostgreSQL credentials, volumes и миграции приложения;
- `FOUNDRY_PUBLIC_BASE_URL`, настройки кампаний и Discord.

Обновить:
- `FOUNDRY_RELAY_CLIENT_ID` — новый client ID, выданный после pairing;
- `FOUNDRY_RELAY_API_KEY` — новый ключ для конкретного окружения;
- при необходимости `FOUNDRY_RELAY_BASE_URL`, только если публичный hostname изменится.

В текущем приложении `FOUNDRY_RELAY_API_KEY` используется только Backend API. Discord bot получает отдельные Relay chat credentials; передавать основной API key в Discord bot не нужно.

## 4. Подготовка нового Relay

### 4.1. Сохранить старую установку

До любых изменений:
1. Зафиксировать image tag/digest старого Relay, Compose-файл, env, volume/data path, Caddy config и текущий client ID.
2. Остановить старый Relay перед копированием SQLite. Скопировать весь data directory, а не только `relay.db`: сохранить также `.secrets.env`, browser logs и другие persistent files.
3. Сохранить старые env/Compose/reverse-proxy настройки отдельно от новой установки.
4. Проверить, что backup читается и SQLite integrity check проходит.
5. Старые Relay database, data directory и image не удалять до окончания rollback window.

Старая и новая версии не должны одновременно использовать одну SQLite/PostgreSQL базу. В этом плане у новой версии будет **своя чистая база**, старую базу не мигрируем.

### 4.2. Развернуть чистую 4.0.0 рядом со старой

Использовать отдельные:
- Compose project и container name;
- data directory/volume;
- env file;
- host port, например `127.0.0.1:3011`, если старый Relay занимает 3010;
- reverse-proxy upstream.

Пример основы для отдельного staging deployment (путь к volume и порт адаптировать к реальному серверу):

```yaml
services:
  relay:
    image: threehats/foundryvtt-rest-api-relay:4.0.0
    container_name: foundry-relay-v4
    restart: unless-stopped
    environment:
      APP_ENV: production
      DB_TYPE: sqlite
      TRUST_PROXY: "true" # только если перед Relay стоит reverse proxy
      # FOUNDRY_URL_ALLOWLIST: "*" # только если Foundry URL требует этого
    volumes:
      - ./data-v4:/app/data
    ports:
      - "127.0.0.1:3011:3010"
```

Не копировать старый Relay data directory в `./data-v4`. После первого старта Relay создаст собственные секреты в `/app/data/.secrets.env`.

Если Relay стоит за Caddy/nginx/Traefik, включить `TRUST_PROXY=true`; reverse proxy должен корректно добавлять клиентский IP в `X-Forwarded-For`. Не выставлять staging port в публичный интернет.

`FOUNDRY_URL_ALLOWLIST` нужен, если Headless Chrome должен обращаться к localhost, Tailscale/CGNAT или private IPv6 адресу. Для публичного Foundry URL с публичным IP он обычно не нужен. Не ставить `*` без необходимости.

### 4.3. Создать новый Relay account и настроить Headless

1. Открыть новый Relay dashboard и создать новый admin account.
2. В меню **Credentials** добавить Foundry credential: URL Foundry, имя GM-пользователя и пароль. Указать World title или world ID, если Foundry содержит несколько worlds.
3. После pairing открыть **Connections**, назначить credential нужному world и включить **Auto-start**.
4. Проверить, что credential успешно расшифровывается и Headless сессия запускается.

Важное отличие от старого runbook: оригинальный Relay 4.0.0 хранит Foundry URL/username/password как encrypted stored credentials, а ключ шифрования `CREDENTIALS_ENCRYPTION_KEY` создаётся/сохраняется в `<DATA_DIR>/.secrets.env`. **Переменная `FOUNDRY_USER_ID` не является настройкой upstream 4.0.0 для выбора Headless пользователя.** Пользователь Headless выбирается через сохранённые Foundry credentials (GM username). Поэтому не переносить старую инструкцию `FOUNDRY_USER_ID` в новый Compose.

Сохранить новый `.secrets.env` в резервной копии и ограничить доступ к нему. Если потерять файл с `CREDENTIALS_ENCRYPTION_KEY`, Relay не сможет расшифровать сохранённые пароли — их придётся ввести заново. Для чистой установки это новый независимый секрет; старый файл нужен только для восстановления старого Relay.

## 5. Pairing и выпуск ключей

1. Установить/обновить Foundry REST API module до **4.0.0** в нужном Foundry world. Для новых user-bound stream возможностей использовать модуль 4.0.0, а не полагаться на совместимость старого модуля.
2. В настройках модуля указать новый Relay WebSocket URL: `wss://relay.jiene.ru/relay` (если hostname остаётся прежним).
3. Выполнить pairing с новым Relay account из обычного GM browser. Убедиться, что world появился на странице **Connections** и подключён.
4. Скопировать новый Relay client ID. Он заменит прежний `FOUNDRY_RELAY_CLIENT_ID`; не путать его с `FOUNDRY_WORLD_ID` приложения.
5. Создать отдельные Production и Development scoped keys по таблице выше.
6. Для DEV-ключа задать endpoint allowlist `/get`, `/search`, `/give`. Для Production — только `/get`, `/search`.
7. Вызвать `GET /key` каждым ключом и сверить scopes, client restriction и endpoint allowlist.

Пример проверки ключа (не вставлять реальный ключ в shell history на общей машине):

```sh
curl -fsS https://relay.jiene.ru/key \
  -H 'x-api-key: <NEW_SCOPED_KEY>'
```

## 6. Проверка API до переключения приложения

После pairing и создания ключей проверить на staging/test Foundry world:

1. `GET /search?clientId=<CLIENT_ID>&filter=Actor&excludeCompendiums=true&minified=true&limit=500`.
2. `GET /get?clientId=<CLIENT_ID>&uuid=Actor.<ACTOR_ID>`.
3. `GET /search?clientId=<CLIENT_ID>&query=<ITEM_QUERY>&filter=documentType:Item&limit=500`.
4. `GET /get?clientId=<CLIENT_ID>&uuid=<ITEM_UUID>`.
5. Для DEV key — тестовый `POST /give` с контролируемым Item и Actor, затем read-back через `GET /get`.
6. Для DEV key проверить отрицательные права: `POST /create`, `PUT /update`, `DELETE /delete`, `POST /remove` должны получить отказ из-за endpoint allowlist.
7. Для Production key убедиться, что `POST /give` запрещён.
8. Проверить Headless auto-start и повторный запрос после остановки неактивной сессии.

Не выполнять тестовые write операции на реальных персонажах без отдельного согласования; использовать тестовый Actor/Item.

## 7. Cutover

1. Согласовать окно обслуживания. Сохранить финальную копию старого Relay data/config и проверить её.
2. Остановить процессы Foundry Marches API и Discord bot на время изменения env и pairing. PostgreSQL приложения не трогать.
3. Остановить старый Relay. Не удалять его контейнер, image, DB или volume.
4. Переключить Caddy upstream `relay.jiene.ru` на новый Relay port. Проверить конфигурацию Caddy и reload. Публичный HTTPS hostname и сертификат оставить прежними.
5. Убедиться, что Foundry world paired с новым Relay и подключён. Если после обновления module pairing не сохранился — выполнить pairing заново.
6. Обновить Production `.env.prod` и Development `.env.dev`: новый `FOUNDRY_RELAY_CLIENT_ID` и соответствующий новому Relay `FOUNDRY_RELAY_API_KEY`. Оставить `FOUNDRY_WORLD_ID` и `FOUNDRY_RELAY_SECRET_REF` без изменений.
7. На время первого запуска оставить пустыми `DISCORD_CHAT_CHANNEL_ID`, `FOUNDRY_RELAY_CHAT_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_USER_ID`, `FOUNDRY_RELAY_HEADLESS_USER_ID`. Это временно отключает обе стороны chat bridge, несовместимые с upstream без изменений кода.
8. Запустить DEV Backend API. Проверить `/api/internal/discord/integration-status`, Actor sync, поиск/чтение Items и DEV-only операции выдачи Item.
9. Запустить Production Backend API с read-only key. Проверить integration status и read-only sync. В Production не выдавать `entity:write`; операции Item write должны оставаться недоступны до отдельного решения.
10. Запустить Discord bot и проверить обычные Discord функции, не зависящие от Relay chat bridge.
11. Проверить логи на 401/403/404/429, ошибки pairing/headless, число найденных Actor и результаты sync. После успешной проверки возобновить расписание синхронизации.

## 8. Возврат chat bridge

Не включать chat bridge только заменой названий scopes.

- **Foundry → Discord:** сначала адаптировать `chat_bridge.go` к upstream SSE envelope, использовать отдельный ключ `events:subscribe` с `endpointAllowlist: ["/chat/subscribe"]`, client binding и non-GM user binding. Затем провести privacy acceptance.
- **Discord → Foundry:** сначала получить upstream scope, эквивалентный нашему `chat:send`, либо согласовать и проверить method-level запрет DELETE на reverse proxy. Не использовать `chat:write` без дополнительной защиты. Если делать reverse-proxy method filter, он должен блокировать `DELETE /chat` и `DELETE /chat/*`, а прямой доступ к Relay мимо proxy должен быть закрыт.
- После адаптации разделить конфигурацию channel/read/write так, чтобы можно было включать каждое направление независимо. Сейчас Backend API требует совместного наличия `DISCORD_CHAT_CHANNEL_ID` и `FOUNDRY_RELAY_CHAT_API_KEY`.

## 9. Rollback

Чистая установка позволяет откатить DNS/proxy и приложение без восстановления старой БД поверх новой.

1. Остановить новую версию Relay и приложение, использующее новые ключи.
2. Вернуть Caddy upstream на старый Relay port и запустить старый контейнер с прежним image/config и прежним data directory.
3. Вернуть прежние `FOUNDRY_RELAY_CLIENT_ID` и `FOUNDRY_RELAY_API_KEY` в env приложений.
4. Если Foundry module уже paired с новым Relay, выполнить pairing с прежним Relay account заново: новый pairing token может заменить старый token в browser storage.
5. Проверить старый Relay, client connection, Headless и `/integration-status`.
6. Не удалять новую установку: сохранить её логи и БД для разбора причины отката.

Не выполнять `docker compose down -v`, Docker volume prune или удаление старого data directory в ходе миграции.

## 10. Условия завершения

- [ ] Новый Relay работает на официальном образе 4.0.0 с отдельной чистой базой.
- [ ] Старый Relay data directory, secrets, image и Compose config сохранены для rollback.
- [ ] Foundry module 4.0.0 paired с новым Relay.
- [ ] Headless credential создан в dashboard, Auto-start включён, Headless login успешен.
- [ ] Production key имеет только `entity:read` и `search`, ограничен `/get` и `/search`.
- [ ] Development key имеет `entity:read`, `search`, `entity:write`, но endpoint allowlist допускает write только на `/give`.
- [ ] Backend API успешно выполняет Actor search/get, Item search/get и DEV-only give/read-back.
- [ ] Production остаётся read-only.
- [ ] Chat bridge выключен до отдельной upstream-совместимой реализации и privacy-приёмки.
- [ ] Production и Development используют новый Relay client ID и разные API keys.
- [ ] Rollback procedure и повторный pairing со старым Relay понятны и доступны.

## Официальные материалы

- [Relay 4.0.0 release](https://github.com/ThreeHats/foundryvtt-rest-api-relay/releases/tag/4.0.0)
- [Migration to 4.0.0](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/migration-v4.md)
- [Headless sessions and auto-start](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/headless-sessions.md)
- [Scoped API keys](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/scoped-keys.md)
- [Chat API and SSE](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/api/chat.md)
- [Search API](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/api/search.md)
