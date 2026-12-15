package discordapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeUserNotificationsRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, UserNotificationsPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"player-1","discord_role_ids":["player-role"],"action":"read","notification_id":"11111111-1111-4111-8111-111111111111"}`))
	rec := httptest.NewRecorder()
	var decoded userNotificationsRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decode notifications request: %s", rec.Body.String())
	}
	if decoded.Action != "read" || decoded.NotificationID != "11111111-1111-4111-8111-111111111111" ||
		decoded.DiscordUserID != "player-1" {
		t.Fatalf("unexpected decoded request: %+v", decoded)
	}
}

func TestIsNotificationUUID(t *testing.T) {
	for _, test := range []struct {
		value string
		want  bool
	}{
		{"11111111-1111-4111-8111-111111111111", true},
		{"11111111-1111-4111-8111-11111111111z", false},
		{"not-a-uuid", false},
		{"", false},
	} {
		if got := isNotificationUUID(test.value); got != test.want {
			t.Errorf("isNotificationUUID(%q) = %v, want %v", test.value, got, test.want)
		}
	}
}
