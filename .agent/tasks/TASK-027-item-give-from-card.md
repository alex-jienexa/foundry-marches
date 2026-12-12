---
id: TASK-027
title: Выдача предмета персонажу из карточки Foundry Item
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-12-12'
updated_at: '2026-12-12'
estimate: null
parent: TASK-026
depends_on:
- TASK-015
- TASK-019
- TASK-025
- TASK-026
requirement_ids:
- FM-REQ-014
- FM-REQ-003
files_owned:
- src/backend/cmd/discord-bot/
- src/backend/internal/discordapi/
- tests/
- docs/
- .agent/
labels:
- foundry
- pf2e
- item-give
- discord-ux
- gm-only
---

# TASK-027 — Выдача предмета персонажу из карточки Foundry Item

## Цель

Сделать карточку предмета Foundry непосредственной точкой запуска выдачи. Мастер должен найти предмет, открыть его карточку, выбрать приключение и персонажа, указать количество, проверить сводку и подтвердить выдачу — без ручного копирования UUID предмета в отдельную slash-команду.

Задача не создаёт второй механизм выдачи. Она связывает существующую Discord-карточку с уже работающим Backend API и сохраняет действующие гарантии авторизации, идемпотентности, аудита и проверки результата в Foundry.

## Что уже реализовано и должно быть переиспользовано

**Discord:**
- `/item-search` — поиск Compendium и World Items; кнопки результата открывают карточку.
- `/item-info uuid:` — открытие карточки по UUID.
- `showItemInfo(...)` в `src/backend/cmd/discord-bot/items_rewards.go` — Embed карточка, характеристики, изображение и ссылки на связанные Item.
- `handleItemInfoButton(...)` — открытие карточки из результатов поиска.
- `/item-give adventure_id: item_uuid: quantity:` — самостоятельный рабочий сценарий выдачи.
- `handleItemGiveButton(...)` — одноразовое подтверждение, привязанное к Discord user/guild и имеющее срок действия.

**Backend API:** маршруты зарегистрированы в `src/backend/internal/discordapi/handler.go`, константы бота — в `src/backend/cmd/discord-bot/main.go`.

| Константа | Endpoint | Назначение в новом flow |
|---|---|---|
| `ItemDetailPath` | `POST /api/internal/discord/items/detail` | Карточка Item; повторная проверка UUID перед подтверждением |
| `ItemTargetsPath` | `POST /api/internal/discord/items/targets` | Список связанных персонажей/Actor для Discord select |
| `ItemGivePath` | `POST /api/internal/discord/items/give` | Единственная точка выполнения выдачи |
| `AdventureRewardsPath` | `POST /api/internal/discord/adventure/rewards` | История результата |

Текущий `itemGiveRequest` содержит `adventure_id`, `operation_id`, `target_character_id`, необязательный `source_character_id`, `item_uuid`, `quantity` и Discord identity (`guild_id`, `discord_user_id`, `discord_role_ids`).

Backend `giveAdventureItem` уже проверяет `foundry.manage`, GM активного приключения, целевого/исходного персонажа и привязку Actor; использует фиксированный Relay `POST /give`, durable `adventure_reward_operations`, idempotency и append-only audit. После записи он перечитывает Actor из Foundry и проверяет точную прибавку количества у получателя; при transfer — точное уменьшение у источника. Неоднозначный результат переводится в `needs_review`, а не в `delivered`.

**Не дублировать этот backend flow, не добавлять второй Relay writer и не вызывать Relay из Discord-бота.**

## Целевой Discord UX

1. Мастер открывает карточку через `/item-search` или `/item-info`.
2. В карточке появляется действие **«Выдать персонажу»**. Кнопка — только UX, не механизм авторизации.
3. Бот собирает UUID приключения. Если контекст приключения не доступен из карточки, первая версия использует Discord modal для ввода UUID. Backend всё равно проверяет, что пользователь — GM именно этого приключения.
4. Бот запрашивает `ItemTargetsPath` и показывает select получателя. Для списка больше лимита Discord select использовать существующую пагинацию selection flow.
5. Мастер задаёт количество (1–999). UI не должен предполагать stackability; окончательная проверка остаётся в Backend/Foundry.
6. Бот показывает сводку: приключение, Item (название, UUID, источник), получатель и количество.
7. Подтверждение создаёт UUID v4 `operation_id` и одноразовый pending state, привязанный к Discord user, guild, adventure, Item, target и quantity.
8. При подтверждении бот отправляет существующий `ItemGivePath`. Payload собирается из pending state, а не из недоверенных полей `custom_id`.
9. `delivered` показывается как успех только при `verified=true`. `needs_review` направляет к `/adventure-rewards` и запрещает слепой повтор. Прочие ошибки не должны сообщать об успешной выдаче.

## План реализации

### 1. Аудит и минимальный Discord flow

- Повторно проверить обработчики `/item-info`, `fm-item-info:`, `/item-give`, `fm-item-give:` и `selectionFlow`.
- Добавить отдельную кнопку `fm-item-give-start:` в карточку, не смешивая её с кнопками ссылок на связанные Item.
- Первая версия из карточки покрывает Compendium и World Item. Actor embedded Item transfer остаётся в текущем `/item-give` с `source_character_id`, пока не спроектирован отдельный безопасный UX.
- Добавить flow: adventure UUID → target character → quantity → summary/confirmation.
- Повторно запросить `ItemDetailPath` перед подтверждением и сверить UUID, чтобы не использовать устаревшую карточку.

### 2. Связь с существующим API

- Переиспользовать `ItemTargetsPath` для списка целей.
- Переиспользовать `ItemGivePath` для единственной мутации; payload должен совпадать с существующим `itemGiveRequest`.
- Сначала проверить достаточность `giveAdventureItem`; при обнаружении пробела расширять текущий handler/service, а не создавать параллельный endpoint.
- `AdventureRewardsPath` оставить существующим способом просмотра результата; отдельный endpoint для выдачи не добавлять без обоснованной необходимости.

### 3. Безопасность и устойчивость Discord interactions

- Каждое действие привязать к Discord user и guild; pending confirmation одноразовый и короткоживущий.
- Повторно проверять permission на Backend. Скрытие кнопки/компонента не является security boundary.
- Stale interaction, чужой пользователь, другая guild, второй клик и истёкшее состояние должны завершаться без мутации.
- Не генерировать новый operation ID для автоматического повтора после неопределённого результата. Отправлять мастера проверять `/adventure-rewards`.
- Не принимать локализованное имя как идентификатор: только стабильный Item UUID.

### 4. Тесты и приёмка

- Unit tests карточки: кнопка присутствует только для поддерживаемого Item-контекста; reference buttons продолжают работать.
- Discord interaction tests: старт, ввод adventure UUID, target select, quantity, summary, confirm, истечение, чужой user/guild, двойной клик и restart.
- API contract tests: flow вызывает существующие `ItemTargetsPath` и `ItemGivePath` с полным корректным payload и UUID операции.
- Backend regression tests: non-GM, GM не того приключения, неизвестный/отвязанный/архивный Actor, invalid Item/quantity, повтор operation ID и конфликт payload.
- Проверить `delivered`, `needs_review`, 4xx/5xx и сетевую неопределённость без ложного успеха.
- Запустить Go format/tests/vet, Compose, Documentation, Operations и PostgreSQL 15/16/18 CI.
- Ручная DEV-выдача возможна только после получения нового действующего Relay credential и отдельного разрешения владельца. Отозванный credential не использовать. Production не затрагивать.

## Критерии приёмки

- [ ] Из карточки Compendium Item можно начать выдачу без копирования UUID в `/item-give`.
- [ ] Из карточки World Item можно начать выдачу только при наличии требуемых прав; Backend остаётся авторитетным.
- [ ] Мастер выбирает приключение, персонажа, количество, видит сводку и подтверждает операцию.
- [ ] Подтверждения привязаны к user/guild; stale/повторные/чужие interactions не выполняют мутацию.
- [ ] Flow использует существующие `ItemTargetsPath` и `ItemGivePath`; второго Relay writer/API механизма нет.
- [ ] Backend повторно проверяет GM конкретного приключения, Actor link, Item identity и quantity.
- [ ] Повтор operation ID не создаёт дубликат; тот же ID с иным payload отклоняется.
- [ ] Успех сообщается только при `delivered` + подтверждённом Foundry read-back.
- [ ] `needs_review` ведёт к `/adventure-rewards`; слепой retry отсутствует.
- [ ] Party Actor, Item removal, XP, level, currency, attributes и произвольные Actor updates остаются вне scope.
- [ ] Unit/API/Discord/DB тесты и Project CI проходят.
- [ ] Ручная DEV-приёмка документирована; Production не менялась.

## Вне scope

- PF2e Party Sheet — TASK-028.
- Панель подготовки/распределения наград — TASK-029.
- Удаление Item — TASK-019.
- Actor → Actor transfer UX из карточки инвентаря (существующая slash-команда остаётся доступной).
- Магазин, покупка/продажа, валюта, XP и автоматические награды.
- Production Relay write scope/deployment.

## Связанные документы

- [TASK-015 — поиск предметов Foundry](TASK-015-foundry-item-search.md)
- [TASK-019 — GM Item write boundary](TASK-019-gm-item-management.md)
- [TASK-026 — v0.2.6: поиск и награды](TASK-026-v026-foundry-items-rewards.md)
- [TASK-028 — PF2e Party Sheet](TASK-028-pf2e-party-sheet.md; будущая задача)
- [TASK-029 — награды приключения](TASK-029-adventure-rewards.md; будущая задача)
- [ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md)
- [DEV acceptance](../../docs/testing/items-dev-acceptance.md)
- [Discord bot](../../docs/integrations/discord-bot.md)

## Progress log

- 2026-12-12 — По аудиту подтверждено, что Backend выдача уже реализована через `POST /api/internal/discord/items/give`, список целей — через `POST /api/internal/discord/items/targets`, а карточка — через `ItemDetailPath` и `showItemInfo`. Основной пробел — кнопка/Discord flow из карточки, вызывающий существующий механизм.
- 2026-12-12 — Relay credential отозван владельцем. Кодирование Discord UX и тесты не требуют Relay вызовов; реальная DEV-выдача заблокирована до нового действующего credential и отдельного разрешения. Production не затрагивать.
