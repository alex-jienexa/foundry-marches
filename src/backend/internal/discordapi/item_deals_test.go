package discordapi

import (
	"database/sql"
	"testing"
)

func TestItemDealTransitionAllowed(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		userID    string
		player    string
		counter   string
		gm        sql.NullString
		canManage bool
		want      bool
	}{
		{name: "player can reject", mode: "exchange", userID: "player", player: "player", counter: "counter", want: true},
		{name: "counterparty can cancel", mode: "exchange", userID: "counter", player: "player", counter: "counter", want: true},
		{name: "unrelated user cannot transition", mode: "exchange", userID: "stranger", player: "player", counter: "counter", want: false},
		{name: "GM of adventure can transition GM deal", mode: "gm", userID: "gm", player: "player", gm: sql.NullString{String: "gm", Valid: true}, canManage: true, want: true},
		{name: "GM role without adventure ownership is insufficient", mode: "gm", userID: "other-gm", player: "player", gm: sql.NullString{String: "gm", Valid: true}, canManage: true, want: false},
		{name: "adventure GM without manage permission is insufficient", mode: "gm", userID: "gm", player: "player", gm: sql.NullString{String: "gm", Valid: true}, canManage: false, want: false},
		{name: "GM cannot transition ordinary exchange", mode: "exchange", userID: "gm", player: "player", counter: "counter", gm: sql.NullString{String: "gm", Valid: true}, canManage: true, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := itemDealTransitionAllowed(test.mode, test.userID, test.player, test.counter, test.gm, test.canManage)
			if got != test.want {
				t.Fatalf("itemDealTransitionAllowed() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestItemDealLineTarget(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		side      string
		requested string
		player    string
		counter   sql.NullString
		want      string
		valid     bool
	}{
		{name: "player offers item to GM", mode: "gm", side: "player", player: "00000000-0000-4000-8000-000000000001", want: "", valid: true},
		{name: "GM catalog offer defaults to player", mode: "gm", side: "gm", player: "00000000-0000-4000-8000-000000000001", want: "00000000-0000-4000-8000-000000000001", valid: true},
		{name: "counterparty exchange offer targets player", mode: "exchange", side: "counterparty", player: "00000000-0000-4000-8000-000000000001", want: "00000000-0000-4000-8000-000000000001", valid: true},
		{name: "player exchange offer targets counterparty", mode: "exchange", side: "player", player: "00000000-0000-4000-8000-000000000001", counter: sql.NullString{String: "00000000-0000-4000-8000-000000000002", Valid: true}, want: "00000000-0000-4000-8000-000000000002", valid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, valid := itemDealLineTarget(test.mode, test.side, test.requested, test.player, test.counter)
			if got != test.want || valid != test.valid {
				t.Fatalf("itemDealLineTarget() = (%q, %t), want (%q, %t)", got, valid, test.want, test.valid)
			}
		})
	}
}

func TestItemDealEditAllowed(t *testing.T) {
	tests := []struct {
		name, user, initiator string
		want                  bool
	}{
		{name: "initiator can edit", user: "initiator", initiator: "initiator", want: true},
		{name: "recipient cannot edit", user: "recipient", initiator: "initiator", want: false},
		{name: "unrelated user cannot edit", user: "stranger", initiator: "initiator", want: false},
		{name: "empty identity cannot edit", user: "", initiator: "", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := itemDealEditAllowed(test.user, test.initiator); got != test.want {
				t.Fatalf("itemDealEditAllowed() = %t, want %t", got, test.want)
			}
		})
	}
}
