<!-- Current implementation status and owner-approved architecture, updated 2026-11-29. The imported source plan below is retained as historical source material; conflicts are superseded by ADR-0003. -->

# Актуальный статус реализации

Исходные этапы 0–11 и их продуктовый смысл сохраняются. Технические задачи можно переставлять с учётом зависимостей, не теряя acceptance criteria. Небольшие вертикальные задачи не закрывают этап целиком.

## Обязательная архитектурная граница Foundry

[ADR-0003](../../.agent/decisions/ADR-0003-foundry-authority-and-read-only-relay.md) — действующее решение владельца и имеет приоритет над противоречащими формулировками импортированного плана ниже.

- Foundry — единственный источник истины для Actor sheet data и PF2e mechanics.
- Relay используется для чтения и синхронизации. Приложение не записывает XP, уровень, валюту/монеты, характеристики, способности, HP, AC, навыки, класс, родословную, предысторию, ownership/permissions, flags или любые произвольные поля Actor.
- Единственное исключение — GM-authorized add/remove Item на существующем Actor (снаряжение, способности и другие Foundry Items). Оно реализуется только отдельным узким flow TASK-019.
- Item write требует серверной проверки GM permission, стабильных Item identifiers, отдельного write credential, operation ID/idempotency, audit, безопасной обработки timeout и read-back из Foundry. Никакого generic Relay write proxy.
- Любые ручные изменения в Foundry должны попадать в приложение через sync; приложение не перезаписывает источник.
- Данные, принадлежащие самому приложению (заявки, приключения, репутация, экспедиции, магазины/ledger и т.п.), продолжают изменяться в PostgreSQL согласно собственным правилам доступа. Это не даёт права писать в Foundry.

## Статус этапов

| Этап | Текущий статус | Подтверждённый прогресс | Основная оставшаяся работа |
|---|---|---|---|
| 0. Спайк | **Завершён (TASK-002)** | Self-hosted Relay, read-only Actor/Item retrieval, lossless snapshots, PF2e decoding, Production scopes, SSE/hooks end-to-end, Headless lifecycle + watchdog, фактические limits/usage и world sync на 18 Actors | WebDAV ETag/If-Match и Campaign Codex перенесены в TASK-007; прикладная обработка отдельных hook types — TASK-021 и связанные sync задачи |
| 1. Основа | Частично выполнен | Go API, PostgreSQL, Compose, health/readiness, bot-to-API service auth, Discord bot и Production deployment | Полный RBAC/security audit, backup/restore drill, clean-install/migrations, мониторинг и operational runbook |
| 2. Персонажи и Foundry | Частично выполнен | Read-only Relay adapter, PF2e decoder/calculator, lossless Actor/Item snapshots, Production sync каждые 5 минут (18 Actors), явная привязка Actor через Discord | Approval/ownership lifecycle, slot limits, NPC lifecycle, durable sync retry/recovery; отдельные vertical tasks: TASK-015 и TASK-019 |
| 3. Приключения | Не начат как полный этап | Сохранён исходный scope | Создание/одобрение/публикация, заявки, очередь, Discord-сценарии |
| 4. Награды и экономика | Не начат | Сохранён исходный scope | App-owned ledger, награды, магазины, бюджет сокровищ и GM Item fulfillment |
| 5. Wiki, Obsidian, Campaign Codex | Не начат | Сохранён исходный scope | Wiki, WebDAV, read-only Foundry Codex import |
| 6. Карты | Не начат | Сохранённый scope | Гексы, местность, туман, история исследования |
| 7. Календарь и погода | Не начат | Сохранённый scope | Версии календаря, игровые часы, климат и прогноз |
| 8. Экспедиции | Не начат | Сохранённый scope | Маршруты, состав, припасы, переходы и хроника |
| 9. Фракции | Не начат | Сохранённый scope | Репутация, отношения, территории и политические события |
| 10. Торговое предприятие | Не начат | Сохранённый scope | Склад, персонал, события и GM-approved automation |
| 11. Расширенное | Не начат | Сохранённый scope | Статистика, графы связей, travel calculations и отчёты |

Этап 0 / TASK-002 закрыт 2026-11-29 после подтверждения scopes, SSE, Headless watchdog и Relay limits. Отдельная операционная веха первого Production deployment достигнута 2026-11-25; см. [контрольные точки](milestones.md) и [отчёт о вехе](milestone-production-deployment.md). Она не закрывает этапы 1–2 целиком; этап 0 закрыт отдельно по TASK-002.

## Новые вертикальные задачи

| Задача | Назначение | Статус |
|---|---|---|
| [TASK-014](../../.agent/tasks/TASK-014-production-stabilization.md) | Стабилизация Production, backup/restore, ресурсы и feedback | in_progress |
| [TASK-015](../../.agent/tasks/TASK-015-foundry-item-search.md) | Read-only поиск Actor/Compendium Items | ready |
| [TASK-016](../../.agent/tasks/TASK-016-npc-discord-webhooks.md) | GM-only сообщения от имени NPC через Discord webhooks | ready |
| [TASK-017](../../.agent/tasks/TASK-017-release-automation.md) | GitHub Actions Release и release notes | backlog |
| [TASK-018](../../.agent/tasks/TASK-018-production-deploy-gate.md) | Проверка сервера, immutable deploy и rollback | backlog |
| [TASK-019](../../.agent/tasks/TASK-019-gm-item-management.md) | Единственное исключение: GM add/remove Foundry Item | backlog |
| [TASK-020](../../.agent/tasks/TASK-020-idle-http-connections.md) | Профилактика редкого EOF из-за idle keep-alive lifecycle Bot → API | backlog |
| [TASK-021](../../.agent/tasks/TASK-021-foundry-chat-discord.md) | Read-only пересылка Foundry chat и результатов бросков в Discord | backlog |

## Целевая версия v0.3.0

Текущая линия — **v0.2beta** (плановый prerelease tag `v0.2.0-beta`; не считать релиз опубликованным без GitHub Release). Требования v0.3 собраны в [v0.3 requirements](v0.3-requirements.md).

v0.3 включает полную реализацию этапа 3 «Приключения» (TASK-005) и этапа 4 «Награды и экономика» (TASK-006), а также Foundry Item search (TASK-015), NPC Discord webhooks (TASK-016), GitHub Actions Release с Conventional Commit notes (TASK-017), idle HTTP connection lifecycle improvement (TASK-020) и read-only Foundry Chat → Discord с результатами уже совершённых бросков (TASK-021). Foundry остаётся authority; приложение не выполняет броски и не пишет произвольные данные в Actor.

## Ближайший план разработки

1. **TASK-014 — стабилизация Production:** обратная связь игроков, проверка backup schedule, тестовое восстановление в отдельную БД, мониторинг RAM/OOM/disk/logs.
2. **TASK-005 — приключения / этап 3:** полный lifecycle приключений, публикация, заявки, лимиты мест, очередь и Discord-сценарии.
3. **TASK-006 — награды и экономика / этап 4:** app-owned валюты и ledger, награды, магазины, бюджет сокровищ и безопасная выдача.
4. **TASK-015 — Foundry Item search:** read-only поиск по Actor/Compendium Items через Relay, фильтры, пагинация и outage handling.
5. **TASK-016 — NPC Discord webhooks:** GM-only отправка сообщений от имени NPC, динамические имя/аватар, allow-list каналов, защита credentials и audit.
6. **TASK-017 — GitHub Actions Release:** Conventional Commit grouping, SemVer validation и автоматическая генерация release notes; без Production CD.
7. **TASK-020 — idle HTTP connections:** профилактически согласовать Bot Transport IdleConnTimeout с API IdleTimeout; не считать единичный EOF блокирующим.
8. **TASK-021 — Foundry Chat → Discord:** раздельная обработка hook types, доставка обычных сообщений и результатов бросков только для чтения.
9. **TASK-018 — сервер и безопасное обновление:** проверка нового сервера, immutable image SHA, health/readiness, backup, rollback. Автоматический Production CD остаётся выключенным до прохождения gate и отдельного подтверждения владельца.
10. **TASK-019 — GM Item add/remove:** после поиска и проверки Foundry adapter реализовать узкую запись Item по ADR-0003. Не расширять её до записи других Actor полей; отдельное одобрение и security review обязательны.

Параллельно продолжать полные этапы 1–11 по исходному scope. Вертикальные задачи 015/016/017/020/021/019 не означают закрытия TASK-004 или этапа 2.

## Release policy

- Текущая релизная линия: **v0.2beta**; согласованный prerelease tag — **`v0.2.0-beta`** (публикация требует отдельного GitHub Release).
- Следующая целевая версия: **`v0.3.0`**, основной scope — этапы 3 и 4.
- Conventional Commits уже закреплён; GitHub Actions Release и автоматическая генерация release notes запланированы в TASK-017.
- Release automation не включает Production CD.
- CD заблокирован до TASK-014/TASK-018 и явного owner approval.

## Исторический исходный план этапов

Таблица и описание этапов ниже сохранены для трассировки импортированного ТЗ. Их продуктовый scope остаётся ориентиром, но формулировки, противоречащие ADR-0003 (запись XP/level/coins, запись в Foundry journals и т.п.), не являются действующими требованиями.

<!-- SOURCE: docs/reference/originals/West Marches PF2e — архитектурный план, схема БД и этапы разработки(2).md; полные исходные разделы без сокращений. -->
<!-- Числа, версии и внешние ссылки ниже — утверждения исходного документа, не новая проверка интеграций. -->

## 9. План этапов

Порядок внутри каждого этапа одинаков: сначала миграции и тесты БД, затем API с проверкой через curl, затем команда бота, и только после этого интерфейс. Этап закрывается, когда выполнены его проверки. Сроков я не ставлю: они зависят от вашего времени.

Порядок отличается от ТЗ в двух местах: добавлен Этап 0 (спайк), а экспедиции и фракции стоят после карт, календаря и погоды, на которые опираются, и перед торговым предприятием.

| Этап | Состав | Проверки | Готово, когда |
| --- | --- | --- | --- |
| 0. Спайк (1–2 дня) | relay у вас на хосте; чтение листа PF2e; монеты как предметы; хуки SSE; безголовая сессия; лимит self-hosted relay; ETag и `If-Match` на вашем WebDAV; выгрузка журналов Codex (read-only) | пункты из 2.6, 3.2, 3.6; для каждого — результат и вывод | есть решение «relay или собственный модуль» и образцы данных Codex |
| 1. Основа | Go-каркас, PostgreSQL 15+, миграции, Discord-first identity/RBAC, сервисный токен бота, аудит, Docker Compose, резервные копии | `/readyz`; authorization tests; CI schema/backend tests; восстановление копии в пустую БД | управление пользователями, чистая установка одной командой |
| 2. Персонажи и Foundry | `FoundryGateway` read-only, снимки актёров, привязка с подтверждением, одобрение, лимит, перевод в NPC, sync queue; GM Item add/remove только по ADR-0003 | привязка; лимиты; sync retry/recovery; ручное изменение в Foundry отражается в приложении; GM Item mutation idempotent/read-back | жизненный цикл персонажа в приложении и согласованные Foundry snapshots |
| 3. Приключения | создание, одобрение, публикация, заявки, очередь с предложениями, сообщения Discord | две параллельные заявки на последнее место: одна проходит; предложение истекает и уходит следующему; перенос приключения не ломает периоды | сценарий B из ТЗ целиком |
| 4. Награды и экономика | валюты и журнал приложения, награды, предметы, магазины, бюджет сокровищ | покупка при недоступном Foundry остаётся «в ожидании»; ручные правки Foundry попадают в snapshot; корректировки app ledger обратимы | сценарии C и D из ТЗ с учётом ADR-0003 |
| 5. Wiki, Obsidian, Campaign Codex | Wiki с видимостью и версиями; WebDAV-клиент; журналы Foundry только на чтение | `gm_only`-страница недоступна игроку (404); устаревший `rev` создаёт конфликт; правка в Obsidian появляется в Wiki | сценарий I из ТЗ; Codex → Wiki → Obsidian без потерь |
| 6. Карты | гексы, местность, объекты, туман, история исследования | игрок получает только исследованные гексы; открытие гекса пишет `exploration_history` | сценарий E из ТЗ |
| 7. Календарь и погода | версии календаря, игровые часы, события, климаты, генерация и прогноз | изменение месяца после старта создаёт новую версию; детерминированная погода; игрок не видит погоду неисследованного региона | сценарии F и G из ТЗ |
| 8. Экспедиции | маршруты, состав, припасы, дневные переходы, посещённые гексы | предпросмотр и подтверждение дня; нехватка припасов не списывает в минус; персонаж не может быть в двух активных экспедициях | экспедиция от выхода до возвращения, с хроникой и наградами |
| 9. Фракции | репутация, ступени, отношения, территории, политические события | значение репутации равно сумме журнала приложения; корректировка пишет историю; игрок не видит скрытое | репутация открывает товар в магазине, слой территорий на карте |
| 10. Торговое предприятие | карточка, склад, персонал, события, действия, правила автоматики | правило с `requires_gm_approval = false` отвергается БД | сценарий H из ТЗ |
| 11. Расширенное | статистика, графы связей, расчёт путешествий по погоде, дополнительные отчёты | по задачам | по приоритетам P2 |

<!-- Конец полного перенесённого раздела; исходные абзацы выше сохранены дословно. -->
