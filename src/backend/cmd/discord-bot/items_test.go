package main

import (
	"encoding/json"
	"strconv"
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
	for _, want := range []string{"Longsword", "weapon", "компендиум", "Equipment"} {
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
	if rarity != "rare" || price != "15 gp" || traits != "magical, evocation" || !strings.Contains(description, "<strong>blade</strong>") {
		t.Fatalf("summary = %q, %q, %q, %q", rarity, price, traits, description)
	}
	rendered, _ := renderFoundryDescription(description, nil)
	if !strings.Contains(rendered, "**blade**") || !strings.Contains(rendered, "A & B") {
		t.Fatalf("rendered description = %q", rendered)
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
	components := itemSearchComponents(result, "testkey")
	if len(components) != 2 {
		t.Fatalf("component rows = %d, want two rows for six results", len(components))
	}
	first, ok := components[0].(discordgo.ActionsRow)
	if !ok || len(first.Components) != 5 {
		t.Fatalf("first selection row = %#v, want five buttons", components[0])
	}
	second, ok := components[1].(discordgo.ActionsRow)
	if !ok || len(second.Components) != 1 {
		t.Fatalf("second selection row = %#v, want remaining result", components[1])
	}
	button, ok := first.Components[0].(discordgo.Button)
	if !ok || button.CustomID != "fm-item-info:Compendium.pack.Item.one" {
		t.Fatalf("first detail button = %#v", first.Components[0])
	}
	last, ok := second.Components[0].(discordgo.Button)
	if !ok || last.CustomID != "fm-item-info:Compendium.pack.Item.six" {
		t.Fatalf("sixth detail button = %#v", second.Components[0])
	}
}

func TestItemSearchComponentsExposeInteractivePagination(t *testing.T) {
	components := itemSearchComponents(itemSearchResult{Page: 2, Total: 30, HasNext: true}, "searchkey")
	if len(components) != 1 {
		t.Fatalf("component rows = %d, want one pagination row", len(components))
	}
	row, ok := components[0].(discordgo.ActionsRow)
	if !ok || len(row.Components) != 2 {
		t.Fatalf("pagination row = %#v", components[0])
	}
	previous, ok := row.Components[0].(discordgo.Button)
	if !ok || previous.Disabled || previous.CustomID != "fm-item-search-page:searchkey:1" {
		t.Fatalf("previous page button = %#v", row.Components[0])
	}
	next, ok := row.Components[1].(discordgo.Button)
	if !ok || next.Disabled || next.CustomID != "fm-item-search-page:searchkey:3" {
		t.Fatalf("next page button = %#v", row.Components[1])
	}
}

func TestItemSystemSummarySupportsPF2eCurrencyMap(t *testing.T) {
	system := map[string]json.RawMessage{"price": []byte("{\"value\":{\"pp\":1,\"gp\":25,\"sp\":3,\"cp\":0}}")}
	_, price, _, _ := itemSystemSummary(system)
	if price != "1 pp, 25 gp, 3 sp" {
		t.Fatalf("price = %q", price)
	}
}

func TestFoundryEnrichersAreRenderedWithLinksAndFormatting(t *testing.T) {
	source := "<p>@Glyph[Action 1] (@Trait[Manipulate]{воздействие}) @UUID[Compendium.pf2e.actionspf2e.Item.KAVf7AmRnbCAHrkT].</p><p>@Damage[(6d8+20)[healing]]{6d8+20 ОЗ}</p>"
	got, refs := renderFoundryDescription(source, func(uuid string) (string, error) { return "Реагирующий удар", nil })
	for _, want := range []string{"◆ 1 действие", "*воздействие*", "__Реагирующий удар__", "**6d8+20 ОЗ**"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	if len(refs) != 1 || refs[0] != "Compendium.pf2e.actionspf2e.Item.KAVf7AmRnbCAHrkT" {
		t.Fatalf("refs %#v", refs)
	}
	if !strings.Contains(got, "\n") || strings.Contains(got, "\\n") {
		t.Fatalf("paragraph breaks were not rendered as real newlines: %q", got)
	}
}
func TestItemSystemMetadataFieldsExposeAbilityAndSpellData(t *testing.T) {
	system := map[string]json.RawMessage{"actions": []byte("{\"value\":2}"), "frequency": []byte("{\"value\":\"once per day\"}"), "requirements": []byte("{\"value\":\"shield in hand\"}"), "traditions": []byte("{\"value\":[\"arcane\",\"occult\"]}")}
	fields := itemSystemMetadataFields(system)
	joined := ""
	for _, field := range fields {
		joined += field.Name + " " + field.Value + "\n"
	}
	for _, want := range []string{"Действия 2", "Частота once per day", "Требования shield in hand", "Традиции arcane, occult"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %q", want, joined)
		}
	}
}

func itemFieldsText(fields []*discordgo.MessageEmbedField) string {
	var parts []string
	for _, field := range fields {
		parts = append(parts, field.Name+": "+field.Value)
	}
	return strings.Join(parts, "\n")
}

func TestItemWeaponFieldsShowHandsDamageRangeAndRunes(t *testing.T) {
	system := map[string]json.RawMessage{
		"usage":  []byte(`{"value":"held-in-two-hands"}`),
		"damage": []byte(`{"dice":1,"die":"d8","damageType":"slashing"}`),
		"range":  []byte(`30`),
		"runes":  []byte(`{"potency":1,"striking":2,"property":["flaming"]}`),
	}
	got := itemFieldsText(itemWeaponFields(system))
	for _, want := range []string{"Удержание: 2 руки", "Урон: 1d8 рубящий", "Шаг дистанции: 30 фт.", "руна мощи \\+1", "руна большого разящего", "flaming"} {
		if !strings.Contains(got, want) {
			t.Errorf("weapon fields %q missing %q", got, want)
		}
	}
}

func TestItemArmorFieldsReadPF2eNumericFieldsAndRunes(t *testing.T) {
	system := map[string]json.RawMessage{
		"category": []byte(`"light"`), "acBonus": []byte(`2`), "dexCap": []byte(`3`),
		"strength": []byte(`1`), "checkPenalty": []byte(`-1`),
		"runes": []byte(`{"potency":1,"resilient":1,"property":["shadow"]}`),
	}
	got := itemFieldsText(itemArmorFields(system))
	for _, want := range []string{"Тип брони: лёгкая", "Бонус к КД: +2", "Максимальный бонус Ловкости: +3", "Требуемая Сила: 1", "Штраф к навыкам: -1", "руна стойкости", "shadow"} {
		if !strings.Contains(got, want) {
			t.Errorf("armor fields %q missing %q", got, want)
		}
	}
}

func TestItemSpellFieldsUsePF2e87SpellSchema(t *testing.T) {
	system := map[string]json.RawMessage{"time": []byte(`{"value":"2"}`), "traits": []byte(`{"value":["concentrate","fire","manipulate"],"traditions":["arcane","primal"]}`), "damage": []byte(`{"0":{"formula":"6d6","type":"fire","kinds":["damage"]}}`), "defense": []byte(`{"save":{"basic":true,"statistic":"reflex"}}`), "range": []byte(`{"value":"500 футов"}`), "area": []byte(`{"type":"burst","value":20}`), "target": []byte(`{"value":""}`), "duration": []byte(`{"value":"","sustained":false}`)}
	got := itemFieldsText(itemSpellFields(system))
	for _, want := range []string{"Сотворение: ◆◆ 2 действия", "Традиции: арканная, природная", "Урон: 6d6 огнём", "Защита: Рефлекс (базовый спасбросок)", "Дистанция: 500 футов", "Область: 20\\-футовый взрыв"} {
		if !strings.Contains(got, want) {
			t.Errorf("spell fields %q missing %q", got, want)
		}
	}
	if strings.Contains(got, "concentrate") || strings.Contains(got, "fire,") {
		t.Errorf("spell traits leaked into traditions: %q", got)
	}
}

func TestItemSpellFieldsSupportNoTraditionsAndNoDefense(t *testing.T) {
	system := map[string]json.RawMessage{"time": []byte(`{"value":"1"}`), "traits": []byte(`{"value":["cantrip","concentrate","illusion","manipulate"],"traditions":[]}`), "damage": []byte(`{}`), "defense": []byte(`null`), "range": []byte(`{"value":"30 футов"}`)}
	got := itemFieldsText(itemSpellFields(system))
	if !strings.Contains(got, "Сотворение: ◆ 1 действие") || !strings.Contains(got, "Дистанция: 30 футов") {
		t.Fatalf("spell fields = %q", got)
	}
	if strings.Contains(got, "Традици") || strings.Contains(got, "Защита") || strings.Contains(got, "Урон") {
		t.Errorf("empty optional fields should be omitted: %q", got)
	}
}

func TestItemSpellFieldsShowSustainedDurationAndTarget(t *testing.T) {
	system := map[string]json.RawMessage{"time": []byte(`{"value":"1"}`), "traits": []byte(`{"traditions":[]}`), "damage": []byte(`{}`), "defense": []byte(`null`), "range": []byte(`{"value":"100 футов"}`), "target": []byte(`{"value":"ваш эйдолон"}`), "duration": []byte(`{"value":"1 раунд","sustained":true}`)}
	got := itemFieldsText(itemSpellFields(system))
	for _, want := range []string{"Цель: ваш эйдолон", "Длительность: 1 раунд \\(поддерживаемое\\)"} {
		if !strings.Contains(got, want) {
			t.Errorf("spell fields %q missing %q", got, want)
		}
	}
}

func TestItemSearchEmbedContinuesNumberingOnNextPage(t *testing.T) {
	items := make([]itemSearchEntry, 10)
	for i := range items {
		items[i] = itemSearchEntry{UUID: "Item.item", Name: "Предмет"}
	}
	embed := itemSearchEmbed("предмет", itemSearchResult{Page: 2, PageSize: 10, Items: items})
	if !strings.Contains(embed.Description, "11. **Предмет**") || !strings.Contains(embed.Description, "20. **Предмет**") {
		t.Fatalf("page two numbering is not continuous: %q", embed.Description)
	}
	if strings.Contains(embed.Description, "\n1. **Предмет**") {
		t.Fatalf("page two numbering restarted at one: %q", embed.Description)
	}
}

func TestItemGiveCardComponents(t *testing.T) {
	for _, uuid := range []string{"Compendium.pf2e-equipment-srd.Item.abc", "Item.worldItem"} {
		if got := itemGiveCardComponents(uuid, "equipment"); len(got) != 1 {
			t.Fatalf("equipment Item %q should expose grant action, got %#v", uuid, got)
		}
	}
	for _, tc := range []struct{ uuid, category string }{
		{"Actor.actor.Item.embedded", "equipment"},
		{"Compendium.pack.Item.spell", "ability"},
		{"Item.worldItem", "other"},
		{"", "equipment"},
		{"Compendium." + strings.Repeat("x", 100), "equipment"},
	} {
		if got := itemGiveCardComponents(tc.uuid, tc.category); len(got) != 0 {
			t.Fatalf("unsupported Item %+v exposed grant action: %#v", tc, got)
		}
	}
}

func TestOperationUUIDPatternForBot(t *testing.T) {
	if !operationUUIDPatternForBot("550e8400-e29b-41d4-a716-446655440000") {
		t.Fatal("valid UUID rejected")
	}
	if operationUUIDPatternForBot("not-a-uuid") {
		t.Fatal("invalid UUID accepted")
	}
}

func TestItemSearchComponentsTruncateButtonLabelsToDiscordLimit(t *testing.T) {
	longName := strings.Repeat("Очень длинное название предмета ", 8)
	components := itemSearchComponents(itemSearchResult{Items: []itemSearchEntry{
		{UUID: "Compendium.pack.Item.long", Name: longName},
	}}, "longkey")
	row, ok := components[0].(discordgo.ActionsRow)
	if !ok || len(row.Components) != 1 {
		t.Fatalf("components = %#v, want one action row with one button", components)
	}
	button, ok := row.Components[0].(discordgo.Button)
	if !ok {
		t.Fatalf("component = %#v, want button", row.Components[0])
	}
	if got := len([]rune(button.Label)); got > 80 {
		t.Fatalf("button label length = %d runes, Discord limit is 80", got)
	}
	if !strings.HasSuffix(button.Label, "…") {
		t.Fatalf("long button label should be visibly truncated: %q", button.Label)
	}
}

func TestInventorySelectorComponentsPaginateAllItems(t *testing.T) {
	items := make([]inventoryItemChoice, 26)
	for i := range items {
		items[i] = inventoryItemChoice{
			UUID: "Actor.source.Item.item-" + strconv.Itoa(i),
			Name: "Предмет " + strconv.Itoa(i),
			Type: "consumable", Category: "equipment",
		}
	}
	flow := &selectionFlow{inventoryItems: items, page: 0}
	first := inventorySelectorComponents("flowkey", flow)
	if len(first) != 2 {
		t.Fatalf("first page rows = %d, want selector and pagination rows", len(first))
	}
	row, ok := first[0].(discordgo.ActionsRow)
	if !ok || len(row.Components) != 1 {
		t.Fatalf("first page selector = %#v", first[0])
	}
	menu, ok := row.Components[0].(discordgo.SelectMenu)
	if !ok || len(menu.Options) != 25 || menu.Options[0].Value != items[0].UUID || menu.Options[24].Value != items[24].UUID {
		t.Fatalf("first page options = %#v", row.Components[0])
	}
	pages, ok := first[1].(discordgo.ActionsRow)
	if !ok || len(pages.Components) != 3 {
		t.Fatalf("pagination row = %#v", first[1])
	}
	previous := pages.Components[0].(discordgo.Button)
	next := pages.Components[2].(discordgo.Button)
	if !previous.Disabled || next.Disabled || next.CustomID != "fm-inventory-page:flowkey:1" {
		t.Fatalf("page navigation = previous %+v, next %+v", previous, next)
	}

	flow.page = 1
	second := inventorySelectorComponents("flowkey", flow)
	secondRow := second[0].(discordgo.ActionsRow)
	secondMenu := secondRow.Components[0].(discordgo.SelectMenu)
	if len(secondMenu.Options) != 1 || secondMenu.Options[0].Value != items[25].UUID {
		t.Fatalf("second page options = %#v", secondMenu.Options)
	}
}
