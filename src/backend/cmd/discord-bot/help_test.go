package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func helpText(embed *discordgo.MessageEmbed) string {
	var parts []string
	if embed.Description != "" {
		parts = append(parts, embed.Description)
	}
	for _, field := range embed.Fields {
		parts = append(parts, field.Name, field.Value)
	}
	return strings.Join(parts, "\n")
}

func TestHelpEmbedShowsRegistrationPathForUnregisteredUser(t *testing.T) {
	embed := helpEmbed(helpStatus{})
	text := helpText(embed)
	for _, expected := range []string{"/register", "/character-connect", "/me"} {
		if !strings.Contains(text, expected) {
			t.Errorf("unregistered help is missing %q: %s", expected, text)
		}
	}
}

func TestHelpEmbedShowsNextStepsForRegisteredUnlinkedUser(t *testing.T) {
	embed := helpEmbed(helpStatus{Registered: true})
	text := helpText(embed)
	for _, expected := range []string{"/character-connect", "/me", "/notifications", "двух активных персонажей"} {
		if !strings.Contains(text, expected) {
			t.Errorf("registered/unlinked help is missing %q: %s", expected, text)
		}
	}
	if strings.Contains(text, "/adventure-apply") || strings.Contains(text, "/say") {
		t.Fatalf("unlinked user is shown character-dependent actions: %s", text)
	}
}

func TestHelpEmbedShowsPlayerScenariosWithoutGMCommands(t *testing.T) {
	embed := helpEmbed(helpStatus{Registered: true, Linked: true})
	text := helpText(embed)
	for _, expected := range []string{
		"/me", "/my-characters", "/my-character", "/say",
		"/character-inventory", "/character-spells", "/adventures",
		"/adventure-info", "/adventure-apply", "/adventure-mine",
		"/adventure-withdraw", "/adventure-offer", "/notifications", "/calendar",
	} {
		if !strings.Contains(text, "`"+expected+"`") {
			t.Errorf("player help is missing formatted command %q: %s", expected, text)
		}
	}
	for _, forbidden := range []string{"/adventure-create", "/adventure-manage", "/foundry-sync", "/character-link"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("player help exposes GM command %q: %s", forbidden, text)
		}
	}
	if !strings.Contains(text, "последней синхронизации") {
		t.Fatalf("help must explain that character data is a Foundry snapshot: %s", text)
	}
}

func TestHelpEmbedShowsGMWorkflowOnlyWithManagePermission(t *testing.T) {
	player := helpText(helpEmbed(helpStatus{Registered: true, Linked: true}))
	gm := helpText(helpEmbed(helpStatus{Registered: true, Linked: true, CanManage: true}))
	for _, command := range []string{"/adventure-create", "/adventure-panel", "/adventure-edit", "/adventure-manage", "/adventure-announce", "/adventure-reserve", "/character-link", "/character-npc", "/character-restore", "/calendar-edit", "/calendar-set", "/foundry-sync"} {
		if !strings.Contains(gm, "`"+command+"`") {
			t.Errorf("GM help is missing %q: %s", command, gm)
		}
		if strings.Contains(player, command) {
			t.Errorf("player help exposes GM command %q", command)
		}
	}
	if strings.Contains(gm, "/item-give") || strings.Contains(gm, "/adventure-rewards") || strings.Contains(gm, "/item-deal") {
		t.Fatalf("GM help advertises unfinished item/deal/reward workflows: %s", gm)
	}
}

func TestHelpStatusDecodesBackendGMCapability(t *testing.T) {
	var status helpStatus
	if err := json.Unmarshal([]byte(`{"registered":true,"linked":true,"can_manage":true}`), &status); err != nil {
		t.Fatal(err)
	}
	if !status.CanManage {
		t.Fatal("can_manage must be decoded from Backend help status")
	}
}

func TestHelpHidesRoleplayWhenDedicatedChannelIsDisabled(t *testing.T) {
	for _, status := range []helpStatus{
		{Registered: true, Linked: true},
		{Registered: true, Linked: true, CanManage: true},
	} {
		text := helpText(helpEmbed(status, false))
		if strings.Contains(text, "/say") {
			t.Fatalf("roleplay command must be hidden when the channel is not configured: %s", text)
		}
	}
}
