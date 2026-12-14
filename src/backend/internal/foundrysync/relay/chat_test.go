package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatClientSendsOnlyPublicOOCMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/relay/chat" {
			t.Errorf("request = %s %s, want POST /relay/chat", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("clientId") != "headless-world" {
			t.Errorf("clientId = %q", r.URL.Query().Get("clientId"))
		}
		if r.URL.Query().Get("userId") != "relay-service-user" {
			t.Errorf("userId = %q", r.URL.Query().Get("userId"))
		}
		if got := r.Header.Get("x-api-key"); got != "scoped-chat-key" {
			t.Errorf("x-api-key = %q", got)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload["content"] != "<strong>[Player]:</strong> Hello" {
			t.Errorf("content = %#v", payload["content"])
		}
		if payload["chatType"] != float64(0) {
			t.Errorf("chatType = %#v, want OOC (0)", payload["chatType"])
		}
		whisper, ok := payload["whisper"].([]any)
		if !ok || len(whisper) != 0 {
			t.Errorf("whisper = %#v, want an explicit empty array", payload["whisper"])
		}
		for _, forbidden := range []string{"userId", "speaker", "alias", "flavor"} {
			if _, exists := payload[forbidden]; exists {
				t.Errorf("payload unexpectedly contains %q", forbidden)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"success":true,"data":{"id":"foundry-message-1"}}`)
	}))
	defer server.Close()

	client, err := NewChatClient(ChatConfig{
		BaseURL: server.URL + "/relay/", ClientID: "headless-world", UserID: "relay-service-user", APIKey: "scoped-chat-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.SendPublicMessage(context.Background(), "<strong>[Player]:</strong> Hello")
	if err != nil {
		t.Fatal(err)
	}
	if got != "foundry-message-1" {
		t.Fatalf("message ID = %q", got)
	}
}

func TestChatClientRejectsInvalidConfigAndEmptyContent(t *testing.T) {
	if _, err := NewChatClient(ChatConfig{BaseURL: "https://relay.example.test", ClientID: "client", UserID: "user"}); err == nil {
		t.Fatal("NewChatClient accepted a missing API key")
	}
	if _, err := NewChatClient(ChatConfig{BaseURL: "https://relay.example.test", ClientID: "client", APIKey: "key"}); err == nil {
		t.Fatal("NewChatClient accepted a missing user binding")
	}
	client, err := NewChatClient(ChatConfig{BaseURL: "https://relay.example.test", ClientID: "client", UserID: "user", APIKey: "key"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendPublicMessage(context.Background(), "  "); err == nil {
		t.Fatal("SendPublicMessage accepted empty content")
	}
}

func TestChatClientDoesNotRetryAmbiguousPost(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		http.Error(w, "temporary failure", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client, err := NewChatClient(ChatConfig{BaseURL: server.URL, ClientID: "client", UserID: "user", APIKey: "key"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.SendPublicMessage(context.Background(), "hello"); err == nil {
		t.Fatal("SendPublicMessage error = nil, want failure")
	}
	if requests != 1 {
		t.Fatalf("POST attempts = %d, want exactly one", requests)
	}
}
