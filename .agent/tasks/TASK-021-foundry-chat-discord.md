---
id: TASK-021
title: Read-only трансляция Foundry Chat в Discord
status: backlog
priority: medium
assignee: unassigned
created_at: '2026-11-29'
updated_at: '2026-11-29'
estimate: null
parent: null
depends_on:
- TASK-002
- TASK-003
requirement_ids: []
files_owned:
- src/backend/
- src/backend/
- tests/
- docs/
labels:
- foundry
- discord
- sse
- read-only
- v0.3
---

# TASK-021 — Foundry Chat → Discord

## Objective

Пересылать сообщения из чата Foundry в настроенный Discord-канал, включая отображение уже совершённых в Foundry бросков кубиков и их результатов. Интеграция строго read-only: приложение не создаёт, не запускает и не повторяет броски.

## Scope

- Использовать существующий проверенный SSE/hooks transport.
- Различать типы hook/event по имени и payload; не обрабатывать все события как один generic message.
- Реализовать отдельные handlers и схемы нормализации для обычных chat messages и dice roll results.
- Сохранять автора, содержимое, тип сообщения, итог броска и необходимые ссылки/метаданные в пределах безопасного Discord formatting.
- Настраиваемое сопоставление Foundry world/channel с Discord channel; allow-list и проверка прав.
- Защита от дубликатов, повторной доставки, reconnect и пропуска событий.
- Обрабатывать edit/delete/redaction и недоступные/неподдерживаемые типы событий безопасно.
- Ограничить длину, экранировать Discord markdown/mentions и не раскрывать GM-only/private сообщения игрокам.
- Аудировать изменения маршрутизации и административные действия.

## Explicitly out of scope

- Запуск бросков из Discord или через Relay.
- Создание/изменение Foundry chat messages.
- Любой общий Foundry write proxy.
- Автоматическое раскрытие whisper/GM-only сообщений в публичный канал.

## Acceptance criteria

- [ ] Обычное сообщение Foundry отображается в выбранном Discord-канале один раз.
- [ ] Существующий результат броска Foundry отображается как read-only сообщение с корректным итогом и типом кубика.
- [ ] Разные hook types маршрутизируются разными handlers.
- [ ] Reconnect/replay не создаёт дубликаты и не теряет подтверждённые события.
- [ ] Whisper/GM-only сообщения не публикуются в каналы без явного разрешения.
- [ ] Discord formatting безопасен для mentions, markdown и ограничений длины.
- [ ] Интеграционные тесты покрывают сообщения, rolls, reconnect, duplicates и permissions.

## Notes

Транспорт SSE/hooks уже проверен end-to-end в TASK-002. Эта задача реализует прикладную обработку конкретных типов событий и доставку в Discord.
