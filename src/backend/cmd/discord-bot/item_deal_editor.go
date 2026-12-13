package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

func (b *bot) handleItemDealLineSelect(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-deal-line:")
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && key != "" && flow.mode == "deal-edit" && flow.stage == "line" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid && len(i.MessageComponentData().Values) == 1 {
		flow.dealLineID = i.MessageComponentData().Values[0]
		flow.stage = "edit-actions"
	} else {
		valid = false
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Редактор устарел или принадлежит другому пользователю. Открой карточку сделки заново.", nil)
		return
	}
	components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Изменить количество", Style: discordgo.PrimaryButton, CustomID: "fm-deal-edit-quantity:" + key},
		discordgo.Button{Label: "Удалить позицию", Style: discordgo.DangerButton, CustomID: "fm-deal-remove:" + key},
	}}}
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{
		Content: "Позиция выбрана. Изменение создаст новую редакцию; участникам потребуется подтвердить её заново.",
		Components: components,
	}})
}

func (b *bot) handleItemDealEditQuantity(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-deal-edit-quantity:")
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-edit" && flow.stage == "edit-actions" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Редактор устарел. Открой сделку заново.", nil)
		return
	}
	modal := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseModal, Data: &discordgo.InteractionResponseData{
		CustomID: "fm-deal-edit-modal:" + key, Title: "Новое количество",
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.TextInput{CustomID: "quantity", Label: "Количество (1–999)", Style: discordgo.TextInputShort, Placeholder: "1", Required: true, MinLength: 1, MaxLength: 3},
		}}},
	}}
	if err := s.InteractionRespond(i.Interaction, modal); err != nil {
		b.reply(s, i, "Не удалось открыть форму количества.", nil)
	}
}

func (b *bot) handleItemDealRemove(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-deal-remove:")
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-edit" && flow.stage == "edit-actions" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid {
		delete(b.flows, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Редактор устарел. Открой сделку заново.", nil)
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	id := b.identity(i, u)
	var card itemDealCard
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
		"action": "remove", "deal_id": flow.dealID, "revision": flow.dealRevision, "line_id": flow.dealLineID}
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Не удалось удалить позицию: "+err.Error(), nil)
		return
	}
	b.renderItemDeal(s, i, id, card, fmt.Sprintf("Опубликована редакция №%d. Предыдущие подтверждения сброшены.", card.Revision))
	b.notifyItemDealParticipant(s, card, id.DiscordUserID, fmt.Sprintf("Инициатор опубликовал новую редакцию №%d сделки.", card.Revision))
}

func (b *bot) handleItemDealModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.ModalSubmitData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) != 2 || parts[0] != "fm-deal-edit-modal" {
		return false
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	key := parts[1]
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-edit" && flow.stage == "edit-actions" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid {
		delete(b.flows, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Форма устарела или принадлежит другому пользователю. Открой сделку заново.", nil)
		return true
	}
	values := adventureModalTextInputs(data.Components)
	quantity, err := strconv.Atoi(strings.TrimSpace(values["quantity"]))
	if err != nil || quantity < 1 || quantity > 999 {
		b.reply(s, i, "Количество должно быть от 1 до 999.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
		return true
	}
	id := b.identity(i, u)
	var card itemDealCard
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
		"action": "quantity", "deal_id": flow.dealID, "revision": flow.dealRevision, "line_id": flow.dealLineID, "quantity": quantity}
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Не удалось изменить количество: "+err.Error(), nil)
		return true
	}
	b.renderItemDeal(s, i, id, card, fmt.Sprintf("Опубликована редакция №%d. Предыдущие подтверждения сброшены.", card.Revision))
	b.notifyItemDealParticipant(s, card, id.DiscordUserID, fmt.Sprintf("Инициатор опубликовал новую редакцию №%d сделки.", card.Revision))
	return true
}
