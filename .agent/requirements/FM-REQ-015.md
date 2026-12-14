---
id: FM-REQ-015
title: Переговорные сделки и безопасный обмен Foundry Items
type: functional
status: approved
priority: must
created_at: '2026-12-13'
updated_at: '2026-12-13'
verification: inspection
owner: project-owner
related_tasks: [TASK-027, TASK-030, TASK-031, TASK-032, TASK-033]
tags: [foundry, relay, items, deals, discord]
---

# FM-REQ-015 — Переговорные сделки и безопасный обмен Foundry Items

Приложение MUST поддерживать GM выдачу предметов из Compendium/World Items, переговорный обмен между двумя персонажами с подтверждением обеих сторон и сделки игрока с Мастером. Foundry остаётся единственным источником истины. Relay не меняется; приложение использует только существующие /give и, после проверки контракта, /remove через фиксированные Backend методы.

## Acceptance criteria

- [ ] GM выдаёт Compendium/World Item из карточки существующему Actor после проверки доступа, idempotency и read-back.
- [ ] Владелец персонажа предлагает предметы; получатель принимает, отклоняет или формирует встречное предложение.
- [ ] Добавление/удаление позиций и изменение количества создаёт новую revision и сбрасывает оба подтверждения.
- [ ] Исполнение Actor→Actor требует подтверждения обеими сторонами одной revision.
- [ ] Backend повторно проверяет ownership, Actor, Item UUID и количество перед исполнением.
- [ ] Actor→Actor использует фиксированный /give; обе стороны проверяются read-back.
- [ ] Сделка с Мастером не требует Actor мастера; Master Items выдаются игроку, player Items удаляются из Actor только через фиксированный /remove.
- [ ] /remove выключен до проверки точного контракта Relay; Relay не модифицируется.
- [ ] Все события durable-аудируются и публикуются в административном Discord-чате.
- [ ] Частичное/неоднозначное исполнение → needs_review; нет blind retry.
- [ ] Нет generic Relay proxy и произвольных Actor writes.
- [ ] Не изменяются валюта, XP, уровень, характеристики, ownership и permissions.
- [ ] Нет магазинов, покупок/продаж за валюту или экономического ledger.
- [ ] DEV acceptance — только с новым credential и явным разрешением владельца; Production не затрагивается.

Decision: ADR-0005.
