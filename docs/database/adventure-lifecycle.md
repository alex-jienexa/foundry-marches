# Модель данных и lifecycle приключений

Статус реализации: части A и B реализованы в feat/v0.3; Project checks run 46904273877 прошёл на PostgreSQL 15/16/18. Ручная DEV-приёмка не проводилась. Базовая схема docs/database/schema.sql остаётся неизменяемым baseline; актуальные изменения вносятся forward-only миграцией 0016.

## Источники данных

- adventures хранит приключение, создателя, мастера, кампанию, игровой мир, описание, ограничения, вместимость, реальное расписание и абсолютные игровые дни.
- adventure_signups хранит заявки и снимок уровня персонажа на момент записи.
- adventure_events — append-only журнал создания, редактирования, изменения статуса, расписания и вместимости.
- signup_events сохраняет историю состояний заявок.
- adventure_participants фиксирует участников при переходе к состоянию running.

## Переходы состояний

Runtime-пользователь foundry_api не имеет UPDATE privilege на adventures.status. Прямое изменение дополнительно блокируется adventure_status_context_guard. Единственный разрешённый runtime-механизм — SECURITY DEFINER функция transition_adventure(uuid,text), которая проверяет app.user_id, блокирует строку приключения и использует общую таблицу state_transitions.

Разрешённый путь:

- draft → pending_approval → approved → published;
- published → registration_open;
- registration_open ↔ registration_closed;
- registration_open или registration_closed → running → completed;
- отмена в cancelled из поддерживаемых незавершённых состояний.

Прямой draft → approved и восстановление cancelled → draft запрещены.

## Предварительное резервирование мастером

reserve_adventure_character(uuid,uuid) — SECURITY DEFINER функция для GM reservation. Она:

- доступна runtime-роли через EXECUTE grant, а API предварительно проверяет adventures.approve_signups;
- создаёт подтверждённую заявку с is_gm_reserved = true и reserved_by_user_id;
- разрешает резервирование до открытия регистрации;
- проверяет владельца, активность персонажа, уровень-снимок, лимит персонажей, разброс уровней и вместимость;
- сразу занимает место;
- не публикует карточку и не предоставляет игрокам доступ к данным.

Обычная INSERT/UPDATE/DELETE запись в adventure_signups от foundry_api отозвана. Предварительный резерв выполняется только через функцию.

## Уровень персонажа

level_at_signup — неизменяемый снимок. Изменение текущего уровня персонажа после записи не пересчитывает допустимость группы и не меняет снимок. Проверка нового диапазона уровня приключения использует сохранённый снимок; если изменение диапазона конфликтует с существующими заявками, БД отклоняет его.

## Неопределённая дата и перенос

starts_at = NULL означает «на неопределённый срок». При отсутствии starts_at или duration_min поле adventure_signups.during равно NULL. Никакая условная длительность (в том числе 240 минут) не подставляется.

При переносе sync_signup_period() пересчитывает интервалы заявок. Конфликт временных диапазонов отклоняет транзакцию целиком.

Отмена готовности — не полная отмена: мастер переводит registration_closed обратно в registration_open, очищая starts_at, duration_min, start_game_day и end_game_day. Подтверждённые заявки сохраняются, регистрация снова доступна.

Полная отмена переводит приключение в cancelled и отзывает активные заявки. Переходы выполняются без требования согласия игроков; согласование с ними — организационная ответственность мастера.

## Внутренний API, добавленный в первой итерации

- POST /api/internal/discord/adventure/manage — create/edit/submit/approve/return/publish/open_registration/close_registration/start/complete/cancel/cancel_readiness/reschedule.
- POST /api/internal/discord/adventure/reserve — предварительно закрепить персонажа за приключением.

Discord slash-команды, player signup, очередь ожидания, предложения мест, срок действия предложения и transactional outbox остаются следующими частями TASK-005.
