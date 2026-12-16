package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type adventureListResponse struct {
	Adventures []struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Status      string  `json:"status"`
		StartsAt    *string `json:"starts_at"`
		MinLevel    int     `json:"min_level"`
		MaxLevel    int     `json:"max_level"`
		Seats       int     `json:"seats"`
		Occupied    int     `json:"occupied"`
		MyState     *string `json:"my_signup_state"`
	} `json:"adventures"`
}

type adventureDetails struct {
	ID                    string  `json:"id"`
	Title                 string  `json:"title"`
	Description           string  `json:"description"`
	Hook                  string  `json:"hook"`
	MeetingPlace          string  `json:"meeting_place"`
	Status                string  `json:"status"`
	StartsAt              *string `json:"starts_at"`
	DurationMin           *int    `json:"duration_min"`
	MinLevel              int     `json:"min_level"`
	MaxLevel              int     `json:"max_level"`
	Seats                 int     `json:"seats"`
	Occupied              int     `json:"occupied"`
	MyState               *string `json:"my_signup_state"`
	MyQueuePosition       *int    `json:"my_queue_position"`
	OfferExpiresAt        *string `json:"offer_expires_at"`
	AnnouncementGuildID   string  `json:"announcement_guild_id"`
	AnnouncementChannelID string  `json:"announcement_channel_id"`
	AnnouncementMessageID string  `json:"announcement_message_id"`
}

type adventureSignupListResponse struct {
	Signups []struct {
		SignupID       string  `json:"signup_id"`
		AdventureTitle string  `json:"adventure_title"`
		CharacterName  string  `json:"character_name"`
		State          string  `json:"state"`
		OfferExpiresAt *string `json:"offer_expires_at"`
		LevelAtSignup  int     `json:"level_at_signup"`
	} `json:"signups"`
}

type adventurePanelSignupItem struct {
	SignupID       string  `json:"signup_id"`
	CharacterName  string  `json:"character_name"`
	DiscordUserID  string  `json:"discord_user_id"`
	State          string  `json:"state"`
	LevelAtSignup  int     `json:"level_at_signup"`
	OfferExpiresAt *string `json:"offer_expires_at"`
	QueuePosition  *int    `json:"queue_position"`
	GMReserved     bool    `json:"is_gm_reserved"`
}
type adventurePanelResponse struct {
	ID                    string                     `json:"id"`
	Title                 string                     `json:"title"`
	Status                string                     `json:"status"`
	MinLevel              int                        `json:"min_level"`
	MaxLevel              int                        `json:"max_level"`
	Seats                 int                        `json:"seats"`
	Occupied              int                        `json:"occupied"`
	Queued                int                        `json:"queued"`
	AnnouncementGuildID   string                     `json:"announcement_guild_id"`
	AnnouncementChannelID string                     `json:"announcement_channel_id"`
	AnnouncementMessageID string                     `json:"announcement_message_id"`
	Signups               []adventurePanelSignupItem `json:"signups"`
	Events                []adventurePanelEvent      `json:"events"`
}

type adventurePanelEvent struct {
	Kind       string `json:"kind"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
	CreatedAt  string `json:"created_at"`
}

type adventureNotificationBatch struct {
	Notifications []adventureDiscordNotification `json:"notifications"`
}

type adventureDiscordNotification struct {
	EventID               int64   `json:"event_id"`
	LeaseToken            string  `json:"lease_token"`
	EventKind             string  `json:"event_kind"`
	DiscordUserID         *string `json:"discord_user_id"`
	AdventureID           string  `json:"adventure_id"`
	AdventureTitle        string  `json:"adventure_title"`
	Description           string  `json:"description"`
	Hook                  string  `json:"hook"`
	MeetingPlace          string  `json:"meeting_place"`
	AdventureStatus       string  `json:"adventure_status"`
	StartsAt              *string `json:"starts_at"`
	DurationMin           *int    `json:"duration_min"`
	MinLevel              int     `json:"min_level"`
	MaxLevel              int     `json:"max_level"`
	Seats                 int     `json:"seats"`
	Occupied              int     `json:"occupied"`
	SignupID              *string `json:"signup_id"`
	CharacterName         *string `json:"character_name"`
	OfferExpiresAt        *string `json:"offer_expires_at"`
	NotificationReason    *string `json:"notification_reason"`
	AnnouncementGuildID   *string `json:"announcement_guild_id"`
	AnnouncementChannelID *string `json:"announcement_channel_id"`
	AnnouncementMessageID *string `json:"announcement_message_id"`
}

func adventureCommands() []*discordgo.ApplicationCommand {
	str := func(name, description string, required bool) *discordgo.ApplicationCommandOption {
		return &discordgo.ApplicationCommandOption{Name: name, Description: description, Type: discordgo.ApplicationCommandOptionString, Required: required, Autocomplete: name == "adventure_id"}
	}
	integer := func(name, description string, required bool) *discordgo.ApplicationCommandOption {
		return &discordgo.ApplicationCommandOption{Name: name, Description: description, Type: discordgo.ApplicationCommandOptionInteger, Required: required}
	}
	return []*discordgo.ApplicationCommand{
		{Name: "adventures", Description: "Показать опубликованные приключения активной кампании"},
		{Name: "adventure-info", Description: "Подробная информация о доступном приключении", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true),
		}},
		{Name: "adventure-apply", Description: "Подать заявку персонажем на приключение", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true), str("character_id", "ID персонажа из /my-characters", true),
		}},
		{Name: "adventure-mine", Description: "Показать ваши заявки и активные предложения"},
		{Name: "adventure-withdraw", Description: "Отозвать собственную заявку", Options: []*discordgo.ApplicationCommandOption{
			str("signup_id", "ID заявки из /adventure-mine", true), str("reason", "Причина отзыва (необязательно)", false),
		}},
		{Name: "adventure-offer", Description: "Принять или отклонить предложение места", Options: []*discordgo.ApplicationCommandOption{
			str("signup_id", "ID заявки из уведомления или /adventure-mine", true),
			{Name: "decision", Description: "Решение по предложению", Type: discordgo.ApplicationCommandOptionString, Required: true,
				Choices: []*discordgo.ApplicationCommandOptionChoice{{Name: "Принять", Value: "accept"}, {Name: "Отклонить", Value: "decline"}}},
		}},
		{Name: "adventure-create", Description: "Создать черновик приключения (мастер)", Options: []*discordgo.ApplicationCommandOption{
			str("title", "Название приключения", true), integer("min_level", "Минимальный уровень", true),
			integer("max_level", "Максимальный уровень", true), integer("seats", "Количество мест", true),
			str("description", "Описание (необязательно)", false), str("hook", "Завязка (необязательно)", false),
			str("meeting_place", "Место встречи (необязательно)", false), str("starts_at", "Дата и время RFC3339 (необязательно)", false),
			integer("duration_min", "Длительность в минутах (необязательно)", false), str("world_slug", "Код игрового мира (необязательно)", false),
		}},
		{Name: "adventure-manage", Description: "Изменить состояние или расписание приключения (мастер)", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true),
			{Name: "action", Description: "Операция мастера", Type: discordgo.ApplicationCommandOptionString, Required: true,
				Choices: []*discordgo.ApplicationCommandOptionChoice{
					{Name: "Отправить на одобрение", Value: "submit"}, {Name: "Одобрить", Value: "approve"},
					{Name: "Вернуть в черновик", Value: "return"}, {Name: "Опубликовать", Value: "publish"},
					{Name: "Открыть регистрацию", Value: "open_registration"}, {Name: "Закрыть регистрацию", Value: "close_registration"},
					{Name: "Перенести", Value: "reschedule"}, {Name: "Отменить готовность", Value: "cancel_readiness"},
					{Name: "Полностью отменить", Value: "cancel"}, {Name: "Начать", Value: "start"}, {Name: "Завершить", Value: "complete"},
				}},
			str("reason", "Причина (обязательна для возврата, отмены и отмены готовности)", false),
			str("starts_at", "Новое время RFC3339 (для переноса)", false), integer("duration_min", "Длительность в минутах", false),
		}},
		{Name: "adventure-reserve", Description: "Заранее закрепить персонажа за приключением (мастер)", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true), str("character_id", "ID персонажа из /characters", true),
			str("reason", "Причина предварительного резерва", true),
		}},
		{Name: "adventure-edit", Description: "Изменить параметры черновика приключения (мастер)", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true), str("title", "Новое название", false),
			str("description", "Описание", false), str("hook", "Завязка", false), str("meeting_place", "Место встречи", false),
			integer("min_level", "Минимальный уровень", false), integer("max_level", "Максимальный уровень", false),
			integer("seats", "Количество мест", false),
			{Name: "clear_schedule", Description: "Очистить дату и длительность", Type: discordgo.ApplicationCommandOptionBoolean, Required: false},
		}},
		{Name: "adventure-announce", Description: "Опубликовать Embed-анонс с кнопкой записи (мастер)", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true),
			{Name: "channel", Description: "Канал публикации (по умолчанию текущий)", Type: discordgo.ApplicationCommandOptionChannel, Required: false, ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews}},
		}},
		{Name: "adventure-panel", Description: "Открыть карточку управления приключением без изменения состояния (мастер)", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "Выбери приключение по названию", true),
		}},
	}
}

func isAdventureCommand(name string) bool {
	for _, command := range adventureCommands() {
		if command.Name == name {
			return true
		}
	}
	return false
}

func (b *bot) handleAdventureCommand(s *discordgo.Session, i *discordgo.InteractionCreate, id identity) {
	name := i.ApplicationCommandData().Name
	o := commandOptions(i.ApplicationCommandData().Options)
	switch name {
	case "adventures":
		b.showPlayerHomeAdventures(s, i, id, 1)
	case "adventure-info":
		var detail adventureDetails
		payload := struct {
			identity
			Action      string `json:"action"`
			AdventureID string `json:"adventure_id"`
		}{id, "details", o["adventure_id"]}
		if err := b.post(AdventureSignupPath, payload, &detail); err != nil {
			b.edit(s, i, "Не удалось открыть приключение: "+err.Error(), nil)
			return
		}
		embed := adventureAnnouncementEmbed(detail)
		embed.Footer = &discordgo.MessageEmbedFooter{Text: "Подробности приключения · FoundryMarches"}
		if detail.MyState != nil {
			state := adventureSignupStateLabel(*detail.MyState)
			if detail.MyQueuePosition != nil {
				state += fmt.Sprintf(" · позиция в очереди: %d", *detail.MyQueuePosition)
			}
			if detail.OfferExpiresAt != nil {
				state += " · предложение до " + *detail.OfferExpiresAt
			}
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Ваша заявка", Value: state, Inline: false})
		} else {
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Ваша заявка", Value: "Пока не подана. Используйте /adventure-apply.", Inline: false})
		}
		b.editEmbed(s, i, embed)
	case "adventure-apply":

		var result struct {
			Status   string `json:"status"`
			SignupID string `json:"signup_id"`
		}
		payload := struct {
			identity
			Action      string `json:"action"`
			AdventureID string `json:"adventure_id"`
			CharacterID string `json:"character_id"`
		}{id, "apply", o["adventure_id"], o["character_id"]}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось подать заявку: "+err.Error(), nil)
			return
		}
		b.edit(s, i, fmt.Sprintf("Заявка создана. Состояние: **%s**. ID заявки: %s. Проверь /adventure-mine.", adventureSignupStateLabel(result.Status), result.SignupID), nil)
	case "adventure-mine":
		var result adventureSignupListResponse
		payload := struct {
			identity
			Action string `json:"action"`
		}{id, "mine"}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось получить ваши заявки: "+err.Error(), nil)
			return
		}
		if len(result.Signups) == 0 {
			b.edit(s, i, "У вас пока нет активных заявок на приключения.", nil)
			return
		}
		embed := &discordgo.MessageEmbed{Title: "Мои заявки на приключения", Color: 0x5865F2}
		for n, signup := range result.Signups {
			if n >= 25 {
				break
			}
			value := fmt.Sprintf("Персонаж: **%s** · уровень на момент записи: **%d**\nСостояние: **%s**\nID заявки: %s",
				truncateLabel(signup.CharacterName), signup.LevelAtSignup, adventureSignupStateLabel(signup.State), signup.SignupID)
			if signup.OfferExpiresAt != nil {
				value += "\nПредложение действительно до: " + *signup.OfferExpiresAt
				value += "\nРешение: /adventure-offer с этим ID и выбором accept или decline"
			}
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: truncateLabel(signup.AdventureTitle), Value: value, Inline: false})
		}
		b.editEmbed(s, i, embed)
	case "adventure-withdraw":
		var result struct {
			Status string `json:"status"`
		}
		payload := struct {
			identity
			Action   string `json:"action"`
			SignupID string `json:"signup_id"`
			Reason   string `json:"reason,omitempty"`
		}{id, "withdraw", o["signup_id"], o["reason"]}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось отозвать заявку: "+err.Error(), nil)
			return
		}
		b.edit(s, i, "Заявка отозвана. Освободившееся место передано очереди.", nil)
	case "adventure-offer":
		var result struct {
			Status string `json:"status"`
		}
		payload := struct {
			identity
			Action   string `json:"action"`
			SignupID string `json:"signup_id"`
		}{id, o["decision"], o["signup_id"]}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось обработать предложение: "+err.Error(), nil)
			return
		}
		if o["decision"] == "accept" {
			b.edit(s, i, "Вы приняли предложение места. Заявка подтверждена.", nil)
		} else {
			b.edit(s, i, "Вы отклонили предложение. Очередь продвинута.", nil)
		}
	case "adventure-create":
		minLevel, err := strconv.Atoi(o["min_level"])
		if err != nil {
			b.edit(s, i, "Минимальный уровень должен быть целым числом.", nil)
			return
		}
		maxLevel, err := strconv.Atoi(o["max_level"])
		if err != nil {
			b.edit(s, i, "Максимальный уровень должен быть целым числом.", nil)
			return
		}
		seats, err := strconv.Atoi(o["seats"])
		if err != nil {
			b.edit(s, i, "Количество мест должно быть целым числом.", nil)
			return
		}
		payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
			"action": "create", "title": o["title"], "min_level": minLevel, "max_level": maxLevel, "seats": seats, "world_slug": o["world_slug"]}
		for option := range map[string]bool{"description": true, "hook": true, "meeting_place": true, "starts_at": true} {
			if o[option] != "" {
				payload[option] = o[option]
			}
		}
		if o["duration_min"] != "" {
			duration, e := strconv.Atoi(o["duration_min"])
			if e != nil {
				b.edit(s, i, "Длительность должна быть целым числом минут.", nil)
				return
			}
			payload["duration_min"] = duration
		}
		var created struct {
			Status      string `json:"status"`
			AdventureID string `json:"adventure_id"`
		}
		if err := b.post(AdventureManagePath, payload, &created); err != nil {
			b.edit(s, i, "Не удалось создать черновик приключения: "+err.Error(), nil)
			return
		}
		b.showAdventureManageCard(s, i, id, created.AdventureID, "Черновик создан. Следующий шаг — отправить его на одобрение.")
	case "adventure-manage":
		payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs, "action": o["action"], "adventure_id": o["adventure_id"]}
		if o["reason"] != "" {
			payload["reason"] = o["reason"]
		}
		if o["starts_at"] != "" {
			payload["starts_at"] = o["starts_at"]
		}
		if o["duration_min"] != "" {
			duration, err := strconv.Atoi(o["duration_min"])
			if err != nil {
				b.edit(s, i, "Длительность должна быть целым числом минут.", nil)
				return
			}
			payload["duration_min"] = duration
		}
		var result struct {
			Status string `json:"status"`
		}
		if err := b.post(AdventureManagePath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось выполнить действие мастера: "+err.Error(), nil)
			return
		}
		b.showAdventureManageCard(s, i, id, o["adventure_id"], "Действие выполнено: **"+adventureStatusLabel(result.Status)+"**.")
	case "adventure-edit":
		payload := map[string]any{"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID, "discord_role_ids": id.DiscordRoleIDs,
			"action": "edit", "adventure_id": o["adventure_id"]}
		for _, field := range []string{"title", "description", "hook", "meeting_place"} {
			if value, ok := o[field]; ok && value != "" {
				payload[field] = value
			}
		}
		for _, field := range []string{"min_level", "max_level", "seats"} {
			if value := o[field]; value != "" {
				n, err := strconv.Atoi(value)
				if err != nil {
					b.edit(s, i, "Поля уровня и количества мест должны быть целыми числами.", nil)
					return
				}
				payload[field] = n
			}
		}
		if value, ok := o["clear_schedule"]; ok && value == "true" {
			payload["clear_schedule"] = true
		}
		if err := b.post(AdventureManagePath, payload, nil); err != nil {
			b.edit(s, i, "Не удалось изменить черновик. Изменять параметры можно только до отправки на одобрение: "+err.Error(), nil)
			return
		}
		b.showAdventureManageCard(s, i, id, o["adventure_id"], "Параметры черновика обновлены.")
	case "adventure-panel":
		b.showAdventureManageCard(s, i, id, o["adventure_id"], "Панель управления приключением. Здесь показаны только допустимые действия.")
	case "adventure-announce":
		detail, err := b.fetchAdventureDetails(id, o["adventure_id"])
		if err != nil {
			b.edit(s, i, "Не удалось подготовить анонс: "+err.Error(), nil)
			return
		}
		b.publishAdventureAnnouncement(s, i, id, detail, o["channel"])
	case "adventure-reserve":
		payload := struct {
			identity
			AdventureID string `json:"adventure_id"`
			CharacterID string `json:"character_id"`
			Reason      string `json:"reason"`
		}{id, o["adventure_id"], o["character_id"], o["reason"]}
		var result struct {
			SignupID string `json:"signup_id"`
		}
		if err := b.post(AdventureReservePath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось предварительно закрепить персонажа: "+err.Error(), nil)
			return
		}
		b.edit(s, i, "Персонаж предварительно закреплён. ID заявки: "+result.SignupID+". До публикации игроки не увидят приключение и резерв.", nil)
	}
}

func adventureStatusLabel(status string) string {
	labels := map[string]string{"draft": "черновик", "pending_approval": "ожидает одобрения", "approved": "одобрено", "published": "опубликовано", "registration_open": "регистрация открыта", "registration_closed": "регистрация закрыта", "running": "идёт", "completed": "завершено", "cancelled": "отменено"}
	if label := labels[status]; label != "" {
		return label
	}
	return status
}

func adventureSignupStateLabel(state string) string {
	labels := map[string]string{"pending_confirmation": "ожидает подтверждения", "queued": "в очереди", "offered": "предложено место", "confirmed": "подтверждена", "withdrawn": "отозвана", "declined": "отклонена", "expired": "предложение истекло"}
	if label := labels[state]; label != "" {
		return label
	}
	return state
}

func (b *bot) runAdventureNotificationWorker(ctx context.Context, s *discordgo.Session) {
	b.deliverAdventureNotifications(ctx, s)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			b.deliverAdventureNotifications(ctx, s)
		}
	}
}

func (b *bot) deliverAdventureNotifications(ctx context.Context, s *discordgo.Session) {
	var batch adventureNotificationBatch
	if err := b.post(AdventureOutboxClaimPath, struct {
		Limit int `json:"limit"`
	}{25}, &batch); err != nil {
		b.reportAdminError("claim adventure Discord notifications", err)
		return
	}
	for _, notification := range batch.Notifications {
		if ctx.Err() != nil {
			return
		}
		var deliveryErr error
		if notification.EventKind == "adventure.announcement.updated" {
			deliveryErr = b.updateAdventureAnnouncement(s, notification)
		} else {
			deliveryErr = b.sendAdventureNotificationDM(s, notification)
		}
		ack := struct {
			EventID    int64  `json:"event_id"`
			LeaseToken string `json:"lease_token"`
			Delivered  bool   `json:"delivered"`
			Error      string `json:"error,omitempty"`
		}{EventID: notification.EventID, LeaseToken: notification.LeaseToken, Delivered: deliveryErr == nil}
		if deliveryErr != nil {
			ack.Error = deliveryErr.Error()
			b.reportAdminError("deliver adventure Discord notification", deliveryErr)
		}
		if err := b.post(AdventureOutboxAckPath, ack, nil); err != nil {
			log.Printf("adventure notification acknowledgement failed event=%d: %v", notification.EventID, err)
		}
	}
}

func (b *bot) updateAdventureAnnouncement(s *discordgo.Session, n adventureDiscordNotification) error {
	if n.AnnouncementChannelID == nil || n.AnnouncementMessageID == nil ||
		*n.AnnouncementChannelID == "" || *n.AnnouncementMessageID == "" {
		return fmt.Errorf("announcement event %d has no registered Discord message", n.EventID)
	}
	detail := adventureDetails{
		ID: n.AdventureID, Title: n.AdventureTitle, Description: n.Description, Hook: n.Hook,
		MeetingPlace: n.MeetingPlace, Status: n.AdventureStatus, StartsAt: n.StartsAt,
		DurationMin: n.DurationMin, MinLevel: n.MinLevel, MaxLevel: n.MaxLevel,
		Seats: n.Seats, Occupied: n.Occupied,
	}
	embeds := []*discordgo.MessageEmbed{adventureAnnouncementEmbed(detail)}
	components := []discordgo.MessageComponent{}
	if detail.Status == "registration_open" {
		components = adventureAnnouncementComponents(detail.ID)
	}
	_, err := s.ChannelMessageEditComplex(&discordgo.MessageEdit{
		ID: *n.AnnouncementMessageID, Channel: *n.AnnouncementChannelID,
		Embeds: &embeds, Components: &components,
	})
	return err
}

func (b *bot) sendAdventureNotificationDM(s *discordgo.Session, n adventureDiscordNotification) error {
	if n.DiscordUserID == nil || strings.TrimSpace(*n.DiscordUserID) == "" {
		return fmt.Errorf("event %d (%s) has no registered Discord recipient", n.EventID, n.EventKind)
	}
	channel, err := s.UserChannelCreate(*n.DiscordUserID)
	if err != nil {
		return err
	}
	marker := fmt.Sprintf("FoundryMarches · событие #%d", n.EventID)
	messages, err := s.ChannelMessages(channel.ID, 100, "", "", "")
	if err != nil {
		return fmt.Errorf("check duplicate notification %d: %w", n.EventID, err)
	}
	for _, message := range messages {
		if message.Author == nil || s.State.User == nil || message.Author.ID != s.State.User.ID {
			continue
		}
		for _, embed := range message.Embeds {
			if embed.Footer != nil && embed.Footer.Text == marker {
				return nil
			}
		}
	}
	embed := adventureNotificationEmbed(n)
	embed.Footer = &discordgo.MessageEmbedFooter{Text: marker}
	_, err = s.ChannelMessageSendEmbed(channel.ID, embed)
	return err
}

func adventureNotificationEmbed(n adventureDiscordNotification) *discordgo.MessageEmbed {
	title := "Обновление приключения"
	description := "**" + truncateLabel(n.AdventureTitle) + "**"
	if n.CharacterName != nil && *n.CharacterName != "" {
		description += "\nПерсонаж: **" + truncateLabel(*n.CharacterName) + "**"
	}
	if n.SignupID != nil && *n.SignupID != "" {
		description += "\nID заявки: `" + *n.SignupID + "`"
	}
	color := 0x5865F2
	switch n.EventKind {
	case "adventure.signup.offered":
		title, color = "Тебе предложено место в приключении", 0x57F287
		if n.OfferExpiresAt != nil {
			description += "\nПредложение действительно до: **" + *n.OfferExpiresAt + "**"
		}
		description += "\nЧтобы принять или отклонить место, используй на сервере /adventure-offer."
	case "adventure.signup.expired":
		title, color = "Предложение места истекло", 0xED4245
		description += "\nВремя на ответ закончилось; очередь продвинута автоматически."
	case "adventure.signup.created", "adventure.signup.requeued":
		title = "Новая заявка на приключение"
		description += "\nИгрок добавлен в очередь; панель мастера обновлена."
	case "adventure.signup.withdrawn":
		title = "Игрок отозвал заявку"
	case "adventure.signup.accepted":
		title, color = "Игрок принял предложение", 0x57F287
	case "adventure.signup.declined":
		title = "Игрок отклонил предложение"
	case "adventure.signup.removed":
		title, color = "Мастер снял заявку", 0xED4245
	case "adventure.signup.cancelled":
		title = "Заявка отозвана"
	case "adventure.lifecycle.notification":
		eventType, reason, _ := strings.Cut(valueOrEmpty(n.NotificationReason), "\n")
		switch eventType {
		case "schedule_changed":
			title = "Изменилось расписание приключения"
		case "completed":
			title, color = "Приключение завершено", 0x57F287
		case "cancelled":
			title, color = "Приключение отменено", 0xED4245
		}
		if reason != "" {
			description += "\nПричина: " + truncateMessage(reason)
		}
		description += "\nНачало: " + adventureScheduleLabel(n.StartsAt, n.DurationMin)
	default:
		description += "\n" + adventureStatusLabel(n.AdventureStatus)
	}
	return &discordgo.MessageEmbed{
		Title: title, Description: truncateMessage(description), Color: color,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Уровни", Value: fmt.Sprintf("%d–%d", n.MinLevel, n.MaxLevel), Inline: true},
			{Name: "Места", Value: fmt.Sprintf("%d/%d", n.Occupied, n.Seats), Inline: true},
		},
	}
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func validateAdventureAnnouncementChannel(channel *discordgo.Channel, guildID string) error {
	if channel == nil || channel.ID == "" || channel.GuildID != guildID {
		return fmt.Errorf("выбранный канал должен находиться на этом же сервере")
	}
	if channel.Type != discordgo.ChannelTypeGuildText && channel.Type != discordgo.ChannelTypeGuildNews {
		return fmt.Errorf("выбери текстовый канал или канал объявлений")
	}
	return nil
}

func hasAdventureAnnouncementPermissions(permissions int64) bool {
	required := int64(discordgo.PermissionViewChannel | discordgo.PermissionSendMessages | discordgo.PermissionEmbedLinks)
	return permissions&required == required
}

func (b *bot) publishAdventureAnnouncement(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, detail adventureDetails, requestedChannelID string) {
	if detail.Status != "registration_open" {
		b.edit(s, i, "Анонс с кнопкой записи можно публиковать только при открытой регистрации. Сейчас: **"+adventureStatusLabel(detail.Status)+"**.", nil)
		return
	}
	targetChannelID := strings.TrimSpace(requestedChannelID)
	if targetChannelID == "" {
		targetChannelID = i.ChannelID
	}
	channel, err := s.Channel(targetChannelID)
	if err != nil {
		b.edit(s, i, "Не удалось открыть выбранный канал. Проверь, что бот имеет к нему доступ.", nil)
		return
	}
	if err := validateAdventureAnnouncementChannel(channel, id.GuildID); err != nil {
		b.edit(s, i, err.Error(), nil)
		return
	}
	if s.State == nil || s.State.User == nil {
		b.edit(s, i, "Не удалось проверить права бота в выбранном канале.", nil)
		return
	}
	permissions, err := s.UserChannelPermissions(s.State.User.ID, targetChannelID)
	if err != nil {
		b.edit(s, i, "Не удалось проверить права бота в выбранном канале: "+err.Error(), nil)
		return
	}
	if !hasAdventureAnnouncementPermissions(permissions) {
		b.edit(s, i, "В выбранном канале боту нужны права «Просмотр канала», «Отправка сообщений» и «Встраивание ссылок».", nil)
		return
	}

	embeds := []*discordgo.MessageEmbed{adventureAnnouncementEmbed(detail)}
	components := adventureAnnouncementComponents(detail.ID)
	if detail.AnnouncementGuildID == id.GuildID && detail.AnnouncementChannelID == targetChannelID && detail.AnnouncementMessageID != "" {
		_, err := s.ChannelMessageEditComplex(&discordgo.MessageEdit{
			ID: detail.AnnouncementMessageID, Channel: targetChannelID,
			Embeds: &embeds, Components: &components,
		})
		if err == nil {
			b.edit(s, i, "📣 **Анонс обновлён** в <#"+targetChannelID+">. Новая публикация не создавалась.", nil)
			return
		}
		log.Printf("existing adventure announcement update failed adventure=%s: %v; creating replacement", detail.ID, err)
	}

	message, err := s.ChannelMessageSendComplex(targetChannelID, &discordgo.MessageSend{
		Embeds: embeds, Components: components,
	})
	if err != nil {
		b.edit(s, i, "Не удалось отправить анонс в выбранный канал. Проверь права бота.", nil)
		return
	}
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs, "action": "register",
		"adventure_id": detail.ID, "announcement_channel_id": targetChannelID,
		"announcement_message_id": message.ID,
	}
	if err := b.post(AdventureAnnouncementPath, payload, nil); err != nil {
		_ = s.ChannelMessageDelete(targetChannelID, message.ID)
		b.edit(s, i, "Анонс отправлен, но API не смог зарегистрировать его для обновлений: "+err.Error(), nil)
		return
	}
	if detail.AnnouncementChannelID != "" && detail.AnnouncementMessageID != "" &&
		(detail.AnnouncementChannelID != targetChannelID || detail.AnnouncementMessageID != message.ID) {
		empty := []discordgo.MessageComponent{}
		_, cleanupErr := s.ChannelMessageEditComplex(&discordgo.MessageEdit{
			ID: detail.AnnouncementMessageID, Channel: detail.AnnouncementChannelID,
			Components: &empty,
		})
		if cleanupErr != nil {
			log.Printf("old adventure announcement controls cleanup failed adventure=%s: %v", detail.ID, cleanupErr)
		}
	}
	b.edit(s, i, "📣 **Анонс опубликован и зарегистрирован** в <#"+targetChannelID+">. Изменения состава и расписания будут обновлять эту карточку.", nil)
}
func (b *bot) fetchAdventureDetails(id identity, adventureID string) (adventureDetails, error) {
	var detail adventureDetails
	payload := map[string]any{
		"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs, "action": "details", "adventure_id": adventureID,
	}
	if err := b.post(AdventureManagePath, payload, &detail); err != nil {
		return detail, err
	}
	return detail, nil
}

func (b *bot) showAdventureManageCard(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, adventureID, notice string) {
	detail, err := b.fetchAdventureDetails(id, adventureID)
	if err != nil {
		b.edit(s, i, notice+"\n\nНе удалось загрузить карточку управления: "+err.Error(), nil)
		return
	}
	content := notice
	embeds := []*discordgo.MessageEmbed{adventureManageEmbed(detail)}
	components := adventureManageComponents(detail.ID, detail.Status)
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &content, Embeds: &embeds, Components: &components,
	})
	if err != nil {
		log.Printf("Discord adventure management card: %v", err)
	}
}

func adventureManageEmbed(detail adventureDetails) *discordgo.MessageEmbed {
	next, explanation := adventureNextStep(detail.Status)
	description := explanation
	if detail.Description != "" {
		description = truncateMessage(detail.Description) + "\n\n" + explanation
	}
	embed := &discordgo.MessageEmbed{
		Title:       "⚔️ " + truncateLabel(detail.Title),
		Description: description,
		Color:       adventureStatusColor(detail.Status),
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Состояние", Value: "**" + adventureStatusLabel(detail.Status) + "**", Inline: true},
			{Name: "Уровни", Value: fmt.Sprintf("%d–%d", detail.MinLevel, detail.MaxLevel), Inline: true},
			{Name: "Места", Value: fmt.Sprintf("%d из %d занято", detail.Occupied, detail.Seats), Inline: true},
			{Name: "Начало", Value: adventureScheduleLabel(detail.StartsAt, detail.DurationMin), Inline: true},
		},
		Footer: &discordgo.MessageEmbedFooter{Text: "FoundryMarches · Панель мастера · " + detail.ID},
	}
	if detail.MeetingPlace != "" {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Место встречи", Value: truncateLabel(detail.MeetingPlace), Inline: true})
	}
	if detail.Hook != "" {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Завязка", Value: truncateMessage(detail.Hook), Inline: false})
	}
	if next != "" {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Следующий шаг", Value: next, Inline: false})
	}
	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name:   "Дополнительное управление",
		Value:  "Изменить черновик: `/adventure-edit`. Перенести, вернуть на доработку, отменить готовность или полностью отменить: `/adventure-manage` с соответствующим действием и причиной, если она требуется.",
		Inline: false,
	})
	return embed
}

func adventureNextStep(status string) (string, string) {
	switch status {
	case "draft":
		return "Нажми **«Отправить на одобрение»**.", "📝 Приключение создано как черновик. Игроки его пока не видят. Проверь описание, уровни, места и расписание, затем отправь на одобрение."
	case "pending_approval":
		return "Ожидается решение пользователя с правом одобрения. Доступно **«Одобрить»** или возврат на доработку через `/adventure-manage`.", "🔎 Приключение отправлено на проверку. После одобрения его можно будет опубликовать."
	case "approved":
		return "Нажми **«Опубликовать»**.", "✅ Приключение одобрено, но ещё не опубликовано для игроков. Публикация сделает его доступным в списке приключений."
	case "published":
		return "Нажми **«Открыть регистрацию»**.", "📣 Приключение опубликовано. Игроки уже могут его видеть, но подать заявку смогут только после открытия регистрации."
	case "registration_open":
		return "Можно **закрыть регистрацию** или **начать приключение**.", "🟢 Регистрация открыта. Игроки могут подавать заявки; очередь автоматически предлагает освободившиеся места."
	case "registration_closed":
		return "Можно **снова открыть регистрацию**, **начать приключение** или **отменить готовность** через `/adventure-manage`.", "⏸️ Регистрация закрыта. Новые заявки не принимаются. Если планы изменились, отмена готовности очистит дату и вернёт регистрацию в открытое состояние."
	case "running":
		return "Когда игра завершится, нажми **«Завершить»**.", "🎲 Приключение проводится. После завершения зафиксируй его итог."
	case "completed":
		return "Приключение завершено. Переходов больше нет.", "🏁 Приключение завершено; состояние является конечным."
	case "cancelled":
		return "Приключение отменено. Переходов больше нет.", "⛔ Приключение полностью отменено; активные заявки отозваны."
	default:
		return "", "Состояние приключения неизвестно. Обратись к администратору."
	}
}

func adventureStatusColor(status string) int {
	switch status {
	case "registration_open":
		return 0x57F287
	case "cancelled":
		return 0xED4245
	case "completed":
		return 0x5865F2
	case "running":
		return 0xFEE75C
	default:
		return 0x5865F2
	}
}

func adventureScheduleLabel(startsAt *string, duration *int) string {
	if startsAt == nil || *startsAt == "" {
		return "На неопределённый срок"
	}
	label := *startsAt
	if parsed, err := time.Parse(time.RFC3339, *startsAt); err == nil {
		label = fmt.Sprintf("<t:%d:F>", parsed.Unix())
	}
	if duration != nil {
		label += fmt.Sprintf(" · %d мин.", *duration)
	}
	return label
}

func adventureManageComponents(adventureID, status string) []discordgo.MessageComponent {
	actions := map[string][]struct {
		action, label string
		style         discordgo.ButtonStyle
	}{
		"draft":               {{"submit", "Отправить на одобрение", discordgo.PrimaryButton}, {"cancel", "Отменить", discordgo.DangerButton}},
		"pending_approval":    {{"approve", "Одобрить", discordgo.SuccessButton}, {"return", "Вернуть на доработку", discordgo.SecondaryButton}, {"cancel", "Отменить", discordgo.DangerButton}},
		"approved":            {{"publish", "Опубликовать", discordgo.SuccessButton}, {"cancel", "Отменить", discordgo.DangerButton}},
		"published":           {{"open_registration", "Открыть регистрацию", discordgo.SuccessButton}, {"cancel", "Отменить", discordgo.DangerButton}},
		"registration_open":   {{"close_registration", "Закрыть регистрацию", discordgo.SecondaryButton}, {"start", "Начать", discordgo.SuccessButton}, {"cancel", "Отменить", discordgo.DangerButton}},
		"registration_closed": {{"open_registration", "Открыть регистрацию", discordgo.SuccessButton}, {"start", "Начать", discordgo.SuccessButton}, {"cancel_readiness", "Отменить готовность", discordgo.SecondaryButton}, {"cancel", "Отменить", discordgo.DangerButton}},
		"running":             {{"complete", "Завершить", discordgo.SuccessButton}, {"cancel", "Отменить", discordgo.DangerButton}},
	}
	buttons := make([]discordgo.MessageComponent, 0, len(actions[status])+1)
	for _, action := range actions[status] {
		customID := "fm-adventure-action:" + adventureID + ":" + action.action
		if action.action == "cancel" || action.action == "cancel_readiness" {
			customID = "fm-adventure-confirm:" + adventureID + ":" + action.action
		}
		buttons = append(buttons, discordgo.Button{Label: action.label, Style: action.style, CustomID: customID})
	}
	if status != "running" && status != "completed" && status != "cancelled" {
		buttons = append(buttons, discordgo.Button{Label: "Перенести", Style: discordgo.SecondaryButton, CustomID: "fm-adventure-reschedule:" + adventureID})
	}
	if status == "registration_open" {
		buttons = append(buttons, discordgo.Button{Label: "Опубликовать / обновить анонс", Style: discordgo.PrimaryButton, CustomID: "fm-adventure-announce:" + adventureID})
	}
	rows := []discordgo.MessageComponent{}
	for start := 0; start < len(buttons); start += 5 {
		end := min(start+5, len(buttons))
		rows = append(rows, discordgo.ActionsRow{Components: buttons[start:end]})
	}
	rows = append(rows, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Состав и очередь", Style: discordgo.SecondaryButton, CustomID: "fm-adventure-panel:view:" + adventureID, Emoji: &discordgo.ComponentEmoji{Name: "👥"}},
		discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
	}})
	return rows
}
func adventureAnnouncementEmbed(detail adventureDetails) *discordgo.MessageEmbed {
	description := detail.Description
	if detail.Hook != "" {
		if description != "" {
			description += "\n\n"
		}
		description += "**Завязка**\n" + detail.Hook
	}
	if description == "" {
		description = "Мастер приглашает вас в новое приключение!"
	}
	embed := &discordgo.MessageEmbed{
		Title:       truncateLabel(detail.Title),
		Description: truncateMessage(description),
		Color:       0x5865F2,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Уровни", Value: fmt.Sprintf("%d–%d", detail.MinLevel, detail.MaxLevel), Inline: true},
			{Name: "Свободные места", Value: fmt.Sprintf("%d", max(0, detail.Seats-detail.Occupied)), Inline: true},
			{Name: "Расписание", Value: adventureScheduleLabel(detail.StartsAt, detail.DurationMin), Inline: false},
		},
		Footer: &discordgo.MessageEmbedFooter{Text: "Нажми «Записаться», чтобы выбрать персонажа. Запись проверяется сервером."},
	}
	if detail.MeetingPlace != "" {
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Место встречи", Value: truncateLabel(detail.MeetingPlace), Inline: true})
	}
	return embed
}

func adventureAnnouncementComponents(adventureID string) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Записаться", Style: discordgo.SuccessButton, CustomID: "fm-adventure-signup:" + adventureID, Emoji: &discordgo.ComponentEmoji{Name: "🗡️"}},
	}}}
}

func (b *bot) fetchAdventurePanel(id identity, adventureID string) (adventurePanelResponse, error) {
	var result adventurePanelResponse
	payload := map[string]any{
		"guild_id":         id.GuildID,
		"discord_user_id":  id.DiscordUserID,
		"discord_role_ids": id.DiscordRoleIDs,
		"action":           "view",
		"adventure_id":     adventureID,
	}
	if err := b.post(AdventurePanelPath, payload, &result); err != nil {
		return result, err
	}
	return result, nil
}

func adventurePanelEmbed(panel adventurePanelResponse) *discordgo.MessageEmbed {
	embed := &discordgo.MessageEmbed{
		Title: truncateLabel(panel.Title) + " — состав и очередь",
		Description: fmt.Sprintf("**%s** · Уровни %d–%d\nЗанято мест: **%d/%d** · Очередь: **%d**",
			adventureStatusLabel(panel.Status), panel.MinLevel, panel.MaxLevel, panel.Occupied, panel.Seats, panel.Queued),
		Color:  adventureStatusColor(panel.Status),
		Footer: &discordgo.MessageEmbedFooter{Text: "Сведения доступны только мастерам"},
	}
	sections := map[string][]string{
		"confirmed":            {},
		"pending_confirmation": {},
		"offered":              {},
		"queued":               {},
	}
	for _, signup := range panel.Signups {
		line := fmt.Sprintf("**%s** · ур. %d · %s",
			truncateLabel(signup.CharacterName), signup.LevelAtSignup, adventureSignupStateLabel(signup.State))
		if signup.DiscordUserID != "" {
			line += " · <@" + signup.DiscordUserID + ">"
		}
		if signup.GMReserved {
			line += " · закреплён мастером"
		}
		if signup.OfferExpiresAt != nil {
			line += " · до " + *signup.OfferExpiresAt
		}
		if signup.QueuePosition != nil {
			line = fmt.Sprintf("**%d.** ", *signup.QueuePosition) + line
		}
		sections[signup.State] = append(sections[signup.State], line)
	}
	if panel.AnnouncementGuildID != "" && panel.AnnouncementChannelID != "" && panel.AnnouncementMessageID != "" {
		url := fmt.Sprintf("https://discord.com/channels/%s/%s/%s", panel.AnnouncementGuildID, panel.AnnouncementChannelID, panel.AnnouncementMessageID)
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Публичный анонс", Value: "[Открыть карточку](" + url + ")", Inline: false})
	}
	if len(panel.Events) > 0 {
		lines := make([]string, 0, len(panel.Events))
		for _, event := range panel.Events {
			label := event.Kind
			if event.FromStatus != "" || event.ToStatus != "" {
				label += ": " + adventureStatusLabel(event.FromStatus) + " → " + adventureStatusLabel(event.ToStatus)
			}
			if event.Reason != "" {
				label += " · " + truncateLabel(event.Reason)
			}
			lines = append(lines, "• "+label+" · "+event.CreatedAt)
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: "Последние события", Value: truncateMessage(strings.Join(lines, "\n")), Inline: false})
	}
	for _, section := range []struct {
		key   string
		title string
	}{
		{key: "confirmed", title: "Подтверждены"},
		{key: "pending_confirmation", title: "Ожидают подтверждения"},
		{key: "offered", title: "Предложение места"},
		{key: "queued", title: "Очередь ожидания"},
	} {
		value := "—"
		if len(sections[section.key]) > 0 {
			value = strings.Join(sections[section.key], "\n")
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name:  section.title,
			Value: truncateMessage(value),
		})
	}
	return embed
}

func adventurePanelComponents(panel adventurePanelResponse) []discordgo.MessageComponent {
	controls := []discordgo.MessageComponent{}
	if panel.Status == "registration_open" || panel.Status == "registration_closed" {
		controls = append(controls,
			discordgo.Button{
				Label: "− место", Style: discordgo.SecondaryButton,
				CustomID: "fm-adventure-panel:capacity:" + panel.ID + ":-1",
				Disabled: panel.Seats <= panel.Occupied || panel.Seats <= 1,
			},
			discordgo.Button{
				Label: "+ место", Style: discordgo.SuccessButton,
				CustomID: "fm-adventure-panel:capacity:" + panel.ID + ":1",
				Disabled: panel.Seats >= 100,
			},
		)
	}
	if panel.Status == "registration_open" {
		controls = append(controls, discordgo.Button{Label: "Анонс", Style: discordgo.PrimaryButton, CustomID: "fm-adventure-announce:" + panel.ID})
	}
	controls = append(controls,
		discordgo.Button{
			Label: "Обновить", Style: discordgo.SecondaryButton,
			CustomID: "fm-adventure-panel:refresh:" + panel.ID,
		},
		discordgo.Button{
			Label: "Назад", Style: discordgo.PrimaryButton,
			CustomID: "fm-adventure-panel:back:" + panel.ID,
		},
	)
	rows := []discordgo.MessageComponent{discordgo.ActionsRow{Components: controls}}
	if panel.Status != "running" && panel.Status != "completed" && panel.Status != "cancelled" {
		rows = append(rows, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Перенести", Style: discordgo.SecondaryButton, CustomID: "fm-adventure-reschedule:" + panel.ID},
		}})
	}

	options := make([]discordgo.SelectMenuOption, 0, 25)
	for _, signup := range panel.Signups {
		if signup.State != "pending_confirmation" && signup.State != "confirmed" && signup.State != "queued" && signup.State != "offered" {
			continue
		}
		if len(options) == 25 {
			break
		}
		description := adventureSignupStateLabel(signup.State)
		if signup.QueuePosition != nil {
			description = fmt.Sprintf("Очередь: %d", *signup.QueuePosition)
		}
		options = append(options, discordgo.SelectMenuOption{
			Label:       truncateLabel(signup.CharacterName),
			Value:       signup.SignupID,
			Description: truncateLabel(description),
		})
	}
	if len(options) > 0 {
		one := 1
		rows = append(rows, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.SelectMenu{
				MenuType:    discordgo.StringSelectMenu,
				CustomID:    "fm-adventure-panel:select:" + panel.ID,
				Placeholder: "Выбери заявку для управления",
				MinValues:   &one,
				MaxValues:   one,
				Options:     options,
			},
		}})
	}
	return rows
}

func adventurePanelSignupComponents(adventureID string, signup adventurePanelSignupItem) []discordgo.MessageComponent {
	actions := []discordgo.MessageComponent{}
	if signup.State == "queued" && signup.QueuePosition != nil {
		if *signup.QueuePosition > 1 {
			actions = append(actions, discordgo.Button{
				Label: "↑ Выше", Style: discordgo.SecondaryButton,
				CustomID: fmt.Sprintf("fm-adventure-panel:move:%s:%s:%d",
					adventureID, signup.SignupID, *signup.QueuePosition-1),
			})
		}
		actions = append(actions, discordgo.Button{
			Label: "↓ Ниже", Style: discordgo.SecondaryButton,
			CustomID: fmt.Sprintf("fm-adventure-panel:move:%s:%s:%d",
				adventureID, signup.SignupID, *signup.QueuePosition+1),
		})
	}
	if signup.State == "queued" || signup.State == "offered" {
		actions = append(actions, discordgo.Button{Label: "Снять заявку", Style: discordgo.DangerButton, CustomID: "fm-adventure-panel:remove:" + adventureID + ":" + signup.SignupID})
	} else {
		actions = append(actions, discordgo.Button{Label: "Без доступных действий", Style: discordgo.SecondaryButton, Disabled: true, CustomID: "fm-adventure-panel:readonly:" + adventureID + ":" + signup.SignupID})
	}
	actions = append(actions, discordgo.Button{Label: "К составу", Style: discordgo.PrimaryButton, CustomID: "fm-adventure-panel:refresh:" + adventureID})
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: actions}}
}

func (b *bot) showAdventurePanel(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, adventureID, notice string) {
	panel, err := b.fetchAdventurePanel(id, adventureID)
	if err != nil {
		b.edit(s, i, "Не удалось загрузить состав: "+err.Error(), nil)
		return
	}
	content := notice
	embeds := []*discordgo.MessageEmbed{adventurePanelEmbed(panel)}
	components := adventurePanelComponents(panel)
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &content, Embeds: &embeds, Components: &components,
	})
	if err != nil {
		log.Printf("Discord adventure panel update: %v", err)
	}
}

func (b *bot) handleAdventurePanelComponent(s *discordgo.Session, i *discordgo.InteractionCreate, customID string) bool {
	parts := strings.Split(customID, ":")
	if len(parts) < 3 || parts[0] != "fm-adventure-panel" {
		return false
	}
	user := interactionUser(i)
	if user == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	id := b.identity(i, user)
	if parts[1] == "remove" && len(parts) == 4 {
		response := &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseModal,
			Data: &discordgo.InteractionResponseData{
				CustomID: "fm-adventure-signup-remove:" + parts[2] + ":" + parts[3],
				Title:    "Снять заявку",
				Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
					discordgo.TextInput{CustomID: "reason", Label: "Причина (обязательно)", Style: discordgo.TextInputParagraph, Placeholder: "Укажи причину снятия заявки", Required: true, MaxLength: 300},
				}}},
			},
		}
		if err := s.InteractionRespond(i.Interaction, response); err != nil {
			log.Printf("Discord adventure signup removal modal: %v", err)
		}
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	}); err != nil {
		return true
	}
	adventureID := parts[2]

	switch parts[1] {
	case "view", "refresh":
		b.showAdventurePanel(s, i, id, adventureID, "Панель состава и очереди.")
	case "back":
		b.showAdventureManageCard(s, i, id, adventureID, "Панель управления приключением.")
	case "capacity":
		if len(parts) != 4 {
			b.edit(s, i, "Некорректная кнопка вместимости.", nil)
			return true
		}
		delta, err := strconv.Atoi(parts[3])
		if err != nil || (delta != -1 && delta != 1) {
			b.edit(s, i, "Некорректное изменение вместимости.", nil)
			return true
		}
		payload := map[string]any{
			"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
			"discord_role_ids": id.DiscordRoleIDs, "action": "capacity",
			"adventure_id": adventureID, "delta": delta,
		}
		var result struct {
			Seats int `json:"seats"`
		}
		if err := b.post(AdventurePanelPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось изменить места: "+err.Error(), nil)
			return true
		}
		b.showAdventurePanel(s, i, id, adventureID,
			fmt.Sprintf("Вместимость теперь **%d**.", result.Seats))
	case "select":
		data := i.MessageComponentData()
		if len(data.Values) != 1 {
			b.edit(s, i, "Выбери одну заявку.", nil)
			return true
		}
		panel, err := b.fetchAdventurePanel(id, adventureID)
		if err != nil {
			b.edit(s, i, "Не удалось обновить очередь: "+err.Error(), nil)
			return true
		}
		for _, signup := range panel.Signups {
			if signup.SignupID == data.Values[0] && (signup.State == "pending_confirmation" || signup.State == "confirmed" || signup.State == "queued" || signup.State == "offered") {
				content := fmt.Sprintf("Управление заявкой **%s** · %s.",
					truncateLabel(signup.CharacterName), adventureSignupStateLabel(signup.State))
				embeds := []*discordgo.MessageEmbed{adventurePanelEmbed(panel)}
				components := adventurePanelSignupComponents(adventureID, signup)
				_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
					Content: &content, Embeds: &embeds, Components: &components,
				})
				if err != nil {
					log.Printf("Discord signup controls: %v", err)
				}
				return true
			}
		}
		b.edit(s, i, "Заявка уже изменилась или недоступна.", nil)
	case "move":
		if len(parts) != 5 {
			b.edit(s, i, "Некорректная кнопка очереди.", nil)
			return true
		}
		position, err := strconv.Atoi(parts[4])
		if err != nil || position < 1 {
			b.edit(s, i, "Некорректная позиция.", nil)
			return true
		}
		payload := map[string]any{
			"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
			"discord_role_ids": id.DiscordRoleIDs, "action": "reorder",
			"adventure_id": adventureID, "signup_id": parts[3],
			"position": position, "reason": "Мастер изменил порядок очереди через панель",
		}
		if err := b.post(AdventurePanelPath, payload, nil); err != nil {
			b.edit(s, i, "Не удалось изменить очередь: "+err.Error(), nil)
			return true
		}
		b.showAdventurePanel(s, i, id, adventureID, "Порядок очереди обновлён.")
	case "remove":
		b.edit(s, i, "Форма снятия заявки устарела. Выбери заявку ещё раз.", nil)
		return true
	default:
		b.edit(s, i, "Неизвестное действие панели.", nil)
	}
	return true
}

func (b *bot) openAdventureManagementModal(s *discordgo.Session, i *discordgo.InteractionCreate, adventureID, action string) bool {
	user := interactionUser(i)
	if user == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	title := "Перенос приключения"
	components := []discordgo.MessageComponent{}
	if action == "reschedule" {
		components = append(components,
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.TextInput{CustomID: "starts_at", Label: "Дата и время (RFC3339)", Style: discordgo.TextInputShort, Placeholder: "2026-12-20T18:00:00+03:00", Required: true, MaxLength: 35},
			}},
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.TextInput{CustomID: "duration_min", Label: "Длительность в минутах (необязательно)", Style: discordgo.TextInputShort, Placeholder: "180", Required: false, MaxLength: 5},
			}},
		)
	} else if action == "cancel" || action == "cancel_readiness" {
		if action == "cancel" {
			title = "Подтверждение отмены приключения"
		} else {
			title = "Подтверждение отмены готовности"
		}
	} else {
		b.reply(s, i, "Неизвестная операция панели.", nil)
		return true
	}
	components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.TextInput{CustomID: "reason", Label: "Причина (обязательно)", Style: discordgo.TextInputParagraph, Placeholder: "Укажи причину для журнала и уведомлений", Required: true, MaxLength: 500},
	}})
	response := &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID:   "fm-adventure-modal:" + adventureID + ":" + action,
			Title:      title,
			Components: components,
		},
	}
	if err := s.InteractionRespond(i.Interaction, response); err != nil {
		log.Printf("Discord adventure management modal: %v", err)
	}
	return true
}

func adventureModalTextInputs(components []discordgo.MessageComponent) map[string]string {
	values := make(map[string]string)
	for _, component := range components {
		var children []discordgo.MessageComponent
		switch row := component.(type) {
		case *discordgo.ActionsRow:
			if row != nil {
				children = row.Components
			}
		case discordgo.ActionsRow:
			children = row.Components
		}
		for _, child := range children {
			switch input := child.(type) {
			case *discordgo.TextInput:
				if input != nil {
					values[input.CustomID] = input.Value
				}
			case discordgo.TextInput:
				values[input.CustomID] = input.Value
			}
		}
	}
	return values
}
func (b *bot) handleAdventureModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.ModalSubmitData()
	parts := strings.Split(data.CustomID, ":")
	if len(parts) == 3 && parts[0] == "fm-adventure-signup-remove" {
		user := interactionUser(i)
		if user == nil {
			b.reply(s, i, "Не удалось определить пользователя.", nil)
			return true
		}
		values := adventureModalTextInputs(data.Components)
		reason := strings.TrimSpace(values["reason"])
		if reason == "" {
			b.reply(s, i, "Укажи причину снятия заявки.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
		}); err != nil {
			return true
		}
		id := b.identity(i, user)
		payload := map[string]any{
			"guild_id": id.GuildID, "discord_user_id": id.DiscordUserID,
			"discord_role_ids": id.DiscordRoleIDs, "action": "remove",
			"adventure_id": parts[1], "signup_id": parts[2], "reason": reason,
		}
		if err := b.post(AdventurePanelPath, payload, nil); err != nil {
			b.edit(s, i, "Не удалось снять заявку: "+err.Error(), nil)
			return true
		}
		b.showAdventurePanel(s, i, id, parts[1], "Заявка снята; очередь пересчитана. Причина записана в журнал.")
		return true
	}
	if len(parts) != 3 || parts[0] != "fm-adventure-modal" {
		return false
	}
	user := interactionUser(i)
	if user == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	}); err != nil {
		return true
	}
	values := adventureModalTextInputs(data.Components)
	action := parts[2]
	reason := strings.TrimSpace(values["reason"])
	if reason == "" {
		b.edit(s, i, "Укажи причину операции.", nil)
		return true
	}
	payload := map[string]any{
		"guild_id": i.GuildID, "discord_user_id": user.ID,
		"discord_role_ids": b.identity(i, user).DiscordRoleIDs,
		"action":           action, "adventure_id": parts[1], "reason": reason,
	}
	if action == "reschedule" {
		startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(values["starts_at"]))
		if err != nil {
			b.edit(s, i, "Не удалось разобрать дату. Используй формат RFC3339, например 2026-12-20T18:00:00+03:00.", nil)
			return true
		}
		payload["starts_at"] = startsAt.Format(time.RFC3339)
		if rawDuration := strings.TrimSpace(values["duration_min"]); rawDuration != "" {
			duration, err := strconv.Atoi(rawDuration)
			if err != nil || duration <= 0 {
				b.edit(s, i, "Длительность должна быть положительным числом минут.", nil)
				return true
			}
			payload["duration_min"] = duration
		}
	}
	var result struct {
		Status string `json:"status"`
	}
	if err := b.post(AdventureManagePath, payload, &result); err != nil {
		b.edit(s, i, "Операция не выполнена: "+err.Error(), nil)
		return true
	}
	message := "Изменения приключения сохранены."
	if action == "reschedule" {
		message = "Расписание приключения перенесено."
	} else if action == "cancel" {
		message = "Приключение отменено. Причина сохранена в журнале."
	} else if action == "cancel_readiness" {
		message = "Готовность отменена. Регистрация снова открыта."
	}
	b.edit(s, i, message, nil)
	return true
}

func (b *bot) handleAdventureComponent(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	data := i.MessageComponentData()
	if b.handleAdventurePanelComponent(s, i, data.CustomID) {
		return true
	}
	if strings.HasPrefix(data.CustomID, "fm-adventure-reschedule:") {
		adventureID := strings.TrimPrefix(data.CustomID, "fm-adventure-reschedule:")
		return b.openAdventureManagementModal(s, i, adventureID, "reschedule")
	}
	if strings.HasPrefix(data.CustomID, "fm-adventure-confirm:") {
		parts := strings.Split(data.CustomID, ":")
		if len(parts) != 3 {
			b.reply(s, i, "Кнопка подтверждения повреждена. Открой карточку заново.", nil)
			return true
		}
		return b.openAdventureManagementModal(s, i, parts[1], parts[2])
	}
	if strings.HasPrefix(data.CustomID, "fm-adventure-announce:") {
		adventureID := strings.TrimPrefix(data.CustomID, "fm-adventure-announce:")
		u := interactionUser(i)
		if u == nil {
			b.reply(s, i, "Не удалось определить пользователя.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredMessageUpdate,
		}); err != nil {
			return true
		}
		id := b.identity(i, u)
		detail, err := b.fetchAdventureDetails(id, adventureID)
		if err != nil {
			b.edit(s, i, "Не удалось подготовить анонс: "+err.Error(), nil)
			return true
		}
		targetChannelID := detail.AnnouncementChannelID
		b.publishAdventureAnnouncement(s, i, id, detail, targetChannelID)
		return true
	}
	if strings.HasPrefix(data.CustomID, "fm-adventure-action:") {
		parts := strings.Split(data.CustomID, ":")
		if len(parts) != 3 {
			b.reply(s, i, "Кнопка управления приключением повреждена. Открой карточку заново.", nil)
			return true
		}
		u := interactionUser(i)
		if u == nil {
			b.reply(s, i, "Не удалось определить пользователя.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredMessageUpdate,
		}); err != nil {
			return true
		}
		payload := map[string]any{
			"guild_id": i.GuildID, "discord_user_id": u.ID, "discord_role_ids": b.identity(i, u).DiscordRoleIDs,
			"action": parts[2], "adventure_id": parts[1],
			"reason": "Действие мастера выполнено из панели приключения",
		}
		var result struct {
			Status string `json:"status"`
		}
		if err := b.post(AdventureManagePath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось выполнить действие. Возможно, статус уже изменился или у тебя нет прав: "+err.Error(), nil)
			return true
		}
		id := b.identity(i, u)
		detail, err := b.fetchAdventureDetails(id, parts[1])
		if err != nil {
			b.edit(s, i, "Действие выполнено, но обновить карточку не удалось: "+err.Error(), nil)
			return true
		}
		content := "✅ Действие выполнено: **" + adventureStatusLabel(result.Status) + "**."
		embeds := []*discordgo.MessageEmbed{adventureManageEmbed(detail)}
		components := adventureManageComponents(detail.ID, detail.Status)
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &content, Embeds: &embeds, Components: &components})
		if err != nil {
			log.Printf("Discord adventure action card update: %v", err)
		}
		return true
	}
	if strings.HasPrefix(data.CustomID, "fm-adventure-signup:") {
		adventureID := strings.TrimPrefix(data.CustomID, "fm-adventure-signup:")
		u := interactionUser(i)
		if u == nil {
			b.reply(s, i, "Не удалось определить пользователя.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
		}); err != nil {
			return true
		}
		var result myCharactersResult
		if err := b.post(MyCharactersPath, b.identity(i, u), &result); err != nil {
			b.edit(s, i, "Не удалось получить персонажей: "+err.Error(), nil)
			return true
		}
		options := make([]discordgo.SelectMenuOption, 0, 25)
		for _, character := range result.Characters {
			if character.Status != "active" {
				continue
			}
			if len(options) == 25 {
				break
			}
			options = append(options, discordgo.SelectMenuOption{
				Label:       truncateLabel(character.Name),
				Value:       character.ID,
				Description: fmt.Sprintf("Уровень %d · %s", character.Level, character.Class),
			})
		}
		if len(options) == 0 {
			b.edit(s, i, "У тебя нет активных персонажей, которыми можно записаться. Проверь /my-characters или обратись к мастеру.", nil)
			return true
		}
		minValues := 1
		components := []discordgo.MessageComponent{
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.SelectMenu{MenuType: discordgo.StringSelectMenu, CustomID: "fm-adventure-character:" + adventureID,
					Placeholder: "Выбери персонажа для записи", MinValues: &minValues, MaxValues: 1, Options: options},
			}},
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "К каталогу", Style: discordgo.SecondaryButton, CustomID: "fm-home-adventures"},
				discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
			}},
		}
		content := "Выбери персонажа, которым хочешь записаться. Уровень будет зафиксирован на момент подачи заявки."
		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &content, Components: &components})
		if err != nil {
			log.Printf("Discord adventure character selector: %v", err)
		}
		return true
	}
	if strings.HasPrefix(data.CustomID, "fm-adventure-character:") {
		adventureID := strings.TrimPrefix(data.CustomID, "fm-adventure-character:")
		if len(data.Values) != 1 {
			b.reply(s, i, "Выбери ровно одного персонажа.", nil)
			return true
		}
		u := interactionUser(i)
		if u == nil {
			b.reply(s, i, "Не удалось определить пользователя.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredMessageUpdate,
		}); err != nil {
			return true
		}
		payload := map[string]any{
			"guild_id": i.GuildID, "discord_user_id": u.ID, "discord_role_ids": b.identity(i, u).DiscordRoleIDs,
			"action": "apply", "adventure_id": adventureID, "character_id": data.Values[0],
		}
		var result struct {
			Status   string `json:"status"`
			SignupID string `json:"signup_id"`
		}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось записаться. Возможно, регистрация закрылась или персонаж не подходит по условиям: "+err.Error(), nil)
			return true
		}
		b.edit(s, i, fmt.Sprintf("✅ **Заявка отправлена!**\nСостояние: **%s**.\nПроверь /adventure-mine — там будет отображаться очередь и срок предложения места.", adventureSignupStateLabel(result.Status)), []discordgo.MessageComponent{
			discordgo.ActionsRow{Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "К каталогу", Style: discordgo.SecondaryButton, CustomID: "fm-home-adventures"},
				discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
			}},
		})
		return true
	}
	return false
}
