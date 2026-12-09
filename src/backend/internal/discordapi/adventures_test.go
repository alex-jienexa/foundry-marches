package discordapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAdventureManageRequestDecode(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, AdventureManagePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"action":"create","title":"Проверка","min_level":1,"max_level":3,"seats":4}`))
	rec := httptest.NewRecorder()
	var decoded adventureManageRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected adventure payload: %s", rec.Body.String())
	}
	if decoded.Action != "create" || decoded.Title == nil || *decoded.Title != "Проверка" ||
		decoded.MinLevel == nil || *decoded.MinLevel != 1 || decoded.Seats == nil || *decoded.Seats != 4 {
		t.Fatalf("decoded adventure request = %+v", decoded)
	}
}

func TestAdventureUnknownDateIsRepresentable(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, AdventureManagePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","action":"create","title":"Без даты","min_level":1,"max_level":5,"seats":3}`))
	rec := httptest.NewRecorder()
	var decoded adventureManageRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected adventure without a date: %s", rec.Body.String())
	}
	if decoded.StartsAt != nil || decoded.DurationMin != nil {
		t.Fatalf("unscheduled adventure has schedule values: %+v", decoded)
	}
	if err := validateAdventureFields(*decoded.Title, decoded.Description, decoded.MinLevel, decoded.MaxLevel, decoded.Seats, decoded.StartsAt, decoded.DurationMin); err != nil {
		t.Fatalf("unknown schedule should be valid: %v", err)
	}
}

func TestAdventureScheduleRequiresPositiveDurationWhenProvided(t *testing.T) {
	start := time.Date(2030, 1, 2, 18, 0, 0, 0, time.UTC)
	duration := 0
	if err := validateAdventureFields("Adventure", nil, adventureIntPtr(1), adventureIntPtr(5), adventureIntPtr(4), &start, &duration); err == nil {
		t.Fatal("duration without starts_at must be rejected")
	}
}

func adventureIntPtr(value int) *int { return &value }


func TestAdventureAllowedActionsExplainCurrentLifecycle(t *testing.T) {
	tests := []struct {
		status string
		want   []string
	}{
		{"draft", []string{"отправить на одобрение", "редактировать черновик"}},
		{"pending_approval", []string{"одобрить", "вернуть в черновик с причиной"}},
		{"approved", []string{"опубликовать"}},
		{"published", []string{"открыть регистрацию"}},
		{"registration_open", []string{"закрыть регистрацию", "начать приключение"}},
		{"registration_closed", []string{"снова открыть регистрацию", "отменить готовность с причиной"}},
		{"running", []string{"завершить"}},
		{"completed", []string{"дальнейшие переходы отсутствуют"}},
		{"cancelled", []string{"дальнейшие переходы отсутствуют"}},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			got := adventureAllowedActions(tt.status)
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("adventureAllowedActions(%q) = %q, want it to contain %q", tt.status, got, want)
				}
			}
		})
	}
}

func TestAdventureStatusNameIsLocalized(t *testing.T) {
	if got := adventureStatusName("registration_open"); got != "регистрация открыта" {
		t.Fatalf("status label = %q", got)
	}
}
