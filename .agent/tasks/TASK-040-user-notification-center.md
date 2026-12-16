---
id: TASK-040
title: Центр уведомлений пользователя
status: done
priority: high
assignee: unassigned
created_at: '2026-12-15'
updated_at: '2026-12-15'
estimate: null
parent: null
depends_on: [TASK-005, TASK-025]
requirement_ids: [FM-REQ-016]
files_owned: [src/backend/cmd/discord-bot/, src/backend/internal/discordapi/, docs/database/, docs/]
labels: [notifications, discord, ux, player]
---

# TASK-040 — Центр уведомлений пользователя

## User scenario

Игрок открывает /notifications или раздел уведомлений в /me, видит важные события и понимает, где требуется его действие. Из уведомления он переходит к исходному приключению/сделке или выполняет поддерживаемое действие.

## Objective

Предоставить единый персональный список событий с состоянием прочтения и ссылкой на доменный сценарий. Сначала провести аудит существующих adventure outbox/DM механизмов, не создавать параллельную систему доставки.

## Scope

- Инвентаризировать migrations 0018–0021, adventure outbox, lease/ack/retry, Discord DM delivery и текущие deal events.
- Разделить доменное событие, попытку доставки и пользовательское уведомление. Успешная отправка DM не означает, что пользователь прочитал событие.
- Определить минимальную персистентную модель inbox (или доказать, что существующая таблица может быть безопасно расширена); не дублировать event log/outbox.
- /notifications: пагинация, unread/read, фильтр «требует действия», понятный timestamp, ссылка/кнопка к исходному объекту.
- Поддержать события приключений: заявка подтверждена/поставлена в очередь, предложение места, истечение/отмена/перенос — если эти события уже производятся доменным lifecycle.
- Сделки подключать только к реально реализованным и авторизованным событиям; не симулировать незавершённую доставку TASK-030–033.
- /me показывает число непрочитанных и ведёт в центр.
- Пользователь может отметить прочитанным; удаление/архивация и пользовательские настройки — отдельное решение.
- Все списки изолированы по authenticated Discord identity; повторная доставка идемпотентна.

## Excluded

Новая универсальная event bus или внешняя push-платформа; повторное выполнение доменной операции кнопкой «прочитано»; уведомления о каждом техническом изменении.

## Acceptance criteria

- [x] Уведомление создаётся транзакционно из event_outbox независимо от DM delivery; уникальность source_event_id + user_id защищает от дубликатов.
- [x] API разрешает list/read только по Discord identity и фильтрует строки по user_id.
- [x] Read-state меняет только user_notifications.read_at и не вызывает доменные операции.
- [x] Кнопка открытия приключения использует существующий details endpoint с повторной Backend проверкой доступа.
- [x] Mark-read идемпотентен; API проверяет owner, UUID и существование уведомления.
- [x] Page rows, total и unread count читаются в одном PostgreSQL REPEATABLE READ snapshot.
- [x] DB race/authorization/idempotency tests, API/Discord tests проходят; владелец сообщил, что ручная DEV-проверка уведомлений не выявила оставшихся проблем.
- [x] Все Discord component `custom_id` на одной странице уникальны, включая несколько событий одного приключения; из карточки уведомления можно вернуться к уведомлениям или `/me`.

## Progress log

- 2026-12-15 — Задача создана; требуется аудит outbox/inbox перед выбором схемы.
- 2026-12-15 — Аудит migrations 0018–0021 завершён. Добавлена migration 0027: per-user inbox projection из существующего `event_outbox`, dedupe по source event + recipient, runtime grants только SELECT и UPDATE(read_at). Добавлены API/Discord `/notifications`, фильтры, пагинация, mark-read, безопасное открытие приключения и кнопки принятия/отклонения offer через существующий signup endpoint. SQL test проверяет recipient routing, idempotency, cross-user isolation и grants. Новая система DM delivery/event bus не создавалась. Project checks #1368 прошёл, включая PostgreSQL 15/16/18 и migration re-run; DEV acceptance ожидает.

- 2026-12-15 — Исправлен конфликт custom_id: кнопка открытия включает ID уведомления вместе с adventure ID; обработчик по-прежнему проверяет доступ через details API. Добавлена проверка уникальности ID в тесте; добавлены кнопки возврата из деталей и в кабинет.
- 2026-12-15 — Владелец сообщил, что ручная DEV-проверка центра уведомлений прошла без оставшихся проблем; TASK-040 закрыта. Project checks #1435 — success.
