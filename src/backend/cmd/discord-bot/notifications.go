package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const UserNotificationsPath = "/api/internal/discord/notifications"

type userNotification struct {
	ID             string  `json:"id"`
	EventKind      string  `json:"event_kind"`
	EventType      string  `json:"event_type,omitempty"`
	AdventureID    *string `json:"adventure_id,omitempty"`
	AdventureTitle string  `json:"adventure_title,omitempty"`
	SignupID       *string `json:"signup_id,omitempty"`
	CreatedAt      string  `json:"created_at"`
	ReadAt         *string `json:"read_at,omitempty"`
	NeedsAction    bool    `json:"needs_action"`
}

type userNotificationsResult struct {
	Notifications []userNotification `json:"notifications"`
	Total         int                `json:"total"`
	UnreadCount   int                `json:"unread_count"`
	Page          int                `json:"page"`
	PageSize      int                `json:"page_size"`
	Filter        string             `json:"filter"`
}

func notificationsCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name: "notifications", Description: "Открыть личный центр уведомлений",
		Options: []*discordgo.ApplicationCommandOption{
			{Name: "filter", Description: "Какие уведомления показать", Type: discordgo.ApplicationCommandOptionString, Required: false,
				Choices: []*discordgo.ApplicationCommandOptionChoice{
					{Name: "Все", Value: "all"}, {Name: "Непрочитанные", Value: "unread"}, {Name: "Требуют действия", Value: "action"},
				}},
			{Name: "page", Description: "Страница (по умолчанию 1)", Type: discordgo.ApplicationCommandOptionInteger, Required: false},
		},
	}
}

func notificationDescription(item userNotification) string {
	switch item.EventKind {
	case "adventure.signup.offered":
		return "Тебе предложено место. Прими или отклони его командой /adventure-offer."
	case "adventure.signup.expired":
		return "Срок предложения места истёк."
	case "adventure.signup.created":
		return "Поступила новая заявка на приключение."
	case "adventure.signup.requeued":
		return "Заявка возвращена в очередь."
	case "adventure.signup.withdrawn":
		return "Игрок отозвал заявку."
	case "adventure.signup.accepted":
		return "Игрок принял предложение места."
	case "adventure.signup.declined":
		return "Игрок отклонил предложение места."
	case "adventure.signup.removed":
		return "Твоя заявка была снята."
	case "adventure.signup.cancelled":
		return "Заявка отменена."
	case "adventure.lifecycle.notification":
		switch item.EventType {
		case "schedule_changed":
			return "Изменилось расписание приключения."
		case "completed":
			return "Приключение завершено."
		case "cancelled":
			return "Приключение отменено."
		default:
			return "Изменилось состояние приключения."
		}
	default:
		return "Новое событие приключения."
	}
}

func notificationsEmbed(result userNotificationsResult) *discordgo.MessageEmbed {
	title := "Центр уведомлений"
	switch result.Filter {
	case "unread":
		title += " · непрочитанные"
	case "action":
		title += " · требуют действия"
	}
	embed := &discordgo.MessageEmbed{
		Title: title, Color: 0x5865F2,
		Description: fmt.Sprintf("Непрочитанных: **%d** · Всего в выбранном списке: **%d**", result.UnreadCount, result.Total),
	}
	if len(result.Notifications) == 0 {
		embed.Description += "\n\nЗдесь пока нет уведомлений. Новые события приключений появятся автоматически."
	} else {
		for _, item := range result.Notifications {
			name := item.AdventureTitle
			if name == "" {
				name = "Событие приключения"
			}
			state := "Непрочитано"
			if item.ReadAt != nil {
				state = "Прочитано"
			}
			if item.NeedsAction {
				state += " · требуется действие"
			}
			value := notificationDescription(item) + "\n" + state + " · " + item.CreatedAt
			if item.SignupID != nil && item.EventKind == "adventure.signup.offered" {
				value += "\nВыбери действие ниже или открой приключение."
			}
			embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{Name: truncateLabel(name), Value: truncateLabel(value), Inline: false})
		}
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Страница %d · /notifications позволяет сменить фильтр", result.Page)}
	return embed
}

func notificationComponents(result userNotificationsResult) []discordgo.MessageComponent {
	components := make([]discordgo.MessageComponent, 0, 5)
	for _, item := range result.Notifications {
		buttons := make([]discordgo.MessageComponent, 0, 3)
		if item.NeedsAction && item.ReadAt == nil && item.SignupID != nil {
			buttons = append(buttons,
				discordgo.Button{Label: "Принять", Style: discordgo.SuccessButton, CustomID: "fm-no:" + *item.SignupID + ":" + item.ID + ":a"},
				discordgo.Button{Label: "Отклонить", Style: discordgo.DangerButton, CustomID: "fm-no:" + *item.SignupID + ":" + item.ID + ":d"},
			)
		} else if item.ReadAt == nil {
			buttons = append(buttons, discordgo.Button{
				Label: "Прочитано", Style: discordgo.SecondaryButton,
				CustomID: fmt.Sprintf("fm-notification-read:%s:%d:%s", item.ID, result.Page, result.Filter),
			})
		}
		if item.AdventureID != nil {
			buttons = append(buttons, discordgo.Button{
				Label: "Открыть приключение", Style: discordgo.PrimaryButton,
				CustomID: "fm-notification-open:" + *item.AdventureID + ":" + item.ID,
			})
		}
		if len(buttons) > 0 && len(components) < 4 {
			components = append(components, discordgo.ActionsRow{Components: buttons})
		}
	}
	pages := (result.Total + maxInt(result.PageSize, 1) - 1) / maxInt(result.PageSize, 1)
	if pages > 1 {
		navigation := make([]discordgo.MessageComponent, 0, 2)
		if result.Page > 1 {
			navigation = append(navigation, discordgo.Button{
				Label: "Назад", Style: discordgo.SecondaryButton,
				CustomID: fmt.Sprintf("fm-notification-page:%d:%s", result.Page-1, result.Filter),
			})
		}
		if result.Page < pages {
			navigation = append(navigation, discordgo.Button{
				Label: "Далее", Style: discordgo.SecondaryButton,
				CustomID: fmt.Sprintf("fm-notification-page:%d:%s", result.Page+1, result.Filter),
			})
		}
		navigation = append(navigation, discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"})
		if len(navigation) > 0 && len(components) < 5 {
			components = append(components, discordgo.ActionsRow{Components: navigation})
		}
	} else if len(components) < 5 {
		components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}})
	}
	return components
}

func (b *bot) showNotifications(s *discordgo.Session, i *discordgo.InteractionCreate, id identity, page int, filter string) {
	var result userNotificationsResult
	payload := struct {
		identity
		Action string `json:"action"`
		Filter string `json:"filter"`
		Page   int    `json:"page"`
	}{id, "list", filter, page}
	if err := b.post(UserNotificationsPath, payload, &result); err != nil {
		b.edit(s, i, "Не удалось получить уведомления: "+err.Error(), []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}}})
		return
	}
	b.editEmbedWithComponents(s, i, notificationsEmbed(result), notificationComponents(result))
}

func (b *bot) handleNotificationComponent(s *discordgo.Session, i *discordgo.InteractionCreate) bool {
	customID := i.MessageComponentData().CustomID
	if customID == "fm-home-notifications" {
		u := interactionUser(i)
		if u == nil {
			b.reply(s, i, "Не удалось определить пользователя.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
			return true
		}
		b.showNotifications(s, i, b.identity(i, u), 1, "all")
		return true
	}
	if strings.HasPrefix(customID, "fm-no:") {
		u := interactionUser(i)
		parts := strings.Split(customID, ":")
		if u == nil || len(parts) != 4 || (parts[3] != "a" && parts[3] != "d") {
			b.reply(s, i, "Кнопка предложения устарела. Открой /notifications заново.", nil)
			return true
		}
		if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
			return true
		}
		id := b.identity(i, u)
		decision := "accept"
		if parts[3] == "d" {
			decision = "decline"
		}
		var result map[string]string
		payload := struct {
			identity
			Action   string `json:"action"`
			SignupID string `json:"signup_id"`
		}{id, decision, parts[1]}
		if err := b.post(AdventureSignupPath, payload, &result); err != nil {
			b.edit(s, i, "Не удалось обработать предложение: "+err.Error(), []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "К уведомлениям", Style: discordgo.SecondaryButton, CustomID: "fm-home-notifications"},
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}}})
			return true
		}
		readPayload := struct {
			identity
			Action         string `json:"action"`
			NotificationID string `json:"notification_id"`
		}{id, "read", parts[2]}
		if err := b.post(UserNotificationsPath, readPayload, &result); err != nil {
			b.edit(s, i, "Решение по предложению сохранено, но уведомление не удалось отметить прочитанным: "+err.Error(), []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "К уведомлениям", Style: discordgo.SecondaryButton, CustomID: "fm-home-notifications"},
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}}})
			return true
		}
		b.showNotifications(s, i, id, 1, "all")
		return true
	}
	if !strings.HasPrefix(customID, "fm-notification-") {
		return false
	}
	u := interactionUser(i)
	if u == nil {
		b.reply(s, i, "Не удалось определить пользователя.", nil)
		return true
	}
	parts := strings.Split(customID, ":")
	if len(parts) < 2 {
		b.reply(s, i, "Кнопка уведомления устарела. Открой /notifications заново.", nil)
		return true
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return true
	}
	id := b.identity(i, u)
	switch parts[0] {
	case "fm-notification-page":
		if len(parts) != 3 {
			b.edit(s, i, "Страница уведомлений устарела. Открой /notifications заново.", nil)
			return true
		}
		page, err := strconv.Atoi(parts[1])
		if err != nil || page < 1 {
			b.edit(s, i, "Некорректная страница уведомлений.", nil)
			return true
		}
		b.showNotifications(s, i, id, page, parts[2])
	case "fm-notification-read":
		if len(parts) != 4 {
			b.edit(s, i, "Кнопка отметки прочтения устарела. Открой /notifications заново.", nil)
			return true
		}
		var response map[string]string
		payload := struct {
			identity
			Action         string `json:"action"`
			NotificationID string `json:"notification_id"`
		}{id, "read", parts[1]}
		if err := b.post(UserNotificationsPath, payload, &response); err != nil {
			b.edit(s, i, "Не удалось отметить уведомление: "+err.Error(), []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "К уведомлениям", Style: discordgo.SecondaryButton, CustomID: "fm-home-notifications"},
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}}})
			return true
		}
		page, _ := strconv.Atoi(parts[2])
		b.showNotifications(s, i, id, page, parts[3])
	case "fm-notification-open":
		if len(parts) != 3 || parts[2] == "" {
			b.edit(s, i, "Ссылка на приключение устарела. Открой /notifications заново.", nil)
			return true
		}
		// The notification ID keeps buttons unique when several events refer to one adventure.
		// The details endpoint still performs the actual access check.
		var detail adventureDetails
		payload := struct {
			identity
			Action      string `json:"action"`
			AdventureID string `json:"adventure_id"`
		}{id, "details", parts[1]}
		if err := b.post(AdventureSignupPath, payload, &detail); err != nil {
			b.edit(s, i, "Приключение больше недоступно или у тебя нет к нему доступа: "+err.Error(), nil)
			return true
		}
		embed := adventureAnnouncementEmbed(detail)
		embed.Footer = &discordgo.MessageEmbedFooter{Text: "Открыто из личного центра уведомлений"}
		b.editEmbedWithComponents(s, i, embed, []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "К уведомлениям", Style: discordgo.SecondaryButton, CustomID: "fm-home-notifications"},
			discordgo.Button{Label: "В кабинет", Style: discordgo.SecondaryButton, CustomID: "fm-home"},
		}}})
	default:
		b.edit(s, i, "Это действие уведомления больше недоступно. Открой /notifications заново.", nil)
	}
	return true
}
