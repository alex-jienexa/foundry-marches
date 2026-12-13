---
id: TASK-027
title: Выдача предметов персонажам приключения
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-12-12'
updated_at: '2026-12-13'
estimate: null
parent: TASK-026
depends_on:
- TASK-015
- TASK-019
- TASK-025
- TASK-026
requirement_ids:
- FM-REQ-014
files_owned:
- src/backend/cmd/discord-bot/
- src/backend/internal/discordapi/
- tests/
- docs/
labels:
- foundry
- pf2e
- items
- rewards
- discord
---

# TASK-027 — Выдача предметов персонажам

## Цель

Дать мастеру безопасный способ передать существующий Foundry Item конкретному персонажу приключения. Foundry остаётся источником истины; локальный журнал хранит только намерение, идентификаторы и подтверждённый результат.

## Уже реализовано в рамках TASK-026

- Команда Discord `/item-give` принимает приключение, Item UUID и количество.
- Мастер выбирает персонажа из доступных целей и отдельно подтверждает операцию.
- Backend проверяет права пользователя, роль GM конкретного приключения, связь персонажа с приключением и допустимость цели.
- Relay write изолирован в фиксированном `POST /give`; универсального write proxy нет.
- Операция получает стабильный UUID, записывается в durable ledger и audit; повторное использование operation ID не запускает вторую мутацию.
- После операции Backend перечитывает Actor из Foundry. Статус `delivered` выставляется только при точном подтверждении ожидаемого изменения количества.
- Поддержан Actor → Actor transfer. Для Item без quantity/неколлекционируемого экземпляра безопасно поддерживается только количество 1; неоднозначный read-back переводится в `needs_review`.
- Ошибки и неоднозначный результат не должны приводить к слепому повтору операции.

## Оставшаяся работа

- Добавить действие «Выдать предмет» непосредственно в карточку Item и связать его с существующим flow `/item-give`; не дублировать бизнес-логику в Discord handler. (Реализовано в commit 1865927; ожидается полная CI/DEV приёмка.)
- Переиспользовать API `POST /api/internal/discord/items/targets` (`ItemTargetsPath`) для списка получателей и `POST /api/internal/discord/items/give` (`ItemGivePath`) для единственной точки мутации.
- Добавить Discord flow из карточки: adventure UUID → target character → quantity → сводка → одноразовое подтверждение. Если карточка не несёт adventure context, запросить UUID через modal; окончательную проверку GM конкретного приключения оставлять Backend.
- Перед подтверждением повторно запросить `POST /api/internal/discord/items/detail` (`ItemDetailPath`) и сверить стабильный Item UUID, чтобы не использовать устаревшую карточку.
- Pending state должен быть привязан к Discord user/guild, приключению, Item UUID, target и quantity; данные для `ItemGivePath` брать из серверного pending state, а не из `custom_id`.
- Уточнить UX количества для предметов, которые PF2e не объединяет в стек, и явно объяснять ограничение до подтверждения.
- Завершить ручную DEV-приёмку для Compendium Item, World Item, Actor transfer, разных количеств и unstacked Item.
- Проверить stale Discord interactions, повторное нажатие, конфликт operation ID с другим payload, Relay timeout и отказ Foundry.
- Сохранить запрет на выдачу Party Actor: это отдельная задача TASK-028.

## Критерии приёмки

- [ ] Мастер может начать выдачу из карточки Compendium/World Item и через `/item-give`.
- [ ] Карточка использует существующие `ItemDetailPath`, `ItemTargetsPath` и `ItemGivePath`; второй Backend/Relay write path не создаётся.
- [ ] В списке получателей доступны только подходящие персонажи активного приключения.
- [ ] Backend повторно проверяет существование Actor и Item, доступность источника и принадлежность персонажа участнику приключения.
- [ ] Количество валидируется с учётом фактической модели Item; нельзя создать невозможный стек.
- [ ] Non-stackable Item выдаётся только в подтверждённо поддерживаемом количестве; неоднозначность не маскируется успехом.
- [ ] Повтор operation ID с тем же payload не вызывает вторую мутацию; с другим payload возвращает конфликт.
- [ ] Таймаут после отправки запроса не вызывает автоматическую повторную выдачу.
- [ ] `delivered` выставляется только после read-back из Foundry, подтверждающего точное изменение количества.
- [ ] Отказ Relay/Foundry возвращает понятный статус; неопределённый исход переводится в `needs_review`.
- [ ] DEV acceptance и регрессионные тесты подтверждают авторизацию, idempotency, read-back и Discord UX.

## Границы безопасности

- Не создавать Actor и не менять XP, уровень, валюту, HP, AC, характеристики, ownership/permissions или произвольные Actor fields.
- Не включать Party Actor в список целей до завершения TASK-028 и отдельного решения владельца.
- Не использовать отозванный Relay key. Любой новый credential требует отдельного действующего решения владельца и должен иметь минимально необходимые scopes.
- Production write scope/deployment не разрешены этой задачей.

## Прогресс

- 2026-12-12 — Задача выделена из общего плана TASK-026. Первичный аудит: основная выдача персонажу уже реализована через `/item-give`, durable ledger, idempotency и точный read-back; действие из карточки Item и ручная DEV-приёмка остаются открытыми.


## Детальный план связи карточки с существующим API

### Существующие точки интеграции

| Discord/Backend элемент | Текущее назначение | Роль в flow карточки |
|---|---|---|
| `showItemInfo` | Формирует Embed карточку | Добавить кнопку `Выдать персонажу` с `fm-item-give-start:<opaque-key-or-item-reference>` |
| `handleItemInfoButton` | Открывает карточку из поиска | Оставить открытие карточки и ссылки на reference Item без изменения поведения |
| `ItemDetailPath` — `POST /api/internal/discord/items/detail` | Возвращает Item detail | Повторно проверить UUID перед показом формы подтверждения |
| `ItemTargetsPath` — `POST /api/internal/discord/items/targets` | Возвращает связанные character/NPC цели | Наполнить select получателя |
| `ItemGivePath` — `POST /api/internal/discord/items/give` | Выполняет GM-only выдачу | Отправить готовый payload после подтверждения; единственная точка мутации |
| `AdventureRewardsPath` — `POST /api/internal/discord/adventure/rewards` | Возвращает журнал операций | Дать ссылку/инструкцию проверить delivered или needs_review |

### Последовательность Discord interactions

1. `showItemInfo` получает detail и формирует карточку. Для Compendium/World Item добавляется отдельная кнопка выдачи; для неподдерживаемых или неидентифицируемых Item кнопка не показывается.
2. Нажатие `fm-item-give-start` начинает flow, привязанный к Discord user и guild. Не помещать весь payload в Discord `custom_id`; использовать короткий случайный ключ к server-side pending state.
3. Запросить adventure UUID через modal, если он ещё не известен из контекста. UUID не считается доказательством доступа.
4. Вызвать `ItemTargetsPath` с текущей Discord identity и показать выбор персонажа. Список может быть длиннее лимита Discord select — использовать существующую пагинацию `selectionFlow`.
5. Запросить quantity (1–999) и показать сводку adventure/item/recipient/quantity. Уточнить ограничение для unstacked/non-stackable Item; не обещать поддержку количества, пока оно не подтверждено.
6. Перед созданием confirmation повторно вызвать `ItemDetailPath` и сверить тот же UUID. Сформировать UUID v4 `operation_id` и одноразовый pending grant, связанный с инициатором, guild, adventure, Item, target и quantity.
7. При подтверждении `handleItemGiveButton` вызывает `ItemGivePath` с `adventure_id`, `operation_id`, `target_character_id`, `item_uuid`, `quantity` и identity. В первой версии карточки `source_character_id` отсутствует; Actor→Actor transfer продолжает работать через существующий `/item-give`.
8. Обработать ответ строго по контракту: `delivered` + `verified=true` — успех; `needs_review` — запрет повторной выдачи и переход к `/adventure-rewards`; любой timeout/неопределённость — не создавать новую операцию автоматически.

### Что не нужно менять

- Не создавать новый Backend endpoint для самой выдачи: `giveAdventureItem` уже выполняет authorization, adventure GM check, Actor resolution, idempotency, ledger/audit, Relay `POST /give` и точный read-back.
- Не переносить Relay вызовы в Discord bot.
- Не добавлять Party Actor: это TASK-028.
- Не включать Actor→Actor transfer в карточный flow до отдельного UX; существующая slash-команда остаётся доступной.
- Не использовать отозванный Relay credential. Кодирование Discord flow и тесты не требуют Relay вызовов; DEV mutation acceptance возможна только с новым действующим credential и отдельным разрешением владельца. Production не затрагивать.

### Тесты нового flow

- Карточка с Compendium UUID и World UUID добавляет правильную кнопку; reference buttons продолжают работать.
- Неподдерживаемый/пустой UUID не создаёт кнопку и не начинает flow.
- Modal, target select, quantity, confirmation и API payload проверяются отдельными тестами.
- Stale/expired flow, чужой user/guild, повторный клик и bot restart не вызывают `ItemGivePath`.
- Контрактный тест проверяет, что ровно одно подтверждение вызывает существующий `ItemGivePath`, а не другой write route.
- Результаты `delivered`, `needs_review`, HTTP error и timeout отображаются безопасно и не запускают blind retry.

- 2026-12-13 — Реализирована кнопка выдачи из карточки Compendium/standalone World Item: modal UUID приключения и количества, server-side pending selection flow, существующие ItemTargetsPath/ItemGivePath и подтверждение. Добавлены unit tests. Backend/docs/compose/operations checks прошли на 278525a; PostgreSQL 15/16/18 выполнялись на момент checkpoint. Relay не вызывался.
