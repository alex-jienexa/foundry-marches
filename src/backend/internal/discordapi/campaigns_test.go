package discordapi

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCampaignRequestDecode(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, CampaignActivatePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"campaign_slug":"north"}`))
	rec := httptest.NewRecorder()
	var decoded campaignActivateRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected campaign payload: %s", rec.Body.String())
	}
	if decoded.CampaignSlug != "north" || decoded.DiscordUserID != "gm-1" {
		t.Fatalf("decoded campaign request = %+v", decoded)
	}
}

func TestCalendarWorldSlugRequestDecode(t *testing.T) {
	t.Run("state", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, CalendarStatePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"player-1","world_slug":"north"}`))
		rec := httptest.NewRecorder()
		var decoded calendarStateRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected calendar state payload: %s", rec.Body.String())
		}
		if decoded.WorldSlug != "north" {
			t.Fatalf("world_slug=%q, want north", decoded.WorldSlug)
		}
	})
	t.Run("clock set", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, CalendarClockSetPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","world_slug":"north","expected_current_day":"871712","absolute_day":"871713","reason":"Переход дня"}`))
		rec := httptest.NewRecorder()
		var decoded calendarClockSetRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected clock payload: %s", rec.Body.String())
		}
		if decoded.WorldSlug != "north" || decoded.ExpectedCurrentDay != "871712" {
			t.Fatalf("decoded clock request = %+v", decoded)
		}
	})
	t.Run("convert", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, CalendarConvertPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"player-1","world_slug":"north","absolute_day":"871712"}`))
		rec := httptest.NewRecorder()
		var decoded calendarConvertRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected convert payload: %s", rec.Body.String())
		}
		if decoded.WorldSlug != "north" || decoded.AbsoluteDay != "871712" {
			t.Fatalf("decoded convert request = %+v", decoded)
		}
	})
}

func TestActiveCampaignCalendarRefPostgresIntegration(t *testing.T) {
	db := openCalendarRepositoryIntegrationDB(t)
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	ref, err := loadActiveCampaignCalendarRef(ctx, tx, "")
	if err != nil {
		t.Fatalf("load default world for active campaign: %v", err)
	}
	if ref.CampaignName != "Северное Королевство" || ref.WorldSlug != "north" || ref.WorldID == "" || ref.CalendarID == "" {
		t.Fatalf("unexpected active campaign calendar reference: %+v", ref)
	}
	explicit, err := loadActiveCampaignCalendarRef(ctx, tx, "north")
	if err != nil || explicit.WorldID != ref.WorldID {
		t.Fatalf("load explicit North world = %+v, err=%v", explicit, err)
	}
	_, err = loadActiveCampaignCalendarRef(ctx, tx, "not-a-member-of-active-campaign")
	if err == nil || err != sql.ErrNoRows {
		t.Fatalf("non-member world lookup error=%v, want sql.ErrNoRows", err)
	}
}

func TestCampaignManagementRequestDecode(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, CampaignCreatePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"owner-1","slug":"north-test","name":"Тестовая кампания","description":"Описание","world_slug":"north"}`))
		rec := httptest.NewRecorder()
		var decoded campaignCreateRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected campaign create payload: %s", rec.Body.String())
		}
		if decoded.Slug != "north-test" || decoded.WorldSlug != "north" || decoded.Name != "Тестовая кампания" {
			t.Fatalf("decoded campaign create request = %+v", decoded)
		}
	})
	t.Run("edit", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, CampaignEditPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"owner-1","slug":"north","description":"Новое описание"}`))
		rec := httptest.NewRecorder()
		var decoded campaignEditRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected campaign edit payload: %s", rec.Body.String())
		}
		if decoded.Slug != "north" || decoded.Description == nil || *decoded.Description != "Новое описание" || decoded.Name != nil {
			t.Fatalf("decoded campaign edit request = %+v", decoded)
		}
	})
}

func TestCalendarMetadataEditRequestDecode(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, CalendarEditPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","world_slug":"north","name":"Северный календарь DEV","year_name":"год","epoch_name":"Рассвет","description":"Описание"}`))
	rec := httptest.NewRecorder()
	var decoded calendarEditRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected calendar metadata payload: %s", rec.Body.String())
	}
	if decoded.WorldSlug != "north" || decoded.Name == nil || *decoded.Name != "Северный календарь DEV" || decoded.Description == nil || *decoded.Description != "Описание" {
		t.Fatalf("decoded calendar metadata request = %+v", decoded)
	}
}

func TestValidCampaignSlug(t *testing.T) {
	tests := []struct {
		slug string
		want bool
	}{
		{"north", true},
		{"north-2", true},
		{"", false},
		{"-north", false},
		{"north-", false},
		{"North", false},
		{"север", false},
		{"north_test", false},
		{strings.Repeat("a", 81), false},
	}
	for _, test := range tests {
		if got := validCampaignSlug(test.slug); got != test.want {
			t.Errorf("validCampaignSlug(%q) = %v, want %v", test.slug, got, test.want)
		}
	}
}
