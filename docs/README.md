# FoundryMarches — документация

Статус: **Go backend, Discord bot, Foundry Relay integration и отдельное Production-окружение реализованы частично и работают в подтверждённом deployment**. Полные этапы 0–11 остаются roadmap; см. [актуальный статус](development/roadmap.md), [контрольные точки](development/milestones.md) и [веху Production deployment](development/milestone-production-deployment.md).

## По роли и задаче

| Задача | Полный источник |
|---|---|
| Общая архитектура, стек, процессы, безопасность | [overview.md](architecture/overview.md) |
| Границы модулей | [components.md](architecture/components.md) |
| Foundry, владение данными, идемпотентность, Спайк 0 | [foundry.md](architecture/foundry.md) |
| Obsidian, WebDAV, Codex, конфликты | [obsidian.md](architecture/obsidian.md) |
| Риски исходного ТЗ | [review.md](architecture/review.md) |
| Конечные автоматы | [states.md](architecture/states.md) |
| Экспедиции | [expeditions.md](architecture/expeditions.md) |
| Фракции | [factions.md](architecture/factions.md) |
| Обоснование БД, аудит и разделение DB/application | [database/design.md](database/design.md) |
| Исполняемая схема | [database/schema.sql](database/schema.sql) |
| Все таблицы и DDL | [database/tables.md](database/tables.md) |
| DBML, ER и их ограничения | [database/README.md](database/README.md) |
| Миграции | [database/migrations.md](database/migrations.md) |
| Полный план 0–11 | [development/roadmap.md](development/roadmap.md) |
| Контрольные точки | [development/milestones.md](development/milestones.md) |
| Рабочий процесс | [development/workflow.md](development/workflow.md) |
| Северный календарь и API для будущего сайта | [Спецификация и план](development/north-calendar-design.md) |
| Нерешённые вопросы владельцу | [development/open-questions.md](development/open-questions.md) |
| Доступность ТЗ и расхождения источников | [development/source-gaps.md](development/source-gaps.md) |
| API: что определено, а что нет | [api/README.md](api/README.md) |
| Оригиналы, хэши и карта переноса | [reference/README.md](reference/README.md) |
| Анализ PAD и внесённые изменения | [repository-analysis.md](repository-analysis.md) |
| Эксплуатация Production, backup/restore и мониторинг | [operations/production.md](operations/production.md) |
| Реальные результаты проверок | [verification.md](verification.md), [Production smoke checks 2026-11-25](verification/production-2026-11-25.md), [Relay scoped chat bridge 2026-11-30](verification/relay-scoped-chat-bridge-2026-11-30.md) |
| Foundry Chat ↔ Discord: итоговая приёмка | [Отчёт 2026-12-01](verification/chat-bridge-2026-12-01.md), [инструкции бота](integrations/discord-bot.md) |
| Релиз v0.2.4 | [Заметки релиза](release/v0.2.4.md), [инструкция обновления Production](release/v0.2.4-deployment.md), [опубликованный GitHub Release](https://github.com/alex-jienexa/foundry-marches/releases/tag/v0.2.4) |
| Черновик релизных заметок чата | [chat-bridge-draft.md](release/chat-bridge-draft.md) |

## Диаграммы (проектное решение, не запущенная система)

[Системная](architecture/diagrams/system.mmd) · [Развёртывание](architecture/diagrams/deployment.mmd) · [Операция Foundry](architecture/diagrams/sequence.mmd) · [ER](database/er-diagram.mmd).

## Минимальная проверка

```bash
python3 -m pip install -r requirements-docs.txt
python3 scripts/validate_artifacts.py
python3 scripts/generate_database_docs.py --check
```

Для реального выполнения DDL и SQL-тестов нужен PostgreSQL 15 или 16 с `btree_gist`; [команды](../tests/database/README.md). Go backend, Discord bot, Docker Compose и CI уже реализованы частично; operational scripts и ручные SQL migrations описаны в operations и database docs. Полный миграционный runner и browser frontend не входят в текущий подтверждённый scope.
