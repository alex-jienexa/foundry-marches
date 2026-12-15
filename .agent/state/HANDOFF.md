# Текущая точка продолжения — TASK-037 / TASK-038 / TASK-040 (2026-12-15)

## Ветка и границы

- Репозиторий: alex-jienexa/foundry-marches
- Ветка: docs/ux-improvement-plan
- Базовый main на момент аудита: 1bbe7b8b5e713afa8fecf544988ca979cbd0956a
- Последний подтверждённый commit/CI baseline: 6ccc0bdb6ae818f96ac03947cdc9adb0d64eb8d7, Project checks #1361 success.
- Новая серия кода TASK-037/038/040 ожидает отдельного CI run. Локальный git clone недоступен в среде.

## Owner status updates

- TASK-025: owner подтвердил DEV acceptance complete; переведена в done.
- TASK-035: owner подтвердил DEV acceptance complete на upstream Relay 4.0.0; переведена в done.
- TASK-036: owner сообщил, что прежний HTTP 400 acknowledgement defect уже исправлен. Переведена в review до записи live acceptance evidence.
- TASK-043: review, ожидает независимой owner проверки.

## Реализация TASK-037 / TASK-038 / TASK-040

### TASK-037 /me
- Добавлен Backend read-only projection endpoint /api/internal/discord/player-home.
- Возвращает регистрацию, собственные персонажи/слоты, активные заявки, unread count.
- Ошибка необязательного раздела не скрывает остальные данные; response отмечает partial.
- Discord /me приватный; кнопки ведут к существующим персонажам, приключениям и уведомлениям.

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
- Deals не включены, поскольку TASK-030–033 ещё не завершены и их события не приняты.

## Проверки
- Project checks #1361: success на предыдущем документационном commit 6ccc0bd; 7/7 jobs.
- Новый код ещё требует свежего CI: gofmt, go test ./..., go vet ./..., Compose, docs и PostgreSQL 15/16/18 migration/test/re-run.
- Ручная DEV acceptance трёх новых UX сценариев не выполнена.
- TASK-036 final live evidence ещё не записана, хотя владелец подтвердил, что ошибка уже исправлена.

## Следующие действия
1. Завершить один coherent commit для трёх задач, затем проверить Project checks.
2. Устранить CI ошибки без force-push/rebase.
3. Провести DEV acceptance по docs/testing/player-ux-dev-acceptance.md.
4. Обновить статусы 037/038/040 только после требуемых доказательств.
5. Не делать Production deploy, не использовать отозванный Relay credential и не выполнять запрещённые Foundry writes.
