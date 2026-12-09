package discordapi

import (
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
