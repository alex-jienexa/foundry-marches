---
id: TASK-020
title: Управление временем жизни idle HTTP-соединений Bot → API
status: backlog
priority: low
assignee: unassigned
created_at: '2026-11-29'
updated_at: '2026-11-29'
estimate: null
parent: null
depends_on:
- TASK-003
requirement_ids: []
files_owned:
- src/backend/
- tests/
- docs/
labels:
- stage-1
- reliability
- http
- v0.3
---

# TASK-020 — Idle HTTP connection lifecycle

## Objective

Устранить редкую гонку при повторном использовании keep-alive соединения между Discord bot и API, когда клиент и сервер имеют сопоставимые idle timeouts. В Production 2026-11-29 единичный EOF наблюдался один раз и не повторился за следующие 25 минут; инцидент не блокировал работу приложения. Это плановое улучшение, не production hotfix.

## Scope

- Проверить HTTP client Transport и server IdleTimeout.
- Установить client IdleConnTimeout заметно ниже server IdleTimeout (предварительная цель: 30s против 60s).
- Проверить общий Client.Timeout с учётом последовательных DB/Relay/Foundry health checks; не обрывать корректный медленный ответ раньше серверного deadline.
- Сохранить reuse keep-alive connections; не отключать keep-alive без доказанной необходимости.
- Добавить диагностику длительности запроса и классификацию transport errors (включая EOF и timeout) без логирования токенов/секретов.
- Покрыть тестами повторные запросы после idle периода, серверное закрытие соединения и повторный запрос после stale connection.
- Убедиться, что syncClient и его длительный timeout не меняются случайно.

## Acceptance criteria

- [ ] Client idle pool connections закрываются раньше серверного IdleTimeout.
- [ ] Health-check client timeout покрывает допустимое время ответа endpoint.
- [ ] Повторные запросы после idle периода не приводят к необработанному EOF; retry допускается только безопасно для идемпотентного status POST.
- [ ] Тесты проверяют последовательность запросов и закрытие idle connection со стороны сервера.
- [ ] Ошибки логируются с типом и длительностью без секретов.
- [ ] Production rollout выполняется только в составе планового релиза и проверяется без ненужного restart/изменения других сервисов.

## Notes

Предполагаемая причина — несовпадение Bot health interval 60s и API IdleTimeout 60s при сохранении клиентом idle keep-alive соединения. Это гипотеза, не доказанная первопричина. Реализовать как профилактику и добавить наблюдаемость, не объявлять текущий единичный EOF критическим дефектом.
