---
id: FM-REQ-005
title: 4. Награды и экономика
type: functional
status: proposed
priority: must
created_at: '2026-11-17'
updated_at: '2026-11-17'
verification: test
owner: project-owner
related_tasks:
- TASK-006
---

# 4. Награды и экономика

## Statement

Реализовать весь состав этапа без сокращения: валюты и журнал, награды, монеты, предметы, магазины, бюджет сокровищ

## Rationale and source

Полный [план этапов](../../docs/development/roadmap.md); [профильный полный раздел](../../docs/database/design.md). Ссылки на сценарии исходного ТЗ сохранены, но само ТЗ отсутствует — не достраивать его по предположениям. [Открытые вопросы](../../docs/development/open-questions.md) решает project-owner перед зависимой реализацией.

## Acceptance criteria

- [ ] Проверки: покупка при недоступном Foundry остаётся «в ожидании»; ручная правка XP в Foundry даёт `external_adjustment`; обратная проводка
- [ ] Итог: сценарии C и D из ТЗ
- [ ] Для всех операций выполняются серверные permissions/CanSee, журналы/инварианты и безопасность из полных разделов.
- [ ] DB → API/curl → bot → UI, если применимо этапу; источники истины, контекст и тесты обновлены.

## v0.3 scope

Полный scope и критерии релиза v0.3 описаны в [v0.3 requirements](../../docs/development/v0.3-requirements.md). Это требование остаётся proposed до полного прохождения acceptance criteria этапа 4.

## Verification

Фактические команды и результаты фиксируются в задаче; текст плана не служит доказательством реализации.
