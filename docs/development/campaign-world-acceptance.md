# Ручная приёмка кампании, мира и календаря (TASK-024)

Проверка выполняется только на существующем мире «Северное Королевство». Не создавайте дополнительные игровые миры, кампании, календари или Foundry worlds. Многомировая модель и запрет смешивания контекста проверяются автоматическими PostgreSQL fixtures в CI.

## Перед началом

1. Убедитесь, что владелец отдельно разрешил обновление DEV. Миграция 0013 и код из `feat/v0.3` автоматически не развёртываются.
2. Перед применением миграций сделайте и проверьте резервную копию DEV PostgreSQL.
3. Из корня актуального репозитория примените миграцию к DEV (для Compose-проекта, использующего `compose.yaml`):

   ```bash
   docker compose --env-file .env -f compose.yaml exec -T postgres \
     psql -U foundry_admin -d foundry_marches -v ON_ERROR_STOP=1 \
     < docs/database/migrations/0013_campaign_world_time_scope.sql
   ```

   Если DEV использует другой Compose project/file, укажите его штатные параметры подключения. Убедитесь, что команда завершилась с кодом 0. Повторный запуск миграции допустим.
4. Обновите DEV из `feat/v0.3` штатным способом, не затрагивая Production.
5. Убедитесь, что API и Discord-бот здоровы, а бот зарегистрировал актуальные slash-команды.

## Проверка Discord

1. Выполните `/campaign`. Ожидается активная кампания «Северное Королевство», в списке её миров присутствует Северный мир, он отмечен как мир по умолчанию.
2. Выполните `/calendar`.
3. Выполните `/calendar world_slug:north`. Дата должна совпасть с предыдущей командой: явный выбор единственного мира не меняет календарь.
4. Сохраните возвращённый абсолютный игровой день как D.
5. Выполните `/calendar-set absolute_day:<D+1> reason:"Приёмка TASK-024" world_slug:north`, подставив число на единицу больше D. Ожидается успешное изменение на один день.
6. Повторите `/calendar`. Абсолютный день должен увеличиться ровно на один.
7. Выполните `/calendar-set absolute_day:<D> reason:"Восстановление даты после приёмки" world_slug:north`. Повторный `/calendar` должен показать исходную дату и абсолютный день D.

Не используйте `/campaign-set`: в пользовательской DEV-приёмке не требуется вторая кампания. Конкурирующие переключения не проверяйте вручную — они покрываются транзакционными и PostgreSQL тестами.

## Проверка сохранности данных в PostgreSQL

Запросы ниже только читают данные. Подключитесь к DEV PostgreSQL учётной записью с правом SELECT:

```sql
SELECT c.slug AS campaign, gw.slug AS world, cw.is_default,
       gc.current_day, cal.name AS calendar
FROM application_state app
JOIN campaigns c ON c.id = app.active_campaign_id
JOIN campaign_worlds cw ON cw.campaign_id = c.id AND cw.is_default
JOIN game_worlds gw ON gw.id = cw.world_id
JOIN game_clock gc ON gc.world_id = gw.id
JOIN calendars cal ON cal.id = gc.calendar_id
WHERE app.singleton_id = 1;

SELECT 'adventures' AS table_name, count(*) AS rows,
       min(start_game_day) AS min_day, max(end_game_day) AS max_day
FROM adventures
UNION ALL
SELECT 'expeditions', count(*), min(start_game_day), max(end_game_day) FROM expeditions
UNION ALL
SELECT 'chronicle_entries', count(*), min(game_day), max(game_day) FROM chronicle_entries;

SELECT count(*) AS invalid_campaign_world_rows
FROM (
  SELECT campaign_id, world_id FROM adventures
  UNION ALL SELECT campaign_id, world_id FROM expeditions
  UNION ALL SELECT campaign_id, world_id FROM chronicle_entries
) scoped
LEFT JOIN campaign_worlds cw USING (campaign_id, world_id)
WHERE cw.campaign_id IS NULL;
```

Ожидается: активная кампания — `north`, default world — `north`, календарь принадлежит тому же миру, абсолютный день совпадает с Discord, `invalid_campaign_world_rows = 0`. Количества записей и их абсолютные игровые дни должны быть такими же, как до миграции: миграция добавляет контекст и ограничения, но не пересчитывает даты.

## Критерии приёмки TASK-024

- [ ] `/campaign` показывает «Северное Королевство» и default world.
- [ ] `/calendar` и `/calendar world_slug:north` возвращают одинаковое состояние.
- [ ] GM меняет дату на один день вперёд и восстанавливает исходное значение.
- [ ] SQL read-only проверка подтверждает campaign/world membership и сохранность абсолютных дней.
- [ ] Все Project checks проходят на PostgreSQL 15, 16 и 18; миграция 0013 повторно применяется без ошибок.
- [ ] DEV acceptance подтверждена владельцем.

После выполнения ручных пунктов отметьте их в TASK-024. Закрывать задачу можно только после зелёного CI и подтверждённой DEV-приёмки. Production не является частью этой проверки.
