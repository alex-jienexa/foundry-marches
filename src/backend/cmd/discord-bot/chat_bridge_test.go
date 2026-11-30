package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestHandleChatMessageForwardsOnlyHumanMessagesFromConfiguredChannel(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Path != ChatMessagePath {
			t.Errorf("path = %q, want %q", r.URL.Path, ChatMessagePath)
		}
		if r.Header.Get("Authorization") != "Bearer service-token" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		var payload discordChatMessagePayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.GuildID != "12345678901234567" || payload.ChannelID != "22345678901234567" ||
			payload.DiscordUserID != "32345678901234567" || payload.Username != "Nickname" ||
			payload.MessageID != "42345678901234567" || payload.Content != "Hello Foundry" {
			t.Errorf("payload = %+v", payload)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	b := &bot{
		apiURL: server.URL, apiToken: "service-token",
		guildID: "12345678901234567", chatChannelID: "22345678901234567",
		client: server.Client(),
	}
	makeEvent := func(channel string, botAuthor bool, webhook string, messageType discordgo.MessageType) *discordgo.MessageCreate {
		return &discordgo.MessageCreate{Message: &discordgo.Message{
			ID: "42345678901234567", GuildID: "12345678901234567", ChannelID: channel,
			Content: "Hello Foundry", Type: messageType, WebhookID: webhook,
			Author: &discordgo.User{ID: "32345678901234567", Username: "fallback", GlobalName: "Global", Bot: botAuthor},
			Member: &discordgo.Member{Nick: "Nickname"},
		}}
	}

	b.handleChatMessage(nil, makeEvent("other-channel", false, "", discordgo.MessageTypeDefault))
	b.handleChatMessage(nil, makeEvent("22345678901234567", true, "", discordgo.MessageTypeDefault))
	b.handleChatMessage(nil, makeEvent("22345678901234567", false, "webhook", discordgo.MessageTypeDefault))
	if requests != 0 {
		t.Fatalf("ignored events produced %d backend requests, want 0", requests)
	}

	b.handleChatMessage(nil, makeEvent("22345678901234567", false, "", discordgo.MessageTypeDefault))
	b.handleChatMessage(nil, makeEvent("22345678901234567", false, "", discordgo.MessageTypeReply))
	if requests != 2 {
		t.Fatalf("valid message and reply produced %d backend requests, want 2", requests)
	}
}

func TestHandleChatMessageIgnoresEmptyAndUnconfiguredMessages(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
	}))
	defer server.Close()
	b := &bot{apiURL: server.URL, apiToken: "service-token", guildID: "guild", client: server.Client()}
	b.handleChatMessage(nil, &discordgo.MessageCreate{Message: &discordgo.Message{Content: "hello"}})
	if requests != 0 {
		t.Fatalf("unconfigured bridge produced %d requests, want 0", requests)
	}
}
