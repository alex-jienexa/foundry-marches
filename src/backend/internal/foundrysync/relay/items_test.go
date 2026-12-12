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

func TestSearchItemsUsesReadOnlyRelaySearchAndPreservesSourceIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/search" {
			t.Errorf("request = %s %s, want GET /search", r.Method, r.URL.Path)
		}
		for key, want := range map[string]string{
			"clientId": "relay-client", "query": "longsword", "filter": "documentType:Item", "limit": "500",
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
	items, err := client.SearchItems(context.Background(), "longsword")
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
	if _, err := client.SearchItems(context.Background(), " "); err == nil {
		t.Fatal("empty query unexpectedly accepted")
	}
	if _, _, err := decodeItemSearchResponse([]byte(`{"type":"search-result","results":[{"documentType":"Item","name":"No UUID"}]}`)); !errors.Is(err, ErrInvalidItemSearch) {
		t.Fatalf("malformed Item result error = %v, want ErrInvalidItemSearch", err)
	}
}

func TestSearchItemsRejectsTruncatedRelayResult(t *testing.T) {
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
	items, err := client.SearchItems(context.Background(), "item")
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
	invalid := []string{"", "Actor.actor-id", "Compendium.pf2e.pack", "Item.", "https://example.test/Item.id", "Scene.scene.Token.token.Actor.actor.Item.item"}
	for _, uuid := range invalid {
		if isFoundryItemUUID(uuid) {
			t.Errorf("expected %q to be rejected", uuid)
		}
	}
}
