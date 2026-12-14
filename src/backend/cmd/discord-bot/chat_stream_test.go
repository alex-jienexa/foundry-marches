package main

import (
	"testing"
)

func boolPointer(value bool) *bool { return &value }

func TestFoundryChatEventVisibilityIsFailClosed(t *testing.T) {
	b := &bot{headlessUserID: "puffy-user", chatWriteUserID: "relay-service-user"}
	public := foundryChatEvent{
		ID: "message-1", Type: "base", IsRoll: boolPointer(false), Blind: boolPointer(false), Whisper: []string{},
		Author: struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}{ID: "player-user", Name: "Player"},
	}
	if !b.isPublicFoundryChatEvent(public) {
		t.Fatal("ordinary public text event was rejected")
	}
	withoutBlind := public
	withoutBlind.Blind = nil
	if !b.isPublicFoundryChatEvent(withoutBlind) {
		t.Fatal("public event without the undocumented blind field was rejected")
	}
	tests := []struct {
		name   string
		mutate func(*foundryChatEvent)
	}{
		{name: "unknown type", mutate: func(m *foundryChatEvent) { m.Type = "" }},
		{name: "unknown roll flag", mutate: func(m *foundryChatEvent) { m.IsRoll = nil }},
		{name: "roll", mutate: func(m *foundryChatEvent) { m.IsRoll = boolPointer(true) }},
		{name: "missing whisper metadata", mutate: func(m *foundryChatEvent) { m.Whisper = nil }},
		{name: "whisper", mutate: func(m *foundryChatEvent) { m.Whisper = []string{"recipient"} }},
		{name: "blind", mutate: func(m *foundryChatEvent) { m.Blind = boolPointer(true) }},
		{name: "missing author", mutate: func(m *foundryChatEvent) { m.Author.ID = "" }},
		{name: "headless echo", mutate: func(m *foundryChatEvent) { m.Author.ID = "puffy-user" }},
		{name: "Discord bridge echo", mutate: func(m *foundryChatEvent) { m.Author.ID = "relay-service-user" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := public
			event.Whisper = append([]string{}, public.Whisper...)
			test.mutate(&event)
			if b.isPublicFoundryChatEvent(event) {
				t.Fatal("private, unknown, roll or bridge-originated event was accepted")
			}
		})
	}
}

func TestFoundryChatTextStripsHTMLAndRejectsItemCards(t *testing.T) {
	got, ok := foundryChatText("<p>Hello <strong>world</strong></p><p>Second line &amp; text</p>")
	if !ok || got != "Hello world\nSecond line & text" {
		t.Fatalf("foundryChatText() = %q, %v", got, ok)
	}
	for _, content := range []string{
		`<a data-uuid="Compendium.pf2e.feats.Item.foo">Feat</a>`,
		`@UUID[Compendium.pf2e.spells.Item.foo]{Spell}`,
		`<section class="item-card">Item</section>`,
	} {
		if _, ok := foundryChatText(content); ok {
			t.Errorf("foundryChatText accepted item card content %q", content)
		}
	}
}

func TestEscapeDiscordMarkdownPreventsLinksAndBlockFormatting(t *testing.T) {
	input := "[external](https://example.invalid) > heading\n# title\n- list + item"
	got := escapeDiscordMarkdown(input)
	want := "\\[external\\]\\(https://example.invalid\\) \\> heading\n\\# title\n\\- list \\+ item"
	if got != want {
		t.Fatalf("escapeDiscordMarkdown() = %q, want %q", got, want)
	}
}
