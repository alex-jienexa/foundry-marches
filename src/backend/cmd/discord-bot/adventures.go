package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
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

type adventureNotificationBatch struct {
	Notifications []adventureDiscordNotification `json:"notifications"`
}

type adventureDiscordNotification struct {
	EventID        int64  `json:"event_id"`
	LeaseToken     string `json:"lease_token"`
	DiscordUserID  string `json:"discord_user_id"`
	AdventureTitle string `json:"adventure_title"`
	SignupID       string `json:"signup_id"`
	CharacterName  string `json:"character_name"`
	OfferExpiresAt string `json:"offer_expires_at"`
}

func adventureCommands() []*discordgo.ApplicationCommand {
	str := func(name, description string, required bool) *discordgo.ApplicationCommandOption {
		return &discordgo.ApplicationCommandOption{Name: name, Description: description, Type: discordgo.ApplicationCommandOptionString, Required: required}
	}
	integer := func(name, description string, required bool) *discordgo.ApplicationCommandOption {
		return &discordgo.ApplicationCommandOption{Name: name, Description: description, Type: discordgo.ApplicationCommandOptionInteger, Required: required}
	}
	return []*discordgo.ApplicationCommand{
		{Name: "adventures", Description: "Показать опубликованные приключения активной кампании"},
		{Name: "adventure-apply", Description: "Подать заявку персонажем на приключение", Options: []*discordgo.ApplicationCommandOption{
			str("adventure_id", "ID приключения из /adventures", true), str("character_id", "ID персонажа из /my-characters", true),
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
			str("adventure_id", "ID приключения", true),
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
			str("adventure_id", "ID приключения", true), str("character_id", "ID персонажа из /characters", true),
			str("reason", "Причина предварительного резерва", true),
		}},
	}
}

func (b *bot) handleAdventureCommand(s *discordgo.Session, i *discordgo.InteractionCreate, id identity) {
	name := i.ApplicationCommandData().Name
	o := commandOptions(i.ApplicationCommandData().Options)
	switch name {
	case "adventures":
		var result adventureListResponse
		payload := struct {
			identity
			Action string `json:"action"`
		}{id, "list"}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось получить приключения: "+err.Error(), nil)
			return
		}
		if len(result.Adventures) == 0 {
			b.edit(s, i, "Сейчас нет опубликованных приключений в активной кампании.", nil)
			return
		}
		embed := &discordgo.MessageEmbed{Title: "Приключения активной кампании", Color: 0x5865F2}
		for n, a := range result.Adventures {
			if n >= 25 {
				break
			}
			schedule := "на неопределённый срок"
			if a.StartsAt != nil {
				schedule = *a.StartsAt
			}
			myState := "нет вашей заявки"
			if a.MyState != nil {
				myState = adventureSignupStateLabel(*a.MyState)
			}
			value := fmt.Sprintf("Уровни: **%d–%d** · Места: **%d/%d**\nСтатус: **%s** · Ваша заявка: **%s**\nНачало: %s\nID: %s",
				a.MinLevel, a.MaxLevel, a.Occupied, a.Seats, adventureStatusLabel(a.Status), myState, schedule, a.ID)
			if a.Description != "" {
				value += "\n" + truncateLabel(a.Description)
			}
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: truncateLabel(a.Title), Value: value, Inline: false})
		}
		embed.Footer = &discordgo.MessageEmbedFooter{Text: "Для заявки используй /adventure-apply; ID своего персонажа смотри в /my-characters"}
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
		b.edit(s, i, fmt.Sprintf("Черновик приключения создан. ID: %s. Дальше используй /adventure-manage с действием submit.", created.AdventureID), nil)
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
		b.edit(s, i, "Операция выполнена. Текущее состояние приключения: **"+adventureStatusLabel(result.Status)+"**.", nil)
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
		channel, err := s.UserChannelCreate(notification.DiscordUserID)
		if err == nil {
			embed := &discordgo.MessageEmbed{
				Title: "Тебе предложено место в приключении",
				Description: fmt.Sprintf("**%s**\nПерсонаж: **%s**\nПредложение действительно до: **%s**\n\nЧтобы принять или отклонить место, выполни на сервере команду /adventure-offer с ID заявки ниже.",
					truncateLabel(notification.AdventureTitle), truncateLabel(notification.CharacterName), notification.OfferExpiresAt),
				Color:  0x57F287,
				Fields: []*discordgo.MessageEmbedField{{Name: "ID заявки", Value: notification.SignupID, Inline: false}},
				Footer: &discordgo.MessageEmbedFooter{Text: "FoundryMarches · Личное уведомление"},
			}
			_, err = s.ChannelMessageSendEmbed(channel.ID, embed)
		}
		ack := struct {
			EventID    int64  `json:"event_id"`
			LeaseToken string `json:"lease_token"`
			Delivered  bool   `json:"delivered"`
			Error      string `json:"error,omitempty"`
		}{EventID: notification.EventID, LeaseToken: notification.LeaseToken, Delivered: err == nil}
		if err != nil {
			ack.Error = err.Error()
			b.reportAdminError("send adventure offer DM", err)
		}
		if ackErr := b.post(AdventureOutboxAckPath, ack, nil); ackErr != nil {
			log.Printf("adventure notification acknowledgement failed event=%d: %v", notification.EventID, ackErr)
		}
	}
}
