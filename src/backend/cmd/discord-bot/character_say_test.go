package main

import (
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
