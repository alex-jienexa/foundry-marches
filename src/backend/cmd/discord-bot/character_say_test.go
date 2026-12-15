package main

import (
	"encoding/json"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestCharacterSayCommandUsesAutocompleteAndRequiredMessage(t *testing.T) {
	command := characterSayCommand()
	if command.Name != "character-say" || len(command.Options) != 2 {
		t.Fatalf("unexpected command definition: %#v", command)
	}
	if command.Options[0].Name != "message" || !command.Options[0].Required || command.Options[0].MaxLength != 2000 {
		t.Fatalf("message option must be required and limited to 2000 characters: %#v", command.Options[0])
	}
	if command.Options[1].Name != "character" || !command.Options[1].Autocomplete || command.Options[1].Required {
		t.Fatalf("character option must be optional autocomplete: %#v", command.Options[1])
	}
}

func TestSayCommandIsAliasWithTheSameOptionalCharacterFlow(t *testing.T) {
	command := sayCommand()
	if command.Name != "say" || len(command.Options) != 2 || command.Options[0].Name != "message" || !command.Options[0].Required {
		t.Fatalf("unexpected /say command definition: %#v", command)
	}
	if command.Options[1].Name != "character" || command.Options[1].Required || !command.Options[1].Autocomplete {
		t.Fatalf("/say must keep message required: %#v", command.Options)
	}
}

func TestSoleRoleplayActorOnlyAutoSelectsExactlyOne(t *testing.T) {
	tests := []struct {
		name   string
		actors []roleplayActor
		want   string
		ok     bool
	}{
		{name: "none", actors: nil, ok: false},
		{name: "one", actors: []roleplayActor{{ActorUUID: "Actor.one", Name: "Андрей"}}, want: "Actor.one", ok: true},
		{name: "multiple", actors: []roleplayActor{{ActorUUID: "Actor.one"}, {ActorUUID: "Actor.two"}}, ok: false},
		{name: "one without UUID", actors: []roleplayActor{{Name: "Broken"}}, ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := soleRoleplayActor(test.actors)
			if ok != test.ok || (ok && got.ActorUUID != test.want) {
				t.Fatalf("soleRoleplayActor() = (%+v, %v), want UUID %q and ok=%v", got, ok, test.want, test.ok)
			}
		})
	}
}

func TestRoleplayAvatarURL(t *testing.T) {
	b := &bot{foundryPublicBaseURL: "https://foundry.example.test"}
	tests := []struct {
		name, input, want string
	}{
		{name: "absolute https", input: "https://cdn.example.test/token.webp", want: "https://cdn.example.test/token.webp"},
		{name: "root relative", input: "/uploads/token.webp", want: "https://foundry.example.test/uploads/token.webp"},
		{name: "relative", input: "uploads/token.webp", want: "https://foundry.example.test/uploads/token.webp"},
		{name: "unsafe scheme", input: "javascript:alert(1)", want: ""},
		{name: "empty", input: "", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := b.roleplayAvatarURL(test.input); got != test.want {
				t.Fatalf("roleplayAvatarURL(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestCharacterSayCommandOptionTypes(t *testing.T) {
	command := characterSayCommand()
	if command.Options[0].Type != discordgo.ApplicationCommandOptionString || command.Options[1].Type != discordgo.ApplicationCommandOptionString {
		t.Fatal("character and message options must be strings")
	}
}

func TestValidateRoleplayChannelConfig(t *testing.T) {
	tests := []struct {
		name, roleplay, chat, admin string
		wantError                   bool
	}{
		{name: "disabled", wantError: false},
		{name: "dedicated", roleplay: "roleplay", chat: "chat", admin: "admin", wantError: false},
		{name: "same as chat", roleplay: "chat", chat: "chat", admin: "admin", wantError: true},
		{name: "same as admin", roleplay: "admin", chat: "chat", admin: "admin", wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateRoleplayChannelConfig(test.roleplay, test.chat, test.admin)
			if (err != nil) != test.wantError {
				t.Fatalf("validateRoleplayChannelConfig() error = %v, wantError %t", err, test.wantError)
			}
		})
	}
}

func TestRoleplaySpeakerOptionsPutMasterFirstForGM(t *testing.T) {
	options := roleplaySpeakerOptions([]roleplayActor{{ActorUUID: "Actor.pc", Name: "Персонаж"}, {ActorUUID: "Actor.npc", Name: "NPC", Status: "npc"}}, true)
	if len(options) != 3 {
		t.Fatalf("got %d options, want Master plus two Actors", len(options))
	}
	if options[0].Label != "Мастер" || options[0].Value != masterRoleplaySpeakerValue {
		t.Fatalf("first option must be Master: %#v", options[0])
	}
	if options[1].Value != "Actor.pc" || options[2].Value != "Actor.npc" {
		t.Fatalf("Actor order changed: %#v", options)
	}
}

func TestRoleplaySpeakerOptionsDoNotExposeMasterToPlayers(t *testing.T) {
	options := roleplaySpeakerOptions([]roleplayActor{{ActorUUID: "Actor.pc", Name: "Персонаж"}}, false)
	if len(options) != 1 || options[0].Value != "Actor.pc" {
		t.Fatalf("player options must contain only owned Actors: %#v", options)
	}
}

func TestRoleplayMasterAvatarUsesBotUserAvatar(t *testing.T) {
	user := &discordgo.User{ID: "123456789012345678", Avatar: "0123456789abcdef0123456789abcdef"}
	if got, want := roleplayMasterAvatarURL(user), user.AvatarURL("256"); got != want || got == "" {
		t.Fatalf("roleplayMasterAvatarURL() = %q, want bot avatar %q", got, want)
	}
	if got := roleplayMasterAvatarURL(nil); got != "" {
		t.Fatalf("nil bot user should produce empty avatar URL, got %q", got)
	}
}

func TestRoleplayRosterDecodesGMCapability(t *testing.T) {
	var roster roleplayActorList
	if err := json.Unmarshal([]byte(`{"actors":[],"can_manage":true}`), &roster); err != nil {
		t.Fatal(err)
	}
	if !roster.CanManage {
		t.Fatal("can_manage must be decoded from Backend roster")
	}
}

func TestGMMustChooseBetweenMasterAndSingleActor(t *testing.T) {
	actors := []roleplayActor{{ActorUUID: "Actor.one", Name: "Андрей"}}
	if _, ok := autoSelectRoleplayActor(actors, true); ok {
		t.Fatal("GM must choose between Master and the only Actor")
	}
	if actor, ok := autoSelectRoleplayActor(actors, false); !ok || actor.ActorUUID != "Actor.one" {
		t.Fatalf("player single-Actor auto-selection failed: %+v, %v", actor, ok)
	}
}
