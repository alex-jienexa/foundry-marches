# Текущая точка продолжения — TASK-037 / TASK-039 / TASK-040 (2026-12-15)

## Ветка и границы

- Репозиторий: alex-jienexa/foundry-marches
- Ветка: docs/ux-improvement-plan
- Базовый main на момент аудита: 1bbe7b8b5e713afa8fecf544988ca979cbd0956a
- Последний проверенный commit: 8508f65879147bad214cc86ca877a5eab05a8b85.
- Project checks #1402: success, 7/7 jobs (Backend, Compose, Documentation, Operations, PostgreSQL 15/16/18).
- Сравнение с main: 67 commits ahead, 0 behind; PR не создан, merge не выполнялся.
- Production, Foundry Actor data и Relay credentials не затрагивались.

## Owner status updates

- TASK-025: owner подтвердил DEV acceptance complete; done.
- TASK-035: owner подтвердил DEV acceptance complete на upstream Relay 4.0.0; done.
- TASK-036: owner сообщил, что прежний HTTP 400 acknowledgement defect уже исправлен. Review до записи live acceptance evidence.
- TASK-043: review, ожидает независимой owner проверки.

## Реализация TASK-037 / TASK-038 / TASK-039 / TASK-040

### TASK-037 /me
- Backend read-only projection /api/internal/discord/player-home агрегирует регистрацию, собственные персонажи/слоты, заявки и unread count.
- /me остаётся приватным; ошибки необязательных секций не ломают весь кабинет.
- Кнопка «Персонажи» открывает существующий выбор персонажа/карточку; в карточке и выборе есть возврат в кабинет.
- Есть переходы к каталогу, уведомлениям и refresh.
- GM-only «Мастерская» отображается только после успешного Backend manage_list; выбор приключения ведёт в существующую GM-панель.

### TASK-038 /say
- /say и /character-say используют общий handler; character optional.
- Автовыбор только при одном доступном Actor; ноль Actor — понятный следующий шаг; несколько — приватный dropdown.
- Режим «Мастер» доступен только с foundry.manage, использует имя Мастер и avatar Discord-бота; право перепроверяется перед публикацией.
- Сохранены wrong-channel confirmation, webhook cleanup, mention suppression и лимит 2000 символов.

### TASK-039 каталог приключений
- Интерактивный каталог доступен из /me и /adventures; локальная пагинация по 25 записей.
- Dropdown открывает подробную карточку через существующий details endpoint; показаны описание/завязка, уровни, места, статус регистрации, расписание/длительность и место встречи.
- Запись использует существующий fm-adventure-signup flow и Backend signup; добавлены возвраты к каталогу и кабинету, обновление каталога.
- GM-only мастерская доступна через авторизованный manage_list; выбор приключения открывает существующую /adventure-panel с составом, очередью и действиями.
- Открыто: фильтр совместимости по уровню персонажа и ручная DEV acceptance.

### TASK-040 /notifications
- Добавлены Backend list/read API, Discord /notifications, filters, pagination и mark-read.
- Исправлен COMPONENT_CUSTOM_ID_DUPLICATED: кнопка открытия включает notification ID вместе с adventure ID; добавлен тест на одинаковые приключения в нескольких уведомлениях.
- Добавлены переходы из деталей/ошибок в уведомления и /me.
- Deals не включены, поскольку TASK-030–033 ещё не завершены и их события не приняты.

## Проверки

- Project checks #1402 на 8508f658: success, 7/7 jobs.
- Backend: gofmt, go test ./..., go vet ./... — success.
- Compose, Documentation, Operations — success.
- PostgreSQL 15/16/18 — success, включая migration/re-run, schema/concurrency и backup/restore rehearsal.
- Ручная DEV acceptance TASK-037/038/039/040 не выполнена.
- TASK-036 final live evidence ещё не записана, хотя владелец подтвердил, что ошибка уже исправлена.

## Следующие действия

1. Провести DEV acceptance по docs/testing/player-ux-dev-acceptance.md.
2. Завершить фильтр совместимости TASK-039 в согласованном scope.
3. Обновить статусы TASK-037/038/039/040 только после требуемых доказательств.
4. Записать финальный live acceptance TASK-036 и получить независимый owner review TASK-043.
5. Не делать Production deploy, не использовать отозванный Relay credential и не выполнять запрещённые Foundry writes.
