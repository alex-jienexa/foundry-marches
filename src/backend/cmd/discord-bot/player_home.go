package main

import (
	"fmt"
	"strconv"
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

type playerHomeGMAdventure struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type playerHomeGMAdventureList struct {
	Adventures []playerHomeGMAdventure `json:"adventures"`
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
		buttons := []discordgo.MessageComponent{
			discordgo.Button{Label: "Персонажи", Style: discordgo.SecondaryButton, CustomID: "fm-home-characters"},
			discordgo.Button{Label: "Приключения", Style: discordgo.SecondaryButton, CustomID: "fm-home-adventures"},
			discordgo.Button{Label: "Уведомления", Style: discordgo.PrimaryButton, CustomID: "fm-home-notifications"},
			discordgo.Button{Label: "Обновить", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}
		var gmList playerHomeGMAdventureList
		gmPayload := map[string]any{
			"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
			"discord_role_ids": id.DiscordRoleIDs, "action": "manage_list",
		}
		if err := b.post(AdventureSignupPath, gmPayload, &gmList); err == nil {
			buttons = append(buttons, discordgo.Button{Label: "Мастерская", Style: discordgo.SuccessButton, CustomID: "fm-home-gm-adventures"})
		}
		components = []discordgo.MessageComponent{discordgo.ActionsRow{Components: buttons}}
	}
	b.editEmbedWithComponents(s, i, playerHomeEmbed(result), components)
}

func (b *bot) handlePlayerHomeComponent(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	customID := i.MessageComponentData().CustomID
	if !strings.HasPrefix(customID, "fm-home-") && customID != "fm-home" {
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
	switch {
	case customID == "fm-home":
		b.showPlayerHome(s, i, id)
	case customID == "fm-home-characters":
		b.startMyCharacterLookup(s, i, id, u)
	case customID == "fm-home-adventures":
		b.showPlayerHomeAdventures(s, i, id, 1)
	case customID == "fm-home-gm-adventures":
		b.showPlayerHomeGMAdventures(s, i, id, 1)
	case strings.HasPrefix(customID, "fm-home-gm-adventures-page:"):
		page, err := strconv.Atoi(strings.TrimPrefix(customID, "fm-home-gm-adventures-page:"))
		if err != nil || page < 1 {
			b.edit(s, i, "Страница мастерской устарела. Открой раздел заново.", nil)
			return true
		}
		b.showPlayerHomeGMAdventures(s, i, id, page)
	case strings.HasPrefix(customID, "fm-home-gm-adventure-select:"):
		data := i.MessageComponentData()
		if len(data.Values) != 1 {
			b.edit(s, i, "Выбери одно приключение.", nil)
			return true
		}
		b.showAdventureManageCard(s, i, id, data.Values[0], "Открыта панель управления приключением.")
	case strings.HasPrefix(customID, "fm-home-adventures-refresh:"):
		page, returnKey, ok := parseAdventureCatalogID(customID, "fm-home-adventures-refresh")
		if !ok {
			b.edit(s, i, "Кнопка обновления устарела. Открой каталог заново.", nil)
			return true
		}
		b.showPlayerHomeAdventures(s, i, id, page, returnKey)
	case strings.HasPrefix(customID, "fm-home-adventures-page:"):
		page, returnKey, ok := parseAdventureCatalogID(customID, "fm-home-adventures-page")
		if !ok {
			b.edit(s, i, "Страница каталога устарела. Открой раздел приключений заново.", nil)
			return true
		}
		b.showPlayerHomeAdventures(s, i, id, page, returnKey)
	case strings.HasPrefix(customID, "fm-home-adventure-select:"):
		data := i.MessageComponentData()
		if len(data.Values) != 1 {
			b.edit(s, i, "Выбери одно приключение.", nil)
			return true
		}
		page, returnKey, ok := parseAdventureCatalogID(customID, "fm-home-adventure-select")
		if !ok {
			b.edit(s, i, "Выбор приключения устарел. Открой каталог заново.", nil)
			return true
		}
		b.showPlayerHomeAdventureDetails(s, i, id, data.Values[0], page, returnKey)
	case strings.HasPrefix(customID, "fm-home-adventure-detail:"):
		parts := strings.Split(customID, ":")
		if len(parts) != 4 && len(parts) != 5 {
			b.edit(s, i, "Карточка приключения устарела. Открой каталог заново.", nil)
			return true
		}
		page, err := strconv.Atoi(parts[3])
		if err != nil || page < 1 {
			b.edit(s, i, "Страница каталога устарела. Открой каталог заново.", nil)
			return true
		}
		returnKey := ""
		if len(parts) == 5 {
			returnKey = parts[4]
		}
		b.showPlayerHomeAdventureDetails(s, i, id, parts[2], page, returnKey)
	case customID == "fm-home-notifications":
		b.showNotifications(s, i, id, 1, "all")
	default:
		b.edit(s, i, "Это действие кабинета больше недоступно. Открой /me заново.", nil)
	}
	return true
}

func characterCardReturnButtons(key string) []discordgo.MessageComponent {
	if key == "" {
		return []discordgo.MessageComponent{discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"}}
	}
	return []discordgo.MessageComponent{
		discordgo.Button{Label: "К персонажу", Style: discordgo.SecondaryButton, CustomID: "fm-detail:" + key + ":overview"},
		discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
	}
}

func characterCardReturnComponents(key string) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: characterCardReturnButtons(key)}}
}

func adventureCatalogSelectID(page int, returnKey string) string {
	id := fmt.Sprintf("fm-home-adventure-select:%d", page)
	if returnKey != "" {
		id += ":" + returnKey
	}
	return id
}

func adventureCatalogPageID(page int, returnKey string) string {
	id := fmt.Sprintf("fm-home-adventures-page:%d", page)
	if returnKey != "" {
		id += ":" + returnKey
	}
	return id
}

func adventureCatalogRefreshID(page int, returnKey string) string {
	id := fmt.Sprintf("fm-home-adventures-refresh:%d", page)
	if returnKey != "" {
		id += ":" + returnKey
	}
	return id
}

func parseAdventureCatalogID(customID, prefix string) (int, string, bool) {
	parts := strings.Split(customID, ":")
	if len(parts) < 2 || parts[0] != prefix || len(parts) > 3 {
		return 0, "", false
	}
	page, err := strconv.Atoi(parts[1])
	if err != nil || page < 1 {
		return 0, "", false
	}
	key := ""
	if len(parts) == 3 {
		key = parts[2]
	}
	return page, key, true
}

func (b *bot) showPlayerHomeAdventures(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, page int, returnDetailKey ...string) {
	returnKey := ""
	if len(returnDetailKey) > 0 {
		returnKey = returnDetailKey[0]
	}
	var result adventureListResponse
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs, "action": "list",
	}
	if err := b.post(AdventureSignupPath, payload, &result); err != nil {
		b.edit(s, i, "Не удалось получить приключения: "+err.Error(), characterCardReturnComponents(returnKey))
		return
	}
	if len(result.Adventures) == 0 {
		b.edit(s, i, "Сейчас нет опубликованных приключений в активной кампании.", characterCardReturnComponents(returnKey))
		return
	}
	const pageSize = 25
	pages := (len(result.Adventures) + pageSize - 1) / pageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > len(result.Adventures) {
		end = len(result.Adventures)
	}
	embed := &discordgo.MessageEmbed{
		Title:       "Каталог приключений",
		Description: "Выбери приключение в списке ниже, чтобы открыть подробности и подать заявку. Показаны опубликованные приключения активной кампании.",
		Color:       0x5865F2,
	}
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, adventure := range result.Adventures[start:end] {
		schedule := "дата не назначена"
		if adventure.StartsAt != nil {
			schedule = *adventure.StartsAt
		}
		state := "нет заявки"
		if adventure.MyState != nil {
			state = adventureSignupStateLabel(*adventure.MyState)
		}
		value := fmt.Sprintf("Уровни: **%d–%d** · Места: **%d/%d**\nНабор: **%s** · %s · Твоя заявка: **%s**",
			adventure.MinLevel, adventure.MaxLevel, adventure.Occupied, adventure.Seats, adventureStatusLabel(adventure.Status), schedule, state)
		if adventure.Description != "" {
			value += "\n" + truncateLabel(adventure.Description)
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: truncateLabel(adventure.Title), Value: value, Inline: false})
		options = append(options, discordgo.SelectMenuOption{
			Label: truncateButtonLabel(adventure.Title), Value: adventure.ID,
			Description: truncateButtonLabel(fmt.Sprintf("Ур. %d–%d · %d/%d мест", adventure.MinLevel, adventure.MaxLevel, adventure.Occupied, adventure.Seats)),
		})
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Страница %d из %d · Выбери приключение для подробностей", page, pages)}
	minValues := 1
	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{
			MenuType: discordgo.StringSelectMenu, CustomID: adventureCatalogSelectID(page, returnKey),
			Placeholder: "Выбери приключение", MinValues: &minValues, MaxValues: 1, Options: options,
		}}},
	}
	navigation := make([]discordgo.MessageComponent, 0, 2)
	if page > 1 {
		navigation = append(navigation, discordgo.Button{Label: "Назад", Style: discordgo.SecondaryButton, CustomID: adventureCatalogPageID(page-1, returnKey)})
	}
	if page < pages {
		navigation = append(navigation, discordgo.Button{Label: "Далее", Style: discordgo.SecondaryButton, CustomID: adventureCatalogPageID(page+1, returnKey)})
	}
	if len(navigation) > 0 {
		components = append(components, discordgo.ActionsRow{Components: navigation})
	}
	bottom := []discordgo.MessageComponent{
		discordgo.Button{Label: "Обновить", Style: discordgo.SecondaryButton, CustomID: adventureCatalogRefreshID(page, returnKey)},
	}
	bottom = append(bottom, characterCardReturnButtons(returnKey)...)
	components = append(components, discordgo.ActionsRow{Components: bottom})
	b.editEmbedWithComponents(s, i, embed, components)
}

func (b *bot) showPlayerHomeGMAdventures(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, page int) {
	var result playerHomeGMAdventureList
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs, "action": "manage_list",
	}
	if err := b.post(AdventureSignupPath, payload, &result); err != nil {
		b.edit(s, i, "Управление приключениями недоступно: "+err.Error(), []discordgo.MessageComponent{
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"}}},
		})
		return
	}
	if len(result.Adventures) == 0 {
		b.edit(s, i, "Пока нет приключений для управления. Создай черновик командой /adventure-create.", []discordgo.MessageComponent{
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"}}},
		})
		return
	}
	const pageSize = 25
	pages := (len(result.Adventures) + pageSize - 1) / pageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > len(result.Adventures) {
		end = len(result.Adventures)
	}
	embed := &discordgo.MessageEmbed{
		Title:       "Мастерская приключений",
		Description: "Выбери приключение, чтобы открыть существующую панель состава, очереди, расписания и управления состоянием.",
		Color:       0x5865F2,
	}
	options := make([]discordgo.SelectMenuOption, 0, end-start)
	for _, adventure := range result.Adventures[start:end] {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:   truncateLabel(adventure.Title),
			Value:  "Состояние: **" + adventureStatusLabel(adventure.Status) + "**",
			Inline: false,
		})
		options = append(options, discordgo.SelectMenuOption{
			Label: truncateButtonLabel(adventure.Title), Value: adventure.ID,
			Description: truncateButtonLabel(adventureStatusLabel(adventure.Status)),
		})
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Страница %d из %d · GM-only список", page, pages)}
	minValues := 1
	components := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{discordgo.SelectMenu{
			MenuType: discordgo.StringSelectMenu, CustomID: fmt.Sprintf("fm-home-gm-adventure-select:%d", page),
			Placeholder: "Выбери приключение для управления", MinValues: &minValues, MaxValues: 1, Options: options,
		}}},
	}
	navigation := make([]discordgo.MessageComponent, 0, 3)
	if page > 1 {
		navigation = append(navigation, discordgo.Button{Label: "Назад", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-home-gm-adventures-page:%d", page-1)})
	}
	if page < pages {
		navigation = append(navigation, discordgo.Button{Label: "Далее", Style: discordgo.SecondaryButton, CustomID: fmt.Sprintf("fm-home-gm-adventures-page:%d", page+1)})
	}
	navigation = append(navigation, discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"})
	components = append(components, discordgo.ActionsRow{Components: navigation})
	b.editEmbedWithComponents(s, i, embed, components)
}

func (b *bot) showPlayerHomeAdventureDetails(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, adventureID string, page int, returnDetailKey ...string) {
	returnKey := ""
	if len(returnDetailKey) > 0 {
		returnKey = returnDetailKey[0]
	}
	var detail adventureDetails
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs, "action": "details", "adventure_id": adventureID,
	}
	if err := b.post(AdventureSignupPath, payload, &detail); err != nil {
		b.edit(s, i, "Приключение больше недоступно или у тебя нет к нему доступа: "+err.Error(), append([]discordgo.MessageComponent{
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "К каталогу", Style: discordgo.SecondaryButton, CustomID: adventureCatalogPageID(page, returnKey)},
			}},
		}, characterCardReturnComponents(returnKey)...))
		return
	}
	embed := adventureAnnouncementEmbed(detail)
	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name: "Состояние регистрации", Value: adventureStatusLabel(detail.Status), Inline: true,
	})
	embed.Footer = &discordgo.MessageEmbedFooter{Text: "Каталог приключений · подробная информация"}
	if detail.MyState != nil {
		state := adventureSignupStateLabel(*detail.MyState)
		if detail.MyQueuePosition != nil {
			state += fmt.Sprintf(" · позиция в очереди: %d", *detail.MyQueuePosition)
		}
		if detail.OfferExpiresAt != nil {
			state += " · предложение до " + *detail.OfferExpiresAt
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Твоя заявка", Value: state, Inline: false})
	} else {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Твоя заявка", Value: "Пока не подана.", Inline: false})
	}
	actions := make([]discordgo.MessageComponent, 0, 3)
	if detail.Status == "registration_open" && detail.MyState == nil {
		actions = append(actions, discordgo.Button{Label: "Записаться", Style: discordgo.SuccessButton, CustomID: "fm-adventure-signup:" + detail.ID})
	}
	actions = append(actions, discordgo.Button{Label: "К каталогу", Style: discordgo.SecondaryButton, CustomID: adventureCatalogPageID(page, returnKey)})
	actions = append(actions, characterCardReturnButtons(returnKey)...)
	b.editEmbedWithComponents(s, i, embed, []discordgo.MessageComponent{discordgo.ActionsRow{Components: actions}})
}
