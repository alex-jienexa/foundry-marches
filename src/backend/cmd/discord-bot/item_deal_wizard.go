package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

func (b *bot) startItemDealWizard(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, u *discordgo.User) {
	key, err := randomKey()
	if err != nil {
		b.edit(s, i, "Не удалось открыть создание сделки.", nil)
		return
	}
	flow := &selectionFlow{mode: "deal-create", stage: "mode", discordID: u.ID, guildID: i.GuildID, expiresAt: time.Now().Add(15 * time.Minute)}
	b.mu.Lock()
	b.pruneFlowsLocked()
	b.flows[key] = flow
	b.mu.Unlock()
	minValues := 1
	components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{
		MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-wizard:mode:" + key, Placeholder: "Выбери тип сделки", MinValues: &minValues, MaxValues: 1,
		Options: []discordgo.SelectMenuOption{
			{Label: "Обмен между персонажами", Value: "exchange", Description: "Предложить предмет из своего персонажа другому игроку"},
			{Label: "Предложение Мастера", Value: "gm", Description: "Выдать предмет из компендиума персонажу игрока"},
		},
	}}}}
	b.edit(s, i, `## Новая сделка

Выбери тип предложения. Все дальнейшие шаги будут выполнены в этом приватном окне.`, components)
}

func (b *bot) handleItemDealWizardComponent(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.MessageComponentData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) == 4 && parts[1] == "page" {
		page, err := strconv.Atoi(parts[3])
		if err != nil {
			b.reply(s, i, "Некорректная страница.", nil)
			return
		}
		b.handleItemDealWizardPage(s, i, parts[2], page)
		return
	}
	if len(parts) != 3 {
		b.reply(s, i, "Этот шаг создания сделки устарел. Запусти /item-deal заново.", nil)
		return
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key, stage := parts[2], parts[1]
	b.mu.Lock()
	flow, ok := b.flows[key]
	expectedStage := stage
	if stage == "publish" || stage == "cancel" {
		expectedStage = "preview"
	}
	valid := ok && flow.mode == "deal-create" && flow.stage == expectedStage &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Этот выбор устарел или принадлежит другому пользователю. Запусти /item-deal заново.", nil)
		return
	}
	if stage == "publish" || stage == "cancel" {
		b.handleItemDealWizardPublish(s, i, key, stage == "publish")
		return
	}
	if len(data.Values) != 1 {
		b.reply(s, i, "Выбери один вариант из списка.", nil)
		return
	}
	selected := data.Values[0]
	id := b.identity(i, u)
	switch stage {
	case "mode":
		if selected != "exchange" && selected != "gm" {
			b.reply(s, i, "Неизвестный тип сделки.", nil)
			return
		}
		b.mu.Lock()
		flow.dealMode = selected
		b.mu.Unlock()
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
			return
		}
		if selected == "exchange" {
			var own struct {
				Characters []character `json:"characters"`
			}
			if err := b.post(MyCharactersPath, id, &own); err != nil {
				b.edit(s, i, "Не удалось получить собственных персонажей с подтверждённой привязкой Foundry. Проверь /my-characters.", nil)
				return
			}
			own.Characters = filterActiveDealCharacters(own.Characters)
			if len(own.Characters) == 0 {
				b.edit(s, i, "Нет активных собственных персонажей с подтверждённой привязкой Foundry.", nil)
				return
			}
			var targets struct {
				Characters []character `json:"characters"`
			}
			if err := b.post(ItemDealsPath, map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": "targets"}, &targets); err != nil || len(targets.Characters) == 0 {
				b.edit(s, i, "Пока нет доступных персонажей других игроков для обмена.", nil)
				return
			}
			b.mu.Lock()
			flow.characters, flow.dealTargets, flow.stage, flow.page = own.Characters, targets.Characters, "source", 0
			components := dealCharacterMenuPaged("source", key, flow.characters, flow.page)
			b.mu.Unlock()
			b.edit(s, i, `## Обмен между персонажами

Выбери своего персонажа — источник предмета.`, components)
			return
		}
		var adventures adventureChoiceList
		if err := b.post(AdventureSignupPath, struct {
			identity
			Action string `json:"action"`
		}{id, "gm_list"}, &adventures); err != nil || len(adventures.Adventures) == 0 {
			b.edit(s, i, "Не удалось получить приключения, которыми ты управляешь. Для предложения Мастера сначала создай приключение.", nil)
			return
		}
		var targets struct {
			Characters []character `json:"characters"`
		}
		if err := b.post(ItemTargetsPath, id, &targets); err != nil {
			b.edit(s, i, "Не удалось получить связанных персонажей Foundry.", nil)
			return
		}
		targets.Characters = filterActiveDealCharacters(targets.Characters)
		if len(targets.Characters) == 0 {
			b.edit(s, i, "Нет активных связанных персонажей Foundry, которым можно выдать предмет.", nil)
			return
		}
		b.mu.Lock()
		flow.adventures, flow.dealTargets, flow.stage, flow.page = adventures.Adventures, targets.Characters, "adventure", 0
		components := dealAdventureMenuPaged(key, flow.adventures, flow.page)
		b.mu.Unlock()
		b.edit(s, i, `## Предложение Мастера

Сначала выбери приключение, к которому будет привязана сделка.`, components)
	case "source":
		var chosen *character
		b.mu.Lock()
		for n := range flow.characters {
			if flow.characters[n].ID == selected {
				chosen = &flow.characters[n]
				break
			}
		}
		if chosen != nil {
			flow.dealSourceID, flow.dealSourceName, flow.stage = chosen.ID, chosen.Name, "target"
		}
		targets := append([]character(nil), flow.dealTargets...)
		b.mu.Unlock()
		if chosen == nil {
			b.reply(s, i, "Персонаж отсутствует в списке.", nil)
			return
		}
		b.edit(s, i, "Выбери персонажа-получателя из списка других игроков.", dealCharacterMenuPaged("target", key, targets, 0))
	case "target":
		b.mu.Lock()
		var chosen *character
		for n := range flow.dealTargets {
			if flow.dealTargets[n].ID == selected {
				chosen = &flow.dealTargets[n]
				break
			}
		}
		if chosen != nil {
			flow.dealTargetID, flow.dealTargetName = chosen.ID, chosen.Name
		}
		mode, sourceID := flow.dealMode, flow.dealSourceID
		if chosen != nil && mode == "exchange" {
			flow.stage = "loading-inventory"
		}
		if chosen != nil && mode == "gm" {
			flow.stage = "catalog-query"
		}
		b.mu.Unlock()
		if chosen == nil {
			b.reply(s, i, "Персонаж отсутствует в списке.", nil)
			return
		}
		if mode == "exchange" {
			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
				return
			}
			var inventory struct {
				Items []struct {
					UUID     string `json:"uuid"`
					Name     string `json:"name"`
					Type     string `json:"type"`
					Category string `json:"category"`
					Quantity *int   `json:"quantity"`
					Level    *int   `json:"level"`
				} `json:"items"`
			}
			if err := b.post(ItemInventoryPath, map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "character_id": sourceID}, &inventory); err != nil {
				b.edit(s, i, "Не удалось прочитать актуальный инвентарь выбранного персонажа из Foundry: "+err.Error(), nil)
				return
			}
			items := make([]inventoryItemChoice, 0, len(inventory.Items))
			for _, item := range inventory.Items {
				items = append(items, inventoryItemChoice{UUID: item.UUID, Name: item.Name, Type: item.Type, Category: item.Category, Quantity: item.Quantity, Level: item.Level})
			}
			if len(items) == 0 {
				b.edit(s, i, "В актуальном инвентаре персонажа нет предметов категории equipment, доступных для сделки.", nil)
				return
			}
			b.mu.Lock()
			flow.inventoryItems, flow.stage, flow.page = items, "item", 0
			components := dealInventoryMenu(key, flow)
			b.mu.Unlock()
			message := fmt.Sprintf("Выбраны **%s** и **%s**.\n\nВыбери предмет из актуального инвентаря.", escapeDiscordMarkdown(flow.dealSourceName), escapeDiscordMarkdown(flow.dealTargetName))
			b.edit(s, i, message, components)
			return
		}
		b.openDealCatalogSearch(s, i, key)
	case "adventure":
		b.mu.Lock()
		var chosen *adventureChoice
		for n := range flow.adventures {
			if flow.adventures[n].ID == selected {
				chosen = &flow.adventures[n]
				break
			}
		}
		if chosen != nil {
			flow.adventureID, flow.adventureTitle, flow.stage = chosen.ID, chosen.Title, "target"
		}
		targets := append([]character(nil), flow.dealTargets...)
		b.mu.Unlock()
		if chosen == nil {
			b.reply(s, i, "Приключение отсутствует в списке.", nil)
			return
		}
		message := `Приключение: **` + escapeDiscordMarkdown(chosen.Title) + `**.

Выбери персонажа-получателя.`
		components := dealCharacterMenu("target", key, targets)
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseUpdateMessage,
			Data: &discordgo.InteractionResponseData{Content: message, Components: components},
		}); err != nil {
			log.Printf("Discord deal wizard adventure selection response failed: interaction=%s custom_id=%q: %v", i.ID, data.CustomID, err)
		}
	case "item":
		b.mu.Lock()
		var chosen *inventoryItemChoice
		for n := range flow.inventoryItems {
			if flow.inventoryItems[n].UUID == selected {
				chosen = &flow.inventoryItems[n]
				break
			}
		}
		if chosen != nil {
			flow.dealItemUUID, flow.dealItemName = chosen.UUID, chosen.Name
			flow.stage = "quantity"
		}
		b.mu.Unlock()
		if chosen == nil {
			b.reply(s, i, "Предмет отсутствует в актуальном списке.", nil)
			return
		}
		b.openDealQuantityModal(s, i, key)
	case "catalog-item":
		b.mu.Lock()
		var chosen *itemSearchEntry
		// Catalog results are stored as UUID/name pairs in the inventory projection.
		for n := range flow.inventoryItems {
			if flow.inventoryItems[n].UUID == selected {
				chosen = &itemSearchEntry{UUID: flow.inventoryItems[n].UUID, Name: flow.inventoryItems[n].Name}
				break
			}
		}
		if chosen != nil {
			flow.dealItemUUID, flow.dealItemName, flow.stage = chosen.UUID, chosen.Name, "quantity"
		}
		b.mu.Unlock()
		if chosen == nil {
			b.reply(s, i, "Предмет каталога отсутствует в списке.", nil)
			return
		}
		b.openDealQuantityModal(s, i, key)
	case "publish":
		if selected != "yes" {
			b.reply(s, i, "Публикация отменена.", nil)
			return
		}
		b.mu.Lock()
		if flow.stage != "preview" {
			b.mu.Unlock()
			b.reply(s, i, "Предпросмотр уже устарел.", nil)
			return
		}
		delete(b.flows, key)
		mode, adventureID, sourceID, targetID, itemUUID, itemName, quantity := flow.dealMode, flow.adventureID, flow.dealSourceID, flow.dealTargetID, flow.dealItemUUID, flow.dealItemName, flow.dealQuantity
		b.mu.Unlock()
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
			return
		}
		var card itemDealCard
		payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": "create", "mode": mode, "adventure_id": adventureID, "source_character_id": sourceID, "target_character_id": targetID, "item_uuid": itemUUID, "item_name": itemName, "quantity": quantity}
		if err := b.post(ItemDealsPath, payload, &card); err != nil {
			b.edit(s, i, "Не удалось создать сделку: "+err.Error(), nil)
			return
		}
		b.renderItemDeal(s, i, id, card, "Предложение создано. Предметы не резервируются до исполнения сделки.")
		b.notifyItemDealParticipant(s, card, id.DiscordUserID, "Тебе отправлено новое предложение по предметам.")
	default:
		b.reply(s, i, "Неизвестный шаг создания сделки.", nil)
	}
}

func filterActiveDealCharacters(characters []character) []character {
	active := make([]character, 0, len(characters))
	for _, item := range characters {
		if item.Status == "active" {
			active = append(active, item)
		}
	}
	return active
}

func dealCharacterMenu(stage, key string, characters []character) []discordgo.MessageComponent {
	return dealCharacterMenuPaged(stage, key, characters, 0)
}
func dealCharacterMenuPaged(stage, key string, characters []character, page int) []discordgo.MessageComponent {
	start, end := pageBounds(len(characters), page)
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, c := range characters[start:end] {
		label := c.Name
		if c.OwnerName != "" {
			label += " · " + c.OwnerName
		}
		options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(label), Value: c.ID, Description: "Персонаж приложения"})
	}
	min := 1
	rows := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-wizard:" + stage + ":" + key, Placeholder: "Выбери персонажа", MinValues: &min, MaxValues: 1, Options: options}}}}
	if len(characters) > 25 {
		rows = append(rows, dealWizardPageButtons(key, page, len(characters)))
	}
	return rows
}
func dealAdventureMenu(key string, adventures []adventureChoice) []discordgo.MessageComponent {
	return dealAdventureMenuPaged(key, adventures, 0)
}
func dealAdventureMenuPaged(key string, adventures []adventureChoice, page int) []discordgo.MessageComponent {
	start, end := pageBounds(len(adventures), page)
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, a := range adventures[start:end] {
		options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(a.Title + " · " + adventureStatusLabel(a.Status)), Value: a.ID, Description: "Приключение кампании"})
	}
	min := 1
	rows := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-wizard:adventure:" + key, Placeholder: "Выбери приключение", MinValues: &min, MaxValues: 1, Options: options}}}}
	if len(adventures) > 25 {
		rows = append(rows, dealWizardPageButtons(key, page, len(adventures)))
	}
	return rows
}

func dealInventoryMenu(key string, flow *selectionFlow) []discordgo.MessageComponent {
	start, end := pageBounds(len(flow.inventoryItems), flow.page)
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, item := range flow.inventoryItems[start:end] {
		qty := "?"
		if item.Quantity != nil {
			qty = strconv.Itoa(*item.Quantity)
		}
		options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(item.Name + " · " + qty + " шт."), Value: item.UUID, Description: "Предмет категории equipment"})
	}
	min := 1
	rows := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-wizard:item:" + key, Placeholder: "Выбери предмет", MinValues: &min, MaxValues: 1, Options: options}}}}
	if len(flow.inventoryItems) > 25 {
		rows = append(rows, dealWizardPageButtons(key, flow.page, len(flow.inventoryItems)))
	}
	return rows
}

func (b *bot) openDealCatalogSearch(s *discordgo.Session, i *discordgo.InteractionCreate, key string) {
	b.mu.Lock()
	flow := b.flows[key]
	if flow != nil {
		flow.stage = "catalog-query"
	}
	b.mu.Unlock()
	modal := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseModal, Data: &discordgo.InteractionResponseData{CustomID: "fm-deal-catalog-modal:" + key, Title: "Поиск предмета", Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.TextInput{CustomID: "query", Label: "Название предмета (минимум 2 символа)", Style: discordgo.TextInputShort, Required: true, MinLength: 2, MaxLength: 80}}}}}}
	if err := s.InteractionRespond(i.Interaction, modal); err != nil {
		b.reply(s, i, "Не удалось открыть поиск каталога.", nil)
	}
}

func (b *bot) openDealQuantityModal(s *discordgo.Session, i *discordgo.InteractionCreate, key string) {
	modal := &discordgo.InteractionResponse{Type: discordgo.InteractionResponseModal, Data: &discordgo.InteractionResponseData{CustomID: "fm-deal-quantity-modal:" + key, Title: "Количество предмета", Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.TextInput{CustomID: "quantity", Label: "Количество (1–999)", Style: discordgo.TextInputShort, Placeholder: "1", Required: true, MinLength: 1, MaxLength: 3}}}}}}
	if err := s.InteractionRespond(i.Interaction, modal); err != nil {
		b.reply(s, i, "Не удалось открыть форму количества.", nil)
	}
}

func dealWizardPageButtons(key string, page, total int) discordgo.ActionsRow {
	buttons := make([]discordgo.MessageComponent, 0, 2)
	if page > 0 {
		buttons = append(buttons, discordgo.Button{Label: "Назад", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-deal-wizard:page:%s:%d", key, page-1)})
	}
	if (page+1)*25 < total {
		buttons = append(buttons, discordgo.Button{Label: "Далее", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-deal-wizard:page:%s:%d", key, page+1)})
	}
	return discordgo.ActionsRow{Components: buttons}
}
func (b *bot) handleItemDealWizardPublish(s *discordgo.Session, i *discordgo.InteractionCreate, key string, publish bool) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-create" && flow.stage == "preview" && time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid {
		delete(b.flows, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Предпросмотр устарел. Создай предложение заново.", nil)
		return
	}
	if !publish {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{Content: "Создание сделки отменено.", Components: []discordgo.MessageComponent{}}})
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	id := b.identity(i, u)
	var card itemDealCard
	payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": "create", "mode": flow.dealMode, "adventure_id": flow.adventureID, "source_character_id": flow.dealSourceID, "target_character_id": flow.dealTargetID, "item_uuid": flow.dealItemUUID, "item_name": flow.dealItemName, "quantity": flow.dealQuantity}
	if err := b.post(ItemDealsPath, payload, &card); err != nil {
		b.edit(s, i, "Не удалось создать сделку: "+err.Error(), nil)
		return
	}
	b.renderItemDeal(s, i, id, card, "Предложение создано. Предметы не резервируются до исполнения сделки.")
	b.notifyItemDealParticipant(s, card, id.DiscordUserID, "Тебе отправлено новое предложение по предметам.")
}
func (b *bot) handleItemDealWizardPage(s *discordgo.Session, i *discordgo.InteractionCreate, key string, page int) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "deal-create" && time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	total := 0
	if valid {
		switch flow.stage {
		case "source":
			total = len(flow.characters)
		case "target":
			total = len(flow.dealTargets)
		case "adventure":
			total = len(flow.adventures)
		case "item":
			total = len(flow.inventoryItems)
		}
		max := (total - 1) / 25
		if total == 0 || page < 0 || page > max {
			valid = false
		} else {
			flow.page = page
		}
	}
	var components []discordgo.MessageComponent
	if valid {
		switch flow.stage {
		case "source":
			components = dealCharacterMenuPaged("source", key, flow.characters, page)
		case "target":
			components = dealCharacterMenuPaged("target", key, flow.dealTargets, page)
		case "adventure":
			components = dealAdventureMenuPaged(key, flow.adventures, page)
		case "item":
			components = dealInventoryMenu(key, flow)
		}
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Страница выбора устарела.", nil)
		return
	}
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseUpdateMessage, Data: &discordgo.InteractionResponseData{Components: components}})
}

func (b *bot) handleItemDealWizardModal(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.ModalSubmitData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) != 2 {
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
	valid := ok && flow.mode == "deal-create" && time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid && parts[0] == "fm-deal-quantity-modal" && flow.stage == "quantity" {
		// Quantity is validated before advancing the flow to preview.
	} else if valid && parts[0] == "fm-deal-catalog-modal" && flow.stage == "catalog-query" {
		// The query is validated before advancing the flow.
	} else {
		valid = false
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Форма устарела или принадлежит другому пользователю. Запусти /item-deal заново.", nil)
		return true
	}
	values := adventureModalTextInputs(data.Components)
	if parts[0] == "fm-deal-catalog-modal" {
		query := strings.TrimSpace(values["query"])
		if len([]rune(query)) < 2 {
			b.reply(s, i, "Для поиска введи минимум два символа.", nil)
			return true
		}
		b.mu.Lock()
		if current := b.flows[key]; current != nil && current.stage == "catalog-query" {
			current.stage = "catalog-loading"
		}
		b.mu.Unlock()
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
			return true
		}
		id := b.identity(i, u)
		var result itemSearchResult
		payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "query": query, "page": 1, "type": "equipment"}
		if err := b.post(ItemSearchPath, payload, &result); err != nil {
			b.edit(s, i, "Поиск предметов не выполнен: "+err.Error(), nil)
			return true
		}
		if len(result.Items) == 0 {
			b.edit(s, i, "Предметы категории equipment по этому запросу не найдены. Повтори /item-deal и уточни поиск.", nil)
			return true
		}
		items := make([]inventoryItemChoice, 0, len(result.Items))
		options := make([]discordgo.SelectMenuOption, 0, len(result.Items))
		for _, item := range result.Items {
			if !strings.HasPrefix(item.UUID, "Compendium.") && !strings.HasPrefix(item.UUID, "Item.") {
				continue
			}
			items = append(items, inventoryItemChoice{UUID: item.UUID, Name: item.Name, Type: item.DocumentType, Category: "equipment"})
			options = append(options, discordgo.SelectMenuOption{Label: truncateButtonLabel(item.Name), Value: item.UUID, Description: "Предмет категории equipment"})
		}
		if len(options) == 0 {
			b.edit(s, i, "В результатах нет разрешённых Compendium/World Items категории equipment.", nil)
			return true
		}
		b.mu.Lock()
		flow.inventoryItems = items
		flow.stage = "catalog-item"
		b.mu.Unlock()
		min := 1
		components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-deal-wizard:catalog-item:" + key, Placeholder: "Выбери предмет из каталога", MinValues: &min, MaxValues: 1, Options: options}}}}
		b.edit(s, i, "Найденные предметы. Выбери один для предложения.", components)
		return true
	}
	quantity, err := strconv.Atoi(strings.TrimSpace(values["quantity"]))
	if err != nil || quantity < 1 || quantity > 999 {
		b.reply(s, i, "Количество должно быть от 1 до 999.", nil)
		return true
	}
	b.mu.Lock()
	if flow.dealMode == "exchange" {
		var available int
		for _, item := range flow.inventoryItems {
			if item.UUID == flow.dealItemUUID && item.Quantity != nil {
				available = *item.Quantity
				break
			}
		}
		if available > 0 && quantity > available {
			b.mu.Unlock()
			b.reply(s, i, fmt.Sprintf("В инвентаре доступно только %d шт. Обнови сделку после проверки инвентаря.", available), nil)
			return true
		}
	}
	flow.dealQuantity = quantity
	flow.stage = "preview"
	b.mu.Unlock()
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredChannelMessageWithSource, Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral}}); err != nil {
		return true
	}
	b.mu.Lock()
	preview := fmt.Sprintf(`## Проверь предложение

**Тип:** %s
**Приключение:** %s
**Источник:** %s
**Получатель:** %s
**Предмет:** %s
**Количество:** %d

Предметы не резервируются. Перед исполнением наличие и количество будут проверены повторно в Foundry.`, itemDealModeLabel(flow.dealMode), flow.adventureTitle, flow.dealSourceName, flow.dealTargetName, flow.dealItemName, quantity)
	if flow.dealMode == "gm" {
		preview = strings.Replace(preview, "**Источник:** ", `**Источник:** Мастер / каталог
`, 1)
	}
	b.mu.Unlock()
	components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{Label: "Отправить предложение", Style: discordgo.SuccessButton, CustomID: "fm-deal-wizard:publish:" + key}, discordgo.Button{Label: "Отменить", Style: discordgo.SecondaryButton, CustomID: "fm-deal-wizard:cancel:" + key}}}}
	b.edit(s, i, preview, components)
	return true
}

func (b *bot) notifyItemDealParticipant(s *discordgo.Session, card itemDealCard, actorID, message string) {
	target := card.PlayerUserID
	if card.Mode == "gm" {
		target = card.InitiatorUserID
		if target == actorID {
			target = card.PlayerUserID
		}
	} else if target == actorID {
		target = card.CounterpartyUserID
	}
	if target == "" || target == actorID {
		return
	}
	channel, err := s.UserChannelCreate(target)
	if err != nil {
		log.Printf("item deal DM channel failed deal=%s revision=%d: %v", card.DealID, card.Revision, err)
		return
	}
	content := message + "\nТип: " + itemDealModeLabel(card.Mode) + " · редакция №" + strconv.Itoa(card.Revision) + ". Открой /item-deals, чтобы посмотреть предложение и подтвердить его."
	if _, err = s.ChannelMessageSendComplex(channel.ID, &discordgo.MessageSend{Content: content}); err != nil {
		log.Printf("item deal DM delivery failed deal=%s revision=%d: %v", card.DealID, card.Revision, err)
	}
}
