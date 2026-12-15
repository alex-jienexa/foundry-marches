---
id: TASK-038
title: Команда /say и автоматический выбор единственного персонажа
status: done
priority: high
assignee: unassigned
created_at: '2026-12-15'
updated_at: '2026-12-15'
estimate: null
parent: TASK-036
depends_on: [TASK-036]
requirement_ids: [FM-REQ-016]
files_owned: [src/backend/cmd/discord-bot/, src/backend/internal/discordapi/, docs/]
labels: [discord, roleplay, character, ux]
---

# TASK-038 — /say: короткий путь к ролевому сообщению

## User scenario

Игрок хочет написать реплику от лица персонажа. Он вызывает /say, вводит сообщение и отправляет его. Если персонаж один — выбор не нужен; если доступно несколько — пользователь выбирает нужного.

## Objective

Добавить /say как короткий алиас существующего /character-say и сделать параметр персонажа необязательным только при однозначном выборе.

## Scope

- Сохранить /character-say и направить обе команды в общий handler/service path.
- /say message: при ровно одном доступном активном персонаже разрешает его Backend по аутентифицированной Discord identity.
- Если персонажей несколько, показать обязательный выбор; не выбирать произвольно.
- Если персонажей нет, объяснить регистрацию/привязку.
- GM с `foundry.manage` видит первым дополнительный вариант «Мастер» для общих RP-сообщений; далее идут активные персонажи/NPC.
- Выбор «Мастер» доступен только при `foundry.manage`; Backend возвращает capability из собственной RBAC-проверки, а не из клиентского флага. Право повторно проверяется при выборе, публикации и подтверждении перепубликации.
- Сообщение от имени Мастера публикуется с username `Мастер` и аватаром Discord-бота; Actor avatar/name остаются для персонажей.
- Если у GM ровно один Actor, авто-выбор не применяется: выбор между Actor и «Мастер» неоднозначен. Если у GM нет Actor, доступен только «Мастер».
- Backend повторно проверяет ownership/status/permission при отправке. Нельзя доверять UUID из Discord interaction.
- Сохранить ограничения TASK-036: выделенный ролевой канал, подтверждение перепубликации вне канала, Discord лимит, mention suppression, ephemeral feedback и webhook cleanup.
- Discord schema: character не required; автоматический выбор только при count=1.

## Excluded

Изменение Foundry chat bridge, приватности Foundry messages, выбор последнего персонажа при нескольких вариантах без явного согласия, новые права или обход Backend authorization.

## Acceptance criteria

- [x] /say message: отправляет от единственного доступного персонажа без дополнительного шага.
- [x] При 0 персонажей выводится полезный следующий шаг.
- [x] При 2+ персонажах требуется явный приватный выбор; сообщение не публикуется до него.
- [x] /say и /character-say работают через одну реализацию.
- [x] GM/NPC access и ownership повторно проверяются Backend на каждом действии.
- [x] Wrong-channel confirmation, лимиты, mentions и webhook lifecycle сохранены.
- [x] Unit tests покрывают порядок «Мастер» первым, отсутствие выбора «Мастер» для игрока и использование аватара бота.
- [x] API authorization tests и DEV acceptance подтверждают отказ игроку/подменённому interaction и успешную публикацию GM.
- [x] Владелец сообщил, что ручная проверка сценариев игрока и GM прошла без оставшихся проблем.

## Progress log

- 2026-12-15 — UX-расширение TASK-036, не заменяет приёмку исходной задачи.
- 2026-12-15 — Добавлен `/say` как alias общего handler, необязательный character option, строгий авто-выбор только при одном доступном Actor и одноразовый приватный выбор при нескольких. Сохранены backend resolve, wrong-channel confirmation и webhook lifecycle. Добавлены тесты команд и single-Actor auto-selection; Project checks #1368 прошёл (7/7 jobs, включая Backend gofmt/tests/vet, Compose и PostgreSQL 15/16/18); DEV acceptance ожидается.
- 2026-12-15 — Добавлен режим общего RP-автора «Мастер» для `foundry.manage`: первый пункт autocomplete/dropdown, bot avatar, повторная Backend RBAC-проверка на submit/selection/confirmation. Для GM отключён авто-выбор даже при одном Actor, поскольку доступен второй автор. Добавлены unit tests для списка авторов и аватара.
- 2026-12-15 — Владелец сообщил, что ручная проверка /say для игрока и GM прошла без оставшихся проблем; TASK-038 закрыта. Project checks #1435 — success.
