package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type dealInventoryResponse struct {
	Items []inventoryItemChoice
}

func (b *bot) handleItemDealAddComponent(s *discordgo.Session, i *discordgo.InteractionCreate) {
	parts := strings.Split(i.MessageComponentData().CustomID, ":")
	if len(parts) != 2 {
		b.reply(s, i, "Действие редактора устарело.", nil)
		return
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	action, key := parts[0], parts[1]
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-edit" && time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Редактор устарел. Открой карточку сделки заново.", nil)
		return
	}
	id := b.identity(i, u)
	switch action {
	case "fm-deal-add":
		if flow.stage != "line" && flow.stage != "edit-actions" {
			b.reply(s, i, "Редактор уже перешёл к другому шагу.", nil)
			return
		}
		if flow.dealMode == "gm" {
			b.mu.Lock()
			flow.stage = "add-catalog-query"
			b.mu.Unlock()
			b.openDealAddModal(s, i, key, "catalog")
			return
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
			return
		}
		var own struct{ Characters []character }
		if err := b.post(MyCharactersPath, id, &own); err != nil {
			b.edit(s, i, "Не удалось получить собственные персонажи с подтверждённой привязкой Foundry.", nil)
			return
		}
		own.Characters = filterActiveDealCharacters(own.Characters)
		if len(own.Characters) == 0 {
			b.edit(s, i, "Нет активных собственных персонажей с подтверждённой привязкой Foundry.", nil)
			return
		}
		b.mu.Lock()
		flow.characters, flow.stage = own.Characters, "add-source"
		components := dealAddSourceMenu(key, own.Characters)
		b.mu.Unlock()
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{Content: "Выбери своего персонажа, из инвентаря которого добавить предмет.", Components: components}})
	case "fm-deal-add-source":
		if flow.stage != "add-source" || len(i.MessageComponentData().Values) != 1 {
			b.reply(s, i, "Выбор персонажа устарел.", nil)
			return
		}
		sourceID := i.MessageComponentData().Values[0]
		var source *character
		for n := range flow.characters {
			if flow.characters[n].ID == sourceID {
				source = &flow.characters[n]
				break
			}
		}
		if source == nil {
			b.reply(s, i, "Персонаж отсутствует в списке.", nil)
			return
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
			return
		}
		var raw map[string]json.RawMessage
		if err := b.post(ItemInventoryPath, map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "character_id": sourceID}, &raw); err != nil {
			b.edit(s, i, "Не удалось прочитать актуальный инвентарь: "+err.Error(), nil)
			return
		}
		var items []inventoryItemChoice
		if err := json.Unmarshal(raw["items"], &items); err != nil || len(items) == 0 {
			b.edit(s, i, "В инвентаре нет доступных предметов категории equipment.", nil)
			return
		}
		b.mu.Lock()
		flow.dealSourceID, flow.dealSourceName = source.ID, source.Name
		flow.inventoryItems, flow.stage = items, "add-item"
		components := dealAddItemMenu(key, items)
		b.mu.Unlock()
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{Content: "Выбери предмет из актуального инвентаря **" + escapeDiscordMarkdown(source.Name) + "**.", Components: components}})
	case "fm-deal-add-item":
		if (flow.stage != "add-item" && flow.stage != "add-catalog-item") || len(i.MessageComponentData().Values) != 1 {
			b.reply(s, i, "Выбор предмета устарел.", nil)
			return
		}
		selected := i.MessageComponentData().Values[0]
		var chosen *inventoryItemChoice
		for n := range flow.inventoryItems {
			if flow.inventoryItems[n].UUID == selected {
				chosen = &flow.inventoryItems[n]
				break
			}
		}
		if chosen == nil {
			b.reply(s, i, "Предмет отсутствует в списке.", nil)
			return
		}
		b.mu.Lock()
		flow.dealItemUUID, flow.dealItemName, flow.stage = chosen.UUID, chosen.Name, "add-quantity"
		b.mu.Unlock()
		b.openDealAddModal(s, i, key, "quantity")
	case "fm-deal-add-publish", "fm-deal-add-cancel":
		b.handleItemDealAddPublish(s, i, key, action == "fm-deal-add-publish")
	default:
		b.reply(s, i, "Неизвестное действие редактора.", nil)
	}
}

func dealAddSourceMenu(key string, characters []character) []discordgo.MessageComponent {
	options := make([]discordgo.SelectMenuOption, 0, 25)
	for _, item := range characters {
		options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(item.Name), Value: item.ID, Description: "Твой активный персонаж"})
		if len(options) == 25 {
			break
		}
	}
	min := 1
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-add-source:" + key, Placeholder: "Выбери персонажа-источник", MinValues: &min, MaxValues: 1, Options: options}}}}
}

func dealAddItemMenu(key string, items []inventoryItemChoice) []discordgo.MessageComponent {
	options := make([]discordgo.SelectMenuOption, 0, 25)
	for _, item := range items {
		qty := "?"
		if item.Quantity != nil {
			qty = strconv.Itoa(*item.Quantity)
		}
		options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(item.Name + " · " + qty + " шт."), Value: item.UUID, Description: "Предмет категории equipment"})
		if len(options) == 25 {
			break
		}
	}
	min := 1
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-add-item:" + key, Placeholder: "Выбери предмет", MinValues: &min, MaxValues: 1, Options: options}}}}
}

func (b *bot) openDealAddModal(s *discordgo.Session, i *discordgo.InteractionCreate, key, kind string) {
	customID, title, label := "fm-deal-add-quantity-modal:", "Количество нового предмета", "Количество (1–999)"
	if kind == "catalog" {
		customID, title, label = "fm-deal-add-catalog-modal:", "Добавить предмет из каталога", "Название предмета (минимум 2 символа)"
	}
	modal := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseModal, Data: &discordgo.InteractionResponseData{
		CustomID: customID + key, Title: title,
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.TextInput{CustomID: "value", Label: label, Style: discordgo.TextInputShort, Required: true, MinLength: 1, MaxLength: 80}}}},
	}}
	if err := s.InteractionRespond(i.Interaction, modal); err != nil {
		b.reply(s, i, "Не удалось открыть форму.", nil)
	}
}

func (b *bot) handleItemDealAddModal(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.ModalSubmitData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) != 2 || (parts[0] != "fm-deal-add-catalog-modal" && parts[0] != "fm-deal-add-quantity-modal") {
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
	expected := "add-catalog-query"
	if parts[0] == "fm-deal-add-quantity-modal" {
		expected = "add-quantity"
	}
	valid := ok && flow.mode == "deal-edit" && flow.stage == expected && time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Форма устарела. Открой редактор сделки заново.", nil)
		return true
	}
	values := adventureModalTextInputs(data.Components)
	value := strings.TrimSpace(values["value"])
	id := b.identity(i, u)
	if parts[0] == "fm-deal-add-catalog-modal" {
		if len([]rune(value)) < 2 {
			b.reply(s, i, "Для поиска введи минимум два символа.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
			return true
		}
		var result itemSearchResult
		payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "query": value, "page": 1, "type": "equipment"}
		if err := b.post(ItemSearchPath, payload, &result); err != nil {
			b.edit(s, i, "Поиск предметов не выполнен: "+err.Error(), nil)
			return true
		}
		items := make([]inventoryItemChoice, 0, len(result.Items))
		for _, item := range result.Items {
			if strings.HasPrefix(item.UUID, "Compendium.") || strings.HasPrefix(item.UUID, "Item.") {
				items = append(items, inventoryItemChoice{UUID: item.UUID, Name: item.Name, Type: item.DocumentType, Category: "equipment"})
			}
		}
		if len(items) == 0 {
			b.edit(s, i, "Разрешённые предметы категории equipment не найдены.", nil)
			return true
		}
		b.mu.Lock()
		flow.inventoryItems, flow.stage = items, "add-catalog-item"
		b.mu.Unlock()
		b.edit(s, i, "Выбери предмет категории equipment для добавления в новую редакцию.", dealAddItemMenu(key, items))
		return true
	}
	quantity, err := strconv.Atoi(value)
	if err != nil || quantity < 1 || quantity > 999 {
		b.reply(s, i, "Количество должно быть от 1 до 999.", nil)
		return true
	}
	b.mu.Lock()
	available := 0
	for _, item := range flow.inventoryItems {
		if item.UUID == flow.dealItemUUID && item.Quantity != nil {
			available = *item.Quantity
			break
		}
	}
	mode, itemName, sourceName := flow.dealMode, flow.dealItemName, flow.dealSourceName
	if mode == "exchange" && available > 0 && quantity > available {
		b.mu.Unlock()
		b.reply(s, i, fmt.Sprintf("В инвентаре доступно только %d шт.", available), nil)
		return true
	}
	flow.dealQuantity, flow.dealEditAction, flow.stage = quantity, "add", "add-preview"
	b.mu.Unlock()
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
		return true
	}
	preview := fmt.Sprintf("## Предпросмотр новой редакции\n\nДобавить **%s** × **%d**.\nИсточник: %s.\n\nПосле публикации всем участникам потребуется повторно подтвердить новую редакцию.", escapeDiscordMarkdown(itemName), quantity, sourceName)
	if mode == "gm" {
		preview = fmt.Sprintf("## Предпросмотр новой редакции\n\nДобавить **%s** × **%d** из каталога Мастера.\n\nПосле публикации всем участникам потребуется повторно подтвердить новую редакцию.", escapeDiscordMarkdown(itemName), quantity)
	}
	b.edit(s, i, preview, dealAddPreviewComponents(key))
	return true
}

func dealAddPreviewComponents(key string) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Опубликовать новую редакцию", Style: discordgo.SuccessButton, CustomID: "fm-deal-add-publish:" + key},
		discordgo.Button{Label: "Отменить", Style: discordgo.SecondaryButton, CustomID: "fm-deal-add-cancel:" + key},
	}}}
}

func (b *bot) handleItemDealAddPublish(s *discordgo.Session, i *discordgo.InteractionCreate, key string, publish bool) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-edit" && flow.stage == "add-preview" && time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid {
		delete(b.flows, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Предпросмотр устарел. Открой редактор заново.", nil)
		return
	}
	if !publish {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{Content: "Добавление отменено. Текущая редакция не изменена.", Components: []discordgo.MessageComponent{}}})
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	id := b.identity(i, u)
	var card itemDealCard
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
		"action": "add", "deal_id": flow.dealID, "revision": flow.dealRevision, "source_character_id": flow.dealSourceID,
		"item_uuid": flow.dealItemUUID, "item_name": flow.dealItemName, "quantity": flow.dealQuantity}
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Не удалось добавить предмет: "+err.Error(), nil)
		return
	}
	b.renderItemDeal(s, i, id, card, fmt.Sprintf("Опубликована редакция №%d. Предыдущие подтверждения сброшены.", card.Revision))
	b.notifyItemDealParticipant(s, card, id.DiscordUserID, fmt.Sprintf("Инициатор опубликовал новую редакцию №%d сделки.", card.Revision))
}
