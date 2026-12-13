# API: статус контракта

**Полного согласованного OpenAPI в приложенных материалах нет.** `openapi.yaml` намеренно не создан: пустой/выдуманный контракт вводил бы агентов в заблуждение.

В полных документах сохранены все примеры curl:

- [Foundry spike](../architecture/foundry.md) — примеры **внешнего relay**, не эндпоинты приложения;
- [WebDAV и Wiki](../architecture/obsidian.md) — предлагаемые операции синхронизации;
- [экспедиции](../architecture/expeditions.md) — предложенные маршруты, окончательные имена фиксируются на этапе 8;
- [фракции](../architecture/factions.md) — предлагаемые операции;
- [дорожная карта](../development/roadmap.md) — `/readyz`, RBAC, привязка персонажа и сценарии проверки этапов.

`FoundryGateway` в плане — эскиз интерфейса, не компилируемый Go-код. В §2.9 требуется `ApplyLevel`, которого ещё нет в эскизе §2.4; не игнорировать его при реализации.

Принцип исходного плана: OpenAPI генерируется из кода. На этапе 1 определить инструмент, правила совместимости и проверки; на каждом следующем этапе документировать фактические модели, права, статусы ошибок, идемпотентность, пагинацию и SSE/reconnect. Имена из curl не объявлять действующим API до реализации и согласования. Задача TASK-003 содержит этот пункт.


## Реализованный внутренний Discord Item API (v0.2.6 DEV)

Это фактические внутренние POST-маршруты Backend, а не внешний Relay API и не полный OpenAPI:

| Path | Назначение | Доступ |
|---|---|---|
| `/api/internal/discord/items/search` | Read-only поиск с type/source/sort/page | Registered user; не-GM получает только Compendium |
| `/api/internal/discord/items/detail` | Карточка по стабильному Item UUID | Compendium — registered user; World/Actor Item — `foundry.manage` |
| `/api/internal/discord/items/targets` | Список связанных Actor для dropdown | `foundry.manage` |
| `/api/internal/discord/items/inventory` | Текущий embedded Item snapshot Actor | `foundry.manage` |
| `/api/internal/discord/items/give` | GM reward operation по Compendium/World UUID или Actor source | `foundry.manage` и GM конкретного приключения |
| `/api/internal/discord/adventure/rewards` | История reward operations приключения | `foundry.manage` и GM конкретного приключения |

Write request принимает `operation_id`, adventure/target identity, Item UUID и quantity; для Actor-to-Actor transfer дополнительно `source_character_id`. Backend разрешает Actor UUID из БД, не доверяя UUID Actor от клиента. Relay write ограничен фиксированным методом `GiveItem` → `POST /give`; повторные operation IDs не выполняют новую мутацию. Успех требует target read-back, а для Actor transfer — source decrement read-back. Неопределённый результат хранится как `needs_review`.

Для DEV используется owner-approved существующий `FOUNDRY_RELAY_API_KEY` со scope `search` + `entity:write`: `search` нужен для read-only поиска, `entity:write` — широкий Relay scope. Production write scope/deployment не одобрены.
