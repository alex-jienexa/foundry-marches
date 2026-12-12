# Ручная приёмка кампаний и календаря (TASK-024)

Проверка выполняется на DEV и только на уже существующем игровом мире Северного Королевства (world_slug:north). Для проверки создания кампании можно создать ещё одну запись кампании, использующую тот же Северный мир; дополнительные игровые миры, календари и Foundry worlds не нужны.

## Перед началом

1. Убедитесь, что есть актуальная резервная копия DEV PostgreSQL.
2. Обновите рабочую копию до актуального HEAD ветки feat/v0.3.
3. Примените новую миграцию 0015 после уже применённых 0012–0014:

        docker compose --env-file .env -f compose.yaml exec -T postgres \
          psql -U foundry_admin -d foundry_marches -v ON_ERROR_STOP=1 \
          < docs/database/migrations/0015_campaign_creation_world_lookup.sql

   При другом Compose project/file используйте штатные параметры DEV подключения. Команда должна завершиться с кодом 0.
4. Пересоберите и обновите DEV API и Discord-бот штатным способом.
5. Убедитесь, что API и Discord-бот здоровы и slash-команды обновились.

Production не затрагивать.

## 1. Просмотр кампании и календаря

1. Выполните /campaign. Ожидается активная кампания «Северное Королевство», код north, Северный мир в списке миров.
2. Выполните /calendar. Проверьте дату, календарь, обозначение года, эпоху и абсолютный день.
3. Выполните /calendar world_slug:north. Состояние должно совпасть с предыдущей командой.

## 2. Создание и редактирование кампании из Discord

Создание кампании требует settings.manage (владелец/администратор). Кампания создаётся доступной для выбора, но не переключает application_state и не меняет игровые часы.

1. Выполните, используя свободный уникальный slug:

        /campaign-create slug:task024-check name:"Проверка управления кампаниями" world_slug:north description:"Создано из Discord"

2. Ожидается подтверждение создания и default world north.
3. Выполните /campaign. Новая кампания должна присутствовать в списке доступных, а активной по-прежнему должна оставаться north.
4. Измените название и описание:

        /campaign-edit slug:task024-check name:"Проверка кампаний завершена" description:"Изменено из Discord"

5. Переключитесь на созданную кампанию и проверьте обновлённые поля:

        /campaign-set campaign_slug:task024-check
        /campaign

6. Верните исходную активную кампанию:

        /campaign-set campaign_slug:north

   Повторный /campaign должен показать активной north.

Если slug task024-check уже существует, используйте другой свободный код. Созданная кампания останется в DEV как неактивная относительно application state запись; это ожидаемо, команда создания не выполняет удаление. Для её создания используется только уже существующий Северный мир.

## 3. Редактирование метаданных календаря

Команда требует calendar.manage (GM/admin/owner). Она редактирует только отображаемые метаданные активного календаря выбранного мира. Календарь принадлежит миру, поэтому изменение видно всем кампаниям, которые используют этот мир.

Пример:

        /calendar-edit name:"Северный календарь" year_name:"год" epoch_name:"Рассвет" description:"Календарь Северного Королевства" world_slug:north

Поля можно передавать частично. Пустое значение year_name или epoch_name очищает соответствующую подпись; пустое описание очищает описание.

1. Выполните команду с нужными метаданными.
2. Повторите /calendar world_slug:north.
3. Убедитесь, что название, описание, обозначение года и эпоха отображаются с новыми значениями.
4. Абсолютный игровой день и форматированная игровая дата должны остаться прежними.

Редактирование метаданных не изменяет calendar_versions, месяцы, дни недели, особые дни, правила високосности, sealed status, game_clock или исторические даты. Изменение правил календаря — отдельная операция создания новой версии и не входит в эту команду.

## 4. Проверка сохранности данных в PostgreSQL

Запросы ниже только читают данные. Подключитесь к DEV PostgreSQL учётной записью с правом SELECT:

    SELECT c.slug AS campaign, c.name, c.description, gw.slug AS world, cw.is_default
    FROM application_state app
    JOIN campaigns c ON c.id = app.active_campaign_id
    JOIN campaign_worlds cw ON cw.campaign_id = c.id AND cw.is_default
    JOIN game_worlds gw ON gw.id = cw.world_id
    WHERE app.singleton_id = 1;

    SELECT cal.name, cal.year_name, cal.epoch_name, cal.description,
           gc.current_day, cv.version, cv.sealed_at
    FROM application_state app
    JOIN campaign_worlds cw ON cw.campaign_id = app.active_campaign_id AND cw.is_default
    JOIN calendars cal ON cal.world_id = cw.world_id AND cal.is_active
    JOIN game_clock gc ON gc.world_id = cw.world_id AND gc.calendar_id = cal.id
    JOIN calendar_versions cv ON cv.calendar_id = cal.id
     AND cv.effective_from_day = (
       SELECT max(v2.effective_from_day) FROM calendar_versions v2
       WHERE v2.calendar_id = cal.id AND v2.effective_from_day <= gc.current_day
     )
    WHERE app.singleton_id = 1;

    SELECT count(*) AS campaign_create_audit
    FROM audit_log WHERE action='campaign.created' AND entity_type='campaign';

    SELECT count(*) AS campaign_edit_audit
    FROM audit_log WHERE action='campaign.updated' AND entity_type='campaign';

    SELECT count(*) AS calendar_metadata_audit
    FROM audit_log WHERE action='calendar.metadata.updated' AND entity_type='calendar';

Ожидается: активная кампания north, default world north, текущий абсолютный день не изменился, версия календаря и её sealed status не изменились; после соответствующих команд увеличились счётчики аудита.

## Статус автоматической проверки

Project checks runs 46851271512 (push) и 46851287260 (PR) прошли на commit aa14116: PostgreSQL 15/16/18, migration 0014 и её повторное применение, runtime grants, Go format/tests/vet, Compose, docs и operations.

## Критерии закрытия TASK-024

- [x] /campaign, /calendar, /calendar-set — предыдущая ручная приёмка Северного мира подтверждена владельцем.
- [ ] /campaign-create создаёт кампанию на существующем мире, не переключая активную кампанию и не меняя часы.
- [ ] /campaign-edit меняет название и описание; изменения видны в /campaign.
- [ ] /calendar-edit меняет только метаданные; абсолютная дата и версия правил сохраняются.
- [ ] Недостаточные права дают отказ; операции доступны только с settings.manage / calendar.manage.
- [ ] PostgreSQL 15/16/18, migration 0014 и её повторное применение проходят CI.
- [ ] DEV acceptance новых команд подтверждена владельцем.
- [x] Production не затрагивается.

Закрывать задачу можно после зелёного CI и подтверждения новых ручных проверок владельцем.
