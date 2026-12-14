package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateDiscordChatWriteConfig(t *testing.T) {
	tests := []struct {
		name, channelID, apiKey, userID, headlessUserID string
		wantErr                                         bool
	}{
		{name: "disabled"},
		{name: "complete with separate Headless user", channelID: "channel", apiKey: "key", userID: "integration", headlessUserID: "headless"},
		{name: "Headless may use the non-GM write user", channelID: "channel", apiKey: "key", userID: "headless", headlessUserID: "headless"},
		{name: "missing channel", apiKey: "key", userID: "integration", headlessUserID: "headless", wantErr: true},
		{name: "missing key", channelID: "channel", userID: "integration", headlessUserID: "headless", wantErr: true},
		{name: "missing write user", channelID: "channel", apiKey: "key", headlessUserID: "headless", wantErr: true},
		{name: "missing Headless user", channelID: "channel", apiKey: "key", userID: "integration", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDiscordChatWriteConfig(tt.channelID, tt.apiKey, tt.userID, tt.headlessUserID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateDiscordChatWriteConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBearerTokenMiddleware(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	handler := bearerTokenMiddleware("a-test-token-with-more-than-32-characters", next)

	for _, test := range []struct {
		name   string
		header string
		status int
	}{
		{name: "missing", status: http.StatusUnauthorized},
		{name: "wrong", header: "Bearer wrong-token", status: http.StatusUnauthorized},
		{name: "valid", header: "Bearer a-test-token-with-more-than-32-characters", status: http.StatusNoContent},
	} {
		called = false
		request := httptest.NewRequest(http.MethodPost, "/api/integrations/foundry/sync", nil)
		if test.header != "" {
			request.Header.Set("Authorization", test.header)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Errorf("%s: status = %d, want %d", test.name, response.Code, test.status)
		}
		if called != (test.status == http.StatusNoContent) {
			t.Errorf("%s: downstream handler called = %v", test.name, called)
		}
	}
}
