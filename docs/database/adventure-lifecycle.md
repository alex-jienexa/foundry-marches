# Модель данных и lifecycle приключений

Статус реализации: части A–D и Discord-интеграция реализованы в feat/v0.3. Lifecycle находится в миграции 0016, заявки/очередь — в 0017, доставка Discord DM из outbox — в 0018. Ручная DEV-приёмка отложена до завершения всех этапов TASK-005. Базовая схема docs/database/schema.sql остаётся неизменяемым baseline.

## Источники данных

- adventures хранит приключение, создателя, мастера, кампанию, игровой мир, описание, ограничения, вместимость, реальное расписание и абсолютные игровые дни.
- adventure_signups хранит заявки и снимок уровня персонажа на момент записи.
- adventure_events — append-only журнал создания, редактирования, изменения статуса, расписания и вместимости.
- signup_events сохраняет историю состояний заявок.
- event_outbox хранит транзакционные события для Discord-уведомлений; migration 0018 добавляет аренду доставки, уникальный lease token, счётчик попыток и отметку успешной отправки личного предложения.
- adventure_participants фиксирует участников при переходе к состоянию running.

## Переходы состояний

Runtime-пользователь foundry_api не имеет UPDATE privilege на adventures.status. Прямое изменение дополнительно блокируется adventure_status_context_guard. Единственный разрешённый runtime-механизм — SECURITY DEFINER функция transition_adventure(uuid,text), которая проверяет app.user_id, блокирует строку приключения и использует общую таблицу state_transitions.

Разрешённый путь:

- draft → pending_approval → approved → published;
- published → registration_open;
- registration_open ↔ registration_closed;
- registration_open или registration_closed → running → completed;
- отмена в cancelled из поддерживаемых незавершённых состояний.

Прямой draft → approved и восстановление cancelled → draft запрещены.\n\nПолная таблица переходов: draft → pending_approval → approved → published → registration_open; registration_open ↔ registration_closed; registration_open/registration_closed → running → completed. Из незавершённых состояний разрешена отмена в cancelled. Из pending_approval мастер может вернуть приключение в draft с причиной. Отмена готовности разрешена только из registration_closed и возвращает в registration_open, очищая расписание. Перенос разрешён до running/completed/cancelled, но не меняет статус. Редактирование полей разрешено только в draft.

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

## Заявки и очередь (часть C)

Миграция 0017 добавляет SECURITY DEFINER операции create_adventure_signup(), withdraw_adventure_signup() и decide_adventure_signup_offer(). Runtime-роли не получают прямых INSERT/UPDATE/DELETE на adventure_signups.

- Игрок может просматривать опубликованные приключения активной кампании и свои активные заявки.
- Подача заявки создаёт queued-запись; если есть свободное место, очередь немедленно выдаёт offered.
- Предварительные GM reservations в состоянии confirmed учитываются как занятые места.
- Отзыв своей заявки освобождает место и запускает продвижение очереди. Повторная подача после withdrawn/expired возвращает ту же запись в очередь и сохраняет исходный level snapshot.
- Принятие предложения переводит offered → confirmed; отказ — offered → declined.
- Порядок очереди: ручной порядок мастера (manual_order), затем время подачи и ID. Некорректная для состава группы запись пропускается в текущем проходе, не удаляясь из очереди.
- Все операции сериализуются блокировкой строки приключения; уникальность, владелец персонажа, активность, снимок уровня, лимит персонажей, диапазон группы и пересечение расписания дополнительно проверяются DB trigger-ом.

## Предложения и истечение (часть D)

advance_adventure_signup_queue() резервирует свободные места предложениями offered. Срок берётся из campaign_settings.signup_offer_ttl_minutes (ограничен 1 минутой – 7 днями; default 720 минут). Каждое создание/решение/истечение предложения записывает событие в event_outbox в той же транзакции.

expire_adventure_signup_offers() переводит просроченные offered → expired и продвигает следующих участников. Backend запускает фоновый обработчик раз в 30 секунд; обработчик безопасен при нескольких экземплярах API, так как операции блокируют приключение. Bot раз в 5 секунд забирает предложения через service-token endpoint, получает аренду записи с уникальным lease token, отправляет адресату личное Discord-сообщение и подтверждает доставку. Claim сверяет payload expiry с текущим offer_expires_at, поэтому старые события повторно выданного предложения не создают лишние DM. При ошибке аренда освобождается через 30 секунд; повторная отправка имеет семантику at-least-once (редкий дубль возможен при сбое после отправки DM до ACK). Устаревшие или уже принятые/отозванные предложения не доставляются.

## Внутренний API

- POST /api/internal/discord/adventure/manage — lifecycle приключения.
- POST /api/internal/discord/adventure/reserve — предварительно закрепить персонажа за приключением.
- POST /api/internal/discord/adventure/signup — действия list, mine, apply, withdraw, accept, decline.

Discord slash-команды: /adventures, /adventure-apply, /adventure-mine, /adventure-withdraw, /adventure-offer, /adventure-create, /adventure-manage, /adventure-edit, /adventure-announce и /adventure-reserve. Карточка мастера показывает следующий допустимый переход и применимые кнопки. Публичный Embed-анонс содержит кнопку «Записаться», которая открывает приватный выбор активного персонажа пользователя; backend повторно проверяет владельца и регистрацию. Ответы команд приватные; предложения отправляются адресату в DM. Claim использует lease token и сверяет snapshot срока предложения, чтобы не отправлять устаревшие уведомления. Ручная DEV-приёмка описана в docs/testing/adventure-dev-acceptance.md.
