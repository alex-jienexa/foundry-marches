---
id: TASK-035
title: Адаптировать приложение к upstream Foundry REST API Relay 4.0.0
status: done
priority: high
assignee: unassigned
created_at: 2026-12-14
updated_at: 2026-12-15
estimate: null
parent: null
depends_on:
  - TASK-021
  - TASK-026
requirement_ids: []
files_owned:
  - src/backend/internal/foundrysync/relay/
  - src/backend/cmd/foundry-api/
  - src/backend/cmd/discord-bot/
  - compose.yaml
  - .env.example
  - .env.prod.example
  - docs/operations/relay-replacement.md
  - docs/integrations/discord-bot.md
labels:
  - foundry
  - relay
  - security
  - migration
---

# TASK-035: Адаптировать приложение к upstream Foundry REST API Relay 4.0.0

## Цель

Подготовить Foundry Marches к чистому переходу с кастомного Relay на официальный ThreeHats Relay 4.0.0 без потери поддерживаемых функций Backend API и двустороннего публичного Discord chat bridge.

## Контекст

- Владелец выполнил merge PR #7 в `main`; задача начата от этого актуального `main`.
- Upstream Relay 4.0.0 использует scopes `entity:read`, `entity:write`, `search`, `events:subscribe`, `chat:write`; кастомные `chat:send`, `chat:subscribe` и `publicOnly=true` отсутствуют.
- `chat:write` разрешает также `DELETE /chat`; для безопасного Discord → Foundry обязателен method guard на reverse proxy.
- Foundry остаётся авторитетным источником данных. Универсальный Relay write proxy и Production deployment в эту задачу не входят.

## Объём

### Включено
- Сохранить и проверить `GET /search`, `GET /get` и DEV-only `POST /give` с upstream scopes и endpoint allowlists.
- Привязать chat writer к Foundry user и передавать настроенный `userId`.
- Перевести SSE-подписку на `events:subscribe` и `scopedUserId`; удалить кастомный `publicOnly`.
- Сохранить fail-closed фильтрацию публичных сообщений и подавление echo от Headless/chat writer.
- Разрешить независимое включение направлений чтения и записи chat bridge.
- Обновить Compose, env-примеры, migration runbook, интеграционную документацию и ADR.
- Добавить регрессионные тесты пользовательских контрактов запросов и разделения пользователей.

### Исключено
- Развёртывание или pairing Relay.
- Выпуск/отзыв credentials и изменение Relay permissions.
- Любые изменения Production или запись игровых данных в Foundry.
- Изменение репозитория Relay или реализация собственного scope.
- Изменение схемы базы данных приложения.

## План

1. Проверить все места вызова Relay и сопоставить контракты с upstream 4.0.0.
2. Обновить Relay clients, Discord chat config и health checks для scoped keys.
3. Добавить тесты user binding, независимого включения направлений, privacy filtering и health checks с endpoint restrictions.
4. Обновить env/Compose и migration-документацию, включая обязательную reverse-proxy блокировку DELETE.
5. Выполнить Go formatting/tests/vet, Compose validation и Project CI.
6. Передать ветку владельцу для DEV-миграции и end-to-end приёмки.

## Критерии приёмки

- [x] Production main key требует только `entity:read` и `search`, ограничен путями `/get` и `/search`.
- [x] Development main key может вызывать `/give` с `entity:write`; остальные write routes недоступны.
- [x] Chat read использует `events:subscribe`, client/user binding и allowlist `/chat/subscribe`; параметр `publicOnly=true` не отправляется.
- [x] Chat write использует `chat:write`, client/user binding и allowlist `/chat`; Backend передаёт user ID и не повторяет неоднозначный POST.
- [x] Приложение запрещает использовать Headless user как non-GM chat integration user.
- [x] Направления Discord chat bridge включаются независимо; private/unknown events и bridge echoes отклоняются.
- [x] Runbook требует блокировать `DELETE /chat` на proxy и не публиковать прямой listener Relay.
- [x] Go tests, vet, formatting, Compose validation и Project CI проходят.
- [x] Владелец может выполнить DEV-приёмку на чистой установке upstream Relay 4.0.0. Production остаётся нетронутым.

## Проверки

- `cd src/backend && go test ./...`
- `cd src/backend && go vet ./...`
- `cd src/backend && test -z "$(gofmt -l .)"`
- `docker compose --env-file .env.example -p foundry-marches-ci-dev -f compose.yaml config --quiet`
- GitHub Actions Project checks на ветке и PR.

## Риски и откат

- `chat:write` шире прежнего кастомного `chat:send`. Нельзя включать Discord → Foundry, пока reverse proxy не отклоняет `DELETE /chat` и listener Relay нельзя обойти напрямую.
- GM-bound subscription key может читать приватные сообщения. Использовать отдельного non-GM integration user и сохранить fail-closed проверки бота.
- Откат выполняется возвратом конфигурации приложения и proxy на сохранённый старый Relay. Эта задача не мигрирует и не удаляет данные Relay.

## Журнал выполнения

- 2026-12-14 — Задача создана от main после merge PR #7; рабочая ветка `feat/relay-v4-adaptation`.
- 2026-12-14 — Обновлены Relay chat clients, env-конфигурация, независимое включение направлений bridge, проверки scoped users, health handling и migration-документация.
- 2026-12-14 — Project CI прошёл: Go formatting/tests/vet, Compose validation/build, documentation/operations checks и PostgreSQL 15/16/18 matrix.
- 2026-12-15 — Владелец подтвердил завершение DEV-приёмки на upstream Relay 4.0.0. Повторный Project checks #1365 прошёл все 7 jobs. Задача закрыта.
