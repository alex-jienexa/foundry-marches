package main

import (
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type discordChatMessagePayload struct {
	GuildID       string `json:"guild_id"`
	ChannelID     string `json:"channel_id"`
	DiscordUserID string `json:"discord_user_id"`
	Username      string `json:"username"`
	MessageID     string `json:"message_id"`
	Content       string `json:"content"`
}

// handleChatMessage forwards only ordinary human-authored messages from the
// explicitly configured Discord channel. It never forwards bot/webhook echoes.
func (b *bot) handleChatMessage(_ *discordgo.Session, event *discordgo.MessageCreate) {
	if b == nil || b.chatChannelID == "" || event == nil || event.Message == nil {
		return
	}
	message := event.Message
	if event.GuildID != b.guildID || event.ChannelID != b.chatChannelID ||
		message.Author == nil || message.Author.Bot || message.WebhookID != "" ||
		message.Type != discordgo.MessageTypeDefault {
		return
	}
	if strings.TrimSpace(message.Content) == "" {
		// Attachments and rich Discord embeds are intentionally outside v1.
		return
	}

	username := ""
	if message.Member != nil {
		username = strings.TrimSpace(message.Member.Nick)
	}
	if username == "" {
		username = strings.TrimSpace(message.Author.GlobalName)
	}
	if username == "" {
		username = strings.TrimSpace(message.Author.Username)
	}
	if username == "" || message.ID == "" {
		return
	}

	payload := discordChatMessagePayload{
		GuildID: event.GuildID, ChannelID: event.ChannelID,
		DiscordUserID: message.Author.ID, Username: username,
		MessageID: message.ID, Content: message.Content,
	}
	if err := b.post(ChatMessagePath, payload, nil); err != nil {
		// Do not log message text. A timeout may mean Foundry accepted the post;
		// the backend's message-ID reservation prevents a duplicate retry.
		log.Printf("Discord chat bridge failed for message=%s user=%s: %v", message.ID, message.Author.ID, err)
	}
}
