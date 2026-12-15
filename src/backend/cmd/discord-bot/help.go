package main

import "github.com/bwmarrin/discordgo"

type helpStatus struct {
	Registered bool `json:"registered"`
	Linked     bool `json:"linked"`
	CanManage  bool `json:"can_manage"`
}

func helpEmbed(status helpStatus, roleplayAvailable ...bool) *discordgo.MessageEmbed {
	canRoleplay := true
	if len(roleplayAvailable) > 0 {
		canRoleplay = roleplayAvailable[0]
	}
	embed := &discordgo.MessageEmbed{
		Title: "FoundryMarches — справка",
		Color: 0x5865F2,
	}
	switch {
	case !status.Registered:
		embed.Description = "Добро пожаловать! Чтобы пользоваться игровыми функциями, сначала зарегистрируй аккаунт."
		embed.Fields = []*discordgo.MessageEmbedField{
			{Name: "1. Регистрация", Value: "Выполни `/register`. Бот создаст аккаунт и выдаст доступ к каналам кампании.", Inline: false},
			{Name: "2. Персонаж", Value: "Убедись, что лист уже есть в Foundry, затем выполни `/character-connect` и выбери своего персонажа.", Inline: false},
			{Name: "3. Личный кабинет", Value: "После регистрации открывай `/me`: там собраны персонажи, приключения и уведомления.", Inline: false},
		}
	case status.CanManage:
		embed.Description = "У тебя есть права Мастера. Основные игровые сценарии доступны через личный кабинет и мастерскую приключений."
		gmHome := "`/me` — открыть личный кабинет и мастерскую приключений\n`/notifications` — личные уведомления\n`/calendar` — посмотреть игровую дату"
		if canRoleplay {
			gmHome += "\n`/say message:<текст>` — опубликовать общее сообщение от имени Мастера или выбрать персонажа"
		}
		embed.Fields = []*discordgo.MessageEmbedField{
			{Name: "Игровой кабинет", Value: gmHome, Inline: false},
			{Name: "Приключения", Value: "`/adventure-create` — создать черновик\n`/adventure-panel adventure_id:<приключение>` — открыть состав, очередь и панель управления\n`/adventure-edit` — изменить черновик\n`/adventure-manage` — управлять публикацией, регистрацией и состоянием\n`/adventure-announce` — опубликовать анонс\n`/adventure-reserve` — закрепить персонажа за приключением", Inline: false},
			{Name: "Персонажи и календарь", Value: "`/characters` — список персонажей приложения\n`/character-link` — связать Actor и назначить владельца\n`/character-npc` и `/character-restore` — управлять статусом NPC\n`/calendar-edit` — изменить календарь\n`/calendar-set` — установить игровой день\n`/foundry-sync` — обновить снимки Actor из Foundry", Inline: false},
			{Name: "Границы данных", Value: "Листы персонажей и PF2e-механики остаются в Foundry. Приложение показывает синхронизированные данные и не заменяет редактор листа.", Inline: false},
		}
	case !status.Linked:
		embed.Description = "Аккаунт зарегистрирован, но подтверждённый персонаж Foundry пока не привязан."
		embed.Fields = []*discordgo.MessageEmbedField{
			{Name: "Следующий шаг", Value: "`/character-connect` — выбери своего Actor из Foundry. После одобрения мастером он появится в `/me` и `/my-characters`.", Inline: false},
			{Name: "Личный кабинет", Value: "`/me` — проверить регистрацию и слоты\n`/notifications` — посмотреть личные уведомления\nОдновременно можно иметь до двух активных персонажей.", Inline: false},
			{Name: "Если что-то не получается", Value: "Проверь, что персонаж существует в активном мире Foundry и синхронизация завершилась. Если заявка ожидает одобрения, обратись к Мастеру.", Inline: false},
		}
	default:
		embed.Description = "Аккаунт готов к игре. Начинай с личного кабинета — он объединяет основные действия."
		playerCharacter := "`/character-inventory name:<имя>` — посмотреть инвентарь\n`/character-spells name:<имя>` — посмотреть заклинания\n`/character-connect` — привязать ещё одного персонажа (до двух активных)"
		if canRoleplay {
			playerCharacter = "`/say message:<текст>` — написать от лица персонажа\n" + playerCharacter
		}
		embed.Fields = []*discordgo.MessageEmbedField{
			{Name: "Твой кабинет", Value: "`/me` — персонажи, слоты, заявки и непрочитанные уведомления\n`/my-characters` — список привязанных персонажей\n`/my-character` — открыть карточку персонажа", Inline: false},
			{Name: "Персонаж", Value: playerCharacter, Inline: false},
			{Name: "Приключения", Value: "`/adventures` — каталог опубликованных приключений\n`/adventure-info` — подробности приключения\n`/adventure-apply` — подать заявку\n`/adventure-mine` — проверить свои заявки\n`/adventure-withdraw` — отозвать заявку\n`/adventure-offer` — принять или отклонить предложение места", Inline: false},
			{Name: "Уведомления и календарь", Value: "`/notifications` — личный центр уведомлений\n`/calendar` — текущая игровая дата", Inline: false},
			{Name: "Данные персонажа", Value: "Лист персонажа и правила PF2e — в Foundry. В Discord отображается снимок последней синхронизации, поэтому после изменений дождись синхронизации; карточка не является live-редактором.", Inline: false},
		}
	}
	embed.Footer = &discordgo.MessageEmbedFooter{Text: "Справка доступна всем участникам сервера · /me — основной вход в игровые сценарии"}
	return embed
}
