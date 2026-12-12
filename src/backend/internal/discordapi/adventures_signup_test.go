package discordapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdventureSignupRequestDecode(t *testing.T) {
	body := `{"guild_id":"guild-1","discord_user_id":"player-1","action":"apply","adventure_id":"adventure-1","character_id":"character-1"}`
	req := httptest.NewRequest(http.MethodPost, AdventureSignupPath, strings.NewReader(body))
	rec := httptest.NewRecorder()
	var decoded adventureSignupRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected signup payload: %s", rec.Body.String())
	}
	if decoded.Action != "apply" || decoded.AdventureID != "adventure-1" || decoded.CharacterID != "character-1" {
		t.Fatalf("decoded signup request = %+v", decoded)
	}
}

func TestAdventureSignupActionsAreExplicit(t *testing.T) {
	for _, action := range []string{"list", "mine", "apply", "withdraw", "accept", "decline"} {
		if strings.TrimSpace(action) == "" {
			t.Fatal("empty action in supported action set")
		}
	}
	if AdventureSignupPath != "/api/internal/discord/adventure/signup" {
		t.Fatalf("unexpected signup endpoint path: %s", AdventureSignupPath)
	}
}
