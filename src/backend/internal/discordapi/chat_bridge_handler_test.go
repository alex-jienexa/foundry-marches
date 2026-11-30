package discordapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testPublicChatSender struct {
	calls int
}

func (s *testPublicChatSender) SendPublicMessage(_ context.Context, _ string) (string, error) {
	s.calls++
	return "foundry-message-id", nil
}

func TestDiscordChatBridgeRejectsMessagesOutsideConfiguredGuildAndChannel(t *testing.T) {
	sender := &testPublicChatSender{}
	h := &Handler{guildID: "12345678901234567", chatChannelID: "22345678901234567", chatSender: sender}
	tests := []struct {
		name string
		body string
	}{
		{name: "wrong guild", body: `{"guild_id":"99999999999999999","channel_id":"22345678901234567","discord_user_id":"32345678901234567","username":"Player","message_id":"42345678901234567","content":"hello"}`},
		{name: "wrong channel", body: `{"guild_id":"12345678901234567","channel_id":"99999999999999999","discord_user_id":"32345678901234567","username":"Player","message_id":"42345678901234567","content":"hello"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, ChatMessagePath, strings.NewReader(test.body))
			rec := httptest.NewRecorder()
			h.forwardDiscordChatMessage(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
			}
		})
	}
	if sender.calls != 0 {
		t.Fatalf("sender calls = %d, want 0 for rejected channels", sender.calls)
	}
}

func TestDiscordChatBridgeRequiresConfiguration(t *testing.T) {
	h := &Handler{}
	req := httptest.NewRequest(http.MethodPost, ChatMessagePath, strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.forwardDiscordChatMessage(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503: %s", rec.Code, rec.Body.String())
	}
}
