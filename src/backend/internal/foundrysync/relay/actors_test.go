package relay

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListActorsSearchesWorldAndReturnsSortedActorReferences(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/relay/search" {
			t.Errorf("path = %q, want /relay/search", r.URL.Path)
		}
		for key, want := range map[string]string{
			"clientId": "relay-client", "filter": "Actor",
			"excludeCompendiums": "true", "minified": "true", "limit": "500",
		} {
			if got := r.URL.Query().Get(key); got != want {
				t.Errorf("%s = %q, want %q", key, got, want)
			}
		}
		if got := r.Header.Get("x-api-key"); got != "test-secret" {
			t.Errorf("x-api-key = %q, want configured key", got)
		}
		fmt.Fprint(w, `{"type":"search-result","data":[
			{"uuid":"Actor.zeta","id":"zeta","name":"Zeta","documentType":"Actor"},
			{"uuid":"Actor.alpha","id":"alpha","name":"Alpha","documentType":"Actor"},
			{"uuid":"Actor.alpha","id":"alpha","name":"Alpha","documentType":"Actor"}
		]}`)
	}))
	defer server.Close()

	client, err := NewClient(Config{
		WorldID: "world", BaseURL: server.URL + "/relay", ClientID: "relay-client", APIKey: "test-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.ListActors(context.Background(), "world")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].UUID != "Actor.alpha" || got[1].UUID != "Actor.zeta" {
		t.Fatalf("unexpected Actor references: %+v", got)
	}
}

func TestListActorsAcceptsResultObjectAndBuildsUUIDFromID(t *testing.T) {
	got, err := decodeActorSearchResponse([]byte(`{
		"data":{"results":[
			{"id":"npc-1","name":"Guard"},
			{"uuid":"Actor.hero","name":"Hero"}
		]}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].UUID != "Actor.hero" || got[1].UUID != "Actor.npc-1" {
		t.Fatalf("unexpected references: %+v", got)
	}
}

func TestListActorsRejectsIncompleteSearchAtRelayLimit(t *testing.T) {
	rows := make([]string, maxActorSearchResults)
	for i := range rows {
		rows[i] = fmt.Sprintf(`{"uuid":"Actor.actor-%03d","name":"Actor %03d"}`, i, i)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{"type":"search-result","data":[%s]}`, strings.Join(rows, ","))
	}))
	defer server.Close()
	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	actors, err := client.ListActors(context.Background(), "world")
	if !errors.Is(err, ErrActorListLimitReached) || len(actors) != maxActorSearchResults {
		t.Fatalf("got %d actors, err %v; want capped list and ErrActorListLimitReached", len(actors), err)
	}
}

func TestListActorsRejectsDifferentWorld(t *testing.T) {
	client, err := NewClient(Config{WorldID: "configured", BaseURL: "https://relay.example.test", ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListActors(context.Background(), "other"); !errors.Is(err, ErrWorldMismatch) {
		t.Fatalf("got %v, want ErrWorldMismatch", err)
	}
}

func TestListActorsRetriesTransientServerFailure(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		if requests == 1 {
			w.Header().Set("Retry-After", "0")
			http.Error(w, "temporarily unavailable", http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, `{"type":"search-result","data":[{"uuid":"Actor.hero","name":"Hero"}]}`)
	}))
	defer server.Close()

	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	actors, err := client.ListActors(context.Background(), "world")
	if err != nil {
		t.Fatal(err)
	}
	if len(actors) != 1 || actors[0].UUID != "Actor.hero" {
		t.Fatalf("unexpected Actor search result: %+v", actors)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}
}


func TestDecodeActorSearchResponseNormalizesSceneTokenActorReferences(t *testing.T) {
	got, err := decodeActorSearchResponse([]byte(`{
		"type":"search-result",
		"results":[
			{"uuid":"Scene.hak4MqWrOvDzkuEj.Token.t77TOlLxpfn74tWo.Actor.95gdbdIrrQDSfAds","id":"95gdbdIrrQDSfAds","name":"Разбойник-Головорез","documentType":"Actor"},
			{"uuid":"Scene.hak4MqWrOvDzkuEj.Token.eUbx4caWBhQYvNUM.Actor.f2AyPWYPL1S0o192","id":"f2AyPWYPL1S0o192","name":"Старший Разбойник","documentType":"Actor"},
			{"uuid":"Actor.f2AyPWYPL1S0o192","id":"f2AyPWYPL1S0o192","name":"Старший Разбойник","documentType":"Actor"},
			{"uuid":"Actor.hero","id":"hero","name":"Герой","documentType":"Actor"}
		]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []ActorReference{
		{UUID: "Actor.95gdbdIrrQDSfAds", ID: "95gdbdIrrQDSfAds", Name: "Разбойник-Головорез", DocumentType: "Actor"},
		{UUID: "Actor.f2AyPWYPL1S0o192", ID: "f2AyPWYPL1S0o192", Name: "Старший Разбойник", DocumentType: "Actor"},
		{UUID: "Actor.hero", ID: "hero", Name: "Герой", DocumentType: "Actor"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d Actors, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].UUID != want[i].UUID || got[i].ID != want[i].ID || got[i].Name != want[i].Name {
			t.Errorf("actor[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDecodeActorSearchResponsePrefersDirectActorOverTokenReference(t *testing.T) {
	got, err := decodeActorSearchResponse([]byte(`[
		{"uuid":"Scene.scene1.Token.token1.Actor.actor1","id":"actor1","name":"Старое имя","documentType":"Actor"},
		{"uuid":"Actor.actor1","id":"actor1","name":"Имя Actor","documentType":"Actor"}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].UUID != "Actor.actor1" || got[0].Name != "Имя Actor" {
		t.Fatalf("direct Actor result was not preferred: %+v", got)
	}
}

func TestCanonicalActorUUID(t *testing.T) {
	tests := []struct {
		name, uuid, id, want string
		wantErr              bool
	}{
		{name: "world Actor", uuid: "Actor.actor1", id: "actor1", want: "Actor.actor1"},
		{name: "scene token Actor", uuid: "Scene.scene1.Token.token1.Actor.actor1", id: "actor1", want: "Actor.actor1"},
		{name: "ID fallback", id: "actor1", want: "Actor.actor1"},
		{name: "mismatched ID", uuid: "Scene.scene1.Token.token1.Actor.actor1", id: "other", wantErr: true},
		{name: "non Actor UUID", uuid: "Compendium.pack.Actor.actor1", id: "actor1", wantErr: true},
		{name: "scene without Actor", uuid: "Scene.scene1.Token.token1", id: "actor1", wantErr: true},
		{name: "empty Actor ID", uuid: "Actor.", wantErr: true},
		{name: "nested Actor ID", uuid: "Actor.actor1.extra", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := canonicalActorUUID(tt.uuid, tt.id)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error=%v, wantErr=%v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeActorSearchResponseRejectsInvalidActorMetadataWithContext(t *testing.T) {
	tests := []struct{ name, row, wantError string }{
		{name: "mismatched ID", row: `{"uuid":"Scene.scene1.Token.token1.Actor.actor1","id":"other","name":"Guard"}`, wantError: `references ID "actor1", but result ID is "other"`},
		{name: "missing name", row: `{"uuid":"Actor.actor1","id":"actor1","name":" "}`, wantError: `has no name`},
		{name: "wrong document type", row: `{"uuid":"Actor.actor1","id":"actor1","name":"Guard","documentType":"Item"}`, wantError: `expected Actor`},
		{name: "unsupported UUID", row: `{"uuid":"Compendium.pack.Actor.actor1","id":"actor1","name":"Guard"}`, wantError: `unsupported Actor UUID`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeActorSearchResponse([]byte("[" + tt.row + "]"))
			if !errors.Is(err, ErrInvalidActorSearch) || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error=%v, want ErrInvalidActorSearch containing %q", err, tt.wantError)
			}
		})
	}
}
