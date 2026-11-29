---
id: FM-REQ-002
title: 1. Основа приложения
type: functional
status: proposed
priority: must
created_at: '2026-11-17'
updated_at: '2026-11-29'
verification: test
owner: project-owner
related_tasks:
- TASK-003
---

# 1. Основа приложения

## Statement

Реализовать Go backend, PostgreSQL schema/migrations, Discord-first identity and authorization, отдельную service authentication для bot-to-API, аудит, Docker Compose, резервное копирование и воспроизводимое развёртывание.

## Rationale and source

Полный [план этапов](../../docs/development/roadmap.md), [overview](../../docs/architecture/overview.md). По решению владельца основной пользовательский интерфейс — Discord bot/guild; Discord OAuth и browser sessions не входят в текущий scope. Foundry Relay token не является пользовательской авторизацией.

## Acceptance criteria

- [x] Production API health/readiness endpoints возвращают HTTP 200; CI workflow содержит database/backend checks (успешный run проверяется отдельно).
- [ ] Discord identity, registration, RBAC, owner bootstrap and revocation работают с полным набором authorization tests. Реализованы /role-revoke и /role-unmap; comprehensive route matrix ещё не закрыта.
- [x] Bot-to-API service token отделён от Foundry Relay credentials.
- [ ] Privileged operations имеют полный audit coverage.
- [ ] Backup/restore проверен восстановлением в отдельную пустую test DB.
- [ ] Чистая установка и обновление описаны и воспроизводимы.
- [ ] Foundry integration соблюдает FM-REQ-014.

## Verification

CI и runtime проверки; отдельный backup/restore drill без воздействия на Production data.

## Implementation update — 2026-11-29 (continued)

Добавлены прямой отзыв ролей player/gm и удаление Discord role mapping через отдельные slash-команды. Обе операции требуют settings.manage и пишут audit events. Migration 0005 удаляет legacy broad DML grants с runtime DB role; CI проверяет запрет UPDATE/DELETE audit_log и разрешённые column-level writes. Requirement остаётся proposed до полного authorization/audit coverage и фактического Production operations acceptance.

## Notes

Discord OAuth/browser session из исходного импортированного плана заменён Discord-first bot authentication по решению владельца. Этапное требование остаётся proposed до полного acceptance.


## Implementation update — 2026-11-29

Production API, PostgreSQL и Discord bot развёрнуты и работают; bot использует отдельную service authentication. Полный RBAC authorization coverage, audit coverage, backup/restore drill, воспроизводимые migrations/clean install и resource/log monitoring остаются незакрытыми критериями. Поэтому requirement остаётся proposed.
