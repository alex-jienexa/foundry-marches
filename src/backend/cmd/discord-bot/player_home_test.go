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
