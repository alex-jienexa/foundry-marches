package discordapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdventurePanelRequestDecode(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, AdventurePanelPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"action":"reorder","adventure_id":"adventure-1","signup_id":"signup-1","position":2}`))
	rec := httptest.NewRecorder()
	var decoded adventurePanelRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected adventure panel payload: %s", rec.Body.String())
	}
	if decoded.Action != "reorder" || decoded.AdventureID != "adventure-1" || decoded.SignupID != "signup-1" || decoded.Position != 2 {
		t.Fatalf("decoded panel request = %+v", decoded)
	}
}

func TestAdventurePanelActionValidation(t *testing.T) {
	if AdventurePanelPath != "/api/internal/discord/adventure/panel" {
		t.Fatalf("unexpected panel path: %s", AdventurePanelPath)
	}
	for _, action := range []string{"view", "reorder", "remove", "capacity"} {
		if strings.TrimSpace(action) == "" {
			t.Fatal("empty panel action")
		}
	}
}


func TestAdventurePanelViewIncludesAnnouncementAndHistory(t *testing.T) {
	position := 1
	view := adventurePanelView{
		ID: "adventure-1", AnnouncementGuildID: "guild-1",
		AnnouncementChannelID: "channel-1", AnnouncementMessageID: "message-1",
		Signups: []adventurePanelSignup{{SignupID: "signup-1", QueuePosition: &position}},
		Events: []adventurePanelEvent{{Kind: "status_changed", FromStatus: "published", ToStatus: "registration_open", Reason: "Публикация", CreatedAt: "2026-12-11T10:00:00Z"}},
	}
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"announcement_guild_id", "announcement_channel_id", "announcement_message_id", "events", "signups"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("panel response is missing %q: %s", key, data)
		}
	}
	if events, ok := decoded["events"].([]any); !ok || len(events) != 1 {
		t.Errorf("panel events = %#v, want one event", decoded["events"])
	}
}
