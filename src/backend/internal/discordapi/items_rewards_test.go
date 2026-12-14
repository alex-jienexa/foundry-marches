package discordapi

import (
	"testing"

	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/pf2e"
	"github.com/alex-jienexa/foundry-marches/internal/foundrysync/relay"
)

func TestFilterItemSearchResultsByTypeSourceAndSort(t *testing.T) {
	items := []relay.ItemReference{
		{UUID: "Compendium.pf2e.equipment-srd.Item.b", Name: "Zeta", SubType: "weapon", Package: "equipment-srd"},
		{UUID: "Item.world-a", Name: "Alpha", SubType: "armor"},
		{UUID: "Compendium.pf2e.equipment-srd.Item.c", Name: "Beta", SubType: "weapon", Package: "equipment-srd"},
	}
	got := filterItemSearchResults(items, "weapon", "compendium", "name")
	if len(got) != 2 || got[0].Name != "Beta" || got[1].Name != "Zeta" {
		t.Fatalf("filtered results = %+v", got)
	}
	got = filterItemSearchResults(items, "", "world", "")
	if len(got) != 1 || got[0].UUID != "Item.world-a" {
		t.Fatalf("world results = %+v", got)
	}
	got = filterItemSearchResults(items, "", "equipment-srd", "type")
	if len(got) != 2 {
		t.Fatalf("package results = %+v", got)
	}
}

func TestFoundryItemDocumentIDAndQuantityReadback(t *testing.T) {
	for uuid, want := range map[string]string{
		"Item.world-item":                                    "world-item",
		"Actor.actor.Item.embedded":                          "embedded",
		"Compendium.pf2e.equipment-srd.Item.compendium-item": "compendium-item",
	} {
		if got := foundryItemDocumentID(uuid); got != want {
			t.Errorf("foundryItemDocumentID(%q) = %q, want %q", uuid, got, want)
		}
	}
	if got := foundryItemDocumentID("Scene.scene.Token.token.Actor.actor.Item.item"); got != "" {
		t.Fatalf("unsupported UUID returned document ID %q", got)
	}

	snapshot := []byte(`{"_id":"actor","type":"character","items":[{"_id":"embedded","_stats":{"compendiumSource":"Compendium.pf2e.equipment-srd.Item.compendium-item"},"system":{"quantity":4}}]}`)
	quantity, exists, known := itemQuantity(snapshot, "compendium-item", "Compendium.pf2e.equipment-srd.Item.compendium-item")
	if !exists || !known || quantity != 4 {
		t.Fatalf("quantity readback = (%d,%v,%v)", quantity, exists, known)
	}
}

func TestItemQuantityReadbackRequiresExactDelta(t *testing.T) {
	before := []byte(`{"_id":"actor","type":"character","items":[{"_id":"item","system":{"quantity":3}}]}`)
	exactIncrease := []byte(`{"_id":"actor","type":"character","items":[{"_id":"item","system":{"quantity":5}}]}`)
	excessIncrease := []byte(`{"_id":"actor","type":"character","items":[{"_id":"item","system":{"quantity":6}}]}`)
	shortIncrease := []byte(`{"_id":"actor","type":"character","items":[{"_id":"item","system":{"quantity":4}}]}`)

	if !itemQuantityIncreaseVerified(before, exactIncrease, "item", "", 2) {
		t.Fatal("exact target increase should be verified")
	}
	if itemQuantityIncreaseVerified(before, excessIncrease, "item", "", 2) {
		t.Fatal("excess target increase must not be reported as verified")
	}
	if itemQuantityIncreaseVerified(before, shortIncrease, "item", "", 2) {
		t.Fatal("short target increase must not be reported as verified")
	}

	empty := []byte(`{"_id":"actor","type":"character","items":[]}`)
	newUnstacked := []byte(`{"_id":"actor","type":"character","items":[{"_id":"item"}]}`)
	if !itemQuantityIncreaseVerified(empty, newUnstacked, "item", "", 1) {
		t.Fatal("new unstacked item with quantity one should be verified")
	}
	if itemQuantityIncreaseVerified(empty, newUnstacked, "item", "", 2) {
		t.Fatal("new unstacked item must not verify a multi-item grant")
	}

	sourceBefore := []byte(`{"_id":"source","type":"npc","items":[{"_id":"item","system":{"quantity":5}}]}`)
	exactDecrease := []byte(`{"_id":"source","type":"npc","items":[{"_id":"item","system":{"quantity":3}}]}`)
	excessDecrease := []byte(`{"_id":"source","type":"npc","items":[{"_id":"item","system":{"quantity":2}}]}`)
	shortDecrease := []byte(`{"_id":"source","type":"npc","items":[{"_id":"item","system":{"quantity":4}}]}`)
	removed := []byte(`{"_id":"source","type":"npc","items":[]}`)

	if !itemQuantityDecreaseVerified(sourceBefore, exactDecrease, "item", "", 2) {
		t.Fatal("exact source decrease should be verified")
	}
	if itemQuantityDecreaseVerified(sourceBefore, excessDecrease, "item", "", 2) {
		t.Fatal("excess source decrease must not be reported as verified")
	}
	if itemQuantityDecreaseVerified(sourceBefore, shortDecrease, "item", "", 2) {
		t.Fatal("short source decrease must not be reported as verified")
	}
	if !itemQuantityDecreaseVerified(sourceBefore, removed, "item", "", 5) {
		t.Fatal("fully consumed source item should verify an exact decrease to zero")
	}

	unstackedSource := []byte(`{"_id":"source","type":"npc","items":[{"_id":"item"}]}`)
	if !itemQuantityDecreaseVerified(unstackedSource, removed, "item", "", 1) {
		t.Fatal("an unstacked source item should verify when the single item is removed")
	}
	if itemQuantityDecreaseVerified(unstackedSource, removed, "item", "", 2) {
		t.Fatal("an unstacked source item must not verify a multi-item transfer")
	}
}

func TestItemQuantityIncreaseVerifiedByIdentityAllowsNewEmbeddedID(t *testing.T) {
	identity := itemTransferIdentity{Name: "Healing Potion", Type: "consumable", Slug: "healing-potion"}
	before := []byte(`{"_id":"target","type":"character","items":[
		{"_id":"existing","name":"Healing Potion","type":"consumable","system":{"slug":"healing-potion","quantity":2}},
		{"_id":"other","name":"Healing Potion","type":"consumable","system":{"slug":"lesser-healing-potion","quantity":9}}
	]}`)
	after := []byte(`{"_id":"target","type":"character","items":[
		{"_id":"existing","name":"Healing Potion","type":"consumable","system":{"slug":"healing-potion","quantity":2}},
		{"_id":"new-embedded-id","name":"Healing Potion","type":"consumable","system":{"slug":"healing-potion","quantity":2}},
		{"_id":"other","name":"Healing Potion","type":"consumable","system":{"slug":"lesser-healing-potion","quantity":9}}
	]}`)
	if !itemQuantityIncreaseVerifiedByIdentity(before, after, identity, 2) {
		t.Fatal("transfer should be verified when Foundry assigns a new embedded Item ID")
	}
	if itemQuantityIncreaseVerifiedByIdentity(before, after, identity, 3) {
		t.Fatal("transfer must require the exact aggregate quantity increase")
	}
}

func TestItemIdentityFromActorSnapshot(t *testing.T) {
	snapshot := []byte(`{"_id":"source","type":"npc","items":[
		{"_id":"source-item","name":"Healing Potion","type":"consumable","system":{"slug":"healing-potion","quantity":3}}
	]}`)
	identity, ok := itemIdentityFromSnapshot(snapshot, "source-item")
	if !ok || identity.Name != "Healing Potion" || identity.Type != "consumable" || identity.Slug != "healing-potion" {
		t.Fatalf("item identity = %+v, %v", identity, ok)
	}
}

func TestItemGrantQuantityRequiresKnownStackingForMultipleCopies(t *testing.T) {
	unstacked := &pf2e.DecodedItem{}
	if !itemGrantQuantitySupported(unstacked, 1, false) {
		t.Fatal("one unstacked Item should be supported")
	}
	if itemGrantQuantitySupported(unstacked, 2, false) {
		t.Fatal("multiple copies of an Item without a quantity field must be rejected")
	}
	if !itemGrantQuantitySupported(unstacked, 2, true) {
		t.Fatal("Actor transfer quantity is validated against the source snapshot instead")
	}
	stackable := &pf2e.DecodedItem{}
	quantity := 3
	stackable.Character.Quantity = &quantity
	if !itemGrantQuantitySupported(stackable, 3, false) {
		t.Fatal("multiple copies should be supported when Foundry exposes a quantity field")
	}
	if itemGrantQuantitySupported(stackable, 0, false) || itemGrantQuantitySupported(stackable, 1000, false) {
		t.Fatal("quantity outside 1–999 must be rejected")
	}
}
