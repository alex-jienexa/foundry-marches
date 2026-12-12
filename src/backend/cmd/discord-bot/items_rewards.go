package main

import (
	"encoding/json"
	"log"
	"strconv"
	"strings"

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
	if rarity != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Редкость", Value: escapeDiscordMarkdown(rarity), Inline: true})
	}
	if price != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Цена", Value: escapeDiscordMarkdown(price), Inline: true})
	}
	if traits != "" {
		fields = append(fields, &discordgo.MessageEmbedField{Name: "Traits", Value: truncateLabel(escapeDiscordMarkdown(traits)), Inline: false})
	}
	cardDescription := "Категория: " + escapeDiscordMarkdown(detail.Category)
	if description != "" {
		cardDescription += "\n\n" + escapeDiscordMarkdown(description)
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
