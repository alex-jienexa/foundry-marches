package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
)

func validateRelayChatReadConfig(apiKey, userID, headlessUserID, relayBaseURL, relayClientID string) error {
	configSet := apiKey != "" || userID != ""
	if configSet && (apiKey == "" || userID == "" || headlessUserID == "") {
		return errors.New("FOUNDRY_RELAY_CHAT_READ_API_KEY, FOUNDRY_RELAY_CHAT_READ_USER_ID and FOUNDRY_RELAY_HEADLESS_USER_ID must either all be set or all be empty")
	}
	if apiKey != "" && (relayBaseURL == "" || relayClientID == "") {
		return errors.New("FOUNDRY_RELAY_BASE_URL and FOUNDRY_RELAY_CLIENT_ID are required for Foundry → Discord chat")
	}
	// The Relay key must be scoped to a non-GM user. That identity may also be
	// the Headless user; the bot still applies its fail-closed public-message
	// filter before forwarding anything to Discord.
	return nil
}

func validateRelayChatReadChannelConfig(channelID, apiKey string) error {
	if apiKey != "" && channelID == "" {
		return errors.New("DISCORD_CHAT_CHANNEL_ID is required when FOUNDRY_RELAY_CHAT_READ_API_KEY is set")
	}
	return nil
}

func validateRelayChatWriteConfig(channelID, userID, headlessUserID string) error {
	if userID != "" && channelID == "" {
		return errors.New("DISCORD_CHAT_CHANNEL_ID is required when FOUNDRY_RELAY_CHAT_WRITE_USER_ID is set")
	}
	if userID != "" && headlessUserID == "" {
		return errors.New("FOUNDRY_RELAY_HEADLESS_USER_ID is required when Discord → Foundry chat is enabled")
	}
	return nil
}

type discordChatMessagePayload struct {
	GuildID       string `json:"guild_id"`
	ChannelID     string `json:"channel_id"`
	DiscordUserID string `json:"discord_user_id"`
	Username      string `json:"username"`
	MessageID     string `json:"message_id"`
	Content       string `json:"content"`
}

type foundryChatEvent struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Content string `json:"content"`
	Author  struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"author"`
	Speaker struct {
		Alias string `json:"alias"`
	} `json:"speaker"`
	Whisper []string `json:"whisper"`
	IsRoll  *bool    `json:"isRoll"`
	Blind   *bool    `json:"blind"`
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
		(message.Type != discordgo.MessageTypeDefault && message.Type != discordgo.MessageTypeReply) {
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

func (b *bot) runFoundryChatStream(ctx context.Context, session *discordgo.Session) {
	seen := make(map[string]struct{})
	order := make([]string, 0, 2048)
	backoff := time.Second
	for ctx.Err() == nil {
		err := b.consumeFoundryChatStream(ctx, session, seen, &order)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("Foundry chat event stream disconnected: %v", err)
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		if backoff < 30*time.Second {
			backoff *= 2
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
		}
	}
}

func (b *bot) consumeFoundryChatStream(ctx context.Context, session *discordgo.Session, seen map[string]struct{}, order *[]string) error {
	baseURL, err := url.Parse(b.relayBaseURL)
	if err != nil || baseURL.Host == "" || (baseURL.Scheme != "http" && baseURL.Scheme != "https") {
		return errors.New("invalid Foundry Relay base URL")
	}
	baseURL.Path = strings.TrimRight(baseURL.Path, "/") + "/chat/subscribe"
	query := baseURL.Query()
	query.Set("clientId", b.relayClientID)
	query.Set("userId", b.relayChatReadUserID)
	// Relay 4.0 applies the key's scopedUserId. Use a non-GM integration user;
	// a GM-scoped stream would legitimately include private messages.
	baseURL.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL.String(), nil)
	if err != nil {
		return fmt.Errorf("create Foundry chat subscription: %w", err)
	}
	request.Header.Set("x-api-key", b.relayChatReadAPIKey)
	request.Header.Set("Accept", "text/event-stream")
	client := &http.Client{Timeout: 0}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("connect to Foundry chat event stream: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Foundry chat event stream returned HTTP %d", response.StatusCode)
	}
	log.Printf("Foundry chat event stream connected clientId=%s userId=%s", b.relayClientID, b.relayChatReadUserID)

	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	eventName := ""
	dataLines := make([]string, 0, 1)
	dispatch := func() {
		if eventName == "chat-create" && len(dataLines) > 0 {
			b.forwardFoundryChatEvent(session, []byte(strings.Join(dataLines, "\n")), seen, order)
		}
		eventName = ""
		dataLines = dataLines[:0]
	}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			dispatch()
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if value, ok := strings.CutPrefix(line, "event:"); ok {
			eventName = strings.TrimSpace(value)
			continue
		}
		if value, ok := strings.CutPrefix(line, "data:"); ok {
			dataLines = append(dataLines, strings.TrimSpace(value))
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read Foundry chat event stream: %w", err)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New("Foundry chat event stream closed")
}

type foundryChatEventEnvelope struct {
	Data struct {
		EventType string          `json:"eventType"`
		Data      json.RawMessage `json:"data"`
	} `json:"data"`
}

func decodeFoundryChatEvent(raw []byte) (foundryChatEvent, error) {
	var envelope foundryChatEventEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return foundryChatEvent{}, fmt.Errorf("decode event envelope: %w", err)
	}
	if envelope.Data.EventType != "create" {
		return foundryChatEvent{}, fmt.Errorf("unsupported event type %q", envelope.Data.EventType)
	}
	if len(envelope.Data.Data) == 0 || string(envelope.Data.Data) == "null" {
		return foundryChatEvent{}, errors.New("event has no message data")
	}
	var message foundryChatEvent
	if err := json.Unmarshal(envelope.Data.Data, &message); err != nil {
		return foundryChatEvent{}, fmt.Errorf("decode message data: %w", err)
	}
	return message, nil
}

func (b *bot) forwardFoundryChatEvent(session *discordgo.Session, raw []byte, seen map[string]struct{}, order *[]string) {
	message, err := decodeFoundryChatEvent(raw)
	if err != nil {
		log.Printf("Ignoring malformed Foundry chat event: %v", err)
		return
	}
	if reason := foundryChatEventRejectionReason(b, message); reason != "" {
		log.Printf("Ignoring Foundry chat event message=%s reason=%s", message.ID, reason)
		return
	}
	if _, exists := seen[message.ID]; exists {
		return
	}
	// Remember before delivery: a timeout from Discord may occur after it accepted
	// the message, so replaying the same Foundry event must not create a duplicate.
	seen[message.ID] = struct{}{}
	*order = append(*order, message.ID)
	if len(*order) > 2048 {
		delete(seen, (*order)[0])
		*order = (*order)[1:]
	}

	author := strings.TrimSpace(message.Author.Name)
	if author == "" {
		author = strings.TrimSpace(message.Speaker.Alias)
	}
	content, ok := foundryChatText(message.Content)
	if !ok || author == "" {
		log.Printf("Ignoring Foundry chat event message=%s reason=empty-or-unsupported-content", message.ID)
		return
	}

	// Character-authored Foundry messages join the dedicated roleplay channel.
	// Ordinary OOC messages continue to use the existing general chat bridge.
	speakerAlias := strings.TrimSpace(message.Speaker.Alias)
	if b.roleplayChannelID != "" && speakerAlias != "" {
		roleplayContent := truncateDiscordText(escapeDiscordMarkdown(content), 2000)
		if err := b.publishFoundryRoleplayMessage(session, speakerAlias, roleplayContent); err != nil {
			log.Printf("Could not publish Foundry character message=%s as webhook; using text fallback: %v", message.ID, err)
			fallback := "**[" + escapeDiscordMarkdown(speakerAlias) + "]**: " + roleplayContent
			_, fallbackErr := session.ChannelMessageSendComplex(b.roleplayChannelID, &discordgo.MessageSend{
				Content:         fallback,
				AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}},
			})
			if fallbackErr != nil {
				log.Printf("Could not forward Foundry character message=%s to roleplay channel: %v", message.ID, fallbackErr)
				return
			}
		}
		log.Printf("Forwarded Foundry character chat message=%s to roleplay channel", message.ID)
		return
	}

	formatted := "**[" + escapeDiscordMarkdown(author) + "]**: " + escapeDiscordMarkdown(content)
	formatted = truncateDiscordText(formatted, 2000)
	_, err = session.ChannelMessageSendComplex(b.chatChannelID, &discordgo.MessageSend{
		Content: formatted,
		AllowedMentions: &discordgo.MessageAllowedMentions{
			Parse: []discordgo.AllowedMentionType{},
		},
	})
	if err != nil {
		log.Printf("Could not forward Foundry chat message=%s to Discord: %v", message.ID, err)
		return
	}
	log.Printf("Forwarded Foundry chat message=%s to Discord", message.ID)
}

// Relay user scoping limits the stream to messages visible to the configured
// non-GM integration user. That user may still receive whispers addressed to it,
// so these client-side checks are the final privacy boundary and fail closed.
func (b *bot) isPublicFoundryChatEvent(message foundryChatEvent) bool {
	return foundryChatEventRejectionReason(b, message) == ""
}

func foundryChatEventRejectionReason(b *bot, message foundryChatEvent) string {
	switch {
	case message.ID == "":
		return "missing-message-id"
	case message.Type != "base":
		return "non-base-message"
	case message.IsRoll == nil:
		return "missing-roll-metadata"
	case *message.IsRoll:
		return "roll"
	case message.Whisper == nil:
		return "missing-whisper-metadata"
	case len(message.Whisper) != 0:
		return "whisper"
	case message.Blind != nil && *message.Blind:
		// Relay 4.0 documented ChatMessage payload omits `blind` for ordinary
		// messages. Missing is not evidence of a blind message; the non-GM
		// user-scoped subscription remains the primary visibility gate.
		return "blind"
	case message.Author.ID == "":
		return "missing-author-id"
	case message.Author.ID == b.headlessUserID:
		return "headless-echo"
	case message.Author.ID == b.chatWriteUserID:
		return "chat-write-echo"
	default:
		return ""
	}
}

var (
	foundryScriptStylePattern = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>`)
	foundryBreakPattern       = regexp.MustCompile(`(?i)<br\s*/?>|</(p|div|li|blockquote|h[1-6])\s*>`)
	foundryTagPattern         = regexp.MustCompile(`(?s)<[^>]*>`)
	foundryItemReference      = regexp.MustCompile(`(?i)(@UUID\[|@Compendium\[|data-uuid\s*=|data-pack\s*=|item-card|spell-card|action-card)`)
)

func foundryChatText(content string) (string, bool) {
	if strings.TrimSpace(content) == "" || foundryItemReference.MatchString(content) {
		return "", false
	}
	lower := strings.ToLower(content)
	if strings.Contains(lower, "<a ") || strings.Contains(lower, "<section") || strings.Contains(lower, "<article") {
		// Item links/cards require a separate permission-aware rendering policy.
		return "", false
	}
	content = foundryScriptStylePattern.ReplaceAllString(content, "")
	content = foundryBreakPattern.ReplaceAllString(content, "\n")
	content = foundryTagPattern.ReplaceAllString(content, "")
	content = html.UnescapeString(content)
	lines := strings.Split(strings.ReplaceAll(content, "\r", "\n"), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	result := strings.TrimSpace(strings.Join(cleaned, "\n"))
	if result == "" {
		return "", false
	}
	return result, true
}

func escapeDiscordMarkdown(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"*", "\\*",
		"_", "\\_",
		"~", "\\~",
		"|", "\\|",
		"`", "\\`",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		">", "\\>",
		"#", "\\#",
		"-", "\\-",
		"+", "\\+",
	)
	return replacer.Replace(value)
}

func truncateDiscordText(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	if limit <= 1 {
		return string(runes[:limit])
	}
	return string(runes[:limit-1]) + "…"
}
