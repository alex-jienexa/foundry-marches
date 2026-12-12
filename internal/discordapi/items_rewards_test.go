package discordapi

import (
	"testing"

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
