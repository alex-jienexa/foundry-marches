---
id: TASK-032
title: Сделки с Мастером и ограниченное удаление Item
status: in_progress
priority: high
assignee: unassigned
created_at: '2026-12-13'
updated_at: '2026-12-13'
parent: TASK-030
depends_on: [TASK-019, TASK-030]
requirement_ids: [FM-REQ-014, FM-REQ-015]
---

# TASK-032 — Сделки с Мастером и ограниченное удаление Item

Добавить Мастера как виртуальную сторону сделки без Foundry Actor. Мастер предлагает Compendium/World Items; предметы игрока, согласованные к передаче Мастеру, удаляются из Actor и не помещаются в другой Actor.

## Предварительный gate

До включения удаления подтвердить точный Relay 3.4.1 POST /remove контракт: поля, quantity, удаление последнего экземпляра, unstacked Item, ответ и ошибки. Не менять Relay. Если контракт недоступен — оставить функцию выключенной и не угадывать payload.

## Исполнение

- GM deal связан с активным приключением и его GM.
- Предметы Мастера: Compendium/World UUID → Actor игрока через фиксированный POST /give.
- Предметы игрока: embedded Item UUID из Actor игрока → удаление через фиксированный POST /remove.
- Master Actor не создаётся; предметы не хранятся в app DB как inventory.
- Перед мутацией проверить revision, ownership, Actor, Item и количество.
- Каждая мутация имеет отдельный operation ID, intent/audit и read-back.
- Частичное исполнение или timeout → needs_review; никаких автоматических retries.

Критерии:
- [ ] Мастер предлагает доступные Compendium/World Items.
- [ ] Игрок может добавлять и убирать свои позиции до подтверждения.
- [ ] Обе стороны подтверждают одну revision.
- [ ] Item игрока удаляется только после финального согласия и только из указанного Actor.
- [ ] Удалённые предметы не перемещаются в Master Actor или app DB inventory.
- [ ] Relay remove request использует только подтверждённый контракт и имеет contract tests.
- [ ] Read-back подтверждает точное изменение инвентаря.
- [ ] Admin audit отражает предмет, количество, Actor, инициатора и результат.

Не меняет Relay, не разрешает произвольное удаление Entity/Actor и не реализует валюту/цены.
