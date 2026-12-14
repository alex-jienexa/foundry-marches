# Переход Foundry Marches на оригинальный Foundry REST API Relay 4.0.0

> Статус: адаптация к upstream Relay 4.0.0 подготовлена в ветке `feat/relay-v4-adaptation`. Базовый срез — `main` после merge PR #7. **Миграция Relay и production cutover не выполнялись**; требуется DEV-проверка с реальным Relay 4.0.0.
>
> Целевая версия — официальный релиз [ThreeHats Relay 4.0.0](https://github.com/ThreeHats/foundryvtt-rest-api-relay/releases/tag/4.0.0), образ `threehats/foundryvtt-rest-api-relay:4.0.0`. Не использовать `latest` для production.

## 1. Результат аудита приложения

Приложение обращается к Relay из двух Go-процессов:

- **Backend API** — пакет `internal/foundrysync/relay`, конфигурация `FOUNDRY_RELAY_BASE_URL`, `FOUNDRY_RELAY_CLIENT_ID`, `FOUNDRY_RELAY_API_KEY`.
- **Discord bot** — SSE-подписка Foundry → Discord через `FOUNDRY_RELAY_CHAT_READ_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_USER_ID` и `FOUNDRY_RELAY_HEADLESS_USER_ID`; для подавления echo также передаётся `FOUNDRY_RELAY_CHAT_WRITE_USER_ID`.
- **Backend API** отправляет Discord → Foundry через `FOUNDRY_RELAY_CHAT_API_KEY` и `FOUNDRY_RELAY_CHAT_WRITE_USER_ID`.

### Используемые Relay API

| Метод | Где используется | Назначение | Статус в Relay 4.0.0 |
|---|---|---|---|
| `GET /search` | `actors.go`, `items.go` | Поиск Actor, World Items и Compendium Items | Совместим |
| `GET /get` | `client.go`, `items.go` | Чтение Actor и Item по UUID | Совместим |
| `POST /give` | `items.go` | Выдача/перемещение Item между Actor | Совместим по контракту; требуется `entity:write` |
| `POST /chat` | `chat.go` | Отправка публичного OOC-сообщения от user-bound integration user | Совместим после выдачи `chat:write` и reverse-proxy guard |
| `GET /chat/subscribe` | `discord-bot/chat_bridge.go` | SSE-поток сообщений, доступных integration user | Совместим с `events:subscribe` и non-GM user binding |

Других прямых Relay HTTP endpoints, WebSocket API `/ws/api` или вызовов `/proxy-asset/*` в проверенной интеграции не обнаружено.

### Что совместимо без изменения Go-кода

- Поиск Actor и Item через `GET /search`: приложение использует `filter=Actor`, `filter=documentType:Item`, `excludeCompendiums`, `minified`, `limit`. Эти параметры поддерживаются Relay 4.0.0.
- Чтение Actor/Item через `GET /get?uuid=...`.
- Выдача предмета через `POST /give`: приложение передаёт `fromUuid`, `toUuid`, `itemUuid`, `quantity`; эти поля есть в API 4.0.0.
- Ответы Relay для этих операций остаются совместимы с текущими декодерами приложения. Тем не менее перед production cutover обязательна проверка на реальном Foundry world.

### Совместимость Chat bridge после адаптации приложения

**Discord → Foundry.** В upstream 4.0.0 нет старого узкого scope `chat:send`. Используется `chat:write`, который разрешает `POST /chat`, `DELETE /chat` (очистка всей истории) и `DELETE /chat/{messageId}`. Приложение теперь передаёт `userId`, соответствующий `scopedUserId` ключа, и использует отдельный key с `endpointAllowlist: ["/chat"]`. Точный allowlist исключает `/chat/{messageId}`, но не может различить POST и DELETE на точном пути `/chat`.

Поэтому для сохранения безопасной отправки обязателен method-level guard на reverse proxy: блокировать все `DELETE /chat*` (405), оставляя `POST /chat`. Прямой доступ к Relay в обход proxy должен быть закрыт. Пример Caddy:

```caddyfile
@relayChatFlush {
    path /chat*
    method DELETE
}
respond @relayChatFlush "Method not allowed" 405
```

Без этой блокировки нельзя включать Discord → Foundry.

**Foundry → Discord.** Используется upstream `events:subscribe`, а не кастомный `chat:subscribe`. Ключ привязан к одному Relay client и к обычному **не-GM** Foundry user через `scopedClientId` и `scopedUserId`; allowlist — только `/chat/subscribe`. Приложение передаёт `userId`, но Relay принудительно применяет значение из ключа. `publicOnly=true` в upstream не используется.

SSE в upstream 4.0.0 передаёт плоский объект ChatMessage (`id`, `content`, `type`, `author`, `speaker`, `whisper`, `blind`, `isRoll`, `rolls` и т. д.). Текущий `foundryChatEvent` уже декодирует именно эту форму, поэтому менять envelope-парсер не требуется. Но user-bound stream может включать whisper, адресованный integration user; Discord bot продолжает fail-closed проверку `whisper=[]`, `blind=false`, `isRoll=false`, `type=base` и обязательных полей. Ключ нельзя привязывать к GM, иначе сам Relay законно передаст этому пользователю приватные сообщения.

Для исключения циклов bot отбрасывает сообщения от Headless user и от пользователя, указанного в `FOUNDRY_RELAY_CHAT_WRITE_USER_ID` (автор сообщений, созданных Discord bridge).

Оба направления теперь включаются независимо: `DISCORD_CHAT_CHANNEL_ID` задаёт канал, write key + write user ID включают Discord → Foundry, read key + read user ID + Headless user ID включают Foundry → Discord.

### Разделение прав основного Backend API

Текущий DEV-код использует `GiveItem` через фиксированный `POST /give`. Для этого ранее была одобрена DEV-оговорка: использовать `entity:write`, но не выдавать её Production.

В Relay 4.0.0 есть endpoint allowlist. Поэтому DEV-ключ можно ограничить путями `/get`, `/search`, `/give`: `entity:write` будет применяться только к `/give`, а не к другим write routes. Production остаётся read-only.

## 2. Таблица новых ключей

Создавать ключи после pairing Foundry world с новым Relay, чтобы можно было сразу ограничить их правильным client ID.

| Переменная приложения | Окружение | Scopes | Endpoint allowlist | Ограничения |
|---|---|---|---|---|
| `FOUNDRY_RELAY_API_KEY` | Production | `entity:read`, `search` | `/get`, `/search` | Только чтение |
| `FOUNDRY_RELAY_API_KEY` | Development | `entity:read`, `search`, `entity:write` | `/get`, `/search`, `/give` | Единственный write route — выдача Item |
| `FOUNDRY_RELAY_CHAT_API_KEY` | Оба окружения, если включена запись | `chat:write` | `/chat` | Client + non-GM user bound; proxy MUST block all `DELETE /chat*` |
| `FOUNDRY_RELAY_CHAT_READ_API_KEY` | Оба окружения, если включено чтение | `events:subscribe` | `/chat/subscribe` | Client + non-GM user bound; bot фильтрует private events |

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
- `FOUNDRY_RELAY_CHAT_API_KEY` и `FOUNDRY_RELAY_CHAT_WRITE_USER_ID` — отдельная user-bound пара для Discord → Foundry;
- `FOUNDRY_RELAY_CHAT_READ_API_KEY` и `FOUNDRY_RELAY_CHAT_READ_USER_ID` — отдельная user-bound пара для Foundry → Discord;
- `FOUNDRY_RELAY_HEADLESS_USER_ID` — ID Headless-пользователя для подавления echo.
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

**Отдельная проверка Foundry 14.371:** адаптация приложения в TASK-035 не меняет код Headless самого Relay. В нашем предыдущем сравнении upstream 4.0.0 имел отличия в login-form detection: Foundry 14.371 отдаёт `select#join-username[name="userId"]`, тогда как upstream 4.0.0 проверял старый `select[name="userid"]`. До cutover обязательно проверить Headless login именно на вашем Foundry 14.371. Если официальный 4.0.0 не распознаёт форму, перенести в upstream только selector detection/selection из нашего исправления, **не копируя целиком старый `headless.go`**. При переносе сохранить upstream `game.users` fallback для Foundry 14.366+, отправку обоих полей `userid` и `userId`, безопасное JS escaping, navigation/session cleanup и проверки disabled user. Это отдельная проверка Relay-сборки, не часть кода приложения.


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
7. Для первого запуска оставить chat bridge credentials пустыми, чтобы проверить базовую Relay интеграцию отдельно. `FOUNDRY_RELAY_HEADLESS_USER_ID` можно заполнить заранее; если write bridge будет включён, API требует его и проверяет, что write user отличается от Headless user.
8. Запустить DEV Backend API. Проверить `/api/internal/discord/integration-status`, Actor sync, поиск/чтение Items и DEV-only операции выдачи Item.
9. Запустить Production Backend API с read-only key. Проверить integration status и read-only sync. В Production не выдавать `entity:write`; операции Item write должны оставаться недоступны до отдельного решения.
10. Запустить Discord bot и проверить обычные Discord функции. Chat bridge включать отдельно после настройки scopes, user bindings и reverse-proxy guard по разделу 8.
11. Проверить логи на 401/403/404/429, ошибки pairing/headless, число найденных Actor и результаты sync. После успешной проверки возобновить расписание синхронизации.

## 8. Настройка Chat bridge для Relay 4.0.0

Направления независимы. Можно включить только чтение Foundry → Discord, только запись Discord → Foundry или оба.

### Ключ Discord → Foundry

- Scope: `chat:write`.
- `scopedClientId`: новый client ID Foundry world.
- `scopedUserId`: обычный non-GM integration user.
- `endpointAllowlist`: ровно `/chat`.
- Env в API и bot: `FOUNDRY_RELAY_CHAT_WRITE_USER_ID` равен `scopedUserId`; API также получает `FOUNDRY_RELAY_CHAT_API_KEY` и `FOUNDRY_RELAY_HEADLESS_USER_ID`. Write user ID обязан отличаться от Headless GM ID.

**Обязательное условие:** на публичном reverse proxy блокировать все `DELETE /chat*`. Endpoint allowlist ограничивает path, но не method. Убедиться, что прямой порт Relay не доступен извне. Только после проверки POST разрешён, DELETE запрещён можно задавать `DISCORD_CHAT_CHANNEL_ID` и write credentials.

### Ключ Foundry → Discord

- Scope: `events:subscribe`.
- `scopedClientId`: новый client ID.
- `scopedUserId`: обычный non-GM integration user (не GM).
- `endpointAllowlist`: ровно `/chat/subscribe`.
- Env: `FOUNDRY_RELAY_CHAT_READ_API_KEY`, `FOUNDRY_RELAY_CHAT_READ_USER_ID` (должен совпадать со scopedUserId), `FOUNDRY_RELAY_HEADLESS_USER_ID` и `DISCORD_CHAT_CHANNEL_ID`.

Не передавать `publicOnly=true`: upstream Relay 4.0.0 не реализует эту кастомную опцию. User binding ограничивает видимость тем, что может читать non-GM user; bot дополнительно отклоняет все whispers, blind messages, rolls, неизвестные и неполные события. Не привязывать read key к GM.

### Проверка

1. Для read key подключиться к SSE и убедиться, что обычный публичный текст приходит, а приватные события не попадают в Discord после клиентского фильтра.
2. Проверить whisper на другого пользователя, whisper на integration user, blind message, roll, non-base message, отсутствующие поля visibility и rich Item card.
3. Для write key отправить публичное OOC сообщение из тестового Discord канала; убедиться, что автор — integration user, а не Headless GM.
4. Убедиться, что сообщение не зацикливается обратно в Discord.
5. С внешней стороны проверить `DELETE /chat?clientId=...` и `DELETE /chat/{messageId}?clientId=...` → 405, а `POST /chat?clientId=...` → успешное создание сообщения.
6. Убедиться, что endpoint allowlist запрещает `DELETE /chat/{messageId}`, а proxy блокирует все DELETE-маршруты с префиксом `/chat`.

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
- [ ] Включённые направления Chat bridge прошли privacy-приёмку; integration user отличается от Headless GM; `DELETE /chat` блокируется reverse proxy.
- [ ] Production и Development используют новый Relay client ID и разные API keys.
- [ ] Rollback procedure и повторный pairing со старым Relay понятны и доступны.

## Официальные материалы

- [Relay 4.0.0 release](https://github.com/ThreeHats/foundryvtt-rest-api-relay/releases/tag/4.0.0)
- [Migration to 4.0.0](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/migration-v4.md)
- [Headless sessions and auto-start](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/headless-sessions.md)
- [Scoped API keys](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/scoped-keys.md)
- [Chat API and SSE](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/api/chat.md)
- [Search API](https://github.com/ThreeHats/foundryvtt-rest-api-relay/blob/4.0.0/docs/md/api/search.md)
