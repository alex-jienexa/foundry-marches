package main

import (
	"strings"
	"testing"
)

func TestHelpEmbedShowsRegistrationAndSelfConnectGuidance(t *testing.T) {
	embed := helpEmbed(helpStatus{})
	if embed.Title == "" || len(embed.Fields) < 3 {
		t.Fatalf("unexpected unregistered help embed: %+v", embed)
	}
	if !strings.Contains(embed.Fields[0].Value, "/register") {
		t.Fatalf("registration guidance missing: %+v", embed.Fields)
	}
	if !strings.Contains(embed.Fields[2].Value, "/character-connect") {
		t.Fatalf("self-connect guidance missing: %+v", embed.Fields)
	}
}

func TestHelpEmbedShowsSelfConnectAndSlotGuidanceForRegisteredUnlinkedUser(t *testing.T) {
	embed := helpEmbed(helpStatus{Registered: true})
	if len(embed.Fields) < 3 || !strings.Contains(embed.Fields[0].Value, "/character-connect") {
		t.Fatalf("unexpected registered/unlinked help embed: %+v", embed)
	}
	if !strings.Contains(embed.Fields[1].Value, "двух") {
		t.Fatalf("missing two-slot guidance: %+v", embed.Fields)
	}
	if !strings.Contains(embed.Description, "не привязан") {
		t.Fatalf("missing unlinked state: %q", embed.Description)
	}
}

func TestHelpEmbedShowsRosterAndCharacterCommandsForLinkedUser(t *testing.T) {
	embed := helpEmbed(helpStatus{Registered: true, Linked: true})
	if len(embed.Fields) < 2 {
		t.Fatalf("unexpected linked help embed: %+v", embed)
	}
	if !strings.Contains(embed.Fields[0].Value, "/my-characters") {
		t.Fatalf("roster command missing: %+v", embed.Fields)
	}
	for _, command := range []string{"/my-character", "/say", "/character-connect", "/character name:", "/character-inventory", "/character-spells", "/item-search"} {
		if !strings.Contains(embed.Fields[1].Value, command) {
			t.Errorf("help command list missing %q: %q", command, embed.Fields[1].Value)
		}
	}
}

func TestHelpEmbedFormatsAdventureCommandsAsInlineCode(t *testing.T) {
	embed := helpEmbed(helpStatus{Registered: true, Linked: true})
	for _, field := range embed.Fields {
		if field.Name != "Приключения" {
			continue
		}
		for _, command := range []string{
			"/adventures", "/adventure-apply", "/adventure-mine",
			"/adventure-withdraw", "/adventure-offer",
		} {
			if !strings.Contains(field.Value, "`"+command+"`") {
				t.Errorf("adventure help command %q is not formatted: %q", command, field.Value)
			}
		}
		return
	}
	t.Fatal("adventure help section is missing")
}

func TestHelpEmbedShowsPlayerHomeAndNotificationCommands(t *testing.T) {
	embed := helpEmbed(helpStatus{Registered: true, Linked: true})
	joined := ""
	for _, field := range embed.Fields {
		joined += field.Name + " " + field.Value + "\n"
	}
	for _, command := range []string{"/me", "/notifications", "/say"} {
		if !strings.Contains(joined, command) {
			t.Errorf("help is missing %q", command)
		}
	}
}
