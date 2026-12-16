package discordapi

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDecodeCharacterRequestsPreservesDiscordOwnerMention(t *testing.T) {
	t.Run("create character", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, CharacterCreatePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"name":"Андрей","owner_discord_user_id":"player-1"}`))
		rec := httptest.NewRecorder()
		var decoded createCharacterRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected create payload: %s", rec.Body.String())
		}
		if decoded.Name != "Андрей" || decoded.OwnerDiscordUserID != "player-1" {
			t.Fatalf("decoded create request = %+v", decoded)
		}
	})
	t.Run("link character", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, LinkPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","actor_uuid":"Actor.test","character_id":"character-1","owner_discord_user_id":"player-1"}`))
		rec := httptest.NewRecorder()
		var decoded linkRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("decodeRequest rejected link payload: %s", rec.Body.String())
		}
		if decoded.OwnerDiscordUserID != "player-1" {
			t.Fatalf("owner Discord ID = %q, want player-1", decoded.OwnerDiscordUserID)
		}
	})
}

func TestServiceTokenMiddleware(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	handler := ServiceTokenMiddleware("a-very-long-test-service-token-value-123456", next)

	t.Run("rejects missing token", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodPost, RegisterPath, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || called {
			t.Fatalf("status=%d called=%v, want 401 and next not called", rec.Code, called)
		}
	})

	t.Run("rejects wrong token", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodPost, RegisterPath, nil)
		req.Header.Set("Authorization", "Bearer wrong-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized || called {
			t.Fatalf("status=%d called=%v, want 401 and next not called", rec.Code, called)
		}
	})

	t.Run("accepts exact token", func(t *testing.T) {
		called = false
		req := httptest.NewRequest(http.MethodPost, RegisterPath, nil)
		req.Header.Set("Authorization", "Bearer a-very-long-test-service-token-value-123456")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent || !called {
			t.Fatalf("status=%d called=%v, want 204 and next called", rec.Code, called)
		}
	})
}

func TestDecodeRequestRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	type request struct {
		Name string `json:"name"`
	}

	t.Run("unknown field", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"x","admin":true}`))
		rec := httptest.NewRecorder()
		var decoded request
		if decodeRequest(rec, req, &decoded) {
			t.Fatal("decodeRequest accepted an unknown field")
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status=%d, want 400", rec.Code)
		}
	})

	t.Run("trailing JSON value", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"x"} {"name":"y"}`))
		rec := httptest.NewRecorder()
		var decoded request
		if decodeRequest(rec, req, &decoded) {
			t.Fatal("decodeRequest accepted multiple JSON values")
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status=%d, want 400", rec.Code)
		}
	})
}

func TestDecodeRequestAcceptsEmbeddedIdentityFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"user-1","discord_role_ids":["role-1"],"username":"player"}`))
	rec := httptest.NewRecorder()
	var decoded registerRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected valid embedded identity fields: %s", rec.Body.String())
	}
	if decoded.GuildID != "guild-1" || decoded.DiscordUserID != "user-1" ||
		len(decoded.DiscordRoleIDs) != 1 || decoded.DiscordRoleIDs[0] != "role-1" ||
		decoded.Username != "player" {
		t.Fatalf("decoded request = %+v, identity fields were not preserved", decoded)
	}
}

func TestAssignableRole(t *testing.T) {
	for _, test := range []struct {
		role string
		want bool
	}{
		{role: "player", want: true},
		{role: "gm", want: true},
		{role: "owner", want: false},
		{role: "admin", want: false},
		{role: "", want: false},
		{role: "GM", want: false},
	} {
		if got := assignableRole(test.role); got != test.want {
			t.Errorf("assignableRole(%q) = %v, want %v", test.role, got, test.want)
		}
	}
}

func TestDecodeCharacterReviewRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, CharacterReviewPath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"action_id":"action-1","decision":"approve"}`))
	rec := httptest.NewRecorder()
	var decoded characterReviewRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected character review payload: %s", rec.Body.String())
	}
	if decoded.GuildID != "guild-1" || decoded.DiscordUserID != "gm-1" ||
		decoded.ActionID != "action-1" || decoded.Decision != "approve" {
		t.Fatalf("decoded review request = %+v", decoded)
	}
}

func TestServiceTokenMiddlewareProtectsEveryInternalRoute(t *testing.T) {
	paths := []string{
		RegisterPath, ActorsPath, CharactersPath, CharacterCreatePath,
		PreviewPath, LinkPath, UnlinkPath, GrantRolePath, MapRolePath,
		RevokeRolePath, UnmapRolePath, DraftCharacterPath, CharacterSearchPath,
		CharacterDetailPath, MyCharactersPath, ConnectActorsPath, ConnectActorPath,
		UndoConnectPath, CharacterReviewPath, CharacterLifecyclePath, HelpStatusPath, PlayerHomePath, UserNotificationsPath, FoundrySyncPath,
		CalendarConvertPath,
		CalendarStatePath, CalendarClockSetPath,
	}
	const token = "a-very-long-test-service-token-value-123456"
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			})
			handler := ServiceTokenMiddleware(token, next)
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized || called {
				t.Fatalf("path=%s status=%d called=%v, want 401 and next not called", path, rec.Code, called)
			}
		})
	}
}

func TestDecodeCharacterLifecycleRequest(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, CharacterLifecyclePath, strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"actor_uuid":"Actor.123","target_status":"active","new_owner_discord_id":"player-1","reason":"Возврат персонажа в кампанию"}`))
	rec := httptest.NewRecorder()
	var decoded characterLifecycleRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected character lifecycle payload: %s", rec.Body.String())
	}
	if decoded.ActorUUID != "Actor.123" || decoded.TargetStatus != "active" ||
		decoded.NewOwnerDiscordID != "player-1" || decoded.Reason != "Возврат персонажа в кампанию" {
		t.Fatalf("decoded lifecycle request = %+v", decoded)
	}
}

func TestLinkActionWasRejected(t *testing.T) {
	for _, test := range []struct {
		name     string
		decision sql.NullString
		want     bool
	}{
		{name: "rejected", decision: sql.NullString{String: "rejected", Valid: true}, want: true},
		{name: "approved", decision: sql.NullString{String: "approved", Valid: true}, want: false},
		{name: "unreviewed", decision: sql.NullString{}, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := linkActionWasRejected(test.decision); got != test.want {
				t.Fatalf("linkActionWasRejected(%+v) = %v, want %v", test.decision, got, test.want)
			}
		})
	}
}

func TestCharacterConnectionLockOrder(t *testing.T) {
	source, err := os.ReadFile("handler.go")
	if err != nil {
		t.Fatalf("read handler.go: %v", err)
	}
	text := string(source)
	functionBody := func(name, next string) string {
		start := strings.Index(text, "func (h *Handler) "+name)
		if start < 0 {
			t.Fatalf("function %s not found", name)
		}
		end := strings.Index(text[start+1:], "func (h *Handler) "+next)
		if end < 0 {
			t.Fatalf("next function %s not found", next)
		}
		return text[start : start+1+end]
	}

	connect := functionBody("connectActor", "undoCharacterConnect")
	characterLock := strings.Index(connect, "WHERE id = $1 AND owner_user_id = $2 AND status = 'draft'\nFOR UPDATE")
	actorLock := strings.Index(connect, "SELECT snapshot FROM foundry_actors")
	if characterLock < 0 || actorLock < 0 || characterLock > actorLock {
		t.Fatalf("connectActor must lock reusable Character before Foundry Actor (character=%d actor=%d)", characterLock, actorLock)
	}

	undoStart := strings.Index(text, "func (h *Handler) undoCharacterConnect")
	if undoStart < 0 {
		t.Fatal("undoCharacterConnect function not found")
	}
	undoEnd := strings.Index(text[undoStart+1:], "func nullableStringValue")
	if undoEnd < 0 {
		t.Fatal("nullableStringValue function not found after undoCharacterConnect")
	}
	undo := text[undoStart : undoStart+1+undoEnd]
	characterLock = strings.Index(undo, "SELECT owner_user_id::text, name, status FROM characters WHERE id = $1 FOR UPDATE")
	actorLock = strings.Index(undo, "SELECT character_id::text FROM foundry_actors")
	if characterLock < 0 || actorLock < 0 || characterLock > actorLock {
		t.Fatalf("undoCharacterConnect must lock Character before Foundry Actor (character=%d actor=%d)", characterLock, actorLock)
	}

	reviewSource, err := os.ReadFile("character_review.go")
	if err != nil {
		t.Fatalf("read character_review.go: %v", err)
	}
	reviewText := string(reviewSource)
	reviewStart := strings.Index(reviewText, "func (h *Handler) reviewCharacterConnect")
	if reviewStart < 0 {
		t.Fatal("reviewCharacterConnect function not found")
	}
	review := reviewText[reviewStart:]
	characterLock = strings.Index(review, "SELECT status, owner_user_id::text\nFROM characters\nWHERE id = $1\nFOR UPDATE")
	actorLock = strings.Index(review, "SELECT character_id::text\nFROM foundry_actors\nWHERE world_id = $1 AND actor_uuid = $2\nFOR UPDATE")
	if characterLock < 0 || actorLock < 0 || characterLock > actorLock {
		t.Fatalf("reviewCharacterConnect must lock Character before Foundry Actor (character=%d actor=%d)", characterLock, actorLock)
	}
}

func TestAdventureOutboxRequestDecoding(t *testing.T) {
	t.Run("claim", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, AdventureOutboxClaimPath, strings.NewReader("{\"limit\":250}"))
		rec := httptest.NewRecorder()
		var decoded adventureOutboxClaimRequest
		if !decodeRequest(rec, req, &decoded) || decoded.Limit != 250 {
			t.Fatalf("claim request decode failed: status=%d body=%s decoded=%+v", rec.Code, rec.Body.String(), decoded)
		}
	})
	t.Run("acknowledgement", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, AdventureOutboxAckPath, strings.NewReader("{\"event_id\":42,\"lease_token\":\"00000000-0000-4000-8000-000000000001\",\"delivered\":false,\"error\":\"DM закрыты\"}"))
		rec := httptest.NewRecorder()
		var decoded adventureOutboxAckRequest
		if !decodeRequest(rec, req, &decoded) {
			t.Fatalf("ack request decode failed: %s", rec.Body.String())
		}
		if decoded.EventID != 42 || decoded.LeaseToken != "00000000-0000-4000-8000-000000000001" || decoded.Delivered || decoded.Error != "DM закрыты" {
			t.Fatalf("decoded acknowledgement = %+v", decoded)
		}
	})
}

func TestItemSearchFetchLimitUsesRequestedPagePrefix(t *testing.T) {
	for _, test := range []struct{ page, want int }{
		{page: 1, want: 11},
		{page: 2, want: 21},
		{page: 10, want: 101},
		{page: 49, want: 491},
		{page: 50, want: 500},
	} {
		if got := itemSearchFetchLimit(test.page); got != test.want {
			t.Errorf("itemSearchFetchLimit(%d) = %d, want %d", test.page, got, test.want)
		}
	}
}
