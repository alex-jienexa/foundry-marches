package main

import (
	"strings"
	"testing"
)

func TestItemSearchEmbedShowsUUIDAndCompendiumSource(t *testing.T) {
	embed := itemSearchEmbed("longsword", itemSearchResult{
		Page: 1, PageSize: 10, Total: 1,
		Items: []itemSearchEntry{{
			UUID: "Compendium.pf2e.equipment-srd.Item.longsword",
			Name: "Longsword", SubType: "weapon",
			Package: "pf2e.equipment-srd", PackageName: "Equipment",
		}},
	})
	if embed.Title != "Предметы Foundry" {
		t.Fatalf("title = %q", embed.Title)
	}
	for _, want := range []string{"Longsword", "weapon", "компендиум", "Equipment", "Compendium.pf2e.equipment-srd.Item.longsword"} {
		if !strings.Contains(embed.Description, want) {
			t.Errorf("description %q does not contain %q", embed.Description, want)
		}
	}
}

func TestItemSearchEmbedShowsEmptyStateAndPage(t *testing.T) {
	empty := itemSearchEmbed("unknown", itemSearchResult{Page: 1})
	if !strings.Contains(empty.Description, "Ничего не найдено") {
		t.Fatalf("empty search description = %q", empty.Description)
	}
	paged := itemSearchEmbed("sword", itemSearchResult{
		Page: 2, PageSize: 10, Total: 11,
		Items: []itemSearchEntry{{UUID: "Item.sword", Name: "Sword"}},
	})
	if paged.Footer == nil || !strings.Contains(paged.Footer.Text, "Страница 2") {
		t.Fatalf("page footer = %+v", paged.Footer)
	}
}
