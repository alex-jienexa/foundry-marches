---
id: ADR-0006
title: Адаптация к upstream Foundry REST API Relay 4.0.0
status: accepted
date: "2026-12-14"
deciders:
  - project-owner
related_tasks:
  - TASK-021
  - TASK-035
---

# ADR-0006: Адаптация к оригинальному Foundry REST API Relay 4.0.0

## Контекст

Приложение переходит с кастомной сборки Relay на оригинальный ThreeHats Relay 4.0.0. Набор scopes и модель авторизации чата в upstream отличаются от кастомной версии, на которой изначально была реализована задача TASK-021.

В приложении есть два независимых направления обмена сообщениями:
- Discord → Foundry создаёт публичный OOC ChatMessage через `POST /chat`.
- Foundry → Discord получает публичные события чата через `GET /chat/subscribe`.

Нужно сохранить контракт «только публичный текст», не допустить попадания приватных сообщений в Discord и отделить chat credentials от основного ключа чтения/изменения сущностей Foundry.

## Факторы принятия решения

- Foundry остаётся единственным источником истины для Actor и механик PF2e.
- Доступы должны быть разделены по scopes, Relay client и Foundry user.
- Нельзя выдавать Discord bridge универсальный доступ к изменению данных Foundry.
- Поток сообщений должен быть закрыт от GM-привилегий и приватных сообщений.
- Старый Relay и его кастомные scopes не должны оставаться обязательной зависимостью приложения.

## Рассмотренные варианты

1. Сохранить кастомный Relay и продолжить поддерживать собственные scopes — отклонено: цель перехода состоит в отказе от форка.
2. Использовать `chat:write` без дополнительных ограничений — отклонено: scope разрешает также удаление сообщений и очистку истории.
3. Отключить оба направления Chat bridge — безопасно, но теряется уже принятая функциональность.
4. Использовать user-bound ключи upstream, точные endpoint allowlists и method-level блокировку опасного DELETE на reverse proxy — выбрано.

## Решение

### Основной API-ключ приложения

- Production key: только `entity:read` и `search`; endpoint allowlist — `/get`, `/search`.
- Development key: `entity:read`, `search`, `entity:write`; endpoint allowlist — `/get`, `/search`, `/give`.
- DEV write-возможность остаётся ограниченной фиксированным адаптером приложения для `POST /give`. Production никогда не получает `entity:write`.

### Discord → Foundry

- Использовать отдельный ключ с `chat:write`, `scopedClientId`, `scopedUserId` и точным endpoint allowlist `/chat`.
- Привязать ключ к обычному non-GM пользователю Foundry. Он может совпадать с Headless user, если Headless-сессия работает под этой же non-GM учётной записью. Приложение передаёт этот ID как `userId`; ограничение ключа на стороне Relay остаётся авторитетным.
- Автором сообщения будет scoped integration user; если он совпадает с Headless user, bot подавит это сообщение как echo.
- В Relay 4.0.0 scope `chat:write` также разрешает `DELETE /chat` (очистка всей истории). Точный allowlist `/chat` исключает параметризованный маршрут удаления отдельного сообщения, но не различает POST и DELETE на самом `/chat`.
- Поэтому публичный reverse proxy ОБЯЗАН отклонять все запросы `DELETE /chat*` с HTTP 405. Прямой порт Relay не должен быть доступен из Интернета в обход proxy. Это обязательное условие включения write bridge.
- Ключ доступен только Backend API. Discord bot продолжает отправлять сообщения только во внутренний защищённый Backend endpoint.
- POST никогда не повторяется автоматически: timeout может произойти уже после создания сообщения в Foundry.

### Foundry → Discord

- Использовать отдельный ключ с `events:subscribe`, `scopedClientId`, `scopedUserId` и точным endpoint allowlist `/chat/subscribe`.
- Привязать ключ к обычному non-GM пользователю Foundry. Он может совпадать с Headless user, только если Headless-сессия также работает под этой non-GM учётной записью. Никогда не привязывать ключ к GM: Relay передаёт сообщения, видимые этому пользователю, а GM видит приватные сообщения.
- Передавать тот же ID как `userId`; Relay применяет `scopedUserId` из ключа.
- Не использовать кастомный параметр `publicOnly=true`: upstream Relay 4.0.0 его не поддерживает.
- Upstream SSE передаёт плоский объект ChatMessage. Существующий декодер `foundryChatEvent` сохраняется.
- User scoping — первая граница приватности. Поскольку поток может содержать whisper, адресованный integration user, bot дополнительно fail-closed проверяет `type=base`, явно пустой `whisper`, `isRoll=false`, ID сообщения и ID автора. Relay 4.0.0 в документированном ChatMessage/SSE payload не предоставляет поле `blind`; поэтому отсутствие этого поля не блокирует публичное сообщение, но явно переданное `blind=true` отклоняется. Нельзя использовать GM-scoped ключ: именно non-GM user binding остаётся основной границей видимости blind-сообщений. Пересылается только `chat-create`. HTML, rich Item cards и Foundry UUID references отклоняются.
- Bot подавляет сообщения, созданные Headless user или пользователем, указанным в настройке chat-write, чтобы не возникал цикл Discord → Foundry → Discord.

Два направления конфигурируются независимо. `DISCORD_CHAT_CHANNEL_ID` задаёт общий Discord-канал; write credentials включают Discord → Foundry, read credentials включают Foundry → Discord.

## Последствия

- Кастомные scopes `chat:send` и `chat:subscribe` не используются с upstream 4.0.0.
- Для chat keys нужен non-GM Foundry integration user, указанный как `scopedUserId`. Один пользователь может использоваться для обоих ключей и одновременно быть Headless user, если Headless работает под этой non-GM учётной записью.
- Перед включением Discord → Foundry оператор должен добавить и проверить reverse-proxy guard для DELETE.
- Принятие TASK-021 остаётся историческим подтверждением работы на кастомном Relay. Для upstream 4.0.0 требуется новая DEV-приёмка приватности и end-to-end.
- Health check Relay считает HTTP 403 на корневом пути признаком доступности сервиса, поскольку endpoint-restricted key может запрещать `/`; фактические scopes проверяются последующими запросами `/search` и `/get`.

## Критерии приёмки

- [ ] Production main key может искать и читать, но не изменять данные.
- [ ] Development main key может искать/читать и вызывать только `POST /give` из write-маршрутов.
- [ ] Chat write key создаёт публичное OOC-сообщение от имени настроенного integration user.
- [ ] Публичный reverse proxy отклоняет все `DELETE /chat*`, но пропускает `POST /chat`.
- [ ] Chat read key привязан к non-GM user и разрешает только `GET /chat/subscribe`.
- [ ] Публичные сообщения доходят до Discord; whispers, blind messages, rolls, malformed events, rich Item cards и echo от bridge не доходят.
- [ ] Read и write направления можно включать независимо.
- [ ] Неоднозначные ошибки POST не приводят к автоматическому повтору.
