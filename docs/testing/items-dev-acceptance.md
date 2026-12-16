# TASK-026 — DEV acceptance: Foundry Items and adventure rewards

Status: implementation in progress; manual DEV acceptance required. Run only against the isolated DEV Foundry world and DEV application database.

## Setup

- Deploy the feature branch to DEV only after migrations `0022_adventure_item_rewards.sql` and `0026_optional_adventure_item_transfers.sql` have been applied to the DEV database by the authorized operator.
- The DEV API process uses the already-approved `FOUNDRY_RELAY_API_KEY` with Relay `search` and broad `entity:write` scopes. Relay 3.4.1 has no Item-only write scope. The credential is consumed only by Backend API; never copy it into Discord, bot configuration, frontend settings, logs or test payloads. Production must keep a separate read-only key.
- Ensure the test account is a registered GM, mapped to `foundry.manage`, and is the `gm_user_id` of the test adventure in the active campaign.
- Create/choose one confirmed PC signup, one linked NPC Actor with a test Item, and at least one Compendium Item. Record their UUIDs and the adventure UUID.

## Acceptance checklist

1. **Search:** `/item-search` for a Compendium weapon and a World Item; verify that results show readable names/types/sources and open details through buttons without displaying UUIDs. Check type/source filters, name/type sorting and pagination. Confirm the search path remains read-only. Non-GM search must not expose World Items.
2. **Card:** Open a search-result detail button; verify name, type, category, traits, rarity, level, price (including non-zero pp/gp/sp/cp values) and readable description without exposing UUIDs. Verify that only `equipment` Items show the «Выдать персонажу» action; spells, feats, actions and other categories must not show it. Verify `@UUID` references render as resolved names with buttons, `@Glyph` as action icons/text, `@Trait` as emphasized traits, and `@Damage`/`@healing` as readable formulas. Check paragraphs, lists and emphasis. For ability/spell Items, verify action cost, tradition, frequency, requirements and other available metadata.
3. **Inventory:** `/item-inventory`; select a linked PC and NPC. Confirm the list reflects the current Foundry Actor and contains readable names and quantities but no UUIDs. There must be exactly one «Передать предмет» button for the panel, not one button per item. Press it and verify that the select menu contains only `equipment` category items; choose an item and enter the quantity. Ancestry, heritage, class, feats, spells and actions must not be selectable.
4. **Compendium reward during/after an adventure:** As the adventure GM, open an equipment Item from `/item-search`, press «Выдать персонажу», enter quantity, select an adventure in `registration_open`, `registration_closed`, `running` or `completed`, then select a confirmed PC, review the summary and confirm once. Do not copy any UUID. Verify the Item appears in that Actor's Foundry inventory and the operation is `delivered` in `/adventure-rewards`.
5. **Actor transfer with and without an adventure:** Run `/item-inventory`, select the NPC, press the single «Передать предмет» button, select an equipment Item from the dropdown and enter quantity. Verify that the adventure selector includes running and completed adventures and that «Выдать без приключения» is also available. Complete one transfer linked to an adventure and another without an adventure. Confirm source quantity decreases and target quantity increases by the requested amount. The target read-back must identify Actor-embedded Items by stable PF2e slug/type/name rather than assuming the source Actor's embedded document ID is preserved. After a confirmed operation, verify a public Foundry Chat log entry naming the Item, quantity, source and target; the Discord confirmation must report whether that log was published. No Actor UUID or Item UUID should be entered or copied. Repeat in reverse direction using an NPC target if desired.
6. **Character card integration:** Open a character card and press «Управлять инвентарём». Confirm that the same live `/item-inventory` panel opens for the selected Foundry Actor and exposes the same single-button transfer workflow.
6. **Authorization:** Try the same API/Discord actions as a non-GM and as a GM who is not the adventure GM. Both must be denied. Try an unlinked/archived character and an unconfirmed PC; both must be denied.
7. **Idempotency:** Re-submit the same API request with the same operation UUID and identical payload. Verify there is still one ledger row and no second Foundry mutation. Reuse that UUID with a different target/item/quantity and verify HTTP 409.
8. **Ambiguous outcome:** In DEV only, interrupt Relay or read-back after the write. Verify status becomes `needs_review`, the bot warns against retry, and repeating the same operation UUID does not call `/give` again. Manually inspect Foundry before deciding any corrective action.
9. **Mirror and audit:** Confirm the verified read-back refreshes the linked Actor snapshot/inventory mirror; inspect `adventure_reward_operations` and `audit_log` for initiator, optional adventure, source/target, Item UUID, quantity, operation ID and final outcome. Unlinked transfers must have `adventure_id IS NULL` and use the `item.transfer.*` audit actions.
10. **Forbidden writes:** Verify no command or API path changes XP, level, currency, attributes, HP, ownership/permissions or arbitrary Actor fields.
11. **Party Sheet:** Research the actual Party Actor and sheet on this Foundry V14/PF2e DEV version. No Party Actor write is enabled in this implementation. Record the observed Actor type, Item behavior and whether a separate ADR/owner decision is required before any Party target is implemented.

## Rollback / safety

- Do not use Production credentials or Production database.
- Do not retry an operation with a new UUID while the previous one is `processing` or `needs_review`.
- Never compensate an uncertain Foundry mutation by editing the application mirror or automatically deleting an Item.
- Record the result of each checklist item and any Foundry/PF2e version-specific behavior before marking TASK-026 done.


## UX regression additions

- From the live inventory panel, open «Поиск предметов» without typing a slash command. Search a Russian substring, open a result, and navigate to the next/previous result page. Query and filters must remain unchanged between pages.
- From an item-deal card, start a new deal and open the complete deal list. Confirm both actions work for negotiating and terminal deals, and that edit/approve/reject/cancel remain restricted by participant, revision and status.
- In Notifications, mark an actionable offer as read. It must leave the unread filter but retain its accept/decline actions until the offer itself is resolved. Confirm the runtime role can update only `read_at`.
- In the GM adventure panel, remove a queued/offered request and supply a reason in the modal. Verify the reason is recorded and the queue advances. Pending-confirmation and confirmed requests remain read-only; GM override is intentionally not introduced.
