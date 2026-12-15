package main

import (
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestPlayerHomeEmbedCoversUnregisteredAndPartialStates(t *testing.T) {
	unregistered := playerHomeEmbed(playerHomeResult{Status: "unregistered"})
	if !strings.Contains(unregistered.Description, "/register") {
		t.Fatalf("unregistered next step missing: %q", unregistered.Description)
	}
	partial := playerHomeEmbed(playerHomeResult{
		Status: "partial", ActiveSlots: 1, MaxActiveSlots: 2, RemainingSlots: 1,
		Characters:    []playerHomeCharacter{{Name: "Андрей", Level: 4, Status: "active"}},
		SectionErrors: []string{"notifications"},
	})
	if len(partial.Fields) < 3 || !strings.Contains(partial.Fields[0].Value, "1/2") ||
		!strings.Contains(partial.Fields[1].Value, "Андрей") ||
		!strings.Contains(partial.Footer.Text, "notifications") {
		t.Fatalf("partial home projection missing expected data: %+v", partial)
	}
}

func TestNotificationsEmbedAndComponents(t *testing.T) {
	adventureID := "11111111-1111-4111-8111-111111111111"
	signupID := "33333333-3333-4333-8333-333333333333"
	result := userNotificationsResult{
		Total: 5, UnreadCount: 2, Page: 1, PageSize: 4, Filter: "all",
		Notifications: []userNotification{
			{ID: "22222222-2222-4222-8222-222222222222", EventKind: "adventure.signup.offered",
				AdventureID: &adventureID, SignupID: &signupID, AdventureTitle: "Тёмный лес", NeedsAction: true},
			{ID: "44444444-4444-4444-8444-444444444444", EventKind: "adventure.lifecycle.notification",
				AdventureID: &adventureID, AdventureTitle: "Тёмный лес"},
		},
	}
	embed := notificationsEmbed(result)
	if !strings.Contains(embed.Description, "Непрочитанных") || len(embed.Fields) == 0 {
		t.Fatalf("notification summary is incomplete: %+v", embed)
	}
	components := notificationComponents(result)
	if len(components) != 3 {
		t.Fatalf("got %d component rows, want two notification rows and pagination", len(components))
	}
	seen := map[string]struct{}{}
	for _, component := range components {
		row, ok := component.(discordgo.ActionsRow)
		if !ok {
			t.Fatalf("unexpected component row type %T", component)
		}
		for _, child := range row.Components {
			button, ok := child.(discordgo.Button)
			if !ok {
				continue
			}
			if _, exists := seen[button.CustomID]; exists {
				t.Fatalf("duplicate Discord custom_id %q", button.CustomID)
			}
			seen[button.CustomID] = struct{}{}
		}
	}
}

func TestAdventureCatalogNavigationPreservesCharacterCardContext(t *testing.T) {
	const key = "opaque-flow-key"
	for _, test := range []struct {
		name, id, prefix string
	}{
		{name: "select", id: adventureCatalogSelectID(2, key), prefix: "fm-home-adventure-select"},
		{name: "page", id: adventureCatalogPageID(3, key), prefix: "fm-home-adventures-page"},
		{name: "refresh", id: adventureCatalogRefreshID(1, key), prefix: "fm-home-adventures-refresh"},
	} {
		t.Run(test.name, func(t *testing.T) {
			page, gotKey, ok := parseAdventureCatalogID(test.id, test.prefix)
			if !ok || page == 0 || gotKey != key {
				t.Fatalf("parseAdventureCatalogID(%q) = (%d, %q, %t)", test.id, page, gotKey, ok)
			}
		})
	}
}

func TestCharacterCardReturnComponentsUseOpaqueFlowKey(t *testing.T) {
	components := characterCardReturnComponents("opaque-flow-key")
	if len(components) != 1 {
		t.Fatalf("return components rows = %d, want 1", len(components))
	}
	row := components[0].(discordgo.ActionsRow)
	if len(row.Components) != 2 {
		t.Fatalf("return buttons = %d, want 2", len(row.Components))
	}
	back := row.Components[0].(discordgo.Button)
	if back.CustomID != "fm-detail:opaque-flow-key:overview" || back.Label != "К персонажу" {
		t.Fatalf("unexpected character return action: %+v", back)
	}
}
