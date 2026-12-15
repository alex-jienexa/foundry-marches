package main

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const PlayerHomePath = "/api/internal/discord/player-home"

type playerHomeCharacter struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Portrait *string `json:"portrait_url,omitempty"`
	Level    int     `json:"level"`
	XP       int     `json:"xp"`
	Ancestry string  `json:"ancestry,omitempty"`
	Class    string  `json:"class,omitempty"`
	Status   string  `json:"status"`
}

type playerHomeSignup struct {
	AdventureID    string  `json:"adventure_id"`
	AdventureTitle string  `json:"adventure_title"`
	CharacterName  string  `json:"character_name"`
	State          string  `json:"state"`
	OfferExpiresAt *string `json:"offer_expires_at,omitempty"`
}

type playerHomeResult struct {
	Status              string                `json:"status"`
	CampaignName        string                `json:"campaign_name,omitempty"`
	Characters          []playerHomeCharacter `json:"characters"`
	ActiveSlots         int                   `json:"active_slots"`
	MaxActiveSlots      int                   `json:"max_active_slots"`
	RemainingSlots      int                   `json:"remaining_slots"`
	Signups             []playerHomeSignup    `json:"signups"`
	UnreadNotifications int                   `json:"unread_notifications"`
	SectionErrors       []string              `json:"section_errors,omitempty"`
}

func playerHomeEmbed(home playerHomeResult) *discordgo.MessageEmbed {
	embed := &discordgo.MessageEmbed{Title: "Мой кабинет", Color: 0x5865F2}
	if home.Status == "unregistered" {
		embed.Description = "Аккаунт ещё не зарегистрирован. Выполни /register, чтобы открыть доступ к игровым функциям."
		embed.Fields = []*discordgo.MessageEmbedField{
			{Name: "Следующий шаг", Value: "`/register` → затем `/character-connect`, чтобы привязать персонажа Foundry.", Inline: false},
		}
		return embed
	}
	if home.CampaignName != "" {
		embed.Description = "Кампания: **" + truncateLabel(home.CampaignName) + "**"
	} else {
		embed.Description = "Активная кампания сейчас не определена."
	}
	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name:   "Персонажи",
		Value:  fmt.Sprintf("Слотов занято: **%d/%d** · свободно: **%d**", home.ActiveSlots, home.MaxActiveSlots, home.RemainingSlots),
		Inline: false,
	})
	if len(home.Characters) == 0 {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name: "Твои персонажи", Value: "Подтверждённых персонажей пока нет. Следующий шаг: `/character-connect`.", Inline: false,
		})
	} else {
		lines := make([]string, 0, len(home.Characters))
		for _, character := range home.Characters {
			if len(lines) == 8 {
				lines = append(lines, "… и другие персонажи; полный список: /my-characters")
				break
			}
			line := fmt.Sprintf("**%s** · уровень %d · %s", truncateLabel(character.Name), character.Level, characterStatusLabel(character.Status))
			if character.Class != "" {
				line += " · " + truncateLabel(character.Class)
			}
			lines = append(lines, line)
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Твои персонажи", Value: strings.Join(lines, "\n"), Inline: false})
	}
	if len(home.Signups) == 0 {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Приключения", Value: "Активных заявок нет. Посмотреть наборы: `/adventures`.", Inline: false})
	} else {
		lines := make([]string, 0, len(home.Signups))
		for _, signup := range home.Signups {
			line := fmt.Sprintf("**%s** · %s · %s", truncateLabel(signup.AdventureTitle), truncateLabel(signup.CharacterName), adventureSignupStateLabel(signup.State))
			if signup.OfferExpiresAt != nil {
				line += " · предложение до " + *signup.OfferExpiresAt
			}
			lines = append(lines, line)
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Твои заявки", Value: strings.Join(lines, "\n"), Inline: false})
	}
	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name: "Уведомления", Value: fmt.Sprintf("Непрочитанных: **%d** · открой `/notifications`.", home.UnreadNotifications), Inline: false,
	})
	if len(home.Characters) == 0 {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Следующий шаг", Value: "`/character-connect` — привязать персонажа · `/help` — справка.", Inline: false})
	} else {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Быстрые действия", Value: "`/my-character` — карточка · `/say` — реплика от лица персонажа · `/adventure-mine` — мои заявки · `/help` — справка.", Inline: false})
	}
	if len(home.SectionErrors) > 0 {
		embed.Footer = &discordgo.MessageEmbedFooter{Text: "Часть данных временно недоступна: " + strings.Join(home.SectionErrors, ", ") + ". Остальные разделы показаны."}
	} else if home.Status == "partial" {
		embed.Footer = &discordgo.MessageEmbedFooter{Text: "Показаны доступные данные; часть разделов временно недоступна."}
	}
	return embed
}

func (b *bot) showPlayerHome(s *discordgo.Session, i *discordgo.InteractionCreate, id identity) {
	var result playerHomeResult
	if err := b.post(PlayerHomePath, id, &result); err != nil {
		b.edit(s, i, "Не удалось открыть кабинет: "+err.Error(), nil)
		return
	}
	components := []discordgo.MessageComponent{}
	if result.Status != "unregistered" {
		components = []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Персонажи", Style: discordgo.SecondaryButton, CustomID: "fm-home-characters"},
			discordgo.Button{Label: "Приключения", Style: discordgo.SecondaryButton, CustomID: "fm-home-adventures"},
			discordgo.Button{Label: "Уведомления", Style: discordgo.PrimaryButton, CustomID: "fm-home-notifications"},
		}}}
	}
	b.editEmbedWithComponents(s, i, playerHomeEmbed(result), components)
}

func (b *bot) handlePlayerHomeComponent(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	customID := i.MessageComponentData().CustomID
	if !strings.HasPrefix(customID, "fm-home-") {
		return false
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return true
	}
	id := b.identity(i, u)
	switch customID {
	case "fm-home-characters":
		var result myCharactersResult
		if err := b.post(MyCharactersPath, id, &result); err != nil {
			b.edit(s, i, "Не удалось получить персонажей: "+err.Error(), nil)
			return true
		}
		b.editEmbeds(s, i, myCharactersEmbeds(result, b.foundryPublicBaseURL))
	case "fm-home-adventures":
		b.showPlayerHomeAdventures(s, i, id)
	case "fm-home-notifications":
		b.showNotifications(s, i, id, 1, "all")
	default:
		b.edit(s, i, "Это действие кабинета больше недоступно. Открой /me заново.", nil)
	}
	return true
}

func (b *bot) showPlayerHomeAdventures(s *discordgo.Session, i *discordgo.InteractionCreate, id identity) {
	var result adventureListResponse
	if err := b.post(AdventureSignupPath, struct {
		identity
		Action string `json:"action"`
	}{id, "list"}, &result); err != nil {
		b.edit(s, i, "Не удалось получить приключения: "+err.Error(), nil)
		return
	}
	if len(result.Adventures) == 0 {
		b.edit(s, i, "Сейчас нет опубликованных приключений в активной кампании. Команда для повторной проверки: /adventures.", nil)
		return
	}
	embed := &discordgo.MessageEmbed{Title: "Приключения активной кампании", Color: 0x5865F2}
	for _, adventure := range result.Adventures {
		if len(embed.Fields) == 10 {
			break
		}
		schedule := "дата не определена"
		if adventure.StartsAt != nil {
			schedule = *adventure.StartsAt
		}
		state := "нет заявки"
		if adventure.MyState != nil {
			state = adventureSignupStateLabel(*adventure.MyState)
		}
		value := fmt.Sprintf("Уровни: **%d–%d** · Места: **%d/%d**\n%s · Твоя заявка: **%s**",
			adventure.MinLevel, adventure.MaxLevel, adventure.Occupied, adventure.Seats, schedule, state)
		if adventure.Description != "" {
			value += "\n" + truncateLabel(adventure.Description)
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: truncateLabel(adventure.Title), Value: value, Inline: false})
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: "Для подачи заявки используй /adventure-apply."}
	b.editEmbed(s, i, embed)
}
