package main

import (
	"strings"
	"testing"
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
		},
	}
	embed := notificationsEmbed(result)
	if !strings.Contains(embed.Description, "Непрочитанных") || len(embed.Fields) == 0 {
		t.Fatalf("notification summary is incomplete: %+v", embed)
	}
	components := notificationComponents(result)
	if len(components) != 2 {
		t.Fatalf("got %d component rows, want notification actions and pagination", len(components))
	}
}
