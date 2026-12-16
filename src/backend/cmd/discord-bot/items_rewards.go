package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type itemDetailView struct {
	UUID             string                     `json:"uuid"`
	Name             string                     `json:"name"`
	Type             string                     `json:"type"`
	Image            string                     `json:"image"`
	Quantity         *int                       `json:"quantity"`
	Level            *int                       `json:"level"`
	Category         string                     `json:"category"`
	CompendiumSource *string                    `json:"compendium_source"`
	System           map[string]json.RawMessage `json:"system"`
}

func (b *bot) showItemInfo(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, uuid string) {
	var detail itemDetailView
	payload := struct {
		identity
		UUID string `json:"uuid"`
	}{id, uuid}
	if err := b.post(ItemDetailPath, payload, &detail); err != nil {
		b.edit(s, i, "Не удалось получить карточку предмета: "+err.Error(), nil)
		return
	}
	fields := []*discordgo.MessageEmbedField{
		{Name: "Тип", Value: detail.Type, Inline: true},
	}
	if detail.Level != nil {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Уровень", Value: strconv.Itoa(*detail.Level), Inline: true})
	}
	if detail.Quantity != nil {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Количество", Value: strconv.Itoa(*detail.Quantity), Inline: true})
	}
	if detail.CompendiumSource != nil {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Источник", Value: truncateLabel(*detail.CompendiumSource), Inline: false})
	}
	rarity, price, traits, description := itemSystemSummary(detail.System)
	referenceNames := make(map[string]string)
	description, referenceUUIDs := renderFoundryDescription(description, func(uuid string) (string, error) {
		var linked struct {
			Name string `json:"name"`
		}
		err := b.post(ItemDetailPath, itemReferencePayload(id, uuid), &linked)
		if err != nil {
			return "", err
		}
		referenceNames[uuid] = linked.Name
		return linked.Name, nil
	})
	if rarity != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Редкость", Value: escapeDiscordMarkdown(rarity), Inline: true})
	}
	if price != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Цена", Value: escapeDiscordMarkdown(price), Inline: true})
	}
	if traits != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Признаки", Value: truncateLabel(escapeDiscordMarkdown(traits)), Inline: false})
	}
	fields = append(fields, itemSystemMetadataFields(detail.System)...)
	fields = append(fields, itemSpecificMetadataFields(detail.Type, detail.System)...)
	cardDescription := "Категория: " + escapeDiscordMarkdown(detail.Category)
	if description != "" {
		cardDescription += "\n\n" + description
	}
	embed := &discordgo.MessageEmbed{
		Title: truncateLabel(escapeDiscordMarkdown(detail.Name)), Description: cardDescription,
		Color: 0x5865F2, Fields: fields,
	}
	if detail.Image != "" {
		if imageURL := resolveFoundryImageURL(&detail.Image, b.foundryPublicBaseURL); imageURL != nil {
			embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: *imageURL}
		}
	}
	components := itemDetailReferenceButtons(referenceUUIDs, referenceNames)
	components = append(components, itemGiveCardComponents(detail.UUID, detail.Category)...)
	if len(components) > 0 {
		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Embeds: &[]*discordgo.MessageEmbed{embed}, Components: &components})
		if err != nil {
			log.Printf("Discord Item detail edit with references: %v", err)
		}
		return
	}
	b.editEmbed(s, i, embed)
}

func (b *bot) handleItemInfoButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	uuid := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-item-info:")
	if strings.TrimSpace(uuid) == "" {
		b.reply(s, i, "UUID предмета отсутствует.", nil)
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	b.showItemInfo(s, i, b.identity(i, u), uuid)
}

func (b *bot) editItemSearch(s *discordgo.Session, i *discordgo.InteractionCreate, query string, result itemSearchResult, filters ...string) {
	u := interactionUser(i)
	if u == nil {
		b.edit(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	itemType, source, sort := "", "", ""
	if len(filters) > 0 {
		itemType = filters[0]
	}
	if len(filters) > 1 {
		source = filters[1]
	}
	if len(filters) > 2 {
		sort = filters[2]
	}
	key, err := randomKey()
	if err != nil {
		b.edit(s, i, "Не удалось подготовить навигацию поиска.", nil)
		return
	}
	flow := &selectionFlow{
		mode: "item-search", stage: "results", discordID: u.ID, guildID: i.GuildID,
		itemSearchQuery: query, itemSearchType: itemType, itemSearchSource: source, itemSearchSort: sort,
		page: maxInt(result.Page-1, 0), expiresAt: time.Now().Add(10 * time.Minute),
	}
	b.mu.Lock()
	b.pruneFlowsLocked()
	b.flows[key] = flow
	b.mu.Unlock()
	embed := itemSearchEmbed(query, result, filters...)
	components := itemSearchComponents(result, key)
	content := ""
	embeds := []*discordgo.MessageEmbed{embed}
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &content, Embeds: &embeds, Components: &components,
	})
	if err != nil {
		log.Printf("Discord Item search edit: %v", err)
	}
}

func itemSearchComponents(result itemSearchResult, key string) []discordgo.MessageComponent {
	components := make([]discordgo.MessageComponent, 0, 3)
	buttons := make([]discordgo.MessageComponent, 0, 5)
	for _, item := range result.Items {
		if len(item.UUID) > 85 || strings.TrimSpace(item.UUID) == "" {
			continue
		}
		buttons = append(buttons, discordgo.Button{
			Label: truncateButtonLabel(item.Name), Style: discordgo.SecondaryButton,
			CustomID: "fm-item-info:" + item.UUID,
		})
		if len(buttons) == 5 {
			components = append(components, discordgo.ActionsRow{Components: buttons})
			buttons = make([]discordgo.MessageComponent, 0, 5)
		}
	}
	if len(buttons) > 0 {
		components = append(components, discordgo.ActionsRow{Components: buttons})
	}
	if result.Page > 1 || result.HasNext {
		navigation := []discordgo.MessageComponent{
			discordgo.Button{
				Label: "← Предыдущая", Style: discordgo.SecondaryButton,
				CustomID: fmt.Sprintf("fm-item-search-page:%s:%d", key, result.Page-1),
				Disabled: result.Page <= 1,
			},
			discordgo.Button{
				Label: "Следующая →", Style: discordgo.SecondaryButton,
				CustomID: fmt.Sprintf("fm-item-search-page:%s:%d", key, result.Page+1),
				Disabled: !result.HasNext,
			},
		}
		components = append(components, discordgo.ActionsRow{Components: navigation})
	}
	return components
}

func (b *bot) handleItemSearchPage(s *discordgo.Session, i *discordgo.InteractionCreate) {
	parts := strings.Split(i.MessageComponentData().CustomID, ":")
	if len(parts) != 3 {
		b.reply(s, i, "Навигация поиска устарела. Повтори поиск предметов.", nil)
		return
	}
	u := interactionUser(i)
	page, err := strconv.Atoi(parts[2])
	if u == nil || err != nil || page < 1 {
		b.reply(s, i, "Некорректная страница поиска.", nil)
		return
	}
	key := parts[1]
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "item-search" && flow.stage == "results" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid {
		flow.page = page - 1
	}
	var query, itemType, source, sort string
	if valid {
		query, itemType, source, sort = flow.itemSearchQuery, flow.itemSearchType, flow.itemSearchSource, flow.itemSearchSort
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Поиск устарел или принадлежит другому пользователю. Повтори поиск.", nil)
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	id := b.identity(i, u)
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
		"query": query, "page": page,
	}
	if itemType != "" {
		payload["type"] = itemType
	}
	if source != "" {
		payload["source"] = source
	}
	if sort != "" {
		payload["sort"] = sort
	}
	var result itemSearchResult
	if err := b.post(ItemSearchPath, payload, &result); err != nil {
		b.edit(s, i, "Не удалось открыть страницу поиска: "+err.Error(), nil)
		return
	}
	b.editItemSearch(s, i, query, result, itemType, source, sort)
}

func (b *bot) handleItemSearchOpenButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "fm-item-search-modal", Title: "Поиск предметов Foundry",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{Components: []discordgo.MessageComponent{
					discordgo.TextInput{CustomID: "query", Label: "Название или часть названия", Style: discordgo.TextInputShort, Placeholder: "Например, зелье лечения", Required: true, MinLength: 2, MaxLength: 100},
				}},
			},
		},
	}
	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		log.Printf("Discord item search modal: %v", err)
	}
}

func (b *bot) handleItemSearchModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	if i.ModalSubmitData().CustomID != "fm-item-search-modal" {
		return false
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	query := strings.TrimSpace(adventureModalTextInputs(i.ModalSubmitData().Components)["query"])
	if len([]rune(query)) < 2 || len([]rune(query)) > 100 {
		b.reply(s, i, "Запрос должен содержать от 2 до 100 символов.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return true
	}
	id := b.identity(i, u)
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs, "query": query, "page": 1,
	}
	var result itemSearchResult
	if err := b.post(ItemSearchPath, payload, &result); err != nil {
		b.edit(s, i, "Не удалось выполнить поиск предметов: "+err.Error(), nil)
		return true
	}
	b.editItemSearch(s, i, query, result)
	return true
}

func itemGiveCardComponents(uuid, category string) []discordgo.MessageComponent {
	// Only explicitly classified equipment can be granted from a card.
	if category != "equipment" || len(uuid) == 0 || len(uuid) > 82 ||
		(!strings.HasPrefix(uuid, "Compendium.") && !strings.HasPrefix(uuid, "Item.")) {
		return nil
	}
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Выдать персонажу", Style: discordgo.PrimaryButton, CustomID: "fm-item-give-start:" + uuid},
	}}}
}

func (b *bot) handleItemGiveStartButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	uuid := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-item-give-start:")
	if uuid == "" || len(uuid) > 82 || (!strings.HasPrefix(uuid, "Compendium.") && !strings.HasPrefix(uuid, "Item.")) {
		b.reply(s, i, "Этот предмет нельзя выдать из карточки. Используй /item-give для предметов из Actor.", nil)
		return
	}
	key, err := randomKey()
	if err != nil {
		b.reply(s, i, "Не удалось подготовить выдачу предмета.", nil)
		return
	}
	b.mu.Lock()
	b.pruneFlowsLocked()
	b.flows[key] = &selectionFlow{
		mode: "item-give-card", stage: "modal", discordID: u.ID, guildID: i.GuildID,
		itemUUID: uuid, expiresAt: time.Now().Add(10 * time.Minute),
	}
	b.mu.Unlock()
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "fm-item-give-modal:" + key,
			Title:    "Выдача предмета",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{Components: []discordgo.MessageComponent{
					discordgo.TextInput{CustomID: "quantity", Label: "Количество (1–999)", Style: discordgo.TextInputShort, Placeholder: "1", Value: "1", Required: true, MaxLength: 3},
				}},
			},
		},
	}
	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		log.Printf("Discord Item grant modal: %v", err)
		b.mu.Lock()
		delete(b.flows, key)
		b.mu.Unlock()
	}
}

func (b *bot) showItemInventory(s *discordgo.Session, i *discordgo.InteractionCreate, u *discordgo.User, characterID, characterName, actorUUID string, returnDetailKey ...string) {
	var inventory struct {
		CharacterID string `json:"character_id"`
		ActorUUID   string `json:"actor_uuid"`
		Items       []struct {
			UUID     string `json:"uuid"`
			Name     string `json:"name"`
			Type     string `json:"type"`
			Category string `json:"category"`
			Quantity *int   `json:"quantity"`
			Level    *int   `json:"level"`
		} `json:"items"`
	}
	payload := map[string]any{"guild_id": i.GuildID, "discord_user_id": u.ID, "discord_role_ids": b.identity(i, u).DiscordRoleIDs}
	if characterID != "" {
		payload["character_id"] = characterID
	} else if actorUUID != "" {
		payload["actor_uuid"] = actorUUID
	} else {
		b.edit(s, i, "Не удалось определить персонажа для инвентаря.", nil)
		return
	}
	if err := b.post(ItemInventoryPath, payload, &inventory); err != nil {
		b.edit(s, i, "Не удалось загрузить инвентарь Foundry: "+err.Error(), nil)
		return
	}
	fields := make([]*discordgo.MessageEmbedField, 0, len(inventory.Items))
	transferItems := make([]inventoryItemChoice, 0, len(inventory.Items))
	for _, item := range inventory.Items {
		quantity := "?"
		if item.Quantity != nil {
			quantity = strconv.Itoa(*item.Quantity)
		}
		value := fmt.Sprintf("Тип: %s · Количество: %s", item.Type, quantity)
		if item.Level != nil {
			value += " · Уровень: " + strconv.Itoa(*item.Level)
		}
		fields = append(fields, &discordgo.MessageEmbedField{Name: truncateLabel(item.Name), Value: value, Inline: false})
		if item.Category == "equipment" && item.UUID != "" {
			transferItems = append(transferItems, inventoryItemChoice{
				UUID: item.UUID, Name: item.Name, Type: item.Type, Category: item.Category,
				Quantity: item.Quantity, Level: item.Level,
			})
		}
	}
	if len(fields) > 25 {
		fields = fields[:25]
	}
	if len(fields) == 0 {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Инвентарь", Value: "Снаряжение пока отсутствует.", Inline: false})
	}
	components := []discordgo.MessageComponent{}
	if len(transferItems) > 0 {
		key, err := randomKey()
		if err != nil {
			b.edit(s, i, "Не удалось подготовить управление инвентарём.", nil)
			return
		}
		flow := &selectionFlow{
			mode: "item-inventory-transfer", stage: "inventory-ready",
			discordID: u.ID, guildID: i.GuildID, sourceCharacterID: characterID,
			itemName: characterName, inventoryItems: transferItems,
			expiresAt: time.Now().Add(10 * time.Minute),
		}
		b.mu.Lock()
		b.pruneFlowsLocked()
		b.flows[key] = flow
		b.mu.Unlock()
		components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Передать предмет", Style: discordgo.PrimaryButton, CustomID: "fm-inventory-transfer:" + key},
		}})
	}
	components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Поиск предметов", Style: discordgo.PrimaryButton, CustomID: "fm-item-search-open"},
		discordgo.Button{Label: "Сделки", Style: discordgo.SecondaryButton, CustomID: "fm-deals-list"},
	}})
	if len(returnDetailKey) > 0 && returnDetailKey[0] != "" {
		components = append(components, characterCardReturnComponents(returnDetailKey[0])...)
	} else {
		components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}})
	}
	embed := &discordgo.MessageEmbed{
		Title:       truncateLabel(escapeDiscordMarkdown(characterName)) + " · Инвентарь Foundry",
		Description: "Актуальный инвентарь прочитан напрямую из Foundry. Для передачи нажми «Передать предмет» и выбери снаряжение из списка.",
		Color:       0x5865F2, Fields: fields,
	}
	content := ""
	embeds := []*discordgo.MessageEmbed{embed}
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &content, Embeds: &embeds, Components: &components}); err != nil {
		log.Printf("Discord item inventory panel update failed: interaction=%s application=%s: %v", i.ID, i.AppID, err)
	}
}

func inventorySelectorComponents(key string, flow *selectionFlow) []discordgo.MessageComponent {
	start, end := pageBounds(len(flow.inventoryItems), flow.page)
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, item := range flow.inventoryItems[start:end] {
		label := truncateButtonLabel(item.Name)
		description := item.Type
		if item.Quantity != nil {
			description += " · Количество: " + strconv.Itoa(*item.Quantity)
		}
		options = append(options, discordgo.SelectMenuOption{Label: label, Value: item.UUID, Description: truncateButtonLabel(description)})
	}
	minimum := 1
	components := []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-inventory-item:" + key,
			Placeholder: "Выбери предмет для передачи", MinValues: &minimum, MaxValues: 1, Options: options},
	}}}
	if len(flow.inventoryItems) > 25 {
		maxPage := (len(flow.inventoryItems) - 1) / 25
		components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "← Назад", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-inventory-page:%s:%d", key, flow.page-1), Disabled: flow.page == 0},
			discordgo.Button{Label: fmt.Sprintf("Страница %d/%d", flow.page+1, maxPage+1), Style: discordgo.SecondaryButton, CustomID: "fm-inventory-page:" + key + ":current", Disabled: true},
			discordgo.Button{Label: "Далее →", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-inventory-page:%s:%d", key, flow.page+1), Disabled: flow.page >= maxPage},
		}})
	}
	return components
}

func (b *bot) handleInventoryTransferButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-inventory-transfer:")
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && key != "" && flow.mode == "item-inventory-transfer" && flow.stage == "inventory-ready" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if !valid {
		b.mu.Unlock()
		b.reply(s, i, "Панель инвентаря устарела. Открой инвентарь заново.", nil)
		return
	}
	flow.stage, flow.page = "inventory-item", 0
	components := inventorySelectorComponents(key, flow)
	b.mu.Unlock()
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{Content: "Выбери снаряжение, которое нужно передать:", Components: components},
	}); err != nil {
		log.Printf("Discord inventory item selector: %v", err)
	}
}

func (b *bot) handleInventoryPageButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	parts := strings.Split(i.MessageComponentData().CustomID, ":")
	if len(parts) != 3 || parts[0] != "fm-inventory-page" {
		b.reply(s, i, "Кнопка страниц инвентаря повреждена. Открой инвентарь заново.", nil)
		return
	}
	page, err := strconv.Atoi(parts[2])
	if err != nil {
		b.reply(s, i, "Некорректный номер страницы.", nil)
		return
	}
	key := parts[1]
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "item-inventory-transfer" && flow.stage == "inventory-item" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	maxPage := -1
	if valid {
		maxPage = (len(flow.inventoryItems) - 1) / 25
	}
	if !valid || page < 0 || page > maxPage {
		b.mu.Unlock()
		b.reply(s, i, "Страница инвентаря устарела. Открой /item-inventory заново.", nil)
		return
	}
	flow.page = page
	components := inventorySelectorComponents(key, flow)
	b.mu.Unlock()
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{Components: components},
	}); err != nil {
		log.Printf("Discord inventory page update: %v", err)
	}
}

func (b *bot) handleInventoryItemSelect(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-inventory-item:")
	values := i.MessageComponentData().Values
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && key != "" && flow.mode == "item-inventory-transfer" && flow.stage == "inventory-item" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID && len(values) == 1
	if valid {
		valid = false
		for _, item := range flow.inventoryItems {
			if item.UUID == values[0] && item.Category == "equipment" {
				flow.itemUUID, flow.itemName, flow.stage = item.UUID, item.Name, "modal"
				valid = true
				break
			}
		}
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Выбранный предмет больше недоступен. Обнови инвентарь и попробуй снова.", nil)
		return
	}
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "fm-item-give-modal:" + key,
			Title:    "Передача предмета",
			Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.TextInput{CustomID: "quantity", Label: "Количество (1–999)", Style: discordgo.TextInputShort, Placeholder: "1", Value: "1", Required: true, MaxLength: 3},
			}}},
		},
	}
	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		log.Printf("Discord inventory item transfer modal: %v", err)
	}
}

func (b *bot) handleItemTransferStartButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-item-transfer-start:")
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && key != "" && flow.mode == "item-give-card" && flow.stage == "modal" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID &&
		flow.sourceCharacterID != ""
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Выбор предмета устарел или принадлежит другому пользователю. Открой инвентарь заново.", nil)
		return
	}
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "fm-item-give-modal:" + key,
			Title:    "Передача предмета",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{Components: []discordgo.MessageComponent{
					discordgo.TextInput{CustomID: "quantity", Label: "Количество (1–999)", Style: discordgo.TextInputShort, Placeholder: "1", Value: "1", Required: true, MaxLength: 3},
				}},
			},
		},
	}
	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		log.Printf("Discord Item transfer modal: %v", err)
	}
}

func (b *bot) handleItemGiveModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.ModalSubmitData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) != 2 || parts[0] != "fm-item-give-modal" {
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
	valid := ok && (flow.mode == "item-give-card" || flow.mode == "item-inventory-transfer") && flow.stage == "modal" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if valid {
		delete(b.flows, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Форма выдачи устарела или принадлежит другому пользователю. Открой карточку предмета заново.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return true
	}
	values := adventureModalTextInputs(data.Components)
	quantity, err := strconv.Atoi(strings.TrimSpace(values["quantity"]))
	if err != nil || quantity < 1 || quantity > 999 {
		b.edit(s, i, "Количество должно быть от 1 до 999.", nil)
		return true
	}
	b.startItemGiveFlow(s, i, b.identity(i, u), u, flow.itemUUID, quantity, flow.sourceCharacterID, "")

	return true
}

func (b *bot) handleItemNoAdventureButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-item-no-adventure:")
	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && key != "" && flow.mode == "item-give" && flow.stage == "adventure" &&
		time.Now().Before(flow.expiresAt) && flow.discordID == u.ID && flow.guildID == i.GuildID
	if !valid {
		b.mu.Unlock()
		b.reply(s, i, "Выбор устарел или принадлежит другому пользователю. Запусти выдачу заново.", nil)
		return
	}
	flow.adventureID, flow.adventureTitle, flow.stage, flow.page = "", "", "character", 0
	components := b.characterSelectionComponents(key, flow)
	b.mu.Unlock()
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{
			Content:    "Выдача без привязки к приключению. Выбери персонажа-получателя:",
			Components: components,
		},
	})
}

func (b *bot) startItemGiveFlow(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, u *discordgo.User, itemUUID string, quantity int, sourceCharacterID, adventureID string) {
	if strings.TrimSpace(itemUUID) == "" || quantity < 1 || quantity > 999 {
		b.edit(s, i, "Укажи корректный предмет и количество от 1 до 999.", nil)
		return
	}
	var targets struct {
		Characters []character `json:"characters"`
	}
	targetsPayload := struct {
		identity
		AdventureID string `json:"adventure_id,omitempty"`
	}{id, strings.TrimSpace(adventureID)}
	if err := b.post(ItemTargetsPath, targetsPayload, &targets); err != nil {
		b.edit(s, i, "Не удалось получить список персонажей: "+err.Error(), nil)
		return
	}
	if len(targets.Characters) == 0 {
		b.edit(s, i, "Нет связанных персонажей, которым можно выдать предмет.", nil)
		return
	}
	if sourceCharacterID != "" {
		eligible := targets.Characters[:0]
		for _, target := range targets.Characters {
			if target.ID != sourceCharacterID {
				eligible = append(eligible, target)
			}
		}
		targets.Characters = eligible
		if len(targets.Characters) == 0 {
			b.edit(s, i, "Нет другого связанного персонажа для получения этого предмета.", nil)
			return
		}
	}
	var detail itemDetailView
	itemPayload := struct {
		identity
		UUID string `json:"uuid"`
	}{id, itemUUID}
	if err := b.post(ItemDetailPath, itemPayload, &detail); err != nil {
		b.edit(s, i, "Не удалось проверить предмет Foundry: "+err.Error(), nil)
		return
	}
	if detail.Category != "equipment" {
		b.edit(s, i, "Выдавать можно только предметы категории **equipment**. Заклинания, способности и прочие документы не подходят.", nil)
		return
	}
	flow := &selectionFlow{
		mode: "item-give", stage: "character", discordID: u.ID, guildID: i.GuildID,
		adventureID: strings.TrimSpace(adventureID), itemUUID: itemUUID, itemName: detail.Name,
		sourceCharacterID: sourceCharacterID, quantity: quantity,
		characters: targets.Characters, expiresAt: time.Now().Add(10 * time.Minute),
	}
	if flow.adventureID == "" {
		var adventures adventureChoiceList
		listPayload := struct {
			identity
			Action string `json:"action"`
		}{id, "list"}
		listPayload.Action = "gm_list"
		if err := b.post(AdventureSignupPath, listPayload, &adventures); err != nil {
			b.edit(s, i, "Не удалось получить список приключений: "+err.Error(), nil)
			return
		}
		flow.adventures = adventures.Adventures
		if len(flow.adventures) > 0 {
			flow.stage = "adventure"
		}
	}
	key, err := randomKey()
	if err != nil {
		b.edit(s, i, "Не удалось подготовить выбор получателя.", nil)
		return
	}
	b.mu.Lock()
	b.pruneFlowsLocked()
	b.flows[key] = flow
	b.mu.Unlock()
	if flow.stage == "adventure" {
		b.edit(s, i, "Выбери приключение для записи награды или нажми «Выдать без приключения» для обычной передачи:", adventureSelectionComponents(key, flow))
		return
	}
	b.edit(s, i, "Выбери персонажа-получателя. Выдача будет оформлена без привязки к приключению. Перед изменением Foundry будет показана сводка и отдельное подтверждение:", b.characterSelectionComponents(key, flow))
}

func adventureSelectionComponents(key string, flow *selectionFlow) []discordgo.MessageComponent {
	start, end := pageBounds(len(flow.adventures), flow.page)
	minimum := 1
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, item := range flow.adventures[start:end] {
		label := truncateButtonLabel(item.Title)
		description := fmt.Sprintf("%s · уровень %d–%d · мест %d/%d", item.Status, item.MinLevel, item.MaxLevel, item.Occupied, item.Seats)
		options = append(options, discordgo.SelectMenuOption{
			Label: label, Value: item.ID, Description: truncateButtonLabel(description),
		})
	}
	rows := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.SelectMenu{
				MenuType: discordgo.StringSelectMenu, CustomID: "fm-adventure:" + key,
				Placeholder: "Выбери приключение", MinValues: &minimum, MaxValues: 1, Options: options,
			},
		}},
	}
	if len(flow.adventures) > 25 {
		rows = append(rows, pageButtons("fm-page:"+key+":"+flow.stage, flow.page, len(flow.adventures)))
	}
	rows = append(rows, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Выдать без приключения", Style: discordgo.SecondaryButton, CustomID: "fm-item-no-adventure:" + key},
	}})
	return rows
}

func (b *bot) refreshItemGiveTargets(s *discordgo.Session, i *discordgo.InteractionCreate, key, adventureID, adventureTitle string) {
	u := interactionUser(i)
	if u == nil {
		b.edit(s, i, "Не удалось определить пользователя.", nil)
		return
	}
	var targets struct {
		Characters []character `json:"characters"`
	}
	payload := struct {
		identity
		AdventureID string `json:"adventure_id"`
	}{b.identity(i, u), adventureID}
	if err := b.post(ItemTargetsPath, payload, &targets); err != nil {
		b.edit(s, i, "Не удалось получить подходящих получателей для приключения: "+err.Error(), nil)
		return
	}

	b.mu.Lock()
	flow, ok := b.flows[key]
	valid := ok && flow.mode == "item-give" && flow.stage == "character" &&
		flow.discordID == u.ID && flow.guildID == i.GuildID && time.Now().Before(flow.expiresAt) &&
		flow.adventureID == adventureID
	if valid {
		flow.characters = targets.Characters
		flow.page = 0
	}
	var components []discordgo.MessageComponent
	if valid && len(flow.characters) > 0 {
		components = b.characterSelectionComponents(key, flow)
	}
	b.mu.Unlock()
	if !valid {
		b.edit(s, i, "Выбор приключения устарел. Запусти выдачу предмета заново.", nil)
		return
	}
	if len(targets.Characters) == 0 {
		b.edit(s, i, "В приключении **"+escapeDiscordMarkdown(adventureTitle)+"** пока нет подтверждённых персонажей с привязанными Actor. Выдача не может быть продолжена.", nil)
		return
	}
	b.edit(s, i, "Для приключения **"+escapeDiscordMarkdown(adventureTitle)+"** доступны только подтверждённые участники. Выбери персонажа-получателя:", components)
}

func operationUUIDPatternForBot(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, r := range value {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
				return false
			}
		}
	}
	return true
}

func (b *bot) handleItemGiveButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return
	}

	key := strings.TrimPrefix(i.MessageComponentData().CustomID, "fm-item-give:")
	b.mu.Lock()
	pending, ok := b.pendingItemGrants[key]
	valid := ok && key != "" && time.Now().Before(pending.expiresAt) &&
		pending.discordID == u.ID && pending.guildID == i.GuildID
	if valid {
		// Consume confirmation before the request: a second click cannot repeat the mutation.
		delete(b.pendingItemGrants, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Подтверждение выдачи устарело или принадлежит другому пользователю. Запусти команду заново.", nil)
		return
	}

	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	}); err != nil {
		return
	}

	payload := struct {
		identity
		AdventureID       string `json:"adventure_id"`
		OperationID       string `json:"operation_id"`
		TargetCharacterID string `json:"target_character_id"`
		SourceCharacterID string `json:"source_character_id,omitempty"`
		ItemUUID          string `json:"item_uuid"`
		Quantity          int    `json:"quantity"`
	}{
		identity:          b.identity(i, u),
		AdventureID:       pending.adventureID,
		OperationID:       pending.operationID,
		TargetCharacterID: pending.targetCharacterID,
		SourceCharacterID: pending.sourceCharacterID,
		ItemUUID:          pending.itemUUID,
		Quantity:          pending.quantity,
	}

	var result struct {
		OperationID   string `json:"operation_id"`
		Status        string `json:"status"`
		Verified      bool   `json:"verified"`
		Message       string `json:"message"`
		ChatLogStatus string `json:"chat_log_status"`
	}
	if err := b.post(ItemGivePath, payload, &result); err != nil {
		message := "Не удалось подтвердить результат выдачи: " + err.Error() +
			"\nНе запускай повторную выдачу, пока не установлен результат операции."
		if pending.adventureID != "" {
			message += "\nПроверь /adventure-rewards."
		}
		b.edit(s, i, message, nil)
		return
	}

	switch {
	case result.Status == "delivered" && result.Verified:
		message := "Предмет передан и подтверждён чтением Actor из Foundry. Операция: " + result.OperationID + "."
		switch result.ChatLogStatus {
		case "sent":
			message += "\nЛог-сообщение опубликовано в чате Foundry."
		case "unknown":
			message += "\nНе удалось подтвердить публикацию лог-сообщения в чате Foundry; проверь чат и логи API."
		default:
			message += "\nПубликация лог-сообщений в чате Foundry не настроена."
		}
		b.edit(s, i, message, nil)
	case result.Status == "needs_review":
		message := "Foundry не подтвердил однозначный результат. Операция отправлена на проверку мастером: " +
			result.OperationID + ". Не повторяй выдачу."
		if result.Message != "" {
			message += "\nПричина: " + result.Message
		}
		b.edit(s, i, message, nil)
	default:
		message := "Операция сохранена со статусом «" + result.Status + "». Не повторяй выдачу, пока не проверен результат."
		if pending.adventureID != "" {
			message += " Проверь /adventure-rewards."
		}
		b.edit(s, i, message, nil)
	}
}

func randomUUID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" +
		encoded[16:20] + "-" + encoded[20:32], nil
}
