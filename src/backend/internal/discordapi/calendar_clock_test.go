package discordapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseCalendarDay(t *testing.T) {
	for _, test := range []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "current day", input: "871712", want: 871712},
		{name: "negative day", input: "-32850", want: -32850},
		{name: "epoch", input: "0", want: 0},
		{name: "empty", input: "", wantErr: true},
		{name: "invalid", input: "yesterday", wantErr: true},
		{name: "overflow", input: "9223372036854775808", wantErr: true},
		{name: "minimum int64", input: "-9223372036854775808", want: -9223372036854775808},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCalendarDay(test.input)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseCalendarDay(%q) error=%v, wantErr=%v", test.input, err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Fatalf("parseCalendarDay(%q)=%d, want %d", test.input, got, test.want)
			}
		})
	}
}

func TestCalendarClockSetRequestDecode(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, CalendarClockSetPath,
		strings.NewReader(`{"guild_id":"guild-1","discord_user_id":"gm-1","discord_role_ids":["gm-role"],"expected_current_day":"871712","absolute_day":"871713","reason":"Переход к следующему дню"}`))
	rec := httptest.NewRecorder()
	var decoded calendarClockSetRequest
	if !decodeRequest(rec, req, &decoded) {
		t.Fatalf("decodeRequest rejected clock payload: %s", rec.Body.String())
	}
	if decoded.ExpectedCurrentDay != "871712" || decoded.AbsoluteDay != "871713" ||
		decoded.Reason != "Переход к следующему дню" || decoded.DiscordUserID != "gm-1" {
		t.Fatalf("decoded clock request = %+v", decoded)
	}
}
