# Передача контекста FoundryMarches

## Состояние на 2026-11-29

Рабочая ветка: `feat/v0.3`. Она создана от актуального `main`; содержит release v0.2.1 notes, план v0.3 и текущие изменения TASK-003/004/014. Перед следующими изменениями проверить точный HEAD и SHA файлов. Не создавать PR и не выполнять merge: владелец делает это самостоятельно.

## Состояние этапов и версия

- TASK-002 / этап 0 — `done`: scopes, SSE hooks, Production Headless lifecycle + watchdog и Relay limits/usage проверены.
- TASK-003 / этап 1 — `in_progress`: Production v0.2.1 API/Bot/PostgreSQL работают; остаются полный RBAC/audit route matrix, Production backup/restore drill, host monitoring и feedback.
- TASK-004 / этап 2 — `in_progress`: read-only sync (18 Actors / 5 min), Actor/Item snapshots и explicit linking реализованы. В ветке `feat/v0.3` добавлен GM approve/reject flow с migration 0006; остаются dev/CI verification и полная durable sync retry/recovery matrix; NPC lifecycle реализован в коде.
- Production version — v0.2.1 (`sha-e5c3747`); после проверки приключений запланирован релиз v0.2.2. Полные требования v0.3: [v0.3](../../docs/development/v0.3-requirements.md). Следующий продуктовый scope — TASK-005 (приключения) и TASK-006 (награды/экономика).

## Подтверждённая конфигурация Relay

- Production API key scopes: `entity:read`, `roll:read`, `chat:read`, `user:read`, `file:read`, `sheet:read`, `clients:read`; write scopes отсутствуют. For TASK-021, Relay branch `feat/chat-send-scope` adds non-destructive `chat:send`, chat-only `chat:subscribe`, and scoped SSE privacy enforcement; it is not merged/deployed.
- SSE end-to-end работает через hooks; прикладная обработка каждого hook type должна быть раздельной.
- Headless session полноценно работает в Production и поддерживается watchdog.
- Per-key request count не ограничен; environment-configured rate limit — 300 requests/min; global limits отсутствуют. Конфигурация/usage counters записаны в Relay repository branch `fix/foundry-v14-headless-auth`.

## Действующее решение по Foundry

[ADR-0003](../decisions/ADR-0003-foundry-authority-and-read-only-relay.md) принято владельцем 2026-11-25.

- Foundry — единственный источник истины для Actor sheet data и PF2e mechanics.
- Relay integration read-only.
- Приложение не пишет XP, level, coins/currency, attributes, abilities, HP, AC, skills, class, ancestry, background, ownership/permissions, Actor flags или любые произвольные Actor fields.
- Единственное исключение — GM-authorized add/remove Item на существующем Actor (equipment, abilities и другие Items). Это отдельная узкая задача TASK-019.
- Item mutation требует server-side GM authorization, stable Item identifiers, dedicated least-privilege credential, operation ID/idempotency, audit, read-after-write verification и безопасного поведения при timeout/outage.
- Generic Relay write proxy запрещён. Read credentials остаются read-only; не выдавать write scope до завершения TASK-019 security review и owner approval.
- Ручные изменения в Foundry поступают в приложение через sync; приложение не перезаписывает их.
- App-owned campaign state хранится в PostgreSQL и не даёт приложению права записи в Foundry.

## Подтверждённый Production

- Production развёрнут в `/opt/foundry-marches/`, Compose project `foundry-marches-prod`.
- Отдельные API, Discord bot и PostgreSQL 18 Alpine; новая независимая Production БД, без переноса Dev данных.
- API доступен на loopback `127.0.0.1:8081`; PostgreSQL не опубликован на host port.
- Отдельные network и volume; API/Bot/PostgreSQL имеют memory limits и container hardening.
- Образы опубликованы в GHCR с immutable tag `sha-8a69f78`.
- Discord bot подключён к production guild.
- `/integration-status`: PostgreSQL, Foundry Relay и Foundry доступны; Foundry обнаруживает 18 Actor.
- Фоновая Foundry sync включена с интервалом 5 минут.
- `GET /livez` и `GET /readyz` вернули HTTP 200 `ok`.
- Владелец подтвердил работоспособность бота; пользовательская обратная связь ещё ожидается.
- Backup script, isolated restore rehearsal, host health report and systemd timer templates added to deployment bundle. CI restore rehearsal passed on 2026-11-29; no Production schedule enabled and no restore from a Production backup claimed yet.

### Изоляция и безопасность

Не трогать существующий Compose project `jienexyz`, его PostgreSQL volume/данные, Caddy, Redis, `catalog-container` и `rosochkinsad.ru`. Не удалять volumes и не выполнять destructive DB operations. Не просить/не публиковать значения `.env.prod`, токенов и ключей. Не менять firewall или Caddy без отдельного запроса.

Сервер Ubuntu 24.04, 1 vCPU, около 1.9 GiB RAM и 19 GiB root disk; свободное место после установки образов было около 4.7 GB. Наблюдать RAM/OOM и диск.

## Актуальные задачи

**Совместный активный фокус: TASK-003 + TASK-014.** Они выполняются как единый operational hardening workstream, сохраняя раздельные acceptance criteria.

Индекс: [tasks](../tasks/README.md); дорожная карта: [roadmap](../../docs/development/roadmap.md).

1. **TASK-003 + TASK-014 — foundation and Production operations:** review CI result; deploy migration 0005 only after backup; verify current backup schedule; copy backup off-host; run isolated restore rehearsal if disk allows; execute health report; complete RBAC/audit route matrix.
2. **TASK-005 — Adventures / stage 3:** full adventure lifecycle, applications, capacity and waitlist.
3. **TASK-006 — Rewards & economy / stage 4:** app-owned ledger, rewards, shops, treasure budgets and safe fulfillment.
4. **TASK-015 — Foundry Item search:** read-only Actor/Compendium search.
5. **TASK-016 — NPC Discord webhooks:** GM-only, dynamic NPC name/avatar, channel allow-list, secure credentials and audit.
6. **TASK-017 — Release automation:** GitHub Actions Release, SemVer validation and Conventional Commit release notes.
7. **TASK-020 — Idle HTTP connections:** preventive Bot → API keep-alive lifecycle improvement; low priority, not a production incident.
8. **TASK-021 — Foundry Chat ↔ Discord:** automatic one-channel text bridge; Discord → Foundry implemented first without slash command; Foundry → Discord awaits verified public/private visibility payloads. Dice and Item cards remain deferred.
9. **TASK-004 — Characters/Foundry:** finish approval/rejection, ownership confirmation, slots, NPC lifecycle and sync retry/recovery.
10. **TASK-018 — Deployment gate:** immutable image update, health checks and rollback. Automatic CD stays disabled until gates pass and owner explicitly approves.
11. **TASK-019 — GM Item add/remove:** sole Foundry write exception, only after security review and narrow adapter design.

Continue full product stages 3–11; vertical tasks do not replace stage acceptance.

## Engineering process

- Conventional Commits 1.0.0 is mandatory; see `.agent/context/COMMIT_CONVENTIONS.md`. Commit descriptions/bodies and release notes are Russian; type/scope syntax remains standard English.
- No PR/merge unless explicitly requested.
- Do not claim tests/build/CI passed without actual output or confirmed CI.
- Work only in `src/` for application code; docs and PAD remain outside `src/`.
- Before GitHub edits, verify branch HEAD and fetch current file SHA. Use separate Conventional Commit per file update per current project workflow.

## Known implementation constraints

- Preserve raw Actor snapshots, unknown fields, nulls and empty objects.
- Distinguish real `Actor.items[]` from Compendium references in `system.items`.
- Never use localized Item names as identifiers; use IDs, slugs, UUID and compendiumSource.
- Do not execute arbitrary PF2e Rule Elements.
- Do not create Actors automatically or infer ownership.
- Do not use Foundry sync token as user authentication.
- Never enable generic Relay write scopes or expose write credential to players.
- Never disturb unrelated host services or Production volumes.


## EOF observation — 2026-11-29

Bot → API integration-status вернул EOF один раз около 14:00 local time; за следующие 25 минут ошибка не повторилась и приложение продолжало работать. Не считать блокирующим production bug и не выполнять hotfix/restart. Возможное совпадение Bot health interval 60s и API IdleTimeout 60s остаётся гипотезой. Профилактика вынесена в TASK-020 для v0.3.

## TASK-003 + TASK-014 implementation — 2026-11-29

Repository-only changes in feat/conventional-commits:
- Added audited /role-revoke and /role-unmap Discord commands; server-side settings.manage check and role allow-list permit only player/gm.
- Added migration 0005_runtime_privilege_hardening.sql to remove legacy broad DML grants from foundry_api while retaining narrow column-level Foundry snapshot/inventory sync and Actor-link writes plus append-only audit access. Fresh Compose bootstrap also no longer grants broad DML.
- Added SQL privilege-boundary assertions and CI migration/re-run checks.
- Hardened backup artifact permissions/checksum; added isolated disposable PostgreSQL restore rehearsal, disk-space guard, host resource/container/API/OOM report and systemd backup service/timer templates.
- Deployment bundle now includes the new migration, scripts and unit files; production runbook documents installation and verification.

Pending human/host verification:
- GitHub Actions CI passed on commit 7045e57f: docs integrity, Go formatting/tests/vet, Compose validation, PostgreSQL 15/16/18 migrations/privileges, ShellCheck and isolated PostgreSQL 18 restore rehearsal.
- Apply migration 0005 to existing Production DB only after a fresh verified backup and approved deployment.
- Confirm whether cron/systemd backup schedule already exists before enabling the supplied timer; configure off-host copy.
- Verify Production backup/restore from a real Production archive and run the health report on server after checking available disk space.
- Complete full authorization and audit test matrix; TASK-003 and TASK-014 remain in_progress.

## Актуализация feat/v0.3 — 2026-11-29

- Добавлены `docs/release/v0.2.1.md` и `docs/development/v0.3-implementation-plan.md`.
- Обновлены `pad.yaml`, `AGENTS.md` и правила коммитов: русский — основной язык проекта; описания/тела коммитов и заметки релизов должны быть русскими.
- Добавлены `scripts/generate-release-notes.py`, тесты и CI checks; release workflow формирует русскоязычный draft release и отклоняет англоязычные пользовательские feat/fix/perf/revert descriptions.
- Исправлен backup script: по умолчанию явно использует Compose project `foundry-marches-prod`.
- Добавлен self-connect GM review flow: pending approval, approve/reject buttons, permission `characters.approve`, transaction locks, status history, append-only audit и сохранённое идемпотентное решение.
- Добавлен NPC lifecycle: `/character-npc` и `/character-restore`, optional Wiki page association, GM permission `characters.retire`, ownership transfer history, slot limit and expedition/signup guards; Foundry Actor не изменяется.
- Добавлена migration `0006_character_review.sql`; UPDATE права `foundry_api` на `character_link_actions` ограничены lifecycle/review колонками. Compose init и CI sequence обновлены.
- Документация Discord/operations и task records обновлены. Последние изменения ветки ещё не подтверждены CI или локальным Go/PostgreSQL/Discord dev run. Не развёртывать в Production.
- Production TASK-014 ещё требует проверки расписания, включения timer только при необходимости, off-host copy, restore из реального Production backup и health report.


## GM character-connect undo и конкурентность — 2026-11-30

Ветка `feat/v0.3`, проверенный кодовый commit `dfb8bf1e706aa15cbf52821ef73402d1d0610d74` (CI run [46317521025](https://github.com/alex-jienexa/foundry-marches/actions/runs/46317521025), success).

- Migration `0009_character_connect_undo_transition.sql` разрешает `character: active → draft` только если транзакция установила `app.character_link_undo=on` и точный audit reason GM undo. Общий `state_transitions` baseline не расширялся и остаётся неизменным.
- `undoCharacterConnect` устанавливает transaction-local undo context. PostgreSQL ошибки open signups и active expedition возвращают отдельные HTTP 409; прочие ошибки логируются с SQLSTATE и возвращают HTTP 500 вместо ложного сообщения об активной заявке/экспедиции.
- `UnlinkActor` теперь блокирует Character, затем Foundry Actor и перепроверяет связь после получения второй блокировки.
- Старые Discord-карточки с undo после rejection получают `already_rejected`; бот удаляет устаревшие компоненты. Кнопки также удаляются для `already_undone`. Добавлены unit tests.
- `tests/database/character_connect_race_tests.sh` выполняет реальные параллельные psql-сессии после миграций 0002–0009: проверяет ограниченный переход, конкуренцию reconnect с idempotent GM review, повторное подключение и отсутствие повторной активной заявки/связи/deadlock. CI прогоняет это на PostgreSQL 15, 16 и 18.
- CI success: backend gofmt/go test/go vet, docs integrity/generated projections, Compose, SQL baseline checks, migrations/re-run, database race tests, persistence/sync integration tests; backup restore rehearsal на PG18 также прошёл.
- Ручная DEV guild / Foundry приёмка ещё не выполнена. Не развёртывать в Production до ручной DEV проверки и отдельного решения владельца. Порядок ручной приёмки описан в `docs/verification.md`.



## Ручная приёмка character-connect и Foundry Chat bridge — 2026-11-30

- Владелец выполнил ручную DEV guild / Foundry приёмку полного сценария character-connect: первая заявка → reject → повторное подключение того же Actor без дубликата → approve → GM undo. После каждого шага сверялись Discord audit card и /characters. Результат PASS; см. docs/verification.md.
- После approve/reject заголовок Discord audit card теперь меняется с «Новая заявка на персонажа» на «Заявка одобрена» или «Заявка отклонена». Это косметическое изменение; отдельная ручная проверка не запрашивалась и не заявляется.
- В TASK-021 уточнён scope: только обычный публичный текст в первом релизе, двусторонняя связь через выделенный DISCORD_CHAT_CHANNEL_ID, /chat только в этом канале, сообщения в Foundry создаются от Headless Puffy с явной подписью Discord-автора.
- Для Foundry → Discord обязательна fail-closed проверка публичности по реальному ChatMessage payload. Headless visibility не является разрешением на публикацию; whisper, blind, GM-only и неизвестные типы блокируются.
- Dice roll forwarding, dice execution из Discord и Foundry Item/spell/action cards отложены до отдельных payload/privacy/security checks.
- Добавлен proposed ADR-0004. Важный блокер outbound: подтвердить конкретный Relay ChatMessage create endpoint/payload/scope и возможность фиксированного автора Puffy. chat:read не означает chat:write. Общий Relay read credential остаётся read-only; отдельная write capability не разрешена до согласования ADR и security review.
- Никакая Foundry Chat write operation, production configuration или deployment этими документационными фиксациями не выполнялись.



## TASK-021 — automatic Discord channel → Foundry chat bridge — 2026-11-30

- Owner clarified there is no /chat command. A single DISCORD_CHAT_CHANNEL_ID is the allow-list; every ordinary human-authored text message in that channel is forwarded automatically.
- feat/v0.3 now contains Discord Gateway MessageCreate handling (only configured guild/channel, ignore bots/webhooks/system/attachment-only), HTML-safe formatting, backend channel/guild validation, and Relay POST /chat integration. The bot requests Guild Messages + Message Content intents only when the channel is configured; Discord Developer Portal Message Content Intent must also be enabled.
- API uses a separate FOUNDRY_RELAY_CHAT_API_KEY, never the existing read-only FOUNDRY_RELAY_API_KEY. The request creates only public OOC text (chatType=0, whisper=[]); userId/speaker/alias/other client-controlled fields are omitted. Foundry author is expected to be the active Headless session user Puffy; this still requires DEV acceptance.
- Added migration 0010_discord_chat_bridge.sql with a message-ID reservation ledger. Bodies are not stored. POST /chat is not retried automatically because a timeout may occur after Foundry accepted the message; pending/unknown outcomes block duplicate sends and require reconciliation.
- Important least-privilege finding: Relay chat:write also grants DELETE /chat/:messageId and DELETE /chat (flush). Do not use chat:write for this bridge. A separate chat:send scope is implemented in the Relay repository branch feat/chat-send-scope (not merged/deployed). It grants POST /chat only; delete/flush remain chat:write. The branch has a scope unit test, but no CI result yet.
- Compose/.env.example and Discord integration docs updated. Compose init mounts 0009 and 0010 for fresh volumes; existing DEV DB must receive migration 0010 manually. Do not enable the bridge until Relay chat:send is merged/deployed and a client-bound chat:send key is created.
- Foundry → Discord SSE consumer is now implemented in the bot. It uses a separate Relay key with only chat:subscribe, scoped to a regular non-GM Foundry user/client via scopedUserId and explicitly passes the same userId; it then fails closed on unknown type, missing isRoll/whisper fields, rolls, non-empty whisper arrays, blind=true, Puffy author and Item links/cards. Manual DEV acceptance must confirm Relay user-scoped filtering for whispers/blind/GM-only. Dice rolls and Item cards remain out of scope.
- No manual DEV test, Go test run, CI success, Relay deployment, or Production change is claimed. Next: review code, get CI, merge/deploy Relay chat:send, apply migration 0010 in DEV, configure DEV channel, chat:send key, and chat:subscribe key (scoped to the same non-GM user/client); set read user ID and Puffy ID; enable Message Content Intent; manually verify Puffy author + public-only OOC behavior and privacy filtering.
