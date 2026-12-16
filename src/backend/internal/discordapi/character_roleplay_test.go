package discordapi

import (
	"encoding/json"
	"testing"
)

func TestCharacterRoleplayRosterResponseIncludesManageCapability(t *testing.T) {
	for _, canManage := range []bool{false, true} {
		encoded, err := json.Marshal(characterRoleplayRosterResponse{Actors: []roleplayActor{}, CanManage: canManage})
		if err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			t.Fatal(err)
		}
		value, ok := decoded["can_manage"].(bool)
		if !ok || value != canManage {
			t.Fatalf("can_manage = %v, want %v", decoded["can_manage"], canManage)
		}
	}
}
