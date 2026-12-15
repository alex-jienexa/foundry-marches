# Текущая точка продолжения — TASK-037 / TASK-039 / TASK-040 (2026-12-15)

## Ветка и границы

- Репозиторий: alex-jienexa/foundry-marches
- Ветка: docs/ux-improvement-plan
- Базовый main на момент аудита: 1bbe7b8b5e713afa8fecf544988ca979cbd0956a
- Последний CI baseline до этой итерации: c2d867316de35c0bb399715b40706a2bf6889edb, Project checks #1368 success (7/7 jobs). Новая итерация после него: commit 3d1a4eb (ещё не проверен CI на момент handoff).
- TASK-037/038/040, включая /say «Мастер», прошли CI #1368. Локальный git clone недоступен в среде.

## Owner status updates

- TASK-025: owner подтвердил DEV acceptance complete; переведена в done.
- TASK-035: owner подтвердил DEV acceptance complete на upstream Relay 4.0.0; переведена в done.
- TASK-036: owner сообщил, что прежний HTTP 400 acknowledgement defect уже исправлен. Переведена в review до записи live acceptance evidence.
- TASK-043: review, ожидает независимой owner проверки.

## Реализация TASK-037 / TASK-038 / TASK-039 / TASK-040

### TASK-037 /me
- Добавлен Backend read-only projection endpoint /api/internal/discord/player-home.
- Возвращает регистрацию, собственные персонажи/слоты, активные заявки, unread count.
- Ошибка необязательного раздела не скрывает остальные данные; response отмечает partial.
- Discord /me приватный; кнопки ведут к существующим персонажам, каталогу приключений и уведомлениям. Из карточки персонажа/выбора есть возврат в кабинет; есть refresh.
- GM-only кнопка «Мастерская» появляется только после успешного Backend manage_list; выбор приключения открывает существующую панель управления. Панель имеет возврат в кабинет.

### TASK-039 каталог приключений
- Из /me открывается каталог опубликованных приключений активной кампании с локальной пагинацией по 25 записей.
- Dropdown открывает подробную карточку через существующий details endpoint; дата/длительность/место/описание/завязка отображаются через текущий Embed helper.
- Запись использует существующий fm-adventure-signup flow и Backend signup; добавлены возвраты к каталогу и /me.
- GM видит отдельную мастерскую только после успешного manage_list; список открывает существующую /adventure-panel без новой бизнес-логики.
- Ручная DEV acceptance не выполнена.

### TASK-038 /say
- /say и /character-say используют общий handler; character optional.
- Автовыбор только при одном доступном Actor.
- Ноль Actor — понятный следующий шаг; несколько — обязательный приватный dropdown.
- Backend resolve повторяется перед публикацией. Сохранены wrong-channel confirmation, webhook cleanup, mention suppression и лимит 2000 символов.

### TASK-040 /notifications
- Аудированы migrations 0018–0021 и текущий adventure outbox/DM lease/ack flow.
- Добавлена forward-only migration 0027: per-user inbox projection из существующего event_outbox; unique(source_event_id,user_id), needs_action для offer, read_at.
- foundry_api получает SELECT и UPDATE(read_at) только; нет DELETE или права менять event metadata.
- Добавлены Backend list/read API, Discord /notifications, all/unread/action filters, pagination, mark-read и безопасное открытие приключения.
- Исправлен COMPONENT_CUSTOM_ID_DUPLICATED: ID кнопки открытия включает notification ID, а не только adventure ID. Добавлены переходы из деталей в уведомления и /me.
- Deals не включены, поскольку TASK-030–033 ещё не завершены и их события не приняты.

## Проверки
- Project checks #1368: success на commit c2d8673; 7/7 jobs.
- Весь код TASK-037/038/040, включая /say «Мастер», прошёл gofmt, go test ./..., go vet ./..., Compose, docs и PostgreSQL 15/16/18 migration/test/re-run.
- Ручная DEV acceptance TASK-037/038/039/040 не выполнена.
- TASK-036 final live evidence ещё не записана, хотя владелец подтвердил, что ошибка уже исправлена.

## Следующие действия
1. Проверить CI последнего UX commit и устранить все ошибки.
2. Провести DEV acceptance по docs/testing/player-ux-dev-acceptance.md.
2. Обновить статусы 037/038/040 только после требуемых доказательств.
3. Записать финальный live acceptance TASK-036 и получить независимый owner review TASK-043.
4. Не делать Production deploy, не использовать отозванный Relay credential и не выполнять запрещённые Foundry writes.
