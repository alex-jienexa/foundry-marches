package main

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type itemGivePayload struct {
	identity
	AdventureID       string `json:"adventure_id"`
	OperationID       string `json:"operation_id"`
	TargetCharacterID string `json:"target_character_id"`
	SourceCharacterID string `json:"source_character_id,omitempty"`
	ItemUUID          string `json:"item_uuid"`
	Quantity          int    `json:"quantity"`
}

type itemGiveResult struct {
	OperationID      string   `json:"operation_id"`
	Status           string   `json:"status"`
	Verified         bool     `json:"verified"`
	MirrorSyncErrors []string `json:"mirror_sync_errors"`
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
	valid := ok && time.Now().Before(pending.expiresAt) && pending.discordID == u.ID && pending.guildID == i.GuildID
	if valid {
		delete(b.pendingItemGrants, key)
	}
	b.mu.Unlock()
	if !valid {
		b.reply(s, i, "Подтверждение выдачи недействительно или истекло. Подготовь операцию заново.", nil)
		return
	}
	if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}); err != nil {
		return
	}
	payload := itemGivePayload{
		identity: b.identity(i, u), AdventureID: pending.adventureID, OperationID: pending.operationID,
		TargetCharacterID: pending.targetCharacterID, SourceCharacterID: pending.sourceCharacterID,
		ItemUUID: pending.itemUUID, Quantity: pending.quantity,
	}
	var result itemGiveResult
	if err := b.post(ItemGivePath, payload, &result); err != nil {
		b.edit(s, i, "Операция не подтверждена: "+err.Error()+". Проверь историю через /adventure-rewards перед повторной попыткой.", nil)
		return
	}
	if result.Status != "delivered" || !result.Verified {
		b.edit(s, i, "⚠️ Выдача не подтверждена автоматически.\nСтатус: "+result.Status+"\nОперация: "+pending.operationID+"\nНе повторяй выдачу. Проверь Actor в Foundry и историю /adventure-rewards.", nil)
		return
	}
	message := "✅ Предмет выдан и подтверждён чтением Actor из Foundry.\nОперация: " + pending.operationID
	if len(result.MirrorSyncErrors) > 0 {
		message += "\n⚠️ Foundry подтверждён, но обновление зеркала приложения отложено: " + strings.Join(result.MirrorSyncErrors, "; ")
	}
	b.edit(s, i, message, nil)
}

func randomUUID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}
