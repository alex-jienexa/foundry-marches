# Discord bot: setup, launch and verification

## Architecture

Discord is the primary user interface for the first release. The bot connects to Discord Gateway and registers guild-scoped slash commands. It communicates with the backend over the private Docker Compose network.

The backend accepts bot requests only with `DISCORD_BOT_API_TOKEN`. This credential is separate from `FOUNDRY_SYNC_API_TOKEN`; never reuse either token. Discord user ID, guild ID and member role IDs are read by the bot from the authenticated Gateway interaction. The backend independently checks the configured guild, registered account and application permission.

For the current production deployment, use [the operations runbook](../operations/production.md). It defines isolated dev/prod Compose projects, environment files, migrations, backups, health checks and deployment steps. Use separate Discord applications and guilds for development and production. The API—not the Discord bot—owns the initial and periodic Foundry sync; PostgreSQL advisory locking coordinates scheduled and manual syncs across API instances.

New members can register themselves with `/register` and receive the `player` role. A configured trusted Discord user ID receives the `owner` role on registration. Application roles live in PostgreSQL. Discord role mappings are evaluated on every request, so a mapped role can grant permissions without making Discord the application's only authorization source.

## 1. Create the Discord application and bot

1. Open [Discord Developer Portal](https://discord.com/developers/applications) and create an application, for example `FoundryMarches`.
2. On **General Information**, copy **Application ID**. This is `DISCORD_APPLICATION_ID`.
3. Open **Bot** and add a bot if Discord has not created one automatically.
4. Reset/copy the bot token. This is `DISCORD_BOT_TOKEN`. Store it only in the server's local `.env`; never commit it or send it in chat.
5. Privileged Gateway intents (Presence, Server Members, Message Content) are not required for the current commands. The bot uses the Guilds intent and interaction payloads.
6. Under **OAuth2 → URL Generator**, select scopes `bot` and `applications.commands`. Grant the bot **View Channels**, **Send Messages** and **Manage Roles**. The campaign access role must be below the bot's highest role in the server role hierarchy. Open the generated URL and add the bot to the campaign server.

## 2. Obtain the server ID and trusted admin ID

1. In the Discord client, open **User Settings → Advanced** and enable **Developer Mode**.
2. Right-click the one server where the bot will operate and choose **Copy Server ID**. This is `DISCORD_GUILD_ID`.
3. Right-click your own Discord profile and choose **Copy User ID**. Put this ID into `DISCORD_ADMIN_USER_IDS`. Multiple trusted IDs may be comma-separated.
4. The bot registers commands only for the configured guild. The backend rejects requests for any other guild.

## 3. Configure the application

On the server, edit the existing `.env` (do not replace it with `.env.example`). Add:

```dotenv
DISCORD_BOT_TOKEN=the-token-from-the-Developer-Portal
DISCORD_APPLICATION_ID=the-application-id
DISCORD_GUILD_ID=the-server-id
DISCORD_ADMIN_USER_IDS=your-discord-user-id
DISCORD_BOT_API_TOKEN=generated-random-secret
# Private master audit channel; required for self-connect undo notifications
DISCORD_ADMIN_CHANNEL_ID=discord-master-chat-channel-id
# Discord role that grants access to campaign channels
DISCORD_CAMPAIGN_ROLE_ID=1574386309584388106
# Optional; default 60 seconds, allowed range 15..3600
DISCORD_HEALTH_INTERVAL_SECONDS=60
# Public Foundry URL used to resolve relative Actor portrait paths in Discord embeds
FOUNDRY_PUBLIC_BASE_URL=https://foundry.example.com
# Automatic Foundry world snapshot refresh interval (30..86400 seconds; default 300)
FOUNDRY_SYNC_INTERVAL_SECONDS=300
```

Generate the service-to-service token independently:

```sh
openssl rand -hex 32
```

Copy its output into `DISCORD_BOT_API_TOKEN`. Do not use the Discord bot token or Foundry sync token for this value.

## 4. Apply the database migrations

These are incremental migrations for the existing database, not a fresh-volume bootstrap. Apply them in order:

```sh
for migration in docs/database/migrations/0002_discord_bot_auth.sql docs/database/migrations/0003_discord_character_self_connect.sql; do
  docker compose exec -T postgres psql -X -v ON_ERROR_STOP=1 \
    -U foundry_admin -d foundry_marches < "$migration"
done
```

Both migrations are safe to re-run. Migration 0002 seeds Discord permissions and grants the API database role the access needed for the bot. Migration 0003 adds persistent reversible self-connect actions, sets the campaign-wide active character limit to two, and grants the API the required action/slot access. Neither migration deletes campaign data or touches the PostgreSQL volume.

## 5. Build and start

From the repository root:

```sh
docker compose config --quiet
docker compose up -d --build api discord-bot
docker compose ps
```

Inspect startup logs:

```sh
docker compose logs --tail=100 api
docker compose logs --tail=100 discord-bot
```

The API must be healthy. The bot log should report that it connected and registered commands for the configured guild. If the bot token, application ID or guild ID is wrong, the bot container will exit and report the Discord API error.

## 6. First registration and permissions

1. In the configured Discord server, run `/register` as the trusted admin account.
2. The backend creates/updates the Discord account, grants `player`, and grants `owner` because the Discord ID is in `DISCORD_ADMIN_USER_IDS`.
3. After the database registration succeeds, the bot grants the Discord role configured by `DISCORD_CAMPAIGN_ROLE_ID` (default `1574386309584388106`). This role is for access to campaign channels; it is separate from application RBAC roles. If Discord role assignment fails, the account remains registered; fix the bot permission/role hierarchy and run `/register` again to retry the idempotent role grant.
4. Run `/foundry-actors` and `/characters`. The trusted owner should be able to use both because the owner role has `foundry.manage`.
5. Have another server member run `/register`. They receive the application `player` role and the Discord campaign-access role; they cannot use the GM-only `/foundry-actors` directory or manual `/character-link`, but they can claim an unlinked Actor through `/character-connect`.
5. As owner, run `/role-grant discord_user_id:<ID> role_key:gm` to grant the application GM role to a registered member. Alternatively, use `/role-map discord_role_id:<ID> role_key:gm` to map a Discord role to the application GM role. The mapping is evaluated using the member roles included in each Gateway interaction.
6. Only `player` and `gm` may be granted/mapped with these commands. The privileged `owner` role is only bootstrapped from `DISCORD_ADMIN_USER_IDS`.

## Player character connection and roster

- A registered player uses `/character-connect` and selects an unlinked character Actor from the latest Foundry sync. The application creates and links a `pending_approval` character owned by that player; the character becomes active only after a GM approves it in the master audit channel.
- Each active, pending-approval or unavailable character consumes one of the two active-character slots. PostgreSQL enforces the limit transactionally; simultaneous requests cannot claim a third slot.
- The configured `DISCORD_ADMIN_CHANNEL_ID` is also the master audit chat. Each self-connection posts the player, Actor and character with persistent **Одобрить**, **Отклонить** and **Отменить привязку** buttons. Approval/rejection requires the backend `characters.approve` permission; undo requires `foundry.manage`.
- Undo detaches the Actor, releases the owner and changes the application record to an unowned draft. It does not delete the character or audit history. If the character has an active signup/expedition or its ownership/link has since changed, the backend refuses an unsafe automatic undo.
- `/my-characters` shows the player's linked characters with name, level, XP, ancestry, class, status and occupied/free active slots. `/my-character` continues to open the selected character card.

This self-service flow intentionally does not verify the Foundry account identity. Selecting an unlinked Actor is an application ownership claim, not proof of Foundry login identity. The character remains `pending_approval` until a GM approves it. Rejection returns the character to an owned `draft`, clears `foundry_actors.character_id` and `owner_confirmed_at`, and releases the active slot. The unlinked Actor can then be claimed again; the latest rejected draft for the same player and Actor is reused and refreshed from the current Foundry snapshot. A rejected action is already detached and is not a second undo operation.

## Character card navigation

Use `/character name:<имя>` to open a character card. The card provides separate pages for abilities, skills, equipment, spells and campaign metrics. The active page button is highlighted and disabled; the other page buttons update the same message. The skills page includes trained skills and groups skill feats by the skill identified from their prerequisites. The abilities page also retains a flat list of skill feats.

Ability scores are read from Actor values when present. When Actor ability values are absent, the decoder reconstructs them only from complete ancestry/background/class selections and level-based boosts; the card labels the missing values as calculated rather than persisted Actor data. Prepared spellcasters show spells placed in `spellcastingEntry.system.slots.slot0..slot11.prepared` separately from spells that remain in their preparation list.


## 7. Проверка самостоятельной привязки и одобрения персонажа

1. Синхронизировать мир Foundry после обновления PF2e; команда использует снимки Actor из PostgreSQL.
2. Зарегистрированный игрок запускает `/character-connect` и выбирает несвязанного Actor.
3. Backend в одной транзакции создаёт персонажа со статусом `pending_approval`, назначает владельца, связывает Actor и резервирует слот.
4. Игрок получает сообщение об ожидании решения; мастер-чат получает карточку с кнопками **Одобрить**, **Отклонить** и **Отменить привязку**.
5. Мастер с `characters.approve` одобряет заявку. Статус становится `active`, слот остаётся занятым, история статусов и audit log содержат решение.
6. На отдельной тестовой заявке мастер отклоняет заявку. Персонаж возвращается в `draft`, остаётся у игрока как черновик, слот освобождается; `foundry_actors.character_id` и `owner_confirmed_at` очищаются, Actor снова доступен для подключения. После отклонения кнопка «Отменить привязку» убирается из карточки.
7. Повторное нажатие той же кнопки не создаёт повторных записей истории или аудита и возвращает `already_reviewed`.
8. Два занятых слота должны блокировать третью заявку без частичной записи персонажа или связи Actor.
9. Мастер с `foundry.manage` может отменить привязку; Actor снова становится доступен, персонаж сохраняется как черновик без владельца, слот освобождается.
10. Игрок без `characters.approve` не может одобрить/отклонить заявку; пользователь без `foundry.manage` не может отменить привязку.

The player self-claim intentionally does not verify Foundry login identity. It is a claim against an unlinked Actor, visible to the master in the audit channel and reversible there. Do not treat the claim as proof of Foundry-side ownership.

### Existing GM maintenance commands

The GM-only `/character-draft`, `/character-create`, `/character-link` and `/character-unlink` commands remain available for administrative maintenance and legacy application characters. The GM-only `/character-npc` and `/character-restore` commands manage the application-side NPC lifecycle without writing to Foundry. The regular player flow should use `/character-connect`; manual GM linking still requires explicit owner selection and never silently transfers an existing owner.

After a successful connection, Foundry sync refreshes the linked character and inventory projection. Sync does not create application characters on its own and does not write to Foundry.

## 8. Character lookup and integration monitoring

The /character name:<имя> command searches the latest Actor snapshots stored in PostgreSQL. It does not call Relay or Foundry for each lookup. If exactly one Actor matches, the bot opens its card immediately; if multiple Actors match, choose the correct one from the ephemeral select menu. The same single-result shortcut is used by /my-character and /character-unlink. Unlinking always requires an explicit confirmation button.

The main character card is intentionally compact and contains the portrait, class, ancestry, level, current/max HP, six ability scores/modifiers and XP. Buttons below the card open separate views for abilities and skills, equipment, spells and campaign metrics. These views replace the contents of the same Discord message rather than creating a message for each group. The campaign-metrics button currently reports that a campaign metrics data source is not yet connected.

If hp.max is absent, the decoder derives it from class HP per level, ancestry HP, character level and Constitution modifier. The Constitution modifier is read from prepared Actor abilities when available; otherwise it is reconstructed only when the required ancestry/background/class selections and level-based boosts are present. If the inputs are incomplete, maximum HP remains unknown rather than being guessed. The class key ability is taken from the class Item system.keyAbility, which takes precedence over the Actor-level details.keyability value.

The post-session regression fixture at src/backend/internal/foundrysync/testdata/actor-after-session.json is a complete Actor export with 46 Items, level 2 and 400 XP. It verifies the Investigator key ability is INT and derives maximum HP 24. Its system.abilities field is null, so the six ability scores remain unknown: saved build boosts and ancestry selections are not substituted for Actor-prepared ability values or passed to the derived-stat calculator. The fixture also has no system.attributes.dying; the decoder leaves that condition unknown when absent. When a dying value and maximum are present and the current dying value reaches that maximum, the Discord card is marked МЁРТВ.

Relative portrait paths are resolved against FOUNDRY_PUBLIC_BASE_URL, and the main card uses the resolved URL as its image. Set the variable to the externally reachable Foundry base URL, not the Relay URL. Discord must be able to fetch the resulting image URL without an interactive Foundry login. If an image still does not render, open the exact resolved URL in a private/incognito browser window; a login page, 403 or 404 means the image is not publicly fetchable by Discord. Absolute HTTP(S) image URLs work without this setting.

The abilities button separates PF2e documents by their source type/category:
- class abilities (feat with system.category=class);
- ancestry abilities (feat with system.category=ancestry);
- actions (type=action), with the action kind shown where available;
- class features from the class progression table, limited to the character's current level and deduplicated against matching Actor Items;
- other feats (for example, general and skill feats);
- trained skills with their proficiency ranks.

The equipment button displays all physical Actor Items grouped by type (weapons, armor, shields, equipment, consumables, containers and treasure). Item state is read from equipped.carryType, equipped.inSlot and equipped.invested: only an armor item actually in its armor slot is labeled as worn armor; invested items are marked invested; stowed items inside a backpack are marked as stored in the backpack. A generic carryType=worn value is not by itself rendered as “worn”.

The spells button groups spell Items inside one Discord message by tradition, rank and spellcasting entry/list. Each group is a field in the same embed. Very large collections are shortened only when Discord's message/embed limits require it.

Access is enforced by the backend, not only by Discord command visibility:
- GM/admin/owner users with foundry.manage can search all synchronized character Actors.
- A registered player with characters.create can search and open only their own draft, pending_approval, active or unavailable character, whose linked foundry_actors.owner_confirmed_at is set after the latest ownership transfer (or after the original link if there was no transfer).
- Unlinked, unconfirmed, dead, retired, NPC, archived and other players' characters are not returned to players. Unavailable characters remain visible to their owner and continue to consume a slot. Direct requests with another Actor UUID are also rejected.

Character ownership is assigned when a player claims an unlinked Actor through /character-connect, or explicitly by a GM through /character-link. The backend does not infer ownership from Foundry Actor names, Discord nicknames or other indirect signals. A self-claim is not proof of Foundry account identity and can be reversed by a GM from the audit chat.

## NPC lifecycle

- \`/character-npc actor_uuid:<uuid> [wiki_page_id:<uuid>]\` changes an active or unavailable linked application character to \`npc\`. The player owner is cleared, the previous owner is preserved in \`former_owner_user_id\` and the append-only \`character_transfers\` history, and the optional Wiki page is associated with the NPC. The Foundry Actor and its permissions/data are not modified.
- \`/character-restore actor_uuid:<uuid> owner:@player\` restores an unowned NPC to an active character. The target must be a registered active player with \`characters.create\`; the normal two-slot limit applies. The former owner is preserved and the transfer is recorded.
- PostgreSQL blocks conversion/restoration while the character has open adventure signups or active expedition membership. The API requires \`characters.retire\` and writes status history/audit in the same transaction.
- These commands change only application ownership/status and Foundry link confirmation metadata. They do not call any Foundry write endpoint.

### Проверка NPC lifecycle в dev

1. Выбрать активного тестового персонажа и записать его Actor UUID и текущего владельца.
2. Выполнить `/character-npc actor_uuid:<uuid>`; при необходимости передать `wiki_page_id`.
3. Проверить, что статус стал `npc`, `owner_user_id` очищен, `former_owner_user_id` сохранил прежнего игрока, слот освободился, а в `character_transfers` появилась запись с пустым `to_user_id`.
4. Убедиться, что Foundry Actor, его permissions и snapshot не изменились.
5. Выполнить `/character-restore actor_uuid:<uuid> owner:@player` для зарегистрированного игрока со свободным слотом.
6. Проверить статус `active`, нового владельца, восстановленный `owner_confirmed_at` и новую запись передачи. `former_owner_user_id` должен сохранить исходного владельца.
7. Повторить восстановление для игрока с двумя занятыми слотами и для персонажа с открытой заявкой/активной экспедицией; PostgreSQL должен отклонить операцию без частичных изменений.
8. Повторить команды от игрока без `characters.retire`; backend должен отказать.

The /integration-status command performs an on-demand check of PostgreSQL, the Relay HTTP service and the Foundry connection. When DISCORD_ADMIN_CHANNEL_ID is configured, the bot also runs the same check periodically (60 seconds by default) and posts a message only when one or more component states change. Relay reachability is tested separately from a real authenticated Foundry Actor search through Relay.

The admin channel receives:
- integration outage and recovery notifications;
- backend network errors and HTTP 5xx responses encountered by bot commands;
- repeated identical errors are rate-limited to one notification per five minutes.

This is operational alerting, not a replacement for container logs: detailed stack traces and failures from background processes that do not pass through a bot request remain available through docker compose logs.

To configure the channel, enable Developer Mode in Discord, copy the target text channel ID, set DISCORD_ADMIN_CHANNEL_ID in the existing server .env, and ensure the bot can view the channel and send messages with embeds. Rebuild the bot after changing the environment.

Then test:
1. Run /character name:Андрей as a GM/admin; a unique match should open the compact card immediately. Use the buttons to inspect abilities, equipment and spells without creating extra messages.
2. Run /my-character as a player with a linked, owner-confirmed character in draft, pending_approval, active or unavailable; only that player's character should be returned. A single result should open automatically.
3. Run /character-inventory name:<имя> and /character-spells name:<имя>; verify that all item/spell groups appear as fields in one Discord message each.
4. Search for another player's character as the same player; it must not appear. A direct request using another Actor UUID must also return 404.
5. If no ownership has been assigned and confirmed yet, an ordinary player should receive no character results. Do not change production ownership fields solely to make this test pass.
6. Run /integration-status; verify PostgreSQL, Relay and Foundry are green.
7. Do not deliberately disconnect the production Relay or Foundry session just to test alerts. Verify recovery notifications during a planned maintenance window or in a separate staging environment.

## Current command reference

| Command | Purpose | Required application permission |
|---|---|---|
| `/register` | Register the current server member | Server membership |
| `/foundry-actors` | List unlinked Foundry character Actors | `foundry.manage` |
| `/characters` | Show a readable list of application characters | `foundry.manage` |
| `/character-create` | Create a draft for yourself, or as GM for a mentioned player | `characters.create` for self; `foundry.manage` for another player |
| `/character-draft` | Create a draft from a selected Foundry Actor | `foundry.manage` |
| `/character-connect` | Player submits an unlinked Foundry Actor for GM approval | `characters.create` or `foundry.manage` |
| `/my-characters` | Show the caller's roster and active-slot usage | `characters.create` or `foundry.manage` |
| `/character-link owner:@player` | GM-only manual Actor/application-character link and owner assignment | `foundry.manage` |
| `/character-unlink name:<имя> [owner:@player]` | Select an Actor, then confirm the unlink. Optionally explicitly reassign the application character owner. Without owner, the current owner is preserved. Transfer history is retained. | `foundry.manage` |
| `/character-npc actor_uuid:<uuid> [wiki_page_id:<uuid>]` | Convert an active/unavailable linked character to an NPC, clear player ownership and retain transfer history; optional Wiki page association | `characters.retire` |
| `/character-restore actor_uuid:<uuid> owner:@player` | Restore an unowned NPC to an active player character; requires a registered player with a free slot and records the transfer | `characters.retire` |
| `/foundry-sync` | Refresh all Actor snapshots immediately | `foundry.manage` |
| `/character` | Search and display character data; GM sees all, players see only their own linked and owner-confirmed drafts, pending approvals and active characters | `characters.create` for own characters; `foundry.manage` for global access |
| `/my-character` | Open a character card from the caller's linked characters | `characters.create` or `foundry.manage` |
| `/character-inventory name:<имя>` | Show all physical Actor Items, grouped by type, with equipment/container state | Same visibility as `/character` |
| `/character-spells name:<имя>` | Show all spell Items grouped by tradition, rank and spellcasting entry | Same visibility as `/character` |
| `/integration-status` | Check PostgreSQL, Relay and Foundry connectivity | Registered server member |
| `/role-grant` | Grant `player` or `gm` | `settings.manage` |
| `/role-map` | Map a Discord role to `player` or `gm` | `settings.manage` |

## Operational notes

- API and bot communicate through the Compose network; the bot does not need the public API port.
- Keep the API and bot service tokens distinct. Rotate `DISCORD_BOT_API_TOKEN` in both services together.
- Link and unlink confirmation buttons expire after 10 minutes and are bound to the Discord user and guild that initiated them. A bot restart invalidates pending confirmations.
- Do not grant privileged Discord roles to untrusted users. A role mapping intentionally grants the corresponding application role to every member who has that Discord role.
- Select menus show up to 25 entries per page; navigation buttons paginate longer Actor/character lists. Selection flows expire after 10 minutes and are bound to the initiating Discord user and guild. A bot restart invalidates them.
- The current implementation covers registration, automatic campaign Discord-role assignment, RBAC checks, role assignment/mapping/revocation, player/GM character draft creation, explicit owner assignment during Foundry linking, player self-connection with GM approval/rejection, owner-aware character directory output, personal character lookup, categorized character cards, inventory and spell views, confirmed Actor unlinking/explicit owner reassignment with audit history, API-owned initial/periodic and manual Foundry sync coordinated by a PostgreSQL advisory lock, and integration health alerts. Maximum HP is derived only when all required source inputs are present; missing inputs remain explicitly unknown. Web OAuth2/browser sessions remain out of scope.



## Foundry Chat bridge architecture

The current implementation and setup are documented in the [automatic Discord ↔ Foundry text chat bridge section](#automatic-discord--foundry-text-chat-bridge), [TASK-021](../../.agent/tasks/TASK-021-foundry-chat-discord.md) and [ADR-0004](../../.agent/decisions/ADR-0004-foundry-discord-chat-bridge.md). There is no slash command: the configured channel itself is the allow-list. The bridge code is in feat/v0.3; owner-confirmed end-to-end acceptance is complete. Before enabling it in another environment, apply migration 0010, configure the separate client-bound keys and channel allow-list, and pass the deployment checks.

Dice-roll forwarding/execution and Foundry Item/spell/action cards remain deferred.



## Automatic Discord ↔ Foundry text chat bridge (TASK-021)

The bridge uses one dedicated public Discord text channel. There is no slash command: every ordinary human-authored text message in the configured channel is forwarded to Foundry automatically.

### Discord → Foundry (implemented and manually accepted)

**Relay prerequisite:** необходимые scopes уже опубликованы из ветки [deploy/v14-headless-scoped](https://github.com/alex-jienexa/foundryvtt-rest-api-relay/tree/deploy/v14-headless-scoped), commit `1641b88e14bb2f3ae3000e033dabb1a27c42d081` (merged PR #13); immutable image: `ghcr.io/alex-jienexa/foundryvtt-rest-api-relay:sha-1641b88e14bb2f3ae3000e033dabb1a27c42d081`. Relay Go CI and image publication passed (workflow runs `46658431857` and `46658431669`). Scope `chat:send` разрешает только `POST /chat`, `chat:subscribe` — только `GET /chat/subscribe` с client scoping и server-side public-only privacy filtering; `userId` в query не даёт доступ к приватным сообщениям и не требует `scopedUserId` binding. Перед включением моста проверьте, что используется именно этот или более новый совместимый образ. Не заменяйте `chat:send` на `chat:write`: последний также разрешает удалять отдельные сообщения и очищать историю чата.

1. Create a dedicated public campaign chat channel and copy its ID with Developer Mode. Do not reuse DISCORD_ADMIN_CHANNEL_ID; that channel is reserved for master audit/actions.
2. In Discord Developer Portal → Bot → Privileged Gateway Intents, enable **Message Content Intent**. The bot requests Guild Messages and Message Content intents only when DISCORD_CHAT_CHANNEL_ID is configured.
3. Give the bot View Channel and Send Messages access to the chat channel (plus Embed Links only if other bot features require it). Ordinary bot messages, webhook messages, system events, other channels and attachment-only messages are ignored.
4. In the Relay dashboard, create a separate scoped API key with **chat:send only**, bound to the single configured Foundry clientId. Do not add entity:write, roll:execute or other write scopes. Keep this key separate from FOUNDRY_RELAY_API_KEY.
5. Set the same channel ID in API and bot configuration:
   - DISCORD_CHAT_CHANNEL_ID=the-dedicated-discord-channel-id
   - FOUNDRY_RELAY_CHAT_API_KEY=the-client-bound-chat-send-key (API only)
6. Apply migration 0010 to an existing DEV database before enabling the environment variables:
   ```sh
   docker compose exec -T postgres psql -X -v ON_ERROR_STOP=1 \
     -U foundry_admin -d foundry_marches < docs/database/migrations/0010_discord_chat_bridge.sql
   ```
   The migration is included in fresh-volume Compose initialization. Existing volumes are not migrated automatically.
7. Rebuild and restart only the DEV API and bot after configuring the DEV environment:
   ```sh
   docker compose config --quiet
   docker compose up -d --build api discord-bot
   docker compose logs --tail=100 api discord-bot
   ```

Messages appear in Foundry as `[Discord display name]: message`, formatted using escaped HTML, with the current Headless session user Puffy as author (confirmed during manual acceptance). The bridge sends only public OOC ChatMessages, an explicit empty whisper list, and no caller-controlled Foundry fields.

The backend independently checks the configured guild and channel. It stores Discord message IDs and delivery status, but never stores message bodies. Relay POST requests are not retried automatically because an HTTP timeout can happen after Foundry has accepted the message. An ambiguous delivery is marked unknown and must be reconciled before any manual retry.

### Foundry → Discord (implemented and manually accepted)

1. In Relay, create a separate API key bound to the single configured Foundry `clientId` and grant **only** `chat:subscribe`. Do not grant `chat:write`, `chat:send`, or unrelated scopes. For this subscription mode, the key does not need a `scopedUserId` binding; the Relay enforces a strict server-side public-only event allowlist before writing SSE data.
2. Set `FOUNDRY_RELAY_CHAT_READ_API_KEY` to this client-bound key, `FOUNDRY_RELAY_CHAT_READ_USER_ID` to the Foundry GM User ID, and `FOUNDRY_RELAY_HEADLESS_USER_ID` to Puffy's Foundry User ID. The GM ID may be the same as the headless session's user ID; the bot no longer rejects that configuration. These IDs are still required by the bot configuration, but the public-only Relay filter does not use the requested `userId` to authorize or expose private messages. The read key is never sent to Discord users.
3. The bot subscribes to Relay GET `/chat/subscribe?clientId=<client-id>&userId=<gm-user-id>&publicOnly=true`. The `publicOnly=true` parameter is mandatory. For the observed Foundry V14 module payload, Relay accepts a newly created `type=base` message with an explicitly empty `whisper` array and empty `rolls`; V14 may omit the default `blind=false`, `isRoll=false` and presentation `style` fields. Relay rejects non-empty whisper lists (including GM-only, blind and self-only messages in the verified test sequence), explicit `blind=true`, rolls, non-base document types, updates/deletes, malformed visibility metadata and rich content. Only after this source-side check does Relay emit a normalized allowlisted payload with `blind=false` and `isRoll=false` for the bot's second validation layer.
4. The bot independently fails closed unless the normalized event has a message ID, base type, empty `whisper`, `blind=false`, `isRoll=false`, a non-empty author ID, and is not authored by Puffy. It sends accepted text to the configured Discord channel with mentions disabled, strips HTML, and rejects Foundry UUID/Compendium item references and rich Item cards.
5. For Foundry messages authored as a character, Relay formats the author as `[Character Name (User Name)]`, using the public `speaker.alias` and `author.name`; actor, scene and token identifiers are not forwarded.

The Relay SSE stream is live rather than a durable queue: reconnect restores the subscription but does not replay events missed while the bot was offline. The bridge therefore guarantees bounded in-process deduplication, not offline catch-up or exactly-once delivery across process restarts.

This design does not require a dedicated Non-GM Foundry user or a permanently active second Foundry session. The Relay's server-side public-only allowlist is the primary privacy boundary; the bot applies a second fail-closed validation layer. Owner-confirmed manual acceptance on 2026-12-01 verified the working chat flow and the public/private Foundry V14 message variants. For any new environment, repeat the deployment-specific checks after applying migration 0010 and configuring the two separate Relay keys.

Dice-roll rendering/execution, Item/spell cards, attachments and message edit/delete synchronization are not part of this first text-only scope.


## Приключения (TASK-005)

Перед включением интеграции в DEV сделай штатную резервную копию и примени forward-only миграции `0016_adventure_lifecycle.sql`, `0017_adventure_signup_queue.sql` и `0018_adventure_discord_outbox.sql` строго по порядку из DEV Compose-контекста. Используй DEV PostgreSQL и роль `foundry_admin`; Production не затрагивать. После применения перезапусти DEV API и Discord-бота. Дополнительные env-переменные для adventure DM не нужны: бот использует существующий `DISCORD_BOT_API_TOKEN` и Discord DM API.

Подробный ручной сценарий: `docs/testing/adventure-dev-acceptance.md`.

После применения миграций 0016–0018 бот регистрирует guild slash-команды:

| Команда | Назначение |
|---|---|
| `/adventures` | Опубликованные приключения активной кампании; UUID, расписание и занятость мест |
| `/adventure-apply` | Приключение выбирается по названию из подсказок; персонаж — из `/my-characters` |
| `/adventure-mine` | Собственные активные заявки, состояние, срок предложения и UUID заявки |
| `/adventure-withdraw` | Отзыв только собственной заявки |
| `/adventure-offer` | Принять или отклонить только собственное действующее предложение |
| `/adventure-create` | Создать черновик (GM); опциональные дата/длительность и world slug |
| `/adventure-manage` | Приключение выбирается по названию; переход lifecycle, перенос, отмена готовности или полная отмена (GM) |
| `/adventure-reserve` | Приключение выбирается по названию; предварительно закрепить персонажа (GM) |
| `/adventure-edit` | Приключение выбирается по названию; изменить поля черновика до отправки на одобрение (GM) |
| `/adventure-announce` | Приключение выбирается по названию; опубликовать Embed-анонс в текущем канале (GM) |
| `/adventure-panel` | Приключение выбирается по названию; открыть приватную карточку управления без изменения состояния (GM) |

Все ответы slash-команд ephemeral. Игрок получает личное DM только при появлении предложения места; решение выполняется slash-командой на сервере. Backend повторно проверяет Discord identity, guild allow-list, регистрацию, RBAC и принадлежность заявки пользователю. Discord role IDs поступают только из authenticated Gateway interaction.

Для доставки бот использует защищённые service-token endpoints `/api/internal/discord/adventure/outbox/claim` и `/ack`. Миграция 0018 добавляет lease и retry metadata к `event_outbox`; baseline `docs/database/schema.sql` не меняется. Доставка имеет семантику at-least-once: если Discord принял DM, но процесс завершился до ACK, после окончания аренды возможно повторное сообщение.


### Управление и публикация анонса

После `/adventure-create` и каждого успешного `/adventure-manage` бот показывает приватную Embed-карточку мастера. В командах, которым нужно приключение, начни вводить его название и выбери подсказку Discord; внутренний UUID передаётся автоматически. Подсказки мастера включают все состояния, в том числе черновики и завершённые приключения; список ограничен текущей кампанией и правами пользователя. Карточка объясняет текущее состояние, следующий допустимый шаг и содержит только применимые кнопки lifecycle. Backend всё равно повторно проверяет RBAC и переход; кнопка не обходит state machine. Ошибка недопустимого перехода сообщает текущее состояние и допустимые операции.

- `/adventure-edit` меняет название, описание, завязку, место встречи, диапазон уровней, места и может очистить расписание. Редактирование разрешено только в состоянии `draft`.
- Перенос, возврат на доработку, отмена готовности и полная отмена выполняются через `/adventure-manage`, поскольку требуют дополнительных полей/причины.
- При открытой регистрации карточка мастера также содержит кнопку **«Опубликовать анонс»**. Эквивалентная команда — `/adventure-announce adventure_id:<UUID>`. Анонс публикуется в канал, где вызвана команда/кнопка, только если регистрация сейчас открыта.
- В публичном Embed игрок нажимает **«Записаться»**, затем выбирает одного своего активного персонажа в приватном select-меню. Backend проверяет владение, уровень, лимиты и состояние регистрации; UUID персонажа нельзя подменить ради записи за другого пользователя.
- Повторная публикация анонса не создаёт вторую заявку сама по себе. Повторное нажатие кнопки записи проходит обычную backend-проверку повторной подачи/существующей заявки.

Переходы и действия по состояниям:

| Текущее состояние | Доступные следующие действия |
|---|---|
| Черновик | Отправить на одобрение; редактировать; отменить |
| Ожидает одобрения | Одобрить; вернуть в черновик с причиной; отменить |
| Одобрено | Опубликовать; отменить |
| Опубликовано | Открыть регистрацию; отменить |
| Регистрация открыта | Закрыть регистрацию; начать приключение; отменить |
| Регистрация закрыта | Снова открыть регистрацию; начать приключение; отменить готовность с причиной; отменить |
| Идёт | Завершить; отменить |
| Завершено / отменено | Конечное состояние |

Перенос расписания доступен до начала/завершения/отмены приключения. Полная отмена разрешена из незавершённых состояний и требует причины. Отмена готовности доступна только из `registration_closed`: очищает дату/длительность и возвращает регистрацию в открытое состояние, сохраняя подтверждённые заявки.


## Foundry Item lookup and adventure rewards (DEV v0.2.6)

| Command | Purpose | Authorization |
|---|---|---|
| `/item-search` | Search Compendium and World Items; optional type/source filters, sorting and pagination | Registered user; read-only. Non-GMs see Compendium entries only |
| `/item-info uuid:` | Show Item detail, traits, rarity, level, price and available description; search results include detail buttons | Registered user for Compendium; `foundry.manage` for World/Actor Items |
| `/item-inventory` | Select a linked character and read only PF2e equipment from its current Foundry Actor snapshot | `foundry.manage` |
| `/item-give adventure_id: item_uuid: quantity:` | Select a recipient, confirm once, then add a Compendium/World Item; optional `source_character_id` enables Actor-to-Actor transfer | Adventure GM and `foundry.manage` |
| `/adventure-rewards adventure_id:` | Select an adventure by title (including completed adventures) and show durable reward operation history | Adventure GM and `foundry.manage` |

The backend is authoritative for authorization. The bot's dropdown and confirmation are UX only. A reward is marked delivered only after Foundry Actor read-back verifies the target Item quantity; Actor-to-Actor transfers also verify source decrement. Ambiguous Relay outcomes become `needs_review`; the same operation ID is never replayed as a new write. Party Actor is intentionally not a selectable target pending DEV Party Sheet research and owner approval.

The DEV implementation reuses the owner-approved existing `FOUNDRY_RELAY_API_KEY` with broad Relay `entity:write` scope. The key remains server-side and the backend exposes only fixed `POST /give`; this does not authorize Production rollout.
