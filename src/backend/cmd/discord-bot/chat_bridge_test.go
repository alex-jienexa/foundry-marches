package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestConsumeFoundryChatStreamRequestsUserScopedMode(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.Path != "/chat/subscribe" {
			t.Errorf("request = %s %s, want GET /chat/subscribe", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("clientId") != "client-123" {
			t.Errorf("clientId = %q", r.URL.Query().Get("clientId"))
		}
		if r.URL.Query().Get("userId") != "service-user-456" {
			t.Errorf("userId = %q", r.URL.Query().Get("userId"))
		}
		if r.URL.Query().Has("publicOnly") {
			t.Errorf("publicOnly is not a Relay 4.0 parameter; query = %q", r.URL.RawQuery)
		}
		if r.Header.Get("x-api-key") != "scoped-chat-subscribe-key" {
			t.Errorf("x-api-key = %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("Accept") != "text/event-stream" {
			t.Errorf("Accept = %q", r.Header.Get("Accept"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(": connected\n\n"))
	}))
	defer server.Close()

	b := &bot{
		relayBaseURL: server.URL, relayClientID: "client-123",
		relayChatReadAPIKey: "scoped-chat-subscribe-key",
		relayChatReadUserID: "service-user-456",
	}
	err := b.consumeFoundryChatStream(context.Background(), nil, make(map[string]struct{}), &[]string{})
	if err == nil || !strings.Contains(err.Error(), "stream closed") {
		t.Fatalf("consumeFoundryChatStream error = %v, want closed-stream sentinel", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestDecodeFoundryChatEventUnwrapsRelayCreateEnvelope(t *testing.T) {
	raw := []byte(`{
		"type": "chat",
		"data": {
			"eventType": "create",
			"data": {
				"id": "message-123",
				"type": "base",
				"content": "<p>Hello from Foundry</p>",
				"author": {"id": "player-1", "name": "Player"},
				"isRoll": false,
				"whisper": []
			}
		}
	}`)
	message, err := decodeFoundryChatEvent(raw)
	if err != nil {
		t.Fatalf("decodeFoundryChatEvent() error = %v", err)
	}
	if message.ID != "message-123" || message.Type != "base" ||
		message.Content != "<p>Hello from Foundry</p>" ||
		message.Author.ID != "player-1" || message.Author.Name != "Player" ||
		message.IsRoll == nil || *message.IsRoll || message.Whisper == nil || len(message.Whisper) != 0 {
		t.Fatalf("decoded message = %+v", message)
	}
	if reason := foundryChatEventRejectionReason(&bot{}, message); reason != "" {
		t.Fatalf("public message rejected after envelope decoding: %s", reason)
	}
}

func TestDecodeFoundryChatEventRejectsUnexpectedEnvelope(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "wrong event type", raw: `{"data":{"eventType":"update","data":{"id":"message-1"}}}`},
		{name: "missing message", raw: `{"data":{"eventType":"create","data":null}}`},
		{name: "missing envelope", raw: `{"id":"message-1","type":"base"}`},
		{name: "malformed JSON", raw: `{"data":`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := decodeFoundryChatEvent([]byte(test.raw)); err == nil {
				t.Fatal("decodeFoundryChatEvent() unexpectedly succeeded")
			}
		})
	}
}

func TestPublicFoundryChatEventRequiresExplicitPublicMetadata(t *testing.T) {
	falseValue := false
	trueValue := true
	base := foundryChatEvent{
		ID: "message-1", Type: "base", Content: "Hello",
		Author: struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}{ID: "player-1", Name: "Player"},
		Whisper: []string{},
		IsRoll:  &falseValue,
		Blind:   &falseValue,
	}
	b := &bot{headlessUserID: "puffy-user"}
	if !b.isPublicFoundryChatEvent(base) {
		t.Fatal("explicit public base text message should pass")
	}
	// Relay 4.0 documented ChatMessage/SSE payload does not include `blind`
	// for ordinary messages. The non-GM scoped subscription provides the
	// visibility boundary; an explicit blind=true value is still rejected.
	withoutBlind := base
	withoutBlind.Blind = nil
	if !b.isPublicFoundryChatEvent(withoutBlind) {
		t.Fatal("public base text message without the undocumented blind field should pass")
	}

	tests := []struct {
		name   string
		mutate func(*foundryChatEvent)
	}{
		{name: "missing whisper", mutate: func(m *foundryChatEvent) { m.Whisper = nil }},
		{name: "whisper recipient", mutate: func(m *foundryChatEvent) { m.Whisper = []string{"gm-user"} }},
		{name: "missing roll marker", mutate: func(m *foundryChatEvent) { m.IsRoll = nil }},
		{name: "roll", mutate: func(m *foundryChatEvent) { m.IsRoll = &trueValue }},
		{name: "blind", mutate: func(m *foundryChatEvent) { m.Blind = &trueValue }},
		{name: "non-base type", mutate: func(m *foundryChatEvent) { m.Type = "ic" }},
		{name: "missing author", mutate: func(m *foundryChatEvent) { m.Author.ID = "" }},
		{name: "headless echo", mutate: func(m *foundryChatEvent) { m.Author.ID = "puffy-user" }},
		{name: "missing ID", mutate: func(m *foundryChatEvent) { m.ID = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message := base
			message.Whisper = append([]string(nil), base.Whisper...)
			tt.mutate(&message)
			if b.isPublicFoundryChatEvent(message) {
				t.Fatal("unsafe or incomplete event was accepted")
			}
		})
	}
}

func TestValidateRelayChatReadConfigRequiresCompleteUserScopedCredentials(t *testing.T) {
	tests := []struct {
		name                                                        string
		apiKey, userID, headlessUserID, relayBaseURL, relayClientID string
		wantErr                                                     bool
	}{
		{
			name:   "scoped integration reader distinct from headless",
			apiKey: "read-key", userID: "service-user", headlessUserID: "puffy-user",
			relayBaseURL: "https://relay.example.test", relayClientID: "client-1",
		},
		{
			name:   "non-GM reader may also be the Headless user",
			apiKey: "read-key", userID: "puffy-user", headlessUserID: "puffy-user",
			relayBaseURL: "https://relay.example.test", relayClientID: "client-1",
		},
		{
			name: "all reader settings omitted",
		},
		{
			name:           "write-only bridge may set Headless identity without read key",
			headlessUserID: "puffy-user",
		},
		{
			name:   "partial reader settings rejected",
			apiKey: "read-key", userID: "service-user", wantErr: true,
		},
		{
			name:   "missing Relay client rejected",
			apiKey: "read-key", userID: "service-user", headlessUserID: "puffy-user",
			relayBaseURL: "https://relay.example.test", wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRelayChatReadConfig(tt.apiKey, tt.userID, tt.headlessUserID, tt.relayBaseURL, tt.relayClientID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateRelayChatReadConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateRelayChatReadChannelConfigRequiresChannel(t *testing.T) {
	if err := validateRelayChatReadChannelConfig("", "read-key"); err == nil {
		t.Fatal("read key without a Discord channel should be rejected")
	}
	if err := validateRelayChatReadChannelConfig("channel", "read-key"); err != nil {
		t.Fatalf("complete read configuration rejected: %v", err)
	}
	if err := validateRelayChatReadChannelConfig("channel", ""); err != nil {
		t.Fatalf("write-only bridge configuration rejected: %v", err)
	}
}

func TestValidateRelayChatWriteConfigRequiresChannel(t *testing.T) {
	if err := validateRelayChatWriteConfig("", "service-user", "puffy-user"); err == nil {
		t.Fatal("write user without a Discord channel should be rejected")
	}
	if err := validateRelayChatWriteConfig("channel", "service-user", "puffy-user"); err != nil {
		t.Fatalf("complete write configuration rejected: %v", err)
	}
	if err := validateRelayChatWriteConfig("channel", "", "puffy-user"); err != nil {
		t.Fatalf("read-only bridge configuration rejected: %v", err)
	}
	if err := validateRelayChatWriteConfig("channel", "puffy-user", "puffy-user"); err != nil {
		t.Fatalf("Headless user may also be the non-GM write user: %v", err)
	}
}
