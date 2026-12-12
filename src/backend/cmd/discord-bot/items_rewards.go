package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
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
		{Name: "UUID", Value: truncateLabel(detail.UUID), Inline: false},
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
	embed := itemSearchEmbed(query, result, filters...)
	components := itemSearchComponents(result)
	content := ""
	embeds := []*discordgo.MessageEmbed{embed}
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &content, Embeds: &embeds, Components: &components,
	})
	if err != nil {
		log.Printf("Discord Item search edit: %v", err)
	}
}

func itemSearchComponents(result itemSearchResult) []discordgo.MessageComponent {
	buttons := make([]discordgo.MessageComponent, 0, 5)
	for _, item := range result.Items {
		if len(item.UUID) > 85 || strings.TrimSpace(item.UUID) == "" {
			continue
		}
		buttons = append(buttons, discordgo.Button{
			Label: truncateLabel(item.Name), Style: discordgo.SecondaryButton,
			CustomID: "fm-item-info:" + item.UUID,
		})
		if len(buttons) == 5 {
			break
		}
	}
	if len(buttons) == 0 {
		return nil
	}
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: buttons}}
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
		OperationID string `json:"operation_id"`
		Status      string `json:"status"`
		Verified    bool   `json:"verified"`
	}
	if err := b.post(ItemGivePath, payload, &result); err != nil {
		b.edit(s, i, "Не удалось подтвердить результат выдачи: "+err.Error()+
			"\nПроверь /adventure-rewards. Не запускай повторную выдачу, пока не установлен результат операции.", nil)
		return
	}

	switch {
	case result.Status == "delivered" && result.Verified:
		b.edit(s, i, "Предмет выдан и подтверждён чтением Actor из Foundry. Операция: "+result.OperationID, nil)
	case result.Status == "needs_review":
		b.edit(s, i, "Foundry не подтвердил однозначный результат. Операция отправлена на проверку мастером: "+
			result.OperationID+". Не повторяй выдачу.", nil)
	default:
		b.edit(s, i, "Операция сохранена со статусом «"+result.Status+"». Проверь /adventure-rewards перед дальнейшими действиями.", nil)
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
