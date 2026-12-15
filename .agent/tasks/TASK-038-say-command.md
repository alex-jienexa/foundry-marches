---
id: TASK-038
title: Команда /say и автоматический выбор единственного персонажа
status: ready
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
- GM с foundry.manage может выбрать активного персонажа/NPC; при неоднозначности выбор обязателен.
- Backend повторно проверяет ownership/status/permission при отправке. Нельзя доверять UUID из Discord interaction.
- Сохранить ограничения TASK-036: выделенный ролевой канал, подтверждение перепубликации вне канала, Discord лимит, mention suppression, ephemeral feedback и webhook cleanup.
- Discord schema: character не required; автоматический выбор только при count=1.

## Excluded

Изменение Foundry chat bridge, приватности Foundry messages, выбор последнего персонажа при нескольких вариантах без явного согласия, новые права или обход Backend authorization.

## Acceptance criteria

- [ ] /say message: отправляет от единственного доступного персонажа без дополнительного шага.
- [ ] При 0 персонажей выводится полезный следующий шаг.
- [ ] При 2+ персонажах требуется явный выбор; сообщение не публикуется до него.
- [ ] /say и /character-say работают через одну реализацию.
- [ ] GM/NPC access и ownership проверяются Backend на каждом действии.
- [ ] Wrong-channel confirmation, лимиты, mentions и webhook lifecycle сохранены.
- [ ] Тесты покрывают 0/1/2+ персонажей, forged UUID, GM/NPC и обе команды.
- [ ] DEV acceptance подтверждает сценарий игрока и GM.

## Progress log

- 2026-12-15 — UX-расширение TASK-036, не заменяет приёмку исходной задачи.
