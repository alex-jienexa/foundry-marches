package discordapi

import (
	"testing"

	"github.com/lib/pq"
)

func TestCharacterReleaseConflictMessage(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "open signups", err: &pq.Error{Code: "P0001", Message: "character has open signups; withdraw them before the transfer"}, want: "Сначала отзови активные заявки персонажа."},
		{name: "active expedition", err: &pq.Error{Code: "P0001", Message: "character is on an expedition"}, want: "Сначала выведи персонажа из активной экспедиции."},
		{name: "state transition violation", err: &pq.Error{Code: "23514", Message: "illegal character transition: active -> draft"}, want: ""},
		{name: "unknown database exception", err: &pq.Error{Code: "P0001", Message: "unexpected trigger failure"}, want: ""},
		{name: "non PostgreSQL error", err: testError("connection lost"), want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := characterReleaseConflictMessage(test.err); got != test.want {
				t.Fatalf("characterReleaseConflictMessage() = %q, want %q", got, test.want)
			}
		})
	}
}

type testError string

func (e testError) Error() string { return string(e) }
