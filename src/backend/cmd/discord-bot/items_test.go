package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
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

func TestItemSystemSummaryExtractsPF2eFieldsAndStripsHTML(t *testing.T) {
	system := map[string]json.RawMessage{
		"rarity":      []byte(`{"value":"rare"}`),
		"price":       []byte(`{"value":{"value":15,"denomination":"gp"}}`),
		"traits":      []byte(`{"value":["magical","evocation"]}`),
		"description": []byte(`{"value":"<p>A &amp; B <strong>blade</strong>.</p>"}`),
	}
	rarity, price, traits, description := itemSystemSummary(system)
	if rarity != "rare" || price != "15 gp" || traits != "magical, evocation" || description != "A & B blade ." {
		t.Fatalf("summary = %q, %q, %q, %q", rarity, price, traits, description)
	}
}

func TestItemSearchPaginationPreservesFilters(t *testing.T) {
	embed := itemSearchEmbed("sword", itemSearchResult{Page: 1, Total: 11, HasNext: true}, "weapon", "compendium", "type")
	if embed.Footer == nil {
		t.Fatal("expected pagination footer")
	}
	for _, want := range []string{"page:2", "type:weapon", "source:compendium", "sort:type"} {
		if !strings.Contains(embed.Footer.Text, want) {
			t.Errorf("footer %q does not preserve %q", embed.Footer.Text, want)
		}
	}
}

func TestItemSearchComponentsExposeBoundedDetailSelection(t *testing.T) {
	result := itemSearchResult{Items: []itemSearchEntry{
		{UUID: "Compendium.pack.Item.one", Name: "One"},
		{UUID: "Compendium.pack.Item.two", Name: "Two"},
		{UUID: "Compendium.pack.Item.three", Name: "Three"},
		{UUID: "Compendium.pack.Item.four", Name: "Four"},
		{UUID: "Compendium.pack.Item.five", Name: "Five"},
		{UUID: "Compendium.pack.Item.six", Name: "Six"},
	}}
	components := itemSearchComponents(result)
	if len(components) != 1 {
		t.Fatalf("component rows = %d, want one", len(components))
	}
	row, ok := components[0].(discordgo.ActionsRow)
	if !ok || len(row.Components) != 5 {
		t.Fatalf("selection row = %#v, want five buttons", components[0])
	}
	button, ok := row.Components[0].(discordgo.Button)
	if !ok || button.CustomID != "fm-item-info:Compendium.pack.Item.one" {
		t.Fatalf("first detail button = %#v", row.Components[0])
	}
}

func TestItemSystemSummarySupportsPF2eCurrencyMap(t *testing.T) {
	system := map[string]json.RawMessage{"price": []byte("{\"value\":{\"pp\":1,\"gp\":25,\"sp\":3,\"cp\":0}}")}
	_, price, _, _ := itemSystemSummary(system)
	if price != "1 pp, 25 gp, 3 sp" {
		t.Fatalf("price = %q", price)
	}
}
