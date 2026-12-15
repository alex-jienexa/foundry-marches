---
id: TASK-036
title: Общение от лица персонажей Foundry в отдельном Discord-канале
status: review
priority: high
assignee: unassigned
created_at: '2026-12-14'
updated_at: '2026-12-15'
estimate: null
parent: null
depends_on:
  - TASK-021
requirement_ids: []
files_owned:
  - src/backend/cmd/discord-bot/
  - src/backend/internal/discordapi/
  - docs/
labels:
  - foundry
  - discord
  - roleplay
  - character
  - webhooks
---

# TASK-036 — Character roleplay command

## Цель

Добавить Discord-команду `/character-say character: message:`, публикующую Markdown-сообщение от имени выбранного Foundry Actor через временный Discord webhook в выделенном ролевом канале.

## Правила доступа

- Игрок видит в autocomplete только принадлежащие ему активные персонажи с подтверждённой привязкой Foundry Actor.
- Backend повторно проверяет владение при отправке; подмена UUID в interaction не даёт доступ к чужому Actor.
- Пользователь с `foundry.manage` может выбрать любой активный персонаж и NPC.
- NPC доступен только GM.
- Список строится по актуальным синхронизированным снимкам `foundry_actors`; Foundry остаётся источником истины.
- Сообщения `/character-say` и Foundry-сообщения с `speaker.alias` отправляются в `DISCORD_ROLEPLAY_CHANNEL_ID`; обычный OOC Foundry-чат остаётся в `DISCORD_CHAT_CHANNEL_ID`.
- Сообщение передаётся в Discord без преобразования Markdown; mentions отключены, чтобы форматирование `@everyone`/ролей не вызывало уведомления.

## UX

- Команды `/character-say` и `/say` имеют строковую опцию `character` с Discord autocomplete (необязательна только для однозначного авто-выбора) и `message` до 2000 символов.
- Вне ролевого канала команда не публикует сообщение напрямую; показывает ephemeral-подтверждение с кнопкой явной перепубликации в ролевой канал и ссылкой на него. Подтверждение привязано к пользователю, одноразовое, действует 5 минут и ограничено 100 pending entries в памяти.
- Автоматический перехват/перемещение уже отправленных сообщений из других каналов не выполняется.
- Discord не предоставляет боту универсальный способ запретить ввод slash-команды до отправки по конкретному channel ID; администратор может дополнительно ограничить доступность команды через Server Settings → Integrations → bot → Commands.

## Публикация

- На одно сообщение создаётся временный webhook, устанавливаются имя Actor и token image, затем webhook удаляется.
- Тело сообщения передаётся без изменения; лимит Discord 2000 символов.
- Webhook token не сохраняется и не логируется.
- Боту нужны View Channel, Send Messages и Manage Webhooks в выделенном канале.

## Acceptance criteria

- [x] Игрок может отправить сообщение только от лица собственного активного персонажа.
- [x] GM может отправить сообщение от лица любого активного персонажа или NPC.
- [x] Поиск autocomplete фильтрует доступных Actor и не раскрывает чужих персонажей.
- [x] Изображение аватара берётся из prototype token Foundry Actor для Discord-команды и сопоставленных Foundry-сообщений.
- [x] Discord Markdown сохраняется без преобразования.
- [x] Команда вне выделенного канала блокируется до публикации и предлагает явное подтверждение перепубликации в правильный канал.
- [x] Backend повторно проверяет права при отправке.
- [x] Webhook удаляется после публикации; токен не сохраняется.
- [ ] Unit tests, backend build/test/vet and Compose build pass; backend authorization integration and live Discord acceptance remain pending.

## Progress log

- 2026-12-15 — Владелец сообщил, что прежняя ошибка HTTP 400 на acknowledgement была исправлена до текущей сессии. Статус остаётся `review` до записи финального live Discord acceptance; код не менялся в рамках этого уточнения.
