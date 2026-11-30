package discordapi

import (
	"strings"
	"testing"
)

func TestFormatDiscordChatMessageEscapesHTMLAndKeepsLineBreaks(t *testing.T) {
	got, err := formatDiscordChatMessage("Player <GM>", "Hello <script>alert(1)</script>\nsecond line & @everyone")
	if err != nil {
		t.Fatal(err)
	}
	want := "<strong>[Player &lt;GM&gt;]</strong>: Hello &lt;script&gt;alert(1)&lt;/script&gt;<br>second line &amp; @everyone"
	if got != want {
		t.Fatalf("formatted message = %q, want %q", got, want)
	}
}

func TestFormatDiscordChatMessageValidatesInput(t *testing.T) {
	tests := []struct {
		name, username, content string
	}{
		{name: "empty username", username: " ", content: "hello"},
		{name: "empty content", username: "Player", content: "  "},
		{name: "too long content", username: "Player", content: strings.Repeat("x", 2001)},
		{name: "control character", username: "Player", content: "hello\x00world"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := formatDiscordChatMessage(test.username, test.content); err == nil {
				t.Fatal("formatDiscordChatMessage error = nil, want validation error")
			}
		})
	}
}

func TestIsDiscordSnowflake(t *testing.T) {
	for _, value := range []string{"12345678901234567", "12345678901234567890"} {
		if !isDiscordSnowflake(value) {
			t.Errorf("isDiscordSnowflake(%q) = false", value)
		}
	}
	for _, value := range []string{"", "123", "1234567890123456", "123456789012345678901", "12345678901234567x"} {
		if isDiscordSnowflake(value) {
			t.Errorf("isDiscordSnowflake(%q) = true", value)
		}
	}
}
