package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchItemsUsesReadOnlyRelaySearchAndPreservesSourceIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/search" {
			t.Errorf("request = %s %s, want GET /search", r.Method, r.URL.Path)
		}
		for key, want := range map[string]string{
			"clientId": "relay-client", "query": "longsword", "filter": "documentType:Item", "limit": "11",
		} {
			if got := r.URL.Query().Get(key); got != want {
				t.Errorf("query %s = %q, want %q", key, got, want)
			}
		}
		if got := r.Header.Get("x-api-key"); got != "read-secret" {
			t.Errorf("x-api-key = %q, want configured read key", got)
		}
		fmt.Fprint(w, `{"type":"search-result","results":[
			{"documentType":"Item","id":"world-item","uuid":"Item.world-item","name":"Длинный меч","subType":"weapon","resultType":"WorldEntity"},
			{"documentType":"Item","id":"pack-item","uuid":"Compendium.pf2e.equipment-srd.Item.pack-item","name":"Longsword","subType":"weapon","package":"pf2e.equipment-srd","packageName":"Equipment","resultType":"CompendiumEntry"}
		]}`)
	}))
	defer server.Close()

	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "relay-client", APIKey: "read-secret"})
	if err != nil {
		t.Fatal(err)
	}
	items, err := client.SearchItems(context.Background(), "longsword", 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d Items, want 2", len(items))
	}
	if items[0].UUID != "Item.world-item" || items[0].ID != "world-item" {
		t.Fatalf("world Item identity = %+v", items[0])
	}
	if items[1].UUID != "Compendium.pf2e.equipment-srd.Item.pack-item" || items[1].Package != "pf2e.equipment-srd" {
		t.Fatalf("Compendium Item identity/source = %+v", items[1])
	}
}

func TestSearchItemsRejectsIncompleteQueryAndMalformedResults(t *testing.T) {
	client, err := NewClient(Config{WorldID: "world", BaseURL: "https://relay.example.test", ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SearchItems(context.Background(), " ", 11); err == nil {
		t.Fatal("empty query unexpectedly accepted")
	}
	if _, _, err := decodeItemSearchResponse([]byte(`{"type":"search-result","results":[{"documentType":"Item","name":"No UUID"}]}`)); !errors.Is(err, ErrInvalidItemSearch) {
		t.Fatalf("malformed Item result error = %v, want ErrInvalidItemSearch", err)
	}
}

func TestSearchItemsRejectsTruncatedMaximumRelayResult(t *testing.T) {
	var rows strings.Builder
	rows.WriteString(`{"type":"search-result","results":[`)
	for i := 0; i < maxItemSearchResults; i++ {
		if i > 0 {
			rows.WriteByte(',')
		}
		fmt.Fprintf(&rows, `{"documentType":"Item","id":"item-%d","uuid":"Item.item-%d","name":"Item %d"}`, i, i, i)
	}
	rows.WriteString(`],"truncated":true}`)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(rows.String()))
	}))
	defer server.Close()
	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	items, err := client.SearchItems(context.Background(), "item", maxItemSearchResults)
	if !errors.Is(err, ErrItemSearchLimitReached) {
		t.Fatalf("SearchItems() error = %v, want ErrItemSearchLimitReached", err)
	}
	if len(items) != maxItemSearchResults {
		t.Fatalf("items = %d, want %d", len(items), maxItemSearchResults)
	}
}

func TestDecodeItemSearchResponseExcludesActorEmbeddedItems(t *testing.T) {
	payload := []byte(`{"type":"search-result","results":[
		{"documentType":"Item","uuid":"Actor.U7OjS2pJYaCtZX92.Item.actor-item","name":"Owned potion"},
		{"documentType":"Item","uuid":"Actor:U7OjS2pJYaCtZX92.Item.legacy-item","name":"Legacy owned item"},
		{"documentType":"Item","uuid":"Compendium.pf2e.equipment-srd.Item.p3ppzFSsZXFRe3H8","name":"Сильное Зелье исцеления"},
		{"documentType":"Item","uuid":"Item.world-item","name":"World item"}
	]}`)
	items, truncated, err := decodeItemSearchResponse(payload)
	if err != nil {
		t.Fatal(err)
	}
	if truncated {
		t.Fatal("unexpected truncated result")
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want only the two shared catalogue entries: %+v", len(items), items)
	}
	for _, item := range items {
		if strings.HasPrefix(item.UUID, "Actor.") || strings.HasPrefix(item.UUID, "Actor:") {
			t.Errorf("Actor-owned Item leaked into shared search: %s", item.UUID)
		}
	}
}

func TestIsFoundryItemUUID(t *testing.T) {
	valid := []string{
		"Compendium.pf2e.equipment-srd.Item.p3ppzFSsZXFRe3H8",
		"Item.p3ppzFSsZXFRe3H8",
		"Actor.actor-id.Item.item-id",
	}
	for _, uuid := range valid {
		if !isFoundryItemUUID(uuid) {
			t.Errorf("expected %q to be accepted", uuid)
		}
	}
	invalid := []string{"", "Actor.actor-id", "Compendium.pf2e.pack", "Item.", "https://example.test/Item.id", "Scene.scene.Token.token.Actor.actor.Item.item", "Actor.a.Item.b.extra", "Compendium.pack.Item."}
	for _, uuid := range invalid {
		if isFoundryItemUUID(uuid) {
			t.Errorf("expected %q to be rejected", uuid)
		}
	}
}

func TestGiveItemUsesOnlyFixedRelayGiveEndpointAndDoesNotRetry(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/give" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("clientId") != "relay-client" {
			t.Errorf("clientId = %q", r.URL.Query().Get("clientId"))
		}
		if r.Header.Get("x-api-key") != "write-secret" {
			t.Errorf("missing configured Relay key")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["itemUuid"] != "Compendium.pf2e.equipment-srd.Item.item-id" ||
			body["toUuid"] != "Actor.target" || body["quantity"] != float64(2) {
			t.Errorf("body = %#v", body)
		}
		if _, ok := body["fromUuid"]; ok {
			t.Errorf("Compendium grant must omit fromUuid: %#v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "relay-client", APIKey: "write-secret"})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.GiveItem(context.Background(), "", "Actor.target", "Compendium.pf2e.equipment-srd.Item.item-id", 2); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want exactly one", calls)
	}
}

func TestGiveItemRejectsInvalidRequestBeforeRelayCall(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		calls++
	}))
	defer server.Close()
	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		from, to, item string
		quantity       int
	}{
		{"", "Actor.target", "Compendium.pack.Item.item", 0},
		{"", "Actor.target", "Actor.source", 1},
		{"Scene.scene", "Actor.target", "Item.item", 1},
		{"", "Item.target", "Item.item", 1},
		{"", "Actor.target", "Item.item", 1000},
	} {
		if err := client.GiveItem(context.Background(), tc.from, tc.to, tc.item, tc.quantity); err == nil {
			t.Errorf("accepted invalid request %+v", tc)
		}
	}
	if calls != 0 {
		t.Fatalf("invalid requests reached Relay %d times", calls)
	}
}

func TestGetItemRejectsUUIDMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/get" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"_id":"different-id","name":"Sword","type":"weapon"}`))
	}))
	defer server.Close()
	client, err := NewClient(Config{WorldID: "world", BaseURL: server.URL, ClientID: "client", APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetItem(context.Background(), "Item.expected-id"); !errors.Is(err, ErrInvalidItemSearch) {
		t.Fatalf("GetItem error = %v, want ErrInvalidItemSearch", err)
	}
}
