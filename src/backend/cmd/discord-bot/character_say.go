package main

import (
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
)

type roleplayActor struct {
	ActorUUID string `json:"actor_uuid"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Image     string `json:"image,omitempty"`
}

const masterRoleplaySpeakerValue = "__master__"

type roleplayActorList struct {
	Actors    []roleplayActor `json:"actors"`
	CanManage bool            `json:"can_manage"`
}

func roleplayMasterAvatarURL(user *discordgo.User) string {
	if user == nil {
		return ""
	}
	return user.AvatarURL("256")
}

func autoSelectRoleplayActor(actors []roleplayActor, canManage bool) (roleplayActor, bool) {
	if canManage {
		return roleplayActor{}, false
	}
	return soleRoleplayActor(actors)
}

func soleRoleplayActor(actors []roleplayActor) (roleplayActor, bool) {
	if len(actors) != 1 || actors[0].ActorUUID == "" {
		return roleplayActor{}, false
	}
	return actors[0], true
}

type pendingRoleplayMessage struct {
	DiscordUserID string
	GuildID       string
	ActorUUID     string
	Message       string
	ExpiresAt     time.Time
}

func validateRoleplayChannelConfig(roleplayChannelID, chatChannelID, adminChannelID string) error {
	if roleplayChannelID == "" {
		return nil
	}
	if roleplayChannelID == chatChannelID || roleplayChannelID == adminChannelID {
		return fmt.Errorf("DISCORD_ROLEPLAY_CHANNEL_ID must be different from DISCORD_CHAT_CHANNEL_ID and DISCORD_ADMIN_CHANNEL_ID")
	}
	return nil
}

func characterSayCommand() *discordgo.ApplicationCommand {
	return characterSayCommandNamed("character-say")
}

func sayCommand() *discordgo.ApplicationCommand {
	return characterSayCommandNamed("say")
}

func characterSayCommandNamed(name string) *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        name,
		Description: "Отправить RP-сообщение от персонажа или Мастера",
		Options: []*discordgo.ApplicationCommandOption{
			{Name: "message", Description: "Сообщение с поддержкой форматирования Discord", Type: discordgo.ApplicationCommandOptionString, Required: true, MaxLength: 2000},
			{Name: "character", Description: "Персонаж или Мастер (для GM с foundry.manage)", Type: discordgo.ApplicationCommandOptionString, Required: false, Autocomplete: true},
		},
	}
}

func (b *bot) handleCharacterSayAutocomplete(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	query := ""
	for _, option := range data.Options {
		if option.Focused {
			query = option.StringValue()
			break
		}
	}
	choices := make([]*discordgo.ApplicationCommandOptionChoice, 0, 25)
	if b.roleplayChannelID != "" {
		u := interactionUser(i)
		if u != nil {
			var result roleplayActorList
			payload := struct {
				identity
				Action string `json:"action"`
				Query  string `json:"query"`
			}{b.identity(i, u), "list", query}
			if err := b.post(CharacterRoleplayPath, payload, &result); err != nil {
				log.Printf("Discord character autocomplete failed: %v", err)
			} else {
				if result.CanManage && (query == "" || strings.Contains(strings.ToLower("Мастер"), strings.ToLower(query))) {
					choices = append(choices, &discordgo.ApplicationCommandOptionChoice{Name: "Мастер", Value: masterRoleplaySpeakerValue})
				}
				for _, actor := range result.Actors {
					label := actor.Name
					if actor.Status == "npc" {
						label += " · NPC"
					}
					label = truncateButtonLabel(label)
					if label == "" || actor.ActorUUID == "" {
						continue
					}
					choices = append(choices, &discordgo.ApplicationCommandOptionChoice{Name: label, Value: actor.ActorUUID})
					if len(choices) == 25 {
						break
					}
				}
			}
		}
	}
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionApplicationCommandAutocompleteResult,
		Data: &discordgo.InteractionResponseData{Choices: choices},
	})
}

func (b *bot) handleCharacterSay(s *discordgo.Session, i *discordgo.InteractionCreate, id identity) {
	if b.roleplayChannelID == "" {
		b.edit(s, i, "Ролевой чат не настроен. Мастеру нужно задать DISCORD_ROLEPLAY_CHANNEL_ID.", nil)
		return
	}
	options := commandOptions(i.ApplicationCommandData().Options)
	actorUUID := strings.TrimSpace(options["character"])
	message := options["message"]
	if strings.TrimSpace(message) == "" {
		b.edit(s, i, "Напиши непустое сообщение.", nil)
		return
	}
	if utf8.RuneCountInString(message) > 2000 {
		b.edit(s, i, "Сообщение превышает лимит Discord в 2000 символов. Сократи его и повтори команду.", nil)
		return
	}
	if actorUUID == masterRoleplaySpeakerValue {
		if i.ChannelID != b.roleplayChannelID {
			if _, err := b.requireMasterRoleplayPermission(id); err != nil {
				b.edit(s, i, "Писать от имени Мастера могут только пользователи с правом foundry.manage.", nil)
				return
			}
			b.offerRoleplayRepost(s, i, masterRoleplaySpeakerValue, message)
			return
		}
		if err := b.publishMasterRoleplayMessage(s, id, message, b.roleplayChannelID); err != nil {
			log.Printf("Discord master roleplay publish failed: %v", err)
			b.edit(s, i, "Не удалось опубликовать сообщение от имени Мастера. Проверь права бота в ролевом канале.", nil)
			return
		}
		if err := s.InteractionResponseDelete(i.Interaction); err != nil {
			log.Printf("Discord master roleplay acknowledgement cleanup failed: %v", err)
		}
		return
	}
	if actorUUID == "" {
		var result roleplayActorList
		payload := struct {
			identity
			Action string `json:"action"`
		}{id, "list"}
		if err := b.post(CharacterRoleplayPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось определить доступных персонажей: "+err.Error(), nil)
			return
		}
		if len(result.Actors) == 0 && !result.CanManage {
			b.edit(s, i, "Нет доступных активных персонажей. Зарегистрируйся командой /register и привяжи персонажа через /character-connect.", nil)
			return
		}
		if actor, ok := autoSelectRoleplayActor(result.Actors, result.CanManage); ok {
			actorUUID = actor.ActorUUID
		} else {
			// A GM has an additional valid speaker (Мастер), so selection is required.
			b.offerRoleplayCharacterSelection(s, i, result.Actors, message, result.CanManage)
			return
		}
	}
	if i.ChannelID != b.roleplayChannelID {
		b.offerRoleplayRepost(s, i, actorUUID, message)
		return
	}
	// The main interaction dispatcher already deferred this command ephemerally.
	// Publish now, then remove that original response to keep successful sends silent.
	_, err := b.publishRoleplayMessage(s, id, actorUUID, message, b.roleplayChannelID)
	if err != nil {
		log.Printf("Discord character roleplay publish failed: %v", err)
		b.edit(s, i, "Не удалось опубликовать сообщение от лица персонажа. Проверь доступ к персонажу и права бота в ролевом канале.", nil)
		return
	}
	if err := s.InteractionResponseDelete(i.Interaction); err != nil {
		log.Printf("Discord character roleplay acknowledgement cleanup failed: %v", err)
	}
}

func roleplaySpeakerOptions(actors []roleplayActor, includeMaster bool) []discordgo.SelectMenuOption {
	options := make([]discordgo.SelectMenuOption, 0, len(actors)+1)
	if includeMaster {
		options = append(options, discordgo.SelectMenuOption{Label: "Мастер", Value: masterRoleplaySpeakerValue, Description: "Общее сообщение от имени Мастера"})
	}
	for _, actor := range actors {
		if actor.ActorUUID == "" || len(options) == 25 {
			continue
		}
		label := actor.Name
		if actor.Status == "npc" {
			label += " · NPC"
		}
		options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(label), Value: actor.ActorUUID})
	}
	return options
}

func (b *bot) offerRoleplayCharacterSelection(s *discordgo.Session, i *discordgo.InteractionCreate, actors []roleplayActor, message string, includeMaster bool) {
	u := interactionUser(i)
	if u == nil {
		b.edit(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key, err := randomKey()
	if err != nil {
		b.edit(s, i, "Не удалось подготовить выбор персонажа.", nil)
		return
	}
	options := roleplaySpeakerOptions(actors, includeMaster)
	if len(options) == 0 {
		b.edit(s, i, "Нет доступных персонажей для выбора. Проверь привязку или права доступа.", nil)
		return
	}
	b.mu.Lock()
	if b.pendingRoleplayMessages == nil {
		b.pendingRoleplayMessages = make(map[string]pendingRoleplayMessage)
	}
	now := time.Now()
	for existingKey, pending := range b.pendingRoleplayMessages {
		if now.After(pending.ExpiresAt) {
			delete(b.pendingRoleplayMessages, existingKey)
		}
	}
	if len(b.pendingRoleplayMessages) >= 100 {
		b.mu.Unlock()
		b.edit(s, i, "Слишком много ожидающих действий. Подожди немного и повтори команду.", nil)
		return
	}
	b.pendingRoleplayMessages[key] = pendingRoleplayMessage{
		DiscordUserID: u.ID, GuildID: i.GuildID, Message: message, ExpiresAt: now.Add(5 * time.Minute),
	}
	b.mu.Unlock()
	minValues := 1
	components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-roleplay-character:" + key,
			Placeholder: "Выбери персонажа", MinValues: &minValues, MaxValues: 1, Options: options},
	}}}
	b.edit(s, i, "Выбери автора сообщения. Вариант «Мастер» предназначен для общих описаний и результатов; публикация произойдёт только после выбора.", components)
}

func (b *bot) handleRoleplayCharacterSelect(s *discordgo.Session, i *discordgo.InteractionCreate) {
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-roleplay-character:")
	u := interactionUser(i)
	if key == "" || u == nil || len(i.MessageComponentData().Values) != 1 {
		b.reply(s, i, "Выбор персонажа некорректен. Повтори /say.", nil)
		return
	}
	b.mu.Lock()
	pending, exists := b.pendingRoleplayMessages[key]
	if exists {
		delete(b.pendingRoleplayMessages, key)
	}
	b.mu.Unlock()
	if !exists || pending.DiscordUserID != u.ID || pending.GuildID != i.GuildID || time.Now().After(pending.ExpiresAt) {
		b.reply(s, i, "Выбор устарел или принадлежит другому пользователю. Повтори /say.", nil)
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	actorUUID := i.MessageComponentData().Values[0]
	if actorUUID == masterRoleplaySpeakerValue {
		id := b.identity(i, u)
		if i.ChannelID != b.roleplayChannelID {
			if _, err := b.requireMasterRoleplayPermission(id); err != nil {
				b.edit(s, i, "Писать от имени Мастера могут только пользователи с правом foundry.manage.", nil)
				return
			}
			b.offerRoleplayRepost(s, i, masterRoleplaySpeakerValue, pending.Message)
			return
		}
		if err := b.publishMasterRoleplayMessage(s, id, pending.Message, b.roleplayChannelID); err != nil {
			log.Printf("Discord selected master roleplay publish failed: %v", err)
			b.edit(s, i, "Не удалось опубликовать сообщение от имени Мастера. Проверь права бота.", nil)
			return
		}
		if err := s.InteractionResponseDelete(i.Interaction); err != nil {
			log.Printf("Discord master roleplay selection acknowledgement cleanup failed: %v", err)
		}
		return
	}
	if i.ChannelID != b.roleplayChannelID {
		b.offerRoleplayRepost(s, i, actorUUID, pending.Message)
		return
	}
	if _, err := b.publishRoleplayMessage(s, b.identity(i, u), actorUUID, pending.Message, b.roleplayChannelID); err != nil {
		log.Printf("Discord selected character roleplay publish failed: %v", err)
		b.edit(s, i, "Не удалось опубликовать сообщение от лица персонажа. Проверь доступ к персонажу и права бота.", nil)
		return
	}
	if err := s.InteractionResponseDelete(i.Interaction); err != nil {
		log.Printf("Discord roleplay selection acknowledgement cleanup failed: %v", err)
	}
}

// offerRoleplayRepost keeps a wrong-channel command private and requires an
// explicit confirmation before publishing its content to the dedicated channel.
func (b *bot) offerRoleplayRepost(s *discordgo.Session, i *discordgo.InteractionCreate, actorUUID, message string) {
	key, err := randomKey()
	if err != nil {
		b.edit(s, i, "Не удалось подготовить подтверждение публикации.", nil)
		return
	}
	u := interactionUser(i)
	if u == nil {
		b.edit(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	b.mu.Lock()
	if b.pendingRoleplayMessages == nil {
		b.pendingRoleplayMessages = make(map[string]pendingRoleplayMessage)
	}
	now := time.Now()
	for existingKey, pending := range b.pendingRoleplayMessages {
		if now.After(pending.ExpiresAt) {
			delete(b.pendingRoleplayMessages, existingKey)
		}
	}
	if len(b.pendingRoleplayMessages) >= 100 {
		b.mu.Unlock()
		b.edit(s, i, "Слишком много ожидающих подтверждений публикации. Подожди немного или повтори команду в ролевом канале.", nil)
		return
	}
	b.pendingRoleplayMessages[key] = pendingRoleplayMessage{
		DiscordUserID: u.ID,
		GuildID:       i.GuildID,
		ActorUUID:     actorUUID,
		Message:       message,
		ExpiresAt:     now.Add(5 * time.Minute),
	}
	b.mu.Unlock()

	channelURL := fmt.Sprintf("https://discord.com/channels/%s/%s", i.GuildID, b.roleplayChannelID)
	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Опубликовать в ролевом чате", Style: discordgo.PrimaryButton, CustomID: "fm-roleplay-publish:" + key},
			discordgo.Button{Label: "Открыть ролевой чат", Style: discordgo.LinkButton, URL: channelURL},
		}},
	}
	b.edit(s, i, fmt.Sprintf("Команда вызвана не в ролевом канале. Сообщение **не опубликовано**. Отправить его от выбранного автора в <#%s>? Подтверждение действует 5 минут.", b.roleplayChannelID), components)
}

func (b *bot) handleRoleplayPublishConfirm(s *discordgo.Session, i *discordgo.InteractionCreate) {
	parts := strings.SplitN(i.MessageComponentData().CustomID, ":", 2)
	if len(parts) != 2 || parts[1] == "" {
		b.reply(s, i, "Некорректное подтверждение публикации.", nil)
		return
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	b.mu.Lock()
	pending, exists := b.pendingRoleplayMessages[parts[1]]
	if exists {
		delete(b.pendingRoleplayMessages, parts[1])
	}
	b.mu.Unlock()
	if !exists || pending.DiscordUserID != u.ID || pending.GuildID != i.GuildID || time.Now().After(pending.ExpiresAt) {
		b.reply(s, i, "Подтверждение устарело или принадлежит другому пользователю. Повтори команду в нужном канале.", nil)
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	}); err != nil {
		log.Printf("Discord roleplay repost acknowledgement failed: %v", err)
		return
	}
	var publishErr error
	if pending.ActorUUID == masterRoleplaySpeakerValue {
		publishErr = b.publishMasterRoleplayMessage(s, b.identity(i, u), pending.Message, b.roleplayChannelID)
	} else {
		_, publishErr = b.publishRoleplayMessage(s, b.identity(i, u), pending.ActorUUID, pending.Message, b.roleplayChannelID)
	}
	if publishErr != nil {
		log.Printf("Discord confirmed roleplay repost failed: %v", publishErr)
		b.edit(s, i, "Не удалось опубликовать сообщение. Повтори команду в ролевом канале.", nil)
		return
	}
	if err := s.InteractionResponseDelete(i.Interaction); err != nil {
		log.Printf("Discord roleplay repost confirmation cleanup failed: %v", err)
	}
}

func (b *bot) publishRoleplayMessage(s *discordgo.Session, id identity, actorUUID, message, channelID string) (string, error) {
	var actor roleplayActor
	payload := struct {
		identity
		Action    string `json:"action"`
		ActorUUID string `json:"actor_uuid"`
	}{id, "resolve", actorUUID}
	if err := b.post(CharacterRoleplayPath, payload, &actor); err != nil {
		return "", fmt.Errorf("confirm character ownership: %w", err)
	}
	if actor.Name == "" {
		return "", fmt.Errorf("Foundry Actor has no name")
	}
	if err := b.sendRoleplayWebhook(s, channelID, actor.Name, actor.Image, message); err != nil {
		return "", err
	}
	return actor.Name, nil
}

func (b *bot) requireMasterRoleplayPermission(id identity) (bool, error) {
	var result roleplayActorList
	payload := struct {
		identity
		Action string `json:"action"`
	}{id, "list"}
	if err := b.post(CharacterRoleplayPath, payload, &result); err != nil {
		return false, err
	}
	if !result.CanManage {
		return false, fmt.Errorf("missing permission: foundry.manage")
	}
	return true, nil
}

func (b *bot) publishMasterRoleplayMessage(s *discordgo.Session, id identity, message, channelID string) error {
	if _, err := b.requireMasterRoleplayPermission(id); err != nil {
		return err
	}
	var user *discordgo.User
	if s != nil && s.State != nil {
		user = s.State.User
	}
	return b.sendRoleplayWebhook(s, channelID, "Мастер", roleplayMasterAvatarURL(user), message)
}

func (b *bot) publishFoundryRoleplayMessage(s *discordgo.Session, alias, message string) error {
	var actor roleplayActor
	payload := struct {
		Action     string `json:"action"`
		ActorAlias string `json:"actor_alias"`
	}{"public_resolve", alias}
	if err := b.post(CharacterRoleplayPath, payload, &actor); err != nil {
		return fmt.Errorf("resolve public Foundry speaker: %w", err)
	}
	return b.sendRoleplayWebhook(s, b.roleplayChannelID, alias, actor.Image, message)
}

func (b *bot) sendRoleplayWebhook(s *discordgo.Session, channelID, username, image, message string) error {
	webhook, err := s.WebhookCreate(channelID, "FoundryMarches Roleplay", "")
	if err != nil {
		log.Printf("Discord roleplay webhook creation failed in channel %s: %v", channelID, err)
		return fmt.Errorf("create roleplay webhook: %w", err)
	}
	params := &discordgo.WebhookParams{
		Content:         message,
		Username:        truncateButtonLabel(username),
		AvatarURL:       b.roleplayAvatarURL(image),
		AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}},
	}
	_, sendErr := s.WebhookExecute(webhook.ID, webhook.Token, true, params)
	_, deleteErr := s.WebhookDeleteWithToken(webhook.ID, webhook.Token)
	if deleteErr != nil {
		log.Printf("Discord roleplay temporary webhook cleanup failed webhook=%s: %v", webhook.ID, deleteErr)
	}
	if sendErr != nil {
		return fmt.Errorf("execute roleplay webhook: %w", sendErr)
	}
	return nil
}

// roleplayAvatarURL accepts only HTTP(S) URLs or paths relative to the configured
// public Foundry base URL. Arbitrary schemes are rejected before reaching Discord.
func (b *bot) roleplayAvatarURL(image string) string {
	image = strings.TrimSpace(image)
	if image == "" {
		return ""
	}
	if parsed, err := url.Parse(image); err == nil && parsed.IsAbs() {
		if parsed.Scheme == "https" || parsed.Scheme == "http" {
			return image
		}
		return ""
	}
	if b.foundryPublicBaseURL == "" {
		return ""
	}
	if strings.HasPrefix(image, "/") {
		return strings.TrimRight(b.foundryPublicBaseURL, "/") + image
	}
	return strings.TrimRight(b.foundryPublicBaseURL, "/") + "/" + image
}

func (b *bot) openCharacterCardSayModal(s *discordgo.Session, i *discordgo.InteractionCreate, key string) {
	modal := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "fm-character-card-say-modal:" + key,
			Title:    "Сообщение от персонажа",
			Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.TextInput{CustomID: "message", Label: "Текст сообщения", Style: discordgo.TextInputParagraph, Placeholder: "Что говорит или делает персонаж?", Required: true, MinLength: 1, MaxLength: 2000},
			}}},
		},
	}
	if err := s.InteractionRespond(i.Interaction, modal); err != nil {
		log.Printf("Discord character card say modal failed: %v", err)
	}
}

// handleCharacterCardSayModal publishes through the same Backend ownership
// resolution and webhook path as /say. The opaque flow key never exposes an
// Actor UUID in Discord component data.
func (b *bot) handleCharacterCardSayModal(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.ModalSubmitData()
	if !strings.HasPrefix(data.CustomID, "fm-character-card-say-modal:") {
		return false
	}
	u := interactionUser(i)
	key := strings.TrimPrefix(data.CustomID, "fm-character-card-say-modal:")
	if u == nil || key == "" {
		b.reply(s, i, "Не удалось определить пользователя или персонажа. Открой карточку заново.", nil)
		return true
	}
	b.mu.Lock()
	flow, exists := b.flows[key]
	valid := exists && flow.mode == "detail" && flow.stage == "details" &&
		flow.discordID == u.ID && flow.guildID == i.GuildID && time.Now().Before(flow.expiresAt)
	actorUUID := ""
	if valid {
		actorUUID = flow.actorUUID
	}
	b.mu.Unlock()
	if !valid || actorUUID == "" {
		b.reply(s, i, "Карточка устарела или больше недоступна. Открой персонажа заново.", nil)
		return true
	}
	values := adventureModalTextInputs(data.Components)
	message := strings.TrimSpace(values["message"])
	if message == "" {
		b.reply(s, i, "Сообщение не должно быть пустым.", nil)
		return true
	}
	if utf8.RuneCountInString(message) > 2000 {
		b.reply(s, i, "Сообщение превышает лимит Discord в 2000 символов.", nil)
		return true
	}
	if b.roleplayChannelID == "" {
		b.reply(s, i, "Ролевой чат не настроен. Мастеру нужно задать DISCORD_ROLEPLAY_CHANNEL_ID.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return true
	}
	if i.ChannelID != b.roleplayChannelID {
		b.offerRoleplayRepost(s, i, actorUUID, message)
		return true
	}
	if _, err := b.publishRoleplayMessage(s, b.identity(i, u), actorUUID, message, b.roleplayChannelID); err != nil {
		log.Printf("Discord character card roleplay publish failed: %v", err)
		b.edit(s, i, "Не удалось опубликовать сообщение от лица персонажа. Проверь доступ к персонажу и права бота.", nil)
		return true
	}
	if err := s.InteractionResponseDelete(i.Interaction); err != nil {
		log.Printf("Discord character card roleplay acknowledgement cleanup failed: %v", err)
	}
	return true
}
