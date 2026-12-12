# TASK-026 — DEV acceptance: Foundry Items and adventure rewards

Status: implementation in progress; manual DEV acceptance required. Run only against the isolated DEV Foundry world and DEV application database.

## Setup

- Deploy the feature branch to DEV only after migration `0022_adventure_item_rewards.sql` has been applied to the DEV database by the authorized operator.
- The DEV API process uses the already-approved `FOUNDRY_RELAY_API_KEY` with Relay `search` and broad `entity:write` scopes. Relay 3.4.1 has no Item-only write scope. The credential is consumed only by Backend API; never copy it into Discord, bot configuration, frontend settings, logs or test payloads. Production must keep a separate read-only key.
- Ensure the test account is a registered GM, mapped to `foundry.manage`, and is the `gm_user_id` of the test adventure in the active campaign.
- Create/choose one confirmed PC signup, one linked NPC Actor with a test Item, and at least one Compendium Item. Record their UUIDs and the adventure UUID.

## Acceptance checklist

1. **Search:** `/item-search` for a Compendium weapon and a World Item; verify UUID/source identity, type filter, source filter (`compendium`, `world` or pack), name/type sorting and pagination. Confirm the search path remains read-only. Non-GM search must not expose World Items.
2. **Card:** `/item-info uuid:<Compendium UUID>` and the search-result detail button; verify name, type, traits, rarity, level, price (including non-zero pp/gp/sp/cp values), UUID and readable description. Verify `@UUID` references render as underlined resolved names with buttons, `@Glyph` as action icons/text, `@Trait` as emphasized traits, and `@Damage`/`@healing` as readable formulas. Check paragraphs, lists and emphasis. For ability/spell Items, verify action cost, tradition, frequency, requirements and other available metadata. Try an Actor embedded UUID as a non-GM and confirm it is denied.
3. **Inventory:** `/item-inventory`; select a linked PC and NPC. Confirm the list reflects the current Foundry Actor and contains only PF2e equipment (weapons, armor, consumables, treasure, equipment, backpacks, shields), with UUIDs and quantities. Ancestry, heritage, class, feats and actions must not appear.
4. **Compendium reward:** As the adventure GM, run `/item-give` with the adventure UUID, Compendium Item UUID and quantity 1; select a confirmed PC; review the target and confirm once. Verify the Item appears in that Actor's Foundry inventory and the operation is `delivered` in `/adventure-rewards`.
5. **Actor transfer:** Use the NPC as `source_character_id` and an embedded Item UUID from that Actor; select the PC as target. Confirm source quantity decreases and target quantity increases by the requested amount. Repeat in reverse direction using an NPC target if desired.
6. **Authorization:** Try the same API/Discord actions as a non-GM and as a GM who is not the adventure GM. Both must be denied. Try an unlinked/archived character and an unconfirmed PC; both must be denied.
7. **Idempotency:** Re-submit the same API request with the same operation UUID and identical payload. Verify there is still one ledger row and no second Foundry mutation. Reuse that UUID with a different target/item/quantity and verify HTTP 409.
8. **Ambiguous outcome:** In DEV only, interrupt Relay or read-back after the write. Verify status becomes `needs_review`, the bot warns against retry, and repeating the same operation UUID does not call `/give` again. Manually inspect Foundry before deciding any corrective action.
9. **Mirror and audit:** Confirm the verified read-back refreshes the linked Actor snapshot/inventory mirror; inspect `adventure_reward_operations` and `audit_log` for initiator, adventure, source/target, Item UUID, quantity, operation ID and final outcome.
10. **Forbidden writes:** Verify no command or API path changes XP, level, currency, attributes, HP, ownership/permissions or arbitrary Actor fields.
11. **Party Sheet:** Research the actual Party Actor and sheet on this Foundry V14/PF2e DEV version. No Party Actor write is enabled in this implementation. Record the observed Actor type, Item behavior and whether a separate ADR/owner decision is required before any Party target is implemented.

## Rollback / safety

- Do not use Production credentials or Production database.
- Do not retry an operation with a new UUID while the previous one is `processing` or `needs_review`.
- Never compensate an uncertain Foundry mutation by editing the application mirror or automatically deleting an Item.
- Record the result of each checklist item and any Foundry/PF2e version-specific behavior before marking TASK-026 done.
