package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestAdventureNextStepExplainsLifecycle(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"draft", "отправить на одобрение"},
		{"pending_approval", "Одобрить"},
		{"approved", "Опубликовать"},
		{"published", "Открыть регистрацию"},
		{"registration_open", "закрыть регистрацию"},
		{"registration_closed", "отменить готовность"},
		{"running", "Завершить"},
		{"completed", "конечным"},
		{"cancelled", "отменено"},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			next, explanation := adventureNextStep(tt.status)
			if next == "" || !strings.Contains(strings.ToLower(next+" "+explanation), strings.ToLower(tt.want)) {
				t.Fatalf("adventureNextStep(%q) = %q / %q, want %q", tt.status, next, explanation, tt.want)
			}
		})
	}
}

func TestAdventureManagementButtonsFollowLifecycle(t *testing.T) {
	tests := []struct {
		status  string
		actions []string
	}{
		{"draft", []string{"submit"}},
		{"pending_approval", []string{"approve"}},
		{"approved", []string{"publish"}},
		{"published", []string{"open_registration"}},
		{"registration_open", []string{"close_registration", "start", "announce"}},
		{"registration_closed", []string{"open_registration", "start"}},
		{"running", []string{"complete"}},
		{"completed", nil},
		{"cancelled", nil},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			components := adventureManageComponents("adventure-id", tt.status)
			var got []string
			for _, component := range components {
				row := component.(discordgo.ActionsRow)
				for _, item := range row.Components {
					button := item.(discordgo.Button)
					switch {
					case strings.HasSuffix(button.CustomID, ":submit"):
						got = append(got, "submit")
					case strings.HasSuffix(button.CustomID, ":approve"):
						got = append(got, "approve")
					case strings.HasSuffix(button.CustomID, ":publish"):
						got = append(got, "publish")
					case strings.HasSuffix(button.CustomID, ":open_registration"):
						got = append(got, "open_registration")
					case strings.HasSuffix(button.CustomID, ":close_registration"):
						got = append(got, "close_registration")
					case strings.HasSuffix(button.CustomID, ":start"):
						got = append(got, "start")
					case strings.HasSuffix(button.CustomID, ":complete"):
						got = append(got, "complete")
					case strings.HasPrefix(button.CustomID, "fm-adventure-announce:"):
						got = append(got, "announce")
					}
				}
			}
			if strings.Join(got, ",") != strings.Join(tt.actions, ",") {
				t.Fatalf("buttons = %v, want %v", got, tt.actions)
			}
		})
	}
}

func TestAdventureAnnouncementRequiresOpenRegistrationAndHasSignupButton(t *testing.T) {
	detail := adventureDetails{
		ID: "adventure-id", Title: "Проверка", Description: "Описание приключения",
		Status: "registration_open", MinLevel: 1, MaxLevel: 2, Seats: 2, Occupied: 1,
	}
	embed := adventureAnnouncementEmbed(detail)
	if embed.Title != "Проверка" || !strings.Contains(embed.Description, "Описание приключения") {
		t.Fatalf("unexpected announcement embed: %+v", embed)
	}
	if len(embed.Fields) < 3 || !strings.Contains(embed.Fields[1].Value, "1") {
		t.Fatalf("announcement does not show available seats: %+v", embed.Fields)
	}
	components := adventureAnnouncementComponents(detail.ID)
	if len(components) != 1 {
		t.Fatalf("announcement components = %d, want one row", len(components))
	}
	row := components[0].(discordgo.ActionsRow)
	button := row.Components[0].(discordgo.Button)
	if button.Label != "Записаться" || button.CustomID != "fm-adventure-signup:adventure-id" {
		t.Fatalf("signup button = %+v", button)
	}
}

func TestAdventureScheduleLabelKeepsUnknownDateExplicit(t *testing.T) {
	if got := adventureScheduleLabel(nil, nil); got != "На неопределённый срок" {
		t.Fatalf("unknown schedule label = %q", got)
	}
}

func TestAdventureCommandsExposeManagementAndPlayerAnnouncementFlow(t *testing.T) {
	commands := adventureCommands()
	names := make(map[string]bool, len(commands))
	for _, command := range commands {
		names[command.Name] = true
	}
	for _, name := range []string{"adventure-create", "adventure-manage", "adventure-edit", "adventure-announce", "adventure-reserve", "adventure-apply", "adventure-panel"} {
		if !names[name] {
			t.Errorf("adventure command %q is not registered", name)
		}
	}
}

func TestCommandOptionsReadBooleanValue(t *testing.T) {
	options := []*discordgo.ApplicationCommandInteractionDataOption{
		{Name: "clear_schedule", Type: discordgo.ApplicationCommandOptionBoolean, Value: true},
	}
	if got := commandOptions(options)["clear_schedule"]; got != "true" {
		t.Fatalf("clear_schedule option = %q, want true", got)
	}
}

func TestAdventurePanelControlsExposeQueueAndCapacity(t *testing.T) {
	position := 2
	panel := adventurePanelResponse{
		ID: "adv-1", Title: "Тест", Status: "registration_open",
		Seats: 3, Occupied: 2, Queued: 1,
		Signups: []adventurePanelSignupItem{{
			SignupID: "signup-1", CharacterName: "Герой",
			State: "queued", QueuePosition: &position,
		}},
	}
	rows := adventurePanelComponents(panel)
	if len(rows) != 3 {
		t.Fatalf("panel rows = %d, want controls, reschedule and queue selector", len(rows))
	}
	control := rows[0].(discordgo.ActionsRow)
	if len(control.Components) != 5 {
		t.Fatalf("control buttons = %d, want 5", len(control.Components))
	}
	reschedule := rows[1].(discordgo.ActionsRow).Components[0].(discordgo.Button)
	if reschedule.CustomID != "fm-adventure-reschedule:adv-1" {
		t.Fatalf("reschedule button = %q", reschedule.CustomID)
	}
	menu := rows[2].(discordgo.ActionsRow).Components[0].(discordgo.SelectMenu)
	if menu.CustomID != "fm-adventure-panel:select:adv-1" || len(menu.Options) != 1 {
		t.Fatalf("unexpected queue selector: %+v", menu)
	}
}

func TestAdventurePanelQueueControlsRespectPosition(t *testing.T) {
	position := 2
	rows := adventurePanelSignupComponents("adv-1", adventurePanelSignupItem{
		SignupID: "signup-1", State: "queued", QueuePosition: &position,
	})
	buttons := rows[0].(discordgo.ActionsRow).Components
	if len(buttons) != 4 {
		t.Fatalf("queue buttons = %d, want up/down/remove/back", len(buttons))
	}
	if got := buttons[0].(discordgo.Button).CustomID; got != "fm-adventure-panel:move:adv-1:signup-1:1" {
		t.Fatalf("up button = %q", got)
	}
	if got := buttons[1].(discordgo.Button).CustomID; got != "fm-adventure-panel:move:adv-1:signup-1:3" {
		t.Fatalf("down button = %q", got)
	}
}

func TestAdventureManagementComponentsUseConfirmationAndRescheduleModal(t *testing.T) {
	rows := adventureManageComponents("adv-1", "registration_closed")
	foundReschedule, foundCancel, foundReadiness := false, false, false
	for _, component := range rows {
		row, ok := component.(discordgo.ActionsRow)
		if !ok {
			continue
		}
		for _, child := range row.Components {
			button, ok := child.(discordgo.Button)
			if !ok {
				continue
			}
			switch button.CustomID {
			case "fm-adventure-reschedule:adv-1":
				foundReschedule = true
			case "fm-adventure-confirm:adv-1:cancel":
				foundCancel = true
			case "fm-adventure-confirm:adv-1:cancel_readiness":
				foundReadiness = true
			}
		}
	}
	if !foundReschedule || !foundCancel || !foundReadiness {
		t.Fatalf("missing management modal controls: reschedule=%t cancel=%t readiness=%t", foundReschedule, foundCancel, foundReadiness)
	}
}

func TestAdventureModalTextInputs(t *testing.T) {
	values := adventureModalTextInputs([]discordgo.MessageComponent{
		&discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			&discordgo.TextInput{CustomID: "reason", Value: "Причина переноса"},
			&discordgo.TextInput{CustomID: "starts_at", Value: "2026-12-20T18:00:00+03:00"},
		}},
	})
	if values["reason"] != "Причина переноса" || values["starts_at"] != "2026-12-20T18:00:00+03:00" {
		t.Fatalf("modal values = %#v", values)
	}
}

func TestAdventurePanelSelectorIncludesEveryDisplayedSignupState(t *testing.T) {
	panel := adventurePanelResponse{
		ID: "adv-1",
		Signups: []adventurePanelSignupItem{
			{SignupID: "pending-1", CharacterName: "Ожидает", State: "pending_confirmation"},
			{SignupID: "confirmed-1", CharacterName: "Подтверждён", State: "confirmed"},
			{SignupID: "offered-1", CharacterName: "Предложение", State: "offered"},
			{SignupID: "queued-1", CharacterName: "Очередь", State: "queued"},
		},
	}
	rows := adventurePanelComponents(panel)
	var menu *discordgo.SelectMenu
	for _, component := range rows {
		row, ok := component.(discordgo.ActionsRow)
		if !ok {
			continue
		}
		for _, child := range row.Components {
			if candidate, ok := child.(discordgo.SelectMenu); ok {
				menu = &candidate
			}
		}
	}
	if menu == nil || len(menu.Options) != 4 {
		t.Fatalf("signup selector = %+v, want all four visible states", menu)
	}
	for i, want := range []string{"pending-1", "confirmed-1", "offered-1", "queued-1"} {
		if menu.Options[i].Value != want {
			t.Errorf("option[%d] = %q, want %q", i, menu.Options[i].Value, want)
		}
	}
}

func TestAdventurePanelSignupActionsRespectSupportedTransitions(t *testing.T) {
	for _, state := range []string{"pending_confirmation", "confirmed"} {
		buttons := adventurePanelSignupComponents("adv-1", adventurePanelSignupItem{
			SignupID: "s-1", State: state,
		})[0].(discordgo.ActionsRow).Components
		for _, component := range buttons {
			if strings.Contains(component.(discordgo.Button).CustomID, ":remove:") {
				t.Fatalf("state %q unexpectedly exposes removal", state)
			}
		}
		if len(buttons) != 2 || !buttons[0].(discordgo.Button).Disabled {
			t.Fatalf("state %q should be read-only: %+v", state, buttons)
		}
	}
	for _, state := range []string{"queued", "offered"} {
		buttons := adventurePanelSignupComponents("adv-1", adventurePanelSignupItem{
			SignupID: "s-1", State: state,
		})[0].(discordgo.ActionsRow).Components
		found := false
		for _, component := range buttons {
			if strings.Contains(component.(discordgo.Button).CustomID, ":remove:") {
				found = true
			}
		}
		if !found {
			t.Errorf("state %q is missing supported removal action", state)
		}
	}
}

func TestAdventureAnnouncementCommandAcceptsChannelOption(t *testing.T) {
	var command *discordgo.ApplicationCommand
	for _, candidate := range adventureCommands() {
		if candidate.Name == "adventure-announce" {
			command = candidate
			break
		}
	}
	if command == nil || len(command.Options) != 2 {
		t.Fatalf("announcement command options = %+v", command)
	}
	channel := command.Options[1]
	if channel.Name != "channel" || channel.Type != discordgo.ApplicationCommandOptionChannel ||
		len(channel.ChannelTypes) != 2 || channel.Required {
		t.Fatalf("unexpected optional announcement channel option: %+v", channel)
	}
}

func TestAdventureAnnouncementChannelValidation(t *testing.T) {
	tests := []struct {
		name    string
		channel *discordgo.Channel
		guildID string
		wantErr bool
	}{
		{
			name: "guild text", channel: &discordgo.Channel{
				ID: "c1", GuildID: "g1", Type: discordgo.ChannelTypeGuildText,
			}, guildID: "g1",
		},
		{
			name: "guild news", channel: &discordgo.Channel{
				ID: "c1", GuildID: "g1", Type: discordgo.ChannelTypeGuildNews,
			}, guildID: "g1",
		},
		{
			name: "wrong guild", channel: &discordgo.Channel{
				ID: "c1", GuildID: "g2", Type: discordgo.ChannelTypeGuildText,
			}, guildID: "g1", wantErr: true,
		},
		{
			name: "voice", channel: &discordgo.Channel{
				ID: "c1", GuildID: "g1", Type: discordgo.ChannelTypeGuildVoice,
			}, guildID: "g1", wantErr: true,
		},
		{name: "nil", channel: nil, guildID: "g1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAdventureAnnouncementChannel(tt.channel, tt.guildID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error=%v wantErr=%t", err, tt.wantErr)
			}
		})
	}
}

func TestAdventureAnnouncementPermissionsRequireSendAndEmbed(t *testing.T) {
	required := int64(discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionEmbedLinks)
	if !hasAdventureAnnouncementPermissions(required) {
		t.Fatal("complete permissions rejected")
	}
	for _, missing := range []int64{discordgo.PermissionViewChannel, discordgo.PermissionSendMessages, discordgo.PermissionEmbedLinks} {
		if hasAdventureAnnouncementPermissions(required &^ missing) {
			t.Errorf("permissions accepted without required bit %d", missing)
		}
	}
}

func TestAdventureModalTextInputsDecodeDiscordGoPointerComponents(t *testing.T) {
	var data discordgo.ModalSubmitInteractionData
	payload := []byte(`{"custom_id":"fm-adventure-modal:adv-1:cancel","components":[{"type":1,"components":[{"type":4,"custom_id":"reason","value":"Причина отмены"}]}]}`)
	if err := json.Unmarshal(payload, &data); err != nil {
		t.Fatal(err)
	}
	values := adventureModalTextInputs(data.Components)
	if values["reason"] != "Причина отмены" {
		t.Fatalf("decoded modal reason=%q components=%#v", values["reason"], data.Components)
	}
}

func TestCommandOptionsReadsChannelSnowflake(t *testing.T) {
	options := []*discordgo.ApplicationCommandInteractionDataOption{
		{Name: "channel", Type: discordgo.ApplicationCommandOptionChannel, Value: "123456789012345678"},
	}
	if got := commandOptions(options)["channel"]; got != "123456789012345678" {
		t.Fatalf("channel option = %q", got)
	}
}

func TestAdventureIDOptionsUseTitleAutocomplete(t *testing.T) {
	for _, command := range adventureCommands() {
		for _, option := range command.Options {
			if option.Name != "adventure_id" {
				continue
			}
			if !option.Autocomplete {
				t.Errorf("/%s adventure_id must use autocomplete", command.Name)
			}
			if strings.Contains(strings.ToLower(option.Description), "uuid") ||
				strings.Contains(strings.ToLower(option.Description), "id приключения") {
				t.Errorf("/%s still exposes internal adventure ID wording: %q", command.Name, option.Description)
			}
		}
	}
}
