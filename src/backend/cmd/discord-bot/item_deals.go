package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const ItemDealsPath = "/api/internal/discord/item-deals"

type itemDealCard struct {
	DealID             string `json:"deal_id"`
	Mode               string `json:"mode"`
	Status             string `json:"status"`
	Revision           int    `json:"revision"`
	PlayerUserID       string `json:"player_user_id"`
	CounterpartyUserID string `json:"counterparty_user_id"`
	InitiatorUserID string `json:"initiator_user_id"`
	ExpiresAt string `json:"expires_at"`
	Items              []struct {
		ID                string `json:"id"`
		SourceSide        string `json:"source_side"`
		SourceCharacterID string `json:"source_character_id"`
		TargetCharacterID string `json:"target_character_id"`
		SourceCharacterName string `json:"source_character_name"`
		TargetCharacterName string `json:"target_character_name"`
		ItemUUID          string `json:"item_uuid"`
		ItemName          string `json:"item_name"`
		Quantity          int    `json:"quantity"`
		SourceKind        string `json:"source_kind"`
	} `json:"items"`
	ApprovedBy        []string `json:"approved_by"`
	ItemsReserved     bool     `json:"items_reserved"`
	RemoveToGMEnabled bool     `json:"remove_to_gm_enabled"`
}

type itemDealList struct {
	Deals []struct {
		ID        string `json:"id"`
		Mode      string `json:"mode"`
		Revision  int    `json:"revision"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		ExpiresAt string `json:"expires_at"`
	} `json:"deals"`
}

func (b *bot) createItemDealCommand(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, opts map[string]string) {
	quantity, err := strconv.Atoi(opts["quantity"])
	if err != nil || quantity < 1 || quantity > 999 {
		b.edit(s, i, "Количество должно быть от 1 до 999.", nil)
		return
	}
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
		"action": "create", "mode": opts["mode"], "adventure_id": opts["adventure_id"], "source_character_id": opts["source_character_id"],
		"target_character_id": opts["target_character_id"], "item_uuid": opts["item_uuid"], "item_name": opts["item_name"], "quantity": quantity}
	var card itemDealCard
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Не удалось создать сделку: "+err.Error(), nil)
		return
	}
	b.renderItemDeal(s, i, id, card, "Предложение создано. Предметы остаются в инвентарях до согласия обеих сторон.")
}

func (b *bot) listItemDealsCommand(s *discordgo.Session, i *discordgo.InteractionCreate, id identity) {
	var out itemDealList
	if err := b.post(ItemDealsPath, map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": "list"}, &out); err != nil {
		b.edit(s, i, "Не удалось получить сделки: "+err.Error(), nil)
		return
	}
	if len(out.Deals) == 0 {
		b.edit(s, i, "У тебя пока нет переговорных сделок.", nil)
		return
	}
	lines := make([]string, 0, len(out.Deals))
	components := []discordgo.MessageComponent{}
	for n, d := range out.Deals {
		if n == 5 {
			break
		}
		lines = append(lines, fmt.Sprintf("**Сделка %d** · %s · редакция %d · %s", n+1, itemDealModeLabel(d.Mode), d.Revision, itemDealStatusLabel(d.Status)))
		components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{Label: "Открыть " + strconv.Itoa(n+1), Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-deal:view:%s:%d", d.ID, d.Revision)}}})
	}
	embed := &discordgo.MessageEmbed{Title: "Переговорные сделки", Description: strings.Join(lines, "\n"), Color: 0x5865F2}
	embeds := []*discordgo.MessageEmbed{embed}
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &embeds, Components: &components})
	if err != nil {
		b.edit(s, i, "Не удалось показать сделки.", nil)
	}
}

func (b *bot) editItemDealCommand(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, opts map[string]string) {
	quantity := 0
	if raw := opts["quantity"]; raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			b.edit(s, i, "Количество должно быть числом.", nil)
			return
		}
		quantity = parsed
	}
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
		"action": opts["action"], "deal_id": opts["deal_id"], "revision": mustInt(opts["revision"]), "line_id": opts["line_id"],
		"source_character_id": opts["source_character_id"], "target_character_id": opts["target_character_id"],
		"item_uuid": opts["item_uuid"], "item_name": opts["item_name"], "quantity": quantity}
	var card itemDealCard
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Не удалось изменить предложение: "+err.Error(), nil)
		return
	}
	b.renderItemDeal(s, i, id, card, "Создана новая revision. Все предыдущие подтверждения сброшены.")
}

func mustInt(value string) int { parsed, _ := strconv.Atoi(value); return parsed }

func (b *bot) handleItemDealComponent(s *discordgo.Session, i *discordgo.InteractionCreate) {
	parts := strings.Split(i.MessageComponentData().CustomID, ":")
	if len(parts) != 4 {
		b.reply(s, i, "Кнопка сделки устарела. Открой /item-deals заново.", nil)
		return
	}
	user := interactionUser(i)
	if user == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	revision, err := strconv.Atoi(parts[3])
	if err != nil {
		b.reply(s, i, "Некорректная revision.", nil)
		return
	}
	if err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	id := b.identity(i, user)
	if parts[1] == "edit" {
		var card itemDealCard
		if err := b.post(ItemDealsPath, map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": "get", "deal_id": parts[2]}, &card); err != nil {
			b.edit(s, i, "Не удалось открыть редактор: "+err.Error(), nil)
			return
		}
		if card.Status != "negotiating" || card.Revision != revision || card.InitiatorUserID != id.DiscordUserID {
			b.edit(s, i, "Редактировать можно только своё актуальное предложение в статусе переговоров. Обнови карточку сделки.", nil)
			return
		}
		if len(card.Items) == 0 {
			b.edit(s, i, "В сделке нет позиций для изменения.", nil)
			return
		}
		key, keyErr := randomKey()
		if keyErr != nil {
			b.edit(s, i, "Не удалось открыть редактор сделки.", nil)
			return
		}
		flow := &selectionFlow{mode: "deal-edit", stage: "line", discordID: id.DiscordUserID, guildID: id.GuildID, dealID: card.DealID, dealRevision: card.Revision, dealMode: card.Mode, expiresAt: time.Now().Add(10 * time.Minute)}
		b.mu.Lock()
		b.pruneFlowsLocked()
		b.flows[key] = flow
		b.mu.Unlock()
		options := make([]discordgo.SelectMenuOption, 0, len(card.Items))
		for _, line := range card.Items {
			label := truncateLabel(fmt.Sprintf("%s · %d шт.", line.ItemName, line.Quantity))
			options = append(options, discordgo.SelectMenuOption{Label: label, Value: line.ID, Description: "Выбери позицию для изменения"})
		}
		minValues := 1
		components := []discordgo.MessageComponent{
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-line:" + key, Placeholder: "Выбери позицию сделки", MinValues: &minValues, MaxValues: 1, Options: options}}},
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{Label: "Добавить предмет", Style: discordgo.PrimaryButton, CustomID: "fm-deal-add:" + key}}},
		}
		embeds := []*discordgo.MessageEmbed{{Title: "Редактирование предложения", Description: "Выбери позицию. Затем можно изменить количество или удалить её. Изменения будут опубликованы отдельной новой редакцией.", Color: 0x5865F2}}
		_, editErr := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &embeds, Components: &components})
		if editErr != nil {
			b.edit(s, i, "Не удалось открыть редактор сделки.", nil)
		}
		return
	}
	if parts[1] == "view" {
		var card itemDealCard
		if err := b.post(ItemDealsPath, map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": "get", "deal_id": parts[2]}, &card); err != nil {
			b.edit(s, i, "Не удалось открыть сделку: "+err.Error(), nil)
			return
		}
		b.renderItemDeal(s, i, id, card, "")
		return
	}
	var card itemDealCard
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": parts[1], "deal_id": parts[2], "revision": revision}
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Действие не выполнено: "+err.Error(), nil)
		return
	}
	b.renderItemDeal(s, i, id, card, "Действие сохранено.")
	notice := "Вторая сторона обновила состояние сделки."
	if parts[1] == "approve" { notice = "Участник подтвердил текущую редакцию сделки." }
	if parts[1] == "reject" { notice = "Участник отклонил предложение." }
	if parts[1] == "cancel" { notice = "Сделка отменена участником." }
	b.notifyItemDealParticipant(s, card, id.DiscordUserID, notice)
}

func (b *bot) renderItemDeal(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, card itemDealCard, notice string) {
	fields := make([]*discordgo.MessageEmbedField, 0, len(card.Items)+3)
	dealSummary := "Редакция №" + strconv.Itoa(card.Revision) + "\nСтатус: " + itemDealStatusLabel(card.Status)
	if card.ExpiresAt != "" {
		dealSummary += "\nСрок действия: " + card.ExpiresAt
	}
	fields = append(fields, &discordgo.MessageEmbedField{Name: "Сделка", Value: dealSummary, Inline: false})
	participants := "Игрок: <@" + card.PlayerUserID + ">"
	if card.Mode == "gm" {
		participants += "\nМастер: <@" + card.InitiatorUserID + ">"
	} else {
		participants += "\nВторая сторона: <@" + card.CounterpartyUserID + ">"
	}
	fields = append(fields, &discordgo.MessageEmbedField{Name: "Участники", Value: participants, Inline: false})
	for _, line := range card.Items {
		direction := "Игрок → персонаж"
		if card.Mode == "gm" && line.SourceSide == "player" {
			direction = "Игрок → Мастер"
		} else if line.SourceSide == "counterparty" {
			direction = "Вторая сторона → персонаж"
		} else if line.SourceSide == "gm" {
			direction = "Мастер → персонаж"
		}
		value := fmt.Sprintf("%s\nКоличество: %d", direction, line.Quantity)
		if line.TargetCharacterName != "" { value += "\nПолучатель: " + line.TargetCharacterName }
		if line.SourceCharacterName != "" { value += "\nИсточник: " + line.SourceCharacterName }
		fields = append(fields, &discordgo.MessageEmbedField{Name: truncateLabel(line.ItemName), Value: value, Inline: false})
	}
	approvalState := func(userID string) string {
		if userID == "" { return "не требуется" }
		for _, approvedID := range card.ApprovedBy { if approvedID == userID { return "подтверждено" } }
		return "ожидается"
	}
	approvalText := "Игрок: " + approvalState(card.PlayerUserID)
	if card.Mode == "gm" {
		approvalText += "\nМастер: " + approvalState(card.InitiatorUserID)
	} else {
		approvalText += "\nВторая сторона: " + approvalState(card.CounterpartyUserID)
	}
	fields = append(fields, &discordgo.MessageEmbedField{Name: "Подтверждения", Value: approvalText, Inline: true})
		nextAction := "Открой список сделок и проверь актуальный статус."
		approved := false
		for _, userID := range card.ApprovedBy {
			if userID == id.DiscordUserID { approved = true; break }
		}
		switch card.Status {
		case "negotiating":
			if approved {
				nextAction = "Твоё подтверждение получено. Ожидается решение второго участника."
			} else if id.DiscordUserID == card.InitiatorUserID {
				nextAction = "Проверь состав предложения и подтверди текущую редакцию. Получатель также должен её подтвердить."
			} else {
				nextAction = "Проверь предметы и количество, затем подтверди или отклони предложение."
			}
		case "agreed":
			nextAction = "Все участники подтвердили текущую редакцию. Сделка ожидает исполнения."
		case "processing":
			nextAction = "Сделка исполняется в Foundry. Не повторяй передачу вручную."
		case "needs_review":
			nextAction = "Требуется проверка Мастера. Не повторяй операцию выдачи."
		case "completed":
			nextAction = "Сделка завершена."
		case "rejected":
			nextAction = "Предложение отклонено."
		case "cancelled":
			nextAction = "Сделка отменена."
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Следующий шаг", Value: nextAction, Inline: false})
	fields = append(fields, &discordgo.MessageEmbedField{Name: "Состояние", Value: "Предметы не резервируются. Удаление предметов игрока в пользу Мастера выключено до проверки Relay POST /remove.", Inline: false})
	embed := &discordgo.MessageEmbed{Title: "Переговоры по предметам", Description: notice, Color: 0x5865F2, Fields: fields}
	buttons := []discordgo.MessageComponent{}
	if card.Status == "negotiating" {
		if id.DiscordUserID == card.InitiatorUserID {
			buttons = append(buttons, discordgo.Button{Label: "Изменить предложение", Style: discordgo.PrimaryButton, CustomID: fmt.Sprintf("fm-deal:edit:%s:%d", card.DealID, card.Revision)})
		}
		buttons = append(buttons, discordgo.Button{Label: "Подтвердить редакцию", Style: discordgo.SuccessButton, CustomID: fmt.Sprintf("fm-deal:approve:%s:%d", card.DealID, card.Revision)})
		buttons = append(buttons, discordgo.Button{Label: "Отклонить", Style: discordgo.DangerButton, CustomID: fmt.Sprintf("fm-deal:reject:%s:%d", card.DealID, card.Revision)})
		buttons = append(buttons, discordgo.Button{Label: "Отменить", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-deal:cancel:%s:%d", card.DealID, card.Revision)})
	}
	components := []discordgo.MessageComponent{}
	if len(buttons) > 0 {
		components = append(components, discordgo.ActionsRow{Components: buttons})
	}
	embeds := []*discordgo.MessageEmbed{embed}
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &embeds, Components: &components})
	if err != nil {
		b.edit(s, i, "Не удалось обновить карточку сделки.", nil)
	}
}

func itemDealModeLabel(mode string) string {
	if mode == "gm" {
		return "с Мастером"
	}
	return "обмен"
}
func itemDealStatusLabel(status string) string {
	switch status {
	case "negotiating":
		return "переговоры"
	case "agreed":
		return "согласовано"
	case "processing":
		return "исполняется"
	case "completed":
		return "завершено"
	case "needs_review":
		return "требует проверки"
	case "rejected":
		return "отклонено"
	case "cancelled":
		return "отменено"
	default:
		return status
	}
}
